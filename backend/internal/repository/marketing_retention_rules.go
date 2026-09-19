package repository

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"ltcmate/internal/model"
)

// 跟进来自 date DESC 的关系查询；同时兼容调用方传入未排序的历史记录。
func latestFollowUpDate(followUps []model.FollowUp) string {
	latest := ""
	for _, fu := range followUps {
		if fu.Date > latest {
			latest = fu.Date
		}
	}
	return latest
}

func leadAssignmentUpdates(ownerID, ownerName string, now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"owner_id": ownerID, "owner": ownerName, "status": "assigned",
		"assigned_at": now.Format("2006-01-02"), "assigned_at_time": now.Format("2006-01-02 15:04"),
		"last_interaction_at": now.Format("2006-01-02 15:04"), "first_response_at": "", "response_minutes": 0,
		"response_reminded_level": 0, "decay_level": 0, "is_cold": false, "cold_at": "",
	}
}

// EnsureAutomaticRenewal 按原合同查重（包含人工创建），创建成功后才原子写入调度幂等标记。
func (r *Repository) EnsureAutomaticRenewal(renewal *model.RenewalOpportunity) (bool, error) {
	created := false
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var contract model.Contract
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&contract, "id = ?", renewal.OriginalContractID).Error; err != nil {
			return err
		}
		if contract.RenewalOppCreated {
			return nil
		}
		var count int64
		if err := tx.Model(&model.RenewalOpportunity{}).Where("original_contract_id = ?", contract.ID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			r.WithTx(tx).CreateRenewalOpportunity(renewal)
			// 旧接口无 error 返回值，必须验证记录已落库；失败不置幂等标记。
			var saved model.RenewalOpportunity
			if err := tx.First(&saved, "id = ?", renewal.ID).Error; err != nil {
				return err
			}
			created = true
		}
		return tx.Model(&model.Contract{}).Where("id = ?", contract.ID).Update("renewal_opp_created", true).Error
	})
	return created && err == nil, err
}

func boundedLeadScore(score int) int { return max(0, min(100, score)) }

// LeadBehaviorScore 重算时同日同类型只保留一次计分；兼容频控上线前的重复行为。
func LeadBehaviorScore(behaviors []model.LeadBehavior) int {
	daily := map[string]int{}
	for _, b := range behaviors {
		day := b.CreatedAt
		if len(day) >= 10 {
			day = day[:10]
		}
		key := day + "/" + b.Type
		if old, ok := daily[key]; !ok || b.Points > old {
			daily[key] = b.Points
		}
	}
	score := 0
	for _, points := range daily {
		score += points
	}
	return score
}

// RecordScoredLeadBehavior 在同一线索行锁下持久化行为、频控、评分与历史，避免并发重复加分。
func (r *Repository) RecordScoredLeadBehavior(b *model.LeadBehavior) (int, error) {
	score := 0
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var lead model.Lead
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&lead, "id = ?", b.LeadID).Error; err != nil {
			return err
		}
		if lead.Status == "closed" || lead.Status == "converted" {
			return fmt.Errorf("线索已关闭或转化")
		}
		repo := r.WithTx(tx)
		if err := repo.CreateLeadBehavior(b); err != nil {
			return err
		}
		score = boundedLeadScore(lead.Score + b.Points)
		if err := tx.Model(&model.Lead{}).Where("id = ?", lead.ID).Updates(map[string]interface{}{
			"score": score, "last_interaction_at": time.Now().Format("2006-01-02 15:04"), "decay_level": 0, "is_cold": false, "cold_at": "",
		}).Error; err != nil {
			return err
		}
		if score != lead.Score {
			return tx.Create(&model.LeadScoreHistory{ID: fmt.Sprintf("lsh-%d", time.Now().UnixNano()), LeadID: lead.ID, OldScore: lead.Score, NewScore: score, Reason: "行为加分: " + b.Type, CreatedAt: b.CreatedAt}).Error
		}
		return nil
	})
	return score, err
}

// mergeLeadFields 保留主记录身份/归属，只补全空画像，不把同一客户的评分相加以免刷高资格。
func mergeLeadFields(source, target *model.Lead) map[string]interface{} {
	updates := map[string]interface{}{}
	fields := []struct{ column, from, to string }{
		{"company_name", source.CompanyName, target.CompanyName}, {"contact_name", source.ContactName, target.ContactName},
		{"phone", source.Phone, target.Phone}, {"email", source.Email, target.Email}, {"industry", source.Industry, target.Industry},
		{"scale", source.Scale, target.Scale}, {"region", source.Region, target.Region}, {"demand", source.Demand, target.Demand},
		{"source_primary", source.SourcePrimary, target.SourcePrimary}, {"source_secondary", source.SourceSecondary, target.SourceSecondary},
		{"source_activity", source.SourceActivity, target.SourceActivity}, {"utm_source", source.UTMSource, target.UTMSource},
		{"utm_medium", source.UTMMedium, target.UTMMedium}, {"utm_campaign", source.UTMCampaign, target.UTMCampaign},
		{"next_follow_up", source.NextFollowUp, target.NextFollowUp},
	}
	for _, f := range fields {
		if strings.TrimSpace(f.to) == "" && strings.TrimSpace(f.from) != "" {
			updates[f.column] = f.from
		}
	}
	// 跟进按 ID 去重并统一降序，避免重复合并放大跟进数量。
	followUps := append([]model.LeadFollowUp{}, target.FollowUps...)
	seen := map[string]bool{}
	for _, fu := range followUps {
		if fu.ID != "" {
			seen[fu.ID] = true
		}
	}
	for _, fu := range source.FollowUps {
		if fu.ID == "" || !seen[fu.ID] {
			followUps = append(followUps, fu)
			seen[fu.ID] = true
		}
	}
	sort.SliceStable(followUps, func(i, j int) bool { return followUps[i].Date > followUps[j].Date })
	updates["follow_ups"] = marshalToString(followUps)
	tags := append([]string{}, target.Tags...)
	tagSet := map[string]bool{}
	for _, tag := range tags {
		tagSet[tag] = true
	}
	for _, tag := range source.Tags {
		if !tagSet[tag] {
			tags = append(tags, tag)
			tagSet[tag] = true
		}
	}
	updates["tags"] = marshalToString(tags)
	bant := map[string]string{}
	for k, v := range source.Bant {
		bant[k] = v
	}
	for k, v := range target.Bant {
		if v != "" {
			bant[k] = v
		}
	}
	updates["bant"] = marshalToString(bant)
	updates["score"] = boundedLeadScore(max(source.Score, target.Score))
	return updates
}

