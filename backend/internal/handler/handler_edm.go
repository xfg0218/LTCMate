package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// EDM 邮件营销（#12）：模板 + 群发（复用 email log 网关）+
// 打开追踪（模拟）+ 退订台账
// ═══════════════════════════════════════════

// ── 邮件模板 ──

func (h *Handler) GetEmailTemplates(c *gin.Context) {
	items := h.repo.GetEmailTemplates()
	if items == nil {
		items = []model.EmailTemplate{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateEmailTemplate(c *gin.Context) {
	var t model.EmailTemplate
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if t.Name == "" {
		response.Fail(c, http.StatusBadRequest, "模板名称不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	t.CreatedBy = user.Name
	if err := h.repo.CreateEmailTemplate(&t); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建模板失败")
		return
	}
	response.Created(c, t)
}

func (h *Handler) UpdateEmailTemplate(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateEmailTemplate(c.Param("id"), updates) {
		response.NotFound(c, "模板不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteEmailTemplate(c *gin.Context) {
	if !h.repo.DeleteEmailTemplate(c.Param("id")) {
		response.NotFound(c, "模板不存在")
		return
	}
	response.OK(c, nil)
}

// ── EDM 活动 ──

func (h *Handler) GetEdmCampaigns(c *gin.Context) {
	items := h.repo.GetEdmCampaigns()
	if items == nil {
		items = []model.EdmCampaign{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateEdmCampaign(c *gin.Context) {
	var cp model.EdmCampaign
	if err := c.ShouldBindJSON(&cp); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if cp.Name == "" {
		response.Fail(c, http.StatusBadRequest, "活动名称不能为空")
		return
	}
	if cp.Subject == "" && cp.TemplateID != "" {
		if tpl := h.repo.GetEmailTemplate(cp.TemplateID); tpl != nil {
			cp.Subject = tpl.Subject
			if cp.Content == "" {
				cp.Content = tpl.Content
			}
		}
	}
	user := c.MustGet("user").(*model.User)
	cp.CreatedBy = user.Name
	cp.Status = "draft"
	if err := h.repo.CreateEdmCampaign(&cp); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建EDM活动失败")
		return
	}
	response.Created(c, cp)
}

func (h *Handler) UpdateEdmCampaign(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateEdmCampaign(c.Param("id"), updates) {
		response.NotFound(c, "EDM活动不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteEdmCampaign(c *gin.Context) {
	if !h.repo.DeleteEdmCampaign(c.Param("id")) {
		response.NotFound(c, "EDM活动不存在")
		return
	}
	response.OK(c, nil)
}

// SendEdmCampaign 群发：收集目标邮箱（排除已退订）经 email 渠道发送
func (h *Handler) SendEdmCampaign(c *gin.Context) {
	cp := h.repo.GetEdmCampaign(c.Param("id"))
	if cp == nil {
		response.NotFound(c, "EDM活动不存在")
		return
	}
	if cp.Status == "sent" {
		response.Fail(c, http.StatusBadRequest, "该活动已发送")
		return
	}
	if cp.Subject == "" || cp.Content == "" {
		response.Fail(c, http.StatusBadRequest, "缺少邮件主题或内容")
		return
	}
	type target struct {
		email, name, leadID string
	}
	var targets []target
	if cp.TargetScope == "customers" {
		for _, cu := range h.repo.GetCustomers(h.dataScope(c)) {
			for _, ct := range cu.Contacts {
				if ct.Email != "" && !h.repo.IsUnsubscribed(ct.Email) {
					targets = append(targets, target{ct.Email, ct.Name, ""})
				}
			}
		}
	} else {
		for _, l := range h.repo.GetLeads(repository.AllScope()) {
			if l.Email != "" && !strings.Contains(l.Email, "-") && !h.repo.IsUnsubscribed(l.Email) {
				if l.Status == "converted" || l.Status == "closed" {
					continue
				}
				targets = append(targets, target{l.Email, l.CompanyName, l.ID})
			}
		}
	}
	if len(targets) == 0 {
		response.Fail(c, http.StatusBadRequest, "无可发送目标（邮箱为空或已退订）")
		return
	}
	delivered, failed := 0, 0
	for _, t := range targets {
		d, err := h.repo.SendMessage("email", t.email, cp.Subject, cp.Content, "edm_campaign", cp.ID, t.leadID, "", "")
		if err != nil {
			failed++
			continue
		}
		if d.Status == "sent" || d.Status == "delivered" {
			delivered++
		} else {
			failed++
		}
	}
	h.repo.UpdateEdmCampaign(cp.ID, map[string]interface{}{
		"status":          "sent",
		"total_count":     len(targets),
		"delivered_count": delivered,
		"sent_at":         time.Now().Format("2006-01-02 15:04"),
	})
	response.OK(c, gin.H{"total": len(targets), "delivered": delivered, "failed": failed})
}

// GetEdmCampaignDeliveries 活动送达明细（复用 message_deliveries）
func (h *Handler) GetEdmCampaignDeliveries(c *gin.Context) {
	items := h.repo.GetDeliveriesByResource("edm_campaign", c.Param("id"))
	if items == nil {
		items = []model.MessageDelivery{}
	}
	response.OK(c, items)
}

// SimulateEdmOpens 模拟打开追踪：标记最近 N 条送达为已打开
func (h *Handler) SimulateEdmOpens(c *gin.Context) {
	cp := h.repo.GetEdmCampaign(c.Param("id"))
	if cp == nil {
		response.NotFound(c, "EDM活动不存在")
		return
	}
	if cp.Status != "sent" {
		response.Fail(c, http.StatusBadRequest, "活动尚未发送")
		return
	}
	var body struct {
		Count int `json:"count"`
	}
	_ = c.ShouldBindJSON(&body)
	if body.Count <= 0 {
		body.Count = 3
	}
	deliveries := h.repo.GetDeliveriesByResource("edm_campaign", cp.ID)
	opened := 0
	now := time.Now().Format("2006-01-02 15:04")
	for _, d := range deliveries {
		if opened >= body.Count {
			break
		}
		if d.Status != "sent" && d.Status != "delivered" {
			continue
		}
		// 幂等：已记录过打开的跳过
		if h.repo.HasEdmOpenLog(cp.ID, d.ToAddr) {
			continue
		}
		h.repo.CreateEdmOpenLog(&model.EdmOpenLog{
			CampaignID: cp.ID, ToAddr: d.ToAddr, LeadID: d.LeadID, OpenedAt: now,
		})
		opened++
	}
	h.repo.UpdateEdmCampaign(cp.ID, map[string]interface{}{"open_count": h.repo.CountEdmOpens(cp.ID)})
	response.OK(c, gin.H{"opened": opened, "totalOpens": h.repo.CountEdmOpens(cp.ID)})
}

// ── 退订台账 ──

func (h *Handler) GetUnsubscribes(c *gin.Context) {
	items := h.repo.GetUnsubscribes(c.Query("campaignId"))
	if items == nil {
		items = []model.Unsubscribe{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateUnsubscribe(c *gin.Context) {
	var u model.Unsubscribe
	if err := c.ShouldBindJSON(&u); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if u.Email == "" {
		response.Fail(c, http.StatusBadRequest, "邮箱不能为空")
		return
	}
	if h.repo.IsUnsubscribed(u.Email) {
		response.Fail(c, http.StatusBadRequest, "该邮箱已退订")
		return
	}
	if err := h.repo.CreateUnsubscribe(&u); err != nil {
		response.Fail(c, http.StatusInternalServerError, "记录退订失败")
		return
	}
	if u.CampaignID != "" {
		if cp := h.repo.GetEdmCampaign(u.CampaignID); cp != nil {
			h.repo.UpdateEdmCampaign(cp.ID, map[string]interface{}{"unsubscribe_count": cp.UnsubscribeCount + 1})
		}
	}
	response.Created(c, u)
}

func (h *Handler) DeleteUnsubscribe(c *gin.Context) {
	if !h.repo.DeleteUnsubscribe(c.Param("id")) {
		response.NotFound(c, "退订记录不存在")
		return
	}
	response.OK(c, nil)
}
