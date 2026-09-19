package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"

	"ltcmate/internal/model"
	"ltcmate/internal/msggw"
)

// ═══════════════════════════════════════════
// 增量6：阶段12 获客闭环
// 消息网关/送达追踪/A-B测试/赢回计划/活动ROI/生命周期统计/NPS 趋势
// ═══════════════════════════════════════════

// ErrChannelDisabled 渠道未配置或未启用（调用方应降级为站内通知）
var ErrChannelDisabled = errors.New("message channel disabled")

// ── 消息渠道（网关基座）──

func (r *Repository) GetMessageChannels() []model.MessageChannel {
	var items []model.MessageChannel
	r.db.Order("channel").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].ConfigJSON), &items[i].Config)
	}
	return items
}

func (r *Repository) GetMessageChannel(channel string) (model.MessageChannel, bool) {
	var ch model.MessageChannel
	if r.db.First(&ch, "channel = ?", channel).Error != nil {
		return ch, false
	}
	json.Unmarshal([]byte(ch.ConfigJSON), &ch.Config)
	return ch, true
}

// UpsertMessageChannel 按 channel 幂等写入配置
func (r *Repository) UpsertMessageChannel(ch *model.MessageChannel) {
	if len(ch.Config) > 0 {
		b, _ := json.Marshal(ch.Config)
		ch.ConfigJSON = string(b)
	}
	now := time.Now().Format(time.RFC3339)
	var existing model.MessageChannel
	err := r.db.First(&existing, "channel = ?", ch.Channel).Error
	if err != nil {
		if ch.ID == "" {
			ch.ID = fmt.Sprintf("msgch-%d", time.Now().UnixNano())
		}
		if ch.CreatedAt == "" {
			ch.CreatedAt = now
		}
		if ch.UpdatedAt == "" {
			ch.UpdatedAt = now
		}
		r.db.Create(ch)
		return
	}
	updates := map[string]interface{}{"provider": ch.Provider, "enabled": ch.Enabled, "updated_at": now}
	if ch.ConfigJSON != "" {
		updates["config"] = ch.ConfigJSON
	}
	if ch.Remark != "" {
		updates["remark"] = ch.Remark
	}
	r.db.Model(&model.MessageChannel{}).Where("id = ?", existing.ID).Updates(updates)
	ch.ID = existing.ID
}

// ── 消息发送（网关接线核心）──

// SendMessage 经渠道网关发送并记录送达。渠道未配置/未启用返回 ErrChannelDisabled（不记录）。
func (r *Repository) SendMessage(channel, to, subject, content, resourceType, resourceID, leadID, abTestID, abVariant string) (model.MessageDelivery, error) {
	ch, ok := r.GetMessageChannel(channel)
	if !ok || !ch.Enabled {
		return model.MessageDelivery{}, ErrChannelDisabled
	}
	now := time.Now().Format(time.RFC3339)
	d := model.MessageDelivery{
		ID:           fmt.Sprintf("msgd-%d", time.Now().UnixNano()),
		Channel:      channel,
		Provider:     ch.Provider,
		ToAddr:       to,
		Subject:      subject,
		Content:      content,
		Status:       "pending",
		ResourceType: resourceType,
		ResourceID:   resourceID,
		LeadID:       leadID,
		AbTestID:     abTestID,
		AbVariant:    abVariant,
		CreatedAt:    now,
	}
	r.db.Create(&d)

	res, err := msggw.NewSender(ch.Provider).Send(msggw.Message{
		Channel: channel, To: to, Subject: subject, Content: content,
	})
	if err != nil {
		r.db.Model(&model.MessageDelivery{}).Where("id = ?", d.ID).Updates(map[string]interface{}{
			"status": "failed", "error": err.Error(),
		})
		d.Status = "failed"
		d.Error = err.Error()
		return d, err
	}
	status := "sent"
	if res.Delivered {
		status = "delivered"
	}
	r.db.Model(&model.MessageDelivery{}).Where("id = ?", d.ID).Updates(map[string]interface{}{
		"status": status, "sent_at": res.SentAt.Format(time.RFC3339),
	})
	d.Status = status
	d.SentAt = res.SentAt.Format(time.RFC3339)
	return d, nil
}

