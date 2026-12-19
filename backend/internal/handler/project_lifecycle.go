package handler

// ═══════════════════════════════════════════
// PL2 项目全周期治理 — 阶段门状态机 Handler
// 覆盖：project_stage_gates / gate_conditions /
//       project_baselines / project_health_snapshots
//
// 设计要点（docs/project-lifecycle-design-2026-09-18.md §2.2 / §4）：
//  1. 项目主状态只能通过阶段门推进变更，UpdateProject 已剥离 status 写入。
//  2. 每个阶段门 pass 前必须提交"最小必备产物"，缺项不得放行。
//  3. conditional_pass 必须拆出至少一条带责任人和到期日的整改行动项。
//  4. G3 验收通过只做"开票条件核对提醒"，绝不直接触发开票（PL4 另行处理）。
// ═══════════════════════════════════════════

import (
	"fmt"
	"net/http"
	"strconv"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"

	"github.com/gin-gonic/gin"
)

// requiredGateArtifacts 各阶段门"最小必备产物"键（对齐设计文档 §2.2 表格）。
// pass 决定时校验这些键在 artifacts 中存在且非空；conditional_pass / failed 不强制。
var requiredGateArtifacts = map[string][]string{
	model.StageGateG0: {"contractId", "scopeSummary", "projectManager", "customerContact", "acceptanceCriteria"},
	model.StageGateG1: {"milestones", "keyTasks", "members", "topRisks", "deliverables", "paymentNodes"},
	model.StageGateG2: {"deliverables", "qualityEvidence", "deploymentRecord", "openIssues"},
	model.StageGateG3: {"acceptanceRecord", "acceptanceAttachments", "customerConclusion", "leftoverItems"},
	model.StageGateG4: {"leftoverDisposition", "retroConclusion", "knowledgeDeposit", "handover", "billingStatus"},
}

// artifactKeyLabels 产物键的中文名（用于错误提示）
var artifactKeyLabels = map[string]string{
	"contractId":            "合同/客户关联",
	"scopeSummary":          "交付范围摘要",
	"projectManager":        "项目经理",
	"customerContact":       "客户接口人",
	"acceptanceCriteria":    "验收标准",
	"milestones":            "里程碑",
	"keyTasks":              "关键任务及责任人",
	"members":               "项目成员",
	"topRisks":              "首要风险",
	"deliverables":          "交付物清单",
	"paymentNodes":          "付款/验收节点映射",
	"qualityEvidence":       "质量检查或测试证据",
	"deploymentRecord":      "部署/交接记录",
	"openIssues":            "未关闭问题说明",
	"acceptanceRecord":      "验收记录",
	"acceptanceAttachments": "验收附件",
	"customerConclusion":    "客户结论",
	"leftoverItems":         "遗留项与责任人",
	"leftoverDisposition":   "未关闭事项处置",
	"retroConclusion":       "复盘结论",
	"knowledgeDeposit":      "知识沉淀",
	"handover":              "售后/续约移交",
	"billingStatus":         "开票回款状态确认",
}

// validateGateArtifacts 纯函数：校验阶段门放行的必备产物完整性。
//   - passed：必须补齐该门全部必备产物键（非空）
//   - conditional_pass：必须至少拆出一条整改行动项（由 conditions 长度保证）
//   - failed：无产物要求
//
// 返回 nil 表示校验通过；否则返回可读的中文错误。
func validateGateArtifacts(gateCode, decision string, artifacts map[string]interface{}, conditionCount int) error {
	if !model.IsValidStageGateCode(gateCode) {
		return fmt.Errorf("非法的阶段门代码：%s", gateCode)
	}
	if !model.IsValidStageGateStatus(decision) {
		return fmt.Errorf("非法的阶段门决定：%s", decision)
	}
	if decision == model.StageGateStatusPending {
		return fmt.Errorf("阶段门决定不能为 pending")
	}
	if decision == model.StageGateStatusFailed {
		return nil
	}
	if decision == model.StageGateStatusConditionalPass {
		if conditionCount == 0 {
			return fmt.Errorf("有条件通过必须至少拆出一条整改行动项")
		}
		// 有条件通过也要求关键产物已提交（缺项正是整改内容），但不强制全部
		return nil
	}
	// passed：校验全部必备产物
	required := requiredGateArtifacts[gateCode]
	for _, key := range required {
		if !artifactPresent(artifacts[key]) {
			label := artifactKeyLabels[key]
			if label == "" {
				label = key
			}
			return fmt.Errorf("阶段门 %s 放行缺少必备产物：%s", gateCode, label)
		}
	}
	return nil
}

