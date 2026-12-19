package handler

import (
	"fmt"
	"log"
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// PL2 项目健康度自动计算调度器
//
// 设计依据 docs/project-lifecycle-design-2026-09-18.md §5.1：
//   默认健康度由系统计算，项目经理可人工覆盖（需说明原因与失效日期）。
//   健康度同时展示"进度、范围、质量、商业"四个维度。
//
// 信号规则：
//   - 关键里程碑延期或三日内到期且未准备 → 黄；延期超阈值 → 红
//   - 高风险未设责任人/缓解计划 → 至少黄
//   - 阻塞任务 >2 天 → 黄；影响关键路径 → 红
//   - G0/G1 阶段门条件逾期 → 黄
//   - 验收不通过或关键交付物被拒 → 红
//
// 每 30 分钟执行一次，初始延迟 90 秒（错开其他调度器）。所有写操作幂等。
// ═══════════════════════════════════════════

// StartHealthScheduler 启动健康度自动计算调度器
func (h *Handler) StartHealthScheduler() {
	runSchedulerWithRecovery("Health", 90*time.Second, 30*time.Minute, func() {
		h.RunHealthJobs()
	})
}

// RunHealthJobs 对所有活跃项目执行健康度计算
func (h *Handler) RunHealthJobs() {
	count := 0
	for _, p := range h.repo.GetProjects() {
		// 跳过终态项目
		if p.Status == "closed" || p.Status == "canceled" {
			continue
		}
		if h.calculateAndSaveHealth(&p) {
			count++
		}
	}
	if count > 0 {
		log.Printf("[Health] scheduler: recalculated %d projects", count)
	}
}

// healthResult 单项目健康度计算结果
type healthResult struct {
	status      string // green/yellow/red
	score       int    // 0-100
	dimensions  map[string]interface{}
	reasons     []string
	nextActions []string
}

// calculateAndSaveHealth 计算单个项目健康度并写入快照。
// 如果项目已设置人工覆盖（HealthOverride 非空且在有效期内），则跳过系统计算。
// 返回 true 表示写入了新快照。
func (h *Handler) calculateAndSaveHealth(p *model.Project) bool {
	// 检查人工覆盖是否仍然有效
	if p.HealthOverride != "" && p.HealthOverrideExpiresAt != "" {
		if exp, err := time.Parse(time.RFC3339, p.HealthOverrideExpiresAt); err == nil {
			if time.Now().Before(exp) {
				// 人工覆盖仍有效，不覆盖
				return false
			}
		}
		// 覆盖已过期，清除
		h.repo.UpdateProject(p.ID, map[string]interface{}{
			"health_override":          "",
			"health_override_reason":   "",
			"health_override_expires_at": "",
			"health_override_by":       "",
		})
	}

	result := h.evaluateHealth(p)

	// 更新项目主健康度字段
	h.repo.UpdateProject(p.ID, map[string]interface{}{
		"health_status": result.status,
	})

	// 写入快照
	snapshot := &model.ProjectHealthSnapshot{
		ProjectID:  p.ID,
		Status:     result.status,
		Score:      result.score,
		Dimensions: result.dimensions,
		Reasons:    result.reasons,
		NextActions: result.nextActions,
		Source:     "system",
	}
	if err := h.repo.CreateProjectHealthSnapshot(snapshot); err != nil {
		log.Printf("[Health] failed to create snapshot for project %s: %v", p.ID, err)
		return false
	}

	// 健康度变化通知：从绿变黄/红时通知项目经理
	if result.status != "green" && p.HealthStatus != "" && p.HealthStatus != result.status {
		prevRank := healthRank(p.HealthStatus)
		currRank := healthRank(result.status)
		if currRank > prevRank {
			topReasons := ""
			if len(result.reasons) > 0 {
				topReasons = result.reasons[0]
				if len(result.reasons) > 1 {
					topReasons += "；" + result.reasons[1]
				}
			}
			h.notifyUser(h.repo.ResolveProjectManagerUserID(p.ProjectManager), "project", "P1",
				fmt.Sprintf("项目健康度下降：%s → %s", healthLabel(p.HealthStatus), healthLabel(result.status)),
				fmt.Sprintf("项目「%s」健康度由系统调整为%s，主要原因：%s", p.Name, healthLabel(result.status), topReasons),
				fmt.Sprintf("/projects/%s", p.ID), p.ID, "project")
		}
	}

	return true
}

// evaluateHealth 按设计文档 §5.1 规则评估项目健康度
func (h *Handler) evaluateHealth(p *model.Project) healthResult {
	now := time.Now()

	// 四维初始分均为 100
	dimProgress := 100  // 进度
	dimScope := 100     // 范围
	dimQuality := 100   // 质量
	dimCommercial := 100 // 商业

	var reasons []string
	var nextActions []string
	worstStatus := "green"

	// ── 信号 1：关键里程碑延期或三日内到期 ──────────────
	milestones := h.repo.GetProjectMilestones(p.ID)
	for _, m := range milestones {
		if m.Status == "completed" || m.Status == "verified" || m.Status == "canceled" {
			continue
		}
		if m.PlannedDate == "" {
			continue
		}
		d, err := parseMATime(m.PlannedDate)
		if err != nil {
			continue
		}
		daysLeft := int(d.Sub(now).Hours() / 24)

		if m.IsCritical {
			if daysLeft < 0 {
				// 关键里程碑已逾期 → 红
				dimProgress = clampDim(dimProgress - 40)
				reasons = append(reasons, fmt.Sprintf("关键里程碑「%s」已逾期 %d 天", m.Name, -daysLeft))
				nextActions = append(nextActions, fmt.Sprintf("立即处理里程碑「%s」延期，评估影响并通知相关方", m.Name))
				worstStatus = escalateStatus(worstStatus, "red")
			} else if daysLeft <= 3 {
				// 关键里程碑三日内到期 → 黄
				dimProgress = clampDim(dimProgress - 20)
				reasons = append(reasons, fmt.Sprintf("关键里程碑「%s」%d 天后到期且未完成", m.Name, daysLeft))
				nextActions = append(nextActions, fmt.Sprintf("确认里程碑「%s」交付准备情况", m.Name))
				worstStatus = escalateStatus(worstStatus, "yellow")
			}
		} else {
			// 非关键里程碑逾期
			if daysLeft < -7 {
				dimProgress = clampDim(dimProgress - 15)
				reasons = append(reasons, fmt.Sprintf("里程碑「%s」逾期超过 7 天", m.Name))
				worstStatus = escalateStatus(worstStatus, "yellow")
			} else if daysLeft < 0 {
				dimProgress = clampDim(dimProgress - 5)
			}
		}
	}

	// ── 信号 2：高风险未设责任人/缓解计划 ──────────────
	risks := h.repo.GetProjectRisks(p.ID)
	for _, r := range risks {
		if r.Status == "closed" || r.Status == "occurred" || r.Status == "mitigated" {
			continue
		}
		isHigh := riskLevelScore(r.RiskLevel) >= 3 || riskLevelScore(r.Probability)*riskLevelScore(r.Impact) >= 6
		if !isHigh {
			continue
		}
		if r.OwnerID == "" || r.ResponsePlan == "" {
			dimQuality = clampDim(dimQuality - 15)
			reasons = append(reasons, fmt.Sprintf("高风险「%s」未设责任人或缺乏缓解计划", r.Title))
			nextActions = append(nextActions, fmt.Sprintf("为风险「%s」指定负责人并制定缓解计划", r.Title))
			worstStatus = escalateStatus(worstStatus, "yellow")
		}
		// critical 级未闭环 → 红
		if riskLevelScore(r.RiskLevel) >= 4 {
			dimQuality = clampDim(dimQuality - 10)
			reasons = append(reasons, fmt.Sprintf("极高风险「%s」仍未闭环", r.Title))
			worstStatus = escalateStatus(worstStatus, "red")
		}
	}

	// ── 信号 3：阻塞任务 >2 天 ──────────────
	tasks := h.repo.GetProjectTasks(p.ID)
	for _, t := range tasks {
		if t.Status != "blocked" {
			continue
		}
		if t.CompletedAt != "" {
			continue
		}
		// 检查任务是否在关键里程碑下
		isOnCriticalPath := false
		if t.MilestoneID != "" {
			for _, m := range milestones {
				if m.ID == t.MilestoneID && m.IsCritical {
					isOnCriticalPath = true
					break
				}
			}
		}

		// 使用 UpdatedAt 近似阻塞开始时间
		blockedDays := 0
		if t.DueDate != "" {
			// 有到期日期的阻塞任务，检查是否已过期
			if d, err := parseMATime(t.DueDate); err == nil {
				if d.Before(now) {
					blockedDays = int(now.Sub(d).Hours()/24) + 1
				}
			}
		}
		// 如果没有到期日或到期日还没到，用 sort_order 和存在性判断
		// 简化：任何 blocked 状态的任务至少计 1 天
		if blockedDays == 0 {
			blockedDays = 1
		}

		if blockedDays > 2 {
			if isOnCriticalPath {
				dimProgress = clampDim(dimProgress - 20)
				reasons = append(reasons, fmt.Sprintf("关键路径任务「%s」阻塞超过 %d 天", t.Title, blockedDays))
				nextActions = append(nextActions, fmt.Sprintf("解除任务「%s」的阻塞因素", t.Title))
				worstStatus = escalateStatus(worstStatus, "red")
			} else {
				dimProgress = clampDim(dimProgress - 10)
				reasons = append(reasons, fmt.Sprintf("任务「%s」阻塞超过 %d 天", t.Title, blockedDays))
				worstStatus = escalateStatus(worstStatus, "yellow")
			}
		}
	}

	// ── 信号 4：G0/G1 阶段门条件逾期 ──────────────
	gates := h.repo.GetProjectStageGates(p.ID)
	for _, g := range gates {
		if g.GateCode != "G0" && g.GateCode != "G1" {
			continue
		}
		if g.Status == "passed" {
			continue
		}
		conditions := h.repo.GetGateConditions(g.ID)
		for _, c := range conditions {
			if c.Status == "done" || c.Status == "waived" {
				continue
			}
			if c.DueDate == "" {
				continue
			}
			d, err := parseMATime(c.DueDate)
			if err != nil {
				continue
			}
			if d.Before(now) {
				dimScope = clampDim(dimScope - 10)
				reasons = append(reasons, fmt.Sprintf("阶段门 %s 整改项「%s」已逾期", g.GateCode, truncateStr(c.Description, 20)))
				nextActions = append(nextActions, fmt.Sprintf("完成阶段门 %s 整改项：%s", g.GateCode, truncateStr(c.Description, 30)))
				worstStatus = escalateStatus(worstStatus, "yellow")
			}
		}
	}

	// ── 信号 5：验收不通过或关键交付物被拒 ──────────────
	acceptances := h.repo.GetProjectAcceptances(p.ID)
	for _, a := range acceptances {
		if a.Status == "failed" {
			dimQuality = clampDim(dimQuality - 25)
			reasons = append(reasons, fmt.Sprintf("验收「%s」未通过", a.Name))
			nextActions = append(nextActions, fmt.Sprintf("处理验收「%s」失败原因并重新安排", a.Name))
			worstStatus = escalateStatus(worstStatus, "red")
		}
		// 验收有条件通过的整改项逾期
		if a.Status == "conditional_pass" {
			conds := h.repo.GetAcceptanceConditions(a.ID)
			for _, c := range conds {
				if c.Status == "done" || c.Status == "waived" {
					continue
				}
				if c.DueDate == "" {
					continue
				}
				d, err := parseMATime(c.DueDate)
				if err != nil {
					continue
				}
				if d.Before(now) {
					dimQuality = clampDim(dimQuality - 10)
					reasons = append(reasons, fmt.Sprintf("验收「%s」整改项逾期", a.Name))
					worstStatus = escalateStatus(worstStatus, "yellow")
				}
			}
		}
	}

	// ── 信号 6：EVM 指标（SPI/CPI）──────────────
	evm, err := h.repo.GetEVM(p.ID)
	if err == nil {
		if evm["PV"] > 0 {
			spi := evm["SPI"]
			if spi < 0.8 {
				dimProgress = clampDim(dimProgress - 20)
				reasons = append(reasons, fmt.Sprintf("SPI=%.2f，进度严重滞后", spi))
				worstStatus = escalateStatus(worstStatus, "red")
			} else if spi < 0.9 {
				dimProgress = clampDim(dimProgress - 10)
				reasons = append(reasons, fmt.Sprintf("SPI=%.2f，进度滞后", spi))
				worstStatus = escalateStatus(worstStatus, "yellow")
			}
		}
		if evm["AC"] > 0 {
			cpi := evm["CPI"]
			if cpi < 0.8 {
				dimCommercial = clampDim(dimCommercial - 20)
				reasons = append(reasons, fmt.Sprintf("CPI=%.2f，成本严重超支", cpi))
				worstStatus = escalateStatus(worstStatus, "red")
			} else if cpi < 0.9 {
				dimCommercial = clampDim(dimCommercial - 10)
				reasons = append(reasons, fmt.Sprintf("CPI=%.2f，成本超支", cpi))
				worstStatus = escalateStatus(worstStatus, "yellow")
			}
		}
	}

	// ── 综合评分 ──────────────
	score := (dimProgress + dimScope + dimQuality + dimCommercial) / 4

	// 如果所有维度都是 100，项目为绿色
	if worstStatus == "green" && score >= 90 {
		score = 100
	}

	dimensions := map[string]interface{}{
		"progress":   dimProgress,
		"scope":      dimScope,
		"quality":    dimQuality,
		"commercial": dimCommercial,
	}

	// 限制 reasons 和 nextActions 数量（页面只突出最严重的两个）
	if len(reasons) > 5 {
		reasons = reasons[:5]
	}
	if len(nextActions) > 3 {
		nextActions = nextActions[:3]
	}

	return healthResult{
		status:      worstStatus,
		score:       score,
		dimensions:  dimensions,
		reasons:     reasons,
		nextActions: nextActions,
	}
}

// ── 辅助函数 ──────────────────────────────────────

func clampDim(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func healthRank(status string) int {
	switch status {
	case "green":
		return 0
	case "yellow":
		return 1
	case "red":
		return 2
	default:
		return 0
	}
}

func escalateStatus(current, candidate string) string {
	if healthRank(candidate) > healthRank(current) {
		return candidate
	}
	return current
}

func healthLabel(status string) string {
	switch status {
	case "green":
		return "绿色（健康）"
	case "yellow":
		return "黄色（需关注）"
	case "red":
		return "红色（异常）"
	default:
		return status
	}
}

func truncateStr(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "…"
}
