package repository

// ═══════════════════════════════════════════
// PL1 项目全周期治理薄层 — Repository
// 覆盖：project_stage_gates / gate_conditions /
//       project_baselines / project_health_snapshots
// ═══════════════════════════════════════════

import (
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"

	"ltcmate/internal/model"
)

// ── ProjectStageGate ────────────────────────────────────

// GetProjectStageGates 返回项目所有阶段门决定（按 gate_code 升序）
func (r *Repository) GetProjectStageGates(projectID string) []model.ProjectStageGate {
	var items []model.ProjectStageGate
	r.db.Where("project_id = ?", projectID).Order("gate_code ASC").Find(&items)
	for i := range items {
		_ = json.Unmarshal([]byte(items[i].EvidenceJSON), &items[i].Evidence)
		_ = json.Unmarshal([]byte(items[i].ArtifactsJSON), &items[i].Artifacts)
	}
	return items
}

// GetProjectStageGate 按项目+门代码取唯一记录
func (r *Repository) GetProjectStageGate(projectID, gateCode string) (*model.ProjectStageGate, bool) {
	var g model.ProjectStageGate
	if err := r.db.Where("project_id = ? AND gate_code = ?", projectID, gateCode).First(&g).Error; err != nil {
		return nil, false
	}
	_ = json.Unmarshal([]byte(g.EvidenceJSON), &g.Evidence)
	_ = json.Unmarshal([]byte(g.ArtifactsJSON), &g.Artifacts)
	return &g, true
}

// CreateProjectStageGate 新建阶段门记录（pending 状态）
func (r *Repository) CreateProjectStageGate(g *model.ProjectStageGate) error {
	if g.ID == "" {
		g.ID = fmt.Sprintf("gate-%d", time.Now().UnixNano())
	}
	now := time.Now().Format(time.RFC3339)
	if g.CreatedAt == "" {
		g.CreatedAt = now
	}
	g.UpdatedAt = now
	if g.Status == "" {
		g.Status = model.StageGateStatusPending
	}
	if len(g.Evidence) > 0 {
		b, _ := json.Marshal(g.Evidence)
		g.EvidenceJSON = string(b)
	}
	if g.EvidenceJSON == "" {
		g.EvidenceJSON = "[]"
	}
	if len(g.Artifacts) > 0 {
		b, _ := json.Marshal(g.Artifacts)
		g.ArtifactsJSON = string(b)
	}
	if g.ArtifactsJSON == "" {
		g.ArtifactsJSON = "{}"
	}
	return r.db.Create(g).Error
}

