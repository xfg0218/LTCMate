package repository

import (
	"testing"
	"time"

	"ltcmate/internal/model"
	"ltcmate/internal/testdb"
)

// TestInstantiateFromTemplate 验证模板实例化的核心不变量（#115）：
//  1. 里程碑计划日 = 启动日 + OffsetDays
//  2. 任务开始/到期日按 OffsetDays 与 DurationDays 计算
//  3. 任务的 MilestoneRef 正确解析为新建里程碑的真实 ID
//  4. 风险 DefaultLevel 映射为一致的 riskLevel
//  5. 返回的生成计数准确
func TestInstantiateFromTemplate(t *testing.T) {
	db := testdb.Open(t,
		&model.ProjectTemplate{}, &model.TemplateMilestone{},
		&model.TemplateTask{}, &model.TemplateRiskCheck{},
		&model.ProjectMilestone{}, &model.ProjectTask{}, &model.ProjectRisk{},
		&model.Project{},
	)
	r := &Repository{db: db}
	if err := db.Create(&model.Project{ID: "proj-test-1", Name: "模板测试项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}

	// 构造模板
	tpl := &model.ProjectTemplate{Name: "标准实施模板", ProjectType: "implementation"}
	if err := r.CreateProjectTemplate(tpl); err != nil {
		t.Fatalf("CreateProjectTemplate: %v", err)
	}
	msDesign := &model.TemplateMilestone{
		TemplateID: tpl.ID, Name: "设计完成", OffsetDays: 10, IsCritical: true, SortOrder: 1,
		Deliverables: []string{"设计文档"},
	}
	if err := r.CreateTemplateMilestone(msDesign); err != nil {
		t.Fatalf("CreateTemplateMilestone: %v", err)
	}
	if err := r.CreateTemplateTask(&model.TemplateTask{
		TemplateID: tpl.ID, MilestoneRef: msDesign.ID, Title: "编写设计文档",
		OffsetDays: 3, DurationDays: 5, Priority: "high", SortOrder: 1,
	}); err != nil {
		t.Fatalf("CreateTemplateTask: %v", err)
	}
	if err := r.CreateTemplateRiskCheck(&model.TemplateRiskCheck{
		TemplateID: tpl.ID, Title: "需求蔓延", DefaultLevel: "high", SortOrder: 1,
	}); err != nil {
		t.Fatalf("CreateTemplateRiskCheck: %v", err)
	}

	// 以固定启动日实例化
	startDate := "2026-10-01"
	projectID := "proj-test-1"
	res, err := r.InstantiateFromTemplate(projectID, tpl.ID, startDate)
	if err != nil {
		t.Fatalf("InstantiateFromTemplate: %v", err)
	}
	if res.Milestones != 1 || res.Tasks != 1 || res.Risks != 1 {
		t.Fatalf("InstantiateFromTemplate counts = %+v, want {1 1 1}", res)
	}

	base, _ := time.Parse("2006-01-02", startDate)

	// 1) 里程碑计划日 = 启动日 + 10 天
	milestones := r.GetProjectMilestones(projectID)
	if len(milestones) != 1 {
		t.Fatalf("milestones = %d, want 1", len(milestones))
	}
	wantMSDate := base.AddDate(0, 0, 10).Format("2006-01-02")
	if milestones[0].PlannedDate != wantMSDate {
		t.Errorf("milestone PlannedDate = %s, want %s", milestones[0].PlannedDate, wantMSDate)
	}
	if !milestones[0].IsCritical {
		t.Errorf("milestone IsCritical = false, want true")
	}
	if len(milestones[0].Deliverables) != 1 || milestones[0].Deliverables[0] != "设计文档" {
		t.Errorf("milestone Deliverables = %v, want [设计文档]", milestones[0].Deliverables)
	}

	// 2)+3) 任务日期与里程碑关联
	tasks := r.GetProjectTasks(projectID)
	if len(tasks) != 1 {
		t.Fatalf("tasks = %d, want 1", len(tasks))
	}
	wantStart := base.AddDate(0, 0, 3).Format("2006-01-02")
	wantDue := base.AddDate(0, 0, 3+5-1).Format("2006-01-02")
	if tasks[0].StartDate != wantStart {
		t.Errorf("task StartDate = %s, want %s", tasks[0].StartDate, wantStart)
	}
	if tasks[0].DueDate != wantDue {
		t.Errorf("task DueDate = %s, want %s", tasks[0].DueDate, wantDue)
	}
	if tasks[0].MilestoneID != milestones[0].ID {
		t.Errorf("task MilestoneID = %s, want %s (MilestoneRef 应解析为新建里程碑 ID)",
			tasks[0].MilestoneID, milestones[0].ID)
	}
	if tasks[0].Priority != "high" {
		t.Errorf("task Priority = %s, want high", tasks[0].Priority)
	}

	// 4) 风险等级映射：high → probability=high, impact=medium → calcRiskLevel=high
	risks := r.GetProjectRisks(projectID)
	if len(risks) != 1 {
		t.Fatalf("risks = %d, want 1", len(risks))
	}
	if risks[0].RiskLevel != "high" {
		t.Errorf("risk RiskLevel = %s, want high", risks[0].RiskLevel)
	}
	if risks[0].Status != "identified" {
		t.Errorf("risk Status = %s, want identified", risks[0].Status)
	}
}

// TestInstantiateFromTemplate_DefaultBaseDate 验证 startDate 为空/非法时以当前时间为基准，不 panic。
func TestInstantiateFromTemplate_DefaultBaseDate(t *testing.T) {
	db := testdb.Open(t,
		&model.ProjectTemplate{}, &model.TemplateMilestone{},
		&model.ProjectMilestone{}, &model.Project{},
	)
	r := &Repository{db: db}
	if err := db.Create(&model.Project{ID: "proj-x", Name: "缺省启动日项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	tpl := &model.ProjectTemplate{Name: "空启动日模板"}
	if err := r.CreateProjectTemplate(tpl); err != nil {
		t.Fatalf("CreateProjectTemplate: %v", err)
	}
	if err := r.CreateTemplateMilestone(&model.TemplateMilestone{
		TemplateID: tpl.ID, Name: "启动", OffsetDays: 0,
	}); err != nil {
		t.Fatalf("CreateTemplateMilestone: %v", err)
	}

	res, err := r.InstantiateFromTemplate("proj-x", tpl.ID, "not-a-date")
	if err != nil {
		t.Fatalf("InstantiateFromTemplate(not-a-date): %v", err)
	}
	if res.Milestones != 1 {
		t.Fatalf("Milestones = %d, want 1", res.Milestones)
	}
	ms := r.GetProjectMilestones("proj-x")
	if len(ms) != 1 {
		t.Fatalf("milestones = %d, want 1", len(ms))
	}
	// 非法启动日回退到当前时间，OffsetDays=0 → 计划日应为今天
	if want := time.Now().Format("2006-01-02"); ms[0].PlannedDate != want {
		t.Errorf("PlannedDate = %s, want today %s", ms[0].PlannedDate, want)
	}
}
