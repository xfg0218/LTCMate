package repository

import (
	"errors"
	"fmt"
	"time"

	"ltcmate/internal/model"
)

// ────────────────────────────────────────────────────────────
// 工作日报/周报（销售/售前/交付/售后四角色，关联业务实体）
// ────────────────────────────────────────────────────────────

var workReportRoleTypes = map[string]bool{"sales": true, "presales": true, "delivery": true, "support": true}

func validateWorkReport(w *model.WorkReport) error {
	if w.ReportType != "daily" && w.ReportType != "weekly" {
		return errors.New("reportType 必须为 daily 或 weekly")
	}
	if !workReportRoleTypes[w.RoleType] {
		return errors.New("roleType 必须为 sales/presales/delivery/support")
	}
	if w.ReportDate == "" {
		return errors.New("reportDate 不能为空（日报=日期，周报=周次如 2026-W36）")
	}
	if w.Done == "" {
		return errors.New("已完成工作不能为空")
	}
	if w.CustomerID == "" && w.OpportunityID == "" && w.ProjectID == "" && w.TicketID == "" {
		return errors.New("至少关联一个业务实体（客户/商机/项目/工单）")
	}
	return nil
}

// fillWorkReportNames 按关联实体 ID 回填名称；onlyMissing=true 时仅补空字段
func (r *Repository) fillWorkReportNames(w *model.WorkReport, onlyMissing bool) {
	if w.CustomerID != "" && (!onlyMissing || w.CustomerName == "") {
		if c := r.GetCustomer(w.CustomerID); c != nil {
			w.CustomerName = c.Name
		}
	}
	if w.OpportunityID != "" && (!onlyMissing || w.OpportunityName == "") {
		if o := r.GetOpportunity(w.OpportunityID); o != nil {
			w.OpportunityName = o.Name
		}
	}
	if w.ProjectID != "" && (!onlyMissing || w.ProjectName == "") {
		if p, ok := r.GetProject(w.ProjectID); ok {
			w.ProjectName = p.Name
		}
	}
	if w.TicketID != "" && (!onlyMissing || w.TicketNumber == "") {
		if t, ok := r.GetSupportTicket(w.TicketID); ok {
			w.TicketNumber = t.TicketNumber
		}
	}
}

// FillWorkReportNames 覆盖式回填（供 handler 更新关联实体时使用）
func (r *Repository) FillWorkReportNames(w *model.WorkReport) {
	r.fillWorkReportNames(w, false)
}

func (r *Repository) CreateWorkReport(w *model.WorkReport) error {
	if err := validateWorkReport(w); err != nil {
		return err
	}
	if w.ID == "" {
		w.ID = fmt.Sprintf("wrk-%d", time.Now().UnixNano())
	}
	if w.Status == "" {
		w.Status = "draft"
	}
	now := time.Now().Format(time.RFC3339)
	if w.CreatedAt == "" {
		w.CreatedAt = now
	}
	w.UpdatedAt = now
	r.fillWorkReportNames(w, true)
	return r.db.Create(w).Error
}

// WorkReportFilter 列表过滤条件（全部可选）
type WorkReportFilter struct {
	ReportType    string `form:"reportType"`
	RoleType      string `form:"roleType"`
	Status        string `form:"status"`
	AuthorID      string `form:"authorId"`
	CustomerID    string `form:"customerId"`
	OpportunityID string `form:"opportunityId"`
	ProjectID     string `form:"projectId"`
	TicketID      string `form:"ticketId"`
	ReportDate    string `form:"reportDate"` // 精确匹配（某天或某周次）
}

func (r *Repository) ListWorkReports(f WorkReportFilter) []model.WorkReport {
	q := r.db.Model(&model.WorkReport{})
	if f.ReportType != "" {
		q = q.Where("report_type = ?", f.ReportType)
	}
	if f.RoleType != "" {
		q = q.Where("role_type = ?", f.RoleType)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.AuthorID != "" {
		q = q.Where("author_id = ?", f.AuthorID)
	}
	if f.CustomerID != "" {
		q = q.Where("customer_id = ?", f.CustomerID)
	}
	if f.OpportunityID != "" {
		q = q.Where("opportunity_id = ?", f.OpportunityID)
	}
	if f.ProjectID != "" {
		q = q.Where("project_id = ?", f.ProjectID)
	}
	if f.TicketID != "" {
		q = q.Where("ticket_id = ?", f.TicketID)
	}
	if f.ReportDate != "" {
		q = q.Where("report_date = ?", f.ReportDate)
	}
	var list []model.WorkReport
	q.Order("report_date DESC, created_at DESC").Find(&list)
	return list
}

func (r *Repository) GetWorkReport(id string) (*model.WorkReport, bool) {
	var w model.WorkReport
	if err := r.db.Where("id = ?", id).First(&w).Error; err != nil {
		return nil, false
	}
	return &w, true
}

func (r *Repository) UpdateWorkReport(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.WorkReport{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteWorkReport(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.WorkReport{}).RowsAffected > 0
}

// WorkReportSummary 指定日期/周次各角色提交情况（用于"谁还没交"）
func (r *Repository) WorkReportSummary(reportType, reportDate string) map[string]interface{} {
	out := map[string]interface{}{"reportType": reportType, "reportDate": reportDate}
	roles := []string{"sales", "presales", "delivery", "support"}
	byRole := []map[string]interface{}{}
	for _, role := range roles {
		var submitted int64
		r.db.Model(&model.WorkReport{}).
			Where("report_type = ? AND role_type = ? AND report_date = ? AND status = ?", reportType, role, reportDate, "submitted").
			Count(&submitted)
		var authors []string
		r.db.Model(&model.WorkReport{}).
			Where("report_type = ? AND role_type = ? AND report_date = ? AND status = ?", reportType, role, reportDate, "submitted").
			Distinct("author_name").Pluck("author_name", &authors)
		byRole = append(byRole, map[string]interface{}{
			"roleType": role, "submitted": submitted, "authors": authors,
		})
	}
	out["byRole"] = byRole
	return out
}