// UpdateProjectStageGate 更新阶段门决定
func (r *Repository) UpdateProjectStageGate(id string, updates map[string]interface{}) bool {
	if ev, ok := updates["evidence"]; ok {
		b, _ := json.Marshal(ev)
		updates["evidence"] = string(b)
	}
	if af, ok := updates["artifacts"]; ok {
		b, _ := json.Marshal(af)
		updates["artifacts"] = string(b)
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectStageGate{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ── GateCondition ───────────────────────────────────────

// GetGateConditions 按阶段门取整改行动项
func (r *Repository) GetGateConditions(gateID string) []model.GateCondition {
	var items []model.GateCondition
	r.db.Where("gate_id = ?", gateID).Order("due_date ASC, created_at ASC").Find(&items)
	return items
}

// GetProjectGateConditions 按项目取所有整改行动项
func (r *Repository) GetProjectGateConditions(projectID string) []model.GateCondition {
	var items []model.GateCondition
	r.db.Where("project_id = ?", projectID).Order("due_date ASC, created_at ASC").Find(&items)
	return items
}

// GetOpenGateConditionsByOwner 取某用户未完成的整改行动项（"我的工作"视图用）
func (r *Repository) GetOpenGateConditionsByOwner(ownerID string) []model.GateCondition {
	var items []model.GateCondition
	r.db.Where("owner_id = ? AND status IN ?", ownerID,
		[]string{model.GateConditionStatusOpen, model.GateConditionStatusInProgress, model.GateConditionStatusOverdue}).
		Order("due_date ASC").Find(&items)
	return items
}

// CreateGateCondition 新建整改行动项
func (r *Repository) CreateGateCondition(gc *model.GateCondition) error {
	if gc.ID == "" {
		gc.ID = fmt.Sprintf("gc-%d", time.Now().UnixNano())
	}
	now := time.Now().Format(time.RFC3339)
	if gc.CreatedAt == "" {
		gc.CreatedAt = now
	}
	gc.UpdatedAt = now
	if gc.Status == "" {
		gc.Status = model.GateConditionStatusOpen
	}
	return r.db.Create(gc).Error
}

// UpdateGateCondition 更新整改行动项
func (r *Repository) UpdateGateCondition(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.GateCondition{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// GetGateCondition 单条
func (r *Repository) GetGateCondition(id string) (*model.GateCondition, bool) {
	var gc model.GateCondition
	if err := r.db.First(&gc, "id = ?", id).Error; err != nil {
		return nil, false
	}
	return &gc, true
}

// ── AcceptanceCondition 验收条件通过整改行动项 ─────────────

// GetAcceptanceConditions 取验收项所有条件
func (r *Repository) GetAcceptanceConditions(acceptanceID string) []model.AcceptanceCondition {
	var items []model.AcceptanceCondition
	r.db.Where("acceptance_id = ?", acceptanceID).Order("created_at ASC").Find(&items)
	return items
}

// CreateAcceptanceCondition 新建验收条件
func (r *Repository) CreateAcceptanceCondition(ac *model.AcceptanceCondition) error {
	if ac.ID == "" {
		ac.ID = fmt.Sprintf("ac-%d", time.Now().UnixNano())
	}
	now := time.Now().Format(time.RFC3339)
	ac.CreatedAt = now
	ac.UpdatedAt = now
	if ac.Status == "" {
		ac.Status = "open"
	}
	return r.db.Create(ac).Error
}

// UpdateAcceptanceCondition 更新验收条件
func (r *Repository) UpdateAcceptanceCondition(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.AcceptanceCondition{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// GetAcceptanceCondition 单条
func (r *Repository) GetAcceptanceCondition(id string) (*model.AcceptanceCondition, bool) {
	var ac model.AcceptanceCondition
	if err := r.db.First(&ac, "id = ?", id).Error; err != nil {
		return nil, false
	}
	return &ac, true
}

// ── ProjectBaseline ─────────────────────────────────────

// GetProjectBaselines 取项目所有基线版本（按版本号降序）
func (r *Repository) GetProjectBaselines(projectID string) []model.ProjectBaseline {
	var items []model.ProjectBaseline
	r.db.Where("project_id = ?", projectID).Order("version DESC").Find(&items)
	for i := range items {
		_ = json.Unmarshal([]byte(items[i].ScheduleSnapshotJSON), &items[i].ScheduleSnapshot)
		_ = json.Unmarshal([]byte(items[i].CostSnapshotJSON), &items[i].CostSnapshot)
	}
	return items
}

// GetLatestProjectBaseline 取最新基线
func (r *Repository) GetLatestProjectBaseline(projectID string) (*model.ProjectBaseline, bool) {
	var b model.ProjectBaseline
	if err := r.db.Where("project_id = ?", projectID).Order("version DESC").First(&b).Error; err != nil {
		return nil, false
	}
	_ = json.Unmarshal([]byte(b.ScheduleSnapshotJSON), &b.ScheduleSnapshot)
	_ = json.Unmarshal([]byte(b.CostSnapshotJSON), &b.CostSnapshot)
	return &b, true
}

// CreateProjectBaseline 新建基线版本
func (r *Repository) CreateProjectBaseline(b *model.ProjectBaseline) error {
	if b.ID == "" {
		b.ID = fmt.Sprintf("bl-%d", time.Now().UnixNano())
	}
	if b.CreatedAt == "" {
		b.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(b.ScheduleSnapshot) > 0 {
		s, _ := json.Marshal(b.ScheduleSnapshot)
		b.ScheduleSnapshotJSON = string(s)
	}
	if b.ScheduleSnapshotJSON == "" {
		b.ScheduleSnapshotJSON = "{}"
	}
	if len(b.CostSnapshot) > 0 {
		s, _ := json.Marshal(b.CostSnapshot)
		b.CostSnapshotJSON = string(s)
	}
	if b.CostSnapshotJSON == "" {
		b.CostSnapshotJSON = "{}"
	}
	return r.db.Create(b).Error
}

// ── ProjectHealthSnapshot ───────────────────────────────

// GetProjectHealthSnapshots 取健康度趋势（默认最近 90 天）
func (r *Repository) GetProjectHealthSnapshots(projectID string, limit int) []model.ProjectHealthSnapshot {
	if limit <= 0 {
		limit = 90
	}
	var items []model.ProjectHealthSnapshot
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Limit(limit).Find(&items)
	for i := range items {
		_ = json.Unmarshal([]byte(items[i].DimensionsJSON), &items[i].Dimensions)
		_ = json.Unmarshal([]byte(items[i].ReasonsJSON), &items[i].Reasons)
		_ = json.Unmarshal([]byte(items[i].NextActionsJSON), &items[i].NextActions)
	}
	return items
}

// CreateProjectHealthSnapshot 写入健康度快照
func (r *Repository) CreateProjectHealthSnapshot(s *model.ProjectHealthSnapshot) error {
	if s.ID == "" {
		s.ID = fmt.Sprintf("hs-%d", time.Now().UnixNano())
	}
	if s.CreatedAt == "" {
		s.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if s.Source == "" {
		s.Source = "system"
	}
	if len(s.Dimensions) > 0 {
		b, _ := json.Marshal(s.Dimensions)
		s.DimensionsJSON = string(b)
	}
	if s.DimensionsJSON == "" {
		s.DimensionsJSON = "{}"
	}
	if len(s.Reasons) > 0 {
		b, _ := json.Marshal(s.Reasons)
		s.ReasonsJSON = string(b)
	}
	if s.ReasonsJSON == "" {
		s.ReasonsJSON = "[]"
	}
	if len(s.NextActions) > 0 {
		b, _ := json.Marshal(s.NextActions)
		s.NextActionsJSON = string(b)
	}
	if s.NextActionsJSON == "" {
		s.NextActionsJSON = "[]"
	}
	return r.db.Create(s).Error
}

// ── 阶段门推进的事务封装 ────────────────────────────────

// AdvanceStageGateTx 在事务内推进阶段门：
//  1. 校验当前门状态为 pending（防止重复决策）
//  2. 写入决定（passed/conditional_pass/failed）
//  3. conditional_pass 时批量创建 gate_conditions
//  4. passed 时推进 projects.current_gate 与 projects.status
//
// 调用方负责权限校验与产物完整性校验。
func (r *Repository) AdvanceStageGateTx(
	projectID, gateCode, decision, deciderID, comment string,
	artifacts map[string]interface{},
	evidence []string,
	conditions []model.GateCondition,
	nextReviewAt string,
) error {
	return r.Transaction(func(tx *Repository) error {
		// 行锁防止并发决策
		var gate model.ProjectStageGate
		if err := tx.db.Set("gorm:query_option", "FOR UPDATE").
			Where("project_id = ? AND gate_code = ?", projectID, gateCode).
			First(&gate).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return fmt.Errorf("阶段门 %s 尚未创建，请先提交产物", gateCode)
			}
			return err
		}
		if gate.Status != model.StageGateStatusPending {
			return fmt.Errorf("阶段门 %s 已决策（%s），不可重复推进", gateCode, gate.Status)
		}
		if !model.IsValidStageGateStatus(decision) {
			return fmt.Errorf("非法的阶段门决定：%s", decision)
		}

		// #5 前序门校验：放行（passed/conditional_pass）前，全部前序门必须已通过；
		// failed 是否决记录不推进阶段，不受约束。conditional_pass 视同放行。
		if decision == model.StageGateStatusPassed || decision == model.StageGateStatusConditionalPass {
			for _, prev := range predecessorGates(gateCode) {
				var pg model.ProjectStageGate
				err := tx.db.Where("project_id = ? AND gate_code = ?", projectID, prev).First(&pg).Error
				if err == gorm.ErrRecordNotFound {
					return fmt.Errorf("阶段门 %s 不可推进：前序门 %s 尚未决策", gateCode, prev)
				}
				if err != nil {
					return err
				}
				if pg.Status != model.StageGateStatusPassed && pg.Status != model.StageGateStatusConditionalPass {
					return fmt.Errorf("阶段门 %s 不可推进：前序门 %s 未通过（%s）", gateCode, prev, pg.Status)
				}
			}
		}

		now := time.Now().Format(time.RFC3339)
		updates := map[string]interface{}{
			"status":      decision,
			"decider_id":  deciderID,
			"decided_at":  now,
			"comment":     comment,
			"updated_at":  now,
		}
		if len(artifacts) > 0 {
			b, _ := json.Marshal(artifacts)
			updates["artifacts"] = string(b)
		}
		if len(evidence) > 0 {
			b, _ := json.Marshal(evidence)
			updates["evidence"] = string(b)
		}
		if nextReviewAt != "" {
			updates["next_review_at"] = nextReviewAt
		}
		if err := tx.db.Model(&model.ProjectStageGate{}).Where("id = ?", gate.ID).Updates(updates).Error; err != nil {
			return err
		}

		// conditional_pass：批量创建整改行动项
		if decision == model.StageGateStatusConditionalPass {
			if len(conditions) == 0 {
				return fmt.Errorf("有条件通过必须至少拆出一条整改行动项")
			}
			for i := range conditions {
				c := conditions[i]
				c.GateID = gate.ID
				c.ProjectID = projectID
				if c.ID == "" {
					c.ID = fmt.Sprintf("gc-%d-%d", time.Now().UnixNano(), i)
				}
				if c.Status == "" {
					c.Status = model.GateConditionStatusOpen
				}
				if c.CreatedAt == "" {
					c.CreatedAt = now
				}
				c.UpdatedAt = now
				if err := tx.db.Create(&c).Error; err != nil {
					return err
				}
			}
		}

		// passed：推进项目主状态与当前门
		if decision == model.StageGateStatusPassed {
			nextStatus := model.ProjectStatusForGate(gateCode)
			nextGate := nextGateCode(gateCode)
			projUpdates := map[string]interface{}{"updated_at": now}
			if nextStatus != "" {
				projUpdates["status"] = nextStatus
			}
			if nextGate != "" {
				projUpdates["current_gate"] = nextGate
			} else {
				// G4 通过即结项，清空当前门
				projUpdates["current_gate"] = nil
			}
			if err := tx.db.Model(&model.Project{}).Where("id = ?", projectID).Updates(projUpdates).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// predecessorGates 返回某阶段门的全部前序门（G0 无前序）
func predecessorGates(code string) []string {
	switch code {
	case model.StageGateG1:
		return []string{model.StageGateG0}
	case model.StageGateG2:
		return []string{model.StageGateG0, model.StageGateG1}
	case model.StageGateG3:
		return []string{model.StageGateG0, model.StageGateG1, model.StageGateG2}
	case model.StageGateG4:
		return []string{model.StageGateG0, model.StageGateG1, model.StageGateG2, model.StageGateG3}
	}
	return nil
}

// nextGateCode 返回下一个阶段门代码（G4 之后为空）
func nextGateCode(code string) string {
	switch code {
	case model.StageGateG0:
		return model.StageGateG1
	case model.StageGateG1:
		return model.StageGateG2
	case model.StageGateG2:
		return model.StageGateG3
	case model.StageGateG3:
		return model.StageGateG4
	}
	return ""
}

// GetAllStageGates 跨项目取所有阶段门（健康度调度用）
func (r *Repository) GetAllStageGates() []model.ProjectStageGate {
	var items []model.ProjectStageGate
	r.db.Order("project_id, gate_code ASC").Find(&items)
	for i := range items {
		_ = json.Unmarshal([]byte(items[i].EvidenceJSON), &items[i].Evidence)
		_ = json.Unmarshal([]byte(items[i].ArtifactsJSON), &items[i].Artifacts)
	}
	return items
}

// GetAllGateConditions 跨项目取所有阶段门整改项（健康度调度用）
// GetAllPendingStageGates 返回全部待决策阶段门（#6 pending 门滞留扫描用）
func (r *Repository) GetAllPendingStageGates() []model.ProjectStageGate {
	var gates []model.ProjectStageGate
	r.db.Where("status = ?", model.StageGateStatusPending).Find(&gates)
	return gates
}

func (r *Repository) GetAllGateConditions() []model.GateCondition {
	var items []model.GateCondition
	r.db.Order("due_date ASC").Find(&items)
	return items
}

// GetAllAcceptances 跨项目取所有验收记录（健康度调度用）
func (r *Repository) GetAllAcceptances() []model.ProjectAcceptance {
	var items []model.ProjectAcceptance
	r.db.Find(&items)
	for i := range items {
		_ = json.Unmarshal([]byte(items[i].DeliverableIDsJSON), &items[i].DeliverableIDs)
		_ = json.Unmarshal([]byte(items[i].IssuesFoundJSON), &items[i].IssuesFound)
	}
	return items
}

// GetAllAcceptanceConditions 跨项目取所有验收整改项（健康度调度用）
func (r *Repository) GetAllAcceptanceConditions() []model.AcceptanceCondition {
	var items []model.AcceptanceCondition
	r.db.Order("due_date ASC").Find(&items)
	return items
}

// EnsureStageGate 确保某项目的某阶段门记录存在（不存在则创建 pending）
func (r *Repository) EnsureStageGate(projectID, gateCode, ownerID string) (*model.ProjectStageGate, error) {
	if g, ok := r.GetProjectStageGate(projectID, gateCode); ok {
		return g, nil
	}
	g := &model.ProjectStageGate{
		ProjectID: projectID,
		GateCode:  gateCode,
		Status:    model.StageGateStatusPending,
		OwnerID:   ownerID,
	}
	if err := r.CreateProjectStageGate(g); err != nil {
		return nil, err
	}
	return g, nil
}
