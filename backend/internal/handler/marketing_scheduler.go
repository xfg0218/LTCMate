package handler

import (
	"fmt"
	"log"
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 营销自动化调度器（增量4 获客线）
// 时间驱动任务统一收敛于此：公海回收（#31）、评分衰减（#48）、
// 培育序列推进（#32/#46）、MQL 兜底扫描（#40）。
// 所有任务幂等，启动后执行一次，之后每小时执行。
// ═══════════════════════════════════════════

// StartMarketingScheduler 启动进程内定时器（延迟 30s 等待启动迁移完成）
func (h *Handler) StartMarketingScheduler() {
	go func() {
		time.Sleep(30 * time.Second)
		h.RunMarketingJobs()
		ticker := time.NewTicker(1 * time.Hour)
		for range ticker.C {
			h.RunMarketingJobs()
		}
	}()
	// #30 响应时效监控：5 分钟高频扫描（分级提醒最小档位为 5 分钟）
	go func() {
		time.Sleep(45 * time.Second)
		ticker := time.NewTicker(5 * time.Minute)
		for range ticker.C {
			if n := h.runLeadResponseSweep(); n > 0 {
				log.Printf("[MA] response sweep: acted=%d", n)
			}
		}
	}()
}

// RunMarketingJobs 执行全部营销自动化定时任务（管理端可手动触发）
func (h *Handler) RunMarketingJobs() {
	cfg := h.repo.GetMAConfig()
	reclaimed := h.runReclaimSweep(cfg)
	decayed := h.runDecaySweep(cfg)
	advanced := h.runNurtureAdvance()
	mql := h.runMQLSweep(cfg)
	responded := h.runLeadResponseSweep()
	if reclaimed+decayed+advanced+mql+responded > 0 {
		log.Printf("[MA] scheduler: reclaimed=%d decayed=%d nurtureSteps=%d mql=%d response=%d", reclaimed, decayed, advanced, mql, responded)
	}
}

// runReclaimSweep 公海自动回收（#31）：N 天未跟进 → 回收至公海 + 通知原负责人
func (h *Handler) runReclaimSweep(cfg model.MAConfig) int {
	if !cfg.ReclaimEnabled {
		return 0
	}
	count := 0
	for _, lead := range h.repo.ReclaimCandidates(cfg.ReclaimDays) {
		formerOwner := lead.OwnerID
		if !h.repo.ReclaimLead(lead.ID) {
			continue
		}
		count++
		h.notifyUser(formerOwner, "lead", "P2",
			"线索已回收至公海",
			fmt.Sprintf("线索「%s」超过 %d 天未跟进，已自动回收至公海", lead.CompanyName, cfg.ReclaimDays),
			"/leads/"+lead.ID, lead.ID, "lead")
		h.repo.CreateActivity(model.Activity{
			ID: newSeqID("act"), UserID: "system",
			Type: "reclaim", Icon: "↩", Text: fmt.Sprintf("线索「%s」超时未跟进自动回收至公海", lead.CompanyName), Time: "刚刚",
		})
	}
	return count
}

// runDecaySweep 三级递进评分衰减（#48）：
// 30/60/90 天无互动依次衰减 L1/L2/L3（20%/30%/40%，可配置），
// 每轮只推进一档（decay_level 幂等），L3 后转冷池；新互动由 TouchLeadInteraction 重置档位
func (h *Handler) runDecaySweep(cfg model.MAConfig) int {
	if !cfg.DecayEnabled || cfg.DecayPercent <= 0 {
		return 0
	}
	l1Days, l1Pct := cfg.DecayDays, cfg.DecayPercent
	l2Days, l2Pct := cfg.DecayL2Days, cfg.DecayL2Percent
	l3Days, l3Pct := cfg.DecayL3Days, cfg.DecayL3Percent
	if l2Days <= 0 || l2Pct <= 0 {
		l2Days, l2Pct = 60, 30
	}
	if l3Days <= 0 || l3Pct <= 0 {
		l3Days, l3Pct = 90, 40
	}
	count := 0
	for _, lead := range h.repo.GetAllLeadsRaw() {
		if lead.Score <= 0 || lead.Status == "converted" || lead.Status == "closed" || lead.IsCold {
			continue
		}
		base := lead.LastInteractionAt
		if base == "" {
			base = lead.CreatedAt
		}
		baseAt, err := parseMATime(base)
		if err != nil {
			continue
		}
		days := int(time.Since(baseAt).Hours() / 24)
		target := 0
		switch {
		case days >= l3Days:
			target = 3
		case days >= l2Days:
			target = 2
		case days >= l1Days:
			target = 1
		}
		if target == 0 || lead.DecayLevel >= target {
			continue
		}
		next := lead.DecayLevel + 1
		pct, d := l1Pct, l1Days
		switch next {
		case 2:
			pct, d = l2Pct, l2Days
		case 3:
			pct, d = l3Pct, l3Days
		}
		l := lead
		newScore := l.Score * (100 - pct) / 100
		h.applyLeadScoreChange(&l, newScore,
			fmt.Sprintf("评分衰减L%d：%d天无互动衰减%d%%", next, d, pct))
		h.repo.UpdateLead(l.ID, map[string]interface{}{"decay_level": next})
		count++
		if next == 3 && cfg.ColdPoolEnabled {
			h.repo.MarkLeadCold(l.ID)
			if l.OwnerID != "" {
				h.notifyUser(l.OwnerID, "nurture", "P2",
					"线索已转入冷池",
					fmt.Sprintf("线索「%s」连续 %d 天无互动并完成三级衰减，已转入冷池；如有跟进价值请在培育管理中激活", l.CompanyName, l3Days),
					"/leads/"+l.ID, l.ID, "lead")
			}
		}
	}
	return count
}

func parseMATime(s string) (time.Time, error) {
	if t, err := time.Parse("2006-01-02 15:04", s); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, s)
}

