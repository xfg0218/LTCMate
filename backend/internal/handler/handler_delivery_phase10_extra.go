package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"

	"github.com/gin-gonic/gin"
)

// ═══════════════════════════════════════════
// 增量5：阶段10 项目交付剩余事项
// 需求管理 / 测试增强 / 部署深化 / 结项管理 / 工时管理 / 采购管理
// ═══════════════════════════════════════════

// ── 需求管理（#346-351） ──

func (h *Handler) GetProjectRequirements(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectRequirements(projectID))
}

func (h *Handler) GetProjectRequirement(c *gin.Context) {
	rid := c.Param("rid")
	req, ok := h.repo.GetProjectRequirement(rid)
	if !ok {
		response.NotFound(c, "需求不存在")
		return
	}
	response.OK(c, req)
}

func (h *Handler) CreateProjectRequirement(c *gin.Context) {
	projectID := c.Param("id")
	var req model.ProjectRequirement
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	req.ProjectID = projectID
	h.repo.CreateProjectRequirement(&req)
	response.Created(c, req)
}

func (h *Handler) UpdateProjectRequirement(c *gin.Context) {
	rid := c.Param("rid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateProjectRequirement(rid, updates) {
		response.NotFound(c, "需求不存在")
		return
	}
	req, _ := h.repo.GetProjectRequirement(rid)
	response.OK(c, req)
}

