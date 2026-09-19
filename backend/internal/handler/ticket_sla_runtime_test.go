package handler

import (
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/internal/testdb"
)

// 工单表直接执行生产 DDL，不能用 AutoMigrate 把 TIMESTAMPTZ 悄悄替成 VARCHAR。
func ticketRuntimeFixture(t *testing.T) (*Handler, *gorm.DB) {
	t.Helper()
	db := testdb.Open(t, &model.User{}, &model.UserRole{}, &model.Role{}, &model.Customer{}, &model.Notification{}, &model.NotificationPreference{})
	for _, file := range []string{"16_support.sql", "31_ticket_sla_runtime.sql", "31_ticket_sla_runtime.sql"} {
		content, err := os.ReadFile("../../../sql/schema/" + file)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Exec(string(content)).Error; err != nil {
			t.Fatalf("ticketRuntimeFixture(%s) = %v, want valid DDL", file, err)
		}
	}
	// 24_review_fixes.sql 中该表的独立历史补列，其他域无需为工单测试建表。
	if err := db.Exec("ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS response_warn_stage VARCHAR(8)").Error; err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"ticket-admin", "ticket-owner", "ticket-other"} {
		marketingCreate(t, db, &model.User{ID: id, Username: id, Name: id, Status: 1, IsAdmin: id == "ticket-admin"})
		InvalidatePermCache(id)
		t.Cleanup(func() { InvalidatePermCache(id) })
	}
	return &Handler{repo: (&repository.Repository{}).WithTx(db)}, db
}

func ticketRuntimeCreate(t *testing.T, h *Handler, base time.Time) {
	t.Helper()
	ticket := model.SupportTicket{ID: "runtime", TicketNumber: "RT-1", CustomerID: "customer", ReporterID: "ticket-owner", AssigneeID: "ticket-owner", Title: "工单", Status: "open", CreatedAt: base.Format(time.RFC3339), SlaDueAt: base.Add(10 * time.Hour).Format(time.RFC3339), SlaResponseDueAt: base.Add(5 * time.Hour).Format(time.RFC3339)}
	if err := h.repo.CreateSupportTicketWithSLA(&ticket); err != nil {
		t.Fatal(err)
	}
}

func ticketRuntimeUpdate(h *Handler, at time.Time, updates map[string]interface{}) error {
	return h.repo.WithSupportTicketLock("runtime", func(tx *repository.Repository, ticket *model.SupportTicket) error {
		return tx.UpdateSupportTicketState(ticket, updates, at)
	})
}

func ticketRuntimeRequest(t *testing.T, h *Handler, userID, body string, fn func(*gin.Context)) int {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/support-tickets/runtime", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "runtime"}}
	c.Set("user", h.repo.GetUserByID(userID))
	fn(c)
	return w.Code
}

func ticketRuntimeAssertDue(t *testing.T, value string, want time.Time) {
	t.Helper()
	got, err := repository.ParseTicketTime(value)
	if err != nil || !got.Equal(want) {
		t.Errorf("ParseTicketTime(%q) = (%v, %v), want (%v, nil)", value, got, err, want)
	}
}

