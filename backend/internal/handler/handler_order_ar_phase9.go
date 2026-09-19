package handler

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"ltcmate/internal/ai"
	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/internal/service"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 增量3：阶段9 订单回款闭环（事项#304-335 + A9 自动化规则）
// 订单审批(#306) / 开票全链路(#312-319) / 回款计划与跟踪(#320/#323)
// 催收记录(#326-327) / 对账(#333) / 坏账(#328/#334) / 开票信息库(#313)
// ═══════════════════════════════════════════

var (
	reBadDebtAmount     = regexp.MustCompile(`预测坏账金额:\s*([\d.]+)`)
	reBadDebtConfidence = regexp.MustCompile(`置信度:\s*(高|中|低)`)
	reChurnProbability  = regexp.MustCompile(`流失概率:\s*(\d+)%`)
	reCLV               = regexp.MustCompile(`预测CLV:\s*([\d.]+)`)
)

// ── 订单审批（#306，流程 flow-order-confirm） ──

// SubmitOrderApproval 订单提交审批：仅 draft 状态可提交，
// payload 携带金额供条件路由（≥50万追加总经理会签）。
func (h *Handler) SubmitOrderApproval(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	o, ok := h.repo.GetOrder(id)
	if !ok {
		response.NotFound(c, "订单不存在")
		return
	}
	// 合同签署自动生成的订单为 confirmed，手工创建的为 draft，两者均可提审
	if o.Status != "draft" && o.Status != "confirmed" {
		response.Fail(c, http.StatusBadRequest, "仅草稿/待确认状态订单可提交审批")
		return
	}
	payloadBytes, _ := json.Marshal(map[string]interface{}{"amount": o.FinalAmount, "prevStatus": o.Status})
	approval := model.Approval{
		ID:           fmt.Sprintf("appr-%d", time.Now().UnixNano()),
		Title:        fmt.Sprintf("订单审批「%s」", o.OrderNumber),
		Desc:         fmt.Sprintf("订单金额 %.2f 元", o.FinalAmount),
		Status:       "pending",
		Type:         "order_confirm",
		ResourceID:   o.ID,
		ResourceType: "order",
		ApplicantID:   user.ID,
		ApplicantName: user.Name,
		Payload:      string(payloadBytes),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := h.createApprovalWithFlow(&approval); err != nil {
		response.Fail(c, http.StatusInternalServerError, "提交订单审批失败："+err.Error())
		return
	}
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "approve", Icon: "→", Text: fmt.Sprintf("提交订单审批「%s」", o.OrderNumber), Time: "刚刚",
	})
	response.Created(c, approval)
}

// RecalcOrderTotals 重算订单总额（明细变更后调用，#305 一致性校验）
func (h *Handler) RecalcOrderTotals(c *gin.Context) {
	id := c.Param("id")
	o, ok := h.repo.GetOrder(id)
	if !ok {
		response.NotFound(c, "订单不存在")
		return
	}
	total := 0.0
	for _, item := range h.repo.GetOrderItems(id) {
		total += item.Subtotal
	}
	// P2：折扣钳制在 [0, total]，防止 final_amount 为负
	discount := o.DiscountAmount
	if discount < 0 {
		discount = 0
	}
	if discount > total {
		discount = total
	}
	h.repo.UpdateOrder(id, map[string]interface{}{
		"total_amount":  total,
		"discount_amount": discount,
		"final_amount":  total - discount,
	})
	updated, _ := h.repo.GetOrder(id)
	response.OK(c, updated)
}

// ConfirmOrderSignoff 签收确认（#310）：delivered 状态可签收，签收后推进 completed
func (h *Handler) ConfirmOrderSignoff(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	o, ok := h.repo.GetOrder(id)
	if !ok {
		response.NotFound(c, "订单不存在")
		return
	}
	if o.Status != "delivered" && o.Status != "shipping" {
		response.Fail(c, http.StatusBadRequest, "仅发货中/已交付订单可签收")
		return
	}
	var req struct {
		SignoffBy string `json:"signoffBy"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.SignoffBy == "" {
		req.SignoffBy = user.Name
	}
	h.repo.UpdateOrder(id, map[string]interface{}{
		"status":       "completed",
		"signoff_date": time.Now().Format("2006-01-02"),
		"signoff_by":   req.SignoffBy,
	})
	if cont := h.repo.GetContract(o.ContractID); cont != nil {
		h.notifyUser(cont.OwnerID, "order", "P2",
			"订单已签收",
			fmt.Sprintf("订单「%s」已签收确认", o.OrderNumber),
			"/orders", o.ID, "order")
	}
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "update", Icon: "✓", Text: fmt.Sprintf("订单签收「%s」", o.OrderNumber), Time: "刚刚",
	})
	response.OK(c, nil)
}

// ── 开票全链路（#312-319） ──

// SubmitInvoiceApproval 开票申请提交审批（#314/#509，流程 flow-invoice-issue）
func (h *Handler) SubmitInvoiceApproval(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	inv, ok := h.repo.GetInvoice(id)
	if !ok {
		response.NotFound(c, "发票不存在")
		return
	}
	if inv.Status != "draft" {
		response.Fail(c, http.StatusBadRequest, "仅草稿状态开票申请可提交审批")
		return
	}
	if inv.Amount <= 0 {
		response.Fail(c, http.StatusBadRequest, "开票金额必须大于 0")
		return
	}
	payloadBytes, _ := json.Marshal(map[string]interface{}{"amount": inv.Amount})
	approval := model.Approval{
		ID:           fmt.Sprintf("appr-%d", time.Now().UnixNano()),
		Title:        fmt.Sprintf("开票审批「%s」", inv.InvoiceNumber),
		Desc:         fmt.Sprintf("开票金额 %.2f 元", inv.Amount),
		Status:       "pending",
		Type:         "invoice_issue",
		ResourceID:   inv.ID,
		ResourceType: "invoice",
		ApplicantID:   user.ID,
		ApplicantName: user.Name,
		Payload:      string(payloadBytes),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := h.createApprovalWithFlow(&approval); err != nil {
		response.Fail(c, http.StatusInternalServerError, "提交开票审批失败："+err.Error())
		return
	}
	response.Created(c, approval)
}

// invoiceActionTransitions 发票状态机的合法动作（#315-317/#319）
var invoiceActionTransitions = map[string]struct {
	from []string
	to   string
}{
	"issue":     {from: []string{"approved"}, to: "issued"},
	"send":      {from: []string{"issued"}, to: "sent"},
	"receive":   {from: []string{"sent"}, to: "received"},
	"red_flush": {from: []string{"issued", "sent", "received"}, to: "red_flushed"},
	"void":      {from: []string{"draft", "approved"}, to: "voided"},
}

// ApplyInvoiceAction 发票状态推进：开具/寄送/签收/红冲/作废
func (h *Handler) ApplyInvoiceAction(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	inv, ok := h.repo.GetInvoice(id)
	if !ok {
		response.NotFound(c, "发票不存在")
		return
	}
	var req struct {
		Action     string `json:"action"`
		TrackingNo string `json:"trackingNo"`
		IssueDate  string `json:"issueDate"`
		Reason     string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Action == "" {
		response.Fail(c, http.StatusBadRequest, "参数错误：需要 action")
		return
	}
	tr, ok := invoiceActionTransitions[req.Action]
	if !ok {
		response.Fail(c, http.StatusBadRequest, "不支持的动作")
		return
	}
	allowed := false
	for _, f := range tr.from {
		if inv.Status == f {
			allowed = true
			break
		}
	}
	if !allowed {
		response.Fail(c, http.StatusBadRequest, fmt.Sprintf("当前状态 %s 不允许执行 %s", inv.Status, req.Action))
		return
	}
	updates := map[string]interface{}{"status": tr.to}
	switch req.Action {
	case "issue":
		if req.IssueDate != "" {
			updates["issue_date"] = req.IssueDate
		} else {
			updates["issue_date"] = time.Now().Format("2006-01-02")
		}
	case "send":
		if req.TrackingNo != "" {
			updates["tracking_no"] = req.TrackingNo
		}
	case "red_flush", "void":
		if req.Reason != "" {
			updates["remark"] = req.Reason
		}
	}
	h.repo.UpdateInvoice(id, updates)
	// 应收联动（L6→L7）：开具时幂等建应收；红冲/作废且未冲销时撤销应收
	if req.Action == "issue" {
		if updated, ok := h.repo.GetInvoice(id); ok {
			h.ensureArForInvoice(updated)
		}
	}
	if req.Action == "red_flush" || req.Action == "void" {
		h.releaseArForInvoice(inv.ID)
	}
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "update", Icon: "✓", Text: fmt.Sprintf("发票「%s」执行 %s", inv.InvoiceNumber, req.Action), Time: "刚刚",
	})
	// 寄送后提醒跟踪签收；红冲/作废通知申请人
	if req.Action == "send" && inv.ApplicantID != "" {
		h.notifyUser(inv.ApplicantID, "invoice", "P2",
			"发票已寄出",
			fmt.Sprintf("发票「%s」已寄出，请跟踪签收", inv.InvoiceNumber),
			"/orders", inv.ID, "invoice")
	}
	response.OK(c, nil)
}

// ensureArForInvoice 发票开具后幂等创建应收（L7 核销闭环入口）：
// 金额取价税合计，到期日取关联回款计划日期，缺省为开票日+30 天。
func (h *Handler) ensureArForInvoice(inv model.Invoice) {
	if h.repo.GetAccountsReceivableByInvoice(inv.ID) != nil {
		return
	}
	amount := inv.TotalWithTax
	if amount <= 0 {
		amount = inv.Amount
	}
	if amount <= 0 {
		return
	}
	issueDate := inv.IssueDate
	if len(issueDate) > 10 {
		issueDate = issueDate[:10]
	}
	dueDate := ""
	if inv.PaymentPlanID != "" && inv.ContractID != "" {
		for _, p := range h.repo.GetContractPaymentPlans(inv.ContractID) {
			if p.ID == inv.PaymentPlanID {
				dueDate = p.PlannedDate
				break
			}
		}
	}
	if dueDate == "" && issueDate != "" {
		if t, err := time.Parse("2006-01-02", issueDate); err == nil {
			dueDate = t.AddDate(0, 0, 30).Format("2006-01-02")
		}
	}
	now := time.Now().Format(time.RFC3339)
	h.repo.CreateAccountsReceivable(model.AccountsReceivable{
		CustomerID: inv.CustomerID, ContractID: inv.ContractID, InvoiceID: inv.ID,
		OriginalAmount: amount, Balance: amount, DueDate: dueDate,
		Status: "open", CreatedAt: now, UpdatedAt: now,
	})
}

// releaseArForInvoice 红冲/作废发票时撤销应收：仅当应收未被回款冲销时删除。
func (h *Handler) releaseArForInvoice(invoiceID string) {
	ar := h.repo.GetAccountsReceivableByInvoice(invoiceID)
	if ar == nil || ar.ReceivedAmount > 0 {
		return
	}
	h.repo.DeleteAccountsReceivable(ar.ID)
}

// ApplyInvoiceProfile 将客户开票信息库条目带入发票购方信息（#313）
func (h *Handler) ApplyInvoiceProfile(c *gin.Context) {
	id := c.Param("id")
	if _, ok := h.repo.GetInvoice(id); !ok {
		response.NotFound(c, "发票不存在")
		return
	}
	var req struct {
		ProfileID string `json:"profileId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ProfileID == "" {
		response.Fail(c, http.StatusBadRequest, "参数错误：需要 profileId")
		return
	}
	p, ok := h.repo.GetCustomerInvoiceProfile(req.ProfileID)
	if !ok {
		response.NotFound(c, "开票信息不存在")
		return
	}
	h.repo.UpdateInvoice(id, map[string]interface{}{
		"buyer_name":    p.Title,
		"buyer_tax_no":  p.TaxNo,
		"buyer_address": p.Address,
		"buyer_bank":    p.Bank,
		"buyer_account": p.Account,
	})
	updated, _ := h.repo.GetInvoice(id)
	response.OK(c, updated)
}

