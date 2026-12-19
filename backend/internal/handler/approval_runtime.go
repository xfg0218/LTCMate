package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/pkg/response"

	"github.com/gin-gonic/gin"
)

func (h *Handler) withApprovalLock(id string, fn func(*Handler, *model.Approval) error) error {
	return h.repo.WithApprovalLock(id, func(r *repository.Repository, ap *model.Approval) error {
		tx := *h
		tx.repo = r
		return fn(&tx, ap)
	})
}

// approvalConditionVars 只从持久化资源读取条件数值。Payload 仍供业务动作使用，
// 但不能改变选流、金额阈值或节点条件。无资源的通用审批没有可信数值变量。
func (h *Handler) approvalConditionVars(ap *model.Approval) (map[string]float64, error) {
	vars := map[string]float64{}
	if ap.ResourceID == "" {
		if ap.ResourceType != "" {
			return nil, fmt.Errorf("审批资源 ID 不能为空")
		}
		return vars, nil
	}
	record, err := h.repo.ApprovalResourceRecord(ap.ResourceType, ap.ResourceID)
	if err != nil {
		return nil, err
	}
	for key, value := range record {
		text := fmt.Sprint(value)
		if b, ok := value.([]byte); ok {
			text = string(b)
		}
		if n, err := strconv.ParseFloat(text, 64); err == nil {
			vars[key] = n
			parts := strings.Split(key, "_")
			for i := 1; i < len(parts); i++ {
				if parts[i] != "" {
					parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
				}
			}
			vars[strings.Join(parts, "")] = n
		}
	}
	switch ap.ResourceType {
	case "quotation":
		vars["amount"] = vars["finalAmount"]
		vars["profitRate"] = 0 // 未测算时采用低毛利审批，不允许客户端伪造高毛利
		for _, cost := range h.repo.GetCostEstimations(fmt.Sprint(record["opportunity_id"])) {
			if cost.QuotationID == ap.ResourceID || cost.QuotationID == "" {
				vars["profitRate"] = cost.ProfitRate
				break
			}
		}
	case "order":
		vars["amount"] = vars["finalAmount"]
	case "bid_project":
		vars["budget"] = vars["budgetAmount"]
	case "project":
		vars["amount"], vars["budget"] = vars["budgetAmount"], vars["budgetAmount"]
	}
	return vars, nil
}

func validateApprovalConditionVars(condition string, vars map[string]float64) error {
	if strings.TrimSpace(condition) == "" {
		return nil
	}
	for _, expr := range strings.Split(condition, "&&") {
		expr = strings.TrimSpace(expr)
		idx := strings.IndexAny(expr, "<>=!")
		if idx <= 0 {
			return fmt.Errorf("无效审批条件 %q", expr)
		}
		field := strings.TrimSpace(expr[:idx])
		lhs, ok := vars[field]
		if !ok || math.IsNaN(lhs) || math.IsInf(lhs, 0) {
			return fmt.Errorf("审批条件缺少可信变量 %q", field)
		}
		op := ""
		for _, candidate := range []string{">=", "<=", "==", "!=", ">", "<"} {
			if strings.HasPrefix(expr[idx:], candidate) {
				op = candidate
				break
			}
		}
		if op == "" {
			return fmt.Errorf("无效审批条件 %q", expr)
		}
		rhs, err := strconv.ParseFloat(strings.TrimSpace(expr[idx+len(op):]), 64)
		if err != nil || math.IsNaN(rhs) || math.IsInf(rhs, 0) {
			return fmt.Errorf("审批条件右值必须为有限数值 %q", expr)
		}
	}
	return nil
}

// runtimeApprovalFlow 用实际步骤识别旧实例；新实例直接读取启动快照。
// 多个候选流程拥有相同 key 时不猜测，交管理员处理。
func (h *Handler) runtimeApprovalFlow(ap *model.Approval, steps []model.ApprovalStep) *model.ApprovalFlow {
	matches := func(f *model.ApprovalFlow) bool {
		keys := map[string]bool{}
		for _, n := range f.Nodes {
			keys[n.Key] = true
		}
		for _, s := range steps {
			if !keys[s.NodeKey] {
				return false
			}
		}
		return len(steps) > 0
	}
	if ap.FlowSnapshot != "" {
		var flow model.ApprovalFlow
		if json.Unmarshal([]byte(ap.FlowSnapshot), &flow) == nil && matches(&flow) {
			return &flow
		}
		return nil
	}
	if ap.FlowID != "" {
		f := h.repo.GetApprovalFlow(ap.FlowID)
		if f != nil && matches(f) {
			return f
		}
		return nil
	}
	var found *model.ApprovalFlow
	for _, f := range h.repo.GetApprovalFlows("", false) {
		if !matches(&f) {
			continue
		}
		if found != nil {
			return nil
		}
		copy := f
		found = &copy
	}
	return found
}

