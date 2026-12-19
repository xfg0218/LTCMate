package handler

import (
	"fmt"
	"log"
	"time"

	"ltcmate/internal/model"
	"ltcmate/internal/repository"
)

// ═══════════════════════════════════════════
// 留存调度器（增量5，阶段11/12 自动化规则 A11/A12）
//   - A11-03 SLA 超时自动升级（50%/80% 预警 + 违约升级 L1→L2→L3）
//   - #436 已解决工单 7 天未验证自动关闭
//   - A11-05 健康度 <60 风险预警（7 天窗口幂等）
//   - A12-05 红色流失自动创建挽留任务（无未完结挽留计划时）
//   - A11-07 每月 1 日运维月报 / 季度首月季度报告 / 1 月 1 日年度报告
//   - A11-08 季度满意度调研自动发起
//   - A12-01 合同到期 ≤90 天自动创建续约商机
//   - A12-02 合同到期 ≤60 天自动创建续约跟进任务
//   - #452 回访计划到期前 3 天提醒
// 仿 delivery_scheduler.go：启动即跑一次，之后每小时执行；所有任务幂等。
// ═══════════════════════════════════════════

// schedulerSpec 描述一个进程内调度器的名称/初始延迟/间隔/任务
type schedulerSpec struct {
	name     string
	delay    time.Duration
	interval time.Duration
	job      func()
}

// retentionSchedulerSpecs 留存域调度规格：
//   - Retention：小时级主循环（延迟 90s，错开营销/CRM/AR/交付调度器）
//   - ResponseSLA：#31 响应 SLA 独立分钟级 ticker——响应时限常为分钟级，
//     50/80% 预警若随小时级调度最多迟滞 1 小时；扫描按 response_warn_stage 幂等。
func (h *Handler) retentionSchedulerSpecs() []schedulerSpec {
	return []schedulerSpec{
		{"Retention", 90 * time.Second, 1 * time.Hour, func() { h.RunRetentionJobs(false) }},
		{"ResponseSLA", 95 * time.Second, 1 * time.Minute, func() { h.runResponseSlaSweep() }},
	}
}

// StartRetentionScheduler 启动留存域全部进程内定时器
func (h *Handler) StartRetentionScheduler() {
	for _, s := range h.retentionSchedulerSpecs() {
		runSchedulerWithRecovery(s.name, s.delay, s.interval, s.job)
	}
}

// RunRetentionJobs 执行全部留存定时任务。
// forceReport=true 时无视日期强制生成当前周期服务报告与季度调研（管理端手动触发/冒烟用）。
func (h *Handler) RunRetentionJobs(forceReport bool) {
	sla := h.runTicketSlaSweep()
	// 响应 SLA 及时性由独立分钟级 ResponseSLA ticker 保证（#31）；
	// 此处保留扫描以覆盖管理端手动触发（RunRetentionJobsNow），按档位幂等无副作用。
	responseSla := h.runResponseSlaSweep()
	assign := h.runTicketAutoAssign()
	health := h.runHealthAlertSweep()
	reports := 0
	now := time.Now()
	if forceReport || now.Day() == 1 {
		reports = h.runServiceReportSweep(now, forceReport)
	}
	surveys := 0
	if forceReport {
		surveys = h.runQuarterlySurveySweep()
	} else if now.Month() == time.January || now.Month() == time.April ||
		now.Month() == time.July || now.Month() == time.October {
		surveys = h.runQuarterlySurveySweep()
	}
	renewals := h.runRenewalAutoSweep()
	visits := h.runVisitReminderSweep()
	total := sla + responseSla + assign + health + reports + surveys + renewals + visits
	if total > 0 {
		log.Printf("[Retention] scheduler: sla=%d resp_sla=%d assign=%d health=%d reports=%d surveys=%d renewals=%d visits=%d",
			sla, responseSla, assign, health, reports, surveys, renewals, visits)
	}
}

// parseRetentionTime 多格式时间解析（RFC3339/微秒/常见布局），parseMATime 仅支持营销短格式
func parseRetentionTime(s string) (time.Time, error) {
	layouts := []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02 15:04", "2006-01-02"}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized time format: %s", s)
}