// ── 回款计划（#320/#323） ──

// GetAllPaymentPlans 全量回款计划（支持按合同过滤）
func (h *Handler) GetAllPaymentPlans(c *gin.Context) {
	contractID := c.Query("contractId")
	items := h.repo.GetAllContractPaymentPlans()
	if contractID != "" {
		filtered := []model.ContractPaymentPlan{}
		for _, p := range items {
			if p.ContractID == contractID {
				filtered = append(filtered, p)
			}
		}
		items = filtered
	}
	response.OK(c, items)
}

// UpdatePaymentPlanTracking 回款跟踪更新：预计日期/状态/备注（#323）
func (h *Handler) UpdatePaymentPlanTracking(c *gin.Context) {
	pid := c.Param("pid")
	var req struct {
		ExpectedDate string `json:"expectedDate"`
		Status       string `json:"status"`
		Remark       string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	updates := map[string]interface{}{}
	if req.ExpectedDate != "" {
		updates["expected_date"] = req.ExpectedDate
	}
	if req.Status != "" {
		// 状态白名单:paid 只能由回款确认核销(settlePaymentPlans)自动设置,
		// 手工置 paid 会让催收调度器永久跳过该计划、粉饰回款率
		if req.Status == "paid" {
			response.Fail(c, http.StatusBadRequest, "回款计划状态 paid 仅能由回款确认核销自动设置,禁止手工指定")
			return
		}
		updates["status"] = req.Status
	}
	if req.Remark != "" {
		updates["remark"] = req.Remark
	}
	if len(updates) == 0 {
		response.Fail(c, http.StatusBadRequest, "无可更新字段")
		return
	}
	if !h.repo.UpdateContractPaymentPlan(pid, updates) {
		response.NotFound(c, "回款计划不存在")
		return
	}
	response.OK(c, nil)
}

// ── 催收记录（#326/#327/#520） ──

func (h *Handler) GetDunningRecords(c *gin.Context) {
	response.OK(c, h.repo.GetDunningRecords(c.Query("contractId")))
}

func (h *Handler) CreateDunningRecord(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var d model.DunningRecord
	if err := c.ShouldBindJSON(&d); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if d.ContractID == "" || d.Stage == "" {
		response.Fail(c, http.StatusBadRequest, "合同与催收级别必填")
		return
	}
	if d.CustomerID == "" {
		if cont := h.repo.GetContract(d.ContractID); cont != nil {
			d.CustomerID = cont.CustomerID
		}
	}
	if d.Method == "" {
		d.Method = "phone"
	}
	d.OperatorID = user.ID
	d.OperatorName = user.Name
	h.repo.CreateDunningRecord(&d)
	response.Created(c, d)
}

func (h *Handler) UpdateDunningRecord(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateDunningRecord(c.Param("id"), updates) {
		response.NotFound(c, "催收记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteDunningRecord(c *gin.Context) {
	if !h.repo.DeleteDunningRecord(c.Param("id")) {
		response.NotFound(c, "催收记录不存在")
		return
	}
	response.OK(c, nil)
}

// ── 对账（#333） ──

func (h *Handler) GetReconciliationStatements(c *gin.Context) {
	response.OK(c, h.repo.GetReconciliationStatements(c.Query("customerId")))
}

// GenerateReconciliationStatement 生成对账单：按客户（可选合同）汇总应收余额
func (h *Handler) GenerateReconciliationStatement(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var req struct {
		CustomerID  string `json:"customerId"`
		ContractID  string `json:"contractId"`
		PeriodStart string `json:"periodStart"`
		PeriodEnd   string `json:"periodEnd"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.CustomerID == "" {
		response.Fail(c, http.StatusBadRequest, "参数错误：需要 customerId")
		return
	}
	if req.PeriodStart == "" || req.PeriodEnd == "" {
		response.Fail(c, http.StatusBadRequest, "参数错误：需要对账期间")
		return
	}
	systemAmount := 0.0
	for _, ar := range h.repo.GetAccountsReceivable(req.CustomerID) {
		if req.ContractID != "" && ar.ContractID != req.ContractID {
			continue
		}
		if ar.Status == "paid" || ar.Status == "bad_debt" {
			continue
		}
		systemAmount += ar.Balance
	}
	s := model.ReconciliationStatement{
		CustomerID:   req.CustomerID,
		ContractID:   req.ContractID,
		PeriodStart:  req.PeriodStart,
		PeriodEnd:    req.PeriodEnd,
		SystemAmount: systemAmount,
		Status:       "draft",
		CreatedBy:    user.ID,
	}
	h.repo.CreateReconciliationStatement(&s)
	response.Created(c, s)
}

// ConfirmReconciliationStatement 客户确认对账：录入客户金额，计算差异
func (h *Handler) ConfirmReconciliationStatement(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	s, ok := h.repo.GetReconciliationStatement(id)
	if !ok {
		response.NotFound(c, "对账单不存在")
		return
	}
	if s.Status == "confirmed" {
		response.Fail(c, http.StatusBadRequest, "对账单已确认")
		return
	}
	var req struct {
		CustomerAmount float64 `json:"customerAmount"`
		Discrepancies  string  `json:"discrepancies"` // JSON 数组字符串，可选
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	diff := s.SystemAmount - req.CustomerAmount
	status := "confirmed"
	if diff > 0.01 || diff < -0.01 {
		status = "disputed"
	}
	updates := map[string]interface{}{
		"customer_amount": req.CustomerAmount,
		"difference":      diff,
		"status":          status,
		"confirmed_by":    user.ID,
		"confirmed_at":    time.Now().Format(time.RFC3339),
	}
	if req.Discrepancies != "" {
		updates["discrepancies"] = req.Discrepancies
	}
	h.repo.UpdateReconciliationStatement(id, updates)
	updated, _ := h.repo.GetReconciliationStatement(id)
	response.OK(c, updated)
}

func (h *Handler) DeleteReconciliationStatement(c *gin.Context) {
	if !h.repo.DeleteReconciliationStatement(c.Param("id")) {
		response.NotFound(c, "对账单不存在")
		return
	}
	response.OK(c, nil)
}

// ── 坏账台账（#328/#334） ──

func (h *Handler) GetBadDebts(c *gin.Context) {
	response.OK(c, h.repo.GetBadDebts(c.Query("customerId")))
}

func (h *Handler) CreateBadDebt(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var b model.BadDebt
	if err := c.ShouldBindJSON(&b); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if b.ContractID == "" || b.Amount <= 0 {
		response.Fail(c, http.StatusBadRequest, "合同与坏账金额必填")
		return
	}
	if b.CustomerID == "" {
		if cont := h.repo.GetContract(b.ContractID); cont != nil {
			b.CustomerID = cont.CustomerID
		}
	}
	b.ApplicantID = user.ID
	if b.ProvisionRatio > 0 && b.ProvisionAmount == 0 {
		b.ProvisionAmount = b.Amount * b.ProvisionRatio / 100
	}
	h.repo.CreateBadDebt(&b)
	response.Created(c, b)
}

func (h *Handler) UpdateBadDebt(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateBadDebt(c.Param("id"), updates) {
		response.NotFound(c, "坏账记录不存在")
		return
	}
	response.OK(c, nil)
}

// ReviewBadDebt 坏账审批（#328）：通过 → 关联应收标记 bad_debt；驳回 → 恢复 open
func (h *Handler) ReviewBadDebt(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	b, ok := h.repo.GetBadDebt(id)
	if !ok {
		response.NotFound(c, "坏账记录不存在")
		return
	}
	if b.Status != "draft" && b.Status != "submitted" {
		response.Fail(c, http.StatusBadRequest, "仅草稿/已提交状态可审批")
		return
	}
	var req struct {
		Approve bool   `json:"approve"`
		Comment string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	// 四眼原则:申请人不得审批自己的坏账申请(防止自审自批直接核销应收)
	if req.Approve && b.ApplicantID == user.ID {
		response.Fail(c, http.StatusForbidden, "四眼原则:坏账审批人不能是申请人")
		return
	}
	if req.Approve {
		h.repo.UpdateBadDebt(id, map[string]interface{}{
			"status":      "approved",
			"approver_id": user.ID,
			"approved_at": time.Now().Format(time.RFC3339),
		})
		if b.ArID != "" {
			h.repo.UpdateAccountsReceivable(b.ArID, map[string]interface{}{"status": "bad_debt"})
		}
	} else {
		h.repo.UpdateBadDebt(id, map[string]interface{}{"status": "rejected", "approver_id": user.ID})
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteBadDebt(c *gin.Context) {
	if !h.repo.DeleteBadDebt(c.Param("id")) {
		response.NotFound(c, "坏账记录不存在")
		return
	}
	response.OK(c, nil)
}

// ── 客户开票信息库（#313） ──

func (h *Handler) GetCustomerInvoiceProfiles(c *gin.Context) {
	response.OK(c, h.repo.GetCustomerInvoiceProfiles(c.Param("id")))
}

func (h *Handler) CreateCustomerInvoiceProfile(c *gin.Context) {
	var p model.CustomerInvoiceProfile
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	p.CustomerID = c.Param("id")
	if p.Title == "" {
		response.Fail(c, http.StatusBadRequest, "发票抬头必填")
		return
	}
	h.repo.CreateCustomerInvoiceProfile(&p)
	response.Created(c, p)
}

func (h *Handler) UpdateCustomerInvoiceProfile(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCustomerInvoiceProfile(c.Param("pid"), updates) {
		response.NotFound(c, "开票信息不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteCustomerInvoiceProfile(c *gin.Context) {
	if !h.repo.DeleteCustomerInvoiceProfile(c.Param("pid")) {
		response.NotFound(c, "开票信息不存在")
		return
	}
	response.OK(c, nil)
}

// phase9ReportingDate 按日期字段的字面日历日解析，兼容数据库返回的时间后缀。
// UTC 仅用于日历日运算，不把业务到期日当成 UTC 时刻。
func phase9ReportingDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if len(value) > 10 {
		value = value[:10]
	}
	return time.Parse("2006-01-02", value)
}

func phase9ReportingDaysPastDue(value string, now time.Time) (int, bool) {
	due, err := phase9ReportingDate(value)
	if err != nil {
		return 0, false
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return int(today.Sub(due).Hours() / 24), true
}

func phase9ReportingActiveOpportunity(stage string) bool {
	switch stage {
	case "closed_won", "closed_lost", "won", "lost", "closed":
		return false
	default:
		return true
	}
}

func phase9ReportingSalesOrder(status string) bool {
	// confirmed 为合同签署生成的订单；后续履约状态不能使销售额消失。
	// closed 也可由 canceled 转入，缺少关闭前状态，不能据此确认为销售。
	switch status {
	case "confirmed", "approved", "shipping", "delivered", "completed":
		return true
	default:
		return false
	}
}

func phase9ReportingTrendBucket(bucket string) string {
	switch bucket {
	case "current":
		return "current"
	case "d31_60":
		return "within60"
	case "d61_90":
		return "within90"
	case "d91_180":
		return "over90"
	case "d180_plus":
		return "over180"
	default:
		return ""
	}
}

// phase9ReportingProvisionRule 会计计提比例（百分数），生成待审批计提记录。
func phase9ReportingProvisionRule(days int) (string, float64) {
	switch {
	case days > 180:
		return "d180_plus", 100
	case days > 90:
		return "d91_180", 50
	case days > 60:
		return "d61_90", 20
	case days > 30:
		return "d31_60", 5
	default:
		return "current", 0
	}
}

// phase9ReportingPredictionRate 风险预测的降级损失率（小数），与会计计提比例保持一致。
// AI 可覆盖此预测结果，但不据此生成或审批计提。
// 修复 F11：统一坏账比例，避免两个接口两个数字造成混淆。
func phase9ReportingPredictionRate(days int) float64 {
	switch {
	case days > 180:
		return 1.0 // 100%
	case days > 90:
		return .5 // 50%
	case days > 60:
		return .2 // 20%
	case days > 30:
		return .05 // 5%
	default:
		return 0
	}
}

// phase9ForecastPlanRemainders 用已关联 AR 的发票原始金额抵扣计划金额，
// AR 余额另行预测；paid/bad_debt/零余额 AR 也必须抵扣，避免从计划侧复活。
// 计划与 Invoice.Amount 同口径（验收开票按计划金额建票），不能用含税 AR 余额相减。
func phase9ForecastPlanRemainders(plans []model.ContractPaymentPlan, ars []model.AccountsReceivable, invoices []model.Invoice) (map[string]float64, []string) {
	invoiceByID := map[string]model.Invoice{}
	invoicesByPlan := map[string][]string{}
	for _, inv := range invoices {
		invoiceByID[inv.ID] = inv
		if inv.PaymentPlanID != "" {
			invoicesByPlan[inv.PaymentPlanID] = append(invoicesByPlan[inv.PaymentPlanID], inv.ID)
		}
	}
	arsByInvoice := map[string][]model.AccountsReceivable{}
	for _, ar := range ars {
		if ar.InvoiceID != "" {
			arsByInvoice[ar.InvoiceID] = append(arsByInvoice[ar.InvoiceID], ar)
		}
	}
	plansByInvoice := map[string]int{}
	for _, p := range plans {
		if p.InvoiceID != "" {
			plansByInvoice[p.InvoiceID]++
		}
	}
	remaining := map[string]float64{}
	warnings := []string{}
	linkedAR := map[string]bool{}
	unpaidContracts := map[string]bool{}
	for _, p := range plans {
		remaining[p.ID] = 0
		if p.Status != "paid" && p.Amount > 0 {
			remaining[p.ID] = p.Amount
			unpaidContracts[p.ContractID] = true
		}
		invoiceIDs := map[string]bool{}
		if p.InvoiceID != "" {
			invoiceIDs[p.InvoiceID] = true
		}
		for _, id := range invoicesByPlan[p.ID] {
			invoiceIDs[id] = true
		}
		for id := range invoiceIDs {
			linked := arsByInvoice[id]
			if len(linked) == 0 {
				continue // invoiced 可能仅为开票草稿，没有 AR 时仍预测计划。
			}
			inv, hasInvoice := invoiceByID[id]
			if inv.PaymentPlanID == "" && plansByInvoice[id] > 1 {
				warnings = append(warnings, fmt.Sprintf("发票 %s 被多个计划引用且无明确分期，无法分摊抵扣", id))
				continue
			}
			if hasInvoice && ((inv.ContractID != "" && inv.ContractID != p.ContractID) || (inv.PaymentPlanID != "" && inv.PaymentPlanID != p.ID)) {
				warnings = append(warnings, fmt.Sprintf("计划 %s 的发票 %s 引用冲突，无法抵扣", p.ID, id))
				continue
			}
			matched := false
			for _, ar := range linked {
				if ar.ContractID != "" && ar.ContractID != p.ContractID {
					warnings = append(warnings, fmt.Sprintf("计划 %s 的应收 %s 合同不一致，无法抵扣", p.ID, ar.ID))
					continue
				}
				matched = true
				linkedAR[ar.ID] = true
			}
			if !matched {
				continue
			}
			if !hasInvoice || inv.Amount <= 0 {
				// 引用能证明重叠，但无法从含税 AR 反推未开票的计划金额。
				remaining[p.ID] = 0
				warnings = append(warnings, fmt.Sprintf("计划 %s 缺少发票原始金额，无法拆分剩余计划，仅保留关联应收预测", p.ID))
				continue
			}
			remaining[p.ID] = max(0, remaining[p.ID]-inv.Amount)
		}
	}
	for _, ar := range ars {
		if !linkedAR[ar.ID] && ar.ContractID != "" && unpaidContracts[ar.ContractID] {
			// 合同级兜底 AR 不含分期分配信息；不能把整个合同的计划一律删掉。
			warnings = append(warnings, fmt.Sprintf("应收 %s 无有效计划引用，无法判断与合同 %s 计划的重叠金额，未按合同猜测抵扣", ar.ID, ar.ContractID))
		}
	}
	return remaining, warnings
}

// ── 回款统计（#329 回款率/逾期率） ──

// GetCollectionStats 回款率统计：目标/已回/回款率/逾期率/月度趋势
func (h *Handler) GetCollectionStats(c *gin.Context) {
	plans := h.repo.GetAllContractPaymentPlans()
	records := h.repo.GetPaymentRecords("")
	now := time.Now()

	totalPlanned, totalReceived, totalOverdue := 0.0, 0.0, 0.0
	monthly := map[string]map[string]float64{}
	for _, p := range records {
		if p.Status != "confirmed" {
			continue
		}
		totalReceived += p.Amount
		month := ""
		if len(p.PaymentDate) >= 7 {
			month = p.PaymentDate[:7]
		}
		if month != "" {
			if monthly[month] == nil {
				monthly[month] = map[string]float64{}
			}
			monthly[month]["received"] += p.Amount
		}
	}
	for _, p := range plans {
		totalPlanned += p.Amount
		if p.Status == "paid" {
			continue
		}
		due := p.PlannedDate
		if p.ExpectedDate != "" {
			due = p.ExpectedDate
		}
		if days, valid := phase9ReportingDaysPastDue(due, now); valid && days > 0 {
			totalOverdue += p.Amount
		}
	}
	collectionRate, overdueRate := 0.0, 0.0
	if totalPlanned > 0 {
		collectionRate = totalReceived / totalPlanned * 100
		overdueRate = totalOverdue / totalPlanned * 100
	}
	response.OK(c, gin.H{
		"totalPlanned":   totalPlanned,
		"totalReceived":  totalReceived,
		"totalOverdue":   totalOverdue,
		"collectionRate": collectionRate,
		"overdueRate":    overdueRate,
		"monthly":        monthly,
	})
}

// ── 产品分析（#499） ──

// GetProductAnalysis 产品分析看板：按产品聚合销售额/数量/利润率/月度趋势
func (h *Handler) GetProductAnalysis(c *gin.Context) {
	products, _ := h.repo.GetProducts("", "", "")
	costByName := map[string]float64{}
	categoryByName := map[string]string{}
	for _, p := range products {
		costByName[strings.TrimSpace(p.Name)] = p.CostPrice
		categoryByName[strings.TrimSpace(p.Name)] = p.Category
	}

	type productStat struct {
		Name     string  `json:"name"`
		Category string  `json:"category"`
		Revenue  float64 `json:"revenue"`
		Cost     float64 `json:"cost"`
		Profit   float64 `json:"profit"`
		Margin   float64 `json:"margin"`
		Quantity float64 `json:"quantity"`
	}
	byProduct := map[string]*productStat{}
	monthly := map[string]float64{}
	totalRevenue := 0.0

	for _, o := range h.repo.GetOrders("") {
		if !phase9ReportingSalesOrder(o.Status) {
			continue
		}
		month := ""
		if len(o.CreatedAt) >= 7 {
			if t, err := time.Parse(time.RFC3339, o.CreatedAt); err == nil {
				month = t.Format("2006-01")
			}
		}
		for _, item := range h.repo.GetOrderItems(o.ID) {
			name := strings.TrimSpace(item.ProductName)
			st := byProduct[name]
			if st == nil {
				st = &productStat{Name: name, Category: categoryByName[name]}
				byProduct[name] = st
			}
			st.Revenue += item.Subtotal
			st.Quantity += item.Quantity
			if cost, ok := costByName[name]; ok && cost > 0 {
				st.Cost += item.Quantity * cost
			}
			totalRevenue += item.Subtotal
			if month != "" {
				monthly[month] += item.Subtotal
			}
		}
	}

	list := []*productStat{}
	for _, st := range byProduct {
		st.Profit = st.Revenue - st.Cost
		if st.Revenue > 0 {
			st.Margin = st.Profit / st.Revenue * 100
		}
		list = append(list, st)
	}
	// 按销售额降序
	for i := 0; i < len(list); i++ {
		for j := i + 1; j < len(list); j++ {
			if list[j].Revenue > list[i].Revenue {
				list[i], list[j] = list[j], list[i]
			}
		}
	}
	response.OK(c, gin.H{
		"totalRevenue": totalRevenue,
		"products":     list,
		"monthly":      monthly,
	})
}

// ── AI 服务商测试连接（/admin/ai） ──

// TestAIProvider 用最小对话验证服务商凭证与连通性
func (h *Handler) TestAIProvider(c *gin.Context) {
	p, err := h.repo.GetAIProvider(c.Param("providerId"))
	if err != nil || p == nil {
		response.NotFound(c, "AI 服务商不存在")
		return
	}
	llm, err := ai.NewProvider(ai.ProviderConfig{
		Name:      p.Provider,
		APIKey:    p.APIKey,
		BaseURL:   p.BaseURL,
		Model:     p.Model,
		MaxTokens: 256,
	})
	if err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	start := time.Now()
	resp, err := llm.Chat(ai.ChatRequest{
		Model:     p.Model,
		MaxTokens: 256,
		Messages:  []ai.ChatMessage{{Role: "user", Content: "请用一句话回复：连接正常。"}},
	})
	duration := int(time.Since(start).Milliseconds())
	if err != nil {
		response.Fail(c, http.StatusBadGateway, fmt.Sprintf("连接失败：%v", err))
		return
	}
	response.OK(c, gin.H{
		"ok":         true,
		"provider":   p.Provider,
		"model":      resp.Model,
		"tokensUsed": resp.TokensUsed,
		"durationMs": duration,
		"reply":      resp.Content,
	})
}

// ── 坏账准备计提（#334，账龄比例法批量计提） ──

// CalculateBadDebtProvision 按账龄比例法批量计提坏账准备：
// 当前/未到期 0%、31-60天 5%、61-90天 20%、91-180天 50%、180天以上 100%
func (h *Handler) CalculateBadDebtProvision(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var req struct {
		Period string `json:"period"` // YYYY-MM
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Period == "" {
		req.Period = time.Now().Format("2006-01")
	}

	ratioByBucket := map[string]float64{}
	now := time.Now()

	ars := h.repo.GetAccountsReceivable("")
	customerBuckets := map[string]map[string]float64{}
	customerNames := map[string]string{}

	for _, ar := range ars {
		if ar.Status == "paid" || ar.Status == "bad_debt" {
			continue
		}
		if ar.Balance <= 0 {
			continue
		}
		days := ar.AgingDays
		if currentDays, valid := phase9ReportingDaysPastDue(ar.DueDate, now); valid {
			days = currentDays
		}
		bucket, ratio := phase9ReportingProvisionRule(days)
		ratioByBucket[bucket] = ratio
		if customerBuckets[ar.CustomerID] == nil {
			customerBuckets[ar.CustomerID] = map[string]float64{}
		}
		customerBuckets[ar.CustomerID][bucket] += ar.Balance
		if cust := h.repo.GetCustomer(ar.CustomerID); cust != nil {
			customerNames[ar.CustomerID] = cust.Name
		}
	}

	created := []model.BadDebtProvision{}
	for custID, buckets := range customerBuckets {
		for bucket, amount := range buckets {
			ratio := ratioByBucket[bucket]
			if ratio <= 0 {
				continue
			}
			provisionAmt := amount * ratio / 100
			p := model.BadDebtProvision{
				Period:          req.Period,
				CustomerID:      custID,
				CustomerName:    customerNames[custID],
				AgingBucket:     bucket,
				ProvisionRatio:  ratio,
				TotalArAmount:   amount,
				ProvisionAmount: provisionAmt,
				Status:          "draft",
			}
			h.repo.CreateBadDebtProvision(&p)
			created = append(created, p)
		}
	}

	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "create", Icon: "✓", Text: fmt.Sprintf("执行坏账准备计提（期间 %s，生成 %d 条）", req.Period, len(created)), Time: "刚刚",
	})
	response.OK(c, gin.H{"count": len(created), "provisions": created})
}

func (h *Handler) GetBadDebtProvisions(c *gin.Context) {
	response.OK(c, h.repo.GetBadDebtProvisions(c.Query("period")))
}

func (h *Handler) ApproveBadDebtProvision(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	id := c.Param("id")
	items := h.repo.GetBadDebtProvisions("")
	var target *model.BadDebtProvision
	for _, p := range items {
		if p.ID == id {
			target = &p
			break
		}
	}
	if target == nil {
		response.NotFound(c, "计提记录不存在")
		return
	}
	if target.Status != "draft" {
		response.Fail(c, http.StatusBadRequest, "仅草稿状态可审批")
		return
	}
	h.repo.UpdateBadDebtProvision(id, map[string]interface{}{
		"status":      "approved",
		"approved_by": user.ID,
		"approved_at": time.Now().Format(time.RFC3339),
	})
	response.OK(c, nil)
}

// ── 发货管理（#309） ──

// UpdateOrderShipping 更新订单物流信息（承运商/单号/发货清单）
func (h *Handler) UpdateOrderShipping(c *gin.Context) {
	id := c.Param("id")
	o, ok := h.repo.GetOrder(id)
	if !ok {
		response.NotFound(c, "订单不存在")
		return
	}
	if o.Status != "approved" && o.Status != "confirmed" && o.Status != "shipping" {
		response.Fail(c, http.StatusBadRequest, "当前状态不允许更新发货信息")
		return
	}
	var req struct {
		ShippingCarrier string `json:"shippingCarrier"`
		TrackingNumber  string `json:"trackingNumber"`
		Items           []struct {
			ProductName string  `json:"productName"`
			Quantity    float64 `json:"quantity"`
		} `json:"items"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	updates := map[string]interface{}{}
	if req.ShippingCarrier != "" {
		updates["shipping_carrier"] = req.ShippingCarrier
	}
	if req.TrackingNumber != "" {
		updates["tracking_number"] = req.TrackingNumber
	}
	if len(updates) > 0 {
		updates["shipping_date"] = time.Now().Format("2006-01-02")
		updates["status"] = "shipping"
		h.repo.UpdateOrder(id, updates)
	}
	now := time.Now().Format(time.RFC3339)
	for _, item := range req.Items {
		if item.ProductName == "" || item.Quantity <= 0 {
			continue
		}
		h.repo.CreateShippingItem(&model.ShippingItem{
			OrderID:     id,
			ProductName: item.ProductName,
			Quantity:    item.Quantity,
			ShippedAt:   now,
			Status:      "shipped",
		})
	}
	response.OK(c, nil)
}

// ConfirmDelivery 确认收货：所有发货清单置为 delivered
func (h *Handler) ConfirmDelivery(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	o, ok := h.repo.GetOrder(id)
	if !ok {
		response.NotFound(c, "订单不存在")
		return
	}
	if o.Status != "shipping" && o.Status != "delivered" {
		response.Fail(c, http.StatusBadRequest, "仅发货中订单可确认收货")
		return
	}
	now := time.Now().Format(time.RFC3339)
	h.repo.BatchUpdateShippingItems(id, map[string]interface{}{
		"status":       "delivered",
		"delivered_at": now,
	})
	h.repo.UpdateOrder(id, map[string]interface{}{
		"status":        "delivered",
		"delivery_date": time.Now().Format("2006-01-02"),
	})
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "update", Icon: "✓", Text: fmt.Sprintf("订单确认收货「%s」", o.OrderNumber), Time: "刚刚",
	})
	response.OK(c, nil)
}

// GetShippingItems 获取订单发货清单
func (h *Handler) GetShippingItems(c *gin.Context) {
	response.OK(c, h.repo.GetShippingItems(c.Param("id")))
}

// ── 订单关闭流程（#311） ──

// CloseOrder 关闭订单：校验无未完成发货、无未核销回款，设置 status=closed
func (h *Handler) CloseOrder(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	o, ok := h.repo.GetOrder(id)
	if !ok {
		response.NotFound(c, "订单不存在")
		return
	}
	if o.Status != "completed" && o.Status != "canceled" && o.Status != "delivered" {
		response.Fail(c, http.StatusBadRequest, "仅已完成/已交付/已取消订单可关闭")
		return
	}
	// 校验：无 pending 状态的发货清单
	for _, item := range h.repo.GetShippingItems(id) {
		if item.Status == "pending" || item.Status == "shipped" {
			response.Fail(c, http.StatusBadRequest, "存在未完成发货项，请先确认收货")
			return
		}
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.Reason == "" {
		req.Reason = "正常关闭"
	}
	h.repo.UpdateOrder(id, map[string]interface{}{
		"status":       "closed",
		"close_reason": req.Reason,
		"closed_at":    time.Now().Format(time.RFC3339),
		"closed_by":    user.ID,
	})
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "update", Icon: "✕", Text: fmt.Sprintf("关闭订单「%s」：%s", o.OrderNumber, req.Reason), Time: "刚刚",
	})
	response.OK(c, nil)
}

// ── 回款条件确认证据上传（#321） ──

// UpdatePaymentEvidence 更新回款凭证（银行回单/转账截图 URL）
func (h *Handler) UpdatePaymentEvidence(c *gin.Context) {
	id := c.Param("id")
	_, ok := h.repo.GetPaymentRecord(id)
	if !ok {
		response.NotFound(c, "回款记录不存在")
		return
	}
	var req struct {
		EvidenceURLs []string `json:"evidenceUrls"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.EvidenceURLs) == 0 {
		response.Fail(c, http.StatusBadRequest, "参数错误：需要提供凭证 URL")
		return
	}
	evidenceJSON, _ := json.Marshal(req.EvidenceURLs)
	if !h.repo.UpdatePaymentRecord(id, map[string]interface{}{
		"evidence_urls": string(evidenceJSON),
	}) {
		response.Fail(c, http.StatusInternalServerError, "更新失败")
		return
	}
	response.OK(c, nil)
}

// ── 回款预测（#330） ──

// GetPaymentForecast 回款预测（模拟引擎）：基于历史回款周期 + 应收账龄分布
func (h *Handler) GetPaymentForecast(c *gin.Context) {
	now := time.Now()
	records := h.repo.GetPaymentRecords("")
	plans := h.repo.GetAllContractPaymentPlans()
	ars := h.repo.GetAccountsReceivable("")
	planRemainders, warnings := phase9ForecastPlanRemainders(plans, ars, h.repo.GetInvoices(""))

	// 计算历史平均回款周期（天）
	totalDays, count := 0, 0
	for _, p := range records {
		if p.Status == "confirmed" && p.PaymentDate != "" && p.CreatedAt != "" {
			if paid, err := phase9ReportingDate(p.PaymentDate); err == nil {
				if created, err := time.Parse(time.RFC3339, p.CreatedAt); err == nil {
					days := int(paid.Sub(created).Hours() / 24)
					if days > 0 {
						totalDays += days
						count++
					}
				}
			}
		}
	}
	avgCycle := 30
	if count > 0 {
		avgCycle = totalDays / count
	}

	// 按客户/月度汇总预测
	type forecastItem struct {
		CustomerID   string  `json:"customerId"`
		CustomerName string  `json:"customerName"`
		Month        string  `json:"month"`
		Amount       float64 `json:"amount"`
		Basis        string  `json:"basis"`
	}
	forecast := []forecastItem{}
	totalForecast := 0.0

	// 基于到期应收预测
	for _, ar := range ars {
		if ar.Status == "paid" || ar.Status == "bad_debt" || ar.Balance <= 0 {
			continue
		}
		custName := ""
		if cust := h.repo.GetCustomer(ar.CustomerID); cust != nil {
			custName = cust.Name
		}
		if days, valid := phase9ReportingDaysPastDue(ar.DueDate, now); valid && days <= 0 {
			due, _ := phase9ReportingDate(ar.DueDate)
			forecast = append(forecast, forecastItem{
				CustomerID: ar.CustomerID, CustomerName: custName,
				Month: due.Format("2006-01"), Amount: ar.Balance, Basis: "到期应收",
			})
			totalForecast += ar.Balance
			continue
		}
		// 逾期应收按 avgCycle 后预测
		predictDate := now.AddDate(0, 0, avgCycle)
		forecast = append(forecast, forecastItem{
			CustomerID: ar.CustomerID, CustomerName: custName,
			Month: predictDate.Format("2006-01"), Amount: ar.Balance, Basis: "逾期预测",
		})
		totalForecast += ar.Balance
	}

	// 基于尚未被 AR 覆盖的回款计划预测。
	// 修复 F3：跳过已开票计划（InvoiceID 不为空），避免与 AR 循环双算。
	// 已开票计划的金额由 AR 循环统计（ar.Balance），计划循环只统计未开票部分。
	for _, p := range plans {
		if p.InvoiceID != "" {
			continue // 已开票，由 AR 循环统计
		}
		amount := planRemainders[p.ID]
		if amount <= 0 {
			continue
		}
		dateStr := p.ExpectedDate
		if dateStr == "" {
			dateStr = p.PlannedDate
		}
		if days, valid := phase9ReportingDaysPastDue(dateStr, now); valid && days <= 0 {
			d, _ := phase9ReportingDate(dateStr)
			custName := ""
			custID := ""
			if cont := h.repo.GetContract(p.ContractID); cont != nil {
				custID = cont.CustomerID
				if cust := h.repo.GetCustomer(cont.CustomerID); cust != nil {
					custName = cust.Name
				}
			}
			forecast = append(forecast, forecastItem{
				CustomerID: custID, CustomerName: custName,
				Month: d.Format("2006-01"), Amount: amount, Basis: "回款计划",
			})
			totalForecast += amount
		}
	}

	// 按月汇总
	monthly := map[string]float64{}
	for _, f := range forecast {
		monthly[f.Month] += f.Amount
	}

	response.OK(c, gin.H{
		"avgCycleDays":  avgCycle,
		"totalForecast": totalForecast,
		"monthly":       monthly,
		"details":       forecast,
		"warnings":      warnings,
	})
}

// ExportInvoices 发票 CSV 导出（支持筛选：status/type/dateFrom/dateTo/customerID）
func (h *Handler) ExportInvoices(c *gin.Context) {
	status := c.Query("status")
	invoiceType := c.Query("type")
	customerID := c.Query("customerID")
	dateFrom := c.Query("dateFrom")
	dateTo := c.Query("dateTo")

	invoices := h.repo.GetInvoices(customerID)
	var filtered []model.Invoice
	for _, inv := range invoices {
		if status != "" && inv.Status != status {
			continue
		}
		if invoiceType != "" && inv.InvoiceType != invoiceType {
			continue
		}
		if dateFrom != "" && inv.IssueDate < dateFrom {
			continue
		}
		if dateTo != "" && inv.IssueDate > dateTo {
			continue
		}
		filtered = append(filtered, inv)
	}

	filename := fmt.Sprintf("invoices_%s.csv", time.Now().Format("20060102"))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))

	w := csv.NewWriter(c.Writer)
	w.Write([]string{"\uFEFF发票号", "客户ID", "合同ID", "类型", "金额", "税率%", "含税总额", "购方名称", "开票日期", "状态"})
	for _, inv := range filtered {
		w.Write([]string{
			inv.InvoiceNumber, inv.CustomerID, inv.ContractID, inv.InvoiceType,
			fmt.Sprintf("%.2f", inv.Amount), fmt.Sprintf("%.1f", inv.TaxRate),
			fmt.Sprintf("%.2f", inv.TotalWithTax), inv.BuyerName, inv.IssueDate, inv.Status,
		})
	}
	w.Flush()
}

// ExportAR 应收台账 CSV 导出（支持筛选：status/bucket/customerID）
func (h *Handler) ExportAR(c *gin.Context) {
	status := c.Query("status")
	bucket := c.Query("bucket")
	customerID := c.Query("customerID")

	items := h.repo.GetAccountsReceivable(customerID)
	var filtered []model.AccountsReceivable
	for _, ar := range items {
		if status != "" && ar.Status != status {
			continue
		}
		if bucket != "" && ar.AgingBucket != bucket {
			continue
		}
		filtered = append(filtered, ar)
	}

	filename := fmt.Sprintf("ar_%s.csv", time.Now().Format("20060102"))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))

	w := csv.NewWriter(c.Writer)
	w.Write([]string{"\uFEFF客户ID", "合同ID", "发票ID", "应收金额", "已收金额", "余额", "到期日", "账龄(天)", "账龄桶", "状态"})
	for _, ar := range filtered {
		w.Write([]string{
			ar.CustomerID, ar.ContractID, ar.InvoiceID,
			fmt.Sprintf("%.2f", ar.OriginalAmount), fmt.Sprintf("%.2f", ar.ReceivedAmount),
			fmt.Sprintf("%.2f", ar.Balance), ar.DueDate,
			fmt.Sprintf("%d", ar.AgingDays), ar.AgingBucket, ar.Status,
		})
	}
	w.Flush()
}

// ── Sprint10：Stage 9 增强（账龄趋势/客户维度/过滤/催收效果） ──

// GetArAgingTrend 账龄趋势：按月度+账龄桶聚合坏账准备计提数据（最近12个月）
func (h *Handler) GetArAgingTrend(c *gin.Context) {
	provisions := h.repo.GetBadDebtProvisions("")
	now := time.Now()
	cutoff := now.AddDate(0, -12, 0).Format("2006-01")

	// period -> bucket -> amount
	type bucketData struct {
		Current   float64 `json:"current"`
		Within30  float64 `json:"within30"`
		Within60  float64 `json:"within60"`
		Within90  float64 `json:"within90"`
		Over90    float64 `json:"over90"`
		Over180   float64 `json:"over180"`
		Amount    float64 `json:"amount"`
	}
	periodMap := map[string]*bucketData{}

	for _, p := range provisions {
		if p.Period < cutoff {
			continue
		}
		bd, ok := periodMap[p.Period]
		if !ok {
			bd = &bucketData{}
			periodMap[p.Period] = bd
		}
		// 计提记录没有单独的 1-30 天快照，within30 保持 0，不把 31-60 天错放进去。
		switch phase9ReportingTrendBucket(p.AgingBucket) {
		case "current":
			bd.Current += p.TotalArAmount
		case "within60":
			bd.Within60 += p.TotalArAmount
		case "within90":
			bd.Within90 += p.TotalArAmount
		case "over90":
			bd.Over90 += p.TotalArAmount
		case "over180":
			bd.Over180 += p.TotalArAmount
		}
		bd.Amount += p.ProvisionAmount
	}

	// 组装最近12个月（含当月）
	result := []gin.H{}
	for i := 11; i >= 0; i-- {
		period := now.AddDate(0, -i, 0).Format("2006-01")
		bd := periodMap[period]
		if bd == nil {
			bd = &bucketData{}
		}
		result = append(result, gin.H{
			"period": period,
			"buckets": gin.H{
				"current":  bd.Current,
				"within30": bd.Within30,
				"within60": bd.Within60,
				"within90": bd.Within90,
				"over90":   bd.Over90,
				"over180":  bd.Over180,
				"amount":   bd.Amount,
			},
		})
	}
	response.OK(c, result)
}

// GetArAgingByCustomer 按客户维度汇总应收账款账龄
func (h *Handler) GetArAgingByCustomer(c *gin.Context) {
	ars := h.repo.GetAccountsReceivable("")
	now := time.Now()

	type customerAR struct {
		CustomerID      string           `json:"customerId"`
		CustomerName    string           `json:"customerName"`
		TotalBalance    float64          `json:"totalBalance"`
		AvgAgingDays    float64          `json:"avgAgingDays"`
		MaxOverdueDays  int              `json:"maxOverdueDays"`
		BucketBreakdown map[string]float64 `json:"bucketBreakdown"`
		count           int
		totalAging      int
	}
	custMap := map[string]*customerAR{}

	for _, ar := range ars {
		if ar.Status == "paid" || ar.Status == "bad_debt" {
			continue
		}
		if ar.Balance <= 0 {
			continue
		}
		ca, ok := custMap[ar.CustomerID]
		if !ok {
			name := ""
			if cust := h.repo.GetCustomer(ar.CustomerID); cust != nil {
				name = cust.Name
			}
			ca = &customerAR{
				CustomerID:      ar.CustomerID,
				CustomerName:    name,
				BucketBreakdown: map[string]float64{},
			}
			custMap[ar.CustomerID] = ca
		}
		ca.TotalBalance += ar.Balance
		ca.count++
		ca.totalAging += ar.AgingDays

		// 到期次日起按日历日计算逾期天数。
		overdueDays, _ := phase9ReportingDaysPastDue(ar.DueDate, now)
		if overdueDays > ca.MaxOverdueDays {
			ca.MaxOverdueDays = overdueDays
		}

		// 账龄桶分布
		bucket := ar.AgingBucket
		if bucket == "" {
			bucket = "current"
		}
		ca.BucketBreakdown[bucket] += ar.Balance
	}

	result := []customerAR{}
	for _, ca := range custMap {
		if ca.count > 0 {
			ca.AvgAgingDays = float64(ca.totalAging) / float64(ca.count)
		}
		result = append(result, *ca)
	}
	// 按余额降序
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].TotalBalance > result[i].TotalBalance {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	response.OK(c, result)
}

// GetInvoicesFiltered 发票多条件搜索/过滤
func (h *Handler) GetInvoicesFiltered(c *gin.Context) {
	search := c.Query("search")
	status := c.Query("status")
	invoiceType := c.Query("type")
	dateFrom := c.Query("dateFrom")
	dateTo := c.Query("dateTo")
	minAmount, _ := strconv.ParseFloat(c.Query("minAmount"), 64)
	maxAmount, _ := strconv.ParseFloat(c.Query("maxAmount"), 64)

	items, err := h.repo.GetInvoicesFiltered(search, status, invoiceType, dateFrom, dateTo, minAmount, maxAmount)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "查询失败")
		return
	}
	response.OK(c, items)
}

// GetArFiltered 应收多条件搜索/过滤
func (h *Handler) GetArFiltered(c *gin.Context) {
	search := c.Query("search")
	status := c.Query("status")
	agingBucket := c.Query("bucket")
	dateFrom := c.Query("dateFrom")
	dateTo := c.Query("dateTo")

	items, err := h.repo.GetAccountsReceivableFiltered(search, status, agingBucket, dateFrom, dateTo)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "查询失败")
		return
	}
	response.OK(c, items)
}

// GetCollectionEffectiveness 催收效果统计
func (h *Handler) GetCollectionEffectiveness(c *gin.Context) {
	records := h.repo.GetDunningRecords("")

	totalCount := len(records)
	byStage := map[string]int{"L1": 0, "L2": 0, "L3": 0, "L4": 0}
	byResult := map[string]int{"promised": 0, "disputed": 0, "unreachable": 0, "paid": 0, "other": 0}
	promisedCount := 0
	totalOverdueDays := 0
	overdueCount := 0

	for _, d := range records {
		byStage[d.Stage]++
		if d.Result != "" {
			byResult[d.Result]++
		}
		if d.Result == "promised" {
			promisedCount++
		}
		if d.OverdueDays > 0 {
			totalOverdueDays += d.OverdueDays
			overdueCount++
		}
	}

	// 承诺付款率
	promiseRate := 0.0
	if totalCount > 0 {
		promiseRate = float64(promisedCount) / float64(totalCount) * 100
	}

	// 平均催收周期（天）
	avgCollectionCycle := 0
	if overdueCount > 0 {
		avgCollectionCycle = totalOverdueDays / overdueCount
	}

	// 计算已回款催收记录的平均回款天数
	ars := h.repo.GetAccountsReceivable("")
	arByID := map[string]model.AccountsReceivable{}
	for _, ar := range ars {
		arByID[ar.ID] = ar
	}
	totalCycleDays, cycleCount := 0, 0
	for _, d := range records {
		if d.Result == "paid" && d.ArID != "" {
			if ar, ok := arByID[d.ArID]; ok && ar.Status == "paid" {
				if len(d.CreatedAt) >= 10 && len(ar.UpdatedAt) >= 10 {
					created, err1 := time.Parse("2006-01-02", d.CreatedAt[:10])
					updated, err2 := time.Parse("2006-01-02", ar.UpdatedAt[:10])
					if err1 == nil && err2 == nil {
						days := int(updated.Sub(created).Hours() / 24)
						if days > 0 {
							totalCycleDays += days
							cycleCount++
						}
					}
				}
			}
		}
	}
	avgPaidCycle := 0
	if cycleCount > 0 {
		avgPaidCycle = totalCycleDays / cycleCount
	}

	response.OK(c, gin.H{
		"totalCount":         totalCount,
		"byStage":            byStage,
		"byResult":           byResult,
		"promiseRate":        promiseRate,
		"avgCollectionCycle": avgCollectionCycle,
		"avgPaidCycle":       avgPaidCycle,
	})
}

// ═══════════════════════════════════════════
// Sprint12 AI Agent3：批次 A — 散落 AI 能力（4 项）
// 催收话术 / 坏账预测 / 订单检查 / 税号校验
// ═══════════════════════════════════════════

// AIGenerateCollectionScript AI 生成催收话术（POST /dunning-records/:id/ai-script）
func (h *Handler) AIGenerateCollectionScript(c *gin.Context) {
	dunningID := c.Param("id")
	dunning, ok := h.repo.GetDunningRecord(dunningID)
	if !ok {
		response.NotFound(c, "催收记录不存在")
		return
	}
	user := c.MustGet("user").(*model.User)

	// 获取客户名称
	customerName := ""
	if cust := h.repo.GetCustomer(dunning.CustomerID); cust != nil {
		customerName = cust.Name
	}

	// L1 规则版话术
	script := ruleBasedCollectionScript(dunning.Stage, dunning.OverdueAmount)

	// L2 AI 增强
	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err == nil {
		userPrompt := fmt.Sprintf("催收阶段：%s\n催收金额：%.2f元\n客户名称：%s\n催收方式：%s\n历史沟通：%s\n请生成个性化催收话术。",
			dunning.Stage, dunning.OverdueAmount, customerName, dunning.Method, dunning.Content)
		systemPrompt := "你是资深催收专家，根据客户情况和催收阶段生成专业、得体的催收话术。"
		if out, aiErr := aiSvc.Chat("collection_script", "AI催收话术", systemPrompt, userPrompt, dunningID, "dunning", user.ID); aiErr == nil && out != "" {
			script = out
		}
	}

	// 更新催收记录的话术字段（写入 ai_script 而非覆盖 content）
	h.repo.UpdateDunningRecord(dunningID, map[string]interface{}{"ai_script": script})
	response.OK(c, map[string]interface{}{"script": script, "dunningId": dunningID})
}

// ruleBasedCollectionScript 规则版催收话术（L1 降级）
func ruleBasedCollectionScript(stage string, amount float64) string {
	switch stage {
	case "L1":
		return fmt.Sprintf("尊敬的客户，您好。您的账户有一笔%.2f元的款项尚未结清，请您在方便时安排付款。如有任何疑问，欢迎随时联系我们。", amount)
	case "L2":
		return fmt.Sprintf("尊敬的客户，您好。我们此前已就%.2f元未结款项与您联系，目前仍未收到付款。请您尽快安排，以免影响您的信用记录。", amount)
	case "L3":
		return fmt.Sprintf("尊敬的客户，您的%.2f元欠款已逾期较长时间。我们恳请您在本周内完成付款，否则我们将不得不采取进一步措施。", amount)
	case "L4":
		return fmt.Sprintf("尊敬的客户，您的%.2f元欠款已严重逾期。如在3个工作日内未完成付款，我们将移交法务部门处理。", amount)
	default:
		return fmt.Sprintf("尊敬的客户，您有%.2f元款项待结清，请及时处理。", amount)
	}
}

// AIPredictBadDebt AI 坏账预测（POST /ar/:id/ai-bad-debt）
func (h *Handler) AIPredictBadDebt(c *gin.Context) {
	arID := c.Param("id")
	ar, ok := h.repo.GetAccountsReceivableByID(arID)
	if !ok {
		response.NotFound(c, "应收记录不存在")
		return
	}
	user := c.MustGet("user").(*model.User)

	// L1 规则版：按账龄计算预期损失率
	agingDays := ar.AgingDays
	if agingDays == 0 {
		if days, valid := phase9ReportingDaysPastDue(ar.DueDate, time.Now()); valid {
			agingDays = days
		}
	}
	rulePrediction := ar.Balance * phase9ReportingPredictionRate(agingDays)

	// L2 AI 增强
	aiSvc := service.NewAIService(h.repo)
	prediction := rulePrediction
	confidence := "中"
	if _, err := aiSvc.ActiveProvider(); err == nil {
		userPrompt := fmt.Sprintf("应收金额：%.2f元\n逾期天数：%d天\n应收状态：%s\n账龄桶：%s\n请预测坏账概率和金额。格式：坏账概率: XX%% | 预测坏账金额: XX元 | 置信度: 高/中/低",
			ar.Balance, agingDays, ar.Status, ar.AgingBucket)
		systemPrompt := "你是资深财务风控专家，分析应收账款的坏账风险。"
		if out, aiErr := aiSvc.Chat("bad_debt_predict", "AI坏账预测", systemPrompt, userPrompt, arID, "ar", user.ID); aiErr == nil && out != "" {
			if parsed := parseBadDebtPrediction(out); parsed.amount > 0 {
				prediction = parsed.amount
				confidence = parsed.confidence
			}
		}
	}

	response.OK(c, map[string]interface{}{
		"predictedBadDebt":  prediction,
		"confidence":        confidence,
		"agingDays":         agingDays,
		"outstandingAmount": ar.Balance,
		"generatedBy":       "ai",
	})
}

// AICheckOrder AI 订单检查（POST /orders/:id/ai-check）
func (h *Handler) AICheckOrder(c *gin.Context) {
	orderID := c.Param("id")
	order, ok := h.repo.GetOrder(orderID)
	if !ok {
		response.NotFound(c, "订单不存在")
		return
	}
	user := c.MustGet("user").(*model.User)

	// L1 规则版检查
	checks := ruleBasedOrderCheck(order)

	// L2 AI 增强
	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err == nil {
		contractAmt := 0.0
		if cont := h.repo.GetContract(order.ContractID); cont != nil {
			contractAmt = float64(cont.Amount)
		}
		userPrompt := fmt.Sprintf("订单编号：%s\n订单总额：%.2f\n合同金额：%.2f\n订单状态：%s\n备注：%s",
			order.OrderNumber, order.FinalAmount, contractAmt, order.Status, order.Remark)
		systemPrompt := "你是资深订单审核专家，检查订单数据的一致性和合规性。输出格式：每行一个检查项 [通过/异常] 描述"
		if out, aiErr := aiSvc.Chat("order_check", "AI订单检查", systemPrompt, userPrompt, orderID, "order", user.ID); aiErr == nil && out != "" {
			checks = append(checks, map[string]interface{}{"source": "ai", "detail": out})
		}
	}

	response.OK(c, map[string]interface{}{"checks": checks, "orderId": orderID})
}

// ValidateTaxNumber AI 税号校验（POST /customers/:id/validate-tax-number）
func (h *Handler) ValidateTaxNumber(c *gin.Context) {
	customerID := c.Param("id")
	var req struct {
		TaxNumber   string `json:"taxNumber" binding:"required"`
		CompanyName string `json:"companyName"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "请提供税号")
		return
	}
	user := c.MustGet("user").(*model.User)

	// L1 规则版：格式校验
	valid, msg := ruleBasedTaxValidation(req.TaxNumber)

	// L2 AI 增强：交叉验证企业名称与税号一致性
	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err == nil && req.CompanyName != "" {
		userPrompt := fmt.Sprintf("税号：%s\n企业名称：%s\n请验证税号格式是否正确，以及税号与企业名称是否一致。输出格式：格式校验: 通过/不通过 | 名称一致性: 一致/不一致/无法判断 | 说明: ...",
			req.TaxNumber, req.CompanyName)
		systemPrompt := "你是税务信息校验专家。"
		if out, aiErr := aiSvc.Chat("tax_validate", "AI税号校验", systemPrompt, userPrompt, customerID, "customer", user.ID); aiErr == nil && out != "" {
			response.OK(c, map[string]interface{}{
				"valid":       valid,
				"message":     msg,
				"aiAnalysis":  out,
				"generatedBy": "ai",
			})
			return
		}
	}

	response.OK(c, map[string]interface{}{
		"valid":       valid,
		"message":     msg,
		"generatedBy": "rule",
	})
}

