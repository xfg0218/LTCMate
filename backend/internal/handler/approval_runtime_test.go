package handler

import (
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/internal/testdb"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 每个测试启动临时 PostgreSQL；不连接业务库，也不因缺少 DSN 静默跳过。
func approvalTestDB(t *testing.T) (*Handler, *gorm.DB) {
	t.Helper()
	db := testdb.Open(t, &model.Approval{}, &model.ApprovalFlow{}, &model.ApprovalStep{}, &model.ApprovalDelegate{}, &model.User{}, &model.Notification{}, &model.NotificationPreference{}, &model.Activity{}, &model.Contract{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	for _, id := range []string{"applicant", "a", "b", "c", "delegate", "admin"} {
		u := model.User{ID: id, Username: id, Name: id, Status: 1, RoleID: "role-" + id, IsAdmin: id == "admin"}
		if err := db.Create(&u).Error; err != nil {
			t.Fatal(err)
		}
	}
	return h, db
}

func approvalTestFlow(t *testing.T, h *Handler, nodes ...model.ApprovalFlowNode) *model.Approval {
	t.Helper()
	flow := model.ApprovalFlow{ID: "flow", Code: "test", Name: "test", Nodes: nodes, IsActive: true}
	if err := h.repo.CreateApprovalFlow(&flow); err != nil {
		t.Fatal(err)
	}
	ap := &model.Approval{ID: "approval", Title: "test", Type: "test", ApplicantID: "applicant", Status: "pending", CreatedAt: time.Now().Add(-100 * time.Hour)}
	if err := h.createApprovalWithFlow(ap); err != nil {
		t.Fatal(err)
	}
	return ap
}

func approvalTestRequest(t *testing.T, h *Handler, userID, path, body string, fn gin.HandlerFunc) int {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", path, strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "approval"}}
	c.Set("user", h.repo.GetUserByID(userID))
	fn(c)
	return w.Code
}

func TestApprovalRuntimeFreshNodeDoesNotUseOrderAge(t *testing.T) {
	h, _ := approvalTestDB(t)
	approvalTestFlow(t, h, model.ApprovalFlowNode{Key: "first", ApproverIDs: []string{"a"}, Mode: "any", TimeoutHours: 48, AutoAction: "reject"})
	if got := h.runApprovalTimeoutSweep(); got != 0 {
		t.Errorf("runApprovalTimeoutSweep(fresh node, old approval) = %d, want 0", got)
	}
	if got := h.repo.GetApprovalByID("approval").Status; got != "pending" {
		t.Errorf("runApprovalTimeoutSweep(fresh node).Status = %s, want pending", got)
	}
}

func TestApprovalRuntimeDelegateRequiresPermission(t *testing.T) {
	h, _ := approvalTestDB(t)
	approvalTestFlow(t, h, model.ApprovalFlowNode{Key: "first", ApproverIDs: []string{"a"}, Mode: "any", AllowDelegate: false})
	if got := approvalTestRequest(t, h, "a", "/approvals/approval/delegate", `{"delegateToId":"delegate"}`, h.DelegateApproval); got != 403 {
		t.Errorf("DelegateApproval(disallowed node) = %d, want 403", got)
	}
}

func TestApprovalRuntimeAuthoritativeContractAmount(t *testing.T) {
	h, db := approvalTestDB(t)
	if err := db.Create(&model.Contract{ID: "contract", Name: "contract", Amount: 2000000}).Error; err != nil {
		t.Fatal(err)
	}
	flow := model.ApprovalFlow{ID: "flow", Code: "contract_sign", ResourceType: "contract", IsActive: true, Nodes: []model.ApprovalFlowNode{
		{Key: "first", ApproverIDs: []string{"a"}, Mode: "any", Sort: 1},
		{Key: "ceo", ApproverIDs: []string{"b"}, Mode: "any", Condition: "amount >= 1000000", Sort: 2},
	}}
	if err := h.repo.CreateApprovalFlow(&flow); err != nil {
		t.Fatal(err)
	}
	ap := &model.Approval{ID: "approval", Title: "contract", Type: "contract_sign", ResourceType: "contract", ResourceID: "contract", ApplicantID: "applicant", Payload: `{"amount":1}`}
	if err := h.createApprovalWithFlow(ap); err != nil {
		t.Fatal(err)
	}
	if got := len(h.repo.GetApprovalSteps(ap.ID)); got != 2 {
		t.Errorf("createApprovalWithFlow(forged amount=1, database amount=2000000).steps = %d, want 2", got)
	}
}

func approvalTestAgeNode(t *testing.T, db *gorm.DB) time.Time {
	t.Helper()
	old := time.Now().Add(-50 * time.Hour).Truncate(time.Microsecond)
	if err := db.Model(&model.Approval{}).Where("id = ?", "approval").Update("active_since", old).Error; err != nil {
		t.Fatalf("approvalTestAgeNode(approval) = %v, want nil", err)
	}
	return old
}

func TestApprovalRuntimeAutoApprovalDoesNotSkipLaterNodes(t *testing.T) {
	h, db := approvalTestDB(t)
	approvalTestFlow(t, h,
		model.ApprovalFlowNode{Key: "first", ApproverIDs: []string{"a"}, Mode: "any", Sort: 1, TimeoutHours: 48, AutoAction: "approve"},
		model.ApprovalFlowNode{Key: "required", ApproverIDs: []string{"b", "c"}, Mode: "all", Sort: 2},
	)
	old := approvalTestAgeNode(t, db)
	if got := h.runApprovalTimeoutSweep(); got != 1 {
		t.Errorf("runApprovalTimeoutSweep(overdue first node) = %d, want 1", got)
	}
	ap := h.repo.GetApprovalByID("approval")
	if ap.Status != "pending" || ap.ActiveNodeKey != "required" || ap.ActiveSince == nil || !ap.ActiveSince.After(old) || ap.TimeoutStage != "" {
		t.Errorf("runApprovalTimeoutSweep(auto approve first).approval = %+v, want pending required node with fresh SLA", ap)
	}
	for _, step := range h.repo.GetApprovalSteps(ap.ID) {
		want := "pending"
		if step.NodeKey == "first" {
			want = "approved"
		}
		if step.Status != want {
			t.Errorf("runApprovalTimeoutSweep(auto approve first).step(%s/%s) = %s, want %s", step.NodeKey, step.ApproverID, step.Status, want)
		}
	}
	if got := h.runApprovalTimeoutSweep(); got != 0 {
		t.Errorf("runApprovalTimeoutSweep(fresh required node) = %d, want 0", got)
	}
}

func TestApprovalRuntimeTimeoutCannotReplaceRequiredSignatures(t *testing.T) {
	h, db := approvalTestDB(t)
	approvalTestFlow(t, h, model.ApprovalFlowNode{Key: "required", ApproverIDs: []string{"a", "b"}, Mode: "all", TimeoutHours: 48, AutoAction: "approve"})
	approvalTestAgeNode(t, db)
	h.runApprovalTimeoutSweep()
	if ap := h.repo.GetApprovalByID("approval"); ap.Status != "pending" {
		t.Errorf("runApprovalTimeoutSweep(required signatures).status = %s, want pending", ap.Status)
	}
	for _, step := range h.repo.GetApprovalSteps("approval") {
		if step.Status != "pending" {
			t.Errorf("runApprovalTimeoutSweep(required signatures).step(%s) = %s, want pending", step.ApproverID, step.Status)
		}
	}
	var count int64
	if err := db.Model(&model.Notification{}).Where("user_id = ? AND resource_id = ?", "admin", "approval").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("runApprovalTimeoutSweep(required signatures).adminNotifications = %d, want 1", count)
	}
}

func TestApprovalRuntimeDelegatePreservesSequenceAndSLA(t *testing.T) {
	h, db := approvalTestDB(t)
	approvalTestFlow(t, h,
		model.ApprovalFlowNode{Key: "first", ApproverIDs: []string{"a", "b"}, Mode: "sequential", AllowDelegate: true, Sort: 1},
		model.ApprovalFlowNode{Key: "last", ApproverIDs: []string{"c"}, Mode: "any", Sort: 2},
	)
	old := approvalTestAgeNode(t, db)
	for _, to := range []string{"a", "b", "applicant"} {
		if got := approvalTestRequest(t, h, "a", "/approvals/approval/delegate", `{"delegateToId":"`+to+`"}`, h.DelegateApproval); got != 400 {
			t.Errorf("DelegateApproval(a -> %s) = %d, want 400", to, got)
		}
	}
	if got := approvalTestRequest(t, h, "a", "/approvals/approval/delegate", `{"delegateToId":"delegate"}`, h.DelegateApproval); got != 200 {
		t.Fatalf("DelegateApproval(a -> delegate) = %d, want 200", got)
	}
	if got := approvalTestRequest(t, h, "delegate", "/approvals/approval/approve", `{}`, h.ApproveApproval); got != 200 {
		t.Fatalf("ApproveApproval(delegate) = %d, want 200", got)
	}
	ap := h.repo.GetApprovalByID("approval")
	if ap.ApproverID != "b" || ap.ActiveNodeKey != "first" || ap.ActiveSince == nil || !ap.ActiveSince.Equal(old) {
		t.Errorf("ApproveApproval(delegate).approval = %+v, want b on first node with unchanged SLA", ap)
	}
	steps := h.repo.GetApprovalSteps("approval")
	if len(steps) != 4 {
		t.Fatalf("DelegateApproval(a -> delegate).steps = %d, want 4", len(steps))
	}
	for i, want := range []string{"a", "delegate", "b", "c"} {
		if steps[i].ApproverID != want || steps[i].Sort != i {
			t.Errorf("DelegateApproval(a -> delegate).step[%d] = %+v, want approver %s at sort %d", i, steps[i], want, i)
		}
	}
	if got := approvalTestRequest(t, h, "b", "/approvals/approval/approve", `{}`, h.ApproveApproval); got != 200 {
		t.Fatalf("ApproveApproval(b) = %d, want 200", got)
	}
	ap = h.repo.GetApprovalByID("approval")
	if ap.ApproverID != "c" || ap.ActiveSince == nil || !ap.ActiveSince.After(old) {
		t.Errorf("ApproveApproval(b).approval = %+v, want c with fresh SLA", ap)
	}
}

func TestApprovalRuntimeRejectClearsOpenSteps(t *testing.T) {
	h, _ := approvalTestDB(t)
	approvalTestFlow(t, h,
		model.ApprovalFlowNode{Key: "first", ApproverIDs: []string{"a", "b"}, Mode: "all", Sort: 1},
		model.ApprovalFlowNode{Key: "last", ApproverIDs: []string{"c"}, Mode: "any", Sort: 2},
	)
	if got := approvalTestRequest(t, h, "a", "/approvals/approval/reject", `{"comment":"不同意"}`, h.RejectApproval); got != 200 {
		t.Fatalf("RejectApproval(a) = %d, want 200", got)
	}
	if got := h.repo.GetApprovalByID("approval").Status; got != "rejected" {
		t.Errorf("RejectApproval(a).status = %s, want rejected", got)
	}
	for _, step := range h.repo.GetApprovalSteps("approval") {
		want := "skipped"
		if step.ApproverID == "a" {
			want = "rejected"
		}
		if step.Status != want {
			t.Errorf("RejectApproval(a).step(%s) = %s, want %s", step.ApproverID, step.Status, want)
		}
	}
}

func TestApprovalRuntimeAutoRejectClearsOpenSteps(t *testing.T) {
	h, db := approvalTestDB(t)
	approvalTestFlow(t, h,
		model.ApprovalFlowNode{Key: "first", ApproverIDs: []string{"a", "b"}, Mode: "all", AutoAction: "reject", Sort: 1},
		model.ApprovalFlowNode{Key: "last", ApproverIDs: []string{"c"}, Mode: "any", Sort: 2},
	)
	approvalTestAgeNode(t, db)
	if got := h.runApprovalTimeoutSweep(); got != 1 {
		t.Errorf("runApprovalTimeoutSweep(auto reject) = %d, want 1", got)
	}
	if got := h.repo.GetApprovalByID("approval").Status; got != "rejected" {
		t.Errorf("runApprovalTimeoutSweep(auto reject).status = %s, want rejected", got)
	}
	for _, step := range h.repo.GetApprovalSteps("approval") {
		if step.Status != "skipped" {
			t.Errorf("runApprovalTimeoutSweep(auto reject).step(%s) = %s, want skipped", step.ApproverID, step.Status)
		}
	}
	if got := h.runApprovalTimeoutSweep(); got != 0 {
		t.Errorf("runApprovalTimeoutSweep(already rejected) = %d, want 0", got)
	}
}

func TestApprovalRuntimeAmbiguousLegacyFlowStopsAutomaticActions(t *testing.T) {
	h, db := approvalTestDB(t)
	node := model.ApprovalFlowNode{Key: "same-key", ApproverIDs: []string{"a"}, Mode: "any", AutoAction: "reject"}
	approvalTestFlow(t, h, node)
	flow := model.ApprovalFlow{ID: "another-flow", Code: "another-code", IsActive: true, Nodes: []model.ApprovalFlowNode{node}}
	if err := h.repo.CreateApprovalFlow(&flow); err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.Approval{}).Where("id = ?", "approval").Updates(map[string]interface{}{"flow_id": "", "flow_snapshot": "", "active_since": nil}).Error; err != nil {
		t.Fatal(err)
	}
	if got := h.runApprovalTimeoutSweep(); got != 1 {
		t.Errorf("runApprovalTimeoutSweep(ambiguous legacy flow) = %d, want 1 admin warning", got)
	}
	if got := h.repo.GetApprovalByID("approval").Status; got != "pending" {
		t.Errorf("runApprovalTimeoutSweep(ambiguous legacy flow).status = %s, want pending", got)
	}
	if got := h.runApprovalTimeoutSweep(); got != 0 {
		t.Errorf("runApprovalTimeoutSweep(ambiguous legacy flow repeated) = %d, want 0", got)
	}
	var count int64
	if err := db.Model(&model.Notification{}).Where("user_id = ?", "admin").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("runApprovalTimeoutSweep(ambiguous legacy flow).adminNotifications = %d, want 1", count)
	}
}

