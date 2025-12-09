# Go Exchange Core - 加密货币匹配引擎
# Makefile for building, testing, and running the matching engine

# Go 相关配置
GO := go
GO_VERSION := 1.24.5
MODULE_NAME := github.com/nirvanasu00-cpu/go-exchange-core

# 构建目标
BINARY_NAME := exchange-engine
BUILD_DIR := ./bin

# 测试配置
TEST_FLAGS := -v -race -cover
BENCH_FLAGS := -bench=. -benchmem

# 默认目标
.PHONY: all
all: build test

# 检查Go版本
.PHONY: check-go
check-go:
	@echo "检查Go版本..."
	@$(GO) version | grep -q "go$(GO_VERSION)" || (echo "需要Go版本 $(GO_VERSION)"; exit 1)

# 下载依赖
.PHONY: deps
deps: check-go
	@echo "下载依赖..."
	$(GO) mod download
	$(GO) mod tidy

# 构建项目
.PHONY: build
build: deps
	@echo "构建项目..."
	mkdir -p $(BUILD_DIR)
	$(GO) build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/engine
	@echo "构建完成: $(BUILD_DIR)/$(BINARY_NAME)"

# 运行项目
.PHONY: run
run: build
	@echo "运行匹配引擎..."
	$(BUILD_DIR)/$(BINARY_NAME)

# 直接运行（不构建）
.PHONY: run-direct
run-direct:
	@echo "直接运行匹配引擎..."
	$(GO) run ./cmd/engine

# 运行测试
.PHONY: test
test: deps
	@echo "运行单元测试..."
	$(GO) test $(TEST_FLAGS) ./internal/matching
	$(GO) test $(TEST_FLAGS) ./internal/types
	$(GO) test $(TEST_FLAGS) ./pkg/snowflake

# 运行特定测试
.PHONY: test-matching
test-matching: deps
	@echo "运行匹配引擎测试..."
	$(GO) test $(TEST_FLAGS) ./internal/matching

# 运行精度安全测试
.PHONY: test-precision
test-precision: deps
	@echo "运行精度安全测试..."
	$(GO) test -v -run TestPrecisionSafety ./internal/matching

# 运行性能基准测试
.PHONY: bench
bench: deps
	@echo "运行性能基准测试..."
	$(GO) test $(BENCH_FLAGS) ./internal/matching

# 代码格式化
.PHONY: fmt
fmt:
	@echo "格式化代码..."
	$(GO) fmt ./...

# 代码检查
.PHONY: lint
lint: deps
	@echo "检查代码质量..."
	$(GO) vet ./...
	$(GO) mod verify

# 清理构建文件
.PHONY: clean
clean:
	@echo "清理构建文件..."
	rm -rf $(BUILD_DIR)
	$(GO) clean

# 安装开发工具
.PHONY: install-tools
install-tools:
	@echo "安装开发工具..."
	# 安装静态分析工具（可选）
	# go install golang.org/x/tools/cmd/goimports@latest
	# go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# 显示项目信息
.PHONY: info
info:
	@echo "=== Go Exchange Core 项目信息 ==="
	@echo "模块名称: $(MODULE_NAME)"
	@echo "Go 版本: $(GO_VERSION)"
	@echo "二进制文件: $(BUILD_DIR)/$(BINARY_NAME)"
	@echo ""
	@echo "可用命令:"
	@echo "  make build     - 构建项目"
	@echo "  make run       - 运行项目"
	@echo "  make test      - 运行所有测试"
	@echo "  make bench     - 运行性能测试"
	@echo "  make fmt       - 格式化代码"
	@echo "  make lint      - 代码检查"
	@echo "  make clean     - 清理构建文件"

# 开发环境快速启动
.PHONY: dev
dev: fmt lint test build
	@echo "开发环境准备完成!"

# 生产环境构建（优化版本）
.PHONY: release
release: deps
	@echo "构建生产版本..."
	mkdir -p $(BUILD_DIR)
	$(GO) build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME)-release ./cmd/engine
	@echo "生产版本构建完成: $(BUILD_DIR)/$(BINARY_NAME)-release"

# 帮助信息
.PHONY: help
help:
	@echo "Go Exchange Core - 加密货币匹配引擎"
	@echo ""
	@echo "使用方法:"
	@echo "  make [target]"
	@echo ""
	@echo "目标:"
	@echo "  all          构建并测试项目（默认）"
	@echo "  build        构建项目"
	@echo "  run          构建并运行项目"
	@echo "  run-direct   直接运行项目（不构建）"
	@echo "  test         运行所有测试"
	@echo "  test-precision 运行精度安全测试"
	@echo "  bench        运行性能基准测试"
	@echo "  fmt          格式化代码"
	@echo "  lint         代码检查"
	@echo "  clean        清理构建文件"
	@echo "  release      构建生产版本"
	@echo "  info         显示项目信息"
	@echo "  help         显示此帮助信息"
	@echo ""
	@echo "示例:"
	@echo "  make run-direct    # 快速运行测试"
	@echo "  make test-precision # 测试精度安全性"
	@echo "  make bench         # 测试性能"