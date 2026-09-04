package handler

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/internal/service"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 增量6：阶段12 获客闭环（LEAD-05/06 + RENEW-03 + AI-L3 + 生态）
//   - 消息网关（短信/邮件/微信可插拔，默认 log 模拟）+ 送达追踪
//   - A/B 测试（#50）
//   - 培育 send 动作（真实触达，失败降级站内）
//   - 活动 ROI（LEAD-06）
//   - 客户生命周期统计 / 赢回计划 / NPS 趋势（RENEW-03）
//   - AI 线索评分 + AI 培育文案（AI-L3，无服务商降级规则版）
// 调度器见 acquisition_scheduler.go
// ═══════════════════════════════════════════

// ── 培育 send 动作（LEAD-05 真实触达）──

// nurtureSendAction 经消息网关触达线索；渠道不可用/无联系方式时降级站内通知
func (h *Handler) nurtureSendAction(lead *model.Lead, cfg map[string]interface{}, exec *model.NurtureExecution) string {
	channel := cfgStr(cfg, "channel")
	if channel == "" {
		channel = "sms"
	}
	to := ""
	switch channel {
	case "email":
		to = lead.Email
	case "wechat":
		to = lead.Phone // 企业微信按手机号定位（模拟网关）
	default:
		to = lead.Phone
	}
	subject := cfgStr(cfg, "subject")
	content := cfgStr(cfg, "content")
	// 培育内容库联动（#34）：配置 contentId 时取库内文案并计数发送
	contentID := cfgStr(cfg, "contentId")
	if contentID != "" {
		if nct, ok := h.repo.GetNurtureContent(contentID); ok && nct.IsActive {
			if nct.Content != "" {
				content = nct.Content
			}
			if subject == "" {
				subject = nct.Title
			}
			h.repo.IncrNurtureContentCounter(contentID, "send_count")
		}
	}
	if content == "" {
		content = fmt.Sprintf("【培育】%s 您好，感谢您的关注，我们的顾问将为您提供产品方案。", lead.ContactName)
	}
	// 邮件渠道排除已退订联系人（#35）
	if channel == "email" && to != "" && h.repo.IsUnsubscribed(to) {
		return "跳过：联系人已退订邮件营销"
	}
	if to == "" {
		// 无联系方式：降级站内通知负责人
		if lead.OwnerID != "" {
			h.notifyUser(lead.OwnerID, "nurture", "P2", "培育触达受阻",
				fmt.Sprintf("线索「%s」缺少%s联系方式，请补全后重试触达", lead.CompanyName, channel),
				"/leads/"+lead.ID, lead.ID, "lead")
		}
		return "跳过：线索无" + channel + "联系方式，已通知负责人"
	}
	// 可选 A/B 实验：配置 abTestId 时按分组选择文案
	abTestID := cfgStr(cfg, "abTestId")
	variant := ""
	if abTestID != "" {
		if abt, ok := h.repo.GetABTest(abTestID); ok && abt.Status == "running" {
			variant = repository.PickABVariant(abt.SplitPct)
			if variant == "b" {
				subject, content = abt.SubjectB, abt.ContentB
			} else {
				if abt.SubjectA != "" {
					subject = abt.SubjectA
				}
				if abt.ContentA != "" {
					content = abt.ContentA
				}
			}
		}
	}
	d, err := h.repo.SendMessage(channel, to, subject, content, "nurture_execution", exec.ID, lead.ID, abTestID, variant)
	if err == nil && contentID != "" {
		h.repo.UpdateDeliveryContentID(d.ID, contentID)
	}
	if err != nil {
		if err == repository.ErrChannelDisabled && lead.OwnerID != "" {
			h.notifyUser(lead.OwnerID, "nurture", "P2", "培育触达（渠道未启用）",
				fmt.Sprintf("线索「%s」%s渠道未启用，改为站内提醒：%s", lead.CompanyName, channel, content),
				"/leads/"+lead.ID, lead.ID, "lead")
			return "渠道未启用，已降级站内通知"
		}
		return "发送失败：" + err.Error()
	}
	return fmt.Sprintf("已%s触达（%s，送达状态 %s）", channelName(channel), d.ToAddr, d.Status)
}

