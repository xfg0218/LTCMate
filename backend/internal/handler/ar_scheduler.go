package handler

import (
	"fmt"
	"log"
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// AR 回款调度器（增量3，阶段9 自动化规则 A9-03~06）
// 时间驱动任务：
//   - A9-03 回款到期前 14/7/3/当天分级提醒 + 逾期后多级催收提醒（1d/7d/30d）
//   - A9-04 逾期 1 天启动催收（L1）
//   - A9-05 逾期 >30 天升级管理层（L3）
//   - A9-06 逾期 >180 天标记疑似坏账（L4）
//   - 账龄 >90/>180 自动预警（#332/#335）
// 仿 crm_scheduler.go：启动即跑一次，之后每小时执行；所有任务幂等。
// ═══════════════════════════════════════════

// StartARScheduler 启动进程内定时器（延迟 60s，错开营销/CRM 调度器与启动迁移）
func (h *Handler) StartARScheduler() {
	runSchedulerWithRecovery("AR", 60*time.Second, 1*time.Hour, h.RunARJobs)
}

// RunARJobs 执行全部回款定时任务（管理端 /admin/ar/run-jobs 可手动触发）
func (h *Handler) RunARJobs() {
	reminders := h.runPaymentReminderSweep()
	dunnings := h.runOverdueDunningSweep()
	agingAlerts := h.runArAgingSweep()
	if reminders+dunnings+agingAlerts > 0 {
		log.Printf("[AR] scheduler: reminders=%d dunnings=%d agingAlerts=%d", reminders, dunnings, agingAlerts)
	}
}

// planDueDate 回款计划到期基准日：预计日期优先（#323 跟踪更新），否则计划日期
func planDueDate(p model.ContractPaymentPlan) string {
	if p.ExpectedDate != "" {
		return p.ExpectedDate
	}
	return p.PlannedDate
}

// runPaymentReminderSweep A9-03：到期前 14/7/3 天与当天分级提醒 + 逾期后多级催收提醒（remind_stage / overdue_remind_stage 幂等递进）
func (h *Handler) runPaymentReminderSweep() int {
	count := 0
	now := time.Now()
	stageRank := map[string]int{"": 0, "14": 1, "7": 2, "3": 3, "0": 4}
	overdueRank := map[string]int{"": 0, "1d": 1, "7d": 2, "30d": 3}
	for _, p := range h.repo.GetAllContractPaymentPlans() {
		if p.Status == "paid" {
			continue
		}
		due := planDueDate(p)
		if due == "" {
			continue
		}
		d, err := parseMATime(due)
		if err != nil {
			continue
		}
		// 修复 F7：统一使用当天 00:00:00 计算天数差，避免整除截断导致催收提前一天
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		dueDay := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
		daysLeft := int(dueDay.Sub(today).Hours() / 24)
		cont := h.repo.GetContract(p.ContractID)
		if cont == nil {
			continue
		}

		// ── Part 1: 到期前分级提醒（14/7/3/0 天） ──
		if daysLeft >= 0 {
			stage := ""
			switch {
			case daysLeft <= 0:
				stage = "0"
			case daysLeft <= 3:
				stage = "3"
			case daysLeft <= 7:
				stage = "7"
			case daysLeft <= 14:
				stage = "14"
			default:
				continue
			}
			if stageRank[stage] <= stageRank[p.RemindStage] {
				continue // 该档位已提醒，幂等跳过
			}
			title := fmt.Sprintf("回款到期提醒（第 %d 期）", p.InstallmentNo)
			content := ""
			if stage == "0" {
				content = fmt.Sprintf("合同「%s」第 %d 期回款 %.0f 元今日到期，请确认回款进度", cont.Name, p.InstallmentNo, p.Amount)
			} else {
				content = fmt.Sprintf("合同「%s」第 %d 期回款 %.0f 元将于 %d 天后到期，请提前跟进", cont.Name, p.InstallmentNo, p.Amount, daysLeft)
			}
			h.notifyUser(cont.OwnerID, "payment", "P1", title, content,
				"/orders", p.ID, "payment_plan")
			h.repo.UpdateContractPaymentPlan(p.ID, map[string]interface{}{"remind_stage": stage})
			count++
			continue
		}

		// ── Part 2: 逾期后多级催收提醒（使用 overdue_remind_stage 幂等） ──
		daysOver := int(now.Sub(d).Hours() / 24)
		if daysOver < 1 {
			continue
		}
		// 更新逾期天数
		if p.OverdueDays != daysOver {
			h.repo.UpdateContractPaymentPlan(p.ID, map[string]interface{}{"overdue_days": daysOver})
		}
		newOverdueStage := p.OverdueRemindStage
		switch {
		case daysOver >= 30 && overdueRank[p.OverdueRemindStage] < overdueRank["30d"]:
			// 逾期 30 天：P0 通知管理层
			newOverdueStage = "30d"
			h.notifyManagement("payment", "P0",
				"回款逾期超 30 天预警",
				fmt.Sprintf("合同「%s」第 %d 期回款 %.0f 元已逾期 %d 天，请立即跟进处理", cont.Name, p.InstallmentNo, p.Amount, daysOver),
				"/orders", p.ID, "payment_plan")
			count++
		case daysOver >= 7 && overdueRank[p.OverdueRemindStage] < overdueRank["7d"]:
			// 逾期 7 天：P1 通知负责人 + 部门总监
			newOverdueStage = "7d"
			title := fmt.Sprintf("回款逾期 7 天催办（第 %d 期）", p.InstallmentNo)
			content := fmt.Sprintf("合同「%s」第 %d 期回款 %.0f 元已逾期 %d 天，请尽快催收", cont.Name, p.InstallmentNo, p.Amount, daysOver)
			h.notifyUser(cont.OwnerID, "payment", "P1", title, content,
				"/orders", p.ID, "payment_plan")
			h.notifyDirectors("payment", "P1", title, content,
				"/orders", p.ID, "payment_plan")
			count++
		case daysOver >= 1 && overdueRank[p.OverdueRemindStage] < overdueRank["1d"]:
			// 逾期 1 天：P2 通知负责人
			newOverdueStage = "1d"
			h.notifyUser(cont.OwnerID, "payment", "P2",
				fmt.Sprintf("回款逾期提醒（第 %d 期）", p.InstallmentNo),
				fmt.Sprintf("合同「%s」第 %d 期回款 %.0f 元已逾期 %d 天，请及时跟进", cont.Name, p.InstallmentNo, p.Amount, daysOver),
				"/orders", p.ID, "payment_plan")
			count++
		}
		if newOverdueStage != p.OverdueRemindStage {
			h.repo.UpdateContractPaymentPlan(p.ID, map[string]interface{}{"overdue_remind_stage": newOverdueStage})
		}
	}
	return count
}

// paymentPlanCanBecomeOverdue 仅未开票且未结清的计划可由催收任务写为 overdue。
// invoiced 是防重复开票屏障，paid 是结清终态，二者必须保持不变。
func paymentPlanCanBecomeOverdue(status string) bool {
	return status == "pending" || status == "overdue"
}

// runOverdueDunningSweep A9-04~06：逾期催收分级自动化（dunning_stage 幂等递进）
func (h *Handler) runOverdueDunningSweep() int {
	count := 0
	now := time.Now()
	for _, p := range h.repo.GetAllContractPaymentPlans() {
		if !paymentPlanCanBecomeOverdue(p.Status) && p.Status != "invoiced" {
			continue
		}
		due := planDueDate(p)
		if due == "" {
			continue
		}
		d, err := parseMATime(due)
		if err != nil {
			continue
		}
		daysOver := int(now.Sub(d).Hours() / 24)
		if daysOver < 1 {
			continue
		}
		// 已开票计划仍催收并更新逾期天数，但不得覆盖开票标记。
		if p.OverdueDays != daysOver || (paymentPlanCanBecomeOverdue(p.Status) && p.Status != "overdue") {
			updates := map[string]interface{}{"overdue_days": daysOver}
			if paymentPlanCanBecomeOverdue(p.Status) { updates["status"] = "overdue" }
			h.repo.UpdateContractPaymentPlan(p.ID, updates)
		}
		cont := h.repo.GetContract(p.ContractID)
		if cont == nil {
			continue
		}
		switch {
		case p.DunningStage == "" && daysOver >= 1:
			// A9-04 逾期 1 天启动催收
			h.repo.CreateDunningRecord(&model.DunningRecord{
				ContractID:    p.ContractID,
				CustomerID:    cont.CustomerID,
				PaymentPlanID: p.ID,
				Stage:         "L1",
				Method:        "system",
				OverdueAmount: p.Amount,
				OverdueDays:   daysOver,
				Content:       fmt.Sprintf("系统自动催收：合同「%s」第 %d 期回款逾期 %d 天，金额 %.0f 元", cont.Name, p.InstallmentNo, daysOver, p.Amount),
				OperatorName:  "系统",
			})
			h.repo.UpdateContractPaymentPlan(p.ID, map[string]interface{}{"dunning_stage": "started"})
			h.notifyUser(cont.OwnerID, "payment", "P1",
				"回款逾期，催收已启动",
				fmt.Sprintf("合同「%s」第 %d 期回款逾期 %d 天（%.0f 元），请及时催收", cont.Name, p.InstallmentNo, daysOver, p.Amount),
				"/orders", p.ID, "payment_plan")
			count++
		case p.DunningStage == "started" && daysOver > 30:
			// A9-05 逾期 >30 天升级管理层
			h.repo.CreateDunningRecord(&model.DunningRecord{
				ContractID:    p.ContractID,
				CustomerID:    cont.CustomerID,
				PaymentPlanID: p.ID,
				Stage:         "L3",
				Method:        "system",
				OverdueAmount: p.Amount,
				OverdueDays:   daysOver,
				Content:       fmt.Sprintf("系统升级：合同「%s」第 %d 期回款逾期 %d 天，升级管理层决策", cont.Name, p.InstallmentNo, daysOver),
				OperatorName:  "系统",
			})
			h.repo.UpdateContractPaymentPlan(p.ID, map[string]interface{}{"dunning_stage": "escalated"})
			h.notifyManagement("payment", "P0",
				"回款逾期超 30 天，升级决策",
				fmt.Sprintf("合同「%s」第 %d 期回款逾期 %d 天（%.0f 元），请管理层介入", cont.Name, p.InstallmentNo, daysOver, p.Amount),
				"/orders", p.ID, "payment_plan")
			count++
		case p.DunningStage == "escalated" && daysOver > 180:
			// A9-06 逾期 >180 天标记疑似坏账
			h.repo.CreateDunningRecord(&model.DunningRecord{
				ContractID:    p.ContractID,
				CustomerID:    cont.CustomerID,
				PaymentPlanID: p.ID,
				Stage:         "L4",
				Method:        "system",
				OverdueAmount: p.Amount,
				OverdueDays:   daysOver,
				Content:       fmt.Sprintf("系统标记：合同「%s」第 %d 期回款逾期 %d 天，疑似坏账，请评估坏账流程", cont.Name, p.InstallmentNo, daysOver),
				OperatorName:  "系统",
			})
			h.repo.UpdateContractPaymentPlan(p.ID, map[string]interface{}{"dunning_stage": "bad_debt_flagged"})
			h.notifyManagement("payment", "P0",
				"疑似坏账预警",
				fmt.Sprintf("合同「%s」第 %d 期回款逾期 %d 天（%.0f 元），已标记疑似坏账", cont.Name, p.InstallmentNo, daysOver, p.Amount),
				"/orders", p.ID, "payment_plan")
			count++
		}
	}
	return count
}

// runArAgingSweep 应收账龄重算与 >90 天预警（#332/#335，状态变化才通知，幂等）
func (h *Handler) runArAgingSweep() int {
	count := 0
	now := time.Now()
	for _, ar := range h.repo.GetAccountsReceivable("") {
		if ar.Status == "paid" || ar.Status == "bad_debt" || ar.DueDate == "" {
			continue
		}
		d, err := parseMATime(ar.DueDate)
		if err != nil {
			continue
		}
		agingDays := int(now.Sub(d).Hours() / 24)
		if agingDays < 0 {
			agingDays = 0
		}
		// P2：统一账龄桶口径（含 1-30 桶），与报表/手动重算共用 arAgingBucket
		bucket := arAgingBucket(agingDays)
		status := ar.Status
		if agingDays > 0 && (ar.Status == "open" || ar.Status == "partially_paid") {
			status = "overdue"
		}
		if ar.AgingDays != agingDays || ar.AgingBucket != bucket || ar.Status != status {
			h.repo.UpdateAccountsReceivable(ar.ID, map[string]interface{}{
				"aging_days":   agingDays,
				"aging_bucket": bucket,
				"status":       status,
			})
		}
		// 跨入 90+ 预警一次（以旧桶判断，保证幂等）
		if bucket == "90+" && ar.AgingBucket != "90+" {
			title := "应收账龄超 90 天预警"
			if agingDays > 180 {
				title = "应收账龄超 180 天预警"
			}
			h.notifyManagement("payment", "P1", title,
				fmt.Sprintf("应收余额 %.0f 元账龄已达 %d 天，建议启动催收升级/坏账评估", ar.Balance, agingDays),
				"/orders", ar.ID, "accounts_receivable")
			count++
		}
	}
	return count
}

// notifyManagement 通知管理层（管理员与总监角色）
func (h *Handler) notifyManagement(category, priority, title, content, actionURL, resourceID, resourceType string) {
	for _, u := range h.repo.GetUsers() {
		if u.Status != 1 {
			continue
		}
		if u.IsAdmin || u.RoleID == "role-director" || u.RoleID == "role-ceo" {
			h.notifyUser(u.ID, category, priority, title, content, actionURL, resourceID, resourceType)
		}
	}
}
