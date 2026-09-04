package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"ltcmate/internal/model"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 阶段七/八补强：招投标 + 合同签约缺口落地
// 投标分工(#217/#218) / 答疑澄清(#220) / 应标矩阵(#221/#228)
// 投标状态机(#231-#234) / 决策审批(#211) / 中标联动(#236) / 投标统计
// 合同谈判(#260-#265) / 用印管理(#285-#287) / 签署审批(#293)
// ═══════════════════════════════════════════

// ── 投标分工任务（#217/#218） ──

func (h *Handler) GetBidTasks(c *gin.Context) {
	response.OK(c, h.repo.GetBidTasks(c.Param("id")))
}

func (h *Handler) CreateBidTask(c *gin.Context) {
	var t model.BidTask
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if t.Title == "" {
		response.Fail(c, http.StatusBadRequest, "任务标题不能为空")
		return
	}
	t.BidProjectID = c.Param("id")
	h.repo.CreateBidTask(t)
	response.Created(c, t)
}

func (h *Handler) UpdateBidTask(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateBidTask(c.Param("tid"), updates) {
		response.NotFound(c, "投标任务不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteBidTask(c *gin.Context) {
	if !h.repo.DeleteBidTask(c.Param("tid")) {
		response.NotFound(c, "投标任务不存在")
		return
	}
	response.OK(c, nil)
}

// ── 投标答疑澄清（#220） ──

func (h *Handler) GetBidQuestions(c *gin.Context) {
	response.OK(c, h.repo.GetBidQuestions(c.Param("id")))
}

func (h *Handler) CreateBidQuestion(c *gin.Context) {
	var q model.BidQuestion
	if err := c.ShouldBindJSON(&q); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if q.Question == "" {
		response.Fail(c, http.StatusBadRequest, "澄清问题不能为空")
		return
	}
	q.BidProjectID = c.Param("id")
	h.repo.CreateBidQuestion(q)
	response.Created(c, q)
}

func (h *Handler) UpdateBidQuestion(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if _, hasAnswer := updates["answer"]; hasAnswer {
		if _, has := updates["status"]; !has {
			updates["status"] = "answered"
		}
	}
	if !h.repo.UpdateBidQuestion(c.Param("qid"), updates) {
		response.NotFound(c, "澄清问题不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteBidQuestion(c *gin.Context) {
	if !h.repo.DeleteBidQuestion(c.Param("qid")) {
		response.NotFound(c, "澄清问题不存在")
		return
	}
	response.OK(c, nil)
}

// ── 应标矩阵（#221/#228） ──

func (h *Handler) GetBidResponseItems(c *gin.Context) {
	response.OK(c, h.repo.GetBidResponseItems(c.Param("id")))
}

func (h *Handler) CreateBidResponseItem(c *gin.Context) {
	var it model.BidResponseItem
	if err := c.ShouldBindJSON(&it); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if it.Requirement == "" {
		response.Fail(c, http.StatusBadRequest, "招标要求不能为空")
		return
	}
	it.BidProjectID = c.Param("id")
	h.repo.CreateBidResponseItem(it)
	response.Created(c, it)
}

func (h *Handler) UpdateBidResponseItem(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if _, hasResp := updates["response_content"]; hasResp {
		if _, has := updates["status"]; !has {
			updates["status"] = "responded"
		}
	}
	if !h.repo.UpdateBidResponseItem(c.Param("rid"), updates) {
		response.NotFound(c, "应标条目不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteBidResponseItem(c *gin.Context) {
	if !h.repo.DeleteBidResponseItem(c.Param("rid")) {
		response.NotFound(c, "应标条目不存在")
		return
	}
	response.OK(c, nil)
}

// ── 投标状态机流转（#231-#234）与中标联动（#236） ──

func (h *Handler) AdvanceBid(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status      string  `json:"status" binding:"required"`
		WinAmount   float64 `json:"winAmount"`
		WinNoticeNo string  `json:"winNoticeNo"`
		WinDate     string  `json:"winDate"`
		LostReason  string  `json:"lostReason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "状态不能为空")
		return
	}
	if !h.repo.AdvanceBidStatus(id, req.Status) {
		response.Fail(c, http.StatusBadRequest, "无效的状态流转")
		return
	}
	if req.Status == "won" {
		winDate := req.WinDate
		if winDate == "" {
			winDate = time.Now().Format("2006-01-02")
		}
		updates := map[string]interface{}{"win_date": winDate}
		if req.WinAmount > 0 {
			updates["win_amount"] = req.WinAmount
		}
		if req.WinNoticeNo != "" {
			updates["win_notice_no"] = req.WinNoticeNo
		}
		h.repo.UpdateBidProject(id, updates)
		// #236 + L1 中标联动：商机关闭+阶段历史+合同草稿+伙伴分成，并回写 contract_id
		if p, ok := h.repo.GetBidProject(id); ok {
			user := c.MustGet("user").(*model.User)
			var draft *model.Contract
			if p.OpportunityID != "" {
				if opp := h.repo.GetOpportunity(p.OpportunityID); opp != nil {
					fromStage := opp.Stage
					h.repo.MoveOpportunityStage(p.OpportunityID, "closed_won")
					now := time.Now().Format(time.RFC3339)
					h.repo.CreateStageHistory(model.OpportunityStageHistory{
						ID:            fmt.Sprintf("sh-%d", time.Now().UnixNano()),
						OpportunityID: opp.ID,
						FromStage:     fromStage,
						ToStage:       "closed_won",
						OperatorID:    user.ID,
						OperatorName:  user.Name,
						OperatedAt:    now,
						CreatedAt:     now,
					})
					draft = h.applyClosedWonCascade(opp)
				}
			} else {
				draft = h.createContractFromBid(p)
			}
			if draft != nil && p.ContractID != draft.ID {
				h.repo.UpdateBidProject(p.ID, map[string]interface{}{"contract_id": draft.ID})
			}
			h.repo.CreateActivity(model.Activity{
				ID: newSeqID("act"), UserID: user.ID,
				Type: "update", Icon: "✓",
				Text: fmt.Sprintf("投标中标「%s」，已联动生成合同草稿", p.Title), Time: "刚刚",
			})
		}
	}
	if req.Status == "lost" && req.LostReason != "" {
		h.repo.UpdateBidProject(id, map[string]interface{}{"lost_reason": req.LostReason})
	}

	// Sprint9 #58：投标结果通知 —— 中标/丢标时通知相关方
	if req.Status == "won" || req.Status == "lost" {
		if p, ok := h.repo.GetBidProject(id); ok {
			resultLabel := "中标"
			if req.Status == "lost" {
				resultLabel = "丢标"
			}
			amount := p.WinAmount
			if amount <= 0 {
				amount = p.BidAmount
			}
			title := fmt.Sprintf("投标结果通知：%s", resultLabel)
			content := fmt.Sprintf("投标项目「%s」已确定%s，金额 ¥%.0f", p.Title, resultLabel, amount)
			actionURL := fmt.Sprintf("/bids/%s", p.ID)

			// 通知销售负责人（ownerID）
			h.notifyUser(p.OwnerID, "bid", "P1", title, content, actionURL, p.ID, "bid")

			// 通知团队成员
			for _, memberID := range p.TeamMembers {
				if memberID != p.OwnerID {
					h.notifyUser(memberID, "bid", "P1", title, content, actionURL, p.ID, "bid")
				}
			}

			// 如果有关联商机，通知商机负责人
			if p.OpportunityID != "" {
				if opp := h.repo.GetOpportunity(p.OpportunityID); opp != nil {
					if opp.OwnerID != p.OwnerID {
						h.notifyUser(opp.OwnerID, "bid", "P1", title, content, actionURL, p.ID, "bid")
					}
				}
			}
		}
	}

	response.OK(c, nil)
}

// createContractFromBid L1：无关联商机的中标项目直接生成合同草稿（幂等：contract_id 已回写则复用）。
func (h *Handler) createContractFromBid(p model.BidProject) *model.Contract {
	if p.ContractID != "" {
		if c := h.repo.GetContract(p.ContractID); c != nil {
			return c
		}
	}
	amount := p.WinAmount
	if amount <= 0 {
		amount = p.BidAmount
	}
	if amount <= 0 {
		amount = p.BudgetAmount
	}
	custName, ownerName := "", ""
	if cust := h.repo.GetCustomer(p.CustomerID); cust != nil {
		custName = cust.Name
	}
	if u := h.repo.GetUserByID(p.OwnerID); u != nil {
		ownerName = u.Name
	}
	month := time.Now().Format("200601")
	draft := model.Contract{
		ID:            fmt.Sprintf("cont-%d", time.Now().UnixNano()),
		Code:          fmt.Sprintf("CON-%s-%04d", month, h.repo.NextBizNumber("contract", month)),
		Name:          p.Title,
		CustomerID:    p.CustomerID,
		CustomerName:  custName,
		Amount:        int(amount),
		Status:        "draft",
		Owner:         ownerName,
		OwnerID:       p.OwnerID,
		OpportunityID: p.OpportunityID,
		CreatedAt:     time.Now().Format("2006-01-02"),
	}
	// P0-6：写入错误上抛告警，禁止静默丢失中标合同草稿
	if err := h.repo.CreateContract(draft); err != nil {
		log.Printf("[P0-6] 中标生成合同草稿失败 bid=%s: %v", p.ID, err)
		return nil
	}
	h.notifyUser(p.OwnerID, "contract", "P2",
		"中标已生成合同草稿",
		fmt.Sprintf("投标项目「%s」中标，系统已生成合同草稿，请完善条款并发起审批", p.Title),
		fmt.Sprintf("/contracts/%s", draft.ID), draft.ID, "contract")
	return &draft
}

// SubmitBidDecision 投标决策审批（#211）：draft/decision 状态可发起，
// payload 携带预算金额供审批流条件路由（预算≥200万 追加 CEO 节点）。
func (h *Handler) SubmitBidDecision(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	p, ok := h.repo.GetBidProject(id)
	if !ok {
		response.NotFound(c, "招投标项目不存在")
		return
	}
	if p.Status == "draft" {
		h.repo.UpdateBidProject(id, map[string]interface{}{"status": "decision"})
	} else if p.Status != "decision" {
		response.Fail(c, http.StatusBadRequest, "仅草稿或待决策状态可提交决策审批")
		return
	}
	payloadBytes, _ := json.Marshal(map[string]interface{}{"budget": p.BudgetAmount})
	approval := model.Approval{
		ID:            fmt.Sprintf("appr-%d", time.Now().UnixNano()),
		Title:         fmt.Sprintf("投标决策审批「%s」", p.Title),
		Desc:          p.DecisionReason,
		Status:        "pending",
		Type:          "bid_decision",
		ResourceID:    p.ID,
		ResourceType:  "bid_project",
		ApplicantID:   user.ID,
		ApplicantName: user.Name,
		Payload:       string(payloadBytes),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	// P0-6：审批创建+流程启动失败时回滚投标状态，防止卡在 decision 且无审批单
	if err := h.createApprovalWithFlow(&approval); err != nil {
		h.repo.UpdateBidProject(id, map[string]interface{}{"status": p.Status})
		response.Fail(c, http.StatusInternalServerError, "提交投标决策审批失败："+err.Error())
		return
	}
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "approve", Icon: "→", Text: fmt.Sprintf("提交投标决策审批「%s」", p.Title), Time: "刚刚",
	})
	response.Created(c, approval)
}

// GetBidStats 投标统计（#254 投标数据分析）
func (h *Handler) GetBidStats(c *gin.Context) {
	items := h.repo.GetBidProjects()
	byStatus := map[string]int{}
	won, lost := 0, 0
	totalBidAmount, totalWinAmount := 0.0, 0.0
	for _, p := range items {
		byStatus[p.Status]++
		switch p.Status {
		case "won":
			won++
		case "lost":
			lost++
		}
		if p.BidAmount > 0 {
			totalBidAmount += p.BidAmount
		}
		if p.WinAmount > 0 {
			totalWinAmount += p.WinAmount
		}
	}
	winRate := 0.0
	if decided := won + lost; decided > 0 {
		winRate = float64(won) / float64(decided) * 100
	}
	response.OK(c, gin.H{
		"total":          len(items),
		"won":            won,
		"lost":           lost,
		"winRate":        winRate,
		"totalBidAmount": totalBidAmount,
		"totalWinAmount": totalWinAmount,
		"byStatus":       byStatus,
	})
}

// ── 合同谈判记录（#260-#265） ──

func (h *Handler) GetContractNegotiations(c *gin.Context) {
	response.OK(c, h.repo.GetContractNegotiations(c.Param("id")))
}

func (h *Handler) CreateContractNegotiation(c *gin.Context) {
	var n model.ContractNegotiation
	if err := c.ShouldBindJSON(&n); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	n.ContractID = c.Param("id")
	if n.RecordedBy == "" {
		n.RecordedBy = c.MustGet("user").(*model.User).Name
	}
	h.repo.CreateContractNegotiation(n)
	response.Created(c, n)
}

func (h *Handler) UpdateContractNegotiation(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateContractNegotiation(c.Param("nid"), updates) {
		response.NotFound(c, "谈判记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteContractNegotiation(c *gin.Context) {
	if !h.repo.DeleteContractNegotiation(c.Param("nid")) {
		response.NotFound(c, "谈判记录不存在")
		return
	}
	response.OK(c, nil)
}

// ── 合同用印管理（#285-#287） ──

func (h *Handler) GetContractSeals(c *gin.Context) {
	response.OK(c, h.repo.GetContractSeals(c.Param("id")))
}

func (h *Handler) CreateContractSeal(c *gin.Context) {
	var s model.ContractSeal
	if err := c.ShouldBindJSON(&s); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	user := c.MustGet("user").(*model.User)
	s.ContractID = c.Param("id")
	// P2 用印守卫：仅已通过审批的合同可申请用印，封死 draft 合同借道用印"洗白"
	if cont := h.repo.GetContract(s.ContractID); cont == nil {
		response.NotFound(c, "合同不存在")
		return
	} else if cont.Status != "approved" && cont.Status != "sealing" && cont.Status != "signed" {
		response.Fail(c, http.StatusBadRequest, "合同须先通过签署审批（当前状态："+cont.Status+"），才可申请用印")
		return
	}
	if s.ApplicantID == "" {
		s.ApplicantID = user.ID
	}
	if s.ApplicantName == "" {
		s.ApplicantName = user.Name
	}
	// 状态归一：新建用印记录仅允许从 draft 进入 approved，客户端指定其他状态无效
	if s.Status == "draft" || s.Status == "" {
		s.Status = "approved"
		s.AppliedAt = time.Now().Format("2006-01-02 15:04")
	} else if s.Status != "approved" {
		response.Fail(c, http.StatusBadRequest, "用印状态无效：新建仅支持 draft/approved")
		return
	}
	h.repo.CreateContractSeal(s)
	response.Created(c, s)
}

func (h *Handler) UpdateContractSeal(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if s, ok := updates["status"].(string); ok && s == "stamped" {
		if _, has := updates["stamped_at"]; !has {
			updates["stamped_at"] = time.Now().Format("2006-01-02 15:04")
		}
	}
	if !h.repo.UpdateContractSeal(c.Param("sid"), updates) {
		response.NotFound(c, "用印记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteContractSeal(c *gin.Context) {
	if !h.repo.DeleteContractSeal(c.Param("sid")) {
		response.NotFound(c, "用印记录不存在")
		return
	}
	response.OK(c, nil)
}

// SubmitContractSign 合同签署审批（#293）：draft → pending 并发起审批，
// payload 携带合同金额供审批流条件路由（金额≥100万 追加 CEO 节点）。
// 审批通过 → approved（executeApprovalBusinessAction）；驳回 → draft（revertBusinessOnReject）。
func (h *Handler) SubmitContractSign(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	cont := h.repo.GetContract(id)
	if cont == nil {
		response.NotFound(c, "合同不存在")
		return
	}
	if cont.Status != "draft" {
		response.Fail(c, http.StatusBadRequest, "仅草稿状态合同可提交签署审批")
		return
	}
	h.repo.UpdateContract(id, map[string]interface{}{"status": "pending"})
	payloadBytes, _ := json.Marshal(map[string]interface{}{"amount": cont.Amount})
	approval := model.Approval{
		ID:            fmt.Sprintf("appr-%d", time.Now().UnixNano()),
		Title:         fmt.Sprintf("合同签署审批「%s」", cont.Name),
		Desc:          fmt.Sprintf("合同金额：%d", cont.Amount),
		Status:        "pending",
		Type:          "contract_sign",
		ResourceID:    cont.ID,
		ResourceType:  "contract",
		ApplicantID:   user.ID,
		ApplicantName: user.Name,
		Payload:       string(payloadBytes),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	// P0-6：审批创建+流程启动失败时回滚合同状态，防止卡在 pending 且无审批单
	if err := h.createApprovalWithFlow(&approval); err != nil {
		h.repo.UpdateContract(id, map[string]interface{}{"status": "draft"})
		response.Fail(c, http.StatusInternalServerError, "提交合同签署审批失败："+err.Error())
		return
	}
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "approve", Icon: "→", Text: fmt.Sprintf("提交合同签署审批「%s」", cont.Name), Time: "刚刚",
	})
	response.Created(c, approval)
}