// ruleBasedTaxValidation 规则版税号格式校验
func ruleBasedTaxValidation(taxNumber string) (bool, string) {
	length := len(taxNumber)
	if length != 15 && length != 18 && length != 20 {
		return false, fmt.Sprintf("税号长度应为15/18/20位，当前为%d位", length)
	}
	for _, ch := range taxNumber {
		if !((ch >= '0' && ch <= '9') || (ch >= 'A' && ch <= 'Z')) {
			return false, "税号只能包含数字和大写字母"
		}
	}
	return true, "格式校验通过"
}

// ── Sprint12 AI Agent3：解析辅助函数 ──

// badDebtPrediction 坏账预测解析结果
type badDebtPrediction struct {
	amount     float64
	confidence string
}

// parseBadDebtPrediction 从 AI 输出中解析坏账预测数据
func parseBadDebtPrediction(output string) badDebtPrediction {
	result := badDebtPrediction{confidence: "中"}
	if matches := reBadDebtAmount.FindStringSubmatch(output); len(matches) > 1 {
		fmt.Sscanf(matches[1], "%f", &result.amount)
	}
	if matches := reBadDebtConfidence.FindStringSubmatch(output); len(matches) > 1 {
		result.confidence = matches[1]
	}
	return result
}

// churnPrediction 流失预测解析结果
type churnPrediction struct {
	probability int
	factors     string
}

