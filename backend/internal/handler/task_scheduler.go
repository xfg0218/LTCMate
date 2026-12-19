package handler

import (
	"fmt"
	"log"
	"time"

	"ltcmate/internal/model"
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
	runSchedulerWithRecovery("Task", 120*time.Second, 1*time.Hour, func() {
		h.runTaskDueSweep()
		h.runActionItemDueSweep() // #16 行动项纳入到期扫描
	})
}

// runActionItemDueSweep #16 行动项到期提醒：临期（≤3 天）P2、逾期 P1，
// 通知负责人并建待办；Todo（ResourceType=action_item）去重保证幂等。
func (h *Handler) runActionItemDueSweep() int {
	count := 0
	now := time.Now()
	for _, it := range h.repo.GetAllPendingActionItems() {
		if it.AssignedTo == "" {
			continue
		}
		due, err := parseMATime(it.DueDate)
		if err != nil {
			continue
		}
		daysLeft := int(due.Sub(now).Hours() / 24)
		if daysLeft > 3 {
			continue
		}
		stage, priority, todoType := "soon", "P2", "action_due_soon"
		if daysLeft < 0 {
			stage, priority, todoType = "overdue", "P1", "action_due_overdue"
		}
		if h.repo.TodoExistsByResource("action_item", it.ID, todoType) {
			continue
		}
		title := fmt.Sprintf("行动项临期：%s", it.Title)
		content := fmt.Sprintf("行动项「%s」将于 %d 天后到期（%s），请及时处理", it.Title, daysLeft, it.DueDate)
		if stage == "overdue" {
			title = fmt.Sprintf("行动项逾期：%s", it.Title)
			content = fmt.Sprintf("行动项「%s」已逾期 %d 天（截止 %s），请立即处理", it.Title, -daysLeft, it.DueDate)
		}
		h.notifyUser(it.AssignedTo, "reminder", priority, title, content,
			fmt.Sprintf("/projects/%s", it.ProjectID), it.ID, "action_item")
		h.repo.CreateTodo(model.Todo{
			ID:           fmt.Sprintf("todo-action-%s-%s", todoType, it.ID),
			UserID:       it.AssignedTo,
			Text:         content,
			Due:          it.DueDate,
			Type:         todoType,
			ResourceType: "action_item",
			ResourceID:   it.ID,
		})
		count++
	}
	return count
}

// runTaskDueSweep 扫描所有未完成任务，按到期时间分级提醒
func (h *Handler) runTaskDueSweep() int {
	count := 0
	now := time.Now()
	tasks := h.repo.GetAllProjectTasks()

	for _, task := range tasks {
		if task.Status == "completed" || task.Status == "done" || task.Status == "cancelled" || task.DueDate == "" {
			continue
		}

		due, err := parseMATime(task.DueDate)
		if err != nil {
			continue
		}
		daysLeft := int(due.Sub(now).Hours() / 24)

		// 五档提醒（#14：按区间取档，漏扫后下次扫描可补档，幂等由 remind_stage 保证）
		var stage string
		switch {
		case daysLeft <= -7:
			stage = "over7d"
		case daysLeft <= -3:
			stage = "over3d"
		case daysLeft <= -1:
			stage = "over1d"
		case daysLeft == 0:
			stage = "0d"
		case daysLeft <= 1:
			stage = "1d"
		case daysLeft <= 3:
			stage = "3d"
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
				h.notifyUser(h.repo.ResolveProjectManagerUserID(proj.ProjectManager), "task", "P1",
					fmt.Sprintf("任务逾期预警：%s", task.Title),
					fmt.Sprintf("项目任务「%s」已逾期 %d 天，负责人：%s", task.Title, -daysLeft, task.AssigneeID),
					fmt.Sprintf("/projects/%s/tasks", task.ProjectID), task.ID, "task")
			}
		}

		// #14 逾期 ≥7 天升级管理层，不得只在经办人站内信里打转
		if stage == "over7d" {
			h.notifyManagement("task", "P0",
				fmt.Sprintf("任务逾期 7 天升级：%s", task.Title),
				fmt.Sprintf("项目任务「%s」已逾期 %d 天（负责人：%s），请管理层介入协调", task.Title, -daysLeft, task.AssigneeID),
				fmt.Sprintf("/projects/%s/tasks", task.ProjectID), task.ID, "task")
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
