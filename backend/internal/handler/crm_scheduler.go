package handler

import (
	"fmt"
	"log"
	"strings"
	"time"

	"ltcmate/internal/model"
	"ltcmate/internal/repository"
)

// ═══════════════════════════════════════════
// CRM 调度器（阶段三/四补强）
// 时间驱动任务：阶段停留预警（#108）、客户流失预警（#84）。
// 仿 marketing_scheduler.go：启动即跑一次，之后每小时执行；所有任务幂等。
// ═══════════════════════════════════════════

// 各阶段停留阈值（天），事项#108（S1-S5 映射到现行 6 阶段制的前四个开放阶段）
var stageStallThresholds = map[string]int{
	"discovery":    14,
	"qualification": 21,
	"proposal":     30,
	"negotiation":  21,
}

// StartCRMScheduler 启动进程内定时器（延迟 45s，错开营销调度器与启动迁移）
func (h *Handler) StartCRMScheduler() {
	go func() {
		time.Sleep(45 * time.Second)
		h.RunCRMJobs()
		ticker := time.NewTicker(1 * time.Hour)
		for range ticker.C {
			h.RunCRMJobs()
		}
	}()
}

// RunCRMJobs 执行全部 CRM 定时任务（管理端可手动触发）
func (h *Handler) RunCRMJobs() {
	stalled := h.runStageStallSweep()
	churned := h.runChurnSweep()
	quotEvents := h.runQuotationSweep()
	bidEvents := h.runBidSweep()
	announcements := h.runBidAnnouncementSweep()
	qualAlerts := h.runQualificationSweep()
	contractEvents := h.runContractSweep()
	automated := h.RunAutomationSweep()
	envRecycled := h.runPresalesEnvSweep()
	approvalTimeouts := h.runApprovalTimeoutSweep()
	followUps := h.runFollowUpReminderSweep()
	if stalled+churned+quotEvents+bidEvents+announcements+qualAlerts+contractEvents+automated+envRecycled+approvalTimeouts+followUps > 0 {
		log.Printf("[CRM] scheduler: stallAlerts=%d churnChanges=%d quotationEvents=%d bidEvents=%d announcements=%d qualAlerts=%d contractEvents=%d automation=%d envRecycled=%d approvalTimeouts=%d followUps=%d",
			stalled, churned, quotEvents, bidEvents, announcements, qualAlerts, contractEvents, automated, envRecycled, approvalTimeouts, followUps)
	}
}

// runApprovalTimeoutSweep 全局审批超时分级提醒（Sprint7 补强，幂等）：
//   - 扫描所有 pending 审批单（不限类型）
//   - 匹配审批流节点读取 TimeoutHours（默认 48h）
//   - 分级：50% → P2 预警，80% → P1 催办，100% → P0 升级
//   - AutoAction: escalate → 自动升级到下一节点审批人；reject → 自动驳回
//   - TimeoutStage 幂等："" → "50" → "80" → "100" 只升级不降级
var timeoutStageRank = map[string]int{"": 0, "50": 1, "80": 2, "100": 3}

