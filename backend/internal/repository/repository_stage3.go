package repository

import (
	"encoding/json"
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 阶段三仓储：附件 / 自动化规则 / 联系人变更日志 / 竞品情报 /
// 行业树 / 标签 / 高层互访 / 活动邀请
// ═══════════════════════════════════════════

// ── 附件（#35） ──

func (r *Repository) CreateAttachment(a *model.Attachment) {
	r.db.Create(a)
}

func (r *Repository) GetAttachments(resourceType, resourceID string) []model.Attachment {
	var out []model.Attachment
	q := r.db.Order("created_at DESC")
	if resourceType != "" {
		q = q.Where("resource_type = ?", resourceType)
	}
	if resourceID != "" {
		q = q.Where("resource_id = ?", resourceID)
	}
	q.Find(&out)
	return out
}

func (r *Repository) GetAttachment(id string) *model.Attachment {
	var a model.Attachment
	if err := r.db.Where("id = ?", id).First(&a).Error; err != nil {
		return nil
	}
	return &a
}

func (r *Repository) DeleteAttachment(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.Attachment{}).RowsAffected > 0
}

// MigrateAttachments 合并/转移时迁移附件归属
func (r *Repository) MigrateAttachments(resourceType, fromID, toID string) int64 {
	return r.db.Model(&model.Attachment{}).
		Where("resource_type = ? AND resource_id = ?", resourceType, fromID).
		Update("resource_id", toID).RowsAffected
}

// ── 自动化规则（#36） ──

func (r *Repository) loadAutomationJSON(rule *model.AutomationRule) {
	_ = json.Unmarshal([]byte(rule.ConditionJSON), &rule.Condition)
	_ = json.Unmarshal([]byte(rule.ActionJSON), &rule.Action)
}

func (r *Repository) GetAutomationRules() []model.AutomationRule {
	var rules []model.AutomationRule
	r.db.Order("priority ASC, created_at DESC").Find(&rules)
	for i := range rules {
		r.loadAutomationJSON(&rules[i])
	}
	return rules
}

func (r *Repository) GetAutomationRule(id string) *model.AutomationRule {
	var rule model.AutomationRule
	if err := r.db.Where("id = ?", id).First(&rule).Error; err != nil {
		return nil
	}
	r.loadAutomationJSON(&rule)
	return &rule
}

func (r *Repository) CreateAutomationRule(rule *model.AutomationRule) {
	rule.ConditionJSON = marshalToString(rule.Condition)
	rule.ActionJSON = marshalToString(rule.Action)
	r.db.Create(rule)
}

func (r *Repository) UpdateAutomationRule(id string, updates map[string]interface{}) bool {
	if c, ok := updates["condition"]; ok {
		updates["condition"] = marshalToString(c)
	}
	if a, ok := updates["action"]; ok {
		updates["action"] = marshalToString(a)
	}
	return r.db.Model(&model.AutomationRule{}).Where("id = ?", id).Updates(updates).RowsAffected >= 0
}

func (r *Repository) DeleteAutomationRule(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.AutomationRule{}).RowsAffected > 0
}

func (r *Repository) CreateAutomationRuleLog(l *model.AutomationRuleLog) {
	r.db.Create(l)
}

func (r *Repository) GetAutomationRuleLogs(ruleID string, limit int) []model.AutomationRuleLog {
	if limit <= 0 {
		limit = 100
	}
	var out []model.AutomationRuleLog
	q := r.db.Order("created_at DESC").Limit(limit)
	if ruleID != "" {
		q = q.Where("rule_id = ?", ruleID)
	}
	q.Find(&out)
	return out
}

// HasAutomationLogToday 幂等判断：同一规则对同一目标当日已执行过
func (r *Repository) HasAutomationLogToday(ruleID, targetID string) bool {
	today := time.Now().Format("2006-01-02")
	var count int64
	r.db.Model(&model.AutomationRuleLog{}).
		Where("rule_id = ? AND target_id = ? AND created_at >= ?", ruleID, targetID, today).
		Count(&count)
	return count > 0
}

// ── 联系人变更日志（#67-69） ──

func (r *Repository) CreateContactChangeLog(l *model.ContactChangeLog) {
	r.db.Create(l)
}

func (r *Repository) GetContactChangeLogs(customerID string, limit int) []model.ContactChangeLog {
	if limit <= 0 {
		limit = 100
	}
	var out []model.ContactChangeLog
	q := r.db.Order("created_at DESC").Limit(limit)
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Find(&out)
	return out
}

// ── 竞品情报（#77） ──

func (r *Repository) GetCompetitorIntels(competitorID string) []model.CompetitorIntel {
	var out []model.CompetitorIntel
	q := r.db.Order("created_at DESC")
	if competitorID != "" {
		q = q.Where("competitor_id = ?", competitorID)
	}
	q.Find(&out)
	return out
}

func (r *Repository) CreateCompetitorIntel(i *model.CompetitorIntel) {
	r.db.Create(i)
}

func (r *Repository) UpdateCompetitorIntel(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.CompetitorIntel{}).Where("id = ?", id).Updates(updates).RowsAffected >= 0
}

func (r *Repository) DeleteCompetitorIntel(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.CompetitorIntel{}).RowsAffected > 0
}

// CompetitorWinLossRow 对标看板聚合行
type CompetitorWinLossRow struct {
	CompetitorName string  `json:"competitorName"`
	Encounters     int     `json:"encounters"`
	Wins           int     `json:"wins"`
	Losses         int     `json:"losses"`
	WinRate        float64 `json:"winRate"`
	AvgWinRate     float64 `json:"avgWinRate"` // 商机侧记录的主观胜率均值
}

