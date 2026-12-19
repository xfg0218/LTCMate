package repository

// 第一批"假数据止血"修复测试：
// #24 TicketStats 补齐均值/状态分布、无完结样本不恒 100%、slaBreached 过滤
// #10 项目进度按任务完成自动汇总，任务完成自动落 completed_at
// #12 周报 TasksCompleted 仅统计本周完成的任务

import (
	"encoding/json"
	"testing"
	"time"

	"ltcmate/internal/model"
	"ltcmate/internal/testdb"
)

func TestTicketStatsAveragesAndStatusDistribution(t *testing.T) {
	db := testdb.Open(t, &model.SupportTicket{})
	r := (&Repository{}).WithTx(db)
	tickets := []model.SupportTicket{
		{ID: "tk-1", TicketNumber: "T-1", CustomerID: "c1", Title: "已解决未违约", Status: "resolved",
			SlaDueAt: "2026-12-15T00:00:00Z", CreatedAt: "2026-12-14T10:00:00Z",
			FirstResponseAt: "2026-12-14T12:00:00Z", ResolvedAt: "2026-12-14T18:00:00Z", SatisfactionScore: 4},
		{ID: "tk-2", TicketNumber: "T-2", CustomerID: "c1", Title: "已关闭且违约", Status: "closed", SlaBreached: true,
			SlaDueAt: "2026-12-15T12:00:00Z", CreatedAt: "2026-12-15T10:00:00Z",
			FirstResponseAt: "2026-12-15T14:00:00Z", ResolvedAt: "2026-12-16T10:00:00Z", SatisfactionScore: 2},
		{ID: "tk-3", TicketNumber: "T-3", CustomerID: "c1", Title: "处理中无响应", Status: "open",
			CreatedAt: "2026-12-16T09:00:00Z"},
	}
	for i := range tickets {
		if err := db.Create(&tickets[i]).Error; err != nil {
			t.Fatal(err)
		}
	}
	stats := r.TicketStats()

	if got, ok := stats["avgResponseHours"].(float64); !ok || got != 3.0 {
		t.Errorf("avgResponseHours = %v, want 3.0（(2h+4h)/2）", stats["avgResponseHours"])
	}
	if got, ok := stats["avgResolutionHours"].(float64); !ok || got != 16.0 {
		t.Errorf("avgResolutionHours = %v, want 16.0（(8h+24h)/2）", stats["avgResolutionHours"])
	}
	if got, ok := stats["avgSatisfaction"].(float64); !ok || got != 3.0 {
		t.Errorf("avgSatisfaction = %v, want 3.0（(4+2)/2，未评分不计）", stats["avgSatisfaction"])
	}
	raw, err := json.Marshal(stats["byStatus"])
	if err != nil {
		t.Fatalf("byStatus 序列化失败: %v", err)
	}
	var byStatus []struct {
		K string `json:"k"`
		V int64  `json:"v"`
	}
	if err := json.Unmarshal(raw, &byStatus); err != nil {
		t.Fatalf("byStatus 结构不符: %v（raw=%s）", err, raw)
	}
	counts := map[string]int64{}
	for _, item := range byStatus {
		counts[item.K] = item.V
	}
	for status, want := range map[string]int64{"open": 1, "resolved": 1, "closed": 1} {
		if counts[status] != want {
			t.Errorf("byStatus[%s] = %d, want %d", status, counts[status], want)
		}
	}
	if got := stats["slaCompliancePct"]; got != "50.0" {
		t.Errorf("slaCompliancePct = %v, want \"50.0\"（2 单完结 1 单违约）", got)
	}
}

