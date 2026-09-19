package repository

import (
	"errors"
	"sync"
	"testing"

	"ltcmate/internal/model"
	"ltcmate/internal/testdb"
)

func TestControlledPaymentLifecycle(t *testing.T) {
	db := testdb.Open(t, &model.Contract{}, &model.PaymentRecord{}, &model.ContractPaymentPlan{}, &model.Invoice{}, &model.AccountsReceivable{}, &model.Order{})
	r := &Repository{db: db}
	c := model.Contract{ID: "c1", Name: "test", CustomerID: "customer1", OwnerID: "owner", Amount: 100, Status: "signed"}
	if err := db.Create(&c).Error; err != nil {
		t.Fatal(err)
	}
	scope := SelfScope("owner")
	for _, amount := range []float64{-1, 0, 0.001, 100.01} {
		p := model.PaymentRecord{Amount: amount, ContractID: c.ID, PaymentDate: "2026-09-18"}
		if err := r.CreatePendingPayment(&p, scope); !errors.Is(err, ErrPaymentInvalid) {
			t.Errorf("CreatePendingPayment(amount=%v) = %v, want ErrPaymentInvalid", amount, err)
		}
	}
	denied := model.PaymentRecord{Amount: 10, ContractID: c.ID, PaymentDate: "2026-09-18"}
	if err := r.CreatePendingPayment(&denied, SelfScope("stranger")); !errors.Is(err, ErrPaymentAccess) {
		t.Fatalf("CreatePendingPayment(stranger) = %v, want ErrPaymentAccess", err)
	}
	p := model.PaymentRecord{ID: "spoofed", Amount: 100, ContractID: c.ID, CustomerID: "spoofed", Status: "confirmed", ConfirmerID: "spoofed", ConfirmedAt: "2020-01-01", PaymentDate: "2026-09-18"}
	if err := r.CreatePendingPayment(&p, scope); err != nil {
		t.Fatal(err)
	}
	if p.Status != "pending" || p.CustomerID != c.CustomerID || p.ConfirmerID != "" || p.ID == "spoofed" {
		t.Fatalf("CreatePendingPayment metadata = %+v, want server-owned identity, customer, pending", p)
	}
	plan := model.ContractPaymentPlan{ID: "plan1", ContractID: c.ID, Amount: 100, Status: "invoiced", InvoiceID: "inv1", InstallmentNo: 1}
	inv := model.Invoice{ID: "inv1", InvoiceNumber: "INV1", ContractID: c.ID, CustomerID: c.CustomerID, PaymentPlanID: plan.ID, Amount: 100, Status: "issued"}
	ar := model.AccountsReceivable{ID: "ar1", ContractID: c.ID, CustomerID: c.CustomerID, InvoiceID: inv.ID, OriginalAmount: 100, Balance: 100, Status: "open"}
	order := model.Order{ID: "order1", OrderNumber: "ORDER1", ContractID: c.ID, CustomerID: c.CustomerID, TotalAmount: 100, FinalAmount: 100, Status: "delivered"}
	for _, row := range []any{&plan, &inv, &ar, &order} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := r.ChangePayment(p.ID, map[string]interface{}{"amount": 1.0}, scope, "owner"); !errors.Is(err, ErrPaymentInvalid) {
		t.Errorf("ChangePayment(amount)=%v, want ErrPaymentInvalid", err)
	}
	if err := r.ChangePayment(p.ID, map[string]interface{}{"status": "confirmed"}, scope, "owner"); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&ar, "id = ?", ar.ID).Error; err != nil {
		t.Fatal(err)
	}
	if ar.Balance != 0 || ar.ReceivedAmount != 100 {
		t.Errorf("confirmed AR=%+v, want balance=0 received=100", ar)
	}
	if err := db.First(&order, "id = ?", order.ID).Error; err != nil {
		t.Fatal(err)
	}
	if order.Status != "completed" {
		t.Errorf("confirmed delivered order status=%s, want completed", order.Status)
	}
	if err := r.RemovePayment(p.ID, SelfScope("stranger")); !errors.Is(err, ErrPaymentAccess) {
		t.Errorf("RemovePayment(stranger)=%v, want ErrPaymentAccess", err)
	}
	if err := r.RemovePayment(p.ID, scope); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&ar, "id = ?", ar.ID).Error; err != nil {
		t.Fatal(err)
	}
	if ar.Balance != 100 || ar.ReceivedAmount != 0 {
		t.Errorf("deleted AR=%+v, want balance=100 received=0", ar)
	}
	if err := db.First(&plan, "id = ?", plan.ID).Error; err != nil {
		t.Fatal(err)
	}
	if plan.Status != "invoiced" {
		t.Errorf("deleted payment plan status=%s, want invoiced (preserve invoice)", plan.Status)
	}
	if err := db.First(&order, "id = ?", order.ID).Error; err != nil {
		t.Fatal(err)
	}
	if order.Status != "delivered" {
		t.Errorf("deleted payment order status=%s, want delivered", order.Status)
	}
}

func TestConcurrentPaymentConfirmationAndRollback(t *testing.T) {
	db := testdb.Open(t, &model.Contract{}, &model.PaymentRecord{}, &model.ContractPaymentPlan{}, &model.Invoice{}, &model.AccountsReceivable{}, &model.Order{})
	r := &Repository{db: db}
	c := model.Contract{ID: "c2", Name: "test", CustomerID: "customer2", OwnerID: "owner", Amount: 100, Status: "signed"}
	if err := db.Create(&c).Error; err != nil {
		t.Fatal(err)
	}
	// Simulate historical pending records exceeding the cap; confirmation must serialize.
	for _, id := range []string{"p1", "p2"} {
		p := model.PaymentRecord{ID: id, ContractID: c.ID, CustomerID: c.CustomerID, Amount: 60, Status: "pending", PaymentDate: "2026-09-18", EvidenceJSON: "[]"}
		if err := db.Create(&p).Error; err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, id := range []string{"p1", "p2"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			errs <- r.ChangePayment(id, map[string]interface{}{"status": "confirmed"}, AllScope(), "finance")
		}(id)
	}
	wg.Wait()
	close(errs)
	successes, invalid := 0, 0
	for err := range errs {
		if err == nil {
			successes++
		} else if errors.Is(err, ErrPaymentInvalid) {
			invalid++
		} else {
			t.Errorf("concurrent ChangePayment error=%v", err)
		}
	}
	if successes != 1 || invalid != 1 {
		t.Fatalf("concurrent confirmation success/invalid=%d/%d, want 1/1", successes, invalid)
	}
	// Force a downstream write failure. The original payment status must roll back too.
	var pending model.PaymentRecord
	if err := db.Where("status = ?", "pending").First(&pending).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("UPDATE payment_records SET amount = 40 WHERE id = ?", pending.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("ALTER TABLE contracts ADD CONSTRAINT fail_progress CHECK (payment_progress < 100)").Error; err != nil {
		t.Fatal(err)
	}
	if err := r.ChangePayment(pending.ID, map[string]interface{}{"status": "confirmed"}, AllScope(), "finance"); err == nil {
		t.Fatal("ChangePayment failed downstream write = nil, want error")
	}
	if err := db.First(&pending, "id = ?", pending.ID).Error; err != nil {
		t.Fatal(err)
	}
	if pending.Status != "pending" {
		t.Errorf("rolled back payment status=%s, want pending", pending.Status)
	}
}
