package coding

import (
	"context"

	"github.com/Lewin671/ai-sdk-go/sdk"
)

// Agent Coding Agent 实现
type Agent struct {
	client *sdk.Client
	model  string
}

// NewAgent 创建 Coding Agent
func NewAgent(client *sdk.Client, model string) *Agent {
	return &Agent{
		client: client,
		model:  model,
	}
}

// GenerateCode 生成代码
func (a *Agent) GenerateCode(ctx context.Context, prompt string) (string, error) {
	req := &sdk.ChatRequest{
		Model: a.model,
		Messages: []sdk.Message{
			{
				Role:    "system",
				Content: "You are an expert programmer. Generate clean, well-documented code.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	resp, err := a.client.Chat(ctx, req)
	if err != nil {
		return "", err
	}

	return resp.Content, nil
}

// ReviewCode 代码审查
func (a *Agent) ReviewCode(ctx context.Context, code string) (string, error) {
	req := &sdk.ChatRequest{
		Model: a.model,
		Messages: []sdk.Message{
			{
				Role:    "system",
				Content: "You are an expert code reviewer. Provide constructive feedback.",
			},
			{
				Role:    "user",
				Content: "Please review this code:\n" + code,
			},
		},
	}

	resp, err := a.client.Chat(ctx, req)
	if err != nil {
		return "", err
	}

	return resp.Content, nil
}
