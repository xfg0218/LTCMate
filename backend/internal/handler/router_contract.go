package handler

import "github.com/gin-gonic/gin"

// registerContractRoutes 注册合同基础 CRUD 路由
// 包括：合同列表/创建/查询/更新/删除、智能识别、推进、规则审查、模板对比
func (h *Handler) registerContractRoutes(auth *gin.RouterGroup) {
	auth.GET("/contracts", h.PermMiddleware("contract:view"), h.GetContracts)
	// 合同上传智能识别（新建合同前解析文件，静态路由需在 :id 之前声明）
	auth.POST("/contracts/parse-upload", h.PermMiddleware("contract:edit"), h.ParseContractUpload)
	auth.GET("/contracts/:id", h.PermMiddleware("contract:view"), h.GetContract)
	auth.POST("/contracts", h.PermMiddleware("contract:edit"), h.CreateContract)
	auth.PUT("/contracts/:id", h.PermMiddleware("contract:edit"), h.UpdateContract)
	auth.DELETE("/contracts/:id", h.PermMiddleware("contract:edit"), h.DeleteContract)
	auth.POST("/contracts/:id/advance", h.PermMiddleware("contract:edit"), h.AdvanceContract)
	// 规则版审查（L1，MVP v2 验收场景 3）
	auth.POST("/contracts/:id/rule-review", h.PermMiddleware("contract:edit"), h.RuleReviewContract)
	auth.GET("/contracts/:id/rule-review", h.PermMiddleware("contract:view"), h.GetContractRuleReview)
	auth.POST("/contracts/:id/compare-template", h.PermMiddleware("contract:edit"), h.CompareContractWithTemplate)
}

// registerContractEnhanceRoutes 注册合同增强（Phase 2）路由
// 包括：模板/条款/评审/变更/审批/义务/付款计划/谈判/用印/电子签/签署审批
func (h *Handler) registerContractEnhanceRoutes(auth *gin.RouterGroup) {
	// ── Phase 2: Contract Enhancement (合同增强) ──
	auth.GET("/contract-templates", h.PermMiddleware("contract:view"), h.GetContractTemplates)
	auth.POST("/contract-templates", h.PermMiddleware("contract:edit"), h.CreateContractTemplate)
	auth.PUT("/contract-templates/:id", h.PermMiddleware("contract:edit"), h.UpdateContractTemplate)
	auth.DELETE("/contract-templates/:id", h.PermMiddleware("contract:edit"), h.DeleteContractTemplate)
	auth.GET("/contract-clauses", h.PermMiddleware("contract:view"), h.GetContractClauses)
	auth.POST("/contract-clauses", h.PermMiddleware("contract:edit"), h.CreateContractClause)
	auth.PUT("/contract-clauses/:id", h.PermMiddleware("contract:edit"), h.UpdateContractClause)
	auth.DELETE("/contract-clauses/:id", h.PermMiddleware("contract:edit"), h.DeleteContractClause)
	auth.GET("/contracts/:id/reviews", h.PermMiddleware("contract:view"), h.GetContractReviews)
	auth.POST("/contracts/:id/reviews", h.PermMiddleware("contract:edit"), h.CreateContractReview)
	auth.GET("/contracts/:id/changes", h.PermMiddleware("contract:view"), h.GetContractChanges)
	auth.POST("/contracts/:id/changes", h.PermMiddleware("contract:edit"), h.CreateContractChange)
	auth.PUT("/contracts/:id/changes/:chId", h.PermMiddleware("contract:edit"), h.UpdateContractChange)
	// Sprint9：合同变更审批流（#61）
	auth.GET("/contracts/:id/amendments", h.PermMiddleware("contract:view"), h.GetContractAmendments)
	auth.POST("/contracts/:id/amendments", h.PermMiddleware("contract:edit"), h.CreateContractAmendment)
	auth.POST("/contracts/:id/amendments/:aid/approve", h.PermMiddleware("contract:edit"), h.ApproveContractAmendment)
	auth.GET("/contracts/:id/obligations", h.PermMiddleware("contract:view"), h.GetContractObligations)
	auth.POST("/contracts/:id/obligations", h.PermMiddleware("contract:edit"), h.CreateContractObligation)
	auth.PUT("/contracts/:id/obligations/:oid", h.PermMiddleware("contract:edit"), h.UpdateContractObligation)
	auth.DELETE("/contracts/:id/obligations/:oid", h.PermMiddleware("contract:edit"), h.DeleteContractObligation)
	auth.GET("/contracts/:id/payment-plans", h.PermMiddleware("contract:view"), h.GetContractPaymentPlans)
	auth.POST("/contracts/:id/payment-plans", h.PermMiddleware("contract:edit"), h.CreateContractPaymentPlan)
	auth.PUT("/contracts/:id/payment-plans/:pid", h.PermMiddleware("contract:edit"), h.UpdateContractPaymentPlan)
	auth.DELETE("/contracts/:id/payment-plans/:pid", h.PermMiddleware("contract:edit"), h.DeleteContractPaymentPlan)
	// 阶段八补强：谈判(#260-#265)/用印(#285-#287)/签署审批(#293)
	auth.GET("/contracts/:id/negotiations", h.PermMiddleware("contract:view"), h.GetContractNegotiations)
	auth.POST("/contracts/:id/negotiations", h.PermMiddleware("contract:edit"), h.CreateContractNegotiation)
	auth.PUT("/contract-negotiations/:nid", h.PermMiddleware("contract:edit"), h.UpdateContractNegotiation)
	auth.DELETE("/contract-negotiations/:nid", h.PermMiddleware("contract:edit"), h.DeleteContractNegotiation)
	auth.GET("/contracts/:id/seals", h.PermMiddleware("contract:view"), h.GetContractSeals)
	auth.POST("/contracts/:id/seals", h.PermMiddleware("contract:edit"), h.CreateContractSeal)
	auth.PUT("/contract-seals/:sid", h.PermMiddleware("contract:edit"), h.UpdateContractSeal)
	auth.DELETE("/contract-seals/:sid", h.PermMiddleware("contract:edit"), h.DeleteContractSeal)
	// Sprint3 L3：电子签（发起/完成签署流程）
	auth.POST("/contracts/:id/e-sign/start", h.PermMiddleware("contract:edit"), h.StartESign)
	auth.POST("/contracts/:id/e-sign/complete", h.PermMiddleware("contract:edit"), h.CompleteESign)
	auth.GET("/contracts/:id/e-sign/status", h.PermMiddleware("contract:view"), h.GetESignStatus)
	auth.POST("/contracts/:id/e-sign/revoke", h.PermMiddleware("contract:edit"), h.RevokeESign)
	auth.POST("/contracts/:id/submit-sign", h.PermMiddleware("contract:edit"), h.SubmitContractSign)
}
