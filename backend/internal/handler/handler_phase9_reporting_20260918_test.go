package handler

import (
	"encoding/json"
	"math"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"ltcmate/internal/model"
	"ltcmate/internal/repository"
)

// 只替换数据库读取，真实执行 Repository 和 Handler 的统计逻辑，不连接外部数据库。
func phase9ReportingFixture(t *testing.T, fixtures ...interface{}) *Handler {
	t.Helper()
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=127.0.0.1 port=1 dbname=phase9_reporting_test sslmode=disable"}), &gorm.Config{DisableAutomaticPing: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	data := map[reflect.Type]reflect.Value{}
	for _, fixture := range fixtures {
		data[reflect.TypeOf(fixture)] = reflect.ValueOf(fixture)
	}
	if err := db.Callback().Query().Replace("gorm:query", func(tx *gorm.DB) {
		dest := reflect.ValueOf(tx.Statement.Dest).Elem()
		if value, ok := data[dest.Type()]; ok {
			dest.Set(value)
			tx.RowsAffected = 1
		} else if dest.Kind() != reflect.Slice {
			tx.AddError(gorm.ErrRecordNotFound)
		}
	}); err != nil {
		t.Fatal(err)
	}
	return &Handler{repo: (&repository.Repository{}).WithTx(db)}
}

func phase9ReportingResponse(t *testing.T, call func(*gin.Context)) json.RawMessage {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/", nil)
	call(c)
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Data == nil {
		return w.Body.Bytes()
	} // Dashboard 无信封。
	return envelope.Data
}

