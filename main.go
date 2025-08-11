// main.go
package main

import (
	"fmt"
	"os"

	"time_exporter/pkg/logger"

	"github.com/sirupsen/logrus"
)

var (
	Name    = "time_exporter"
	Version = "1.0.0"
)

func main() {
	// 初始化日志系统
	logger.InitDefaultLog()

	logrus.Infof("Starting %s version %s", Name, Version)
	fmt.Printf("%s version %s\n", Name, Version)
	fmt.Println("Time Exporter for Prometheus - UOS Edition")

	logrus.Info("Time exporter initialized successfully")

	// 暂时退出，后续版本将添加实际功能
	logrus.Info("Exiting...")
	os.Exit(0)
}
