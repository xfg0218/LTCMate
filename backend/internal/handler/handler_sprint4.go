package handler

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"

	"github.com/gin-gonic/gin"
)

// ═══════════════════════════════════════════
// Sprint 4（2026-08-07）
// L9 续约环回贯通：续约商机赢单 → 续约合同草稿（关联原合同）→ 签署回写续约商机 completed
// ═══════════════════════════════════════════

// CloseRenewalWon 续约商机赢单闭环：幂等生成续约合同草稿。
// 金额取 body.finalAmount → 商机 finalAmount → proposedAmount → currentAmount；
// 服务周期取商机 renewalStartDate/EndDate，缺省为原合同到期次日 + renewalPeriodMonths（默认 12）。
func (h *Handler) CloseRenewalWon(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	o, ok := h.repo.GetRenewalOpportunity(id)
	if !ok {
		response.NotFound(c, "续约商机不存在")
		return
	}
	if o.ContractID != "" && h.repo.GetContract(o.ContractID) != nil {
		response.OK(c, gin.H{"contractId": o.ContractID, "reused": true})
		return
	}
	if o.Status == "lost" || o.Status == "canceled" {
		response.Fail(c, http.StatusBadRequest, "已流失/已取消的续约商机不可赢单")
		return
	}
	var body struct {
		FinalAmount float64 `json:"finalAmount"`
	}
	c.ShouldBindJSON(&body)
	amount := body.FinalAmount
	if amount <= 0 {
		amount = o.FinalAmount
	}
	if amount <= 0 {
		amount = o.ProposedAmount
	}
	if amount <= 0 {
		amount = o.CurrentAmount
	}

	// 并发赢单 CAS：仅一方进入建合同流程
	if !h.repo.ClaimRenewalWon(id) {
		if cur, ok2 := h.repo.GetRenewalOpportunity(id); ok2 && cur.ContractID != "" {
			response.OK(c, gin.H{"contractId": cur.ContractID, "reused": true})
			return
		}
		response.OK(c, gin.H{"reused": true})
		return
	}

	orig := h.repo.GetContract(o.OriginalContractID)
	start, end := renewalPeriod(o, orig)
	ownerID := o.OwnerID
	owner := ""
	custName := ""
	if orig != nil {
		if ownerID == "" {
			ownerID = orig.OwnerID
		}
		owner = orig.Owner
		custName = orig.CustomerName
	}
	now := time.Now().Format("2006-01-02")
	cont := model.Contract{
		ID:                    fmt.Sprintf("cont-%d", time.Now().UnixNano()),
		Code:                  fmt.Sprintf("CON-%s-%04d", time.Now().Format("200601"), h.repo.NextBizNumber("contract", time.Now().Format("200601"))),
		Name:                  fmt.Sprintf("续约合同：%s", o.Title),
		CustomerID:            o.CustomerID,
		CustomerName:          custName,
		Amount:                int(amount),
		Status:                "draft",
		Owner:                 owner,
		OwnerID:               ownerID,
		RenewalFromContractID: o.OriginalContractID,
		StartDate:             start,
		EndDate:               end,
		CreatedAt:             now,
	}
	// P0-6：合同创建失败即中断，禁止"续约赢单却无合同"的静默断链
	if err := h.repo.CreateContract(cont); err != nil {
		log.Printf("[P0-6] 续约赢单生成合同失败 renewal=%s: %v", id, err)
		response.Fail(c, http.StatusInternalServerError, "生成续约合同失败")
		return
	}
	h.repo.UpdateRenewalOpportunity(id, map[string]interface{}{
		"contract_id":  cont.ID,
		"final_amount": amount,
	})
	h.repo.CreateRenewalRecord(&model.RenewalRecord{
		ID:           fmt.Sprintf("rrec-%d", time.Now().UnixNano()),
		RenewalID:    o.ID,
		RecordType:   "negotiation",
		Content:      fmt.Sprintf("赢单：已生成续约合同「%s」（%s），金额 %.2f，服务期 %s ~ %s", cont.Name, cont.Code, amount, start, end),
		OperatorID:   user.ID,
		OperatorName: user.Name,
		CreatedAt:    time.Now().Format(time.RFC3339),
	})
	h.notifyUser(ownerID, "contract", "P1", "续约合同草稿已生成",
		fmt.Sprintf("续约商机「%s」赢单，已生成合同草稿「%s」，请完善条款并发起签署审批", o.Title, cont.Name),
		fmt.Sprintf("/contracts/%s", cont.ID), cont.ID, "contract")
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "approve", Icon: "✓", Text: fmt.Sprintf("续约赢单生成合同「%s」", cont.Name), Time: "刚刚",
	})
	response.Created(c, gin.H{"contractId": cont.ID, "code": cont.Code})
}

// renewalPeriod 计算续约合同服务周期。
func renewalPeriod(o model.RenewalOpportunity, orig *model.Contract) (string, string) {
	start := o.RenewalStartDate
	if start == "" {
		if orig != nil && orig.EndDate != "" {
			if t, err := time.ParseInLocation("2006-01-02", orig.EndDate, time.Local); err == nil {
				start = t.AddDate(0, 0, 1).Format("2006-01-02")
			}
		}
		if start == "" {
			start = time.Now().Format("2006-01-02")
		}
	}
	end := o.RenewalEndDate
	if end == "" {
		months := o.RenewalPeriodMonths
		if months <= 0 {
			months = 12
		}
		if t, err := time.ParseInLocation("2006-01-02", start, time.Local); err == nil {
			end = t.AddDate(0, months, -1).Format("2006-01-02")
		}
	}
	return start, end
}

