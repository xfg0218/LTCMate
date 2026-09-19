package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"ltcmate/internal/model"
)

var ErrPaymentInvalid = errors.New("回款数据或状态不合法")
var ErrPaymentAccess = errors.New("无权访问该合同的回款")

func minPaymentCents(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// Money is validated and reconciled in cents, never by repeated floating-point subtraction.
func paymentCents(v float64) (int64, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v >= 1e12 {
		return 0, ErrPaymentInvalid
	}
	rounded := math.Round(v * 100)
	if math.Abs(v*100-rounded) > 0.001 {
		return 0, fmt.Errorf("%w：金额最多两位小数", ErrPaymentInvalid)
	}
	return int64(rounded), nil
}

func paymentOwnerAllowed(owner string, s Scope) bool {
	if s.Mode == model.DataScopeAll {
		return true
	}
	if s.Mode == model.DataScopeAllRead || s.UserID == "" || owner == "" {
		return false
	}
	if owner == s.UserID {
		return true
	}
	if s.Mode == model.DataScopeDept {
		for _, id := range s.UserIDs {
			if id == owner {
				return true
			}
		}
	}
	return false
}

func lockedPaymentContract(tx *gorm.DB, id string, s Scope) (*model.Contract, error) {
	var c model.Contract
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&c, "id = ?", id).Error; err != nil {
		return nil, err
	}
	if !paymentOwnerAllowed(c.OwnerID, s) {
		return nil, ErrPaymentAccess
	}
	return &c, nil
}

func validatePaymentLinks(tx *gorm.DB, p *model.PaymentRecord, c *model.Contract) error {
	if p.PaymentPlanID != "" {
		var plan model.ContractPaymentPlan
		if err := tx.First(&plan, "id = ? AND contract_id = ?", p.PaymentPlanID, c.ID).Error; err != nil {
			return fmt.Errorf("%w：付款计划不属于合同", ErrPaymentInvalid)
		}
	}
	if p.InvoiceID != "" {
		var inv model.Invoice
		if err := tx.First(&inv, "id = ? AND contract_id = ? AND customer_id = ?", p.InvoiceID, c.ID, c.CustomerID).Error; err != nil {
			return fmt.Errorf("%w：发票不属于合同或客户", ErrPaymentInvalid)
		}
		if inv.Status == "voided" || inv.Status == "red_flushed" {
			return fmt.Errorf("%w：发票已作废", ErrPaymentInvalid)
		}
		if p.PaymentPlanID != "" && inv.PaymentPlanID != "" && inv.PaymentPlanID != p.PaymentPlanID {
			return fmt.Errorf("%w：发票与付款计划不一致", ErrPaymentInvalid)
		}
	}
	return nil
}

// CreatePendingPayment serializes all writes for a contract, including pending amounts.
// Identity, customer, confirmation actor and status are server-owned fields.
func (r *Repository) CreatePendingPayment(p *model.PaymentRecord, s Scope) error {
	amount, err := paymentCents(p.Amount)
	if err != nil || amount <= 0 {
		return fmt.Errorf("%w：金额必须为正数且最多两位小数", ErrPaymentInvalid)
	}
	if _, err := time.Parse("2006-01-02", p.PaymentDate); err != nil {
		return fmt.Errorf("%w：回款日期必须为 YYYY-MM-DD", ErrPaymentInvalid)
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		c, err := lockedPaymentContract(tx, p.ContractID, s)
		if err != nil {
			return err
		}
		if err := validatePaymentLinks(tx, p, c); err != nil {
			return err
		}
		var total float64
		if err := tx.Model(&model.PaymentRecord{}).Where("contract_id = ? AND status IN ?", c.ID, []string{"pending", "confirmed"}).Select("COALESCE(SUM(amount),0)").Scan(&total).Error; err != nil {
			return err
		}
		cents, err := paymentCents(total)
		if err != nil {
			return err
		}
		cap, err := paymentCents(float64(c.Amount))
		if err != nil || cents+amount > cap {
			return fmt.Errorf("%w：累计回款超过合同金额", ErrPaymentInvalid)
		}
		now := time.Now().Format(time.RFC3339Nano)
		p.ID = fmt.Sprintf("pay-%d", time.Now().UnixNano())
		p.CustomerID = c.CustomerID
		p.Status = "pending"
		p.Amount = float64(amount) / 100
		p.ConfirmerID = ""
		p.ConfirmedAt = ""
		p.CreatedAt = now
		p.UpdatedAt = now
		evidence, err := json.Marshal(p.EvidenceURLs)
		if err != nil {
			return err
		}
		p.EvidenceJSON = string(evidence)
		return tx.Omit("ConfirmedAt").Create(p).Error
	})
}