func TestApprovalRuntimeBusinessFailureRollsBack(t *testing.T) {
	h, db := approvalTestDB(t)
	if err := db.Create(&model.Contract{ID: "contract", Name: "contract", Status: "pending"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("ALTER TABLE contracts ADD CONSTRAINT reject_approval CHECK (status <> 'approved')").Error; err != nil {
		t.Fatal(err)
	}
	flow := model.ApprovalFlow{ID: "flow", Code: "contract_sign", ResourceType: "contract", IsActive: true, Nodes: []model.ApprovalFlowNode{{Key: "first", ApproverIDs: []string{"a"}, Mode: "any"}}}
	if err := h.repo.CreateApprovalFlow(&flow); err != nil {
		t.Fatal(err)
	}
	ap := &model.Approval{ID: "approval", Title: "contract", Type: "contract_sign", ResourceType: "contract", ResourceID: "contract", ApplicantID: "applicant"}
	if err := h.createApprovalWithFlow(ap); err != nil {
		t.Fatal(err)
	}
	if got := approvalTestRequest(t, h, "a", "/approvals/approval/approve", `{}`, h.ApproveApproval); got != 409 {
		t.Errorf("ApproveApproval(contract update fails) = %d, want 409", got)
	}
	if got := h.repo.GetApprovalByID("approval").Status; got != "pending" {
		t.Errorf("ApproveApproval(contract update fails).status = %s, want pending", got)
	}
	for _, step := range h.repo.GetApprovalSteps("approval") {
		if step.Status != "pending" {
			t.Errorf("ApproveApproval(contract update fails).step = %s, want pending", step.Status)
		}
	}
	var count int64
	if err := db.Model(&model.Notification{}).Where("user_id = ?", "applicant").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("ApproveApproval(contract update fails).resultNotifications = %d, want 0", count)
	}
}

func TestApprovalRuntimeDNDKeepsInboxNotification(t *testing.T) {
	h, db := approvalTestDB(t)
	pref := model.NotificationPreference{ID: "pref", UserID: "a", EnableP1: true, DndEnabled: true}
	if err := db.Create(&pref).Error; err != nil {
		t.Fatal(err)
	}
	// 覆盖全部小时，不依赖测试机时区或执行时刻。
	if err := db.Model(&pref).Updates(map[string]interface{}{"dnd_start_hour": 0, "dnd_end_hour": 24}).Error; err != nil {
		t.Fatal(err)
	}
	approvalTestFlow(t, h, model.ApprovalFlowNode{Key: "first", ApproverIDs: []string{"a"}, Mode: "any"})
	var count int64
	if err := db.Model(&model.Notification{}).Where("user_id = ? AND resource_id = ?", "a", "approval").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("createApprovalWithFlow(DND enabled).inboxNotifications = %d, want 1", count)
	}
}