// GetCompetitorWinLossStats 基于 opportunity_competitors 聚合遭遇战胜率
func (r *Repository) GetCompetitorWinLossStats() []CompetitorWinLossRow {
	var comps []model.OpportunityCompetitor
	r.db.Find(&comps)
	type agg struct {
		encounters, wins, losses int
		winRateSum               int
	}
	m := map[string]*agg{}
	for _, c := range comps {
		if c.CompetitorName == "" {
			continue
		}
		a := m[c.CompetitorName]
		if a == nil {
			a = &agg{}
			m[c.CompetitorName] = a
		}
		a.encounters++
		a.winRateSum += c.WinRate
		if c.IsWinner {
			a.wins++
		} else if c.IsWinner == false && c.WinRate > 0 {
			a.losses++
		}
	}
	var out []CompetitorWinLossRow
	for name, a := range m {
		row := CompetitorWinLossRow{
			CompetitorName: name,
			Encounters:     a.encounters,
			Wins:           a.wins,
			Losses:         a.losses,
		}
		if a.encounters > 0 {
			row.WinRate = float64(a.wins) / float64(a.encounters) * 100
			row.AvgWinRate = float64(a.winRateSum) / float64(a.encounters)
		}
		out = append(out, row)
	}
	return out
}

// ── 行业分类树（#53） ──

func (r *Repository) GetIndustryTree() []model.IndustryNode {
	var out []model.IndustryNode
	r.db.Order("level ASC, sort ASC").Find(&out)
	return out
}

func (r *Repository) CreateIndustryNode(n *model.IndustryNode) {
	r.db.Create(n)
}

func (r *Repository) UpdateIndustryNode(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.IndustryNode{}).Where("id = ?", id).Updates(updates).RowsAffected >= 0
}

func (r *Repository) DeleteIndustryNode(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.IndustryNode{}).RowsAffected > 0
}

// RefreshIndustryCounts 按 customers.industry / industry_sub 重算节点客户数
func (r *Repository) RefreshIndustryCounts() {
	var custs []model.Customer
	r.db.Select("industry", "industry_sub").Find(&custs)
	counts := map[string]int{}
	for _, c := range custs {
		if c.Industry != "" {
			counts[c.Industry]++
		}
		if c.IndustrySub != "" {
			counts[c.IndustrySub]++
		}
	}
	var nodes []model.IndustryNode
	r.db.Find(&nodes)
	for _, n := range nodes {
		cnt := counts[n.Name]
		r.db.Model(&model.IndustryNode{}).Where("id = ?", n.ID).Update("customer_count", cnt)
	}
}

// ── 标签实体（#55） ──

func (r *Repository) GetTags(category string) []model.Tag {
	var out []model.Tag
	q := r.db.Order("use_count DESC, created_at ASC")
	if category != "" {
		q = q.Where("category = ?", category)
	}
	q.Find(&out)
	return out
}

func (r *Repository) CreateTag(t *model.Tag) {
	r.db.Create(t)
}

func (r *Repository) UpdateTag(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.Tag{}).Where("id = ?", id).Updates(updates).RowsAffected >= 0
}

func (r *Repository) DeleteTag(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.Tag{}).RowsAffected > 0
}

func (r *Repository) IncrTagUse(name string) {
	r.db.Model(&model.Tag{}).Where("name = ?", name).
		UpdateColumn("use_count", r.db.Raw("use_count + 1"))
}

// ── 高层互访（#74） ──

func (r *Repository) GetExecutiveVisits(customerID string) []model.ExecutiveVisit {
	var out []model.ExecutiveVisit
	q := r.db.Order("visit_date DESC")
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Find(&out)
	return out
}

func (r *Repository) CreateExecutiveVisit(v *model.ExecutiveVisit) {
	r.db.Create(v)
}

func (r *Repository) UpdateExecutiveVisit(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.ExecutiveVisit{}).Where("id = ?", id).Updates(updates).RowsAffected >= 0
}

func (r *Repository) DeleteExecutiveVisit(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.ExecutiveVisit{}).RowsAffected > 0
}

// ── 活动邀请（#75） ──

func (r *Repository) GetEventInvitations(customerID string) []model.EventInvitation {
	var out []model.EventInvitation
	q := r.db.Order("event_date DESC")
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Find(&out)
	return out
}

func (r *Repository) CreateEventInvitation(inv *model.EventInvitation) {
	r.db.Create(inv)
}

func (r *Repository) UpdateEventInvitation(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.EventInvitation{}).Where("id = ?", id).Updates(updates).RowsAffected >= 0
}

func (r *Repository) DeleteEventInvitation(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.EventInvitation{}).RowsAffected > 0
}

// ── 客户合并增强（#60） ──

// MigrateOpportunitiesToCustomer 将源客户的商机迁移至目标客户
func (r *Repository) MigrateOpportunitiesToCustomer(fromID, toID string) int64 {
	return r.db.Model(&model.Opportunity{}).
		Where("customer_id = ?", fromID).
		Update("customer_id", toID).RowsAffected
}

// MarkCustomerMerged 标记源客户为已合并
func (r *Repository) MarkCustomerMerged(sourceID, targetID string) {
	now := time.Now().Format("2006-01-02 15:04")
	r.db.Model(&model.Customer{}).Where("id = ?", sourceID).
		Updates(map[string]interface{}{
			"status":         "merged",
			"merged_into_id": targetID,
			"merged_at":      now,
		})
}

// ExcludeMergedCustomers 返回带活跃客户过滤的查询
func (r *Repository) ActiveCustomerCount() int64 {
	var count int64
	r.db.Model(&model.Customer{}).Where("COALESCE(status,'') <> 'merged'").Count(&count)
	return count
}