func paymentUpdateFields(updates map[string]interface{}) (map[string]interface{}, error) {
	result := map[string]interface{}{}
	// Allowlist, not a strip-list: unknown aliases cannot become SQL column updates.
	aliases := map[string]string{"status": "status", "remark": "remark", "evidenceUrls": "evidence_urls", "evidence_urls": "evidence_urls"}
	for key, val := range updates {
		column, ok := aliases[key]
		if !ok {
			return nil, fmt.Errorf("%w：字段 %s 不允许修改", ErrPaymentInvalid, key)
		}
		if column == "evidence_urls" {
			b, err := json.Marshal(val)
			if err != nil {
				return nil, ErrPaymentInvalid
			}
			result[column] = string(b)
		} else {
			if _, ok := val.(string); !ok {
				return nil, ErrPaymentInvalid
			}
			result[column] = val
		}
	}
	return result, nil
}

func paymentTransitionAllowed(from, to string) bool {
	if from == to {
		return true
	}
	switch from {
	case "pending":
		return to == "confirmed" || to == "rejected"
	case "confirmed":
		return to == "pending" || to == "rejected"
	case "rejected":
		return to == "pending"
	}
	return false
}

func (r *Repository) ChangePayment(id string, updates map[string]interface{}, s Scope, actor string) error {
	fields, err := paymentUpdateFields(updates)
	if err != nil {
		return err
	}
	return r.mutatePayment(id, s, func(tx *gorm.DB, p *model.PaymentRecord, c *model.Contract) error {
		next := p.Status
		if v, ok := fields["status"]; ok {
			next = v.(string)
		}
		if !paymentTransitionAllowed(p.Status, next) {
			return fmt.Errorf("%w：%s → %s", ErrPaymentInvalid, p.Status, next)
		}
		if next == "confirmed" {
			amount, err := paymentCents(p.Amount)
			if err != nil || amount <= 0 {
				return ErrPaymentInvalid
			}
			if p.CustomerID != c.CustomerID {
				return ErrPaymentInvalid
			}
			if err := validatePaymentLinks(tx, p, c); err != nil {
				return err
			}
			var total float64
			if err := tx.Model(&model.PaymentRecord{}).Where("contract_id = ? AND id <> ? AND status = ?", c.ID, p.ID, "confirmed").Select("COALESCE(SUM(amount),0)").Scan(&total).Error; err != nil {
				return err
			}
			cents, err := paymentCents(total)
			if err != nil {
				return err
			}
			cap, err := paymentCents(float64(c.Amount))
			if err != nil || cents+amount > cap {
				return fmt.Errorf("%w：确认总额超过合同金额", ErrPaymentInvalid)
			}
		}
		if next != p.Status {
			if next == "confirmed" {
				fields["confirmer_id"] = actor
				fields["confirmed_at"] = time.Now().Format(time.RFC3339Nano)
			} else {
				fields["confirmer_id"] = ""
				fields["confirmed_at"] = nil
			}
		}
		fields["updated_at"] = time.Now().Format(time.RFC3339Nano)
		return tx.Model(&model.PaymentRecord{}).Where("id = ?", id).Updates(fields).Error
	})
}

func (r *Repository) RemovePayment(id string, s Scope) error {
	return r.mutatePayment(id, s, func(tx *gorm.DB, p *model.PaymentRecord, c *model.Contract) error { return tx.Delete(p).Error })
}

// Lock contract before payment on every path to serialize sums and avoid lock inversion.
func (r *Repository) mutatePayment(id string, s Scope, fn func(*gorm.DB, *model.PaymentRecord, *model.Contract) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var hint model.PaymentRecord
		if err := tx.Select("id", "contract_id").First(&hint, "id = ?", id).Error; err != nil {
			return err
		}
		c, err := lockedPaymentContract(tx, hint.ContractID, s)
		if err != nil {
			return err
		}
		var p model.PaymentRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, "id = ? AND contract_id = ?", id, c.ID).Error; err != nil {
			return err
		}
		if err := fn(tx, &p, c); err != nil {
			return err
		}
		return reconcilePaymentLedger(tx, c)
	})
}

func (r *Repository) ReconcilePayments(contractID string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		c, err := lockedPaymentContract(tx, contractID, AllScope())
		if err != nil {
			return err
		}
		return reconcilePaymentLedger(tx, c)
	})
}

