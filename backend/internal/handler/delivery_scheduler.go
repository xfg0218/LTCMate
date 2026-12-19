package handler

import (
	"fmt"
	"log"
	"strings"
	"time"

	"ltcmate/internal/model"
	"ltcmate/internal/service"
)

// ═══════════════════════════════════════════
// 交付调度器（增量4，阶段10 自动化规则 A10）
//   - A10-03 里程碑前 7/3/1 天提醒与逾期预警
//   - A10-04 SPI<0.9 预警（越限告警、恢复复位）
//   - A10-05 CPI<0.9 预警（同上）
//   - A10-10 每周五自动为活跃项目生成周报草稿（AI 增强，无服务商降级）
//   - 风险规则引擎：概率×影响评分越限高风险 7 天复提醒
// 仿 crm_scheduler.go：启动即跑一次，之后每小时执行；所有任务幂等。
// ═══════════════════════════════════════════

// StartDeliveryScheduler 启动进程内定时器（延迟 75s，错开营销/CRM/AR 调度器）
func (h *Handler) StartDeliveryScheduler() {
	runSchedulerWithRecovery("Delivery", 75*time.Second, 1*time.Hour, func() {
		h.RunDeliveryJobs(false)
	})
}

// RunDeliveryJobs 执行全部交付定时任务。forceWeekly=true 时无视星期几强制生成周报（管理端手动触发用）。
func (h *Handler) RunDeliveryJobs(forceWeekly bool) {
	milestones := h.runMilestoneSweep()
	evmAlerts := h.runEvmAlertSweep()
	riskAlerts := h.runRiskAlertSweep()
	reportReminders := h.runReportSubmitReminderSweep()
	reports := 0
	if forceWeekly || time.Now().Weekday() == time.Friday {
		reports = h.runWeeklyReportAutoGen()
	}
	// Sprint12 AI Agent1：月报自动生成（每月1日执行）
	monthlyReports := h.runMonthlyReportAutoGen()
	if milestones+evmAlerts+riskAlerts+reports+reportReminders+monthlyReports > 0 {
		log.Printf("[Delivery] scheduler: milestones=%d evmAlerts=%d riskAlerts=%d weeklyReports=%d reportReminders=%d monthlyReports=%d",
			milestones, evmAlerts, riskAlerts, reports, reportReminders, monthlyReports)
	}
}

// milestoneStageRank 提醒档位递进顺序
var milestoneStageRank = map[string]int{"": 0, "7": 1, "3": 2, "1": 3, "overdue": 4}

// runMilestoneSweep A10-03：里程碑前 7/3/1 天提醒与逾期预警（remind_stage 幂等递进）
func (h *Handler) runMilestoneSweep() int {
	count := 0
	now := time.Now()
	for _, m := range h.repo.GetAllProjectMilestones() {
		if m.Status == "completed" || m.Status == "verified" || m.Status == "canceled" || m.PlannedDate == "" {
			continue
		}
		d, err := parseMATime(m.PlannedDate)
		if err != nil {
			continue
		}
		daysLeft := int(d.Sub(now).Hours() / 24)
		stage := ""
		switch {
		case daysLeft < 0:
			stage = "overdue"
		case daysLeft <= 1:
			stage = "1"
		case daysLeft <= 3:
			stage = "3"
		case daysLeft <= 7:
			stage = "7"
		default:
			continue
		}
		if milestoneStageRank[stage] <= milestoneStageRank[m.RemindStage] {
			continue // 该档位已提醒，幂等跳过
		}
		proj, ok := h.repo.GetProject(m.ProjectID)
		if !ok {
			continue
		}
		var title, content, priority string
		if stage == "overdue" {
			priority = "P1"
			title = fmt.Sprintf("里程碑逾期：%s", m.Name)
			content = fmt.Sprintf("项目「%s」里程碑「%s」已逾期 %d 天（计划 %s），请立即处理", proj.Name, m.Name, -daysLeft, m.PlannedDate)
		} else {
			priority = "P2"
			title = fmt.Sprintf("里程碑临近：%s", m.Name)
			content = fmt.Sprintf("项目「%s」里程碑「%s」将于 %d 天后到期（%s），请提前安排", proj.Name, m.Name, daysLeft, m.PlannedDate)
		}
		h.notifyUser(h.repo.ResolveProjectManagerUserID(proj.ProjectManager), "project", priority, title, content,
			fmt.Sprintf("/projects/%s", proj.ID), m.ID, "milestone")
		h.repo.UpdateProjectMilestone(m.ID, map[string]interface{}{"remind_stage": stage})
		count++
	}
	return count
}