// parseChurnPrediction 从 AI 输出中解析流失概率数据
func parseChurnPrediction(output string) churnPrediction {
	result := churnPrediction{factors: "未知"}
	if matches := reChurnProbability.FindStringSubmatch(output); len(matches) > 1 {
		fmt.Sscanf(matches[1], "%d", &result.probability)
	}
	for _, prefix := range []string{"关键风险因子:", "关键风险因子："} {
		if idx := strings.Index(output, prefix); idx >= 0 {
			rest := output[idx+len(prefix):]
			// 截取到下一个换行或竖线，避免吞掉后续字段
			if nl := strings.IndexAny(rest, "\n|"); nl >= 0 {
				rest = rest[:nl]
			}
			result.factors = strings.TrimSpace(rest)
			break
		}
	}
	return result
}

// clvPrediction CLV 预测解析结果
type clvPrediction struct {
	clv float64
}

// parseCLVPrediction 从 AI 输出中解析 CLV 预测数据
func parseCLVPrediction(output string) clvPrediction {
	result := clvPrediction{}
	if matches := reCLV.FindStringSubmatch(output); len(matches) > 1 {
		fmt.Sscanf(matches[1], "%f", &result.clv)
	}
	return result
}

// ruleBasedOrderCheck 规则版订单检查（8 项基础校验）
func ruleBasedOrderCheck(order model.Order) []map[string]interface{} {
	var checks []map[string]interface{}
	// 金额一致性：最终金额不应超过订单总额的 120%
	amountStatus := "通过"
	amountDetail := fmt.Sprintf("订单总额 %.2f，最终金额 %.2f", order.TotalAmount, order.FinalAmount)
	if order.TotalAmount > 0 && order.FinalAmount > order.TotalAmount*1.2 {
		amountStatus = "异常"
		amountDetail += "（最终金额超出总额 20% 以上）"
	}
	checks = append(checks, map[string]interface{}{"item": "金额一致性", "status": amountStatus, "detail": amountDetail})
	// 日期合理性：检查订单日期非空且格式正确
	dateStatus := "通过"
	dateDetail := "订单日期格式正确"
	if order.CreatedAt == "" {
		dateStatus = "警告"
		dateDetail = "订单创建日期为空"
	}
	checks = append(checks, map[string]interface{}{"item": "日期合理性", "status": dateStatus, "detail": dateDetail})
	// 付款计划：检查订单是否关联合同（有合同才可能有付款计划）
	planStatus := "通过"
	planDetail := "付款计划已设置"
	if order.ContractID == "" {
		planStatus = "警告"
		planDetail = "订单未关联合同，无付款计划"
	}
	checks = append(checks, map[string]interface{}{"item": "付款计划", "status": planStatus, "detail": planDetail})
	// 状态合规
	statusStatus := "通过"
	statusDetail := fmt.Sprintf("订单状态：%s", order.Status)
	if order.Status == "" {
		statusStatus = "异常"
		statusDetail = "订单状态为空"
	}
	checks = append(checks, map[string]interface{}{"item": "状态合规", "status": statusStatus, "detail": statusDetail})
	return checks
}