func channelName(ch string) string {
	return map[string]string{"sms": "短信", "email": "邮件", "wechat": "微信"}[ch]
}

// ── 消息渠道（网关配置）──

func (h *Handler) GetMessageChannels(c *gin.Context) {
	response.OK(c, h.repo.GetMessageChannels())
}

// UpsertMessageChannel PUT /message-channels/:channel
func (h *Handler) UpsertMessageChannel(c *gin.Context) {
	var ch model.MessageChannel
	if err := c.ShouldBindJSON(&ch); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	ch.Channel = c.Param("channel")
	if ch.Channel != "sms" && ch.Channel != "email" && ch.Channel != "wechat" {
		response.Fail(c, http.StatusBadRequest, "渠道仅支持 sms/email/wechat")
		return
	}
	if ch.Provider == "" {
		ch.Provider = "log"
	}
	h.repo.UpsertMessageChannel(&ch)
	response.OK(c, ch)
}

// TestMessageChannel 渠道测试发送（写真实送达记录）
func (h *Handler) TestMessageChannel(c *gin.Context) {
	channel := c.Param("channel")
	var body struct {
		To string `json:"to"`
	}
	_ = c.ShouldBindJSON(&body)
	if body.To == "" {
		body.To = "test@example.com"
		if channel == "sms" || channel == "wechat" {
			body.To = "13800000000"
		}
	}
	d, err := h.repo.SendMessage(channel, body.To, "渠道测试", "这是一条来自 LTC 平台的"+channelName(channel)+"网关测试消息", "channel_test", channel, "", "", "")
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, d)
}

// ── 送达记录与触达统计 ──

func (h *Handler) GetMessageDeliveries(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	response.OK(c, h.repo.GetMessageDeliveries(c.Query("channel"), c.Query("status"), c.Query("leadId"), limit))
}

func (h *Handler) GetDeliveryStats(c *gin.Context) {
	response.OK(c, h.repo.DeliveryStats())
}

