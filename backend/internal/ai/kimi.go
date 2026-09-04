package ai

import (
	"fmt"
	"net/http"
)

// KimiProvider Kimi（月之暗面）API 适配器
// API 文档: https://platform.moonshot.cn/docs
type KimiProvider struct {
	config ProviderConfig
	client *http.Client
}

func (p *KimiProvider) Name() string       { return "kimi" }
func (p *KimiProvider) GetMaxTokens() int   { return p.config.MaxTokens }

func (p *KimiProvider) Chat(req ChatRequest) (*ChatResponse, error) {
	url := p.config.BaseURL
	if url == "" {
		url = "https://api.moonshot.cn/v1/chat/completions"
	} else {
		url += "/chat/completions"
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
	if reqBody.Temperature == 0 { reqBody.Temperature = 0.3 }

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
		return nil, fmt.Errorf("kimi chat: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("kimi: empty response")
	}

	return &ChatResponse{
		Content:      resp.Choices[0].Message.Content,
		FinishReason: resp.Choices[0].FinishReason,
		TokensUsed:   resp.Usage.TotalTokens,
		Model:       p.config.Model,
	}, nil
}
