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
// 竞品客户挖掘（#13）：竞品主数据 + 竞品客户库 + 触达记录 + 转线索
// ═══════════════════════════════════════════

// ── 竞品主数据 ──

func (h *Handler) GetCompetitorProfiles(c *gin.Context) {
	items := h.repo.GetCompetitorProfiles()
	if items == nil {
		items = []model.Competitor{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateCompetitorProfile(c *gin.Context) {
	var cp model.Competitor
	if err := c.ShouldBindJSON(&cp); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if cp.Name == "" {
		response.Fail(c, http.StatusBadRequest, "竞品名称不能为空")
		return
	}
	if err := h.repo.CreateCompetitorProfile(&cp); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建竞品失败")
		return
	}
	response.Created(c, cp)
}

func (h *Handler) UpdateCompetitorProfile(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCompetitorProfile(c.Param("id"), updates) {
		response.NotFound(c, "竞品不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteCompetitorProfile(c *gin.Context) {
	if !h.repo.DeleteCompetitorProfile(c.Param("id")) {
		response.NotFound(c, "竞品不存在")
		return
	}
	response.OK(c, nil)
}

// ── 竞品客户 ──

func (h *Handler) GetCompetitorCustomers(c *gin.Context) {
	items := h.repo.GetCompetitorCustomers(c.Query("competitorId"), c.Query("status"))
	if items == nil {
		items = []model.CompetitorCustomer{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateCompetitorCustomer(c *gin.Context) {
	var cc model.CompetitorCustomer
	if err := c.ShouldBindJSON(&cc); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if cc.CompanyName == "" {
		response.Fail(c, http.StatusBadRequest, "公司名称不能为空")
		return
	}
	if cc.CompetitorID != "" && h.repo.GetCompetitorProfile(cc.CompetitorID) == nil {
		response.NotFound(c, "竞品不存在")
		return
	}
	if err := h.repo.CreateCompetitorCustomer(&cc); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建竞品客户失败")
		return
	}
	response.Created(c, cc)
}

func (h *Handler) UpdateCompetitorCustomer(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCompetitorCustomer(c.Param("id"), updates) {
		response.NotFound(c, "竞品客户不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteCompetitorCustomer(c *gin.Context) {
	if !h.repo.DeleteCompetitorCustomer(c.Param("id")) {
		response.NotFound(c, "竞品客户不存在")
		return
	}
	response.OK(c, nil)
}

// ── 触达记录 ──

func (h *Handler) GetCompetitorReaches(c *gin.Context) {
	items := h.repo.GetCompetitorReaches(c.Query("customerId"))
	if items == nil {
		items = []model.CompetitorReach{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateCompetitorReach(c *gin.Context) {
	var rc model.CompetitorReach
	if err := c.ShouldBindJSON(&rc); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	cust := h.repo.GetCompetitorCustomer(rc.CustomerID)
	if cust == nil {
		response.NotFound(c, "竞品客户不存在")
		return
	}
	user := c.MustGet("user").(*model.User)
	rc.Operator = user.Name
	if rc.ReachedAt == "" {
		rc.ReachedAt = time.Now().Format("2006-01-02 15:04")
	}
	if err := h.repo.CreateCompetitorReach(&rc); err != nil {
		response.Fail(c, http.StatusInternalServerError, "记录触达失败")
		return
	}
	h.repo.UpdateCompetitorCustomer(cust.ID, map[string]interface{}{
		"reach_count":   cust.ReachCount + 1,
		"last_reach_at": rc.ReachedAt,
		"status":        "contacting",
	})
	response.Created(c, rc)
}

// ConvertCompetitorCustomerToLead 竞品客户一键转线索（来源 compete）
func (h *Handler) ConvertCompetitorCustomerToLead(c *gin.Context) {
	cust := h.repo.GetCompetitorCustomer(c.Param("id"))
	if cust == nil {
		response.NotFound(c, "竞品客户不存在")
		return
	}
	if cust.ConvertedLeadID != "" {
		response.Fail(c, http.StatusBadRequest, "该客户已转过线索")
		return
	}
	if cust.Phone == "" && cust.ContactName == "" {
		response.Fail(c, http.StatusBadRequest, "缺少联系人/电话，无法转线索")
		return
	}
	compName := ""
	if cust.CompetitorID != "" {
		if cp := h.repo.GetCompetitorProfile(cust.CompetitorID); cp != nil {
			compName = cp.Name
		}
	}
	phone := cust.Phone
	if phone == "" {
		phone = "-"
	}
	contact := cust.ContactName
	if contact == "" {
		contact = "-"
	}
	if _, dup := h.repo.CheckLeadDuplicate(phone, cust.CompanyName); dup {
		response.Fail(c, http.StatusConflict, "已存在相同线索")
		return
	}
	lead := model.Lead{
		ID:            fmt.Sprintf("lead-%d", time.Now().UnixNano()),
		CompanyName:   cust.CompanyName,
		ContactName:   contact,
		Phone:         phone,
		Region:        cust.Region,
		Industry:      cust.Industry,
		SourcePrimary: "compete",
		SourceActivity: compName,
		Demand:        fmt.Sprintf("在用竞品产品：%s；痛点：%s", cust.UsingProduct, cust.PainPoint),
		Status:        "new",
		CreatedAt:     time.Now().Format("2006-01-02"),
	}
	if err := h.repo.CreateLead(lead); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建线索失败")
		return
	}
	h.repo.UpdateCompetitorCustomer(cust.ID, map[string]interface{}{
		"converted_lead_id": lead.ID,
		"status":            "converted",
	})
	if created := h.repo.GetLead(lead.ID); created != nil {
		h.rescoreLead(created, "竞品客户转线索评分")
		if created.OwnerID == "" {
			h.autoAssignLead(created)
		}
	}
	response.Created(c, h.repo.GetLead(lead.ID))
}