func TestApprovalRuntimeEscalationUsesSnapshotAndSort(t *testing.T) {
	h, db := approvalTestDB(t)
	approvalTestFlow(t, h,
		model.ApprovalFlowNode{Key: "last", ApproverIDs: []string{"c"}, Mode: "any", Sort: 30},
		model.ApprovalFlowNode{Key: "first", ApproverIDs: []string{"a"}, Mode: "any", Sort: 10, AutoAction: "escalate"},
		model.ApprovalFlowNode{Key: "middle", ApproverIDs: []string{"b"}, Mode: "any", Sort: 20},
	)
	approvalTestAgeNode(t, db)
	// 修改定义不能改变已启动实例的节点、顺序和超时动作。
	if err := db.Model(&model.ApprovalFlow{}).Where("id = ?", "flow").Update("nodes", "[]").Error; err != nil {
		t.Fatal(err)
	}
	if got := h.runApprovalTimeoutSweep(); got != 1 {
		t.Errorf("runApprovalTimeoutSweep(changed definition) = %d, want 1", got)
	}
	ap := h.repo.GetApprovalByID("approval")
	if ap.Status != "pending" || ap.ActiveNodeKey != "middle" || ap.ApproverID != "b" {
		t.Errorf("runApprovalTimeoutSweep(changed definition).approval = %+v, want middle pending for b", ap)
	}
	steps := h.repo.GetApprovalSteps("approval")
	for i, want := range []string{"skipped", "pending", "waiting"} {
		if steps[i].Status != want {
			t.Errorf("runApprovalTimeoutSweep(sorted nodes).step[%d] = %s, want %s", i, steps[i].Status, want)
		}
	}
	var count int64
	if err := db.Model(&model.Notification{}).Where("user_id = ? AND category = ?", "b", "approval").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("runApprovalTimeoutSweep(escalate).nextApproverNotifications = %d, want 1", count)
	}
}