func TestPhase9ReportingEndpoints(t *testing.T) {
	t.Run("forecast counts invoice-backed money once", func(t *testing.T) {
		future := time.Now().AddDate(0, 0, 30).Format("2006-01-02")
		h := phase9ReportingFixture(t,
			[]model.ContractPaymentPlan{{ID: "p", ContractID: "c", InvoiceID: "i", Amount: 500000, Status: "overdue", PlannedDate: future}},
			[]model.Invoice{{ID: "i", ContractID: "c", PaymentPlanID: "p", Amount: 500000}},
			[]model.AccountsReceivable{{ID: "a", ContractID: "c", InvoiceID: "i", Balance: 500000, OriginalAmount: 500000, DueDate: future}},
		)
		var got struct {
			TotalForecast float64 `json:"totalForecast"`
		}
		if err := json.Unmarshal(phase9ReportingResponse(t, h.GetPaymentForecast), &got); err != nil {
			t.Fatal(err)
		}
		if got.TotalForecast != 500000 {
			t.Fatalf("forecast = %v, want 500000", got.TotalForecast)
		}
	})
	t.Run("due today is not overdue", func(t *testing.T) {
		now := time.Now()
		h := phase9ReportingFixture(t, []model.ContractPaymentPlan{
			{ID: "today", Amount: 100, PlannedDate: now.Format("2006-01-02")},
			{ID: "yesterday", Amount: 30, PlannedDate: now.AddDate(0, 0, -1).Format("2006-01-02")},
			{ID: "expected", Amount: 50, PlannedDate: "2020-01-01", ExpectedDate: now.Format("2006-01-02")},
		})
		var got struct {
			TotalOverdue float64 `json:"totalOverdue"`
		}
		if err := json.Unmarshal(phase9ReportingResponse(t, h.GetCollectionStats), &got); err != nil {
			t.Fatal(err)
		}
		if got.TotalOverdue != 30 {
			t.Fatalf("overdue = %v, want 30", got.TotalOverdue)
		}
	})
	t.Run("trend maps aging bands without shifting", func(t *testing.T) {
		period := time.Now().Format("2006-01")
		h := phase9ReportingFixture(t, []model.BadDebtProvision{
			{Period: period, AgingBucket: "d31_60", TotalArAmount: 100, ProvisionAmount: 5},
			{Period: period, AgingBucket: "d61_90", TotalArAmount: 200, ProvisionAmount: 40},
			{Period: period, AgingBucket: "d91_180", TotalArAmount: 300, ProvisionAmount: 150},
			{Period: period, AgingBucket: "d180_plus", TotalArAmount: 400, ProvisionAmount: 400},
		})
		var got []struct {
			Period  string             `json:"period"`
			Buckets map[string]float64 `json:"buckets"`
		}
		if err := json.Unmarshal(phase9ReportingResponse(t, h.GetArAgingTrend), &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != 12 {
			t.Fatalf("months = %d", len(got))
		}
		last := got[len(got)-1].Buckets
		for key, want := range map[string]float64{"within30": 0, "within60": 100, "within90": 200, "over90": 300, "over180": 400, "amount": 595} {
			if last[key] != want {
				t.Errorf("%s = %v, want %v", key, last[key], want)
			}
		}
	})
	t.Run("dashboard excludes terminal opportunities", func(t *testing.T) {
		h := phase9ReportingFixture(t, []model.Opportunity{{Stage: "closed_won"}, {Stage: "closed_lost"}, {Stage: "negotiation"}})
		var got struct {
			Active int `json:"activeOpportunities"`
		}
		if err := json.Unmarshal(phase9ReportingResponse(t, h.GetDashboard), &got); err != nil {
			t.Fatal(err)
		}
		if got.Active != 1 {
			t.Fatalf("active = %d", got.Active)
		}
	})
	t.Run("product totals and monthly totals both exclude drafts", func(t *testing.T) {
		created := time.Now().Format(time.RFC3339)
		h := phase9ReportingFixture(t,
			[]model.Order{{ID: "draft", Status: "draft", CreatedAt: created}, {ID: "confirmed", Status: "confirmed", CreatedAt: created}, {ID: "cancelled", Status: "canceled", CreatedAt: created}},
			[]model.OrderItem{{ProductName: "product", Subtotal: 100, Quantity: 1}},
		)
		var got struct {
			Total   float64            `json:"totalRevenue"`
			Monthly map[string]float64 `json:"monthly"`
		}
		if err := json.Unmarshal(phase9ReportingResponse(t, h.GetProductAnalysis), &got); err != nil {
			t.Fatal(err)
		}
		if got.Total != 100 || got.Monthly[created[:7]] != 100 {
			t.Fatalf("got %+v", got)
		}
	})
}

func TestPhase9ReportingForecastEndpointBoundaries(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	for _, tc := range []struct {
		name                         string
		planStatus, arStatus         string
		invoiceAmount, balance, want float64
	}{
		{"paid AR with reverted plan", "pending", "paid", 100, 0, 0},
		{"partial collection", "overdue", "partially_paid", 100, 40, 40},
		{"partial invoice", "invoiced", "open", 30, 33.9, 103.9},
		{"bad debt", "pending", "bad_debt", 100, 100, 0},
		{"due today", "pending", "open", 100, 100, 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := phase9ReportingFixture(t,
				[]model.ContractPaymentPlan{{ID: "p", ContractID: "c", Status: tc.planStatus, Amount: 100, PlannedDate: today}},
				[]model.Invoice{{ID: "i", ContractID: "c", PaymentPlanID: "p", Amount: tc.invoiceAmount}},
				[]model.AccountsReceivable{{ID: "a", ContractID: "c", InvoiceID: "i", Status: tc.arStatus, Balance: tc.balance, DueDate: today}},
				[]model.PaymentRecord{{Status: "confirmed", PaymentDate: "bad", CreatedAt: "2026-01-01T00:00:00Z"}},
			)
			var got struct {
				Total   float64            `json:"totalForecast"`
				Monthly map[string]float64 `json:"monthly"`
				Details []struct {
					Basis string `json:"basis"`
				} `json:"details"`
			}
			if err := json.Unmarshal(phase9ReportingResponse(t, h.GetPaymentForecast), &got); err != nil {
				t.Fatal(err)
			}
			if math.Abs(got.Total-tc.want) > 1e-9 || math.Abs(got.Monthly[today[:7]]-tc.want) > 1e-9 {
				t.Fatalf("got %+v, want %v", got, tc.want)
			}
			for _, detail := range got.Details {
				if detail.Basis == "逾期预测" {
					t.Error("due today incorrectly moved to overdue forecast")
				}
			}
		})
	}
}

func TestPhase9ReportingAmbiguousInvoiceAllocation(t *testing.T) {
	plans := []model.ContractPaymentPlan{
		{ID: "p1", ContractID: "c", InvoiceID: "i", Amount: 100},
		{ID: "p2", ContractID: "c", InvoiceID: "i", Amount: 100},
	}
	ars := []model.AccountsReceivable{{ID: "a", ContractID: "c", InvoiceID: "i", Balance: 100}}
	invoices := []model.Invoice{{ID: "i", ContractID: "c", Amount: 100}}
	got, warnings := phase9ForecastPlanRemainders(plans, ars, invoices)
	if got["p1"] != 100 || got["p2"] != 100 || len(warnings) == 0 {
		t.Fatalf("shared invoice cannot fully cover both plans: %v, %v", got, warnings)
	}
}

