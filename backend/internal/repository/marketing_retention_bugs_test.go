package repository

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"ltcmate/internal/model"
	"ltcmate/internal/testdb"
)

// 每个用例使用临时 PostgreSQL，不连接业务库，也不静默跳过。
func marketingBugRepo(t *testing.T) *Repository {
	t.Helper()
	db := testdb.Open(t, &model.Lead{}, &model.LeadBehavior{}, &model.LeadScoreHistory{}, &model.LeadScoreRule{}, &model.MAConfig{}, &model.NurtureExecution{}, &model.LeadHandoff{}, &model.Campaign{}, &model.CampaignRegistration{}, &model.Opportunity{}, &model.Customer{}, &model.CustomerContact{}, &model.CustomerFollowUpRecord{}, &model.HealthScoreConfig{}, &model.MessageDelivery{}, &model.ReferralReward{}, &model.CallRecord{}, &model.EdmOpenLog{}, &model.DirectoryEntry{}, &model.ContentDownload{}, &model.CompetitorCustomer{}, &model.LandingSubmission{})
	return &Repository{db: db}
}

func marketingMustCreate(t *testing.T, r *Repository, value interface{}) {
	t.Helper()
	if err := r.db.Create(value).Error; err != nil {
		t.Fatal(err)
	}
}

func TestMarketingRulesWithoutDatabase(t *testing.T) {
	t.Run("M1最新跟进不依赖输入顺序", func(t *testing.T) {
		for _, fus := range [][]model.FollowUp{{{Date: "2026-09-18"}, {Date: "2020-01-01"}}, {{Date: "2020-01-01"}, {Date: "2026-09-18"}}} {
			if got := latestFollowUpDate(fus); got != "2026-09-18" {
				t.Fatal(got)
			}
		}
		if latestFollowUpDate(nil) != "" {
			t.Fatal("空记录应返回空")
		}
	})
	t.Run("M3分配更新完整保护期", func(t *testing.T) {
		now := time.Date(2026, 9, 18, 11, 30, 0, 0, time.Local)
		u := leadAssignmentUpdates("sales", "销售", now)
		for k, want := range map[string]interface{}{"last_interaction_at": "2026-09-18 11:30", "assigned_at": "2026-09-18", "assigned_at_time": "2026-09-18 11:30", "first_response_at": "", "response_minutes": 0, "response_reminded_level": 0, "decay_level": 0, "is_cold": false, "cold_at": ""} {
			if u[k] != want {
				t.Errorf("%s=%v want %v", k, u[k], want)
			}
		}
	})
	t.Run("M5每日同类封顶与跨日计分", func(t *testing.T) {
		bs := []model.LeadBehavior{{Type: "email_open", CreatedAt: "2026-09-18 10:00", Points: 5}, {Type: "email_open", CreatedAt: "2026-09-18 11:00", Points: 5}, {Type: "email_open", CreatedAt: "2026-09-18 12:00", Points: 0}, {Type: "email_open", CreatedAt: "2026-09-19 10:00", Points: 5}, {Type: "email_click", CreatedAt: "2026-09-18 10:00", Points: 10}}
		if got := LeadBehaviorScore(bs); got != 20 {
			t.Fatalf("got %d want 20", got)
		}
		for _, tc := range [][2]int{{-1, 0}, {0, 0}, {50, 50}, {100, 100}, {150, 100}} {
			if got := boundedLeadScore(tc[0]); got != tc[1] {
				t.Fatal(tc, got)
			}
		}
	})
	t.Run("M6字段补齐与保留主记录", func(t *testing.T) {
		source := &model.Lead{CompanyName: "来源", Email: "sales@example.com", Score: 150, OwnerID: "source-owner", Tags: []string{"A", "B"}, Bant: map[string]string{"budget": "有"}, FollowUps: []model.LeadFollowUp{{ID: "old", Date: "2026-09-01"}}}
		target := &model.Lead{CompanyName: "主记录", Score: 40, OwnerID: "target-owner", Tags: []string{"A"}, FollowUps: []model.LeadFollowUp{{ID: "new", Date: "2026-09-18"}, {ID: "old", Date: "2026-09-01"}}}
		u := mergeLeadFields(source, target)
		if _, ok := u["company_name"]; ok {
			t.Fatal("不能覆盖主记录公司名")
		}
		if _, ok := u["owner_id"]; ok {
			t.Fatal("不能隐式转移主记录归属")
		}
		if u["email"] != "sales@example.com" || u["score"] != 100 || u["tags"] != `["A","B"]` {
			t.Fatal(u)
		}
		var fus []model.LeadFollowUp
		if err := json.Unmarshal([]byte(u["follow_ups"].(string)), &fus); err != nil || len(fus) != 2 || fus[0].ID != "new" {
			t.Fatal(fus, err)
		}
	})
}

