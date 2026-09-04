package ai

import (
	"fmt"
	"net/http"
)

// QwenProvider 阿里通义千问 API 适配器（百炼平台）
// API 文档: https://help.aliyun.com/zh/model-studio
type QwenProvider struct {
	config ProviderConfig
	client *http.Client
}

func (p *QwenProvider) Name() string       { return "qwen" }
func (p *QwenProvider) GetMaxTokens() int   { return p.config.MaxTokens }

func (p *QwenProvider) Chat(req ChatRequest) (*ChatResponse, error) {
	url := p.config.BaseURL
	if url == "" {
		url = "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions"
	}

	var reqBody struct {
		Model       string        `json:"model"`
		Messages    []ChatMessage `json:"messages"`
		MaxTokens   int           `json:"max_tokens,omitempty"`
		Temperature float64       `json:"temperature,omitempty"`
	}
	reqBody.Model = p.config.Model
	reqBody.Messages = req.Messages
	reqBody.MaxTokens = req.MaxTokens
	reqBody.Temperature = req.Temperature
	if reqBody.Temperature == 0 { reqBody.Temperature = 0.7 }

	var resp struct {
		Choices []struct {
			Message      ChatMessage `json:"message"`
			FinishReason string      `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			TotalTokens int `json:"total_tokens"`
		} `json:"usage"`
	}

	if err := doPost(url, p.config.APIKey, reqBody, &resp); err != nil {
		return nil, fmt.Errorf("qwen chat: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("qwen: empty response")
	}

	return &ChatResponse{
		Content:      resp.Choices[0].Message.Content,
		FinishReason: resp.Choices[0].FinishReason,
		TokensUsed:   resp.Usage.TotalTokens,
		Model:       p.config.Model,
	}, nil
}
