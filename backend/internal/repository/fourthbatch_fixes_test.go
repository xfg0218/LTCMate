package repository

// 第四批 P2 修复测试：
// #5 阶段门乱序防护：推进 G1-G4 前，全部前序门必须已通过（passed/conditional_pass）

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"ltcmate/internal/model"
	"ltcmate/internal/testdb"
)

func TestAdvanceStageGateRequiresPredecessorPassed(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectStageGate{}, &model.GateCondition{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-g", ProjectNumber: "PRJ-G", Name: "阶段门项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	for _, g := range []string{"G0", "G1", "G3"} {
		if _, err := r.EnsureStageGate("proj-g", g, "u1"); err != nil {
			t.Fatal(err)
		}
	}
	// G0 仍 pending：G1 不得放行
	if err := r.AdvanceStageGateTx("proj-g", "G1", "passed", "u1", "", nil, nil, nil, ""); err == nil {
		t.Fatal("前序门 G0 未通过，G1 不应放行")
	}
	// G0 通过 → G1 可放行
	if err := r.AdvanceStageGateTx("proj-g", "G0", "passed", "u1", "", nil, nil, nil, ""); err != nil {
		t.Fatal(err)
	}
	if err := r.AdvanceStageGateTx("proj-g", "G1", "passed", "u1", "", nil, nil, nil, ""); err != nil {
		t.Fatalf("G0 已通过后 G1 应可放行：%v", err)
	}
	// 乱序跳门：G2 未决策，G3 不得放行
	if err := r.AdvanceStageGateTx("proj-g", "G3", "passed", "u1", "", nil, nil, nil, ""); err == nil {
		t.Fatal("G2 未通过时 G3 不应放行（禁止跳门）")
	}
	// conditional_pass 同样受前序约束，且视同放行供后续门推进
	if _, err := r.EnsureStageGate("proj-g", "G2", "u1"); err != nil {
		t.Fatal(err)
	}
	cond := []model.GateCondition{{Description: "整改", OwnerID: "u1", DueDate: "2027-01-01"}}
	if err := r.AdvanceStageGateTx("proj-g", "G2", "conditional_pass", "u1", "", nil, nil, cond, ""); err != nil {
		t.Fatalf("G0/G1 已通过，G2 有条件通过应放行：%v", err)
	}
	if err := r.AdvanceStageGateTx("proj-g", "G3", "passed", "u1", "", nil, nil, nil, ""); err != nil {
		t.Fatalf("G2 有条件通过视同放行，G3 应可推进：%v", err)
	}
}

func TestAdvanceStageGateFailedDecisionNotBlockedByPredecessor(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectStageGate{}, &model.GateCondition{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-gf", ProjectNumber: "PRJ-GF", Name: "否决项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := r.EnsureStageGate("proj-gf", "G1", "u1"); err != nil {
		t.Fatal(err)
	}
	// failed 是否决记录，不推进阶段，不受前序门约束
	if err := r.AdvanceStageGateTx("proj-gf", "G1", "failed", "u1", "材料不足", nil, nil, nil, ""); err != nil {
		t.Fatalf("failed 决定不应被前序门拦截：%v", err)
	}
}
// #6 G0 懒初始化修复：项目创建立置 G0/pending，不得等首次 advance 才建门。

func TestCreateProjectInitializesG0PendingGate(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectStageGate{}, &model.GateCondition{}, &model.Customer{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Customer{ID: "c-g0", Name: "门客户"}).Error; err != nil {
		t.Fatal(err)
	}
	p := &model.Project{ID: "proj-g0", ProjectNumber: "PRJ-G0", Name: "门初始化项目", CustomerID: "c-g0", ProjectManager: "u1"}
	if err := r.CreateProject(p); err != nil {
		t.Fatal(err)
	}
	gate, ok := r.GetProjectStageGate("proj-g0", "G0")
	if !ok || gate.Status != "pending" {
		t.Fatalf("创建项目后 G0 门应为 pending，got ok=%v gate=%+v", ok, gate)
	}
	got, _ := r.GetProject("proj-g0")
	if got.CurrentGate != "G0" {
		t.Errorf("CurrentGate = %q, want G0（创建即置当前门）", got.CurrentGate)
	}
}

// #8 PM 统一用户 ID：存量项目 ProjectManager 可能存姓名，
// 通知/指派前须解析为用户 ID（ID 直查；姓名仅唯一在职匹配才认）。

func TestResolveProjectManagerUserID(t *testing.T) {
	db := testdb.Open(t, &model.User{})
	r := (&Repository{}).WithTx(db)
	for _, u := range []model.User{
		{ID: "u-san", Username: "u-san", Name: "张三", Status: 1},
		{ID: "u-si", Username: "u-si", Name: "李四", Status: 1},
	} {
		if err := db.Create(&u).Error; err != nil {
			t.Fatal(err)
		}
	}
	if got := r.ResolveProjectManagerUserID("u-san"); got != "u-san" {
		t.Errorf("ID 直查 = %q, want u-san", got)
	}
	if got := r.ResolveProjectManagerUserID("张三"); got != "u-san" {
		t.Errorf("唯一在职姓名匹配 = %q, want u-san", got)
	}
	if got := r.ResolveProjectManagerUserID("不存在"); got != "" {
		t.Errorf("无法解析 = %q, want 空", got)
	}
	if err := db.Create(&model.User{ID: "u-san2", Username: "u-san2", Name: "张三", Status: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if got := r.ResolveProjectManagerUserID("张三"); got != "" {
		t.Errorf("重名歧义 = %q, want 空（不得误认）", got)
	}
	if got := r.ResolveProjectManagerUserID(""); got != "" {
		t.Errorf("空值 = %q, want 空", got)
	}
}

// #9 项目编号业务序列：PRJ-日期-序号，不得用 UnixNano。

func TestProjectNumberBusinessSequence(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.Customer{}, &model.ProjectStageGate{}, &model.GateCondition{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Customer{ID: "c-seq", Name: "编号客户"}).Error; err != nil {
		t.Fatal(err)
	}
	prefix := "PRJ-" + time.Now().Format("20060102") + "-"
	for i := 1; i <= 2; i++ {
		p := &model.Project{Name: fmt.Sprintf("编号项目%d", i), CustomerID: "c-seq"}
		if err := r.CreateProject(p); err != nil {
			t.Fatal(err)
		}
		want := fmt.Sprintf("%s%03d", prefix, i)
		if p.ProjectNumber != want {
			t.Errorf("项目编号 = %q, want %q（日期+业务序列）", p.ProjectNumber, want)
		}
	}
}

// #29 满意度纳入客户健康分：低分拉低、高分抬升
func TestCustomerHealthReflectsSatisfaction(t *testing.T) {
	db := testdb.Open(t, &model.Customer{}, &model.CustomerFollowUpRecord{}, &model.CustomerContact{},
		&model.SupportTicket{}, &model.Opportunity{}, &model.HealthScoreConfig{})
	r := (&Repository{}).WithTx(db)
	cust := model.Customer{ID: "c-sat", Name: "满意度客户", Industry: "制造", Region: "华南", Type: "enterprise", Level: "A", Website: "x.com", Phone: "123", Owner: "u1", Source: "referral"}
	if err := db.Create(&cust).Error; err != nil {
		t.Fatal(err)
	}
	if err := r.RecalcCustomerHealth("c-sat"); err != nil {
		t.Fatal(err)
	}
	base := r.GetCustomer("c-sat").HealthScore
	now := time.Now().Format(time.RFC3339)
	tk := model.SupportTicket{ID: "t-sat", TicketNumber: "SAT-1", CustomerID: "c-sat", Title: "评分工单", Status: "closed", SatisfactionScore: 1, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&tk).Error; err != nil {
		t.Fatal(err)
	}
	if err := r.RecalcCustomerHealth("c-sat"); err != nil {
		t.Fatal(err)
	}
	low := r.GetCustomer("c-sat").HealthScore
	if low >= base {
		t.Fatalf("低满意度应拉低健康分：base=%d low=%d", base, low)
	}
	if err := db.Model(&model.SupportTicket{}).Where("id = ?", "t-sat").Update("satisfaction_score", 5).Error; err != nil {
		t.Fatal(err)
	}
	if err := r.RecalcCustomerHealth("c-sat"); err != nil {
		t.Fatal(err)
	}
	high := r.GetCustomer("c-sat").HealthScore
	if high <= base {
		t.Fatalf("高满意度应抬升健康分：base=%d high=%d", base, high)
	}
}

// #23 死字段清理：工时功能已物理删除，周报 workHours / 月报 workHoursTotal、utilizationRate 恒 0 无写入
func TestDeadWorkHoursFieldsRemoved(t *testing.T) {
	for _, tc := range []struct {
		v   interface{}
		key string
	}{
		{model.WeeklyReport{}, "workHours"},
		{model.MonthlyReport{}, "workHoursTotal"},
		{model.MonthlyReport{}, "utilizationRate"},
	} {
		b, err := json.Marshal(tc.v)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]interface{}
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		if _, ok := m[tc.key]; ok {
			t.Errorf("%T 仍暴露死字段 %s（工时功能已删除，恒 0 无写入）", tc.v, tc.key)
		}
	}
}

// 存量库兜底：四批修复新增的列必须由 ensureLateSchema 幂等补齐，
// 否则旧库（DDL-first，跳过 AutoMigrate）读写新字段直接 SQL 报错。
func TestEnsureLateSchemaCoversFourthBatchColumns(t *testing.T) {
	db := testdb.Open(t)
	r := (&Repository{}).WithTx(db)
	// 模拟旧库：只有旧结构的最小表
	for _, ddl := range []string{
		`CREATE TABLE projects (id varchar(64) PRIMARY KEY, project_number varchar(64), name varchar(256), status varchar(32))`,
		`CREATE TABLE project_milestones (id varchar(64) PRIMARY KEY, project_id varchar(64))`,
		`CREATE TABLE weekly_reports (id varchar(64) PRIMARY KEY, project_id varchar(64))`,
		`CREATE TABLE monthly_reports (id varchar(64) PRIMARY KEY, project_id varchar(64))`,
	} {
		if err := db.Exec(ddl).Error; err != nil {
			t.Fatal(err)
		}
	}
	r.ensureLateSchema()
	for _, tc := range []struct{ table, column string }{
		{"projects", "order_id"},
		{"projects", "delivery_scope"},
		{"projects", "template_id"},
		{"project_milestones", "baseline_date"},
		{"weekly_reports", "cost_to_date"},
		{"weekly_reports", "last_week_plan"},
		{"monthly_reports", "cpi"},
		{"monthly_reports", "spi"},
		{"monthly_reports", "cost_to_date"},
	} {
		var n int64
		db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_name = ? AND column_name = ?", tc.table, tc.column).Scan(&n)
		if n == 0 {
			t.Errorf("旧库兜底缺列：%s.%s", tc.table, tc.column)
		}
	}
	// 幂等：重复执行不报错
	r.ensureLateSchema()
}