func TestTicketStatsNoDoneSampleNotFullCompliance(t *testing.T) {
	db := testdb.Open(t, &model.SupportTicket{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.SupportTicket{ID: "tk-open", TicketNumber: "T-O", CustomerID: "c1", Title: "未完结", Status: "open", CreatedAt: "2026-12-16T09:00:00Z"}).Error; err != nil {
		t.Fatal(err)
	}
	stats := r.TicketStats()
	if got := stats["slaCompliancePct"]; got != nil {
		t.Errorf("无完结样本时 slaCompliancePct = %v, want nil（不能恒 100%%）", got)
	}
	if got := stats["avgResponseHours"]; got != nil {
		t.Errorf("无响应样本时 avgResponseHours = %v, want nil", got)
	}
	if got := stats["avgResolutionHours"]; got != nil {
		t.Errorf("无解决样本时 avgResolutionHours = %v, want nil", got)
	}
	if got := stats["avgSatisfaction"]; got != nil {
		t.Errorf("无评分样本时 avgSatisfaction = %v, want nil", got)
	}
}

func TestSupportTicketsSlaBreachedFilter(t *testing.T) {
	db := testdb.Open(t, &model.SupportTicket{})
	r := (&Repository{}).WithTx(db)
	for _, tk := range []model.SupportTicket{
		{ID: "tk-b", TicketNumber: "T-B", CustomerID: "c1", Title: "违约单", Status: "open", SlaBreached: true, CreatedAt: "2026-12-16T09:00:00Z"},
		{ID: "tk-n", TicketNumber: "T-N", CustomerID: "c1", Title: "正常单", Status: "open", CreatedAt: "2026-12-16T10:00:00Z"},
	} {
		if err := db.Create(&tk).Error; err != nil {
			t.Fatal(err)
		}
	}
	for name, fetch := range map[string]func(Scope, ListQuery) (*ListResult, error){
		"all":      r.GetAllSupportTicketsPaginated,
		"customer": r.GetSupportTicketsPaginated,
	} {
		q := ListQuery{SlaBreached: "true"}
		q.Normalize()
		result, err := fetch(AllScope(), q)
		if err != nil {
			t.Fatalf("%s: slaBreached=true 查询失败: %v", name, err)
		}
		rows := result.Data.([]model.SupportTicket)
		if result.Total != 1 || len(rows) != 1 || rows[0].ID != "tk-b" {
			t.Errorf("%s: slaBreached=true 返回 %d 行, want 仅 tk-b", name, result.Total)
		}
		q = ListQuery{SlaBreached: "false"}
		q.Normalize()
		result, err = fetch(AllScope(), q)
		if err != nil {
			t.Fatalf("%s: slaBreached=false 查询失败: %v", name, err)
		}
		rows = result.Data.([]model.SupportTicket)
		if result.Total != 1 || len(rows) != 1 || rows[0].ID != "tk-n" {
			t.Errorf("%s: slaBreached=false 返回 %d 行, want 仅 tk-n", name, result.Total)
		}
	}
}

func TestProjectProgressAutoRecalcOnTaskChanges(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectTask{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-p", Name: "进度项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	r.CreateProjectTask(model.ProjectTask{ID: "pt-1", ProjectID: "proj-p", Title: "任务1", Status: "in_progress"})
	r.CreateProjectTask(model.ProjectTask{ID: "pt-2", ProjectID: "proj-p", Title: "任务2", Status: "pending"})

	if ok := r.UpdateProjectTask("pt-1", map[string]interface{}{"status": "completed"}); !ok {
		t.Fatal("UpdateProjectTask(pt-1 → completed) 失败")
	}
	p, _ := r.GetProject("proj-p")
	if p.ProgressPct != 50 {
		t.Errorf("完成 1/2 任务后 progressPct = %d, want 50", p.ProgressPct)
	}
	task := r.GetProjectTaskByID("pt-1")
	if task == nil || task.CompletedAt == "" {
		t.Errorf("任务完成后 completedAt 应自动写入, got %+v", task)
	}

	// 新增任务稀释进度
	r.CreateProjectTask(model.ProjectTask{ID: "pt-3", ProjectID: "proj-p", Title: "任务3", Status: "pending"})
	p, _ = r.GetProject("proj-p")
	if p.ProgressPct != 33 {
		t.Errorf("新增任务后 progressPct = %d, want 33（1/3 四舍五入）", p.ProgressPct)
	}

	// 删除未完成任务提升进度
	if ok := r.DeleteProjectTask("pt-3"); !ok {
		t.Fatal("DeleteProjectTask(pt-3) 失败")
	}
	p, _ = r.GetProject("proj-p")
	if p.ProgressPct != 50 {
		t.Errorf("删除任务后 progressPct = %d, want 50（1/2）", p.ProgressPct)
	}

	// 回退状态清空完成时间并重算
	if ok := r.UpdateProjectTask("pt-1", map[string]interface{}{"status": "in_progress"}); !ok {
		t.Fatal("UpdateProjectTask(pt-1 → in_progress) 失败")
	}
	task = r.GetProjectTaskByID("pt-1")
	if task.CompletedAt != "" {
		t.Errorf("任务回退后 completedAt 应清空, got %q", task.CompletedAt)
	}
	p, _ = r.GetProject("proj-p")
	if p.ProgressPct != 0 {
		t.Errorf("任务回退后 progressPct = %d, want 0", p.ProgressPct)
	}
}

func TestWeeklyReportCountsOnlyThisWeekCompletedTasks(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectTask{}, &model.ProjectRisk{},
		&model.ProjectIssue{}, &model.ProjectMilestone{}, &model.ProjectDeliverable{}, &model.ProjectChange{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Project{ID: "proj-w", Name: "周报项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	thisWeek := now.Format(time.RFC3339)
	lastWeek := now.AddDate(0, 0, -7).Format(time.RFC3339)
	tasks := []model.ProjectTask{
		{ID: "wt-1", ProjectID: "proj-w", Title: "本周完成", Status: "completed", CompletedAt: thisWeek, CreatedAt: lastWeek},
		{ID: "wt-2", ProjectID: "proj-w", Title: "上周完成", Status: "completed", CompletedAt: lastWeek, CreatedAt: lastWeek},
		{ID: "wt-3", ProjectID: "proj-w", Title: "历史完成无完成时间", Status: "completed", UpdatedAt: thisWeek, CreatedAt: lastWeek},
		{ID: "wt-4", ProjectID: "proj-w", Title: "进行中", Status: "in_progress", CreatedAt: thisWeek},
	}
	for i := range tasks {
		if err := db.Create(&tasks[i]).Error; err != nil {
			t.Fatal(err)
		}
	}
	wr := r.AutoGenerateWeeklyReportDraft("proj-w")
	if wr.TasksCompleted != 2 {
		t.Errorf("TasksCompleted = %d, want 2（本周完成 + 无完成时间但本周更新的兜底；上周完成不计）", wr.TasksCompleted)
	}
	if wr.TasksInProgress != 1 {
		t.Errorf("TasksInProgress = %d, want 1", wr.TasksInProgress)
	}
}