func TestPhase9ReportingCalendarDays(t *testing.T) {
	shanghai := time.FixedZone("Asia/Shanghai", 8*60*60)
	now := time.Date(2026, 9, 18, 23, 59, 59, 0, shanghai)
	for _, tc := range []struct {
		date  string
		days  int
		valid bool
	}{
		{"2026-09-18", 0, true},
		{"2026-09-17", 1, true},
		{"2026-09-19", -1, true},
		{" 2026-09-18T00:00:00Z ", 0, true},
		{"", 0, false}, {" ", 0, false}, {"2026-9", 0, false},
		{"2026-02-30", 0, false},
	} {
		t.Run(tc.date, func(t *testing.T) {
			got, valid := phase9ReportingDaysPastDue(tc.date, now)
			if got != tc.days || valid != tc.valid {
				t.Fatalf("days(%q) = %d, %v; want %d, %v", tc.date, got, valid, tc.days, tc.valid)
			}
		})
	}
	// 日历天不能按 23/25 小时的夏令时跨度截断。
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		now  time.Time
		date string
	}{
		{time.Date(2026, 3, 9, 0, 1, 0, 0, newYork), "2026-03-08"},
		{time.Date(2026, 11, 2, 0, 1, 0, 0, newYork), "2026-11-01"},
		{time.Date(2026, 10, 1, 0, 1, 0, 0, shanghai), "2026-09-30"},
	} {
		if got, valid := phase9ReportingDaysPastDue(tc.date, tc.now); !valid || got != 1 {
			t.Errorf("calendar boundary %s: got %d, %v", tc.date, got, valid)
		}
	}
}

func TestPhase9ReportingForecastReferences(t *testing.T) {
	plan := model.ContractPaymentPlan{ID: "plan", ContractID: "contract", Amount: 500000, Status: "invoiced", InvoiceID: "invoice"}
	invoice := model.Invoice{ID: "invoice", ContractID: "contract", PaymentPlanID: "plan", Amount: 500000, TotalWithTax: 565000, Status: "issued"}
	ar := model.AccountsReceivable{ID: "ar", ContractID: "contract", InvoiceID: "invoice", OriginalAmount: 565000, Balance: 565000, Status: "open"}
	for _, tc := range []struct {
		name   string
		change func(*model.ContractPaymentPlan, *model.Invoice, *model.AccountsReceivable)
		want   float64
	}{
		{"both references", func(*model.ContractPaymentPlan, *model.Invoice, *model.AccountsReceivable) {}, 0},
		{"reverse reference only", func(p *model.ContractPaymentPlan, _ *model.Invoice, _ *model.AccountsReceivable) { p.InvoiceID = "" }, 0},
		{"forward reference only", func(_ *model.ContractPaymentPlan, i *model.Invoice, _ *model.AccountsReceivable) {
			i.PaymentPlanID = ""
		}, 0},
		{"overdue status with invoice", func(p *model.ContractPaymentPlan, _ *model.Invoice, _ *model.AccountsReceivable) {
			p.Status = "overdue"
		}, 0},
		{"paid plan rolled back to pending", func(p *model.ContractPaymentPlan, _ *model.Invoice, a *model.AccountsReceivable) {
			p.Status = "pending"
			a.Status = "paid"
			a.Balance = 0
		}, 0},
		{"partial collection uses original coverage", func(_ *model.ContractPaymentPlan, _ *model.Invoice, a *model.AccountsReceivable) {
			a.Status = "partially_paid"
			a.Balance = 100000
		}, 0},
		{"bad debt cannot reenter via plan", func(_ *model.ContractPaymentPlan, _ *model.Invoice, a *model.AccountsReceivable) {
			a.Status = "bad_debt"
		}, 0},
		{"partial invoice preserves uninvoiced portion", func(_ *model.ContractPaymentPlan, i *model.Invoice, a *model.AccountsReceivable) {
			i.Amount = 200000
			i.TotalWithTax = 226000
			a.OriginalAmount = 226000
			a.Balance = 100000
		}, 300000},
		{"paid plan has no residual", func(p *model.ContractPaymentPlan, i *model.Invoice, _ *model.AccountsReceivable) {
			p.Status = "paid"
			i.Amount = 200000
		}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, i, a := plan, invoice, ar
			tc.change(&p, &i, &a)
			got, warnings := phase9ForecastPlanRemainders([]model.ContractPaymentPlan{p}, []model.AccountsReceivable{a}, []model.Invoice{i})
			if got[p.ID] != tc.want || len(warnings) != 0 {
				t.Fatalf("remainder = %v, warnings = %v; want %v", got, warnings, tc.want)
			}
		})
	}

	t.Run("draft or issued invoice without AR still forecasts plan", func(t *testing.T) {
		for _, status := range []string{"draft", "approved", "issued", "red_flushed", "voided"} {
			i := invoice
			i.Status = status
			got, _ := phase9ForecastPlanRemainders([]model.ContractPaymentPlan{plan}, nil, []model.Invoice{i})
			if got[plan.ID] != plan.Amount {
				t.Errorf("%s without AR lost plan: %v", status, got)
			}
		}
	})
	t.Run("two invoices subtract once each despite bidirectional references", func(t *testing.T) {
		i1, i2 := invoice, invoice
		i1.Amount = 100000
		i2.ID = "invoice2"
		i2.Amount = 200000
		a2 := ar
		a2.ID = "ar2"
		a2.InvoiceID = i2.ID
		got, warnings := phase9ForecastPlanRemainders([]model.ContractPaymentPlan{plan}, []model.AccountsReceivable{ar, a2}, []model.Invoice{i1, i2})
		if got[plan.ID] != 200000 || len(warnings) != 0 {
			t.Fatalf("got %v, %v", got, warnings)
		}
	})
	t.Run("missing invoice cannot infer tax exclusive remainder", func(t *testing.T) {
		got, warnings := phase9ForecastPlanRemainders([]model.ContractPaymentPlan{plan}, []model.AccountsReceivable{ar}, nil)
		if got[plan.ID] != 0 || len(warnings) == 0 {
			t.Fatalf("must retain AR only and warn: %v, %v", got, warnings)
		}
	})
	t.Run("unlinked contract AR is not guessed to cover every installment", func(t *testing.T) {
		p, a := plan, ar
		p.InvoiceID = ""
		a.InvoiceID = ""
		got, warnings := phase9ForecastPlanRemainders([]model.ContractPaymentPlan{p}, []model.AccountsReceivable{a}, nil)
		if got[p.ID] != p.Amount || !strings.Contains(strings.Join(warnings, " "), "无法") {
			t.Fatalf("got %v, %v", got, warnings)
		}
	})
	t.Run("different contract reference does not erase plan", func(t *testing.T) {
		a := ar
		a.ContractID = "other-contract"
		got, warnings := phase9ForecastPlanRemainders([]model.ContractPaymentPlan{plan}, []model.AccountsReceivable{a}, []model.Invoice{invoice})
		if got[plan.ID] != plan.Amount || len(warnings) == 0 {
			t.Fatalf("got %v, %v", got, warnings)
		}
	})
}

