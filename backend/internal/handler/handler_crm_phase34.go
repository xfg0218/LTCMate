package handler

import (
	"fmt"
	"net/http"
	"sort"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"

	"github.com/gin-gonic/gin"
)

// ═══════════════════════════════════════════
// 阶段三/四补强 Handlers（2026-08-04）
// 客户开发 #58/#63/#65/#78/#79/#80/#82/#84
// 商机建立 #94/#103/#108/#111/#117/#118/#119/#121
// ═══════════════════════════════════════════

// ── #58 客户团队 ──

func (h *Handler) GetCustomerTeam(c *gin.Context) {
	response.OK(c, h.repo.GetCustomerTeam(c.Param("id")))
}

func (h *Handler) AddCustomerTeamMember(c *gin.Context) {
	customerID := c.Param("id")
	cust := h.repo.GetCustomer(customerID)
	if cust == nil {
		response.NotFound(c, "客户不存在")
		return
	}
	var m model.CustomerTeamMember
	if err := c.ShouldBindJSON(&m); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if m.UserID == "" || m.Role == "" {
		response.Fail(c, http.StatusBadRequest, "成员与角色不能为空")
		return
	}
	// 自动填充姓名
	if m.UserName == "" {
		for _, u := range h.repo.GetUsers() {
			if u.ID == m.UserID {
				m.UserName = u.Name
				break
			}
		}
	}
	// 重复校验
	for _, exist := range h.repo.GetCustomerTeam(customerID) {
		if exist.UserID == m.UserID {
			response.Fail(c, http.StatusBadRequest, "该成员已在客户团队中")
			return
		}
	}
	m.CustomerID = customerID
	if err := h.repo.CreateCustomerTeamMember(&m); err != nil {
		response.Fail(c, http.StatusInternalServerError, "添加失败")
		return
	}
	h.notifyUser(m.UserID, "system", "P2", "您已加入客户团队",
		fmt.Sprintf("您已被加入客户「%s」的协同团队（角色：%s）", cust.Name, m.Role),
		"/customers/"+customerID, customerID, "customer")
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: h.currentUserID(c),
		Type: "update", Icon: "👥", Text: fmt.Sprintf("客户「%s」团队新增成员 %s（%s）", cust.Name, m.UserName, m.Role), Time: "刚刚",
	})
	// 战略/重点客户首次组队 → 通知负责人
	if len(h.repo.GetCustomerTeam(customerID)) == 1 && (cust.Tier == "strategic" || cust.Tier == "key" || cust.Level == "S" || cust.Level == "A") {
		h.notifyUser(cust.OwnerID, "system", "P2", "客户团队已组建",
			fmt.Sprintf("战略/重点客户「%s」已组建客户团队，可在客户详情查看", cust.Name),
			"/customers/"+customerID, customerID, "customer")
	}
	response.Created(c, m)
}

func (h *Handler) RemoveCustomerTeamMember(c *gin.Context) {
	mid := c.Param("mid")
	// 先查成员用于通知
	for _, m := range h.repo.GetCustomerTeam(c.Param("id")) {
		if m.ID == mid {
			h.repo.DeleteCustomerTeamMember(mid)
			h.notifyUser(m.UserID, "system", "P3", "您已退出客户团队",
				"您已被移出客户协同团队", "/customers", c.Param("id"), "customer")
			response.OK(c, nil)
			return
		}
	}
	response.NotFound(c, "团队成员不存在")
}

// ── #80 客户价值评估（CLV） ──

func (h *Handler) GetCustomerValue(c *gin.Context) {
	customerID := c.Param("id")
	if h.repo.GetCustomer(customerID) == nil {
		response.NotFound(c, "客户不存在")
		return
	}
	// P2：只读计算，不再每次请求回写客户记录
	response.OK(c, h.repo.ComputeCustomerValue(customerID))
}

func (h *Handler) GetCustomerValueRanking(c *gin.Context) {
	limit := 20
	fmt.Sscanf(c.DefaultQuery("limit", "20"), "%d", &limit)
	// P2：读时计算+内存排序，消除"每次 GET 全量重算并写库"
	custs := h.repo.GetAllCustomersRaw()
	for i := range custs {
		b := h.repo.ComputeCustomerValue(custs[i].ID)
		custs[i].CLVValue = b.CLV
		custs[i].CLVLevel = b.Level
	}
	sort.SliceStable(custs, func(i, j int) bool { return custs[i].CLVValue > custs[j].CLVValue })
	if limit > 0 && len(custs) > limit {
		custs = custs[:limit]
	}
	response.OK(c, custs)
}

