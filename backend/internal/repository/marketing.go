package repository

import (
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 营销自动化（增量4 获客线）
// 线索获取 #1-32 / 线索培育 #33-50：活动管理、评分规则、
// 分配规则、公海配置、行为追踪、MQL/SQL、培育流程、交接单
// ═══════════════════════════════════════════

// ensureMASetup 幂等初始化营销自动化基础设施：
// 1) 创建「营销活动」「培育管理」菜单（已存在则跳过）；
// 2) 将新菜单增量授予 lead:view 矩阵角色（admin/ceo/director/sales/marketing）；
// 3) 播种 ma_config 单行配置与默认评分规则（与 schema/98_seed.sql 双源，只增不删）。
func (r *Repository) ensureMASetup() {
	// ── 1. 菜单 ──
	newMenus := []model.Menu{
		{ID: "menu-campaigns", Name: "营销活动", Path: "/campaigns", Icon: "◆", Sort: 9, Type: "menu", PermKey: "lead:view", Visible: true},
		{ID: "menu-nurture", Name: "培育管理", Path: "/nurture", Icon: "❋", Sort: 10, Type: "menu", PermKey: "lead:view", Visible: true},
	}
	existingMenus := map[string]bool{}
	for _, m := range r.GetMenus() {
		existingMenus[m.ID] = true
	}
	for _, m := range newMenus {
		if !existingMenus[m.ID] {
			if err := r.db.Create(&m).Error; err != nil {
				log.Printf("[MA] create menu %s failed: %v", m.ID, err)
			}
		}
	}

	// ── 2. 增量授权（仅追加，不回收既有菜单） ──
	grantRoleCodes := []string{"admin", "ceo", "director", "sales", "marketing"}
	for _, code := range grantRoleCodes {
		var role model.Role
		if err := r.db.Where("code = ?", code).First(&role).Error; err != nil {
			continue
		}
		var menuIDs []string
		json.Unmarshal([]byte(role.MenuIDsJSON), &menuIDs)
		has := map[string]bool{}
		for _, id := range menuIDs {
			has[id] = true
		}
		added := false
		for _, m := range newMenus {
			if !has[m.ID] {
				menuIDs = append(menuIDs, m.ID)
				added = true
			}
		}
		if added {
			r.db.Model(&model.Role{}).Where("id = ?", role.ID).
				Update("menu_ids", marshalToString(menuIDs))
		}
	}

	// ── 3. ma_config 单行 ──
	var cfgCount int64
	r.db.Model(&model.MAConfig{}).Where("id = ?", "ma-config").Count(&cfgCount)
	if cfgCount == 0 {
		cfg := model.MAConfig{
			ID: "ma-config", ClaimDailyLimit: 5, ReclaimDays: 7, ReclaimEnabled: true,
			DecayDays: 30, DecayPercent: 20, DecayEnabled: true,
			GraduateScore: 80, MQLScore: 60, HotScore: 80, WarmScore: 50,
			UpdatedAt: time.Now().Format("2006-01-02 15:04"),
		}
		if err := r.db.Create(&cfg).Error; err != nil {
			log.Printf("[MA] seed ma_config failed: %v", err)
		}
	}

	// ── 4. 默认评分规则（与 schema/98_seed.sql 同 ID，只增不删） ──
	rules := []model.LeadScoreRule{
		{ID: "lsr-attr-industry", Kind: "attribute", Name: "行业信息完整", Field: "industry", Op: "not_empty", Score: 5, IsActive: true, Sort: 1},
		{ID: "lsr-attr-scale", Kind: "attribute", Name: "规模信息完整", Field: "scale", Op: "not_empty", Score: 5, IsActive: true, Sort: 2},
		{ID: "lsr-attr-region", Kind: "attribute", Name: "地域信息完整", Field: "region", Op: "not_empty", Score: 5, IsActive: true, Sort: 3},
		{ID: "lsr-attr-demand", Kind: "attribute", Name: "有需求描述", Field: "demand", Op: "not_empty", Score: 10, IsActive: true, Sort: 4},
		{ID: "lsr-attr-validated", Kind: "attribute", Name: "已通过有效性验证", Field: "validated", Op: "eq", Value: "true", Score: 10, IsActive: true, Sort: 5},
		{ID: "lsr-beh-page-view", Kind: "behavior", Name: "浏览官网页面", Field: "page_view", Score: 5, IsActive: true, Sort: 11},
		{ID: "lsr-beh-email-open", Kind: "behavior", Name: "打开邮件", Field: "email_open", Score: 5, IsActive: true, Sort: 12},
		{ID: "lsr-beh-email-click", Kind: "behavior", Name: "点击邮件链接", Field: "email_click", Score: 10, IsActive: true, Sort: 13},
		{ID: "lsr-beh-download", Kind: "behavior", Name: "下载资料", Field: "download", Score: 10, IsActive: true, Sort: 14},
		{ID: "lsr-beh-event-attend", Kind: "behavior", Name: "参加活动", Field: "event_attend", Score: 15, IsActive: true, Sort: 15},
		{ID: "lsr-beh-pricing-view", Kind: "behavior", Name: "浏览定价页", Field: "pricing_view", Score: 15, IsActive: true, Sort: 16},
		{ID: "lsr-beh-inquiry", Kind: "behavior", Name: "主动咨询", Field: "inquiry", Score: 20, IsActive: true, Sort: 17},
	}
	for i := range rules {
		var count int64
		r.db.Model(&model.LeadScoreRule{}).Where("id = ?", rules[i].ID).Count(&count)
		if count == 0 {
			rules[i].CreatedAt = time.Now().Format("2006-01-02")
			if err := r.db.Create(&rules[i]).Error; err != nil {
				log.Printf("[MA] seed score rule %s failed: %v", rules[i].ID, err)
			}
		}
	}
	log.Println("[MA] Marketing automation setup ensured")
}

// ── MAConfig ────────────────────────────────

// GetMAConfig 读取全局配置；行缺失时返回文档默认值
func (r *Repository) GetMAConfig() model.MAConfig {
	var cfg model.MAConfig
	if err := r.db.Where("id = ?", "ma-config").First(&cfg).Error; err != nil {
		return model.MAConfig{
			ID: "ma-config", ClaimDailyLimit: 5, ReclaimDays: 7, ReclaimEnabled: true,
			DecayDays: 30, DecayPercent: 20, DecayEnabled: true,
			GraduateScore: 80, MQLScore: 60, HotScore: 80, WarmScore: 50,
		}
	}
	return cfg
}

func (r *Repository) UpdateMAConfig(updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")
	return r.db.Model(&model.MAConfig{}).Where("id = ?", "ma-config").Updates(updates).RowsAffected > 0
}

// ── Campaign ────────────────────────────────

func (r *Repository) GetCampaigns() []model.Campaign {
	var items []model.Campaign
	r.db.Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) GetCampaign(id string) *model.Campaign {
	var item model.Campaign
	if err := r.db.Where("id = ?", id).First(&item).Error; err != nil {
		return nil
	}
	return &item
}

func (r *Repository) CreateCampaign(c *model.Campaign) error {
	if c.ID == "" {
		c.ID = fmt.Sprintf("camp-%d", time.Now().UnixNano())
	}
	if c.CreatedAt == "" {
		c.CreatedAt = time.Now().Format("2006-01-02 15:04")
	}
	c.UpdatedAt = c.CreatedAt
	return r.db.Create(c).Error
}

func (r *Repository) UpdateCampaign(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")
	return r.db.Model(&model.Campaign{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteCampaign(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.Campaign{}).RowsAffected > 0
}

// ── CampaignRegistration ────────────────────

func (r *Repository) GetCampaignRegistrations(campaignID string) []model.CampaignRegistration {
	var items []model.CampaignRegistration
	r.db.Where("campaign_id = ?", campaignID).Order("created_at ASC").Find(&items)
	return items
}

func (r *Repository) CreateCampaignRegistration(reg *model.CampaignRegistration) error {
	if reg.ID == "" {
		reg.ID = fmt.Sprintf("creg-%d", time.Now().UnixNano())
	}
	if reg.CreatedAt == "" {
		reg.CreatedAt = time.Now().Format("2006-01-02 15:04")
	}
	return r.db.Create(reg).Error
}

func (r *Repository) UpdateCampaignRegistration(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.CampaignRegistration{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteCampaignRegistration(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.CampaignRegistration{}).RowsAffected > 0
}

// ── LeadScoreRule ───────────────────────────

func (r *Repository) GetLeadScoreRules() []model.LeadScoreRule {
	var items []model.LeadScoreRule
	r.db.Order("sort ASC, id ASC").Find(&items)
	return items
}

func (r *Repository) GetActiveLeadScoreRules(kind string) []model.LeadScoreRule {
	var items []model.LeadScoreRule
	q := r.db.Where("is_active = ?", true)
	if kind != "" {
		q = q.Where("kind = ?", kind)
	}
	q.Order("sort ASC, id ASC").Find(&items)
	return items
}

func (r *Repository) CreateLeadScoreRule(rule *model.LeadScoreRule) error {
	if rule.ID == "" {
		rule.ID = fmt.Sprintf("lsr-%d", time.Now().UnixNano())
	}
	if rule.CreatedAt == "" {
		rule.CreatedAt = time.Now().Format("2006-01-02")
	}
	return r.db.Create(rule).Error
}

func (r *Repository) UpdateLeadScoreRule(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.LeadScoreRule{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteLeadScoreRule(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.LeadScoreRule{}).RowsAffected > 0
}

// ── LeadAssignRule ──────────────────────────

func (r *Repository) GetLeadAssignRules(activeOnly bool) []model.LeadAssignRule {
	var items []model.LeadAssignRule
	q := r.db
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	q.Order("priority ASC, id ASC").Find(&items)
	return items
}

func (r *Repository) GetLeadAssignRule(id string) *model.LeadAssignRule {
	var item model.LeadAssignRule
	if err := r.db.Where("id = ?", id).First(&item).Error; err != nil {
		return nil
	}
	return &item
}

func (r *Repository) CreateLeadAssignRule(rule *model.LeadAssignRule) error {
	if rule.ID == "" {
		rule.ID = fmt.Sprintf("lar-%d", time.Now().UnixNano())
	}
	if rule.CreatedAt == "" {
		rule.CreatedAt = time.Now().Format("2006-01-02")
	}
	return r.db.Create(rule).Error
}

func (r *Repository) UpdateLeadAssignRule(id string, updates map[string]interface{}) bool {
	if raw, ok := updates["userIds"]; ok {
		updates["user_ids"] = marshalToString(raw)
		delete(updates, "userIds")
	}
	if raw, ok := updates["matchConfig"]; ok {
		updates["match_config"] = marshalToString(raw)
		delete(updates, "matchConfig")
	}
	return r.db.Model(&model.LeadAssignRule{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteLeadAssignRule(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.LeadAssignRule{}).RowsAffected > 0
}

// ── LeadBehavior ────────────────────────────

func (r *Repository) GetLeadBehaviors(leadID string) []model.LeadBehavior {
	var items []model.LeadBehavior
	r.db.Where("lead_id = ?", leadID).Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) CreateLeadBehavior(b *model.LeadBehavior) error {
	if b.ID == "" {
		b.ID = fmt.Sprintf("lb-%d", time.Now().UnixNano())
	}
	if b.CreatedAt == "" {
		b.CreatedAt = time.Now().Format("2006-01-02 15:04")
	}
	return r.db.Create(b).Error
}

// ── LeadScoreHistory ────────────────────────

func (r *Repository) GetLeadScoreHistory(leadID string) []model.LeadScoreHistory {
	var items []model.LeadScoreHistory
	r.db.Where("lead_id = ?", leadID).Order("created_at DESC").Limit(50).Find(&items)
	return items
}

func (r *Repository) CreateLeadScoreHistory(h *model.LeadScoreHistory) {
	if h.ID == "" {
		h.ID = fmt.Sprintf("lsh-%d", time.Now().UnixNano())
	}
	if h.CreatedAt == "" {
		h.CreatedAt = time.Now().Format("2006-01-02 15:04")
	}
	r.db.Create(h)
}

// ── NurtureFlow ─────────────────────────────

func (r *Repository) GetNurtureFlows(activeOnly bool) []model.NurtureFlow {
	var items []model.NurtureFlow
	q := r.db
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) GetNurtureFlow(id string) *model.NurtureFlow {
	var item model.NurtureFlow
	if err := r.db.Where("id = ?", id).First(&item).Error; err != nil {
		return nil
	}
	return &item
}

func (r *Repository) CreateNurtureFlow(f *model.NurtureFlow) error {
	if f.ID == "" {
		f.ID = fmt.Sprintf("nf-%d", time.Now().UnixNano())
	}
	now := time.Now().Format("2006-01-02 15:04")
	if f.CreatedAt == "" {
		f.CreatedAt = now
	}
	f.UpdatedAt = now
	if f.Steps == "" {
		f.Steps = "[]"
	}
	if f.TriggerConfig == "" {
		f.TriggerConfig = "{}"
	}
	return r.db.Create(f).Error
}

func (r *Repository) UpdateNurtureFlow(id string, updates map[string]interface{}) bool {
	if raw, ok := updates["steps"]; ok {
		updates["steps"] = marshalToString(raw)
	}
	if raw, ok := updates["triggerConfig"]; ok {
		updates["trigger_config"] = marshalToString(raw)
		delete(updates, "triggerConfig")
	}
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")
	return r.db.Model(&model.NurtureFlow{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteNurtureFlow(id string) bool {
	r.db.Where("flow_id = ?", id).Delete(&model.NurtureExecution{})
	return r.db.Where("id = ?", id).Delete(&model.NurtureFlow{}).RowsAffected > 0
}

// ── NurtureExecution ────────────────────────

func (r *Repository) GetNurtureExecutions(flowID, leadID, status string) []model.NurtureExecution {
	var items []model.NurtureExecution
	q := r.db
	if flowID != "" {
		q = q.Where("flow_id = ?", flowID)
	}
	if leadID != "" {
		q = q.Where("lead_id = ?", leadID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) GetNurtureExecution(id string) *model.NurtureExecution {
	var item model.NurtureExecution
	if err := r.db.Where("id = ?", id).First(&item).Error; err != nil {
		return nil
	}
	return &item
}

// GetActiveNurtureExecution 线索当前进行中的培育执行（同一线索同时仅一条）
func (r *Repository) GetActiveNurtureExecution(leadID string) *model.NurtureExecution {
	var item model.NurtureExecution
	if err := r.db.Where("lead_id = ? AND status = ?", leadID, "scheduled").
		Order("created_at DESC").First(&item).Error; err != nil {
		return nil
	}
	return &item
}

// GetDueNurtureExecutions 到期待执行的培育步骤（调度器用）
func (r *Repository) GetDueNurtureExecutions(now string) []model.NurtureExecution {
	var items []model.NurtureExecution
	r.db.Where("status = ? AND next_action_at != '' AND next_action_at <= ?", "scheduled", now).
		Order("next_action_at ASC").Find(&items)
	return items
}

func (r *Repository) CreateNurtureExecution(e *model.NurtureExecution) error {
	if e.ID == "" {
		e.ID = fmt.Sprintf("ne-%d", time.Now().UnixNano())
	}
	now := time.Now().Format("2006-01-02 15:04")
	if e.CreatedAt == "" {
		e.CreatedAt = now
	}
	e.UpdatedAt = now
	if e.Log == "" {
		e.Log = "[]"
	}
	return r.db.Create(e).Error
}

func (r *Repository) UpdateNurtureExecution(id string, updates map[string]interface{}) bool {
	if raw, ok := updates["log"]; ok {
		updates["log"] = marshalToString(raw)
	}
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")
	return r.db.Model(&model.NurtureExecution{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ── LeadHandoff ─────────────────────────────

func (r *Repository) GetLeadHandoffs(leadID string) []model.LeadHandoff {
	var items []model.LeadHandoff
	q := r.db
	if leadID != "" {
		q = q.Where("lead_id = ?", leadID)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) GetLeadHandoff(id string) *model.LeadHandoff {
	var item model.LeadHandoff
	if err := r.db.Where("id = ?", id).First(&item).Error; err != nil {
		return nil
	}
	return &item
}

// GetPendingHandoffForLead 线索是否有待确认交接单（幂等防护）
func (r *Repository) GetPendingHandoffForLead(leadID string) *model.LeadHandoff {
	var item model.LeadHandoff
	if err := r.db.Where("lead_id = ? AND status = ?", leadID, "pending").
		Order("created_at DESC").First(&item).Error; err != nil {
		return nil
	}
	return &item
}

func (r *Repository) CreateLeadHandoff(h *model.LeadHandoff) error {
	if h.ID == "" {
		h.ID = fmt.Sprintf("lh-%d", time.Now().UnixNano())
	}
	now := time.Now().Format("2006-01-02 15:04")
	if h.CreatedAt == "" {
		h.CreatedAt = now
	}
	h.UpdatedAt = now
	if h.Snapshot == "" {
		h.Snapshot = "{}"
	}
	return r.db.Create(h).Error
}

func (r *Repository) UpdateLeadHandoff(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")
	return r.db.Model(&model.LeadHandoff{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ── 评分/分级/资格引擎的数据访问 ─────────────

// UpdateLeadScore 更新线索评分并写入评分历史（引擎统一入口）
func (r *Repository) UpdateLeadScore(leadID string, oldScore, newScore int, reason string) {
	if newScore < 0 {
		newScore = 0
	}
	r.db.Model(&model.Lead{}).Where("id = ?", leadID).Update("score", newScore)
	if oldScore != newScore {
		r.CreateLeadScoreHistory(&model.LeadScoreHistory{
			LeadID: leadID, OldScore: oldScore, NewScore: newScore, Reason: reason,
		})
	}
}

// UpdateLeadGrade 按阈值重算分级（#33：≥hot=hot，≥warm=warm，其余 cold）
func (r *Repository) UpdateLeadGrade(leadID string, score int) string {
	cfg := r.GetMAConfig()
	grade := "cold"
	if score >= cfg.HotScore {
		grade = "hot"
	} else if score >= cfg.WarmScore {
		grade = "warm"
	}
	r.db.Model(&model.Lead{}).Where("id = ?", leadID).Update("grade", grade)
	return grade
}

// TouchLeadInteraction 刷新线索最近互动时间（跟进/行为/培育动作均调用）；
// 同时重置衰减档位与冷池标记（#48：新互动即退出冷池）
func (r *Repository) TouchLeadInteraction(leadID string) {
	r.db.Model(&model.Lead{}).Where("id = ?", leadID).
		Updates(map[string]interface{}{
			"last_interaction_at": time.Now().Format("2006-01-02 15:04"),
			"decay_level":         0,
			"is_cold":             false,
			"cold_at":             "",
		})
}

// CountUserClaimsToday 用户今日公海领取数（领取上限 #24）
func (r *Repository) CountUserClaimsToday(userID string) int64 {
	today := time.Now().Format("2006-01-02")
	var count int64
	r.db.Model(&model.Lead{}).
		Where("owner_id = ? AND claimed_at = ?", userID, today).
		Count(&count)
	return count
}

// GetAllLeadsRaw 调度器全量扫描用（不过滤行级权限）
func (r *Repository) GetAllLeadsRaw() []model.Lead {
	var leads []model.Lead
	r.db.Find(&leads)
	return leads
}

// GetLeadsBatch P2：分页批量取线索（调度器扫描用），避免每小时全表载入内存
func (r *Repository) GetLeadsBatch(offset, limit int) []model.Lead {
	var leads []model.Lead
	r.db.Order("id").Offset(offset).Limit(limit).Find(&leads)
	return leads
}

// leadFieldValue 属性规则取线索字段值
func leadFieldValue(l *model.Lead, field string) string {
	switch field {
	case "industry":
		return l.Industry
	case "scale":
		return l.Scale
	case "region":
		return l.Region
	case "demand":
		return l.Demand
	case "source_primary":
		return l.SourcePrimary
	case "source_secondary":
		return l.SourceSecondary
	case "validated":
		if l.Validated {
			return "true"
		}
		return "false"
	}
	return ""
}

// matchAttrRule 属性规则匹配：eq / contains / not_empty
func matchAttrRule(rule model.LeadScoreRule, l *model.Lead) bool {
	v := leadFieldValue(l, rule.Field)
	switch rule.Op {
	case "not_empty":
		return strings.TrimSpace(v) != ""
	case "contains":
		return rule.Value != "" && strings.Contains(v, rule.Value)
	case "eq":
		return v == rule.Value
	}
	return false
}

// ComputeLeadAttributeScore 按启用的属性规则计算属性分（#22）
func (r *Repository) ComputeLeadAttributeScore(l *model.Lead) int {
	total := 0
	for _, rule := range r.GetActiveLeadScoreRules("attribute") {
		if matchAttrRule(rule, l) {
			total += rule.Score
		}
	}
	return total
}

// BehaviorPoints 行为类型对应的加分（未配置规则则为 0）
func (r *Repository) BehaviorPoints(behaviorType string) int {
	for _, rule := range r.GetActiveLeadScoreRules("behavior") {
		if rule.Field == behaviorType {
			return rule.Score
		}
	}
	return 0
}

// ── 调度器查询 ──────────────────────────────

// ReclaimCandidates 可回收线索：已分配/跟进中且超过 N 天无互动（#31）
func (r *Repository) ReclaimCandidates(days int) []model.Lead {
	if days <= 0 {
		return nil
	}
	cutoff := time.Now().AddDate(0, 0, -days)
	var out []model.Lead
	for _, l := range r.GetAllLeadsRaw() {
		if l.Status != "assigned" && l.Status != "following" {
			continue
		}
		if l.OwnerID == "" {
			continue
		}
		base := l.LastInteractionAt
		if base == "" {
			base = l.AssignedAt
		}
		if base == "" {
			continue
		}
		if t, err := parseFlexibleTime(base); err == nil && t.Before(cutoff) {
			out = append(out, l)
		}
	}
	return out
}

// DecayCandidates 可衰减线索：有评分且超过 N 天无互动（#48）
func (r *Repository) DecayCandidates(days int) []model.Lead {
	if days <= 0 {
		return nil
	}
	cutoff := time.Now().AddDate(0, 0, -days)
	var out []model.Lead
	for _, l := range r.GetAllLeadsRaw() {
		if l.Score <= 0 || l.Status == "converted" || l.Status == "closed" {
			continue
		}
		base := l.LastInteractionAt
		if base == "" {
			base = l.CreatedAt
		}
		if base == "" {
			continue
		}
		if t, err := parseFlexibleTime(base); err == nil && t.Before(cutoff) {
			out = append(out, l)
		}
	}
	return out
}

// parseFlexibleTime 兼容 2006-01-02 与 2006-01-02 15:04 两种存储格式
func parseFlexibleTime(s string) (time.Time, error) {
	if t, err := time.Parse("2006-01-02 15:04", s); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02", s)
}

// ── 培育漏斗与 ROI 数据 ─────────────────────

// NurtureFunnelStats 培育漏斗统计（#45：线索→MQL→SQL→商机→赢单）
func (r *Repository) NurtureFunnelStats() map[string]interface{} {
	leads := r.GetAllLeadsRaw()
	total, mql, sql, converted := 0, 0, 0, 0
	gradeCount := map[string]int{"hot": 0, "warm": 0, "cold": 0}
	for _, l := range leads {
		total++
		if l.MQLStatus == "mql" {
			mql++
		}
		if l.SQLStatus == "sql" {
			sql++
		}
		if l.Status == "converted" {
			converted++
		}
		if _, ok := gradeCount[l.Grade]; ok {
			gradeCount[l.Grade]++
		}
	}

	var execs []model.NurtureExecution
	r.db.Find(&execs)
	execByStatus := map[string]int{}
	for _, e := range execs {
		execByStatus[e.Status]++
	}

	var handoffs []model.LeadHandoff
	r.db.Find(&handoffs)
	handoffByStatus := map[string]int{}
	for _, hh := range handoffs {
		handoffByStatus[hh.Status]++
	}

	// 平均培育周期（天）：创建 → 转化（仅统计已转化线索）
	var cycleDays []float64
	for _, l := range leads {
		if l.Status != "converted" || l.ConvertedAt == "" {
			continue
		}
		start, err1 := parseFlexibleTime(l.CreatedAt)
		end, err2 := parseFlexibleTime(l.ConvertedAt)
		if err1 == nil && err2 == nil && end.After(start) {
			cycleDays = append(cycleDays, end.Sub(start).Hours()/24)
		}
	}
	avgCycle := 0.0
	if len(cycleDays) > 0 {
		sum := 0.0
		for _, d := range cycleDays {
			sum += d
		}
		avgCycle = sum / float64(len(cycleDays))
	}

	// 响应时效（#30）：已响应线索的平均响应分钟数
	var respMinutes []int
	for _, l := range leads {
		if l.ResponseMinutes > 0 {
			respMinutes = append(respMinutes, l.ResponseMinutes)
		}
	}
	avgResp := 0.0
	if len(respMinutes) > 0 {
		sort.Ints(respMinutes)
		sum := 0
		for _, m := range respMinutes {
			sum += m
		}
		avgResp = float64(sum) / float64(len(respMinutes))
	}

	return map[string]interface{}{
		"totalLeads":       total,
		"mqlCount":         mql,
		"sqlCount":         sql,
		"convertedCount":   converted,
		"gradeDistribution": gradeCount,
		"executions":       execByStatus,
		"handoffs":         handoffByStatus,
		"avgCycleDays":     round1(avgCycle),
		"avgResponseMinutes": round1(avgResp),
	}
}

func round1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}

// CampaignCostBySource 按活动类型归集成本（渠道 ROI/CAC 用，#29）
func (r *Repository) CampaignCostBySource() map[string]float64 {
	var campaigns []model.Campaign
	r.db.Where("status != ?", "cancelled").Find(&campaigns)
	cost := map[string]float64{}
	for _, cp := range campaigns {
		// 活动类型映射到线索二级来源口径
		src := cp.Type
		switch cp.Type {
		case "webinar":
			src = "webinar"
		case "exhibition":
			src = "exhibition"
		case "salon":
			src = "salon"
		case "content":
			src = "content"
		case "ad":
			src = "ad"
		case "outbound":
			src = "outbound"
		}
		cost[src] += cp.Cost
	}
	return cost
}

// ResponseSweepCandidates #30 响应时效候选：已分配、未首响、有精确分配时间的线索
func (r *Repository) ResponseSweepCandidates() []model.Lead {
	var out []model.Lead
	for _, l := range r.GetAllLeadsRaw() {
		if l.Status != "assigned" || l.OwnerID == "" {
			continue
		}
		if l.FirstResponseAt != "" || l.AssignedAtTime == "" {
			continue
		}
		out = append(out, l)
	}
	return out
}

// MergeLead #31 线索合并：source 并入 target（跟进记录前插合并），source 置 closed/duplicate
func (r *Repository) MergeLead(sourceID, targetID string) bool {
	source := r.GetLead(sourceID)
	target := r.GetLead(targetID)
	if source == nil || target == nil {
		return false
	}
	merged := append([]model.LeadFollowUp{}, source.FollowUps...)
	merged = append(merged, target.FollowUps...)
	now := time.Now().Format("2006-01-02 15:04")
	if err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Lead{}).Where("id = ?", targetID).
			Update("follow_ups", marshalToString(merged)).Error; err != nil {
			return err
		}
		return tx.Model(&model.Lead{}).Where("id = ?", sourceID).
			Updates(map[string]interface{}{
				"status":          "closed",
				"close_reason":    "重复合并至 " + target.CompanyName,
				"cleaning_status": "duplicate",
				"updated_at":      now,
			}).Error
	}); err != nil {
		return false
	}
	return true
}
