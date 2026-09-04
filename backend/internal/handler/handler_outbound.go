package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 外呼管理（#11）：外呼任务 + 话术库 + 通话记录
// ═══════════════════════════════════════════

// ── 外呼任务 ──

func (h *Handler) GetOutboundTasks(c *gin.Context) {
	items := h.repo.GetOutboundTasks(c.Query("status"))
	if items == nil {
		items = []model.OutboundTask{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateOutboundTask(c *gin.Context) {
	var t model.OutboundTask
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if t.Name == "" {
		response.Fail(c, http.StatusBadRequest, "任务名称不能为空")
		return
	}
	if t.Status == "" {
		t.Status = "pending"
	}
	user := c.MustGet("user").(*model.User)
	t.CreatedBy = user.Name
	if t.OwnerID == "" {
		t.OwnerID = user.ID
		t.OwnerName = user.Name
	}
	if err := h.repo.CreateOutboundTask(&t); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建外呼任务失败")
		return
	}
	response.Created(c, t)
}

func (h *Handler) UpdateOutboundTask(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateOutboundTask(c.Param("id"), updates) {
		response.NotFound(c, "外呼任务不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteOutboundTask(c *gin.Context) {
	if !h.repo.DeleteOutboundTask(c.Param("id")) {
		response.NotFound(c, "外呼任务不存在")
		return
	}
	response.OK(c, nil)
}

// ── 话术库 ──

func (h *Handler) GetOutboundScripts(c *gin.Context) {
	items := h.repo.GetOutboundScripts()
	if items == nil {
		items = []model.OutboundScript{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateOutboundScript(c *gin.Context) {
	var s model.OutboundScript
	if err := c.ShouldBindJSON(&s); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if s.Name == "" {
		response.Fail(c, http.StatusBadRequest, "话术名称不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	s.CreatedBy = user.Name
	if err := h.repo.CreateOutboundScript(&s); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建话术失败")
		return
	}
	response.Created(c, s)
}

func (h *Handler) UpdateOutboundScript(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateOutboundScript(c.Param("id"), updates) {
		response.NotFound(c, "话术不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteOutboundScript(c *gin.Context) {
	if !h.repo.DeleteOutboundScript(c.Param("id")) {
		response.NotFound(c, "话术不存在")
		return
	}
	response.OK(c, nil)
}

// ── 通话记录 ──

func (h *Handler) GetCallRecords(c *gin.Context) {
	items := h.repo.GetCallRecords(c.Query("taskId"), c.Query("leadId"))
	if items == nil {
		items = []model.CallRecord{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateCallRecord(c *gin.Context) {
	var rec model.CallRecord
	if err := c.ShouldBindJSON(&rec); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if rec.CompanyName == "" && rec.LeadID == "" {
		response.Fail(c, http.StatusBadRequest, "公司名称或线索ID至少填一项")
		return
	}
	if rec.Result == "" {
		rec.Result = "no_answer"
	}
	// 从线索补全联系信息
	if rec.LeadID != "" {
		if lead := h.repo.GetLead(rec.LeadID); lead != nil {
			if rec.CompanyName == "" {
				rec.CompanyName = lead.CompanyName
			}
			if rec.ContactName == "" {
				rec.ContactName = lead.ContactName
			}
			if rec.Phone == "" {
				rec.Phone = lead.Phone
			}
		}
	}
	user := c.MustGet("user").(*model.User)
	rec.CallerID = user.ID
	rec.CallerName = user.Name
	if rec.CalledAt == "" {
		rec.CalledAt = time.Now().Format("2006-01-02 15:04")
	}
	if err := h.repo.CreateCallRecord(&rec); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建通话记录失败")
		return
	}
	// 任务计数更新
	if rec.TaskID != "" {
		if t := h.repo.GetOutboundTask(rec.TaskID); t != nil {
			updates := map[string]interface{}{
				"called_count": t.CalledCount + 1,
			}
			if rec.Result == "connected" {
				updates["connected_count"] = t.ConnectedCount + 1
			}
			if t.Status == "pending" {
				updates["status"] = "in_progress"
			}
			h.repo.UpdateOutboundTask(t.ID, updates)
		}
	}
	// 线索跟进联动：已接通且有摘要时写入线索跟进记录
	if rec.LeadID != "" && rec.Result == "connected" && rec.Summary != "" {
		if lead := h.repo.GetLead(rec.LeadID); lead != nil {
			updates := map[string]interface{}{"status": "following"}
			if lead.FirstResponseAt == "" {
				updates["first_response_at"] = rec.CalledAt
			}
			h.repo.UpdateLead(rec.LeadID, updates)
		}
	}
	response.Created(c, rec)
}

func (h *Handler) DeleteCallRecord(c *gin.Context) {
	if !h.repo.DeleteCallRecord(c.Param("id")) {
		response.NotFound(c, "通话记录不存在")
		return
	}
	response.OK(c, nil)
}

// GetOutboundStats 外呼统计：任务数/通话量/接通率/平均时长
func (h *Handler) GetOutboundStats(c *gin.Context) {
	tasks := h.repo.GetOutboundTasks("")
	records := h.repo.GetCallRecords("", "")
	total, connected, durSum := len(records), 0, 0
	resultDist := map[string]int{}
	for _, r := range records {
		resultDist[r.Result]++
		if r.Result == "connected" {
			connected++
			durSum += r.DurationSec
		}
	}
	connectRate, avgDur := 0.0, 0.0
	if total > 0 {
		connectRate = float64(connected) / float64(total) * 100
	}
	if connected > 0 {
		avgDur = float64(durSum) / float64(connected)
	}
	response.OK(c, gin.H{
		"taskCount":    len(tasks),
		"callCount":    total,
		"connected":    connected,
		"connectRate":  round2(connectRate),
		"avgDuration":  round2(avgDur),
		"resultDist":   resultDist,
	})
}