// ── #84 客户流失预警 ──

func (h *Handler) GetCustomerChurnAlerts(c *gin.Context) {
	h.repo.RefreshAllCustomerChurn()
	var alerts []model.Customer
	for _, cust := range h.repo.GetAllCustomersRaw() {
		if cust.ChurnRisk == "yellow" || cust.ChurnRisk == "red" {
			cc := cust
			h.loadCustomerChurnJSON(&cc)
			alerts = append(alerts, cc)
		}
	}
	// 红色在前
	sort.SliceStable(alerts, func(i, j int) bool {
		if (alerts[i].ChurnRisk == "red") != (alerts[j].ChurnRisk == "red") {
			return alerts[i].ChurnRisk == "red"
		}
		return alerts[i].Name < alerts[j].Name
	})
	if alerts == nil {
		alerts = []model.Customer{}
	}
	response.OK(c, alerts)
}

// loadCustomerChurnJSON 仅加载流失信号（避免整客户 JSON 反序列化开销的简化版）
func (h *Handler) loadCustomerChurnJSON(cust *model.Customer) {
	// GetCustomer 内部已调用 loadCustomerJSON，这里通过重新取回填充信号
	full := h.repo.GetCustomer(cust.ID)
	if full != nil {
		cust.ChurnSignals = full.ChurnSignals
	}
}

func (h *Handler) RefreshCustomerChurn(c *gin.Context) {
	customerID := c.Param("id")
	full := h.repo.GetCustomer(customerID)
	if full == nil {
		response.NotFound(c, "客户不存在")
		return
	}
	level, signals := h.repo.ComputeChurnRisk(full)
	h.repo.SaveCustomerChurn(customerID, full.ChurnRisk, level, signals)
	response.OK(c, gin.H{"churnRisk": level, "churnSignals": signals})
}

// ── #82 客户分群 ──

func (h *Handler) GetCustomerSegments(c *gin.Context) {
	response.OK(c, h.repo.GetCustomerSegments())
}

func (h *Handler) CreateCustomerSegment(c *gin.Context) {
	var s model.CustomerSegment
	if err := c.ShouldBindJSON(&s); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if s.Name == "" {
		response.Fail(c, http.StatusBadRequest, "分群名称不能为空")
		return
	}
	user := h.getCurrentUser(c)
	if user != nil {
		s.CreatedBy = user.ID
		s.CreatedByName = user.Name
	}
	if err := h.repo.CreateCustomerSegment(&s); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建失败")
		return
	}
	// 立即求值成员数
	members := h.repo.EvaluateSegment(s.Rules)
	h.repo.UpdateCustomerSegment(s.ID, map[string]interface{}{"member_count": len(members)})
	response.Created(c, h.repo.GetCustomerSegment(s.ID))
}

func (h *Handler) UpdateCustomerSegment(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCustomerSegment(id, updates) {
		response.NotFound(c, "分群不存在")
		return
	}
	if _, ok := updates["rules"]; ok {
		if seg := h.repo.GetCustomerSegment(id); seg != nil {
			h.repo.UpdateCustomerSegment(id, map[string]interface{}{"member_count": len(h.repo.EvaluateSegment(seg.Rules))})
		}
	}
	response.OK(c, h.repo.GetCustomerSegment(id))
}

