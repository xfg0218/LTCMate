package repository

// 第二批"链路断点"修复测试：
// #2 CreateProject 必填/外键校验 + 强制 draft + 返回错误
// #3 同合同重复建项目幂等（应用层查重 + DDL 部分唯一索引兜底）
// #7 模板实例化事务 + 幂等 + 任务默认指派项目经理
// #26 工单创建校验合同/项目归属与服务期

import (
	"testing"
	"time"

	"ltcmate/internal/model"
	"ltcmate/internal/testdb"
)

func TestCreateProjectValidationAndForcedDraft(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.Customer{}, &model.Contract{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Customer{ID: "c1", Name: "客户一"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Customer{ID: "c2", Name: "客户二"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Contract{ID: "ct1", Name: "合同一", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		p    model.Project
	}{
		{"缺客户", model.Project{Name: "无客户项目"}},
		{"客户不存在", model.Project{Name: "幽灵客户项目", CustomerID: "ghost"}},
		{"合同不存在", model.Project{Name: "幽灵合同项目", CustomerID: "c1", ContractID: "ghost"}},
		{"合同客户不匹配", model.Project{Name: "错配项目", CustomerID: "c2", ContractID: "ct1"}},
		{"缺名称", model.Project{CustomerID: "c1"}},
	}
	for _, c := range cases {
		p := c.p
		if err := r.CreateProject(&p); err == nil {
			t.Errorf("%s: CreateProject 应返回错误", c.name)
		}
	}
	var count int64
	db.Model(&model.Project{}).Count(&count)
	if count != 0 {
		t.Errorf("非法创建后项目数 = %d, want 0", count)
	}

	// 合法创建：前端传入 initiated 也应强制 draft（须走立项审批）
	p := model.Project{Name: "正常项目", CustomerID: "c1", ContractID: "ct1", Status: "initiated"}
	if err := r.CreateProject(&p); err != nil {
		t.Fatalf("合法创建失败: %v", err)
	}
	if p.Status != "draft" {
		t.Errorf("status = %q, want draft（创建强制草稿）", p.Status)
	}
}

func TestCreateProjectSameContractIdempotent(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.Customer{}, &model.Contract{})
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.Customer{ID: "c1", Name: "客户一"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Contract{ID: "ct1", Name: "合同一", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	p1 := model.Project{Name: "交付项目", CustomerID: "c1", ContractID: "ct1"}
	if err := r.CreateProject(&p1); err != nil {
		t.Fatal(err)
	}
	p2 := model.Project{Name: "重复交付项目", CustomerID: "c1", ContractID: "ct1"}
	if err := r.CreateProject(&p2); err != nil {
		t.Errorf("同合同重复创建应幂等跳过而非报错: %v", err)
	}
	var count int64
	db.Model(&model.Project{}).Count(&count)
	if count != 1 {
		t.Errorf("同合同项目数 = %d, want 1", count)
	}
}

func TestInstantiateFromTemplateIdempotentAssigneeAndTransaction(t *testing.T) {
	db := testdb.Open(t,
		&model.ProjectTemplate{}, &model.TemplateMilestone{},
		&model.TemplateTask{}, &model.TemplateRiskCheck{},
		&model.ProjectMilestone{}, &model.ProjectTask{}, &model.ProjectRisk{},
		&model.Project{}, &model.User{},
	)
	r := (&Repository{}).WithTx(db)
	if err := db.Create(&model.User{ID: "pm-u", Username: "pm-u", Name: "张经理", Status: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Project{ID: "proj-t", ProjectNumber: "PRJ-T", Name: "模板项目", CustomerID: "c1", ProjectManager: "张经理"}).Error; err != nil {
		t.Fatal(err)
	}
	tpl := &model.ProjectTemplate{Name: "标准模板", ProjectType: "implementation"}
	if err := r.CreateProjectTemplate(tpl); err != nil {
		t.Fatal(err)
	}
	if err := r.CreateTemplateMilestone(&model.TemplateMilestone{TemplateID: tpl.ID, Name: "设计完成", OffsetDays: 10}); err != nil {
		t.Fatal(err)
	}
	if err := r.CreateTemplateTask(&model.TemplateTask{TemplateID: tpl.ID, Title: "编写设计文档", OffsetDays: 3, DurationDays: 5}); err != nil {
		t.Fatal(err)
	}

	result, err := r.InstantiateFromTemplate("proj-t", tpl.ID, "2026-10-01")
	if err != nil {
		t.Fatalf("首次实例化失败: %v", err)
	}
	if result.Milestones != 1 || result.Tasks != 1 {
		t.Errorf("首次实例化计数 = %+v, want 1 里程碑 1 任务", result)
	}
	tasks := r.GetProjectTasks("proj-t")
	if len(tasks) != 1 || tasks[0].AssigneeID != "pm-u" {
		t.Errorf("任务默认指派 = %+v, want AssigneeID=pm-u（按 PM 姓名唯一匹配用户）", tasks)
	}
	p, _ := r.GetProject("proj-t")
	if p.TemplateID != tpl.ID {
		t.Errorf("project.templateId = %q, want %q（实例化标记）", p.TemplateID, tpl.ID)
	}

	// 幂等：二次实例化不新增
	result2, err := r.InstantiateFromTemplate("proj-t", tpl.ID, "2026-10-01")
	if err != nil {
		t.Fatalf("二次实例化应幂等跳过: %v", err)
	}
	if result2.Milestones != 0 || result2.Tasks != 0 || result2.Risks != 0 {
		t.Errorf("二次实例化计数 = %+v, want 全 0", result2)
	}
	var msCount int64
	db.Model(&model.ProjectMilestone{}).Where("project_id = ?", "proj-t").Count(&msCount)
	if msCount != 1 {
		t.Errorf("二次实例化后里程碑数 = %d, want 1", msCount)
	}

	// 事务：用测试触发器让任务写入失败，已写入的里程碑必须回滚
	if err := db.Create(&model.Project{ID: "proj-tx", ProjectNumber: "PRJ-TX", Name: "事务项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	tpl2 := &model.ProjectTemplate{Name: "坏模板", ProjectType: "implementation"}
	if err := r.CreateProjectTemplate(tpl2); err != nil {
		t.Fatal(err)
	}
	if err := r.CreateTemplateMilestone(&model.TemplateMilestone{TemplateID: tpl2.ID, Name: "里程碑", OffsetDays: 1}); err != nil {
		t.Fatal(err)
	}
	if err := r.CreateTemplateTask(&model.TemplateTask{TemplateID: tpl2.ID, Title: "正常标题", OffsetDays: 1}); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE OR REPLACE FUNCTION reject_task_insert() RETURNS trigger AS $$ BEGIN RAISE EXCEPTION 'reject task insert'; END; $$ LANGUAGE plpgsql`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TRIGGER trg_reject_task BEFORE INSERT ON project_tasks FOR EACH ROW EXECUTE FUNCTION reject_task_insert()`).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := r.InstantiateFromTemplate("proj-tx", tpl2.ID, "2026-10-01"); err == nil {
		t.Error("任务写入失败时实例化应返回错误")
	}
	db.Model(&model.ProjectMilestone{}).Where("project_id = ?", "proj-tx").Count(&msCount)
	if msCount != 0 {
		t.Errorf("失败实例化后里程碑残留 = %d, want 0（事务回滚）", msCount)
	}
	p2, _ := r.GetProject("proj-tx")
	if p2.TemplateID != "" {
		t.Errorf("失败实例化后 templateId = %q, want 空（标记不得落库）", p2.TemplateID)
	}
}

func TestCreateSupportTicketOwnershipAndServicePeriod(t *testing.T) {
	db := testdb.Open(t, &model.SupportTicket{}, &model.Customer{}, &model.Contract{}, &model.Project{}, &model.SLAConfig{})
	r := (&Repository{}).WithTx(db)
	for _, c := range []model.Customer{{ID: "c1", Name: "客户一"}, {ID: "c2", Name: "客户二"}} {
		if err := db.Create(&c).Error; err != nil {
			t.Fatal(err)
		}
	}
	future := time.Now().AddDate(0, 1, 0).Format("2006-01-02")
	past := time.Now().AddDate(0, -1, 0).Format("2006-01-02")
	if err := db.Create(&model.Contract{ID: "ct1", Name: "在保合同", CustomerID: "c1", EndDate: future}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Contract{ID: "ct2", Name: "他客合同", CustomerID: "c2", EndDate: future}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Contract{ID: "ct3", Name: "过期合同", CustomerID: "c1", EndDate: past}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Project{ID: "pj1", ProjectNumber: "PRJ-1", Name: "项目一", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Project{ID: "pj2", ProjectNumber: "PRJ-2", Name: "他客项目", CustomerID: "c2"}).Error; err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		tk   model.SupportTicket
	}{
		{"合同归属不符", model.SupportTicket{CustomerID: "c1", Title: "x", ContractID: "ct2"}},
		{"项目归属不符", model.SupportTicket{CustomerID: "c1", Title: "x", ProjectID: "pj2"}},
		{"合同不存在", model.SupportTicket{CustomerID: "c1", Title: "x", ContractID: "ghost"}},
		{"项目不存在", model.SupportTicket{CustomerID: "c1", Title: "x", ProjectID: "ghost"}},
		{"服务期已过", model.SupportTicket{CustomerID: "c1", Title: "x", ContractID: "ct3"}},
	}
	for _, c := range cases {
		tk := c.tk
		if err := r.CreateSupportTicketWithSLA(&tk); err == nil {
			t.Errorf("%s: 应拒绝创建", c.name)
		}
	}
	ok := model.SupportTicket{CustomerID: "c1", Title: "正常工单", ContractID: "ct1", ProjectID: "pj1"}
	if err := r.CreateSupportTicketWithSLA(&ok); err != nil {
		t.Errorf("合法工单创建失败: %v", err)
	}
}