// slaWarnStageRank SLA 预警档位只升不降
var slaWarnStageRank = map[string]int{"": 0, "50": 1, "80": 2, "100": 3}

// ticketActiveStatuses 未终结工单状态
var ticketActiveStatuses = map[string]bool{
	"open": true, "assigned": true, "in_progress": true,
	"reopened": true, "escalated": true, "waiting": true,
}

// runTicketSlaSweep A11-03：SLA 50%/80% 预警、超时违约自动升级、已解决 7 天未验证自动关闭
func (h *Handler) runTicketSlaSweep() int {
	return h.runLockedTicketSweep((*Handler).sweepTicketResolution)
}

// 调度只使用列表中的 ID；状态、时钟和通知都在同一工单行锁事务内处理。
func (h *Handler) runLockedTicketSweep(process func(*Handler, *model.SupportTicket, time.Time) (bool, error)) int {
	count := 0
	for _, snapshot := range h.repo.GetSupportTickets("") {
		changed := false
		err := h.repo.WithSupportTicketLock(snapshot.ID, func(tx *repository.Repository, ticket *model.SupportTicket) error {
			local := *h
			local.repo = tx
			var err error
			changed, err = process(&local, ticket, time.Now())
			return err
		})
		if err != nil {
			log.Printf("[Retention] ticket %s: %v", snapshot.ID, err)
		} else if changed {
			count++
		}
	}
	return count
}

// 截止时间已顺延，分子和分母仍需同时扣除累计暂停，否则长等待会提前触发80%告警。
func ticketSLAStage(createdAt string, due, now time.Time, pausedSeconds int64) string {
	if now.After(due) {
		return "100"
	}
	created, err := repository.ParseTicketTime(createdAt)
	if err != nil {
		return ""
	}
	paused := time.Duration(pausedSeconds) * time.Second
	budget := due.Sub(created) - paused
	if budget <= 0 {
		return ""
	}
	used := float64(now.Sub(created)-paused) / float64(budget)
	if used >= 0.8 {
		return "80"
	}
	if used >= 0.5 {
		return "50"
	}
	return ""
}

func (h *Handler) ticketAssignee(ticket *model.SupportTicket) string {
	if ticket.AssigneeID != "" {
		return ticket.AssigneeID
	}
	if customer := h.repo.GetCustomer(ticket.CustomerID); customer != nil {
		return customer.OwnerID
	}
	return ""
}

// #29 投诉级别只升级不降级：normal < serious < major
var complaintLevelRank = map[string]int{"": 0, "normal": 0, "serious": 1, "major": 2}

func maxComplaintLevel(a, b string) string {
	if complaintLevelRank[b] > complaintLevelRank[a] {
		return b
	}
	return a
}