func (h *Handler) DeleteProjectRequirement(c *gin.Context) {
	rid := c.Param("rid")
	if !h.repo.DeleteProjectRequirement(rid) {
		response.NotFound(c, "需求不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) ReviewProjectRequirement(c *gin.Context) {
	rid := c.Param("rid")
	req, ok := h.repo.GetProjectRequirement(rid)
	if !ok {
		response.NotFound(c, "需求不存在")
		return
	}
	var body struct {
		ReviewerID   string `json:"reviewerId"`
		ReviewerName string `json:"reviewerName"`
		Comment      string `json:"comment"`
		Decision     string `json:"decision"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	rv := &model.ProjectRequirementReview{
		ProjectRequirementID: rid,
		ReviewerID:           body.ReviewerID,
		ReviewerName:         body.ReviewerName,
		Comment:              body.Comment,
		Decision:             body.Decision,
	}
	h.repo.CreateProjectRequirementReview(rv)
	newStatus := "in_review"
	if body.Decision == "approved" {
		newStatus = "baselined"
	} else if body.Decision == "rejected" {
		newStatus = "draft"
	}
	h.repo.UpdateProjectRequirement(rid, map[string]interface{}{"status": newStatus})
	req, _ = h.repo.GetProjectRequirement(rid)
	response.OK(c, gin.H{"review": rv, "requirement": req})
}

func (h *Handler) BaselineProjectRequirements(c *gin.Context) {
	projectID := c.Param("id")
	reqs := h.repo.GetProjectRequirements(projectID)
	itemsJSON, _ := json.Marshal(reqs)
	userID := c.GetString("userID")
	var body struct {
		Version string `json:"version"`
	}
	_ = c.ShouldBindJSON(&body)
	if body.Version == "" {
		body.Version = fmt.Sprintf("v%d", time.Now().Unix())
	}
	bl := &model.ProjectRequirementBaseline{
		ProjectID: projectID,
		Version:   body.Version,
		LockedBy:  userID,
		ItemsJSON: string(itemsJSON),
	}
	h.repo.CreateProjectRequirementBaseline(bl)
	for _, r := range reqs {
		h.repo.UpdateProjectRequirement(r.ID, map[string]interface{}{"status": "baselined", "version": body.Version})
	}
	response.OK(c, bl)
}

func (h *Handler) GetProjectRequirementBaselines(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectRequirementBaselines(projectID))
}

func (h *Handler) GetProjectTraceMatrix(c *gin.Context) {
	projectID := c.Param("id")
	reqs := h.repo.GetProjectRequirements(projectID)
	links := h.repo.GetProjectTraceLinks(projectID)
	response.OK(c, gin.H{"requirements": reqs, "links": links})
}

func (h *Handler) CreateProjectTraceLink(c *gin.Context) {
	var link model.ProjectRequirementTraceLink
	if err := c.ShouldBindJSON(&link); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.CreateProjectTraceLink(&link)
	response.Created(c, link)
}

func (h *Handler) DeleteProjectTraceLink(c *gin.Context) {
	linkID := c.Param("linkId")
	if !h.repo.DeleteProjectTraceLink(linkID) {
		response.NotFound(c, "追踪关系不存在")
		return
	}
	response.OK(c, nil)
}

// ── 测试增强（#363/#364/#370） ──

func (h *Handler) GetTestPlans(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetTestPlans(projectID))
}

func (h *Handler) CreateTestPlan(c *gin.Context) {
	projectID := c.Param("id")
	var tp model.TestPlan
	if err := c.ShouldBindJSON(&tp); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	tp.ProjectID = projectID
	h.repo.CreateTestPlan(&tp)
	response.Created(c, tp)
}

func (h *Handler) UpdateTestPlan(c *gin.Context) {
	tpID := c.Param("tpId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateTestPlan(tpID, updates) {
		response.NotFound(c, "测试计划不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteTestPlan(c *gin.Context) {
	tpID := c.Param("tpId")
	if !h.repo.DeleteTestPlan(tpID) {
		response.NotFound(c, "测试计划不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetTestEnvironments(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetTestEnvironments(projectID))
}

func (h *Handler) CreateTestEnvironment(c *gin.Context) {
	projectID := c.Param("id")
	var te model.TestEnvironment
	if err := c.ShouldBindJSON(&te); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	te.ProjectID = projectID
	h.repo.CreateTestEnvironment(&te)
	response.Created(c, te)
}

func (h *Handler) UpdateTestEnvironment(c *gin.Context) {
	teID := c.Param("teId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateTestEnvironment(teID, updates) {
		response.NotFound(c, "测试环境不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteTestEnvironment(c *gin.Context) {
	teID := c.Param("teId")
	if !h.repo.DeleteTestEnvironment(teID) {
		response.NotFound(c, "测试环境不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetTestReports(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetTestReports(projectID))
}

func (h *Handler) GenerateTestReport(c *gin.Context) {
	projectID := c.Param("id")
	cases := h.repo.GetTestCasesByProject(projectID)
	total := len(cases)
	passed, failed, blocked, skipped := 0, 0, 0, 0
	for _, tc := range cases {
		switch tc.Status {
		case "passed":
			passed++
		case "failed":
			failed++
		case "blocked":
			blocked++
		default:
			skipped++
		}
	}
	var passRate float64
	if total > 0 {
		passRate = float64(passed) / float64(total) * 100
	}
	var body struct {
		TestPlanID string `json:"testPlanId"`
		Summary    string `json:"summary"`
	}
	_ = c.ShouldBindJSON(&body)
	rp := &model.TestReport{
		ProjectID:  projectID,
		TestPlanID: body.TestPlanID,
		Summary:    body.Summary,
		TotalCases: total,
		Passed:     passed,
		Failed:     failed,
		Blocked:    blocked,
		Skipped:    skipped,
		PassRate:   passRate,
	}
	h.repo.CreateTestReport(rp)
	response.Created(c, rp)
}

// ── 部署上线深化（#377-380） ──

func (h *Handler) GetDeployChecklists(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetDeployChecklists(projectID))
}

func (h *Handler) CreateDeployChecklist(c *gin.Context) {
	projectID := c.Param("id")
	var cl model.DeployChecklist
	if err := c.ShouldBindJSON(&cl); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	cl.ProjectID = projectID
	h.repo.CreateDeployChecklist(&cl)
	response.Created(c, cl)
}

func (h *Handler) UpdateDeployChecklist(c *gin.Context) {
	clID := c.Param("clId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if userID, exists := c.Get("userID"); exists {
		if updates["checkStatus"] == "checked" {
			updates["checkedBy"] = userID
			updates["checkedAt"] = time.Now().Format(time.RFC3339)
		}
	}
	if !h.repo.UpdateDeployChecklist(clID, updates) {
		response.NotFound(c, "检查项不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteDeployChecklist(c *gin.Context) {
	clID := c.Param("clId")
	if !h.repo.DeleteDeployChecklist(clID) {
		response.NotFound(c, "检查项不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetRollbackPlans(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetRollbackPlans(projectID))
}

func (h *Handler) CreateRollbackPlan(c *gin.Context) {
	projectID := c.Param("id")
	var rp model.RollbackPlan
	if err := c.ShouldBindJSON(&rp); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	rp.ProjectID = projectID
	h.repo.CreateRollbackPlan(&rp)
	response.Created(c, rp)
}

func (h *Handler) UpdateRollbackPlan(c *gin.Context) {
	rpID := c.Param("rpId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateRollbackPlan(rpID, updates) {
		response.NotFound(c, "回滚方案不存在")
		return
	}
	response.OK(c, nil)
}

// ── 结项管理（#402） ──

func (h *Handler) GetProjectClosures(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectClosures(projectID))
}

func (h *Handler) CreateProjectClosure(c *gin.Context) {
	projectID := c.Param("id")
	var cl model.ProjectClosure
	if err := c.ShouldBindJSON(&cl); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	cl.ProjectID = projectID
	if userID, exists := c.Get("userID"); exists {
		cl.RequestedBy = userID.(string)
	}
	cl.Status = "submitted"
	h.repo.CreateProjectClosure(&cl)
	response.Created(c, cl)
}

func (h *Handler) UpdateProjectClosure(c *gin.Context) {
	clID := c.Param("clId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateProjectClosure(clID, updates) {
		response.NotFound(c, "结项申请不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) ApproveProjectClosure(c *gin.Context) {
	clID := c.Param("clId")
	cl, ok := h.repo.GetProjectClosure(clID)
	if !ok {
		response.NotFound(c, "结项申请不存在")
		return
	}
	userID := c.GetString("userID")
	h.repo.UpdateProjectClosure(clID, map[string]interface{}{
		"status":      "approved",
		"approvedBy":  userID,
		"approvedAt":  time.Now().Format(time.RFC3339),
	})
	h.repo.ReleaseProjectResources(cl.ProjectID)
	h.repo.UpdateProject(cl.ProjectID, map[string]interface{}{"status": "closed"})

	// A10-09: 结项审批通过→自动创建运维交接草稿
	proj, projOk := h.repo.GetProject(cl.ProjectID)
	if projOk {
		now := time.Now().Format(time.RFC3339)
		oh := model.OpsHandover{
			ID:         fmt.Sprintf("oh-%d", time.Now().UnixNano()),
			ProjectID:  cl.ProjectID,
			CustomerID: proj.CustomerID,
			ContractID: proj.ContractID,
			Title:      "项目结项→运维交接",
			Status:     "draft",
			CreatedAt:  now,
			UpdatedAt:  now,
		}
		h.repo.CreateOpsHandover(&oh)
		categories := []string{"document", "config", "access", "credential", "training", "monitoring"}
		for i, cat := range categories {
			h.repo.CreateOpsHandoverItem(&model.OpsHandoverItem{
				// P3：索引消歧（原常量偏移无消歧作用，循环内可碰撞）
				ID:          fmt.Sprintf("ohi-%d-%d", time.Now().UnixNano(), i),
				HandoverID:  oh.ID,
				Category:    cat,
				Item:        "默认检查项-" + cat,
				CheckStatus: "unchecked",
				CreatedAt:   now,
			})
		}
		response.OK(c, gin.H{"message": "结项审批通过，资源已释放，已自动创建运维交接草稿", "handoverId": oh.ID})
		return
	}
	response.OK(c, gin.H{"message": "结项审批通过，资源已释放"})
}

// ── 工时管理（#413） ──

func (h *Handler) GetTimeEntries(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetTimeEntries(projectID))
}

func (h *Handler) CreateTimeEntry(c *gin.Context) {
	projectID := c.Param("id")
	var te model.TimeEntry
	if err := c.ShouldBindJSON(&te); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	te.ProjectID = projectID
	if userID, exists := c.Get("userID"); exists {
		te.UserID = userID.(string)
	}
	h.repo.CreateTimeEntry(&te)
	response.Created(c, te)
}

func (h *Handler) UpdateTimeEntry(c *gin.Context) {
	teID := c.Param("teId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateTimeEntry(teID, updates) {
		response.NotFound(c, "工时记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteTimeEntry(c *gin.Context) {
	teID := c.Param("teId")
	if !h.repo.DeleteTimeEntry(teID) {
		response.NotFound(c, "工时记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) ApproveTimeEntry(c *gin.Context) {
	teID := c.Param("teId")
	var body struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if body.Status != "approved" && body.Status != "rejected" {
		response.Fail(c, http.StatusBadRequest, "状态值无效")
		return
	}
	userID := c.GetString("userID")
	if !h.repo.UpdateTimeEntry(teID, map[string]interface{}{
		"status":      body.Status,
		"approvedBy":  userID,
	}) {
		response.NotFound(c, "工时记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetTimeSummary(c *gin.Context) {
	projectID := c.Param("id")
	entries := h.repo.GetTimeEntries(projectID)
	byUser := map[string]float64{}
	byDate := map[string]float64{}
	total := 0.0
	for _, e := range entries {
		byUser[e.UserName] += e.Hours
		byDate[e.Date] += e.Hours
		total += e.Hours
	}
	response.OK(c, gin.H{
		"total":    total,
		"byUser":   byUser,
		"byDate":   byDate,
		"entries":  entries,
	})
}

// ── 采购管理（#412） ──

func (h *Handler) GetProcurements(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProcurements(projectID))
}

func (h *Handler) CreateProcurement(c *gin.Context) {
	projectID := c.Param("id")
	var p model.Procurement
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	p.ProjectID = projectID
	h.repo.CreateProcurement(&p)
	response.Created(c, p)
}

func (h *Handler) UpdateProcurement(c *gin.Context) {
	pID := c.Param("pId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateProcurement(pID, updates) {
		response.NotFound(c, "采购记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteProcurement(c *gin.Context) {
	pID := c.Param("pId")
	if !h.repo.DeleteProcurement(pID) {
		response.NotFound(c, "采购记录不存在")
		return
	}
	response.OK(c, nil)
}
