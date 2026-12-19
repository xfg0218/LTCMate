package handler

import (
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/internal/testdb"
)

func marketingBugHandler(t *testing.T) (*Handler, *gorm.DB) {
	t.Helper()
	db := testdb.Open(t, &model.SupportTicket{}, &model.User{}, &model.Notification{}, &model.NotificationPreference{}, &model.Todo{}, &model.Customer{}, &model.CustomerContact{}, &model.CustomerFollowUpRecord{}, &model.Lead{}, &model.MAConfig{}, &model.LeadScoreRule{}, &model.LeadScoreHistory{}, &model.LeadBehavior{}, &model.NurtureFlow{}, &model.NurtureExecution{}, &model.Opportunity{}, &model.Contract{}, &model.RenewalOpportunity{}, &model.ActionTask{}, &model.EdmCampaign{}, &model.Unsubscribe{}, &model.MessageChannel{}, &model.MessageDelivery{})
	return &Handler{repo: (&repository.Repository{}).WithTx(db)}, db
}

func marketingCreate(t *testing.T, db *gorm.DB, value interface{}) {
	t.Helper()
	if err := db.Create(value).Error; err != nil {
		t.Fatal(err)
	}
}

func TestMarketingSchedulerRulesWithoutDatabase(t *testing.T) {
	t.Run("M2SLA违约升级边界", func(t *testing.T) {
		for _, tc := range []struct {
			level int
			hours int
			want  int
		}{{0, 0, 1}, {1, 23, 1}, {1, 24, 2}, {1, 48, 2}, {2, 72, 2}, {0, 90, 2}} {
			if got := resolutionEscalationLevel(tc.level, time.Duration(tc.hours)*time.Hour); got != tc.want {
				t.Errorf("%+v got %d", tc, got)
			}
		}
	})
	t.Run("M4实际天数对应衰减目标", func(t *testing.T) {
		cfg := model.MAConfig{DecayDays: 30, DecayPercent: 20}
		for _, tc := range []struct{ days, level, pct int }{{0, 0, 0}, {29, 0, 0}, {30, 1, 20}, {59, 1, 20}, {60, 2, 30}, {89, 2, 30}, {90, 3, 40}, {365, 3, 40}} {
			level, pct, _ := leadDecayTarget(cfg, tc.days)
			if level != tc.level || pct != tc.pct {
				t.Errorf("%+v got %d %d", tc, level, pct)
			}
		}
		cfg.DecayL2Days, cfg.DecayL2Percent = 45, 150
		if level, pct, _ := leadDecayTarget(cfg, 45); level != 2 || pct != 100 {
			t.Fatal("自定义阈值/扣分上限错误")
		}
	})
	t.Run("M11续约日历日含当天", func(t *testing.T) {
		now := time.Date(2026, 9, 18, 23, 59, 0, 0, time.FixedZone("CST", 8*3600))
		for _, want := range []int{-1, 0, 60, 90, 91} {
			date := now.AddDate(0, 0, want).Format("2006-01-02")
			if got, err := renewalDaysLeft(date, now); err != nil || got != want {
				t.Fatalf("%s got %d want %d err %v", date, got, want, err)
			}
		}
		loc, err := time.LoadLocation("America/New_York")
		if err != nil {
			t.Fatal(err)
		}
		dst := time.Date(2026, 3, 7, 23, 0, 0, 0, loc)
		if got, err := renewalDaysLeft("2026-03-09", dst); err != nil || got != 2 {
			t.Fatal("夏令时不能影响日历天数", got, err)
		}
		if _, err := renewalDaysLeft("invalid", now); err == nil {
			t.Fatal("无效日期应拒绝")
		}
	})
}