func TestTicketSLAPauseResumeWithProductionDDL(t *testing.T) {
	h, _ := ticketRuntimeFixture(t)
	base := time.Now().UTC().Truncate(time.Second).Add(-51 * time.Hour)
	ticketRuntimeCreate(t, h, base)
	for _, hour := range []int{1, 20} {
		if err := ticketRuntimeUpdate(h, base.Add(time.Duration(hour)*time.Hour), map[string]interface{}{"status": "waiting"}); err != nil {
			t.Fatal(err)
		}
	}
	paused, _ := h.repo.GetSupportTicket("runtime")
	if paused.SlaPausedAt == nil || !paused.SlaPausedAt.Equal(base.Add(time.Hour)) {
		t.Fatalf("UpdateSupportTicketState(waiting twice).pausedAt = %v, want %v", paused.SlaPausedAt, base.Add(time.Hour))
	}
	if got := h.runTicketSlaSweep() + h.runResponseSlaSweep() + h.runTicketAutoAssign(); got != 0 {
		t.Errorf("ticket sweeps(waiting) = %d, want 0", got)
	}
	if err := ticketRuntimeUpdate(h, base.Add(51*time.Hour), map[string]interface{}{"status": "assigned", "tags": []string{"客户材料"}}); err != nil {
		t.Fatal(err)
	}
	got, _ := h.repo.GetSupportTicket("runtime")
	ticketRuntimeAssertDue(t, got.SlaDueAt, base.Add(60*time.Hour))
	ticketRuntimeAssertDue(t, got.SlaResponseDueAt, base.Add(55*time.Hour))
	if got.SlaPausedAt != nil || got.SlaPausedSeconds != 50*3600 || got.ResponsePausedSeconds != 50*3600 || len(got.Tags) != 1 {
		t.Errorf("resume(50h).state = %+v, want cleared pause, counters 180000 and one tag", got)
	}
	if alerts := h.runTicketSlaSweep() + h.runResponseSlaSweep(); alerts != 0 {
		t.Errorf("ticket sweeps(resumed, 10%%/20%% used) = %d, want 0", alerts)
	}
	// 首响完成后的第二次等待只延长解决时钟。
	if err := ticketRuntimeUpdate(h, base.Add(51*time.Hour), map[string]interface{}{"first_response_at": base.Add(51 * time.Hour).Format(time.RFC3339)}); err != nil {
		t.Fatal(err)
	}
	if err := ticketRuntimeUpdate(h, base.Add(52*time.Hour), map[string]interface{}{"status": "waiting"}); err != nil {
		t.Fatal(err)
	}
	if err := ticketRuntimeUpdate(h, base.Add(54*time.Hour), map[string]interface{}{"status": "in_progress"}); err != nil {
		t.Fatal(err)
	}
	got, _ = h.repo.GetSupportTicket("runtime")
	ticketRuntimeAssertDue(t, got.SlaDueAt, base.Add(62*time.Hour))
	ticketRuntimeAssertDue(t, got.SlaResponseDueAt, base.Add(55*time.Hour))
	if got.SlaPausedSeconds != 52*3600 || got.ResponsePausedSeconds != 50*3600 {
		t.Errorf("second pause(after response).counters = (%d, %d), want (187200, 180000)", got.SlaPausedSeconds, got.ResponsePausedSeconds)
	}
}

func TestTicketSLAConcurrentResumeAndRollback(t *testing.T) {
	h, db := ticketRuntimeFixture(t)
	base := time.Now().UTC().Truncate(time.Second).Add(-51 * time.Hour)
	ticketRuntimeCreate(t, h, base)
	if err := ticketRuntimeUpdate(h, base.Add(time.Hour), map[string]interface{}{"status": "waiting"}); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("ALTER TABLE support_tickets ADD CONSTRAINT reject_pause CHECK (sla_paused_seconds = 0)").Error; err != nil {
		t.Fatal(err)
	}
	if err := ticketRuntimeUpdate(h, base.Add(51*time.Hour), map[string]interface{}{"status": "assigned"}); err == nil {
		t.Error("resume(write rejected).error = nil, want database error")
	}
	got, _ := h.repo.GetSupportTicket("runtime")
	if got.Status != "waiting" || got.SlaPausedAt == nil {
		t.Errorf("resume(rollback).state = (%s, %v), want waiting with pause", got.Status, got.SlaPausedAt)
	}
	ticketRuntimeAssertDue(t, got.SlaDueAt, base.Add(10*time.Hour))
	if err := db.Exec("ALTER TABLE support_tickets DROP CONSTRAINT reject_pause").Error; err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	for range 2 {
		go func() {
			<-start
			results <- ticketRuntimeUpdate(h, base.Add(51*time.Hour), map[string]interface{}{"status": "assigned"})
		}()
	}
	close(start)
	for range 2 {
		if err := <-results; err != nil {
			t.Errorf("concurrent resume.error = %v, want nil", err)
		}
	}
	got, _ = h.repo.GetSupportTicket("runtime")
	ticketRuntimeAssertDue(t, got.SlaDueAt, base.Add(60*time.Hour))
	if got.SlaPausedSeconds != 50*3600 {
		t.Errorf("concurrent resume.pausedSeconds = %d, want 180000 (once)", got.SlaPausedSeconds)
	}
}

func TestTicketSLAConcurrentSweepNotifiesOnce(t *testing.T) {
	h, db := ticketRuntimeFixture(t)
	ticketRuntimeCreate(t, h, time.Now().Add(-11*time.Hour))
	var wg sync.WaitGroup
	counts := make(chan int, 4)
	for range 4 {
		wg.Add(1)
		go func() { defer wg.Done(); counts <- h.runTicketSlaSweep() }()
	}
	wg.Wait()
	close(counts)
	total := 0
	for count := range counts {
		total += count
	}
	var notifications int64
	if err := db.Model(&model.Notification{}).Where("resource_id = ?", "runtime").Count(&notifications).Error; err != nil {
		t.Fatal(err)
	}
	if total != 1 || notifications != 1 {
		t.Errorf("concurrent SLA sweep = (%d changes, %d notifications), want (1, 1)", total, notifications)
	}
}