// onRenewalContractSigned Sprint4 L9：续约合同签署联动——续约商机置 completed、
// 回写最终金额，并通知原合同负责人（环回闭环）。
func (h *Handler) onRenewalContractSigned(cont *model.Contract) {
	o, ok := h.repo.GetRenewalOpportunityByContract(cont.ID)
	if !ok {
		return
	}
	if o.Status == "completed" {
		return // 幂等
	}
	h.repo.UpdateRenewalOpportunity(o.ID, map[string]interface{}{
		"status":       "completed",
		"final_amount": float64(cont.Amount),
	})
	h.repo.CreateRenewalRecord(&model.RenewalRecord{
		ID:        fmt.Sprintf("rrec-%d", time.Now().UnixNano()),
		RenewalID: o.ID,
		RecordType: "negotiation",
		Content:   fmt.Sprintf("续约合同「%s」已签署，续约闭环完成", cont.Name),
		CreatedAt: time.Now().Format(time.RFC3339),
	})
	h.notifyUser(o.OwnerID, "contract", "P1", "续约闭环完成",
		fmt.Sprintf("续约合同「%s」已签署（原合同 %s），续约环回闭环", cont.Name, o.OriginalContractID),
		"/renewals", o.ID, "renewal")
}

// CloseUpsellWon 增购商机赢单闭环：生成增购订单或合同变更审批。
// body.action: "new_order"（默认）→ 自动创建增购订单；"amend_contract" → 创建合同变更审批记录
func (h *Handler) CloseUpsellWon(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	o, ok := h.repo.GetUpsellOpportunity(id)
	if !ok {
		response.NotFound(c, "增购商机不存在")
		return
	}
	if o.Status == "won" || o.Status == "lost" || o.Status == "canceled" {
		response.Fail(c, http.StatusBadRequest, "该增购商机已终结，不可重复操作")
		return
	}
	if o.Status != "quoted" && o.Status != "negotiating" {
		response.Fail(c, http.StatusBadRequest, "仅已报价/谈判中状态的增购商机可赢单")
		return
	}
	var body struct {
		FinalAmount float64 `json:"finalAmount"`
		Action      string  `json:"action"`
	}
	c.ShouldBindJSON(&body)
	if body.Action == "" {
		body.Action = "new_order"
	}
	amount := body.FinalAmount
	if amount <= 0 {
		amount = o.FinalAmount
	}
	if amount <= 0 {
		amount = o.QuotedAmount
	}
	if amount <= 0 {
		amount = o.EstimatedAmount
	}
	now := time.Now().Format(time.RFC3339)
	h.repo.UpdateUpsellOpportunity(id, map[string]interface{}{
		"status":       "won",
		"final_amount": amount,
	})
	if body.Action == "new_order" && o.ContractID != "" {
		order := model.Order{
			ID:          fmt.Sprintf("ord-%d", time.Now().UnixNano()),
			OrderNumber: fmt.Sprintf("ORD-%s-%04d", time.Now().Format("200601"), h.repo.NextBizNumber("order", time.Now().Format("200601"))),
			ContractID:  o.ContractID,
			CustomerID:  o.CustomerID,
			OrderType:   "upsell",
			TotalAmount: amount,
			FinalAmount: amount,
			Status:      "draft",
			OwnerID:     o.OwnerID,
			Remark:      fmt.Sprintf("增购订单（来源：%s）", o.Title),
			CreatedAt:   now,
		}
		// P0-6：订单创建失败即中断并告警，禁止静默丢单
		if err := h.repo.CreateOrder(order); err != nil {
			log.Printf("[P0-6] 增购赢单生成订单失败 upsell=%s: %v", id, err)
			response.Fail(c, http.StatusInternalServerError, "生成增购订单失败")
			return
		}
		h.notifyUser(o.OwnerID, "order", "P1", "增购订单草稿已生成",
			fmt.Sprintf("增购商机「%s」赢单，已生成增购订单「%s」（%.2f），请完善后发起审批",
				o.Title, order.OrderNumber, amount),
			fmt.Sprintf("/orders/%s", order.ID), order.ID, "order")
		h.repo.CreateActivity(model.Activity{
			ID: newSeqID("act"), UserID: user.ID,
			Type: "approve", Icon: "✓", Text: fmt.Sprintf("增购赢单生成订单「%s」", order.OrderNumber), Time: "刚刚",
		})
		response.Created(c, gin.H{"orderId": order.ID, "orderNumber": order.OrderNumber})
		return
	}
	h.notifyUser(o.OwnerID, "reminder", "P1", "增购商机赢单",
		fmt.Sprintf("增购商机「%s」已赢单，金额 %.2f", o.Title, amount),
		"/renewals", o.ID, "upsell")
	response.OK(c, gin.H{"status": "won", "finalAmount": amount})
}
