// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package exporter

import (
	"os"
	"time"
	"time_exporter/pkg/logger"
	"time_exporter/pkg/utils"

	"github.com/alecthomas/kingpin"
	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v2"
)

var (
	Configfile    *string
	DefaultConfig = Config{
		Logging: logger.Config{
			Level:   "debug",
			LogPath: "/var/log/exporter.log",
			MaxSize: "10MB",
			MaxAge:  time.Hour * 24 * 7,
		},
		Address:     "127.0.0.1",
		Port:        8080,
		MetricsPath: "/metrics",
	}
)

func init() {
	kingpin.HelpFlag.Short('h')
	Configfile = kingpin.Flag("config", "Configuration file").
		Short('c').
		Default("/etc/uos-exporter/time-exporter.yaml").
		String()
}

type Config struct {
	// Logging is the new structured logger configuration.
	Logging     logger.Config `yaml:"log"`
	// Log is kept for backward compatibility with code that expects a simple LogConfig.
	Log         LogConfig     `yaml:"-"`
	Address     string        `yaml:"address"`
	Port        int           `yaml:"port"`
	MetricsPath string        `yaml:"metricsPath"`
}

// LogConfig preserves the simple previous shape used across the codebase.
type LogConfig struct {
	Level string `yaml:"level"`
}

func Unpack(config interface{}) error {
	if !utils.FileExists(*Configfile) {
		logrus.Errorf("%s file not found", *Configfile)
		logrus.Debug("Use default config")
	} else {
		file, err := os.Open(*Configfile)
		if err != nil {
			logrus.Error("Failed to open config file: ", err)
			return err
		}
		err = yaml.NewDecoder(file).Decode(config)
		if err != nil {
			return err
		}
		// Backwards compatibility: if the target is exporter.Config, mirror Logging.Level to Log.Level
		if cfg, ok := config.(*Config); ok {
			if cfg.Log.Level == "" && cfg.Logging.Level != "" {
				cfg.Log.Level = cfg.Logging.Level
			}
		}
	}
	return nil
}
