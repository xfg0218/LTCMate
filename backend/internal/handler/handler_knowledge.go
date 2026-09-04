package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/internal/service"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// Sprint12 AI Agent2：AI 智能知识问答
// L1 规则版（关键词搜索返回相关文章）+ L2 AI 增强（基于知识库上下文回答）
// ═══════════════════════════════════════════

// AIKnowledgeQA AI 知识问答（POST /ai/knowledge-qa）
func (h *Handler) AIKnowledgeQA(c *gin.Context) {
	var req struct {
		Question string `json:"question" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "请提供问题")
		return
	}

	user := c.MustGet("user").(*model.User)

	// 搜索知识库文章（取最相关的前5篇）
	articles := h.repo.SearchKnowledgeArticles(req.Question, 5)

	// L1 规则版：返回最相关文章链接
	result := map[string]interface{}{
		"answer":      "",
		"sources":     formatArticleSources(articles),
		"generatedBy": "rule",
	}
	if len(articles) > 0 {
		result["answer"] = fmt.Sprintf("找到 %d 篇相关文章，最相关的是：%s", len(articles), articles[0].Title)
	} else {
		result["answer"] = "未找到相关知识库文章，请尝试其他关键词或联系管理员添加。"
	}

	// L2 AI 增强：将知识库文章作为上下文，让 AI 生成回答
	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err == nil && len(articles) > 0 {
		context := ""
		for i, a := range articles {
			content := a.Content
			if len([]rune(content)) > 500 {
				content = string([]rune(content)[:500]) + "..."
			}
			context += fmt.Sprintf("【文章%d】%s\n%s\n", i+1, a.Title, content)
		}
		userPrompt := fmt.Sprintf("用户问题：%s\n\n相关知识库文章：\n%s\n请基于以上文章回答问题。如无相关信息请如实说明。", req.Question, context)
		systemPrompt := "你是企业知识库问答助手，基于提供的知识库文章回答用户问题。如无相关信息请如实说明。回答末尾请标注引用来源文章编号。"
		if out, aiErr := aiSvc.Chat("knowledge_qa", "知识问答", systemPrompt, userPrompt, "", "", user.ID); aiErr == nil && out != "" {
			result["answer"] = out
			result["generatedBy"] = "ai"
		}
	}

	response.OK(c, result)
}

// formatArticleSources 将知识库文章格式化为来源摘要列表
func formatArticleSources(articles []model.KnowledgeBaseArticle) []map[string]interface{} {
	var sources []map[string]interface{}
	for _, a := range articles {
		sources = append(sources, map[string]interface{}{
			"id":    a.ID,
			"title": a.Title,
		})
	}
	return sources
}
