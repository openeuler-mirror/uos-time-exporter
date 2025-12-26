// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"time_exporter/config"
	"time_exporter/internal/exporter"
	"time_exporter/internal/metrics"
	"time_exporter/pkg/logger"
	"time_exporter/pkg/ratelimit"
	"time_exporter/pkg/utils"

	"github.com/alecthomas/kingpin"
	"github.com/dustin/go-humanize"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v2"
)

var defaultSeverVersion = "1.0.0"

type Server struct {
	Name           string
	Version        string
	CommonConfig   exporter.Config
	promReg        *prometheus.Registry
	handlers       []HandlerFunc
	ExitSignal     chan struct{}
	Error          error
	callback       sync.Once
	ExporterConfig config.Settings
	server         *http.Server
	rateLimiter    *ratelimit.RateLimiter
	stopOnce       sync.Once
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
	}
	return s
}

func (s *Server) SetUp() error {
	defer func() {
		if s.Error != nil {
			logrus.Errorf("SetUp error: %v", s.Error)
		}
	}()
	// 1) Parse CLI once to get config path and override flags.
	err := s.parse()
	if err != nil {
		logrus.Errorf("Parsing command line arguments failed: %v", err)
		return err
	}
	// 2) Resolve effective configuration (defaults -> YAML -> CLI overrides).
	err = s.loadConfig()
	if err != nil {
		logrus.Errorf("Loading config file failed: %v", err)
		return err
	}
	err = s.setupLog()
	if err != nil {
		logrus.Errorf("SetUp error: %v", err)
		return err
	}
	if exporter.Configfile != nil {
		metrics.SetConfigPath(*exporter.Configfile)
	} else {
		metrics.SetConfigPath("")
	}
	if err := metrics.RegisterCollectors(); err != nil {
		logrus.Errorf("Register collectors failed: %v", err)
		return err
	}

	err = s.setupHttpServer()
	if err != nil {
		logrus.Errorf("SetUp error: %v", err)
		return err
	}
	return nil
}

func (s *Server) setupLog() error {
	size, err := humanize.ParseBytes(s.CommonConfig.Logging.MaxSize)
	if err != nil {
		logrus.Errorf("Parsing log size failed: %v", err)
		return err
	}
	logConfig := logger.NewConfig(s.CommonConfig.Logging.Level, s.CommonConfig.Logging.LogPath, int64(size), s.CommonConfig.Logging.MaxAge)
	logger.Init(logConfig)
	return nil
}

func (s *Server) healthzHandler(w http.ResponseWriter, r *http.Request) {
	// 构造健康检查响应
	type healthzResponse struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}
	response := healthzResponse{
		Status:  "ok",
		Message: fmt.Sprintf("%s is running normally.", s.getName()),
	}

	// 设置响应头为 JSON 格式
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store, max-age=0")

	// 使用缓存区编码 JSON 数据，避免部分写入问题
	buf := new(bytes.Buffer)
	if err := json.NewEncoder(buf).Encode(response); err != nil {
		// 记录详细的错误日志，包括请求上下文
		logrus.WithFields(logrus.Fields{
			"method": r.Method,
			"path":   r.URL.Path,
			"error":  err,
		}).Error("Failed to encode healthz response")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// 写入状态码并发送响应体
	w.WriteHeader(http.StatusOK)
	if _, err := buf.WriteTo(w); err != nil {
		// 记录写入失败的日志
		logrus.WithFields(logrus.Fields{
			"method": r.Method,
			"path":   r.URL.Path,
			"error":  err,
		}).Error("Failed to write healthz response to client")
	}
}

// 获取 Name 字段的线程安全方法
func (s *Server) getName() string {
	return s.Name
}

func (s *Server) setupHttpServer() error {
	exporter.RegisterPrometheus(s.promReg)
	mux := http.NewServeMux()

	// 注注册健康检查接口
	mux.HandleFunc("/healthz", s.healthzHandler)

	// 原有的路由注册逻辑
	mux.Handle(s.CommonConfig.MetricsPath, s)
	if *UseRatelimit {
		rl, err := ratelimit.NewRateLimiter(*rateLimitInterval, *rateLimitSize)
		if err != nil {
			logrus.Errorf("ratelimit middleware init error: %v", err)
		} else {
			if s.rateLimiter != nil {
				s.rateLimiter.Stop()
			}
			s.rateLimiter = rl
			s.Use(Ratelimit(rl))
		}
	}
	addr := fmt.Sprintf("%s:%d", s.CommonConfig.Address, s.CommonConfig.Port)
	schema := "http"
	fmt.Fprintf(os.Stdout, "Listening and serving %s on [%s://%s]\n", s.Name, schema, addr)
	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	landConfig := LandingPageConfig{
		Name:    s.Name,
		Version: s.Version,
		Links: []LandingPageLinks{
			{
				Text:    "Metrics",
				Address: s.CommonConfig.MetricsPath,
			},
			{
				Text:    "Health Check",
				Address: "/healthz",
			},
		},
	}
	landPage, err := NewLandingPage(landConfig)
	if err != nil {
		logrus.Errorf("Failed to create landing page: %v", err)
		return err
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		landPage.ServeHTTP(w, r)
	})
	favicon := NewFavicon()
	mux.Handle("/favicon.ico", favicon)
	s.server = server
	logrus.Infof("Server is running on %s", addr)
	return nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	req := s.createRequest(w, r)
	for _, handler := range s.handlers {
		handler(req)
		if req.Error != nil {
			return
		}
	}
	promhttp.HandlerFor(s.promReg, promhttp.HandlerOpts{}).ServeHTTP(w, r)
}