// artifactPresent 判断产物值是否"已提交且非空"
func artifactPresent(v interface{}) bool {
	switch val := v.(type) {
	case nil:
		return false
	case string:
		return val != ""
	case []interface{}:
		return len(val) > 0
	case map[string]interface{}:
		return len(val) > 0
	default:
		return true
	}
}

// advanceStageRequest 阶段门推进请求体
type advanceStageRequest struct {
	Decision     string                 `json:"decision"` // passed/conditional_pass/failed
	Comment      string                 `json:"comment"`
	Evidence     []string               `json:"evidence"`
	Artifacts    map[string]interface{} `json:"artifacts"`
	Conditions   []model.GateCondition  `json:"conditions"`
	NextReviewAt string                 `json:"nextReviewAt"`
}

// GetProjectStageGates GET /projects/:id/stage-gates
// 返回项目 G0-G4 全部阶段门决定（含整改行动项计数）
func (h *Handler) GetProjectStageGates(c *gin.Context) {
	projectID := c.Param("id")
	if _, ok := h.repo.GetProject(projectID); !ok {
		response.NotFound(c, "项目不存在")
		return
	}
	gates := h.repo.GetProjectStageGates(projectID)
	type gateView struct {
		model.ProjectStageGate
		ConditionCount int `json:"conditionCount"`
	}
	views := make([]gateView, 0, len(gates))
	for _, g := range gates {
		views = append(views, gateView{
			ProjectStageGate: g,
			ConditionCount:   len(h.repo.GetGateConditions(g.ID)),
		})
	}
	response.OK(c, views)
}

// verifyGateEvidence #5 阶段门放行的 DB 实据核验：
//   - G1 计划基线：项目必须已有里程碑与交付物清单记录（artifacts 字符串不足以证明）
//   - G2 交付就绪：全部交付物必须已验收（accepted），存在未验收项不得放行
func (h *Handler) verifyGateEvidence(projectID, gateCode string) error {
	switch gateCode {
	case model.StageGateG1:
		if len(h.repo.GetProjectMilestones(projectID)) == 0 {
			return fmt.Errorf("阶段门 G1 放行缺少实据：项目尚无里程碑记录")
		}
		if len(h.repo.GetProjectDeliverables(projectID)) == 0 {
			return fmt.Errorf("阶段门 G1 放行缺少实据：项目尚无交付物清单")
		}
	case model.StageGateG2:
		deliverables := h.repo.GetProjectDeliverables(projectID)
		if len(deliverables) == 0 {
			return fmt.Errorf("阶段门 G2 放行缺少实据：项目尚无交付物记录")
		}
		for _, d := range deliverables {
			if d.Status != model.DeliverableStatusAccepted {
				return fmt.Errorf("阶段门 G2 放行缺少实据：交付物「%s」未验收（%s）", d.Name, d.Status)
			}
		}
	}
	return nil
}