func (h *Handler) runApprovalTimeoutSweep() int {
	count := 0
	now := time.Now()

	// 预加载所有启用审批流，按 Code 建索引
	flowByCode := map[string]*model.ApprovalFlow{}
	for _, f := range h.repo.GetApprovalFlows("", true) {
		flowByCode[f.Code] = &f
	}
	// 补充按 ResourceType 索引（用于 Type 与 Code 不直接匹配的场景）
	flowByResType := map[string]*model.ApprovalFlow{}
	for _, f := range h.repo.GetApprovalFlows("", true) {
		if _, ok := flowByResType[f.ResourceType]; !ok {
			flowByResType[f.ResourceType] = &f
		}
	}

	for _, ap := range h.repo.GetApprovalsByStatus("pending") {
		// 查找匹配的审批流：先按 Type==Code，再按 ResourceType
		flow := flowByCode[ap.Type]
		if flow == nil {
			flow = flowByResType[ap.ResourceType]
		}

		// 确定当前节点超时阈值
		timeoutHours := 48
		var currentNode *model.ApprovalFlowNode
		if flow != nil {
			steps := h.repo.GetApprovalSteps(ap.ID)
			currentNode = h.findCurrentFlowNode(flow, steps)
			if currentNode != nil && currentNode.TimeoutHours > 0 {
				timeoutHours = currentNode.TimeoutHours
			}
		}

		hours := now.Sub(ap.CreatedAt).Hours()
		totalTimeout := float64(timeoutHours)

		// 计算当前所处阶段
		pct := hours / totalTimeout
		newStage := ""
		switch {
		case pct >= 1.0:
			newStage = "100"
		case pct >= 0.8:
			newStage = "80"
		case pct >= 0.5:
			newStage = "50"
		}
		if newStage == "" || timeoutStageRank[newStage] <= timeoutStageRank[ap.TimeoutStage] {
			continue
		}

		// 更新 TimeoutStage（兼容旧字段 TimeoutNotified）
		h.repo.UpdateApproval(ap.ID, map[string]interface{}{
			"timeout_stage":    newStage,
			"timeout_notified": true,
		})
		count++

		// 确定优先级和标题
		priority := "P2"
		title := "审批超时预警"
		switch newStage {
		case "80":
			priority = "P1"
			title = "审批超时催办"
		case "100":
			priority = "P0"
			title = "审批超时升级"
		}

		content := fmt.Sprintf("审批单「%s」已提交 %.0f 小时（超时阈值 %dh，已达 %.0f%%），请尽快处理",
			ap.Title, hours, timeoutHours, pct*100)

		// 通知当前待审批人
		notified := h.notifyTimeoutApprovers(ap, priority, title, content)

		// 100% 超时执行自动动作
		if newStage == "100" && currentNode != nil {
			switch currentNode.AutoAction {
			case "escalate":
				h.escalateApproval(ap, flow, currentNode, notified)
			case "reject":
				h.autoRejectApproval(ap, notified)
			case "approve":
				h.autoApproveApproval(ap, notified)
			}
		}

		log.Printf("[CRM] approval timeout: id=%s title=%s hours=%.0f/%dh stage=%s approvers=%d",
			ap.ID, ap.Title, hours, timeoutHours, newStage, notified)
	}
	return count
}

// findCurrentFlowNode 查找审批流中当前待审批节点
func (h *Handler) findCurrentFlowNode(flow *model.ApprovalFlow, steps []model.ApprovalStep) *model.ApprovalFlowNode {
	for _, st := range steps {
		if st.Status != "pending" {
			continue
		}
		for i := range flow.Nodes {
			if flow.Nodes[i].Key == st.NodeKey {
				return &flow.Nodes[i]
			}
		}
	}
	return nil
}

// notifyTimeoutApprovers 通知所有 pending 步骤审批人（超时场景），返回通知人数
func (h *Handler) notifyTimeoutApprovers(ap model.Approval, priority, title, content string) int {
	notified := map[string]bool{}
	for _, st := range h.repo.GetApprovalSteps(ap.ID) {
		if st.Status != "pending" || st.ApproverID == "" {
			continue
		}
		target := st.ApproverID
		if st.DelegatedTo != "" {
			target = st.DelegatedTo
		}
		if notified[target] {
			continue
		}
		notified[target] = true
		h.notifyUser(target, "reminder", priority, title, content,
			"/approvals", ap.ID, "approval")
	}
	if len(notified) == 0 && ap.ApproverID != "" {
		h.notifyUser(ap.ApproverID, "reminder", priority, title, content,
			"/approvals", ap.ID, "approval")
		notified[ap.ApproverID] = true
	}
	return len(notified)
}

// escalateApproval 自动升级到下一节点审批人
func (h *Handler) escalateApproval(ap model.Approval, flow *model.ApprovalFlow, currentNode *model.ApprovalFlowNode, prevCount int) {
	if flow == nil {
		return
	}
	// 找到当前节点在流中的位置，取下一个节点
	found := false
	var nextNode *model.ApprovalFlowNode
	for i := range flow.Nodes {
		if found {
			nextNode = &flow.Nodes[i]
			break
		}
		if flow.Nodes[i].Key == currentNode.Key {
			found = true
		}
	}
	if nextNode == nil {
		return
	}
	// 通知下一级审批人
	for _, approverID := range nextNode.ApproverIDs {
		h.notifyUser(approverID, "reminder", "P0", "审批升级通知",
			fmt.Sprintf("审批单「%s」因超时已升级到您审批，请优先处理", ap.Title),
			"/approvals", ap.ID, "approval")
	}
	log.Printf("[CRM] approval escalated: id=%s from=%s to=%s", ap.ID, currentNode.Key, nextNode.Key)
}