func (s *Server) Use(handlerFuncs ...HandlerFunc) {
	s.handlers = append(s.handlers, handlerFuncs...)
}

func (s *Server) createRequest(w http.ResponseWriter, r *http.Request) *Request {
	req := NewRequest(w, r)
	req.handlers = s.handlers
	return req
}

func (s *Server) Run() error {
	logrus.Infof("%s sucessfully setup. SetUp running.", s.Name)

	logrus.Infof("Runing  %s", s.Name)
	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logrus.Errorf("ListenAndServe Error: %s\n", err)
		return err
	}
	return nil
}

func (s *Server) PrintVersion() {
	logrus.Infof("%s version: %s", s.getName(), s.Version)
}

func (s *Server) Stop() {
	s.stopOnce.Do(func() {
		logrus.Info("Stopping Server")
		logger.LogOutput("Shutting down server...")
		if s.rateLimiter != nil {
			s.rateLimiter.Stop()
			s.rateLimiter = nil
		}

		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()

		if s.server == nil {
			return
		}

		if err := s.server.Shutdown(ctx); err != nil {
			if ctx.Err() == context.DeadlineExceeded {
				logrus.Warn("Server shutdown timed out")
			} else {
				logrus.Errorf("Server Shutdown Error: %s", err)
			}
		} else {
			logrus.Info("Server gracefully stopped")
		}
	})
}

func (s *Server) Exit() {
	s.callback.Do(func() {
		close(s.ExitSignal)
	})
}

func (s *Server) parse() error {
	kingpin.Parse()
	return nil
}

func (s *Server) loadConfig() error {
	// Defaults first.
	s.CommonConfig = exporter.DefaultConfig
	s.ExporterConfig = config.DefaultSettings

	configPath := ""
	if exporter.Configfile != nil {
		configPath = strings.TrimSpace(*exporter.Configfile)
	}

	if configPath == "" {
		logrus.Warn("empty config path, using default config")
	} else {
		content, err := os.ReadFile(configPath)
		if err != nil {
			logrus.Warnf("Failed to read config file: %v", err)
			logrus.Info("Use default config")
		} else {
			// Unmarshal common/server fields; unknown YAML fields are ignored.
			if err := yaml.Unmarshal(content, &s.CommonConfig); err != nil {
				logrus.Warnf("Failed to parse common config file: %v", err)
				logrus.Info("Use default common config")
				s.CommonConfig = exporter.DefaultConfig
			}
			// Unmarshal exporter settings fields; unknown YAML fields are ignored.
			if err := yaml.Unmarshal(content, &s.ExporterConfig); err != nil {
				logrus.Warnf("Failed to parse exporter settings from config file: %v", err)
				logrus.Info("Use default exporter settings")
				s.ExporterConfig = config.DefaultSettings
			}
			logrus.Infof("Loaded config file from: %s", configPath)
		}
	}

	// CLI overrides (after Parse).
	if config.ScrapeUrl != nil {
		trimmed := strings.TrimSpace(*config.ScrapeUrl)
		if trimmed != "" {
			logrus.Info("Using command-line parameters to override configuration parameters")
			s.ExporterConfig.ScrapeUri = trimmed
		}
	}
	if config.Insecure != nil && *config.Insecure {
		s.ExporterConfig.Insecure = true
	}

	// Normalize + validate resolved settings.
	s.ExporterConfig.ScrapeUri = strings.TrimSpace(s.ExporterConfig.ScrapeUri)
	if s.ExporterConfig.ScrapeUri == "" {
		s.ExporterConfig.ScrapeUri = config.DefaultSettings.ScrapeUri
	} else if err := utils.ValidateURI(s.ExporterConfig.ScrapeUri); err != nil {
		logrus.Warnf("Invalid scrape uri: %s", err)
		logrus.Warnf("Use default scrape uri: %s", config.DefaultSettings.ScrapeUri)
		s.ExporterConfig.ScrapeUri = config.DefaultSettings.ScrapeUri
	}

	// Normalize + validate common/server config.
	s.CommonConfig.Address = strings.TrimSpace(s.CommonConfig.Address)
	if s.CommonConfig.Port <= 0 || s.CommonConfig.Port > 65535 {
		logrus.Warnf("Invalid port %d, use default port %d", s.CommonConfig.Port, exporter.DefaultConfig.Port)
		s.CommonConfig.Port = exporter.DefaultConfig.Port
	}
	s.CommonConfig.MetricsPath = strings.TrimSpace(s.CommonConfig.MetricsPath)
	if s.CommonConfig.MetricsPath == "" {
		s.CommonConfig.MetricsPath = exporter.DefaultConfig.MetricsPath
	}
	if !strings.HasPrefix(s.CommonConfig.MetricsPath, "/") {
		logrus.Warnf("Invalid metricsPath %q, use default %q", s.CommonConfig.MetricsPath, exporter.DefaultConfig.MetricsPath)
		s.CommonConfig.MetricsPath = exporter.DefaultConfig.MetricsPath
	}
	if s.ExporterConfig.Insecure {
		logrus.Warn("Insecure mode enabled, this is not recommended for production use.")
	}

	logrus.Infof("Effective scrape uri: %s", s.ExporterConfig.ScrapeUri)
	logrus.Infof("Effective insecure mode: %t", s.ExporterConfig.Insecure)
	return nil
}
