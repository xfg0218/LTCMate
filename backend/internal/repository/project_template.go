package repository

// ═══════════════════════════════════════════
// PL2 项目模板体系 — Repository（#115）
// 覆盖：project_templates / template_milestones /
//       template_tasks / template_risk_checks
//
// 设计依据 docs/project-lifecycle-design-2026-09-18.md：
//   §3.2 "系统从模板生成初始任务，项目经理只调整例外"
//   §5.2 #2 "G1 通过后根据项目模板生成任务、里程碑和风险检查项；
//           模板可调整，但系统保留基线版本"
//
// 实例化语义：以项目启动日为基准，按 OffsetDays 计算里程碑计划日、
// 任务开始/到期日；任务的 MilestoneRef 解析为新建里程碑的真实 ID。
// 幂等性由 projects.template_id 标记保证（#7：已实例化项目重复调用直接跳过）。
// ═══════════════════════════════════════════

import (
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"

	"ltcmate/internal/model"
)

// ── ProjectTemplate ─────────────────────────────────────

// GetProjectTemplates 返回全部模板（含各子项计数），可按项目类型过滤
func (r *Repository) GetProjectTemplates(projectType string) []model.ProjectTemplate {
	var items []model.ProjectTemplate
	q := r.db.Order("is_default DESC, created_at DESC")
	if projectType != "" {
		q = q.Where("project_type = ?", projectType)
	}
	q.Find(&items)
	for i := range items {
		items[i].MilestoneCount = r.countTemplateMilestones(items[i].ID)
		items[i].TaskCount = r.countTemplateTasks(items[i].ID)
		items[i].RiskCheckCount = r.countTemplateRiskChecks(items[i].ID)
	}
	return items
}

// GetProjectTemplate 单条模板
func (r *Repository) GetProjectTemplate(id string) (*model.ProjectTemplate, bool) {
	var t model.ProjectTemplate
	if err := r.db.First(&t, "id = ?", id).Error; err != nil {
		return nil, false
	}
	t.MilestoneCount = r.countTemplateMilestones(id)
	t.TaskCount = r.countTemplateTasks(id)
	t.RiskCheckCount = r.countTemplateRiskChecks(id)
	return &t, true
}

