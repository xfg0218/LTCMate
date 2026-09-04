package handler

import (
	"fmt"
	"log"
	"time"
)

// ═══════════════════════════════════════════
// 任务到期提醒调度器（Sprint11）
// 五档提醒：到期前 3/1 天、到期当天、逾期 1/3/7 天
// 幂等：remind_stage 只升级不降级
// ═══════════════════════════════════════════

// taskStageRank 提醒档位递进顺序
var taskStageRank = map[string]int{"": 0, "3d": 1, "1d": 2, "0d": 3, "over1d": 4, "over3d": 5, "over7d": 6}

// StartTaskScheduler 启动任务到期提醒调度器（延迟 120s，错开其他调度器）
func (h *Handler) StartTaskScheduler() {
	time.Sleep(120 * time.Second)
	log.Println("[TaskScheduler] started")
	h.runTaskDueSweep()
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		h.runTaskDueSweep()
	}
}

// runTaskDueSweep 扫描所有未完成任务，按到期时间分级提醒
func (h *Handler) runTaskDueSweep() int {
	count := 0
	now := time.Now()
	tasks := h.repo.GetAllProjectTasks()

	for _, task := range tasks {
		if task.Status == "completed" || task.Status == "cancelled" || task.DueDate == "" {
			continue
		}

		due, err := parseMATime(task.DueDate)
		if err != nil {
			continue
		}
		daysLeft := int(due.Sub(now).Hours() / 24)

		// 五档提醒：3天/1天/逾期1天/逾期3天/逾期7天
		var stage string
		switch {
		case daysLeft == 3:
			stage = "3d"
		case daysLeft == 1:
			stage = "1d"
		case daysLeft == 0:
			stage = "0d"
		case daysLeft == -1:
			stage = "over1d"
		case daysLeft == -3:
			stage = "over3d"
		case daysLeft == -7:
			stage = "over7d"
		default:
			continue
		}

		// 幂等：检查 remind_stage
		if taskStageRank[stage] <= taskStageRank[task.RemindStage] {
			continue
		}

		priority := "P2"
		if daysLeft < 0 {
			priority = "P1"
		}
		if daysLeft <= -3 {
			priority = "P0"
		}

		title := fmt.Sprintf("任务到期提醒：%s", task.Title)
		content := fmt.Sprintf("任务「%s」", task.Title)
		if daysLeft > 0 {
			content += fmt.Sprintf("将在 %d 天后到期", daysLeft)
		} else {
			content += fmt.Sprintf("已逾期 %d 天", -daysLeft)
		}

		h.notifyUser(task.AssigneeID, "task", priority, title, content,
			fmt.Sprintf("/projects/%s/tasks", task.ProjectID), task.ID, "task")

		// 逾期 3 天额外通知项目负责人
		if stage == "over3d" {
			if proj, ok := h.repo.GetProject(task.ProjectID); ok && proj.ProjectManager != "" {
				h.notifyUser(proj.ProjectManager, "task", "P1",
					fmt.Sprintf("任务逾期预警：%s", task.Title),
					fmt.Sprintf("项目任务「%s」已逾期 3 天，负责人：%s", task.Title, task.AssigneeID),
					fmt.Sprintf("/projects/%s/tasks", task.ProjectID), task.ID, "task")
			}
		}

		// 更新 remind_stage
		h.repo.UpdateProjectTask(task.ID, map[string]interface{}{"remind_stage": stage})
		count++
	}

	if count > 0 {
		log.Printf("[TaskScheduler] sent %d reminders", count)
	}
	return count
}