func (h *Handler) sweepTicketResolution(t *model.SupportTicket, now time.Time) (bool, error) {
	if t.Status == "resolved" && t.ResolvedAt != "" {
		if resolved, err := repository.ParseTicketTime(t.ResolvedAt); err == nil && now.Sub(resolved) > 7*24*time.Hour {
			// #27 自动关单不采满意度不得静默：邀请报障人评分（满意度保持 0=未评，不杜撰）
			if t.ReporterID != "" {
				h.notifyUser(t.ReporterID, "reminder", "P2",
					"工单已自动关闭，邀请评分",
					"工单「"+t.Title+"」解决后 7 天未确认，已自动关闭。如问题未解决请重新打开，并欢迎对本次服务评分",
					"/tickets", t.ID, "ticket")
			}
			if err := h.repo.UpdateSupportTicketState(t, map[string]interface{}{"status": "closed"}, now); err != nil {
				return false, err
			}
			h.archiveTicketToKB(t) // #30 自动关单同样沉淀 KB
			return true, nil
		}
		return false, nil
	}
	if t.Status == "waiting" || !ticketActiveStatuses[t.Status] || t.SlaDueAt == "" {
		return false, nil
	}
	due, err := repository.ParseTicketTime(t.SlaDueAt)
	if err != nil {
		return false, err
	}
	stage := ticketSLAStage(t.CreatedAt, due, now, t.SlaPausedSeconds)
	if stage == "" || (stage != "100" && slaWarnStageRank[stage] <= slaWarnStageRank[t.SlaWarnStage]) {
		return false, nil
	}
	updates := map[string]interface{}{"sla_warn_stage": stage}
	priority := "P2"
	title := fmt.Sprintf("SLA %s%% 预警：%s", stage, t.Title)
	content := fmt.Sprintf("工单「%s」（%s）SLA 时限已用 %s%%，剩余约 %.1f 小时，请加快处理", t.Title, t.TicketNumber, stage, due.Sub(now).Hours())
	if stage == "80" {
		priority = "P1"
	}
	if stage == "100" {
		level := resolutionEscalationLevel(t.EscalationLevel, now.Sub(due))
		if t.SlaWarnStage == "100" && t.SlaBreached && level <= t.EscalationLevel {
			return false, nil
		}
		updates["sla_breached"], updates["escalation_level"], updates["status"] = true, level, "escalated"
		// #29 投诉分级自动升级：SLA 违约 → serious；L3 封顶或重开 ≥2 次 → major
		if t.TicketType == "complaint" {
			target := "serious"
			if level >= 2 || t.ReopenCount >= 2 {
				target = "major"
			}
			if lv := maxComplaintLevel(t.ComplaintLevel, target); lv != t.ComplaintLevel {
				updates["complaint_level"] = lv
			}
		}
		priority = "P0"
		title = fmt.Sprintf("SLA 超时升级（L%d）：%s", level+1, t.Title)
		content = fmt.Sprintf("工单「%s」（%s）SLA 已超时 %.0f 小时，升级至 L%d 处理，请立即介入", t.Title, t.TicketNumber, now.Sub(due).Hours(), level+1)
		// #28 升至 L3 封顶：自动改派 + 管理层行动待办，不得只打标通知
		if level >= 2 && t.EscalationLevel < 2 {
			h.reassignBreachedTicket(t, now)
			h.createBreachTodoForManagement(t, now)
		}
	}
	if err := h.repo.UpdateSupportTicketState(t, updates, now); err != nil {
		return false, err
	}
	assignee := h.ticketAssignee(t)
	if assignee != "" {
		h.notifyUser(assignee, "reminder", priority, title, content, "/tickets", t.ID, "ticket")
	}
	effectiveComplaint := t.ComplaintLevel
	if lv, ok := updates["complaint_level"]; ok {
		effectiveComplaint = lv.(string)
	}
	if stage == "100" && t.TicketType == "complaint" && effectiveComplaint == "major" {
		for _, user := range h.repo.GetUsers() {
			if user.Status == 1 && (user.IsAdmin || user.RoleID == "role-csm") && user.ID != assignee {
				h.notifyUser(user.ID, "reminder", priority, title, content, "/tickets", t.ID, "ticket")
			}
		}
	}
	return true, nil
}

// reassignBreachedTicket #28 违约补救：改派给最空闲的 CSM/OPS（排除现经办人），
// 返回新经办人 ID；无可用候选人时返回空串（保持原指派）。
func (h *Handler) reassignBreachedTicket(t *model.SupportTicket, now time.Time) string {
	candidates := h.repo.GetUsersByRoleIDs([]string{"role-csm", "role-ops"})
	bestID, bestCount := "", int(^uint(0)>>1)
	for _, user := range candidates {
		if user.Status != 1 || user.ID == t.AssigneeID {
			continue
		}
		if count := h.repo.CountOpenTicketsByAssignee(user.ID); count < bestCount {
			bestID, bestCount = user.ID, count
		}
	}
	if bestID == "" {
		return ""
	}
	if err := h.repo.UpdateSupportTicketState(t, map[string]interface{}{"assignee_id": bestID}, now); err != nil {
		return ""
	}
	h.notifyUser(bestID, "reminder", "P0",
		fmt.Sprintf("SLA 违约改派：%s", t.Title),
		fmt.Sprintf("工单「%s」（%s）SLA 违约，已改派给您处理，请立即介入", t.Title, t.TicketNumber),
		"/tickets", t.ID, "ticket")
	return bestID
}

