// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package metrics

import (
	"os/exec"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"
)

const (
	chronysubsystem = "chrony"
)

type ChronyCollector struct {
	config  ChronyConfig
	metrics map[string]*MetricDesc
}

func NewChronyCollector(cfg *ChronyConfig) *ChronyCollector {
	return &ChronyCollector{
		config: *cfg,
		metrics: map[string]*MetricDesc{
			"tracking_stratum": {
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, chronysubsystem, "tracking_stratum"),
					"Chrony tracking stratum",
					nil,
					nil,
				),
				Type: prometheus.GaugeValue,
			},
			"tracking_offset": {
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, chronysubsystem, "tracking_offset_seconds"),
					"Chrony tracking offset in seconds",
					nil,
					nil,
				),
				Type: prometheus.GaugeValue,
			},
			"tracking_frequency": {
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, chronysubsystem, "tracking_frequency_ppm"),
					"Chrony tracking frequency adjustment in ppm",
					nil,
					nil,
				),
				Type: prometheus.GaugeValue,
			},
			"tracking_root_delay": {
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, chronysubsystem, "tracking_root_delay_seconds"),
					"Chrony tracking root delay in seconds",
					nil,
					nil,
				),
				Type: prometheus.GaugeValue,
			},
			"sync_status": {
				Desc: prometheus.NewDesc(
					prometheus.BuildFQName(namespace, chronysubsystem, "sync_status"),
					"Chrony synchronization status (1=synchronized, 0=not synchronized)",
					nil,
					nil,
				),
				Type: prometheus.GaugeValue,
			},
		},
	}
}

func (c *ChronyCollector) Update(ch chan<- prometheus.Metric) error {
	// 检查chronyc是否可用
	if !c.isChronyAvailable() {
		logrus.Debug("Chrony is not available, skipping collection")
		return ErrNoData
	}

	// 执行chronyc tracking命令
	output, err := c.execChronyc("tracking")
	if err != nil {
		logrus.Errorf("Failed to execute chronyc tracking: %v", err)
		return err
	}

	// 解析输出
	metrics, err := c.parseTrackingOutput(output)
	if err != nil {
		logrus.Errorf("Failed to parse chrony tracking output: %v", err)
		return err
	}

	// 发送指标
	ch <- prometheus.MustNewConstMetric(
		c.metrics["tracking_stratum"].Desc,
		c.metrics["tracking_stratum"].Type,
		float64(metrics.Stratum),
	)

	ch <- prometheus.MustNewConstMetric(
		c.metrics["tracking_offset"].Desc,
		c.metrics["tracking_offset"].Type,
		metrics.Offset,
	)

	ch <- prometheus.MustNewConstMetric(
		c.metrics["tracking_frequency"].Desc,
		c.metrics["tracking_frequency"].Type,
		metrics.Frequency,
	)

	ch <- prometheus.MustNewConstMetric(
		c.metrics["tracking_root_delay"].Desc,
		c.metrics["tracking_root_delay"].Type,
		metrics.RootDelay,
	)

	// 同步状态：如果stratum < 16则认为已同步
	var syncStatus float64
	if metrics.Stratum < 16 {
		syncStatus = 1
	}
	ch <- prometheus.MustNewConstMetric(
		c.metrics["sync_status"].Desc,
		c.metrics["sync_status"].Type,
		syncStatus,
	)

	return nil
}

type chronyTrackingMetrics struct {
	Stratum   int
	Offset    float64
	Frequency float64
	RootDelay float64
}

func (c *ChronyCollector) isChronyAvailable() bool {
	_, err := exec.LookPath("chronyc")
	return err == nil
}

func (c *ChronyCollector) execChronyc(command string) (string, error) {
	cmd := exec.Command("chronyc", "-c", command)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

func (c *ChronyCollector) parseTrackingOutput(output string) (*chronyTrackingMetrics, error) {
	// chronyc -c tracking 输出格式（逗号分隔）：
	// RefID,IP addr,Stratum,Ref time,System time,Last offset,RMS offset,Frequency,Residual freq,Skew,Root delay,Root dispersion,Update interval,Leap status
	
	fields := strings.Split(strings.TrimSpace(output), ",")
	if len(fields) < 12 {
		return nil, ErrNoData
	}

	metrics := &chronyTrackingMetrics{}
	
	// Stratum (第3个字段，索引2)
	if stratum, err := strconv.Atoi(strings.TrimSpace(fields[2])); err == nil {
		metrics.Stratum = stratum
	}

	// Last offset (第6个字段，索引5)
	if offset, err := strconv.ParseFloat(strings.TrimSpace(fields[5]), 64); err == nil {
		metrics.Offset = offset
	}

	// Frequency (第8个字段，索引7)
	if freq, err := strconv.ParseFloat(strings.TrimSpace(fields[7]), 64); err == nil {
		metrics.Frequency = freq
	}

	// Root delay (第11个字段，索引10)
	if rootDelay, err := strconv.ParseFloat(strings.TrimSpace(fields[10]), 64); err == nil {
		metrics.RootDelay = rootDelay
	}

	return metrics, nil
}