func TestTicketSLAHTTPStateAndProtectedFields(t *testing.T) {
	h, _ := ticketRuntimeFixture(t)
	ticketRuntimeCreate(t, h, time.Now())
	for _, body := range []string{`{"slaPausedSeconds":999999}`, `{"sla_paused_at":"2020-01-01"}`, `{"slaDueAt":"2099-01-01"}`, `{"firstResponseAt":"2026-01-01"}`, `{"customerId":"other"}`} {
		if got := ticketRuntimeRequest(t, h, "ticket-owner", body, h.UpdateSupportTicket); got != 400 {
			t.Errorf("UpdateSupportTicket(%s) = %d, want 400", body, got)
		}
	}
	for _, action := range []func(*gin.Context){h.UpdateSupportTicket, h.RespondSupportTicket, h.VerifySupportTicket} {
		if got := ticketRuntimeRequest(t, h, "ticket-other", `{"status":"waiting","result":"pass"}`, action); got != 403 && got != 400 {
			t.Errorf("ticket action(unrelated user) = %d, want denied", got)
		}
	}
	if got := ticketRuntimeRequest(t, h, "ticket-owner", `{"status":"waiting","assigneeId":"ticket-owner"}`, h.UpdateSupportTicket); got != 200 {
		t.Fatalf("UpdateSupportTicket(camelCase waiting) = %d, want 200", got)
	}
	if got := ticketRuntimeRequest(t, h, "ticket-owner", `{}`, h.VerifySupportTicket); got != 400 {
		t.Errorf("VerifySupportTicket(empty) = %d, want 400", got)
	}
	if got := ticketRuntimeRequest(t, h, "ticket-owner", `{"result":"pass"}`, h.VerifySupportTicket); got != 409 {
		t.Errorf("VerifySupportTicket(waiting) = %d, want 409", got)
	}
	if got := ticketRuntimeRequest(t, h, "ticket-owner", `{}`, h.RespondSupportTicket); got != 200 {
		t.Fatalf("RespondSupportTicket(waiting) = %d, want 200", got)
	}
	got, _ := h.repo.GetSupportTicket("runtime")
	if got.Status != "in_progress" || got.FirstResponseAt == "" || got.SlaPausedAt != nil {
		t.Errorf("RespondSupportTicket(waiting).state = %+v, want in_progress with first response and no pause", got)
	}
	if status := ticketRuntimeRequest(t, h, "ticket-owner", `{"status":"resolved"}`, h.UpdateSupportTicket); status != 200 {
		t.Fatalf("UpdateSupportTicket(resolved) = %d, want 200", status)
	}
	if status := ticketRuntimeRequest(t, h, "ticket-owner", `{"result":"pass","satisfactionScore":5}`, h.VerifySupportTicket); status != 200 {
		t.Fatalf("VerifySupportTicket(resolved) = %d, want 200", status)
	}
	if status := ticketRuntimeRequest(t, h, "ticket-owner", `{"status":"waiting"}`, h.UpdateSupportTicket); status != 409 {
		t.Errorf("UpdateSupportTicket(closed to waiting) = %d, want 409", status)
	}
}

func TestTicketSLAWaitingDoesNotEscalate(t *testing.T) {
	h, db := marketingBugHandler(t)
	now := time.Now()
	marketingCreate(t, db, &model.SupportTicket{
		ID: "waiting", TicketNumber: "WAIT-1", CustomerID: "customer", Title: "等待客户补充材料",
		Status: "waiting", CreatedAt: now.Add(-72 * time.Hour).Format(time.RFC3339),
		SlaDueAt: now.Add(-time.Hour).Format(time.RFC3339),
	})
	if got := h.runTicketSlaSweep(); got != 0 {
		t.Errorf("runTicketSlaSweep(waiting) = %d, want 0 alerts", got)
	}
	got, ok := h.repo.GetSupportTicket("waiting")
	if !ok {
		t.Fatal("GetSupportTicket(waiting) found = false, want true")
	}
	if got.Status != "waiting" || got.SlaBreached {
		t.Errorf("runTicketSlaSweep(waiting).state = (%s, %t), want (waiting, false)", got.Status, got.SlaBreached)
	}
}
