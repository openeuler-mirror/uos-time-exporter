package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

const namespace = "time"

// MetricDesc 指标描述结构
type MetricDesc struct {
	Desc      *prometheus.Desc
	Type      prometheus.ValueType
	Value     float64
	LabelKeys []string
}

// 基础指标定义
var (
	// 收集器相关指标
	scrapeDuration = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "scrape", "collector_duration_seconds"),
		"Duration of the scrape",
		[]string{"collector"},
		nil,
	)
	scrapeSuccess = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "scrape", "collector_success"),
		"Success of the scrape",
		[]string{"collector"},
		nil,
	)
)
