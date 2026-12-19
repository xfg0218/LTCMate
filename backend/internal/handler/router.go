package handler

import "github.com/gin-gonic/gin"

// RegisterRoutes 将所有 HTTP 路由注册到 Gin Engine。
// 按业务域拆分为 register*Routes 辅助函数，保持注册顺序不变。
func (h *Handler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")

	h.registerPublicRoutes(api)

	auth := api.Group("")
	auth.Use(h.AuthMiddleware())
	auth.Use(h.AuditMiddleware())
	{
		h.registerAuthRoutes(auth)
		h.registerLeadRoutes(auth)
		h.registerMarketingRoutes(auth)
		h.registerCustomerRoutes(auth)
		h.registerOpportunityRoutes(auth)
		h.registerContractRoutes(auth)
		h.registerBiddingRoutes(auth)
		h.registerContractEnhanceRoutes(auth)
		h.registerOrderARRoutes(auth)
		h.registerProjectRoutes(auth)
		h.registerCommonRoutes(auth)
		h.registerProjectPhase10Routes(auth)
		h.registerAdminRoutes(auth)
	}
}

// ── Public routes ──

func (h *Handler) registerPublicRoutes(api *gin.RouterGroup) {
	api.POST("/auth/login", h.Login)
	api.POST("/auth/refresh", h.RefreshToken)
	api.POST("/quotations/:id/read-track", h.TrackQuotationRead) // 客户经分享链接匿名上报阅读事件（#192）
	api.POST("/surveys/:sid/responses", h.SubmitSurveyResponse)  // 客户经分享链接匿名填卷
}

// ── Auth routes ──

func (h *Handler) registerAuthRoutes(auth *gin.RouterGroup) {
	auth.GET("/auth/me", h.GetUserInfo)
	auth.PUT("/auth/me", h.UpdateUserInfo)
	auth.POST("/auth/logout", h.Logout)
	auth.GET("/auth/menus", h.GetUserMenus)
	auth.POST("/auth/totp/setup", h.TotpSetup)
	auth.POST("/auth/totp/verify", h.TotpVerify)
	auth.GET("/users/lookup", h.UserLookup)
	// 用户基础列表（审批人/负责人下拉等通用场景；密码字段 json:"-" 不外泄）
	auth.GET("/users", h.ListUsers)
}

// ── Admin routes ──

func (h *Handler) registerAdminRoutes(auth *gin.RouterGroup) {
	// Admin routes
	admin := auth.Group("/admin")
	admin.Use(h.AdminMiddleware())
	{
		admin.GET("/users", h.ListUsers)
		admin.POST("/users", h.CreateUser)
		admin.PUT("/users/:id", h.UpdateUser)
		admin.DELETE("/users/:id", h.DeleteUser)
		admin.GET("/users/:id/roles", h.GetUserRoles)
		admin.PUT("/users/:id/roles", h.SetUserRoles)
		admin.POST("/users/:id/totp-reset", h.TotpReset)
		admin.POST("/users/:id/decommission", h.DecommissionUser)
		admin.GET("/departments", h.ListDepartments)
		admin.POST("/departments", h.CreateDepartment)
		admin.PUT("/departments/:id", h.UpdateDepartment)
		admin.DELETE("/departments/:id", h.DeleteDepartment)
		admin.GET("/roles", h.ListRoles)
		admin.POST("/roles", h.CreateRole)
		admin.PUT("/roles/:id", h.UpdateRole)
		admin.DELETE("/roles/:id", h.DeleteRole)
		admin.GET("/health-score-config", h.GetHealthScoreConfig)
		admin.PUT("/health-score-config", h.UpdateHealthScoreConfig)
		admin.GET("/menus", h.ListMenus)
		admin.GET("/audit-logs", h.GetAuditLogs)
		admin.GET("/audit-logs/export", h.ExportAuditLogs)
		admin.POST("/ma/run-jobs", h.RunMarketingJobsNow)
		admin.POST("/ar/run-jobs", h.RunARJobsNow)
		admin.POST("/delivery/run-jobs", h.RunDeliveryJobsNow)
		admin.POST("/retention/run-jobs", h.RunRetentionJobsNow)
		admin.POST("/acquisition/run-jobs", h.RunAcquisitionJobsNow)
	}
}
