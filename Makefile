# SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
# SPDX-License-Identifier: MIT

# 项目信息
PROJECT_NAME := uos-exporter
NAME := time-exporter
VERSION := 1.0.0
BUILD_DIR := build
BIN_DIR := $(BUILD_DIR)/bin
SRC_DIR := .
MODULES_DIR := modules

# 编译选项
GO := go
GOFMT := gofmt
GO_BUILD_FLAGS ?= -trimpath
GO_LDFLAGS := -s -w -X main.Version=$(VERSION)

# 安装路径（支持自定义，默认为 /usr/local/bin）
PREFIX ?= /usr/local
INSTALL_BIN_DIR := $(PREFIX)/bin
INSTALL_UNIT_DIR := /usr/lib/systemd/system
INSTALL_CONFIG_DIR := /etc/$(PROJECT_NAME)

# 默认目标
all: build

# 创建构建目录
$(BIN_DIR):
	mkdir -p $(BIN_DIR)

# 构建主程序
build: $(BIN_DIR)
	@echo "Building $(NAME)..."
	$(GO) build $(GO_BUILD_FLAGS) -ldflags "$(GO_LDFLAGS)" -o $(BIN_DIR)/$(NAME) $(SRC_DIR)

# 代码格式化
fmt:
	@echo "Formatting Go sources..."
	@$(GOFMT) -w $$(find . -name '*.go' -not -path './vendor/*')

# 依赖管理（可选）
deps:
	@echo "Tidying go.mod/go.sum..."
	$(GO) mod tidy

# 运行测试
test:
	@echo "Running tests..."
	$(GO) test ./...

# 安装到指定路径
install: build
	@echo "Installing $(NAME) to $(DESTDIR)$(INSTALL_BIN_DIR)..."
	install -D -p -m 0755 $(BIN_DIR)/$(NAME) $(DESTDIR)$(INSTALL_BIN_DIR)/$(NAME)
	install -D -p -m 0644 $(SRC_DIR)/config/$(NAME).yaml $(DESTDIR)$(INSTALL_CONFIG_DIR)/$(NAME).yaml
	install -D -p -m 0644 $(SRC_DIR)/uos-$(NAME).service $(DESTDIR)$(INSTALL_UNIT_DIR)/uos-$(NAME).service

# 清理生成的文件
clean:
	@echo "Cleaning up..."
	$(GO) clean
	rm -rf $(BUILD_DIR)


# 提供帮助信息
help:
	@echo "Usage: make [target]"
	@echo "Available targets:"
	@echo "  all       - Build the project (default)"
	@echo "  build     - Compile the main program"
	@echo "  fmt       - Format Go source files"
	@echo "  deps      - Run go mod tidy"
	@echo "  test      - Run go test ./..."
	@echo "  install   - Install the binary to /usr/local/bin"
	@echo "  clean     - Remove generated files"
	@echo "  help      - Show this help message"

.PHONY: all build fmt deps test install clean help