// autoRejectApproval 自动驳回超时审批单
func (h *Handler) autoRejectApproval(ap model.Approval, prevCount int) {
	if !h.repo.UpdateApprovalStatusCAS(ap.ID, "pending", "rejected", "审批超时自动驳回（系统）", "system", "系统") {
		return
	}
	h.notifyUser(ap.ApplicantID, "reminder", "P0", "审批单已自动驳回",
		fmt.Sprintf("您提交的审批单「%s」因超时未处理已被系统自动驳回，请重新提交或联系审批人", ap.Title),
		"/approvals", ap.ID, "approval")
	log.Printf("[CRM] approval auto-rejected: id=%s title=%s", ap.ID, ap.Title)
}

// autoApproveApproval 自动批准超时审批单（AutoAction=approve）。
// P2 补齐：原实现仅有 escalate/reject 分支；CAS 防并发，剩余步骤置跳过并回写业务动作。
func (h *Handler) autoApproveApproval(ap model.Approval, prevCount int) {
	if !h.repo.UpdateApprovalStatusCAS(ap.ID, "pending", "approved", "审批超时自动批准（系统）", "system", "系统") {
		return
	}
	for _, st := range h.repo.GetApprovalSteps(ap.ID) {
		if st.Status == "pending" || st.Status == "waiting" {
			h.repo.UpdateApprovalStep(st.ID, map[string]interface{}{"status": "skipped"})
		}
	}
	ap.Status = "approved"
	h.executeApprovalBusinessAction(&ap, &model.User{ID: "system", Name: "系统", IsAdmin: true})
	h.notifyUser(ap.ApplicantID, "reminder", "P0", "审批单已自动批准",
		fmt.Sprintf("您提交的审批单「%s」因超时未处理已被系统自动批准（流程定义 AutoAction=approve）", ap.Title),
		"/approvals", ap.ID, "approval")
	log.Printf("[CRM] approval auto-approved: id=%s title=%s", ap.ID, ap.Title)
}

// runBidSweep 投标时间驱动扫描（阶段七，规则 A7-03）：
//   - 截止前 14/7/3 天提醒负责人（deadline_remind_stage 幂等）
//   - 开标前 1 天提醒（标记 "O"，与截止提醒生命周期互斥）
//   - 中标/丢标后存在未退保证金 → 退款提醒（标记 "G"）
func (h *Handler) runBidSweep() int {
	count := 0
	now := time.Now()
	for _, p := range h.repo.GetBidProjects() {
		switch {
		case p.Status == "decision" || p.Status == "preparing" || p.Status == "reviewing":
			if p.BidDeadline == "" {
				continue
			}
			dl, err := parseMATime(p.BidDeadline)
			if err != nil {
				continue
			}
			daysLeft := int(dl.Sub(now).Hours() / 24)
			if daysLeft < 0 {
				continue
			}
			stage := ""
			switch {
			case daysLeft <= 3:
				stage = "3"
			case daysLeft <= 7:
				stage = "7"
			case daysLeft <= 14:
				stage = "14"
			}
			if stage != "" && p.DeadlineRemindStage != stage {
				h.repo.UpdateBidProject(p.ID, map[string]interface{}{"deadline_remind_stage": stage})
				count++
				priority := "P2"
				if stage == "3" {
					priority = "P1"
				}
				h.notifyUser(p.OwnerID, "reminder", priority, "投标截止提醒",
					fmt.Sprintf("投标项目「%s」投标截止时间为 %s，剩余 %d 天，请检查标书编制进度",
						p.Title, p.BidDeadline, daysLeft),
					fmt.Sprintf("/bids/%s", p.ID), p.ID, "bid_project")
			}
		case p.Status == "submitted" && p.OpenBidTime != "":
			ot, err := parseMATime(p.OpenBidTime)
			if err != nil {
				continue
			}
			daysLeft := int(ot.Sub(now).Hours() / 24)
			if daysLeft >= 0 && daysLeft <= 1 && p.DeadlineRemindStage != "O" {
				h.repo.UpdateBidProject(p.ID, map[string]interface{}{"deadline_remind_stage": "O"})
				count++
				h.notifyUser(p.OwnerID, "reminder", "P1", "开标提醒",
					fmt.Sprintf("投标项目「%s」将于 %s 开标（地点：%s），请做好开标准备",
						p.Title, p.OpenBidTime, firstNonEmpty(p.BidLocation, "待定")),
					fmt.Sprintf("/bids/%s", p.ID), p.ID, "bid_project")
			}
		case p.Status == "won" || p.Status == "lost":
			pendingRefund := false
			for _, g := range h.repo.GetBidGuarantees(p.ID) {
				if g.RefundStatus == "pending" {
					pendingRefund = true
					break
				}
			}
			if !pendingRefund {
				continue
			}
			// 复提醒：未提醒过或距上次提醒 ≥72h 再次提醒（原一次性 "G" 标记保留兼容）
			if p.GuaranteeRemindAt != "" {
				last, err := parseMATime(p.GuaranteeRemindAt)
				if err == nil && now.Sub(last).Hours() < 72 {
					continue
				}
			}
			h.repo.UpdateBidProject(p.ID, map[string]interface{}{
				"deadline_remind_stage":  "G",
				"guarantee_remind_count": p.GuaranteeRemindCount + 1,
				"guarantee_remind_at":    now.Format(time.RFC3339),
			})
			count++
			h.notifyUser(p.OwnerID, "reminder", "P1", "投标保证金退还跟进提醒",
				fmt.Sprintf("投标项目「%s」已结束，仍有未退还的投标保证金（已累计提醒 %d 次），请尽快联系招标方/代理机构跟进退款",
					p.Title, p.GuaranteeRemindCount+1),
				fmt.Sprintf("/bids/%s", p.ID), p.ID, "bid_project")
		}
	}
	return count
}