func TestApprovalRuntimeConcurrentAllSign(t *testing.T) {
	h, db := approvalTestDB(t)
	approvalTestFlow(t, h, model.ApprovalFlowNode{Key: "required", ApproverIDs: []string{"a", "b"}, Mode: "all"})
	ap := h.repo.GetApprovalByID("approval")
	if ap.ApproverID != "" || !strings.Contains(ap.ApproverName, "a") || !strings.Contains(ap.ApproverName, "b") {
		t.Errorf("createApprovalWithFlow(all).assignees = %s/%s, want both a and b without sole approver", ap.ApproverID, ap.ApproverName)
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make(chan int, 2)
	for _, id := range []string{"a", "b"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results <- approvalTestRequest(t, h, id, "/approvals/approval/approve", `{}`, h.ApproveApproval)
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	for got := range results {
		if got != 200 {
			t.Errorf("ApproveApproval(concurrent all-sign) = %d, want 200", got)
		}
	}
	if got := h.repo.GetApprovalByID("approval").Status; got != "approved" {
		t.Errorf("ApproveApproval(concurrent all-sign).status = %s, want approved", got)
	}
	for _, step := range h.repo.GetApprovalSteps("approval") {
		if step.Status != "approved" {
			t.Errorf("ApproveApproval(concurrent all-sign).step(%s) = %s, want approved", step.ApproverID, step.Status)
		}
	}
	var count int64
	if err := db.Model(&model.Notification{}).Where("user_id = ?", "applicant").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("ApproveApproval(concurrent all-sign).resultNotifications = %d, want 1", count)
	}
}

func TestApprovalRuntimeRejectsMalformedConditions(t *testing.T) {
	vars := map[string]float64{"amount": 2000000}
	for _, condition := range []string{"amount >= nonsense", "amount = 1", "amount > NaN", "amount < +Inf", "amount > 1 &&", "missing > 1"} {
		if err := validateApprovalConditionVars(condition, vars); err == nil {
			t.Errorf("validateApprovalConditionVars(%q) = nil, want error", condition)
		}
	}
	for _, condition := range []string{"", "amount >= 1000000", "amount < 3000000 && amount != 0"} {
		if err := validateApprovalConditionVars(condition, vars); err != nil {
			t.Errorf("validateApprovalConditionVars(%q) = %v, want nil", condition, err)
		}
	}
}

func TestApprovalRuntimeGenericEndpointCannotWriteBusinessResource(t *testing.T) {
	h, db := approvalTestDB(t)
	if err := db.Create(&model.Contract{ID: "contract", Name: "other owner's contract", OwnerID: "b", Status: "draft"}).Error; err != nil {
		t.Fatal(err)
	}
	body := `{"title":"forged","type":"contract_sign","resourceType":"contract","resourceId":"contract"}`
	if got := approvalTestRequest(t, h, "a", "/approvals", body, h.CreateApproval); got != 400 {
		t.Errorf("CreateApproval(generic endpoint, business resource) = %d, want 400", got)
	}
	var count int64
	if err := db.Model(&model.Approval{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("CreateApproval(generic endpoint, business resource).count = %d, want 0", count)
	}
}

func TestApprovalRuntimeAutomaticDelegateCannotCollapseAllSign(t *testing.T) {
	h, _ := approvalTestDB(t)
	now := time.Now()
	d := model.ApprovalDelegate{ID: "delegate-rule", DelegatorID: "a", DelegateToID: "b", StartTime: now.Add(-time.Hour).Format(time.RFC3339), EndTime: now.Add(time.Hour).Format(time.RFC3339), Scope: "all", IsActive: true}
	if err := h.repo.CreateApprovalDelegate(&d); err != nil {
		t.Fatal(err)
	}
	flow := model.ApprovalFlow{ID: "flow", Code: "test", IsActive: true, Nodes: []model.ApprovalFlowNode{{Key: "all", ApproverIDs: []string{"a", "b"}, Mode: "all", AllowDelegate: true}}}
	if err := h.repo.CreateApprovalFlow(&flow); err != nil {
		t.Fatal(err)
	}
	ap := &model.Approval{ID: "approval", Title: "test", Type: "test", ApplicantID: "applicant"}
	if err := h.createApprovalWithFlow(ap); err == nil {
		t.Errorf("createApprovalWithFlow(all-sign a,b with a->b rule) = nil, want configuration error")
	}
	if got := h.repo.GetApprovalByID("approval"); got != nil {
		t.Errorf("createApprovalWithFlow(conflicting delegation).approval = %+v, want rolled back", got)
	}
}

func TestApprovalFlowNodeLookup(t *testing.T) {
	flow := &model.ApprovalFlow{
		Nodes: []model.ApprovalFlowNode{
			{Key: "manager", ApproverIDs: []string{"a"}, Mode: "any"},
			{Key: "director", ApproverIDs: []string{"b"}, Mode: "all"},
		},
	}
	if n := approvalFlowNode(flow, "manager"); n == nil || n.Key != "manager" {
		t.Errorf("approvalFlowNode(manager) = %v, want manager node", n)
	}
	if n := approvalFlowNode(flow, "director"); n == nil || n.Mode != "all" {
		t.Errorf("approvalFlowNode(director) = %v, want director with mode=all", n)
	}
	if n := approvalFlowNode(flow, "nonexistent"); n != nil {
		t.Errorf("approvalFlowNode(nonexistent) = %v, want nil", n)
	}
	if n := approvalFlowNode(nil, "manager"); n != nil {
		t.Errorf("approvalFlowNode(nil flow) = %v, want nil", n)
	}
}

func TestSortedApprovalNodesStableOrder(t *testing.T) {
	nodes := []model.ApprovalFlowNode{
		{Key: "c", Sort: 30},
		{Key: "a1", Sort: 10},
		{Key: "a2", Sort: 10}, // same Sort as a1, stable sort preserves input order
		{Key: "b", Sort: 20},
	}
	sorted := sortedApprovalNodes(nodes)
	want := []string{"a1", "a2", "b", "c"}
	if len(sorted) != len(want) {
		t.Fatalf("sortedApprovalNodes length = %d, want %d", len(sorted), len(want))
	}
	for i, w := range want {
		if sorted[i].Key != w {
			t.Errorf("sortedApprovalNodes[%d] = %s, want %s", i, sorted[i].Key, w)
		}
	}
	// original slice must not be mutated
	if nodes[0].Key != "c" {
		t.Errorf("sortedApprovalNodes mutated original: nodes[0] = %s, want c", nodes[0].Key)
	}
}

func TestValidateApprovalConditionVars(t *testing.T) {
	tests := []struct {
		name      string
		condition string
		vars      map[string]float64
		wantErr   bool
	}{
		{"empty condition", "", map[string]float64{}, false},
		{"valid single", "amount>=10000", map[string]float64{"amount": 50000}, false},
		{"valid compound", "amount>=10000&&profitRate<0.2", map[string]float64{"amount": 50000, "profitRate": 0.1}, false},
		{"missing var", "amount>=10000", map[string]float64{}, true},
		{"invalid operator", "amount!10000", map[string]float64{"amount": 50000}, true},
		{"no field", ">=10000", map[string]float64{}, true},
		{"non-numeric rhs", "amount>=abc", map[string]float64{"amount": 50000}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateApprovalConditionVars(tt.condition, tt.vars)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateApprovalConditionVars(%q) error = %v, wantErr = %v", tt.condition, err, tt.wantErr)
			}
		})
	}
}
