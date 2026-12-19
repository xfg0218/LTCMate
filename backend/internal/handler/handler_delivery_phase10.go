package handler

import (
	"fmt"
	"log"
	"strings"
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 增量4：阶段10 项目交付闭环（事项#336-414 + A10 自动化规则）
// A10-01 合同签署→自动立项草稿 / A10-06 致命缺陷即时通知
// 交付调度器见 delivery_scheduler.go
// ═══════════════════════════════════════════

// autoCreateProjectDraft A10-01：合同签署 → 幂等创建项目草稿（Sprint3 L5：draft 待立项审批，须提交立项申请后方可正式立项）
func (h *Handler) autoCreateProjectDraft(cont *model.Contract) {
	if cont == nil || h.repo.GetProjectByContractID(cont.ID) != nil {
		return // 已有项目，幂等跳过
	}
	now := time.Now().Format(time.RFC3339)
	// #21 BAC 语义：预算=交付成本，优先取来源商机最新成本估算 TotalCost；
	// 合同 Amount 是收入，不得冒充成本预算；无估算时留 0，由 PM 立项时补填。
	var budget float64
	if cont.OpportunityID != "" {
		for _, ce := range h.repo.GetCostEstimations(cont.OpportunityID) { // created_at DESC
			if ce.TotalCost > 0 {
				budget = ce.TotalCost
				break
			}
		}
	}
	p := &model.Project{
		ID:             fmt.Sprintf("prj-%d", time.Now().UnixNano()),
		Name:           cont.Name + "（交付项目）",
		ContractID:     cont.ID,
		CustomerID:     cont.CustomerID,
		ProjectType:    "implementation",
		Status:         "draft",
		ProjectManager: cont.OwnerID,
		BudgetAmount:   budget,
		StartDate:      time.Now().Format("2006-01-02"),
		PlannedEndDate: cont.EndDate, // #4 计划结束日期继承合同结束日期
		Description:    "合同签署自动生成，请提交立项审批",
		Remark:         "合同签署自动生成",
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	// #4 订单关联与交付范围摘要：从合同名下订单带出，无订单不杜撰
	if order := h.repo.GetOrderByContractID(cont.ID); order != nil {
		p.OrderID = order.ID
		var parts []string
		for _, it := range h.repo.GetOrderItems(order.ID) {
			part := it.ProductName
			if it.Quantity > 0 {
				part += fmt.Sprintf("×%g", it.Quantity)
				if it.Unit != "" {
					part += it.Unit
				}
			}
			parts = append(parts, part)
		}
		p.DeliveryScope = strings.Join(parts, "；")
	}
	if err := h.repo.CreateProject(p); err != nil {
		log.Printf("[Delivery] autoCreateProjectDraft(%s): %v", cont.ID, err)
		return
	}

	content := fmt.Sprintf("合同「%s」已签署，项目「%s」已自动创建（%s），请提交立项审批", cont.Name, p.Name, p.ProjectNumber)
	for _, u := range h.repo.GetUsers() {
		if u.Status != 1 {
			continue
		}
		if u.ID == cont.OwnerID || u.IsAdmin || u.RoleID == "role-pm" {
			h.notifyUser(u.ID, "project", "P1", "项目已创建，待提交立项审批", content,
				fmt.Sprintf("/projects/%s", p.ID), p.ID, "project")
		}
	}
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"),
		Type: "create", Icon: "＋",
		Text: fmt.Sprintf("合同签署自动创建项目「%s」（待立项审批）", p.Name), Time: "刚刚",
	})
}

// notifyFatalBug A10-06：致命缺陷（fatal/critical）即时 P0 通知 PM 与管理层，提示阻断发布
func (h *Handler) notifyFatalBug(bug *model.Bug) {
	if bug == nil {
		return
	}
	proj, ok := h.repo.GetProject(bug.ProjectID)
	if !ok {
		return
	}
	title := fmt.Sprintf("致命缺陷：%s", bug.Title)
	content := fmt.Sprintf("项目「%s」发现致命缺陷「%s」（严重级 %s），请评估阻断发布", proj.Name, bug.Title, bug.Severity)
	notified := map[string]bool{}
	if bug.AssigneeID != "" {
		h.notifyUser(bug.AssigneeID, "project", "P0", title, content,
			fmt.Sprintf("/projects/%s", proj.ID), bug.ID, "bug")
		notified[bug.AssigneeID] = true
	}
	if proj.ProjectManager != "" && !notified[proj.ProjectManager] {
		h.notifyUser(h.repo.ResolveProjectManagerUserID(proj.ProjectManager), "project", "P0", title, content,
			fmt.Sprintf("/projects/%s", proj.ID), bug.ID, "bug")
		notified[proj.ProjectManager] = true
	}
	for _, u := range h.repo.GetUsers() {
		if u.Status != 1 || notified[u.ID] {
			continue
		}
		if u.IsAdmin || u.RoleID == "role-director" {
			h.notifyUser(u.ID, "project", "P0", title, content,
				fmt.Sprintf("/projects/%s", proj.ID), bug.ID, "bug")
			notified[u.ID] = true
		}
	}
}
