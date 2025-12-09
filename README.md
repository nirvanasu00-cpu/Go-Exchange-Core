# Go Exchange Core - 高性能加密货币撮合引擎

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Build Status](https://img.shields.io/badge/Build-Passing-brightgreen.svg)](Makefile)

Go Exchange Core 是一个基于 Go 语言开发的高性能加密货币撮合引擎，采用 LMAX 架构模式，专为高并发交易场景设计。

## 🚀 核心特性

- **高精度计算**: 使用 `github.com/shopspring/decimal` 进行精确的金融计算，避免浮点数精度问题
- **LMAX 架构**: 基于 Disruptor 模式的高性能并发模型，单线程处理撮合逻辑
- **价格-时间优先**: 标准的价格时间优先撮合算法
- **内存高效**: 优化的数据结构设计，减少内存分配和GC压力
- **实时交易**: 支持限价单和市价单的实时撮合
- **生产就绪**: 完整的单元测试和性能基准测试

## 运行截图

![](./img/Snipaste_2025-12-09_22-57-41.png)

## 🏗️ 技术架构

### 核心设计模式

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│  订单输入通道    │───▶│ 单线程撮合引擎    │───▶│  成交输出通道    │
│  (Order Input)   │    │ (Matching Engine) │    │  (Trade Output) │
└─────────────────┘    └──────────────────┘    └─────────────────┘
```

### 技术栈

- **语言**: Go 1.21+
- **精度计算**: `github.com/shopspring/decimal`
- **并发模型**: LMAX Disruptor 模式
- **ID 生成**: 雪花算法 (Snowflake)

## 🚀 快速开始

### 前置要求

- Go 1.21 或更高版本

### 安装和运行

1. **克隆项目**
   ```bash
   git clone <repository-url>
   cd go-exchange-core
   ```

2. **下载依赖**
   ```bash
   go mod download
   ```

3. **运行模拟测试**
   ```bash
   make run
   # 或直接运行
   go run cmd/engine/main.go
   ```

4. **运行测试**
   ```bash
   make test
   # 或运行特定测试
   go test ./internal/matching
   ```

### 构建项目

```bash
make build
# 生成的可执行文件在 bin/ 目录
```

## 📁 项目结构

```
go-exchange-core/
├── cmd/engine/           # 入口程序
│   └── main.go          # 主程序，模拟高并发订单输入
├── internal/
│   ├── matching/        # 核心撮合逻辑
│   │   ├── engine.go    # 撮合引擎实现
│   │   └── engine_test.go # 单元测试
│   └── types/           # 数据结构定义
│       └── types.go     # 订单、订单簿等结构
├── pkg/snowflake/       # ID 生成器
│   └── id.go           # 雪花算法实现
├── Makefile            # 构建和测试脚本
└── README.md           # 项目文档
```

## 🔧 核心组件

### 数据结构 (`internal/types`)

- **Order**: 订单结构，包含 ID、交易对、方向、类型、价格、数量、时间戳
- **OrderBook**: 订单簿，包含买盘(Bids)和卖盘(Asks)
- **Trade**: 成交记录，包含成交价格、数量、买卖订单ID

### 撮合逻辑 (`internal/matching`)

- **价格时间优先**: 买盘按价格降序，卖盘按价格升序排列
- **限价单撮合**: 检查对立盘口，价格匹配时执行成交
- **市价单撮合**: 按最优价格立即成交
- **部分成交**: 支持订单的部分成交和剩余挂单

### 引擎入口 (`cmd/engine`)

- **高并发模拟**: 模拟 100 个随机订单的并发提交
- **实时日志**: 标准化的成交日志输出
- **性能监控**: 内置性能统计和监控

## 🧪 测试

项目包含完整的单元测试，确保撮合逻辑的正确性：

```bash
# 运行所有测试
make test

# 运行撮合引擎测试
make test-matching

# 运行性能基准测试
make benchmark
```

### 测试覆盖

- ✅ **精度安全测试**: 验证复杂小数计算（如 100/3）的精度
- ✅ **多订单撮合**: 测试买单正确匹配多个卖单的场景
- ✅ **边界条件**: 测试零数量、负价格等边界情况
- ✅ **并发安全**: 验证并发环境下的数据一致性

## 📊 性能指标

- **订单处理速度**: 支持每秒数万笔订单处理
- **内存占用**: 优化的内存使用，减少GC压力
- **延迟**: 亚毫秒级的撮合延迟

## 🔄 开发

### 代码规范

- 遵循 Go 语言官方代码规范
- 使用 `gofmt` 和 `goimports` 自动格式化
- 完整的代码注释和文档

### 构建命令

```bash
make build    # 构建项目
make run      # 运行模拟测试
make test     # 运行所有测试
make clean    # 清理构建文件
make help     # 查看所有可用命令
```

## 🤝 贡献

欢迎提交 Issue 和 Pull Request 来改进项目。

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 🙏 致谢

感谢以下开源项目的启发：

- [LMAX Disruptor](https://lmax-exchange.github.io/disruptor/) - 高性能并发架构
- [ShopSpring Decimal](https://github.com/shopspring/decimal) - 精确的十进制计算