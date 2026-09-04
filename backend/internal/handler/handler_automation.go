package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 自动化规则包（#36）：规则 CRUD + 定时扫描执行
// 触发类型：opportunity_key_amount / opportunity_bant_low / no_follow_remind /
//          care_remind / owner_change_approval / resign_transfer
// 幂等：automation_rule_logs 按（规则+目标+当日）去重
// ═══════════════════════════════════════════

// ── 规则 CRUD ──

func (h *Handler) GetAutomationRules(c *gin.Context) {
	response.OK(c, h.repo.GetAutomationRules())
}

func (h *Handler) CreateAutomationRule(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var rule model.AutomationRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if rule.Name == "" || rule.TriggerType == "" {
		response.Fail(c, http.StatusBadRequest, "name 与 triggerType 必填")
		return
	}
	rule.ID = fmt.Sprintf("auto-rule-%d", time.Now().UnixNano())
	rule.CreatedBy = user.ID
	rule.CreatedAt = time.Now().Format(time.RFC3339)
	h.repo.CreateAutomationRule(&rule)
	response.Created(c, rule)
}

func (h *Handler) UpdateAutomationRule(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	delete(updates, "id")
	delete(updates, "fireCount")
	h.repo.UpdateAutomationRule(c.Param("id"), updates)
	response.OK(c, gin.H{"updated": true})
}

func (h *Handler) DeleteAutomationRule(c *gin.Context) {
	h.repo.DeleteAutomationRule(c.Param("id"))
	response.OK(c, gin.H{"deleted": true})
}

func (h *Handler) GetAutomationRuleLogs(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	response.OK(c, h.repo.GetAutomationRuleLogs(c.Query("ruleId"), limit))
}

// RunAutomationNow POST /automation-rules/run（管理端手动触发）
func (h *Handler) RunAutomationNow(c *gin.Context) {
	fired := h.RunAutomationSweep()
	response.OK(c, gin.H{"fired": fired})
}

// ── 扫描执行 ──

// RunAutomationSweep 执行全部启用的自动化规则，返回触发动作数
func (h *Handler) RunAutomationSweep() int {
	fired := 0
	for _, rule := range h.repo.GetAutomationRules() {
		if !rule.IsActive {
			continue
		}
		n := 0
		switch rule.TriggerType {
		case "opportunity_key_amount":
			n = h.fireKeyAmountRule(&rule)
		case "opportunity_bant_low":
			n = h.fireBantLowRule(&rule)
		case "no_follow_remind":
			n = h.fireNoFollowRule(&rule)
		case "care_remind":
			n = h.fireCareRemindRule(&rule)
		case "resign_transfer":
			n = h.fireResignTransferRule(&rule)
		}
		if n > 0 {
			h.repo.UpdateAutomationRule(rule.ID, map[string]interface{}{
				"fire_count":  rule.FireCount + n,
				"last_run_at": time.Now().Format("2006-01-02 15:04"),
				"last_result": fmt.Sprintf("触发 %d 个动作", n),
			})
			fired += n
		}
	}
	return fired
}

func condFloat(rule *model.AutomationRule, key string, def float64) float64 {
	if rule.Condition == nil {
		return def
	}
	if v, ok := rule.Condition[key].(float64); ok {
		return v
	}
	return def
}

func (h *Handler) fireAutomation(rule *model.AutomationRule, targetType, targetID, targetName, action, result, ownerName string) {
	h.repo.CreateAutomationRuleLog(&model.AutomationRuleLog{
		ID:         fmt.Sprintf("alog-%d", time.Now().UnixNano()),
		RuleID:     rule.ID,
		RuleName:   rule.Name,
		TargetType: targetType,
		TargetID:   targetID,
		TargetName: targetName,
		Action:     action,
		Result:     result,
		OwnerName:  ownerName,
		CreatedAt:  time.Now().Format(time.RFC3339),
	})
}

