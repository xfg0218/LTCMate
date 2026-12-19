package handler

import "github.com/gin-gonic/gin"

// registerBiddingRoutes 注册招投标管理相关路由
// 包括：项目 CRUD、文档、评审、保证金、竞品、开标、分工/答疑/应标矩阵/状态机/决策审批、
// 资质证件库、AI 解读、标书大纲/打印、业绩库、人员简历库、联合体、保密/纪律/合规、评分系统
func (h *Handler) registerBiddingRoutes(auth *gin.RouterGroup) {
	// ── Phase 1: Bidding (招投标) ──
	auth.GET("/bid-projects", h.PermMiddleware("bidding:view"), h.GetBidProjects)
	auth.GET("/bid-projects/:id", h.PermMiddleware("bidding:view"), h.GetBidProject)
	auth.POST("/bid-projects", h.PermMiddleware("bidding:edit"), h.CreateBidProject)
	auth.PUT("/bid-projects/:id", h.PermMiddleware("bidding:edit"), h.UpdateBidProject)
	auth.DELETE("/bid-projects/:id", h.PermMiddleware("bidding:edit"), h.DeleteBidProject)
	auth.GET("/bid-projects/:id/documents", h.PermMiddleware("bidding:view"), h.GetBidDocuments)
	auth.POST("/bid-projects/:id/documents", h.PermMiddleware("bidding:edit"), h.CreateBidDocument)
	auth.PUT("/bid-projects/:id/documents/:docId", h.PermMiddleware("bidding:edit"), h.UpdateBidDocument)
	auth.DELETE("/bid-projects/:id/documents/:docId", h.PermMiddleware("bidding:edit"), h.DeleteBidDocument)
	auth.GET("/bid-projects/:id/reviews", h.PermMiddleware("bidding:view"), h.GetBidReviews)
	auth.POST("/bid-projects/:id/reviews", h.PermMiddleware("bidding:edit"), h.CreateBidReview)
	auth.GET("/bid-projects/:id/guarantees", h.PermMiddleware("bidding:view"), h.GetBidGuarantees)
	auth.POST("/bid-projects/:id/guarantees", h.PermMiddleware("bidding:edit"), h.CreateBidGuarantee)
	auth.PUT("/bid-projects/:id/guarantees/:gid", h.PermMiddleware("bidding:edit"), h.UpdateBidGuarantee)
	auth.GET("/bid-projects/:id/competitors", h.PermMiddleware("bidding:view"), h.GetBidCompetitors)
	auth.POST("/bid-projects/:id/competitors", h.PermMiddleware("bidding:edit"), h.CreateBidCompetitor)
	auth.PUT("/bid-projects/:id/competitors/:cid", h.PermMiddleware("bidding:edit"), h.UpdateBidCompetitor)
	auth.DELETE("/bid-projects/:id/competitors/:cid", h.PermMiddleware("bidding:edit"), h.DeleteBidCompetitor)
	auth.GET("/bid-projects/:id/opening-records", h.PermMiddleware("bidding:view"), h.GetBidOpeningRecords)
	auth.POST("/bid-projects/:id/opening-records", h.PermMiddleware("bidding:edit"), h.CreateBidOpeningRecord)
	// 阶段七补强：分工(#217/#218)/答疑(#220)/应标矩阵(#221/#228)/状态机(#231)/决策审批(#211)
	auth.GET("/bid-projects/:id/tasks", h.PermMiddleware("bidding:view"), h.GetBidTasks)
	auth.POST("/bid-projects/:id/tasks", h.PermMiddleware("bidding:edit"), h.CreateBidTask)
	auth.PUT("/bid-tasks/:tid", h.PermMiddleware("bidding:edit"), h.UpdateBidTask)
	auth.DELETE("/bid-tasks/:tid", h.PermMiddleware("bidding:edit"), h.DeleteBidTask)
	auth.GET("/bid-projects/:id/questions", h.PermMiddleware("bidding:view"), h.GetBidQuestions)
	auth.POST("/bid-projects/:id/questions", h.PermMiddleware("bidding:edit"), h.CreateBidQuestion)
	auth.PUT("/bid-questions/:qid", h.PermMiddleware("bidding:edit"), h.UpdateBidQuestion)
	auth.DELETE("/bid-questions/:qid", h.PermMiddleware("bidding:edit"), h.DeleteBidQuestion)
	auth.GET("/bid-projects/:id/response-items", h.PermMiddleware("bidding:view"), h.GetBidResponseItems)
	auth.POST("/bid-projects/:id/response-items", h.PermMiddleware("bidding:edit"), h.CreateBidResponseItem)
	auth.PUT("/bid-response-items/:rid", h.PermMiddleware("bidding:edit"), h.UpdateBidResponseItem)
	auth.DELETE("/bid-response-items/:rid", h.PermMiddleware("bidding:edit"), h.DeleteBidResponseItem)
	auth.POST("/bid-projects/:id/advance", h.PermMiddleware("bidding:edit"), h.AdvanceBid)
	auth.POST("/bid-projects/:id/submit-decision", h.PermMiddleware("bidding:submit"), h.SubmitBidDecision)
	auth.GET("/insights/bid-stats", h.PermMiddleware("bidding:view"), h.GetBidStats)
	// ── 阶段7补强：资质证件库（#224）/ AI 解读 / 标书 PPT（#229）/ 打印排版（#230） ──
	auth.GET("/qualifications", h.PermMiddleware("bidding:view"), h.GetQualifications)
	auth.POST("/qualifications", h.PermMiddleware("bidding:edit"), h.CreateQualification)
	auth.PUT("/qualifications/:id", h.PermMiddleware("bidding:edit"), h.UpdateQualification)
	auth.DELETE("/qualifications/:id", h.PermMiddleware("bidding:edit"), h.DeleteQualification)
	auth.POST("/bid-projects/:id/ai-interpret", h.PermMiddleware("bidding:edit"), h.AIInterpretBid)
	auth.GET("/bid-projects/:id/doc-outline", h.PermMiddleware("bidding:view"), h.GenerateBidDocOutline)
	auth.GET("/bid-projects/:id/print-html", h.PermMiddleware("bidding:view"), h.GetBidDocPrintHTML)

	// 阶段7 补强：业绩库检索
	auth.GET("/performance-records", h.PermMiddleware("bidding:view"), h.GetPerformanceRecords)
	auth.POST("/performance-records", h.PermMiddleware("bidding:edit"), h.CreatePerformanceRecord)
	auth.PUT("/performance-records/:id", h.PermMiddleware("bidding:edit"), h.UpdatePerformanceRecord)
	auth.DELETE("/performance-records/:id", h.PermMiddleware("bidding:edit"), h.DeletePerformanceRecord)
	auth.POST("/performance-records/:id/verify", h.PermMiddleware("bidding:submit"), h.VerifyPerformanceRecord)
	auth.GET("/bid-projects/:id/performance-refs", h.PermMiddleware("bidding:view"), h.GetBidPerformanceRefs)
	auth.POST("/bid-projects/:id/performance-refs", h.PermMiddleware("bidding:edit"), h.SetBidPerformanceRefs)
	// 阶段7 补强：人员简历库
	auth.GET("/personnel-profiles", h.PermMiddleware("bidding:view"), h.GetPersonnelProfiles)
	auth.POST("/personnel-profiles", h.PermMiddleware("bidding:edit"), h.CreatePersonnelProfile)
	auth.PUT("/personnel-profiles/:id", h.PermMiddleware("bidding:edit"), h.UpdatePersonnelProfile)
	auth.DELETE("/personnel-profiles/:id", h.PermMiddleware("bidding:edit"), h.DeletePersonnelProfile)
	auth.GET("/bid-projects/:id/personnel", h.PermMiddleware("bidding:view"), h.GetBidPersonnel)
	auth.POST("/bid-projects/:id/personnel", h.PermMiddleware("bidding:edit"), h.SetBidPersonnel)
	// 阶段7 补强：联合体管理
	auth.GET("/bid-projects/:id/consortium", h.PermMiddleware("bidding:view"), h.GetBidConsortia)
	auth.POST("/bid-projects/:id/consortium", h.PermMiddleware("bidding:edit"), h.CreateBidConsortium)
	auth.PUT("/bid-consortium/:cid", h.PermMiddleware("bidding:edit"), h.UpdateBidConsortium)
	auth.DELETE("/bid-consortium/:cid", h.PermMiddleware("bidding:edit"), h.DeleteBidConsortium)
	// 阶段7 补强：标书保密管理
	auth.GET("/bid-projects/:id/security", h.PermMiddleware("bidding:view"), h.GetBidSecurity)
	auth.PUT("/bid-projects/:id/security", h.PermMiddleware("bidding:edit"), h.UpdateBidSecurity)
	// 阶段7 补强：投标纪律管理
	auth.GET("/bid-discipline", h.PermMiddleware("bidding:view"), h.GetBidDisciplineRecords)
	auth.POST("/bid-discipline", h.PermMiddleware("bidding:edit"), h.CreateBidDisciplineRecord)
	auth.PUT("/bid-discipline/:did", h.PermMiddleware("bidding:edit"), h.UpdateBidDisciplineRecord)
	auth.DELETE("/bid-discipline/:did", h.PermMiddleware("bidding:edit"), h.DeleteBidDisciplineRecord)
	auth.GET("/bid-projects/:id/compliance-checklist", h.PermMiddleware("bidding:view"), h.GetBidComplianceChecklist)
	auth.POST("/bid-projects/:id/compliance-checklist", h.PermMiddleware("bidding:edit"), h.InitBidComplianceChecklist)
	auth.PUT("/bid-projects/:id/compliance-checklist/:cid", h.PermMiddleware("bidding:edit"), h.UpdateBidComplianceItem)
	// Sprint9：投标评分系统（#57）
	auth.GET("/bid-projects/:id/scoring-criteria", h.PermMiddleware("bidding:view"), h.GetBidScoringCriteria)
	auth.POST("/bid-projects/:id/scoring-criteria", h.PermMiddleware("bidding:edit"), h.CreateBidScoringCriteria)
	auth.POST("/bid-projects/:id/scores", h.PermMiddleware("bidding:edit"), h.SubmitBidScore)
	auth.GET("/bid-projects/:id/score-summary", h.PermMiddleware("bidding:view"), h.GetBidScoreSummary)
}