func TestMarketingM2SLAEscalationAndIdempotency(t *testing.T) {
	h, db := marketingBugHandler(t)
	now := time.Now()
	ticket := model.SupportTicket{ID: "ticket", CustomerID: "customer", Title: "工单", Status: "in_progress", CreatedAt: now.Add(-72 * time.Hour).Format(time.RFC3339), SlaDueAt: now.Add(-time.Hour).Format(time.RFC3339)}
	marketingCreate(t, db, &ticket)
	if n := h.runTicketSlaSweep(); n != 1 {
		t.Fatalf("首次违约应升级：%d", n)
	}
	got, _ := h.repo.GetSupportTicket(ticket.ID)
	if got.EscalationLevel != 1 {
		t.Fatalf("首次应升级L2：%+v", got)
	}
	if n := h.runTicketSlaSweep(); n != 0 {
		t.Fatal("相同违约档位重复处理")
	}
	h.repo.UpdateSupportTicket(ticket.ID, map[string]interface{}{"sla_due_at": now.Add(-25 * time.Hour).Format(time.RFC3339)})
	if n := h.runTicketSlaSweep(); n != 1 {
		t.Fatal("违约24h后应继续升L3")
	}
	got, _ = h.repo.GetSupportTicket(ticket.ID)
	if got.EscalationLevel != 2 {
		t.Fatalf("没有升级至L3：%+v", got)
	}
	if n := h.runTicketSlaSweep(); n != 0 {
		t.Fatal("L3不应重复升级")
	}
	// 首响已违约，不得遮蔽解决时限的首次升级。
	h.repo.UpdateSupportTicket(ticket.ID, map[string]interface{}{"sla_warn_stage": "", "sla_breached": true, "escalation_level": 0, "sla_due_at": now.Add(-time.Hour).Format(time.RFC3339)})
	h.runTicketSlaSweep()
	got, _ = h.repo.GetSupportTicket(ticket.ID)
	if got.EscalationLevel != 1 {
		t.Fatal("首响违约遮蔽了解决SLA升级")
	}
}

func TestMarketingM4DecayTargetsAndRepeat(t *testing.T) {
	h, db := marketingBugHandler(t)
	cfg := model.MAConfig{DecayEnabled: true, DecayDays: 30, DecayPercent: 20, DecayL2Days: 60, DecayL2Percent: 30, DecayL3Days: 90, DecayL3Percent: 40}
	for _, tc := range []struct{ days, level, score int }{{29, 0, 100}, {30, 1, 80}, {60, 2, 70}, {90, 3, 60}} {
		id := fmt.Sprint(tc.days)
		marketingCreate(t, db, &model.Lead{ID: id, Score: 100, LastInteractionAt: time.Now().Add(-time.Duration(tc.days)*24*time.Hour - time.Minute).Format(maTimeLayout)})
	}
	if n := h.runDecaySweep(cfg); n != 3 {
		t.Fatalf("应衰减3条：%d", n)
	}
	for _, tc := range []struct {
		id           string
		level, score int
	}{{"29", 0, 100}, {"30", 1, 80}, {"60", 2, 70}, {"90", 3, 60}} {
		l := h.repo.GetLead(tc.id)
		if l.DecayLevel != tc.level || l.Score != tc.score {
			t.Errorf("天数%s：档位%d 分数%d", tc.id, l.DecayLevel, l.Score)
		}
	}
	if n := h.runDecaySweep(cfg); n != 0 {
		t.Fatalf("同一天重复扫描不应再次扣分：%d", n)
	}
}