// 规则 1：大额商机标重点
func (h *Handler) fireKeyAmountRule(rule *model.AutomationRule) int {
	minAmount := int(condFloat(rule, "min_amount", 1000000))
	count := 0
	for _, opp := range h.repo.GetOpportunities(repository.AllScope()) {
		if opp.CloseType != "" || opp.IsKeyOpp || opp.Amount < minAmount {
			continue
		}
		if h.repo.HasAutomationLogToday(rule.ID, opp.ID) {
			continue
		}
		h.repo.UpdateOpportunity(opp.ID, map[string]interface{}{"is_key_opp": true})
		if opp.OwnerID != "" {
			h.notifyUser(opp.OwnerID, "opportunity", "P2", "商机已自动标为重点",
				fmt.Sprintf("商机「%s」金额 %d 万达到大额标准，已标为重点商机，请提升跟进优先级", opp.Name, opp.Amount/10000),
				"/opportunities/"+opp.ID, opp.ID, "opportunity")
		}
		h.fireAutomation(rule, "opportunity", opp.ID, opp.Name, "mark_key", "标为重点商机", opp.Owner)
		count++
	}
	return count
}

// 规则 2：BANT 低分降级提醒
func (h *Handler) fireBantLowRule(rule *model.AutomationRule) int {
	maxScore := int(condFloat(rule, "max_score", 12))
	count := 0
	for _, opp := range h.repo.GetOpportunities(repository.AllScope()) {
		if opp.CloseType != "" {
			continue
		}
		bant := h.repo.GetBANTAssessment(opp.ID)
		if bant == nil || bant.TotalScore >= maxScore {
			continue
		}
		if h.repo.HasAutomationLogToday(rule.ID, opp.ID) {
			continue
		}
		h.repo.UpdateOpportunity(opp.ID, map[string]interface{}{"value_rating": "C"})
		if opp.OwnerID != "" {
			h.notifyUser(opp.OwnerID, "opportunity", "P3", "BANT 评分偏低",
				fmt.Sprintf("商机「%s」BANT 评分 %d 分（阈值 %d），建议降级处理或补充资格化动作", opp.Name, bant.TotalScore, maxScore),
				"/opportunities/"+opp.ID, opp.ID, "opportunity")
		}
		h.fireAutomation(rule, "opportunity", opp.ID, opp.Name, "downgrade",
			fmt.Sprintf("BANT %d 分，标记低价值并提醒", bant.TotalScore), opp.Owner)
		count++
	}
	return count
}

// 规则 3：客户未跟进提醒（7 天提醒负责人，14 天升级管理者）
func (h *Handler) fireNoFollowRule(rule *model.AutomationRule) int {
	warnDays := int(condFloat(rule, "warn_days", 7))
	escalateDays := int(condFloat(rule, "escalate_days", 14))
	count := 0
	for _, cust := range h.repo.GetCustomers(repository.AllScope()) {
		if cust.Status == "merged" || cust.OwnerID == "" {
			continue
		}
		last := lastCustomerActivityDate(&cust)
		if last.IsZero() {
			continue
		}
		days := int(time.Since(last).Hours() / 24)
		if days < warnDays || h.repo.HasAutomationLogToday(rule.ID, cust.ID) {
			continue
		}
		if days >= escalateDays {
			h.notifyDirectors("customer", "P1", "客户长期未跟进（升级）",
				fmt.Sprintf("客户「%s」已 %d 天无跟进记录，负责人 %s，请关注", cust.Name, days, cust.Owner),
				"/customers/"+cust.ID, cust.ID, "customer")
			h.fireAutomation(rule, "customer", cust.ID, cust.Name, "escalate",
				fmt.Sprintf("%d 天未跟进，升级提醒管理者", days), cust.Owner)
		} else {
			h.notifyUser(cust.OwnerID, "customer", "P2", "客户未跟进提醒",
				fmt.Sprintf("客户「%s」已 %d 天无跟进记录，请尽快跟进", cust.Name, days),
				"/customers/"+cust.ID, cust.ID, "customer")
			h.fireAutomation(rule, "customer", cust.ID, cust.Name, "remind",
				fmt.Sprintf("%d 天未跟进，提醒负责人", days), cust.Owner)
		}
		count++
	}
	return count
}