func TestPhase9ReportingActiveOpportunities(t *testing.T) {
	for _, stage := range []string{"closed_won", "closed_lost", "closed", "won", "lost"} {
		if phase9ReportingActiveOpportunity(stage) {
			t.Errorf("terminal stage %s is active", stage)
		}
	}
	for _, stage := range []string{"discovery", "qualification", "proposal", "negotiation"} {
		if !phase9ReportingActiveOpportunity(stage) {
			t.Errorf("open stage %s is inactive", stage)
		}
	}
}

func TestPhase9ReportingOrderStates(t *testing.T) {
	for _, status := range []string{"draft", "pending_approval", "rejected", "canceled", "cancelled", "", "unknown", "closed"} {
		if phase9ReportingSalesOrder(status) {
			t.Errorf("non-sales state %s counted", status)
		}
	}
	for _, status := range []string{"confirmed", "approved", "shipping", "delivered", "completed"} {
		if !phase9ReportingSalesOrder(status) {
			t.Errorf("sales state %s excluded", status)
		}
	}
}

func TestPhase9ReportingTrendBuckets(t *testing.T) {
	for bucket, want := range map[string]string{
		"current": "current", "d31_60": "within60", "d61_90": "within90", "d91_180": "over90", "d180_plus": "over180", "unknown": "",
	} {
		if got := phase9ReportingTrendBucket(bucket); got != want {
			t.Errorf("%s = %s, want %s", bucket, got, want)
		}
	}
}

func TestPhase9ReportingPredictionIsNotProvision(t *testing.T) {
	for _, tc := range []struct {
		days                  int
		provision, prediction float64
	}{
		{-1, 0, 0}, {0, 0, 0}, {1, 0, 0}, {30, 0, 0},
		{31, 5, .05}, {60, 5, .05}, {61, 20, .2}, {90, 20, .2},
		{91, 50, .5}, {180, 50, .5}, {181, 100, 1},
	} {
		_, ratio := phase9ReportingProvisionRule(tc.days)
		if ratio != tc.provision {
			t.Errorf("provision(%d) = %v, want %v", tc.days, ratio, tc.provision)
		}
		if rate := phase9ReportingPredictionRate(tc.days); math.Abs(rate-tc.prediction) > 1e-9 {
			t.Errorf("prediction(%d) = %v, want %v", tc.days, rate, tc.prediction)
		}
	}
}
