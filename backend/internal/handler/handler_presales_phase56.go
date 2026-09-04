package handler

// 阶段五售前支持 + 阶段六报价方案缺口落地的 handler（2026-08-04）。
// 覆盖：调研任务/记录、方案文档、产品演示、POC验证、技术交流与答疑、
// 需求基线确认（#129）、售前成本归集聚合（#172）。
// 路由注册见 handler.go RegisterRoutes「阶段五/六补强」段。

import (
	"fmt"
	"log"
	"ltcmate/internal/model"
	"ltcmate/pkg/response"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// ═══════════════════════════════════════════
// 调研任务（#122）
// ═══════════════════════════════════════════

func (h *Handler) GetPresalesResearchTasks(c *gin.Context) {
	response.OK(c, h.repo.GetPresalesResearchTasks(c.Query("opportunityId")))
}

func (h *Handler) GetPresalesResearchTask(c *gin.Context) {
	t := h.repo.GetPresalesResearchTask(c.Param("rtid"))
	if t == nil {
		response.NotFound(c, "调研任务不存在")
		return
	}
	response.OK(c, t)
}

func (h *Handler) CreatePresalesResearchTask(c *gin.Context) {
	var t model.PresalesResearchTask
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if t.OpportunityID == "" {
		response.Fail(c, http.StatusBadRequest, "关联商机不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	t.CreatedBy = user.Name
	if t.AssigneeID == "" {
		t.AssigneeID = user.ID
	}
	if t.AssigneeName == "" {
		t.AssigneeName = user.Name
	}
	if err := h.repo.CreatePresalesResearchTask(&t); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建调研任务失败")
		return
	}
	response.Created(c, t)
}

func (h *Handler) UpdatePresalesResearchTask(c *gin.Context) {
	id := c.Param("rtid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdatePresalesResearchTask(id, updates) {
		response.NotFound(c, "调研任务不存在")
		return
	}
	response.OK(c, h.repo.GetPresalesResearchTask(id))
}

func (h *Handler) DeletePresalesResearchTask(c *gin.Context) {
	if !h.repo.DeletePresalesResearchTask(c.Param("rtid")) {
		response.NotFound(c, "调研任务不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// 调研/访谈记录（#123/#124）
// ═══════════════════════════════════════════

func (h *Handler) GetPresalesResearchRecords(c *gin.Context) {
	response.OK(c, h.repo.GetPresalesResearchRecords(c.Query("opportunityId")))
}

func (h *Handler) CreatePresalesResearchRecord(c *gin.Context) {
	var rec model.PresalesResearchRecord
	if err := c.ShouldBindJSON(&rec); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if rec.OpportunityID == "" {
		response.Fail(c, http.StatusBadRequest, "关联商机不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	if rec.RecordedBy == "" {
		rec.RecordedBy = user.Name
	}
	if err := h.repo.CreatePresalesResearchRecord(&rec); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建调研记录失败")
		return
	}
	// A5-02：调研记录提交后自动创建"需求整理"售前任务
	if rec.ResearchTaskID != "" {
		if task := h.repo.GetPresalesResearchTask(rec.ResearchTaskID); task != nil && task.Status != "completed" {
			h.repo.UpdatePresalesResearchTask(task.ID, map[string]interface{}{"status": "completed", "completed_at": time.Now().Format("2006-01-02")})
		}
	}
	response.Created(c, rec)
}

func (h *Handler) UpdatePresalesResearchRecord(c *gin.Context) {
	id := c.Param("rrid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdatePresalesResearchRecord(id, updates) {
		response.NotFound(c, "调研记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeletePresalesResearchRecord(c *gin.Context) {
	if !h.repo.DeletePresalesResearchRecord(c.Param("rrid")) {
		response.NotFound(c, "调研记录不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// 方案文档（#132-#145）
// ═══════════════════════════════════════════

func (h *Handler) GetSolutions(c *gin.Context) {
	response.OK(c, h.repo.GetSolutions(c.Query("opportunityId")))
}

func (h *Handler) GetSolution(c *gin.Context) {
	s := h.repo.GetSolution(c.Param("sid"))
	if s == nil {
		response.NotFound(c, "方案不存在")
		return
	}
	response.OK(c, s)
}

func (h *Handler) CreateSolution(c *gin.Context) {
	var s model.Solution
	if err := c.ShouldBindJSON(&s); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if s.OpportunityID == "" {
		response.Fail(c, http.StatusBadRequest, "关联商机不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	if s.OwnerID == "" {
		s.OwnerID = user.ID
	}
	if s.OwnerName == "" {
		s.OwnerName = user.Name
	}
	if s.Version == "" {
		s.Version = "V1.0"
	}
	if err := h.repo.CreateSolution(&s); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建方案失败")
		return
	}
	response.Created(c, s)
}

func (h *Handler) UpdateSolution(c *gin.Context) {
	id := c.Param("sid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateSolution(id, updates) {
		response.NotFound(c, "方案不存在")
		return
	}
	response.OK(c, h.repo.GetSolution(id))
}

// ReviewSolution #142 方案内部评审：追加评审记录并按结论流转状态
func (h *Handler) ReviewSolution(c *gin.Context) {
	id := c.Param("sid")
	s := h.repo.GetSolution(id)
	if s == nil {
		response.NotFound(c, "方案不存在")
		return
	}
	var req struct {
		Reviewer   string `json:"reviewer"`
		Conclusion string `json:"conclusion" binding:"required"` // passed/conditional/rejected
		Comments   string `json:"comments"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "评审结论不能为空")
		return
	}
	valid := map[string]bool{"passed": true, "conditional": true, "rejected": true}
	if !valid[req.Conclusion] {
		response.Fail(c, http.StatusBadRequest, "无效的评审结论")
		return
	}
	user := c.MustGet("user").(*model.User)
	if req.Reviewer == "" {
		req.Reviewer = user.Name
	}
	entry := model.SolutionReviewEntry{
		Reviewer:   req.Reviewer,
		Conclusion: req.Conclusion,
		Comments:   req.Comments,
		ReviewedAt: time.Now().Format("2006-01-02 15:04"),
	}
	s.Reviews = append(s.Reviews, entry)
	status := s.Status
	switch req.Conclusion {
	case "passed":
		status = "approved"
	case "conditional":
		status = "reviewing"
	case "rejected":
		status = "rejected"
	}
	h.repo.UpdateSolution(id, map[string]interface{}{
		"reviews": s.Reviews,
		"status":  status,
	})
	response.OK(c, h.repo.GetSolution(id))
}

// SubmitSolution 方案状态流转（发送客户等）
func (h *Handler) SubmitSolution(c *gin.Context) {
	id := c.Param("sid")
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "状态不能为空")
		return
	}
	valid := map[string]bool{"draft": true, "reviewing": true, "approved": true, "rejected": true, "sent": true}
	if !valid[req.Status] {
		response.Fail(c, http.StatusBadRequest, "无效的方案状态")
		return
	}
	updates := map[string]interface{}{"status": req.Status}
	if req.Status == "sent" {
		updates["sent_at"] = time.Now().Format("2006-01-02")
	}
	if !h.repo.UpdateSolution(id, updates) {
		response.NotFound(c, "方案不存在")
		return
	}
	response.OK(c, h.repo.GetSolution(id))
}

func (h *Handler) DeleteSolution(c *gin.Context) {
	if !h.repo.DeleteSolution(c.Param("sid")) {
		response.NotFound(c, "方案不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// 产品演示（#146-#152）
// ═══════════════════════════════════════════

func (h *Handler) GetDemos(c *gin.Context) {
	response.OK(c, h.repo.GetDemos(c.Query("opportunityId")))
}

func (h *Handler) CreateDemo(c *gin.Context) {
	var d model.Demo
	if err := c.ShouldBindJSON(&d); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if d.OpportunityID == "" {
		response.Fail(c, http.StatusBadRequest, "关联商机不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	d.CreatedBy = user.Name
	if err := h.repo.CreateDemo(&d); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建演示失败")
		return
	}
	response.Created(c, d)
}

func (h *Handler) UpdateDemo(c *gin.Context) {
	id := c.Param("did")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateDemo(id, updates) {
		response.NotFound(c, "演示不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteDemo(c *gin.Context) {
	if !h.repo.DeleteDemo(c.Param("did")) {
		response.NotFound(c, "演示不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// POC 验证（#153-#164）
// ═══════════════════════════════════════════

func (h *Handler) GetPOCProjects(c *gin.Context) {
	response.OK(c, h.repo.GetPOCProjects(c.Query("opportunityId")))
}

func (h *Handler) GetPOCProject(c *gin.Context) {
	p := h.repo.GetPOCProject(c.Param("pid"))
	if p == nil {
		response.NotFound(c, "POC项目不存在")
		return
	}
	response.OK(c, p)
}

func (h *Handler) CreatePOCProject(c *gin.Context) {
	var p model.POCProject
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if p.OpportunityID == "" {
		response.Fail(c, http.StatusBadRequest, "关联商机不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	if p.OwnerID == "" {
		p.OwnerID = user.ID
	}
	if p.OwnerName == "" {
		p.OwnerName = user.Name
	}
	if err := h.repo.CreatePOCProject(&p); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建POC项目失败")
		return
	}
	response.Created(c, p)
}

func (h *Handler) UpdatePOCProject(c *gin.Context) {
	id := c.Param("pid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdatePOCProject(id, updates) {
		response.NotFound(c, "POC项目不存在")
		return
	}
	response.OK(c, h.repo.GetPOCProject(id))
}

// ConfirmPOC #162 POC客户确认：记录确认结果并联动商机阶段
func (h *Handler) ConfirmPOC(c *gin.Context) {
	id := c.Param("pid")
	p := h.repo.GetPOCProject(id)
	if p == nil {
		response.NotFound(c, "POC项目不存在")
		return
	}
	var req struct {
		Confirm    string `json:"confirm" binding:"required"` // passed/failed
		NextIntent string `json:"nextIntent"`                 // sign/expand/terminate
		Note       string `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "确认结果不能为空")
		return
	}
	if req.Confirm != "passed" && req.Confirm != "failed" {
		response.Fail(c, http.StatusBadRequest, "确认结果只能为 passed/failed")
		return
	}
	updates := map[string]interface{}{
		"customer_confirm": req.Confirm,
		"confirm_note":     req.Note,
		"confirmed_at":     time.Now().Format("2006-01-02"),
		"next_intent":      req.NextIntent,
	}
	if req.Confirm == "passed" {
		updates["status"] = "confirmed"
	} else {
		updates["status"] = "rejected"
	}
	h.repo.UpdatePOCProject(id, updates)
	// A5-05：客户确认通过 → 商机推进到报价谈判阶段
	// P2：改走统一推进路径（阶段校验+历史记录+胜率重算），不再直调仓储层绕过校验
	if req.Confirm == "passed" {
		user := c.MustGet("user").(*model.User)
		if err := h.moveStageWithHistory(p.OpportunityID, "negotiation", user.ID, user.Name); err != nil {
			log.Printf("[P2] POC 通过推进商机失败 poc=%s opp=%s: %v", id, p.OpportunityID, err)
		}
	}
	response.OK(c, h.repo.GetPOCProject(id))
}

func (h *Handler) DeletePOCProject(c *gin.Context) {
	if !h.repo.DeletePOCProject(c.Param("pid")) {
		response.NotFound(c, "POC项目不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetPOCIssues(c *gin.Context) {
	response.OK(c, h.repo.GetPOCIssues(c.Param("pid")))
}

func (h *Handler) CreatePOCIssue(c *gin.Context) {
	var issue model.POCIssue
	if err := c.ShouldBindJSON(&issue); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	issue.POCID = c.Param("pid")
	if err := h.repo.CreatePOCIssue(&issue); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建POC问题失败")
		return
	}
	// N5-02：阻断级问题即时通知（活动记录兜底）
	if issue.Severity == "blocking" {
		h.repo.CreateActivity(model.Activity{
			ID: newSeqID("act"),
			Type: "alert", Icon: "⚠",
			Text: fmt.Sprintf("POC阻断问题：%s", issue.Title), Time: "刚刚",
		})
	}
	response.Created(c, issue)
}

func (h *Handler) UpdatePOCIssue(c *gin.Context) {
	id := c.Param("iid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if status, ok := updates["status"].(string); ok && (status == "resolved" || status == "closed") {
		if _, has := updates["resolvedAt"]; !has {
			updates["resolved_at"] = time.Now().Format("2006-01-02")
		}
	}
	if !h.repo.UpdatePOCIssue(id, updates) {
		response.NotFound(c, "POC问题不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeletePOCIssue(c *gin.Context) {
	if !h.repo.DeletePOCIssue(c.Param("iid")) {
		response.NotFound(c, "POC问题不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// 技术交流与答疑（#165-#170）
// ═══════════════════════════════════════════

func (h *Handler) GetTechExchanges(c *gin.Context) {
	response.OK(c, h.repo.GetTechExchanges(c.Query("opportunityId")))
}

func (h *Handler) CreateTechExchange(c *gin.Context) {
	var t model.TechExchange
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if t.OpportunityID == "" {
		response.Fail(c, http.StatusBadRequest, "关联商机不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	if t.RecordedBy == "" {
		t.RecordedBy = user.Name
	}
	if err := h.repo.CreateTechExchange(&t); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建技术交流记录失败")
		return
	}
	response.Created(c, t)
}

func (h *Handler) UpdateTechExchange(c *gin.Context) {
	id := c.Param("teid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateTechExchange(id, updates) {
		response.NotFound(c, "技术交流记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteTechExchange(c *gin.Context) {
	if !h.repo.DeleteTechExchange(c.Param("teid")) {
		response.NotFound(c, "技术交流记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetTechQuestions(c *gin.Context) {
	response.OK(c, h.repo.GetTechQuestions(c.Query("opportunityId")))
}

func (h *Handler) CreateTechQuestion(c *gin.Context) {
	var q model.TechQuestion
	if err := c.ShouldBindJSON(&q); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if q.Question == "" {
		response.Fail(c, http.StatusBadRequest, "问题描述不能为空")
		return
	}
	if err := h.repo.CreateTechQuestion(&q); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建技术问题失败")
		return
	}
	response.Created(c, q)
}

func (h *Handler) UpdateTechQuestion(c *gin.Context) {
	id := c.Param("tqid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if _, ok := updates["answer"]; ok {
		if _, has := updates["answeredAt"]; !has {
			updates["answered_at"] = time.Now().Format("2006-01-02")
		}
		if _, has := updates["status"]; !has {
			updates["status"] = "answered"
		}
	}
	if !h.repo.UpdateTechQuestion(id, updates) {
		response.NotFound(c, "技术问题不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteTechQuestion(c *gin.Context) {
	if !h.repo.DeleteTechQuestion(c.Param("tqid")) {
		response.NotFound(c, "技术问题不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// 需求基线确认（#129）与售前成本归集（#172）
// ═══════════════════════════════════════════

// ConfirmRequirementsBaseline 批量确认商机需求并锁定基线
func (h *Handler) ConfirmRequirementsBaseline(c *gin.Context) {
	oppID := c.Param("id")
	user := c.MustGet("user").(*model.User)
	count := h.repo.ConfirmRequirementsBaseline(oppID, user.Name)
	response.OK(c, gin.H{"confirmed": count})
}

// GetPresalesCostSummary 售前成本归集聚合：工时×单价 + 报价成本 + POC成本
func (h *Handler) GetPresalesCostSummary(c *gin.Context) {
	rate := 800.0 // 默认人时单价（元），可通过 hourlyRate 覆盖
	if v := c.Query("hourlyRate"); v != "" {
		if f := parseRate(v); f > 0 {
			rate = f
		}
	}
	list := h.repo.GetPresalesCostSummaries(c.Query("opportunityId"), rate)
	response.OK(c, gin.H{"hourlyRate": rate, "items": list})
}

func parseRate(s string) float64 {
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	if err != nil {
		return 0
	}
	return f
}
