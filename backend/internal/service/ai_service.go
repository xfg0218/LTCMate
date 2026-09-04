package service

import (
	"errors"
	"fmt"
	"log"
	"sort"
	"time"

	"ltcmate/internal/ai"
	"ltcmate/internal/model"
	"ltcmate/internal/repository"
)

// ═══════════════════════════════════════════
// AI 服务层（增量3 S6：internal/ai 孤儿包首次业务接线）
// 统一入口：ActiveProvider 选取启用服务商 → Chat 调用并落 ai_tasks 审计。
// 无可用服务商或调用失败时返回 error，调用方负责降级为规则版。
// ═══════════════════════════════════════════

// AIService AI 能力服务
type AIService struct {
	repo *repository.Repository
}

// NewAIService 创建 AI 服务
func NewAIService(repo *repository.Repository) *AIService {
	return &AIService{repo: repo}
}

// ErrNoProvider 无可用 AI 服务商（调用方应降级为规则版）
var ErrNoProvider = errors.New("no active ai provider configured")

// ActiveProvider 选取当前可用的默认服务商：status=active，isDefault 优先，其次 priority 降序
func (s *AIService) ActiveProvider() (*model.AIProvider, error) {
	providers, err := s.repo.GetAIProviders()
	if err != nil {
		return nil, err
	}
	active := []model.AIProvider{}
	for _, p := range providers {
		if p.Status == "active" && p.APIKey != "" {
			active = append(active, p)
		}
	}
	if len(active) == 0 {
		return nil, ErrNoProvider
	}
	sort.Slice(active, func(i, j int) bool {
		if active[i].IsDefault != active[j].IsDefault {
			return active[i].IsDefault
		}
		return active[i].Priority > active[j].Priority
	})
	return &active[0], nil
}

// Chat 调用 LLM 并记录 ai_tasks 审计。taskType 取值：
// report_gen/bid_gen/contract_review/risk_predict/knowledge_qa 等。
func (s *AIService) Chat(taskType, title, systemPrompt, userPrompt, resourceID, resourceType, createdBy string) (string, error) {
	provider, err := s.ActiveProvider()
	if err != nil {
		return "", err
	}

	task := &model.AITask{
		ID:           fmt.Sprintf("aitask-%d", time.Now().UnixNano()),
		TaskType:     taskType,
		Title:        title,
		ProviderID:   provider.ID,
		Provider:     provider.Provider,
		Model:        provider.Model,
		SystemPromptText: systemPrompt,
		PromptText:   userPrompt,
		Status:       "processing",
		ResourceID:   resourceID,
		ResourceType: resourceType,
		CreatedBy:    createdBy,
		CreatedAt:    time.Now().Format(time.RFC3339),
	}
	_ = s.repo.CreateAITask(task)

	llm, err := ai.NewProvider(ai.ProviderConfig{
		Name:      provider.Provider,
		APIKey:    provider.APIKey,
		BaseURL:   provider.BaseURL,
		Model:     provider.Model,
		MaxTokens: provider.MaxTokens,
	})
	if err != nil {
		s.failTask(task, err.Error())
		return "", err
	}

	start := time.Now()
	messages := []ai.ChatMessage{}
	if systemPrompt != "" {
		messages = append(messages, ai.ChatMessage{Role: "system", Content: systemPrompt})
	}
	messages = append(messages, ai.ChatMessage{Role: "user", Content: userPrompt})

	resp, err := llm.Chat(ai.ChatRequest{
		Model:       provider.Model,
		Messages:    messages,
		MaxTokens:   provider.MaxTokens,
		Temperature: 0.4,
	})
	duration := int(time.Since(start).Milliseconds())
	if err != nil {
		s.failTask(task, err.Error())
		return "", err
	}

	s.repo.UpdateAITask(task.ID, map[string]interface{}{
		"status":       "completed",
		"output_data":  fmt.Sprintf(`{"content":%q}`, resp.Content),
		"tokens_used":  resp.TokensUsed,
		"duration_ms":  duration,
		"completed_at": time.Now().Format(time.RFC3339),
	})
	log.Printf("[AI] task %s completed: provider=%s tokens=%d duration=%dms", taskType, provider.Provider, resp.TokensUsed, duration)
	return resp.Content, nil
}

func (s *AIService) failTask(task *model.AITask, msg string) {
	if len(msg) > 1000 {
		msg = msg[:1000]
	}
	s.repo.UpdateAITask(task.ID, map[string]interface{}{
		"status":        "failed",
		"error_message": msg,
		"completed_at":  time.Now().Format(time.RFC3339),
	})
}
