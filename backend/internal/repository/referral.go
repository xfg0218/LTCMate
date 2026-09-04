package repository

import (
	"fmt"
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 转介绍/伙伴推荐奖励（#8 老客户转介绍 / #7 伙伴推荐奖励引擎）
// ═══════════════════════════════════════════

func (r *Repository) CreateReferralReward(rr *model.ReferralReward) error {
	if rr.ID == "" {
		rr.ID = fmt.Sprintf("rr-%d", time.Now().UnixNano())
	}
	now := time.Now().Format("2006-01-02 15:04")
	if rr.CreatedAt == "" {
		rr.CreatedAt = now
	}
	rr.UpdatedAt = now
	if rr.Status == "" {
		rr.Status = "pending"
	}
	return r.db.Create(rr).Error
}

func (r *Repository) GetReferralRewards(referrerType, referrerID string) []model.ReferralReward {
	var out []model.ReferralReward
	q := r.db.Model(&model.ReferralReward{})
	if referrerType != "" {
		q = q.Where("referrer_type = ?", referrerType)
	}
	if referrerID != "" {
		q = q.Where("referrer_id = ?", referrerID)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

// ReferralRewardExistsByLead 同一线索仅发放一次转化奖励（幂等）
func (r *Repository) ReferralRewardExistsByLead(leadID string) bool {
	var count int64
	r.db.Model(&model.ReferralReward{}).Where("lead_id = ?", leadID).Count(&count)
	return count > 0
}

func (r *Repository) UpdateReferralReward(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")
	return r.db.Model(&model.ReferralReward{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
