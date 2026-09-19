package repository

import (
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 阶段 6 报价方案补强（#179/#192/#203）
// ═══════════════════════════════════════════

// GetAllOpportunityCompetitors 全部商机竞品记录（#179 对标看板聚合用）
func (r *Repository) GetAllOpportunityCompetitors() []model.OpportunityCompetitor {
	var list []model.OpportunityCompetitor
	r.db.Order("created_at DESC").Find(&list)
	return list
}

// GetAllCloseRecords 全部商机关单记录（#179 胜负率聚合用）
func (r *Repository) GetAllCloseRecords() []model.OpportunityCloseRecord {
	var list []model.OpportunityCloseRecord
	r.db.Find(&list)
	return list
}

// CreateQuotationReadEvent 记录报价单阅读事件（#192）
func (r *Repository) CreateQuotationReadEvent(e *model.QuotationReadEvent) error {
	return r.db.Create(e).Error
}

// GetQuotationReadEvents 按时间倒序取报价单阅读事件（#192）
func (r *Repository) GetQuotationReadEvents(quotationID string) []model.QuotationReadEvent {
	var list []model.QuotationReadEvent
	r.db.Where("quotation_id = ?", quotationID).Order("created_at DESC").Find(&list)
	return list
}

// GetQuotationROICalc 取报价单 ROI 测算（#203）
func (r *Repository) GetQuotationROICalc(quotationID string) *model.QuotationROICalc {
	var c model.QuotationROICalc
	if err := r.db.Where("quotation_id = ?", quotationID).First(&c).Error; err != nil {
		return nil
	}
	return &c
}

// UpsertQuotationROICalc 保存报价单 ROI 测算（#203，每报价单一条）
func (r *Repository) UpsertQuotationROICalc(c *model.QuotationROICalc) error {
	c.UpdatedAt = time.Now()
	return r.db.Where("quotation_id = ?", c.QuotationID).
		Assign(map[string]interface{}{
			"inputs":     c.Inputs,
			"outputs":    c.Outputs,
			"created_by": c.CreatedBy,
			"updated_at": c.UpdatedAt,
		}).
		FirstOrCreate(c).Error
}