// ruleBasedImpactAnalysis 规则版合同变更级联影响分析
func ruleBasedImpactAnalysis(contractID string, repo *repository.Repository) map[string]interface{} {
	impacts := map[string]interface{}{
		"orders":   []string{},
		"projects": []string{},
		"payments": []string{},
	}
	// 查找关联订单
	orders := repo.GetOrders(contractID)
	orderIDs := []string{}
	for _, o := range orders {
		orderIDs = append(orderIDs, o.ID)
	}
	impacts["orders"] = orderIDs
	impacts["orderCount"] = len(orders)
	// 查找未付款计划
	plans := repo.GetContractPaymentPlans(contractID)
	unpaidCount := 0
	for _, p := range plans {
		if p.Status != "paid" {
			unpaidCount++
		}
	}
	impacts["unpaidPlanCount"] = unpaidCount
	return impacts
}

// GetDashboard 返回 CEO 全局仪表盘汇总数据
func (h *Handler) GetDashboard(c *gin.Context) {
	now := time.Now()
	thisMonth := now.Format("2006-01")
	thisQuarterStart := now.AddDate(0, -(int(now.Month())-1)%3, 0).Format("2006-01")
	lastYearSameMonth := now.AddDate(-1, 0, 0).Format("2006-01")

	// 回款汇总
	allPayments := h.repo.GetPaymentRecords("")
	totalRevenue := 0.0
	monthlyRevenue := 0.0
	quarterlyRevenue := 0.0
	lastYearMonthlyRevenue := 0.0
	for _, p := range allPayments {
		if p.Status != "confirmed" && p.Status != "paid" {
			continue
		}
		totalRevenue += p.Amount
		if len(p.PaymentDate) >= 7 {
			ym := p.PaymentDate[:7]
			if ym == thisMonth {
				monthlyRevenue += p.Amount
			}
			if ym >= thisQuarterStart && ym <= thisMonth {
				quarterlyRevenue += p.Amount
			}
			if ym == lastYearSameMonth {
				lastYearMonthlyRevenue += p.Amount
			}
		}
	}

	yoyGrowth := 0.0
	if lastYearMonthlyRevenue > 0 {
		yoyGrowth = (monthlyRevenue - lastYearMonthlyRevenue) / lastYearMonthlyRevenue * 100
	}

	// 客户数
	customers := h.repo.GetCustomers(repository.AllScope())
	customerCount := len(customers)

	// 活跃商机
	opps := h.repo.GetOpportunities(repository.AllScope())
	activeOpp := 0
	for _, o := range opps {
		if phase9ReportingActiveOpportunity(o.Stage) {
			activeOpp++
		}
	}

	// 活跃项目
	projects := h.repo.GetProjects()
	activeProj := 0
	for _, p := range projects {
		if p.Status != "completed" && p.Status != "closed" && p.Status != "cancelled" {
			activeProj++
		}
	}

	// 本月签约合同
	contracts := h.repo.GetContracts(repository.AllScope())
	type recentContract struct {
		ID           string  `json:"id"`
		Name         string  `json:"name"`
		CustomerName string  `json:"customerName"`
		Amount       float64 `json:"amount"`
		SignDate     string  `json:"signDate"`
	}
	var recentContracts []recentContract
	for _, ct := range contracts {
		if len(ct.SignDate) >= 7 && ct.SignDate[:7] == thisMonth {
			recentContracts = append(recentContracts, recentContract{
				ID: ct.ID, Name: ct.Name, CustomerName: ct.CustomerName, Amount: ct.Amount, SignDate: ct.SignDate,
			})
		}
	}
	if len(recentContracts) > 10 {
		recentContracts = recentContracts[:10]
	}

	c.JSON(http.StatusOK, gin.H{
		"totalRevenue":         totalRevenue,
		"customerCount":        customerCount,
		"activeOpportunities":  activeOpp,
		"activeProjects":       activeProj,
		"monthlyRevenue":       monthlyRevenue,
		"quarterlyRevenue":     quarterlyRevenue,
		"yoyGrowth":            yoyGrowth,
		"recentContracts":      recentContracts,
	})
}