func approvalFlowNode(flow *model.ApprovalFlow, key string) *model.ApprovalFlowNode {
	if flow != nil {
		for i := range flow.Nodes {
			if flow.Nodes[i].Key == key {
				return &flow.Nodes[i]
			}
		}
	}
	return nil
}

func (h *Handler) notifyApprovalAdmins(ap *model.Approval, reason string) {
	for _, u := range h.repo.GetUsers() {
		if u.IsAdmin && u.Status == 1 {
			h.notifyUser(u.ID, "approval", "P0", "审批需要管理员处理", fmt.Sprintf("审批单「%s」：%s", ap.Title, reason), "/approvals", ap.ID, "approval")
		}
	}
}

// activateNextApprovalNode 只选择实际已生成的 waiting 步骤，不再重算条件或角色。
func (h *Handler) activateNextApprovalNode(ap *model.Approval, steps []model.ApprovalStep, nodeKey string) error {
	ids := []string{}
	mode := h.approvalNodeMode(ap, nodeKey)
	for _, s := range steps {
		if s.NodeKey == nodeKey && s.Status == "waiting" {
			ids = append(ids, s.ID)
			if mode == "sequential" {
				break
			}
		}
	}
	if err := h.repo.ActivateApprovalSteps(ap, nodeKey, ids, time.Now()); err != nil {
		return err
	}
	if len(ids) > 0 {
		h.notifyPendingApprovers(ap)
	}
	return nil
}

func (h *Handler) finishApproval(ap *model.Approval, status, comment string, user *model.User) error {
	// 资源消失不能留下“已通过但没有业务对象”的终态。
	if ap.ResourceID != "" {
		if _, err := h.repo.ApprovalResourceRecord(ap.ResourceType, ap.ResourceID); err != nil {
			return err
		}
	}
	if !h.repo.UpdateApprovalStatusCAS(ap.ID, "pending", status, comment, user.ID, user.Name) {
		return repository.ErrApprovalConflict
	}
	if err := h.repo.SkipOpenApprovalSteps(ap.ID); err != nil {
		return err
	}
	if status == "approved" {
		h.executeApprovalBusinessAction(ap, user)
	} else {
		h.revertBusinessOnReject(ap)
	}
	if err := h.verifyApprovalBusinessResult(ap, status); err != nil {
		return err
	}
	ap.Status = status
	h.notifyApprovalResult(ap, status == "approved", user.ID)
	return nil
}