// 规则 4：重点客户关怀提醒（超 N 天无拜访/关怀）
func (h *Handler) fireCareRemindRule(rule *model.AutomationRule) int {
	maxGap := int(condFloat(rule, "max_gap_days", 30))
	tiers := map[string]bool{"strategic": true, "key": true}
	if rule.Condition != nil {
		if list, ok := rule.Condition["tiers"].([]interface{}); ok && len(list) > 0 {
			tiers = map[string]bool{}
			for _, t := range list {
				if s, ok := t.(string); ok {
					tiers[s] = true
				}
			}
		}
	}
	count := 0
	for _, cust := range h.repo.GetCustomers(repository.AllScope()) {
		if cust.Status == "merged" || cust.OwnerID == "" {
			continue
		}
		tier := cust.Tier
		if tier == "" {
			tier = cust.Level
		}
		if !tiers[tier] {
			continue
		}
		last := lastCustomerActivityDate(&cust)
		if last.IsZero() {
			continue
		}
		days := int(time.Since(last).Hours() / 24)
		if days < maxGap || h.repo.HasAutomationLogToday(rule.ID, cust.ID) {
			continue
		}
		h.notifyUser(cust.OwnerID, "customer", "P3", "重点客户关怀提醒",
			fmt.Sprintf("重点客户「%s」已 %d 天无拜访/关怀动作，建议安排高层互访或关怀活动", cust.Name, days),
			"/customers/"+cust.ID, cust.ID, "customer")
		h.fireAutomation(rule, "customer", cust.ID, cust.Name, "care_remind",
			fmt.Sprintf("%d 天无关怀，提醒负责人", days), cust.Owner)
		count++
	}
	return count
}

// 规则 6：离职客户转移（停用用户名下客户转移给管理员）
func (h *Handler) fireResignTransferRule(rule *model.AutomationRule) int {
	inactive := map[string]model.User{}
	for _, u := range h.repo.GetUsers() {
		if u.Status != 1 {
			inactive[u.ID] = u
		}
	}
	var admin *model.User
	for _, u := range h.repo.GetUsers() {
		if u.IsAdmin && u.Status == 1 {
			au := u
			admin = &au
			break
		}
	}
	count := 0
	for _, cust := range h.repo.GetCustomers(repository.AllScope()) {
		if cust.Status == "merged" {
			continue
		}
		former, bad := inactive[cust.OwnerID]
		if !bad || admin == nil {
			continue
		}
		if h.repo.HasAutomationLogToday(rule.ID, cust.ID) {
			continue
		}
		h.repo.UpdateCustomer(cust.ID, map[string]interface{}{
			"owner_id": admin.ID,
			"owner":    admin.Name,
		})
		h.notifyUser(admin.ID, "customer", "P1", "离职客户自动转移",
			fmt.Sprintf("客户「%s」原负责人 %s 已停用，已转移至您名下，请重新分配", cust.Name, former.Name),
			"/customers/"+cust.ID, cust.ID, "customer")
		h.fireAutomation(rule, "customer", cust.ID, cust.Name, "transfer",
			fmt.Sprintf("由 %s 转移至管理员 %s", former.Name, admin.Name), former.Name)
		count++
	}
	return count
}

// 规则 5：负责人变更审批。P0-3 修复后 UpdateCustomer 已禁止经 PUT 直写 ownerId，
// 本函数预留给未来的「客户负责人专用转交流程」复用（转交成功后通知管理员复核）。
func (h *Handler) fireOwnerChangeApproval(customerID string) {
	var rule *model.AutomationRule
	rules := h.repo.GetAutomationRules()
	for i := range rules {
		if rules[i].TriggerType == "owner_change_approval" {
			rule = &rules[i]
			break
		}
	}
	if rule == nil || !rule.IsActive {
		return
	}
	cust := h.repo.GetCustomer(customerID)
	if cust == nil {
		return
	}
	for _, u := range h.repo.GetUsers() {
		if u.IsAdmin && u.Status == 1 {
			h.notifyUser(u.ID, "customer", "P1", "客户负责人变更待复核",
				fmt.Sprintf("客户「%s」负责人变更为 %s，请复核是否存在私放客户行为", cust.Name, cust.Owner),
				"/customers/"+cust.ID, cust.ID, "customer")
			break
		}
	}
	h.fireAutomation(rule, "customer", cust.ID, cust.Name, "approval",
		"负责人变更，已通知管理员复核", cust.Owner)
}

// lastCustomerActivityDate 客户最近活动时间（跟进记录 + 高层互访）
func lastCustomerActivityDate(cust *model.Customer) time.Time {
	var latest time.Time
	parse := func(s string) time.Time {
		for _, layout := range []string{"2006-01-02 15:04", "2006-01-02", time.RFC3339} {
			if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
				return t
			}
		}
		return time.Time{}
	}
	for _, fu := range cust.FollowUps {
		if t := parse(fu.Date); t.After(latest) {
			latest = t
		}
	}
	if created := parse(cust.CreatedAt); created.After(latest) {
		latest = created
	}
	return latest
}