func reconcilePaymentLedger(tx *gorm.DB, c *model.Contract) error {
	var payments []model.PaymentRecord
	if err := tx.Where("contract_id = ? AND status = ?", c.ID, "confirmed").Order("payment_date ASC, id ASC").Find(&payments).Error; err != nil {
		return err
	}
	paid := int64(0)
	lastDate := ""
	for _, p := range payments {
		amount, err := paymentCents(p.Amount)
		if err != nil || amount <= 0 {
			return ErrPaymentInvalid
		}
		paid += amount
		if p.PaymentDate > lastDate {
			lastDate = p.PaymentDate
		}
	}
	cap, err := paymentCents(float64(c.Amount))
	if err != nil {
		return err
	}
	if paid > cap {
		return fmt.Errorf("%w：历史确认回款超额，需先纠正", ErrPaymentInvalid)
	}
	now := time.Now().Format(time.RFC3339Nano)
	var ars []model.AccountsReceivable
	if err := tx.Where("contract_id = ?", c.ID).Order("due_date ASC NULLS LAST, id ASC").Find(&ars).Error; err != nil {
		return err
	}
	if len(ars) == 0 && paid > 0 {
		ar := model.AccountsReceivable{ID: fmt.Sprintf("ar-%d", time.Now().UnixNano()), ContractID: c.ID, CustomerID: c.CustomerID, OriginalAmount: float64(cap) / 100, Balance: float64(cap) / 100, Status: "open", CreatedAt: now, UpdatedAt: now}
		if err := tx.Omit("DueDate").Create(&ar).Error; err != nil {
			return err
		}
		ars = append(ars, ar)
	}
	remaining := map[string]int64{}
	for _, ar := range ars {
		if ar.Status != "bad_debt" {
			v, err := paymentCents(ar.OriginalAmount)
			if err != nil {
				return err
			}
			remaining[ar.ID] = v
		}
	}
	for _, p := range payments {
		left, _ := paymentCents(p.Amount)
		// Linked invoices are settled first, then remaining money is allocated FIFO.
		for pass := 0; pass < 2; pass++ {
			for _, ar := range ars {
				if pass == 0 && (p.InvoiceID == "" || ar.InvoiceID != p.InvoiceID) {
					continue
				}
				take := minPaymentCents(left, remaining[ar.ID])
				remaining[ar.ID] -= take
				left -= take
			}
		}
	}
	for _, ar := range ars {
		if ar.Status == "bad_debt" {
			continue
		}
		original, _ := paymentCents(ar.OriginalAmount)
		balance := remaining[ar.ID]
		received := original - balance
		status := "open"
		if balance == 0 {
			status = "paid"
		} else if received > 0 {
			status = "partially_paid"
		} else if ar.AgingDays > 0 {
			status = "overdue"
		}
		if err := tx.Model(&model.AccountsReceivable{}).Where("id = ?", ar.ID).Updates(map[string]interface{}{"balance": float64(balance) / 100, "received_amount": float64(received) / 100, "status": status, "updated_at": now}).Error; err != nil {
			return err
		}
	}
	var plans []model.ContractPaymentPlan
	if err := tx.Where("contract_id = ?", c.ID).Order("installment_no ASC, id ASC").Find(&plans).Error; err != nil {
		return err
	}
	left := paid
	for _, p := range plans {
		amount, err := paymentCents(p.Amount)
		if err != nil {
			return err
		}
		allocated := minPaymentCents(left, amount)
		left -= allocated // Partial earlier installments consume money too.
		updates := map[string]interface{}{}
		if amount > 0 && allocated == amount {
			updates["status"] = "paid"
			if len(lastDate) >= 10 {
				updates["actual_date"] = lastDate[:10]
			}
		} else if p.Status == "paid" {
			status := "pending"
			if p.InvoiceID != "" {
				status = "invoiced"
			} else if p.OverdueDays > 0 {
				status = "overdue"
			}
			updates["status"] = status
			updates["actual_date"] = nil
		}
		if len(updates) > 0 {
			updates["updated_at"] = now
			if err := tx.Model(&model.ContractPaymentPlan{}).Where("id = ?", p.ID).Updates(updates).Error; err != nil {
				return err
			}
		}
	}
	progress := 0
	if cap > 0 {
		progress = int(math.Round(float64(paid) * 100 / float64(cap)))
	}
	updates := map[string]interface{}{"payment_progress": progress}
	if paid < cap && c.Status == "completed" {
		updates["status"] = "signed"
	}
	if err := tx.Model(&model.Contract{}).Where("id = ?", c.ID).Updates(updates).Error; err != nil {
		return err
	}
	full := cap > 0 && paid >= cap
	var orders []model.Order
	if err := tx.Where("contract_id = ?", c.ID).Find(&orders).Error; err != nil {
		return err
	}
	for _, o := range orders {
		next := o.Status
		if full && o.Status == "delivered" {
			next = "completed"
		}
		if !full && o.Status == "completed" {
			next = "delivered"
		}
		// Cash never advances draft, shipping, canceled or closed orders.
		if next != o.Status {
			if err := tx.Model(&model.Order{}).Where("id = ?", o.ID).Updates(map[string]interface{}{"status": next, "updated_at": now}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// PaymentReadScope resolves ownership through the contract rather than a nonexistent payment.owner_id.
func (r *Repository) PaymentReadScope(s Scope) *gorm.DB {
	q := r.db.Model(&model.PaymentRecord{}).Joins("JOIN contracts ON contracts.id = payment_records.contract_id")
	return applyOwnerScope(q, "contracts.owner_id", s).Select("payment_records.*")
}

func (r *Repository) GetPaymentRecordsScoped(contractID string, s Scope) ([]model.PaymentRecord, error) {
	items := []model.PaymentRecord{}
	q := r.PaymentReadScope(s)
	if strings.TrimSpace(contractID) != "" {
		q = q.Where("payment_records.contract_id = ?", contractID)
	}
	err := q.Order("payment_records.payment_date DESC, payment_records.id DESC").Find(&items).Error
	return items, err
}