// AdvanceProjectStage POST /projects/:id/stage-gates/:gate/advance
// 受控推进阶段门：校验必备产物 → 事务内写决定 → passed 时联动项目主状态。
func (h *Handler) AdvanceProjectStage(c *gin.Context) {
	projectID := c.Param("id")
	gateCode := c.Param("gate")
	user := c.MustGet("user").(*model.User)

	if _, ok := h.repo.GetProject(projectID); !ok {
		response.NotFound(c, "项目不存在")
		return
	}
	if !model.IsValidStageGateCode(gateCode) {
		response.Fail(c, http.StatusBadRequest, "非法的阶段门代码："+gateCode)
		return
	}

	var req advanceStageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	// 产物完整性校验（纯函数，先于任何写入）
	if err := validateGateArtifacts(gateCode, req.Decision, req.Artifacts, len(req.Conditions)); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	// #5 实据核验：artifacts 是客户端自由 map，G1/G2 放行须按 DB 真实状态聚合核验
	if req.Decision == model.StageGateStatusPassed {
		if err := h.verifyGateEvidence(projectID, gateCode); err != nil {
			response.Fail(c, http.StatusBadRequest, err.Error())
			return
		}
	}

	// 确保阶段门记录存在（首次推进时创建 pending）
	if _, err := h.repo.EnsureStageGate(projectID, gateCode, user.ID); err != nil {
		response.Fail(c, http.StatusInternalServerError, "初始化阶段门失败："+err.Error())
		return
	}

	if err := h.repo.AdvanceStageGateTx(
		projectID, gateCode, req.Decision, user.ID, req.Comment,
		req.Artifacts, req.Evidence, req.Conditions, req.NextReviewAt,
	); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	gate, _ := h.repo.GetProjectStageGate(projectID, gateCode)
	response.OK(c, gate)
}

// ── GateCondition 整改行动项 ──────────────────────────────

// GetProjectGateConditions GET /projects/:id/gate-conditions
func (h *Handler) GetProjectGateConditions(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectGateConditions(projectID))
}

// GetMyGateConditions GET /my-gate-conditions
// "我的工作"视图：当前用户未完成的整改行动项
func (h *Handler) GetMyGateConditions(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	response.OK(c, h.repo.GetOpenGateConditionsByOwner(user.ID))
}

// CreateGateCondition POST /projects/:id/gate-conditions
func (h *Handler) CreateGateCondition(c *gin.Context) {
	projectID := c.Param("id")
	var gc model.GateCondition
	if err := c.ShouldBindJSON(&gc); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if gc.Description == "" || gc.OwnerID == "" || gc.DueDate == "" {
		response.Fail(c, http.StatusBadRequest, "整改行动项需填写描述、责任人和到期日")
		return
	}
	if gc.Status != "" && !model.IsValidGateConditionStatus(gc.Status) {
		response.Fail(c, http.StatusBadRequest, "非法的整改状态："+gc.Status)
		return
	}
	gc.ProjectID = projectID
	if err := h.repo.CreateGateCondition(&gc); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建失败："+err.Error())
		return
	}
	response.Created(c, gc)
}

// UpdateGateCondition PUT /gate-conditions/:cid
func (h *Handler) UpdateGateCondition(c *gin.Context) {
	cid := c.Param("cid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if s, ok := updates["status"].(string); ok && s != "" && !model.IsValidGateConditionStatus(s) {
		response.Fail(c, http.StatusBadRequest, "非法的整改状态："+s)
		return
	}
	if _, exists := h.repo.GetGateCondition(cid); !exists {
		response.NotFound(c, "整改行动项不存在")
		return
	}
	// 标记完成时回填解决人/时间
	if s, ok := updates["status"].(string); ok && s == model.GateConditionStatusDone {
		user := c.MustGet("user").(*model.User)
		if _, has := updates["resolvedBy"]; !has {
			updates["resolvedBy"] = user.ID
		}
	}
	if !h.repo.UpdateGateCondition(cid, updates) {
		response.NotFound(c, "整改行动项不存在")
		return
	}
	response.OK(c, nil)
}

// ── ProjectBaseline 基线 ─────────────────────────────────

// GetProjectBaselines GET /projects/:id/baselines
func (h *Handler) GetProjectBaselines(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectBaselines(projectID))
}

