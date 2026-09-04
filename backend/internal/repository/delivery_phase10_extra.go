package repository

import (
	"fmt"
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 增量5：阶段10 剩余事项 CRUD
// 需求管理 / 测试增强 / 部署深化 / 结项管理 / 工时管理 / 采购管理
// ═══════════════════════════════════════════

// ── 需求管理 ──

func (r *Repository) GetProjectRequirements(projectID string) []model.ProjectRequirement {
	var items []model.ProjectRequirement
	r.db.Where("project_id = ?", projectID).Order("created_at").Find(&items)
	return items
}

func (r *Repository) GetProjectRequirement(id string) (model.ProjectRequirement, bool) {
	var req model.ProjectRequirement
	if r.db.First(&req, "id = ?", id).Error != nil {
		return req, false
	}
	return req, true
}

func (r *Repository) CreateProjectRequirement(req *model.ProjectRequirement) {
	if req.ID == "" {
		req.ID = fmt.Sprintf("preq-%d", time.Now().UnixNano())
	}
	if req.CreatedAt == "" {
		req.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if req.UpdatedAt == "" {
		req.UpdatedAt = req.CreatedAt
	}
	if req.Status == "" {
		req.Status = "draft"
	}
	r.db.Create(req)
}

func (r *Repository) UpdateProjectRequirement(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectRequirement{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteProjectRequirement(id string) bool {
	return r.db.Delete(&model.ProjectRequirement{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) GetProjectRequirementReviews(requirementID string) []model.ProjectRequirementReview {
	var items []model.ProjectRequirementReview
	r.db.Where("project_requirement_id = ?", requirementID).Order("reviewed_at DESC").Find(&items)
	return items
}

func (r *Repository) CreateProjectRequirementReview(rv *model.ProjectRequirementReview) {
	if rv.ID == "" {
		rv.ID = fmt.Sprintf("preqr-%d", time.Now().UnixNano())
	}
	if rv.ReviewedAt == "" {
		rv.ReviewedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(rv)
}

func (r *Repository) GetProjectRequirementBaselines(projectID string) []model.ProjectRequirementBaseline {
	var items []model.ProjectRequirementBaseline
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) CreateProjectRequirementBaseline(b *model.ProjectRequirementBaseline) {
	if b.ID == "" {
		b.ID = fmt.Sprintf("preqbl-%d", time.Now().UnixNano())
	}
	if b.LockedAt == "" {
		b.LockedAt = time.Now().Format(time.RFC3339)
	}
	if b.CreatedAt == "" {
		b.CreatedAt = b.LockedAt
	}
	r.db.Create(b)
}

func (r *Repository) GetProjectTraceLinks(projectID string) []model.ProjectRequirementTraceLink {
	var items []model.ProjectRequirementTraceLink
	reqIDs := []string{}
	r.db.Model(&model.ProjectRequirement{}).Where("project_id = ?", projectID).Pluck("id", &reqIDs)
	if len(reqIDs) == 0 {
		return items
	}
	r.db.Where("source_id IN ? OR target_id IN ?", reqIDs, reqIDs).Find(&items)
	return items
}

func (r *Repository) CreateProjectTraceLink(link *model.ProjectRequirementTraceLink) {
	if link.ID == "" {
		link.ID = fmt.Sprintf("prtlink-%d", time.Now().UnixNano())
	}
	if link.CreatedAt == "" {
		link.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(link)
}

func (r *Repository) DeleteProjectTraceLink(id string) bool {
	return r.db.Delete(&model.ProjectRequirementTraceLink{}, "id = ?", id).RowsAffected > 0
}

// ── 测试增强 ──

func (r *Repository) GetTestPlans(projectID string) []model.TestPlan {
	var items []model.TestPlan
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) CreateTestPlan(p *model.TestPlan) {
	if p.ID == "" {
		p.ID = fmt.Sprintf("tplan-%d", time.Now().UnixNano())
	}
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if p.UpdatedAt == "" {
		p.UpdatedAt = p.CreatedAt
	}
	if p.Status == "" {
		p.Status = "draft"
	}
	r.db.Create(p)
}

func (r *Repository) UpdateTestPlan(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.TestPlan{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteTestPlan(id string) bool {
	return r.db.Delete(&model.TestPlan{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) GetTestEnvironments(projectID string) []model.TestEnvironment {
	var items []model.TestEnvironment
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) CreateTestEnvironment(e *model.TestEnvironment) {
	if e.ID == "" {
		e.ID = fmt.Sprintf("tenv-%d", time.Now().UnixNano())
	}
	if e.CreatedAt == "" {
		e.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if e.UpdatedAt == "" {
		e.UpdatedAt = e.CreatedAt
	}
	if e.Status == "" {
		e.Status = "active"
	}
	omits := []string{}
	if e.ConfigJSON == "" {
		omits = append(omits, "ConfigJSON")
	}
	if len(omits) > 0 {
		r.db.Omit(omits...).Create(e)
	} else {
		r.db.Create(e)
	}
}

func (r *Repository) UpdateTestEnvironment(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.TestEnvironment{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteTestEnvironment(id string) bool {
	return r.db.Delete(&model.TestEnvironment{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) GetTestReports(projectID string) []model.TestReport {
	var items []model.TestReport
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) CreateTestReport(rp *model.TestReport) {
	if rp.ID == "" {
		rp.ID = fmt.Sprintf("trpt-%d", time.Now().UnixNano())
	}
	if rp.GeneratedAt == "" {
		rp.GeneratedAt = time.Now().Format(time.RFC3339)
	}
	if rp.CreatedAt == "" {
		rp.CreatedAt = rp.GeneratedAt
	}
	r.db.Create(rp)
}

func (r *Repository) GetTestCasesByProject(projectID string) []model.TestCase {
	var items []model.TestCase
	r.db.Where("project_id = ?", projectID).Find(&items)
	return items
}

// ── 部署深化 ──

func (r *Repository) GetDeployChecklists(projectID string) []model.DeployChecklist {
	var items []model.DeployChecklist
	r.db.Where("project_id = ?", projectID).Order("created_at").Find(&items)
	return items
}

func (r *Repository) CreateDeployChecklist(cl *model.DeployChecklist) {
	if cl.ID == "" {
		cl.ID = fmt.Sprintf("dcl-%d", time.Now().UnixNano())
	}
	if cl.CreatedAt == "" {
		cl.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if cl.CheckStatus == "" {
		cl.CheckStatus = "unchecked"
	}
	r.db.Create(cl)
}

func (r *Repository) UpdateDeployChecklist(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.DeployChecklist{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteDeployChecklist(id string) bool {
	return r.db.Delete(&model.DeployChecklist{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) GetRollbackPlans(projectID string) []model.RollbackPlan {
	var items []model.RollbackPlan
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) CreateRollbackPlan(rp *model.RollbackPlan) {
	if rp.ID == "" {
		rp.ID = fmt.Sprintf("rback-%d", time.Now().UnixNano())
	}
	if rp.CreatedAt == "" {
		rp.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if rp.UpdatedAt == "" {
		rp.UpdatedAt = rp.CreatedAt
	}
	omits := []string{}
	if rp.StepsJSON == "" {
		omits = append(omits, "StepsJSON")
	}
	if len(omits) > 0 {
		r.db.Omit(omits...).Create(rp)
	} else {
		r.db.Create(rp)
	}
}

func (r *Repository) UpdateRollbackPlan(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.RollbackPlan{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ── 结项管理 ──

func (r *Repository) GetProjectClosures(projectID string) []model.ProjectClosure {
	var items []model.ProjectClosure
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) GetProjectClosure(id string) (model.ProjectClosure, bool) {
	var cl model.ProjectClosure
	if r.db.First(&cl, "id = ?", id).Error != nil {
		return cl, false
	}
	return cl, true
}

func (r *Repository) CreateProjectClosure(cl *model.ProjectClosure) {
	if cl.ID == "" {
		cl.ID = fmt.Sprintf("pcl-%d", time.Now().UnixNano())
	}
	if cl.RequestedAt == "" {
		cl.RequestedAt = time.Now().Format(time.RFC3339)
	}
	if cl.CreatedAt == "" {
		cl.CreatedAt = cl.RequestedAt
	}
	if cl.UpdatedAt == "" {
		cl.UpdatedAt = cl.CreatedAt
	}
	if cl.Status == "" {
		cl.Status = "draft"
	}
	r.db.Create(cl)
}

func (r *Repository) UpdateProjectClosure(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectClosure{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ── 工时管理 ──

func (r *Repository) GetTimeEntries(projectID string) []model.TimeEntry {
	var items []model.TimeEntry
	q := r.db
	if projectID != "" {
		q = q.Where("project_id = ?", projectID)
	}
	q.Order("date DESC, created_at DESC").Find(&items)
	return items
}

func (r *Repository) CreateTimeEntry(te *model.TimeEntry) {
	if te.ID == "" {
		te.ID = fmt.Sprintf("te-%d", time.Now().UnixNano())
	}
	if te.CreatedAt == "" {
		te.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if te.UpdatedAt == "" {
		te.UpdatedAt = te.CreatedAt
	}
	if te.Status == "" {
		te.Status = "pending"
	}
	r.db.Create(te)
}

func (r *Repository) UpdateTimeEntry(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.TimeEntry{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteTimeEntry(id string) bool {
	return r.db.Delete(&model.TimeEntry{}, "id = ?", id).RowsAffected > 0
}

// ── 采购管理 ──

func (r *Repository) GetProcurements(projectID string) []model.Procurement {
	var items []model.Procurement
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) CreateProcurement(p *model.Procurement) {
	if p.ID == "" {
		p.ID = fmt.Sprintf("proc-%d", time.Now().UnixNano())
	}
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if p.UpdatedAt == "" {
		p.UpdatedAt = p.CreatedAt
	}
	if p.Status == "" {
		p.Status = "planned"
	}
	if p.Quantity <= 0 {
		p.Quantity = 1
	}
	if p.TotalAmount <= 0 && p.UnitPrice > 0 {
		p.TotalAmount = p.UnitPrice * p.Quantity
	}
	r.db.Create(p)
}

func (r *Repository) UpdateProcurement(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.Procurement{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteProcurement(id string) bool {
	return r.db.Delete(&model.Procurement{}, "id = ?", id).RowsAffected > 0
}

// ── 资源分配辅助（结项释放用） ──

func (r *Repository) ReleaseProjectResources(projectID string) int {
	result := r.db.Model(&model.ResourceAllocation{}).
		Where("project_id = ? AND status != ?", projectID, "released").
		Update("status", "released")
	return int(result.RowsAffected)
}