// runEvmAlertSweep A10-04/05：SPI<0.9、CPI<0.9 越限预警（标记幂等，恢复后复位可再告警）
func (h *Handler) runEvmAlertSweep() int {
	count := 0
	for _, p := range h.repo.GetProjects() {
		if p.Status == "completed" || p.Status == "closed" || p.Status == "canceled" || p.Status == "on_hold" {
			continue
		}
		evm, err := h.repo.GetEVM(p.ID)
		if err != nil {
			continue
		}
		// SPI 预警（需有计划值）
		if evm["PV"] > 0 {
			spi := evm["SPI"]
			if spi < 0.9 && !p.SpiAlerted {
				h.notifyUser(h.repo.ResolveProjectManagerUserID(p.ProjectManager), "project", "P1",
					fmt.Sprintf("SPI 预警：%.2f < 0.9", spi),
					fmt.Sprintf("项目「%s」进度绩效指数 SPI=%.2f，进度滞后，请分析原因并纠偏", p.Name, spi),
					fmt.Sprintf("/projects/%s", p.ID), p.ID, "project")
				h.repo.UpdateProject(p.ID, map[string]interface{}{"spi_alerted": true})
				count++
			} else if spi >= 0.9 && p.SpiAlerted {
				h.repo.UpdateProject(p.ID, map[string]interface{}{"spi_alerted": false})
			}
		}
		// CPI 预警（需有实际成本）
		if evm["AC"] > 0 {
			cpi := evm["CPI"]
			if cpi < 0.9 && !p.CpiAlerted {
				h.notifyUser(h.repo.ResolveProjectManagerUserID(p.ProjectManager), "project", "P1",
					fmt.Sprintf("CPI 预警：%.2f < 0.9", cpi),
					fmt.Sprintf("项目「%s」成本绩效指数 CPI=%.2f，成本超支，请分析原因并纠偏", p.Name, cpi),
					fmt.Sprintf("/projects/%s", p.ID), p.ID, "project")
				h.repo.UpdateProject(p.ID, map[string]interface{}{"cpi_alerted": true})
				count++
			} else if cpi >= 0.9 && p.CpiAlerted {
				h.repo.UpdateProject(p.ID, map[string]interface{}{"cpi_alerted": false})
			}
		}
	}
	return count
}

// riskLevelScore 概率/影响/风险级别映射评分
func riskLevelScore(level string) int {
	switch level {
	case "low":
		return 1
	case "medium":
		return 2
	case "high":
		return 3
	case "critical":
		return 4
	default:
		return 0
	}
}

