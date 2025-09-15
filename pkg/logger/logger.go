// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package logger

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

// Config holds logging related configuration used elsewhere in the project.
type Config struct {
	Level   string        `yaml:"level"`
	LogPath string        `yaml:"logPath"`
	MaxSize string        `yaml:"maxSize"` // e.g. "10MB"
	MaxAge  time.Duration `yaml:"maxAge"`
}

// InitDefaultLog 初始化默认日志（控制台，info级别）
func InitDefaultLog() {
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})
	logrus.SetLevel(logrus.InfoLevel)
	logrus.Info("Logger initialized successfully")
}

// SetLogLevel 设置日志级别
func SetLogLevel(level string) {
	switch strings.ToLower(level) {
	case "debug":
		logrus.SetLevel(logrus.DebugLevel)
	case "info":
		logrus.SetLevel(logrus.InfoLevel)
	case "warn", "warning":
		logrus.SetLevel(logrus.WarnLevel)
	case "error":
		logrus.SetLevel(logrus.ErrorLevel)
	default:
		logrus.SetLevel(logrus.InfoLevel)
	}
}

// InitWithConfig initializes logging according to provided Config.
// If LogPath is set, it attempts to create a FileRotator and set it as output.
func InitWithConfig(cfg Config) {
	// formatter
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})

	// level
	SetLogLevel(cfg.Level)

	// optional file output
	if cfg.LogPath != "" {
		// try to parse max size like "10MB" (fallback to 10MB)
		size := int64(10 * 1024 * 1024)
		if cfg.MaxSize != "" {
			s := strings.ToUpper(strings.TrimSpace(cfg.MaxSize))
			if strings.HasSuffix(s, "MB") {
				v, err := strconv.ParseInt(strings.TrimSuffix(s, "MB"), 10, 64)
				if err == nil {
					size = v * 1024 * 1024
				}
			} else if strings.HasSuffix(s, "KB") {
				v, err := strconv.ParseInt(strings.TrimSuffix(s, "KB"), 10, 64)
				if err == nil {
					size = v * 1024
				}
			} else {
				v, err := strconv.ParseInt(s, 10, 64)
				if err == nil {
					size = v
				}
			}
		}

		// create rotator lazily to avoid a hard dependency here; ignore errors and fall back to stdout
		fr := NewFileRotator(cfg.LogPath, size, cfg.MaxAge)
		if fr != nil {
			// set logrus output to file rotator
			logrus.SetOutput(fr)
		}
	} else {
		// default to stdout
		logrus.SetOutput(os.Stdout)
	}

	logrus.Info("Logger initialized with provided config")
}
