// main.go
package main

import (
	"fmt"
	"os"
)

var (
	Name    = "time_exporter"
	Version = "1.0.0"
)

func main() {
	fmt.Printf("%s version %s\n", Name, Version)
	fmt.Println("Time Exporter for Prometheus - UOS Edition")

	// 暂时退出，后续版本将添加实际功能
	os.Exit(0)
}