// runRiskAlertSweep 风险规则引擎：评分 ≥6（概率×影响）或 high/critical 未闭环风险，
// 通知负责人+项目经理，7 天内不重复提醒（alerted_at 周期控制）
func (h *Handler) runRiskAlertSweep() int {
	count := 0
	now := time.Now()
	for _, r := range h.repo.GetAllProjectRisks() {
		if r.Status == "closed" || r.Status == "occurred" {
			continue
		}
		score := riskLevelScore(r.Probability) * riskLevelScore(r.Impact)
		isHigh := score >= 6 || riskLevelScore(r.RiskLevel) >= 3
		if !isHigh {
			continue
		}
		if r.AlertedAt != "" {
			last, err := time.Parse(time.RFC3339, r.AlertedAt)
			if err != nil {
				last, err = time.Parse("2006-01-02 15:04:05.999999-07:00", r.AlertedAt)
			}
			if err == nil && now.Sub(last) < 7*24*time.Hour {
				continue // 7 天复提醒周期内
			}
		}
		proj, ok := h.repo.GetProject(r.ProjectID)
		if !ok {
			continue
		}
		title := fmt.Sprintf("高风险预警：%s", r.Title)
		content := fmt.Sprintf("项目「%s」风险「%s」（%s×%s=%d 分，级别 %s）未闭环，请跟进应对措施",
			proj.Name, r.Title, r.Probability, r.Impact, score, r.RiskLevel)
		notified := map[string]bool{}
		if r.OwnerID != "" {
			h.notifyUser(r.OwnerID, "project", "P1", title, content,
				fmt.Sprintf("/projects/%s", proj.ID), r.ID, "risk")
			notified[r.OwnerID] = true
		}
		if proj.ProjectManager != "" && !notified[proj.ProjectManager] {
			h.notifyUser(h.repo.ResolveProjectManagerUserID(proj.ProjectManager), "project", "P1", title, content,
				fmt.Sprintf("/projects/%s", proj.ID), r.ID, "risk")
			notified[proj.ProjectManager] = true
		}
		// 高风险同步管理层（与催收升级一致的升级语义）
		for _, u := range h.repo.GetUsers() {
			if u.Status != 1 || notified[u.ID] {
				continue
			}
			if u.IsAdmin || u.RoleID == "role-director" {
				h.notifyUser(u.ID, "project", "P1", title, content,
					fmt.Sprintf("/projects/%s", proj.ID), r.ID, "risk")
				notified[u.ID] = true
			}
		}
		h.repo.UpdateProjectRisk(r.ID, map[string]interface{}{"alerted_at": now.Format(time.RFC3339)})
		count++
	}

	// 风险状态变化通知：最近 1 小时内标记为 occurred 的风险
	for _, risk := range h.repo.GetRecentlyOccurredRisks(now.Add(-1 * time.Hour)) {
		// #16 occurred 自动升级问题（EscalatedIssueID 幂等），不再只发通知
		if risk.EscalatedIssueID == "" {
			severity := "minor"
			switch risk.RiskLevel {
			case "critical":
				severity = "critical"
			case "high":
				severity = "major"
			}
			if err := h.repo.EscalateRiskToIssue(risk.ID, &model.ProjectIssue{
				Title:      "风险已发生：" + risk.Title,
				IssueType:  "risk",
				Severity:   severity,
				Status:     "open",
				RaisedBy:   risk.OwnerID,
				AssignedTo: risk.OwnerID,
			}); err != nil {
				log.Printf("[Delivery] auto escalate occurred risk %s: %v", risk.ID, err)
			}
		}
		h.notifyUser(risk.OwnerID, "risk", "P0",
			fmt.Sprintf("风险已发生：%s", risk.Title),
			fmt.Sprintf("项目风险「%s」已标记为发生，请立即启动应对计划", risk.Title),
			fmt.Sprintf("/projects/%s/risks", risk.ProjectID), risk.ID, "risk")
		// 通知项目经理
		if proj, ok := h.repo.GetProject(risk.ProjectID); ok && proj.ProjectManager != "" && proj.ProjectManager != risk.OwnerID {
			h.notifyUser(h.repo.ResolveProjectManagerUserID(proj.ProjectManager), "risk", "P0",
				fmt.Sprintf("风险已发生：%s", risk.Title),
				fmt.Sprintf("项目「%s」风险「%s」已发生", proj.Name, risk.Title),
				fmt.Sprintf("/projects/%s/risks", risk.ProjectID), risk.ID, "risk")
		}
	}

	// 7 天内新增 high/critical 风险通知 PM
	// 修复(原通知轰炸缺陷):原实现无幂等标记,7 天窗口内每小时重复通知同一风险(最长约 168 条)。
	// 现复用 alerted_at 的 7 天周期——上方主循环已对高风险设置 alerted_at 并通知过负责人/PM/管理层,
	// 此处仅补充"主循环未覆盖"(如低概率×高影响的评分<6 但级别 high)的新增风险,且 7 天内不重复。
	for _, risk := range h.repo.GetRecentHighRisks(now.Add(-7 * 24 * time.Hour)) {
		if risk.AlertedAt != "" {
			if last, err := time.Parse(time.RFC3339, risk.AlertedAt); err == nil && now.Sub(last) < 7*24*time.Hour {
				continue
			}
		}
		if proj, ok := h.repo.GetProject(risk.ProjectID); ok && proj.ProjectManager != "" {
			h.notifyUser(h.repo.ResolveProjectManagerUserID(proj.ProjectManager), "risk", "P1",
				fmt.Sprintf("新增高风险：%s", risk.Title),
				fmt.Sprintf("项目「%s」7 天内新增高风险「%s」", proj.Name, risk.Title),
				fmt.Sprintf("/projects/%s/risks", risk.ProjectID), risk.ID, "risk")
			h.repo.UpdateProjectRisk(risk.ID, map[string]interface{}{"alerted_at": now.Format(time.RFC3339)})
		}
	}

	// Sprint12 AI Agent1：AI 风险预测（每个项目每天最多一次）
	today := time.Now().Format("2006-01-02")
	aiSvc := service.NewAIService(h.repo)
	if _, aiErr := aiSvc.ActiveProvider(); aiErr == nil {
		// 收集所有活跃项目
		activeProjects := map[string]model.Project{}
		for _, p := range h.repo.GetProjects() {
			if p.Status == "completed" || p.Status == "closed" || p.Status == "canceled" || p.Status == "on_hold" {
				continue
			}
			activeProjects[p.ID] = p
		}
		for _, p := range activeProjects {
			if h.repo.HasDailyRiskPrediction(p.ID, today) {
				continue
			}
			data := h.repo.AggregateProjectRiskData(p.ID)
			openRisks, _ := data["openRisks"].(int)
			highRisks, _ := data["highRisks"].(int)
			spi, _ := data["spi"].(float64)
			cpi, _ := data["cpi"].(float64)
			// L1 规则预测
			ruleRisks := []string{}
			if spi > 0 && spi < 0.9 {
				ruleRisks = append(ruleRisks, "SPI低于0.9，进度严重滞后")
			}
			if cpi > 0 && cpi < 0.9 {
				ruleRisks = append(ruleRisks, "CPI低于0.9，成本严重超支")
			}
			// L2 AI 预测（#19：无 EVM 数据时明示"数据不足"，不得以 0/1 伪装健康或滞后）
			spiText, cpiText := "数据不足", "数据不足"
			if spi > 0 {
				spiText = fmt.Sprintf("%.2f", spi)
			}
			if cpi > 0 {
				cpiText = fmt.Sprintf("%.2f", cpi)
			}
			userPrompt := fmt.Sprintf("项目ID：%s\n当前开放风险：%d个，其中高风险：%d个\nSPI：%s，CPI：%s\n规则预警：%s\n请预测3个最可能的潜在风险。格式：风险名: 概率(高/中/低) | 影响(高/中/低) | 建议措施",
				p.ID, openRisks, highRisks, spiText, cpiText, strings.Join(ruleRisks, "；"))
			systemPrompt := "你是资深项目风险管理专家，根据项目数据预测潜在风险。"
			if aiOut, aiErr := aiSvc.Chat("risk_predict", "项目风险AI预测", systemPrompt, userPrompt, p.ID, "project", "system"); aiErr == nil && aiOut != "" {
				// 记录 AI 任务审计（幂等控制依赖此记录）
				_ = h.repo.CreateAITask(&model.AITask{
					ID:           fmt.Sprintf("AIT-RISK-%s-%s", p.ID, today),
					TaskType:     "risk_predict",
					Title:        fmt.Sprintf("项目风险AI预测-%s", p.ID),
					PromptText:   userPrompt,
					OutputData:   aiOut,
					ResourceID:   p.ID,
					ResourceType: "project",
					Status:       "completed",
					CreatedAt:    time.Now().Format(time.RFC3339),
				})
				// 解析 AI 预测结果，只处理包含概率/影响关键词的行
				lines := strings.Split(aiOut, "\n")
				riskIdx := 0
				for _, line := range lines {
					line = strings.TrimSpace(line)
					if line == "" || len(line) < 5 {
						continue
					}
					if !strings.Contains(line, "概率") && !strings.Contains(line, "影响") {
						continue
					}
					probability := "medium"
					impact := "medium"
					if strings.Contains(line, "概率(高)") || strings.Contains(line, "概率:高") || strings.Contains(line, "概率：高") {
						probability = "high"
					} else if strings.Contains(line, "概率(低)") || strings.Contains(line, "概率:低") || strings.Contains(line, "概率：低") {
						probability = "low"
					}
					if strings.Contains(line, "影响(高)") || strings.Contains(line, "影响:高") || strings.Contains(line, "影响：高") {
						impact = "high"
					} else if strings.Contains(line, "影响(低)") || strings.Contains(line, "影响:低") || strings.Contains(line, "影响：低") {
						impact = "low"
					}
					title := line
					if len([]rune(title)) > 100 {
						title = string([]rune(title)[:100])
					}
					riskIdx++
					risk := model.ProjectRisk{
						ID:          fmt.Sprintf("RISK-AI-%s-%s-%d", p.ID, today, riskIdx),
						ProjectID:   p.ID,
						Title:       "[AI预测] " + title,
						Description: line,
						Probability: probability,
						Impact:      impact,
						Status:      "identified",
						CreatedAt:   time.Now().Format(time.RFC3339),
						UpdatedAt:   time.Now().Format(time.RFC3339),
					}
					h.repo.CreateProjectRisk(risk)
				}
			}
		}
	}

	return count
}

