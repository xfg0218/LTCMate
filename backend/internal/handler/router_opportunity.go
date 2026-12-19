package handler

import "github.com/gin-gonic/gin"

// registerOpportunityRoutes 注册商机管理相关路由
// 包括：商机 CRUD/阶段、赢率、预测、BANT、评分、竞品、协作、阶段历史、关闭记录、
// 跟进、资源、需求、售前任务、工时、报价、成本、谈判、售前调研/方案/演示/POC/技术交流、
// 问卷/电子签/环境/脱敏、预测、评审、收入预测、查重/价值评估/作战地图/伙伴/佣金
func (h *Handler) registerOpportunityRoutes(auth *gin.RouterGroup) {
	auth.GET("/opportunities", h.PermMiddleware("opportunity:view"), h.GetOpportunities)
	auth.GET("/opportunities/:id", h.PermMiddleware("opportunity:view"), h.GetOpportunity)
	auth.POST("/opportunities", h.PermMiddleware("opportunity:edit"), h.CreateOpportunity)
	auth.PUT("/opportunities/:id", h.PermMiddleware("opportunity:edit"), h.UpdateOpportunity)
	auth.DELETE("/opportunities/:id", h.PermMiddleware("opportunity:edit"), h.DeleteOpportunity)
	auth.POST("/opportunities/:id/stage", h.PermMiddleware("opportunity:edit"), h.MoveOpportunityStage)
	auth.GET("/opportunity-stages", h.GetOpportunityStages)

	// ── 阶段 4：赢率引擎 / 预测 vs 目标 ──
	auth.GET("/opportunities/:id/win-rate", h.PermMiddleware("opportunity:view"), h.GetWinRateBreakdown)
	auth.POST("/opportunities/:id/win-rate/recalc", h.PermMiddleware("opportunity:edit"), h.RecalcWinRate)
	auth.GET("/forecasts-vs-targets", h.PermMiddleware("opportunity:view"), h.GetForecastVsTargets)

	// ── BANT Assessment ──
	auth.GET("/opportunities/:id/bant", h.PermMiddleware("opportunity:view"), h.GetBANTAssessment)
	auth.POST("/opportunities/:id/bant", h.PermMiddleware("opportunity:edit"), h.CreateBANTAssessment)
	auth.GET("/opportunities/:id/bant/history", h.PermMiddleware("opportunity:view"), h.GetBANTHistory)

	// ── Opportunity Scores ──
	auth.GET("/opportunities/:id/scores", h.PermMiddleware("opportunity:view"), h.GetOppScores)
	auth.POST("/opportunities/:id/scores", h.PermMiddleware("opportunity:edit"), h.CreateOppScore)

	// ── Competitors ──
	auth.GET("/opportunities/:id/competitors", h.PermMiddleware("opportunity:view"), h.GetCompetitors)
	auth.POST("/opportunities/:id/competitors", h.PermMiddleware("opportunity:edit"), h.CreateCompetitor)
	auth.PUT("/opportunities/:id/competitors/:cid", h.PermMiddleware("opportunity:edit"), h.UpdateCompetitor)
	auth.DELETE("/opportunities/:id/competitors/:cid", h.PermMiddleware("opportunity:edit"), h.DeleteCompetitor)

	// ── Collaboration ──
	auth.GET("/opportunities/:id/collaborators", h.PermMiddleware("opportunity:view"), h.GetCollaborators)
	auth.POST("/opportunities/:id/collaborators", h.PermMiddleware("opportunity:edit"), h.AddCollaborator)
	auth.DELETE("/opportunities/:id/collaborators/:uid", h.PermMiddleware("opportunity:edit"), h.RemoveCollaborator)

	// ── Stage History ──
	auth.GET("/opportunities/:id/stage-history", h.PermMiddleware("opportunity:view"), h.GetStageHistory)
	auth.POST("/opportunities/:id/stage-history", h.PermMiddleware("opportunity:edit"), h.CreateStageHistory)

	// ── Close Records ──
	auth.GET("/opportunities/:id/close-records", h.PermMiddleware("opportunity:view"), h.GetCloseRecords)
	auth.POST("/opportunities/:id/close-records", h.PermMiddleware("opportunity:edit"), h.CreateCloseRecord)

	// ── Opportunity FollowUps ──
	auth.GET("/opportunities/:id/followups", h.PermMiddleware("opportunity:view"), h.GetOppFollowUps)
	auth.POST("/opportunities/:id/followups", h.PermMiddleware("opportunity:edit"), h.CreateOppFollowUp)
	auth.PUT("/opportunities/:id/followups/:fid", h.PermMiddleware("opportunity:edit"), h.UpdateOppFollowUp)
	auth.DELETE("/opportunities/:id/followups/:fid", h.PermMiddleware("opportunity:edit"), h.DeleteOppFollowUp)

	// ── Resources ──
	auth.GET("/opportunities/:id/resources", h.PermMiddleware("opportunity:view"), h.GetOppResources)
	auth.POST("/opportunities/:id/resources", h.PermMiddleware("opportunity:edit"), h.CreateOppResource)
	auth.PUT("/opportunities/:id/resources/:rid", h.PermMiddleware("opportunity:edit"), h.UpdateOppResource)
	auth.DELETE("/opportunities/:id/resources/:rid", h.PermMiddleware("opportunity:edit"), h.DeleteOppResource)

	// ── Requirements ──
	auth.GET("/opportunities/:id/requirements", h.PermMiddleware("opportunity:view"), h.GetRequirements)
	auth.POST("/opportunities/:id/requirements", h.PermMiddleware("opportunity:edit"), h.CreateRequirement)
	auth.PUT("/opportunities/:id/requirements/:rid", h.PermMiddleware("opportunity:edit"), h.UpdateRequirement)
	auth.DELETE("/opportunities/:id/requirements/:rid", h.PermMiddleware("opportunity:edit"), h.DeleteRequirement)

	// ── Presales Tasks ──
	auth.GET("/opportunities/:id/presales-tasks", h.PermMiddleware("opportunity:view"), h.GetPresalesTasks)
	auth.POST("/opportunities/:id/presales-tasks", h.PermMiddleware("opportunity:edit"), h.CreatePresalesTask)
	auth.PUT("/opportunities/:id/presales-tasks/:tid", h.PermMiddleware("opportunity:edit"), h.UpdatePresalesTask)
	auth.DELETE("/opportunities/:id/presales-tasks/:tid", h.PermMiddleware("opportunity:edit"), h.DeletePresalesTask)

	// ── Work Hours ──
	auth.GET("/opportunities/:id/work-hours", h.PermMiddleware("opportunity:view"), h.GetWorkHours)
	auth.POST("/opportunities/:id/work-hours", h.PermMiddleware("opportunity:edit"), h.CreateWorkHour)
	auth.PUT("/opportunities/:id/work-hours/:wid", h.PermMiddleware("opportunity:edit"), h.UpdateWorkHour)
	auth.DELETE("/opportunities/:id/work-hours/:wid", h.PermMiddleware("opportunity:edit"), h.DeleteWorkHour)

	// ── Quotations ──
	auth.GET("/opportunities/:id/quotations", h.PermMiddleware("opportunity:view"), h.GetQuotations)
	auth.POST("/opportunities/:id/quotations", h.PermMiddleware("opportunity:edit"), h.CreateQuotation)
	auth.GET("/quotations", h.PermMiddleware("opportunity:view"), h.ListAllQuotations)
	auth.POST("/quotations", h.PermMiddleware("opportunity:edit"), h.CreateQuotation)
	auth.GET("/quotations/:id", h.PermMiddleware("opportunity:view"), h.GetQuotation)
	auth.PUT("/quotations/:id", h.PermMiddleware("opportunity:edit"), h.UpdateQuotation)
	auth.DELETE("/quotations/:id", h.PermMiddleware("opportunity:edit"), h.DeleteQuotation)
	auth.POST("/quotations/:id/status", h.PermMiddleware("opportunity:edit"), h.UpdateQuotationStatus)
	auth.GET("/quotations/:id/items", h.PermMiddleware("opportunity:view"), h.GetQuotationItems)
	auth.POST("/quotations/:id/items", h.PermMiddleware("opportunity:edit"), h.CreateQuotationItem)
	auth.PUT("/quotations/:id/items/:iid", h.PermMiddleware("opportunity:edit"), h.UpdateQuotationItem)
	auth.DELETE("/quotations/:id/items/:iid", h.PermMiddleware("opportunity:edit"), h.DeleteQuotationItem)
	auth.GET("/quotations/:id/versions", h.PermMiddleware("opportunity:view"), h.GetQuotationVersions)
	auth.POST("/quotations/:id/versions", h.PermMiddleware("opportunity:edit"), h.CreateQuotationVersion)
	// ── 阶段6补强：打印版/阅读轨迹/PPT/ROI（2026-08-10） ──
	auth.GET("/quotations/:id/pdf-html", h.PermMiddleware("opportunity:view"), h.GetQuotationPDFHTML)
	auth.GET("/quotations/:id/read-events", h.PermMiddleware("opportunity:view"), h.GetQuotationReadEvents)
	auth.POST("/quotations/:id/ppt-outline", h.PermMiddleware("opportunity:edit"), h.GenerateQuotationPPT)
	auth.GET("/quotations/:id/roi-calc", h.PermMiddleware("opportunity:view"), h.GetQuotationROICalc)
	auth.POST("/quotations/:id/roi-calc", h.PermMiddleware("opportunity:edit"), h.SaveQuotationROICalc)

	// ── Cost Estimations ──
	auth.GET("/opportunities/:id/costs", h.PermMiddleware("opportunity:view"), h.GetCostEstimations)
	auth.POST("/opportunities/:id/costs", h.PermMiddleware("opportunity:edit"), h.CreateCostEstimation)
	auth.PUT("/opportunities/:id/costs/:cid", h.PermMiddleware("opportunity:edit"), h.UpdateCostEstimation)
	auth.DELETE("/opportunities/:id/costs/:cid", h.PermMiddleware("opportunity:edit"), h.DeleteCostEstimation)

	// ── Negotiations ──
	auth.GET("/opportunities/:id/negotiations", h.PermMiddleware("opportunity:view"), h.GetNegotiations)
	auth.POST("/opportunities/:id/negotiations", h.PermMiddleware("opportunity:edit"), h.CreateNegotiation)
	auth.PUT("/opportunities/:id/negotiations/:nid", h.PermMiddleware("opportunity:edit"), h.UpdateNegotiation)
	auth.DELETE("/opportunities/:id/negotiations/:nid", h.PermMiddleware("opportunity:edit"), h.DeleteNegotiation)

	// ── 阶段五/六补强：售前调研/方案/演示/POC/技术交流 ──
	auth.GET("/presales-research-tasks", h.PermMiddleware("opportunity:view"), h.GetPresalesResearchTasks)
	auth.POST("/presales-research-tasks", h.PermMiddleware("opportunity:edit"), h.CreatePresalesResearchTask)
	auth.GET("/presales-research-tasks/:rtid", h.PermMiddleware("opportunity:view"), h.GetPresalesResearchTask)
	auth.PUT("/presales-research-tasks/:rtid", h.PermMiddleware("opportunity:edit"), h.UpdatePresalesResearchTask)
	auth.DELETE("/presales-research-tasks/:rtid", h.PermMiddleware("opportunity:edit"), h.DeletePresalesResearchTask)

	auth.GET("/presales-research-records", h.PermMiddleware("opportunity:view"), h.GetPresalesResearchRecords)
	auth.POST("/presales-research-records", h.PermMiddleware("opportunity:edit"), h.CreatePresalesResearchRecord)
	auth.PUT("/presales-research-records/:rrid", h.PermMiddleware("opportunity:edit"), h.UpdatePresalesResearchRecord)
	auth.DELETE("/presales-research-records/:rrid", h.PermMiddleware("opportunity:edit"), h.DeletePresalesResearchRecord)

	auth.GET("/solutions", h.PermMiddleware("opportunity:view"), h.GetSolutions)
	auth.POST("/solutions", h.PermMiddleware("opportunity:edit"), h.CreateSolution)
	auth.GET("/solutions/:sid", h.PermMiddleware("opportunity:view"), h.GetSolution)
	auth.PUT("/solutions/:sid", h.PermMiddleware("opportunity:edit"), h.UpdateSolution)
	auth.DELETE("/solutions/:sid", h.PermMiddleware("opportunity:edit"), h.DeleteSolution)
	auth.POST("/solutions/:sid/review", h.PermMiddleware("opportunity:edit"), h.ReviewSolution)
	auth.POST("/solutions/:sid/status", h.PermMiddleware("opportunity:edit"), h.SubmitSolution)

	auth.GET("/demos", h.PermMiddleware("opportunity:view"), h.GetDemos)
	auth.POST("/demos", h.PermMiddleware("opportunity:edit"), h.CreateDemo)
	auth.PUT("/demos/:did", h.PermMiddleware("opportunity:edit"), h.UpdateDemo)
	auth.DELETE("/demos/:did", h.PermMiddleware("opportunity:edit"), h.DeleteDemo)

	auth.GET("/poc-projects", h.PermMiddleware("opportunity:view"), h.GetPOCProjects)
	auth.POST("/poc-projects", h.PermMiddleware("opportunity:edit"), h.CreatePOCProject)
	auth.GET("/poc-projects/:pid", h.PermMiddleware("opportunity:view"), h.GetPOCProject)
	auth.PUT("/poc-projects/:pid", h.PermMiddleware("opportunity:edit"), h.UpdatePOCProject)
	auth.DELETE("/poc-projects/:pid", h.PermMiddleware("opportunity:edit"), h.DeletePOCProject)
	auth.POST("/poc-projects/:pid/confirm", h.PermMiddleware("opportunity:edit"), h.ConfirmPOC)
	auth.GET("/poc-projects/:pid/issues", h.PermMiddleware("opportunity:view"), h.GetPOCIssues)
	auth.POST("/poc-projects/:pid/issues", h.PermMiddleware("opportunity:edit"), h.CreatePOCIssue)
	auth.PUT("/poc-projects/:pid/issues/:iid", h.PermMiddleware("opportunity:edit"), h.UpdatePOCIssue)
	auth.DELETE("/poc-projects/:pid/issues/:iid", h.PermMiddleware("opportunity:edit"), h.DeletePOCIssue)

	auth.GET("/tech-exchanges", h.PermMiddleware("opportunity:view"), h.GetTechExchanges)
	auth.POST("/tech-exchanges", h.PermMiddleware("opportunity:edit"), h.CreateTechExchange)
	auth.PUT("/tech-exchanges/:teid", h.PermMiddleware("opportunity:edit"), h.UpdateTechExchange)
	auth.DELETE("/tech-exchanges/:teid", h.PermMiddleware("opportunity:edit"), h.DeleteTechExchange)

	auth.GET("/tech-questions", h.PermMiddleware("opportunity:view"), h.GetTechQuestions)
	auth.POST("/tech-questions", h.PermMiddleware("opportunity:edit"), h.CreateTechQuestion)
	auth.PUT("/tech-questions/:tqid", h.PermMiddleware("opportunity:edit"), h.UpdateTechQuestion)
	auth.DELETE("/tech-questions/:tqid", h.PermMiddleware("opportunity:edit"), h.DeleteTechQuestion)

	auth.POST("/opportunities/:id/requirements/baseline", h.PermMiddleware("opportunity:edit"), h.ConfirmRequirementsBaseline)
	auth.GET("/insights/presales-cost", h.PermMiddleware("opportunity:view"), h.GetPresalesCostSummary)

	// ── 阶段五补强：问卷/转写/电子签/环境/脱敏/PPT（2026-08-09） ──
	auth.GET("/opportunities/:id/surveys", h.PermMiddleware("opportunity:view"), h.GetSurveys)
	auth.POST("/opportunities/:id/surveys", h.PermMiddleware("opportunity:edit"), h.CreateSurvey)
	auth.PUT("/surveys/:sid", h.PermMiddleware("opportunity:edit"), h.UpdateSurvey)
	auth.DELETE("/surveys/:sid", h.PermMiddleware("opportunity:edit"), h.DeleteSurvey)
	auth.POST("/surveys/:sid/publish", h.PermMiddleware("opportunity:edit"), h.PublishSurvey)
	auth.GET("/surveys/:sid/responses", h.PermMiddleware("opportunity:view"), h.GetSurveyResponses)

	auth.POST("/presales-research-records/:rrid/transcribe", h.PermMiddleware("opportunity:edit"), h.TranscribeResearchRecord)

	auth.POST("/opportunities/:id/baseline-sign", h.PermMiddleware("opportunity:edit"), h.RequestBaselineSign)
	auth.GET("/sign-records", h.PermMiddleware("opportunity:view"), h.GetSignRecords)
	auth.POST("/sign-records/:sid/complete", h.PermMiddleware("opportunity:edit"), h.CompleteSignRecord)

	auth.POST("/demos/:did/deploy-env", h.PermMiddleware("opportunity:edit"), h.DeployDemoEnv)
	auth.POST("/demos/:did/recycle-env", h.PermMiddleware("opportunity:edit"), h.RecycleDemoEnv)
	auth.POST("/poc-projects/:pid/deploy-env", h.PermMiddleware("opportunity:edit"), h.DeployPOCEnv)
	auth.POST("/poc-projects/:pid/recycle-env", h.PermMiddleware("opportunity:edit"), h.RecyclePOCEnv)

	auth.GET("/opportunities/:id/masked-preview", h.PermMiddleware("opportunity:view"), h.GetMaskedPreview)
	auth.POST("/solutions/:sid/ppt-outline", h.PermMiddleware("opportunity:edit"), h.GenerateSolutionPPT)

	// ── Predictions ──
	auth.GET("/predictions", h.PermMiddleware("opportunity:view"), h.GetPredictions)
	auth.POST("/predictions", h.PermMiddleware("opportunity:edit"), h.CreatePrediction)
	// ── 商机评审会 ──
	auth.GET("/opportunity-reviews", h.PermMiddleware("opportunity:view"), h.GetOpportunityReviews)
	auth.GET("/opportunity-reviews/:id", h.PermMiddleware("opportunity:view"), h.GetOpportunityReview)
	auth.POST("/opportunity-reviews", h.PermMiddleware("opportunity:edit"), h.CreateOpportunityReview)
	auth.PUT("/opportunity-reviews/:id", h.PermMiddleware("opportunity:edit"), h.UpdateOpportunityReview)
	auth.DELETE("/opportunity-reviews/:id", h.PermMiddleware("opportunity:edit"), h.DeleteOpportunityReview)
	// ── 收入预测 ──
	auth.GET("/revenue-forecasts", h.PermMiddleware("opportunity:view"), h.GetRevenueForecasts)
	auth.POST("/revenue-forecasts", h.PermMiddleware("opportunity:edit"), h.SaveRevenueForecast)
	auth.POST("/revenue-forecasts/compute", h.PermMiddleware("opportunity:view"), h.ComputeRevenueForecast)
	auth.GET("/opportunity-analytics", h.PermMiddleware("opportunity:view"), h.GetOpportunityAnalytics)

	// ── 阶段四补强：查重(#94)/价值评估(#103)/任务(#111)/伙伴(#119)/作战地图(#121)/资源协调(#117/#118) ──
	auth.GET("/opportunities/check/duplicate", h.PermMiddleware("opportunity:view"), h.CheckOpportunityDuplicate)
	auth.POST("/opportunities/:id/value-assessment", h.PermMiddleware("opportunity:edit"), h.SaveOpportunityValueAssessment)
	auth.GET("/opportunities/:id/battle-map", h.PermMiddleware("opportunity:view"), h.GetBattleMap)
	auth.PUT("/opportunities/:id/battle-map", h.PermMiddleware("opportunity:edit"), h.UpdateBattleMap)
	auth.POST("/opportunities/:id/resources/:rid/assign", h.PermMiddleware("opportunity:edit"), h.AssignOppResource)
	auth.POST("/opportunities/:id/resources/:rid/release", h.PermMiddleware("opportunity:edit"), h.ReleaseOppResource)
	auth.GET("/action-tasks", h.PermMiddleware("opportunity:view"), h.GetActionTasks)
	auth.POST("/action-tasks", h.PermMiddleware("opportunity:edit"), h.CreateActionTask)
	auth.PUT("/action-tasks/:id", h.PermMiddleware("opportunity:edit"), h.UpdateActionTask)
	auth.POST("/action-tasks/:id/complete", h.PermMiddleware("opportunity:edit"), h.CompleteActionTask)
	auth.DELETE("/action-tasks/:id", h.PermMiddleware("opportunity:edit"), h.DeleteActionTask)
	auth.GET("/partners", h.PermMiddleware("opportunity:view"), h.GetPartners)
	auth.GET("/partners/:id", h.PermMiddleware("opportunity:view"), h.GetPartner)
	auth.POST("/partners", h.PermMiddleware("opportunity:edit"), h.CreatePartner)
	auth.PUT("/partners/:id", h.PermMiddleware("opportunity:edit"), h.UpdatePartner)
	auth.DELETE("/partners/:id", h.PermMiddleware("opportunity:edit"), h.DeletePartner)
	auth.GET("/partners/:id/commissions", h.PermMiddleware("opportunity:view"), h.GetPartnerCommissions)
	auth.POST("/partner-commissions/:id/pay", h.PermMiddleware("opportunity:edit"), h.MarkCommissionPaid)
}
