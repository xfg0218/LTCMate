package repository

import (
	"fmt"
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 增量3：阶段9 订单回款闭环（事项#304-335）
// 催收记录 / 对账单 / 坏账台账 / 客户开票信息库 CRUD
// ═══════════════════════════════════════════

// ── 催收记录 ──

func (r *Repository) GetDunningRecords(contractID string) []model.DunningRecord {
	var items []model.DunningRecord
	q := r.db
	if contractID != "" {
		q = q.Where("contract_id = ?", contractID)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) GetDunningRecord(id string) (model.DunningRecord, bool) {
	var d model.DunningRecord
	if r.db.First(&d, "id = ?", id).Error != nil {
		return d, false
	}
	return d, true
}

func (r *Repository) CreateDunningRecord(d *model.DunningRecord) {
	if d.ID == "" {
		d.ID = fmt.Sprintf("dun-%d", time.Now().UnixNano())
	}
	if d.CreatedAt == "" {
		d.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if d.UpdatedAt == "" {
		d.UpdatedAt = d.CreatedAt
	}
	q := r.db
	if d.PromisedDate == "" {
		q = q.Omit("PromisedDate")
	}
	q.Create(d)
}

func (r *Repository) UpdateDunningRecord(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.DunningRecord{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteDunningRecord(id string) bool {
	return r.db.Delete(&model.DunningRecord{}, "id = ?", id).RowsAffected > 0
}

// ── 对账单 ──

func (r *Repository) GetReconciliationStatements(customerID string) []model.ReconciliationStatement {
	var items []model.ReconciliationStatement
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) GetReconciliationStatement(id string) (model.ReconciliationStatement, bool) {
	var s model.ReconciliationStatement
	if r.db.First(&s, "id = ?", id).Error != nil {
		return s, false
	}
	return s, true
}

func (r *Repository) CreateReconciliationStatement(s *model.ReconciliationStatement) {
	if s.ID == "" {
		s.ID = fmt.Sprintf("recon-%d", time.Now().UnixNano())
	}
	if s.StatementNo == "" {
		month := time.Now().Format("200601")
		s.StatementNo = fmt.Sprintf("REC-%s-%04d", month, r.NextBizNumber("reconciliation", month))
	}
	if s.CreatedAt == "" {
		s.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if s.UpdatedAt == "" {
		s.UpdatedAt = s.CreatedAt
	}
	q := r.db
	omits := []string{}
	if s.Discrepancies == "" {
		omits = append(omits, "Discrepancies")
	}
	if s.ConfirmedAt == "" {
		omits = append(omits, "ConfirmedAt")
	}
	if len(omits) > 0 {
		q = q.Omit(omits...)
	}
	q.Create(s)
}

func (r *Repository) UpdateReconciliationStatement(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ReconciliationStatement{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteReconciliationStatement(id string) bool {
	return r.db.Delete(&model.ReconciliationStatement{}, "id = ?", id).RowsAffected > 0
}

// ── 坏账台账 ──

func (r *Repository) GetBadDebts(customerID string) []model.BadDebt {
	var items []model.BadDebt
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) GetBadDebt(id string) (model.BadDebt, bool) {
	var b model.BadDebt
	if r.db.First(&b, "id = ?", id).Error != nil {
		return b, false
	}
	return b, true
}

func (r *Repository) CreateBadDebt(b *model.BadDebt) {
	if b.ID == "" {
		b.ID = fmt.Sprintf("bd-%d", time.Now().UnixNano())
	}
	if b.CreatedAt == "" {
		b.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if b.UpdatedAt == "" {
		b.UpdatedAt = b.CreatedAt
	}
	q := r.db
	omits := []string{}
	if b.Evidence == "" {
		omits = append(omits, "Evidence")
	}
	if b.RecoveryRecords == "" {
		omits = append(omits, "RecoveryRecords")
	}
	if b.ApprovedAt == "" {
		omits = append(omits, "ApprovedAt")
	}
	if len(omits) > 0 {
		q = q.Omit(omits...)
	}
	q.Create(b)
}

func (r *Repository) UpdateBadDebt(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.BadDebt{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteBadDebt(id string) bool {
	return r.db.Delete(&model.BadDebt{}, "id = ?", id).RowsAffected > 0
}

// ── 客户开票信息库 ──

func (r *Repository) GetCustomerInvoiceProfiles(customerID string) []model.CustomerInvoiceProfile {
	var items []model.CustomerInvoiceProfile
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("is_default DESC, created_at DESC").Find(&items)
	return items
}

func (r *Repository) GetCustomerInvoiceProfile(id string) (model.CustomerInvoiceProfile, bool) {
	var p model.CustomerInvoiceProfile
	if r.db.First(&p, "id = ?", id).Error != nil {
		return p, false
	}
	return p, true
}

func (r *Repository) CreateCustomerInvoiceProfile(p *model.CustomerInvoiceProfile) {
	if p.ID == "" {
		p.ID = fmt.Sprintf("invp-%d", time.Now().UnixNano())
	}
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if p.UpdatedAt == "" {
		p.UpdatedAt = p.CreatedAt
	}
	// 默认开票信息互斥
	if p.IsDefault {
		r.db.Model(&model.CustomerInvoiceProfile{}).Where("customer_id = ?", p.CustomerID).
			Update("is_default", false)
	}
	r.db.Create(p)
}

func (r *Repository) UpdateCustomerInvoiceProfile(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	if v, ok := updates["is_default"].(bool); ok && v {
		if p, found := r.GetCustomerInvoiceProfile(id); found {
			r.db.Model(&model.CustomerInvoiceProfile{}).
				Where("customer_id = ? AND id <> ?", p.CustomerID, id).
				Update("is_default", false)
		}
	}
	return r.db.Model(&model.CustomerInvoiceProfile{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteCustomerInvoiceProfile(id string) bool {
	return r.db.Delete(&model.CustomerInvoiceProfile{}, "id = ?", id).RowsAffected > 0
}

// ── 回款计划辅助（调度器与统计用） ──

// GetAllContractPaymentPlans 全量回款计划（AR 调度器扫描用）
func (r *Repository) GetAllContractPaymentPlans() []model.ContractPaymentPlan {
	var items []model.ContractPaymentPlan
	r.db.Order("contract_id, installment_no").Find(&items)
	return items
}

// ── 坏账准备计提 ──

func (r *Repository) GetBadDebtProvisions(period string) []model.BadDebtProvision {
	var items []model.BadDebtProvision
	q := r.db
	if period != "" {
		q = q.Where("period = ?", period)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) CreateBadDebtProvision(p *model.BadDebtProvision) {
	if p.ID == "" {
		p.ID = fmt.Sprintf("bdp-%d", time.Now().UnixNano())
	}
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if p.UpdatedAt == "" {
		p.UpdatedAt = p.CreatedAt
	}
	r.db.Create(p)
}

func (r *Repository) UpdateBadDebtProvision(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.BadDebtProvision{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ── 发货清单 ──

func (r *Repository) GetShippingItems(orderID string) []model.ShippingItem {
	var items []model.ShippingItem
	r.db.Where("order_id = ?", orderID).Order("created_at").Find(&items)
	return items
}

func (r *Repository) CreateShippingItem(item *model.ShippingItem) {
	if item.ID == "" {
		item.ID = fmt.Sprintf("ship-%d", time.Now().UnixNano())
	}
	if item.CreatedAt == "" {
		item.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if item.Status == "" {
		item.Status = "pending"
	}
	r.db.Create(item)
}

func (r *Repository) UpdateShippingItem(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.ShippingItem{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) BatchUpdateShippingItems(orderID string, updates map[string]interface{}) {
	r.db.Model(&model.ShippingItem{}).Where("order_id = ?", orderID).Updates(updates)
}
