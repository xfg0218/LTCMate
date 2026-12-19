package repository

// 第三批"度量替代与闭环"修复测试：
// #19 SPI/CPI 空数据守卫：无 EVM 数据时月报/风险聚合不得伪装健康值 1

import (
	"testing"
	"time"

	"ltcmate/internal/model"
	"ltcmate/internal/testdb"
)

func TestMonthlyReportNoEvmDataNotFakeHealthy(t *testing.T) {
	db := testdb.Open(t,
		&model.Project{}, &model.MonthlyReport{}, &model.CostEntry{},
		&model.WeeklyReport{}, &model.Bug{}, &model.ProjectChange{},
		&model.ProjectRisk{}, &model.ProjectIssue{}, &model.ProjectMilestone{},
	)
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-m", ProjectNumber: "PRJ-M", Name: "无度量项目", CustomerID: "c1", BudgetAmount: 100000}).Error; err != nil {
		t.Fatal(err)
	}

	mr := r.AutoGenerateMonthlyReportDraft("proj-m")
	r.CreateMonthlyReport(mr)

	var got model.MonthlyReport
	if err := db.First(&got, "project_id = ?", "proj-m").Error; err != nil {
		t.Fatal(err)
	}
	// 无成本/进度数据：CPI/SPI 必须为 0（表示无度量），不得落库为默认 1（伪装健康）
	if got.CPI != 0 {
		t.Errorf("无数据月报 CPI = %v, want 0（不得默认 1）", got.CPI)
	}
	if got.SPI != 0 {
		t.Errorf("无数据月报 SPI = %v, want 0（不得默认 1）", got.SPI)
	}
}

func TestAggregateProjectRiskDataNoEvmZeroNotFakeHealthy(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.CostEntry{}, &model.ProjectRisk{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-r", ProjectNumber: "PRJ-R", Name: "无度量项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	data := r.AggregateProjectRiskData("proj-r")
	if spi, _ := data["spi"].(float64); spi != 0 {
		t.Errorf("无 EVM 数据 spi = %v, want 0（不得默认 1.0 伪装健康）", spi)
	}
	if cpi, _ := data["cpi"].(float64); cpi != 0 {
		t.Errorf("无 EVM 数据 cpi = %v, want 0（不得默认 1.0 伪装健康）", cpi)
	}
}

// #20 CostThisWeek 必须是周增量（本期累计 - 上期累计快照），不得把累计值当周成本。

func TestWeeklyReportCostThisWeekIsIncrement(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.WeeklyReport{}, &model.ProjectTask{},
		&model.ProjectRisk{}, &model.ProjectIssue{}, &model.ProjectMilestone{},
		&model.ProjectDeliverable{}, &model.ProjectChange{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-c", ProjectNumber: "PRJ-C", Name: "成本项目", CustomerID: "c1", ActualCost: 10000, BudgetAmount: 50000}).Error; err != nil {
		t.Fatal(err)
	}
	// 上期周报：累计成本快照 6000
	if err := db.Create(&model.WeeklyReport{ID: "wr-prev", ProjectID: "proj-c", ReportPeriod: "2020-W01", Status: "submitted", CostToDate: 6000}).Error; err != nil {
		t.Fatal(err)
	}
	wr := r.AutoGenerateWeeklyReportDraft("proj-c")
	if wr.CostToDate != 10000 {
		t.Errorf("CostToDate = %v, want 10000（本期累计快照）", wr.CostToDate)
	}
	if wr.CostThisWeek != 4000 {
		t.Errorf("CostThisWeek = %v, want 4000（10000-6000 周增量，而非累计值）", wr.CostThisWeek)
	}
}

func TestWeeklyReportCostThisWeekFirstReportAndNegativeGuard(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.WeeklyReport{}, &model.ProjectTask{},
		&model.ProjectRisk{}, &model.ProjectIssue{}, &model.ProjectMilestone{},
		&model.ProjectDeliverable{}, &model.ProjectChange{})
	r := (&Repository{}).WithTx(db)
	// 首份周报：无上期快照 → 周增量=累计值
	if err := db.Create(&model.Project{ID: "proj-c1", ProjectNumber: "PRJ-C1", Name: "首报项目", CustomerID: "c1", ActualCost: 3000}).Error; err != nil {
		t.Fatal(err)
	}
	wr := r.AutoGenerateWeeklyReportDraft("proj-c1")
	if wr.CostThisWeek != 3000 {
		t.Errorf("首份周报 CostThisWeek = %v, want 3000", wr.CostThisWeek)
	}
	// 累计值被下修（纠错）：增量不得为负
	if err := db.Create(&model.Project{ID: "proj-c2", ProjectNumber: "PRJ-C2", Name: "下修项目", CustomerID: "c1", ActualCost: 2000}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.WeeklyReport{ID: "wr-prev2", ProjectID: "proj-c2", ReportPeriod: "2020-W01", Status: "submitted", CostToDate: 5000}).Error; err != nil {
		t.Fatal(err)
	}
	wr2 := r.AutoGenerateWeeklyReportDraft("proj-c2")
	if wr2.CostThisWeek != 0 {
		t.Errorf("累计下修时 CostThisWeek = %v, want 0（不得为负）", wr2.CostThisWeek)
	}
}
// #18 轻量 EVM 替代：成本录入 CRUD 已删除，cost_entries 无写入来源。
// GetEVM 在无成本分录时回退推导：PV/EV 按里程碑等权（到期/达成比例×BAC），
// 无里程碑时 EV 按任务进度%；AC 取项目手工维护的累计实际成本。

