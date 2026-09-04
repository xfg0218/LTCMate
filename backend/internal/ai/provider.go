package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Provider 统一 LLM 供应商接口
type Provider interface {
	// Chat 对话补全
	Chat(req ChatRequest) (*ChatResponse, error)

	// Name 供应商标识
	Name() string

	// MaxTokens 最大 token 限制
	GetMaxTokens() int
}

// ChatRequest 通用对话请求
type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature float64       `json:"temperature,omitempty"`
}

// ChatMessage 对话消息
type ChatMessage struct {
	Role    string `json:"role"` // system/user/assistant
	Content string `json:"content"`
}

// ChatResponse 通用对话响应
type ChatResponse struct {
	Content     string `json:"content"`
	FinishReason string `json:"finish_reason"`
	TokensUsed  int    `json:"tokens_used"`
	Model       string `json:"model"`
}

// ProviderConfig 供应商配置
type ProviderConfig struct {
	Name      string // deepseek/qwen/kimi/hunyuan
	APIKey    string
	BaseURL   string
	Model     string
	MaxTokens int
}

// NewProvider 根据配置创建供应商实例
func NewProvider(cfg ProviderConfig) (Provider, error) {
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 4096
	}
	if cfg.Model == "" {
		cfg.Model = cfg.defaultModel()
	}

	switch cfg.Name {
	case "deepseek":
		return &DeepSeekProvider{config: cfg, client: &http.Client{Timeout: 60 * time.Second}}, nil
	case "qwen":
		return &QwenProvider{config: cfg, client: &http.Client{Timeout: 60 * time.Second}}, nil
	case "kimi":
		return &KimiProvider{config: cfg, client: &http.Client{Timeout: 60 * time.Second}}, nil
	case "hunyuan":
		return &HunyuanProvider{config: cfg, client: &http.Client{Timeout: 60 * time.Second}}, nil
	default:
		return nil, fmt.Errorf("unsupported provider: %s", cfg.Name)
	}
}

func (cfg ProviderConfig) defaultModel() string {
	switch cfg.Name {
	case "deepseek":
		return "deepseek-chat"
	case "qwen":
		return "qwen-plus"
	case "kimi":
		return "moonshot-v1-8k"
	case "hunyuan":
		return "hunyuan-lite"
	}
	return ""
}

// ── 通用 HTTP 请求工具 ──

func doPost(url string, apiKey string, body interface{}, result interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("api error [%d]: %s", resp.StatusCode, string(respBody))
	}

	if err := json.Unmarshal(respBody, result); err != nil {
		return fmt.Errorf("unmarshal response: %w (body: %s)", err, string(respBody))
	}
	return nil
}
