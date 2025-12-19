# AI SDK

一个从零开始实现的 AI SDK，支持多种 AI 模型接入，并提供基于 SDK 的应用实现（如 Coding Agent）。

## 项目结构

```
.
├── sdk/              # SDK 核心实现
│   ├── client.go     # 客户端
│   ├── types.go      # 类型定义
│   └── provider.go   # 提供商接口
├── providers/        # 具体提供商实现
│   └── openai/       # OpenAI 实现示例
├── agents/           # Agent 实现
│   └── coding/       # Coding Agent
├── examples/         # 示例代码
└── tests/            # 测试
```

## 快速开始

```bash
go mod download
go build ./...
```