// runBidAnnouncementSweep 招标公告监控（#207，模拟爬取）：
// 按启用中的监控源（bid_sources）关键词生成当日公告，写入 bid_monitor_results；
// 按「监控源+公告标题」去重实现幂等；有新公告时通知管理员到招标监控页处理。
// （真实对接政府采购网/三方平台爬虫归口系统集成专项，此处为受控模拟数据源）
func (h *Handler) runBidAnnouncementSweep() int {
	count := 0
	now := time.Now()
	today := now.Format("2006-01-02")
	deadline := now.AddDate(0, 0, 21).Format("2006-01-02")
	for _, src := range h.repo.GetBidSources() {
		if src.Status != "active" || strings.TrimSpace(src.Keywords) == "" {
			continue
		}
		existing := map[string]bool{}
		for _, m := range h.repo.GetBidMonitorResults(src.ID, "") {
			existing[m.ProjectName] = true
		}
		for _, kw := range strings.FieldsFunc(src.Keywords, func(r rune) bool {
			return r == ',' || r == '，' || r == ';' || r == '；'
		}) {
			kw = strings.TrimSpace(kw)
			if kw == "" {
				continue
			}
			name := fmt.Sprintf("%s采购项目公告（%s·模拟爬取）", kw, today)
			if existing[name] {
				continue
			}
			budget := float64(80+len(kw)*37%120) * 10000 // 确定性伪预算，避免重复运行时漂移
			m := model.BidMonitorResult{
				SourceID:    src.ID,
				ProjectName: name,
				Buyer:       firstNonEmpty(src.Region, "政府采购") + "采购人",
				Budget:      budget,
				Region:      src.Region,
				PublishDate: today,
				Deadline:    deadline,
				Status:      "new",
				Remark:      "监控源自动采集（模拟）：" + src.Name,
			}
			if err := h.repo.CreateBidMonitorResult(&m); err == nil {
				existing[name] = true
				count++
			}
		}
	}
	if count > 0 {
		log.Printf("[CRM] bid announcement crawl (simulated): new=%d", count)
		notified := 0
		for _, u := range h.repo.GetUsers() {
			if !u.IsAdmin || u.Status != 1 {
				continue
			}
			h.notifyUser(u.ID, "reminder", "P2", "招标监控：发现新公告",
				fmt.Sprintf("招标公告监控本次新采集 %d 条公告（模拟爬取），请到招标监控页筛选评估并转化", count),
				"/bid-monitor", "", "bid_monitor")
			notified++
			if notified >= 3 {
				break
			}
		}
	}
	return count
}

// qualExpiryRank 资质到期提醒阶段只升级不降级（90→60→30→X）
var qualExpiryRank = map[string]int{"": 0, "90": 1, "60": 2, "30": 3, "X": 4}

