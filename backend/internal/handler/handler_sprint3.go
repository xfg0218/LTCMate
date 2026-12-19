package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"ltcmate/internal/esign"
	"ltcmate/internal/model"
	"ltcmate/pkg/response"

	"github.com/gin-gonic/gin"
)

// ═══════════════════════════════════════════
// Sprint 3（2026-08-07）
// L3 电子签抽象层（#289/#544）：sealing 合同可走电子签路径
// L5 立项审批流（#336/#341）：合同签署自动建项目草稿 → 立项申请 → 审批 → 正式立项
// ═══════════════════════════════════════════

// ── L3 电子签 ──

// StartESign 发起电子签流程：合同须处于 sealing（待盖章/待签署）。
// 幂等：已发起未完成的流程直接返回原 flowId。
func (h *Handler) StartESign(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	cont := h.repo.GetContract(id)
	if cont == nil {
		response.NotFound(c, "合同不存在")
		return
	}
	if cont.ESignFlowID != "" && cont.ESignStatus == "signing" && cont.Status == "sealing" {
		response.OK(c, gin.H{"flowId": cont.ESignFlowID, "provider": h.esign.Name(), "reused": true})
		return
	}
	if cont.Status != "sealing" {
		response.Fail(c, http.StatusBadRequest, "仅待盖章（sealing）状态合同可发起电子签")
		return
	}
	parties := []esign.SignParty{{Name: cont.CustomerName, Role: "party_a"}, {Name: cont.Owner, Role: "party_b"}}
	flow, err := h.esign.StartFlow(cont.ID, cont.Name, parties)
	if err != nil {
		response.Fail(c, http.StatusBadGateway, "电子签服务发起失败："+err.Error())
		return
	}
	h.repo.UpdateContract(id, map[string]interface{}{
		"sign_method":     "electronic",
		"esign_flow_id":   flow.FlowID,
		"esign_status":    "signing",
		"esign_url":       flow.SignURL,
		"esign_expire_at": flow.ExpireAt,
	})
	h.notifyUser(cont.OwnerID, "contract", "P1", "电子签流程已发起",
		fmt.Sprintf("合同「%s」电子签流程 %s 已发起，等待各方签署", cont.Name, flow.FlowID),
		fmt.Sprintf("/contracts/%s", cont.ID), cont.ID, "contract")
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "update", Icon: "✎", Text: fmt.Sprintf("发起合同电子签「%s」（%s）", cont.Name, flow.FlowID), Time: "刚刚",
	})
	response.Created(c, gin.H{"flowId": flow.FlowID, "provider": h.esign.Name()})
}

// CompleteESign 完成电子签（厂商回调入口，mock 场景手工触发）：
// CAS sealing→signed，仅胜出方回填签署日期/签署文件并触发签署事件（订单/立项级联）。
func (h *Handler) CompleteESign(c *gin.Context) {
	id := c.Param("id")
	cont := h.repo.GetContract(id)
	if cont == nil {
		response.NotFound(c, "合同不存在")
		return
	}
	if cont.Status == "signed" {
		response.OK(c, gin.H{"flowId": cont.ESignFlowID, "reused": true}) // 幂等：已签署
		return
	}
	if cont.Status != "sealing" || cont.ESignFlowID == "" || cont.ESignStatus != "signing" {
		response.Fail(c, http.StatusBadRequest, "合同无进行中的电子签流程")
		return
	}
	flow, err := h.esign.CompleteFlow(cont.ESignFlowID)
	if err != nil {
		response.Fail(c, http.StatusBadGateway, "电子签服务完成失败："+err.Error())
		return
	}
	if !h.repo.CASContractStatus(id, "sealing", "signed") {
		response.OK(c, gin.H{"flowId": cont.ESignFlowID, "reused": true}) // 并发：他方已完成
		return
	}
	updates := map[string]interface{}{
		"esign_status":   "completed",
		"signed_file_url": flow.SignedURL,
		"scan_file_url":  flow.SignedURL, // 复用扫描件字段供详情页展示
	}
	if cont.SignDate == "" {
		updates["sign_date"] = time.Now().Format("2006-01-02")
	}
	h.repo.UpdateContract(id, updates)
	after := h.repo.GetContract(id)
	if after != nil {
		h.onContractSigned(after)
	}
	response.OK(c, gin.H{"flowId": flow.FlowID, "signedFileUrl": flow.SignedURL})
}