// createBreachTodoForManagement #28 给管理层建行动待办（按资源去重，重复扫描不重复建）
func (h *Handler) createBreachTodoForManagement(t *model.SupportTicket, now time.Time) {
	if h.repo.TodoExistsByResource("ticket", t.ID, "ticket_breach") {
		return
	}
	for _, u := range h.repo.GetUsers() {
		if u.Status != 1 || !(u.IsAdmin || u.RoleID == "role-director" || u.RoleID == "role-ceo") {
			continue
		}
		h.repo.CreateTodo(model.Todo{
			ID:           fmt.Sprintf("todo-breach-%s-%s", t.ID, u.ID),
			UserID:       u.ID,
			Text:         fmt.Sprintf("工单「%s」（%s）SLA 违约已封顶 L3，请管理层介入协调资源并跟进客户", t.Title, t.TicketNumber),
			Due:          now.AddDate(0, 0, 1).Format("2006-01-02"),
			Type:         "ticket_breach",
			ResourceType: "ticket",
			ResourceID:   t.ID,
		})
	}
}

// runHealthAlertSweep A11-05 健康度 <60 预警 + A12-05 红色流失自动建挽留任务
func (h *Handler) runHealthAlertSweep() int {
	count := 0
	now := time.Now()
	// 全量重算流失风险（规则版），级别变化由 crm 调度器通知；此处补自动挽留任务
	changes := h.repo.RefreshAllCustomerChurn()
	for _, ch := range changes {
		if ch.NewLevel != "red" {
			continue
		}
		if h.repo.HasOpenRetentionPlan(ch.ID) {
			continue
		}
		// 已有未完结挽留行动任务也视为已响应
		hasTask := false
		for _, task := range h.repo.GetActionTasks("", ch.ID, "", "open") {
			if task.Source == "churn" {
				hasTask = true
				break
			}
		}
		if hasTask {
			continue
		}
		task := &model.ActionTask{
			Title:        fmt.Sprintf("客户挽留：%s", ch.Name),
			Description:  fmt.Sprintf("客户流失风险升为红色（信号：%v），请制定挽留计划并跟进", ch.Signals),
			Source:       "churn",
			CustomerID:   ch.ID,
			AssigneeID:   ch.OwnerID,
			AssigneeName: "",
			DueDate:      now.AddDate(0, 0, 7).Format("2006-01-02"),
			CreatedBy:    "system",
		}
		if h.repo.CreateActionTask(task) == nil && ch.OwnerID != "" {
			h.notifyUser(ch.OwnerID, "reminder", "P1", "红色流失：请启动挽留",
				fmt.Sprintf("客户「%s」流失风险升为红色，已自动创建挽留任务，请尽快制定挽留计划", ch.Name),
				"/customers", ch.ID, "customer")
		}
		count++
	}
	// 健康度低分预警（先全量重算，避免按陈旧 0 分误报；7 天窗口幂等）
	for _, cust := range h.repo.GetCustomers(repository.AllScope()) {
		if cust.LifecycleStage == "lost" {
			continue
		}
		_ = h.repo.RecalcCustomerHealth(cust.ID)
		fresh := h.repo.GetCustomer(cust.ID)
		if fresh == nil || fresh.HealthScore >= 60 {
			continue
		}
		if fresh.HealthAlertedAt != "" {
			if last, err := parseRetentionTime(fresh.HealthAlertedAt); err == nil && now.Sub(last) < 7*24*time.Hour {
				continue
			}
		}
		h.repo.UpdateCustomer(fresh.ID, map[string]interface{}{"health_alerted_at": now.Format(time.RFC3339)})
		if fresh.OwnerID != "" {
			h.notifyUser(fresh.OwnerID, "reminder", "P1",
				fmt.Sprintf("客户健康度预警：%s（%d 分）", fresh.Name, fresh.HealthScore),
				fmt.Sprintf("客户「%s」健康度 %d 分低于 60，请关注交付质量与客情，必要时安排回访", fresh.Name, fresh.HealthScore),
				"/customers", fresh.ID, "customer")
		}
		count++
	}
	return count
}