// runQualificationSweep 资质证件有效期预警（#224）：
// 到期前 90/60/30 天分级提醒，过期置 expired；remind_stage 幂等只升级。
func (h *Handler) runQualificationSweep() int {
	count := 0
	now := time.Now()
	for _, q := range h.repo.GetQualifications() {
		if q.ExpireDate == "" {
			continue
		}
		exp, err := parseMATime(q.ExpireDate)
		if err != nil {
			continue
		}
		daysLeft := int(exp.Sub(now).Hours() / 24)
		stage := ""
		switch {
		case daysLeft < 0:
			stage = "X"
		case daysLeft <= 30:
			stage = "30"
		case daysLeft <= 60:
			stage = "60"
		case daysLeft <= 90:
			stage = "90"
		}
		if stage == "" || qualExpiryRank[stage] <= qualExpiryRank[q.RemindStage] {
			continue
		}
		status := "expiring"
		if stage == "X" {
			status = "expired"
		}
		h.repo.UpdateQualification(q.ID, map[string]interface{}{"remind_stage": stage, "status": status})
		count++
		priority := "P2"
		if stage == "30" || stage == "X" {
			priority = "P1"
		}
		var content string
		if stage == "X" {
			content = fmt.Sprintf("资质「%s」已于 %s 过期，请立即启动补办/换证，避免影响投标资格审查", q.Name, q.ExpireDate)
		} else {
			content = fmt.Sprintf("资质「%s」将于 %s 到期（剩余 %d 天），请提前安排续期/换证", q.Name, q.ExpireDate, daysLeft)
		}
		if q.OwnerID != "" {
			h.notifyUser(q.OwnerID, "risk", priority, "资质到期预警", content, "/qualifications", q.ID, "qualification")
		} else {
			notified := 0
			for _, u := range h.repo.GetUsers() {
				if !u.IsAdmin || u.Status != 1 {
					continue
				}
				h.notifyUser(u.ID, "risk", priority, "资质到期预警", content, "/qualifications", q.ID, "qualification")
				notified++
				if notified >= 3 {
					break
				}
			}
		}
		log.Printf("[CRM] qualification expiry alert: id=%s name=%s stage=%s daysLeft=%d", q.ID, q.Name, stage, daysLeft)
	}
	return count
}

// contractExpiryRank 到期提醒阶段只升级不降级（90→60→30→X）
var contractExpiryRank = map[string]int{"": 0, "90": 1, "60": 2, "30": 3, "X": 4}

// paperContractRank 纸质签署回收提醒阶段只升级不降级（7→14→escalated）
var paperContractRank = map[string]int{"": 0, "7": 1, "14": 2, "escalated": 3}