// runWeeklyReportAutoGen A10-10：为活跃项目自动生成周报草稿（本周已有则跳过，AI 增强+降级兼容）
func (h *Handler) runWeeklyReportAutoGen() int {
	count := 0
	now := time.Now()
	year, week := now.ISOWeek()
	period := fmt.Sprintf("%d-W%02d", year, week)
	for _, p := range h.repo.GetProjects() {
		if p.Status == "completed" || p.Status == "closed" || p.Status == "canceled" || p.Status == "on_hold" {
			continue
		}
		exists := false
		for _, wr := range h.repo.GetWeeklyReports(p.ID) {
			if wr.ReportPeriod == period {
				exists = true
				break
			}
		}
		if exists {
			continue
		}
		wr := h.repo.AutoGenerateWeeklyReportDraft(p.ID)
		wr.Summary = h.enrichWeeklyReportWithAI(&wr, &model.User{ID: "system", Name: "系统"})
		h.repo.CreateWeeklyReport(wr)
		if p.ProjectManager != "" {
			h.notifyUser(h.repo.ResolveProjectManagerUserID(p.ProjectManager), "project", "P2",
				"周报已自动生成",
				fmt.Sprintf("项目「%s」%s 周报草稿已自动生成，请审阅完善", p.Name, period),
				fmt.Sprintf("/projects/%s", p.ID), p.ID, "project")
		}
		count++
	}
	return count
}