// quarterPeriod 当前季度周期字符串（如 2026-Q3）
func quarterPeriod(t time.Time) string {
	return fmt.Sprintf("%d-Q%d", t.Year(), int(t.Month()-1)/3+1)
}

// runServiceReportSweep A11-07：按日期生成月度/季度/年度服务报告（同周期幂等）。
// force=true 时生成当前周期（冒烟/手动）；定时模式在每月 1 日生成上月报告。
func (h *Handler) runServiceReportSweep(now time.Time, force bool) int {
	type target struct {
		reportType string
		period     string
	}
	targets := []target{}
	if force {
		targets = append(targets,
			target{"monthly", now.Format("2006-01")},
			target{"quarterly", quarterPeriod(now)},
			target{"annual", fmt.Sprintf("%d", now.Year())},
		)
	} else {
		lastMonth := now.AddDate(0, -1, 0)
		targets = append(targets, target{"monthly", lastMonth.Format("2006-01")})
		if now.Month() == time.January || now.Month() == time.April ||
			now.Month() == time.July || now.Month() == time.October {
			targets = append(targets, target{"quarterly", quarterPeriod(lastMonth)})
		}
		if now.Month() == time.January {
			targets = append(targets, target{"annual", fmt.Sprintf("%d", now.Year()-1)})
		}
	}
	count := 0
	for _, tg := range targets {
		for _, cust := range h.repo.GetCustomers(repository.AllScope()) {
			if _, exists := h.repo.GetServiceReportByPeriod(cust.ID, tg.reportType, tg.period); exists {
				continue
			}
			sr, ok := h.repo.AggregateServiceReport(cust.ID, tg.reportType, tg.period)
			if !ok || sr.TicketTotal == 0 {
				continue // 周期内无服务记录不生成
			}
			sr.IsAuto = true
			sr.GeneratedBy = "system"
			sr.OpsSummary = "本报告由留存调度器按周期数据自动汇总，请补充运维工作总结后发布。"
			h.repo.CreateServiceReport(&sr)
			if cust.OwnerID != "" {
				typeLabel := map[string]string{"monthly": "运维月报", "quarterly": "季度服务报告", "annual": "年度服务报告"}[tg.reportType]
				h.notifyUser(cust.OwnerID, "reminder", "P2",
					fmt.Sprintf("%s已生成：%s", typeLabel, sr.ReportNumber),
					fmt.Sprintf("客户「%s」%s %s 已自动生成（工单 %d，SLA 达成率 %.1f%%），请审阅发布",
						cust.Name, typeLabel, tg.period, sr.TicketTotal, sr.SlaCompliancePct),
					"/service-reports", sr.ID, "service_report")
			}
			count++
		}
	}
	return count
}

// runQuarterlySurveySweep A11-08：季度自动发起满意度调研（同季度幂等）
func (h *Handler) runQuarterlySurveySweep() int {
	count := 0
	period := quarterPeriod(time.Now())
	// 仅对有效合同的客户发起
	activeCustomers := map[string]bool{}
	for _, ct := range h.repo.GetContracts(repository.AllScope()) {
		if ct.Status == "signed" || ct.Status == "completed" {
			activeCustomers[ct.CustomerID] = true
		}
	}
	for cid := range activeCustomers {
		if h.repo.HasSurveyInPeriod(cid, period) {
			continue
		}
		s := model.CustomerSatisfactionSurvey{
			CustomerID:   cid,
			SurveyType:   "csat",
			SurveyPeriod: period,
			ConductedBy:  "system",
			Summary:      fmt.Sprintf("%s 季度满意度调研（系统自动发起，请执行并回填结果）", period),
		}
		h.repo.CreateCustomerSatisfactionSurvey(s)
		if cust := h.repo.GetCustomer(cid); cust != nil && cust.OwnerID != "" {
			h.notifyUser(cust.OwnerID, "reminder", "P2",
				fmt.Sprintf("季度满意度调研：%s", cust.Name),
				fmt.Sprintf("客户「%s」%s 季度满意度调研已自动发起，请安排执行并回填 NPS/CSAT 结果", cust.Name, period),
				"/customers", cid, "customer")
		}
		count++
	}
	return count
}