func TestMarketingM1LatestFollowUp(t *testing.T) {
	r := marketingBugRepo(t)
	today := time.Now().Format("2006-01-02")
	marketingMustCreate(t, r, &model.Customer{ID: "customer", Name: "客户", LifecycleStage: "lost"})
	for i, date := range []string{"2020-01-01", today} {
		marketingMustCreate(t, r, &model.CustomerFollowUpRecord{ID: fmt.Sprint(i), CustomerID: "customer", Date: date})
	}
	cust := r.GetCustomer("customer")
	if cust.FollowUps[0].Date != today {
		t.Fatal("跟进查询不是降序")
	}
	score := r.calculateCustomerHealth(cust)
	recentOnly := *cust
	recentOnly.FollowUps = cust.FollowUps[:1]
	if want := r.calculateCustomerHealth(&recentOnly); score != want {
		t.Errorf("旧跟进不应降低近度评分：got %d want %d", score, want)
	}
	if stage, won := r.RecalcLifecycleWinback(cust); stage != "growth" || !won {
		t.Errorf("最近跟进应赢回：%s %v", stage, won)
	}
	portrait, err := r.GetCustomerPortrait(cust.ID)
	if err != nil || portrait.LastFollowUp != today || portrait.HealthBreakdown["followUp"] != 30 {
		t.Fatalf("画像最近跟进口径错误：%+v %v", portrait, err)
	}
}

func TestMarketingF5CampaignROI(t *testing.T) {
	r := marketingBugRepo(t)
	marketingMustCreate(t, r, &model.Campaign{ID: "campaign", Name: "活动", Cost: 100})
	marketingMustCreate(t, r, &model.Lead{ID: "lead", Status: "converted", ConvertedCustID: "customer"})
	for _, id := range []string{"reg1", "reg2"} {
		marketingMustCreate(t, r, &model.CampaignRegistration{ID: id, CampaignID: "campaign", ImportedLeadID: "lead"})
	}
	for i, stage := range []string{"closed_won", "closed_lost", "proposal"} {
		marketingMustCreate(t, r, &model.Opportunity{ID: fmt.Sprint(i), OppNumber: fmt.Sprintf("OPP-%d", i), CustomerID: "customer", Stage: stage, Amount: 250})
	}
	stats := r.CampaignROI("campaign")
	if stats["wonAmount"] != float64(250) || stats["roiPct"] != "150.0" {
		t.Fatalf("赢单汇总错误：%v", stats)
	}
	if err := r.db.Migrator().DropTable(&model.Opportunity{}); err != nil {
		t.Fatal(err)
	}
	stats = r.CampaignROI("campaign")
	if stats["error"] == nil || stats["roiPct"] != nil || stats["wonAmount"] != nil {
		t.Fatalf("查询失败不能伪造负ROI：%v", stats)
	}
}

func TestMarketingM3AssignmentProtection(t *testing.T) {
	r := marketingBugRepo(t)
	for _, claim := range []bool{false, true} {
		id := fmt.Sprint(claim)
		marketingMustCreate(t, r, &model.Lead{ID: id, Status: "following", OwnerID: "old", LastInteractionAt: "2020-01-01", AssignedAt: "2020-01-01", FirstResponseAt: "2020-01-01", DecayLevel: 3, IsCold: true})
		if !r.ReclaimLead(id) {
			t.Fatal("回收失败")
		}
		ok := r.AssignLead(id, "new", "销售")
		if claim {
			r.ReclaimLead(id)
			ok = r.ClaimLead(id, "new", "销售")
		}
		if !ok {
			t.Fatal("分配失败")
		}
		l := r.GetLead(id)
		if l.LastInteractionAt == "2020-01-01" || l.FirstResponseAt != "" || l.DecayLevel != 0 || l.IsCold {
			t.Errorf("分配未重置保护期：%+v", l)
		}
	}
	if got := r.ReclaimCandidates(7); len(got) != 0 {
		t.Fatalf("重新分配后不能立即回收：%v", got)
	}
}

func TestMarketingM7EmptyDuplicateKeys(t *testing.T) {
	r := marketingBugRepo(t)
	marketingMustCreate(t, r, &model.Lead{ID: "blank"})
	marketingMustCreate(t, r, &model.Lead{ID: "phone", Phone: "123"})
	for _, pair := range [][2]string{{"", ""}, {"456", ""}, {"", "其他公司"}, {" ", " "}} {
		if _, found := r.CheckLeadDuplicate(pair[0], pair[1]); found {
			t.Errorf("空字段不应命中：%v", pair)
		}
	}
	if ls, found := r.CheckLeadDuplicate("123", ""); !found || ls[0].ID != "phone" {
		t.Fatal("精确电话查重失效")
	}
}

