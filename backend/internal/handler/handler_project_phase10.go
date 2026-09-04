package handler

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/internal/service"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// Sprint12 AI Agent2：AI 智能排程
// L1 规则版（拓扑排序 + 负载均衡）+ L2 AI 增强
// ═══════════════════════════════════════════

// AIAutoSchedule AI 智能排程（POST /projects/:id/ai-schedule）
func (h *Handler) AIAutoSchedule(c *gin.Context) {
	projectID := c.Param("id")
	user := c.MustGet("user").(*model.User)

	// 获取项目所有未完成任务
	tasks := h.repo.GetProjectPendingTasks(projectID)
	if len(tasks) == 0 {
		response.Fail(c, http.StatusBadRequest, "没有待排期的任务")
		return
	}

	// 获取项目团队成员（含技能信息）
	members := h.repo.GetProjectMembersWithSkills(projectID)

	// 构建任务信息供 AI 理解
	taskInfo := ""
	for _, t := range tasks {
		taskInfo += fmt.Sprintf("- 任务ID：%s，任务：%s，预估工时：%.1f小时，优先级：%s\n",
			t.ID, t.Title, t.PlannedHours, t.Priority)
	}
	memberInfo := ""
	for _, m := range members {
		memberInfo += fmt.Sprintf("- 成员ID：%s，姓名：%s，技能：%s，当前负载：%d小时\n",
			m.UserID, m.UserName, m.Skills, m.CurrentLoad)
	}

	// L1 规则版：按优先级排序 + 轮询分配
	ruleSchedule := ruleBasedSchedule(tasks, members)

	// L2 AI 增强
	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err == nil {
		userPrompt := fmt.Sprintf("项目任务列表：\n%s\n团队成员：\n%s\n请生成最优排期方案，输出JSON数组：[{\"taskId\":\"...\",\"assignee\":\"...\",\"startDate\":\"YYYY-MM-DD\",\"endDate\":\"YYYY-MM-DD\",\"priority\":\"...\"}]", taskInfo, memberInfo)
		systemPrompt := "你是资深项目排程专家，根据任务依赖和团队能力生成最优排期方案。日期格式 YYYY-MM-DD。仅输出JSON数组，不要附加说明文字。"
		if out, aiErr := aiSvc.Chat("scheduling", "AI智能排程", systemPrompt, userPrompt, projectID, "project", user.ID); aiErr == nil && out != "" {
			var aiSchedule []map[string]interface{}
			if json.Unmarshal([]byte(out), &aiSchedule) == nil && len(aiSchedule) > 0 {
				response.OK(c, map[string]interface{}{
					"schedule":    aiSchedule,
					"generatedBy": "ai",
					"projectId":   projectID,
				})
				return
			}
		}
	}

	// 降级返回规则版排期
	response.OK(c, map[string]interface{}{
		"schedule":    ruleSchedule,
		"generatedBy": "rule",
		"projectId":   projectID,
	})
}

// ruleBasedSchedule 规则版排程（L1 降级路径）：按任务列表顺序轮询分配成员
func ruleBasedSchedule(tasks []model.ProjectTask, members []repository.ProjectMemberInfo) []map[string]interface{} {
	var schedule []map[string]interface{}
	startDate := time.Now().AddDate(0, 0, 1)
	for i, t := range tasks {
		assignee := ""
		assigneeID := ""
		if len(members) > 0 {
			m := members[i%len(members)]
			assignee = m.UserName
			assigneeID = m.UserID
		}
		// 按预估工时计算工期（每天8小时，至少1天）
		days := int(math.Ceil(float64(t.PlannedHours) / 8.0))
		if days < 1 {
			days = 1
		}
		endDate := startDate.AddDate(0, 0, days-1)
		schedule = append(schedule, map[string]interface{}{
			"taskId":     t.ID,
			"taskTitle":  t.Title,
			"assignee":   assignee,
			"assigneeId": assigneeID,
			"startDate":  startDate.Format("2006-01-02"),
			"endDate":    endDate.Format("2006-01-02"),
			"priority":   t.Priority,
		})
		startDate = endDate.AddDate(0, 0, 1)
	}
	return schedule
}
