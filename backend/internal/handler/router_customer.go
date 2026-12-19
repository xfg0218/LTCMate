package handler

import "github.com/gin-gonic/gin"

// registerCustomerRoutes 注册客户管理相关路由
// 包括：生命周期/赢回、客户 CRUD、联系人、跟进、查重/合并、导入导出、画像/健康、拜访、关怀、
// 团队/CLV/分群/流失预警、附件、关键人、完善度、标签、竞争情报、行业树、高管互访、活动邀请、自动化规则
func (h *Handler) registerCustomerRoutes(auth *gin.RouterGroup) {
	// ── 增量6: 客户生命周期与赢回（RENEW-03 #486-492）──
	auth.GET("/lifecycle/stats", h.PermMiddleware("customer:view"), h.GetLifecycleStats)
	auth.GET("/nps/trend", h.PermMiddleware("customer:view"), h.GetNPSTrend)
	auth.GET("/customers/:id/nps-history", h.PermMiddleware("customer:view"), h.GetCustomerNPSHistory)
	auth.GET("/winback-plans", h.PermMiddleware("customer:view"), h.GetWinbackPlans)
	auth.POST("/winback-plans", h.PermMiddleware("customer:edit"), h.CreateWinbackPlan)
	auth.PUT("/winback-plans/:id", h.PermMiddleware("customer:edit"), h.UpdateWinbackPlan)
	auth.DELETE("/winback-plans/:id", h.PermMiddleware("customer:edit"), h.DeleteWinbackPlan)

	auth.GET("/customers", h.PermMiddleware("customer:view"), h.GetCustomers)
	auth.GET("/customers/:id", h.PermMiddleware("customer:view"), h.GetCustomer)
	auth.GET("/customers/:id/sensitive", h.PermMiddleware("customer:view"), h.RevealCustomerSensitive)
	auth.POST("/customers", h.PermMiddleware("customer:edit"), h.CreateCustomer)
	auth.PUT("/customers/:id", h.PermMiddleware("customer:edit"), h.UpdateCustomer)
	auth.DELETE("/customers/:id", h.PermMiddleware("customer:edit"), h.DeleteCustomer)

	auth.POST("/customers/:id/contacts", h.PermMiddleware("customer:edit"), h.CreateContact)
	auth.PUT("/customers/:id/contacts/:contactId", h.PermMiddleware("customer:edit"), h.UpdateContact)
	auth.DELETE("/customers/:id/contacts/:contactId", h.PermMiddleware("customer:edit"), h.DeleteContact)

	auth.POST("/customers/:id/followups", h.PermMiddleware("customer:edit"), h.CreateFollowUp)
	auth.PUT("/customers/:id/followups/:fuId", h.PermMiddleware("customer:edit"), h.UpdateFollowUp)

	// Customer dedup & merge
	auth.GET("/customers/check/duplicate", h.CheckCustomerDuplicate)
	auth.POST("/customers/merge", h.PermMiddleware("customer:edit"), h.MergeCustomers)
	// 客户导入导出（#56）
	auth.GET("/customers/export", h.PermMiddleware("customer:view"), h.ExportCustomers)
	auth.POST("/customers/import", h.PermMiddleware("customer:edit"), h.ImportCustomers)
	auth.DELETE("/customers/:id/followups/:fuId", h.PermMiddleware("customer:edit"), h.DeleteFollowUp)

	// Customer 360 portrait & health
	auth.GET("/customers/:id/portrait", h.PermMiddleware("customer:view"), h.GetCustomerPortrait)
	auth.POST("/customers/:id/recalc-health", h.PermMiddleware("customer:edit"), h.RecalcCustomerHealth)
	// 工商信息自动补全（L1 规则版，MVP v2 验收场景 1）
	auth.POST("/customers/:id/complete-registration", h.PermMiddleware("customer:edit"), h.CompleteCustomerRegistration)

	// Visit records
	auth.GET("/customers/:id/visits", h.PermMiddleware("customer:view"), h.GetVisitRecords)
	auth.POST("/customers/:id/visits", h.PermMiddleware("customer:edit"), h.CreateVisitRecord)
	auth.PUT("/customers/:id/visits/:vid", h.PermMiddleware("customer:edit"), h.UpdateVisitRecord)
	auth.DELETE("/customers/:id/visits/:vid", h.PermMiddleware("customer:edit"), h.DeleteVisitRecord)
	// Visit plans (拜访计划)
	auth.GET("/visit-plans", h.PermMiddleware("customer:view"), h.GetVisitPlans)
	auth.GET("/visit-plans/upcoming", h.PermMiddleware("customer:view"), h.GetUpcomingVisitPlans)
	auth.GET("/visit-plans/:id", h.PermMiddleware("customer:view"), h.GetVisitPlan)
	auth.POST("/visit-plans", h.PermMiddleware("customer:edit"), h.CreateVisitPlan)
	auth.PUT("/visit-plans/:id", h.PermMiddleware("customer:edit"), h.UpdateVisitPlan)
	auth.DELETE("/visit-plans/:id", h.PermMiddleware("customer:edit"), h.DeleteVisitPlan)
	auth.POST("/visit-plans/:id/approve", h.PermMiddleware("customer:edit"), h.ApproveVisitPlan)
	auth.POST("/visit-plans/:id/complete", h.PermMiddleware("customer:edit"), h.CompleteVisitPlan)
	// 客户关怀
	auth.GET("/customer-cares", h.PermMiddleware("customer:view"), h.GetCustomerCares)
	auth.GET("/customer-cares/upcoming", h.PermMiddleware("customer:view"), h.GetUpcomingCustomerCares)
	auth.GET("/customer-cares/:id", h.PermMiddleware("customer:view"), h.GetCustomerCare)
	auth.POST("/customer-cares", h.PermMiddleware("customer:edit"), h.CreateCustomerCare)
	auth.PUT("/customer-cares/:id", h.PermMiddleware("customer:edit"), h.UpdateCustomerCare)
	auth.DELETE("/customer-cares/:id", h.PermMiddleware("customer:edit"), h.DeleteCustomerCare)
	auth.POST("/customer-cares/:id/complete", h.PermMiddleware("customer:edit"), h.CompleteCustomerCare)

	// ── 阶段三补强：客户团队(#58)/价值CLV(#80)/分群(#82)/流失预警(#84) ──
	auth.GET("/customers/:id/team", h.PermMiddleware("customer:view"), h.GetCustomerTeam)
	auth.POST("/customers/:id/team", h.PermMiddleware("customer:edit"), h.AddCustomerTeamMember)
	auth.DELETE("/customers/:id/team/:mid", h.PermMiddleware("customer:edit"), h.RemoveCustomerTeamMember)
	auth.GET("/customers/:id/value", h.PermMiddleware("customer:view"), h.GetCustomerValue)
	auth.POST("/customers/:id/refresh-churn", h.PermMiddleware("customer:edit"), h.RefreshCustomerChurn)
	// 注意：以下两条不能挂在 /customers/* 下（与 /customers/:id 通配冲突）
	auth.GET("/customer-value-ranking", h.PermMiddleware("customer:view"), h.GetCustomerValueRanking)
	auth.GET("/customer-churn-alerts", h.PermMiddleware("customer:view"), h.GetCustomerChurnAlerts)
	auth.GET("/customer-segments", h.PermMiddleware("customer:view"), h.GetCustomerSegments)
	auth.GET("/customer-segments/:id/members", h.PermMiddleware("customer:view"), h.GetSegmentMembers)
	auth.POST("/customer-segments", h.PermMiddleware("customer:edit"), h.CreateCustomerSegment)
	auth.PUT("/customer-segments/:id", h.PermMiddleware("customer:edit"), h.UpdateCustomerSegment)
	auth.DELETE("/customer-segments/:id", h.PermMiddleware("customer:edit"), h.DeleteCustomerSegment)

	// ── 阶段3 补强：附件/合并/关键人/完善度/情报/行业树/标签/互访/邀请/自动化 ──
	auth.POST("/attachments/upload", h.PermMiddleware("customer:edit"), h.UploadAttachment)
	auth.GET("/attachments", h.PermMiddleware("customer:view"), h.ListAttachments)
	auth.GET("/attachments/:id/download", h.PermMiddleware("customer:view"), h.DownloadAttachment)
	auth.DELETE("/attachments/:id", h.PermMiddleware("customer:edit"), h.DeleteAttachment)

	auth.POST("/customers/:id/merge", h.PermMiddleware("customer:edit"), h.MergeCustomerInto)
	auth.GET("/customers/:id/key-contacts", h.PermMiddleware("customer:view"), h.GetKeyContactCoverage)
	auth.POST("/customers/:id/contacts/:contactId/toggle-role", h.PermMiddleware("customer:edit"), h.ToggleContactRole)
	auth.GET("/customers/:id/contact-change-logs", h.PermMiddleware("customer:view"), h.GetContactChangeLogs)
	auth.GET("/customers/:id/completeness", h.PermMiddleware("customer:view"), h.GetCustomerCompleteness)
	auth.POST("/customers/:id/tags", h.PermMiddleware("customer:edit"), h.ApplyCustomerTags)

	auth.GET("/competitor-intels", h.PermMiddleware("lead:view"), h.GetCompetitorIntels)
	auth.POST("/competitor-intels", h.PermMiddleware("lead:edit"), h.CreateCompetitorIntel)
	auth.PUT("/competitor-intels/:id", h.PermMiddleware("lead:edit"), h.UpdateCompetitorIntel)
	auth.DELETE("/competitor-intels/:id", h.PermMiddleware("lead:edit"), h.DeleteCompetitorIntel)
	auth.GET("/competitor-win-loss", h.PermMiddleware("lead:view"), h.GetCompetitorWinLoss)

	auth.GET("/industry-tree", h.PermMiddleware("customer:view"), h.GetIndustryTree)
	auth.POST("/industry-tree", h.PermMiddleware("customer:edit"), h.CreateIndustryNode)
	auth.PUT("/industry-tree/:id", h.PermMiddleware("customer:edit"), h.UpdateIndustryNode)
	auth.DELETE("/industry-tree/:id", h.PermMiddleware("customer:edit"), h.DeleteIndustryNode)

	auth.GET("/tags", h.PermMiddleware("customer:view"), h.GetTags)
	auth.POST("/tags", h.PermMiddleware("customer:edit"), h.CreateTag)
	auth.PUT("/tags/:id", h.PermMiddleware("customer:edit"), h.UpdateTag)
	auth.DELETE("/tags/:id", h.PermMiddleware("customer:edit"), h.DeleteTag)

	auth.GET("/executive-visits", h.PermMiddleware("customer:view"), h.GetExecutiveVisits)
	auth.POST("/executive-visits", h.PermMiddleware("customer:edit"), h.CreateExecutiveVisit)
	auth.PUT("/executive-visits/:id", h.PermMiddleware("customer:edit"), h.UpdateExecutiveVisit)
	auth.DELETE("/executive-visits/:id", h.PermMiddleware("customer:edit"), h.DeleteExecutiveVisit)

	auth.GET("/event-invitations", h.PermMiddleware("customer:view"), h.GetEventInvitations)
	auth.POST("/event-invitations", h.PermMiddleware("customer:edit"), h.CreateEventInvitation)
	auth.PUT("/event-invitations/:id", h.PermMiddleware("customer:edit"), h.UpdateEventInvitation)
	auth.DELETE("/event-invitations/:id", h.PermMiddleware("customer:edit"), h.DeleteEventInvitation)

	auth.GET("/automation-rules", h.PermMiddleware("customer:view"), h.GetAutomationRules)
	auth.POST("/automation-rules", h.PermMiddleware("customer:edit"), h.CreateAutomationRule)
	auth.PUT("/automation-rules/:id", h.PermMiddleware("customer:edit"), h.UpdateAutomationRule)
	auth.DELETE("/automation-rules/:id", h.PermMiddleware("customer:edit"), h.DeleteAutomationRule)
	auth.GET("/automation-rule-logs", h.PermMiddleware("customer:view"), h.GetAutomationRuleLogs)
	auth.POST("/automation-rules/run", h.PermMiddleware("customer:edit"), h.RunAutomationNow)
}