// runReportSubmitReminderSweep 周报/月报提交提醒（Sprint11）：
//   - 周五 14:00 后提醒提交周报
//   - 周一检查上周未提交周报 → P1 升级
//   - 月末最后一个工作日提醒提交月报
func (h *Handler) runReportSubmitReminderSweep() int {
	count := 0
	now := time.Now()

	// 周五 14:00 后提醒提交周报
	// 修复(原通知轰炸缺陷):原 now.Hour() >= 14 会让调度器在 14-23 点每小时重复提醒;
	// 改为只在窗口首小时触发一次(ticker 每小时一跳,窗口内恰好命中一次)
	if now.Weekday() == time.Friday && now.Hour() == 14 {
		year, week := now.ISOWeek()
		period := fmt.Sprintf("%d-W%02d", year, week)
		projects := h.repo.GetActiveProjects()
		for _, proj := range projects {
			hasReport := h.repo.HasWeeklyReportForWeek(proj.ID, period)
			if !hasReport && proj.ProjectManager != "" {
				h.notifyUser(h.repo.ResolveProjectManagerUserID(proj.ProjectManager), "project", "P2",
					"周报提交提醒",
					fmt.Sprintf("项目「%s」本周周报（%s）尚未提交，请及时完成", proj.Name, period),
					fmt.Sprintf("/projects/%s/reports", proj.ID), proj.ID, "project")
				count++
			}
		}
	}

	// 周一检查上周未提交周报 → P1 升级(同上,仅窗口首小时触发一次)
	if now.Weekday() == time.Monday && now.Hour() == 9 {
		lastWeek := now.AddDate(0, 0, -7)
		year, week := lastWeek.ISOWeek()
		period := fmt.Sprintf("%d-W%02d", year, week)
		projects := h.repo.GetActiveProjects()
		for _, proj := range projects {
			hasReport := h.repo.HasWeeklyReportForWeek(proj.ID, period)
			if !hasReport && proj.ProjectManager != "" {
				h.notifyUser(h.repo.ResolveProjectManagerUserID(proj.ProjectManager), "project", "P1",
					"周报逾期提醒",
					fmt.Sprintf("项目「%s」上周周报（%s）仍未提交，请尽快完成", proj.Name, period),
					fmt.Sprintf("/projects/%s/reports", proj.ID), proj.ID, "project")
				count++
			}
		}
	}

	// 月末最后一个工作日提醒提交月报(同上,仅窗口首小时触发一次)
	lastDay := time.Date(now.Year(), now.Month()+1, 0, now.Hour(), 0, 0, 0, now.Location())
	if now.Day() == lastDay.Day() && now.Hour() == 14 {
		monthKey := now.Format("2006-01")
		projects := h.repo.GetActiveProjects()
		for _, proj := range projects {
			hasReport := h.repo.HasMonthlyReport(proj.ID, monthKey)
			if !hasReport && proj.ProjectManager != "" {
				h.notifyUser(h.repo.ResolveProjectManagerUserID(proj.ProjectManager), "project", "P2",
					"月报提交提醒",
					fmt.Sprintf("项目「%s」本月月报（%s）尚未提交，请及时完成", proj.Name, monthKey),
					fmt.Sprintf("/projects/%s/reports", proj.ID), proj.ID, "project")
				count++
			}
		}
	}

	if count > 0 {
		log.Printf("[DeliveryScheduler] report reminders: %d", count)
	}
	return count
}

