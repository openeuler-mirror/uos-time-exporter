package metrics

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"
)

// Collector 收集器接口
type Collector interface {
	Update(ch chan<- prometheus.Metric) error
}

var (
	// 收集器工厂注册表
	factories      = make(map[string]func() (Collector, error))
	collectorState = make(map[string]*bool)
	factoryMutex   = sync.RWMutex{}
)

// registerCollector 注册收集器工厂
func registerCollector(name string, isDefaultEnabled bool, factory func() (Collector, error)) {
	factoryMutex.Lock()
	defer factoryMutex.Unlock()

	var helpDefaultState string
	if isDefaultEnabled {
		helpDefaultState = "enabled"
	} else {
		helpDefaultState = "disabled"
	}

	logrus.Debugf("Registering collector %s (default: %s)", name, helpDefaultState)
	factories[name] = factory
	collectorState[name] = &isDefaultEnabled
}

// TimeCollector 时间收集器结构
type TimeCollector struct {
	collectors map[string]Collector
}

// NewTimeCollector 创建新的时间收集器
func NewTimeCollector() *TimeCollector {
	factoryMutex.RLock()
	defer factoryMutex.RUnlock()

	collectors := make(map[string]Collector)

	for name, enabled := range collectorState {
		if enabled != nil && *enabled {
			factory, exists := factories[name]
			if !exists {
				logrus.Errorf("Collector factory for %s not found", name)
				continue
			}

			collector, err := factory()
			if err != nil {
				logrus.Errorf("Failed to create collector %s: %v", name, err)
				continue
			}

			collectors[name] = collector
			logrus.Infof("Enabled collector: %s", name)
		}
	}

	return &TimeCollector{collectors: collectors}
}

// Describe 实现prometheus.Collector接口
func (tc *TimeCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- scrapeDuration
	ch <- scrapeSuccess
}

// Collect 实现prometheus.Collector接口
func (tc *TimeCollector) Collect(ch chan<- prometheus.Metric) {
	wg := sync.WaitGroup{}
	wg.Add(len(tc.collectors))

	for name, collector := range tc.collectors {
		go func(name string, collector Collector) {
			defer wg.Done()
			execute(name, collector, ch)
		}(name, collector)
	}

	wg.Wait()
}

// execute 执行单个收集器
func execute(name string, c Collector, ch chan<- prometheus.Metric) {
	begin := time.Now()
	err := c.Update(ch)
	duration := time.Since(begin)
	var success float64

	if err != nil {
		logrus.Errorf("Collector %s failed after %fs: %s", name, duration.Seconds(), err)
		success = 0
	} else {
		logrus.Debugf("Collector %s succeeded after %fs", name, duration.Seconds())
		success = 1
	}

	ch <- prometheus.MustNewConstMetric(scrapeDuration, prometheus.GaugeValue, duration.Seconds(), name)
	ch <- prometheus.MustNewConstMetric(scrapeSuccess, prometheus.GaugeValue, success, name)
}