func TestGetEVMFallbackMilestoneWeights(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.CostEntry{}, &model.ProjectMilestone{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-e", ProjectNumber: "PRJ-E", Name: "推导项目", CustomerID: "c1", BudgetAmount: 100000, ActualCost: 50000}).Error; err != nil {
		t.Fatal(err)
	}
	past := time.Now().AddDate(0, 0, -10).Format("2006-01-02")
	future := time.Now().AddDate(0, 0, 10).Format("2006-01-02")
	for _, m := range []model.ProjectMilestone{
		{ID: "ms1", ProjectID: "proj-e", Name: "已达成", PlannedDate: past, ActualDate: past, Status: "completed"},
		{ID: "ms2", ProjectID: "proj-e", Name: "到期未达成", PlannedDate: past, Status: "in_progress"},
		{ID: "ms3", ProjectID: "proj-e", Name: "未到期一", PlannedDate: future, Status: "pending"},
		{ID: "ms4", ProjectID: "proj-e", Name: "未到期二", PlannedDate: future, Status: "pending"},
	} {
		if err := db.Create(&m).Error; err != nil {
			t.Fatal(err)
		}
	}
	evm, err := r.GetEVM("proj-e")
	if err != nil {
		t.Fatal(err)
	}
	if evm["BAC"] != 100000 {
		t.Errorf("BAC = %v, want 100000", evm["BAC"])
	}
	if evm["PV"] != 50000 {
		t.Errorf("PV = %v, want 50000（2/4 里程碑已到期 × BAC）", evm["PV"])
	}
	if evm["EV"] != 25000 {
		t.Errorf("EV = %v, want 25000（1/4 里程碑已达成 × BAC）", evm["EV"])
	}
	if evm["AC"] != 50000 {
		t.Errorf("AC = %v, want 50000（项目累计实际成本）", evm["AC"])
	}
	if evm["SPI"] != 0.5 || evm["CPI"] != 0.5 {
		t.Errorf("SPI/CPI = %v/%v, want 0.5/0.5", evm["SPI"], evm["CPI"])
	}
}

func TestGetEVMFallbackNoMilestonesUsesProgress(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.CostEntry{}, &model.ProjectMilestone{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-p", ProjectNumber: "PRJ-P", Name: "进度项目", CustomerID: "c1", BudgetAmount: 100000, ActualCost: 30000, ProgressPct: 40}).Error; err != nil {
		t.Fatal(err)
	}
	evm, err := r.GetEVM("proj-p")
	if err != nil {
		t.Fatal(err)
	}
	if evm["EV"] != 40000 {
		t.Errorf("EV = %v, want 40000（无里程碑时按进度 40%% × BAC）", evm["EV"])
	}
	if evm["AC"] != 30000 {
		t.Errorf("AC = %v, want 30000", evm["AC"])
	}
	if evm["PV"] != 0 {
		t.Errorf("无日期无里程碑 PV = %v, want 0", evm["PV"])
	}
}

func TestGetEVMCostEntriesStillPreferred(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.CostEntry{}, &model.ProjectMilestone{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-ce", ProjectNumber: "PRJ-CE", Name: "分录项目", CustomerID: "c1", BudgetAmount: 100000, ActualCost: 999999}).Error; err != nil {
		t.Fatal(err)
	}
	for _, e := range []model.CostEntry{
		{ID: "ce-p", ProjectID: "proj-ce", EntryType: "planned", CostCategory: "labor", Description: "计划", Amount: 60000},
		{ID: "ce-e", ProjectID: "proj-ce", EntryType: "ev", CostCategory: "labor", Description: "挣值", Amount: 30000},
		{ID: "ce-a", ProjectID: "proj-ce", EntryType: "actual", CostCategory: "labor", Description: "实际", Amount: 40000},
	} {
		if err := db.Create(&e).Error; err != nil {
			t.Fatal(err)
		}
	}
	evm, err := r.GetEVM("proj-ce")
	if err != nil {
		t.Fatal(err)
	}
	if evm["PV"] != 60000 || evm["EV"] != 30000 || evm["AC"] != 40000 {
		t.Errorf("有成本分录时应优先分录: PV/EV/AC = %v/%v/%v, want 60000/30000/40000", evm["PV"], evm["EV"], evm["AC"])
	}
}