// runMonthlyReportAutoGen Sprint12 AI Agent1：每月1日自动生成上月月报（AI增强）
func (h *Handler) runMonthlyReportAutoGen() int {
	count := 0
	now := time.Now()
	// 仅在每月1日执行
	if now.Day() != 1 {
		return 0
	}
	lastMonth := now.AddDate(0, -1, 0)
	yearMonth := lastMonth.Format("2006-01")

	projects := h.repo.GetActiveProjects()
	for _, p := range projects {
		// 幂等：检查该月是否已有月报
		if h.repo.HasMonthlyReport(p.ID, yearMonth) {
			continue
		}
		// 复用已有的月报草稿自动生成（聚合周报、EVM、质量、变更等数据）
		mr := h.repo.AutoGenerateMonthlyReportDraft(p.ID)
		// AI 增强月报摘要
		data := h.repo.AggregateMonthlyProjectData(p.ID, yearMonth)
		ruleSummary := fmt.Sprintf("%d年%d月项目月报：完成任务%d项，新增风险%d个，里程碑达成%d个，预算消耗率%.1f%%。",
			lastMonth.Year(), lastMonth.Month(), data["tasksCompleted"], data["newRisks"], data["milestonesReached"], data["budgetRate"])
		mr.Summary = h.enrichMonthlyReportWithAI(ruleSummary, data, p.ID, p.Name)
		h.repo.CreateMonthlyReport(mr)
		if p.ProjectManager != "" {
			h.notifyUser(h.repo.ResolveProjectManagerUserID(p.ProjectManager), "report", "P2", "月报已自动生成",
				fmt.Sprintf("项目「%s」的%s月月报已自动生成，请审核提交。", p.Name, yearMonth),
				fmt.Sprintf("/projects/%s", p.ID), p.ID, "project")
		}
		count++
	}
	if count > 0 {
		log.Printf("[DeliveryScheduler] monthly reports auto-generated: %d", count)
	}
	return count
}
