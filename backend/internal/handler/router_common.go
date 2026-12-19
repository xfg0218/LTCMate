package handler

import "github.com/gin-gonic/gin"

// registerCommonRoutes 注册跨域通用路由
// 包括：通知/偏好/模板/规则、销售目标与绩效、待办、活动、审批/流程/委托、洞察
func (h *Handler) registerCommonRoutes(auth *gin.RouterGroup) {
	// ── P3: 通知与消息系统 ──
	auth.GET("/notifications", h.GetNotifications)
	auth.GET("/notifications/unread-count", h.GetUnreadCount)
	auth.GET("/notifications/by-priority", h.GetNotificationsByPriority)
	auth.GET("/notifications/stats", h.GetNotificationStats)
	auth.GET("/notifications/:notifId", h.GetNotification)
	auth.POST("/notifications", h.PermMiddleware("project:edit"), h.CreateNotification)
	auth.PUT("/notifications/:notifId/read", h.MarkNotificationRead)
	auth.PUT("/notifications/read-all", h.MarkAllNotificationsRead)
	auth.DELETE("/notifications/:notifId", h.DeleteNotification)
	// 通知偏好
	auth.GET("/notification-preference", h.GetNotificationPreference)
	auth.PUT("/notification-preference", h.UpdateNotificationPreference)
	auth.GET("/notification-templates", h.PermMiddleware("project:view"), h.GetNotificationTemplates)
	auth.GET("/notification-templates/:tplId", h.PermMiddleware("project:view"), h.GetNotificationTemplate)
	auth.POST("/notification-templates", h.PermMiddleware("project:edit"), h.CreateNotificationTemplate)
	auth.PUT("/notification-templates/:tplId", h.PermMiddleware("project:edit"), h.UpdateNotificationTemplate)
	auth.DELETE("/notification-templates/:tplId", h.PermMiddleware("project:edit"), h.DeleteNotificationTemplate)
	auth.GET("/notification-rules", h.PermMiddleware("project:view"), h.GetNotificationRules)
	auth.GET("/notification-rules/:ruleId", h.PermMiddleware("project:view"), h.GetNotificationRule)
	auth.POST("/notification-rules", h.PermMiddleware("project:edit"), h.CreateNotificationRule)
	auth.PUT("/notification-rules/:ruleId", h.PermMiddleware("project:edit"), h.UpdateNotificationRule)
	auth.DELETE("/notification-rules/:ruleId", h.PermMiddleware("project:edit"), h.DeleteNotificationRule)

	// ── P4: 销售目标与绩效 ──
	auth.GET("/sales-targets", h.PermMiddleware("project:view"), h.GetSalesTargets)
	auth.GET("/sales-targets/:targetId", h.PermMiddleware("project:view"), h.GetSalesTarget)
	auth.POST("/sales-targets", h.PermMiddleware("project:edit"), h.CreateSalesTarget)
	auth.PUT("/sales-targets/:targetId", h.PermMiddleware("project:edit"), h.UpdateSalesTarget)
	auth.DELETE("/sales-targets/:targetId", h.PermMiddleware("project:edit"), h.DeleteSalesTarget)
	auth.GET("/sales-performances", h.PermMiddleware("project:view"), h.GetSalesPerformances)
	auth.GET("/sales-performances/:perfId", h.PermMiddleware("project:view"), h.GetSalesPerformance)
	auth.POST("/sales-performances", h.PermMiddleware("project:edit"), h.CreateSalesPerformance)
	auth.PUT("/sales-performances/:perfId", h.PermMiddleware("project:edit"), h.UpdateSalesPerformance)
	auth.DELETE("/sales-performances/:perfId", h.PermMiddleware("project:edit"), h.DeleteSalesPerformance)
	auth.GET("/sales-ranking", h.PermMiddleware("project:view"), h.GetSalesRanking)

	auth.GET("/todos", h.GetTodos)
	auth.POST("/todos", h.CreateTodo)
	auth.POST("/todos/:id/toggle", h.ToggleTodo)
	auth.GET("/activities", h.GetActivities)
	auth.GET("/approvals", h.GetApprovals)
	auth.POST("/approvals", h.CreateApproval)
	auth.DELETE("/approvals/:id", h.AdminMiddleware(), h.DeleteApproval)
	auth.POST("/approvals/:id/approve", h.ApproveApproval)
	auth.POST("/approvals/:id/reject", h.RejectApproval)
	auth.GET("/approvals/:id/steps", h.GetApprovalSteps)
	// 审批流程定义
	auth.GET("/approval-flows", h.GetApprovalFlows)
	auth.GET("/approval-flows/:id", h.GetApprovalFlow)
	auth.POST("/approval-flows", h.AdminMiddleware(), h.CreateApprovalFlow)
	auth.PUT("/approval-flows/:id", h.AdminMiddleware(), h.UpdateApprovalFlow)
	auth.DELETE("/approval-flows/:id", h.AdminMiddleware(), h.DeleteApprovalFlow)
	// 审批委托
	auth.GET("/approval-delegates", h.GetApprovalDelegates)
	auth.POST("/approval-delegates", h.CreateApprovalDelegate)
	auth.PUT("/approval-delegates/:id", h.UpdateApprovalDelegate)
	auth.DELETE("/approval-delegates/:id", h.DeleteApprovalDelegate)
	// 多级审批操作
	auth.POST("/approvals/:id/delegate", h.DelegateApproval)
	auth.POST("/approvals/:id/steps/:stepId/act", h.ActApprovalStep)
	auth.GET("/insights", h.PermMiddleware("insights:view"), h.GetInsights)
	auth.GET("/insights/channel-roi", h.PermMiddleware("insights:view"), h.GetChannelROI)
	auth.GET("/insights/presales-efficiency", h.PermMiddleware("insights:view"), h.GetPresalesEfficiency)
	auth.GET("/insights/competitor-quotes", h.PermMiddleware("insights:view"), h.GetCompetitorQuoteInsights)
}
