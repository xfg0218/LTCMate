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
// 增量6：阶段10 项目交付剩余事项
// 项目空间 / 交付物移交 / 甘特图关键路径
// ═══════════════════════════════════════════

// ── 项目空间（A10-02） ──

func (h *Handler) GetProjectSpace(c *gin.Context) {
	projectID := c.Param("id")
	ps, ok := h.repo.GetProjectSpaceByProjectID(projectID)
	if !ok {
		response.NotFound(c, "项目空间未开通")
		return
	}
	response.OK(c, ps)
}

// ── 交付物移交（#400/#401） ──

func (h *Handler) GetDeliverableTransfers(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetDeliverableTransfers(projectID))
}

func (h *Handler) GetDeliverableTransfer(c *gin.Context) {
	id := c.Param("id")
	t, ok := h.repo.GetDeliverableTransfer(id)
	if !ok {
		response.NotFound(c, "移交单不存在")
		return
	}
	response.OK(c, t)
}

func (h *Handler) CreateDeliverableTransfer(c *gin.Context) {
	var t model.DeliverableTransfer
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if t.ProjectID == "" {
		t.ProjectID = c.Param("id")
	}
	h.repo.CreateDeliverableTransfer(&t)
	response.Created(c, t)
}

func (h *Handler) UpdateDeliverableTransfer(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateDeliverableTransfer(id, updates) {
		response.NotFound(c, "移交单不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) SubmitDeliverableTransfer(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.UpdateDeliverableTransfer(id, map[string]interface{}{
		"status":        "submitted",
		"transfer_date": time.Now().Format(time.RFC3339),
	}) {
		response.NotFound(c, "移交单不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) AcceptDeliverableTransfer(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.UpdateDeliverableTransfer(id, map[string]interface{}{
		"status":      "accepted",
		"accepted_at": time.Now().Format(time.RFC3339),
	}) {
		response.NotFound(c, "移交单不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) RejectDeliverableTransfer(c *gin.Context) {
	id := c.Param("id")
	var body struct {
		Remark string `json:"remark"`
	}
	c.ShouldBindJSON(&body)
	updates := map[string]interface{}{
		"status": "rejected",
	}
	if body.Remark != "" {
		updates["remark"] = body.Remark
	}
	if !h.repo.UpdateDeliverableTransfer(id, updates) {
		response.NotFound(c, "移交单不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetDeliverableTransferItems(c *gin.Context) {
	transferID := c.Param("id")
	response.OK(c, h.repo.GetDeliverableTransferItems(transferID))
}

func (h *Handler) UpdateDeliverableTransferItem(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateDeliverableTransferItem(id, updates) {
		response.NotFound(c, "检查项不存在")
		return
	}
	response.OK(c, nil)
}

// ── 关键路径（#340/#403） ──

func (h *Handler) ComputeCriticalPath(c *gin.Context) {
	projectID := c.Param("id")
	result, err := h.repo.ComputeCriticalPath(projectID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, fmt.Sprintf("计算失败: %v", err))
		return
	}
	response.OK(c, result)
}