// runContractSweep 合同时间驱动扫描（阶段八，规则 A8-04/A8-05/A8-06）：
//   - 履约义务：到期前 7 天提醒，逾期自动置 overdue（remind_sent 幂等）
//   - 付款计划的提醒/逾期/催收统一由 ar_scheduler（A9-03~06）负责，避免双重提醒
//   - 合同到期：90/60/30 天分级提醒，过期自动置 expired（expiry_remind_stage 幂等）
func (h *Handler) runContractSweep() int {
	count := 0
	now := time.Now()
	contractByID := map[string]model.Contract{}
	for _, ct := range h.repo.GetContracts(repository.AllScope()) {
		contractByID[ct.ID] = ct
	}

	for _, ob := range h.repo.SweepObligations() {
		if ob.DueDate == "" {
			continue
		}
		due, err := parseMATime(ob.DueDate)
		if err != nil {
			continue
		}
		daysLeft := int(due.Sub(now).Hours() / 24)
		ct := contractByID[ob.ContractID]
		target := firstNonEmpty(ob.ResponsibleID, ct.OwnerID)
		if daysLeft < 0 && ob.Status != "overdue" {
			h.repo.UpdateContractObligation(ob.ID, map[string]interface{}{"status": "overdue"})
			count++
			h.notifyUser(target, "risk", "P1", "履约义务逾期",
				fmt.Sprintf("合同「%s」履约义务「%s」已逾期（原定 %s），请尽快处理", ct.Name, ob.Description, ob.DueDate),
				fmt.Sprintf("/contracts/%s", ct.ID), ct.ID, "contract")
			continue
		}
		if daysLeft >= 0 && daysLeft <= 7 && !ob.RemindSent {
			h.repo.UpdateContractObligation(ob.ID, map[string]interface{}{"remind_sent": true})
			count++
			h.notifyUser(target, "reminder", "P2", "履约义务即将到期",
				fmt.Sprintf("合同「%s」履约义务「%s」将于 %s 到期（剩余 %d 天）", ct.Name, ob.Description, ob.DueDate, daysLeft),
				fmt.Sprintf("/contracts/%s", ct.ID), ct.ID, "contract")
		}
	}

	for _, ct := range contractByID {
		if ct.EndDate == "" || (ct.Status != "signed" && ct.Status != "completed") {
			continue
		}
		end, err := parseMATime(ct.EndDate)
		if err != nil {
			continue
		}
		daysLeft := int(end.Sub(now).Hours() / 24)
		if daysLeft < 0 {
			if ct.ExpiryRemindStage != "X" {
				h.repo.UpdateContract(ct.ID, map[string]interface{}{"expiry_remind_stage": "X", "status": "expired"})
				count++
				h.notifyUser(ct.OwnerID, "risk", "P2", "合同已到期",
					fmt.Sprintf("合同「%s」已于 %s 到期，状态已置为已到期；如有续约意向请发起续约流程", ct.Name, ct.EndDate),
					fmt.Sprintf("/contracts/%s", ct.ID), ct.ID, "contract")
			}
			continue
		}
		stage := ""
		switch {
		case daysLeft <= 30:
			stage = "30"
		case daysLeft <= 60:
			stage = "60"
		case daysLeft <= 90:
			stage = "90"
		}
		if stage != "" && contractExpiryRank[stage] > contractExpiryRank[ct.ExpiryRemindStage] {
			h.repo.UpdateContract(ct.ID, map[string]interface{}{"expiry_remind_stage": stage})
			count++
			h.notifyUser(ct.OwnerID, "reminder", "P2", "合同到期提醒",
				fmt.Sprintf("合同「%s」将于 %s 到期（剩余 %d 天），请评估续约或收尾安排", ct.Name, ct.EndDate, daysLeft),
				fmt.Sprintf("/contracts/%s", ct.ID), ct.ID, "contract")
		}
	}

	// Part 3: 纸质签署回收扫描（7/14 天未回收升级提醒）
	for _, ct := range h.repo.SweepPaperContracts() {
		if ct.ShippedAt == "" {
			continue
		}
		shippedAt, err := parseMATime(ct.ShippedAt)
		if err != nil {
			continue
		}
		daysSinceShipped := int(now.Sub(shippedAt).Hours() / 24)
		stage := ct.SentBackRemindStage
		if daysSinceShipped >= 14 && paperContractRank[stage] < paperContractRank["14"] {
			h.repo.UpdateContract(ct.ID, map[string]interface{}{"sent_back_remind_stage": "escalated"})
			count++
			h.notifyUser(ct.OwnerID, "risk", "P1", "纸质合同签署超期未回收",
				fmt.Sprintf("合同「%s」纸质版已寄出 %d 天（%s），超过 14 天仍未回收，已升级至管理层", ct.Name, daysSinceShipped, ct.ShippedAt),
				fmt.Sprintf("/contracts/%s", ct.ID), ct.ID, "contract")
		} else if daysSinceShipped >= 7 && paperContractRank[stage] < paperContractRank["7"] {
			h.repo.UpdateContract(ct.ID, map[string]interface{}{"sent_back_remind_stage": "7"})
			count++
			h.notifyUser(ct.OwnerID, "reminder", "P2", "纸质合同签署回收提醒",
				fmt.Sprintf("合同「%s」纸质版已寄出 %d 天（%s），请关注签署回收进度", ct.Name, daysSinceShipped, ct.ShippedAt),
				fmt.Sprintf("/contracts/%s", ct.ID), ct.ID, "contract")
		}
	}

	return count
}

// runQuotationSweep 报价有效期与跟进扫描（事项#184/#192/#193，规则 A6-04/A6-05）：
//   - 有效期已过 → 状态置为 expired 并通知负责人
//   - 到期前 7 天 → 提醒负责人（expiry_notified 幂等）
//   - 已发送满 7 天仍无反馈（状态停在 sent）→ 提醒跟进（followup_notified 幂等）
func (h *Handler) runQuotationSweep() int {
	count := 0
	today := time.Now()
	for _, q := range h.repo.GetSweepQuotations() {
		quot := q
		validUntil, err := parseMATime(quot.ValidUntil)
		if err != nil {
			continue
		}
		daysLeft := int(validUntil.Sub(today).Hours() / 24)

		// 已过期：自动置为 expired
		if daysLeft < 0 {
			h.repo.UpdateQuotationStatus(quot.ID, "expired")
			count++
			h.notifyUser(quot.OwnerID, "risk", "P2", "报价已过期",
				fmt.Sprintf("报价单「%s」已过有效期（%s），状态已置为已过期；如客户仍有意向请重新报价",
					firstNonEmpty(quot.Title, quot.QuotNumber), quot.ValidUntil),
				"/quotations", quot.ID, "quotation")
			continue
		}

		// 到期前 7 天提醒（幂等）
		if daysLeft <= 7 && !quot.ExpiryNotified {
			h.repo.UpdateQuotation(quot.ID, map[string]interface{}{"expiry_notified": true})
			count++
			h.notifyUser(quot.OwnerID, "reminder", "P2", "报价即将到期",
				fmt.Sprintf("报价单「%s」将于 %s 到期（剩余 %d 天），请跟进客户决策",
					firstNonEmpty(quot.Title, quot.QuotNumber), quot.ValidUntil, daysLeft),
				"/quotations", quot.ID, "quotation")
		}

		// 已发送 7 天无反馈提醒（幂等）
		if quot.Status == "sent" && quot.SentAt != "" && !quot.FollowupNotified {
			if sentAt, err := parseMATime(quot.SentAt); err == nil {
				if int(today.Sub(sentAt).Hours()/24) >= 7 {
					h.repo.UpdateQuotation(quot.ID, map[string]interface{}{"followup_notified": true})
					count++
					h.notifyUser(quot.OwnerID, "reminder", "P2", "报价跟进提醒",
						fmt.Sprintf("报价单「%s」已发送超过 7 天且客户无反馈，请及时跟进",
							firstNonEmpty(quot.Title, quot.QuotNumber)),
						"/quotations", quot.ID, "quotation")
				}
			}
		}
	}
	return count
}