// runNurtureAdvance 培育序列推进（#32/#46）：执行所有到期步骤
func (h *Handler) runNurtureAdvance() int {
	now := time.Now().Format(maTimeLayout)
	count := 0
	for _, exec := range h.repo.GetDueNurtureExecutions(now) {
		e := exec
		h.executeNurtureStep(&e)
		count++
	}
	return count
}

// runMQLSweep MQL 兜底扫描（#40）：补判定存量达标但未标记的线索
// P2：分页批处理（每批 500 条），替代原全表载入内存
func (h *Handler) runMQLSweep(cfg model.MAConfig) int {
	count := 0
	const batchSize = 500
	for offset := 0; ; offset += batchSize {
		batch := h.repo.GetLeadsBatch(offset, batchSize)
		if len(batch) == 0 {
			break
		}
		for _, lead := range batch {
			if lead.MQLStatus == "mql" || lead.Status == "converted" || lead.Status == "closed" {
				continue
			}
			before := lead.MQLStatus
			l := lead
			h.checkAndMarkMQL(&l)
			if before != "mql" && l.MQLStatus == "mql" {
				count++
			}
		}
		if len(batch) < batchSize {
			break
		}
	}
	return count
}

// runLeadResponseSweep 响应时效监控（#30）：
// 已分配未首响线索按 5/15/30 分钟分级提醒负责人，30 分钟超时自动重分配；
// 幂等：response_reminded_level 记录已提醒档位（0/5/15/30），首响后不再进入候选
func (h *Handler) runLeadResponseSweep() int {
	count := 0
	for _, lead := range h.repo.ResponseSweepCandidates() {
		assignedAt, err := time.Parse("2006-01-02 15:04", lead.AssignedAtTime)
		if err != nil {
			continue
		}
		mins := int(time.Since(assignedAt).Minutes())
		l := lead
		switch {
		case mins >= 30 && l.ResponseRemindedLevel < 30:
			formerOwner := l.OwnerID
			if h.autoAssignLead(&l) {
				h.repo.UpdateLead(l.ID, map[string]interface{}{"response_reminded_level": 30})
				h.notifyUser(formerOwner, "lead", "P1",
					"线索响应超时已重新分配",
					fmt.Sprintf("线索「%s」分配后超过 30 分钟未首响，已按规则重新分配，请复盘响应时效", l.CompanyName),
					"/leads/"+l.ID, l.ID, "lead")
			} else {
				h.repo.ReclaimLead(l.ID)
				h.repo.UpdateLead(l.ID, map[string]interface{}{"response_reminded_level": 30})
				h.notifyAdminsLeadTimeout(&l)
			}
			h.repo.CreateActivity(model.Activity{
				ID: newSeqID("act"), UserID: "system",
				Type: "reassign", Icon: "⚡", Text: fmt.Sprintf("线索「%s」响应超时（>30分钟）自动重分配", l.CompanyName), Time: "刚刚",
			})
			count++
		case mins >= 15 && l.ResponseRemindedLevel < 15:
			h.notifyUser(l.OwnerID, "lead", "P1",
				"线索响应已超时 15 分钟",
				fmt.Sprintf("线索「%s」分配已超过 15 分钟未首响，30 分钟未响应将自动重新分配", l.CompanyName),
				"/leads/"+l.ID, l.ID, "lead")
			h.repo.UpdateLead(l.ID, map[string]interface{}{"response_reminded_level": 15})
			count++
		case mins >= 5 && l.ResponseRemindedLevel < 5:
			h.notifyUser(l.OwnerID, "lead", "P2",
				"新线索待首响",
				fmt.Sprintf("线索「%s」已分配给您，请尽快完成首次响应（目标 5 分钟内）", l.CompanyName),
				"/leads/"+l.ID, l.ID, "lead")
			h.repo.UpdateLead(l.ID, map[string]interface{}{"response_reminded_level": 5})
			count++
		}
	}
	return count
}

// notifyAdminsLeadTimeout 超时线索无规则可重分配时通知管理员（回公海兜底）
func (h *Handler) notifyAdminsLeadTimeout(lead *model.Lead) {
	notified := 0
	for _, u := range h.repo.GetUsers() {
		if !u.IsAdmin || u.Status != 1 {
			continue
		}
		h.notifyUser(u.ID, "lead", "P1",
			"线索响应超时已回公海",
			fmt.Sprintf("线索「%s」分配后超过 30 分钟未首响且无分配规则命中，已回收至公海，请及时处理", lead.CompanyName),
			"/leads/"+lead.ID, lead.ID, "lead")
		notified++
		if notified >= 5 {
			break
		}
	}
}