// CreateProjectTemplate 新建模板
func (r *Repository) CreateProjectTemplate(t *model.ProjectTemplate) error {
	if t.ID == "" {
		t.ID = fmt.Sprintf("ptpl-%d", time.Now().UnixNano())
	}
	now := time.Now().Format(time.RFC3339)
	if t.CreatedAt == "" {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	if t.Status == "" {
		t.Status = "active"
	}
	// 设为默认时，取消同类型其它默认模板
	if t.IsDefault && t.ProjectType != "" {
		r.db.Model(&model.ProjectTemplate{}).
			Where("project_type = ? AND id <> ?", t.ProjectType, t.ID).
			Update("is_default", false)
	}
	return r.db.Create(t).Error
}

// UpdateProjectTemplate 更新模板
func (r *Repository) UpdateProjectTemplate(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectTemplate{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// DeleteProjectTemplate 删除模板及其所有子项（级联）
func (r *Repository) DeleteProjectTemplate(id string) bool {
	r.db.Where("template_id = ?", id).Delete(&model.TemplateMilestone{})
	r.db.Where("template_id = ?", id).Delete(&model.TemplateTask{})
	r.db.Where("template_id = ?", id).Delete(&model.TemplateRiskCheck{})
	return r.db.Delete(&model.ProjectTemplate{}, "id = ?", id).RowsAffected > 0
}

// ── TemplateMilestone ───────────────────────────────────

func (r *Repository) countTemplateMilestones(templateID string) int {
	var n int64
	r.db.Model(&model.TemplateMilestone{}).Where("template_id = ?", templateID).Count(&n)
	return int(n)
}

// GetTemplateMilestones 返回模板里程碑（按 sort_order），解析 deliverables JSON
func (r *Repository) GetTemplateMilestones(templateID string) []model.TemplateMilestone {
	var items []model.TemplateMilestone
	r.db.Where("template_id = ?", templateID).Order("sort_order ASC, created_at ASC").Find(&items)
	for i := range items {
		if items[i].DeliverablesJSON != "" {
			_ = json.Unmarshal([]byte(items[i].DeliverablesJSON), &items[i].Deliverables)
		}
	}
	return items
}

// CreateTemplateMilestone 新建模板里程碑
func (r *Repository) CreateTemplateMilestone(m *model.TemplateMilestone) error {
	if m.ID == "" {
		m.ID = fmt.Sprintf("tplms-%d", time.Now().UnixNano())
	}
	if m.CreatedAt == "" {
		m.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(m.Deliverables) > 0 {
		b, _ := json.Marshal(m.Deliverables)
		m.DeliverablesJSON = string(b)
	}
	if m.DeliverablesJSON == "" {
		m.DeliverablesJSON = "[]"
	}
	return r.db.Create(m).Error
}

// UpdateTemplateMilestone 更新模板里程碑
func (r *Repository) UpdateTemplateMilestone(id string, updates map[string]interface{}) bool {
	if dv, ok := updates["deliverables"]; ok {
		b, _ := json.Marshal(dv)
		updates["deliverables"] = string(b)
	}
	return r.db.Model(&model.TemplateMilestone{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// DeleteTemplateMilestone 删除模板里程碑
func (r *Repository) DeleteTemplateMilestone(id string) bool {
	return r.db.Delete(&model.TemplateMilestone{}, "id = ?", id).RowsAffected > 0
}

// ── TemplateTask ────────────────────────────────────────

func (r *Repository) countTemplateTasks(templateID string) int {
	var n int64
	r.db.Model(&model.TemplateTask{}).Where("template_id = ?", templateID).Count(&n)
	return int(n)
}

// GetTemplateTasks 返回模板任务（按 sort_order）
func (r *Repository) GetTemplateTasks(templateID string) []model.TemplateTask {
	var items []model.TemplateTask
	r.db.Where("template_id = ?", templateID).Order("sort_order ASC, created_at ASC").Find(&items)
	return items
}

// CreateTemplateTask 新建模板任务
func (r *Repository) CreateTemplateTask(t *model.TemplateTask) error {
	if t.ID == "" {
		t.ID = fmt.Sprintf("tpltask-%d", time.Now().UnixNano())
	}
	if t.CreatedAt == "" {
		t.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if t.Priority == "" {
		t.Priority = "medium"
	}
	if t.DurationDays <= 0 {
		t.DurationDays = 1
	}
	return r.db.Create(t).Error
}

// UpdateTemplateTask 更新模板任务
func (r *Repository) UpdateTemplateTask(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.TemplateTask{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// DeleteTemplateTask 删除模板任务
func (r *Repository) DeleteTemplateTask(id string) bool {
	return r.db.Delete(&model.TemplateTask{}, "id = ?", id).RowsAffected > 0
}

// ── TemplateRiskCheck ───────────────────────────────────

func (r *Repository) countTemplateRiskChecks(templateID string) int {
	var n int64
	r.db.Model(&model.TemplateRiskCheck{}).Where("template_id = ?", templateID).Count(&n)
	return int(n)
}

// GetTemplateRiskChecks 返回模板风险检查项（按 sort_order）
func (r *Repository) GetTemplateRiskChecks(templateID string) []model.TemplateRiskCheck {
	var items []model.TemplateRiskCheck
	r.db.Where("template_id = ?", templateID).Order("sort_order ASC, created_at ASC").Find(&items)
	return items
}

// CreateTemplateRiskCheck 新建模板风险检查项
func (r *Repository) CreateTemplateRiskCheck(rc *model.TemplateRiskCheck) error {
	if rc.ID == "" {
		rc.ID = fmt.Sprintf("tplrisk-%d", time.Now().UnixNano())
	}
	if rc.CreatedAt == "" {
		rc.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if rc.DefaultLevel == "" {
		rc.DefaultLevel = "medium"
	}
	return r.db.Create(rc).Error
}

// UpdateTemplateRiskCheck 更新模板风险检查项
func (r *Repository) UpdateTemplateRiskCheck(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.TemplateRiskCheck{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// DeleteTemplateRiskCheck 删除模板风险检查项
func (r *Repository) DeleteTemplateRiskCheck(id string) bool {
	return r.db.Delete(&model.TemplateRiskCheck{}, "id = ?", id).RowsAffected > 0
}

// ── 实例化：模板 → 项目对象 ─────────────────────────────

// TemplateInstantiationResult 实例化结果统计
type TemplateInstantiationResult struct {
	Milestones int `json:"milestones"`
	Tasks      int `json:"tasks"`
	Risks      int `json:"risks"`
}

// parseTemplateDate 解析项目启动日，兼容 RFC3339 / "2006-01-02 15:04" / "2006-01-02"
func parseTemplateDate(s string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// ResolveProjectManagerUserID #8 将项目经理值解析为用户 ID：
// 值本身是用户 ID 时直查；存量数据存姓名时仅唯一在职匹配才认，歧义/无法解析返回空。
func (r *Repository) ResolveProjectManagerUserID(pm string) string {
	if pm == "" {
		return ""
	}
	if u := r.GetUserByID(pm); u != nil {
		return u.ID
	}
	var matches []model.User
	r.db.Where("name = ? AND status = 1", pm).Find(&matches)
	if len(matches) == 1 {
		return matches[0].ID
	}
	return ""
}

// InstantiateFromTemplate 依据模板为项目生成里程碑、任务、风险检查项。
// startDate 为空或不可解析时以当前时间为基准。返回各类生成数量。
// #7：整体在事务中执行（任一写入失败全部回滚）；项目已实例化（TemplateID 非空）时幂等跳过；
// 任务默认指派项目经理（PM 值为用户 ID 或唯一匹配的在职用户姓名）。
// 里程碑/任务/风险 ID 预分配（base+索引偏移）以避免循环内 UnixNano 碰撞，
// 并使任务能通过 MilestoneRef 关联到新建里程碑的真实 ID。
func (r *Repository) InstantiateFromTemplate(projectID, templateID, startDate string) (TemplateInstantiationResult, error) {
	proj, ok := r.GetProject(projectID)
	if !ok {
		return TemplateInstantiationResult{}, fmt.Errorf("项目不存在：%s", projectID)
	}
	if proj.TemplateID != "" {
		return TemplateInstantiationResult{}, nil // 已实例化，幂等跳过
	}
	base, ok := parseTemplateDate(startDate)
	if !ok {
		base = time.Now()
	}
	// 解析项目经理为默认任务指派人（#8 统一解析：ID 或唯一在职姓名）
	assigneeID := r.ResolveProjectManagerUserID(proj.ProjectManager)
	result := TemplateInstantiationResult{}
	seq := time.Now().UnixNano()
	now := time.Now().Format(time.RFC3339)

	err := r.db.Transaction(func(tx *gorm.DB) error {
		// 1) 里程碑：记录 TemplateMilestone.ID → 新建 ProjectMilestone.ID 的映射
		refToMilestoneID := map[string]string{}
		for i, tm := range r.GetTemplateMilestones(templateID) {
			msID := fmt.Sprintf("ms-%d", seq+int64(i))
			refToMilestoneID[tm.ID] = msID
			m := model.ProjectMilestone{
				ID:           msID,
				ProjectID:    projectID,
				Name:         tm.Name,
				Description:  tm.Description,
				PlannedDate:  base.AddDate(0, 0, tm.OffsetDays).Format("2006-01-02"),
				Status:       "planned",
				Deliverables: tm.Deliverables,
				IsCritical:   tm.IsCritical,
				SortOrder:    tm.SortOrder,
				CreatedAt:    now,
			}
			if len(m.Deliverables) > 0 {
				b, _ := json.Marshal(m.Deliverables)
				m.DeliverablesJSON = string(b)
			}
			if err := tx.Create(&m).Error; err != nil {
				return err
			}
			result.Milestones++
		}

		// 2) 任务：MilestoneRef 解析为真实里程碑 ID；开始/到期日按偏移计算
		for i, tt := range r.GetTemplateTasks(templateID) {
			taskID := fmt.Sprintf("ptask-%d", seq+int64(1000+i))
			start := base.AddDate(0, 0, tt.OffsetDays)
			due := start.AddDate(0, 0, tt.DurationDays-1)
			if tt.DurationDays <= 0 {
				due = start
			}
			t := model.ProjectTask{
				ID:           taskID,
				ProjectID:    projectID,
				Title:        tt.Title,
				Description:  tt.Description,
				TaskType:     tt.TaskType,
				Status:       "todo",
				Priority:     tt.Priority,
				PlannedHours: tt.PlannedHours,
				AssigneeID:   assigneeID,
				StartDate:    start.Format("2006-01-02"),
				DueDate:      due.Format("2006-01-02"),
				SortOrder:    tt.SortOrder,
				CreatedAt:    now,
			}
			if tt.MilestoneRef != "" {
				if mid, ok := refToMilestoneID[tt.MilestoneRef]; ok {
					t.MilestoneID = mid
				}
			}
			if err := tx.Create(&t).Error; err != nil {
				return err
			}
			result.Tasks++
		}

		// 3) 风险检查项：DefaultLevel 映射为 probability/impact 供 calcRiskLevel 计算
		for i, tr := range r.GetTemplateRiskChecks(templateID) {
			riskID := fmt.Sprintf("risk-%d", seq+int64(2000+i))
			prob, impact := levelToProbImpact(tr.DefaultLevel)
			rk := model.ProjectRisk{
				ID:               riskID,
				ProjectID:        projectID,
				Title:            tr.Title,
				Description:      tr.Description,
				RiskCategory:     tr.RiskCategory,
				Probability:      prob,
				Impact:           impact,
				ResponseStrategy: tr.ResponseStrategy,
				Status:           "identified",
				IdentifiedAt:     now,
				CreatedAt:        now,
			}
			rk.RiskLevel = calcRiskLevel(rk.Probability, rk.Impact)
			if err := tx.Omit("AlertedAt").Create(&rk).Error; err != nil {
				return err
			}
			result.Risks++
		}

		// 实例化标记（幂等依据）
		return tx.Model(&model.Project{}).Where("id = ?", projectID).Update("template_id", templateID).Error
	})
	if err != nil {
		return TemplateInstantiationResult{}, err
	}
	return result, nil
}

// levelToProbImpact 将模板默认风险等级映射为 (probability, impact)，
// 使 CreateProjectRisk 内的 calcRiskLevel 得到与等级一致的结果。
func levelToProbImpact(level string) (string, string) {
	switch level {
	case "critical":
		return "high", "high"
	case "high":
		return "high", "medium"
	case "low":
		return "low", "low"
	default: // medium
		return "medium", "medium"
	}
}