func (r *Repository) GetMessageDeliveries(channel, status, leadID string, limit int) []model.MessageDelivery {
	var items []model.MessageDelivery
	q := r.db
	if channel != "" {
		q = q.Where("channel = ?", channel)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if leadID != "" {
		q = q.Where("lead_id = ?", leadID)
	}
	if limit <= 0 {
		limit = 100
	}
	q.Order("created_at DESC").Limit(limit).Find(&items)
	return items
}

// DeliveryStats 触达统计：按状态/渠道计数
func (r *Repository) DeliveryStats() map[string]interface{} {
	base := func() *gorm.DB { return r.db.Model(&model.MessageDelivery{}) }
	stats := map[string]interface{}{}
	var total, delivered, failed int64
	base().Count(&total)
	base().Where("status = ?", "delivered").Count(&delivered)
	base().Where("status = ?", "failed").Count(&failed)
	stats["total"] = total
	stats["delivered"] = delivered
	stats["failed"] = failed
	type kv struct {
		K string `json:"k"`
		V int64  `json:"v"`
	}
	var byChannel, byStatus []kv
	base().Select("COALESCE(channel,'') AS k, COUNT(*) AS v").Group("COALESCE(channel,'')").Find(&byChannel)
	base().Select("COALESCE(status,'') AS k, COUNT(*) AS v").Group("COALESCE(status,'')").Find(&byStatus)
	stats["byChannel"] = byChannel
	stats["byStatus"] = byStatus
	return stats
}

// ── A/B 测试（#50）──

func (r *Repository) GetABTests() []model.ABTest {
	var items []model.ABTest
	r.db.Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) GetABTest(id string) (model.ABTest, bool) {
	var t model.ABTest
	if r.db.First(&t, "id = ?", id).Error != nil {
		return t, false
	}
	return t, true
}

func (r *Repository) CreateABTest(t *model.ABTest) {
	if t.ID == "" {
		t.ID = fmt.Sprintf("abt-%d", time.Now().UnixNano())
	}
	if t.Status == "" {
		t.Status = "running"
	}
	if t.SplitPct <= 0 || t.SplitPct > 100 {
		t.SplitPct = 50
	}
	now := time.Now().Format(time.RFC3339)
	if t.CreatedAt == "" {
		t.CreatedAt = now
	}
	if t.UpdatedAt == "" {
		t.UpdatedAt = now
	}
	r.db.Create(t)
}

func (r *Repository) UpdateABTest(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ABTest{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteABTest(id string) bool {
	return r.db.Delete(&model.ABTest{}, "id = ?", id).RowsAffected > 0
}

// PickABVariant 按 split_pct 随机分组
func PickABVariant(splitPct int) string {
	if time.Now().UnixNano()%100 < int64(splitPct) {
		return "a"
	}
	return "b"
}

// ABTestStats 实验效果：分组送达计数
func (r *Repository) ABTestStats(id string) map[string]interface{} {
	stats := map[string]interface{}{}
	type kv struct {
		K string `json:"k"`
		V int64  `json:"v"`
	}
	var byVariant []kv
	r.db.Model(&model.MessageDelivery{}).
		Select("COALESCE(ab_variant,'') AS k, COUNT(*) AS v").
		Where("ab_test_id = ?", id).Group("COALESCE(ab_variant,'')").Find(&byVariant)
	stats["byVariant"] = byVariant
	var deliveredA, deliveredB int64
	r.db.Model(&model.MessageDelivery{}).Where("ab_test_id = ? AND ab_variant = 'a' AND status = 'delivered'", id).Count(&deliveredA)
	r.db.Model(&model.MessageDelivery{}).Where("ab_test_id = ? AND ab_variant = 'b' AND status = 'delivered'", id).Count(&deliveredB)
	stats["deliveredA"] = deliveredA
	stats["deliveredB"] = deliveredB
	return stats
}

// ── 客户赢回计划（RENEW-03 #490）──

func (r *Repository) GetWinbackPlans(customerID string) []model.WinbackPlan {
	var items []model.WinbackPlan
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) CreateWinbackPlan(p *model.WinbackPlan) {
	if p.ID == "" {
		p.ID = fmt.Sprintf("wbp-%d", time.Now().UnixNano())
	}
	if p.Status == "" {
		p.Status = "open"
	}
	now := time.Now().Format(time.RFC3339)
	if p.CreatedAt == "" {
		p.CreatedAt = now
	}
	if p.UpdatedAt == "" {
		p.UpdatedAt = now
	}
	r.db.Create(p)
}

func (r *Repository) UpdateWinbackPlan(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.WinbackPlan{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteWinbackPlan(id string) bool {
	return r.db.Delete(&model.WinbackPlan{}, "id = ?", id).RowsAffected > 0
}

// HasOpenWinbackPlan 客户是否存在未完结赢回计划（调度器幂等）
func (r *Repository) HasOpenWinbackPlan(customerID string) bool {
	var cnt int64
	r.db.Model(&model.WinbackPlan{}).
		Where("customer_id = ? AND status IN ?", customerID, []string{"open", "in_progress"}).
		Count(&cnt)
	return cnt > 0
}

// ── 活动 ROI（LEAD-06）──

// CampaignROI 活动级 ROI：报名/签到/导入/转化/赢单金额/成本/CAC/ROI%
func (r *Repository) CampaignROI(campaignID string) map[string]interface{} {
	stats := map[string]interface{}{}
	camp := r.GetCampaign(campaignID)
	if camp == nil {
		return stats
	}
	base := func() *gorm.DB { return r.db.Model(&model.CampaignRegistration{}).Where("campaign_id = ?", campaignID) }
	var regs, checkins, imported int64
	base().Count(&regs)
	base().Where("attended = ?", true).Count(&checkins)
	base().Where("imported_lead_id <> ''").Count(&imported)
	stats["registrations"] = regs
	stats["checkins"] = checkins
	stats["importedLeads"] = imported
	stats["targetLeads"] = camp.TargetLeads
	stats["cost"] = camp.Cost
	stats["budget"] = camp.Budget

	// 导入线索的转化与赢单
	var importedIDs []string
	r.db.Model(&model.CampaignRegistration{}).
		Where("campaign_id = ? AND imported_lead_id <> ''", campaignID).
		Pluck("imported_lead_id", &importedIDs)
	converted := 0
	custIDs := []string{}
	if len(importedIDs) > 0 {
		var leads []model.Lead
		r.db.Where("id IN ?", importedIDs).Find(&leads)
		for _, l := range leads {
			if l.Status == "converted" && l.ConvertedCustID != "" {
				converted++
				custIDs = append(custIDs, l.ConvertedCustID)
			}
		}
	}
	stats["convertedLeads"] = converted
	wonAmount := 0.0
	if len(custIDs) > 0 {
		if err := r.db.Model(&model.Opportunity{}).
			Where("customer_id IN ? AND stage = ?", custIDs, "closed_won").
			Select("COALESCE(SUM(amount),0)").Scan(&wonAmount).Error; err != nil {
			log.Printf("[MA] campaign ROI %s: %v", campaignID, err)
			stats["error"] = "活动赢单金额统计失败"
			stats["wonAmount"], stats["roiPct"] = nil, nil
			return stats
		}
	}
	stats["wonAmount"] = wonAmount
	cac := 0.0
	if imported > 0 {
		cac = camp.Cost / float64(imported)
	}
	stats["cac"] = cac
	roi := 0.0
	if camp.Cost > 0 {
		roi = (wonAmount - camp.Cost) / camp.Cost * 100
	}
	stats["roiPct"] = fmt.Sprintf("%.1f", roi)
	return stats
}

// ── 生命周期统计与 NPS 趋势（RENEW-03）──

// RecalcLifecycleWinback 重算客户生命周期阶段；
// 返回新阶段与是否发生"赢回转变"（lost/decline → 非衰退阶段）
func (r *Repository) RecalcLifecycleWinback(cust *model.Customer) (string, bool) {
	old := cust.LifecycleStage
	newStage := r.recalcLifecycleStage(cust)
	if (old == "lost" || old == "decline") && newStage != old &&
		newStage != "lost" && newStage != "decline" {
		return newStage, true
	}
	return newStage, false
}

// LifecycleStats 生命周期阶段分布 + 流失风险 + 赢回进展
func (r *Repository) LifecycleStats() map[string]interface{} {
	stats := map[string]interface{}{}
	type kv struct {
		K string `json:"k"`
		V int64  `json:"v"`
	}
	var byStage, byRisk []kv
	r.db.Model(&model.Customer{}).Select("COALESCE(NULLIF(lifecycle_stage,''),'none') AS k, COUNT(*) AS v").Group("COALESCE(NULLIF(lifecycle_stage,''),'none')").Find(&byStage)
	r.db.Model(&model.Customer{}).Select("COALESCE(churn_risk,'none') AS k, COUNT(*) AS v").Group("COALESCE(churn_risk,'none')").Find(&byRisk)
	stats["byStage"] = byStage
	stats["byChurnRisk"] = byRisk
	var winbackOpen, winbackWon int64
	r.db.Model(&model.WinbackPlan{}).Where("status IN ?", []string{"open", "in_progress"}).Count(&winbackOpen)
	r.db.Model(&model.WinbackPlan{}).Where("status = ?", "won").Count(&winbackWon)
	stats["winbackOpen"] = winbackOpen
	stats["winbackWon"] = winbackWon
	return stats
}

// NPSTrend 按调研周期聚合 NPS 均值（#491 跟踪看板）
func (r *Repository) NPSTrend() []map[string]interface{} {
	type row struct {
		Period string  `json:"period"`
		AvgNPS float64 `json:"avgNps"`
		Cnt    int64   `json:"cnt"`
	}
	rows := []row{}
	r.db.Model(&model.CustomerSatisfactionSurvey{}).
		Select("COALESCE(survey_period,'') AS period, AVG(nps_score) AS avg_nps, COUNT(*) AS cnt").
		Where("nps_score IS NOT NULL AND COALESCE(survey_period,'') <> ''").
		Group("COALESCE(survey_period,'')").Order("COALESCE(survey_period,'')").Find(&rows)
	out := []map[string]interface{}{}
	for _, x := range rows {
		out = append(out, map[string]interface{}{"period": x.Period, "avgNps": x.AvgNPS, "cnt": x.Cnt})
	}
	return out
}
