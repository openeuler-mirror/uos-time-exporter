// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package metrics

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v2"
)

type TimeConfig struct {
	ChronyConfig ChronyConfig `yaml:"chrony_config"`
	NTPConfig    NTPConfig    `yaml:"ntp_config"`
}

type ChronyConfig struct {
	ChronyAddress string `yaml:"chrony_address"`
	ChronyPort    int    `yaml:"chrony_port"`
}

func LoadConfig(filePath string) *TimeConfig {
	if strings.TrimSpace(filePath) == "" {
		log.Fatalf("empty yaml config path")
	}

	absFilePath, err := filepath.Abs(filePath)
	if err != nil {
		log.Fatalf("can't normalize yaml config path")
	}

	yamlContent, err := os.ReadFile(absFilePath)
	if err != nil {
		log.Fatalf("can't read yaml config: %v", err)
	}

	var configFile TimeConfig
	err = yaml.Unmarshal(yamlContent, &configFile)
	if err != nil {
		log.Fatalf("can't parse yaml config: %v", err)
	}

	return &configFile
}

// DefaultTimeConfig 默认配置
func DefaultTimeConfig() *TimeConfig {
	return &TimeConfig{
		NTPConfig: NTPConfig{
			NtpServer:          "pool.ntp.org",
			NtpProtocolVersion: 4,
			NtpServerIsLocal:   false,
			NtpIPTTL:           1,
		},
		ChronyConfig: ChronyConfig{
			ChronyAddress: "pool.ntp.org",
			ChronyPort:    323,
		},
	}
}
