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

// StartRetentionScheduler 启动进程内定时器（延迟 90s，错开营销/CRM/AR/交付调度器）
func (h *Handler) StartRetentionScheduler() {
	go func() {
		time.Sleep(90 * time.Second)
		h.RunRetentionJobs(false)
		ticker := time.NewTicker(1 * time.Hour)
		for range ticker.C {
			h.RunRetentionJobs(false)
		}
	}()
}

// RunRetentionJobs 执行全部留存定时任务。
// forceReport=true 时无视日期强制生成当前周期服务报告与季度调研（管理端手动触发/冒烟用）。
func (h *Handler) RunRetentionJobs(forceReport bool) {
	sla := h.runTicketSlaSweep()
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
	count := 0
	now := time.Now()
	for _, t := range h.repo.GetSupportTickets("") {
		// #436 已解决 7 天未验证 → 自动关闭
		if t.Status == "resolved" && t.ResolvedAt != "" {
			if rt, err := parseRetentionTime(t.ResolvedAt); err == nil && now.Sub(rt) > 7*24*time.Hour {
				h.repo.UpdateSupportTicket(t.ID, map[string]interface{}{
					"status": "closed", "closed_at": now.Format(time.RFC3339),
				})
				count++
			}
			continue
		}
		if !ticketActiveStatuses[t.Status] || t.SlaDueAt == "" {
			continue
		}
		due, err := parseRetentionTime(t.SlaDueAt)
		if err != nil {
			continue
		}
		// 预警档位：按已耗时占比（50%/80%/100%）
		stage := ""
		if now.After(due) {
			stage = "100"
		} else if created, cerr := parseRetentionTime(t.CreatedAt); cerr == nil && due.After(created) {
			used := float64(now.Sub(created)) / float64(due.Sub(created))
			switch {
			case used >= 0.8:
				stage = "80"
			case used >= 0.5:
				stage = "50"
			}
		}
		if stage == "" || slaWarnStageRank[stage] <= slaWarnStageRank[t.SlaWarnStage] {
			continue // 该档位已预警，幂等跳过
		}
		assignee := t.AssigneeID
		if assignee == "" {
			if cust := h.repo.GetCustomer(t.CustomerID); cust != nil {
				assignee = cust.OwnerID
			}
		}
		if stage == "100" {
			// 违约：标记 + 升级一级（L1→L2→L3），后续每 24h 再升一级直至 L3
			overHours := now.Sub(due).Hours()
			targetLevel := t.EscalationLevel
			if !t.SlaBreached {
				targetLevel++
			} else if t.EscalationLevel < 2 && overHours >= float64(t.EscalationLevel+1)*24 {
				targetLevel++
			}
			if targetLevel > 2 {
				targetLevel = 2
			}
			updates := map[string]interface{}{
				"sla_warn_stage":   "100",
				"sla_breached":     true,
				"escalation_level": targetLevel,
				"status":           "escalated",
			}
			h.repo.UpdateSupportTicket(t.ID, updates)
			title := fmt.Sprintf("SLA 超时升级（L%d）：%s", targetLevel+1, t.Title)
			content := fmt.Sprintf("工单「%s」（%s）SLA 已超时 %.0f 小时，升级至 L%d 处理，请立即介入",
				t.Title, t.TicketNumber, overHours, targetLevel+1)
			if assignee != "" {
				h.notifyUser(assignee, "reminder", "P0", title, content, "/tickets", t.ID, "ticket")
			}
			// 重大投诉同步管理层
			if t.TicketType == "complaint" && t.ComplaintLevel == "major" {
				for _, u := range h.repo.GetUsers() {
					if u.Status == 1 && (u.IsAdmin || u.RoleID == "role-csm") && u.ID != assignee {
						h.notifyUser(u.ID, "reminder", "P0", title, content, "/tickets", t.ID, "ticket")
					}
				}
			}
		} else {
			h.repo.UpdateSupportTicket(t.ID, map[string]interface{}{"sla_warn_stage": stage})
			priority := "P2"
			if stage == "80" {
				priority = "P1"
			}
			left := time.Until(due)
			title := fmt.Sprintf("SLA %s%% 预警：%s", stage, t.Title)
			content := fmt.Sprintf("工单「%s」（%s）SLA 时限已用 %s%%，剩余约 %.1f 小时，请加快处理",
				t.Title, t.TicketNumber, stage, left.Hours())
			if assignee != "" {
				h.notifyUser(assignee, "reminder", priority, title, content, "/tickets", t.ID, "ticket")
			}
		}
		count++
	}
	return count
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
		end, err := time.ParseInLocation("2006-01-02", ct.EndDate, time.Local)
		if err != nil {
			continue
		}
		daysLeft := int(end.Sub(now).Hours() / 24)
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
			h.repo.CreateRenewalOpportunity(&ro)
			h.repo.UpdateContract(ct.ID, map[string]interface{}{"renewal_opp_created": true})
			if ct.OwnerID != "" {
				h.notifyUser(ct.OwnerID, "reminder", "P1",
					fmt.Sprintf("续约预警：%s（剩余 %d 天）", ct.Name, daysLeft),
					fmt.Sprintf("合同「%s」将于 %s 到期（剩余 %d 天），已自动创建续约商机，请启动续约沟通",
						ct.Name, ct.EndDate, daysLeft),
					"/renewals", ct.ID, "contract")
			}
			count++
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
// 仅检查 status=open 且尚未首次响应（first_response_at 为空）的工单
func (h *Handler) runResponseSlaSweep() int {
	count := 0
	now := time.Now()
	for _, t := range h.repo.GetSupportTickets("") {
		if t.Status != "open" || t.SlaResponseDueAt == "" || t.FirstResponseAt != "" {
			continue
		}
		due, err := parseRetentionTime(t.SlaResponseDueAt)
		if err != nil {
			continue
		}
		stage := ""
		if now.After(due) {
			stage = "100"
		} else if created, cerr := parseRetentionTime(t.CreatedAt); cerr == nil && due.After(created) {
			used := float64(now.Sub(created)) / float64(due.Sub(created))
			switch {
			case used >= 0.8:
				stage = "80"
			case used >= 0.5:
				stage = "50"
			}
		}
		if stage == "" || slaWarnStageRank[stage] <= slaWarnStageRank[t.ResponseWarnStage] {
			continue
		}
		assignee := t.AssigneeID
		if assignee == "" {
			if cust := h.repo.GetCustomer(t.CustomerID); cust != nil {
				assignee = cust.OwnerID
			}
		}
		if stage == "100" {
			h.repo.UpdateSupportTicket(t.ID, map[string]interface{}{
				"response_warn_stage": "100",
				"sla_breached":        true,
			})
			if assignee != "" {
				h.notifyUser(assignee, "reminder", "P0",
					fmt.Sprintf("响应 SLA 超时：%s", t.Title),
					fmt.Sprintf("工单「%s」（%s）响应时限已超时，请立即响应客户",
						t.Title, t.TicketNumber),
					"/tickets", t.ID, "ticket")
			}
		} else {
			h.repo.UpdateSupportTicket(t.ID, map[string]interface{}{"response_warn_stage": stage})
			priority := "P2"
			if stage == "80" {
				priority = "P1"
			}
			left := time.Until(due)
			if assignee != "" {
				h.notifyUser(assignee, "reminder", priority,
					fmt.Sprintf("响应 SLA %s%% 预警：%s", stage, t.Title),
					fmt.Sprintf("工单「%s」（%s）响应时限已用 %s%%，剩余约 %.1f 小时，请尽快响应",
						t.Title, t.TicketNumber, stage, left.Hours()),
					"/tickets", t.ID, "ticket")
			}
		}
		count++
	}
	return count
}

// runTicketAutoAssign：自动分配 open 状态且无处理人的工单（创建超 5 分钟）
// P0/P1 → role-csm/role-ops 中最空闲用户；P2/P3 → role-presales/role-member
func (h *Handler) runTicketAutoAssign() int {
	count := 0
	now := time.Now()
	fiveMinAgo := now.Add(-5 * time.Minute)
	for _, t := range h.repo.GetSupportTickets("") {
		if t.Status != "open" || t.AssigneeID != "" {
			continue
		}
		created, err := parseRetentionTime(t.CreatedAt)
		if err != nil || created.After(fiveMinAgo) {
			continue
		}
		var candidateRoles []string
		if t.Priority == "critical" || t.Priority == "high" {
			candidateRoles = []string{"role-csm", "role-ops"}
		} else {
			candidateRoles = []string{"role-presales", "role-member"}
		}
		candidates := h.repo.GetUsersByRoleIDs(candidateRoles)
		if len(candidates) == 0 {
			candidates = h.repo.GetUsersByRoleIDs([]string{"role-csm", "role-ops", "role-presales", "role-member"})
		}
		if len(candidates) == 0 {
			continue
		}
		// 负载均衡：选当前活跃工单数最少的用户
		bestID := ""
		bestCount := 9999
		for _, u := range candidates {
			if u.Status != 1 {
				continue
			}
			n := h.repo.CountOpenTicketsByAssignee(u.ID)
			if n < bestCount {
				bestCount = n
				bestID = u.ID
			}
		}
		if bestID == "" {
			continue
		}
		h.repo.UpdateSupportTicket(t.ID, map[string]interface{}{
			"assignee_id": bestID,
			"status":      "assigned",
		})
		h.notifyUser(bestID, "reminder", "P1",
			fmt.Sprintf("工单自动分配：%s", t.Title),
			fmt.Sprintf("工单「%s」（%s，优先级 %s）已自动分配给您处理，请及时响应",
				t.Title, t.TicketNumber, t.Priority),
			"/tickets", t.ID, "ticket")
		count++
	}
	return count
}