// CreateProjectBaseline POST /projects/:id/baselines
// 版本号缺省时自动取当前最大版本 +1
func (h *Handler) CreateProjectBaseline(c *gin.Context) {
	projectID := c.Param("id")
	user := c.MustGet("user").(*model.User)
	var b model.ProjectBaseline
	if err := c.ShouldBindJSON(&b); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	b.ProjectID = projectID
	if b.Version <= 0 {
		if latest, ok := h.repo.GetLatestProjectBaseline(projectID); ok {
			b.Version = latest.Version + 1
		} else {
			b.Version = 1
		}
	}
	if b.ApprovedBy == "" {
		b.ApprovedBy = user.ID
	}
	if err := h.repo.CreateProjectBaseline(&b); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建基线失败："+err.Error())
		return
	}
	response.Created(c, b)
}

// ── ProjectHealthSnapshot 健康度 ─────────────────────────

// GetProjectHealthSnapshots GET /projects/:id/health-snapshots
func (h *Handler) GetProjectHealthSnapshots(c *gin.Context) {
	projectID := c.Param("id")
	limit := 90
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	response.OK(c, h.repo.GetProjectHealthSnapshots(projectID, limit))
}

// ═══════════════════════════════════════════
// PL4 验收 → 开票条件核对（只读，绝不触发开票/记账）
//
// 设计依据 docs/project-lifecycle-design-2026-09-18.md §4 第 5 条：
//   "G3 验收通过后提醒销售与财务核对付款计划和开票条件。提醒不是直接
//    修改发票或付款计划状态，防止交付事件误触发财务记账。"
//
// 因此本端点只做"核对清单"的只读聚合：把验收记录、付款计划期次、
// 已开票额、已回款额按里程碑对齐，标出哪些期次"验收已通过但尚未全额
// 开票"（BillingReady），供财务人工决定是否开票。原 autoCreateInvoiceOnAcceptance
// 死代码已删除（Task #70），验收通过仅生成 billing_check 待办 + 通知。
// ═══════════════════════════════════════════

// moneyTolerance 金额比较容差（半分钱），与仓库内既有 0.005 约定一致，
// 用于 DECIMAL(14,2) 浮点求和后的等价判断。
const moneyTolerance = 0.005

// billingConditionNode 单个付款计划期次的开票条件核对结果
type billingConditionNode struct {
	PaymentPlanID    string  `json:"paymentPlanId"`
	InstallmentNo    int     `json:"installmentNo"`
	PaymentType      string  `json:"paymentType"`
	MilestoneID      string  `json:"milestoneId"`
	Description      string  `json:"description"`
	PlannedAmount    float64 `json:"plannedAmount"`
	PlannedDate      string  `json:"plannedDate"`
	PlanStatus       string  `json:"planStatus"`
	AcceptanceID     string  `json:"acceptanceId"`
	AcceptanceStatus string  `json:"acceptanceStatus"`
	AcceptancePassed bool    `json:"acceptancePassed"`
	InvoicedAmount   float64 `json:"invoicedAmount"`
	PaidAmount       float64 `json:"paidAmount"`
	// BillingReady：验收已通过且尚未全额开票 → 财务可安排开票
	BillingReady bool `json:"billingReady"`
	// FullyInvoiced：该期次已开票额 ≥ 计划额（容差内）
	FullyInvoiced bool `json:"fullyInvoiced"`
}

// billingConditionsResponse 项目级开票条件核对汇总
type billingConditionsResponse struct {
	ProjectID       string                 `json:"projectId"`
	ProjectName     string                 `json:"projectName"`
	ContractID      string                 `json:"contractId"`
	ContractAmount  float64                `json:"contractAmount"`
	InvoicedTotal   float64                `json:"invoicedTotal"`
	PaidTotal       float64                `json:"paidTotal"`
	Nodes           []billingConditionNode `json:"nodes"`
	AnyBillingReady bool                   `json:"anyBillingReady"`
}

