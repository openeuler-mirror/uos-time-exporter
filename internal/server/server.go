// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package server

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"time_exporter/config"
	"time_exporter/internal/exporter"
	_ "time_exporter/internal/metrics"
	"time_exporter/pkg/logger"
	"time_exporter/pkg/ratelimit"

	"github.com/alecthomas/kingpin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sirupsen/logrus"
)

var defaultSeverVersion = "1.0.0"

type Server struct {
	Name           string
	Version        string
	CommonConfig   exporter.Config
	promReg        *prometheus.Registry
	ExitSignal     chan struct{}
	Error          error
	callback       sync.Once
	ExporterConfig config.Settings
	server         *http.Server
	rateLimiter    *ratelimit.RateLimiter
}

func NewServer(name, version string) *Server {
	if version == "" {
		version = defaultSeverVersion
	}
	s := &Server{
		Name:         name,
		Version:      version,
		CommonConfig: exporter.DefaultConfig,
		promReg:      prometheus.NewRegistry(),
		ExitSignal:   make(chan struct{}),
		rateLimiter:  ratelimit.NewRateLimiter(100, time.Second), // 默认每秒100个请求
	}
	return s
}

func (s *Server) SetUp() error {
	defer func() {
		if s.Error != nil {
			logrus.Errorf("SetUp error: %v", s.Error)
		}
	}()
	err := s.parse()
	if err != nil {
		logrus.Errorf("Parsing command line arguments failed: %v", err)
		return err
	}
	err = s.loadConfig()
	if err != nil {
		logrus.Errorf("Loading config file failed: %v", err)
		return err
	}

	err = s.setupHttpServer()
	if err != nil {
		logrus.Errorf("SetUp error: %v", err)
		return err
	}
	err = exporter.Unpack(&s.ExporterConfig)
	if err != nil {
		logrus.Error("Failed to unpack config: ", err)
		logrus.Info("Use default config")
	}
	if config.ScrapeUrl != nil {
		logrus.Info("Using command-line parameters to override configuration parameters")
		s.ExporterConfig.ScrapeUri = *config.ScrapeUrl
	}
	return nil
}

func (s *Server) parse() error {
	kingpin.Parse()
	return nil
}

func (s *Server) loadConfig() error {
	// 加载基础配置
	err := exporter.Unpack(&s.CommonConfig)
	if err != nil {
		logrus.Errorf("Failed to load config from file: %v", err)
		logrus.Info("Using default configuration")
		s.CommonConfig = exporter.DefaultConfig
	} else {
		logrus.Infof("Configuration loaded from: %s", *exporter.Configfile)
	}
	
	// 应用日志级别配置
	if s.CommonConfig.Log.Level != "" {
		logrus.Infof("Setting log level to: %s", s.CommonConfig.Log.Level)
		err := s.setLogLevel(s.CommonConfig.Log.Level)
		if err != nil {
			logrus.Warnf("Invalid log level '%s', using default", s.CommonConfig.Log.Level)
		}
	}
	
	// 验证配置
	err = s.validateConfig()
	if err != nil {
		return fmt.Errorf("config validation failed: %v", err)
	}
	
	logrus.Debugf("Server config: Address=%s, Port=%d, MetricsPath=%s", 
		s.CommonConfig.Address, s.CommonConfig.Port, s.CommonConfig.MetricsPath)
	
	return nil
}

func (s *Server) setupHttpServer() error {
	exporter.RegisterPrometheus(s.promReg)

	mux := http.NewServeMux()
	mux.Handle(s.CommonConfig.MetricsPath, promhttp.HandlerFor(s.promReg, promhttp.HandlerOpts{}))
	mux.HandleFunc("/", s.indexHandler)
	mux.HandleFunc("/health", s.healthHandler)
	mux.HandleFunc("/ready", s.readinessHandler)

	// 应用速率限制中间件
	rateLimitedMux := s.rateLimiter.Middleware(mux)

	addr := fmt.Sprintf("%s:%d", s.CommonConfig.Address, s.CommonConfig.Port)
	s.server = &http.Server{
		Addr:    addr,
		Handler: rateLimitedMux,
	}

	logrus.Infof("HTTP server setup on %s with rate limiting", addr)
	return nil
}