func TestMarketingM6MergeReferencesAndRollback(t *testing.T) {
	r := marketingBugRepo(t)
	marketingMustCreate(t, r, &model.Lead{ID: "source", CompanyName: "来源公司", Email: "sales@example.com", Score: 75, FollowUpsJSON: `[{"id":"fu1","date":"2026-09-01"}]`})
	marketingMustCreate(t, r, &model.Lead{ID: "target", CompanyName: "保留公司", Score: 50, FollowUpsJSON: `[{"id":"fu2","date":"2026-09-02"}]`})
	refs := []struct{ table, column string }{
		{"lead_behaviors", "lead_id"}, {"lead_score_history", "lead_id"}, {"nurture_executions", "lead_id"}, {"lead_handoffs", "lead_id"}, {"campaign_registrations", "imported_lead_id"}, {"opportunities", "source_lead_id"}, {"message_deliveries", "lead_id"}, {"referral_rewards", "lead_id"}, {"call_records", "lead_id"}, {"edm_open_logs", "lead_id"}, {"directory_entries", "converted_lead_id"}, {"content_downloads", "converted_lead_id"}, {"competitor_customers", "converted_lead_id"}, {"landing_submissions", "converted_lead_id"},
	}
	// 各模型的必填列给空字符串，保持真实列约束。
	for _, ref := range refs {
		values := map[string]interface{}{"id": "ref", ref.column: "source"}
		switch ref.table {
		case "lead_behaviors":
			values["type"] = "email_open"
		case "nurture_executions":
			values["flow_id"] = "flow"
		case "lead_handoffs":
			values["from_user_id"] = "sales"
			values["to_user_id"] = "sales2"
		case "campaign_registrations":
			values["campaign_id"] = "campaign"
			values["contact_name"] = "联系人"
			values["phone"] = "123"
		case "opportunities":
			values["name"] = "商机"
			values["opp_number"] = "OPP-MERGE"
			values["customer_id"] = "customer"
		case "message_deliveries":
			values["channel"] = "email"
			values["to_addr"] = "a@example.com"
		case "directory_entries", "competitor_customers":
			values["company_name"] = "公司"
		}
		if err := r.db.Table(ref.table).Create(values).Error; err != nil {
			t.Fatal(ref.table, err)
		}
	}
	if r.MergeLead("source", "source") {
		t.Fatal("不能自合并")
	}
	// 最后一个引用迁移失败，前面所有更新与主记录都必须回滚。
	if err := r.db.Exec("ALTER TABLE landing_submissions ADD CONSTRAINT block_merge CHECK (converted_lead_id <> 'target')").Error; err != nil {
		t.Fatal(err)
	}
	if r.MergeLead("source", "target") {
		t.Fatal("引用迁移失败应回滚")
	}
	if r.GetLead("source").Status == "closed" || r.GetLead("target").Email != "" {
		t.Fatal("合并失败后主记录未回滚")
	}
	r.db.Exec("ALTER TABLE landing_submissions DROP CONSTRAINT block_merge")
	if !r.MergeLead("source", "target") {
		t.Fatal("合并失败")
	}
	for _, ref := range refs {
		var n int64
		r.db.Table(ref.table).Where("id = ? AND "+ref.column+" = ?", "ref", "target").Count(&n)
		if n != 1 {
			t.Errorf("引用未迁移：%s", ref.table)
		}
	}
	target := r.GetLead("target")
	if target.Email != "sales@example.com" || target.CompanyName != "保留公司" || len(target.FollowUps) != 2 || target.Score < 75 || target.Score > 100 {
		t.Errorf("目标字段/评分未合并：%+v", target)
	}
	if r.MergeLead("target", "source") || r.MergeLead("source", "target") {
		t.Fatal("已合并记录不得反向/重复合并造成循环")
	}
}

func TestMarketingM5BehaviorDailyLimitConcurrent(t *testing.T) {
	r := marketingBugRepo(t)
	marketingMustCreate(t, r, &model.Lead{ID: "lead", Score: 98})
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b := &model.LeadBehavior{LeadID: "lead", Type: "email_open", Points: 5}
			if err := r.CreateLeadBehavior(b); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	var sum int
	r.db.Model(&model.LeadBehavior{}).Select("COALESCE(SUM(points),0)").Scan(&sum)
	if sum != 5 {
		t.Errorf("同日同类行为只能计一次分：%d", sum)
	}
	r.UpdateLeadScore("lead", 98, 103, "test")
	if r.GetLead("lead").Score != 100 {
		t.Fatal("评分必须封顶100")
	}
}