func TestMarketingM5BehaviorAndRescoreCap(t *testing.T) {
	h, db := marketingBugHandler(t)
	marketingCreate(t, db, &model.Lead{ID: "lead", Score: 98})
	marketingCreate(t, db, &model.LeadScoreRule{ID: "rule", Kind: "behavior", Field: "email_open", Score: 5, IsActive: true})
	l := h.repo.GetLead("lead")
	for i := 0; i < 10; i++ {
		h.recordBehaviorInternal(l, "email_open", "打开邮件")
	}
	if l.Score != 100 || h.repo.GetLead(l.ID).Score != 100 {
		t.Fatal("行为评分未封顶")
	}
	total := 0
	for _, b := range h.repo.GetLeadBehaviors(l.ID) {
		total += b.Points
	}
	if total != 5 {
		t.Fatalf("频控未生效：%d", total)
	}
	// 存量历史重复记录重算也不能绕过频控。
	for i := 0; i < 30; i++ {
		marketingCreate(t, db, &model.LeadBehavior{ID: fmt.Sprint(i), LeadID: l.ID, Type: "email_click", Points: 10, CreatedAt: time.Now().Format(maTimeLayout)})
	}
	h.rescoreLead(l, "重算")
	if l.Score != 15 {
		t.Fatalf("重算应按每日同类型去重：%d", l.Score)
	}
}

func TestMarketingM8AssignedResponseMonitoring(t *testing.T) {
	h, db := marketingBugHandler(t)
	for _, status := range []string{"open", "assigned", "resolved"} {
		marketingCreate(t, db, &model.SupportTicket{ID: status, TicketNumber: status, Status: status, CustomerID: "c", Title: "工单", SlaResponseDueAt: time.Now().Add(-time.Hour).Format(time.RFC3339)})
	}
	if n := h.runResponseSlaSweep(); n != 2 {
		t.Fatalf("open/assigned都应监测：%d", n)
	}
	if n := h.runResponseSlaSweep(); n != 0 {
		t.Fatal("首响告警应幂等")
	}
}

func TestMarketingM9TerminalStageProtected(t *testing.T) {
	h, db := marketingBugHandler(t)
	for _, stage := range []string{"closed_won", "closed_lost"} {
		marketingCreate(t, db, &model.Opportunity{ID: stage, OppNumber: stage, Stage: stage, CustomerID: "customer"})
		if err := h.moveStageWithHistory(stage, "discovery", "sales", "销售"); err == nil {
			t.Error("终态不应回退")
		}
		if h.repo.GetOpportunity(stage).Stage != stage {
			t.Fatal("终态已被改写")
		}
		if err := h.moveStageWithHistory(stage, stage, "sales", "销售"); err != nil {
			t.Error("相同终态应幂等")
		}
	}
}

func TestMarketingM10EdmHyphenEmail(t *testing.T) {
	h, db := marketingBugHandler(t)
	marketingCreate(t, db, &model.EdmCampaign{ID: "edm", Name: "活动", Subject: "test", Content: "test", TargetScope: "leads"})
	marketingCreate(t, db, &model.Lead{ID: "lead", Email: "sales-team@example-company.com"})
	// 渠道未配置也应进入发送循环并统计失败，而非当作无目标。
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Params = gin.Params{{Key: "id", Value: "edm"}}
	h.SendEdmCampaign(c)
	if w.Code != 200 {
		t.Fatalf("合法连字符邮箱被排除：%d %s", w.Code, w.Body.String())
	}
}

func TestMarketingM11RenewalCalendarAndManualDedupe(t *testing.T) {
	h, db := marketingBugHandler(t)
	for _, days := range []int{-1, 0, 90, 91} {
		id := fmt.Sprint(days)
		marketingCreate(t, db, &model.Contract{ID: id, Name: id, CustomerID: "c", Status: "signed", EndDate: time.Now().AddDate(0, 0, days).Format("2006-01-02")})
	}
	marketingCreate(t, db, &model.RenewalOpportunity{ID: "manual", RenewalNumber: "manual", OriginalContractID: "0", CustomerID: "c", Title: "人工续约"})
	h.runRenewalAutoSweep()
	h.runRenewalAutoSweep()
	var renewals []model.RenewalOpportunity
	db.Find(&renewals)
	counts := map[string]int{}
	for _, r := range renewals {
		counts[r.OriginalContractID]++
	}
	if counts["0"] != 1 || counts["90"] != 1 || counts["91"] != 0 || counts["-1"] != 0 {
		t.Fatalf("日历日边界/重复商机错误：%v", counts)
	}
}