// stallLevel 按阈值倍数计算预警级别
func stallLevel(stageDays, threshold int) string {
	switch {
	case threshold <= 0:
		return "none"
	case stageDays >= threshold*2:
		return "red"
	case stageDays*2 >= threshold*3: // ≥1.5x
		return "orange"
	case stageDays >= threshold:
		return "yellow"
	}
	return "none"
}

var stallLevelRank = map[string]int{"none": 0, "yellow": 1, "orange": 2, "red": 3}

// runStageStallSweep 阶段停留预警（#108）：更新停留天数，级别升级时通知
func (h *Handler) runStageStallSweep() int {
	count := 0
	for _, opp := range h.repo.SweepOpenOpportunities() {
		threshold, ok := stageStallThresholds[opp.Stage]
		if !ok {
			continue
		}
		days := 0
		if t, err := parseMATime(opp.StageEnteredAt); err == nil {
			days = int(time.Since(t).Hours() / 24)
			if days < 0 {
				days = 0
			}
		}
		newLevel := stallLevel(days, threshold)

		updates := map[string]interface{}{"stage_days": days}
		if newLevel != opp.StallAlertLevel {
			updates["stall_alert_level"] = newLevel
		}
		h.repo.UpdateOpportunity(opp.ID, updates)

		// 仅在级别升级时通知（幂等防骚扰）
		if stallLevelRank[newLevel] <= stallLevelRank[opp.StallAlertLevel] {
			continue
		}
		count++
		msg := fmt.Sprintf("商机「%s」在「%s」阶段已停留 %d 天（阈值 %d 天）", opp.Name, stageLabel(opp.Stage), days, threshold)
		url := "/opportunities"
		switch newLevel {
		case "yellow":
			h.notifyUser(opp.OwnerID, "risk", "P2", "商机停滞提醒", msg, url, opp.ID, "opportunity")
		case "orange":
			h.notifyUser(opp.OwnerID, "risk", "P1", "商机停滞升级", msg, url, opp.ID, "opportunity")
			h.notifyDirectors("risk", "P1", "商机停滞升级", msg, url, opp.ID, "opportunity")
		case "red":
			h.notifyDirectors("risk", "P0", "商机严重停滞", msg, url, opp.ID, "opportunity")
			h.notifyUser(opp.OwnerID, "risk", "P1", "商机严重停滞", msg, url, opp.ID, "opportunity")
		}
		h.repo.CreateActivity(model.Activity{
			ID: newSeqID("act"), UserID: "system",
			Type: "stall_alert", Icon: "⏸", Text: fmt.Sprintf("商机「%s」阶段停留%s级预警（%d天）", opp.Name, newLevel, days), Time: "刚刚",
		})
	}
	return count
}

// notifyDirectors 通知所有销售总监角色用户
func (h *Handler) notifyDirectors(category, priority, title, content, actionURL, resourceID, resourceType string) {
	for _, u := range h.repo.GetUsers() {
		if u.RoleID == "role-director" && u.Status == 1 {
			h.notifyUser(u.ID, category, priority, title, content, actionURL, resourceID, resourceType)
		}
	}
}

func stageLabel(stage string) string {
	for _, s := range model.GetOpportunityStages() {
		if s.Key == stage {
			return s.Label
		}
	}
	return stage
}

