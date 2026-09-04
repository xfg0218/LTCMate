package ai

import (
	"fmt"
	"net/http"
)

// HunyuanProvider 腾讯混元 API 适配器
// API 文档: https://cloud.tencent.com/document/product/1729
type HunyuanProvider struct {
	config ProviderConfig
	client *http.Client
}

func (p *HunyuanProvider) Name() string       { return "hunyuan" }
func (p *HunyuanProvider) GetMaxTokens() int   { return p.config.MaxTokens }

func (p *HunyuanProvider) Chat(req ChatRequest) (*ChatResponse, error) {
	url := p.config.BaseURL
	if url == "" {
		url = "https://hunyuan.tencentcloudapi.com"
	}
	url += "/"

	var reqBody struct {
		Model       string        `json:"Model"`
		Messages    []ChatMessage `json:"Messages"`
		TopP        float64       `json:"TopP,omitempty"`
		Temperature float64       `json:"Temperature,omitempty"`
	}
	reqBody.Model = p.config.Model
	reqBody.Messages = req.Messages
	reqBody.Temperature = req.Temperature
	if reqBody.Temperature == 0 { reqBody.Temperature = 0.8 }

	var resp struct {
		Response struct {
			Choices []struct {
				Message      ChatMessage `json:"Message"`
				FinishReason string      `json:"FinishReason"`
			} `json:"Choices"`
			Usage struct {
				TotalTokens int `json:"TotalTokens"`
			} `json:"Usage"`
		} `json:"Response"`
	}

	if err := doPost(url, p.config.APIKey, reqBody, &resp); err != nil {
		return nil, fmt.Errorf("hunyuan chat: %w", err)
	}

	if len(resp.Response.Choices) == 0 {
		return nil, fmt.Errorf("hunyuan: empty response")
	}

	return &ChatResponse{
		Content:      resp.Response.Choices[0].Message.Content,
		FinishReason: resp.Response.Choices[0].FinishReason,
		TokensUsed:   resp.Response.Usage.TotalTokens,
		Model:       p.config.Model,
	}, nil
}
