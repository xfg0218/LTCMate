package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 渠道台账三件套 + 招投标监控 L1：
// #3 SEO/SEM 关键词、#1 广告落地页留资、#10 社媒发布、#15 招投标监控
// ═══════════════════════════════════════════

// ── SEO/SEM 关键词台账（#3）──

func (h *Handler) GetSeoKeywords(c *gin.Context) {
	items := h.repo.GetSeoKeywords(c.Query("channel"))
	if items == nil {
		items = []model.SeoKeyword{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateSeoKeyword(c *gin.Context) {
	var k model.SeoKeyword
	if err := c.ShouldBindJSON(&k); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if k.Keyword == "" {
		response.Fail(c, http.StatusBadRequest, "关键词不能为空")
		return
	}
	if k.Channel == "" {
		k.Channel = "sem"
	}
	if err := h.repo.CreateSeoKeyword(&k); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建关键词失败")
		return
	}
	response.Created(c, k)
}

func (h *Handler) UpdateSeoKeyword(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateSeoKeyword(c.Param("id"), updates) {
		response.NotFound(c, "关键词不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteSeoKeyword(c *gin.Context) {
	if !h.repo.DeleteSeoKeyword(c.Param("id")) {
		response.NotFound(c, "关键词不存在")
		return
	}
	response.OK(c, nil)
}

// GetKeywordStats 关键词台账汇总：花费/点击/线索/单线索成本
func (h *Handler) GetKeywordStats(c *gin.Context) {
	items := h.repo.GetSeoKeywords("")
	cost, clicks, leads := 0.0, 0, 0
	byChannel := map[string]gin.H{}
	for _, k := range items {
		cost += k.Cost
		clicks += k.Clicks
		leads += k.FormLeads
		ch := k.Channel
		if _, ok := byChannel[ch]; !ok {
			byChannel[ch] = gin.H{"keywords": 0, "cost": 0.0, "clicks": 0, "leads": 0}
		}
		m := byChannel[ch]
		m["keywords"] = m["keywords"].(int) + 1
		m["cost"] = m["cost"].(float64) + k.Cost
		m["clicks"] = m["clicks"].(int) + k.Clicks
		m["leads"] = m["leads"].(int) + k.FormLeads
	}
	cpl := 0.0
	if leads > 0 {
		cpl = round2(cost / float64(leads))
	}
	response.OK(c, gin.H{
		"keywordCount": len(items),
		"totalCost":    round2(cost),
		"totalClicks":  clicks,
		"totalLeads":   leads,
		"costPerLead":  cpl,
		"byChannel":    byChannel,
	})
}

// ── 广告落地页（#1）──

func (h *Handler) GetLandingPages(c *gin.Context) {
	items := h.repo.GetLandingPages()
	if items == nil {
		items = []model.LandingPage{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateLandingPage(c *gin.Context) {
	var p model.LandingPage
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if p.Name == "" {
		response.Fail(c, http.StatusBadRequest, "落地页名称不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	p.CreatedBy = user.Name
	if err := h.repo.CreateLandingPage(&p); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建落地页失败")
		return
	}
	response.Created(c, p)
}

func (h *Handler) UpdateLandingPage(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateLandingPage(c.Param("id"), updates) {
		response.NotFound(c, "落地页不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteLandingPage(c *gin.Context) {
	if !h.repo.DeleteLandingPage(c.Param("id")) {
		response.NotFound(c, "落地页不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetLandingSubmissions(c *gin.Context) {
	items := h.repo.GetLandingSubmissions(c.Param("id"))
	if items == nil {
		items = []model.LandingSubmission{}
	}
	response.OK(c, items)
}

// CreateLandingSubmission 表单提交留资 + 自动转线索
func (h *Handler) CreateLandingSubmission(c *gin.Context) {
	page := h.repo.GetLandingPage(c.Param("id"))
	if page == nil {
		response.NotFound(c, "落地页不存在")
		return
	}
	var s model.LandingSubmission
	if err := c.ShouldBindJSON(&s); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if s.CompanyName == "" || (s.Phone == "" && s.Email == "") {
		response.Fail(c, http.StatusBadRequest, "公司名+电话/邮箱必填")
		return
	}
	s.PageID = page.ID
	if err := h.repo.CreateLandingSubmission(&s); err != nil {
		response.Fail(c, http.StatusInternalServerError, "记录提交失败")
		return
	}
	h.repo.UpdateLandingPage(page.ID, map[string]interface{}{"submit_count": page.SubmitCount + 1})

	result := gin.H{"submissionId": s.ID, "converted": false}
	phone := s.Phone
	if phone == "" {
		phone = "-"
	}
	utm := s.UtmSource
	if utm == "" {
		utm = "广告落地页"
	}
	if _, dup := h.repo.CheckLeadDuplicate(phone, s.CompanyName); dup {
		result["message"] = "线索已存在，仅记录提交"
	} else {
		contact := s.ContactName
		if contact == "" {
			contact = "-"
		}
		lead := model.Lead{
			ID:             fmt.Sprintf("lead-%d", time.Now().UnixNano()),
			CompanyName:    s.CompanyName,
			ContactName:    contact,
			Phone:          phone,
			Email:          s.Email,
			SourcePrimary:  "ad",
			SourceActivity: page.Name,
			Demand:         fmt.Sprintf("落地页表单留资（%s）", utm),
			Status:         "new",
			CreatedAt:      time.Now().Format("2006-01-02"),
		}
		if err := h.repo.CreateLead(lead); err == nil {
			h.repo.UpdateLandingSubmission(s.ID, map[string]interface{}{"converted_lead_id": lead.ID})
			h.repo.UpdateLandingPage(page.ID, map[string]interface{}{"lead_count": page.LeadCount + 1})
			if created := h.repo.GetLead(lead.ID); created != nil {
				h.rescoreLead(created, "落地页留资评分")
				if created.OwnerID == "" {
					h.autoAssignLead(created)
				}
			}
			result["converted"] = true
			result["leadId"] = lead.ID
		}
	}
	response.Created(c, result)
}

// ── 社媒发布台账（#10）──

func (h *Handler) GetSocialPosts(c *gin.Context) {
	items := h.repo.GetSocialPosts(c.Query("platform"))
	if items == nil {
		items = []model.SocialPost{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateSocialPost(c *gin.Context) {
	var p model.SocialPost
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if p.Title == "" {
		response.Fail(c, http.StatusBadRequest, "标题不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	p.CreatedBy = user.Name
	if err := h.repo.CreateSocialPost(&p); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建发布记录失败")
		return
	}
	response.Created(c, p)
}

func (h *Handler) UpdateSocialPost(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateSocialPost(c.Param("id"), updates) {
		response.NotFound(c, "发布记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteSocialPost(c *gin.Context) {
	if !h.repo.DeleteSocialPost(c.Param("id")) {
		response.NotFound(c, "发布记录不存在")
		return
	}
	response.OK(c, nil)
}

// GetSocialStats 社媒台账汇总：按平台聚合曝光/互动/线索
func (h *Handler) GetSocialStats(c *gin.Context) {
	items := h.repo.GetSocialPosts("")
	byPlatform := map[string]gin.H{}
	for _, p := range items {
		if _, ok := byPlatform[p.Platform]; !ok {
			byPlatform[p.Platform] = gin.H{"posts": 0, "views": 0, "likes": 0, "comments": 0, "leads": 0}
		}
		m := byPlatform[p.Platform]
		m["posts"] = m["posts"].(int) + 1
		m["views"] = m["views"].(int) + p.Views
		m["likes"] = m["likes"].(int) + p.Likes
		m["comments"] = m["comments"].(int) + p.Comments
		m["leads"] = m["leads"].(int) + p.LeadCount
	}
	response.OK(c, gin.H{"postCount": len(items), "byPlatform": byPlatform})
}

// ── 招投标监控 L1（#15）──

func (h *Handler) GetBidSources(c *gin.Context) {
	items := h.repo.GetBidSources()
	if items == nil {
		items = []model.BidSource{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateBidSource(c *gin.Context) {
	var s model.BidSource
	if err := c.ShouldBindJSON(&s); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if s.Name == "" {
		response.Fail(c, http.StatusBadRequest, "监控源名称不能为空")
		return
	}
	if err := h.repo.CreateBidSource(&s); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建监控源失败")
		return
	}
	response.Created(c, s)
}

func (h *Handler) UpdateBidSource(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateBidSource(c.Param("id"), updates) {
		response.NotFound(c, "监控源不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteBidSource(c *gin.Context) {
	if !h.repo.DeleteBidSource(c.Param("id")) {
		response.NotFound(c, "监控源不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetBidMonitorResults(c *gin.Context) {
	items := h.repo.GetBidMonitorResults(c.Query("sourceId"), c.Query("status"))
	if items == nil {
		items = []model.BidMonitorResult{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateBidMonitorResult(c *gin.Context) {
	var m model.BidMonitorResult
	if err := c.ShouldBindJSON(&m); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if m.ProjectName == "" {
		response.Fail(c, http.StatusBadRequest, "项目名称不能为空")
		return
	}
	if m.SourceID != "" && h.repo.GetBidSource(m.SourceID) == nil {
		response.NotFound(c, "监控源不存在")
		return
	}
	if err := h.repo.CreateBidMonitorResult(&m); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建监控结果失败")
		return
	}
	response.Created(c, m)
}

func (h *Handler) UpdateBidMonitorResult(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateBidMonitorResult(c.Param("id"), updates) {
		response.NotFound(c, "监控结果不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteBidMonitorResult(c *gin.Context) {
	if !h.repo.DeleteBidMonitorResult(c.Param("id")) {
		response.NotFound(c, "监控结果不存在")
		return
	}
	response.OK(c, nil)
}

// ConvertBidMonitorResult 监控结果转线索或商机
func (h *Handler) ConvertBidMonitorResult(c *gin.Context) {
	m := h.repo.GetBidMonitorResult(c.Param("id"))
	if m == nil {
		response.NotFound(c, "监控结果不存在")
		return
	}
	if m.ConvertedID != "" {
		response.Fail(c, http.StatusBadRequest, "该结果已转化")
		return
	}
	var body struct {
		Type string `json:"type"` // lead / opportunity / bid_project
	}
	_ = c.ShouldBindJSON(&body)
	if body.Type == "" {
		body.Type = "lead"
	}
	user := c.MustGet("user").(*model.User)
	srcName := ""
	if m.SourceID != "" {
		if src := h.repo.GetBidSource(m.SourceID); src != nil {
			srcName = src.Name
		}
	}
	if body.Type == "bid_project" {
		bp := model.BidProject{
			Title:        m.ProjectName,
			BudgetAmount: m.Budget,
			BidDeadline:  m.Deadline,
			TenderAgency: m.Buyer,
			OwnerID:      user.ID,
			Status:       "draft",
			Remark:       fmt.Sprintf("招标监控转化（%s）；%s", srcName, m.Remark),
		}
		h.repo.CreateBidProject(&bp)
		h.repo.UpdateBidMonitorResult(m.ID, map[string]interface{}{
			"status": "converted", "converted_type": "bid_project", "converted_id": bp.ID,
		})
		response.Created(c, bp)
		return
	}
	if body.Type == "opportunity" {
		opp := model.Opportunity{
			ID:            fmt.Sprintf("opp-%d", time.Now().UnixNano()),
			Name:          m.ProjectName,
			CustomerName:  m.Buyer,
			Amount:        int(m.Budget),
			Stage:         "qualification",
			Probability:   20,
			Owner:         user.Name,
			OwnerID:       user.ID,
			SourceChannel: "bid",
			NeedOverview:  fmt.Sprintf("招标监控录入（%s）；截止日期 %s；%s", srcName, m.Deadline, m.Remark),
		}
		if err := h.repo.CreateOpportunity(&opp); err != nil {
			response.Fail(c, http.StatusInternalServerError, "创建商机失败")
			return
		}
		h.repo.UpdateBidMonitorResult(m.ID, map[string]interface{}{
			"status": "converted", "converted_type": "opportunity", "converted_id": opp.ID,
		})
		response.Created(c, opp)
		return
	}
	// 默认转线索：采购单位作为公司名
	company := m.Buyer
	if company == "" {
		company = m.ProjectName
	}
	if _, dup := h.repo.CheckLeadDuplicate("-", company); dup {
		response.Fail(c, http.StatusConflict, "已存在相同线索")
		return
	}
	lead := model.Lead{
		ID:             fmt.Sprintf("lead-%d", time.Now().UnixNano()),
		CompanyName:    company,
		ContactName:    "-",
		Phone:          "-",
		Region:         m.Region,
		SourcePrimary:  "bid",
		SourceActivity: srcName,
		Demand:         fmt.Sprintf("招标项目：%s（预算 %.0f 万，截止 %s）", m.ProjectName, m.Budget, m.Deadline),
		Status:         "new",
		CreatedAt:      time.Now().Format("2006-01-02"),
	}
	if err := h.repo.CreateLead(lead); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建线索失败")
		return
	}
	h.repo.UpdateBidMonitorResult(m.ID, map[string]interface{}{
		"status": "converted", "converted_type": "lead", "converted_id": lead.ID,
	})
	if created := h.repo.GetLead(lead.ID); created != nil {
		h.rescoreLead(created, "招标监控转线索评分")
		if created.OwnerID == "" {
			h.autoAssignLead(created)
		}
	}
	response.Created(c, h.repo.GetLead(lead.ID))
}
