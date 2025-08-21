// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
	"time_exporter/pkg/utils"
)

var (
	defaultMaxFiles = 5
)

type FileRotator struct {
	basePath  string
	maxSize   int64
	maxAge    time.Duration
	current   *os.File
	size      int64
	startTime time.Time
	keepFiles int
}

func NewFileRotator(basePath string, maxSize int64, maxAge time.Duration) *FileRotator {
	dir := filepath.Dir(basePath)
	_, err := os.Stat(dir)
	if os.IsNotExist(err) {
		os.MkdirAll(dir, 0755)
	}
	return &FileRotator{
		basePath:  basePath,
		maxSize:   maxSize,
		maxAge:    maxAge,
		keepFiles: defaultMaxFiles,
	}
}

func (fr *FileRotator) Write(p []byte) (n int, err error) {
	err = fr.setupCurrent()
	if err != nil {
		return 0, err
	}
	if fr.shouldRotate() {
		err = fr.rotate()
		if err != nil {
			return 0, err
		}
	}
	n, err = fr.current.Write(p)
	if err != nil {
		return n, err
	}
	fr.size += int64(n)
	return n, nil
}

func (fr *FileRotator) setupCurrent() error {
	if fr.current != nil {
		return nil
	}

	file, err := os.OpenFile(fr.basePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return err
	}

	fr.current = file
	fr.size = info.Size()
	fr.startTime = time.Now()
	return nil
}

func (fr *FileRotator) shouldRotate() bool {
	if fr.maxSize > 0 && fr.size >= fr.maxSize {
		return true
	}
	if fr.maxAge > 0 && time.Since(fr.startTime) >= fr.maxAge {
		return true
	}
	return false
}

func (fr *FileRotator) rotate() error {
	if fr.current != nil {
		fr.current.Close()
		fr.current = nil
	}

	// 生成轮转文件名
	timestamp := time.Now().Format("20060102-150405")
	rotatedPath := fmt.Sprintf("%s.%s", fr.basePath, timestamp)

	// 移动当前文件
	if utils.FileExists(fr.basePath) {
		err := os.Rename(fr.basePath, rotatedPath)
		if err != nil {
			return err
		}
	}

	// 清理旧文件
	fr.cleanup()

	// 重置状态
	fr.size = 0
	fr.startTime = time.Now()

	return fr.setupCurrent()
}

func (fr *FileRotator) cleanup() {
	// 简化版清理，实际应该根据keepFiles数量清理
	// 这里暂时不实现复杂的清理逻辑
}

func (fr *FileRotator) Close() error {
	if fr.current != nil {
		return fr.current.Close()
	}
	return nil
}
