package handler

import "github.com/gin-gonic/gin"

// registerProjectRoutes 注册项目交付与售后客户成功相关路由
// 包括：项目 CRUD、里程碑、任务、交付物、风险/问题/变更/文档/验收/测试/Bug/部署/培训、
// 售后工单/SLA/变更请求/知识库/运维日志/事件报告、留存/续约/增购/交叉销售/钱包份额、
// 周报/月报/工作日报、会议/行动项/沟通、成本/EVM/质量/CCB/资源/技能、
// 模板/案例/经验教训/绩效/产品/AI/WBS/立项/导入/需求/测试增强/部署深化/结项/工时/采购、
// 项目空间/交付物移交/关键路径/交接/应急预案
func (h *Handler) registerProjectRoutes(auth *gin.RouterGroup) {
	// ── Phase 4: Project Delivery (项目交付) ──
	auth.GET("/projects", h.PermMiddleware("project:view"), h.GetProjects)
	// P2：里程碑批量端点（项目组合页性能修复，替代逐项目 N+1 请求）
	auth.GET("/project-milestones", h.PermMiddleware("project:view"), h.GetAllProjectMilestones)
	auth.GET("/projects/:id", h.PermMiddleware("project:view"), h.GetProject)
	auth.POST("/projects", h.PermMiddleware("project:edit"), h.CreateProject)
	auth.PUT("/projects/:id", h.PermMiddleware("project:edit"), h.UpdateProject)
	auth.DELETE("/projects/:id", h.PermMiddleware("project:edit"), h.DeleteProject)
	// Sprint3 L5：立项申请 → 立项审批流（#336/#341）；/initiation 为章程 CRUD，勿冲突
	auth.POST("/projects/:id/initiation-approval", h.PermMiddleware("project:edit"), h.SubmitProjectInitiationApproval)
	auth.GET("/projects/:id/members", h.PermMiddleware("project:view"), h.GetProjectMembers)
	auth.POST("/projects/:id/members", h.PermMiddleware("project:edit"), h.CreateProjectMember)
	auth.DELETE("/projects/:id/members/:mid", h.PermMiddleware("project:edit"), h.DeleteProjectMember)
	auth.GET("/projects/:id/milestones", h.PermMiddleware("project:view"), h.GetProjectMilestones)
	auth.POST("/projects/:id/milestones", h.PermMiddleware("project:edit"), h.CreateProjectMilestone)
	auth.PUT("/projects/:id/milestones/:mid", h.PermMiddleware("project:edit"), h.UpdateProjectMilestone)
	auth.DELETE("/projects/:id/milestones/:mid", h.PermMiddleware("project:edit"), h.DeleteProjectMilestone)
	auth.GET("/projects/:id/tasks", h.PermMiddleware("project:view"), h.GetProjectTasks)
	auth.POST("/projects/:id/tasks", h.PermMiddleware("project:edit"), h.CreateProjectTask)
	auth.PUT("/projects/:id/tasks/:tid", h.PermMiddleware("project:edit"), h.UpdateProjectTask)
	auth.DELETE("/projects/:id/tasks/:tid", h.PermMiddleware("project:edit"), h.DeleteProjectTask)
	auth.GET("/projects/:id/deliverables", h.PermMiddleware("project:view"), h.GetProjectDeliverables)
	auth.POST("/projects/:id/deliverables", h.PermMiddleware("project:edit"), h.CreateProjectDeliverable)
	auth.PUT("/projects/:id/deliverables/:did", h.PermMiddleware("project:edit"), h.UpdateProjectDeliverable)
	auth.DELETE("/projects/:id/deliverables/:did", h.PermMiddleware("project:edit"), h.DeleteProjectDeliverable)
	auth.GET("/projects/:id/risks", h.PermMiddleware("project:view"), h.GetProjectRisks)
	auth.POST("/projects/:id/risks", h.PermMiddleware("project:edit"), h.CreateProjectRisk)
	auth.PUT("/projects/:id/risks/:rid", h.PermMiddleware("project:edit"), h.UpdateProjectRisk)
	auth.DELETE("/projects/:id/risks/:rid", h.PermMiddleware("project:edit"), h.DeleteProjectRisk)
	auth.POST("/projects/:id/risks/:rid/escalate", h.PermMiddleware("project:edit"), h.EscalateRiskToIssue)
	auth.GET("/projects/:id/issues", h.PermMiddleware("project:view"), h.GetProjectIssues)
	auth.POST("/projects/:id/issues", h.PermMiddleware("project:edit"), h.CreateProjectIssue)
	auth.PUT("/projects/:id/issues/:iid", h.PermMiddleware("project:edit"), h.UpdateProjectIssue)
	auth.DELETE("/projects/:id/issues/:iid", h.PermMiddleware("project:edit"), h.DeleteProjectIssue)
	auth.GET("/projects/:id/issues/:iid/action-items", h.PermMiddleware("project:view"), h.GetIssueActionItems)
	auth.GET("/projects/:id/changes", h.PermMiddleware("project:view"), h.GetProjectChanges)
	auth.POST("/projects/:id/changes", h.PermMiddleware("project:edit"), h.CreateProjectChange)
	auth.PUT("/projects/:id/changes/:cid", h.PermMiddleware("project:edit"), h.UpdateProjectChange)
	auth.GET("/projects/:id/documents", h.PermMiddleware("project:view"), h.GetProjectDocuments)
	auth.POST("/projects/:id/documents", h.PermMiddleware("project:edit"), h.CreateProjectDocument)
	auth.PUT("/projects/:id/documents/:did", h.PermMiddleware("project:edit"), h.UpdateProjectDocument)
	auth.DELETE("/projects/:id/documents/:did", h.PermMiddleware("project:edit"), h.DeleteProjectDocument)
	auth.GET("/projects/:id/acceptances", h.PermMiddleware("project:view"), h.GetProjectAcceptances)
	auth.POST("/projects/:id/acceptances", h.PermMiddleware("project:edit"), h.CreateProjectAcceptance)
	auth.PUT("/projects/:id/acceptances/:aid", h.PermMiddleware("project:edit"), h.UpdateProjectAcceptance)
	auth.DELETE("/projects/:id/acceptances/:aid", h.PermMiddleware("project:edit"), h.DeleteProjectAcceptance)
	// 验收条件（PL2）
	auth.GET("/projects/:id/acceptances/:aid/conditions", h.PermMiddleware("project:view"), h.GetAcceptanceConditions)
	auth.POST("/projects/:id/acceptances/:aid/conditions", h.PermMiddleware("project:edit"), h.CreateAcceptanceCondition)
	auth.PUT("/projects/:id/acceptance-conditions/:cid", h.PermMiddleware("project:edit"), h.UpdateAcceptanceCondition)
	// PL4：验收 → 开票条件核对清单（只读，绝不触发开票/记账）
	auth.GET("/projects/:id/billing-conditions", h.PermMiddleware("project:view"), h.GetProjectBillingConditions)
	auth.GET("/projects/:id/test-cases", h.PermMiddleware("project:view"), h.GetTestCases)
	auth.POST("/projects/:id/test-cases", h.PermMiddleware("project:edit"), h.CreateTestCase)
	auth.PUT("/test-cases/:id", h.PermMiddleware("project:edit"), h.UpdateTestCase)
	auth.DELETE("/test-cases/:id", h.PermMiddleware("project:edit"), h.DeleteTestCase)
	auth.GET("/projects/:id/bugs", h.PermMiddleware("project:view"), h.GetBugs)
	auth.POST("/projects/:id/bugs", h.PermMiddleware("project:edit"), h.CreateBug)
	auth.PUT("/bugs/:id", h.PermMiddleware("project:edit"), h.UpdateBug)
	auth.DELETE("/bugs/:id", h.PermMiddleware("project:edit"), h.DeleteBug)
	auth.GET("/projects/:id/deployments", h.PermMiddleware("project:view"), h.GetDeploymentRecords)
	auth.POST("/projects/:id/deployments", h.PermMiddleware("project:edit"), h.CreateDeploymentRecord)
	auth.PUT("/deployments/:id", h.PermMiddleware("project:edit"), h.UpdateDeploymentRecord)
	auth.DELETE("/deployments/:id", h.PermMiddleware("project:edit"), h.DeleteDeploymentRecord)
	auth.GET("/projects/:id/training", h.PermMiddleware("project:view"), h.GetTrainingRecords)
	auth.POST("/projects/:id/training", h.PermMiddleware("project:edit"), h.CreateTrainingRecord)
	auth.PUT("/training/:id", h.PermMiddleware("project:edit"), h.UpdateTrainingRecord)
	auth.DELETE("/training/:id", h.PermMiddleware("project:edit"), h.DeleteTrainingRecord)

	// ── PL2 项目全周期治理：阶段门 / 整改行动项 / 基线 / 健康度 ──
	// 阶段门推进是项目主状态变更的唯一受控入口（UpdateProject 已禁止直写 status）
	auth.GET("/projects/:id/stage-gates", h.PermMiddleware("project:view"), h.GetProjectStageGates)
	auth.POST("/projects/:id/stage-gates/:gate/advance", h.PermMiddleware("project:edit"), h.AdvanceProjectStage)
	auth.GET("/projects/:id/gate-conditions", h.PermMiddleware("project:view"), h.GetProjectGateConditions)
	auth.POST("/projects/:id/gate-conditions", h.PermMiddleware("project:edit"), h.CreateGateCondition)
	auth.PUT("/gate-conditions/:cid", h.PermMiddleware("project:edit"), h.UpdateGateCondition)
	auth.GET("/my-gate-conditions", h.PermMiddleware("project:view"), h.GetMyGateConditions)
	auth.GET("/projects/:id/baselines", h.PermMiddleware("project:view"), h.GetProjectBaselines)
	auth.POST("/projects/:id/baselines", h.PermMiddleware("project:edit"), h.CreateProjectBaseline)
	auth.GET("/projects/:id/health-snapshots", h.PermMiddleware("project:view"), h.GetProjectHealthSnapshots)

	// ── PL2 项目模板体系（#115）：模板 CRUD / 子项 CRUD / 从模板实例化项目对象 ──
	// 设计依据 §5.2 #2：G1 通过后根据模板生成任务、里程碑和风险检查项，项目经理只调整例外。
	auth.GET("/project-templates", h.PermMiddleware("project:view"), h.GetProjectTemplates)
	auth.GET("/project-templates/:id", h.PermMiddleware("project:view"), h.GetProjectTemplate)
	auth.POST("/project-templates", h.PermMiddleware("project:edit"), h.CreateProjectTemplate)
	auth.PUT("/project-templates/:id", h.PermMiddleware("project:edit"), h.UpdateProjectTemplate)
	auth.DELETE("/project-templates/:id", h.PermMiddleware("project:edit"), h.DeleteProjectTemplate)
	// 模板子项：里程碑
	auth.POST("/project-templates/:id/milestones", h.PermMiddleware("project:edit"), h.CreateTemplateMilestone)
	auth.PUT("/template-milestones/:mid", h.PermMiddleware("project:edit"), h.UpdateTemplateMilestone)
	auth.DELETE("/template-milestones/:mid", h.PermMiddleware("project:edit"), h.DeleteTemplateMilestone)
	// 模板子项：任务
	auth.POST("/project-templates/:id/tasks", h.PermMiddleware("project:edit"), h.CreateTemplateTask)
	auth.PUT("/template-tasks/:tid", h.PermMiddleware("project:edit"), h.UpdateTemplateTask)
	auth.DELETE("/template-tasks/:tid", h.PermMiddleware("project:edit"), h.DeleteTemplateTask)
	// 模板子项：风险检查项
	auth.POST("/project-templates/:id/risk-checks", h.PermMiddleware("project:edit"), h.CreateTemplateRiskCheck)
	auth.PUT("/template-risk-checks/:rid", h.PermMiddleware("project:edit"), h.UpdateTemplateRiskCheck)
	auth.DELETE("/template-risk-checks/:rid", h.PermMiddleware("project:edit"), h.DeleteTemplateRiskCheck)
	// 实例化：从模板为项目生成里程碑/任务/风险（仅新增，不覆盖已有对象，不改项目主状态）
	auth.POST("/projects/:id/instantiate-template", h.PermMiddleware("project:edit"), h.InstantiateProjectTemplate)

	// ── Phase 5: Customer Success (售后客户成功) ──
	auth.GET("/customers/:id/support-tickets", h.PermMiddleware("customer:view"), h.GetSupportTickets)
	auth.GET("/customers/:id/support-tickets/similar", h.PermMiddleware("customer:view"), h.GetSimilarSupportTickets)
	auth.GET("/support-tickets/:id", h.PermMiddleware("customer:view"), h.GetSupportTicket)
	auth.POST("/customers/:id/support-tickets", h.PermMiddleware("customer:edit"), h.CreateSupportTicket)
	auth.PUT("/support-tickets/:id", h.PermMiddleware("customer:edit"), h.UpdateSupportTicket)
	auth.DELETE("/support-tickets/:id", h.PermMiddleware("customer:edit"), h.DeleteSupportTicket)
	auth.GET("/sla-configs", h.PermMiddleware("customer:view"), h.GetSLAConfigs)
	auth.POST("/sla-configs", h.PermMiddleware("customer:edit"), h.CreateSLAConfig)
	auth.PUT("/sla-configs/:id", h.PermMiddleware("customer:edit"), h.UpdateSLAConfig)
	auth.GET("/customers/:id/change-requests", h.PermMiddleware("customer:view"), h.GetChangeRequests)
	auth.POST("/customers/:id/change-requests", h.PermMiddleware("customer:edit"), h.CreateChangeRequest)
	auth.PUT("/change-requests/:id", h.PermMiddleware("customer:edit"), h.UpdateChangeRequest)
	auth.GET("/customers/:id/surveys", h.PermMiddleware("customer:view"), h.GetCustomerSurveys)
	auth.POST("/customers/:id/surveys", h.PermMiddleware("customer:edit"), h.CreateCustomerSurvey)
	auth.GET("/knowledge-base", h.PermMiddleware("customer:view"), h.GetKBArticles)
	auth.GET("/knowledge-base/:id", h.PermMiddleware("customer:view"), h.GetKBArticle)
	auth.POST("/knowledge-base", h.PermMiddleware("customer:edit"), h.CreateKBArticle)
	auth.PUT("/knowledge-base/:id", h.PermMiddleware("customer:edit"), h.UpdateKBArticle)
	auth.DELETE("/knowledge-base/:id", h.PermMiddleware("customer:edit"), h.DeleteKBArticle)
	auth.GET("/projects/:id/operation-logs", h.PermMiddleware("project:view"), h.GetOperationLogs)
	auth.POST("/projects/:id/operation-logs", h.PermMiddleware("project:edit"), h.CreateOperationLog)
	auth.PUT("/operation-logs/:id", h.PermMiddleware("project:edit"), h.UpdateOperationLog)
	auth.GET("/projects/:id/incident-reports", h.PermMiddleware("project:view"), h.GetIncidentReports)
	auth.POST("/projects/:id/incident-reports", h.PermMiddleware("project:edit"), h.CreateIncidentReport)
	auth.PUT("/incident-reports/:id", h.PermMiddleware("project:edit"), h.UpdateIncidentReport)

	// ── 增量5: 留存闭环（工单SLA/投诉专流/服务报告/改进/挽留/续约统计）──
	auth.GET("/support-tickets/stats", h.PermMiddleware("ticket:view"), h.GetTicketStats)
	auth.POST("/support-tickets/:id/respond", h.PermMiddleware("ticket:assign"), h.RespondSupportTicket)
	auth.POST("/support-tickets/:id/verify", h.VerifySupportTicket) // #27 报障人可自助验收，权限在 handler 内校验
	auth.GET("/complaints", h.PermMiddleware("ticket:view"), h.GetComplaintTickets)
	auth.GET("/service-reports", h.PermMiddleware("customer:view"), h.GetServiceReports)
	auth.GET("/service-reports/:id", h.PermMiddleware("customer:view"), h.GetServiceReport)
	auth.POST("/service-reports", h.PermMiddleware("customer:edit"), h.CreateServiceReport)
	auth.POST("/service-reports/generate", h.PermMiddleware("customer:edit"), h.GenerateServiceReport)
	auth.PUT("/service-reports/:id", h.PermMiddleware("customer:edit"), h.UpdateServiceReport)
	auth.DELETE("/service-reports/:id", h.PermMiddleware("customer:edit"), h.DeleteServiceReport)
	auth.GET("/service-improvement-plans", h.PermMiddleware("customer:view"), h.GetServiceImprovementPlans)
	auth.POST("/service-improvement-plans", h.PermMiddleware("customer:edit"), h.CreateServiceImprovementPlan)
	auth.PUT("/service-improvement-plans/:id", h.PermMiddleware("customer:edit"), h.UpdateServiceImprovementPlan)
	auth.DELETE("/service-improvement-plans/:id", h.PermMiddleware("customer:edit"), h.DeleteServiceImprovementPlan)
	auth.GET("/retention-plans", h.PermMiddleware("customer:view"), h.GetRetentionPlans)
	auth.POST("/retention-plans", h.PermMiddleware("customer:edit"), h.CreateRetentionPlan)
	auth.PUT("/retention-plans/:id", h.PermMiddleware("customer:edit"), h.UpdateRetentionPlan)
	auth.DELETE("/retention-plans/:id", h.PermMiddleware("customer:edit"), h.DeleteRetentionPlan)
	auth.GET("/renewal-alerts", h.PermMiddleware("customer:view"), h.GetRenewalAlerts)

	// ── Phase 6: Renewal & Expansion (续约增购) ──
	auth.GET("/renewal-opportunities", h.PermMiddleware("customer:view"), h.GetRenewalOpportunities)
	auth.GET("/renewal-opportunities/stats", h.PermMiddleware("customer:view"), h.GetRenewalStats)
	auth.GET("/renewal-opportunities/stats-trend", h.PermMiddleware("contract:view"), h.GetRenewalStatsTrend)
	auth.GET("/renewal-opportunities/stats-by-tier", h.PermMiddleware("contract:view"), h.GetRenewalStatsByTier)
	auth.GET("/renewal-opportunities/:id", h.PermMiddleware("customer:view"), h.GetRenewalOpportunity)
	auth.POST("/renewal-opportunities", h.PermMiddleware("customer:edit"), h.CreateRenewalOpportunity)
	auth.PUT("/renewal-opportunities/:id", h.PermMiddleware("customer:edit"), h.UpdateRenewalOpportunity)
	auth.DELETE("/renewal-opportunities/:id", h.PermMiddleware("customer:edit"), h.DeleteRenewalOpportunity)
	auth.GET("/renewal-opportunities/:id/records", h.PermMiddleware("customer:view"), h.GetRenewalRecords)
	auth.POST("/renewal-opportunities/:id/records", h.PermMiddleware("customer:edit"), h.CreateRenewalRecord)
	// Sprint4 L9：续约赢单 → 生成续约合同草稿（环回贯通）
	auth.POST("/renewal-opportunities/:id/close-won", h.PermMiddleware("customer:edit"), h.CloseRenewalWon)
	auth.GET("/upsell-opportunities", h.PermMiddleware("customer:view"), h.GetUpsellOpportunities)
	auth.POST("/upsell-opportunities", h.PermMiddleware("customer:edit"), h.CreateUpsellOpportunity)
	auth.PUT("/upsell-opportunities/:id", h.PermMiddleware("customer:edit"), h.UpdateUpsellOpportunity)
	auth.DELETE("/upsell-opportunities/:id", h.PermMiddleware("customer:edit"), h.DeleteUpsellOpportunity)
	auth.POST("/upsell-opportunities/:id/close-won", h.PermMiddleware("customer:edit"), h.CloseUpsellWon)
	auth.GET("/cross-sell-opportunities", h.PermMiddleware("customer:view"), h.GetCrossSellOpportunities)
	auth.POST("/cross-sell-opportunities", h.PermMiddleware("customer:edit"), h.CreateCrossSellOpportunity)
	auth.PUT("/cross-sell-opportunities/:id", h.PermMiddleware("customer:edit"), h.UpdateCrossSellOpportunity)
	auth.DELETE("/cross-sell-opportunities/:id", h.PermMiddleware("customer:edit"), h.DeleteCrossSellOpportunity)
	auth.GET("/customer-expansion-records", h.PermMiddleware("customer:view"), h.GetCustomerExpansionRecords)
	auth.POST("/customer-expansion-records", h.PermMiddleware("customer:edit"), h.CreateCustomerExpansionRecord)
	auth.PUT("/customer-expansion-records/:id", h.PermMiddleware("customer:edit"), h.UpdateCustomerExpansionRecord)
	auth.GET("/wallet-share-analyses", h.PermMiddleware("customer:view"), h.GetWalletShareAnalyses)
	auth.POST("/wallet-share-analyses", h.PermMiddleware("customer:edit"), h.CreateWalletShareAnalysis)
	auth.PUT("/wallet-share-analyses/:id", h.PermMiddleware("customer:edit"), h.UpdateWalletShareAnalysis)

	// ── 贯穿性管理实践：周报/月报 (PRAC-01/02) ──
	// 周报
	auth.GET("/projects/:id/weekly-reports", h.PermMiddleware("project:view"), h.GetWeeklyReports)
	auth.GET("/projects/:id/weekly-reports/auto", h.PermMiddleware("project:view"), h.AutoGenerateWeeklyReport)
	auth.GET("/weekly-reports/:reportId", h.PermMiddleware("project:view"), h.GetWeeklyReport)
	auth.POST("/projects/:id/weekly-reports", h.PermMiddleware("project:edit"), h.CreateWeeklyReport)
	auth.PUT("/weekly-reports/:reportId", h.PermMiddleware("project:edit"), h.UpdateWeeklyReport)
	auth.DELETE("/weekly-reports/:reportId", h.PermMiddleware("project:edit"), h.DeleteWeeklyReport)
	auth.POST("/weekly-reports/:reportId/submit", h.PermMiddleware("project:edit"), h.SubmitWeeklyReport)
	// 5 分钟周更新四问表（缺口 #3）：本周 find-or-draft + 幂等 upsert
	auth.GET("/projects/:id/weekly-update", h.PermMiddleware("project:view"), h.GetWeeklyUpdate)
	auth.PUT("/projects/:id/weekly-update", h.PermMiddleware("project:edit"), h.SaveWeeklyUpdate)
	// 工作日报/周报（销售/售前/交付/售后四角色，关联客户/商机/项目/工单）
	auth.GET("/work-reports", h.PermMiddleware("workbench:view"), h.ListWorkReports)
	auth.GET("/work-reports/summary", h.PermMiddleware("workbench:view"), h.WorkReportSummary)
	auth.GET("/work-reports/:id", h.PermMiddleware("workbench:view"), h.GetWorkReport)
	auth.POST("/work-reports", h.PermMiddleware("workbench:view"), h.CreateWorkReport)
	auth.PUT("/work-reports/:id", h.PermMiddleware("workbench:view"), h.UpdateWorkReport)
	auth.DELETE("/work-reports/:id", h.PermMiddleware("workbench:view"), h.DeleteWorkReport)
	auth.POST("/work-reports/:id/submit", h.PermMiddleware("workbench:view"), h.SubmitWorkReport)
	// 月报
	auth.GET("/projects/:id/monthly-reports", h.PermMiddleware("project:view"), h.GetMonthlyReports)
	auth.GET("/projects/:id/monthly-reports/auto", h.PermMiddleware("project:view"), h.AutoGenerateMonthlyReport)
	auth.GET("/monthly-reports/:reportId", h.PermMiddleware("project:view"), h.GetMonthlyReport)
	auth.POST("/projects/:id/monthly-reports", h.PermMiddleware("project:edit"), h.CreateMonthlyReport)
	auth.PUT("/monthly-reports/:reportId", h.PermMiddleware("project:edit"), h.UpdateMonthlyReport)
	auth.DELETE("/monthly-reports/:reportId", h.PermMiddleware("project:edit"), h.DeleteMonthlyReport)
	auth.POST("/monthly-reports/:reportId/submit", h.PermMiddleware("project:edit"), h.SubmitMonthlyReport)

	// ── 会议管理 (PRAC-04) ──
	auth.GET("/projects/:id/meetings", h.PermMiddleware("project:view"), h.GetMeetings)
	auth.GET("/meetings/:meetingId", h.PermMiddleware("project:view"), h.GetMeeting)
	auth.POST("/projects/:id/meetings", h.PermMiddleware("project:edit"), h.CreateMeeting)
	auth.PUT("/meetings/:meetingId", h.PermMiddleware("project:edit"), h.UpdateMeeting)
	auth.DELETE("/meetings/:meetingId", h.PermMiddleware("project:edit"), h.DeleteMeeting)

	// ── 行动项 (PRAC-04) ──
	auth.GET("/projects/:id/action-items", h.PermMiddleware("project:view"), h.GetActionItems)
	auth.POST("/projects/:id/action-items", h.PermMiddleware("project:edit"), h.CreateProjectActionItem)
	auth.GET("/meetings/:meetingId/action-items", h.PermMiddleware("project:view"), h.GetMeetingActionItems)
	auth.GET("/action-items/:itemId", h.PermMiddleware("project:view"), h.GetActionItem)
	auth.POST("/meetings/:meetingId/action-items", h.PermMiddleware("project:edit"), h.CreateActionItem)
	auth.PUT("/action-items/:itemId", h.PermMiddleware("project:edit"), h.UpdateActionItem)
	auth.DELETE("/action-items/:itemId", h.PermMiddleware("project:edit"), h.DeleteActionItem)
	auth.GET("/projects/:id/action-items/stats", h.PermMiddleware("project:view"), h.GetActionItemStats)

	// ── 沟通计划 (PRAC-11) ──
	auth.GET("/projects/:id/communication-plans", h.PermMiddleware("project:view"), h.GetCommunicationPlans)
	auth.GET("/communication-plans/:planId", h.PermMiddleware("project:view"), h.GetCommunicationPlan)
	auth.POST("/projects/:id/communication-plans", h.PermMiddleware("project:edit"), h.CreateCommunicationPlan)
	auth.PUT("/communication-plans/:planId", h.PermMiddleware("project:edit"), h.UpdateCommunicationPlan)
	auth.DELETE("/communication-plans/:planId", h.PermMiddleware("project:edit"), h.DeleteCommunicationPlan)

	// ── 沟通记录 (PRAC-11) ──
	auth.GET("/projects/:id/communication-records", h.PermMiddleware("project:view"), h.GetCommunicationRecords)
	auth.GET("/communication-records/:recordId", h.PermMiddleware("project:view"), h.GetCommunicationRecord)
	auth.POST("/projects/:id/communication-records", h.PermMiddleware("project:edit"), h.CreateCommunicationRecord)
	auth.PUT("/communication-records/:recordId", h.PermMiddleware("project:edit"), h.UpdateCommunicationRecord)
	auth.DELETE("/communication-records/:recordId", h.PermMiddleware("project:edit"), h.DeleteCommunicationRecord)

	// ── 成本管理 (PRAC-09)：仅保留 EVM 挣值分析（成本录入端点已下线，cost_entries 表仍供健康度/预警计算） ──
	auth.GET("/projects/:id/evm", h.PermMiddleware("project:view"), h.GetEVM)

	// ── 质量管理 (PRAC-08) ──
	auth.GET("/projects/:id/stage-gate-checks", h.PermMiddleware("project:view"), h.GetStageGateChecks)
	auth.GET("/stage-gate-checks/:checkId", h.PermMiddleware("project:view"), h.GetStageGateCheck)
	auth.POST("/projects/:id/stage-gate-checks", h.PermMiddleware("project:edit"), h.CreateStageGateCheck)
	auth.PUT("/stage-gate-checks/:checkId", h.PermMiddleware("project:edit"), h.UpdateStageGateCheck)
	auth.PUT("/stage-gate-checks/:checkId/qa-approve", h.PermMiddleware("project:edit"), h.QAApproveStageGateCheck)
	auth.PUT("/stage-gate-checks/:checkId/pm-approve", h.PermMiddleware("project:edit"), h.PMApproveStageGateCheck)
	auth.DELETE("/stage-gate-checks/:checkId", h.PermMiddleware("project:edit"), h.DeleteStageGateCheck)

	auth.GET("/projects/:id/quality-metrics", h.PermMiddleware("project:view"), h.GetQualityMetrics)
	auth.GET("/quality-metrics/:metricId", h.PermMiddleware("project:view"), h.GetQualityMetric)
	auth.POST("/projects/:id/quality-metrics", h.PermMiddleware("project:edit"), h.CreateQualityMetric)
	auth.PUT("/quality-metrics/:metricId", h.PermMiddleware("project:edit"), h.UpdateQualityMetric)
	auth.DELETE("/quality-metrics/:metricId", h.PermMiddleware("project:edit"), h.DeleteQualityMetric)

	// ── 变更管理增强(CCB) (PRAC-07) ──
	auth.GET("/changes/:changeId/impact-analysis", h.PermMiddleware("project:view"), h.GetChangeImpactAnalysis)
	auth.POST("/changes/:changeId/impact-analysis", h.PermMiddleware("project:edit"), h.CreateChangeImpactAnalysis)
	auth.PUT("/impact-analyses/:analysisId", h.PermMiddleware("project:edit"), h.UpdateChangeImpactAnalysis)
	auth.DELETE("/impact-analyses/:analysisId", h.PermMiddleware("project:edit"), h.DeleteChangeImpactAnalysis)

	auth.GET("/changes/:changeId/ccb-records", h.PermMiddleware("project:view"), h.GetCCBApprovalRecords)
	auth.GET("/ccb-records/:recordId", h.PermMiddleware("project:view"), h.GetCCBApprovalRecord)
	auth.POST("/changes/:changeId/ccb-records", h.PermMiddleware("project:edit"), h.CreateCCBApprovalRecord)
	auth.PUT("/ccb-records/:recordId", h.PermMiddleware("project:edit"), h.UpdateCCBApprovalRecord)
	auth.DELETE("/ccb-records/:recordId", h.PermMiddleware("project:edit"), h.DeleteCCBApprovalRecord)

	auth.GET("/changes/:changeId/implementation-tasks", h.PermMiddleware("project:view"), h.GetChangeImplementationTasks)
	auth.GET("/implementation-tasks/:taskId", h.PermMiddleware("project:view"), h.GetChangeImplementationTask)
	auth.POST("/changes/:changeId/implementation-tasks", h.PermMiddleware("project:edit"), h.CreateChangeImplementationTask)
	auth.PUT("/implementation-tasks/:taskId", h.PermMiddleware("project:edit"), h.UpdateChangeImplementationTask)
	auth.DELETE("/implementation-tasks/:taskId", h.PermMiddleware("project:edit"), h.DeleteChangeImplementationTask)

	// ── 模板管理 (PRAC-10) ──
	auth.GET("/document-templates", h.PermMiddleware("project:view"), h.GetDocumentTemplates)
	auth.GET("/document-templates/:templateId", h.PermMiddleware("project:view"), h.GetDocumentTemplate)
	auth.POST("/document-templates", h.PermMiddleware("project:edit"), h.CreateDocumentTemplate)
	auth.PUT("/document-templates/:templateId", h.PermMiddleware("project:edit"), h.UpdateDocumentTemplate)
	auth.DELETE("/document-templates/:templateId", h.PermMiddleware("project:edit"), h.DeleteDocumentTemplate)

	// ── 知识库增强 (PRAC-03) ──
	auth.GET("/case-studies", h.PermMiddleware("project:view"), h.GetCaseStudies)
	auth.GET("/case-studies/:caseId", h.PermMiddleware("project:view"), h.GetCaseStudy)
	auth.POST("/case-studies", h.PermMiddleware("project:edit"), h.CreateCaseStudy)
	auth.PUT("/case-studies/:caseId", h.PermMiddleware("project:edit"), h.UpdateCaseStudy)
	auth.DELETE("/case-studies/:caseId", h.PermMiddleware("project:edit"), h.DeleteCaseStudy)

	auth.GET("/projects/:id/lessons-learned", h.PermMiddleware("project:view"), h.GetLessonsLearned)
	auth.GET("/lessons-learned/:lessonId", h.PermMiddleware("project:view"), h.GetLessonsLearnedItem)
	auth.POST("/projects/:id/lessons-learned", h.PermMiddleware("project:edit"), h.CreateLessonsLearned)
	auth.PUT("/lessons-learned/:lessonId", h.PermMiddleware("project:edit"), h.UpdateLessonsLearned)
	auth.DELETE("/lessons-learned/:lessonId", h.PermMiddleware("project:edit"), h.DeleteLessonsLearned)

	// Product Catalog
	auth.GET("/products", h.PermMiddleware("project:view"), h.GetProducts)
	auth.GET("/products/:productId", h.PermMiddleware("project:view"), h.GetProduct)
	auth.POST("/products", h.PermMiddleware("project:edit"), h.CreateProduct)
	auth.PUT("/products/:productId", h.PermMiddleware("project:edit"), h.UpdateProduct)
	auth.DELETE("/products/:productId", h.PermMiddleware("project:edit"), h.DeleteProduct)

	// ── P1: AI 能力集成基础层 ──
	// AI 服务商配置与任务审计:仅管理员可访问(此前 project:view 会被 member/customer 角色持有,密钥外泄)
	auth.GET("/ai-providers", h.AdminMiddleware(), h.GetAIProviders)
	auth.GET("/ai-providers/:providerId", h.AdminMiddleware(), h.GetAIProvider)
	auth.POST("/ai-providers", h.AdminMiddleware(), h.CreateAIProvider)
	auth.PUT("/ai-providers/:providerId", h.AdminMiddleware(), h.UpdateAIProvider)
	auth.DELETE("/ai-providers/:providerId", h.AdminMiddleware(), h.DeleteAIProvider)
	auth.POST("/ai-providers/:providerId/test", h.AdminMiddleware(), h.TestAIProvider)
	auth.GET("/ai-tasks", h.AdminMiddleware(), h.GetAITasks)
	auth.GET("/ai-tasks/:taskId", h.AdminMiddleware(), h.GetAITask)
	auth.POST("/ai-tasks", h.AdminMiddleware(), h.CreateAITask)

	// ── P2: 项目管理核心增强 ──
	auth.GET("/projects/:id/wbs", h.PermMiddleware("project:view"), h.GetProjectWBS)
	auth.GET("/wbs/:wbsId", h.PermMiddleware("project:view"), h.GetWBSNode)
	auth.POST("/projects/:id/wbs", h.PermMiddleware("project:edit"), h.CreateWBSNode)
	auth.PUT("/wbs/:wbsId", h.PermMiddleware("project:edit"), h.UpdateWBSNode)
	auth.DELETE("/wbs/:wbsId", h.PermMiddleware("project:edit"), h.DeleteWBSNode)
	auth.GET("/projects/:id/task-dependencies", h.PermMiddleware("project:view"), h.GetTaskDependencies)
	auth.POST("/projects/:id/task-dependencies", h.PermMiddleware("project:edit"), h.CreateTaskDependency)
	auth.DELETE("/task-dependencies/:depId", h.PermMiddleware("project:edit"), h.DeleteTaskDependency)
	auth.GET("/projects/:id/initiation", h.PermMiddleware("project:view"), h.GetProjectInitiation)
	auth.POST("/projects/:id/initiation", h.PermMiddleware("project:edit"), h.CreateProjectInitiation)
	auth.PUT("/projects/:id/initiation", h.PermMiddleware("project:edit"), h.UpdateProjectInitiation)
	auth.POST("/projects/:id/initiation/submit", h.PermMiddleware("project:edit"), h.SubmitProjectInitiation)
	auth.POST("/projects/:id/initiation/approve", h.PermMiddleware("project:edit"), h.ApproveProjectInitiation)

	// ── 数据导入与演示数据 ──
	auth.GET("/import/templates/:type", h.AdminMiddleware(), h.GetImportTemplate)
	auth.POST("/import/preview", h.AdminMiddleware(), h.PreviewImport)
	auth.POST("/import/commit", h.AdminMiddleware(), h.CommitImport)
	auth.POST("/seed/demo", h.AdminMiddleware(), h.SeedDemoData)
}

