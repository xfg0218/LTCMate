package repository

import (
	"encoding/json"
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 增量4：阶段10 项目交付闭环（事项#336-414 + A10）
// ═══════════════════════════════════════════

// GetProjectByContractID 按合同查项目（A10-01 自动立项幂等判断）
func (r *Repository) GetProjectByContractID(contractID string) *model.Project {
	var p model.Project
	if err := r.db.Where("contract_id = ?", contractID).First(&p).Error; err != nil {
		return nil
	}
	return &p
}

// GetProjectRisksByProject 全量风险（交付调度器风险规则引擎用）
func (r *Repository) GetAllProjectRisks() []model.ProjectRisk {
	var items []model.ProjectRisk
	r.db.Order("created_at DESC").Find(&items)
	return items
}

// GetAllProjectMilestones 全量里程碑（交付调度器扫描 + 项目组合页批量加载共用；
// P2 性能修复：组合页原逐项目 N+1 请求改为单次批量，含 Deliverables 解析）
func (r *Repository) GetAllProjectMilestones() []model.ProjectMilestone {
	var items []model.ProjectMilestone
	r.db.Order("planned_date ASC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].DeliverablesJSON), &items[i].Deliverables)
	}
	return items
}

// GetBug 按 ID 查缺陷（A10-06 通知补全上下文）
func (r *Repository) GetBug(id string) (model.Bug, bool) {
	var b model.Bug
	if r.db.First(&b, "id = ?", id).Error != nil {
		return b, false
	}
	return b, true
}

// DeleteDeploymentRecord 删除部署记录
func (r *Repository) DeleteDeploymentRecord(id string) bool {
	return r.db.Delete(&model.DeploymentRecord{}, "id = ?", id).RowsAffected > 0
}

// DeleteTrainingRecord 删除培训记录
func (r *Repository) DeleteTrainingRecord(id string) bool {
	return r.db.Delete(&model.TrainingRecord{}, "id = ?", id).RowsAffected > 0
}

// ═══════════════════════════════════════════
// Sprint11：调度器组辅助函数
// ═══════════════════════════════════════════

// GetAllProjectTasks 全量项目任务（任务到期提醒调度器用）
func (r *Repository) GetAllProjectTasks() []model.ProjectTask {
	var items []model.ProjectTask
	r.db.Order("due_date ASC").Find(&items)
	return items
}

// GetActiveProjects 获取活跃项目（周报/月报提醒用）
func (r *Repository) GetActiveProjects() []model.Project {
	var projects []model.Project
	r.db.Where("status IN ?", []string{"active", "in_progress"}).Find(&projects)
	return projects
}

// HasWeeklyReportForWeek 检查指定项目指定周期是否已有周报
func (r *Repository) HasWeeklyReportForWeek(projectID, reportPeriod string) bool {
	var count int64
	r.db.Model(&model.WeeklyReport{}).Where("project_id = ? AND report_period = ?", projectID, reportPeriod).Count(&count)
	return count > 0
}

// HasMonthlyReport 检查指定项目指定月份是否已有月报
func (r *Repository) HasMonthlyReport(projectID, reportPeriod string) bool {
	var count int64
	r.db.Model(&model.MonthlyReport{}).Where("project_id = ? AND report_period = ?", projectID, reportPeriod).Count(&count)
	return count > 0
}

// GetRecentlyOccurredRisks 获取最近发生的风险（风险预警增强用）
func (r *Repository) GetRecentlyOccurredRisks(since time.Time) []model.ProjectRisk {
	var risks []model.ProjectRisk
	r.db.Where("status = ? AND updated_at > ?", "occurred", since.Format(time.RFC3339)).Find(&risks)
	return risks
}

// GetRecentHighRisks 获取近期新增的高风险（风险预警增强用）
func (r *Repository) GetRecentHighRisks(since time.Time) []model.ProjectRisk {
	var risks []model.ProjectRisk
	r.db.Where("(risk_level = ? OR risk_level = ?) AND created_at > ?", "high", "critical", since.Format(time.RFC3339)).Find(&risks)
	return risks
}