// runRenewalAutoSweep A12-01：到期 ≤90 天自动建续约商机；A12-02：≤60 天自动建续约跟进任务
func (h *Handler) runRenewalAutoSweep() int {
	count := 0
	now := time.Now()
	for _, ct := range h.repo.GetContracts(repository.AllScope()) {
		if ct.EndDate == "" || (ct.Status != "signed" && ct.Status != "completed") {
			continue
		}
		daysLeft, err := renewalDaysLeft(ct.EndDate, now)
		if err != nil {
			continue
		}
		if daysLeft < 0 || daysLeft > 90 {
			continue
		}
		// A12-01 ≤90 天：自动创建续约商机
		if !ct.RenewalOppCreated {
			ro := model.RenewalOpportunity{
				OriginalContractID: ct.ID,
				CustomerID:         ct.CustomerID,
				Title:              fmt.Sprintf("续约：%s", ct.Name),
				RenewalType:        "renewal",
				CurrentAmount:      float64(ct.Amount),
				ExpiryDate:         ct.EndDate,
				Status:             "identified",
				WinProbability:     50,
				OwnerID:            ct.OwnerID,
				Remark:             "留存调度器 A12-01 自动创建（合同到期 90 天内）",
			}
			created, err := h.repo.EnsureAutomaticRenewal(&ro)
			if err != nil {
				log.Printf("[Retention] create renewal for %s: %v", ct.ID, err)
				continue
			}
			if created && ct.OwnerID != "" {
				h.notifyUser(ct.OwnerID, "reminder", "P1",
					fmt.Sprintf("续约预警：%s（剩余 %d 天）", ct.Name, daysLeft),
					fmt.Sprintf("合同「%s」将于 %s 到期（剩余 %d 天），已自动创建续约商机，请启动续约沟通",
						ct.Name, ct.EndDate, daysLeft),
					"/renewals", ct.ID, "contract")
			}
			if created {
				count++
			}
		}
		// A12-02 ≤60 天：自动创建续约跟进任务
		if daysLeft <= 60 && !ct.RenewalTaskCreated {
			task := &model.ActionTask{
				Title:       fmt.Sprintf("续约跟进：%s", ct.Name),
				Description: fmt.Sprintf("合同「%s」将于 %s 到期（剩余 %d 天），请确认客户续约意向并推进方案报价", ct.Name, ct.EndDate, daysLeft),
				Source:      "follow_up",
				CustomerID:  ct.CustomerID,
				AssigneeID:  ct.OwnerID,
				DueDate:     ct.EndDate,
				CreatedBy:   "system",
			}
			if h.repo.CreateActionTask(task) == nil {
				h.repo.UpdateContract(ct.ID, map[string]interface{}{"renewal_task_created": true})
			}
			count++
		}
	}
	return count
}

// runVisitReminderSweep #452：回访计划到期前 3 天提醒负责人（visit_remind_sent 幂等）
func (h *Handler) runVisitReminderSweep() int {
	count := 0
	for _, vp := range h.repo.GetUpcomingVisitPlans(3) {
		if vp.VisitRemindSent {
			continue
		}
		if vp.OwnerID != "" {
			h.notifyUser(vp.OwnerID, "reminder", "P2",
				fmt.Sprintf("回访提醒：%s", vp.Title),
				fmt.Sprintf("客户「%s」回访计划「%s」将于 %s 执行，请提前准备",
					vp.CustomerName, vp.Title, vp.PlannedDate),
				"/customers", vp.CustomerID, "visit_plan")
		}
		h.repo.UpdateVisitPlan(vp.ID, map[string]interface{}{"visit_remind_sent": true})
		count++
	}
	return count
}

// runResponseSlaSweep：响应 SLA 50%/80%/100% 分级预警（response_warn_stage 幂等）
// 检查 open/assigned 且尚未首次响应的工单，分配本身不等于响应。
func (h *Handler) runResponseSlaSweep() int {
	return h.runLockedTicketSweep((*Handler).sweepTicketResponse)
}

