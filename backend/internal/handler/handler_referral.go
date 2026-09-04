package handler

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 转介绍与伙伴推荐奖励（#8 老客户转介绍 / #7 伙伴推荐奖励引擎）
// ═══════════════════════════════════════════

// grantReferralReward 线索转化时按奖励规则发放转介绍/伙伴推荐奖励（幂等：每线索一次）
func (h *Handler) grantReferralReward(lead *model.Lead) {
	if lead == nil || lead.ReferrerID == "" {
		return
	}
	cfg := h.repo.GetMAConfig()
	if !cfg.ReferralRewardEnabled || cfg.ReferralConvertReward <= 0 {
		return
	}
	if h.repo.ReferralRewardExistsByLead(lead.ID) {
		return
	}
	ruleName := "转介绍线索转化奖励"
	if lead.ReferrerType == "partner" {
		ruleName = "伙伴推荐线索转化奖励"
	}
	rr := model.ReferralReward{
		ReferrerType: lead.ReferrerType,
		ReferrerID:   lead.ReferrerID,
		ReferrerName: lead.ReferrerName,
		LeadID:       lead.ID,
		LeadName:     lead.CompanyName,
		Amount:       cfg.ReferralConvertReward,
		Status:       "pending",
		RuleName:     ruleName,
	}
	if err := h.repo.CreateReferralReward(&rr); err != nil {
		return
	}
	// 介绍人为系统用户时直接通知；其余通知管理员审核发放
	if lead.ReferrerType == "user" {
		h.notifyUser(lead.ReferrerID, "lead", "P2",
			"您的转介绍奖励已生成",
			fmt.Sprintf("您推荐的线索「%s」已成功转化，奖励 %.2f 元待审核发放", lead.CompanyName, rr.Amount),
			"/leads/"+lead.ID, lead.ID, "lead")
	}
	notified := 0
	for _, u := range h.repo.GetUsers() {
		if !u.IsAdmin || u.Status != 1 {
			continue
		}
		h.notifyUser(u.ID, "lead", "P2",
			"转介绍奖励待审核",
			fmt.Sprintf("「%s」推荐的线索「%s」已转化，生成奖励 %.2f 元，请审核发放", lead.ReferrerName, lead.CompanyName, rr.Amount),
			"/leads/"+lead.ID, rr.ID, "referral_reward")
		notified++
		if notified >= 3 {
			break
		}
	}
}

// GetReferralStats 转介绍看板统计（支持 ?referrerType= / ?referrerId= 过滤）
func (h *Handler) GetReferralStats(c *gin.Context) {
	referrerType := c.Query("referrerType")
	referrerID := c.Query("referrerId")

	isReferral := func(l model.Lead) bool {
		if l.ReferrerID == "" && l.SourceSecondary != "referral" {
			return false
		}
		if referrerType != "" && l.ReferrerType != referrerType {
			return false
		}
		if referrerID != "" && l.ReferrerID != referrerID {
			return false
		}
		return true
	}

	total, converted := 0, 0
	type refAgg struct {
		ReferrerID   string  `json:"referrerId"`
		ReferrerName string  `json:"referrerName"`
		ReferrerType string  `json:"referrerType"`
		Leads        int     `json:"leads"`
		Converted    int     `json:"converted"`
		RewardTotal  float64 `json:"rewardTotal"`
	}
	agg := map[string]*refAgg{}
	for _, l := range h.repo.GetAllLeadsRaw() {
		if !isReferral(l) {
			continue
		}
		total++
		if l.Status == "converted" {
			converted++
		}
		key := l.ReferrerID
		if key == "" {
			key = "unknown"
		}
		a, ok := agg[key]
		if !ok {
			a = &refAgg{ReferrerID: key, ReferrerName: l.ReferrerName, ReferrerType: l.ReferrerType}
			agg[key] = a
		}
		a.Leads++
		if l.Status == "converted" {
			a.Converted++
		}
	}

	rewards := h.repo.GetReferralRewards(referrerType, referrerID)
	pendingAmount, paidAmount := 0.0, 0.0
	for _, rr := range rewards {
		if a, ok := agg[rr.ReferrerID]; ok {
			a.RewardTotal += rr.Amount
		}
		switch rr.Status {
		case "pending", "approved":
			pendingAmount += rr.Amount
		case "paid":
			paidAmount += rr.Amount
		}
	}

	top := []*refAgg{}
	for _, a := range agg {
		top = append(top, a)
	}
	sort.Slice(top, func(i, j int) bool {
		if top[i].Converted != top[j].Converted {
			return top[i].Converted > top[j].Converted
		}
		return top[i].Leads > top[j].Leads
	})
	if len(top) > 10 {
		top = top[:10]
	}

	rate := 0.0
	if total > 0 {
		rate = float64(converted) / float64(total) * 100
	}
	response.OK(c, gin.H{
		"totalReferralLeads": total,
		"converted":          converted,
		"conversionRate":     float64(int(rate*10+0.5)) / 10,
		"rewardCount":        len(rewards),
		"pendingAmount":      pendingAmount,
		"paidAmount":         paidAmount,
		"topReferrers":       top,
	})
}