func (h *Handler) finishSingleApproval(c *gin.Context, ap *model.Approval, status, comment string, user *model.User) {
	err := h.withApprovalLock(ap.ID, func(tx *Handler, fresh *model.Approval) error {
		if len(tx.repo.GetApprovalSteps(ap.ID)) != 0 {
			return repository.ErrApprovalConflict
		}
		if fresh.ApproverID != "" && fresh.ApproverID != user.ID && !user.IsAdmin {
			return repository.ErrApprovalConflict
		}
		return tx.finishApproval(fresh, status, comment, user)
	})
	if err != nil {
		log.Printf("[Approval] finish %s: %v", ap.ID, err)
		response.Fail(c, http.StatusConflict, "审批处理失败，未提交，请刷新后重试")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) delegateApprovalRuntime(c *gin.Context, id, toID, comment string, user *model.User) {
	status := http.StatusConflict
	err := h.withApprovalLock(id, func(tx *Handler, ap *model.Approval) error {
		to := tx.repo.GetUserByID(toID)
		if to == nil || to.Status != 1 || toID == user.ID || toID == ap.ApplicantID {
			status = http.StatusBadRequest
			return fmt.Errorf("受托人须为其他有效用户，且不能为申请人")
		}
		steps := tx.repo.GetApprovalSteps(id)
		if len(steps) == 0 {
			if (!user.IsAdmin && ap.ApproverID != user.ID) || toID == ap.ApproverID {
				status = http.StatusForbidden
				return fmt.Errorf("该审批不由您处理或受托人未变更")
			}
			if !tx.repo.UpdateApproval(id, map[string]interface{}{"approver_id": to.ID, "approver_name": to.Name}) {
				return repository.ErrApprovalConflict
			}
		} else {
			target := tx.findActableStep(id, user)
			if target == nil {
				status = http.StatusForbidden
				return fmt.Errorf("当前审批节点不是您的待办")
			}
			node := approvalFlowNode(tx.runtimeApprovalFlow(ap, steps), target.NodeKey)
			if node == nil || !node.AllowDelegate {
				status = http.StatusForbidden
				return fmt.Errorf("当前节点不允许委托")
			}
			if target.ApproverID == toID {
				status = http.StatusBadRequest
				return fmt.Errorf("不能委托给原审批人")
			}
			for _, s := range steps {
				if s.NodeKey == target.NodeKey && s.ApproverID == toID && s.Status != "skipped" && s.Status != "delegated" {
					status = http.StatusBadRequest
					return fmt.Errorf("受托人已参与当前节点，不能合并必要签署")
				}
			}
			if err := tx.repo.InsertDelegatedApprovalStep(*target, *to, comment); err != nil {
				return err
			}
		}
		tx.notifyUser(to.ID, "approval", "P1", "审批委托通知", fmt.Sprintf("「%s」已委托给您，请及时处理", ap.Title), "/approvals", id, "approval")
		return nil
	})
	if err != nil {
		response.Fail(c, status, "审批委托失败："+err.Error())
		return
	}
	response.OK(c, nil)
}

// verifyApprovalBusinessResult 在事务提交前读回业务结果，既捕获 SQL 错误，
// 也捕获旧仓储 bool 返回值被忽略时的零行更新。不另行改动资金/项目函数。
func (h *Handler) verifyApprovalBusinessResult(ap *model.Approval, status string) error {
	if ap.ResourceID == "" {
		return nil
	}
	record, err := h.repo.ApprovalResourceRecord(ap.ResourceType, ap.ResourceID)
	if err != nil {
		return err
	}
	want := map[string]string{}
	approved := status == "approved"
	switch {
	case ap.ResourceType == "quotation":
		want["status"] = "draft"
		if approved {
			want["status"] = "approved"
		}
	case ap.ResourceType == "contract" && ap.Type == "contract_sign":
		want["status"] = "draft"
		if approved {
			want["status"] = "approved"
		}
	case ap.ResourceType == "bid_project" && ap.Type == "bid_decision":
		want["status"] = "draft"
		if approved {
			want["status"] = "preparing"
		}
	case ap.ResourceType == "order" && ap.Type == "order_confirm":
		want["status"] = "draft"
		if approved {
			want["status"] = "approved"
		} else {
			var payload struct {
				PrevStatus string `json:"prevStatus"`
			}
			_ = json.Unmarshal([]byte(ap.Payload), &payload)
			if payload.PrevStatus != "" {
				want["status"] = payload.PrevStatus
			}
		}
	case ap.ResourceType == "invoice" && ap.Type == "invoice_issue":
		want["status"] = "draft"
		if approved {
			want["status"] = "approved"
		}
	case ap.ResourceType == "project" && ap.Type == "project_initiation":
		want["status"] = "initiation_rejected"
		if approved {
			want["status"] = "initiated"
		}
	case ap.ResourceType == "opportunity" && ap.Type == "opportunity_stage":
		want["close_approval_status"] = status
		if approved {
			var payload struct {
				Stage string `json:"stage"`
			}
			_ = json.Unmarshal([]byte(ap.Payload), &payload)
			if payload.Stage == "" {
				return fmt.Errorf("缺少目标商机阶段")
			}
			want["stage"] = payload.Stage
		}
	case ap.ResourceType == "opportunity" && ap.Type == "opportunity_transfer":
		want["transfer_approval_status"] = status
		if approved {
			var payload struct {
				OwnerID string `json:"ownerId"`
			}
			_ = json.Unmarshal([]byte(ap.Payload), &payload)
			if payload.OwnerID == "" {
				return fmt.Errorf("缺少目标负责人")
			}
			want["owner_id"] = payload.OwnerID
		}
	}
	for field, expected := range want {
		if fmt.Sprint(record[field]) != expected {
			return fmt.Errorf("审批业务回写失败：%s.%s 未达到 %s", ap.ResourceType, field, expected)
		}
	}
	return nil
}

// sweepApprovalTimeout 调用方持有审批行锁，阶段更新和自动动作一并提交。
func (h *Handler) sweepApprovalTimeout(ap *model.Approval, now time.Time) (bool, error) {
	steps := h.repo.GetApprovalSteps(ap.ID)
	flow := h.runtimeApprovalFlow(ap, steps)
	var node *model.ApprovalFlowNode
	if len(steps) > 0 {
		node = h.findCurrentFlowNode(flow, steps)
		if node == nil {
			if ap.TimeoutStage == "100" {
				return false, nil
			}
			h.notifyApprovalAdmins(ap, "无法唯一解析实际审批流程或没有激活步骤，已停止自动审批动作")
			if !h.repo.UpdateApproval(ap.ID, map[string]interface{}{"timeout_stage": "100", "timeout_notified": true}) {
				return false, repository.ErrApprovalConflict
			}
			return true, nil
		}
		if ap.FlowSnapshot == "" {
			b, err := json.Marshal(flow)
			if err != nil {
				return false, err
			}
			ap.FlowID, ap.FlowSnapshot = flow.ID, string(b)
			if !h.repo.UpdateApproval(ap.ID, map[string]interface{}{"flow_id": flow.ID, "flow_snapshot": string(b)}) {
				return false, repository.ErrApprovalConflict
			}
		}
		// 存量步骤无法由创建时间推断激活时间，保守地从首次观察开始。
		if ap.ActiveSince == nil || ap.ActiveNodeKey != node.Key {
			if !h.repo.UpdateApproval(ap.ID, map[string]interface{}{"active_node_key": node.Key, "active_since": now, "timeout_stage": "", "timeout_notified": false}) {
				return false, repository.ErrApprovalConflict
			}
			for _, s := range steps {
				if s.Status == "pending" && s.ActivatedAt == nil {
					if !h.repo.UpdateApprovalStep(s.ID, map[string]interface{}{"activated_at": now}) {
						return false, repository.ErrApprovalConflict
					}
				}
			}
			return false, nil
		}
	}
	since := ap.CreatedAt // 无步骤的单级审批在提交时即激活
	if ap.ActiveSince != nil {
		since = *ap.ActiveSince
	}
	timeoutHours := 48
	if node != nil && node.TimeoutHours > 0 {
		timeoutHours = node.TimeoutHours
	}
	hours := now.Sub(since).Hours()
	pct := hours / float64(timeoutHours)
	stage, priority, title := "", "P2", "审批超时预警"
	switch {
	case pct >= 1:
		stage, priority, title = "100", "P0", "审批超时升级"
	case pct >= .8:
		stage, priority, title = "80", "P1", "审批超时催办"
	case pct >= .5:
		stage = "50"
	}
	if stage == "" || timeoutStageRank[stage] <= timeoutStageRank[ap.TimeoutStage] {
		return false, nil
	}
	if !h.repo.UpdateApproval(ap.ID, map[string]interface{}{"timeout_stage": stage, "timeout_notified": true}) {
		return false, repository.ErrApprovalConflict
	}
	h.notifyTimeoutApprovers(*ap, priority, title, fmt.Sprintf("审批单「%s」当前节点已等待 %.0f 小时（阈值 %dh，%.0f%%）", ap.Title, hours, timeoutHours, pct*100))
	if stage == "100" && node != nil {
		switch node.AutoAction {
		case "escalate":
			return true, h.escalateApproval(*ap, flow, node, 0)
		case "reject":
			return true, h.finishApproval(ap, "rejected", "审批超时自动驳回（系统）", &model.User{ID: "system", Name: "系统", IsAdmin: true})
		case "approve":
			return true, h.approveTimedOutNode(ap, node, steps)
		}
	}
	return true, nil
}

// approveTimedOutNode 只处理当前任签节点，再走正常推进路径；不能把节点级配置
// 当作整单授权，也不能用定时器替代会签/顺序签要求的必要人工签署。
func (h *Handler) approveTimedOutNode(ap *model.Approval, node *model.ApprovalFlowNode, steps []model.ApprovalStep) error {
	if node.Mode != "any" {
		h.notifyApprovalAdmins(ap, "会签或顺序签超时，已保留必要签署，不执行自动批准")
		return nil
	}
	for _, step := range steps {
		if step.NodeKey != node.Key || step.Status != "pending" {
			continue
		}
		comment := "当前节点超时自动通过（系统规则）"
		if !h.repo.ClaimApprovalStep(step.ID, map[string]interface{}{
			"status": "approved", "action": "auto_approve", "comment": comment, "acted_at": time.Now().Format(time.RFC3339),
		}) {
			return repository.ErrApprovalConflict
		}
		step.Status, step.Comment = "approved", comment
		return h.advanceApprovalSteps(ap, &step, &model.User{ID: "system", Name: "系统", IsAdmin: true})
	}
	return repository.ErrApprovalConflict
}

// sortedApprovalNodes 稳定排序防止同 Sort 的配置随机重排。
func sortedApprovalNodes(nodes []model.ApprovalFlowNode) []model.ApprovalFlowNode {
	out := append([]model.ApprovalFlowNode(nil), nodes...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Sort < out[j].Sort })
	return out
}

