// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package utils

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

// ValidateURI 验证URI格式是否正确
func ValidateURI(uri string) error {
	if uri == "" {
		return fmt.Errorf("URI cannot be empty")
	}

	// 解析URI
	parsedURL, err := url.Parse(uri)
	if err != nil {
		return fmt.Errorf("invalid URI format: %v", err)
	}

	// 检查协议
	if parsedURL.Scheme == "" {
		return fmt.Errorf("URI must include a scheme (http/https)")
	}

	// 检查支持的协议
	supportedSchemes := []string{"http", "https"}
	schemeValid := false
	for _, scheme := range supportedSchemes {
		if strings.ToLower(parsedURL.Scheme) == scheme {
			schemeValid = true
			break
		}
	}

	if !schemeValid {
		return fmt.Errorf("unsupported scheme: %s, supported schemes: %v",
			parsedURL.Scheme, supportedSchemes)
	}

	// 检查主机
	if parsedURL.Host == "" {
		return fmt.Errorf("URI must include a host")
	}

	return nil
}

// Contains 检查字符串切片中是否包含指定字符串
func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// StringPtr 返回字符串指针
func StringPtr(s string) *string {
	return &s
}

// FileExists 检查文件是否存在
func FileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}
