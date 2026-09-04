package repository

import (
	"fmt"
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 增量6：阶段11 剩余事项 CRUD
// 项目交接 / 应急预案
// ═══════════════════════════════════════════

// ── 项目交接 ──

func (r *Repository) GetOpsHandovers(projectID string) []model.OpsHandover {
	var items []model.OpsHandover
	if projectID != "" {
		r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	} else {
		r.db.Order("created_at DESC").Find(&items)
	}
	return items
}

func (r *Repository) GetOpsHandover(id string) (model.OpsHandover, bool) {
	var h model.OpsHandover
	if r.db.First(&h, "id = ?", id).Error != nil {
		return h, false
	}
	return h, true
}

func (r *Repository) CreateOpsHandover(h *model.OpsHandover) {
	if h.ID == "" {
		h.ID = fmt.Sprintf("oh-%d", time.Now().UnixNano())
	}
	now := time.Now().Format(time.RFC3339)
	if h.CreatedAt == "" {
		h.CreatedAt = now
	}
	if h.UpdatedAt == "" {
		h.UpdatedAt = now
	}
	if h.Status == "" {
		h.Status = "draft"
	}
	r.db.Create(h)
}

func (r *Repository) UpdateOpsHandover(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.OpsHandover{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ── 交接检查项 ──

func (r *Repository) GetOpsHandoverItems(handoverID string) []model.OpsHandoverItem {
	var items []model.OpsHandoverItem
	r.db.Where("handover_id = ?", handoverID).Order("category, created_at").Find(&items)
	return items
}

func (r *Repository) CreateOpsHandoverItem(item *model.OpsHandoverItem) {
	if item.ID == "" {
		item.ID = fmt.Sprintf("ohi-%d", time.Now().UnixNano())
	}
	if item.CreatedAt == "" {
		item.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if item.CheckStatus == "" {
		item.CheckStatus = "unchecked"
	}
	r.db.Create(item)
}

func (r *Repository) UpdateOpsHandoverItem(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.OpsHandoverItem{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) BatchCreateOpsHandoverItems(items []model.OpsHandoverItem) {
	for i := range items {
		if items[i].ID == "" {
			items[i].ID = fmt.Sprintf("ohi-%d", time.Now().UnixNano()+int64(i))
		}
		if items[i].CreatedAt == "" {
			items[i].CreatedAt = time.Now().Format(time.RFC3339)
		}
		if items[i].CheckStatus == "" {
			items[i].CheckStatus = "unchecked"
		}
	}
	if len(items) > 0 {
		r.db.Create(&items)
	}
}

// ── 应急预案 ──

func (r *Repository) GetOpsEmergencyPlans(customerID string) []model.OpsEmergencyPlan {
	var items []model.OpsEmergencyPlan
	if customerID != "" {
		r.db.Where("customer_id = ?", customerID).Order("created_at DESC").Find(&items)
	} else {
		r.db.Order("created_at DESC").Find(&items)
	}
	return items
}

func (r *Repository) CreateOpsEmergencyPlan(p *model.OpsEmergencyPlan) {
	if p.ID == "" {
		p.ID = fmt.Sprintf("oep-%d", time.Now().UnixNano())
	}
	now := time.Now().Format(time.RFC3339)
	if p.CreatedAt == "" {
		p.CreatedAt = now
	}
	if p.UpdatedAt == "" {
		p.UpdatedAt = now
	}
	omits := []string{}
	if p.StepsJSON == "" {
		omits = append(omits, "StepsJSON")
	}
	if len(omits) > 0 {
		r.db.Omit(omits...).Create(p)
	} else {
		r.db.Create(p)
	}
}

func (r *Repository) UpdateOpsEmergencyPlan(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.OpsEmergencyPlan{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteOpsEmergencyPlan(id string) bool {
	return r.db.Delete(&model.OpsEmergencyPlan{}, "id = ?", id).RowsAffected > 0
}
