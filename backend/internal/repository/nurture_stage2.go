package repository

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 阶段 2 线索培育补强（#34 内容库 / #48 三级衰减+冷池 / #50 A/B 打开）
// ═══════════════════════════════════════════

// ── 培育内容库（#34）──

func (r *Repository) GetNurtureContents(stage string) []model.NurtureContent {
	var items []model.NurtureContent
	q := r.db
	if stage != "" {
		q = q.Where("stage = ?", stage)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) GetNurtureContent(id string) (*model.NurtureContent, bool) {
	var item model.NurtureContent
	if err := r.db.First(&item, "id = ?", id).Error; err != nil {
		return nil, false
	}
	return &item, true
}

func (r *Repository) CreateNurtureContent(item *model.NurtureContent) {
	if item.ID == "" {
		item.ID = fmt.Sprintf("nct-%d", time.Now().UnixNano())
	}
	now := time.Now().Format(time.RFC3339)
	if item.CreatedAt == "" {
		item.CreatedAt = now
	}
	item.UpdatedAt = now
	if item.Stage == "" {
		item.Stage = "awareness"
	}
	if item.Channel == "" {
		item.Channel = "all"
	}
	r.db.Create(item)
}

func (r *Repository) UpdateNurtureContent(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.NurtureContent{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteNurtureContent(id string) bool {
	return r.db.Delete(&model.NurtureContent{}, "id = ?", id).RowsAffected > 0
}

// IncrNurtureContentCounter 效果计数自增（send_count/open_count/lead_count）
func (r *Repository) IncrNurtureContentCounter(id, field string) {
	if field != "send_count" && field != "open_count" && field != "lead_count" {
		return
	}
	r.db.Model(&model.NurtureContent{}).Where("id = ?", id).
		UpdateColumn(field, gorm.Expr(field+" + ?", 1))
}

// ── 冷池（#48）──

func (r *Repository) GetColdLeads() []model.Lead {
	var leads []model.Lead
	r.db.Where("is_cold = ? AND status NOT IN ?", true, []string{"converted", "closed"}).
		Order("cold_at DESC").Find(&leads)
	return leads
}

// MarkLeadCold 转入冷池（幂等）
func (r *Repository) MarkLeadCold(leadID string) {
	r.db.Model(&model.Lead{}).Where("id = ? AND is_cold = ?", leadID, false).
		Updates(map[string]interface{}{
			"is_cold": true,
			"cold_at": time.Now().Format("2006-01-02 15:04"),
		})
}

// ReviveColdLead 冷池激活：解除冷池标记并重置衰减档位
func (r *Repository) ReviveColdLead(leadID string) bool {
	res := r.db.Model(&model.Lead{}).Where("id = ? AND is_cold = ?", leadID, true).
		Updates(map[string]interface{}{
			"is_cold":             false,
			"cold_at":             "",
			"decay_level":         0,
			"last_interaction_at": time.Now().Format("2006-01-02 15:04"),
		})
	return res.RowsAffected > 0
}

// ── 送达打开追踪（#35/#50）──

// MarkDeliveryOpened 标记送达记录已打开（幂等）；关联培育内容时打开数归因
func (r *Repository) MarkDeliveryOpened(id string) bool {
	var d model.MessageDelivery
	if err := r.db.First(&d, "id = ? AND status = ?", id, "delivered").Error; err != nil {
		return false
	}
	res := r.db.Model(&model.MessageDelivery{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":    "opened",
			"opened_at": time.Now().Format(time.RFC3339),
		})
	if res.RowsAffected > 0 && d.ContentID != "" {
		r.IncrNurtureContentCounter(d.ContentID, "open_count")
	}
	return res.RowsAffected > 0
}

// UpdateDeliveryContentID 送达记录回写培育内容归因（nurtureSendAction 发送后调用）
func (r *Repository) UpdateDeliveryContentID(deliveryID, contentID string) {
	if deliveryID == "" || contentID == "" {
		return
	}
	r.db.Model(&model.MessageDelivery{}).Where("id = ?", deliveryID).Update("content_id", contentID)
}

// CountABTestOpens 分组打开数统计（#50 显著性检验）
func (r *Repository) CountABTestOpens(abTestID, variant string) int64 {
	var n int64
	r.db.Model(&model.MessageDelivery{}).
		Where("ab_test_id = ? AND ab_variant = ? AND status = ?", abTestID, variant, "opened").
		Count(&n)
	return n
}

// GetUnopenedDeliveries 取未打开的已送达记录（按资源类型/AB实验过滤）
func (r *Repository) GetUnopenedDeliveries(resourceType, abTestID string, limit int) []model.MessageDelivery {
	var items []model.MessageDelivery
	q := r.db.Where("status = ?", "delivered")
	if resourceType != "" {
		q = q.Where("resource_type = ?", resourceType)
	}
	if abTestID != "" {
		q = q.Where("ab_test_id = ?", abTestID)
	}
	q.Order("created_at DESC").Limit(limit).Find(&items)
	return items
}
