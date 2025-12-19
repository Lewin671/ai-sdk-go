package sdk

import "context"

// Provider 定义 AI 提供商接口
type Provider interface {
	// Chat 发送聊天请求
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)

	// ChatStream 流式聊天
	ChatStream(ctx context.Context, req *ChatRequest, callback func(*StreamChunk) error) error

	// GetModel 获取模型信息
	GetModel(ctx context.Context, modelName string) (interface{}, error)
}
