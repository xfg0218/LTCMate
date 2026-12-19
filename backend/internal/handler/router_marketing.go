package handler

import "github.com/gin-gonic/gin"

// registerMarketingRoutes 注册营销活动与自动化相关路由
// 包括：营销活动、营销自动化配置、线索评分规则、培育流程、消息网关、A/B测试、AI评分等
func (h *Handler) registerMarketingRoutes(auth *gin.RouterGroup) {
	// 增量4 获客线：营销自动化（WBS 模块2，线索获取 #1-32 / 线索培育 #33-50）
	// 营销活动（#4-6）
	auth.GET("/campaigns", h.PermMiddleware("lead:view"), h.GetCampaigns)
	auth.GET("/campaigns/channel-ledger", h.PermMiddleware("lead:view"), h.GetChannelLedger)
	auth.GET("/campaigns/:id", h.PermMiddleware("lead:view"), h.GetCampaign)
	auth.POST("/campaigns", h.PermMiddleware("lead:edit"), h.CreateCampaign)
	auth.PUT("/campaigns/:id", h.PermMiddleware("lead:edit"), h.UpdateCampaign)
	auth.DELETE("/campaigns/:id", h.PermMiddleware("lead:edit"), h.DeleteCampaign)
	auth.GET("/campaigns/:id/registrations", h.PermMiddleware("lead:view"), h.GetCampaignRegistrations)
	auth.POST("/campaigns/:id/registrations", h.PermMiddleware("lead:edit"), h.CreateCampaignRegistration)
	auth.PUT("/campaigns/:id/registrations/:rid", h.PermMiddleware("lead:edit"), h.UpdateCampaignRegistration)
	auth.DELETE("/campaigns/:id/registrations/:rid", h.PermMiddleware("lead:edit"), h.DeleteCampaignRegistration)
	auth.POST("/campaigns/:id/registrations/:rid/checkin", h.PermMiddleware("lead:edit"), h.CheckinCampaignRegistration)
	auth.POST("/campaigns/:id/import-leads", h.PermMiddleware("lead:edit"), h.ImportCampaignLeads)
	// 营销自动化配置与规则引擎（#22/#23/#24/#31/#33/#48/#49）
	auth.GET("/ma-config", h.PermMiddleware("lead:view"), h.GetMAConfig)
	auth.PUT("/ma-config", h.PermMiddleware("lead:edit"), h.UpdateMAConfig)
	auth.GET("/lead-score-rules", h.PermMiddleware("lead:view"), h.GetLeadScoreRules)
	auth.POST("/lead-score-rules", h.PermMiddleware("lead:edit"), h.CreateLeadScoreRule)
	auth.PUT("/lead-score-rules/:id", h.PermMiddleware("lead:edit"), h.UpdateLeadScoreRule)
	auth.DELETE("/lead-score-rules/:id", h.PermMiddleware("lead:edit"), h.DeleteLeadScoreRule)
	auth.POST("/leads/:id/rescore", h.PermMiddleware("lead:edit"), h.RescoreLead)
	auth.GET("/lead-assign-rules", h.PermMiddleware("lead:view"), h.GetLeadAssignRules)
	auth.POST("/lead-assign-rules", h.PermMiddleware("lead:edit"), h.CreateLeadAssignRule)
	auth.PUT("/lead-assign-rules/:id", h.PermMiddleware("lead:edit"), h.UpdateLeadAssignRule)
	auth.DELETE("/lead-assign-rules/:id", h.PermMiddleware("lead:edit"), h.DeleteLeadAssignRule)
	// 行为追踪与评分历史（#38/#39/#47）
	auth.GET("/leads/:id/behaviors", h.PermMiddleware("lead:view"), h.GetLeadBehaviors)
	auth.POST("/leads/:id/behaviors", h.PermMiddleware("lead:edit"), h.RecordLeadBehavior)
	auth.GET("/leads/:id/score-history", h.PermMiddleware("lead:view"), h.GetLeadScoreHistory)
	// MQL / BANT-SQL / 交接（#40-44）
	auth.POST("/leads/:id/mql/confirm", h.PermMiddleware("lead:edit"), h.ConfirmLeadMQL)
	auth.POST("/leads/:id/bant", h.PermMiddleware("lead:edit"), h.ConfirmLeadBANT)
	auth.GET("/lead-handoffs", h.PermMiddleware("lead:view"), h.GetLeadHandoffs)
	auth.POST("/leads/:id/handoff", h.PermMiddleware("lead:edit"), h.CreateLeadHandoff)
	auth.POST("/lead-handoffs/:id/accept", h.PermMiddleware("lead:edit"), h.AcceptLeadHandoff)
	auth.POST("/lead-handoffs/:id/return", h.PermMiddleware("lead:edit"), h.ReturnLeadHandoff)
	auth.POST("/lead-handoffs/:id/resolve", h.PermMiddleware("lead:edit"), h.ResolveLeadHandoff)
	// 培育流程引擎与分析（#32/#45/#46）
	auth.GET("/nurture-flows", h.PermMiddleware("lead:view"), h.GetNurtureFlows)
	auth.POST("/nurture-flows", h.PermMiddleware("lead:edit"), h.CreateNurtureFlow)
	auth.PUT("/nurture-flows/:id", h.PermMiddleware("lead:edit"), h.UpdateNurtureFlow)
	auth.DELETE("/nurture-flows/:id", h.PermMiddleware("lead:edit"), h.DeleteNurtureFlow)
	auth.POST("/nurture-flows/:id/enroll", h.PermMiddleware("lead:edit"), h.EnrollNurtureFlow)
	auth.GET("/nurture-executions", h.PermMiddleware("lead:view"), h.GetNurtureExecutions)
	auth.POST("/nurture-executions/:id/run", h.PermMiddleware("lead:edit"), h.RunNurtureExecution)
	auth.GET("/nurture-analytics", h.PermMiddleware("lead:view"), h.GetNurtureAnalytics)
	// 阶段 2 补强：培育内容库（#34）/ 冷池（#48）/ 打开模拟（#35）
	auth.GET("/nurture-contents", h.PermMiddleware("lead:view"), h.GetNurtureContents)
	auth.POST("/nurture-contents", h.PermMiddleware("lead:edit"), h.CreateNurtureContent)
	auth.PUT("/nurture-contents/:id", h.PermMiddleware("lead:edit"), h.UpdateNurtureContent)
	auth.DELETE("/nurture-contents/:id", h.PermMiddleware("lead:edit"), h.DeleteNurtureContent)
	auth.GET("/nurture-content-stats", h.PermMiddleware("lead:view"), h.GetNurtureContentStats)
	auth.GET("/cold-pool", h.PermMiddleware("lead:view"), h.GetColdPoolLeads)
	auth.POST("/cold-pool/:id/revive", h.PermMiddleware("lead:edit"), h.ReviveColdLead)
	auth.POST("/message-deliveries/simulate-opens", h.PermMiddleware("lead:edit"), h.SimulateDeliveryOpens)

	// ── 增量6: 获客闭环（消息网关/触达/A-B测试/活动ROI/AI-L3）──
	auth.GET("/campaigns/:id/roi", h.PermMiddleware("lead:view"), h.GetCampaignROI)
	auth.GET("/message-channels", h.PermMiddleware("lead:view"), h.GetMessageChannels)
	auth.PUT("/message-channels/:channel", h.PermMiddleware("lead:edit"), h.UpsertMessageChannel)
	auth.POST("/message-channels/:channel/test", h.PermMiddleware("lead:edit"), h.TestMessageChannel)
	auth.GET("/message-deliveries", h.PermMiddleware("lead:view"), h.GetMessageDeliveries)
	auth.GET("/message-deliveries/stats", h.PermMiddleware("lead:view"), h.GetDeliveryStats)
	auth.POST("/message-gateway/send", h.PermMiddleware("lead:edit"), h.ManualSendMessage)
	auth.GET("/ab-tests", h.PermMiddleware("lead:view"), h.GetABTests)
	auth.POST("/ab-tests", h.PermMiddleware("lead:edit"), h.CreateABTest)
	auth.PUT("/ab-tests/:id", h.PermMiddleware("lead:edit"), h.UpdateABTest)
	auth.DELETE("/ab-tests/:id", h.PermMiddleware("lead:edit"), h.DeleteABTest)
	auth.GET("/ab-tests/:id/stats", h.PermMiddleware("lead:view"), h.GetABTestStats)
	auth.POST("/ab-tests/:id/simulate-opens", h.PermMiddleware("lead:edit"), h.SimulateABTestOpens)
	auth.POST("/leads/:id/ai-score", h.PermMiddleware("lead:edit"), h.AILeadScore)
	auth.POST("/ai/nurture-content", h.PermMiddleware("lead:edit"), h.AINurtureContent)
}