// runChurnSweep 客户流失预警（#84）：全量重算风险，级别变化时通知负责人
func (h *Handler) runChurnSweep() int {
	changes := h.repo.RefreshAllCustomerChurn()
	count := 0
	for _, ch := range changes {
		if ch.NewLevel == "none" {
			continue
		}
		count++
		title := "客户流失黄色预警"
		priority := "P2"
		if ch.NewLevel == "red" {
			title = "客户流失红色预警"
			priority = "P1"
		}
		content := fmt.Sprintf("客户「%s」流失风险升级为 %s（信号：%s），请尽快制定挽留计划",
			ch.Name, ch.NewLevel, strings.Join(ch.Signals, "、"))
		h.notifyUser(ch.OwnerID, "risk", priority, title, content, "/customers", ch.ID, "customer")
		h.repo.CreateActivity(model.Activity{
			ID: newSeqID("act"), UserID: "system",
			Type: "churn_alert", Icon: "⚠", Text: fmt.Sprintf("客户「%s」流失风险%s级（%s）", ch.Name, ch.NewLevel, strings.Join(ch.Signals, "、")), Time: "刚刚",
		})
	}
	return count
}

// followUpStageRank 跟进提醒档位递进顺序
var followUpStageRank = map[string]int{"": 0, "1d": 1, "0d": 2, "over7d": 3, "over14d": 4}

// runFollowUpReminderSweep 跟进提醒深化（Sprint11）：
//   - 跟进前 1 天/当天/逾期 7 天/逾期 14 天分级提醒
//   - 逾期 7 天通知主管，逾期 14 天通知总监
//   - FollowUpRemindStage 幂等只升级
func (h *Handler) runFollowUpReminderSweep() int {
	count := 0
	now := time.Now()
	opportunities := h.repo.SweepOpenOpportunities()

	for _, opp := range opportunities {
		if opp.NextFollowUp == "" {
			continue
		}

		followUp, err := parseMATime(opp.NextFollowUp)
		if err != nil {
			continue
		}
		daysLeft := int(followUp.Sub(now).Hours() / 24)

		var stage string
		switch {
		case daysLeft == 1:
			stage = "1d"
		case daysLeft == 0:
			stage = "0d"
		case daysLeft == -7:
			stage = "over7d"
		case daysLeft == -14:
			stage = "over14d"
		default:
			continue
		}

		if followUpStageRank[stage] <= followUpStageRank[opp.FollowUpRemindStage] {
			continue
		}

		switch stage {
		case "1d":
			h.notifyUser(opp.OwnerID, "opportunity", "P2",
				"跟进提醒",
				fmt.Sprintf("商机「%s」明天需要跟进", opp.Name),
				fmt.Sprintf("/opportunities/%s", opp.ID), opp.ID, "opportunity")
		case "0d":
			h.notifyUser(opp.OwnerID, "opportunity", "P1",
				"跟进到期提醒",
				fmt.Sprintf("商机「%s」今天需要跟进，请及时处理", opp.Name),
				fmt.Sprintf("/opportunities/%s", opp.ID), opp.ID, "opportunity")
		case "over7d":
			h.notifyUser(opp.OwnerID, "opportunity", "P1",
				"跟进逾期预警",
				fmt.Sprintf("商机「%s」跟进已逾期 7 天，请尽快跟进", opp.Name),
				fmt.Sprintf("/opportunities/%s", opp.ID), opp.ID, "opportunity")
			// 通知主管
			h.notifyDirectors("opportunity", "P1", "下属跟进逾期",
				fmt.Sprintf("商机「%s」负责人已逾期 7 天未跟进", opp.Name),
				fmt.Sprintf("/opportunities/%s", opp.ID), opp.ID, "opportunity")
		case "over14d":
			h.notifyUser(opp.OwnerID, "opportunity", "P0",
				"跟进严重逾期",
				fmt.Sprintf("商机「%s」跟进已逾期 14 天，请立即处理", opp.Name),
				fmt.Sprintf("/opportunities/%s", opp.ID), opp.ID, "opportunity")
			// 通知总监/管理层
			for _, u := range h.repo.GetUsers() {
				if u.Status == 1 && (u.IsAdmin || u.RoleID == "role-director") {
					h.notifyUser(u.ID, "opportunity", "P0",
						"商机跟进严重逾期",
						fmt.Sprintf("商机「%s」负责人已逾期 14 天未跟进", opp.Name),
						fmt.Sprintf("/opportunities/%s", opp.ID), opp.ID, "opportunity")
				}
			}
		}

		h.repo.UpdateOpportunity(opp.ID, map[string]interface{}{"follow_up_remind_stage": stage})
		count++
	}

	if count > 0 {
		log.Printf("[CRMScheduler] follow-up reminders: %d", count)
	}
	return count
}
