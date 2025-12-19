package sdk

import "context"

// Client AI SDK 客户端
type Client struct {
	provider Provider
}

// NewClient 创建新的 SDK 客户端
func NewClient(provider Provider) *Client {
	return &Client{
		provider: provider,
	}
}

// Chat 发送聊天请求
func (c *Client) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	return c.provider.Chat(ctx, req)
}

// ChatStream 流式聊天
func (c *Client) ChatStream(ctx context.Context, req *ChatRequest, callback func(*StreamChunk) error) error {
	return c.provider.ChatStream(ctx, req, callback)
}

// GetModel 获取模型信息
func (c *Client) GetModel(ctx context.Context, modelName string) (interface{}, error) {
	return c.provider.GetModel(ctx, modelName)
}
