package handler

// 第三批"度量替代与闭环"修复测试（handler 层）：
// #21 BAC 语义：合同签署自动建项目时，预算应取商机成本估算 TotalCost（交付成本），
//     不得把合同金额（收入）当成本预算；无估算时预算留 0 由 PM 立项时补填。

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/internal/testdb"
)

func autoDraftFixture(t *testing.T) (*Handler, *model.Contract) {
	t.Helper()
	db := testdb.Open(t, &model.Project{}, &model.Customer{}, &model.Contract{},
		&model.CostEstimation{}, &model.User{}, &model.Activity{},
		&model.Notification{}, &model.NotificationPreference{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	if err := db.Create(&model.Customer{ID: "c1", Name: "客户一"}).Error; err != nil {
		t.Fatal(err)
	}
	cont := &model.Contract{ID: "ct1", Name: "合同一", CustomerID: "c1", Amount: 200000, OpportunityID: "opp1"}
	if err := db.Create(cont).Error; err != nil {
		t.Fatal(err)
	}
	return h, cont
}

func TestAutoCreateProjectDraftBudgetFromCostEstimation(t *testing.T) {
	h, cont := autoDraftFixture(t)
	if err := h.repo.CreateCostEstimation(model.CostEstimation{
		ID: "ce1", OpportunityID: "opp1", LaborCost: 30000, ManagementCost: 20000, CreatedAt: "2026-10-01T00:00:00Z",
	}); err != nil {
		t.Fatal(err)
	}
	h.autoCreateProjectDraft(cont)
	p := h.repo.GetProjectByContractID("ct1")
	if p == nil {
		t.Fatal("合同签署后应自动创建项目草稿")
	}
	if p.BudgetAmount != 50000 {
		t.Errorf("BudgetAmount = %v, want 50000（成本估算 TotalCost，而非合同收入 200000）", p.BudgetAmount)
	}
}

func TestAutoCreateProjectDraftNoEstimationBudgetZero(t *testing.T) {
	h, cont := autoDraftFixture(t)
	h.autoCreateProjectDraft(cont)
	p := h.repo.GetProjectByContractID("ct1")
	if p == nil {
		t.Fatal("合同签署后应自动创建项目草稿")
	}
	if p.BudgetAmount != 0 {
		t.Errorf("无成本估算时 BudgetAmount = %v, want 0（不得用合同收入冒充成本预算）", p.BudgetAmount)
	}
}
// #18/#8 任务状态枚举统一：统计侧（进度/EVM/周报）用 completed，
// 状态机也必须接受 completed（原 done 与统计口径断裂，完成任务永不计入进度）。

func TestUpdateTaskStatusCompletedAllowed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := testdb.Open(t, &model.Project{}, &model.ProjectTask{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	if err := db.Create(&model.Project{ID: "proj-t", ProjectNumber: "PRJ-T", Name: "任务项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProjectTask{ID: "task-1", ProjectID: "proj-t", Title: "任务一", Status: "in_progress"}).Error; err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: "proj-t"}, {Key: "tid", Value: "task-1"}}
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(`{"status":"completed"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	h.UpdateProjectTask(c)
	if w.Code != 200 {
		t.Fatalf("in_progress→completed 应被状态机允许, code=%d body=%s", w.Code, w.Body.String())
	}
	task := h.repo.GetProjectTaskByID("task-1")
	if task == nil || task.Status != "completed" {
		t.Errorf("任务状态 = %+v, want completed", task)
	}
	p, _ := h.repo.GetProject("proj-t")
	if p.ProgressPct != 100 {
		t.Errorf("完成任务后进度 = %d, want 100", p.ProgressPct)
	}
}

// #13 决策请求闭环：提交周更新且"需上级协调"非空时，必须通知管理层，不得填完即沉没。

func weeklyCoordFixture(t *testing.T) (*Handler, *gorm.DB) {
	t.Helper()
	db := testdb.Open(t, &model.Project{}, &model.WeeklyReport{}, &model.ProjectTask{},
		&model.ProjectRisk{}, &model.ProjectIssue{}, &model.ProjectMilestone{},
		&model.ProjectDeliverable{}, &model.ProjectChange{},
		&model.User{}, &model.Notification{}, &model.NotificationPreference{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	if err := db.Create(&model.Project{ID: "proj-co", ProjectNumber: "PRJ-CO", Name: "协调项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.User{ID: "pm-co", Username: "pm-co", Name: "PM", Status: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.User{ID: "boss-co", Username: "boss-co", Name: "总监", Status: 1, IsAdmin: true}).Error; err != nil {
		t.Fatal(err)
	}
	return h, db
}

func saveWeeklyCoord(t *testing.T, h *Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: "proj-co"}}
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("user", h.repo.GetUserByID("pm-co"))
	h.SaveWeeklyUpdate(c)
	return w
}

func TestSaveWeeklyUpdateCoordinationNotifiesManagement(t *testing.T) {
	h, db := weeklyCoordFixture(t)
	w := saveWeeklyCoord(t, h, `{"coordinationNeeded":"需采购部批准供应商准入","submit":true}`)
	if w.Code != 200 {
		t.Fatalf("code=%d body=%s", w.Code, w.Body.String())
	}
	var notifs []model.Notification
	db.Where("user_id = ?", "boss-co").Find(&notifs)
	if len(notifs) == 0 {
		t.Fatal("提交含协调事项的周更新后应通知管理层，notifications 为空")
	}
	if !strings.Contains(notifs[0].Content, "需采购部批准供应商准入") {
		t.Errorf("通知内容 %q 未包含协调事项原文", notifs[0].Content)
	}
}

func TestSaveWeeklyUpdateNoCoordinationNoNotification(t *testing.T) {
	h, db := weeklyCoordFixture(t)
	w := saveWeeklyCoord(t, h, `{"planForNextWeek":"完成联调","submit":true}`)
	if w.Code != 200 {
		t.Fatalf("code=%d body=%s", w.Code, w.Body.String())
	}
	var n int64
	db.Model(&model.Notification{}).Count(&n)
	if n != 0 {
		t.Errorf("无协调事项不应产生通知, got %d", n)
	}
}

// #14 任务逾期治理：逾期≥7天升级管理层；档位按区间补档（漏扫不丢档）；历史 done 视同完成。
// #14/#15 改期治理：任务 due_date 改期重置 remind_stage；里程碑改期保留基线+自动变更留痕+重置提醒。

func taskSweepFixture(t *testing.T) (*Handler, *gorm.DB) {
	t.Helper()
	db := testdb.Open(t, &model.Project{}, &model.ProjectTask{}, &model.User{},
		&model.Notification{}, &model.NotificationPreference{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	if err := db.Create(&model.Project{ID: "proj-sw", ProjectNumber: "PRJ-SW", Name: "扫描项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.User{ID: "dev-sw", Username: "dev-sw", Name: "开发", Status: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.User{ID: "boss-sw", Username: "boss-sw", Name: "总监", Status: 1, IsAdmin: true}).Error; err != nil {
		t.Fatal(err)
	}
	return h, db
}

func TestTaskSweepOver7dEscalatesManagement(t *testing.T) {
	h, db := taskSweepFixture(t)
	past := time.Now().AddDate(0, 0, -8).Format("2006-01-02")
	if err := db.Create(&model.ProjectTask{ID: "task-sw", ProjectID: "proj-sw", Title: "逾期任务", Status: "in_progress", AssigneeID: "dev-sw", DueDate: past, RemindStage: "over3d"}).Error; err != nil {
		t.Fatal(err)
	}
	h.runTaskDueSweep()
	var notifs []model.Notification
	db.Where("user_id = ? AND priority = ?", "boss-sw", "P0").Find(&notifs)
	if len(notifs) == 0 {
		t.Fatal("逾期≥7天应升级管理层（P0），notifications 为空")
	}
	task := h.repo.GetProjectTaskByID("task-sw")
	if task.RemindStage != "over7d" {
		t.Errorf("RemindStage = %q, want over7d", task.RemindStage)
	}
}

func TestTaskSweepCatchesMissedStageAndSkipsLegacyDone(t *testing.T) {
	h, db := taskSweepFixture(t)
	past4 := time.Now().AddDate(0, 0, -4).Format("2006-01-02")
	// 逾期 4 天但从未提醒（漏扫）：应补到 over3d，而非因 !=-3 永远跳过
	if err := db.Create(&model.ProjectTask{ID: "task-sw2", ProjectID: "proj-sw", Title: "漏扫任务", Status: "in_progress", AssigneeID: "dev-sw", DueDate: past4}).Error; err != nil {
		t.Fatal(err)
	}
	// 历史 done 任务：视同完成，不再提醒
	if err := db.Create(&model.ProjectTask{ID: "task-sw3", ProjectID: "proj-sw", Title: "历史完成", Status: "done", AssigneeID: "dev-sw", DueDate: past4, RemindStage: "over1d"}).Error; err != nil {
		t.Fatal(err)
	}
	h.runTaskDueSweep()
	if task := h.repo.GetProjectTaskByID("task-sw2"); task.RemindStage != "over3d" {
		t.Errorf("漏扫任务 RemindStage = %q, want over3d（区间补档）", task.RemindStage)
	}
	var n int64
	db.Model(&model.Notification{}).Where("resource_id = ?", "task-sw3").Count(&n)
	if n != 0 {
		t.Errorf("历史 done 任务不应再提醒, got %d 条通知", n)
	}
}

func TestUpdateTaskDueDateChangeResetsRemindStage(t *testing.T) {
	h, db := taskSweepFixture(t)
	future := time.Now().AddDate(0, 0, 14).Format("2006-01-02")
	if err := db.Create(&model.ProjectTask{ID: "task-rs", ProjectID: "proj-sw", Title: "改期任务", Status: "in_progress", DueDate: "2026-12-01", RemindStage: "over7d"}).Error; err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: "proj-sw"}, {Key: "tid", Value: "task-rs"}}
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(`{"due_date":"`+future+`"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	h.UpdateProjectTask(c)
	if w.Code != 200 {
		t.Fatalf("code=%d body=%s", w.Code, w.Body.String())
	}
	if task := h.repo.GetProjectTaskByID("task-rs"); task.RemindStage != "" {
		t.Errorf("改期后 RemindStage = %q, want 空（重新按新日期提醒）", task.RemindStage)
	}
}

func TestUpdateMilestoneRescheduleKeepsBaselineAndCreatesChange(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectMilestone{}, &model.ProjectChange{},
		&model.User{}, &model.Notification{}, &model.NotificationPreference{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	if err := db.Create(&model.Project{ID: "proj-ms", ProjectNumber: "PRJ-MS", Name: "里程碑项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProjectMilestone{ID: "ms-rs", ProjectID: "proj-ms", Name: "上线", PlannedDate: "2026-12-20", Status: "in_progress", RemindStage: "3"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.User{ID: "boss-ms", Username: "boss-ms", Name: "总监", Status: 1, IsAdmin: true}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.User{ID: "pm-ms", Username: "pm-ms", Name: "PM", Status: 1}).Error; err != nil {
		t.Fatal(err)
	}
	put := func(body string) *httptest.ResponseRecorder {
		gin.SetMode(gin.TestMode)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "id", Value: "proj-ms"}, {Key: "mid", Value: "ms-rs"}}
		c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("user", h.repo.GetUserByID("pm-ms"))
		h.UpdateProjectMilestone(c)
		return w
	}
	if w := put(`{"planned_date":"2027-01-10"}`); w.Code != 200 {
		t.Fatalf("code=%d body=%s", w.Code, w.Body.String())
	}
	m := h.repo.GetProjectMilestoneByID("ms-rs")
	if m.PlannedDate != "2027-01-10" {
		t.Errorf("PlannedDate = %q, want 2027-01-10", m.PlannedDate)
	}
	if m.BaselineDate != "2026-12-20" {
		t.Errorf("BaselineDate = %q, want 原计划 2026-12-20（首次改期锁定基线）", m.BaselineDate)
	}
	if m.RemindStage != "" {
		t.Errorf("改期后 RemindStage = %q, want 空", m.RemindStage)
	}
	var changes []model.ProjectChange
	db.Where("project_id = ? AND change_type = ?", "proj-ms", "schedule").Find(&changes)
	if len(changes) != 1 {
		t.Fatalf("改期应自动登记 schedule 变更, got %d", len(changes))
	}
	if !strings.Contains(changes[0].Description, "2026-12-20") || !strings.Contains(changes[0].Description, "2027-01-10") {
		t.Errorf("变更描述 %q 应含新旧日期", changes[0].Description)
	}
	var notifs []model.Notification
	db.Where("user_id = ?", "boss-ms").Find(&notifs)
	if len(notifs) == 0 {
		t.Error("里程碑改期应通知管理层")
	}
	// 二次改期：基线保持首次原计划
	if w := put(`{"planned_date":"2027-02-01"}`); w.Code != 200 {
		t.Fatalf("二次改期 code=%d body=%s", w.Code, w.Body.String())
	}
	m2 := h.repo.GetProjectMilestoneByID("ms-rs")
	if m2.BaselineDate != "2026-12-20" {
		t.Errorf("二次改期 BaselineDate = %q, want 保持 2026-12-20", m2.BaselineDate)
	}
}

// #27 客户侧验收：报障人（客户联系人）无需内部 ticket:edit 权限即可验证自己的工单；
// 无关人员仍被拒；满意度不默认 5 分；7 天自动关单须邀请报障人评分而非静默关闭。

func TestCanVerifyTicketReporterAllowedOthersDenied(t *testing.T) {
	h, db := ticketRuntimeFixture(t)
	base := time.Now().Add(-2 * time.Hour)
	ticketRuntimeCreate(t, h, base) // reporter/assignee = ticket-owner
	ticket, ok := h.repo.GetSupportTicket("runtime")
	if !ok {
		t.Fatal("工单未创建")
	}
	owner := h.repo.GetUserByID("ticket-owner")
	other := h.repo.GetUserByID("ticket-other")
	admin := h.repo.GetUserByID("ticket-admin")
	if !h.canVerifyTicket(owner, &ticket) {
		t.Error("报障人应可验证自己的工单（无需内部 ticket:edit）")
	}
	if h.canVerifyTicket(other, &ticket) {
		t.Error("无关人员不得验证他人工单")
	}
	if !h.canVerifyTicket(admin, &ticket) {
		t.Error("管理员应可验证")
	}
	// 授予 ticket-other ticket:edit 权限后应可验证
	for _, q := range []string{
		"INSERT INTO roles (id, name, code) VALUES ('role-tk', '工单编辑', 'role-tk')",
		"INSERT INTO permissions (id, code, name, module, action) VALUES ('perm-tk', 'ticket:edit', '工单编辑', 'ticket', 'edit')",
		"INSERT INTO role_permissions (role_id, permission_id) VALUES ('role-tk', 'perm-tk')",
		"INSERT INTO user_roles (user_id, role_id) VALUES ('ticket-other', 'role-tk')",
	} {
		if err := db.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	InvalidatePermCache("ticket-other")
	if !h.canVerifyTicket(other, &ticket) {
		t.Error("持 ticket:edit 权限者应可验证")
	}
}

func TestVerifyTicketPassWithoutScoreStoresZero(t *testing.T) {
	h, _ := ticketRuntimeFixture(t)
	base := time.Now().Add(-2 * time.Hour)
	ticketRuntimeCreate(t, h, base)
	now := time.Now()
	if err := ticketRuntimeUpdate(h, now, map[string]interface{}{"status": "resolved", "resolved_at": now.Format(time.RFC3339)}); err != nil {
		t.Fatal(err)
	}
	code := ticketRuntimeRequest(t, h, "ticket-owner", `{"result":"pass"}`, h.VerifySupportTicket)
	if code != 200 {
		t.Fatalf("报障人验证 code=%d, want 200", code)
	}
	ticket, _ := h.repo.GetSupportTicket("runtime")
	if ticket.Status != "closed" {
		t.Errorf("Status = %q, want closed", ticket.Status)
	}
	if ticket.SatisfactionScore != 0 {
		t.Errorf("未评分 SatisfactionScore = %d, want 0（不得默认 5）", ticket.SatisfactionScore)
	}
}

func TestTicketAutoCloseInvitesReporterRating(t *testing.T) {
	h, db := ticketRuntimeFixture(t)
	base := time.Now().Add(-9 * 24 * time.Hour)
	ticketRuntimeCreate(t, h, base)
	resolvedAt := time.Now().Add(-8 * 24 * time.Hour)
	if err := ticketRuntimeUpdate(h, resolvedAt, map[string]interface{}{"status": "resolved", "resolved_at": resolvedAt.Format(time.RFC3339)}); err != nil {
		t.Fatal(err)
	}
	h.runTicketSlaSweep()
	ticket, _ := h.repo.GetSupportTicket("runtime")
	if ticket.Status != "closed" {
		t.Fatalf("7 天未验证应自动关单, Status = %q", ticket.Status)
	}
	if ticket.SatisfactionScore != 0 {
		t.Errorf("自动关单不得杜撰满意度, got %d", ticket.SatisfactionScore)
	}
	var n int64
	db.Model(&model.Notification{}).Where("user_id = ? AND resource_id = ?", "ticket-owner", "runtime").Count(&n)
	if n == 0 {
		t.Error("自动关单应通知报障人邀请评分，notifications 为空")
	}
}

// #28 违约补救：解决超时升至 L3 封顶时自动改派空闲 CSM/OPS 并给管理层建行动待办；
// 响应超时升级管理层，不得只通知经办人。

func breachFixtureExtra(t *testing.T, db *gorm.DB) {
	t.Helper()
	for _, q := range []string{
		"INSERT INTO users (id, username, password, name, status, is_admin) VALUES ('csm-breach', 'csm-breach', '', 'CSM', 1, false)",
		"INSERT INTO roles (id, name, code) VALUES ('role-csm', '客户成功', 'role-csm')",
		"INSERT INTO user_roles (user_id, role_id) VALUES ('csm-breach', 'role-csm')",
		"UPDATE users SET role_id='role-csm' WHERE id='csm-breach'",
	} {
		if err := db.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	InvalidatePermCache("csm-breach")
	t.Cleanup(func() { InvalidatePermCache("csm-breach") })
}

func TestResolutionBreachL3ReassignsAndCreatesManagementTodo(t *testing.T) {
	h, db := ticketRuntimeFixture(t)
	breachFixtureExtra(t, db)
	base := time.Now().Add(-72 * time.Hour)
	ticketRuntimeCreate(t, h, base) // assignee=ticket-owner
	// 已升级至 L2（escalation_level=1），解决截止已过 71 小时 → 本次应升 L3 并补救
	if err := db.Exec("UPDATE support_tickets SET status='escalated', escalation_level=1, sla_warn_stage='100', sla_breached=true, sla_due_at=? WHERE id='runtime'",
		base.Add(1*time.Hour).Format(time.RFC3339)).Error; err != nil {
		t.Fatal(err)
	}
	h.runTicketSlaSweep()
	ticket, _ := h.repo.GetSupportTicket("runtime")
	if ticket.AssigneeID != "csm-breach" {
		t.Errorf("L3 违约应自动改派空闲 CSM, AssigneeID = %q", ticket.AssigneeID)
	}
	var todos []model.Todo
	db.Where("resource_type = ? AND resource_id = ? AND type = ?", "ticket", "runtime", "ticket_breach").Find(&todos)
	if len(todos) == 0 {
		t.Fatal("L3 违约应给管理层建行动待办，todos 为空")
	}
	if todos[0].UserID != "ticket-admin" {
		t.Errorf("待办应指派管理层, UserID = %q", todos[0].UserID)
	}
	var n int64
	db.Model(&model.Notification{}).Where("user_id = ? AND resource_id = ?", "csm-breach", "runtime").Count(&n)
	if n == 0 {
		t.Error("改派后应通知新经办人")
	}
	// 幂等：再次扫描不得重复建待办
	h.runTicketSlaSweep()
	var todos2 []model.Todo
	db.Where("resource_type = ? AND resource_id = ? AND type = ?", "ticket", "runtime", "ticket_breach").Find(&todos2)
	if len(todos2) != len(todos) {
		t.Errorf("重复扫描不得重复建待办: %d → %d", len(todos), len(todos2))
	}
}

func TestResponseBreachEscalatesToManagement(t *testing.T) {
	h, db := ticketRuntimeFixture(t)
	breachFixtureExtra(t, db)
	base := time.Now().Add(-10 * time.Hour)
	ticketRuntimeCreate(t, h, base) // SlaResponseDueAt=base+5h，已超时
	if err := db.Exec("UPDATE support_tickets SET response_warn_stage='80' WHERE id='runtime'").Error; err != nil {
		t.Fatal(err)
	}
	h.runResponseSlaSweep()
	var n int64
	db.Model(&model.Notification{}).Where("user_id = ? AND resource_id = ? AND priority = ?", "ticket-admin", "runtime", "P0").Count(&n)
	if n == 0 {
		t.Error("响应超时应升级管理层（P0），不得只通知经办人")
	}
	ticket, _ := h.repo.GetSupportTicket("runtime")
	if ticket.AssigneeID != "csm-breach" {
		t.Errorf("响应超时应自动改派空闲 CSM, AssigneeID = %q", ticket.AssigneeID)
	}
}

// #22 技能库删除后 findBestAssignee 不得永远空转：无技能匹配时回退最空闲可用成员。

func TestFindBestAssigneeFallsBackToLeastLoaded(t *testing.T) {
	h, db := ticketRuntimeFixture(t)
	breachFixtureExtra(t, db) // csm-breach（role-csm，在职，0 在办工单）
	if got := h.findBestAssignee("complaint"); got != "csm-breach" {
		t.Errorf("findBestAssignee = %q, want csm-breach（无技能匹配回退最空闲）", got)
	}
}
