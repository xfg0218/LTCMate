package handler

import "github.com/gin-gonic/gin"

// registerLeadRoutes 注册线索获取相关路由
// 包括：线索来源/阶段、线索池、查重、名录、外呼、EDM、内容营销、竞品、SEO、落地页、社媒、招投标监控、伙伴转介绍、线索 CRUD、分配/池、跟进、转化、验证/清理/补全
func (h *Handler) registerLeadRoutes(auth *gin.RouterGroup) {
	// Lead routes
	auth.GET("/lead-sources", h.GetLeadSources)
	auth.GET("/lead-stages", h.GetLeadStages)
	auth.GET("/lead-pool", h.PermMiddleware("lead:view"), h.GetPoolLeads)
	auth.GET("/leads/check/duplicate", h.CheckLeadDuplicate)
	auth.GET("/leads/check/fuzzy-duplicate", h.FuzzyCheckLeadDuplicate)
	auth.GET("/leads/dedupe-scan", h.PermMiddleware("lead:view"), h.ScanLeadDuplicates)
	auth.POST("/leads/:id/merge", h.PermMiddleware("lead:edit"), h.MergeLeads)
	// 转介绍与伙伴推荐奖励（#8/#7）
	auth.GET("/referral-stats", h.PermMiddleware("lead:view"), h.GetReferralStats)
	auth.GET("/referral-rewards", h.PermMiddleware("lead:view"), h.GetReferralRewards)
	auth.PUT("/referral-rewards/:id", h.PermMiddleware("lead:edit"), h.UpdateReferralReward)
	// 名录管理（#9/#14）
	auth.GET("/resource-directories", h.PermMiddleware("lead:view"), h.GetDirectories)
	auth.POST("/resource-directories", h.PermMiddleware("lead:edit"), h.CreateDirectory)
	auth.PUT("/resource-directories/:id", h.PermMiddleware("lead:edit"), h.UpdateDirectory)
	auth.DELETE("/resource-directories/:id", h.PermMiddleware("lead:edit"), h.DeleteDirectory)
	auth.GET("/resource-directories/:id/entries", h.PermMiddleware("lead:view"), h.GetDirectoryEntries)
	auth.POST("/resource-directories/:id/entries", h.PermMiddleware("lead:edit"), h.CreateDirectoryEntry)
	auth.POST("/resource-directories/:id/entries/import", h.PermMiddleware("lead:edit"), h.BatchImportDirectoryEntries)
	auth.PUT("/directory-entries/:id", h.PermMiddleware("lead:edit"), h.UpdateDirectoryEntry)
	auth.DELETE("/directory-entries/:id", h.PermMiddleware("lead:edit"), h.DeleteDirectoryEntry)
	auth.POST("/directory-entries/:id/to-lead", h.PermMiddleware("lead:edit"), h.ConvertDirectoryEntryToLead)
	// 外呼管理（#11）
	auth.GET("/outbound-tasks", h.PermMiddleware("lead:view"), h.GetOutboundTasks)
	auth.POST("/outbound-tasks", h.PermMiddleware("lead:edit"), h.CreateOutboundTask)
	auth.PUT("/outbound-tasks/:id", h.PermMiddleware("lead:edit"), h.UpdateOutboundTask)
	auth.DELETE("/outbound-tasks/:id", h.PermMiddleware("lead:edit"), h.DeleteOutboundTask)
	auth.GET("/outbound-scripts", h.PermMiddleware("lead:view"), h.GetOutboundScripts)
	auth.POST("/outbound-scripts", h.PermMiddleware("lead:edit"), h.CreateOutboundScript)
	auth.PUT("/outbound-scripts/:id", h.PermMiddleware("lead:edit"), h.UpdateOutboundScript)
	auth.DELETE("/outbound-scripts/:id", h.PermMiddleware("lead:edit"), h.DeleteOutboundScript)
	auth.GET("/call-records", h.PermMiddleware("lead:view"), h.GetCallRecords)
	auth.POST("/call-records", h.PermMiddleware("lead:edit"), h.CreateCallRecord)
	auth.DELETE("/call-records/:id", h.PermMiddleware("lead:edit"), h.DeleteCallRecord)
	auth.GET("/outbound-stats", h.PermMiddleware("lead:view"), h.GetOutboundStats)
	// EDM 邮件营销（#12）
	auth.GET("/email-templates", h.PermMiddleware("lead:view"), h.GetEmailTemplates)
	auth.POST("/email-templates", h.PermMiddleware("lead:edit"), h.CreateEmailTemplate)
	auth.PUT("/email-templates/:id", h.PermMiddleware("lead:edit"), h.UpdateEmailTemplate)
	auth.DELETE("/email-templates/:id", h.PermMiddleware("lead:edit"), h.DeleteEmailTemplate)
	auth.GET("/edm-campaigns", h.PermMiddleware("lead:view"), h.GetEdmCampaigns)
	auth.POST("/edm-campaigns", h.PermMiddleware("lead:edit"), h.CreateEdmCampaign)
	auth.PUT("/edm-campaigns/:id", h.PermMiddleware("lead:edit"), h.UpdateEdmCampaign)
	auth.DELETE("/edm-campaigns/:id", h.PermMiddleware("lead:edit"), h.DeleteEdmCampaign)
	auth.POST("/edm-campaigns/:id/send", h.PermMiddleware("lead:edit"), h.SendEdmCampaign)
	auth.GET("/edm-campaigns/:id/deliveries", h.PermMiddleware("lead:view"), h.GetEdmCampaignDeliveries)
	auth.POST("/edm-campaigns/:id/simulate-opens", h.PermMiddleware("lead:edit"), h.SimulateEdmOpens)
	auth.GET("/unsubscribes", h.PermMiddleware("lead:view"), h.GetUnsubscribes)
	auth.POST("/unsubscribes", h.PermMiddleware("lead:edit"), h.CreateUnsubscribe)
	auth.DELETE("/unsubscribes/:id", h.PermMiddleware("lead:edit"), h.DeleteUnsubscribe)
	// 内容营销（#2）
	auth.GET("/content-assets", h.PermMiddleware("lead:view"), h.GetContentAssets)
	auth.POST("/content-assets", h.PermMiddleware("lead:edit"), h.CreateContentAsset)
	auth.PUT("/content-assets/:id", h.PermMiddleware("lead:edit"), h.UpdateContentAsset)
	auth.DELETE("/content-assets/:id", h.PermMiddleware("lead:edit"), h.DeleteContentAsset)
	auth.GET("/content-assets/:id/downloads", h.PermMiddleware("lead:view"), h.GetContentDownloads)
	auth.POST("/content-assets/:id/download", h.PermMiddleware("lead:edit"), h.CreateContentDownload)
	auth.GET("/content-stats", h.PermMiddleware("lead:view"), h.GetContentStats)
	// 竞品客户挖掘（#13）
	auth.GET("/competitor-profiles", h.PermMiddleware("lead:view"), h.GetCompetitorProfiles)
	auth.POST("/competitor-profiles", h.PermMiddleware("lead:edit"), h.CreateCompetitorProfile)
	auth.PUT("/competitor-profiles/:id", h.PermMiddleware("lead:edit"), h.UpdateCompetitorProfile)
	auth.DELETE("/competitor-profiles/:id", h.PermMiddleware("lead:edit"), h.DeleteCompetitorProfile)
	auth.GET("/competitor-customers", h.PermMiddleware("lead:view"), h.GetCompetitorCustomers)
	auth.POST("/competitor-customers", h.PermMiddleware("lead:edit"), h.CreateCompetitorCustomer)
	auth.PUT("/competitor-customers/:id", h.PermMiddleware("lead:edit"), h.UpdateCompetitorCustomer)
	auth.DELETE("/competitor-customers/:id", h.PermMiddleware("lead:edit"), h.DeleteCompetitorCustomer)
	auth.GET("/competitor-reaches", h.PermMiddleware("lead:view"), h.GetCompetitorReaches)
	auth.POST("/competitor-reaches", h.PermMiddleware("lead:edit"), h.CreateCompetitorReach)
	auth.POST("/competitor-customers/:id/to-lead", h.PermMiddleware("lead:edit"), h.ConvertCompetitorCustomerToLead)
	// SEO/SEM 关键词台账（#3）
	auth.GET("/seo-keywords", h.PermMiddleware("lead:view"), h.GetSeoKeywords)
	auth.POST("/seo-keywords", h.PermMiddleware("lead:edit"), h.CreateSeoKeyword)
	auth.PUT("/seo-keywords/:id", h.PermMiddleware("lead:edit"), h.UpdateSeoKeyword)
	auth.DELETE("/seo-keywords/:id", h.PermMiddleware("lead:edit"), h.DeleteSeoKeyword)
	auth.GET("/keyword-stats", h.PermMiddleware("lead:view"), h.GetKeywordStats)
	// 广告落地页（#1）
	auth.GET("/landing-pages", h.PermMiddleware("lead:view"), h.GetLandingPages)
	auth.POST("/landing-pages", h.PermMiddleware("lead:edit"), h.CreateLandingPage)
	auth.PUT("/landing-pages/:id", h.PermMiddleware("lead:edit"), h.UpdateLandingPage)
	auth.DELETE("/landing-pages/:id", h.PermMiddleware("lead:edit"), h.DeleteLandingPage)
	auth.GET("/landing-pages/:id/submissions", h.PermMiddleware("lead:view"), h.GetLandingSubmissions)
	auth.POST("/landing-pages/:id/submit", h.PermMiddleware("lead:edit"), h.CreateLandingSubmission)
	// 社媒发布台账（#10）
	auth.GET("/social-posts", h.PermMiddleware("lead:view"), h.GetSocialPosts)
	auth.POST("/social-posts", h.PermMiddleware("lead:edit"), h.CreateSocialPost)
	auth.PUT("/social-posts/:id", h.PermMiddleware("lead:edit"), h.UpdateSocialPost)
	auth.DELETE("/social-posts/:id", h.PermMiddleware("lead:edit"), h.DeleteSocialPost)
	auth.GET("/social-stats", h.PermMiddleware("lead:view"), h.GetSocialStats)
	// 招投标监控 L1（#15）
	auth.GET("/bid-sources", h.PermMiddleware("lead:view"), h.GetBidSources)
	auth.POST("/bid-sources", h.PermMiddleware("lead:edit"), h.CreateBidSource)
	auth.PUT("/bid-sources/:id", h.PermMiddleware("lead:edit"), h.UpdateBidSource)
	auth.DELETE("/bid-sources/:id", h.PermMiddleware("lead:edit"), h.DeleteBidSource)
	auth.GET("/bid-monitor-results", h.PermMiddleware("lead:view"), h.GetBidMonitorResults)
	auth.POST("/bid-monitor-results", h.PermMiddleware("lead:edit"), h.CreateBidMonitorResult)
	auth.PUT("/bid-monitor-results/:id", h.PermMiddleware("lead:edit"), h.UpdateBidMonitorResult)
	auth.DELETE("/bid-monitor-results/:id", h.PermMiddleware("lead:edit"), h.DeleteBidMonitorResult)
	auth.POST("/bid-monitor-results/:id/convert", h.PermMiddleware("lead:edit"), h.ConvertBidMonitorResult)
	// 伙伴转介绍台账（#7）
	auth.GET("/partner-referral-ledger", h.PermMiddleware("lead:view"), h.GetPartnerReferralLedger)
	auth.GET("/leads", h.PermMiddleware("lead:view"), h.GetLeads)
	auth.GET("/leads/:id", h.PermMiddleware("lead:view"), h.GetLead)
	auth.POST("/leads", h.PermMiddleware("lead:edit"), h.CreateLead)
	auth.PUT("/leads/:id", h.PermMiddleware("lead:edit"), h.UpdateLead)
	auth.DELETE("/leads/:id", h.PermMiddleware("lead:edit"), h.DeleteLead)

	// Lead assignment & pool
	auth.POST("/leads/:id/assign", h.PermMiddleware("lead:edit"), h.AssignLead)
	auth.POST("/leads/:id/claim", h.PermMiddleware("lead:edit"), h.ClaimLead)
	auth.POST("/leads/:id/reclaim", h.PermMiddleware("lead:edit"), h.ReclaimLead)
	auth.POST("/leads/:id/score", h.PermMiddleware("lead:edit"), h.ScoreLead)

	// Lead follow-ups
	auth.POST("/leads/:id/followups", h.PermMiddleware("lead:edit"), h.CreateLeadFollowUp)
	auth.PUT("/leads/:id/followups/:fuId", h.PermMiddleware("lead:edit"), h.UpdateLeadFollowUp)
	auth.DELETE("/leads/:id/followups/:fuId", h.PermMiddleware("lead:edit"), h.DeleteLeadFollowUp)

	// Lead conversion
	auth.POST("/leads/:id/convert", h.PermMiddleware("lead:edit"), h.ConvertLead)

	// Lead verify / clean / autocomplete
	auth.POST("/leads/:id/verify", h.PermMiddleware("lead:edit"), h.VerifyLead)
	auth.POST("/leads/:id/clean", h.PermMiddleware("lead:edit"), h.CleanLead)
	auth.POST("/leads/:id/autocomplete", h.PermMiddleware("lead:edit"), h.AutoCompleteLead)
}