// mergeLeadReferences 覆盖当前模型中所有显式线索外键；迁移失败必须让整个合并回滚。
var mergeLeadReferences = []struct{ table, column string }{
	{"lead_behaviors", "lead_id"}, {"lead_score_history", "lead_id"}, {"nurture_executions", "lead_id"},
	{"lead_handoffs", "lead_id"}, {"campaign_registrations", "imported_lead_id"}, {"opportunities", "source_lead_id"},
	{"message_deliveries", "lead_id"}, {"referral_rewards", "lead_id"}, {"call_records", "lead_id"}, {"edm_open_logs", "lead_id"},
	{"directory_entries", "converted_lead_id"}, {"content_downloads", "converted_lead_id"},
	{"competitor_customers", "converted_lead_id"}, {"landing_submissions", "converted_lead_id"},
}

func (r *Repository) mergeLeadTransaction(sourceID, targetID string) error {
	if sourceID == "" || targetID == "" || sourceID == targetID {
		return fmt.Errorf("不能合并自身或空线索")
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 固定加锁顺序防止 A→B / B→A 并发死锁；闭合源记录后禁止再次作为目标，避免循环。
		var leads []model.Lead
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id IN ?", []string{sourceID, targetID}).Order("id").Find(&leads).Error; err != nil {
			return err
		}
		if len(leads) != 2 {
			return fmt.Errorf("线索不存在")
		}
		var source, target *model.Lead
		for i := range leads {
			r.loadLeadJSON(&leads[i])
			if leads[i].ID == sourceID {
				source = &leads[i]
			} else {
				target = &leads[i]
			}
		}
		if source.Status == "converted" || source.Status == "closed" || target.Status == "closed" || source.CleaningStatus == "duplicate" || target.CleaningStatus == "duplicate" {
			return fmt.Errorf("不能合并已转化来源或已关闭/合并记录")
		}
		// 没有业务依据替用户选择正在运行的流程或待交接归属，冲突时原子拒绝。
		for _, spec := range []struct {
			model  interface{}
			status string
		}{{&model.NurtureExecution{}, "scheduled"}, {&model.LeadHandoff{}, "pending"}} {
			var count int64
			if err := tx.Model(spec.model).Where("lead_id IN ? AND status = ?", []string{sourceID, targetID}, spec.status).Count(&count).Error; err != nil {
				return err
			}
			if count > 1 {
				return fmt.Errorf("存在冲突的进行中培育或待确认交接，请先处理")
			}
		}
		updates := mergeLeadFields(source, target)
		now := time.Now().Format("2006-01-02 15:04")
		updates["updated_at"] = now
		score := updates["score"].(int)
		cfg := r.WithTx(tx).GetMAConfig()
		grade := "cold"
		if score >= cfg.HotScore {
			grade = "hot"
		} else if score >= cfg.WarmScore {
			grade = "warm"
		}
		updates["grade"] = grade
		if err := tx.Model(&model.Lead{}).Where("id = ?", targetID).Updates(updates).Error; err != nil {
			return err
		}
		for _, ref := range mergeLeadReferences {
			if err := tx.Table(ref.table).Where(ref.column+" = ?", sourceID).Update(ref.column, targetID).Error; err != nil {
				return err
			}
		}
		// 消息既可通过 lead_id 关联，也可作为 lead 资源关联。
		if err := tx.Model(&model.MessageDelivery{}).Where("resource_type = ? AND resource_id = ?", "lead", sourceID).Update("resource_id", targetID).Error; err != nil {
			return err
		}
		if score != target.Score {
			if err := tx.Create(&model.LeadScoreHistory{ID: fmt.Sprintf("lsh-%d", time.Now().UnixNano()), LeadID: targetID, OldScore: target.Score, NewScore: score, Reason: "合并线索 " + sourceID, CreatedAt: now}).Error; err != nil {
				return err
			}
		}
		// 原表没有 merged_into_id，持久化审计备注，不借用客户/商机字段伪造关联。
		marker, _ := json.Marshal(map[string]string{"mergedIntoLeadId": targetID})
		return tx.Model(&model.Lead{}).Where("id = ?", sourceID).Updates(map[string]interface{}{
			"status": "closed", "close_reason": "重复合并至 " + targetID, "cleaning_status": "duplicate", "cleaning_notes": string(marker), "updated_at": now,
		}).Error
	})
}