// reconcileApprovalBusinessSweep 审批对账巡检（A8 终态原子性兜底）：
//   - 扫描所有终态（approved/rejected）审批单
//   - 用 verifyApprovalBusinessResult 检测业务记录是否与审批终态一致
//   - 不一致时重放业务动作（executeApprovalBusinessAction / revertBusinessOnReject）
//   - ReconcileRetries ≥ 3 放弃重试并通知管理员人工介入
//   - 所有业务动作天然幂等（状态覆盖写），重放安全
func (h *Handler) reconcileApprovalBusinessSweep() int {
	count := 0
	now := time.Now()
	systemUser := &model.User{ID: "system", Name: "系统", IsAdmin: true}

	var terminal []model.Approval
	terminal = append(terminal, h.repo.GetApprovalsByStatus("approved")...)
	terminal = append(terminal, h.repo.GetApprovalsByStatus("rejected")...)

	for i := range terminal {
		ap := &terminal[i]
		// 只处理近 30 天更新的终态审批，避免全量扫描历史
		if now.Sub(ap.UpdatedAt) > 30*24*time.Hour {
			continue
		}
		if ap.ResourceID == "" {
			continue
		}
		// 纯读校验：业务记录已一致则跳过
		if err := h.verifyApprovalBusinessResult(ap, ap.Status); err == nil {
			continue
		}
		// 超过重试上限，通知管理员人工介入，不再自动重试
		if ap.ReconcileRetries >= 3 {
			if !ap.TimeoutNotified {
				h.notifyApprovalAdmins(ap, fmt.Sprintf("审批对账失败已 %d 次，业务状态与审批终态不一致，请人工核查修复", ap.ReconcileRetries))
				h.repo.UpdateApproval(ap.ID, map[string]interface{}{"timeout_notified": true})
			}
			continue
		}
		// 重放业务动作
		if ap.Status == "approved" {
			h.executeApprovalBusinessAction(ap, systemUser)
		} else {
			h.revertBusinessOnReject(ap)
		}
		// 再次校验，成功则计数，失败则递增重试
		if err := h.verifyApprovalBusinessResult(ap, ap.Status); err == nil {
			h.repo.UpdateApproval(ap.ID, map[string]interface{}{"reconcile_retries": 0, "timeout_notified": false})
			count++
			log.Printf("[Approval] reconcile fixed id=%s status=%s resource=%s/%s", ap.ID, ap.Status, ap.ResourceType, ap.ResourceID)
		} else {
			retries := ap.ReconcileRetries + 1
			h.repo.UpdateApproval(ap.ID, map[string]interface{}{"reconcile_retries": retries})
			log.Printf("[Approval] reconcile retry id=%s status=%s retries=%d err=%v", ap.ID, ap.Status, retries, err)
		}
	}
	return count
}