// computeBillingNodes 纯函数：按里程碑把验收/开票/回款对齐到付款计划期次。
//   - 验收匹配：acceptance.MilestoneID == plan.MilestoneID 且 acceptance.Status == "passed"
//   - 期次已开票额：sum(invoice.Amount) where invoice.PaymentPlanID == plan.ID
//   - 期次已回款额：sum(payment.Amount) where payment.PaymentPlanID == plan.ID 且 status==confirmed
//   - BillingReady：验收通过 && 已开票额 < 计划额 - 容差
func computeBillingNodes(
	plans []model.ContractPaymentPlan,
	acceptances []model.ProjectAcceptance,
	invoices []model.Invoice,
	payments []model.PaymentRecord,
) []billingConditionNode {
	// 验收按里程碑索引（仅取已通过）
	passedByMilestone := map[string]model.ProjectAcceptance{}
	for _, a := range acceptances {
		if a.MilestoneID != "" && a.Status == "passed" {
			// 同一里程碑多条验收时保留任意一条已通过记录即可
			if _, exists := passedByMilestone[a.MilestoneID]; !exists {
				passedByMilestone[a.MilestoneID] = a
			}
		}
	}
	// 开票额按期次归集
	invoicedByPlan := map[string]float64{}
	for _, inv := range invoices {
		if inv.PaymentPlanID != "" {
			invoicedByPlan[inv.PaymentPlanID] += inv.Amount
		}
	}
	// 回款额按期次归集（仅 confirmed）
	paidByPlan := map[string]float64{}
	for _, p := range payments {
		if p.Status == "confirmed" && p.PaymentPlanID != "" {
			paidByPlan[p.PaymentPlanID] += p.Amount
		}
	}

	nodes := make([]billingConditionNode, 0, len(plans))
	for _, plan := range plans {
		node := billingConditionNode{
			PaymentPlanID: plan.ID,
			InstallmentNo: plan.InstallmentNo,
			PaymentType:   plan.PaymentType,
			MilestoneID:   plan.MilestoneID,
			Description:   plan.Description,
			PlannedAmount: plan.Amount,
			PlannedDate:   plan.PlannedDate,
			PlanStatus:    plan.Status,
			InvoicedAmount: invoicedByPlan[plan.ID],
			PaidAmount:     paidByPlan[plan.ID],
		}
		if acc, ok := passedByMilestone[plan.MilestoneID]; ok && plan.MilestoneID != "" {
			node.AcceptanceID = acc.ID
			node.AcceptanceStatus = acc.Status
			node.AcceptancePassed = true
		}
		node.FullyInvoiced = node.InvoicedAmount >= plan.Amount-moneyTolerance
		node.BillingReady = node.AcceptancePassed && !node.FullyInvoiced
		nodes = append(nodes, node)
	}
	return nodes
}

// GetProjectBillingConditions GET /projects/:id/billing-conditions
// 只读核对清单：不创建发票、不修改付款计划，仅供财务/销售人工核对。
func (h *Handler) GetProjectBillingConditions(c *gin.Context) {
	projectID := c.Param("id")
	proj, ok := h.repo.GetProject(projectID)
	if !ok {
		response.NotFound(c, "项目不存在")
		return
	}
	resp := billingConditionsResponse{
		ProjectID:   proj.ID,
		ProjectName: proj.Name,
		ContractID:  proj.ContractID,
		Nodes:       []billingConditionNode{},
	}
	if proj.ContractID == "" {
		response.OK(c, resp)
		return
	}
	cont := h.repo.GetContract(proj.ContractID)
	if cont != nil {
		resp.ContractAmount = cont.Amount
	}
	plans := h.repo.GetContractPaymentPlans(proj.ContractID)
	acceptances := h.repo.GetProjectAcceptances(projectID)
	invoices := h.repo.GetInvoicesByContract(proj.ContractID)
	payments := h.repo.GetPaymentRecords(proj.ContractID)

	resp.Nodes = computeBillingNodes(plans, acceptances, invoices, payments)
	for _, n := range resp.Nodes {
		if n.BillingReady {
			resp.AnyBillingReady = true
		}
	}
	resp.InvoicedTotal = h.repo.GetContractInvoicedTotal(proj.ContractID)
	for _, p := range payments {
		if p.Status == "confirmed" {
			resp.PaidTotal += p.Amount
		}
	}
	response.OK(c, resp)
}