// #18/#8 历史 done 状态任务兼容：统计口径视 done 为已完成，进度不得漏算。

func TestRecalcProgressTreatsLegacyDoneAsCompleted(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectTask{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-d", ProjectNumber: "PRJ-D", Name: "历史项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProjectTask{ID: "task-d", ProjectID: "proj-d", Title: "历史任务", Status: "done"}).Error; err != nil {
		t.Fatal(err)
	}
	r.recalcProjectProgress("proj-d")
	p, _ := r.GetProject("proj-d")
	if p.ProgressPct != 100 {
		t.Errorf("历史 done 任务进度 = %d, want 100（done 视同 completed）", p.ProgressPct)
	}
}

// #13 周承诺核对：生成新周报草稿时带上上一份已提交周报的"下周计划"，供 PM 对照核对。

func TestWeeklyReportDraftCarriesLastWeekPlan(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.WeeklyReport{}, &model.ProjectTask{},
		&model.ProjectRisk{}, &model.ProjectIssue{}, &model.ProjectMilestone{},
		&model.ProjectDeliverable{}, &model.ProjectChange{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-lw", ProjectNumber: "PRJ-LW", Name: "承诺项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.WeeklyReport{ID: "wr-lw-prev", ProjectID: "proj-lw", ReportPeriod: "2020-W01", Status: "submitted", PlanForNextWeek: "完成模块A联调"}).Error; err != nil {
		t.Fatal(err)
	}
	wr := r.AutoGenerateWeeklyReportDraft("proj-lw")
	if wr.LastWeekPlan != "完成模块A联调" {
		t.Errorf("LastWeekPlan = %q, want 上期提交的下周计划", wr.LastWeekPlan)
	}
	// 无上期提交周报：承诺为空，不得杜撰
	if err := db.Create(&model.Project{ID: "proj-lw2", ProjectNumber: "PRJ-LW2", Name: "首报项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	wr2 := r.AutoGenerateWeeklyReportDraft("proj-lw2")
	if wr2.LastWeekPlan != "" {
		t.Errorf("无上期周报 LastWeekPlan = %q, want 空", wr2.LastWeekPlan)
	}
}

// #25 SLA 工作时钟：5x8/7x8 的响应/解决时限只在工作时段（09:00-17:00）内消耗，
// 夜间/周末不计时；7x24 与未知模式按自然时间。

func TestAddSLABusinessMinutes(t *testing.T) {
	cases := []struct {
		name    string
		start   string
		minutes int
		mode    string
		want    string
	}{
		{"7x24 自然时间", "2026-12-19T12:00:00Z", 90, "7x24", "2026-12-19T13:30:00Z"},
		{"空模式回退自然时间", "2026-12-19T12:00:00Z", 90, "", "2026-12-19T13:30:00Z"},
		{"5x8 窗口内", "2026-12-16T10:00:00Z", 120, "5x8", "2026-12-16T12:00:00Z"},
		{"5x8 周五下班跨周末", "2026-12-18T16:00:00Z", 120, "5x8", "2026-12-21T10:00:00Z"},
		{"5x8 周六起算", "2026-12-19T12:00:00Z", 60, "5x8", "2026-12-21T10:00:00Z"},
		{"5x8 上班前起算", "2026-12-15T07:00:00Z", 60, "5x8", "2026-12-15T10:00:00Z"},
		{"7x8 周日照常但夜间顺延", "2026-12-20T20:00:00Z", 60, "7x8", "2026-12-21T10:00:00Z"},
		{"7x8 周日窗口内", "2026-12-20T10:00:00Z", 60, "7x8", "2026-12-20T11:00:00Z"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			start, _ := time.Parse(time.RFC3339, tc.start)
			want, _ := time.Parse(time.RFC3339, tc.want)
			got := addSLABusinessMinutes(start, tc.minutes, tc.mode)
			if !got.Equal(want) {
				t.Errorf("addSLABusinessMinutes(%s, %d, %s) = %s, want %s", tc.start, tc.minutes, tc.mode, got.Format(time.RFC3339), tc.want)
			}
		})
	}
}

func TestCreateTicketSLARespectsSupportHours(t *testing.T) {
	db := testdb.Open(t, &model.SupportTicket{}, &model.SLAConfig{}, &model.Contract{}, &model.Project{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.SLAConfig{ID: "sla-5x8", Name: "工作日", Priority: "P2", ResponseTimeMin: 60, ResolutionTimeMin: 480, SupportHours: "5x8", Status: "active"}).Error; err != nil {
		t.Fatal(err)
	}
	tk := &model.SupportTicket{CustomerID: "c1", Title: "时钟工单", Priority: "P2"}
	if err := r.CreateSupportTicketWithSLA(tk); err != nil {
		t.Fatal(err)
	}
	if tk.SlaResponseDueAt == "" || tk.SlaDueAt == "" {
		t.Fatal("SLA 双时限应已计算")
	}
	now := time.Now()
	respDue, _ := time.Parse(time.RFC3339, tk.SlaResponseDueAt)
	// 5x8 下截止时间不得早于自然时间推算（工作时钟只会更晚或相等）
	if respDue.Before(now.Add(60 * time.Minute).Add(-2 * time.Second)) {
		t.Errorf("5x8 响应截止 %s 早于自然时间下限", tk.SlaResponseDueAt)
	}
}

// #22 AI 排程死 SQL 修复：personnel_profiles 已删除、tasks/assignee 为不存在表/列；
// 成员技能降级为空、负载改从 project_tasks 统计；待排任务口径统一 completed/done。

func TestGetProjectPendingTasksExcludesCompleted(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectTask{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-pd", ProjectNumber: "PRJ-PD", Name: "排程项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	for _, tk := range []model.ProjectTask{
		{ID: "pd-1", ProjectID: "proj-pd", Title: "待办", Status: "todo"},
		{ID: "pd-2", ProjectID: "proj-pd", Title: "进行中", Status: "in_progress"},
		{ID: "pd-3", ProjectID: "proj-pd", Title: "已完成", Status: "completed"},
		{ID: "pd-4", ProjectID: "proj-pd", Title: "历史完成", Status: "done"},
		{ID: "pd-5", ProjectID: "proj-pd", Title: "取消", Status: "cancelled"},
	} {
		if err := db.Create(&tk).Error; err != nil {
			t.Fatal(err)
		}
	}
	pending := r.GetProjectPendingTasks("proj-pd")
	if len(pending) != 2 {
		t.Errorf("待排任务数 = %d, want 2（completed/done/cancelled 均排除）", len(pending))
	}
}

func TestGetProjectMembersWithSkillsLoadFromProjectTasks(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectMember{}, &model.User{}, &model.ProjectTask{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-ms2", ProjectNumber: "PRJ-MS2", Name: "成员项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.User{ID: "u-ms2", Username: "u-ms2", Name: "成员", Status: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProjectMember{ID: "pm-ms2", ProjectID: "proj-ms2", UserID: "u-ms2", Status: "active"}).Error; err != nil {
		t.Fatal(err)
	}
	for _, tk := range []model.ProjectTask{
		{ID: "ms2-1", ProjectID: "proj-ms2", Title: "在办一", Status: "in_progress", AssigneeID: "u-ms2"},
		{ID: "ms2-2", ProjectID: "proj-ms2", Title: "在办二", Status: "todo", AssigneeID: "u-ms2"},
		{ID: "ms2-3", ProjectID: "proj-ms2", Title: "已完成", Status: "completed", AssigneeID: "u-ms2"},
	} {
		if err := db.Create(&tk).Error; err != nil {
			t.Fatal(err)
		}
	}
	members := r.GetProjectMembersWithSkills("proj-ms2")
	if len(members) != 1 {
		t.Fatalf("成员数 = %d, want 1（SQL 不得报错）", len(members))
	}
	if members[0].CurrentLoad != 2 {
		t.Errorf("CurrentLoad = %d, want 2（project_tasks 未完成数）", members[0].CurrentLoad)
	}
	if members[0].UserName != "成员" {
		t.Errorf("UserName = %q, want 成员", members[0].UserName)
	}
}

func TestGetSupportTeamMembersFromUsersNotDeletedProfiles(t *testing.T) {
	db := testdb.Open(t, &model.User{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.User{ID: "csm-ok", Username: "csm-ok", Name: "客服", Status: 1, RoleID: "role-csm"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.User{ID: "csm-off", Username: "csm-off", Name: "停用", Status: 1, RoleID: "role-csm"}).Error; err != nil {
		t.Fatal(err)
	}
	// Status 带 default:1，零值 Create 会被 DB 默认值覆盖，须显式下修
	if err := db.Exec("UPDATE users SET status = 0 WHERE id = ?", "csm-off").Error; err != nil {
		t.Fatal(err)
	}
	members := r.GetSupportTeamMembers()
	if len(members) != 1 || members[0].UserID != "csm-ok" {
		t.Errorf("客服成员 = %+v, want 仅在职 csm-ok（personnel_profiles 已删除）", members)
	}
}