// registerProjectPhase10Routes 注册阶段10/11增量项目路由（需求/测试/部署/结项/工时/采购/空间/交接/应急）
// 原始 handler.go 中这些路由位于 common 路由之后，此处独立拆分以保持注册顺序。
func (h *Handler) registerProjectPhase10Routes(auth *gin.RouterGroup) {
	// ── 阶段10 剩余：需求管理/测试增强/部署深化/结项/工时/采购 ──
	// 需求管理（#346-351）
	auth.GET("/projects/:id/project-requirements", h.PermMiddleware("project:view"), h.GetProjectRequirements)
	auth.GET("/project-requirements/:rid", h.PermMiddleware("project:view"), h.GetProjectRequirement)
	auth.POST("/projects/:id/project-requirements", h.PermMiddleware("project:edit"), h.CreateProjectRequirement)
	auth.PUT("/project-requirements/:rid", h.PermMiddleware("project:edit"), h.UpdateProjectRequirement)
	auth.DELETE("/project-requirements/:rid", h.PermMiddleware("project:edit"), h.DeleteProjectRequirement)
	auth.POST("/project-requirements/:rid/review", h.PermMiddleware("project:edit"), h.ReviewProjectRequirement)
	auth.POST("/projects/:id/project-requirements/baseline", h.PermMiddleware("project:edit"), h.BaselineProjectRequirements)
	auth.GET("/projects/:id/project-requirement-baselines", h.PermMiddleware("project:view"), h.GetProjectRequirementBaselines)
	auth.GET("/projects/:id/trace-matrix", h.PermMiddleware("project:view"), h.GetProjectTraceMatrix)
	auth.POST("/project-trace-links", h.PermMiddleware("project:edit"), h.CreateProjectTraceLink)
	auth.DELETE("/project-trace-links/:linkId", h.PermMiddleware("project:edit"), h.DeleteProjectTraceLink)
	// 测试增强（#363/#364/#370）
	auth.GET("/projects/:id/test-plans", h.PermMiddleware("project:view"), h.GetTestPlans)
	auth.POST("/projects/:id/test-plans", h.PermMiddleware("project:edit"), h.CreateTestPlan)
	auth.PUT("/test-plans/:tpId", h.PermMiddleware("project:edit"), h.UpdateTestPlan)
	auth.DELETE("/test-plans/:tpId", h.PermMiddleware("project:edit"), h.DeleteTestPlan)
	auth.GET("/projects/:id/test-environments", h.PermMiddleware("project:view"), h.GetTestEnvironments)
	auth.POST("/projects/:id/test-environments", h.PermMiddleware("project:edit"), h.CreateTestEnvironment)
	auth.PUT("/test-environments/:teId", h.PermMiddleware("project:edit"), h.UpdateTestEnvironment)
	auth.DELETE("/test-environments/:teId", h.PermMiddleware("project:edit"), h.DeleteTestEnvironment)
	auth.GET("/projects/:id/test-reports", h.PermMiddleware("project:view"), h.GetTestReports)
	auth.POST("/projects/:id/test-reports/generate", h.PermMiddleware("project:edit"), h.GenerateTestReport)
	// 部署深化（#377-380）
	auth.GET("/projects/:id/deploy-checklists", h.PermMiddleware("project:view"), h.GetDeployChecklists)
	auth.POST("/projects/:id/deploy-checklists", h.PermMiddleware("project:edit"), h.CreateDeployChecklist)
	auth.PUT("/deploy-checklists/:clId", h.PermMiddleware("project:edit"), h.UpdateDeployChecklist)
	auth.DELETE("/deploy-checklists/:clId", h.PermMiddleware("project:edit"), h.DeleteDeployChecklist)
	auth.GET("/projects/:id/rollback-plans", h.PermMiddleware("project:view"), h.GetRollbackPlans)
	auth.POST("/projects/:id/rollback-plans", h.PermMiddleware("project:edit"), h.CreateRollbackPlan)
	auth.PUT("/rollback-plans/:rpId", h.PermMiddleware("project:edit"), h.UpdateRollbackPlan)
	// 结项管理（#402）
	auth.GET("/projects/:id/closures", h.PermMiddleware("project:view"), h.GetProjectClosures)
	auth.POST("/projects/:id/closures", h.PermMiddleware("project:edit"), h.CreateProjectClosure)
	auth.PUT("/closures/:clId", h.PermMiddleware("project:edit"), h.UpdateProjectClosure)
	auth.POST("/closures/:clId/approve", h.PermMiddleware("project:edit"), h.ApproveProjectClosure)
	// 采购管理（#412）
	auth.GET("/projects/:id/procurements", h.PermMiddleware("project:view"), h.GetProcurements)
	auth.POST("/projects/:id/procurements", h.PermMiddleware("project:edit"), h.CreateProcurement)
	auth.PUT("/procurements/:pId", h.PermMiddleware("project:edit"), h.UpdateProcurement)
	auth.DELETE("/procurements/:pId", h.PermMiddleware("project:edit"), h.DeleteProcurement)

	// ── 阶段10 增量6：项目空间/交付物移交/关键路径 ──
	auth.GET("/projects/:id/project-space", h.PermMiddleware("project:view"), h.GetProjectSpace)
	auth.GET("/projects/:id/deliverable-transfers", h.PermMiddleware("project:view"), h.GetDeliverableTransfers)
	auth.POST("/projects/:id/deliverable-transfers", h.PermMiddleware("project:edit"), h.CreateDeliverableTransfer)
	auth.GET("/deliverable-transfers/:id", h.PermMiddleware("project:view"), h.GetDeliverableTransfer)
	auth.PUT("/deliverable-transfers/:id", h.PermMiddleware("project:edit"), h.UpdateDeliverableTransfer)
	auth.POST("/deliverable-transfers/:id/submit", h.PermMiddleware("project:edit"), h.SubmitDeliverableTransfer)
	auth.POST("/deliverable-transfers/:id/accept", h.PermMiddleware("project:edit"), h.AcceptDeliverableTransfer)
	auth.POST("/deliverable-transfers/:id/reject", h.PermMiddleware("project:edit"), h.RejectDeliverableTransfer)
	auth.GET("/deliverable-transfers/:id/items", h.PermMiddleware("project:view"), h.GetDeliverableTransferItems)
	auth.PUT("/deliverable-transfer-items/:id", h.PermMiddleware("project:edit"), h.UpdateDeliverableTransferItem)
	auth.POST("/projects/:id/compute-critical-path", h.PermMiddleware("project:edit"), h.ComputeCriticalPath)

	// ── 阶段11 剩余：项目交接/应急预案 ──
	auth.GET("/projects/:id/ops-handovers", h.PermMiddleware("project:view"), h.GetOpsHandovers)
	auth.POST("/projects/:id/ops-handovers", h.PermMiddleware("project:edit"), h.CreateOpsHandover)
	auth.PUT("/ops-handovers/:ohId", h.PermMiddleware("project:edit"), h.UpdateOpsHandover)
	auth.POST("/ops-handovers/:ohId/accept", h.PermMiddleware("project:edit"), h.AcceptOpsHandover)
	auth.GET("/ops-handovers/:ohId/items", h.PermMiddleware("project:view"), h.GetOpsHandoverItems)
	auth.PUT("/ops-handover-items/:itemId", h.PermMiddleware("project:edit"), h.UpdateOpsHandoverItem)
	auth.GET("/customers/:id/emergency-plans", h.PermMiddleware("customer:view"), h.GetOpsEmergencyPlans)
	auth.POST("/customers/:id/emergency-plans", h.PermMiddleware("customer:edit"), h.CreateOpsEmergencyPlan)
	auth.PUT("/emergency-plans/:epId", h.PermMiddleware("customer:edit"), h.UpdateOpsEmergencyPlan)
	auth.DELETE("/emergency-plans/:epId", h.PermMiddleware("customer:edit"), h.DeleteOpsEmergencyPlan)
}
