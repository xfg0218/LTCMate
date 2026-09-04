package handler

import (
	"fmt"
	"net/http"
	"time"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"

	"github.com/gin-gonic/gin"
)

// ═══════════════════════════════════════════
// 增量6：阶段11 售后客户成功剩余事项
// 项目交接（A11-01）/ 应急预案
// ═══════════════════════════════════════════

// ── 项目交接 ──

func (h *Handler) GetOpsHandovers(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetOpsHandovers(projectID))
}

func (h *Handler) CreateOpsHandover(c *gin.Context) {
	projectID := c.Param("id")
	var oh model.OpsHandover
	if err := c.ShouldBindJSON(&oh); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	oh.ProjectID = projectID
	if userID, exists := c.Get("userID"); exists {
		oh.HandoverManager = userID.(string)
	}
	h.repo.CreateOpsHandover(&oh)

	// 自动生成默认检查清单
	categories := []struct{ cat string; items []string }{
		{"document", []string{"系统架构文档", "部署文档", "运维手册", "用户手册"}},
		{"config", []string{"服务器配置清单", "网络拓扑图", "数据库配置", "中间件配置"}},
		{"access", []string{"服务器登录账号", "数据库账号", "应用管理后台账号", "监控平台账号"}},
		{"credential", []string{"SSL证书", "License文件", "第三方服务密钥"}},
		{"training", []string{"管理员培训", "运维培训", "常见问题FAQ"}},
		{"monitoring", []string{"监控告警配置", "日志采集配置", "备份策略"}},
	}
	var items []model.OpsHandoverItem
	for _, cat := range categories {
		for _, name := range cat.items {
			items = append(items, model.OpsHandoverItem{
				HandoverID: oh.ID,
				Category:   cat.cat,
				Item:       name,
			})
		}
	}
	h.repo.BatchCreateOpsHandoverItems(items)
	response.Created(c, oh)
}

func (h *Handler) UpdateOpsHandover(c *gin.Context) {
	ohID := c.Param("ohId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateOpsHandover(ohID, updates) {
		response.NotFound(c, "交接单不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) AcceptOpsHandover(c *gin.Context) {
	ohID := c.Param("ohId")
	oh, ok := h.repo.GetOpsHandover(ohID)
	if !ok {
		response.NotFound(c, "交接单不存在")
		return
	}
	userID := c.GetString("userID")
	h.repo.UpdateOpsHandover(ohID, map[string]interface{}{
		"status":      "accepted",
		"opsManager":  userID,
		"acceptedAt":  time.Now().Format(time.RFC3339),
	})
	// 更新项目状态标记
	h.repo.UpdateProject(oh.ProjectID, map[string]interface{}{"status": "handed_over"})
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"),
		Type: "handover", Icon: "🤝",
		Text: fmt.Sprintf("项目交接已确认（交接单：%s）", oh.Title), Time: "刚刚",
	})
	response.OK(c, gin.H{"message": "交接确认成功"})
}

// ── 交接检查项 ──

func (h *Handler) GetOpsHandoverItems(c *gin.Context) {
	ohID := c.Param("ohId")
	response.OK(c, h.repo.GetOpsHandoverItems(ohID))
}

func (h *Handler) UpdateOpsHandoverItem(c *gin.Context) {
	itemID := c.Param("itemId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateOpsHandoverItem(itemID, updates) {
		response.NotFound(c, "检查项不存在")
		return
	}
	response.OK(c, nil)
}

// ── 应急预案 ──

func (h *Handler) GetOpsEmergencyPlans(c *gin.Context) {
	customerID := c.Param("id")
	response.OK(c, h.repo.GetOpsEmergencyPlans(customerID))
}

func (h *Handler) CreateOpsEmergencyPlan(c *gin.Context) {
	customerID := c.Param("id")
	var ep model.OpsEmergencyPlan
	if err := c.ShouldBindJSON(&ep); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	ep.CustomerID = customerID
	h.repo.CreateOpsEmergencyPlan(&ep)
	response.Created(c, ep)
}

func (h *Handler) UpdateOpsEmergencyPlan(c *gin.Context) {
	epID := c.Param("epId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateOpsEmergencyPlan(epID, updates) {
		response.NotFound(c, "应急预案不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteOpsEmergencyPlan(c *gin.Context) {
	epID := c.Param("epId")
	if !h.repo.DeleteOpsEmergencyPlan(epID) {
		response.NotFound(c, "应急预案不存在")
		return
	}
	response.OK(c, nil)
}
