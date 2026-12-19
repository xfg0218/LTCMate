package handler

import (
	"fmt"
	"log"
	"strings"
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// PL2 阶段门/验收条件逾期升级调度器
//
// 设计依据 docs/project-lifecycle-design-2026-09-18.md §5.2 规则 #4：
//   "高风险、关键里程碑延期、阶段门条件逾期分别提醒项目经理；
//    三天仍未处理才升级其直属管理者，避免通知轰炸。"
//
// 执行逻辑：
//   1. 自动将到期未完成的阶段门整改项标记为 overdue
//   2. 自动将到期未完成的验收整改项标记为 overdue
//   3. 逾期 ≥3 天 → 通知项目经理（一级升级）
//   4. 逾期 ≥7 天 → 通知项目经理的直属管理者（二级升级）
//   5. 所有通知幂等：通过 Remark 字段记录升级标记，避免重复通知
//
// 每 2 小时执行一次，初始延迟 120 秒。
// ═══════════════════════════════════════════

// StartGateOverdueScheduler 启动阶段门/验收条件逾期升级调度器
func (h *Handler) StartGateOverdueScheduler() {
	runSchedulerWithRecovery("GateOverdue", 120*time.Second, 2*time.Hour, func() {
		h.runGateOverdueJobs()
	})
}

func (h *Handler) runGateOverdueJobs() {
	now := time.Now()

	// 预加载部门列表（用于查找 PM 的上级管理者，避免循环内重复查询）
	depts := h.repo.GetDepartments()

	gcCount := 0
	for _, gc := range h.repo.GetAllGateConditions() {
		if h.processGateConditionOverdue(&gc, now, depts) {
			gcCount++
		}
	}

	acCount := 0
	for _, ac := range h.repo.GetAllAcceptanceConditions() {
		if h.processAcceptanceConditionOverdue(&ac, now, depts) {
			acCount++
		}
	}

	// #6 pending 门滞留扫描：长期未决策的阶段门同样需要升级，不得只扫整改项
	pgCount := 0
	for _, g := range h.repo.GetAllPendingStageGates() {
		if h.processPendingGateOverdue(&g, now, depts) {
			pgCount++
		}
	}

	if gcCount > 0 || acCount > 0 || pgCount > 0 {
		log.Printf("[GateOverdue] scheduler: processed %d gate conditions, %d acceptance conditions, %d pending gates", gcCount, acCount, pgCount)
	}
}

// processPendingGateOverdue #6 处理长期 pending 的阶段门：
// 滞留 ≥7 天提醒项目经理（L1），≥14 天升级直属管理者（L2）。
// 幂等：通过 Todo（ResourceType=stage_gate）去重，避免每轮重复通知。
func (h *Handler) processPendingGateOverdue(g *model.ProjectStageGate, now time.Time, depts []model.Department) bool {
	if g.Status != model.StageGateStatusPending || g.CreatedAt == "" {
		return false
	}
	created, err := parseRetentionTime(g.CreatedAt)
	if err != nil {
		return false
	}
	days := int(now.Sub(created).Hours() / 24)
	if days < 7 {
		return false
	}
	proj, ok := h.repo.GetProject(g.ProjectID)
	if !ok {
		return false
	}
	changed := false
	if !h.repo.TodoExistsByResource("stage_gate", g.ID, "gate_pending_l1") {
		if pm := h.repo.ResolveProjectManagerUserID(proj.ProjectManager); pm != "" {
			h.notifyUser(pm, "project", "P1",
				fmt.Sprintf("阶段门 %s 滞留 %d 天未决策", g.GateCode, days),
				fmt.Sprintf("项目「%s」阶段门 %s 已 pending %d 天，请尽快组织评审决策", proj.Name, g.GateCode, days),
				fmt.Sprintf("/projects/%s", proj.ID), g.ID, "stage_gate")
			h.repo.CreateTodo(model.Todo{
				ID:           fmt.Sprintf("todo-gate-l1-%s", g.ID),
				UserID:       pm,
				Text:         fmt.Sprintf("项目「%s」阶段门 %s 滞留 %d 天，请组织评审决策", proj.Name, g.GateCode, days),
				Due:          now.AddDate(0, 0, 1).Format("2006-01-02"),
				Type:         "gate_pending_l1",
				ResourceType: "stage_gate",
				ResourceID:   g.ID,
			})
			changed = true
		}
	}
	if days >= 14 && !h.repo.TodoExistsByResource("stage_gate", g.ID, "gate_pending_l2") {
		if mgr := h.findManagerOfUser(h.repo.ResolveProjectManagerUserID(proj.ProjectManager), depts); mgr != "" {
			h.notifyUser(mgr, "project", "P0",
				fmt.Sprintf("阶段门 %s 滞留 %d 天已升级", g.GateCode, days),
				fmt.Sprintf("项目「%s」阶段门 %s 已 pending %d 天，项目经理已收到提醒但未决策，现升级至您处", proj.Name, g.GateCode, days),
				fmt.Sprintf("/projects/%s", proj.ID), g.ID, "stage_gate")
			h.repo.CreateTodo(model.Todo{
				ID:           fmt.Sprintf("todo-gate-l2-%s", g.ID),
				UserID:       mgr,
				Text:         fmt.Sprintf("项目「%s」阶段门 %s 滞留 %d 天未决策，请介入督办", proj.Name, g.GateCode, days),
				Due:          now.AddDate(0, 0, 1).Format("2006-01-02"),
				Type:         "gate_pending_l2",
				ResourceType: "stage_gate",
				ResourceID:   g.ID,
			})
			changed = true
		}
	}
	return changed
}

// ── 阶段门整改项逾期处理 ────────────────────────────

// processGateConditionOverdue 处理单条阶段门整改项的逾期逻辑。
// 返回 true 表示执行了状态变更或通知。
func (h *Handler) processGateConditionOverdue(gc *model.GateCondition, now time.Time, depts []model.Department) bool {
	// 仅处理 open/in_progress 状态
	if gc.Status != model.GateConditionStatusOpen && gc.Status != model.GateConditionStatusInProgress {
		return false
	}
	if gc.DueDate == "" {
		return false
	}

	dueDate, err := parseMATime(gc.DueDate)
	if err != nil {
		return false
	}
	if !now.After(dueDate) {
		return false // 尚未逾期
	}

	overdueDays := int(now.Sub(dueDate).Hours()/24) + 1
	changed := false

	// Step 1: 自动标记 overdue（首次逾期即标记）
	if gc.Status == model.GateConditionStatusOpen || gc.Status == model.GateConditionStatusInProgress {
		h.repo.UpdateGateCondition(gc.ID, map[string]interface{}{
			"status": model.GateConditionStatusOverdue,
		})
		gc.Status = model.GateConditionStatusOverdue
		changed = true
		log.Printf("[GateOverdue] gate condition %s marked overdue (%d days)", gc.ID, overdueDays)
	}

	// Step 2: 逾期升级通知（基于 Remark 标记实现幂等）
	if overdueDays >= 3 && !strings.Contains(gc.Remark, "[escalated-l1]") {
		h.escalateGateCondition(gc, 1, overdueDays, depts)
		h.repo.UpdateGateCondition(gc.ID, map[string]interface{}{
			"remark": gc.Remark + fmt.Sprintf(" [escalated-l1@%s]", now.Format("2006-01-02")),
		})
		changed = true
	}
	if overdueDays >= 7 && !strings.Contains(gc.Remark, "[escalated-l2]") {
		h.escalateGateCondition(gc, 2, overdueDays, depts)
		h.repo.UpdateGateCondition(gc.ID, map[string]interface{}{
			"remark": gc.Remark + fmt.Sprintf(" [escalated-l2@%s]", now.Format("2006-01-02")),
		})
		changed = true
	}

	return changed
}

// ── 验收整改项逾期处理 ────────────────────────────

// processAcceptanceConditionOverdue 处理单条验收整改项的逾期逻辑。
func (h *Handler) processAcceptanceConditionOverdue(ac *model.AcceptanceCondition, now time.Time, depts []model.Department) bool {
	if ac.Status != "open" && ac.Status != "in_progress" {
		return false
	}
	if ac.DueDate == "" {
		return false
	}

	dueDate, err := parseMATime(ac.DueDate)
	if err != nil {
		return false
	}
	if !now.After(dueDate) {
		return false
	}

	overdueDays := int(now.Sub(dueDate).Hours()/24) + 1
	changed := false

	// 自动标记 overdue
	if ac.Status == "open" || ac.Status == "in_progress" {
		h.repo.UpdateAcceptanceCondition(ac.ID, map[string]interface{}{
			"status": "overdue",
		})
		ac.Status = "overdue"
		changed = true
		log.Printf("[GateOverdue] acceptance condition %s marked overdue (%d days)", ac.ID, overdueDays)
	}

	// 逾期升级通知
	if overdueDays >= 3 && !strings.Contains(ac.Remark, "[escalated-l1]") {
		h.escalateAcceptanceCondition(ac, 1, overdueDays, depts)
		h.repo.UpdateAcceptanceCondition(ac.ID, map[string]interface{}{
			"remark": ac.Remark + fmt.Sprintf(" [escalated-l1@%s]", now.Format("2006-01-02")),
		})
		changed = true
	}
	if overdueDays >= 7 && !strings.Contains(ac.Remark, "[escalated-l2]") {
		h.escalateAcceptanceCondition(ac, 2, overdueDays, depts)
		h.repo.UpdateAcceptanceCondition(ac.ID, map[string]interface{}{
			"remark": ac.Remark + fmt.Sprintf(" [escalated-l2@%s]", now.Format("2006-01-02")),
		})
		changed = true
	}

	return changed
}

// ── 升级通知 ──────────────────────────────────────

// escalateGateCondition 发送阶段门整改项升级通知
// level=1: 通知项目经理, level=2: 通知 PM 的直属管理者
func (h *Handler) escalateGateCondition(gc *model.GateCondition, level, overdueDays int, depts []model.Department) {
	project, ok := h.repo.GetProject(gc.ProjectID)
	if !ok {
		return
	}

	pmID := h.repo.ResolveProjectManagerUserID(project.ProjectManager)
	if pmID == "" {
		return
	}

	if level == 1 {
		// 一级升级：通知项目经理
		h.notifyUser(pmID, "project", "P1",
			fmt.Sprintf("阶段门整改项逾期 %d 天需关注", overdueDays),
			fmt.Sprintf("项目「%s」阶段门整改项「%s」已逾期 %d 天，请尽快处理",
				project.Name, truncateStr(gc.Description, 30), overdueDays),
			fmt.Sprintf("/projects/%s", project.ID), gc.ProjectID, "project")
		return
	}

	// 二级升级：通知 PM 的直属管理者
	mgrID := h.findManagerOfUser(pmID, depts)
	if mgrID == "" {
		return
	}
	h.notifyUser(mgrID, "project", "P0",
		fmt.Sprintf("项目阶段门整改项逾期 %d 天已升级", overdueDays),
		fmt.Sprintf("项目「%s」阶段门整改项「%s」逾期 %d 天，项目经理已收到提醒但未处理，现升级至您处",
			project.Name, truncateStr(gc.Description, 30), overdueDays),
		fmt.Sprintf("/projects/%s", project.ID), gc.ProjectID, "project")
}

// escalateAcceptanceCondition 发送验收整改项升级通知
func (h *Handler) escalateAcceptanceCondition(ac *model.AcceptanceCondition, level, overdueDays int, depts []model.Department) {
	project, ok := h.repo.GetProject(ac.ProjectID)
	if !ok {
		return
	}

	pmID := h.repo.ResolveProjectManagerUserID(project.ProjectManager)
	if pmID == "" {
		return
	}

	if level == 1 {
		h.notifyUser(pmID, "project", "P1",
			fmt.Sprintf("验收整改项逾期 %d 天需关注", overdueDays),
			fmt.Sprintf("项目「%s」验收整改项「%s」已逾期 %d 天，请尽快处理",
				project.Name, truncateStr(ac.Description, 30), overdueDays),
			fmt.Sprintf("/projects/%s", project.ID), ac.ProjectID, "project")
		return
	}

	// 二级升级
	mgrID := h.findManagerOfUser(pmID, depts)
	if mgrID == "" {
		return
	}
	h.notifyUser(mgrID, "project", "P0",
		fmt.Sprintf("项目验收整改项逾期 %d 天已升级", overdueDays),
		fmt.Sprintf("项目「%s」验收整改项「%s」逾期 %d 天，项目经理已收到提醒但未处理，现升级至您处",
			project.Name, truncateStr(ac.Description, 30), overdueDays),
		fmt.Sprintf("/projects/%s", project.ID), ac.ProjectID, "project")
}

// ── 辅助函数 ──────────────────────────────────────

// findManagerOfUser 通过部门关系查找用户的直属管理者。
// 路径：User.DeptID → Department.ManagerID
func (h *Handler) findManagerOfUser(userID string, depts []model.Department) string {
	user := h.repo.GetUserByID(userID)
	if user == nil || user.DeptID == "" {
		return ""
	}
	for _, d := range depts {
		if d.ID == user.DeptID && d.ManagerID != "" {
			return d.ManagerID
		}
	}
	return ""
}