func (h *Handler) DeleteCustomerSegment(c *gin.Context) {
	if !h.repo.DeleteCustomerSegment(c.Param("id")) {
		response.NotFound(c, "分群不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetSegmentMembers(c *gin.Context) {
	seg := h.repo.GetCustomerSegment(c.Param("id"))
	if seg == nil {
		response.NotFound(c, "分群不存在")
		return
	}
	members := h.repo.EvaluateSegment(seg.Rules)
	h.repo.UpdateCustomerSegment(seg.ID, map[string]interface{}{"member_count": len(members)})
	response.OK(c, gin.H{"segment": seg, "members": members})
}

// ── #94 商机查重 ──

func (h *Handler) CheckOpportunityDuplicate(c *gin.Context) {
	response.OK(c, h.repo.CheckOpportunityDuplicate(c.Query("customerId"), c.Query("name")))
}

// ── #103 商机价值评估 ──

func (h *Handler) SaveOpportunityValueAssessment(c *gin.Context) {
	id := c.Param("id")
	opp := h.repo.GetOpportunity(id)
	if opp == nil {
		response.NotFound(c, "商机不存在")
		return
	}
	var req struct {
		EstGrossMargin  *float64 `json:"estGrossMargin"`
		StrategicValue  string   `json:"strategicValue"` // high/mid/low
		DerivativeValue string   `json:"derivativeValue"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	margin := 0.0
	if req.EstGrossMargin != nil {
		margin = *req.EstGrossMargin
	}

	// 综合价值评级：战略价值优先，其次毛利率
	rating := "low"
	switch {
	case req.StrategicValue == "high" || margin >= 30:
		rating = "high"
	case req.StrategicValue == "mid" || margin >= 15:
		rating = "mid"
	}

	updates := map[string]interface{}{"value_rating": rating}
	if req.EstGrossMargin != nil {
		updates["est_gross_margin"] = *req.EstGrossMargin
	}
	if req.StrategicValue != "" {
		updates["strategic_value"] = req.StrategicValue
	}
	updates["derivative_value"] = req.DerivativeValue
	// 战略价值=高 → 分级不低于 B（文档规则）
	if req.StrategicValue == "high" && (opp.OppGrade == "C" || opp.OppGrade == "D" || opp.OppGrade == "") {
		updates["opp_grade"] = "B"
	}
	h.repo.UpdateOpportunity(id, updates)

	user := h.getCurrentUser(c)
	if user != nil {
		h.repo.CreateActivity(model.Activity{
			ID: newSeqID("act"), UserID: user.ID,
			Type: "update", Icon: "★", Text: fmt.Sprintf("商机「%s」完成价值评估，综合评级 %s", opp.Name, rating), Time: "刚刚",
		})
	}
	response.OK(c, h.repo.GetOpportunity(id))
}

// ── #111 行动任务 ──

func (h *Handler) GetActionTasks(c *gin.Context) {
	response.OK(c, h.repo.GetActionTasks(c.Query("opportunityId"), c.Query("customerId"), c.Query("assigneeId"), c.Query("status")))
}

func (h *Handler) CreateActionTask(c *gin.Context) {
	var t model.ActionTask
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if t.Title == "" {
		response.Fail(c, http.StatusBadRequest, "任务标题不能为空")
		return
	}
	user := h.getCurrentUser(c)
	if user != nil {
		t.CreatedBy = user.ID
		t.CreatedByName = user.Name
	}
	if err := h.repo.CreateActionTask(&t); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建失败")
		return
	}
	if t.AssigneeID != "" {
		h.notifyUser(t.AssigneeID, "task", "P2", "您有新的行动任务",
			fmt.Sprintf("任务「%s」已指派给您%s", t.Title, dueText(t.DueDate)),
			actionTaskURL(&t), t.ID, "task")
	}
	response.Created(c, t)
}

func dueText(due string) string {
	if due == "" {
		return ""
	}
	return "（截止 " + due + "）"
}

func actionTaskURL(t *model.ActionTask) string {
	if t.OpportunityID != "" {
		return "/opportunities/" + t.OpportunityID
	}
	if t.CustomerID != "" {
		return "/customers/" + t.CustomerID
	}
	return "/workbench"
}

func (h *Handler) UpdateActionTask(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateActionTask(c.Param("id"), updates) {
		response.NotFound(c, "任务不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) CompleteActionTask(c *gin.Context) {
	var req struct {
		Result string `json:"result"`
	}
	_ = c.ShouldBindJSON(&req)
	if !h.repo.UpdateActionTask(c.Param("id"), map[string]interface{}{
		"status": "done",
		"result": req.Result,
	}) {
		response.NotFound(c, "任务不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteActionTask(c *gin.Context) {
	if !h.repo.DeleteActionTask(c.Param("id")) {
		response.NotFound(c, "任务不存在")
		return
	}
	response.OK(c, nil)
}

// ── #119 合作伙伴 ──

func (h *Handler) GetPartners(c *gin.Context) {
	response.OK(c, h.repo.GetPartners(c.Query("status")))
}

func (h *Handler) GetPartner(c *gin.Context) {
	p := h.repo.GetPartner(c.Param("id"))
	if p == nil {
		response.NotFound(c, "合作伙伴不存在")
		return
	}
	response.OK(c, gin.H{"partner": p, "commissions": h.repo.GetPartnerCommissions(p.ID)})
}

func (h *Handler) CreatePartner(c *gin.Context) {
	var p model.Partner
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if p.Name == "" {
		response.Fail(c, http.StatusBadRequest, "伙伴名称不能为空")
		return
	}
	if err := h.repo.CreatePartner(&p); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建失败")
		return
	}
	response.Created(c, p)
}

func (h *Handler) UpdatePartner(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdatePartner(c.Param("id"), updates) {
		response.NotFound(c, "合作伙伴不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeletePartner(c *gin.Context) {
	if !h.repo.DeletePartner(c.Param("id")) {
		response.NotFound(c, "合作伙伴不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetPartnerCommissions(c *gin.Context) {
	response.OK(c, h.repo.GetPartnerCommissions(c.Param("id")))
}

func (h *Handler) MarkCommissionPaid(c *gin.Context) {
	var comm model.PartnerCommission
	found := false
	for _, pc := range h.repo.GetPartnerCommissions("") {
		if pc.ID == c.Param("id") {
			comm = pc
			found = true
			break
		}
	}
	if !found {
		response.NotFound(c, "分成记录不存在")
		return
	}
	h.repo.UpdatePartnerCommission(comm.ID, map[string]interface{}{"status": "paid"})
	response.OK(c, nil)
}

// ── #117/#118 资源协调（技术资源/管理层支持） ──

func (h *Handler) AssignOppResource(c *gin.Context) {
	rid := c.Param("rid")
	var req struct {
		AssigneeID   string `json:"assigneeId"`
		AssigneeName string `json:"assigneeName"`
		Briefing     string `json:"briefing"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if req.AssigneeID == "" {
		response.Fail(c, http.StatusBadRequest, "请选择被分配人")
		return
	}
	if req.AssigneeName == "" {
		for _, u := range h.repo.GetUsers() {
			if u.ID == req.AssigneeID {
				req.AssigneeName = u.Name
				break
			}
		}
	}
	updates := map[string]interface{}{
		"assignee_id":   req.AssigneeID,
		"assignee_name": req.AssigneeName,
		"status":        "assigned",
	}
	if req.Briefing != "" {
		updates["briefing"] = req.Briefing
	}
	if !h.repo.UpdateOppResource(rid, updates) {
		response.NotFound(c, "资源申请不存在")
		return
	}
	h.notifyUser(req.AssigneeID, "task", "P2", "您有新的资源支持任务",
		fmt.Sprintf("一项商机资源支持任务已分配给您%s", briefingHint(req.Briefing)),
		"/opportunities/"+c.Param("id"), rid, "resource")
	response.OK(c, nil)
}

func briefingHint(b string) string {
	if b == "" {
		return ""
	}
	return "（含简报材料，详见商机详情）"
}

func (h *Handler) ReleaseOppResource(c *gin.Context) {
	rid := c.Param("rid")
	var req struct {
		Outcome string `json:"outcome"`
	}
	_ = c.ShouldBindJSON(&req)
	updates := map[string]interface{}{"status": "released"}
	if req.Outcome != "" {
		updates["outcome"] = req.Outcome
	}
	if !h.repo.UpdateOppResource(rid, updates) {
		response.NotFound(c, "资源申请不存在")
		return
	}
	response.OK(c, nil)
}

// ── #121 商机作战地图 ──

func (h *Handler) GetBattleMap(c *gin.Context) {
	id := c.Param("id")
	opp := h.repo.GetOpportunity(id)
	if opp == nil {
		response.NotFound(c, "商机不存在")
		return
	}
	result := gin.H{
		"opportunityId": id,
		"battleStrategy": opp.BattleStrategy,
		"competitors":    h.repo.GetCompetitors(id),
		"contacts":       []model.Contact{},
		"relations":      []model.ContactRelation{},
		"blindSpots":     []string{},
	}
	if cust := h.repo.GetCustomer(opp.CustomerID); cust != nil {
		result["contacts"] = cust.Contacts
		result["relations"] = cust.ContactRelations
		// 盲区检测：EB/TB/UB 关键角色未覆盖
		covered := map[string]bool{}
		for _, contact := range cust.Contacts {
			if contact.Status == "left" {
				continue
			}
			for _, role := range contact.EffectiveRoles() {
				covered[role] = true
			}
		}
		blind := []string{}
		for _, role := range []string{"EB", "TB", "UB"} {
			if !covered[role] {
				blind = append(blind, role)
			}
		}
		result["blindSpots"] = blind
	}
	response.OK(c, result)
}

func (h *Handler) UpdateBattleMap(c *gin.Context) {
	id := c.Param("id")
	if h.repo.GetOpportunity(id) == nil {
		response.NotFound(c, "商机不存在")
		return
	}
	var req struct {
		BattleStrategy string `json:"battleStrategy"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.UpdateOpportunity(id, map[string]interface{}{"battle_strategy": req.BattleStrategy})
	response.OK(c, nil)
}

// currentUserID 当前用户 ID（日志/动态用）
func (h *Handler) currentUserID(c *gin.Context) string {
	if u := h.getCurrentUser(c); u != nil {
		return u.ID
	}
	return "system"
}
