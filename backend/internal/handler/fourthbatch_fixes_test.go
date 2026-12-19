package handler

// 第四批 P2 修复测试：
// #31 响应 SLA 分钟级 ticker：50/80% 预警不得随小时级调度最多迟滞 1 小时

import (
	"bytes"
	"encoding/json"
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

func TestRetentionSchedulerSpecsIncludeMinuteLevelResponseSla(t *testing.T) {
	h := &Handler{}
	specs := h.retentionSchedulerSpecs()
	var hourly, response *schedulerSpec
	for i := range specs {
		switch specs[i].name {
		case "Retention":
			hourly = &specs[i]
		case "ResponseSLA":
			response = &specs[i]
		}
	}
	if hourly == nil || hourly.interval != time.Hour {
		t.Fatal("缺少小时级 Retention 主调度")
	}
	if response == nil {
		t.Fatal("响应 SLA 缺少独立调度（仍混在小时级 tick 中，预警最多迟滞 1 小时）")
	}
	if response.interval <= 0 || response.interval > time.Minute {
		t.Errorf("ResponseSLA interval = %v, want 分钟级（<= 1m）", response.interval)
	}
}

func TestResponseSlaSpecJobRunsResponseSweep(t *testing.T) {
	h, db := marketingBugHandler(t)
	now := time.Now()
	// 已用 60%（创建 3h 前，截止 2h 后）→ 应触发 50% 档预警
	marketingCreate(t, db, &model.SupportTicket{
		ID: "resp-min", TicketNumber: "resp-min", Status: "open", CustomerID: "c", Title: "分钟级预警",
		CreatedAt:        now.Add(-3 * time.Hour).Format(time.RFC3339),
		SlaResponseDueAt: now.Add(2 * time.Hour).Format(time.RFC3339),
	})
	var job func()
	for _, s := range h.retentionSchedulerSpecs() {
		if s.name == "ResponseSLA" {
			job = s.job
		}
	}
	if job == nil {
		t.Fatal("ResponseSLA 调度未注册")
	}
	job()
	got, _ := h.repo.GetSupportTicket("resp-min")
	if got.ResponseWarnStage != "50" {
		t.Errorf("response_warn_stage = %q, want 50（独立分钟级 job 必须真正执行响应 SLA 扫描）", got.ResponseWarnStage)
	}
}

// #4 项目与订单关联：projects 补 order_id 与交付范围摘要，
// 合同签署自动立项草稿须带出订单关联、范围摘要与计划结束日期。

func TestAutoCreateProjectDraftInheritsOrderScopeAndEndDate(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.Contract{}, &model.Order{}, &model.OrderItem{},
		&model.Customer{}, &model.User{}, &model.Notification{}, &model.NotificationPreference{}, &model.Activity{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	for _, v := range []interface{}{
		&model.Customer{ID: "c-4", Name: "客户四"},
		&model.Contract{ID: "cont-4", Name: "合同四", CustomerID: "c-4", OwnerID: "u-4", EndDate: "2027-06-30", Status: "signed"},
		&model.Order{ID: "ord-4", OrderNumber: "ORD-4", ContractID: "cont-4", CustomerID: "c-4", TotalAmount: 300, FinalAmount: 300},
		&model.OrderItem{ID: "oi-4a", OrderID: "ord-4", ProductName: "实施服务", Quantity: 1, Unit: "套", UnitPrice: 200, Subtotal: 200},
		&model.OrderItem{ID: "oi-4b", OrderID: "ord-4", ProductName: "培训", Quantity: 2, Unit: "人天", UnitPrice: 50, Subtotal: 100},
	} {
		if err := db.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}
	c := h.repo.GetContract("cont-4")
	if c == nil {
		t.Fatal("合同 fixture 未落库")
	}
	h.autoCreateProjectDraft(c)
	proj := h.repo.GetProjectByContractID("cont-4")
	if proj == nil {
		t.Fatal("项目草稿未创建")
	}
	if proj.OrderID != "ord-4" {
		t.Errorf("OrderID = %q, want ord-4（立项须带出订单关联）", proj.OrderID)
	}
	if proj.PlannedEndDate != "2027-06-30" {
		t.Errorf("PlannedEndDate = %q, want 2027-06-30（继承合同结束日期）", proj.PlannedEndDate)
	}
	if !strings.Contains(proj.DeliveryScope, "实施服务") || !strings.Contains(proj.DeliveryScope, "培训") {
		t.Errorf("DeliveryScope = %q, want 含订单明细摘要（实施服务/培训）", proj.DeliveryScope)
	}
}

func TestAutoCreateProjectDraftWithoutOrderKeepsEndDate(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.Contract{}, &model.Order{}, &model.OrderItem{},
		&model.Customer{}, &model.User{}, &model.Notification{}, &model.NotificationPreference{}, &model.Activity{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	if err := db.Create(&model.Customer{ID: "c-4n", Name: "客户四无单"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Contract{ID: "cont-4n", Name: "合同四无单", CustomerID: "c-4n", EndDate: "2027-01-31", Status: "signed"}).Error; err != nil {
		t.Fatal(err)
	}
	h.autoCreateProjectDraft(h.repo.GetContract("cont-4n"))
	proj := h.repo.GetProjectByContractID("cont-4n")
	if proj == nil {
		t.Fatal("项目草稿未创建")
	}
	if proj.OrderID != "" || proj.DeliveryScope != "" {
		t.Errorf("无订单时 OrderID/DeliveryScope = %q/%q, want 空（不得杜撰）", proj.OrderID, proj.DeliveryScope)
	}
	if proj.PlannedEndDate != "2027-01-31" {
		t.Errorf("PlannedEndDate = %q, want 2027-01-31", proj.PlannedEndDate)
	}
}
// #5 阶段门产物实据核验：artifacts 为客户端自由 map，G1/G2 放行须按 DB
// 里程碑/交付物真实状态聚合核验，不得传任意字符串即放行。

func stageGateHandler(t *testing.T, extra ...interface{}) (*Handler, *gorm.DB) {
	t.Helper()
	models := append([]interface{}{&model.Project{}, &model.ProjectStageGate{}, &model.GateCondition{},
		&model.ProjectMilestone{}, &model.ProjectDeliverable{}}, extra...)
	db := testdb.Open(t, models...)
	return &Handler{repo: (&repository.Repository{}).WithTx(db)}, db
}

func advanceGate(t *testing.T, h *Handler, projID, gate string, body map[string]interface{}) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: projID}, {Key: "gate", Value: gate}}
	c.Set("user", &model.User{ID: "u-g", Name: "守门人"})
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/projects/"+projID+"/stage-gates/"+gate+"/advance", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req
	h.AdvanceProjectStage(c)
	return w
}

func passedGateArtifacts(gate string) map[string]interface{} {
	keys := map[string][]string{
		"G1": {"milestones", "keyTasks", "members", "topRisks", "deliverables", "paymentNodes"},
		"G2": {"deliverables", "qualityEvidence", "deploymentRecord", "openIssues"},
	}
	arts := map[string]interface{}{}
	for _, k := range keys[gate] {
		arts[k] = "已提交" // 客户端自由字符串：仅凭此不得放行
	}
	return arts
}

func TestAdvanceG1PassedRequiresRealMilestonesAndDeliverables(t *testing.T) {
	h, db := stageGateHandler(t)
	if err := db.Create(&model.Project{ID: "proj-g1", ProjectNumber: "PRJ-G1", Name: "G1项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProjectStageGate{ID: "gate-g0", ProjectID: "proj-g1", GateCode: "G0", Status: "passed"}).Error; err != nil {
		t.Fatal(err)
	}
	body := map[string]interface{}{"decision": "passed", "artifacts": passedGateArtifacts("G1")}
	if w := advanceGate(t, h, "proj-g1", "G1", body); w.Code != 400 {
		t.Fatalf("DB 无里程碑/交付物时 G1 放行应 400，got %d %s", w.Code, w.Body.String())
	}
	if err := db.Create(&model.ProjectMilestone{ID: "ms-g1", ProjectID: "proj-g1", Name: "基线里程碑", PlannedDate: "2027-01-01"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProjectDeliverable{ID: "dl-g1", ProjectID: "proj-g1", Name: "交付物一", Status: "planned"}).Error; err != nil {
		t.Fatal(err)
	}
	if w := advanceGate(t, h, "proj-g1", "G1", body); w.Code != 200 {
		t.Fatalf("DB 实据齐备后 G1 应放行，got %d %s", w.Code, w.Body.String())
	}
}

func TestAdvanceG2PassedRequiresAcceptedDeliverables(t *testing.T) {
	h, db := stageGateHandler(t)
	if err := db.Create(&model.Project{ID: "proj-g2", ProjectNumber: "PRJ-G2", Name: "G2项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	for _, g := range []model.ProjectStageGate{
		{ID: "g2-g0", ProjectID: "proj-g2", GateCode: "G0", Status: "passed"},
		{ID: "g2-g1", ProjectID: "proj-g2", GateCode: "G1", Status: "passed"},
	} {
		if err := db.Create(&g).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Create(&model.ProjectDeliverable{ID: "dl-g2", ProjectID: "proj-g2", Name: "交付物二", Status: "ready_for_review"}).Error; err != nil {
		t.Fatal(err)
	}
	body := map[string]interface{}{"decision": "passed", "artifacts": passedGateArtifacts("G2")}
	if w := advanceGate(t, h, "proj-g2", "G2", body); w.Code != 400 {
		t.Fatalf("交付物未验收时 G2 放行应 400，got %d %s", w.Code, w.Body.String())
	}
	if err := db.Model(&model.ProjectDeliverable{}).Where("id = ?", "dl-g2").Update("status", "accepted").Error; err != nil {
		t.Fatal(err)
	}
	if w := advanceGate(t, h, "proj-g2", "G2", body); w.Code != 200 {
		t.Fatalf("交付物全部验收后 G2 应放行，got %d %s", w.Code, w.Body.String())
	}
}

// #6 pending 门滞留升级：调度器须覆盖长期 pending 的阶段门（7 天提醒 PM，14 天升级管理者），幂等。

func TestPendingGateOverdueEscalation(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectStageGate{}, &model.GateCondition{},
		&model.AcceptanceCondition{}, &model.Department{}, &model.User{}, &model.Notification{},
		&model.NotificationPreference{}, &model.Todo{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	now := time.Now()
	for _, v := range []interface{}{
		&model.User{ID: "pm-pg", Username: "pm-pg", Name: "门PM", Status: 1, DeptID: "dept-pg"},
		&model.User{ID: "mgr-pg", Username: "mgr-pg", Name: "门经理", Status: 1},
		&model.Department{ID: "dept-pg", Name: "交付部", ManagerID: "mgr-pg"},
		&model.Project{ID: "proj-pg", ProjectNumber: "PRJ-PG", Name: "滞留项目", CustomerID: "c1", ProjectManager: "pm-pg"},
		&model.ProjectStageGate{ID: "gate-pg-8d", ProjectID: "proj-pg", GateCode: "G1", Status: "pending", CreatedAt: now.AddDate(0, 0, -8).Format(time.RFC3339)},
		&model.ProjectStageGate{ID: "gate-pg-15d", ProjectID: "proj-pg", GateCode: "G2", Status: "pending", CreatedAt: now.AddDate(0, 0, -15).Format(time.RFC3339)},
		&model.ProjectStageGate{ID: "gate-pg-fresh", ProjectID: "proj-pg", GateCode: "G3", Status: "pending", CreatedAt: now.Format(time.RFC3339)},
	} {
		if err := db.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}
	h.runGateOverdueJobs()
	countBy := func(userID string) int {
		var ns []model.Notification
		db.Find(&ns, "user_id = ?", userID)
		return len(ns)
	}
	if n := countBy("pm-pg"); n != 2 {
		t.Fatalf("8天/15天 pending 门应各提醒 PM 一次，got %d", n)
	}
	if n := countBy("mgr-pg"); n != 1 {
		t.Fatalf("15天 pending 门应升级管理者一次，got %d", n)
	}
	h.runGateOverdueJobs()
	if n := countBy("pm-pg"); n != 2 {
		t.Fatalf("重复扫描不得重复提醒 PM，got %d", n)
	}
	if n := countBy("mgr-pg"); n != 1 {
		t.Fatalf("重复扫描不得重复升级管理者，got %d", n)
	}
}

// #8 PM 统一用户 ID：CreateProject 不得存姓名；调度通知须兼容存量姓名数据解析到 ID。

func TestCreateProjectStoresManagerUserID(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.Customer{}, &model.ProjectStageGate{}, &model.GateCondition{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	if err := db.Create(&model.Customer{ID: "c-pm", Name: "PM客户"}).Error; err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("user", &model.User{ID: "u-pm", Name: "张三"})
	req := httptest.NewRequest("POST", "/projects", bytes.NewReader([]byte(`{"name":"PM项目","customerId":"c-pm"}`)))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req
	h.CreateProject(c)
	if w.Code != 201 {
		t.Fatalf("创建项目应 201，got %d %s", w.Code, w.Body.String())
	}
	var resp struct {
		Data model.Project `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Data.ProjectManager != "u-pm" {
		t.Errorf("ProjectManager = %q, want u-pm（统一存用户 ID，不得存姓名）", resp.Data.ProjectManager)
	}
}

func TestMilestoneSweepResolvesLegacyManagerName(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectMilestone{}, &model.User{},
		&model.Notification{}, &model.NotificationPreference{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	if err := db.Create(&model.User{ID: "u-san", Username: "u-san", Name: "张三", Status: 1}).Error; err != nil {
		t.Fatal(err)
	}
	// 存量数据：ProjectManager 存的是姓名
	if err := db.Create(&model.Project{ID: "proj-legacy", ProjectNumber: "PRJ-LEG", Name: "存量项目", CustomerID: "c1", ProjectManager: "张三"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProjectMilestone{ID: "ms-legacy", ProjectID: "proj-legacy", Name: "逾期里程碑", PlannedDate: time.Now().AddDate(0, 0, -2).Format("2006-01-02"), Status: "in_progress"}).Error; err != nil {
		t.Fatal(err)
	}
	if n := h.runMilestoneSweep(); n != 1 {
		t.Fatalf("逾期里程碑应提醒 1 条，got %d", n)
	}
	var ns []model.Notification
	db.Find(&ns, "user_id = ?", "u-san")
	if len(ns) != 1 {
		t.Fatalf("存量姓名 PM 应解析到用户 ID 收到通知，got %d 条", len(ns))
	}
}

// #9 任务依赖治理：自依赖/跨项目依赖/环依赖必须拒绝。

func TestCreateTaskDependencyValidatesOwnershipAndCycle(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectTask{}, &model.TaskDependency{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	for _, v := range []interface{}{
		&model.Project{ID: "proj-dep", ProjectNumber: "PRJ-DEP", Name: "依赖项目", CustomerID: "c1"},
		&model.Project{ID: "proj-dep2", ProjectNumber: "PRJ-DEP2", Name: "另一项目", CustomerID: "c1"},
		&model.ProjectTask{ID: "t1", ProjectID: "proj-dep", Title: "任务一", Status: "todo"},
		&model.ProjectTask{ID: "t2", ProjectID: "proj-dep", Title: "任务二", Status: "todo"},
		&model.ProjectTask{ID: "t3", ProjectID: "proj-dep", Title: "任务三", Status: "todo"},
		&model.ProjectTask{ID: "tx", ProjectID: "proj-dep2", Title: "外项目任务", Status: "todo"},
	} {
		if err := db.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}
	post := func(body string) *httptest.ResponseRecorder {
		gin.SetMode(gin.TestMode)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "id", Value: "proj-dep"}}
		req := httptest.NewRequest("POST", "/projects/proj-dep/task-dependencies", bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		c.Request = req
		h.CreateTaskDependency(c)
		return w
	}
	if w := post(`{"predecessorId":"t1","successorId":"t1"}`); w.Code != 400 {
		t.Errorf("自依赖应 400，got %d", w.Code)
	}
	if w := post(`{"predecessorId":"t1","successorId":"tx"}`); w.Code != 400 {
		t.Errorf("跨项目依赖应 400，got %d", w.Code)
	}
	if w := post(`{"predecessorId":"t1","successorId":"t2"}`); w.Code != 201 {
		t.Fatalf("合法依赖应 201，got %d %s", w.Code, w.Body.String())
	}
	if w := post(`{"predecessorId":"t2","successorId":"t3"}`); w.Code != 201 {
		t.Fatalf("合法依赖应 201，got %d %s", w.Code, w.Body.String())
	}
	if w := post(`{"predecessorId":"t3","successorId":"t1"}`); w.Code != 400 {
		t.Errorf("环依赖 t3→t1 应 400，got %d %s", w.Code, w.Body.String())
	}
	if w := post(`{"predecessorId":"t1","successorId":"t2"}`); w.Code != 400 {
		t.Errorf("重复依赖应 400，got %d", w.Code)
	}
}

// #16 风险→问题→行动项闭环：occurred 自动建问题；completed 强制核验人；行动项纳入到期扫描。

func TestOccurredRiskAutoCreatesIssue(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectRisk{}, &model.ProjectIssue{},
		&model.User{}, &model.Notification{}, &model.NotificationPreference{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	if err := db.Create(&model.Project{ID: "proj-occ", ProjectNumber: "PRJ-OCC", Name: "风险项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProjectRisk{ID: "rk-occ", ProjectID: "proj-occ", Title: "供应链中断", Status: "occurred", RiskLevel: "high", OwnerID: "u-occ", UpdatedAt: time.Now().Format(time.RFC3339)}).Error; err != nil {
		t.Fatal(err)
	}
	h.runRiskAlertSweep()
	var issues []model.ProjectIssue
	db.Find(&issues, "source_risk_id = ?", "rk-occ")
	if len(issues) != 1 {
		t.Fatalf("occurred 风险应自动升级 1 个问题，got %d", len(issues))
	}
	rk := h.repo.GetProjectRiskByID("rk-occ")
	if rk == nil || rk.EscalatedIssueID != issues[0].ID {
		t.Errorf("风险应回填升级问题 ID，got %+v", rk)
	}
	h.runRiskAlertSweep()
	db.Find(&issues, "source_risk_id = ?", "rk-occ")
	if len(issues) != 1 {
		t.Fatalf("重复扫描不得重复建问题，got %d", len(issues))
	}
}

func TestUpdateActionItemCompletedRequiresVerifier(t *testing.T) {
	db := testdb.Open(t, &model.ActionItem{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	if err := db.Create(&model.ActionItem{ID: "ai-v", ProjectID: "p1", Title: "行动项", Status: "in_progress", AssignedTo: "u-a"}).Error; err != nil {
		t.Fatal(err)
	}
	put := func(body string) *httptest.ResponseRecorder {
		gin.SetMode(gin.TestMode)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "itemId", Value: "ai-v"}}
		req := httptest.NewRequest("PUT", "/action-items/ai-v", bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		c.Request = req
		h.UpdateActionItem(c)
		return w
	}
	if w := put(`{"status":"completed"}`); w.Code != 400 {
		t.Fatalf("无核验人置 completed 应 400，got %d %s", w.Code, w.Body.String())
	}
	if w := put(`{"status":"completed","verifiedBy":"u-v"}`); w.Code != 200 {
		t.Fatalf("camelCase 核验人应归一并放行，got %d %s", w.Code, w.Body.String())
	}
	it, _ := h.repo.GetActionItem("ai-v")
	if it.Status != "completed" || it.VerifiedBy != "u-v" {
		t.Errorf("落库 status/verifiedBy = %q/%q, want completed/u-v", it.Status, it.VerifiedBy)
	}
}

func TestActionItemDueSweepRemindsAssignee(t *testing.T) {
	db := testdb.Open(t, &model.ActionItem{}, &model.User{}, &model.Notification{}, &model.NotificationPreference{}, &model.Todo{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	if err := db.Create(&model.User{ID: "u-a", Username: "u-a", Name: "负责人", Status: 1}).Error; err != nil {
		t.Fatal(err)
	}
	today := time.Now()
	for _, v := range []interface{}{
		&model.ActionItem{ID: "ai-over", ProjectID: "p1", Title: "逾期行动", Status: "in_progress", AssignedTo: "u-a", DueDate: today.AddDate(0, 0, -1).Format("2006-01-02")},
		&model.ActionItem{ID: "ai-soon", ProjectID: "p1", Title: "临期行动", Status: "pending", AssignedTo: "u-a", DueDate: today.AddDate(0, 0, 2).Format("2006-01-02")},
		&model.ActionItem{ID: "ai-done", ProjectID: "p1", Title: "已完成", Status: "completed", AssignedTo: "u-a", DueDate: today.AddDate(0, 0, -1).Format("2006-01-02")},
		&model.ActionItem{ID: "ai-nodue", ProjectID: "p1", Title: "无期限", Status: "pending", AssignedTo: "u-a"},
	} {
		if err := db.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}
	h.runActionItemDueSweep()
	var ns []model.Notification
	db.Find(&ns, "user_id = ?", "u-a")
	if len(ns) != 2 {
		t.Fatalf("逾期+临期行动项应各提醒一次，got %d", len(ns))
	}
	h.runActionItemDueSweep()
	db.Find(&ns, "user_id = ?", "u-a")
	if len(ns) != 2 {
		t.Fatalf("重复扫描不得重复提醒，got %d", len(ns))
	}
}

// ── #29 满意度闭环与投诉自动升级 ──

// verifyTicketAs 以指定用户验证指定工单（ticketRuntimeRequest 固定 id=runtime，不够用）
func verifyTicketAs(t *testing.T, h *Handler, ticketID, userID, body string) int {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/support-tickets/"+ticketID+"/verify", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: ticketID}}
	c.Set("user", h.repo.GetUserByID(userID))
	h.VerifySupportTicket(c)
	return w.Code
}

func TestVerifyTicketLowSatisfactionCreatesVisitPlan(t *testing.T) {
	h, db := ticketRuntimeFixture(t)
	now := time.Now()
	ticketRuntimeCreate(t, h, now.Add(-2*time.Hour))
	if err := ticketRuntimeUpdate(h, now, map[string]interface{}{"status": "resolved", "resolved_at": now.Format(time.RFC3339)}); err != nil {
		t.Fatal(err)
	}
	if code := verifyTicketAs(t, h, "runtime", "ticket-owner", `{"result":"pass","satisfactionScore":1,"satisfactionComment":"处理太慢"}`); code != 200 {
		t.Fatalf("低分验证关单 code=%d, want 200", code)
	}
	vp := h.repo.GetVisitPlan("vp-lowcsat-runtime")
	if vp == nil {
		t.Fatal("低分（≤2）关单应自动创建回访计划")
	}
	if vp.CustomerID != "customer" || vp.OwnerID != "ticket-owner" || vp.Status != "planned" {
		t.Errorf("回访计划归属错误：%+v", vp)
	}
	if want := now.AddDate(0, 0, 3).Format("2006-01-02"); vp.PlannedDate != want {
		t.Errorf("回访 PlannedDate=%q, want %q（3 天内）", vp.PlannedDate, want)
	}
	var n int64
	db.Model(&model.Notification{}).Where("user_id = ? AND title LIKE ?", "ticket-owner", "%回访%").Count(&n)
	if n == 0 {
		t.Error("回访负责人应收到通知")
	}
	// 幂等：已关单再验证 409，不得重复建回访
	if code := verifyTicketAs(t, h, "runtime", "ticket-owner", `{"result":"pass","satisfactionScore":1}`); code != 409 {
		t.Fatalf("重复验证 code=%d, want 409", code)
	}
	var plans int64
	db.Model(&model.VisitPlan{}).Where("customer_id = ?", "customer").Count(&plans)
	if plans != 1 {
		t.Fatalf("回访计划应只有 1 条，got %d", plans)
	}
	// 高分对照：不建回访
	hi := model.SupportTicket{ID: "runtime-hi", TicketNumber: "RT-HI", CustomerID: "customer", ReporterID: "ticket-owner", AssigneeID: "ticket-owner", Title: "高分工单", Status: "resolved", ResolvedAt: now.Format(time.RFC3339), CreatedAt: now.Add(-2 * time.Hour).Format(time.RFC3339), UpdatedAt: now.Format(time.RFC3339), SlaDueAt: now.Add(8 * time.Hour).Format(time.RFC3339)}
	if err := db.Omit("ClosedAt", "ContractID", "ProjectID").Create(&hi).Error; err != nil {
		t.Fatal(err)
	}
	if code := verifyTicketAs(t, h, "runtime-hi", "ticket-owner", `{"result":"pass","satisfactionScore":5}`); code != 200 {
		t.Fatalf("高分验证 code=%d, want 200", code)
	}
	if h.repo.GetVisitPlan("vp-lowcsat-runtime-hi") != nil {
		t.Error("高分（>2）不应创建低分回访")
	}
}

func TestComplaintReopenEscalatesLevel(t *testing.T) {
	h, db := ticketRuntimeFixture(t)
	now := time.Now()
	complaint := model.SupportTicket{ID: "runtime", TicketNumber: "RT-C", CustomerID: "customer", TicketType: "complaint", ComplaintLevel: "normal", ReporterID: "ticket-owner", AssigneeID: "ticket-owner", Title: "投诉工单", Status: "resolved", ResolvedAt: now.Format(time.RFC3339), CreatedAt: now.Add(-2 * time.Hour).Format(time.RFC3339), UpdatedAt: now.Format(time.RFC3339), SlaDueAt: now.Add(8 * time.Hour).Format(time.RFC3339)}
	if err := db.Omit("ClosedAt", "ContractID", "ProjectID").Create(&complaint).Error; err != nil {
		t.Fatal(err)
	}
	if code := verifyTicketAs(t, h, "runtime", "ticket-owner", `{"result":"fail"}`); code != 200 {
		t.Fatalf("验证失败 code=%d, want 200", code)
	}
	tk, _ := h.repo.GetSupportTicket("runtime")
	if tk.Status != "reopened" || tk.ReopenCount != 1 || tk.ComplaintLevel != "serious" {
		t.Fatalf("首次重开应计数并升级 serious，got status=%q reopen=%d level=%q", tk.Status, tk.ReopenCount, tk.ComplaintLevel)
	}
	if err := ticketRuntimeUpdate(h, now, map[string]interface{}{"status": "resolved", "resolved_at": now.Format(time.RFC3339)}); err != nil {
		t.Fatal(err)
	}
	if code := verifyTicketAs(t, h, "runtime", "ticket-owner", `{"result":"fail"}`); code != 200 {
		t.Fatalf("二次验证失败 code=%d, want 200", code)
	}
	tk, _ = h.repo.GetSupportTicket("runtime")
	if tk.ReopenCount != 2 || tk.ComplaintLevel != "major" {
		t.Fatalf("二次重开应升级 major，got reopen=%d level=%q", tk.ReopenCount, tk.ComplaintLevel)
	}
	// 非投诉工单重开不计投诉级别
	normal := model.SupportTicket{ID: "runtime-n", TicketNumber: "RT-N", CustomerID: "customer", TicketType: "incident", ReporterID: "ticket-owner", Title: "普通工单", Status: "resolved", ResolvedAt: now.Format(time.RFC3339), CreatedAt: now.Add(-2 * time.Hour).Format(time.RFC3339), UpdatedAt: now.Format(time.RFC3339), SlaDueAt: now.Add(8 * time.Hour).Format(time.RFC3339)}
	if err := db.Omit("ClosedAt", "ContractID", "ProjectID", "AssigneeID").Create(&normal).Error; err != nil {
		t.Fatal(err)
	}
	if code := verifyTicketAs(t, h, "runtime-n", "ticket-owner", `{"result":"fail"}`); code != 200 {
		t.Fatalf("普通工单验证失败 code=%d, want 200", code)
	}
	tk, _ = h.repo.GetSupportTicket("runtime-n")
	if tk.ComplaintLevel != "" {
		t.Errorf("非投诉工单不应有投诉级别，got %q", tk.ComplaintLevel)
	}
}

func TestComplaintSlaBreachEscalatesLevel(t *testing.T) {
	h, db := ticketRuntimeFixture(t)
	now := time.Now()
	for _, tk := range []model.SupportTicket{
		{ID: "runtime", TicketNumber: "RT-B1", CustomerID: "customer", TicketType: "complaint", ComplaintLevel: "normal", ReporterID: "ticket-owner", AssigneeID: "ticket-owner", Title: "超时投诉", Status: "open", CreatedAt: now.Add(-72 * time.Hour).Format(time.RFC3339), SlaDueAt: now.Add(-1 * time.Hour).Format(time.RFC3339), UpdatedAt: now.Format(time.RFC3339)},
		{ID: "runtime-m", TicketNumber: "RT-B2", CustomerID: "customer", TicketType: "complaint", ComplaintLevel: "normal", ReporterID: "ticket-owner", AssigneeID: "ticket-owner", Title: "严重超时投诉", Status: "open", CreatedAt: now.Add(-200 * time.Hour).Format(time.RFC3339), SlaDueAt: now.Add(-72 * time.Hour).Format(time.RFC3339), UpdatedAt: now.Format(time.RFC3339)},
	} {
		if err := db.Omit("ResolvedAt", "ClosedAt", "ContractID", "ProjectID").Create(&tk).Error; err != nil {
			t.Fatal(err)
		}
	}
	h.runTicketSlaSweep()
	tk, _ := h.repo.GetSupportTicket("runtime")
	if !tk.SlaBreached || tk.ComplaintLevel != "serious" {
		t.Fatalf("SLA 超时投诉应升级 serious，got breached=%v level=%q", tk.SlaBreached, tk.ComplaintLevel)
	}
	tk, _ = h.repo.GetSupportTicket("runtime-m")
	if tk.EscalationLevel < 2 || tk.ComplaintLevel != "major" {
		t.Fatalf("超时 72h（L3）投诉应升级 major，got esc=%d level=%q", tk.EscalationLevel, tk.ComplaintLevel)
	}
	// 幂等：重扫不重复通知、级别不降级
	var before int64
	db.Model(&model.Notification{}).Count(&before)
	h.runTicketSlaSweep()
	var after int64
	db.Model(&model.Notification{}).Count(&after)
	if after != before {
		t.Fatalf("重扫不得重复通知：before=%d after=%d", before, after)
	}
	tk, _ = h.repo.GetSupportTicket("runtime-m")
	if tk.ComplaintLevel != "major" {
		t.Errorf("级别不得降级，got %q", tk.ComplaintLevel)
	}
}

// ── #30 工单 KB 沉淀 / 重复工单识别 ──

func TestVerifyTicketArchivesResolutionToKB(t *testing.T) {
	h, db := ticketRuntimeFixture(t)
	now := time.Now()
	ticketRuntimeCreate(t, h, now.Add(-2*time.Hour))
	if err := ticketRuntimeUpdate(h, now, map[string]interface{}{"status": "resolved", "resolved_at": now.Format(time.RFC3339), "resolution": "重启服务并清理缓存后恢复"}); err != nil {
		t.Fatal(err)
	}
	if code := verifyTicketAs(t, h, "runtime", "ticket-owner", `{"result":"pass","satisfactionScore":4}`); code != 200 {
		t.Fatalf("验证关单 code=%d, want 200", code)
	}
	kb, ok := h.repo.GetKBArticle("kb-ticket-runtime")
	if !ok {
		t.Fatal("有解决方案的关单应沉淀 KB 草稿")
	}
	if kb.Status != "draft" || kb.Content != "重启服务并清理缓存后恢复" || kb.Title != "工单" {
		t.Errorf("KB 草稿内容错误：%+v", kb)
	}
	if len(kb.RelatedTicketIDs) != 1 || kb.RelatedTicketIDs[0] != "runtime" {
		t.Errorf("KB 应关联来源工单，got %v", kb.RelatedTicketIDs)
	}
	tk, _ := h.repo.GetSupportTicket("runtime")
	if tk.RelatedKBID != "kb-ticket-runtime" {
		t.Errorf("工单应回填 related_kb_id，got %q", tk.RelatedKBID)
	}
	// 幂等：重复验证 409，KB 不重复
	if code := verifyTicketAs(t, h, "runtime", "ticket-owner", `{"result":"pass","satisfactionScore":4}`); code != 409 {
		t.Fatalf("重复验证 code=%d, want 409", code)
	}
	var n int64
	db.Model(&model.KnowledgeBaseArticle{}).Count(&n)
	if n != 1 {
		t.Fatalf("KB 应只有 1 条，got %d", n)
	}
	// 无解决方案不沉淀
	noRes := model.SupportTicket{ID: "runtime-n", TicketNumber: "RT-NR", CustomerID: "customer", ReporterID: "ticket-owner", AssigneeID: "ticket-owner", Title: "无方案工单", Status: "resolved", ResolvedAt: now.Format(time.RFC3339), CreatedAt: now.Add(-2 * time.Hour).Format(time.RFC3339), UpdatedAt: now.Format(time.RFC3339), SlaDueAt: now.Add(8 * time.Hour).Format(time.RFC3339)}
	if err := db.Omit("ClosedAt", "ContractID", "ProjectID").Create(&noRes).Error; err != nil {
		t.Fatal(err)
	}
	if code := verifyTicketAs(t, h, "runtime-n", "ticket-owner", `{"result":"pass","satisfactionScore":4}`); code != 200 {
		t.Fatalf("无方案验证 code=%d, want 200", code)
	}
	if _, ok := h.repo.GetKBArticle("kb-ticket-runtime-n"); ok {
		t.Error("无解决方案不应沉淀 KB")
	}
}

func TestAutoCloseArchivesResolutionToKB(t *testing.T) {
	h, _ := ticketRuntimeFixture(t)
	base := time.Now().Add(-9 * 24 * time.Hour)
	ticketRuntimeCreate(t, h, base)
	resolvedAt := time.Now().Add(-8 * 24 * time.Hour)
	if err := ticketRuntimeUpdate(h, resolvedAt, map[string]interface{}{"status": "resolved", "resolved_at": resolvedAt.Format(time.RFC3339), "resolution": "更换故障模块"}); err != nil {
		t.Fatal(err)
	}
	h.runTicketSlaSweep()
	tk, _ := h.repo.GetSupportTicket("runtime")
	if tk.Status != "closed" {
		t.Fatalf("7 天未验证应自动关单，got %q", tk.Status)
	}
	if _, ok := h.repo.GetKBArticle("kb-ticket-runtime"); !ok {
		t.Fatal("自动关单同样应沉淀 KB")
	}
	if tk.RelatedKBID != "kb-ticket-runtime" {
		t.Errorf("自动关单应回填 related_kb_id，got %q", tk.RelatedKBID)
	}
}

func TestSimilarTicketsPrecheck(t *testing.T) {
	h, db := ticketRuntimeFixture(t)
	now := time.Now().Format(time.RFC3339)
	for _, tk := range []model.SupportTicket{
		{ID: "tk-1", TicketNumber: "SIM-1", CustomerID: "customer", Title: "数据库连接超时", Status: "open", CreatedAt: now, UpdatedAt: now},
		{ID: "tk-2", TicketNumber: "SIM-2", CustomerID: "customer", Title: "数据库连接超时问题排查", Status: "in_progress", CreatedAt: now, UpdatedAt: now},
		{ID: "tk-3", TicketNumber: "SIM-3", CustomerID: "customer", Title: "数据库连接超时", Status: "closed", CreatedAt: now, UpdatedAt: now},
		{ID: "tk-4", TicketNumber: "SIM-4", CustomerID: "customer", Title: "界面样式错乱", Status: "open", CreatedAt: now, UpdatedAt: now},
	} {
		if err := db.Omit("ResolvedAt", "ClosedAt", "ContractID", "ProjectID", "AssigneeID", "ReporterID", "SlaDueAt").Create(&tk).Error; err != nil {
			t.Fatal(err)
		}
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/customers/customer/support-tickets/similar?title=数据库连接超时", nil)
	c.Params = gin.Params{{Key: "id", Value: "customer"}}
	c.Set("user", h.repo.GetUserByID("ticket-owner"))
	h.GetSimilarSupportTickets(c)
	if w.Code != 200 {
		t.Fatalf("相似预检 code=%d, want 200, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Data []model.SupportTicket `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, tk := range resp.Data {
		got[tk.ID] = true
	}
	if !got["tk-1"] || !got["tk-2"] {
		t.Errorf("应命中相似未关闭工单 tk-1/tk-2，got %v", got)
	}
	if got["tk-3"] || got["tk-4"] {
		t.Errorf("已关闭/不相似工单不应命中，got %v", got)
	}
}