// GetReferralRewards 奖励记录列表（支持 ?referrerType= / ?referrerId= / ?status= 过滤）
func (h *Handler) GetReferralRewards(c *gin.Context) {
	items := h.repo.GetReferralRewards(c.Query("referrerType"), c.Query("referrerId"))
	if status := c.Query("status"); status != "" {
		filtered := []model.ReferralReward{}
		for _, rr := range items {
			if rr.Status == status {
				filtered = append(filtered, rr)
			}
		}
		items = filtered
	}
	if items == nil {
		items = []model.ReferralReward{}
	}
	response.OK(c, items)
}

// UpdateReferralReward 奖励状态推进（pending→approved→paid）
func (h *Handler) UpdateReferralReward(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	switch req.Status {
	case "approved", "paid":
	default:
		response.Fail(c, http.StatusBadRequest, "状态仅支持 approved/paid")
		return
	}
	if !h.repo.UpdateReferralReward(id, map[string]interface{}{"status": req.Status}) {
		response.NotFound(c, "奖励记录不存在")
		return
	}
	user := c.MustGet("user").(*model.User)
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "update", Icon: "¥", Text: fmt.Sprintf("转介绍奖励状态更新为 %s", req.Status), Time: "刚刚",
	})
	response.OK(c, nil)
}

// GetPartnerReferralLedger 伙伴转介绍台账（#7）：伙伴档案 × 推荐线索 × 奖励 × 赢单分成
func (h *Handler) GetPartnerReferralLedger(c *gin.Context) {
	partners := h.repo.GetPartners("")
	type row struct {
		PartnerID     string  `json:"partnerId"`
		PartnerName   string  `json:"partnerName"`
		Type          string  `json:"type"`
		ReferralLeads int     `json:"referralLeads"`
		Converted     int     `json:"converted"`
		RewardPending float64 `json:"rewardPending"`
		RewardPaid    float64 `json:"rewardPaid"`
		CommissionSum float64 `json:"commissionSum"`
	}
	out := []row{}
	for _, p := range partners {
		r := row{PartnerID: p.ID, PartnerName: p.Name, Type: p.Type}
		for _, l := range h.repo.GetAllLeadsRaw() {
			if l.ReferrerType == "partner" && l.ReferrerID == p.ID {
				r.ReferralLeads++
				if l.Status == "converted" {
					r.Converted++
				}
			}
		}
		for _, rr := range h.repo.GetReferralRewards("partner", p.ID) {
			switch rr.Status {
			case "paid":
				r.RewardPaid += rr.Amount
			default:
				r.RewardPending += rr.Amount
			}
		}
		for _, pc := range h.repo.GetPartnerCommissions(p.ID) {
			r.CommissionSum += pc.Amount
		}
		out = append(out, r)
	}
	response.OK(c, out)
}
