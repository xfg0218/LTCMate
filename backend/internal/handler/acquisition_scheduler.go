package handler

import (
	"fmt"
	"log"
	"time"

	"ltcmate/internal/model"
	"ltcmate/internal/repository"
)

// ═══════════════════════════════════════════
// 获客调度器（增量6，阶段12 获客闭环自动化）
//   - 活动收尾自动化：已结束/已过期活动的签到报名自动导入线索（LEAD-06）
//   - 生命周期自动判定：全量重算 lifecycle_stage（#486）
//   - 赢回转变检测：lost/decline → 活跃 自动创建赢回计划并通知（#490）
// 仿 delivery/retention_scheduler：启动即跑一次，之后每小时；全部幂等。
// ═══════════════════════════════════════════

// StartAcquisitionScheduler 启动进程内定时器（延迟 105s，错开营销/CRM/AR/交付/留存）
func (h *Handler) StartAcquisitionScheduler() {
	go func() {
		time.Sleep(105 * time.Second)
		h.RunAcquisitionJobs(false)
		ticker := time.NewTicker(1 * time.Hour)
		for range ticker.C {
			h.RunAcquisitionJobs(false)
		}
	}()
}

// RunAcquisitionJobs 执行全部获客定时任务。
// force=true 时无视活动结束日期强制导入（管理端手动触发/冒烟用）。
func (h *Handler) RunAcquisitionJobs(force bool) {
	imported := h.runCampaignAutoImportSweep(force)
	winbacks := h.runLifecycleWinbackSweep()
	if imported+winbacks > 0 {
		log.Printf("[Acquisition] scheduler: imported=%d winbacks=%d", imported, winbacks)
	}
}

// runCampaignAutoImportSweep 已结束/已过期活动的签到报名自动导入线索
func (h *Handler) runCampaignAutoImportSweep(force bool) int {
	total := 0
	now := time.Now()
	for _, camp := range h.repo.GetCampaigns() {
		finished := camp.Status == "finished"
		expired := false
		if camp.EndDate != "" && (camp.Status == "ongoing" || camp.Status == "planning") {
			if end, err := time.ParseInLocation("2006-01-02", camp.EndDate, time.Local); err == nil && now.After(end) {
				expired = true
			}
		}
		if !force && !finished && !expired {
			continue
		}
		// 过期活动置为 finished（幂等状态推进）
		if expired {
			h.repo.UpdateCampaign(camp.ID, map[string]interface{}{"status": "finished"})
			camp.Status = "finished"
		}
		imported, _ := h.importCampaignLeadsInternal(&camp)
		if imported > 0 {
			log.Printf("[Acquisition] 活动「%s」自动导入线索 %d 条", camp.Name, imported)
		}
		total += imported
	}
	return total
}

// runLifecycleWinbackSweep 全量重算生命周期 + 赢回转变检测
func (h *Handler) runLifecycleWinbackSweep() int {
	count := 0
	for _, cust := range h.repo.GetCustomers(repository.AllScope()) {
		newStage, winback := h.repo.RecalcLifecycleWinback(&cust)
		if !winback {
			continue
		}
		// 赢回转变：自动创建赢回计划（无进行中计划时）并通知负责人
		if !h.repo.HasOpenWinbackPlan(cust.ID) {
			plan := model.WinbackPlan{
				CustomerID: cust.ID,
				PlanName:   fmt.Sprintf("客户赢回：%s", cust.Name),
				Strategy:   fmt.Sprintf("客户由 %s 重新活跃（30天内跟进），阶段恢复为 %s，请制定赢回方案并跟进", cust.LifecycleStage, newStage),
				Status:     "in_progress",
				OwnerID:    cust.OwnerID,
				StartDate:  time.Now().Format("2006-01-02"),
			}
			h.repo.CreateWinbackPlan(&plan)
		}
		if cust.OwnerID != "" {
			h.notifyUser(cust.OwnerID, "reminder", "P2",
				fmt.Sprintf("客户赢回信号：%s", cust.Name),
				fmt.Sprintf("客户「%s」由 %s 重新活跃，生命周期恢复为 %s，已生成赢回计划，请把握时机跟进", cust.Name, cust.LifecycleStage, newStage),
				"/customers", cust.ID, "customer")
		}
		count++
	}
	return count
}