// GetESignStatus 查询电子签流程状态
func (h *Handler) GetESignStatus(c *gin.Context) {
	cont := h.repo.GetContract(c.Param("id"))
	if cont == nil {
		response.NotFound(c, "合同不存在")
		return
	}
	if cont.ESignFlowID == "" {
		response.OK(c, gin.H{"hasFlow": false})
		return
	}
	flow, err := h.esign.CheckFlowStatus(cont.ESignFlowID)
	if err != nil {
		response.Fail(c, http.StatusBadGateway, "查询电子签状态失败："+err.Error())
		return
	}
	response.OK(c, gin.H{
		"hasFlow":   true,
		"flowId":    flow.FlowID,
		"status":    flow.Status,
		"signUrl":   flow.SignURL,
		"expireAt":  flow.ExpireAt,
		"parties":   flow.Parties,
		"provider":  h.esign.Name(),
	})
}

// RevokeESign 撤销电子签流程
func (h *Handler) RevokeESign(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	cont := h.repo.GetContract(id)
	if cont == nil {
		response.NotFound(c, "合同不存在")
		return
	}
	if cont.ESignFlowID == "" || cont.ESignStatus != "signing" {
		response.Fail(c, http.StatusBadRequest, "无进行中的电子签流程")
		return
	}
	if err := h.esign.RevokeFlow(cont.ESignFlowID); err != nil {
		response.Fail(c, http.StatusBadGateway, "撤销电子签失败："+err.Error())
		return
	}
	h.repo.UpdateContract(id, map[string]interface{}{
		"esign_status": "revoked",
	})
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "update", Icon: "↩", Text: fmt.Sprintf("撤销合同电子签「%s」", cont.Name), Time: "刚刚",
	})
	response.OK(c, gin.H{"flowId": cont.ESignFlowID, "status": "revoked"})
}

// ── L5 立项审批流 ──

// SubmitProjectInitiationApproval 立项申请（#336/#341）：draft/initiation_rejected 项目
// → pending_initiation 并发起审批；通过后 initiated，驳回后 initiation_rejected。
// 注：POST /projects/:id/initiation(/submit|/approve) 为项目章程实体 CRUD，此处为项目状态审批流。
func (h *Handler) SubmitProjectInitiationApproval(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	p, ok := h.repo.GetProject(id)
	if !ok {
		response.NotFound(c, "项目不存在")
		return
	}
	if p.Status != "draft" && p.Status != "initiation_rejected" {
		response.Fail(c, http.StatusBadRequest, "仅草稿或立项被驳回的项目可提交立项申请")
		return
	}
	h.repo.UpdateProject(id, map[string]interface{}{"status": "pending_initiation"})
	payloadBytes, _ := json.Marshal(map[string]interface{}{"budgetAmount": p.BudgetAmount})
	approval := model.Approval{
		ID:            fmt.Sprintf("appr-%d", time.Now().UnixNano()),
		Title:         fmt.Sprintf("立项审批「%s」", p.Name),
		Desc:          fmt.Sprintf("预算金额：%.2f，项目经理：%s", p.BudgetAmount, p.ProjectManager),
		Status:        "pending",
		Type:          "project_initiation",
		ResourceID:    p.ID,
		ResourceType:  "project",
		ApplicantID:   user.ID,
		ApplicantName: user.Name,
		Payload:       string(payloadBytes),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	// P0-6：审批创建+流程启动失败时回滚项目状态，防止卡在 pending_initiation 且无审批单
	if err := h.createApprovalWithFlow(&approval); err != nil {
		h.repo.UpdateProject(id, map[string]interface{}{"status": p.Status})
		response.Fail(c, http.StatusInternalServerError, "提交立项审批失败："+err.Error())
		return
	}
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "approve", Icon: "→", Text: fmt.Sprintf("提交立项申请「%s」", p.Name), Time: "刚刚",
	})
	response.Created(c, approval)
}

// onProjectInitiationApproved 立项审批通过级联：pending_initiation → initiated + 通知。
func (h *Handler) onProjectInitiationApproved(approval *model.Approval, user *model.User) {
	p, ok := h.repo.GetProject(approval.ResourceID)
	if !ok {
		return
	}
	if !h.repo.CASProjectStatus(p.ID, "pending_initiation", "initiated") {
		return // 状态已变（并发/已处理），幂等跳过
	}
	// 既有章程记录（#336）同步置 approved，避免章程与项目状态脱节
	if init, err := h.repo.GetProjectInitiation(p.ID); err == nil && init != nil && (init.Status == "draft" || init.Status == "submitted") {
		h.repo.UpdateProjectInitiation(p.ID, map[string]interface{}{
			"status": "approved", "approved_by": user.ID, "approved_at": time.Now().Format(time.RFC3339),
		})
	}
	h.notifyUser(h.repo.ResolveProjectManagerUserID(p.ProjectManager), "project", "P1", "立项审批已通过",
		fmt.Sprintf("项目「%s」立项审批通过，请制定项目计划", p.Name),
		fmt.Sprintf("/projects/%s", p.ID), p.ID, "project")
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "approve", Icon: "✓", Text: fmt.Sprintf("立项审批通过「%s」", approval.Title), Time: "刚刚",
	})
}
