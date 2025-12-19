package openai

import (
	"context"

	"github.com/Lewin671/ai-sdk-go/sdk"
)

// Client OpenAI 提供商客户端
type Client struct {
	apiKey  string
	baseURL string
}

// NewClient 创建 OpenAI 客户端
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:  apiKey,
		baseURL: "https://api.openai.com/v1",
	}
}

// Chat 实现 Provider 接口
func (c *Client) Chat(ctx context.Context, req *sdk.ChatRequest) (*sdk.ChatResponse, error) {
	// TODO: 实现 OpenAI API 调用
	return nil, nil
}

// ChatStream 实现 Provider 接口
func (c *Client) ChatStream(ctx context.Context, req *sdk.ChatRequest, callback func(*sdk.StreamChunk) error) error {
	// TODO: 实现流式 API 调用
	return nil
}

// GetModel 实现 Provider 接口
func (c *Client) GetModel(ctx context.Context, modelName string) (interface{}, error) {
	// TODO: 实现获取模型信息
	return nil, nil
}