// ManualSendMessage 手动触达（消息中心/调试用）
func (h *Handler) ManualSendMessage(c *gin.Context) {
	var body struct {
		Channel  string `json:"channel"`
		To       string `json:"to"`
		Subject  string `json:"subject"`
		Content  string `json:"content"`
		LeadID   string `json:"leadId"`
		AbTestID string `json:"abTestId"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Channel == "" || body.To == "" || body.Content == "" {
		response.Fail(c, http.StatusBadRequest, "channel/to/content 必填")
		return
	}
	variant := ""
	subject, content := body.Subject, body.Content
	if body.AbTestID != "" {
		if abt, ok := h.repo.GetABTest(body.AbTestID); ok && abt.Status == "running" {
			variant = repository.PickABVariant(abt.SplitPct)
			if variant == "b" {
				subject, content = abt.SubjectB, abt.ContentB
			} else {
				if abt.SubjectA != "" {
					subject = abt.SubjectA
				}
				if abt.ContentA != "" {
					content = abt.ContentA
				}
			}
		}
	}
	d, err := h.repo.SendMessage(body.Channel, body.To, subject, content, "manual", "", body.LeadID, body.AbTestID, variant)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Created(c, d)
}

// ── A/B 测试（#50）──

func (h *Handler) GetABTests(c *gin.Context) {
	response.OK(c, h.repo.GetABTests())
}

func (h *Handler) CreateABTest(c *gin.Context) {
	var t model.ABTest
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if t.Name == "" || t.ContentA == "" || t.ContentB == "" {
		response.Fail(c, http.StatusBadRequest, "name/contentA/contentB 必填")
		return
	}
	user := c.MustGet("user").(*model.User)
	t.CreatedBy = user.ID
	h.repo.CreateABTest(&t)
	response.Created(c, t)
}

func (h *Handler) UpdateABTest(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateABTest(c.Param("id"), updates) {
		response.NotFound(c, "A/B测试不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteABTest(c *gin.Context) {
	if !h.repo.DeleteABTest(c.Param("id")) {
		response.NotFound(c, "A/B测试不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetABTestStats(c *gin.Context) {
	if _, ok := h.repo.GetABTest(c.Param("id")); !ok {
		response.NotFound(c, "A/B测试不存在")
		return
	}
	response.OK(c, h.abTestSignificanceStats(c.Param("id")))
}

// ── 客户赢回计划（RENEW-03 #490）──

func (h *Handler) GetWinbackPlans(c *gin.Context) {
	response.OK(c, h.repo.GetWinbackPlans(c.Query("customerId")))
}

func (h *Handler) CreateWinbackPlan(c *gin.Context) {
	var p model.WinbackPlan
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if p.CustomerID == "" || p.PlanName == "" {
		response.Fail(c, http.StatusBadRequest, "customerId/planName 必填")
		return
	}
	h.repo.CreateWinbackPlan(&p)
	response.Created(c, p)
}

func (h *Handler) UpdateWinbackPlan(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if status, ok := updates["status"].(string); ok && status == "won" {
		if _, has := updates["wonDate"]; !has {
			updates["won_date"] = time.Now().Format("2006-01-02")
		}
	}
	if !h.repo.UpdateWinbackPlan(c.Param("id"), updates) {
		response.NotFound(c, "赢回计划不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteWinbackPlan(c *gin.Context) {
	if !h.repo.DeleteWinbackPlan(c.Param("id")) {
		response.NotFound(c, "赢回计划不存在")
		return
	}
	response.OK(c, nil)
}

// ── 活动 ROI（LEAD-06）──

func (h *Handler) GetCampaignROI(c *gin.Context) {
	if h.repo.GetCampaign(c.Param("id")) == nil {
		response.NotFound(c, "活动不存在")
		return
	}
	response.OK(c, h.repo.CampaignROI(c.Param("id")))
}

// ── 生命周期 / NPS（RENEW-03 #486-492）──

func (h *Handler) GetLifecycleStats(c *gin.Context) {
	response.OK(c, h.repo.LifecycleStats())
}

func (h *Handler) GetNPSTrend(c *gin.Context) {
	response.OK(c, h.repo.NPSTrend())
}

func (h *Handler) GetCustomerNPSHistory(c *gin.Context) {
	cid := c.Param("id")
	items := []model.CustomerSatisfactionSurvey{}
	for _, s := range h.repo.GetCustomerSatisfactionSurveys(cid) {
		if s.NPSScore != 0 || s.CSATScore != 0 {
			items = append(items, s)
		}
	}
	response.OK(c, items)
}

// ── AI-L3：线索评分 + 培育文案（无服务商降级规则版）──

// AILeadScore AI 线索评分（规则版降级 + ai_tasks 审计）
func (h *Handler) AILeadScore(c *gin.Context) {
	id := c.Param("id")
	lead := h.repo.GetLead(id)
	if lead == nil {
		response.NotFound(c, "线索不存在")
		return
	}
	score, reason := ruleLeadScore(lead)
	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err == nil {
		user := c.MustGet("user").(*model.User)
		prompt := fmt.Sprintf("请为以下 B2B 销售线索评分（0-100 整数）并给出一句话理由。线索：公司=%s，联系人=%s，行业=%s，来源=%s/%s，已验证=%v，评分=%d，等级=%s，BANT=%v。输出格式：score:数字 | reason:理由",
			lead.CompanyName, lead.ContactName, lead.Industry, lead.SourcePrimary, lead.SourceSecondary,
			lead.Validated, lead.Score, lead.Grade, lead.Bant)
		if out, err := aiSvc.Chat("lead_scoring", fmt.Sprintf("AI线索评分「%s」", lead.CompanyName),
			"你是资深 B2B 销售线索评估专家，严格按要求格式输出。", prompt, lead.ID, "lead", user.ID); err == nil && out != "" {
			if s, r, ok := parseAIScore(out); ok {
				score, reason = s, r
			}
		}
	}
	now := time.Now().Format(time.RFC3339)
	h.repo.UpdateLead(id, map[string]interface{}{
		"ai_score": score, "ai_score_reason": reason, "ai_scored_at": now,
	})
	lead.AIScore, lead.AIScoreReason, lead.AIScoredAt = score, reason, now
	response.OK(c, lead)
}

// ruleLeadScore 规则版线索评分（AI 降级路径）
func ruleLeadScore(lead *model.Lead) (int, string) {
	score := lead.Score
	reasons := []string{}
	if lead.Validated {
		score += 15
		reasons = append(reasons, "已通过验证(+15)")
	}
	if lead.Industry != "" {
		score += 10
		reasons = append(reasons, "行业明确(+10)")
	}
	bant := 0
	for _, v := range lead.Bant {
		if v == "yes" || v == "true" {
			bant++
		}
	}
	if bant > 0 {
		score += bant * 5
		reasons = append(reasons, fmt.Sprintf("BANT确认%d项(+%d)", bant, bant*5))
	}
	if lead.Grade == "hot" {
		score += 10
		reasons = append(reasons, "热线索(+10)")
	}
	if score > 100 {
		score = 100
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "基础规则评分")
	}
	return score, "规则版：" + strings.Join(reasons, "；")
}

var aiScoreRe = regexp.MustCompile(`score:\s*(\d+)`)

func parseAIScore(out string) (int, string, bool) {
	m := aiScoreRe.FindStringSubmatch(out)
	if m == nil {
		return 0, "", false
	}
	score, err := strconv.Atoi(m[1])
	if err != nil || score < 0 || score > 100 {
		return 0, "", false
	}
	reason := out
	if idx := strings.Index(out, "reason:"); idx >= 0 {
		reason = strings.TrimSpace(out[idx+7:])
	}
	if len(reason) > 500 {
		reason = reason[:500]
	}
	return score, reason, true
}

// AINurtureContent AI 培育文案生成（规则版降级）
func (h *Handler) AINurtureContent(c *gin.Context) {
	var body struct {
		Audience string `json:"audience"` // 认知/考虑/决策
		Channel  string `json:"channel"`  // sms/email/wechat
		Topic    string `json:"topic"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Audience == "" {
		response.Fail(c, http.StatusBadRequest, "audience 必填（认知/考虑/决策）")
		return
	}
	content := ruleNurtureContent(body.Audience, body.Channel, body.Topic)
	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err == nil {
		user := c.MustGet("user").(*model.User)
		prompt := fmt.Sprintf("请为 B2B 线索培育撰写一条%s阶段、通过%s发送的触达文案（主题：%s）。要求简洁专业、有行动号召，不超过 120 字，直接输出文案。",
			body.Audience, channelName(body.Channel), body.Topic)
		if out, err := aiSvc.Chat("nurture_content", "AI培育文案生成",
			"你是资深 B2B 营销文案专家。", prompt, "", "", user.ID); err == nil && strings.TrimSpace(out) != "" {
			content = strings.TrimSpace(out)
		}
	}
	response.OK(c, gin.H{"content": content, "audience": body.Audience, "channel": body.Channel})
}

// ruleNurtureContent 规则版培育文案模板（AI 降级路径）
func ruleNurtureContent(audience, channel, topic string) string {
	if topic == "" {
		topic = "产品方案"
	}
	switch audience {
	case "认知":
		return fmt.Sprintf("您好，感谢您的关注。为您准备了%s的行业资料，帮助您快速了解我们的解决思路，欢迎随时交流。", topic)
	case "考虑":
		return fmt.Sprintf("您好，针对您关心的%s，我们已整理同行业落地案例与效果数据，可以为您安排一次 30 分钟专项介绍，您看本周哪个时间方便？", topic)
	default: // 决策
		return fmt.Sprintf("您好，关于%s的实施方案与报价已就绪，现提供限时实施保障政策，建议本周内确认排期，我随时为您安排评审。", topic)
	}
}