func (h *Handler) sweepTicketResponse(t *model.SupportTicket, now time.Time) (bool, error) {
	// 进入处理中不代表客户已经收到首响；只有明确 first_response_at 才停止首响计时。
	if t.Status == "waiting" || !ticketActiveStatuses[t.Status] || t.SlaResponseDueAt == "" || t.FirstResponseAt != "" {
		return false, nil
	}
	due, err := repository.ParseTicketTime(t.SlaResponseDueAt)
	if err != nil {
		return false, err
	}
	stage := ticketSLAStage(t.CreatedAt, due, now, t.ResponsePausedSeconds)
	if stage == "" || slaWarnStageRank[stage] <= slaWarnStageRank[t.ResponseWarnStage] {
		return false, nil
	}
	updates := map[string]interface{}{"response_warn_stage": stage}
	priority := "P2"
	title := fmt.Sprintf("响应 SLA %s%% 预警：%s", stage, t.Title)
	content := fmt.Sprintf("工单「%s」（%s）响应时限已用 %s%%，剩余约 %.1f 小时，请尽快响应", t.Title, t.TicketNumber, stage, due.Sub(now).Hours())
	if stage == "80" {
		priority = "P1"
	}
	if stage == "100" {
		updates["sla_breached"] = true
		priority = "P0"
		title = fmt.Sprintf("响应 SLA 超时：%s", t.Title)
		content = fmt.Sprintf("工单「%s」（%s）响应时限已超时，请立即响应客户", t.Title, t.TicketNumber)
		// #28 响应违约升级链：通知管理层 + 自动改派，不得只通知经办人
		h.notifyManagement("reminder", "P0", title, content, "/tickets", t.ID, "ticket")
		h.reassignBreachedTicket(t, now)
	}
	if err := h.repo.UpdateSupportTicketState(t, updates, now); err != nil {
		return false, err
	}
	if assignee := h.ticketAssignee(t); assignee != "" {
		h.notifyUser(assignee, "reminder", priority, title, content, "/tickets", t.ID, "ticket")
	}
	return true, nil
}

// runTicketAutoAssign：自动分配 open 状态且无处理人的工单（创建超 5 分钟）
// P0/P1 → role-csm/role-ops 中最空闲用户；P2/P3 → role-presales/role-member
func (h *Handler) runTicketAutoAssign() int {
	return h.runLockedTicketSweep((*Handler).autoAssignTicket)
}

func (h *Handler) autoAssignTicket(t *model.SupportTicket, now time.Time) (bool, error) {
	if t.Status != "open" || t.AssigneeID != "" {
		return false, nil
	}
	created, err := repository.ParseTicketTime(t.CreatedAt)
	if err != nil || created.After(now.Add(-5*time.Minute)) {
		return false, nil
	}
	roles := []string{"role-presales", "role-member"}
	switch t.Priority {
	case "critical", "urgent", "high", "P0", "P1":
		roles = []string{"role-csm", "role-ops"}
	}
	candidates := h.repo.GetUsersByRoleIDs(roles)
	if len(candidates) == 0 {
		candidates = h.repo.GetUsersByRoleIDs([]string{"role-csm", "role-ops", "role-presales", "role-member"})
	}
	bestID, bestCount := "", int(^uint(0)>>1)
	for _, user := range candidates {
		if user.Status != 1 {
			continue
		}
		if count := h.repo.CountOpenTicketsByAssignee(user.ID); count < bestCount {
			bestID, bestCount = user.ID, count
		}
	}
	if bestID == "" {
		return false, nil
	}
	if err := h.repo.UpdateSupportTicketState(t, map[string]interface{}{"assignee_id": bestID, "status": "assigned"}, now); err != nil {
		return false, err
	}
	h.notifyUser(bestID, "reminder", "P1", fmt.Sprintf("工单自动分配：%s", t.Title),
		fmt.Sprintf("工单「%s」（%s，优先级 %s）已自动分配给您处理，请及时响应", t.Title, t.TicketNumber, t.Priority), "/tickets", t.ID, "ticket")
	return true, nil
}