func (s *Server) indexHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<html>
<head><title>%s</title></head>
<body>
<h1>%s</h1>
<p>Version: %s</p>
<p><a href="%s">Metrics</a></p>
<p><a href="/health">Health Check</a></p>
<p><a href="/ready">Readiness Check</a></p>
</body>
</html>`, s.Name, s.Name, s.Version, s.CommonConfig.MetricsPath)
}

// healthHandler 健康检查端点
func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	status := s.GetHealthStatus()

	// 根据服务状态设置HTTP状态码
	if status["service"] == "healthy" {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	// 输出JSON格式的健康状态
	fmt.Fprintf(w, `{"status":"%s","timestamp":"%s","version":"%s","details":{"http_server":"%s","prometheus":"%s"}}`,
		status["service"], status["timestamp"], status["version"],
		status["http_server"], status["prometheus"])
}

// readinessHandler 就绪检查端点
func (s *Server) readinessHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 检查服务是否已准备好接收流量
	if s.server == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprintf(w, `{"status":"not ready","reason":"server not initialized","timestamp":"%s"}`,
			time.Now().Format(time.RFC3339))
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"ready","timestamp":"%s","version":"%s"}`,
		time.Now().Format(time.RFC3339), s.Version)
}

func (s *Server) Run() error {
	logrus.Infof("Starting HTTP server on %s", s.server.Addr)
	return s.server.ListenAndServe()
}

func (s *Server) Stop() {
	logrus.Info("Stopping HTTP server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.server.Shutdown(ctx); err != nil {
		logrus.Errorf("Server shutdown failed: %v", err)
	}
}

func (s *Server) Exit() {
	s.callback.Do(func() {
		close(s.ExitSignal)
	})
}

func (s *Server) PrintVersion() {
	logrus.Infof("%s version %s", s.Name, s.Version)
}

// SetRateLimit 设置速率限制
func (s *Server) SetRateLimit(requests int, window time.Duration) {
	s.rateLimiter = ratelimit.NewRateLimiter(requests, window)
	logrus.Infof("Rate limit set to %d requests per %v", requests, window)
}

// GetHealthStatus 获取服务健康状态
func (s *Server) GetHealthStatus() map[string]interface{} {
	status := map[string]interface{}{
		"service":   "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
		"version":   s.Version,
		"uptime":    time.Since(time.Now()).String(), // 简化版，实际应该记录启动时间
	}

	// 检查HTTP服务器状态
	if s.server != nil {
		status["http_server"] = "running"
	} else {
		status["http_server"] = "not_initialized"
		status["service"] = "degraded"
	}

	// 检查Prometheus注册器状态
	if s.promReg != nil {
		status["prometheus"] = "registered"
	} else {
		status["prometheus"] = "not_registered"
		status["service"] = "degraded"
	}

	return status
}

// setLogLevel 设置日志级别
func (s *Server) setLogLevel(level string) error {
	logger.SetLogLevel(level)
	return nil
}

// validateConfig 验证配置的有效性
func (s *Server) validateConfig() error {
	if s.CommonConfig.Port <= 0 || s.CommonConfig.Port > 65535 {
		return fmt.Errorf("invalid port number: %d", s.CommonConfig.Port)
	}
	
	if s.CommonConfig.Address == "" {
		return fmt.Errorf("address cannot be empty")
	}
	
	if s.CommonConfig.MetricsPath == "" {
		s.CommonConfig.MetricsPath = "/metrics"
		logrus.Warn("MetricsPath is empty, using default: /metrics")
	}
	
	if !strings.HasPrefix(s.CommonConfig.MetricsPath, "/") {
		s.CommonConfig.MetricsPath = "/" + s.CommonConfig.MetricsPath
		logrus.Warnf("MetricsPath corrected to: %s", s.CommonConfig.MetricsPath)
	}
	
	return nil
}
