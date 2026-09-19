package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"ltcmate/internal/auth"
	"ltcmate/internal/esign"
	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/internal/service"
	"ltcmate/pkg/response"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler holds all HTTP handlers
type Handler struct {
	repo  *repository.Repository
	esign esign.Provider // Sprint3 L3：电子签服务（mock/真实厂商）
}

// NewHandler creates a new handler
func NewHandler(repo *repository.Repository) *Handler {
	h := &Handler{repo: repo, esign: esign.NewProvider()}
	if !auth.JWTSecretExternalized() {
		fmt.Println("[AUTH] 警告: 未设置 LTC_JWT_SECRET 环境变量，正在使用开发回退密钥（生产必须外部化）")
	}
	return h
}

// Token 签发/验证统一收敛到 internal/auth（JWT HS256，Access 2h + Refresh 7d，
// 密钥来自 LTC_JWT_SECRET 环境变量，见设计文档 §3.3）

// ── Auth Middleware ─────────────────────────

// dataScope 解析当前用户的行级数据范围（设计文档 §4.3，替换原 getOwnerFilter 的本人/全部两级过滤）
func (h *Handler) dataScope(c *gin.Context) repository.Scope {
	userVal, exists := c.Get("user")
	if !exists {
		return repository.SelfScope("")
	}
	user := userVal.(*model.User)
	return h.cachedUserScope(user.ID)
}

// ── P2 权限/数据范围查询缓存（TTL 60s） ──
// 原实现每请求 5-6 次 DB 查询（用户+角色+权限 JOIN+菜单+部门链），
// 角色/权限变更后最长 60s 生效（SetUserRoles 等写路径主动失效）。
type permCacheEntry struct {
	exp    time.Time
	perms  []string
	scope  repository.Scope
	hasPerms bool
	hasScope bool
}

var permCacheMu sync.Mutex
var permCacheMap = map[string]*permCacheEntry{}

const permCacheTTL = 60 * time.Second

func permCacheGet(userID string) *permCacheEntry {
	permCacheMu.Lock()
	defer permCacheMu.Unlock()
	if e, ok := permCacheMap[userID]; ok && time.Now().Before(e.exp) {
		return e
	}
	return nil
}

func permCacheSet(userID string, mutate func(e *permCacheEntry)) {
	permCacheMu.Lock()
	defer permCacheMu.Unlock()
	e, ok := permCacheMap[userID]
	if !ok || time.Now().After(e.exp) {
		e = &permCacheEntry{}
	}
	mutate(e)
	e.exp = time.Now().Add(permCacheTTL)
	permCacheMap[userID] = e
}

// InvalidatePermCache 角色/权限/用户状态变更时调用，立即失效该用户缓存
func InvalidatePermCache(userID string) {
	permCacheMu.Lock()
	delete(permCacheMap, userID)
	permCacheMu.Unlock()
}

func (h *Handler) cachedUserPerms(userID string) []string {
	if e := permCacheGet(userID); e != nil && e.hasPerms {
		return e.perms
	}
	perms := h.repo.GetUserPerms(userID)
	permCacheSet(userID, func(e *permCacheEntry) { e.perms = perms; e.hasPerms = true })
	return perms
}

func (h *Handler) cachedUserScope(userID string) repository.Scope {
	if e := permCacheGet(userID); e != nil && e.hasScope {
		return e.scope
	}
	scope := h.repo.GetUserScope(userID)
	permCacheSet(userID, func(e *permCacheEntry) { e.scope = scope; e.hasScope = true })
	return scope
}

func (h *Handler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.FailAbort(c, http.StatusUnauthorized, "未登录")
			return
		}
		token := strings.TrimPrefix(authHeader, "Bearer ")
		userID, err := auth.ValidateAccessToken(token)
		if err != nil {
			response.FailAbort(c, http.StatusUnauthorized, "token 无效或已过期")
			return
		}
		user := h.repo.GetUserByID(userID)
		if user == nil || user.Status != 1 {
			response.FailAbort(c, http.StatusUnauthorized, "用户不存在或已禁用")
			return
		}
		c.Set("userID", user.ID)
		c.Set("user", user)
		c.Next()
	}
}

// AdminMiddleware 管理员门禁:校验 IsAdmin(2026-08-26 重建,原函数体在 8/23 合入事故中丢失)
func (h *Handler) AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userVal, exists := c.Get("user")
		if !exists {
			response.FailAbort(c, http.StatusForbidden, "未登录")
			return
		}
		user := userVal.(*model.User)
		if !user.IsAdmin {
			response.FailAbort(c, http.StatusForbidden, "需要管理员权限")
			return
		}
		c.Next()
	}
}
func (h *Handler) PermMiddleware(permKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userVal, exists := c.Get("user")
		if !exists {
			response.FailAbort(c, http.StatusForbidden, "未登录")
			return
		}
		user := userVal.(*model.User)
		if user.IsAdmin {
			c.Next()
			return
		}
		for _, p := range h.cachedUserPerms(user.ID) {
			if p == permKey {
				c.Next()
				return
			}
		}
		response.FailAbort(c, http.StatusForbidden, "无权限访问")
	}
}

// ── H1 子资源父资源权限校验 ─────────────────
// checkParentAccess 检查当前用户是否有权写父资源（合同/客户）
// 返回 true 表示允许，false 表示越权
func (h *Handler) checkParentAccess(c *gin.Context, parentTable, parentID string) bool {
	if !h.repo.CheckWriteAccess(parentTable, parentID, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return false
	}
	return true
}

// ── Route Registration ─────────────────────

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")

	// ── Public routes ──
	api.POST("/auth/login", h.Login)
	api.POST("/auth/refresh", h.RefreshToken)
	api.POST("/quotations/:id/read-track", h.TrackQuotationRead) // 客户经分享链接匿名上报阅读事件（#192）
	api.POST("/surveys/:sid/responses", h.SubmitSurveyResponse)  // 客户经分享链接匿名填卷

	// ── Protected routes ──
	auth := api.Group("")
	auth.Use(h.AuthMiddleware())
	auth.Use(h.AuditMiddleware())
	{
		auth.GET("/auth/me", h.GetUserInfo)
		auth.PUT("/auth/me", h.UpdateUserInfo)
		auth.GET("/auth/menus", h.GetUserMenus)
		auth.POST("/auth/totp/setup", h.TotpSetup)
		auth.POST("/auth/totp/verify", h.TotpVerify)
		auth.GET("/users/lookup", h.UserLookup)
		// 用户基础列表（审批人/负责人下拉等通用场景；密码字段 json:"-" 不外泄）
		auth.GET("/users", h.ListUsers)

		// Business routes with permission checks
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

		// ── Phase 3: Orders & Collection (订单回款) ──
		auth.GET("/contracts/:id/orders", h.PermMiddleware("contract:view"), h.GetOrders)
		auth.GET("/orders/:id", h.PermMiddleware("contract:view"), h.GetOrder)
		auth.POST("/contracts/:id/orders", h.PermMiddleware("contract:edit"), h.CreateOrder)
		auth.PUT("/orders/:id", h.PermMiddleware("contract:edit"), h.UpdateOrder)
		auth.DELETE("/orders/:id", h.PermMiddleware("contract:edit"), h.DeleteOrder)
		auth.GET("/orders/:id/items", h.PermMiddleware("contract:view"), h.GetOrderItems)
		auth.POST("/orders/:id/items", h.PermMiddleware("contract:edit"), h.CreateOrderItem)
		auth.PUT("/orders/:id/items/:iid", h.PermMiddleware("contract:edit"), h.UpdateOrderItem)
		auth.DELETE("/orders/:id/items/:iid", h.PermMiddleware("contract:edit"), h.DeleteOrderItem)
		auth.GET("/invoices", h.PermMiddleware("contract:view"), h.GetInvoices)
		auth.GET("/invoices/:id", h.PermMiddleware("contract:view"), h.GetInvoice)
		auth.POST("/invoices", h.PermMiddleware("contract:edit"), h.CreateInvoice)
		auth.PUT("/invoices/:id", h.PermMiddleware("contract:edit"), h.UpdateInvoice)
		auth.DELETE("/invoices/:id", h.PermMiddleware("contract:edit"), h.DeleteInvoice)
		auth.GET("/contracts/:id/payments", h.PermMiddleware("contract:view"), h.GetPaymentRecords)
		auth.POST("/contracts/:id/payments", h.PermMiddleware("contract:edit"), h.CreatePaymentRecord)
		auth.PUT("/payments/:id", h.PermMiddleware("contract:edit"), h.UpdatePaymentRecord)
		auth.DELETE("/payments/:id", h.PermMiddleware("contract:edit"), h.DeletePaymentRecord)
		auth.GET("/accounts-receivable", h.PermMiddleware("contract:view"), h.GetAccountsReceivable)
		auth.POST("/accounts-receivable", h.PermMiddleware("contract:edit"), h.CreateAccountsReceivable)
		auth.PUT("/accounts-receivable/:id", h.PermMiddleware("contract:edit"), h.UpdateAccountsReceivable)

		// ── 增量3：阶段9 订单回款闭环（handler_order_ar_phase9.go） ──
		auth.POST("/orders/:id/submit-approval", h.PermMiddleware("contract:edit"), h.SubmitOrderApproval)
		auth.POST("/orders/:id/recalc", h.PermMiddleware("contract:edit"), h.RecalcOrderTotals)
		auth.POST("/orders/:id/signoff", h.PermMiddleware("contract:edit"), h.ConfirmOrderSignoff)
		auth.POST("/invoices/:id/submit", h.PermMiddleware("contract:edit"), h.SubmitInvoiceApproval)
		auth.POST("/invoices/:id/action", h.PermMiddleware("contract:edit"), h.ApplyInvoiceAction)
		auth.POST("/invoices/:id/apply-profile", h.PermMiddleware("contract:edit"), h.ApplyInvoiceProfile)
		auth.GET("/payment-plans", h.PermMiddleware("contract:view"), h.GetAllPaymentPlans)
		auth.PUT("/payment-plans/:pid/tracking", h.PermMiddleware("contract:edit"), h.UpdatePaymentPlanTracking)
		auth.GET("/dunning-records", h.PermMiddleware("contract:view"), h.GetDunningRecords)
		auth.POST("/dunning-records", h.PermMiddleware("contract:edit"), h.CreateDunningRecord)
		auth.PUT("/dunning-records/:id", h.PermMiddleware("contract:edit"), h.UpdateDunningRecord)
		auth.DELETE("/dunning-records/:id", h.PermMiddleware("contract:edit"), h.DeleteDunningRecord)
		auth.GET("/reconciliation-statements", h.PermMiddleware("contract:view"), h.GetReconciliationStatements)
		auth.POST("/reconciliation-statements/generate", h.PermMiddleware("contract:edit"), h.GenerateReconciliationStatement)
		auth.POST("/reconciliation-statements/:id/confirm", h.PermMiddleware("contract:edit"), h.ConfirmReconciliationStatement)
		auth.DELETE("/reconciliation-statements/:id", h.PermMiddleware("contract:edit"), h.DeleteReconciliationStatement)
		auth.GET("/bad-debts", h.PermMiddleware("contract:view"), h.GetBadDebts)
		auth.POST("/bad-debts", h.PermMiddleware("contract:edit"), h.CreateBadDebt)
		auth.PUT("/bad-debts/:id", h.PermMiddleware("contract:edit"), h.UpdateBadDebt)
		auth.POST("/bad-debts/:id/review", h.PermMiddleware("contract:edit"), h.ReviewBadDebt)
		auth.DELETE("/bad-debts/:id", h.PermMiddleware("contract:edit"), h.DeleteBadDebt)
		auth.GET("/customers/:id/invoice-profiles", h.PermMiddleware("customer:view"), h.GetCustomerInvoiceProfiles)
		auth.POST("/customers/:id/invoice-profiles", h.PermMiddleware("customer:edit"), h.CreateCustomerInvoiceProfile)
		auth.PUT("/invoice-profiles/:pid", h.PermMiddleware("customer:edit"), h.UpdateCustomerInvoiceProfile)
		auth.DELETE("/invoice-profiles/:pid", h.PermMiddleware("customer:edit"), h.DeleteCustomerInvoiceProfile)
		auth.GET("/ar/collection-stats", h.PermMiddleware("contract:view"), h.GetCollectionStats)
		auth.GET("/reports/product-analysis", h.PermMiddleware("contract:view"), h.GetProductAnalysis)
		auth.GET("/reports/dashboard", h.PermMiddleware("insights:view"), h.GetDashboard)
		auth.GET("/ar/aging-analysis", h.PermMiddleware("contract:view"), h.GetArAgingAnalysis)
		auth.POST("/ar/recalculate-aging", h.PermMiddleware("contract:edit"), h.RecalculateArAging)
		auth.POST("/ar/:id/collection-action", h.PermMiddleware("contract:edit"), h.AddCollectionAction)
		auth.GET("/ar/alerts", h.PermMiddleware("contract:view"), h.GetArAlerts)
		auth.GET("/all/orders", h.PermMiddleware("contract:view"), h.GetAllOrders)
		auth.GET("/all/payments", h.PermMiddleware("contract:view"), h.GetAllPayments)
		auth.GET("/all/support-tickets", h.PermMiddleware("customer:view"), h.GetAllSupportTickets)

		// ── 增量4：阶段9 剩余事项（坏账计提/发货/关闭/凭证/预测） ──
		auth.POST("/bad-debt-provisions/calculate", h.PermMiddleware("contract:edit"), h.CalculateBadDebtProvision)
		auth.GET("/bad-debt-provisions", h.PermMiddleware("contract:view"), h.GetBadDebtProvisions)
		auth.POST("/bad-debt-provisions/:id/approve", h.PermMiddleware("contract:edit"), h.ApproveBadDebtProvision)
		auth.PUT("/orders/:id/shipping", h.PermMiddleware("contract:edit"), h.UpdateOrderShipping)
		auth.POST("/orders/:id/confirm-delivery", h.PermMiddleware("contract:edit"), h.ConfirmDelivery)
		auth.GET("/orders/:id/shipping-items", h.PermMiddleware("contract:view"), h.GetShippingItems)
		auth.POST("/orders/:id/close", h.PermMiddleware("contract:edit"), h.CloseOrder)
		auth.PUT("/payments/:id/evidence", h.PermMiddleware("contract:edit"), h.UpdatePaymentEvidence)
		auth.GET("/ar/payment-forecast", h.PermMiddleware("contract:view"), h.GetPaymentForecast)
		auth.GET("/invoices/export", h.PermMiddleware("contract:view"), h.ExportInvoices)
		auth.GET("/accounts-receivable/export", h.PermMiddleware("contract:view"), h.ExportAR)

		// ── Sprint10：Stage 9 增强（账龄趋势/客户维度/过滤/催收效果） ──
		auth.GET("/ar/aging-trend", h.PermMiddleware("contract:view"), h.GetArAgingTrend)
		auth.GET("/ar/aging-by-customer", h.PermMiddleware("contract:view"), h.GetArAgingByCustomer)
		auth.GET("/invoices/filtered", h.PermMiddleware("contract:view"), h.GetInvoicesFiltered)
		auth.GET("/ar/filtered", h.PermMiddleware("contract:view"), h.GetArFiltered)
		auth.GET("/ar/collection-effectiveness", h.PermMiddleware("contract:view"), h.GetCollectionEffectiveness)

		// ── Sprint12 AI Agent3：散落 AI 能力路由 ──
		auth.POST("/dunning-records/:id/ai-script", h.PermMiddleware("contract:edit"), h.AIGenerateCollectionScript)
		auth.POST("/ar/:id/ai-bad-debt", h.PermMiddleware("contract:view"), h.AIPredictBadDebt)
		auth.POST("/orders/:id/ai-check", h.PermMiddleware("contract:view"), h.AICheckOrder)
		auth.POST("/customers/:id/validate-tax-number", h.PermMiddleware("customer:edit"), h.ValidateTaxNumber)
		auth.POST("/customers/:id/ai-churn", h.PermMiddleware("customer:view"), h.AIPredictChurn)
		auth.POST("/customers/:id/ai-clv", h.PermMiddleware("customer:view"), h.AIPredictCLV)
		auth.POST("/cases/ai-generate", h.PermMiddleware("customer:edit"), h.AIGenerateCase)
		auth.POST("/contracts/:id/impact-analysis", h.PermMiddleware("contract:view"), h.AIImpactAnalysis)
		// 补齐 Sprint12 缺失路由：AI 智能排程 / 知识问答 / 工单分类（此前已实现但未注册）
		auth.POST("/projects/:id/ai-schedule", h.PermMiddleware("project:edit"), h.AIAutoSchedule)
		auth.POST("/ai/knowledge-qa", h.PermMiddleware("project:view"), h.AIKnowledgeQA)
		auth.POST("/support-tickets/:id/classify", h.PermMiddleware("ticket:edit"), h.ClassifySupportTicket)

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
		auth.GET("/projects/:id/issues", h.PermMiddleware("project:view"), h.GetProjectIssues)
		auth.POST("/projects/:id/issues", h.PermMiddleware("project:edit"), h.CreateProjectIssue)
		auth.PUT("/projects/:id/issues/:iid", h.PermMiddleware("project:edit"), h.UpdateProjectIssue)
		auth.DELETE("/projects/:id/issues/:iid", h.PermMiddleware("project:edit"), h.DeleteProjectIssue)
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

		// ── Phase 5: Customer Success (售后客户成功) ──
		auth.GET("/customers/:id/support-tickets", h.PermMiddleware("customer:view"), h.GetSupportTickets)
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
		auth.POST("/support-tickets/:id/verify", h.PermMiddleware("ticket:edit"), h.VerifySupportTicket)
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

		// ── 成本管理 (PRAC-09) ──
		auth.GET("/projects/:id/cost-budgets", h.PermMiddleware("project:view"), h.GetCostBudgets)
		auth.GET("/cost-budgets/:budgetId", h.PermMiddleware("project:view"), h.GetCostBudget)
		auth.POST("/projects/:id/cost-budgets", h.PermMiddleware("project:edit"), h.CreateCostBudget)
		auth.PUT("/cost-budgets/:budgetId", h.PermMiddleware("project:edit"), h.UpdateCostBudget)
		auth.DELETE("/cost-budgets/:budgetId", h.PermMiddleware("project:edit"), h.DeleteCostBudget)

		auth.GET("/projects/:id/cost-entries", h.PermMiddleware("project:view"), h.GetCostEntries)
		auth.GET("/cost-entries/:entryId", h.PermMiddleware("project:view"), h.GetCostEntry)
		auth.POST("/projects/:id/cost-entries", h.PermMiddleware("project:edit"), h.CreateCostEntry)
		auth.PUT("/cost-entries/:entryId", h.PermMiddleware("project:edit"), h.UpdateCostEntry)
		auth.DELETE("/cost-entries/:entryId", h.PermMiddleware("project:edit"), h.DeleteCostEntry)
		auth.GET("/projects/:id/evm", h.PermMiddleware("project:view"), h.GetEVM)

		// ── 质量管理 (PRAC-08) ──
		auth.GET("/projects/:id/quality-checklists", h.PermMiddleware("project:view"), h.GetQualityChecklists)
		auth.GET("/quality-checklists/:checklistId", h.PermMiddleware("project:view"), h.GetQualityChecklist)
		auth.POST("/projects/:id/quality-checklists", h.PermMiddleware("project:edit"), h.CreateQualityChecklist)
		auth.PUT("/quality-checklists/:checklistId", h.PermMiddleware("project:edit"), h.UpdateQualityChecklist)
		auth.DELETE("/quality-checklists/:checklistId", h.PermMiddleware("project:edit"), h.DeleteQualityChecklist)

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

		// ── 资源管理 (PRAC-12) ──
		auth.GET("/projects/:id/resource-allocations", h.PermMiddleware("project:view"), h.GetResourceAllocations)
		auth.GET("/resource-allocations/:allocId", h.PermMiddleware("project:view"), h.GetResourceAllocation)
		auth.POST("/projects/:id/resource-allocations", h.PermMiddleware("project:edit"), h.CreateResourceAllocation)
		auth.PUT("/resource-allocations/:allocId", h.PermMiddleware("project:edit"), h.UpdateResourceAllocation)
		auth.DELETE("/resource-allocations/:allocId", h.PermMiddleware("project:edit"), h.DeleteResourceAllocation)
		auth.GET("/users/:userId/resource-utilization", h.PermMiddleware("project:view"), h.GetResourceUtilization)

		auth.GET("/users/:userId/resource-calendar", h.PermMiddleware("project:view"), h.GetResourceCalendar)
		auth.POST("/users/:userId/resource-calendar", h.PermMiddleware("project:edit"), h.CreateResourceCalendar)
		auth.PUT("/resource-calendar/:calId", h.PermMiddleware("project:edit"), h.UpdateResourceCalendar)
		auth.DELETE("/resource-calendar/:calId", h.PermMiddleware("project:edit"), h.DeleteResourceCalendar)

		auth.GET("/users/:userId/skills", h.PermMiddleware("project:view"), h.GetSkillMatrix)
		auth.GET("/skills/category/:category", h.PermMiddleware("project:view"), h.GetSkillMatrixByCategory)
		auth.GET("/skills/:skillId", h.PermMiddleware("project:view"), h.GetSkillMatrixItem)
		auth.POST("/users/:userId/skills", h.PermMiddleware("project:edit"), h.CreateSkillMatrix)
		auth.PUT("/skills/:skillId", h.PermMiddleware("project:edit"), h.UpdateSkillMatrix)
		auth.DELETE("/skills/:skillId", h.PermMiddleware("project:edit"), h.DeleteSkillMatrix)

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

		auth.GET("/projects/:id/performance-reviews", h.PermMiddleware("project:view"), h.GetPerformanceReviews)
		auth.GET("/performance-reviews/:reviewId", h.PermMiddleware("project:view"), h.GetPerformanceReview)
		auth.POST("/projects/:id/performance-reviews", h.PermMiddleware("project:edit"), h.CreatePerformanceReview)
		auth.PUT("/performance-reviews/:reviewId", h.PermMiddleware("project:edit"), h.UpdatePerformanceReview)
		auth.DELETE("/performance-reviews/:reviewId", h.PermMiddleware("project:edit"), h.DeletePerformanceReview)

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
		// 工时管理（#413）
		auth.GET("/projects/:id/time-entries", h.PermMiddleware("project:view"), h.GetTimeEntries)
		auth.POST("/projects/:id/time-entries", h.PermMiddleware("project:edit"), h.CreateTimeEntry)
		auth.PUT("/time-entries/:teId", h.PermMiddleware("project:edit"), h.UpdateTimeEntry)
		auth.DELETE("/time-entries/:teId", h.PermMiddleware("project:edit"), h.DeleteTimeEntry)
		auth.POST("/time-entries/:teId/approve", h.PermMiddleware("project:edit"), h.ApproveTimeEntry)
		auth.GET("/projects/:id/time-summary", h.PermMiddleware("project:view"), h.GetTimeSummary)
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
}

// RunMarketingJobsNow 管理端手动触发营销自动化定时任务（回收/衰减/培育推进/MQL扫描）
func (h *Handler) RunMarketingJobsNow(c *gin.Context) {
	h.RunMarketingJobs()
	response.OK(c, gin.H{"ran": true})
}

// RunARJobsNow 管理端手动触发回款定时任务（分级提醒/催收升级/坏账标记/账龄预警）
func (h *Handler) RunARJobsNow(c *gin.Context) {
	h.RunARJobs()
	response.OK(c, gin.H{"ran": true})
}

// RunDeliveryJobsNow 管理端手动触发交付定时任务（里程碑/SPI·CPI 预警/风险引擎；强制生成周报）
func (h *Handler) RunDeliveryJobsNow(c *gin.Context) {
	h.RunDeliveryJobs(true)
	response.OK(c, gin.H{"ran": true})
}

// RunRetentionJobsNow 管理端手动触发留存定时任务（SLA升级/健康预警/服务报告/续约自动化；强制生成报告）
func (h *Handler) RunRetentionJobsNow(c *gin.Context) {
	h.RunRetentionJobs(true)
	response.OK(c, gin.H{"ran": true})
}

// RunAcquisitionJobsNow 管理端手动触发获客定时任务（活动自动导入/生命周期赢回；强制导入）
func (h *Handler) RunAcquisitionJobsNow(c *gin.Context) {
	h.RunAcquisitionJobs(true)
	response.OK(c, gin.H{"ran": true})
}

// ═══════════════════════════════════════════
// Auth Handlers
// ═══════════════════════════════════════════

func (h *Handler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "用户名和密码不能为空")
		return
	}
	user := h.repo.GetUserByUsername(req.Username)
	if user == nil {
		response.Fail(c, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	// 检查账号锁定（login_fail_count / locked_until，设计文档 §3.4）
	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		minutes := int(time.Until(*user.LockedUntil).Minutes()) + 1
		response.Fail(c, http.StatusLocked, fmt.Sprintf("登录失败次数过多，账号已锁定，请 %d 分钟后再试", minutes))
		return
	}
	if !auth.CheckPassword(req.Password, user.Password) {
		if lockedMinutes := h.recordLoginFailure(c, user); lockedMinutes > 0 {
			response.Fail(c, http.StatusLocked, fmt.Sprintf("登录失败次数过多，账号已锁定 %d 分钟", lockedMinutes))
		} else {
			response.Fail(c, http.StatusUnauthorized, "用户名或密码错误")
		}
		return
	}
	if user.Status != 1 {
		response.Fail(c, http.StatusForbidden, "账号已被禁用")
		return
	}
	// TOTP 双因子门禁（已绑定用户必须提供验证码）
	if user.TotpEnabled {
		if req.TotpCode == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": -1, "message": "请输入双因子验证码", "totpRequired": true})
			return
		}
		if !auth.ValidateTOTP(req.TotpCode, user.TotpSecret) {
			c.JSON(http.StatusUnauthorized, gin.H{"code": -1, "message": "双因子验证码错误", "totpRequired": true})
			return
		}
	}
	// 登录成功：清零失败计数与锁定
	if user.LoginFailCount > 0 || user.LockedUntil != nil {
		h.repo.UpdateUser(user.ID, map[string]interface{}{"login_fail_count": 0, "locked_until": nil})
	}

	accessToken, err := auth.IssueAccessToken(user.ID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "Token 签发失败")
		return
	}
	refreshToken, err := auth.IssueRefreshToken(user.ID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "Token 签发失败")
		return
	}
	menus := h.buildMenuTree(h.repo.GetUserMenus(user.ID))
	perms := h.repo.GetUserPerms(user.ID)
	h.repo.FillUserRole(user) // 附加多角色与层级信息

	resp := model.LoginResponse{
		Token:         accessToken,
		RefreshToken:  refreshToken,
		MustSetupTotp: h.totpMandatory(user) && !user.TotpEnabled,
		User:          *user,
		Menus:         menus,
		Perms:         perms,
	}
	response.OK(c, resp)

	// Audit log for login
	h.repo.CreateAuditLog(&model.AuditLog{
		UserID:    user.ID,
		Username:  user.Username,
		Action:    "login",
		Method:    "POST",
		Path:      "/api/auth/login",
		Resource:  "auth",
		IP:        c.ClientIP(),
		Status:    200,
		CreatedAt: time.Now(),
	})
}

// lockoutPolicy 按层级返回锁定阈值（设计文档 §3.2）：
// ceo(L2)/customer 为 3 次/30 分钟，其余 5 次/15 分钟。
func (h *Handler) lockoutPolicy(user *model.User) (int, time.Duration) {
	if h.repo.GetUserLevel(user.ID) == model.RoleLevelExecutive {
		return 3, 30 * time.Minute
	}
	for _, r := range h.repo.GetUserRoles(user.ID) {
		if r.Code == "customer" {
			return 3, 30 * time.Minute
		}
	}
	return 5, 15 * time.Minute
}

// totpMandatory 强制绑定 TOTP 的角色（设计文档 §3.1）：admin / finance
func (h *Handler) totpMandatory(user *model.User) bool {
	if user.IsAdmin {
		return true
	}
	for _, r := range h.repo.GetUserRoles(user.ID) {
		if r.Code == "finance" {
			return true
		}
	}
	return false
}

// recordLoginFailure 登录失败计次、达阈值锁定，并写失败审计（设计文档 §六）。
// 返回本次触发锁定的分钟数（未触发为 0）。
func (h *Handler) recordLoginFailure(c *gin.Context, user *model.User) int {
	maxFails, lockDuration := h.lockoutPolicy(user)
	count := user.LoginFailCount + 1
	updates := map[string]interface{}{"login_fail_count": count}
	detail := fmt.Sprintf("连续失败 %d/%d 次", count, maxFails)
	lockedMinutes := 0
	if count >= maxFails {
		until := time.Now().Add(lockDuration)
		updates["locked_until"] = until
		updates["login_fail_count"] = 0
		lockedMinutes = int(lockDuration.Minutes())
		detail = fmt.Sprintf("连续失败 %d 次，锁定至 %s", count, until.Format("2006-01-02 15:04:05"))
	}
	h.repo.UpdateUser(user.ID, updates)
	h.repo.CreateAuditLog(&model.AuditLog{
		UserID:    user.ID,
		Username:  user.Username,
		Action:    "login_fail",
		Method:    "POST",
		Path:      "/api/auth/login",
		Resource:  "auth",
		IP:        c.ClientIP(),
		Status:    401,
		Detail:    detail,
		CreatedAt: time.Now(),
	})
	return lockedMinutes
}

// RefreshToken 用 Refresh Token 换发新的 Access/Refresh Token（轮换）
func (h *Handler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refreshToken" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "refreshToken 不能为空")
		return
	}
	userID, err := auth.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		response.Fail(c, http.StatusUnauthorized, "refreshToken 无效或已过期")
		return
	}
	user := h.repo.GetUserByID(userID)
	if user == nil || user.Status != 1 {
		response.Fail(c, http.StatusUnauthorized, "用户不存在或已禁用")
		return
	}
	accessToken, err := auth.IssueAccessToken(userID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "Token 签发失败")
		return
	}
	refreshToken, err := auth.IssueRefreshToken(userID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "Token 签发失败")
		return
	}
	response.OK(c, gin.H{"token": accessToken, "refreshToken": refreshToken})
}

// TotpSetup 发起 TOTP 绑定：生成密钥并返回 otpauth URL（未验证前不启用）
func (h *Handler) TotpSetup(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	if user.TotpEnabled {
		response.Fail(c, http.StatusBadRequest, "双因子认证已启用，如需重置请联系管理员")
		return
	}
	key, err := auth.GenerateTOTPSecret(user.Username)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "TOTP 密钥生成失败")
		return
	}
	h.repo.UpdateUser(user.ID, map[string]interface{}{"totp_secret": key.Secret()})
	response.OK(c, gin.H{"secret": key.Secret(), "url": key.URL()})
}

// TotpVerify 校验验证码并完成 TOTP 绑定
func (h *Handler) TotpVerify(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "验证码不能为空")
		return
	}
	if user.TotpSecret == "" {
		response.Fail(c, http.StatusBadRequest, "请先发起 TOTP 设置")
		return
	}
	if !auth.ValidateTOTP(req.Code, user.TotpSecret) {
		response.Fail(c, http.StatusBadRequest, "验证码错误")
		return
	}
	h.repo.UpdateUser(user.ID, map[string]interface{}{"totp_enabled": true})
	response.OK(c, gin.H{"enabled": true})
}

// TotpReset 管理员重置指定用户的 TOTP（密钥丢失场景，设计文档 §十）
func (h *Handler) TotpReset(c *gin.Context) {
	id := c.Param("id")
	if h.repo.GetUserByID(id) == nil {
		response.NotFound(c, "用户不存在")
		return
	}
	h.repo.UpdateUser(id, map[string]interface{}{"totp_secret": "", "totp_enabled": false})
	response.OK(c, gin.H{"reset": true})
}

// DecommissionUser 离职一键回收：停用账号 + 数据转移给接手人
func (h *Handler) DecommissionUser(c *gin.Context) {
	userID := c.Param("id")
	var req struct {
		SuccessorID string `json:"successorId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "请选择接手人")
		return
	}
	if h.repo.GetUserByID(userID) == nil {
		response.NotFound(c, "用户不存在")
		return
	}
	if h.repo.GetUserByID(req.SuccessorID) == nil {
		response.NotFound(c, "接手人不存在")
		return
	}
	if err := h.repo.DecommissionUserData(userID, req.SuccessorID); err != nil {
		response.Fail(c, http.StatusInternalServerError, "离职回收失败: "+err.Error())
		return
	}
	h.notifyUser(req.SuccessorID, "reminder", "P2", "数据交接通知",
		fmt.Sprintf("您已接收离职同事的数据交接（客户/商机/合同/订单/工单等），请检查跟进"),
		"/workbench", userID, "user")
	response.OK(c, gin.H{"message": "离职回收完成，数据已转移给接手人"})
}

func (h *Handler) GetUserInfo(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	h.repo.FillUserRole(user)
	response.OK(c, user)
}

func (h *Handler) UpdateUserInfo(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.Password != "" {
		if err := auth.ValidatePasswordPolicy(req.Password); err != nil {
			response.Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		hashed, err := auth.HashPassword(req.Password)
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, "密码加密失败")
			return
		}
		updates["password"] = hashed
		updates["must_change_password"] = false // 自助改密后清除强制改密标记
	}
	if len(updates) > 0 {
		h.repo.UpdateUser(user.ID, updates)
	}
	response.OK(c, h.repo.GetUserByID(user.ID))
}

func (h *Handler) GetUserMenus(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	menus := h.buildMenuTree(h.repo.GetUserMenus(user.ID))
	perms := h.repo.GetUserPerms(user.ID)
	response.OK(c, gin.H{"menus": menus, "perms": perms})
}

// UserLookup returns active users for assignment dropdowns (minimal info)
func (h *Handler) UserLookup(c *gin.Context) {
	type SimpleUser struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Username string `json:"username"`
	}
	users := h.repo.GetUsers()
	simple := make([]SimpleUser, 0, len(users))
	for _, u := range users {
		if u.Status == 1 {
			simple = append(simple, SimpleUser{ID: u.ID, Name: u.Name, Username: u.Username})
		}
	}
	response.OK(c, simple)
}

func (h *Handler) buildMenuTree(menus []model.Menu) []model.Menu {
	menuMap := make(map[string]*model.Menu)
	var rootPtrs []*model.Menu

	for i := range menus {
		menus[i].Children = nil
		menuMap[menus[i].ID] = &menus[i]
	}
	for i := range menus {
		m := &menus[i]
		if m.ParentID == "" {
			rootPtrs = append(rootPtrs, m)
		} else if parent, ok := menuMap[m.ParentID]; ok {
			parent.Children = append(parent.Children, *m)
		} else {
			rootPtrs = append(rootPtrs, m)
		}
	}
	roots := make([]model.Menu, 0, len(rootPtrs))
	for _, p := range rootPtrs {
		roots = append(roots, *p)
	}
	return roots
}

// ═══════════════════════════════════════════
// Admin Handlers — Users
// ═══════════════════════════════════════════

func (h *Handler) ListUsers(c *gin.Context) {
	users := h.repo.GetUsers()
	h.repo.FillUserRoles(users)
	response.OK(c, users)
}

func (h *Handler) CreateUser(c *gin.Context) {
	var req struct {
		Username string   `json:"username"`
		Password string   `json:"password"`
		Name     string   `json:"name"`
		Email    string   `json:"email,omitempty"`
		Phone    string   `json:"phone,omitempty"`
		RoleID   string   `json:"roleId"`
		DeptID   string   `json:"deptId"`
		RoleIDs  []string `json:"roleIds"` // 附加角色（不含主角色）
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if req.Username == "" || req.Password == "" || req.Name == "" {
		response.Fail(c, http.StatusBadRequest, "用户名、密码和姓名不能为空")
		return
	}
	if err := auth.ValidatePasswordPolicy(req.Password); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	if existing := h.repo.GetUserByUsername(req.Username); existing != nil {
		response.Fail(c, http.StatusBadRequest, "用户名已存在")
		return
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "密码加密失败")
		return
	}

	user := model.User{
		ID:                 fmt.Sprintf("user-%d", time.Now().UnixNano()),
		Username:           req.Username,
		Password:           hashedPassword,
		Name:               req.Name,
		Email:              req.Email,
		Phone:              req.Phone,
		RoleID:             req.RoleID,
		DeptID:             req.DeptID,
		Status:             1,
		IsAdmin:            false,
		MustChangePassword: true, // 管理员创建的账号首次登录强制改密（设计文档 §5.1）
	}
	if user.RoleID != "" {
		role := h.repo.GetRole(user.RoleID)
		if role != nil {
			user.RoleName = role.Name
		}
	}
	h.repo.CreateUser(user)

	// 写入多角色（主角色 + 附加角色）
	operator := c.MustGet("user").(*model.User)
	allRoleIDs := append([]string{}, req.RoleID)
	allRoleIDs = append(allRoleIDs, req.RoleIDs...)
	if err := h.repo.SetUserRoles(user.ID, allRoleIDs, req.RoleID, operator.ID); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	InvalidatePermCache(user.ID)
	h.repo.FillUserRole(&user)
	response.Created(c, user)
}

func (h *Handler) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	// Hash password if provided
	if rawPwd, ok := updates["password"]; ok {
		if pwdStr, ok := rawPwd.(string); ok && pwdStr != "" {
			if err := auth.ValidatePasswordPolicy(pwdStr); err != nil {
				response.Fail(c, http.StatusBadRequest, err.Error())
				return
			}
			hashed, err := auth.HashPassword(pwdStr)
			if err != nil {
				response.Fail(c, http.StatusInternalServerError, "密码加密失败")
				return
			}
			updates["password"] = hashed
			// 管理员重置他人密码 → 下次登录强制改密（设计文档 §5.1）
			currentUser := c.MustGet("user").(*model.User)
			if currentUser.ID != id {
				updates["must_change_password"] = true
			}
		} else {
			// Empty password = don't change
			delete(updates, "password")
		}
	}

	// Extract multi-role payload (not a users table column)
	var rawRoleIDs []string
	if raw, ok := updates["roleIds"]; ok {
		delete(updates, "roleIds")
		if list, ok := raw.([]interface{}); ok {
			for _, item := range list {
				if s, ok := item.(string); ok && s != "" {
					rawRoleIDs = append(rawRoleIDs, s)
				}
			}
		}
	}

	// Sync roleName when roleId changes
	if rawRoleID, ok := updates["roleId"]; ok {
		if roleIDStr, ok := rawRoleID.(string); ok && roleIDStr != "" {
			role := h.repo.GetRole(roleIDStr)
			if role != nil {
				updates["roleName"] = role.Name
			}
		}
	}

	// Prevent escalating self to admin or demoting self
	if _, ok := updates["isAdmin"]; ok {
		currentUser := c.MustGet("user").(*model.User)
		if currentUser.ID == id {
			delete(updates, "isAdmin")
		}
	}

	if len(updates) > 0 && !h.repo.UpdateUser(id, updates) {
		response.NotFound(c, "用户不存在")
		return
	}

	// 应用多角色变更：显式传了 roleIds，或变更了主角色 roleId
	if rawRoleIDs != nil || updates["roleId"] != nil {
		target := h.repo.GetUserByID(id)
		if target == nil {
			response.NotFound(c, "用户不存在")
			return
		}
		primary := target.RoleID
		if roleIDStr, ok := updates["roleId"].(string); ok && roleIDStr != "" {
			primary = roleIDStr
		}
		allRoleIDs := append([]string{}, primary)
		allRoleIDs = append(allRoleIDs, rawRoleIDs...)
		operator := c.MustGet("user").(*model.User)
		if err := h.repo.SetUserRoles(id, allRoleIDs, primary, operator.ID); err != nil {
			response.Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		InvalidatePermCache(id)
	}

	user := h.repo.GetUserByID(id)
	h.repo.FillUserRole(user)
	response.OK(c, user)
}

func (h *Handler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	user := h.repo.GetUserByID(id)
	if user == nil {
		response.NotFound(c, "用户不存在")
		return
	}
	if user.IsAdmin {
		response.Fail(c, http.StatusForbidden, "不能删除管理员账号")
		return
	}
	h.repo.DeleteUser(id)
	h.repo.DeleteUserRoles(id)
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Admin Handlers — Departments（数据权限 §4.3）
// ═══════════════════════════════════════════

func (h *Handler) ListDepartments(c *gin.Context) {
	response.OK(c, h.repo.GetDepartments())
}

func (h *Handler) CreateDepartment(c *gin.Context) {
	var dept model.Department
	if err := c.ShouldBindJSON(&dept); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if dept.Name == "" {
		response.Fail(c, http.StatusBadRequest, "部门名称不能为空")
		return
	}
	if dept.ID == "" {
		dept.ID = fmt.Sprintf("dept-%d", time.Now().UnixNano())
	}
	h.repo.CreateDepartment(dept)
	response.Created(c, dept)
}

func (h *Handler) UpdateDepartment(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateDepartment(id, updates) {
		response.NotFound(c, "部门不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteDepartment(c *gin.Context) {
	id := c.Param("id")
	if h.repo.CountUsersInDept(id) > 0 {
		response.Fail(c, http.StatusBadRequest, "部门下仍有用户，不能删除")
		return
	}
	if !h.repo.DeleteDepartment(id) {
		response.NotFound(c, "部门不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Admin Handlers — Roles
// ═══════════════════════════════════════════

func (h *Handler) ListRoles(c *gin.Context) {
	response.OK(c, h.repo.GetRoles())
}

func (h *Handler) GetHealthScoreConfig(c *gin.Context) {
	response.OK(c, h.repo.GetHealthScoreConfig())
}

func (h *Handler) UpdateHealthScoreConfig(c *gin.Context) {
	var body struct {
		CompletenessWeight int    `json:"completenessWeight"`
		FollowUpWeight     int    `json:"followUpWeight"`
		ActivityWeight     int    `json:"activityWeight"`
		OpportunityWeight  int    `json:"opportunityWeight"`
		FollowUpThresholds string `json:"followUpThresholds"`
		ActivityThresholds string `json:"activityThresholds"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	updates := map[string]interface{}{
		"completeness_weight": body.CompletenessWeight,
		"follow_up_weight":    body.FollowUpWeight,
		"activity_weight":     body.ActivityWeight,
		"opportunity_weight":  body.OpportunityWeight,
	}
	if body.FollowUpThresholds != "" {
		updates["follow_up_thresholds"] = body.FollowUpThresholds
	}
	if body.ActivityThresholds != "" {
		updates["activity_thresholds"] = body.ActivityThresholds
	}
	h.repo.UpdateHealthScoreConfig(updates)
	response.OK(c, h.repo.GetHealthScoreConfig())
}

// validDataScopes 角色数据范围合法值（设计文档 §4.3）
var validDataScopes = map[string]bool{
	model.DataScopeSelf: true, model.DataScopeDept: true, model.DataScopeAllRead: true,
	model.DataScopeAll: true, model.DataScopeDomain: true,
}

func (h *Handler) CreateRole(c *gin.Context) {
	var role model.Role
	if err := c.ShouldBindJSON(&role); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if role.Name == "" || role.Code == "" {
		response.Fail(c, http.StatusBadRequest, "角色名称和编码不能为空")
		return
	}
	if role.Level < 0 || role.Level > model.RoleLevelOperator {
		response.Fail(c, http.StatusBadRequest, "角色层级必须为 L1-L5")
		return
	}
	if role.DataScope == "" {
		role.DataScope = model.DataScopeSelf
	}
	if !validDataScopes[role.DataScope] {
		response.Fail(c, http.StatusBadRequest, "数据范围必须为 SELF/DEPT/ALL_READ/ALL/DOMAIN")
		return
	}
	if role.ID == "" {
		role.ID = fmt.Sprintf("role-%d", time.Now().UnixNano())
	}
	role.Status = 1
	role.CreatedAt = time.Now()
	h.repo.CreateRole(role)
	response.Created(c, role)
}

func (h *Handler) UpdateRole(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if raw, ok := updates["level"]; ok {
		level, ok := raw.(float64)
		if !ok || level < 0 || int(level) > model.RoleLevelOperator {
			response.Fail(c, http.StatusBadRequest, "角色层级必须为 L1-L5")
			return
		}
		updates["level"] = int(level)
	}
	if raw, ok := updates["dataScope"]; ok {
		scope, _ := raw.(string)
		if !validDataScopes[scope] {
			response.Fail(c, http.StatusBadRequest, "数据范围必须为 SELF/DEPT/ALL_READ/ALL/DOMAIN")
			return
		}
		updates["data_scope"] = scope
		delete(updates, "dataScope")
	}
	if !h.repo.UpdateRole(id, updates) {
		response.NotFound(c, "角色不存在")
		return
	}
	response.OK(c, h.repo.GetRole(id))
}

func (h *Handler) DeleteRole(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.DeleteRole(id) {
		response.NotFound(c, "角色不存在")
		return
	}
	response.OK(c, nil)
}

// GetUserRoles 查询用户的多角色授权（管理端）
func (h *Handler) GetUserRoles(c *gin.Context) {
	id := c.Param("id")
	if h.repo.GetUserByID(id) == nil {
		response.NotFound(c, "用户不存在")
		return
	}
	response.OK(c, gin.H{
		"assignments": h.repo.GetUserRoleAssignments(id),
		"roles":       h.repo.GetUserRoles(id),
		"level":       h.repo.GetUserLevel(id),
	})
}

// SetUserRoles 全量替换用户的多角色（管理端）
func (h *Handler) SetUserRoles(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		RoleIDs       []string `json:"roleIds"`
		PrimaryRoleID string   `json:"primaryRoleId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	operator := c.MustGet("user").(*model.User)
	if err := h.repo.SetUserRoles(id, req.RoleIDs, req.PrimaryRoleID, operator.ID); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	InvalidatePermCache(id)
	user := h.repo.GetUserByID(id)
	h.repo.FillUserRole(user)
	response.OK(c, user)
}

func (h *Handler) ListMenus(c *gin.Context) {
	menus := h.buildMenuTree(h.repo.GetMenus())
	response.OK(c, menus)
}

// ═══════════════════════════════════════════
// Business Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetCustomers(c *gin.Context) {
	customers := h.repo.GetCustomers(h.dataScope(c))
	h.maskCustomers(c, customers)
	response.OK(c, customers)
}

func (h *Handler) GetCustomer(c *gin.Context) {
	cust := h.repo.GetCustomerOwnedBy(c.Param("id"), h.dataScope(c))
	if cust == nil {
		response.NotFound(c, "customer not found")
		return
	}
	h.maskCustomer(c, cust)
	response.OK(c, cust)
}

func (h *Handler) GetOpportunities(c *gin.Context) {
	response.OK(c, h.repo.GetOpportunities(h.dataScope(c)))
}

func (h *Handler) GetOpportunity(c *gin.Context) {
	opp := h.repo.GetOpportunityOwnedBy(c.Param("id"), h.dataScope(c))
	if opp == nil {
		response.NotFound(c, "opportunity not found")
		return
	}
	response.OK(c, opp)
}

func (h *Handler) GetContracts(c *gin.Context) {
	contracts := h.repo.GetContracts(h.dataScope(c))
	h.maskContracts(c, contracts)
	response.OK(c, contracts)
}

func (h *Handler) GetContract(c *gin.Context) {
	contract := h.repo.GetContractOwnedBy(c.Param("id"), h.dataScope(c))
	if contract == nil {
		response.NotFound(c, "contract not found")
		return
	}
	h.maskContract(c, contract)
	response.OK(c, contract)
}

func (h *Handler) AdvanceContract(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	// P0 修复:advance 原先用 GetContract(无数据范围)且无状态守卫,
	// 任何 contract:edit 用户可 pending→approved 跳过审批流、signed→completed 跳过回款校验。
	before := h.repo.GetContractOwnedBy(id, h.dataScope(c))
	if before == nil {
		response.NotFound(c, "合同不存在或无权访问")
		return
	}
	// 守卫 1:pending→approved 只能经审批回调(executeApprovalBusinessAction),advance 一律拒绝
	if before.Status == "pending" {
		response.Fail(c, http.StatusForbidden, "合同审批中:approved 状态仅能由审批流通过后设置,不可手工推进")
		return
	}
	// 守卫 1.5(P1):电子签合同 sealing→signed 只能由电签完成回调(CompleteESign CAS)写入,
	// 防止电签进行中被人手工盲推绕过签署确认;线下用印/纸质合同仍可手工推进
	if before.Status == "sealing" && before.SignMethod == "electronic" {
		response.Fail(c, http.StatusForbidden, "电子签署进行中:请等待电签完成,不可手工推进")
		return
	}
	// 守卫 2:signed→completed 须回款结清(与订单 completed 的回款判断对齐)
	if before.Status == "signed" {
		paid := 0.0
		for _, p := range h.repo.GetPaymentRecords(id) {
			if p.Status == "confirmed" || p.Status == "paid" {
				paid += p.Amount
			}
		}
		if before.Amount > 0 && paid < float64(before.Amount)-0.005 {
			response.Fail(c, http.StatusBadRequest, fmt.Sprintf("回款未结清(已回款 %.0f / 合同 %.0f),不可推进为 completed", paid, before.Amount))
			return
		}
	}
	if !h.repo.AdvanceContractStatus(id) {
		response.Fail(c, http.StatusBadRequest, "状态推进失败(终态或并发冲突)")
		return
	}
	after := h.repo.GetContract(id)
	// 状态进入 signed：回填签署日期并触发签署事件（验收场景 5）
	if before.Status != "signed" && after != nil && after.Status == "signed" {
		if after.SignDate == "" {
			h.repo.UpdateContract(id, map[string]interface{}{"sign_date": time.Now().Format("2006-01-02")})
			after.SignDate = time.Now().Format("2006-01-02")
		}
		h.onContractSigned(after)
	}
	// P0 修复补充:推进留痕(原 advance 无任何审计记录)
	if after != nil {
		h.repo.CreateActivity(model.Activity{
			ID: newSeqID("act"), UserID: user.ID,
			Type: "contract_advance", Icon: "→",
			Text: fmt.Sprintf("合同「%s」状态推进 %s → %s", before.Name, before.Status, after.Status), Time: "刚刚",
		})
	}
	response.OK(c, nil)
}

func (h *Handler) GetTodos(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	if user.IsAdmin {
		response.OK(c, h.repo.GetTodos())
		return
	}
	var filtered []model.Todo
	for _, t := range h.repo.GetTodos() {
		if t.UserID == user.ID || t.UserID == "" {
			filtered = append(filtered, t)
		}
	}
	response.OK(c, filtered)
}

func (h *Handler) ToggleTodo(c *gin.Context) {
	id := c.Param("id")
	// H1 子资源权限：检查 Todo 所有权
	user := c.MustGet("user").(*model.User)
	scope := h.dataScope(c)
	if scope.Mode != model.DataScopeAll {
		var todo model.Todo
		if err := h.repo.DB().Where("id = ?", id).First(&todo).Error; err != nil {
			response.NotFound(c, "待办不存在")
			return
		}
		if scope.Mode == model.DataScopeDept {
			found := false
			for _, uid := range scope.UserIDs {
				if uid == todo.UserID {
					found = true
					break
				}
			}
			if !found {
				response.Fail(c, http.StatusForbidden, "无权操作他人数据")
				return
			}
		} else if todo.UserID != user.ID {
			response.Fail(c, http.StatusForbidden, "无权操作他人数据")
			return
		}
	}
	h.repo.ToggleTodo(id)
	response.OK(c, nil)
}

func (h *Handler) GetActivities(c *gin.Context) {
	// H1 数据范围：根据用户权限过滤活动记录
	response.OK(c, h.repo.GetActivitiesByScope(h.dataScope(c)))
}

func (h *Handler) GetApprovals(c *gin.Context) {
	status := c.Query("status")
	user := c.MustGet("user").(*model.User)
	// L2 数据范围：管理员/高管可见全部；普通用户仅可见本人提交的与本人参与审批的
	if h.canActSingleLevelApproval(user) {
		response.OK(c, h.repo.GetApprovalsByStatus(status))
		return
	}
	response.OK(c, h.repo.GetApprovalsInvolved(user.ID, status))
}

// DeleteApproval 删除审批及其多级步骤（仅管理员）
func (h *Handler) DeleteApproval(c *gin.Context) {
	id := c.Param("id")
	if h.repo.GetApprovalByID(id) == nil {
		response.NotFound(c, "审批项不存在")
		return
	}
	h.repo.DeleteApprovalSteps(id)
	h.repo.RemoveApproval(id)
	response.OK(c, nil)
}

// CreateApprovalRequest is the payload for creating an approval
type CreateApprovalRequest struct {
	Title        string `json:"title" binding:"required"`
	Desc         string `json:"desc"`
	Type         string `json:"type"`
	ResourceID   string `json:"resourceId"`
	ResourceType string `json:"resourceType"`
	Payload      string `json:"payload"` // JSON string for business action data
}

func (h *Handler) CreateApproval(c *gin.Context) {
	var req CreateApprovalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误：标题不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	// 业务审批必须通过对应资源的提审入口，那里负责权限、状态和服务端 payload。
	// 仅检查资源存在不足以防止借通用审批绕过业务阶段门或回写他人数据。
	if req.ResourceType != "" || req.ResourceID != "" {
		response.Fail(c, http.StatusBadRequest, "业务审批请从对应合同、报价或项目等业务页面发起")
		return
	}
	approval := model.Approval{
		ID:            fmt.Sprintf("appr-%d", time.Now().UnixNano()),
		Title:         req.Title,
		Desc:          req.Desc,
		Status:        "pending",
		Type:          req.Type,
		ResourceID:    req.ResourceID,
		ResourceType:  req.ResourceType,
		ApplicantID:   user.ID,
		ApplicantName: user.Name,
		Payload:       req.Payload,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	// 创建审批并匹配流程；流程匹配但解析失败时整体失败（禁止静默降级单级）
	if err := h.createApprovalWithFlow(&approval); err != nil {
		response.Fail(c, http.StatusInternalServerError, "提交审批失败："+err.Error())
		return
	}
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "approve", Icon: "→", Text: fmt.Sprintf("提交审批「%s」", req.Title), Time: "刚刚",
	})
	response.Created(c, approval)
}

// findActableStep 查找当前用户可处理的步骤：本人 pending 步骤优先，管理员可处理任意首个 pending 步骤
func (h *Handler) findActableStep(approvalID string, user *model.User) *model.ApprovalStep {
	steps := h.repo.GetApprovalSteps(approvalID)
	var firstPending *model.ApprovalStep
	for i := range steps {
		if steps[i].Status != "pending" {
			continue
		}
		if steps[i].ApproverID == user.ID {
			return &steps[i]
		}
		if firstPending == nil {
			firstPending = &steps[i]
		}
	}
	if user.IsAdmin {
		return firstPending
	}
	return nil
}

// canActSingleLevelApproval L2：无流程节点的单级审批仅管理层可处理
func (h *Handler) canActSingleLevelApproval(user *model.User) bool {
	if user.IsAdmin {
		return true
	}
	switch user.RoleID {
	case "role-director", "role-ceo", "role-finance":
		return true
	}
	return false
}

// isSelfApproval P2 maker-checker：判断是否为申请人处理本人提交的审批。
// 管理员豁免（运营/演示场景需要管理员兜底处理）。
func (h *Handler) isSelfApproval(approval *model.Approval, user *model.User) bool {
	return approval.ApplicantID != "" && approval.ApplicantID == user.ID && !user.IsAdmin
}

func (h *Handler) ApproveApproval(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)

	approval := h.repo.GetApprovalByID(id)
	if approval == nil {
		response.NotFound(c, "审批项不存在")
		return
	}
	if approval.Status != "pending" {
		response.Fail(c, http.StatusBadRequest, "该审批已处理")
		return
	}
	// P2 maker-checker：申请人不得批准本人提交的审批（管理员豁免，保障运营/演示干预）
	if h.isSelfApproval(approval, user) {
		response.Fail(c, http.StatusForbidden, "禁止自审自批：申请人不能批准本人提交的审批")
		return
	}

	// Parse comment from body
	var body struct {
		Comment string `json:"comment"`
	}
	c.ShouldBindJSON(&body)

	// 多级审批：路由到当前用户可处理的步骤
	if steps := h.repo.GetApprovalSteps(id); len(steps) > 0 {
		step := h.findActableStep(id, user)
		if step == nil {
			response.Fail(c, http.StatusForbidden, "当前审批节点不是您的待办")
			return
		}
		h.actStepInternal(c, approval, step, "approve", body.Comment, user)
		return
	}

	// L2：单级（无流程节点）审批仅管理层可处理，防止任意登录用户越权审批
	if !user.IsAdmin && ((approval.ApproverID != "" && approval.ApproverID != user.ID) || (approval.ApproverID == "" && !h.canActSingleLevelApproval(user))) {
		response.Fail(c, http.StatusForbidden, "无审批权限：仅指定审批人或管理层可处理")
		return
	}
	h.finishSingleApproval(c, approval, "approved", body.Comment, user)
}

func (h *Handler) RejectApproval(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)

	approval := h.repo.GetApprovalByID(id)
	if approval == nil {
		response.NotFound(c, "审批项不存在")
		return
	}
	if approval.Status != "pending" {
		response.Fail(c, http.StatusBadRequest, "该审批已处理")
		return
	}

	var body struct {
		Comment string `json:"comment"`
	}
	c.ShouldBindJSON(&body)

	// 多级审批：路由到当前用户可处理的步骤
	if steps := h.repo.GetApprovalSteps(id); len(steps) > 0 {
		step := h.findActableStep(id, user)
		if step == nil {
			response.Fail(c, http.StatusForbidden, "当前审批节点不是您的待办")
			return
		}
		h.actStepInternal(c, approval, step, "reject", body.Comment, user)
		return
	}

	// L2：单级（无流程节点）审批仅管理层可处理，防止任意登录用户越权审批
	if !user.IsAdmin && ((approval.ApproverID != "" && approval.ApproverID != user.ID) || (approval.ApproverID == "" && !h.canActSingleLevelApproval(user))) {
		response.Fail(c, http.StatusForbidden, "无审批权限：仅指定审批人或管理层可处理")
		return
	}
	h.finishSingleApproval(c, approval, "rejected", body.Comment, user)
}

// revertBusinessOnReject 审批否决后的业务状态回退：
// 报价 → draft（#189 规则4）；投标决策 → draft（#211）；合同签署 → draft（#293）
func (h *Handler) revertBusinessOnReject(approval *model.Approval) {
	switch approval.ResourceType {
	case "quotation":
		h.repo.UpdateQuotationStatus(approval.ResourceID, "draft")
	case "bid_project":
		if approval.Type == "bid_decision" {
			h.repo.UpdateBidProject(approval.ResourceID, map[string]interface{}{"status": "draft"})
		}
	case "contract":
		if approval.Type == "contract_sign" {
			h.repo.UpdateContract(approval.ResourceID, map[string]interface{}{"status": "draft"})
		}
	case "order":
		if approval.Type == "order_confirm" {
			prev := "draft"
			if approval.Payload != "" {
				var pl struct {
					PrevStatus string `json:"prevStatus"`
				}
				if json.Unmarshal([]byte(approval.Payload), &pl) == nil && pl.PrevStatus != "" {
					prev = pl.PrevStatus
				}
			}
			h.repo.UpdateOrder(approval.ResourceID, map[string]interface{}{"status": prev})
		}
	case "invoice":
		if approval.Type == "invoice_issue" {
			h.repo.UpdateInvoice(approval.ResourceID, map[string]interface{}{"status": "draft"})
		}
	case "project":
		if approval.Type == "project_initiation" {
			// Sprint3 L5：立项审批驳回 → initiation_rejected（可整改后重新提交）
			h.repo.UpdateProject(approval.ResourceID, map[string]interface{}{"status": "initiation_rejected"})
		}
	case "opportunity":
		// 阶段 4：关闭/转交审批驳回 → 清除挂起标记，商机保持原状态
		if approval.Type == "opportunity_stage" {
			h.repo.UpdateOpportunity(approval.ResourceID, map[string]interface{}{"close_approval_status": "rejected"})
		}
		if approval.Type == "opportunity_transfer" {
			h.repo.UpdateOpportunity(approval.ResourceID, map[string]interface{}{"transfer_approval_status": "rejected"})
		}
	}
}

// GetOpportunityStages returns the stage pipeline configuration
func (h *Handler) GetOpportunityStages(c *gin.Context) {
	response.OK(c, model.GetOpportunityStages())
}

// MoveOpportunityStage handles stage change for an opportunity
func (h *Handler) MoveOpportunityStage(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Stage   string `json:"stage" binding:"required"`
		Comment string `json:"comment"` // 看板确认弹窗的推进备注（P1-bug 修复：此前被前端丢弃）
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "阶段不能为空")
		return
	}

	// Validate stage
	stages := model.GetOpportunityStages()
	valid := false
	for _, s := range stages {
		if s.Key == req.Stage {
			valid = true
			break
		}
	}
	if !valid {
		response.Fail(c, http.StatusBadRequest, "无效的阶段")
		return
	}

	// Check if opportunity is already terminal
	opp := h.repo.GetOpportunityOwnedBy(id, h.dataScope(c))
	if opp == nil {
		response.NotFound(c, "商机不存在")
		return
	}
	for _, s := range stages {
		if s.Key == opp.Stage && s.IsTerminal {
			response.Fail(c, http.StatusBadRequest, "已关闭的商机不可移动阶段")
			return
		}
	}

	fromStage := opp.Stage

	// 阶段 4：关闭审批约束——赢单/输单不直接移动，改走审批
	if req.Stage == "closed_won" || req.Stage == "closed_lost" {
		user := c.MustGet("user").(*model.User)
		if opp.CloseApprovalStatus == "pending" {
			response.Fail(c, http.StatusBadRequest, "已有关闭审批在途，请等待审批结果")
			return
		}
		appr, err := h.submitCloseApproval(opp, req.Stage, map[string]interface{}{"comment": req.Comment}, user)
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, "提交关闭审批失败："+err.Error())
			return
		}
		response.OK(c, map[string]interface{}{"pendingApproval": appr})
		return
	}

	if !h.repo.MoveOpportunityStage(id, req.Stage) {
		response.NotFound(c, "商机不存在")
		return
	}

	user := c.MustGet("user").(*model.User)
	// 自动记录阶段历史（OPP-07 阶段推进记录；备注落入 reason 字段）
	now := time.Now().Format(time.RFC3339)
	h.repo.CreateStageHistory(model.OpportunityStageHistory{
		ID:            fmt.Sprintf("sh-%d", time.Now().UnixNano()),
		OpportunityID: id,
		FromStage:     fromStage,
		ToStage:       req.Stage,
		Reason:        req.Comment,
		OperatorID:    user.ID,
		OperatorName:  user.Name,
		OperatedAt:    now,
		CreatedAt:     now,
	})
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "update", Icon: "→", Text: fmt.Sprintf("将商机「%s」推进至 %s", opp.Name, req.Stage), Time: "刚刚",
	})

	// 赢单级联（合同草稿+伙伴分成）由审批通过回调 applyClosedWonCascade 统一执行，
	// closed_won 在本端点已前置转入审批分支，此处不再重复处理（原分支为不可达死代码，已清理）
	h.recalcWinRate(id)
	response.OK(c, h.repo.GetOpportunityOwnedBy(id, h.dataScope(c)))
}

// applyClosedWonCascade 赢单级联（L1 主链路）：幂等创建合同草稿 + 结算伙伴分成。
// 商机 MoveOpportunityStage 与投标中标 AdvanceBid 共用，避免中标路径断链。
// P1：建合同草稿与伙伴分成写入同事务，任一失败整体回滚，避免赢单后数据不一致。
// 返回合同草稿（新建或已存在），供调用方回写关联。
func (h *Handler) applyClosedWonCascade(opp *model.Opportunity) *model.Contract {
	var draft *model.Contract
	var createdDraft bool
	var commissionNotified bool
	var commissionAmount float64
	var commissionRate float64
	var partnerName string

	err := h.repo.Transaction(func(tx *repository.Repository) error {
		if existing := tx.GetContractByOpportunityID(opp.ID); existing != nil {
			draft = existing
		} else {
			now := time.Now().Format("2006-01-02")
			month := time.Now().Format("200601")
			c := model.Contract{
				ID:            fmt.Sprintf("cont-%d", time.Now().UnixNano()),
				Code:          fmt.Sprintf("CON-%s-%04d", month, tx.NextBizNumber("contract", month)),
				Name:          opp.Name + "合同",
				CustomerID:    opp.CustomerID,
				CustomerName:  opp.CustomerName,
				Amount:        opp.Amount,
				Status:        "draft",
				Owner:         opp.Owner,
				OwnerID:       opp.OwnerID,
				OpportunityID: opp.ID,
				CreatedAt:     now,
			}
			// P1：写入错误上抛，事务回滚，禁止静默丢失赢单合同草稿
			if err := tx.CreateContract(c); err != nil {
				return fmt.Errorf("赢单生成合同草稿失败: %w", err)
			}
			draft = &c
			createdDraft = true
		}

		// 阶段四补强（#119）：赢单自动结算合作伙伴分成（同一商机幂等：已有分成记录则跳过）
		if opp.PartnerID != "" {
			already := false
			for _, pc := range tx.GetPartnerCommissions("") {
				if pc.OpportunityID == opp.ID {
					already = true
					break
				}
			}
			if !already {
				if partner := tx.GetPartner(opp.PartnerID); partner != nil && partner.CommissionRate > 0 {
					commissionAmount = float64(opp.Amount) * partner.CommissionRate / 100.0
					commissionRate = partner.CommissionRate
					partnerName = partner.Name
					if err := tx.CreatePartnerCommission(model.PartnerCommission{
						PartnerID:       partner.ID,
						OpportunityID:   opp.ID,
						OpportunityName: opp.Name,
						Amount:          commissionAmount,
						Rate:            partner.CommissionRate,
					}); err != nil {
						return fmt.Errorf("伙伴分成生成失败: %w", err)
					}
					commissionNotified = true
				}
			}
		}
		return nil
	})
	if err != nil {
		log.Printf("[P1] 赢单级联事务失败 opportunity=%s: %v", opp.ID, err)
		h.notifyUser(opp.OwnerID, "system", "P0",
			"赢单联动失败",
			fmt.Sprintf("商机「%s」赢单联动处理失败：%s，请联系管理员检查", opp.Name, err.Error()),
			fmt.Sprintf("/opportunities/%s", opp.ID), opp.ID, "opportunity")
		return nil
	}

	// 事务提交成功后再发通知
	if createdDraft {
		h.notifyUser(opp.OwnerID, "contract", "P2",
			"已自动生成合同草稿",
			fmt.Sprintf("商机「%s」赢单，系统已生成合同草稿，请完善条款并发起审批", opp.Name),
			fmt.Sprintf("/contracts/%s", draft.ID), draft.ID, "contract")
	}
	if commissionNotified {
		h.notifyUser(opp.OwnerID, "system", "P2",
			"伙伴分成已生成",
			fmt.Sprintf("商机「%s」赢单，已为伙伴「%s」生成待结算分成 ¥%.0f（比例 %.1f%%）", opp.Name, partnerName, commissionAmount, commissionRate),
			"/partners", opp.PartnerID, "partner")
	}
	return draft
}

func (h *Handler) GetInsights(c *gin.Context) {
	opps := h.repo.GetOpportunities(repository.AllScope())
	contracts := h.repo.GetContracts(repository.AllScope())

	// 收入口径修复(P0):赢单商机金额与 signed/completed 合同金额来自同一条数据
	// (赢单级联用商机金额生成合同草稿),两者相加导致收入翻倍。
	// 现采用「合同口径唯一」:收入只认已签署/已完成合同,商机侧仅统计赢单/丢单数量。
	totalRevenue := 0.0
	wonCount := 0
	lostCount := 0
	for _, o := range opps {
		if o.Stage == "closed_won" {
			wonCount++
		}
		if o.Stage == "closed_lost" {
			lostCount++
		}
	}
	for _, ct := range contracts {
		if ct.Status == "signed" || ct.Status == "completed" {
			totalRevenue += ct.Amount
		}
	}

	activeOpps := 0
	for _, o := range opps {
		if o.Stage != "closed_won" && o.Stage != "closed_lost" {
			activeOpps++
		}
	}

	totalDeals := wonCount + lostCount
	winRate := 0
	if totalDeals > 0 {
		winRate = wonCount * 100 / totalDeals
	}

	avgDealSize := 0.0
	if activeOpps+wonCount > 0 {
		total := 0.0
		for _, o := range opps {
			if o.Stage != "closed_lost" {
				total += o.Amount
			}
		}
		avgDealSize = total / float64(activeOpps+wonCount)
	}

	// ── avgCycle: average days from createdAt to closed for won deals ──
	avgCycle := 0
	cycleDays := 0
	cycleCount := 0
	for _, o := range opps {
		if o.Stage == "closed_won" && o.CreatedAt != "" && o.UpdatedAt != "" {
			ct, err1 := time.Parse("2006-01-02", o.CreatedAt[:10])
			ut, err2 := time.Parse("2006-01-02", o.UpdatedAt[:10])
			if err1 == nil && err2 == nil {
				days := int(ut.Sub(ct).Hours() / 24)
				if days >= 0 {
					cycleDays += days
					cycleCount++
				}
			}
		}
	}
	if cycleCount > 0 {
		avgCycle = cycleDays / cycleCount
	}

	// ── Funnel data ──
	type funnelItem struct {
		Key    string  `json:"key"`
		Count  int     `json:"count"`
		Amount float64 `json:"amount"`
	}
	funnelStages := []string{"discovery", "qualification", "proposal", "negotiation", "closed_won", "closed_lost"}
	funnel := make([]funnelItem, 0, len(funnelStages))
	for _, s := range funnelStages {
		fi := funnelItem{Key: s}
		for _, o := range opps {
			if o.Stage == s {
				fi.Count++
				fi.Amount += o.Amount
			}
		}
		funnel = append(funnel, fi)
	}

	// ── Revenue trend (last 6 months from contracts) ──
	// 修复 F13：统一统计口径，仅统计 signed/completed 合同，与 totalRevenue 一致
	type trendItem struct {
		Month  string  `json:"month"`
		Amount float64 `json:"amount"`
	}
	monthMap := map[string]float64{}
	for _, ct := range contracts {
		if ct.Status != "signed" && ct.Status != "completed" {
			continue // 跳过 draft/canceled 等非生效状态
		}
		date := ct.SignDate
		if date == "" {
			date = ct.StartDate
		}
		if date == "" {
			date = ct.CreatedAt
		}
		if len(date) >= 7 {
			month := date[:7]
			monthMap[month] += ct.Amount
		}
	}
	trend := make([]trendItem, 0, 6)
	for m, amt := range monthMap {
		trend = append(trend, trendItem{Month: m, Amount: amt})
	}
	sort.Slice(trend, func(i, j int) bool { return trend[i].Month < trend[j].Month })
	if len(trend) > 6 {
		trend = trend[len(trend)-6:]
	}

	// ── Region distribution (from customers) ──
	customers := h.repo.GetCustomers(repository.AllScope())
	type regionItem struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	regionMap := map[string]int{}
	for _, cu := range customers {
		r := cu.Region
		if r == "" {
			r = "其他"
		}
		regionMap[r]++
	}
	regions := make([]regionItem, 0, len(regionMap))
	for name, count := range regionMap {
		regions = append(regions, regionItem{Name: name, Count: count})
	}
	sort.Slice(regions, func(i, j int) bool { return regions[i].Count > regions[j].Count })

	// ── Top deals ──
	type dealItem struct {
		ID     string  `json:"id"`
		Name   string  `json:"name"`
		Amount float64 `json:"amount"`
		Stage  string  `json:"stage"`
	}
	sortedOpps := make([]model.Opportunity, len(opps))
	copy(sortedOpps, opps)
	sort.Slice(sortedOpps, func(i, j int) bool { return sortedOpps[i].Amount > sortedOpps[j].Amount })
	topDeals := make([]dealItem, 0, 5)
	for i, o := range sortedOpps {
		if i >= 5 {
			break
		}
		topDeals = append(topDeals, dealItem{ID: o.ID, Name: o.Name, Amount: o.Amount, Stage: o.Stage})
	}

	// ── Customer health distribution ──
	type healthItem struct {
		Key   string `json:"key"`
		Count int    `json:"count"`
	}
	healthMap := map[string]int{}
	for _, cu := range customers {
		h := "unknown"
		if cu.HealthScore >= 80 {
			h = "excellent"
		} else if cu.HealthScore >= 60 {
			h = "good"
		} else if cu.HealthScore >= 40 {
			h = "normal"
		} else if cu.HealthScore > 0 {
			h = "at_risk"
		}
		healthMap[h]++
	}
	healthDist := make([]healthItem, 0, 5)
	for _, k := range []string{"excellent", "good", "normal", "at_risk", "unknown"} {
		if cnt, ok := healthMap[k]; ok {
			healthDist = append(healthDist, healthItem{Key: k, Count: cnt})
		}
	}

	// ── Rep leaderboard ──
	type repItem struct {
		Name        string  `json:"name"`
		TotalOpps   int     `json:"totalOpps"`
		WonOpps     int     `json:"wonOpps"`
		TotalAmount float64 `json:"totalAmount"`
		WinRate     int     `json:"winRate"`
	}
	repMap := map[string]*repItem{}
	for _, o := range opps {
		owner := o.Owner
		if owner == "" {
			owner = "未分配"
		}
		if _, ok := repMap[owner]; !ok {
			repMap[owner] = &repItem{Name: owner}
		}
		repMap[owner].TotalOpps++
		repMap[owner].TotalAmount += o.Amount
		if o.Stage == "closed_won" {
			repMap[owner].WonOpps++
		}
	}
	reps := make([]repItem, 0, len(repMap))
	for _, r := range repMap {
		if r.TotalOpps > 0 {
			r.WinRate = r.WonOpps * 100 / r.TotalOpps
		}
		reps = append(reps, *r)
	}
	sort.Slice(reps, func(i, j int) bool { return reps[i].TotalAmount > reps[j].TotalAmount })
	if len(reps) > 10 {
		reps = reps[:10]
	}

	// ── Contract status overview ──
	type contractStatusItem struct {
		Key    string  `json:"key"`
		Count  int     `json:"count"`
		Amount float64 `json:"amount"`
	}
	csMap := map[string]*contractStatusItem{}
	for _, ct := range contracts {
		s := ct.Status
		if s == "" {
			s = "draft"
		}
		if _, ok := csMap[s]; !ok {
			csMap[s] = &contractStatusItem{Key: s}
		}
		csMap[s].Count++
		csMap[s].Amount += ct.Amount
	}
	contractStatuses := make([]contractStatusItem, 0, len(csMap))
	for _, v := range csMap {
		contractStatuses = append(contractStatuses, *v)
	}

	// ── Stage conversion rates ──
	type convItem struct {
		Key   string `json:"key"`
		Count int    `json:"count"`
	}
	convStages := []string{"discovery", "qualification", "proposal", "negotiation", "closed_won", "closed_lost"}
	conversions := make([]convItem, 0, len(convStages))
	for _, s := range convStages {
		ci := convItem{Key: s}
		for _, o := range opps {
			if o.Stage == s {
				ci.Count++
			}
		}
		conversions = append(conversions, ci)
	}

	response.OK(c, gin.H{
		"totalRevenue":     totalRevenue,
		"avgDealSize":      avgDealSize,
		"winRate":          winRate,
		"avgCycle":         avgCycle,
		"totalPipeline":    h.calcTotalPipeline(),
		"activeOpps":       activeOpps,
		"wonCount":         wonCount,
		"lostCount":        lostCount,
		"funnel":           funnel,
		"revenueTrend":     trend,
		"regions":          regions,
		"topDeals":         topDeals,
		"healthDist":       healthDist,
		"repLeaderboard":   reps,
		"contractStatuses": contractStatuses,
		"conversions":      conversions,
	})
}

func (h *Handler) calcTotalPipeline() float64 {
	total := 0.0
	for _, o := range h.repo.GetOpportunities(repository.AllScope()) {
		if o.Stage != "closed_won" && o.Stage != "closed_lost" {
			total += o.Amount
		}
	}
	return total
}

// ═══════════════════════════════════════════
// Lead CRUD Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetLeads(c *gin.Context) {
	response.OK(c, h.repo.GetLeads(h.dataScope(c)))
}

func (h *Handler) GetLead(c *gin.Context) {
	lead := h.repo.GetLeadOwnedBy(c.Param("id"), h.dataScope(c))
	if lead == nil {
		response.NotFound(c, "线索不存在")
		return
	}
	response.OK(c, lead)
}

func (h *Handler) CreateLead(c *gin.Context) {
	var lead model.Lead
	if err := c.ShouldBindJSON(&lead); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if lead.CompanyName == "" || lead.ContactName == "" || lead.Phone == "" {
		response.Fail(c, http.StatusBadRequest, "公司名称、联系人和电话不能为空")
		return
	}
	if lead.ID == "" {
		lead.ID = fmt.Sprintf("lead-%d", time.Now().UnixNano())
	}
	if lead.CreatedAt == "" {
		lead.CreatedAt = time.Now().Format("2006-01-02")
	}
	if lead.UpdatedAt == "" {
		lead.UpdatedAt = lead.CreatedAt
	}
	if lead.Status == "" {
		lead.Status = "new"
	}
	user := c.MustGet("user").(*model.User)
	// Auto-assign to creator if source is from sales
	if lead.SourcePrimary == "sales" && lead.Owner == "" {
		lead.Owner = user.Name
		lead.OwnerID = user.ID
		lead.Status = "assigned"
	}

	if err := h.repo.CreateLead(lead); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建线索失败")
		return
	}

	// 增量4 获客线：属性评分 → 规则自动分配（无负责人时）→ MQL 检查
	if created := h.repo.GetLead(lead.ID); created != nil {
		h.rescoreLead(created, "录入属性评分")
		if created.OwnerID == "" {
			h.autoAssignLead(created)
		}
		h.checkAndMarkMQL(created)
		lead = *created
	}

	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "create", Icon: "+", Text: fmt.Sprintf("新建线索「%s」", lead.CompanyName), Time: "刚刚",
	})
	response.Created(c, lead)
}

func (h *Handler) UpdateLead(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	// L2：写侧数据范围校验（补齐线索属主校验缺口）
	if !h.repo.CheckWriteAccess("leads", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	// P0-3：系统专有字段禁止经 PUT 直写（属主须经领取/分配、状态须经培育/转化等专用流程）
	stripProtectedFields(updates,
		"id", "createdAt", "updatedAt", "status",
		"ownerId", "owner", "score", "claimedCount",
		"pooledAt", "claimedAt", "assignedAt", "assignedAtTime",
		"firstResponseAt", "responseMinutes", "responseRemindedLevel",
		"convertedCustId", "convertedOppId", "convertedAt",
		"validated", "verifyMethod", "verifiedAt",
		"autoCompleted", "completedFields", "mqlStatus")
	if !h.repo.UpdateLead(id, updates) {
		response.NotFound(c, "线索不存在")
		return
	}
	response.OK(c, h.repo.GetLeadOwnedBy(id, h.dataScope(c)))
}

func (h *Handler) DeleteLead(c *gin.Context) {
	id := c.Param("id")
	// L2：写侧数据范围校验
	if !h.repo.CheckWriteAccess("leads", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	if !h.repo.DeleteLead(id) {
		response.NotFound(c, "线索不存在")
		return
	}
	response.OK(c, nil)
}

// CheckLeadDuplicate checks for duplicate leads
func (h *Handler) CheckLeadDuplicate(c *gin.Context) {
	phone := c.Query("phone")
	company := c.Query("company")
	if phone == "" && company == "" {
		response.Fail(c, http.StatusBadRequest, "请提供电话或公司名称")
		return
	}
	leads, exists := h.repo.CheckLeadDuplicate(phone, company)
	response.OK(c, gin.H{"exists": exists, "leads": leads})
}

// ── Lead Source & Stage Config ──

func (h *Handler) GetLeadSources(c *gin.Context) {
	response.OK(c, model.GetLeadSources())
}

func (h *Handler) GetLeadStages(c *gin.Context) {
	response.OK(c, model.GetLeadStages())
}

// ── Lead Assignment & Pool ──

func (h *Handler) AssignLead(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		OwnerID   string `json:"ownerId" binding:"required"`
		OwnerName string `json:"ownerName" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.AssignLead(id, req.OwnerID, req.OwnerName) {
		response.NotFound(c, "线索不存在")
		return
	}
	user := c.MustGet("user").(*model.User)
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "assign", Icon: "→", Text: fmt.Sprintf("分配线索给 %s", req.OwnerName), Time: "刚刚",
	})
	response.OK(c, h.repo.GetLead(id))
}

func (h *Handler) GetPoolLeads(c *gin.Context) {
	response.OK(c, h.repo.GetPoolLeads())
}

func (h *Handler) ClaimLead(c *gin.Context) {
	id := c.Param("id")
	user := c.MustGet("user").(*model.User)
	// 公海领取上限（#24）
	cfg := h.repo.GetMAConfig()
	if cfg.ClaimDailyLimit > 0 && h.repo.CountUserClaimsToday(user.ID) >= int64(cfg.ClaimDailyLimit) {
		response.Fail(c, http.StatusBadRequest, fmt.Sprintf("已达今日公海领取上限（%d 条/天）", cfg.ClaimDailyLimit))
		return
	}
	if !h.repo.ClaimLead(id, user.ID, user.Name) {
		response.Fail(c, http.StatusBadRequest, "线索已被领取或不存在")
		return
	}
	h.repo.TouchLeadInteraction(id)
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "claim", Icon: "✋", Text: fmt.Sprintf("从公海领取线索"), Time: "刚刚",
	})
	response.OK(c, h.repo.GetLead(id))
}

func (h *Handler) ReclaimLead(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.ReclaimLead(id) {
		response.NotFound(c, "线索不存在")
		return
	}
	user := c.MustGet("user").(*model.User)
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "update", Icon: "↩", Text: fmt.Sprintf("线索回收至公海"), Time: "刚刚",
	})
	response.OK(c, nil)
}

// ── Lead Scoring ──

func (h *Handler) ScoreLead(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Score int `json:"score" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "评分不能为空")
		return
	}
	if !h.repo.ScoreLead(id, req.Score) {
		response.NotFound(c, "线索不存在")
		return
	}
	response.OK(c, h.repo.GetLead(id))
}

// ── Lead FollowUp ──

func (h *Handler) CreateLeadFollowUp(c *gin.Context) {
	leadID := c.Param("id")
	var fu model.LeadFollowUp
	if err := c.ShouldBindJSON(&fu); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if fu.Content == "" {
		response.Fail(c, http.StatusBadRequest, "跟进内容不能为空")
		return
	}
	if fu.ID == "" {
		fu.ID = fmt.Sprintf("lfu-%d", time.Now().UnixNano())
	}
	if fu.Date == "" {
		fu.Date = time.Now().Format("2006-01-02")
	}
	if !h.repo.AddLeadFollowUp(leadID, fu) {
		response.NotFound(c, "线索不存在")
		return
	}
	h.repo.TouchLeadInteraction(leadID)
	// SLA tracking: record first response time
	lead := h.repo.GetLeadOwnedBy(leadID, repository.AllScope())
	if lead.FirstResponseAt == "" && lead.AssignedAt != "" {
		assignedTime, _ := time.Parse("2006-01-02", lead.AssignedAt)
		now := time.Now()
		minutes := int(now.Sub(assignedTime).Minutes())
		if minutes < 0 {
			minutes = 0
		}
		h.repo.UpdateLead(leadID, map[string]interface{}{
			"first_response_at": now.Format("2006-01-02 15:04"),
			"response_minutes":  minutes,
		})
	}
	user := c.MustGet("user").(*model.User)
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "follow", Icon: "↻", Text: fmt.Sprintf("跟进线索记录"), Time: "刚刚",
	})
	response.Created(c, fu)
}

func (h *Handler) UpdateLeadFollowUp(c *gin.Context) {
	leadID := c.Param("id")
	fuID := c.Param("fuId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateLeadFollowUp(leadID, fuID, updates) {
		response.NotFound(c, "跟进记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteLeadFollowUp(c *gin.Context) {
	leadID := c.Param("id")
	fuID := c.Param("fuId")
	if !h.repo.DeleteLeadFollowUp(leadID, fuID) {
		response.NotFound(c, "跟进记录不存在")
		return
	}
	response.OK(c, nil)
}

// ── Lead Conversion ──

func (h *Handler) ConvertLead(c *gin.Context) {
	leadID := c.Param("id")
	var cust model.Customer
	if err := c.ShouldBindJSON(&cust); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if cust.Name == "" {
		response.Fail(c, http.StatusBadRequest, "客户名称不能为空")
		return
	}
	if err := h.repo.ConvertLeadToCustomer(leadID, &cust); err != nil {
		if err.Error() == "lead not found" {
			response.NotFound(c, "线索不存在")
			return
		}
		response.Fail(c, http.StatusInternalServerError, "线索转化失败："+err.Error())
		return
	}
	// 转化后终止进行中的培育执行
	if exec := h.repo.GetActiveNurtureExecution(leadID); exec != nil {
		h.repo.UpdateNurtureExecution(exec.ID, map[string]interface{}{"status": "cancelled", "next_action_at": ""})
	}
	// #8/#7 转介绍/伙伴推荐奖励：转化时按规则发放（幂等）
	h.grantReferralReward(h.repo.GetLead(leadID))
	user := c.MustGet("user").(*model.User)
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "convert", Icon: "→", Text: fmt.Sprintf("线索「%s」转化为客户", cust.Name), Time: "刚刚",
	})
	response.OK(c, gin.H{"lead": h.repo.GetLead(leadID), "customer": h.repo.GetCustomer(cust.ID)})
}

// ═══════════════════════════════════════════
// Customer CRUD Handlers
// ═══════════════════════════════════════════

func (h *Handler) CreateCustomer(c *gin.Context) {
	var cust model.Customer
	if err := c.ShouldBindJSON(&cust); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if cust.Name == "" {
		response.Fail(c, http.StatusBadRequest, "客户名称不能为空")
		return
	}
	if cust.ID == "" {
		cust.ID = fmt.Sprintf("cust-%d", time.Now().UnixNano())
	}
	if cust.CreatedAt == "" {
		cust.CreatedAt = time.Now().Format("2006-01-02")
	}
	user := c.MustGet("user").(*model.User)
	if cust.Owner == "" {
		cust.Owner = user.Name
	}
	if cust.OwnerID == "" {
		cust.OwnerID = user.ID
	}
	if err := h.repo.CreateCustomer(&cust); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建客户失败")
		return
	}
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "create", Icon: "+", Text: fmt.Sprintf("新建客户「%s」", cust.Name), Time: "刚刚",
	})
	response.Created(c, cust)
}

// ── Lead Verify / Clean / Autocomplete ──

// VerifyLead marks a lead as verified with method and timestamp
func (h *Handler) VerifyLead(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Method string `json:"method"` // phone/sms/email
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if req.Method == "" {
		req.Method = "phone"
	}
	updates := map[string]interface{}{
		"validated":       true,
		"verify_method":   req.Method,
		"verified_at":     time.Now().Format("2006-01-02"),
		"cleaning_status": "clean",
	}
	if !h.repo.UpdateLead(id, updates) {
		response.NotFound(c, "线索不存在")
		return
	}
	response.OK(c, gin.H{"message": "线索已验证"})
}

// CleanLead marks a lead with cleaning status
func (h *Handler) CleanLead(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status string `json:"cleaningStatus"` // clean/needs_cleaning/invalid_phone/wrong_industry/no_demand/duplicate
		Notes  string `json:"cleaningNotes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if req.Status == "" {
		req.Status = "clean"
	}
	updates := map[string]interface{}{
		"cleaning_status": req.Status,
		"cleaning_notes":  req.Notes,
	}
	if req.Status != "clean" {
		updates["status"] = "closed"
	}
	if !h.repo.UpdateLead(id, updates) {
		response.NotFound(c, "线索不存在")
		return
	}
	response.OK(c, gin.H{"message": "清洗状态已更新"})
}

// AutoCompleteLead mocks company info auto-completion
func (h *Handler) AutoCompleteLead(c *gin.Context) {
	id := c.Param("id")
	lead := h.repo.GetLeadOwnedBy(id, repository.AllScope())
	if lead.ID == "" {
		response.NotFound(c, "线索不存在")
		return
	}
	// Mock auto-complete: based on company name, fill in industry/scale/region
	var completed []string
	if lead.Industry == "" {
		// Simple mock: determine industry from company name keywords
		industries := map[string]string{
			"科技": "互联网/IT", "软件": "互联网/IT", "网络": "互联网/IT",
			"银行": "金融/银行", "金融": "金融/银行", "保险": "金融/保险",
			"医院": "医疗健康", "医药": "医疗健康", "生物": "医疗健康",
			"制造": "制造业", "汽车": "制造业/汽车", "电子": "制造业/电子",
			"教育": "教育培训", "学校": "教育培训",
			"能源": "能源/电力", "电力": "能源/电力",
		}
		for kw, ind := range industries {
			if contains(lead.CompanyName, kw) {
				lead.Industry = ind
				completed = append(completed, "industry")
				break
			}
		}
		if lead.Industry == "" {
			lead.Industry = "互联网/IT"
			completed = append(completed, "industry")
		}
	}
	if lead.Scale == "" {
		scales := []string{"large", "large", "medium", "medium", "medium", "small"} // 33/50/17 distribution
		lead.Scale = scales[time.Now().UnixNano()%int64(len(scales))]
		completed = append(completed, "scale")
	}
	if lead.Region == "" {
		regions := []string{"北京", "上海", "深圳", "广州", "杭州", "成都", "武汉"}
		lead.Region = regions[time.Now().UnixNano()%int64(len(regions))]
		completed = append(completed, "region")
	}

	updates := map[string]interface{}{
		"industry":         lead.Industry,
		"scale":            lead.Scale,
		"region":           lead.Region,
		"auto_completed":   true,
		"completed_fields": marshalToString(completed),
	}
	h.repo.UpdateLead(id, updates)
	response.OK(c, gin.H{
		"completedFields": completed,
		"industry":        lead.Industry,
		"scale":           lead.Scale,
		"region":          lead.Region,
	})
}

func (h *Handler) UpdateCustomer(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.CheckWriteAccess("customers", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	// P0-3：系统专有字段禁止经 PUT 直写（负责人变更须走专用转交流程，禁止 mass assignment 直改属主）
	stripProtectedFields(updates, "id", "createdAt", "updatedAt", "ownerId", "owner")
	if !h.repo.UpdateCustomer(id, updates) {
		response.NotFound(c, "客户不存在")
		return
	}
	// 阶段三补强（#58）：客户升级为战略/重点且未组队 → 提醒负责人组建团队
	if v, ok := updates["tier"]; ok && (v == "strategic" || v == "key") {
		if cust := h.repo.GetCustomer(id); cust != nil && len(h.repo.GetCustomerTeam(id)) == 0 {
			h.notifyUser(cust.OwnerID, "system", "P2", "请组建客户团队",
				fmt.Sprintf("客户「%s」已升级为战略/重点客户，建议尽快组建客户团队（销售+售前+交付+客户成功）", cust.Name),
				"/customers/"+id, id, "customer")
		}
	}
	response.OK(c, h.repo.GetCustomerOwnedBy(id, h.dataScope(c)))
}

func (h *Handler) DeleteCustomer(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.CheckWriteAccess("customers", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	if !h.repo.DeleteCustomer(id) {
		response.NotFound(c, "客户不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Opportunity CRUD Handlers
// ═══════════════════════════════════════════

func (h *Handler) CreateOpportunity(c *gin.Context) {
	var req struct {
		model.Opportunity
		Force bool `json:"force"` // #94 查重确认标记
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	opp := req.Opportunity
	if opp.Name == "" {
		response.Fail(c, http.StatusBadRequest, "商机名称不能为空")
		return
	}

	// 阶段四补强（#94）：创建前查重，命中且未确认时返回 409 + 疑似列表
	if !req.Force {
		if dups := h.repo.CheckOpportunityDuplicate(opp.CustomerID, opp.Name); len(dups) > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "可能存在重复商机", "duplicates": dups})
			return
		}
	} else {
		opp.DupConfirmed = true
	}

	if opp.ID == "" {
		opp.ID = fmt.Sprintf("opp-%d", time.Now().UnixNano())
	}
	if opp.CreatedAt == "" {
		opp.CreatedAt = time.Now().Format("2006-01-02")
	}
	user := c.MustGet("user").(*model.User)
	if opp.Owner == "" {
		opp.Owner = user.Name
	}
	if opp.OwnerID == "" {
		opp.OwnerID = user.ID
	}
	if opp.Stage == "" {
		opp.Stage = "discovery"
	}
	if opp.Probability == 0 {
		opp.Probability = 20
	}
	if err := h.repo.CreateOpportunity(&opp); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建商机失败")
		return
	}
	h.recalcWinRate(opp.ID)
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "create", Icon: "+", Text: fmt.Sprintf("新建商机「%s」", opp.Name), Time: "刚刚",
	})
	if fresh := h.repo.GetOpportunity(opp.ID); fresh != nil {
		response.Created(c, fresh)
		return
	}
	response.Created(c, opp)
}

// stripProtectedFields P0-3：从写请求中剔除系统/状态机专有字段（同时覆盖驼峰与下划线两种键形），
// 防止 PUT mass assignment 直写状态、属主、审批态与系统计算字段。返回被剔除的字段名。
func stripProtectedFields(updates map[string]interface{}, camelNames ...string) []string {
	snake := func(s string) string {
		var b []byte
		for i := 0; i < len(s); i++ {
			ch := s[i]
			if ch >= 'A' && ch <= 'Z' {
				b = append(b, '_', ch-'A'+'a')
			} else {
				b = append(b, ch)
			}
		}
		return string(b)
	}
	removed := []string{}
	for _, n := range camelNames {
		for _, k := range []string{n, snake(n)} {
			if _, ok := updates[k]; ok {
				delete(updates, k)
				removed = append(removed, k)
			}
		}
	}
	return removed
}

func (h *Handler) UpdateOpportunity(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.CheckWriteAccess("opportunities", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	user := c.MustGet("user").(*model.User)
	opp := h.repo.GetOpportunityOwnedBy(id, h.dataScope(c))
	if opp == nil {
		response.NotFound(c, "商机不存在")
		return
	}

	// 阶段 4：关闭/转交审批约束——终端阶段与负责人变更不直接落库，改走审批
	if stage, ok := updates["stage"].(string); ok && (stage == "closed_won" || stage == "closed_lost") {
		if opp.CloseApprovalStatus == "pending" {
			response.Fail(c, http.StatusBadRequest, "已有关闭审批在途，请等待审批结果")
			return
		}
		delete(updates, "stage")
		if len(updates) > 0 {
			h.repo.UpdateOpportunity(id, updates)
		}
		appr, err := h.submitCloseApproval(opp, stage, updates, user)
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, "提交关闭审批失败："+err.Error())
			return
		}
		response.OK(c, map[string]interface{}{"pendingApproval": appr})
		return
	}
	if newOwner, ok := updates["ownerId"].(string); ok && newOwner != "" && newOwner != opp.OwnerID {
		if opp.TransferApprovalStatus == "pending" {
			response.Fail(c, http.StatusBadRequest, "已有转交审批在途，请等待审批结果")
			return
		}
		delete(updates, "ownerId")
		delete(updates, "owner")
		if len(updates) > 0 {
			h.repo.UpdateOpportunity(id, updates)
		}
		appr, err := h.submitTransferApproval(opp, newOwner, user)
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, "提交转交审批失败："+err.Error())
			return
		}
		h.recalcWinRate(id)
		response.OK(c, map[string]interface{}{"pendingApproval": appr})
		return
	}

	// P0-3：字段白名单——系统专有/状态机管理字段禁止经 PUT 直写
	stripProtectedFields(updates,
		"id", "oppNumber", "createdAt", "updatedAt",
		"ownerId", "owner", // 负责人仅可经转交审批变更
		"stageEnteredAt", "stageDays", "lastActivityAt", "stallAlertLevel",
		"winRateSys", "weightedAmount", "winFactors", // 系统计算字段
		"closeApprovalId", "closeApprovalStatus", "transferApprovalId", "transferApprovalStatus",
		"closedAt", "closeType", "closeReason", // 关闭信息仅可经审批流写入
		"followUpRemindStage", "sourceLeadId", "sourceBidRef")

	// P1：阶段变更统一走带校验与历史记录的推进路径，封死 PUT 旁路
	if stage, ok := updates["stage"].(string); ok && stage != "" && stage != opp.Stage {
		delete(updates, "stage")
		if len(updates) > 0 {
			h.repo.UpdateOpportunity(id, updates)
		}
		if err := h.moveStageWithHistory(id, stage, user.ID, user.Name); err != nil {
			response.Fail(c, http.StatusBadRequest, err.Error())
			return
		}
		response.OK(c, h.repo.GetOpportunityOwnedBy(id, h.dataScope(c)))
		return
	}
	delete(updates, "stage")

	if !h.repo.UpdateOpportunity(id, updates) {
		response.NotFound(c, "商机不存在")
		return
	}
	h.recalcWinRate(id)
	response.OK(c, nil)
}

func (h *Handler) DeleteOpportunity(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.CheckWriteAccess("opportunities", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	if !h.repo.DeleteOpportunity(id) {
		response.NotFound(c, "商机不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Contract CRUD Handlers
// ═══════════════════════════════════════════

func (h *Handler) CreateContract(c *gin.Context) {
	var cont model.Contract
	if err := c.ShouldBindJSON(&cont); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if cont.Name == "" {
		response.Fail(c, http.StatusBadRequest, "合同名称不能为空")
		return
	}
	// P1：金额负值校验，禁止负金额入库（防止流入分成计算产生负分成）
	if cont.Amount < 0 {
		response.Fail(c, http.StatusBadRequest, "合同金额不能为负数")
		return
	}
	if cont.ID == "" {
		cont.ID = fmt.Sprintf("cont-%d", time.Now().UnixNano())
	}
	if cont.Code == "" {
		// #293 合同编号：CON-YYYYMM-XXXX（流水号并发安全）
		month := time.Now().Format("200601")
		cont.Code = fmt.Sprintf("CON-%s-%04d", month, h.repo.NextBizNumber("contract", month))
	}
	// L2 创建旁路封堵：新建合同一律 draft，客户端指定 status（如直接 signed）无效
	cont.Status = "draft"
	if cont.CreatedAt == "" {
		cont.CreatedAt = time.Now().Format("2006-01-02")
	}
	user := c.MustGet("user").(*model.User)
	if cont.Owner == "" {
		cont.Owner = user.Name
	}
	if cont.OwnerID == "" {
		cont.OwnerID = user.ID
	}
	if err := h.repo.CreateContract(cont); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建合同失败")
		return
	}
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "create", Icon: "+", Text: fmt.Sprintf("新建合同「%s」", cont.Name), Time: "刚刚",
	})
	response.Created(c, cont)
}

func (h *Handler) UpdateContract(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.CheckWriteAccess("contracts", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	before := h.repo.GetContract(id)
	// L2 审批旁路封堵：合同状态必须走状态机/审批流（提交签署审批或 POST /advance），
	// 仅允许带外的终止操作（terminated）直接变更，其余状态直改一律拒绝
	if before != nil {
		if s, ok := updates["status"].(string); ok && s != "" && s != before.Status {
			if s != "terminated" {
				response.Fail(c, http.StatusBadRequest, "合同状态变更须走审批流/状态机（提交签署审批或推进接口），禁止直接修改")
				return
			}
		} else {
			delete(updates, "status")
		}
	}
	// P1：金额负值校验，禁止经 PUT 写入负金额（防止流入分成计算产生负分成）
	if v, ok := updates["amount"]; ok {
		if n, isNum := v.(float64); isNum && n < 0 {
			response.Fail(c, http.StatusBadRequest, "合同金额不能为负数")
			return
		}
	}
	// P0-3：编号/回款进度/关联等系统字段禁止经 PUT 直写
	stripProtectedFields(updates,
		"id", "code", "createdAt", "updatedAt",
		"paymentProgress", "signedAt", "opportunityId", "orderId")
	if !h.repo.UpdateContract(id, updates) {
		response.NotFound(c, "合同不存在")
		return
	}
	response.OK(c, h.repo.GetContractOwnedBy(id, h.dataScope(c)))
}

func (h *Handler) DeleteContract(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.CheckWriteAccess("contracts", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	// P2：删除前依赖检查——存在订单/发票/回款计划/应收/项目时拒绝删除，防止孤儿数据
	deps := h.repo.CountContractDependencies(id)
	blockers := []string{}
	names := map[string]string{"orders": "订单", "invoices": "发票", "plans": "回款计划", "receivables": "应收", "projects": "项目"}
	for k, n := range deps {
		if n > 0 {
			blockers = append(blockers, fmt.Sprintf("%s×%d", names[k], n))
		}
	}
	if len(blockers) > 0 {
		response.Fail(c, http.StatusBadRequest, "合同存在关联数据（"+strings.Join(blockers, "、")+"），不可删除；请先处理关联数据")
		return
	}
	if !h.repo.DeleteContract(id) {
		response.NotFound(c, "合同不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// MVP v2 闭环：客户工商信息 L1 补全（验收场景 1）
// 规则版先行：本地字典 + 名称规则推导，无外部 AI/API 依赖；
// #52 企查查真实 API 抽象层：配置 LTC_QCC_API_KEY 后优先调用真实接口，否则降级 L1。
// ═══════════════════════════════════════════

// qccResult 企查查 API 返回结构（关键字段）
type qccResult struct {
	CreditCode        string `json:"creditCode"`
	LegalPerson       string `json:"legalPerson"`
	RegisteredCapital string `json:"registeredCapital"`
	EstablishDate     string `json:"establishDate"`
	Region            string `json:"region"`
	Industry          string `json:"industry"`
	RegStatus         string `json:"regStatus"`
}

// callQichacha 调用企查查真实 API（#52）；未配置密钥则返回 nil 降级 L1
func callQichacha(companyName string) (*qccResult, error) {
	apiKey := os.Getenv("LTC_QCC_API_KEY")
	if apiKey == "" {
		return nil, nil // 未配置，降级 L1
	}
	apiURL := os.Getenv("LTC_QCC_API_URL")
	if apiURL == "" {
		apiURL = "https://api.qichacha.com/open/v2/firm/search"
	}
	req, err := http.NewRequest("GET", apiURL+"?keyword="+url.QueryEscape(companyName), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("企查查 API 返回 %d", resp.StatusCode)
	}
	var raw struct {
		Status string `json:"status"`
		Result struct {
			CreditCode        string `json:"creditNo"`
			LegalPerson       string `json:"operName"`
			RegisteredCapital string `json:"regCapital"`
			EstablishDate     string `json:"startDate"`
			Region            string `json:"province"`
			Industry          string `json:"industry"`
			RegStatus         string `json:"regStatus"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	return &qccResult{
		CreditCode:        raw.Result.CreditCode,
		LegalPerson:       raw.Result.LegalPerson,
		RegisteredCapital: raw.Result.RegisteredCapital,
		EstablishDate:     raw.Result.EstablishDate,
		Region:            raw.Result.Region,
		Industry:          raw.Result.Industry,
		RegStatus:         raw.Result.RegStatus,
	}, nil
}

type regDictEntry struct {
	Keywords          []string // 名称匹配关键词
	CreditCode        string   // 统一社会信用代码（仅收录已公开可查的）
	LegalPerson       string
	RegisteredCapital string
	EstablishDate     string
	Region            string
	Industry          string
}

// regDictionary 演示用工商字典（公开信息摘录，开发环境演示数据）
var regDictionary = []regDictEntry{
	{Keywords: []string{"华为"}, CreditCode: "91440300708461136T", LegalPerson: "任正非", RegisteredCapital: "403.0亿元", EstablishDate: "1987-09-15", Region: "深圳", Industry: "通信/ICT"},
	{Keywords: []string{"腾讯"}, LegalPerson: "马化腾", RegisteredCapital: "6500万元", EstablishDate: "2000-02-24", Region: "深圳", Industry: "互联网"},
	{Keywords: []string{"阿里巴巴", "阿里"}, Region: "杭州", Industry: "互联网", EstablishDate: "1999-09-09"},
	{Keywords: []string{"百度"}, Region: "北京", Industry: "互联网", EstablishDate: "2000-01-18"},
	{Keywords: []string{"字节跳动", "抖音"}, LegalPerson: "张利东", Region: "北京", Industry: "互联网", EstablishDate: "2012-03-07"},
	{Keywords: []string{"小米"}, LegalPerson: "雷军", Region: "北京", Industry: "消费电子/智能制造", EstablishDate: "2010-03-03"},
	{Keywords: []string{"京东"}, Region: "北京", Industry: "电子商务", EstablishDate: "1998-06-18"},
	{Keywords: []string{"招商银行"}, Region: "深圳", Industry: "金融/银行", EstablishDate: "1987-04-08"},
	{Keywords: []string{"中国平安", "平安保险"}, Region: "深圳", Industry: "金融/保险", EstablishDate: "1988-03-21"},
	{Keywords: []string{"中国移动"}, Region: "北京", Industry: "通信运营", EstablishDate: "2000-04-20"},
}

var regRegionKeywords = []string{"北京", "上海", "深圳", "广州", "杭州", "成都", "武汉", "南京", "苏州", "西安", "重庆", "天津", "厦门", "长沙", "青岛", "合肥", "郑州", "宁波", "东莞", "佛山"}

var regIndustryRules = []struct {
	Keywords []string
	Industry string
}{
	{[]string{"科技", "软件", "信息", "网络", "互联网", "数据", "智能", "云"}, "软件与信息技术服务"},
	{[]string{"制造", "机械", "装备", "电子", "材料", "工业"}, "制造业"},
	{[]string{"建设", "建筑", "工程", "地产", "置业"}, "建筑与房地产"},
	{[]string{"医疗", "医药", "生物", "健康", "医院"}, "医疗健康"},
	{[]string{"教育", "培训", "学校"}, "教育"},
	{[]string{"金融", "投资", "证券", "基金", "保险", "资产管理"}, "金融"},
	{[]string{"商贸", "贸易", "零售", "百货", "供应链"}, "商贸零售"},
	{[]string{"文化", "传媒", "广告", "影视", "娱乐"}, "文化传媒"},
	{[]string{"能源", "电力", "石油", "化工", "新能源"}, "能源化工"},
	{[]string{"物流", "运输", "货运", "快递"}, "物流运输"},
}

// CompleteCustomerRegistration 工商信息自动补全（L1：字典 + 规则）
func (h *Handler) CompleteCustomerRegistration(c *gin.Context) {
	id := c.Param("id")
	cust := h.repo.GetCustomerOwnedBy(id, h.dataScope(c))
	if cust == nil {
		response.NotFound(c, "客户不存在")
		return
	}

	updates := map[string]interface{}{}
	filled := []string{}
	missing := []string{}
	source := "none"

	fill := func(field, column, value string) {
		if value == "" {
			return
		}
		updates[column] = value
		filled = append(filled, field)
	}

	// 0) 企查查真实 API 优先（#52，配置 LTC_QCC_API_KEY 后生效）
	if qcc, err := callQichacha(cust.Name); err == nil && qcc != nil {
		source = "qichacha"
		fill("creditCode", "credit_code", qcc.CreditCode)
		fill("legalPerson", "legal_person", qcc.LegalPerson)
		fill("registeredCapital", "registered_capital", qcc.RegisteredCapital)
		fill("establishDate", "establish_date", qcc.EstablishDate)
		if cust.Region == "" {
			fill("region", "region", qcc.Region)
		}
		if cust.Industry == "" {
			fill("industry", "industry", qcc.Industry)
		}
		regStatus := qcc.RegStatus
		if regStatus == "" {
			regStatus = "存续"
		}
		updates["reg_status"] = regStatus
		filled = append(filled, "regStatus")
	}

	// 1) 字典匹配优先（企查查未命中时降级）
	if source == "none" {
	for _, e := range regDictionary {
		hit := false
		for _, kw := range e.Keywords {
			if strings.Contains(cust.Name, kw) {
				hit = true
				break
			}
		}
		if !hit {
			continue
		}
		source = "dictionary"
		fill("creditCode", "credit_code", e.CreditCode)
		fill("legalPerson", "legal_person", e.LegalPerson)
		fill("registeredCapital", "registered_capital", e.RegisteredCapital)
		fill("establishDate", "establish_date", e.EstablishDate)
		if cust.Region == "" {
			fill("region", "region", e.Region)
		}
		if cust.Industry == "" {
			fill("industry", "industry", e.Industry)
		}
		updates["reg_status"] = "存续"
		filled = append(filled, "regStatus")
		break
	}
	}

	// 2) 规则推导（字典未命中或字段缺失时兜底）
	if cust.Region == "" && updates["region"] == nil {
		for _, r := range regRegionKeywords {
			if strings.Contains(cust.Name, r) {
				fill("region", "region", r)
				break
			}
		}
	}
	if cust.Industry == "" && updates["industry"] == nil {
		for _, rule := range regIndustryRules {
			for _, kw := range rule.Keywords {
				if strings.Contains(cust.Name, kw) {
					fill("industry", "industry", rule.Industry)
					break
				}
			}
			if updates["industry"] != nil {
				break
			}
		}
	}
	if source == "none" && len(filled) > 0 {
		source = "rule"
	}

	// 3) 无法自动补全的字段（L1 不编造，留待人工或 L2 数据源）
	if updates["credit_code"] == nil && cust.CreditCode == "" {
		missing = append(missing, "creditCode")
	}
	if updates["legal_person"] == nil && cust.LegalPerson == "" {
		missing = append(missing, "legalPerson")
	}
	if updates["registered_capital"] == nil && cust.RegisteredCapital == "" {
		missing = append(missing, "registeredCapital")
	}

	if len(updates) > 0 {
		updates["reg_source"] = source
		h.repo.UpdateCustomer(id, updates)
	}
	user := c.MustGet("user").(*model.User)
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "update", Icon: "✓", Text: fmt.Sprintf("补全客户「%s」工商信息（%s）", cust.Name, source), Time: "刚刚",
	})
	response.OK(c, gin.H{
		"customer": h.repo.GetCustomerOwnedBy(id, h.dataScope(c)),
		"source":   source,
		"filled":   filled,
		"missing":  missing,
	})
}

// ═══════════════════════════════════════════
// MVP v2 闭环：合同规则版审查（验收场景 3，L1 规则引擎）
// ═══════════════════════════════════════════

var longPaymentTermRe = regexp.MustCompile(`(\d{3,})\s*(?:个)?(?:工作日|天|日)`)

// runContractRules 执行规则检查清单，返回逐条结果
func (h *Handler) runContractRules(cont *model.Contract) []model.ContractRuleItem {
	items := []model.ContractRuleItem{}
	add := func(rule, severity string, passed bool, message string) {
		items = append(items, model.ContractRuleItem{Rule: rule, Severity: severity, Passed: passed, Message: message})
	}

	// 结构化要素检查
	if cont.Amount <= 0 {
		add("amount_check", "risk", false, "合同金额未填写或为零")
	} else {
		add("amount_check", "info", true, fmt.Sprintf("合同金额：%.0f 元", cont.Amount))
	}
	if cont.CustomerID == "" {
		add("party_check", "risk", false, "未关联客户，甲方主体缺失")
	} else {
		add("party_check", "info", true, "客户主体已关联")
	}
	if cont.StartDate == "" || cont.EndDate == "" {
		add("date_check", "warning", false, "合同起始/结束日期未填写完整")
	} else if cont.EndDate < cont.StartDate {
		add("date_check", "risk", false, "结束日期早于开始日期")
	} else {
		add("date_check", "info", true, "合同期限完整")
	}
	if len(cont.Milestones) == 0 {
		add("milestone_check", "info", false, "未配置付款计划（里程碑）")
	} else {
		sum := 0.0
		for _, m := range cont.Milestones {
			sum += float64(m.Amount)
		}
		if cont.Amount > 0 && sum != cont.Amount {
			add("milestone_check", "warning", false, fmt.Sprintf("付款计划合计 %.2f 与合同金额 %.2f 不一致", sum, cont.Amount))
		} else {
			add("milestone_check", "info", true, "付款计划与合同金额一致")
		}
	}

	// 条款文本扫描（有 Terms 时才执行）
	if cont.Terms != "" {
		terms := cont.Terms
		if strings.Contains(terms, "违约") {
			add("breach_clause", "info", true, "已包含违约责任条款")
		} else {
			add("breach_clause", "risk", false, "缺少违约责任条款")
		}
		if strings.Contains(terms, "保密") {
			add("confidential_clause", "info", true, "已包含保密条款")
		} else {
			add("confidential_clause", "warning", false, "缺少保密条款")
		}
		if strings.Contains(terms, "知识产权") || strings.Contains(terms, "著作权") {
			add("ip_clause", "info", true, "已包含知识产权条款")
		} else {
			add("ip_clause", "info", false, "未约定知识产权归属（按需补充）")
		}
		if strings.Contains(terms, "无限责任") || strings.Contains(terms, "无限连带") {
			add("liability_risk", "risk", false, "出现无限责任/无限连带表述，属高风险条款")
		}
		if strings.Contains(terms, "最终解释权") {
			add("interpretation_risk", "risk", false, "含『最终解释权』条款，可能被认定为不公平格式条款")
		}
		if strings.Contains(terms, "自动续约") || strings.Contains(terms, "自动续签") {
			add("auto_renewal", "warning", false, "含自动续约条款，需确认续约条件")
		}
		if m := longPaymentTermRe.FindStringSubmatch(terms); m != nil {
			if days, err := strconv.Atoi(m[1]); err == nil && days > 90 {
				add("payment_term", "warning", false, fmt.Sprintf("付款周期 %d 天，超过 90 天账期红线", days))
			}
		}
		if strings.Contains(terms, "适用法律") || strings.Contains(terms, "管辖法院") || strings.Contains(terms, "争议解决") {
			add("governing_law", "info", true, "已包含适用法律/管辖/争议解决条款")
		} else {
			add("governing_law", "warning", false, "缺少适用法律/管辖法院/争议解决条款")
		}
		if strings.Contains(terms, "不可抗力") {
			add("force_majeure", "info", true, "已包含不可抗力条款")
		} else {
			add("force_majeure", "warning", false, "缺少不可抗力条款")
		}
		if strings.Contains(terms, "解除合同") || strings.Contains(terms, "终止条件") || strings.Contains(terms, "提前终止") {
			add("termination_clause", "info", true, "已包含合同解除/终止条件条款")
		} else {
			add("termination_clause", "warning", false, "缺少合同解除/终止条件条款")
		}
	}
	return items
}

// RuleReviewContract 对合同执行规则版审查并落库
func (h *Handler) RuleReviewContract(c *gin.Context) {
	cont := h.repo.GetContractOwnedBy(c.Param("id"), h.dataScope(c))
	if cont == nil {
		response.NotFound(c, "合同不存在")
		return
	}
	items := h.runContractRules(cont)

	// L2 AI 合同审查增强（Sprint12 AI Agent1）
	aiSvc := service.NewAIService(h.repo)
	if _, aiErr := aiSvc.ActiveProvider(); aiErr == nil {
		userID := ""
		if u, ok := c.Get("user"); ok {
			userID = u.(*model.User).ID
		}
		contractPrompt := fmt.Sprintf("合同名称：%s\n合同金额：%.0f万元\n合同期限：%s 至 %s\n合同条款：%s",
			cont.Name, cont.Amount, cont.StartDate, cont.EndDate, cont.Terms)
		aiSystemPrompt := "你是资深法务合同审查专家，识别合同条款中的法律风险和商业风险。输出格式：每行一个风险点 [高/中/低] 描述 | 建议修改。最后一行输出总体评价。"
		if aiOut, aiErr := aiSvc.Chat("contract_review", "合同AI审查", aiSystemPrompt, contractPrompt, cont.ID, "contract", userID); aiErr == nil && aiOut != "" {
			// 解析 AI 审查结果追加到 items
			aiItems := parseAIContractReview(aiOut)
			items = append(items, aiItems...)
			// AI 总体评价作为特殊审查项存入
			aiSummary := extractAISummary(aiOut)
			if aiSummary != "" {
				items = append(items, model.ContractRuleItem{
					Rule:     "AI总结",
					Severity: "info",
					Passed:   true,
					Message:  aiSummary,
				})
			}
		}
	}

	riskCount, warningCount := 0, 0
	for _, it := range items {
		if it.Passed {
			continue
		}
		switch it.Severity {
		case "risk":
			riskCount++
		case "warning":
			warningCount++
		}
	}
	level := "none"
	if riskCount > 0 {
		level = "high"
	} else if warningCount > 0 {
		level = "medium"
	} else {
		hasInfo := false
		for _, it := range items {
			if !it.Passed {
				hasInfo = true
				break
			}
		}
		if hasInfo {
			level = "low"
		}
	}
	now := time.Now().Format(time.RFC3339)
	user := c.MustGet("user").(*model.User)
	rv := &model.ContractRuleReview{
		ID:           fmt.Sprintf("crv-%d", time.Now().UnixNano()),
		ContractID:   cont.ID,
		RiskLevel:    level,
		RiskCount:    riskCount,
		WarningCount: warningCount,
		Items:        items,
		ReviewerID:   user.ID,
		ReviewerName: user.Name,
		ReviewedAt:   now,
		CreatedAt:    now,
	}
	if err := h.repo.CreateContractRuleReview(rv); err != nil {
		response.Fail(c, http.StatusInternalServerError, "审查结果保存失败")
		return
	}
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "update", Icon: "⚖", Text: fmt.Sprintf("规则审查合同「%s」（风险等级 %s）", cont.Name, level), Time: "刚刚",
	})
	response.Created(c, rv)
}

// GetContractRuleReview 获取合同最近一次规则审查结果
func (h *Handler) GetContractRuleReview(c *gin.Context) {
	if h.repo.GetContractOwnedBy(c.Param("id"), h.dataScope(c)) == nil {
		response.NotFound(c, "合同不存在")
		return
	}
	rv := h.repo.GetLatestContractRuleReview(c.Param("id"))
	if rv == nil {
		response.OK(c, gin.H{"exists": false, "items": []model.ContractRuleItem{}, "riskLevel": "none"})
		return
	}
	response.OK(c, rv)
}

// parseAIContractReview 解析 AI 合同审查输出为 ContractRuleItem 列表
func parseAIContractReview(aiOutput string) []model.ContractRuleItem {
	var items []model.ContractRuleItem
	lines := strings.Split(aiOutput, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		severity := "info"
		if strings.Contains(line, "[高]") {
			severity = "risk"
		} else if strings.Contains(line, "[中]") {
			severity = "warning"
		}
		items = append(items, model.ContractRuleItem{
			Rule:     "AI审查",
			Severity: severity,
			Passed:   severity == "info",
			Message:  line,
		})
	}
	return items
}

// extractAISummary 提取 AI 审查输出的最后一行作为总体评价
func extractAISummary(aiOutput string) string {
	lines := strings.Split(aiOutput, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line != "" {
			return line
		}
	}
	return ""
}

// CompareContractWithTemplate 合同与模板红线比对（AI 审查增强）
func (h *Handler) CompareContractWithTemplate(c *gin.Context) {
	cont := h.repo.GetContractOwnedBy(c.Param("id"), h.dataScope(c))
	if cont == nil {
		response.NotFound(c, "合同不存在")
		return
	}
	var req struct {
		TemplateID string `json:"templateId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.TemplateID == "" {
		response.Fail(c, http.StatusBadRequest, "请提供模板 ID")
		return
	}
	templates := h.repo.GetContractTemplates()
	var tmpl *model.ContractTemplate
	for i := range templates {
		if templates[i].ID == req.TemplateID {
			tmpl = &templates[i]
			break
		}
	}
	if tmpl == nil {
		response.NotFound(c, "模板不存在")
		return
	}

	missing := []string{}
	modified := []string{}
	added := []string{}

	tmplContent := tmpl.TemplateContent
	contractTerms := cont.Terms

	standardClauses := []string{"违约责任", "保密条款", "知识产权", "不可抗力", "争议解决", "合同解除", "付款条件", "验收标准"}
	for _, clause := range standardClauses {
		inTemplate := strings.Contains(tmplContent, clause)
		inContract := strings.Contains(contractTerms, clause)
		if inTemplate && !inContract {
			missing = append(missing, clause)
		} else if inTemplate && inContract {
			// 简化比对：存在即视为一致
		} else if !inTemplate && inContract {
			added = append(added, clause)
		}
	}

	for _, clauseName := range tmpl.Clauses {
		if clauseName != "" && !strings.Contains(contractTerms, clauseName) {
			modified = append(modified, clauseName)
		}
	}

	riskLevel := "none"
	if len(missing) >= 3 {
		riskLevel = "high"
	} else if len(missing) >= 1 || len(modified) >= 2 {
		riskLevel = "medium"
	} else if len(missing) > 0 || len(modified) > 0 {
		riskLevel = "low"
	}

	summary := fmt.Sprintf("与模板「%s」比对：缺失 %d 项条款，修改 %d 项，额外增加 %d 项。",
		tmpl.Name, len(missing), len(modified), len(added))

	result := model.ContractComparisonResult{
		TemplateID:      tmpl.ID,
		TemplateName:    tmpl.Name,
		MissingClauses:  missing,
		ModifiedClauses: modified,
		AddedClauses:    added,
		RiskLevel:       riskLevel,
		Summary:         summary,
		GeneratedBy:     "simulated-ai",
		GeneratedAt:     time.Now().Format(time.RFC3339),
	}
	response.OK(c, result)
}

// ═══════════════════════════════════════════
// Todo Create Handler
// ═══════════════════════════════════════════

func (h *Handler) CreateTodo(c *gin.Context) {
	var todo model.Todo
	if err := c.ShouldBindJSON(&todo); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if todo.Text == "" {
		response.Fail(c, http.StatusBadRequest, "待办内容不能为空")
		return
	}
	if todo.ID == "" {
		todo.ID = fmt.Sprintf("todo-%d", time.Now().UnixNano())
	}
	user := c.MustGet("user").(*model.User)
	todo.UserID = user.ID
	h.repo.CreateTodo(todo)
	response.Created(c, todo)
}

// ═══════════════════════════════════════════
// Contact CRUD Handlers
// ═══════════════════════════════════════════

func (h *Handler) CreateContact(c *gin.Context) {
	customerID := c.Param("id")
	// H1 子资源权限：检查客户写权限
	if !h.checkParentAccess(c, "customers", customerID) {
		return
	}
	var contact model.Contact
	if err := c.ShouldBindJSON(&contact); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if contact.Name == "" {
		response.Fail(c, http.StatusBadRequest, "联系人姓名不能为空")
		return
	}
	if contact.ID == "" {
		contact.ID = fmt.Sprintf("ct-%d", time.Now().UnixNano())
	}
	if !h.repo.AddContact(customerID, contact) {
		response.NotFound(c, "客户不存在")
		return
	}
	// #67-69 变更跟踪：新增联系人
	if cust := h.repo.GetCustomer(customerID); cust != nil {
		user := c.MustGet("user").(*model.User)
		h.logContactChange(cust, &contact, "created", "", "", contact.Name, user)
	}
	response.Created(c, contact)
}

func (h *Handler) UpdateContact(c *gin.Context) {
	customerID := c.Param("id")
	contactID := c.Param("contactId")
	// H1 子资源权限：检查客户写权限
	if !h.checkParentAccess(c, "customers", customerID) {
		return
	}
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateContact(customerID, contactID, updates) {
		response.NotFound(c, "联系人不存在")
		return
	}
	// #67-69 变更跟踪：字段变更记录（离职/接替单独分类）
	if cust := h.repo.GetCustomer(customerID); cust != nil {
		var contact *model.Contact
		for i := range cust.Contacts {
			if cust.Contacts[i].ID == contactID {
				contact = &cust.Contacts[i]
				break
			}
		}
		if contact != nil && len(updates) > 0 {
			user := c.MustGet("user").(*model.User)
			changeType := "updated"
			if _, ok := updates["status"]; ok {
				changeType = "status_changed"
			}
			if _, ok := updates["successor"]; ok {
				changeType = "successor_set"
			}
			fields := make([]string, 0, len(updates))
			values := make([]string, 0, len(updates))
			for k, v := range updates {
				fields = append(fields, k)
				values = append(values, fmt.Sprint(v))
			}
			h.logContactChange(cust, contact, changeType, strings.Join(fields, ","), "", strings.Join(values, ","), user)
		}
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteContact(c *gin.Context) {
	customerID := c.Param("id")
	contactID := c.Param("contactId")
	// H1 子资源权限：检查客户写权限
	if !h.checkParentAccess(c, "customers", customerID) {
		return
	}
	// 先取联系人名用于日志（删除后不可查）
	var deleted *model.Contact
	if cust := h.repo.GetCustomer(customerID); cust != nil {
		for i := range cust.Contacts {
			if cust.Contacts[i].ID == contactID {
				ct := cust.Contacts[i]
				deleted = &ct
				break
			}
		}
	}
	if !h.repo.DeleteContact(customerID, contactID) {
		response.NotFound(c, "联系人不存在")
		return
	}
	// #67-69 变更跟踪：删除联系人
	if deleted != nil {
		if cust := h.repo.GetCustomer(customerID); cust != nil {
			user := c.MustGet("user").(*model.User)
			h.logContactChange(cust, deleted, "deleted", "", deleted.Name, "", user)
		}
	}
	response.OK(c, nil)
}

// ── Customer Dedup & Merge ──

func (h *Handler) CheckCustomerDuplicate(c *gin.Context) {
	name := c.Query("name")
	if name == "" {
		response.Fail(c, http.StatusBadRequest, "请提供客户名称")
		return
	}
	custs, exists := h.repo.CheckCustomerDuplicate(name)
	response.OK(c, gin.H{"exists": exists, "customers": custs})
}

func (h *Handler) MergeCustomers(c *gin.Context) {
	var req struct {
		SourceID string `json:"sourceId"`
		TargetID string `json:"targetId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if req.SourceID == "" || req.TargetID == "" {
		response.Fail(c, http.StatusBadRequest, "sourceId和targetId不能为空")
		return
	}
	result, err := h.repo.MergeCustomers(req.SourceID, req.TargetID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "合并失败: "+err.Error())
		return
	}
	response.OK(c, result)
}

// ═══════════════════════════════════════════
// FollowUp CRUD Handlers
// ═══════════════════════════════════════════

func (h *Handler) CreateFollowUp(c *gin.Context) {
	customerID := c.Param("id")
	// H1 子资源权限：检查客户写权限
	if !h.checkParentAccess(c, "customers", customerID) {
		return
	}
	var fu model.FollowUp
	if err := c.ShouldBindJSON(&fu); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if fu.Content == "" {
		response.Fail(c, http.StatusBadRequest, "跟进内容不能为空")
		return
	}
	if fu.ID == "" {
		fu.ID = fmt.Sprintf("fu-%d", time.Now().UnixNano())
	}
	if fu.Date == "" {
		fu.Date = time.Now().Format("2006-01-02")
	}
	if !h.repo.AddFollowUp(customerID, fu) {
		response.NotFound(c, "客户不存在")
		return
	}
	user := c.MustGet("user").(*model.User)
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "follow", Icon: "↻", Text: fmt.Sprintf("跟进客户记录"), Time: "刚刚",
	})
	response.Created(c, fu)
}

func (h *Handler) UpdateFollowUp(c *gin.Context) {
	customerID := c.Param("id")
	fuID := c.Param("fuId")
	// H1 子资源权限：检查客户写权限
	if !h.checkParentAccess(c, "customers", customerID) {
		return
	}
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateFollowUp(customerID, fuID, updates) {
		response.NotFound(c, "跟进记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteFollowUp(c *gin.Context) {
	customerID := c.Param("id")
	fuID := c.Param("fuId")
	// H1 子资源权限：检查客户写权限
	if !h.checkParentAccess(c, "customers", customerID) {
		return
	}
	if !h.repo.DeleteFollowUp(customerID, fuID) {
		response.NotFound(c, "跟进记录不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Audit Log
// ═══════════════════════════════════════════

// AuditMiddleware logs mutating operations (POST/PUT/DELETE/PATCH)
func (h *Handler) AuditMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		// Only audit mutating operations
		if method != "POST" && method != "PUT" && method != "DELETE" && method != "PATCH" {
			c.Next()
			return
		}

		// P2 审计快照：记录请求体（输入快照），敏感字段脱敏、超长截断
		bodySnapshot := ""
		if c.Request.Body != nil && c.Request.ContentLength > 0 && c.Request.ContentLength <= 1<<20 {
			if raw, err := io.ReadAll(c.Request.Body); err == nil {
				c.Request.Body = io.NopCloser(bytes.NewReader(raw))
				bodySnapshot = auditSanitizeBody(raw)
			}
		}

		c.Next()

		// After handler completes, log the action
		userVal, exists := c.Get("user")
		if !exists {
			return
		}
		user := userVal.(*model.User)

		// Extract resource from path
		path := c.Request.URL.Path
		resource := "other"
		resourceID := ""
		// /api/customers/:id → resource=customers
		parts := strings.Split(strings.TrimPrefix(path, "/api/"), "/")
		if len(parts) > 0 {
			resource = parts[0]
		}
		if len(parts) > 1 {
			resourceID = parts[1]
		}

		actionMap := map[string]string{
			"POST":   "create",
			"PUT":    "update",
			"DELETE": "delete",
			"PATCH":  "update",
		}

		h.repo.CreateAuditLog(&model.AuditLog{
			UserID:     user.ID,
			Username:   user.Username,
			Action:     actionMap[method],
			Method:     method,
			Path:       path,
			Resource:   resource,
			ResourceID: resourceID,
			IP:         c.ClientIP(),
			Status:     c.Writer.Status(),
			Detail:     bodySnapshot,
			CreatedAt:  time.Now(),
		})
	}
}

// newSeqID P3：生成防碰撞唯一 ID（纳秒时间戳+4 位随机十六进制），
// 供批量循环创建实体使用——纯 UnixNano 在循环内同纳秒会碰撞。
func newSeqID(prefix string) string {
	return fmt.Sprintf("%s-%d-%04x", prefix, time.Now().UnixNano(), rand.Intn(0x10000))
}

// auditSanitizeBody P2：审计请求体输入快照——敏感字段（密码/密钥/令牌）脱敏，超长截断。
func auditSanitizeBody(raw []byte) string {
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		s := string(raw)
		if len(s) > 480 {
			s = s[:480]
		}
		return s
	}
	sensitiveKeys := []string{"password", "secret", "token", "apikey", "totp", "otp", "credential"}
	for k := range m {
		lk := strings.ToLower(k)
		for _, s := range sensitiveKeys {
			if strings.Contains(lk, s) {
				m[k] = "***"
				break
			}
		}
	}
	b, _ := json.Marshal(m)
	if len(b) > 480 {
		b = b[:480]
	}
	return string(b)
}

func (h *Handler) GetAuditLogs(c *gin.Context) {
	limit := 50
	offset := 0
	if l := c.Query("limit"); l != "" {
		if v, err := fmt.Sscanf(l, "%d", &limit); v == 1 && err == nil && limit > 0 && limit <= 200 {
			// ok
		}
	}
	if o := c.Query("offset"); o != "" {
		fmt.Sscanf(o, "%d", &offset)
	}
	filters := map[string]string{
		"userId":    c.Query("userId"),
		"action":    c.Query("action"),
		"method":    c.Query("method"),
		"path":      c.Query("path"),
		"resource":  c.Query("resource"),
		"startTime": c.Query("startTime"),
		"endTime":   c.Query("endTime"),
	}
	status := c.Query("status")

	logs, total := h.repo.GetAuditLogs(limit, offset, filters, status)
	response.OK(c, gin.H{
		"list":  logs,
		"total": total,
	})
}

// ── Helpers ──

func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && (s == substr || len(s) >= len(substr) && indexOf(s, substr) >= 0)
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if s[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func marshalToString(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// GetCustomerPortrait returns a 360° portrait of a customer
func (h *Handler) GetCustomerPortrait(c *gin.Context) {
	id := c.Param("id")
	portrait, err := h.repo.GetCustomerPortrait(id)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	h.maskCustomer(c, &portrait.Customer)
	response.OK(c, portrait)
}

// RecalcCustomerHealth recalculates health score and lifecycle stage for a customer
func (h *Handler) RecalcCustomerHealth(c *gin.Context) {
	id := c.Param("id")
	if err := h.repo.RecalcCustomerHealth(id); err != nil {
		response.NotFound(c, err.Error())
		return
	}
	// Return updated portrait
	portrait, err := h.repo.GetCustomerPortrait(id)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	h.maskCustomer(c, &portrait.Customer)
	response.OK(c, portrait)
}

// GetVisitRecords returns all visit records for a customer
func (h *Handler) GetVisitRecords(c *gin.Context) {
	customerID := c.Param("id")
	visits := h.repo.GetVisitRecords(customerID)
	response.OK(c, visits)
}

// CreateVisitRecord creates a new visit record
func (h *Handler) CreateVisitRecord(c *gin.Context) {
	customerID := c.Param("id")
	var v model.VisitRecord
	if err := c.ShouldBindJSON(&v); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid visit data")
		return
	}
	v.ID = fmt.Sprintf("visit-%d", time.Now().UnixNano())
	v.CustomerID = customerID
	if v.CreatedAt == "" {
		v.CreatedAt = time.Now().Format("2006-01-02")
	}
	if v.OwnerID == "" {
		v.OwnerID = c.GetString("userID")
	}
	if v.Owner == "" {
		v.Owner = c.GetString("username")
	}
	cust := h.repo.GetCustomer(customerID)
	if cust != nil {
		v.CustomerName = cust.Name
	}
	h.repo.CreateVisitRecord(v)
	response.Created(c, v)
}

// UpdateVisitRecord updates a visit record
func (h *Handler) UpdateVisitRecord(c *gin.Context) {
	vid := c.Param("vid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid data")
		return
	}
	if !h.repo.UpdateVisitRecord(vid, updates) {
		response.NotFound(c, "visit record not found")
		return
	}
	response.OK(c, h.repo.GetVisitRecord(vid))
}

// DeleteVisitRecord deletes a visit record
func (h *Handler) DeleteVisitRecord(c *gin.Context) {
	vid := c.Param("vid")
	if !h.repo.DeleteVisitRecord(vid) {
		response.NotFound(c, "visit record not found")
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// ═══════════════════════════════════════════
// BANT Assessment Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetBANTAssessment(c *gin.Context) {
	oppID := c.Param("id")
	bant := h.repo.GetBANTAssessment(oppID)
	if bant == nil {
		response.OK(c, nil)
		return
	}
	response.OK(c, bant)
}

func (h *Handler) GetBANTHistory(c *gin.Context) {
	oppID := c.Param("id")
	response.OK(c, h.repo.GetBANTAssessments(oppID))
}

func (h *Handler) CreateBANTAssessment(c *gin.Context) {
	oppID := c.Param("id")
	var bant model.BANTAssessment
	if err := c.ShouldBindJSON(&bant); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	bant.OpportunityID = oppID
	user := c.MustGet("user").(*model.User)
	bant.AssessedBy = user.Name
	bant.AssessedAt = time.Now().Format("2006-01-02")
	if err := h.repo.CreateBANTAssessment(bant); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建BANT评估失败")
		return
	}
	h.recalcWinRate(oppID)
	response.Created(c, bant)
}

// ═══════════════════════════════════════════
// Opportunity Score Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetOppScores(c *gin.Context) {
	oppID := c.Param("id")
	response.OK(c, h.repo.GetOppScores(oppID))
}

func (h *Handler) CreateOppScore(c *gin.Context) {
	oppID := c.Param("id")
	var score model.OpportunityScore
	if err := c.ShouldBindJSON(&score); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	score.OpportunityID = oppID
	if err := h.repo.CreateOppScore(score); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建评分失败")
		return
	}
	// Auto-update opportunity grade
	grade := h.repo.CalculateOppGrade(oppID)
	h.repo.UpdateOpportunity(oppID, map[string]interface{}{"opp_grade": grade})
	response.Created(c, gin.H{"score": score, "grade": grade})
}

// ═══════════════════════════════════════════
// Competitor Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetCompetitors(c *gin.Context) {
	oppID := c.Param("id")
	response.OK(c, h.repo.GetCompetitors(oppID))
}

func (h *Handler) CreateCompetitor(c *gin.Context) {
	oppID := c.Param("id")
	var comp model.OpportunityCompetitor
	if err := c.ShouldBindJSON(&comp); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	comp.OpportunityID = oppID
	if err := h.repo.CreateCompetitor(comp); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建竞品记录失败")
		return
	}
	h.recalcWinRate(oppID)
	response.Created(c, comp)
}

func (h *Handler) UpdateCompetitor(c *gin.Context) {
	cid := c.Param("cid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCompetitor(cid, updates) {
		response.NotFound(c, "竞品记录不存在")
		return
	}
	if comp := h.repo.GetCompetitor(cid); comp != nil {
		h.recalcWinRate(comp.OpportunityID)
	}
	response.OK(c, h.repo.GetCompetitor(cid))
}

func (h *Handler) DeleteCompetitor(c *gin.Context) {
	cid := c.Param("cid")
	comp := h.repo.GetCompetitor(cid)
	if !h.repo.DeleteCompetitor(cid) {
		response.NotFound(c, "竞品记录不存在")
		return
	}
	if comp != nil {
		h.recalcWinRate(comp.OpportunityID)
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Collaboration Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetCollaborators(c *gin.Context) {
	oppID := c.Param("id")
	response.OK(c, h.repo.GetCollaborators(oppID))
}

func (h *Handler) AddCollaborator(c *gin.Context) {
	oppID := c.Param("id")
	var collab model.OpportunityCollaboration
	if err := c.ShouldBindJSON(&collab); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	collab.OpportunityID = oppID
	if err := h.repo.AddCollaborator(collab); err != nil {
		response.Fail(c, http.StatusInternalServerError, "添加协作人失败")
		return
	}
	// Update opportunity collaborator list
	collabs := h.repo.GetCollaborators(oppID)
	var ids []string
	for _, c := range collabs {
		ids = append(ids, c.UserID)
	}
	h.repo.UpdateOpportunity(oppID, map[string]interface{}{"collaboratorIds": ids})
	response.Created(c, collab)
}

func (h *Handler) RemoveCollaborator(c *gin.Context) {
	oppID := c.Param("id")
	uid := c.Param("uid")
	if !h.repo.RemoveCollaborator(oppID, uid) {
		response.NotFound(c, "协作人不存在")
		return
	}
	// Update opportunity collaborator list
	collabs := h.repo.GetCollaborators(oppID)
	var ids []string
	for _, c := range collabs {
		ids = append(ids, c.UserID)
	}
	h.repo.UpdateOpportunity(oppID, map[string]interface{}{"collaboratorIds": ids})
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Stage History Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetStageHistory(c *gin.Context) {
	oppID := c.Param("id")
	response.OK(c, h.repo.GetStageHistory(oppID))
}

func (h *Handler) CreateStageHistory(c *gin.Context) {
	oppID := c.Param("id")
	var history model.OpportunityStageHistory
	if err := c.ShouldBindJSON(&history); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	history.OpportunityID = oppID
	user := c.MustGet("user").(*model.User)
	history.OperatorID = user.ID
	history.OperatorName = user.Name
	if err := h.repo.CreateStageHistory(history); err != nil {
		response.Fail(c, http.StatusInternalServerError, "记录阶段历史失败")
		return
	}
	response.Created(c, history)
}

// ═══════════════════════════════════════════
// Close Record Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetCloseRecords(c *gin.Context) {
	oppID := c.Param("id")
	cr := h.repo.GetCloseRecord(oppID)
	if cr == nil {
		response.OK(c, nil)
		return
	}
	response.OK(c, cr)
}

func (h *Handler) CreateCloseRecord(c *gin.Context) {
	oppID := c.Param("id")
	var cr model.OpportunityCloseRecord
	if err := c.ShouldBindJSON(&cr); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	cr.OpportunityID = oppID
	user := c.MustGet("user").(*model.User)
	cr.ClosedBy = user.Name
	if err := h.repo.CreateCloseRecord(cr); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建关单记录失败")
		return
	}
	// Sync close info to opportunity
	updates := map[string]interface{}{
		"closed_at":    cr.ClosedAt,
		"close_type":   cr.CloseType,
		"close_reason": cr.CloseReason,
	}
	if cr.CloseType == "closed_lost" && cr.WonCompetitorID != "" {
		updates["won_competitor_id"] = cr.WonCompetitorID
	}
	h.repo.UpdateOpportunity(oppID, updates)
	response.Created(c, cr)
}

// ═══════════════════════════════════════════
// Opportunity FollowUp Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetOppFollowUps(c *gin.Context) {
	oppID := c.Param("id")
	response.OK(c, h.repo.GetOppFollowUps(oppID))
}

func (h *Handler) CreateOppFollowUp(c *gin.Context) {
	oppID := c.Param("id")
	var fu model.OpportunityFollowUp
	if err := c.ShouldBindJSON(&fu); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	fu.OpportunityID = oppID
	user := c.MustGet("user").(*model.User)
	fu.CreatedBy = user.Name
	if err := h.repo.CreateOppFollowUp(&fu); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建跟进记录失败")
		return
	}
	// Update last activity
	h.repo.UpdateOpportunity(oppID, map[string]interface{}{
		"last_activity_at": time.Now().Format("2006-01-02 15:04"),
	})
	response.Created(c, fu)
}

func (h *Handler) UpdateOppFollowUp(c *gin.Context) {
	fid := c.Param("fid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateOppFollowUp(fid, updates) {
		response.NotFound(c, "跟进记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteOppFollowUp(c *gin.Context) {
	fid := c.Param("fid")
	if !h.repo.DeleteOppFollowUp(fid) {
		response.NotFound(c, "跟进记录不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Opportunity Resource Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetOppResources(c *gin.Context) {
	oppID := c.Param("id")
	response.OK(c, h.repo.GetOppResources(oppID))
}

func (h *Handler) CreateOppResource(c *gin.Context) {
	oppID := c.Param("id")
	var res model.OpportunityResource
	if err := c.ShouldBindJSON(&res); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	res.OpportunityID = oppID
	if err := h.repo.CreateOppResource(res); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建资源申请失败")
		return
	}
	response.Created(c, res)
}

func (h *Handler) UpdateOppResource(c *gin.Context) {
	rid := c.Param("rid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateOppResource(rid, updates) {
		response.NotFound(c, "资源记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteOppResource(c *gin.Context) {
	rid := c.Param("rid")
	if !h.repo.DeleteOppResource(rid) {
		response.NotFound(c, "资源记录不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Requirement Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetRequirements(c *gin.Context) {
	oppID := c.Param("id")
	response.OK(c, h.repo.GetRequirements(oppID))
}

func (h *Handler) CreateRequirement(c *gin.Context) {
	oppID := c.Param("id")
	var req model.Requirement
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	req.OpportunityID = oppID
	if err := h.repo.CreateRequirement(req); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建需求失败")
		return
	}
	response.Created(c, req)
}

func (h *Handler) UpdateRequirement(c *gin.Context) {
	rid := c.Param("rid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateRequirement(rid, updates) {
		response.NotFound(c, "需求不存在")
		return
	}
	response.OK(c, h.repo.GetRequirement(rid))
}

func (h *Handler) DeleteRequirement(c *gin.Context) {
	rid := c.Param("rid")
	if !h.repo.DeleteRequirement(rid) {
		response.NotFound(c, "需求不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Presales Task Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetPresalesTasks(c *gin.Context) {
	oppID := c.Param("id")
	response.OK(c, h.repo.GetPresalesTasks(oppID))
}

func (h *Handler) CreatePresalesTask(c *gin.Context) {
	oppID := c.Param("id")
	var task model.PresalesTask
	if err := c.ShouldBindJSON(&task); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	task.OpportunityID = oppID
	if err := h.repo.CreatePresalesTask(&task); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建售前任务失败")
		return
	}
	response.Created(c, task)
}

func (h *Handler) UpdatePresalesTask(c *gin.Context) {
	tid := c.Param("tid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdatePresalesTask(tid, updates) {
		response.NotFound(c, "售前任务不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeletePresalesTask(c *gin.Context) {
	tid := c.Param("tid")
	if !h.repo.DeletePresalesTask(tid) {
		response.NotFound(c, "售前任务不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Work Hour Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetWorkHours(c *gin.Context) {
	oppID := c.Param("id")
	response.OK(c, h.repo.GetPresalesWorkHours(oppID))
}

func (h *Handler) CreateWorkHour(c *gin.Context) {
	oppID := c.Param("id")
	var wh model.PresalesWorkHour
	if err := c.ShouldBindJSON(&wh); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	wh.OpportunityID = oppID
	user := c.MustGet("user").(*model.User)
	if wh.UserID == "" {
		wh.UserID = user.ID
	}
	if wh.UserName == "" {
		wh.UserName = user.Name
	}
	if err := h.repo.CreatePresalesWorkHour(&wh); err != nil {
		response.Fail(c, http.StatusInternalServerError, "记录工时失败")
		return
	}
	response.Created(c, wh)
}

func (h *Handler) UpdateWorkHour(c *gin.Context) {
	wid := c.Param("wid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdatePresalesWorkHour(wid, updates) {
		response.NotFound(c, "工时记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteWorkHour(c *gin.Context) {
	wid := c.Param("wid")
	if !h.repo.DeletePresalesWorkHour(wid) {
		response.NotFound(c, "工时记录不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Quotation Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetQuotations(c *gin.Context) {
	oppID := c.Param("id")
	response.OK(c, h.repo.GetQuotations(oppID))
}

func (h *Handler) GetQuotation(c *gin.Context) {
	id := c.Param("id")
	q := h.repo.GetQuotation(id)
	if q == nil {
		response.NotFound(c, "报价单不存在")
		return
	}
	response.OK(c, q)
}

func (h *Handler) ListAllQuotations(c *gin.Context) {
	response.OK(c, h.repo.GetAllQuotations(c.Query("oppId")))
}

func (h *Handler) CreateQuotation(c *gin.Context) {
	oppID := c.Param("id")
	var quot model.Quotation
	if err := c.ShouldBindJSON(&quot); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if oppID != "" {
		quot.OpportunityID = oppID
	}
	if quot.OpportunityID == "" {
		response.Fail(c, http.StatusBadRequest, "关联商机不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	quot.CreatedBy = user.Name
	if quot.OwnerID == "" {
		quot.OwnerID = user.ID
	}
	if quot.OwnerName == "" {
		quot.OwnerName = user.Name
	}
	if err := h.repo.CreateQuotation(&quot); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建报价单失败")
		return
	}
	response.Created(c, quot)
}

func (h *Handler) UpdateQuotation(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	// L2：写侧数据范围校验（补齐报价属主校验缺口）
	if !h.repo.CheckWriteAccess("quotations", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	// P0-3：状态/编号等系统字段禁止经 PUT 直写（状态走 /status 转移表端点）
	stripProtectedFields(updates,
		"id", "quotNumber", "status", "createdAt", "updatedAt", "approvedAt")
	if !h.repo.UpdateQuotation(id, updates) {
		response.NotFound(c, "报价单不存在")
		return
	}
	response.OK(c, h.repo.GetQuotation(id))
}

func (h *Handler) DeleteQuotation(c *gin.Context) {
	id := c.Param("id")
	// L2：写侧数据范围校验
	if !h.repo.CheckWriteAccess("quotations", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	if !h.repo.DeleteQuotation(id) {
		response.NotFound(c, "报价单不存在")
		return
	}
	response.OK(c, nil)
}

// quotationStatusTransitions P1 状态机收敛：用户端点可执行的报价状态转移表。
// 审批回写（pending_approval→approved/draft）与过期扫描经仓储层直写，不受此表约束。
var quotationStatusTransitions = map[string][]string{
	"draft":            {"pending_approval"},
	"pending_approval": {}, // 只能由审批流回写，禁止手工旁路
	"approved":         {"sent", "expired"},
	"sent":             {"feedback", "confirmed", "expired"},
	"feedback":         {"negotiating", "confirmed", "expired"},
	"negotiating":      {"confirmed", "expired"},
	"confirmed":        {"contract"},
	"contract":         {},
	"expired":          {"draft"},
}

func quotationTransitionAllowed(from, to string) bool {
	for _, t := range quotationStatusTransitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

func (h *Handler) UpdateQuotationStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "状态不能为空")
		return
	}
	if _, ok := quotationStatusTransitions[req.Status]; !ok {
		response.Fail(c, http.StatusBadRequest, "无效的报价状态")
		return
	}
	quot := h.repo.GetQuotation(id)
	if quot == nil {
		response.NotFound(c, "报价单不存在")
		return
	}
	// L2：写侧数据范围校验（补齐报价属主校验缺口）
	if !h.repo.CheckWriteAccess("quotations", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作该报价单")
		return
	}
	// P1 状态机收敛：仅允许转移表内的流转，封死 draft 直跳 approved 等旁路
	if req.Status != quot.Status && !quotationTransitionAllowed(quot.Status, req.Status) {
		response.Fail(c, http.StatusBadRequest,
			fmt.Sprintf("报价状态不允许从 %s 变更为 %s", quot.Status, req.Status))
		return
	}
	if !h.repo.UpdateQuotationStatus(id, req.Status) {
		response.NotFound(c, "报价单不存在")
		return
	}
	// #189/#200 报价审批联动：提交审批时创建审批单并匹配审批流
	// P0-6 修复：提审失败必须回滚状态，防止报价卡死在 pending_approval 且无审批单
	if req.Status == "pending_approval" {
		if err := h.startQuotationApproval(quot, c.MustGet("user").(*model.User)); err != nil {
			h.repo.UpdateQuotationStatus(id, quot.Status) // 回滚至原状态
			response.Fail(c, http.StatusInternalServerError, "提交审批失败："+err.Error())
			return
		}
	}
	// #192 发送报价单时记录发送事件（阅读跟踪起点）
	if req.Status == "sent" {
		if err := h.repo.CreateQuotationReadEvent(&model.QuotationReadEvent{
			ID:          fmt.Sprintf("qre-%d", time.Now().UnixNano()),
			QuotationID: id,
			EventType:   "sent",
			Detail:      "报价单发送给客户",
		}); err != nil {
			log.Printf("[QUOT] 记录发送事件失败: quotation=%s err=%v", id, err)
		}
	}
	response.OK(c, h.repo.GetQuotation(id))
}

// startQuotationApproval 为报价单发起审批（毛利率等数值写入 payload 供审批流条件路由）。
// P0-6 修复：流程解析失败时返回错误，由调用方回滚报价状态。
func (h *Handler) startQuotationApproval(quot *model.Quotation, user *model.User) error {
	profitRate := 0.0
	if costs := h.repo.GetCostEstimations(quot.OpportunityID); len(costs) > 0 {
		// 取最新一条与该报价单关联（或该商机）的成本测算
		for _, ce := range costs {
			if ce.QuotationID == quot.ID || ce.QuotationID == "" {
				profitRate = ce.ProfitRate
				break
			}
		}
	}
	payloadMap := map[string]interface{}{
		"quotationId":  quot.ID,
		"finalAmount":  quot.FinalAmount,
		"discountRate": quot.DiscountRate,
		"profitRate":   profitRate,
	}
	payloadBytes, _ := json.Marshal(payloadMap)
	approval := model.Approval{
		ID:            fmt.Sprintf("appr-%d", time.Now().UnixNano()),
		Title:         fmt.Sprintf("报价审批「%s」", firstNonEmpty(quot.Title, quot.QuotNumber, quot.ID)),
		Desc:          fmt.Sprintf("金额 ¥%.2f · 折扣 %.2f%% · 毛利率 %.2f%%", quot.FinalAmount, quot.DiscountRate, profitRate),
		Status:        "pending",
		Type:          "quotation_approval",
		ResourceID:    quot.ID,
		ResourceType:  "quotation",
		ApplicantID:   user.ID,
		ApplicantName: user.Name,
		Payload:       string(payloadBytes),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	return h.createApprovalWithFlow(&approval)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// ═══════════════════════════════════════════
// Quotation Item Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetQuotationItems(c *gin.Context) {
	quotID := c.Param("id")
	response.OK(c, h.repo.GetQuotationItems(quotID))
}

func (h *Handler) CreateQuotationItem(c *gin.Context) {
	quotID := c.Param("id")
	var item model.QuotationItem
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.QuotationID = quotID
	if err := h.repo.CreateQuotationItem(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建报价项失败")
		return
	}
	h.repo.RecalcQuotationTotal(quotID)
	response.Created(c, item)
}

func (h *Handler) UpdateQuotationItem(c *gin.Context) {
	quotID := c.Param("id")
	iid := c.Param("iid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateQuotationItem(iid, updates) {
		response.NotFound(c, "报价项不存在")
		return
	}
	h.repo.RecalcQuotationTotal(quotID)
	response.OK(c, nil)
}

func (h *Handler) DeleteQuotationItem(c *gin.Context) {
	quotID := c.Param("id")
	iid := c.Param("iid")
	if !h.repo.DeleteQuotationItem(iid) {
		response.NotFound(c, "报价项不存在")
		return
	}
	h.repo.RecalcQuotationTotal(quotID)
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Quotation Version Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetQuotationVersions(c *gin.Context) {
	quotID := c.Param("id")
	response.OK(c, h.repo.GetQuotationVersions(quotID))
}

func (h *Handler) CreateQuotationVersion(c *gin.Context) {
	quotID := c.Param("id")
	var v model.QuotationVersion
	if err := c.ShouldBindJSON(&v); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	v.QuotationID = quotID
	user := c.MustGet("user").(*model.User)
	v.ChangedBy = user.Name
	if err := h.repo.CreateQuotationVersion(v); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建版本记录失败")
		return
	}
	// Increment quotation version
	h.repo.UpdateQuotation(quotID, map[string]interface{}{"version": v.Version})
	response.Created(c, v)
}

// ═══════════════════════════════════════════
// Cost Estimation Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetCostEstimations(c *gin.Context) {
	oppID := c.Param("id")
	costs := h.repo.GetCostEstimations(oppID)
	h.maskCostEstimations(c, costs)
	response.OK(c, costs)
}

func (h *Handler) CreateCostEstimation(c *gin.Context) {
	oppID := c.Param("id")
	var cost model.CostEstimation
	if err := c.ShouldBindJSON(&cost); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	cost.OpportunityID = oppID
	if err := h.repo.CreateCostEstimation(cost); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建成本估算失败")
		return
	}
	h.maskCostEstimation(c, &cost)
	response.Created(c, cost)
}

func (h *Handler) UpdateCostEstimation(c *gin.Context) {
	cid := c.Param("cid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCostEstimation(cid, updates) {
		response.NotFound(c, "成本估算不存在")
		return
	}
	updated := h.repo.GetCostEstimation(cid)
	h.maskCostEstimation(c, updated)
	response.OK(c, updated)
}

func (h *Handler) DeleteCostEstimation(c *gin.Context) {
	cid := c.Param("cid")
	if !h.repo.DeleteCostEstimation(cid) {
		response.NotFound(c, "成本估算不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Negotiation Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetNegotiations(c *gin.Context) {
	oppID := c.Param("id")
	response.OK(c, h.repo.GetNegotiationRecords(oppID))
}

func (h *Handler) CreateNegotiation(c *gin.Context) {
	oppID := c.Param("id")
	var nr model.NegotiationRecord
	if err := c.ShouldBindJSON(&nr); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	nr.OpportunityID = oppID
	user := c.MustGet("user").(*model.User)
	nr.RecordedBy = user.Name
	if err := h.repo.CreateNegotiationRecord(nr); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建谈判记录失败")
		return
	}
	response.Created(c, nr)
}

func (h *Handler) UpdateNegotiation(c *gin.Context) {
	nid := c.Param("nid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateNegotiationRecord(nid, updates) {
		response.NotFound(c, "谈判记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteNegotiation(c *gin.Context) {
	nid := c.Param("nid")
	if !h.repo.DeleteNegotiationRecord(nid) {
		response.NotFound(c, "谈判记录不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Prediction Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetPredictions(c *gin.Context) {
	period := c.Query("period")
	response.OK(c, h.repo.GetPredictions(period))
}

func (h *Handler) CreatePrediction(c *gin.Context) {
	var pred model.OpportunityPrediction
	if err := c.ShouldBindJSON(&pred); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if err := h.repo.CreatePrediction(pred); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建预测失败")
		return
	}
	response.Created(c, pred)
}

// ═══════════════════════════════════════════
// 商机评审会 Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetOpportunityReviews(c *gin.Context) {
	status := c.Query("status")
	response.OK(c, h.repo.GetOpportunityReviews(status))
}

func (h *Handler) GetOpportunityReview(c *gin.Context) {
	rev := h.repo.GetOpportunityReview(c.Param("id"))
	if rev == nil {
		response.NotFound(c, "评审会不存在")
		return
	}
	response.OK(c, rev)
}

func (h *Handler) CreateOpportunityReview(c *gin.Context) {
	var rev model.OpportunityReview
	if err := c.ShouldBindJSON(&rev); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if rev.Status == "" {
		rev.Status = "draft"
	}
	if err := h.repo.CreateOpportunityReview(&rev); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建评审会失败")
		return
	}
	response.Created(c, rev)
}

func (h *Handler) UpdateOpportunityReview(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateOpportunityReview(id, updates) {
		response.NotFound(c, "评审会不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteOpportunityReview(c *gin.Context) {
	if !h.repo.DeleteOpportunityReview(c.Param("id")) {
		response.NotFound(c, "评审会不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// 收入预测 Handlers
// ═══════════════════════════════════════════

func (h *Handler) GetRevenueForecasts(c *gin.Context) {
	period := c.Query("period")
	ownerID := c.Query("ownerId")
	response.OK(c, h.repo.GetRevenueForecasts(period, ownerID))
}

func (h *Handler) SaveRevenueForecast(c *gin.Context) {
	var fc model.RevenueForecast
	if err := c.ShouldBindJSON(&fc); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if err := h.repo.UpsertRevenueForecast(fc); err != nil {
		response.Fail(c, http.StatusInternalServerError, "保存收入预测失败")
		return
	}
	response.OK(c, fc)
}

func (h *Handler) ComputeRevenueForecast(c *gin.Context) {
	var req struct {
		Period string `json:"period" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误: period 必填")
		return
	}
	fc := h.repo.ComputeRevenueForecast(req.Period, model.GetOpportunityStages())
	response.OK(c, fc)
}

// ═══════════════════════════════════════════
// Phase 1: Bidding Handlers (招投标)
// ═══════════════════════════════════════════

func (h *Handler) GetBidProjects(c *gin.Context) {
	response.OK(c, h.repo.GetBidProjects())
}

func (h *Handler) GetBidProject(c *gin.Context) {
	id := c.Param("id")
	p, ok := h.repo.GetBidProject(id)
	if !ok {
		response.NotFound(c, "招投标项目不存在")
		return
	}
	response.OK(c, p)
}

func (h *Handler) CreateBidProject(c *gin.Context) {
	var p model.BidProject
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	user := c.MustGet("user").(*model.User)
	p.OwnerID = user.ID
	h.repo.CreateBidProject(&p)
	response.Created(c, p)
}

func (h *Handler) UpdateBidProject(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateBidProject(id, updates) {
		response.NotFound(c, "招投标项目不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteBidProject(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.DeleteBidProject(id) {
		response.NotFound(c, "招投标项目不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetBidDocuments(c *gin.Context) {
	bidProjectID := c.Param("id")
	response.OK(c, h.repo.GetBidDocuments(bidProjectID))
}

func (h *Handler) CreateBidDocument(c *gin.Context) {
	bidProjectID := c.Param("id")
	var d model.BidDocument
	if err := c.ShouldBindJSON(&d); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	d.BidProjectID = bidProjectID
	h.repo.CreateBidDocument(d)
	response.Created(c, d)
}

func (h *Handler) UpdateBidDocument(c *gin.Context) {
	docID := c.Param("docId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateBidDocument(docID, updates) {
		response.NotFound(c, "投标文档不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteBidDocument(c *gin.Context) {
	docID := c.Param("docId")
	if !h.repo.DeleteBidDocument(docID) {
		response.NotFound(c, "投标文档不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetBidReviews(c *gin.Context) {
	bidProjectID := c.Param("id")
	response.OK(c, h.repo.GetBidReviews(bidProjectID))
}

func (h *Handler) CreateBidReview(c *gin.Context) {
	bidProjectID := c.Param("id")
	var rv model.BidReview
	if err := c.ShouldBindJSON(&rv); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	rv.BidProjectID = bidProjectID
	h.repo.CreateBidReview(rv)
	response.Created(c, rv)
}

func (h *Handler) GetBidGuarantees(c *gin.Context) {
	bidProjectID := c.Param("id")
	response.OK(c, h.repo.GetBidGuarantees(bidProjectID))
}

func (h *Handler) CreateBidGuarantee(c *gin.Context) {
	bidProjectID := c.Param("id")
	var g model.BidGuarantee
	if err := c.ShouldBindJSON(&g); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	g.BidProjectID = bidProjectID
	h.repo.CreateBidGuarantee(g)
	response.Created(c, g)
}

func (h *Handler) UpdateBidGuarantee(c *gin.Context) {
	gid := c.Param("gid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateBidGuarantee(gid, updates) {
		response.NotFound(c, "投标保证金不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetBidCompetitors(c *gin.Context) {
	bidProjectID := c.Param("id")
	response.OK(c, h.repo.GetBidCompetitors(bidProjectID))
}

func (h *Handler) CreateBidCompetitor(c *gin.Context) {
	bidProjectID := c.Param("id")
	var comp model.BidCompetitor
	if err := c.ShouldBindJSON(&comp); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	comp.BidProjectID = bidProjectID
	h.repo.CreateBidCompetitor(comp)
	response.Created(c, comp)
}

func (h *Handler) UpdateBidCompetitor(c *gin.Context) {
	cid := c.Param("cid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateBidCompetitor(cid, updates) {
		response.NotFound(c, "竞争对手信息不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteBidCompetitor(c *gin.Context) {
	cid := c.Param("cid")
	if !h.repo.DeleteBidCompetitor(cid) {
		response.NotFound(c, "竞争对手信息不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetBidOpeningRecords(c *gin.Context) {
	bidProjectID := c.Param("id")
	response.OK(c, h.repo.GetBidOpeningRecords(bidProjectID))
}

func (h *Handler) CreateBidOpeningRecord(c *gin.Context) {
	bidProjectID := c.Param("id")
	var o model.BidOpeningRecord
	if err := c.ShouldBindJSON(&o); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	o.BidProjectID = bidProjectID
	h.repo.CreateBidOpeningRecord(o)
	response.Created(c, o)
}

// ═══════════════════════════════════════════
// Phase 2: Contract Enhancement Handlers (合同增强)
// ═══════════════════════════════════════════

func (h *Handler) GetContractTemplates(c *gin.Context) {
	response.OK(c, h.repo.GetContractTemplates())
}

func (h *Handler) CreateContractTemplate(c *gin.Context) {
	var t model.ContractTemplate
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.CreateContractTemplate(t)
	response.Created(c, t)
}

func (h *Handler) UpdateContractTemplate(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateContractTemplate(id, updates) {
		response.NotFound(c, "合同模板不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteContractTemplate(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.DeleteContractTemplate(id) {
		response.NotFound(c, "合同模板不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetContractClauses(c *gin.Context) {
	category := c.Query("category")
	response.OK(c, h.repo.GetContractClauses(category))
}

func (h *Handler) CreateContractClause(c *gin.Context) {
	var cl model.ContractClause
	if err := c.ShouldBindJSON(&cl); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.CreateContractClause(cl)
	response.Created(c, cl)
}

func (h *Handler) UpdateContractClause(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateContractClause(id, updates) {
		response.NotFound(c, "合同条款不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteContractClause(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.DeleteContractClause(id) {
		response.NotFound(c, "合同条款不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetContractReviews(c *gin.Context) {
	contractID := c.Param("id")
	response.OK(c, h.repo.GetContractReviews(contractID))
}

func (h *Handler) CreateContractReview(c *gin.Context) {
	contractID := c.Param("id")
	var rv model.ContractReview
	if err := c.ShouldBindJSON(&rv); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	rv.ContractID = contractID
	h.repo.CreateContractReview(rv)
	response.Created(c, rv)
}

func (h *Handler) GetContractChanges(c *gin.Context) {
	contractID := c.Param("id")
	response.OK(c, h.repo.GetContractChanges(contractID))
}

func (h *Handler) CreateContractChange(c *gin.Context) {
	contractID := c.Param("id")
	var ch model.ContractChange
	if err := c.ShouldBindJSON(&ch); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	ch.ContractID = contractID
	h.repo.CreateContractChange(ch)
	response.Created(c, ch)
}

func (h *Handler) UpdateContractChange(c *gin.Context) {
	chID := c.Param("chId")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateContractChange(chID, updates) {
		response.NotFound(c, "合同变更记录不存在")
		return
	}
	response.OK(c, nil)
}

// ── 合同变更审批流（Sprint9 #61） ──

func (h *Handler) GetContractAmendments(c *gin.Context) {
	contractID := c.Param("id")
	response.OK(c, h.repo.GetContractAmendments(contractID))
}

func (h *Handler) CreateContractAmendment(c *gin.Context) {
	contractID := c.Param("id")
	user := c.MustGet("user").(*model.User)
	var req struct {
		Type          string `json:"type"`
		Description   string `json:"description"`
		OriginalValue string `json:"originalValue"`
		NewValue      string `json:"newValue"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if req.Description == "" {
		response.Fail(c, http.StatusBadRequest, "变更描述不能为空")
		return
	}
	amendment := &model.ContractAmendment{
		ContractID:    contractID,
		Type:          req.Type,
		Description:   req.Description,
		OriginalValue: req.OriginalValue,
		NewValue:      req.NewValue,
		Status:        "pending",
		RequestedBy:   user.ID,
		RequesterName: user.Name,
	}
	h.repo.CreateContractAmendment(amendment)
	response.Created(c, amendment)
}

func (h *Handler) ApproveContractAmendment(c *gin.Context) {
	aid := c.Param("aid")
	contractID := c.Param("id")
	user := c.MustGet("user").(*model.User)

	amendment := h.repo.GetContractAmendment(aid)
	if amendment == nil || amendment.ContractID != contractID {
		response.NotFound(c, "变更记录不存在")
		return
	}
	if amendment.Status != "pending" {
		response.Fail(c, http.StatusBadRequest, "该变更申请不在待审批状态")
		return
	}

	var req struct {
		Approved bool   `json:"approved"`
		Comment  string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	amendment.ApprovedBy = user.ID
	amendment.ApproverName = user.Name
	amendment.ApproveComment = req.Comment
	amendment.ApprovedAt = time.Now().Format(time.RFC3339)

	if req.Approved {
		amendment.Status = "approved"
	} else {
		amendment.Status = "rejected"
	}

	h.repo.UpdateContractAmendment(amendment)

	// 审批通过后通知合同负责人
	if req.Approved {
		contract := h.repo.GetContract(contractID)
		if contract != nil && contract.OwnerID != "" {
			h.notifyUser(contract.OwnerID, "contract", "P1",
				"合同变更已审批通过",
				fmt.Sprintf("合同「%s」的变更申请（%s）已审批通过，审批人：%s", contract.Name, amendment.Type, user.Name),
				fmt.Sprintf("/contracts/%s", contractID), contractID, "contract")
		}
	}

	response.OK(c, amendment)
}

func (h *Handler) GetContractObligations(c *gin.Context) {
	contractID := c.Param("id")
	response.OK(c, h.repo.GetContractObligations(contractID))
}

func (h *Handler) CreateContractObligation(c *gin.Context) {
	contractID := c.Param("id")
	var o model.ContractObligation
	if err := c.ShouldBindJSON(&o); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	o.ContractID = contractID
	h.repo.CreateContractObligation(o)
	response.Created(c, o)
}

func (h *Handler) UpdateContractObligation(c *gin.Context) {
	oid := c.Param("oid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateContractObligation(oid, updates) {
		response.NotFound(c, "合同义务不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteContractObligation(c *gin.Context) {
	oid := c.Param("oid")
	if !h.repo.DeleteContractObligation(oid) {
		response.NotFound(c, "合同义务不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetContractPaymentPlans(c *gin.Context) {
	contractID := c.Param("id")
	response.OK(c, h.repo.GetContractPaymentPlans(contractID))
}

func (h *Handler) CreateContractPaymentPlan(c *gin.Context) {
	contractID := c.Param("id")
	var p model.ContractPaymentPlan
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	p.ContractID = contractID
	h.repo.CreateContractPaymentPlan(p)
	response.Created(c, p)
}

func (h *Handler) UpdateContractPaymentPlan(c *gin.Context) {
	pid := c.Param("pid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateContractPaymentPlan(pid, updates) {
		response.NotFound(c, "付款计划不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteContractPaymentPlan(c *gin.Context) {
	pid := c.Param("pid")
	if !h.repo.DeleteContractPaymentPlan(pid) {
		response.NotFound(c, "付款计划不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Phase 3: Orders & Collection Handlers (订单回款)
// ═══════════════════════════════════════════

func (h *Handler) GetOrders(c *gin.Context) {
	contractID := c.Param("id")
	// H1 数据范围：根据用户权限过滤订单记录
	response.OK(c, h.repo.GetOrdersByScope(contractID, h.dataScope(c)))
}

func (h *Handler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	// H1 数据范围：检查订单读权限
	if !h.repo.CheckWriteAccess("orders", id, h.dataScope(c)) {
		// 对于只读权限，需要单独检查
		scope := h.dataScope(c)
		if scope.Mode == model.DataScopeAllRead || scope.Mode == model.DataScopeAll {
			// 允许读取
		} else {
			var order model.Order
			if err := h.repo.DB().Where("id = ?", id).First(&order).Error; err != nil {
				response.NotFound(c, "订单不存在")
				return
			}
			if scope.Mode == model.DataScopeSelf && order.OwnerID != scope.UserID {
				response.Fail(c, http.StatusForbidden, "无权访问他人数据")
				return
			}
			if scope.Mode == model.DataScopeDept {
				found := false
				for _, uid := range scope.UserIDs {
					if uid == order.OwnerID {
						found = true
						break
					}
				}
				if !found {
					response.Fail(c, http.StatusForbidden, "无权访问他人数据")
					return
				}
			}
		}
	}
	o, ok := h.repo.GetOrder(id)
	if !ok {
		response.NotFound(c, "订单不存在")
		return
	}
	response.OK(c, o)
}

func (h *Handler) CreateOrder(c *gin.Context) {
	contractID := c.Param("id")
	// H1 子资源权限：检查合同写权限
	if !h.checkParentAccess(c, "contracts", contractID) {
		return
	}
	var o model.Order
	if err := c.ShouldBindJSON(&o); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	o.ContractID = contractID
	// P2 金额校验：非负 + 折扣不超总额 + 实付额服务端重算（不信任客户端 finalAmount）
	if o.TotalAmount < 0 {
		response.Fail(c, http.StatusBadRequest, "订单总额不能为负")
		return
	}
	if o.DiscountAmount < 0 {
		response.Fail(c, http.StatusBadRequest, "折扣金额不能为负")
		return
	}
	if o.DiscountAmount > o.TotalAmount {
		response.Fail(c, http.StatusBadRequest, "折扣金额不能大于订单总额")
		return
	}
	o.FinalAmount = o.TotalAmount - o.DiscountAmount
	// L2 创建旁路封堵：手工创建订单一律 draft，客户端指定 status 无效
	o.Status = "draft"
	if err := h.repo.CreateOrder(o); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建订单失败")
		return
	}
	response.Created(c, o)
}

func (h *Handler) UpdateOrder(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.CheckWriteAccess("orders", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	// P0-3：状态/编号等系统字段禁止经 PUT 直写（订单状态走审批/签收等专用端点）
	stripProtectedFields(updates,
		"id", "orderNumber", "createdAt", "updatedAt", "status",
		"signoffDate", "signoffBy")
	if !h.repo.UpdateOrder(id, updates) {
		response.NotFound(c, "订单不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteOrder(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.CheckWriteAccess("orders", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	if !h.repo.DeleteOrder(id) {
		response.NotFound(c, "订单不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetOrderItems(c *gin.Context) {
	orderID := c.Param("id")
	// H1 数据范围：检查订单读权限
	scope := h.dataScope(c)
	if scope.Mode != model.DataScopeAll && scope.Mode != model.DataScopeAllRead {
		var order model.Order
		if err := h.repo.DB().Where("id = ?", orderID).First(&order).Error; err != nil {
			response.NotFound(c, "订单不存在")
			return
		}
		if scope.Mode == model.DataScopeSelf && order.OwnerID != scope.UserID {
			response.Fail(c, http.StatusForbidden, "无权访问他人数据")
			return
		}
		if scope.Mode == model.DataScopeDept {
			found := false
			for _, uid := range scope.UserIDs {
				if uid == order.OwnerID {
					found = true
					break
				}
			}
			if !found {
				response.Fail(c, http.StatusForbidden, "无权访问他人数据")
				return
			}
		}
	}
	response.OK(c, h.repo.GetOrderItems(orderID))
}

func (h *Handler) CreateOrderItem(c *gin.Context) {
	orderID := c.Param("id")
	// H1 子资源权限：检查订单写权限
	if !h.repo.CheckWriteAccess("orders", orderID, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	var item model.OrderItem
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.OrderID = orderID
	h.repo.CreateOrderItem(item)
	response.Created(c, item)
}

func (h *Handler) UpdateOrderItem(c *gin.Context) {
	iid := c.Param("iid")
	// H1 子资源权限：通过订单项关联到订单进行权限校验
	item := h.repo.GetOrderItemByID(iid)
	if item == nil {
		response.NotFound(c, "订单明细不存在")
		return
	}
	if !h.repo.CheckWriteAccess("orders", item.OrderID, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateOrderItem(iid, updates) {
		response.NotFound(c, "订单明细不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteOrderItem(c *gin.Context) {
	iid := c.Param("iid")
	// H1 子资源权限：通过订单项关联到订单进行权限校验
	item := h.repo.GetOrderItemByID(iid)
	if item == nil {
		response.NotFound(c, "订单明细不存在")
		return
	}
	if !h.repo.CheckWriteAccess("orders", item.OrderID, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	if !h.repo.DeleteOrderItem(iid) {
		response.NotFound(c, "订单明细不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetInvoices(c *gin.Context) {
	customerID := c.Query("customerId")
	response.OK(c, h.repo.GetInvoices(customerID))
}

func (h *Handler) GetInvoice(c *gin.Context) {
	id := c.Param("id")
	inv, ok := h.repo.GetInvoice(id)
	if !ok {
		response.NotFound(c, "发票不存在")
		return
	}
	response.OK(c, inv)
}

func (h *Handler) CreateInvoice(c *gin.Context) {
	var inv model.Invoice
	if err := c.ShouldBindJSON(&inv); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	// P0 修复:原实现税额/含税价完全信任客户端。现服务端重算并做基础校验。
	if inv.Amount <= 0 {
		response.Fail(c, http.StatusBadRequest, "开票金额必须大于 0")
		return
	}
	if inv.ContractID != "" {
		cont := h.repo.GetContract(inv.ContractID)
		if cont == nil {
			response.Fail(c, http.StatusBadRequest, "关联合同不存在")
			return
		}
		// P2 开票额度校验：累计开票（含本次）不得超合同总额
		if cont.Amount > 0 {
			invoiced := h.repo.GetContractInvoicedTotal(inv.ContractID)
			if invoiced+inv.Amount > float64(cont.Amount)+0.005 {
				response.Fail(c, http.StatusBadRequest,
					fmt.Sprintf("开票金额超出合同额度：合同 %.2f 元，已开票 %.2f 元", float64(cont.Amount), invoiced))
				return
			}
		}
	}
	if inv.TaxRate < 0 || inv.TaxRate > 100 {
		response.Fail(c, http.StatusBadRequest, "税率必须在 0-100 之间")
		return
	}
	// 税额以「不含税金额 × 税率」服务端重算(四舍五入到分),不采纳客户端传值
	inv.TaxAmount = math.Round(inv.Amount*inv.TaxRate/100*100) / 100
	inv.TotalWithTax = math.Round((inv.Amount+inv.TaxAmount)*100) / 100
	// L2 创建旁路封堵：新建开票申请一律 draft，客户端指定 status（如 issued）无效
	inv.Status = "draft"
	if err := h.repo.CreateInvoice(&inv); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建开票申请失败")
		return
	}
	response.Created(c, inv)
}

func (h *Handler) UpdateInvoice(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.CheckWriteAccess("invoices", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	// P0-3：状态/编号/金额禁止经 PUT 直写（发票状态走 ApplyInvoiceAction 状态机与开票审批）
	stripProtectedFields(updates,
		"id", "invoiceNumber", "createdAt", "updatedAt", "status",
		"amount", "taxRate", "taxAmount", "totalWithTax")
	if !h.repo.UpdateInvoice(id, updates) {
		response.NotFound(c, "发票不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteInvoice(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.CheckWriteAccess("invoices", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	if !h.repo.DeleteInvoice(id) {
		response.NotFound(c, "发票不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetPaymentRecords(c *gin.Context) {
 records, err := h.repo.GetPaymentRecordsScoped(c.Param("id"), h.dataScope(c))
 if err != nil { paymentError(c, err); return }
 h.maskPaymentRecords(c, records)
 response.OK(c, records)
}

func (h *Handler) CreatePaymentRecord(c *gin.Context) {
	contractID := c.Param("id")
	// H1 子资源权限：检查合同写权限
	if !h.checkParentAccess(c, "contracts", contractID) {
		return
	}
	var p model.PaymentRecord
	if err := c.ShouldBindJSON(&p); err != nil { response.Fail(c, http.StatusBadRequest, "参数错误"); return }
	p.ContractID = contractID
	if err := h.repo.CreatePendingPayment(&p, h.dataScope(c)); err != nil { paymentError(c, err); return }
	h.maskPaymentRecord(c, &p)
	response.Created(c, p)
}

func (h *Handler) UpdatePaymentRecord(c *gin.Context) {
 var updates map[string]interface{}
 if err := c.ShouldBindJSON(&updates); err != nil { response.Fail(c, http.StatusBadRequest, "参数错误"); return }
 user := c.MustGet("user").(*model.User)
 // Validation, confirmation and all ledger effects commit or roll back together.
 if err := h.repo.ChangePayment(c.Param("id"), updates, h.dataScope(c), user.ID); err != nil { paymentError(c, err); return }
 response.OK(c, nil)
}

func (h *Handler) DeletePaymentRecord(c *gin.Context) {
 if err := h.repo.RemovePayment(c.Param("id"), h.dataScope(c)); err != nil { paymentError(c, err); return }
 response.OK(c, nil)
}

func (h *Handler) GetAccountsReceivable(c *gin.Context) {
	customerID := c.Query("customerId")
	response.OK(c, h.repo.GetAccountsReceivable(customerID))
}

func (h *Handler) CreateAccountsReceivable(c *gin.Context) {
	var ar model.AccountsReceivable
	if err := c.ShouldBindJSON(&ar); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.CreateAccountsReceivable(ar)
	response.Created(c, ar)
}

func (h *Handler) UpdateAccountsReceivable(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateAccountsReceivable(id, updates) {
		response.NotFound(c, "应收账款不存在")
		return
	}
	response.OK(c, nil)
}

// GetArAgingAnalysis 账龄分析报表
func (h *Handler) GetArAgingAnalysis(c *gin.Context) {
	items := h.repo.GetAccountsReceivable("")
	now := time.Now()

	buckets := map[string]map[string]interface{}{
		"current": {"label": "未到期", "count": 0, "amount": 0.0},
		"1-30":    {"label": "1-30天", "count": 0, "amount": 0.0},
		"31-60":   {"label": "31-60天", "count": 0, "amount": 0.0},
		"61-90":   {"label": "61-90天", "count": 0, "amount": 0.0},
		"90+":     {"label": "90天以上", "count": 0, "amount": 0.0},
	}

		var totalAmount, totalReceived, totalBalance, overdueAmount float64
	for _, ar := range items {
		totalAmount += ar.OriginalAmount
		totalReceived += ar.ReceivedAmount
		totalBalance += ar.Balance

		// 修复 F6：统一"到期次日才算逾期"口径，与 arAgingBucket/RecalculateArAging 一致
		// 原 now.After(due) 在到期当天（due 00:00:00 vs now 当前时间）会误判为逾期
		if ar.DueDate != "" {
			if due, err := time.Parse("2006-01-02", ar.DueDate); err == nil {
				today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
				agingDays := int(today.Sub(due).Hours() / 24)
				if agingDays > 0 {
					overdueAmount += ar.Balance
				}
			}
		}

		bucket := ar.AgingBucket
		if bucket == "" {
			bucket = "current"
		}
		if b, ok := buckets[bucket]; ok {
			b["count"] = b["count"].(int) + 1
			b["amount"] = b["amount"].(float64) + ar.Balance
		}
	}

	// 计算 DSO (Days Sales Outstanding)
	dso := 0.0
	if totalAmount > 0 {
		dso = totalBalance / totalAmount * 365
	}

	response.OK(c, gin.H{
		"buckets":       buckets,
		"totalAmount":   totalAmount,
		"totalReceived": totalReceived,
		"totalBalance":  totalBalance,
		"overdueAmount": overdueAmount,
		"overdueRate":   safeDiv(overdueAmount, totalBalance) * 100,
		"dso":           dso,
		"customerCount": len(items),
	})
}

// arAgingBucket P2 统一账龄桶口径：调度器/报表/手动重算共用，
// 防止三处口径分裂（原调度器缺 1-30 桶，逾期 1-30 天被错记 current，报表 1-30 桶恒空）。
func arAgingBucket(agingDays int) string {
	switch {
	case agingDays > 90:
		return "90+"
	case agingDays > 60:
		return "61-90"
	case agingDays > 30:
		return "31-60"
	case agingDays > 0:
		return "1-30"
	default:
		return "current"
	}
}

// RecalculateArAging 手动触发账龄重算
func (h *Handler) RecalculateArAging(c *gin.Context) {
	items := h.repo.GetAccountsReceivable("")
	now := time.Now()
	updated := 0

	for _, ar := range items {
		if ar.DueDate == "" {
			continue
		}
		due, err := time.Parse("2006-01-02", ar.DueDate)
		if err != nil {
			continue
		}

		agingDays := int(now.Sub(due).Hours() / 24)
		if agingDays < 0 {
			agingDays = 0
		}

		bucket := arAgingBucket(agingDays)

		status := ar.Status
		if ar.Balance <= 0 {
			status = "paid"
		} else if agingDays > 0 && status != "bad_debt" {
			status = "overdue"
		} else if ar.ReceivedAmount > 0 && ar.Balance > 0 {
			status = "partially_paid"
		}

		if agingDays != ar.AgingDays || bucket != ar.AgingBucket || status != ar.Status {
			updates := map[string]interface{}{
				"aging_days":   agingDays,
				"aging_bucket": bucket,
				"status":       status,
			}
			if h.repo.UpdateAccountsReceivable(ar.ID, updates) {
				updated++
			}
		}
	}

	response.OK(c, gin.H{"updated": updated, "total": len(items)})
}

// AddCollectionAction 添加催收记录
func (h *Handler) AddCollectionAction(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Action string `json:"action" binding:"required"`
		Note   string `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	// 获取现有记录
	items := h.repo.GetAccountsReceivable("")
	var target *model.AccountsReceivable
	for i := range items {
		if items[i].ID == id {
			target = &items[i]
			break
		}
	}
	if target == nil {
		response.NotFound(c, "应收账款不存在")
		return
	}

	action := fmt.Sprintf("[%s] %s: %s", time.Now().Format("2006-01-02 15:04"), req.Action, req.Note)
	actions := append(target.CollectionActions, action)

	if !h.repo.UpdateAccountsReceivable(id, map[string]interface{}{"collectionActions": actions}) {
		response.Fail(c, http.StatusInternalServerError, "更新失败")
		return
	}
	response.OK(c, nil)
}

// GetArAlerts 应收预警列表
func (h *Handler) GetArAlerts(c *gin.Context) {
	items := h.repo.GetAccountsReceivable("")
	now := time.Now()
	var alerts []gin.H

	for _, ar := range items {
		if ar.Balance <= 0 || ar.Status == "bad_debt" {
			continue
		}

		if ar.DueDate == "" {
			continue
		}
		due, err := time.Parse("2006-01-02", ar.DueDate)
		if err != nil {
			continue
		}

		daysOverdue := int(now.Sub(due).Hours() / 24)
		if daysOverdue < 0 {
			// 未到期但即将到期（7天内）
			daysUntilDue := -daysOverdue
			if daysUntilDue <= 7 {
				alerts = append(alerts, gin.H{
					"id":           ar.ID,
					"customerId":   ar.CustomerID,
					"contractId":   ar.ContractID,
					"amount":       ar.Balance,
					"dueDate":      ar.DueDate,
					"daysUntilDue": daysUntilDue,
					"type":         "upcoming",
					"level":        "warning",
					"message":      fmt.Sprintf("应收款将在 %d 天后到期", daysUntilDue),
				})
			}
		} else {
			// 已逾期
			level := "warning"
			if daysOverdue > 90 {
				level = "critical"
			} else if daysOverdue > 30 {
				level = "danger"
			}
			alerts = append(alerts, gin.H{
				"id":          ar.ID,
				"customerId":  ar.CustomerID,
				"contractId":  ar.ContractID,
				"amount":      ar.Balance,
				"dueDate":     ar.DueDate,
				"daysOverdue": daysOverdue,
				"type":        "overdue",
				"level":       level,
				"message":     fmt.Sprintf("应收款已逾期 %d 天", daysOverdue),
			})
		}
	}

	// 按逾期天数排序(upcoming 类型无 daysOverdue 键,安全断言避免 panic)
	sort.Slice(alerts, func(i, j int) bool {
		a, _ := alerts[i]["daysOverdue"].(int)
		b, _ := alerts[j]["daysOverdue"].(int)
		return a > b
	})

	response.OK(c, alerts)
}

func safeDiv(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

func (h *Handler) GetAllOrders(c *gin.Context) {
	response.OK(c, h.repo.GetOrders(""))
}

func (h *Handler) GetAllPayments(c *gin.Context) {
	response.OK(c, h.repo.GetPaymentRecords(""))
}

func (h *Handler) GetAllSupportTickets(c *gin.Context) {
	// 数据范围修复:此前任何持 customer:view 者可见全公司工单。
	// 现非管理员仅可见与自己相关(经办或上报)的工单。
	user := c.MustGet("user").(*model.User)
	if user.IsAdmin {
		response.OK(c, h.repo.GetSupportTickets(""))
		return
	}
	response.OK(c, h.repo.GetSupportTicketsByUser(user.ID))
}

// ═══════════════════════════════════════════
// Phase 4: Project Delivery Handlers (项目交付)
// ═══════════════════════════════════════════

func (h *Handler) GetProjects(c *gin.Context) {
	response.OK(c, h.repo.GetProjects())
}

func (h *Handler) GetProject(c *gin.Context) {
	id := c.Param("id")
	p, ok := h.repo.GetProject(id)
	if !ok {
		response.NotFound(c, "项目不存在")
		return
	}
	response.OK(c, p)
}

func (h *Handler) CreateProject(c *gin.Context) {
	var p model.Project
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	user := c.MustGet("user").(*model.User)
	p.ProjectManager = user.Name
	h.repo.CreateProject(&p)
	response.Created(c, p)
}

func (h *Handler) UpdateProject(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateProject(id, updates) {
		response.NotFound(c, "项目不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteProject(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.DeleteProject(id) {
		response.NotFound(c, "项目不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetProjectMembers(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectMembers(projectID))
}

func (h *Handler) CreateProjectMember(c *gin.Context) {
	projectID := c.Param("id")
	var m model.ProjectMember
	if err := c.ShouldBindJSON(&m); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	m.ProjectID = projectID
	h.repo.CreateProjectMember(m)
	response.Created(c, m)
}

func (h *Handler) DeleteProjectMember(c *gin.Context) {
	mid := c.Param("mid")
	if !h.repo.DeleteProjectMember(mid) {
		response.NotFound(c, "项目成员不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetProjectMilestones(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectMilestones(projectID))
}

// GetAllProjectMilestones GET /project-milestones
// P2 性能修复：里程碑批量端点，消除项目组合页逐项目 N+1 并发请求导致的加载缓慢
// （暴露面与逐项目接口一致：均要求 project:view）
func (h *Handler) GetAllProjectMilestones(c *gin.Context) {
	response.OK(c, h.repo.GetAllProjectMilestones())
}

func (h *Handler) CreateProjectMilestone(c *gin.Context) {
	projectID := c.Param("id")
	var m model.ProjectMilestone
	if err := c.ShouldBindJSON(&m); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	m.ProjectID = projectID
	h.repo.CreateProjectMilestone(m)
	response.Created(c, m)
}

// P2 项目交付状态机（收敛自 DDL 注释枚举，替代裸 map 任意字符串直写）
var milestoneStatusTransitions = map[string][]string{
	"planned":     {"in_progress", "skipped"},
	"in_progress": {"achieved", "delayed", "skipped"},
	"delayed":     {"in_progress", "achieved", "skipped"},
	"achieved":    {},
	"skipped":     {"planned"},
}

var taskStatusTransitions = map[string][]string{
	"todo":        {"in_progress", "blocked"},
	"in_progress": {"review", "blocked", "done"},
	"review":      {"done", "in_progress"},
	"blocked":     {"in_progress", "todo"},
	"done":        {},
}

var riskStatusTransitions = map[string][]string{
	"identified": {"assessing", "closed"},
	"assessing":  {"responding", "monitoring", "closed"},
	"responding": {"monitoring", "occurred", "closed"},
	"monitoring": {"responding", "occurred", "closed"},
	"occurred":   {"closed"},
	"closed":     {},
}

// validateProjectStatusChange P2：校验 updates 中的 status 变更是否合法。
// 返回 false 时已写响应；未知历史状态（旧数据）放宽为仅枚举校验。
func validateProjectStatusChange(c *gin.Context, updates map[string]interface{}, table map[string][]string, current, entity string) bool {
	s, ok := updates["status"].(string)
	if !ok || s == "" {
		return true
	}
	if s == current {
		delete(updates, "status")
		return true
	}
	if _, known := table[s]; !known {
		response.Fail(c, http.StatusBadRequest, fmt.Sprintf("无效的%s状态：%s", entity, s))
		return false
	}
	froms, knownFrom := table[current]
	if knownFrom {
		allowed := false
		for _, t := range froms {
			if t == s {
				allowed = true
				break
			}
		}
		if !allowed {
			response.Fail(c, http.StatusBadRequest,
				fmt.Sprintf("%s状态不允许从 %s 变更为 %s", entity, current, s))
			return false
		}
	}
	return true
}

func (h *Handler) UpdateProjectMilestone(c *gin.Context) {
	mid := c.Param("mid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	m := h.repo.GetProjectMilestoneByID(mid)
	if m == nil {
		response.NotFound(c, "里程碑不存在")
		return
	}
	if !validateProjectStatusChange(c, updates, milestoneStatusTransitions, m.Status, "里程碑") {
		return
	}
	stripProtectedFields(updates, "id", "projectId", "createdAt", "updatedAt")
	if !h.repo.UpdateProjectMilestone(mid, updates) {
		response.NotFound(c, "里程碑不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteProjectMilestone(c *gin.Context) {
	mid := c.Param("mid")
	if !h.repo.DeleteProjectMilestone(mid) {
		response.NotFound(c, "里程碑不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetProjectTasks(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectTasks(projectID))
}

func (h *Handler) CreateProjectTask(c *gin.Context) {
	projectID := c.Param("id")
	var t model.ProjectTask
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	t.ProjectID = projectID
	h.repo.CreateProjectTask(t)
	response.Created(c, t)
}

func (h *Handler) UpdateProjectTask(c *gin.Context) {
	tid := c.Param("tid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	t := h.repo.GetProjectTaskByID(tid)
	if t == nil {
		response.NotFound(c, "任务不存在")
		return
	}
	if !validateProjectStatusChange(c, updates, taskStatusTransitions, t.Status, "任务") {
		return
	}
	stripProtectedFields(updates, "id", "projectId", "createdAt", "updatedAt")
	if !h.repo.UpdateProjectTask(tid, updates) {
		response.NotFound(c, "任务不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteProjectTask(c *gin.Context) {
	tid := c.Param("tid")
	if !h.repo.DeleteProjectTask(tid) {
		response.NotFound(c, "任务不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetProjectDeliverables(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectDeliverables(projectID))
}

func (h *Handler) CreateProjectDeliverable(c *gin.Context) {
	projectID := c.Param("id")
	var d model.ProjectDeliverable
	if err := c.ShouldBindJSON(&d); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	d.ProjectID = projectID
	h.repo.CreateProjectDeliverable(d)
	response.Created(c, d)
}

func (h *Handler) UpdateProjectDeliverable(c *gin.Context) {
	did := c.Param("did")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateProjectDeliverable(did, updates) {
		response.NotFound(c, "交付物不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteProjectDeliverable(c *gin.Context) {
	did := c.Param("did")
	if !h.repo.DeleteProjectDeliverable(did) {
		response.NotFound(c, "交付物不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetProjectRisks(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectRisks(projectID))
}

func (h *Handler) CreateProjectRisk(c *gin.Context) {
	projectID := c.Param("id")
	var rk model.ProjectRisk
	if err := c.ShouldBindJSON(&rk); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	rk.ProjectID = projectID
	h.repo.CreateProjectRisk(rk)
	response.Created(c, rk)
}

func (h *Handler) UpdateProjectRisk(c *gin.Context) {
	rid := c.Param("rid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	rk := h.repo.GetProjectRiskByID(rid)
	if rk == nil {
		response.NotFound(c, "风险不存在")
		return
	}
	if !validateProjectStatusChange(c, updates, riskStatusTransitions, rk.Status, "风险") {
		return
	}
	stripProtectedFields(updates, "id", "projectId", "createdAt", "updatedAt")
	if !h.repo.UpdateProjectRisk(rid, updates) {
		response.NotFound(c, "风险不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteProjectRisk(c *gin.Context) {
	rid := c.Param("rid")
	if !h.repo.DeleteProjectRisk(rid) {
		response.NotFound(c, "风险不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetProjectIssues(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectIssues(projectID))
}

func (h *Handler) CreateProjectIssue(c *gin.Context) {
	projectID := c.Param("id")
	var i model.ProjectIssue
	if err := c.ShouldBindJSON(&i); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	i.ProjectID = projectID
	h.repo.CreateProjectIssue(i)
	response.Created(c, i)
}

func (h *Handler) UpdateProjectIssue(c *gin.Context) {
	iid := c.Param("iid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateProjectIssue(iid, updates) {
		response.NotFound(c, "问题不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteProjectIssue(c *gin.Context) {
	iid := c.Param("iid")
	if !h.repo.DeleteProjectIssue(iid) {
		response.NotFound(c, "问题不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetProjectChanges(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectChanges(projectID))
}

func (h *Handler) CreateProjectChange(c *gin.Context) {
	projectID := c.Param("id")
	var ch model.ProjectChange
	if err := c.ShouldBindJSON(&ch); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	ch.ProjectID = projectID
	h.repo.CreateProjectChange(ch)
	response.Created(c, ch)
}

func (h *Handler) UpdateProjectChange(c *gin.Context) {
	cid := c.Param("cid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateProjectChange(cid, updates) {
		response.NotFound(c, "变更记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetProjectDocuments(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectDocuments(projectID))
}

func (h *Handler) CreateProjectDocument(c *gin.Context) {
	projectID := c.Param("id")
	var d model.ProjectDocument
	if err := c.ShouldBindJSON(&d); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	d.ProjectID = projectID
	h.repo.CreateProjectDocument(d)
	response.Created(c, d)
}

func (h *Handler) UpdateProjectDocument(c *gin.Context) {
	did := c.Param("did")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateProjectDocument(did, updates) {
		response.NotFound(c, "文档不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteProjectDocument(c *gin.Context) {
	did := c.Param("did")
	if !h.repo.DeleteProjectDocument(did) {
		response.NotFound(c, "文档不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetProjectAcceptances(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetProjectAcceptances(projectID))
}

func (h *Handler) CreateProjectAcceptance(c *gin.Context) {
	projectID := c.Param("id")
	var a model.ProjectAcceptance
	if err := c.ShouldBindJSON(&a); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	a.ProjectID = projectID
	h.repo.CreateProjectAcceptance(&a)
	response.Created(c, a)
}

func (h *Handler) UpdateProjectAcceptance(c *gin.Context) {
	aid := c.Param("aid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	// P2 口径归一：accepted/approved 为历史同义词，统一规范为 passed（DDL 枚举唯一合法终值）；
	// 同时做枚举校验，禁止任意字符串直写
	if s, ok := updates["status"].(string); ok && s != "" {
		switch s {
		case "accepted", "approved":
			s = "passed"
			updates["status"] = s
		case "pending", "internal_check", "submitted", "customer_review", "passed", "failed":
		default:
			response.Fail(c, http.StatusBadRequest, "无效的验收状态："+s)
			return
		}
	}
	before, exists := h.repo.GetProjectAcceptance(aid)
	if !h.repo.UpdateProjectAcceptance(aid, updates) {
		response.NotFound(c, "验收记录不存在")
		return
	}
	// 数据流步骤5：验收通过 → 付款条件达成 → 通知开票
	if s, ok := updates["status"].(string); ok && s == "passed" {
		if !exists || before.Status != s {
			if after, ok2 := h.repo.GetProjectAcceptance(aid); ok2 {
				// Sprint11 任务#10：先触发验收审批流
				// P0-6：流程解析失败则回滚验收状态，禁止"已通过却无审批单"的悬空态
				if err := h.triggerAcceptanceApproval(c, &after); err != nil {
					h.repo.UpdateProjectAcceptance(aid, map[string]interface{}{"status": before.Status})
					response.Fail(c, http.StatusInternalServerError, "触发验收审批失败："+err.Error())
					return
				}
				h.onAcceptancePassed(&after)
			}
		}
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteProjectAcceptance(c *gin.Context) {
	if !h.repo.DeleteProjectAcceptance(c.Param("aid")) {
		response.NotFound(c, "验收记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetTestCases(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetTestCases(projectID))
}

func (h *Handler) CreateTestCase(c *gin.Context) {
	projectID := c.Param("id")
	var tc model.TestCase
	if err := c.ShouldBindJSON(&tc); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	tc.ProjectID = projectID
	h.repo.CreateTestCase(tc)
	response.Created(c, tc)
}

func (h *Handler) UpdateTestCase(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateTestCase(id, updates) {
		response.NotFound(c, "测试用例不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteTestCase(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.DeleteTestCase(id) {
		response.NotFound(c, "测试用例不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetBugs(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetBugs(projectID))
}

func (h *Handler) CreateBug(c *gin.Context) {
	projectID := c.Param("id")
	var b model.Bug
	if err := c.ShouldBindJSON(&b); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	b.ProjectID = projectID
	h.repo.CreateBug(b)
	// A10-06：致命缺陷即时 P0 通知（提示阻断发布）
	if b.Severity == "fatal" || b.Severity == "critical" {
		h.notifyFatalBug(&b)
	}
	response.Created(c, b)
}

func (h *Handler) UpdateBug(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateBug(id, updates) {
		response.NotFound(c, "缺陷不存在")
		return
	}
	// A10-06：严重级升级为致命时即时通知
	if sev, ok := updates["severity"].(string); ok && (sev == "fatal" || sev == "critical") {
		if b, ok2 := h.repo.GetBug(id); ok2 {
			h.notifyFatalBug(&b)
		}
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteBug(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.DeleteBug(id) {
		response.NotFound(c, "缺陷不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetDeploymentRecords(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetDeploymentRecords(projectID))
}

func (h *Handler) CreateDeploymentRecord(c *gin.Context) {
	projectID := c.Param("id")
	var d model.DeploymentRecord
	if err := c.ShouldBindJSON(&d); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	d.ProjectID = projectID
	h.repo.CreateDeploymentRecord(d)
	response.Created(c, d)
}

func (h *Handler) UpdateDeploymentRecord(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	// A10-07: 部署失败→自动通知回滚
	if status, ok := updates["status"]; ok && status == "failed" {
		if existing, found := h.repo.GetDeploymentRecord(id); found && existing.Status != "failed" {
			h.notifyUser(existing.DeployedBy, "deployment", "P0",
				"部署失败告警",
				fmt.Sprintf("项目 %s 版本 %s 部署失败，请检查并决定是否触发回滚", existing.ProjectID, existing.Version),
				fmt.Sprintf("/projects/%s", existing.ProjectID),
				id, "deployment")
			if proj, projOk := h.repo.GetProject(existing.ProjectID); projOk {
				h.notifyUser(proj.ProjectManager, "deployment", "P0",
					"部署失败告警",
					fmt.Sprintf("项目 %s 版本 %s 部署失败，请关注", proj.Name, existing.Version),
					fmt.Sprintf("/projects/%s", existing.ProjectID),
					id, "deployment")
			}
		}
	}
	if !h.repo.UpdateDeploymentRecord(id, updates) {
		response.NotFound(c, "部署记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteDeploymentRecord(c *gin.Context) {
	if !h.repo.DeleteDeploymentRecord(c.Param("id")) {
		response.NotFound(c, "部署记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetTrainingRecords(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetTrainingRecords(projectID))
}

func (h *Handler) CreateTrainingRecord(c *gin.Context) {
	projectID := c.Param("id")
	var t model.TrainingRecord
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	t.ProjectID = projectID
	h.repo.CreateTrainingRecord(t)
	response.Created(c, t)
}

func (h *Handler) UpdateTrainingRecord(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateTrainingRecord(id, updates) {
		response.NotFound(c, "培训记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteTrainingRecord(c *gin.Context) {
	if !h.repo.DeleteTrainingRecord(c.Param("id")) {
		response.NotFound(c, "培训记录不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Phase 5: Customer Success Handlers (售后客户成功)
// ═══════════════════════════════════════════

func (h *Handler) GetSupportTickets(c *gin.Context) {
	customerID := c.Param("id")
	response.OK(c, h.repo.GetSupportTickets(customerID))
}

func (h *Handler) GetSupportTicket(c *gin.Context) {
	id := c.Param("id")
	t, ok := h.repo.GetSupportTicket(id)
	if !ok {
		response.NotFound(c, "工单不存在")
		return
	}
	response.OK(c, t)
}

func (h *Handler) CreateSupportTicket(c *gin.Context) {
	customerID := c.Param("id")
	var t model.SupportTicket
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(t.Title) == "" || (t.Status != "" && t.Status != "open" && t.Status != "waiting") {
		response.Fail(c, http.StatusBadRequest, "标题必填，新工单只能为待处理或等待中")
		return
	}
	if !h.repo.CheckWriteAccess("customers", customerID, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权为此客户创建工单")
		return
	}
	t.CustomerID = customerID
	t.ID, t.TicketNumber, t.CreatedAt, t.UpdatedAt = "", "", "", ""
	t.ReporterID = c.MustGet("user").(*model.User).ID
	t.FirstResponseAt, t.ResolvedAt, t.ClosedAt, t.VerifiedAt = "", "", "", ""
	t.SlaWarnStage, t.ResponseWarnStage, t.SlaBreached, t.EscalationLevel = "", "", false, 0
	t.SatisfactionScore, t.SatisfactionComment = 0, ""
	if err := h.repo.CreateSupportTicketWithSLA(&t); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建工单失败")
		return
	}
	response.Created(c, t)
}

func (h *Handler) UpdateSupportTicket(c *gin.Context) {
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	fields := map[string]string{
		"status": "status", "title": "title", "description": "description", "priority": "priority",
		"assigneeId": "assignee_id", "resolution": "resolution", "complaintLevel": "complaint_level",
		"relatedKbId": "related_kb_id", "tags": "tags", "ticketType": "ticket_type",
	}
	updates := map[string]interface{}{}
	for key, value := range input {
		column, ok := fields[key]
		if !ok {
			response.Fail(c, http.StatusBadRequest, "不允许修改工单字段："+key)
			return
		}
		if key == "tags" {
			items, valid := value.([]interface{})
			if !valid { response.Fail(c, http.StatusBadRequest, "tags 必须为字符串数组"); return }
			for _, item := range items { if _, valid := item.(string); !valid { response.Fail(c, http.StatusBadRequest, "tags 必须为字符串数组"); return } }
		} else if _, valid := value.(string); !valid {
			response.Fail(c, http.StatusBadRequest, key+" 必须为字符串")
			return
		}
		updates[column] = value
	}
	h.mutateSupportTicket(c, func(tx *Handler, ticket *model.SupportTicket) error {
		if status, ok := updates["status"].(string); ok && status != ticket.Status && (status == "closed" || status == "verified") {
			return repository.ErrTicketState // 关单必须经过客户验证或超时自动关单。
		}
		return tx.repo.UpdateSupportTicketState(ticket, updates, time.Now())
	})
}

func (h *Handler) DeleteSupportTicket(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.CheckWriteAccess("support_tickets", id, h.dataScope(c)) {
		response.Fail(c, http.StatusForbidden, "无权操作他人数据")
		return
	}
	if !h.repo.DeleteSupportTicket(id) {
		response.NotFound(c, "工单不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetSLAConfigs(c *gin.Context) {
	response.OK(c, h.repo.GetSLAConfigs())
}

func (h *Handler) CreateSLAConfig(c *gin.Context) {
	var s model.SLAConfig
	if err := c.ShouldBindJSON(&s); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.CreateSLAConfig(s)
	response.Created(c, s)
}

func (h *Handler) UpdateSLAConfig(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateSLAConfig(id, updates) {
		response.NotFound(c, "SLA配置不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetChangeRequests(c *gin.Context) {
	customerID := c.Param("id")
	response.OK(c, h.repo.GetChangeRequests(customerID))
}

func (h *Handler) CreateChangeRequest(c *gin.Context) {
	customerID := c.Param("id")
	var cr model.ChangeRequest
	if err := c.ShouldBindJSON(&cr); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	cr.CustomerID = customerID
	h.repo.CreateChangeRequest(cr)
	response.Created(c, cr)
}

func (h *Handler) UpdateChangeRequest(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateChangeRequest(id, updates) {
		response.NotFound(c, "变更请求不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetCustomerSurveys(c *gin.Context) {
	customerID := c.Param("id")
	response.OK(c, h.repo.GetCustomerSatisfactionSurveys(customerID))
}

func (h *Handler) CreateCustomerSurvey(c *gin.Context) {
	customerID := c.Param("id")
	var s model.CustomerSatisfactionSurvey
	if err := c.ShouldBindJSON(&s); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	s.CustomerID = customerID
	h.repo.CreateCustomerSatisfactionSurvey(s)
	// A12-03：NPS≥9 自动创建转介绍请求任务
	if s.NPSScore >= 9 {
		cust := h.repo.GetCustomer(customerID)
		ownerID := ""
		custName := customerID
		if cust != nil {
			ownerID = cust.OwnerID
			custName = cust.Name
		}
		task := &model.ActionTask{
			Title:       fmt.Sprintf("转介绍请求：%s（NPS %d）", custName, s.NPSScore),
			Description: fmt.Sprintf("客户「%s」NPS 评分 %d（推荐者），请适时请求转介绍并记录来源", custName, s.NPSScore),
			Source:      "referral",
			CustomerID:  customerID,
			AssigneeID:  ownerID,
			DueDate:     time.Now().AddDate(0, 0, 7).Format("2006-01-02"),
			CreatedBy:   "system",
		}
		if h.repo.CreateActionTask(task) == nil && ownerID != "" {
			h.notifyUser(ownerID, "reminder", "P2", "NPS≥9：请求转介绍",
				fmt.Sprintf("客户「%s」NPS %d，已自动创建转介绍任务，请把握时机请求转介绍", custName, s.NPSScore),
				"/customers", customerID, "customer")
		}
	}
	response.Created(c, s)
}

func (h *Handler) GetKBArticles(c *gin.Context) {
	category := c.Query("category")
	response.OK(c, h.repo.GetKBArticles(category))
}

func (h *Handler) GetKBArticle(c *gin.Context) {
	id := c.Param("id")
	a, ok := h.repo.GetKBArticle(id)
	if !ok {
		response.NotFound(c, "知识库文章不存在")
		return
	}
	response.OK(c, a)
}

func (h *Handler) CreateKBArticle(c *gin.Context) {
	var a model.KnowledgeBaseArticle
	if err := c.ShouldBindJSON(&a); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.CreateKBArticle(a)
	response.Created(c, a)
}

func (h *Handler) UpdateKBArticle(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateKBArticle(id, updates) {
		response.NotFound(c, "知识库文章不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteKBArticle(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.DeleteKBArticle(id) {
		response.NotFound(c, "知识库文章不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetOperationLogs(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetOperationLogs(projectID))
}

func (h *Handler) CreateOperationLog(c *gin.Context) {
	projectID := c.Param("id")
	var l model.OperationLog
	if err := c.ShouldBindJSON(&l); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	l.ProjectID = projectID
	h.repo.CreateOperationLog(l)
	response.Created(c, l)
}

func (h *Handler) UpdateOperationLog(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateOperationLog(id, updates) {
		response.NotFound(c, "运维日志不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetIncidentReports(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetIncidentReports(projectID))
}

func (h *Handler) CreateIncidentReport(c *gin.Context) {
	projectID := c.Param("id")
	var ir model.IncidentReport
	if err := c.ShouldBindJSON(&ir); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	ir.ProjectID = projectID
	h.repo.CreateIncidentReport(ir)
	response.Created(c, ir)
}

func (h *Handler) UpdateIncidentReport(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateIncidentReport(id, updates) {
		response.NotFound(c, "事故报告不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// Phase 6: Renewal & Expansion Handlers (续约增购)
// ═══════════════════════════════════════════

func (h *Handler) GetRenewalOpportunities(c *gin.Context) {
	response.OK(c, h.repo.GetRenewalOpportunities())
}

func (h *Handler) GetRenewalOpportunity(c *gin.Context) {
	id := c.Param("id")
	o, ok := h.repo.GetRenewalOpportunity(id)
	if !ok {
		response.NotFound(c, "续约机会不存在")
		return
	}
	response.OK(c, o)
}

func (h *Handler) CreateRenewalOpportunity(c *gin.Context) {
	var o model.RenewalOpportunity
	if err := c.ShouldBindJSON(&o); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.CreateRenewalOpportunity(&o)
	response.Created(c, o)
}

func (h *Handler) UpdateRenewalOpportunity(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateRenewalOpportunity(id, updates) {
		response.NotFound(c, "续约机会不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteRenewalOpportunity(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.DeleteRenewalOpportunity(id) {
		response.NotFound(c, "续约机会不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetUpsellOpportunities(c *gin.Context) {
	customerID := c.Query("customerId")
	response.OK(c, h.repo.GetUpsellOpportunities(customerID))
}

func (h *Handler) CreateUpsellOpportunity(c *gin.Context) {
	var o model.UpsellOpportunity
	if err := c.ShouldBindJSON(&o); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.CreateUpsellOpportunity(o)
	response.Created(c, o)
}

func (h *Handler) UpdateUpsellOpportunity(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateUpsellOpportunity(id, updates) {
		response.NotFound(c, "增购机会不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteUpsellOpportunity(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.DeleteUpsellOpportunity(id) {
		response.NotFound(c, "增购机会不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetCrossSellOpportunities(c *gin.Context) {
	customerID := c.Query("customerId")
	response.OK(c, h.repo.GetCrossSellOpportunities(customerID))
}

func (h *Handler) CreateCrossSellOpportunity(c *gin.Context) {
	var o model.CrossSellOpportunity
	if err := c.ShouldBindJSON(&o); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.CreateCrossSellOpportunity(o)
	response.Created(c, o)
}

func (h *Handler) UpdateCrossSellOpportunity(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCrossSellOpportunity(id, updates) {
		response.NotFound(c, "交叉销售机会不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteCrossSellOpportunity(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.DeleteCrossSellOpportunity(id) {
		response.NotFound(c, "交叉销售机会不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetCustomerExpansionRecords(c *gin.Context) {
	customerID := c.Query("customerId")
	response.OK(c, h.repo.GetCustomerExpansionRecords(customerID))
}

func (h *Handler) CreateCustomerExpansionRecord(c *gin.Context) {
	var e model.CustomerExpansionRecord
	if err := c.ShouldBindJSON(&e); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.CreateCustomerExpansionRecord(e)
	response.Created(c, e)
}

func (h *Handler) UpdateCustomerExpansionRecord(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCustomerExpansionRecord(id, updates) {
		response.NotFound(c, "客户扩张记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetWalletShareAnalyses(c *gin.Context) {
	customerID := c.Query("customerId")
	response.OK(c, h.repo.GetWalletShareAnalyses(customerID))
}

func (h *Handler) CreateWalletShareAnalysis(c *gin.Context) {
	var w model.WalletShareAnalysis
	if err := c.ShouldBindJSON(&w); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.CreateWalletShareAnalysis(w)
	response.Created(c, w)
}

func (h *Handler) UpdateWalletShareAnalysis(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateWalletShareAnalysis(id, updates) {
		response.NotFound(c, "钱包份额分析不存在")
		return
	}
	response.OK(c, nil)
}

// ── WeeklyReport Handlers ────────────────────

func (h *Handler) GetWeeklyReports(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetWeeklyReports(projectID))
}

func (h *Handler) GetWeeklyReport(c *gin.Context) {
	wr, ok := h.repo.GetWeeklyReport(c.Param("reportId"))
	if !ok {
		response.NotFound(c, "周报不存在")
		return
	}
	response.OK(c, wr)
}

func (h *Handler) AutoGenerateWeeklyReport(c *gin.Context) {
	projectID := c.Param("id")
	user := c.MustGet("user").(*model.User)
	wr := h.repo.AutoGenerateWeeklyReportDraft(projectID)
	// AI 周报成稿（增量3 S6）：无可用服务商或调用失败时保持 L1 规则版摘要
	wr.Summary = h.enrichWeeklyReportWithAI(&wr, user)
	h.repo.CreateWeeklyReport(wr)
	response.Created(c, wr)
}

// enrichWeeklyReportWithAI 基于 L1 聚合数据调用 LLM 生成周报摘要；失败降级为规则版文本
func (h *Handler) enrichWeeklyReportWithAI(wr *model.WeeklyReport, user *model.User) string {
	ruleSummary := fmt.Sprintf("本周完成任务 %d 项（进行中 %d / 延期 %d），新增风险 %d 项、问题 %d 项，达成里程碑 %d 个，完成交付物 %d 项；预算消耗率 %.1f%%。",
		wr.TasksCompleted, wr.TasksInProgress, wr.TasksDelayed,
		len(wr.RisksNew), len(wr.IssuesNew), len(wr.MilestonesReached), len(wr.DeliverablesCompleted),
		wr.BudgetConsumptionRate)

	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err != nil {
		return ruleSummary
	}
	prompt := fmt.Sprintf("项目「%s」%s 周报数据：\n完成任务 %d 项，进行中 %d 项，延期 %d 项\n本周新增任务：%s\n新增风险：%s\n风险状态变化：%s\n新增问题：%s\n未解决问题：%s\n达成里程碑：%s\n完成交付物：%s\n本周变更：%s\n预算消耗率 %.1f%%\n\n请据此生成一段 150 字以内的项目周报总体摘要，突出进展、风险与需协调事项，直接输出摘要文本。",
		wr.ProjectName, wr.ReportPeriod,
		wr.TasksCompleted, wr.TasksInProgress, wr.TasksDelayed,
		strings.Join(wr.NewTasks, "、"), strings.Join(wr.RisksNew, "、"),
		strings.Join(wr.RisksChanged, "、"), strings.Join(wr.IssuesNew, "、"),
		strings.Join(wr.IssuesUnresolved, "、"), strings.Join(wr.MilestonesReached, "、"),
		strings.Join(wr.DeliverablesCompleted, "、"), strings.Join(wr.ChangesThisWeek, "、"),
		wr.BudgetConsumptionRate)
	content, err := aiSvc.Chat("report_gen", fmt.Sprintf("周报摘要生成「%s」", wr.ProjectName),
		"你是资深项目经理助手，负责根据项目数据生成简洁客观的周报摘要。",
		prompt, wr.ProjectID, "project", user.ID)
	if err != nil || strings.TrimSpace(content) == "" {
		return ruleSummary
	}
	return strings.TrimSpace(content)
}

// enrichMonthlyReportWithAI Sprint12 AI Agent1：AI 增强月报摘要生成，无服务商时降级为规则摘要
func (h *Handler) enrichMonthlyReportWithAI(ruleSummary string, data map[string]interface{}, projectID, projectName string) string {
	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err != nil {
		return ruleSummary
	}
	tasksCompleted, _ := data["tasksCompleted"].(int)
	newRisks, _ := data["newRisks"].(int)
	milestonesReached, _ := data["milestonesReached"].(int)
	budgetRate, _ := data["budgetRate"].(float64)
	userPrompt := fmt.Sprintf("项目：%s\n月度数据：任务完成%d项，新增风险%d个，里程碑达成%d个，预算消耗率%.1f%%\n请生成150字以内的月度摘要。",
		projectName, tasksCompleted, newRisks, milestonesReached, budgetRate)
	systemPrompt := "你是资深项目经理助手，负责根据项目月度数据生成月度报告摘要。"
	if out, err := aiSvc.Chat("report_gen", "月报AI摘要", systemPrompt, userPrompt, projectID, "project", "system"); err == nil && out != "" {
		return out
	}
	return ruleSummary
}

func (h *Handler) CreateWeeklyReport(c *gin.Context) {
	var wr model.WeeklyReport
	if err := c.ShouldBindJSON(&wr); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	wr.ProjectID = c.Param("id")
	h.repo.CreateWeeklyReport(wr)
	response.Created(c, wr)
}

func (h *Handler) UpdateWeeklyReport(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateWeeklyReport(c.Param("reportId"), updates) {
		response.NotFound(c, "周报不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteWeeklyReport(c *gin.Context) {
	if !h.repo.DeleteWeeklyReport(c.Param("reportId")) {
		response.NotFound(c, "周报不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) SubmitWeeklyReport(c *gin.Context) {
	updates := map[string]interface{}{
		"status":       "submitted",
		"submitted_at": time.Now().Format(time.RFC3339),
	}
	if userID, exists := c.Get("user_id"); exists {
		updates["submitted_by"] = userID
	}
	h.repo.UpdateWeeklyReport(c.Param("reportId"), updates)
	response.OK(c, nil)
}

// ── WorkReport Handlers（销售/售前/交付/售后 日报/周报）────────────────────

func (h *Handler) ListWorkReports(c *gin.Context) {
	var f repository.WorkReportFilter
	_ = c.ShouldBindQuery(&f)
	response.OK(c, h.repo.ListWorkReports(f))
}

func (h *Handler) GetWorkReport(c *gin.Context) {
	w, ok := h.repo.GetWorkReport(c.Param("id"))
	if !ok {
		response.NotFound(c, "报告不存在")
		return
	}
	response.OK(c, w)
}

func (h *Handler) CreateWorkReport(c *gin.Context) {
	var w model.WorkReport
	if err := c.ShouldBindJSON(&w); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	user := c.MustGet("user").(*model.User)
	if w.AuthorID == "" {
		w.AuthorID = user.ID
	}
	if w.AuthorName == "" {
		w.AuthorName = user.Name
	}
	if err := h.repo.CreateWorkReport(&w); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Created(c, w)
}

func (h *Handler) UpdateWorkReport(c *gin.Context) {
	id := c.Param("id")
	cur, ok := h.repo.GetWorkReport(id)
	if !ok {
		response.NotFound(c, "报告不存在")
		return
	}
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	// 更新关联实体时同步回填名称
	patched := *cur
	if v, has := updates["customerId"]; has {
		patched.CustomerID, patched.CustomerName = workReportStr(v), ""
	}
	if v, has := updates["opportunityId"]; has {
		patched.OpportunityID, patched.OpportunityName = workReportStr(v), ""
	}
	if v, has := updates["projectId"]; has {
		patched.ProjectID, patched.ProjectName = workReportStr(v), ""
	}
	if v, has := updates["ticketId"]; has {
		patched.TicketID, patched.TicketNumber = workReportStr(v), ""
	}
	h.repo.FillWorkReportNames(&patched)
	if patched.CustomerID != "" {
		updates["customer_name"] = patched.CustomerName
	}
	if patched.OpportunityID != "" {
		updates["opportunity_name"] = patched.OpportunityName
	}
	if patched.ProjectID != "" {
		updates["project_name"] = patched.ProjectName
	}
	if patched.TicketID != "" {
		updates["ticket_number"] = patched.TicketNumber
	}
	if !h.repo.UpdateWorkReport(id, updates) {
		response.Fail(c, http.StatusInternalServerError, "更新失败")
		return
	}
	w, _ := h.repo.GetWorkReport(id)
	response.OK(c, w)
}

func workReportStr(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func (h *Handler) DeleteWorkReport(c *gin.Context) {
	if !h.repo.DeleteWorkReport(c.Param("id")) {
		response.NotFound(c, "报告不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) SubmitWorkReport(c *gin.Context) {
	id := c.Param("id")
	if _, ok := h.repo.GetWorkReport(id); !ok {
		response.NotFound(c, "报告不存在")
		return
	}
	h.repo.UpdateWorkReport(id, map[string]interface{}{"status": "submitted"})
	w, _ := h.repo.GetWorkReport(id)
	response.OK(c, w)
}

func (h *Handler) WorkReportSummary(c *gin.Context) {
	reportType := c.DefaultQuery("reportType", "daily")
	reportDate := c.Query("reportDate")
	if reportDate == "" {
		reportDate = time.Now().Format("2006-01-02")
	}
	response.OK(c, h.repo.WorkReportSummary(reportType, reportDate))
}

// ── MonthlyReport Handlers ────────────────────

func (h *Handler) GetMonthlyReports(c *gin.Context) {
	projectID := c.Param("id")
	response.OK(c, h.repo.GetMonthlyReports(projectID))
}

func (h *Handler) GetMonthlyReport(c *gin.Context) {
	mr, ok := h.repo.GetMonthlyReport(c.Param("reportId"))
	if !ok {
		response.NotFound(c, "月报不存在")
		return
	}
	response.OK(c, mr)
}

func (h *Handler) AutoGenerateMonthlyReport(c *gin.Context) {
	projectID := c.Param("id")
	mr := h.repo.AutoGenerateMonthlyReportDraft(projectID)
	h.repo.CreateMonthlyReport(mr)
	response.Created(c, mr)
}

func (h *Handler) CreateMonthlyReport(c *gin.Context) {
	var mr model.MonthlyReport
	if err := c.ShouldBindJSON(&mr); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	mr.ProjectID = c.Param("id")
	h.repo.CreateMonthlyReport(mr)
	response.Created(c, mr)
}

func (h *Handler) UpdateMonthlyReport(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateMonthlyReport(c.Param("reportId"), updates) {
		response.NotFound(c, "月报不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteMonthlyReport(c *gin.Context) {
	if !h.repo.DeleteMonthlyReport(c.Param("reportId")) {
		response.NotFound(c, "月报不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) SubmitMonthlyReport(c *gin.Context) {
	updates := map[string]interface{}{
		"status":       "submitted",
		"submitted_at": time.Now().Format(time.RFC3339),
	}
	if userID, exists := c.Get("user_id"); exists {
		updates["submitted_by"] = userID
	}
	h.repo.UpdateMonthlyReport(c.Param("reportId"), updates)
	response.OK(c, nil)
}

// ── 会议管理 Handlers (PRAC-04) ──────────────────────────────────

func (h *Handler) GetMeetings(c *gin.Context) {
	projectID := c.Param("id")
	status := c.Query("status")
	items := h.repo.GetMeetings(projectID, status)
	response.OK(c, items)
}

func (h *Handler) GetMeeting(c *gin.Context) {
	m, ok := h.repo.GetMeeting(c.Param("meetingId"))
	if !ok {
		response.NotFound(c, "会议不存在")
		return
	}
	response.OK(c, m)
}

func (h *Handler) CreateMeeting(c *gin.Context) {
	var m model.Meeting
	if err := c.ShouldBindJSON(&m); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	m.ProjectID = c.Param("id")
	h.repo.CreateMeeting(m)
	response.Created(c, m)
}

func (h *Handler) UpdateMeeting(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateMeeting(c.Param("meetingId"), updates) {
		response.NotFound(c, "会议不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteMeeting(c *gin.Context) {
	if !h.repo.DeleteMeeting(c.Param("meetingId")) {
		response.NotFound(c, "会议不存在")
		return
	}
	response.OK(c, nil)
}

// ── 行动项 Handlers ──────────────────────────────────────────────

func (h *Handler) GetActionItems(c *gin.Context) {
	projectID := c.Param("id")
	status := c.Query("status")
	items := h.repo.GetActionItems(projectID, "", status)
	response.OK(c, items)
}

func (h *Handler) GetMeetingActionItems(c *gin.Context) {
	items := h.repo.GetActionItems("", c.Param("meetingId"), "")
	response.OK(c, items)
}

func (h *Handler) GetActionItem(c *gin.Context) {
	ai, ok := h.repo.GetActionItem(c.Param("itemId"))
	if !ok {
		response.NotFound(c, "行动项不存在")
		return
	}
	response.OK(c, ai)
}

func (h *Handler) CreateActionItem(c *gin.Context) {
	var ai model.ActionItem
	if err := c.ShouldBindJSON(&ai); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	ai.MeetingID = c.Param("meetingId")
	h.repo.CreateActionItem(ai)
	response.Created(c, ai)
}

func (h *Handler) UpdateActionItem(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateActionItem(c.Param("itemId"), updates) {
		response.NotFound(c, "行动项不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteActionItem(c *gin.Context) {
	if !h.repo.DeleteActionItem(c.Param("itemId")) {
		response.NotFound(c, "行动项不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetActionItemStats(c *gin.Context) {
	stats := h.repo.GetActionItemStats(c.Param("id"))
	response.OK(c, stats)
}

// ── 沟通计划 Handlers ────────────────────────────────────────────

func (h *Handler) GetCommunicationPlans(c *gin.Context) {
	items := h.repo.GetCommunicationPlans(c.Param("id"))
	response.OK(c, items)
}

func (h *Handler) GetCommunicationPlan(c *gin.Context) {
	cp, ok := h.repo.GetCommunicationPlan(c.Param("planId"))
	if !ok {
		response.NotFound(c, "沟通计划不存在")
		return
	}
	response.OK(c, cp)
}

func (h *Handler) CreateCommunicationPlan(c *gin.Context) {
	var cp model.CommunicationPlan
	if err := c.ShouldBindJSON(&cp); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	cp.ProjectID = c.Param("id")
	h.repo.CreateCommunicationPlan(cp)
	response.Created(c, cp)
}

func (h *Handler) UpdateCommunicationPlan(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCommunicationPlan(c.Param("planId"), updates) {
		response.NotFound(c, "沟通计划不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteCommunicationPlan(c *gin.Context) {
	if !h.repo.DeleteCommunicationPlan(c.Param("planId")) {
		response.NotFound(c, "沟通计划不存在")
		return
	}
	response.OK(c, nil)
}

// ── 沟通记录 Handlers ────────────────────────────────────────────

func (h *Handler) GetCommunicationRecords(c *gin.Context) {
	projectID := c.Param("id")
	planID := c.Query("planId")
	items := h.repo.GetCommunicationRecords(projectID, planID)
	response.OK(c, items)
}

func (h *Handler) GetCommunicationRecord(c *gin.Context) {
	cr, ok := h.repo.GetCommunicationRecord(c.Param("recordId"))
	if !ok {
		response.NotFound(c, "沟通记录不存在")
		return
	}
	response.OK(c, cr)
}

func (h *Handler) CreateCommunicationRecord(c *gin.Context) {
	var cr model.CommunicationRecord
	if err := c.ShouldBindJSON(&cr); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	cr.ProjectID = c.Param("id")
	h.repo.CreateCommunicationRecord(cr)
	response.Created(c, cr)
}

func (h *Handler) UpdateCommunicationRecord(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCommunicationRecord(c.Param("recordId"), updates) {
		response.NotFound(c, "沟通记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteCommunicationRecord(c *gin.Context) {
	if !h.repo.DeleteCommunicationRecord(c.Param("recordId")) {
		response.NotFound(c, "沟通记录不存在")
		return
	}
	response.OK(c, nil)
}

// ============================================================
// 批C：成本管理(EVM) + 质量管理
// ============================================================

// ── CostBudget ──
func (h *Handler) GetCostBudgets(c *gin.Context) {
	items, err := h.repo.GetCostBudgets(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetCostBudget(c *gin.Context) {
	item, err := h.repo.GetCostBudget(c.Param("budgetId"))
	if err != nil {
		response.NotFound(c, "预算不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateCostBudget(c *gin.Context) {
	var item model.CostBudget
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("cb-%d", time.Now().UnixNano())
	item.ProjectID = c.Param("id")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateCostBudget(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateCostBudget(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCostBudget(c.Param("budgetId"), updates) {
		response.NotFound(c, "预算不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteCostBudget(c *gin.Context) {
	if !h.repo.DeleteCostBudget(c.Param("budgetId")) {
		response.NotFound(c, "预算不存在")
		return
	}
	response.OK(c, nil)
}

// ── CostEntry ──
func (h *Handler) GetCostEntries(c *gin.Context) {
	items, err := h.repo.GetCostEntries(c.Param("id"), c.Query("period"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetCostEntry(c *gin.Context) {
	item, err := h.repo.GetCostEntry(c.Param("entryId"))
	if err != nil {
		response.NotFound(c, "成本条目不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateCostEntry(c *gin.Context) {
	var item model.CostEntry
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("ce-%d", time.Now().UnixNano())
	item.ProjectID = c.Param("id")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateCostEntry(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateCostEntry(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCostEntry(c.Param("entryId"), updates) {
		response.NotFound(c, "成本条目不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteCostEntry(c *gin.Context) {
	if !h.repo.DeleteCostEntry(c.Param("entryId")) {
		response.NotFound(c, "成本条目不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) GetEVM(c *gin.Context) {
	evm, err := h.repo.GetEVM(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, evm)
}

// ── QualityChecklist ──
func (h *Handler) GetQualityChecklists(c *gin.Context) {
	items, err := h.repo.GetQualityChecklists(c.Param("id"), c.Query("stageGate"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetQualityChecklist(c *gin.Context) {
	item, err := h.repo.GetQualityChecklist(c.Param("checklistId"))
	if err != nil {
		response.NotFound(c, "检查清单不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateQualityChecklist(c *gin.Context) {
	var item model.QualityChecklist
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("qc-%d", time.Now().UnixNano())
	item.ProjectID = c.Param("id")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateQualityChecklist(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateQualityChecklist(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateQualityChecklist(c.Param("checklistId"), updates) {
		response.NotFound(c, "检查清单不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteQualityChecklist(c *gin.Context) {
	if !h.repo.DeleteQualityChecklist(c.Param("checklistId")) {
		response.NotFound(c, "检查清单不存在")
		return
	}
	response.OK(c, nil)
}

// ── StageGateCheck ──
func (h *Handler) GetStageGateChecks(c *gin.Context) {
	items, err := h.repo.GetStageGateChecks(c.Param("id"), c.Query("stageGate"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetStageGateCheck(c *gin.Context) {
	item, err := h.repo.GetStageGateCheck(c.Param("checkId"))
	if err != nil {
		response.NotFound(c, "阶段门检查不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateStageGateCheck(c *gin.Context) {
	var item model.StageGateCheck
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("sg-%d", time.Now().UnixNano())
	item.ProjectID = c.Param("id")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateStageGateCheck(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateStageGateCheck(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateStageGateCheck(c.Param("checkId"), updates) {
		response.NotFound(c, "阶段门检查不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) QAApproveStageGateCheck(c *gin.Context) {
	userID, _ := c.Get("user_id")
	updates := map[string]interface{}{
		"qa_reviewer_id": userID,
		"qa_approved_at": time.Now().Format(time.RFC3339),
		"updated_at":     time.Now().Format(time.RFC3339),
	}
	if !h.repo.UpdateStageGateCheck(c.Param("checkId"), updates) {
		response.NotFound(c, "阶段门检查不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) PMApproveStageGateCheck(c *gin.Context) {
	var body struct {
		OverallResult string `json:"overallResult"`
		Comment       string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	userID, _ := c.Get("user_id")
	updates := map[string]interface{}{
		"overall_result": body.OverallResult,
		"pm_comment":     body.Comment,
		"pm_approver_id": userID,
		"pm_approved_at": time.Now().Format(time.RFC3339),
		"updated_at":     time.Now().Format(time.RFC3339),
	}
	if !h.repo.UpdateStageGateCheck(c.Param("checkId"), updates) {
		response.NotFound(c, "阶段门检查不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteStageGateCheck(c *gin.Context) {
	if !h.repo.DeleteStageGateCheck(c.Param("checkId")) {
		response.NotFound(c, "阶段门检查不存在")
		return
	}
	response.OK(c, nil)
}

// ── QualityMetric ──
func (h *Handler) GetQualityMetrics(c *gin.Context) {
	items, err := h.repo.GetQualityMetrics(c.Param("id"), c.Query("metricType"), c.Query("period"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetQualityMetric(c *gin.Context) {
	item, err := h.repo.GetQualityMetric(c.Param("metricId"))
	if err != nil {
		response.NotFound(c, "质量指标不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateQualityMetric(c *gin.Context) {
	var item model.QualityMetric
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("qm-%d", time.Now().UnixNano())
	item.ProjectID = c.Param("id")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateQualityMetric(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateQualityMetric(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateQualityMetric(c.Param("metricId"), updates) {
		response.NotFound(c, "质量指标不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteQualityMetric(c *gin.Context) {
	if !h.repo.DeleteQualityMetric(c.Param("metricId")) {
		response.NotFound(c, "质量指标不存在")
		return
	}
	response.OK(c, nil)
}

// ============================================================
// 批D：变更管理增强(CCB工作流)
// ============================================================

func (h *Handler) GetChangeImpactAnalysis(c *gin.Context) {
	item, err := h.repo.GetChangeImpactAnalysis(c.Param("changeId"))
	if err != nil {
		response.NotFound(c, "影响分析不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateChangeImpactAnalysis(c *gin.Context) {
	var item model.ChangeImpactAnalysis
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("cia-%d", time.Now().UnixNano())
	item.ChangeID = c.Param("changeId")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateChangeImpactAnalysis(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateChangeImpactAnalysis(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateChangeImpactAnalysis(c.Param("analysisId"), updates) {
		response.NotFound(c, "影响分析不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteChangeImpactAnalysis(c *gin.Context) {
	if !h.repo.DeleteChangeImpactAnalysis(c.Param("analysisId")) {
		response.NotFound(c, "影响分析不存在")
		return
	}
	response.OK(c, nil)
}

// ── CCBApprovalRecord ──
func (h *Handler) GetCCBApprovalRecords(c *gin.Context) {
	items, err := h.repo.GetCCBApprovalRecords(c.Param("changeId"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetCCBApprovalRecord(c *gin.Context) {
	item, err := h.repo.GetCCBApprovalRecord(c.Param("recordId"))
	if err != nil {
		response.NotFound(c, "审批记录不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateCCBApprovalRecord(c *gin.Context) {
	var item model.CCBApprovalRecord
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("ccb-%d", time.Now().UnixNano())
	item.ChangeID = c.Param("changeId")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	if err := h.repo.CreateCCBApprovalRecord(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateCCBApprovalRecord(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCCBApprovalRecord(c.Param("recordId"), updates) {
		response.NotFound(c, "审批记录不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteCCBApprovalRecord(c *gin.Context) {
	if !h.repo.DeleteCCBApprovalRecord(c.Param("recordId")) {
		response.NotFound(c, "审批记录不存在")
		return
	}
	response.OK(c, nil)
}

// ── ChangeImplementationTask ──
func (h *Handler) GetChangeImplementationTasks(c *gin.Context) {
	items, err := h.repo.GetChangeImplementationTasks(c.Param("changeId"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetChangeImplementationTask(c *gin.Context) {
	item, err := h.repo.GetChangeImplementationTask(c.Param("taskId"))
	if err != nil {
		response.NotFound(c, "实施任务不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateChangeImplementationTask(c *gin.Context) {
	var item model.ChangeImplementationTask
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("cit-%d", time.Now().UnixNano())
	item.ChangeID = c.Param("changeId")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateChangeImplementationTask(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateChangeImplementationTask(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateChangeImplementationTask(c.Param("taskId"), updates) {
		response.NotFound(c, "实施任务不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteChangeImplementationTask(c *gin.Context) {
	if !h.repo.DeleteChangeImplementationTask(c.Param("taskId")) {
		response.NotFound(c, "实施任务不存在")
		return
	}
	response.OK(c, nil)
}

// ============================================================
// 批E：资源管理 + 模板管理
// ============================================================

func (h *Handler) GetResourceAllocations(c *gin.Context) {
	items, err := h.repo.GetResourceAllocations(c.Param("id"), c.Query("userId"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetResourceAllocation(c *gin.Context) {
	item, err := h.repo.GetResourceAllocation(c.Param("allocId"))
	if err != nil {
		response.NotFound(c, "资源分配不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateResourceAllocation(c *gin.Context) {
	var item model.ResourceAllocation
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("ra-%d", time.Now().UnixNano())
	item.ProjectID = c.Param("id")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateResourceAllocation(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateResourceAllocation(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateResourceAllocation(c.Param("allocId"), updates) {
		response.NotFound(c, "资源分配不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteResourceAllocation(c *gin.Context) {
	if !h.repo.DeleteResourceAllocation(c.Param("allocId")) {
		response.NotFound(c, "资源分配不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) GetResourceUtilization(c *gin.Context) {
	data, err := h.repo.GetResourceUtilization(c.Param("userId"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, data)
}

func (h *Handler) GetResourceCalendar(c *gin.Context) {
	items, err := h.repo.GetResourceCalendar(c.Param("userId"), c.Query("startDate"), c.Query("endDate"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) CreateResourceCalendar(c *gin.Context) {
	var item model.ResourceCalendar
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("rc-%d", time.Now().UnixNano())
	item.UserID = c.Param("userId")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	if err := h.repo.CreateResourceCalendar(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateResourceCalendar(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateResourceCalendar(c.Param("calId"), updates) {
		response.NotFound(c, "日历条目不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteResourceCalendar(c *gin.Context) {
	if !h.repo.DeleteResourceCalendar(c.Param("calId")) {
		response.NotFound(c, "日历条目不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetSkillMatrix(c *gin.Context) {
	items, err := h.repo.GetSkillMatrix(c.Param("userId"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetSkillMatrixByCategory(c *gin.Context) {
	items, err := h.repo.GetSkillMatrixByCategory(c.Param("category"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetSkillMatrixItem(c *gin.Context) {
	item, err := h.repo.GetSkillMatrixItem(c.Param("skillId"))
	if err != nil {
		response.NotFound(c, "技能记录不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateSkillMatrix(c *gin.Context) {
	var item model.SkillMatrix
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("sm-%d", time.Now().UnixNano())
	item.UserID = c.Param("userId")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateSkillMatrix(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateSkillMatrix(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateSkillMatrix(c.Param("skillId"), updates) {
		response.NotFound(c, "技能记录不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteSkillMatrix(c *gin.Context) {
	if !h.repo.DeleteSkillMatrix(c.Param("skillId")) {
		response.NotFound(c, "技能记录不存在")
		return
	}
	response.OK(c, nil)
}

// ── DocumentTemplate ──
func (h *Handler) GetDocumentTemplates(c *gin.Context) {
	items, err := h.repo.GetDocumentTemplates(c.Query("category"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetDocumentTemplate(c *gin.Context) {
	item, err := h.repo.GetDocumentTemplate(c.Param("templateId"))
	if err != nil {
		response.NotFound(c, "模板不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateDocumentTemplate(c *gin.Context) {
	var item model.DocumentTemplate
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("dt-%d", time.Now().UnixNano())
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateDocumentTemplate(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateDocumentTemplate(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateDocumentTemplate(c.Param("templateId"), updates) {
		response.NotFound(c, "模板不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteDocumentTemplate(c *gin.Context) {
	if !h.repo.DeleteDocumentTemplate(c.Param("templateId")) {
		response.NotFound(c, "模板不存在")
		return
	}
	response.OK(c, nil)
}

// ============================================================
// 批F：知识库增强
// ============================================================

func (h *Handler) GetCaseStudies(c *gin.Context) {
	items, err := h.repo.GetCaseStudies(c.Query("category"), c.Query("industry"), c.Query("status"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetCaseStudy(c *gin.Context) {
	item, err := h.repo.GetCaseStudy(c.Param("caseId"))
	if err != nil {
		response.NotFound(c, "案例不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateCaseStudy(c *gin.Context) {
	var item model.CaseStudy
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("cs-%d", time.Now().UnixNano())
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateCaseStudy(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateCaseStudy(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCaseStudy(c.Param("caseId"), updates) {
		response.NotFound(c, "案例不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteCaseStudy(c *gin.Context) {
	if !h.repo.DeleteCaseStudy(c.Param("caseId")) {
		response.NotFound(c, "案例不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetLessonsLearned(c *gin.Context) {
	items, err := h.repo.GetLessonsLearned(c.Param("id"), c.Query("category"), c.Query("type"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetLessonsLearnedItem(c *gin.Context) {
	item, err := h.repo.GetLessonsLearnedItem(c.Param("lessonId"))
	if err != nil {
		response.NotFound(c, "经验教训不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateLessonsLearned(c *gin.Context) {
	var item model.LessonsLearned
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("ll-%d", time.Now().UnixNano())
	item.ProjectID = c.Param("id")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateLessonsLearned(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateLessonsLearned(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateLessonsLearned(c.Param("lessonId"), updates) {
		response.NotFound(c, "经验教训不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteLessonsLearned(c *gin.Context) {
	if !h.repo.DeleteLessonsLearned(c.Param("lessonId")) {
		response.NotFound(c, "经验教训不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetPerformanceReviews(c *gin.Context) {
	items, err := h.repo.GetPerformanceReviews(c.Param("id"), c.Query("period"), c.Query("revieweeId"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetPerformanceReview(c *gin.Context) {
	item, err := h.repo.GetPerformanceReview(c.Param("reviewId"))
	if err != nil {
		response.NotFound(c, "绩效评估不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreatePerformanceReview(c *gin.Context) {
	var item model.PerformanceReview
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("pr-%d", time.Now().UnixNano())
	item.ProjectID = c.Param("id")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreatePerformanceReview(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdatePerformanceReview(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdatePerformanceReview(c.Param("reviewId"), updates) {
		response.NotFound(c, "绩效评估不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeletePerformanceReview(c *gin.Context) {
	if !h.repo.DeletePerformanceReview(c.Param("reviewId")) {
		response.NotFound(c, "绩效评估不存在")
		return
	}
	response.OK(c, nil)
}

// ---- Product Catalog ----

func (h *Handler) GetProducts(c *gin.Context) {
	items, err := h.repo.GetProducts(c.Query("category"), c.Query("status"), c.Query("search"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, items)
}
func (h *Handler) GetProduct(c *gin.Context) {
	item, err := h.repo.GetProduct(c.Param("productId"))
	if err != nil {
		response.NotFound(c, "产品不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateProduct(c *gin.Context) {
	var item model.Product
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("prod-%d", time.Now().UnixNano())
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateProduct(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateProduct(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateProduct(c.Param("productId"), updates) {
		response.NotFound(c, "产品不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteProduct(c *gin.Context) {
	if !h.repo.DeleteProduct(c.Param("productId")) {
		response.NotFound(c, "产品不存在")
		return
	}
	response.OK(c, nil)
}

// ============================================================
// P1: AI 能力集成基础层
// ============================================================

// maskAIProviderKey 返回 apiKey 脱敏副本(仅保留后4位,空键返回空)
func maskAIProviderKey(p model.AIProvider) model.AIProvider {
	if len(p.APIKey) > 8 {
		p.APIKey = "****" + p.APIKey[len(p.APIKey)-4:]
	} else if p.APIKey != "" {
		p.APIKey = "****"
	}
	return p
}

func (h *Handler) GetAIProviders(c *gin.Context) {
	items, err := h.repo.GetAIProviders()
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []model.AIProvider{}
	}
	// 密钥脱敏:任何响应不回传明文 apiKey
	masked := make([]model.AIProvider, len(items))
	for i, p := range items {
		masked[i] = maskAIProviderKey(p)
	}
	response.OK(c, masked)
}
func (h *Handler) GetAIProvider(c *gin.Context) {
	item, err := h.repo.GetAIProvider(c.Param("providerId"))
	if err != nil {
		response.NotFound(c, "AI服务不存在")
		return
	}
	response.OK(c, maskAIProviderKey(*item))
}
func (h *Handler) CreateAIProvider(c *gin.Context) {
	// APIKey 模型字段 json:"-" 不对外序列化，入参经独立结构体接收（P0-7 序列化层兜底）
	var req struct {
		Name       string `json:"name"`
		Provider   string `json:"provider"`
		APIKey     string `json:"apiKey"`
		BaseURL    string `json:"baseUrl"`
		Model      string `json:"model"`
		MaxTokens  int    `json:"maxTokens"`
		Priority   int    `json:"priority"`
		IsDefault  bool   `json:"isDefault"`
		Status     string `json:"status"`
		QuotaLimit int    `json:"quotaLimit"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item := model.AIProvider{
		Name:       req.Name,
		Provider:   req.Provider,
		APIKey:     req.APIKey,
		BaseURL:    req.BaseURL,
		Model:      req.Model,
		MaxTokens:  req.MaxTokens,
		Priority:   req.Priority,
		IsDefault:  req.IsDefault,
		Status:     req.Status,
		QuotaLimit: req.QuotaLimit,
	}
	item.ID = fmt.Sprintf("aip-%d", time.Now().UnixNano())
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateAIProvider(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, maskAIProviderKey(item))
}
func (h *Handler) UpdateAIProvider(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	// 密钥保护:空值或脱敏占位(****开头)不覆盖已存密钥;同时禁止覆写 id/createdAt
	delete(updates, "id")
	delete(updates, "createdAt")
	if k, _ := updates["apiKey"].(string); k == "" || strings.HasPrefix(k, "****") {
		delete(updates, "apiKey")
	}
	if !h.repo.UpdateAIProvider(c.Param("providerId"), updates) {
		response.NotFound(c, "AI服务不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteAIProvider(c *gin.Context) {
	if !h.repo.DeleteAIProvider(c.Param("providerId")) {
		response.NotFound(c, "AI服务不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) GetAITasks(c *gin.Context) {
	items, err := h.repo.GetAITasks(c.Query("taskType"), c.Query("status"), c.Query("resourceId"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []model.AITask{}
	}
	response.OK(c, items)
}
func (h *Handler) GetAITask(c *gin.Context) {
	item, err := h.repo.GetAITask(c.Param("taskId"))
	if err != nil {
		response.NotFound(c, "AI任务不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateAITask(c *gin.Context) {
	var item model.AITask
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("ait-%d", time.Now().UnixNano())
	item.Status = "pending"
	item.CreatedAt = time.Now().Format(time.RFC3339)
	if err := h.repo.CreateAITask(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}

// ============================================================
// P2: 项目管理核心增强
// ============================================================

func (h *Handler) GetProjectWBS(c *gin.Context) {
	items, err := h.repo.GetProjectWBS(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []model.ProjectWBS{}
	}
	response.OK(c, items)
}
func (h *Handler) GetWBSNode(c *gin.Context) {
	item, err := h.repo.GetWBSNode(c.Param("wbsId"))
	if err != nil {
		response.NotFound(c, "WBS节点不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateWBSNode(c *gin.Context) {
	var item model.ProjectWBS
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("wbs-%d", time.Now().UnixNano())
	item.ProjectID = c.Param("id")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateWBSNode(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateWBSNode(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateWBSNode(c.Param("wbsId"), updates) {
		response.NotFound(c, "WBS节点不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteWBSNode(c *gin.Context) {
	if !h.repo.DeleteWBSNode(c.Param("wbsId")) {
		response.NotFound(c, "WBS节点不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) GetTaskDependencies(c *gin.Context) {
	items, err := h.repo.GetTaskDependencies(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []model.TaskDependency{}
	}
	response.OK(c, items)
}
func (h *Handler) CreateTaskDependency(c *gin.Context) {
	var item model.TaskDependency
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("tdp-%d", time.Now().UnixNano())
	item.ProjectID = c.Param("id")
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateTaskDependency(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) DeleteTaskDependency(c *gin.Context) {
	if !h.repo.DeleteTaskDependency(c.Param("depId")) {
		response.NotFound(c, "依赖关系不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) GetProjectInitiation(c *gin.Context) {
	item, err := h.repo.GetProjectInitiation(c.Param("id"))
	if err != nil {
		response.NotFound(c, "项目章程不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateProjectInitiation(c *gin.Context) {
	var item model.ProjectInitiation
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("pi-%d", time.Now().UnixNano())
	item.ProjectID = c.Param("id")
	item.Status = "draft"
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateProjectInitiation(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateProjectInitiation(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateProjectInitiation(c.Param("id"), updates) {
		response.NotFound(c, "项目章程不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) SubmitProjectInitiation(c *gin.Context) {
	userID := c.GetString("userID")
	if !h.repo.SubmitProjectInitiation(c.Param("id"), userID) {
		response.NotFound(c, "项目章程不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) ApproveProjectInitiation(c *gin.Context) {
	userID := c.GetString("userID")
	projectID := c.Param("id")
	var body struct {
		Comment string `json:"comment"`
	}
	c.ShouldBindJSON(&body)
	if !h.repo.ApproveProjectInitiation(projectID, userID, body.Comment) {
		response.NotFound(c, "项目章程不存在")
		return
	}
	// A10-02: 立项通过→一键开通项目空间
	now := time.Now().Format(time.RFC3339)
	h.repo.CreateProjectSpace(&model.ProjectSpace{
		ProjectID:     projectID,
		SpaceType:     "standard",
		ProvisionedAt: now,
		Status:        "active",
	})
	defaultDocs := []string{"项目章程", "需求文档", "设计文档", "测试计划", "用户手册"}
	for _, title := range defaultDocs {
		h.repo.CreateProjectDocument(model.ProjectDocument{
			ProjectID:   projectID,
			DocCategory: "project",
			Title:       title,
			FileURL:     "",
			Version:     "v0.1",
		})
	}
	h.repo.UpdateProject(projectID, map[string]interface{}{"status": "in_progress"})
	response.OK(c, gin.H{"message": "立项审批通过，项目空间已开通"})
}

// ============================================================
// P3: 通知与消息系统
// ============================================================

// notifyUser 事件驱动站内通知：按用户偏好过滤（等级开关/分类屏蔽/免打扰），保证"不多发、不漏发"
func (h *Handler) notifyUser(userID, category, priority, title, content, actionURL, resourceID, resourceType string) {
	if userID == "" {
		return
	}
	pref := h.repo.GetNotificationPreference(userID)
	if pref != nil {
		switch priority {
		case "P0":
			if !pref.EnableP0 {
				return
			}
		case "P1":
			if !pref.EnableP1 {
				return
			}
		case "P3":
			if !pref.EnableP3 {
				return
			}
		default: // P2
			if !pref.EnableP2 {
				return
			}
		}
		for _, m := range pref.MutedCategories {
			if m == category {
				return
			}
		}
		// 这里只写站内收件箱，不发送外部推送。免打扰不能丢弃持久化消息，
		// 否则审批超时阶段已标记后，用户再也收不到对应提醒。
		// 免打扰时段应由推送通道按用户时区处理，而非按服务器时区过滤入库。
	}
	now := time.Now().Format(time.RFC3339)
	_ = h.repo.CreateNotification(&model.Notification{
		ID:           fmt.Sprintf("notif-%d", time.Now().UnixNano()),
		UserID:       userID,
		Title:        title,
		Content:      content,
		Category:     category,
		Priority:     priority,
		Channel:      "in_app",
		ActionURL:    actionURL,
		ResourceID:   resourceID,
		ResourceType: resourceType,
		CreatedAt:    now,
	})
}

// notifyPendingApprovers 通知当前激活（pending）步骤的审批人
func (h *Handler) notifyPendingApprovers(approval *model.Approval) {
	notified := map[string]bool{}
	for _, s := range h.repo.GetApprovalSteps(approval.ID) {
		if s.Status != "pending" || notified[s.ApproverID] || s.ApproverID == approval.ApplicantID {
			continue
		}
		notified[s.ApproverID] = true
		h.notifyUser(s.ApproverID, "approval", "P1",
			"您有新的待审批事项",
			fmt.Sprintf("「%s」等待您审批", approval.Title),
			"/approvals", approval.ID, "approval")
	}
	// 单级审批（未匹配流程）：直接通知指定审批人
	if len(notified) == 0 && approval.ApproverID != "" && approval.ApproverID != approval.ApplicantID {
		h.notifyUser(approval.ApproverID, "approval", "P1",
			"您有新的待审批事项",
			fmt.Sprintf("「%s」等待您审批", approval.Title),
			"/approvals", approval.ID, "approval")
	}
}

// notifyApprovalResult 审批终态通知申请人（操作人即申请人时不发，避免自审自扰）
func (h *Handler) notifyApprovalResult(approval *model.Approval, approved bool, operatorID string) {
	if approval.ApplicantID == "" || approval.ApplicantID == operatorID {
		return
	}
	if approved {
		h.notifyUser(approval.ApplicantID, "approval", "P1",
			"审批已通过",
			fmt.Sprintf("您提交的「%s」已通过审批", approval.Title),
			"/approvals", approval.ID, "approval")
	} else {
		h.notifyUser(approval.ApplicantID, "approval", "P1",
			"审批被驳回",
			fmt.Sprintf("您提交的「%s」被驳回", approval.Title),
			"/approvals", approval.ID, "approval")
	}
}

// onContractSigned 合同签署事件：自动创建订单（数据流步骤3）+ 通知负责人 + 提醒 PM/管理员创建项目立项（步骤4，MVP v2 验收场景 5）
func (h *Handler) onContractSigned(cont *model.Contract) {
	if cont == nil {
		return
	}
	// 数据流步骤3：签署完成 → 事务幂等创建订单 + 回填付款计划关联
	//（L4：advisory 锁+锁内查重，并发仅一笔；订单与付款计划回填同事务，任一失败整体回滚）
	order, created, err := h.repo.CreateOrderForContract(model.Order{
		ContractID:  cont.ID,
		CustomerID:  cont.CustomerID,
		OrderType:   "standard",
		TotalAmount: float64(cont.Amount),
		FinalAmount: float64(cont.Amount),
		Status:      "confirmed",
		OwnerID:     cont.OwnerID,
		Remark:      "合同签署自动生成",
	})
	// P0-6：建订单（或回填付款计划）失败必须告警并通知负责人人工补救，禁止静默断链
	if err != nil {
		log.Printf("[P0-6] 合同签署自动建订单失败 contract=%s: %v", cont.ID, err)
		h.notifyUser(cont.OwnerID, "contract", "P0",
			"签署后自动建单失败",
			fmt.Sprintf("合同「%s」签署完成，但自动生成订单失败，请手工创建订单并关联", cont.Name),
			fmt.Sprintf("/contracts/%s", cont.ID), cont.ID, "contract")
	} else if created {
		h.notifyUser(cont.OwnerID, "contract", "P2",
			"订单已自动创建",
			fmt.Sprintf("合同「%s」签署完成，已生成订单 %s", cont.Name, order.OrderNumber),
			"/orders", order.ID, "order")
	}
	h.notifyUser(cont.OwnerID, "contract", "P1",
		"合同已签署",
		fmt.Sprintf("合同「%s」已完成签署", cont.Name),
		fmt.Sprintf("/contracts/%s", cont.ID), cont.ID, "contract")
	// A10-01：自动创建项目草稿（原仅通知，增量4 升级为自动立项）
	h.autoCreateProjectDraft(cont)
	// Sprint4 L9：续约合同签署 → 续约商机 completed 闭环
	if cont.RenewalFromContractID != "" {
		h.onRenewalContractSigned(cont)
	}
}

// onAcceptancePassed 验收通过事件（数据流步骤5）：付款条件达成 → 通知财务/负责人安排开票
func (h *Handler) onAcceptancePassed(acceptance *model.ProjectAcceptance) {
	if acceptance == nil {
		return
	}
	proj, ok := h.repo.GetProject(acceptance.ProjectID)
	if !ok {
		return
	}
	var cont *model.Contract
	if proj.ContractID != "" {
		cont = h.repo.GetContract(proj.ContractID)
	}
	// A9-02：付款条件达成 → 幂等自动创建开票申请草稿（原仅通知）
	if cont != nil {
		h.autoCreateInvoiceOnAcceptance(cont, acceptance)
	}
	content := fmt.Sprintf("项目「%s」验收「%s」已通过，付款条件达成，已生成开票申请草稿，请提交审批", proj.Name, acceptance.Name)
	actionURL, resourceID, resourceType := "/projects", proj.ID, "project"
	if cont != nil {
		actionURL = "/orders"
		resourceID = cont.ID
		resourceType = "contract"
		h.notifyUser(cont.OwnerID, "contract", "P1", "付款条件已达成", content, actionURL, resourceID, resourceType)
	}
	for _, u := range h.repo.GetUsers() {
		if u.Status != 1 || (cont != nil && u.ID == cont.OwnerID) {
			continue
		}
		if u.IsAdmin || u.RoleID == "role-director" {
			h.notifyUser(u.ID, "contract", "P1", "付款条件已达成，请安排开票", content, actionURL, resourceID, resourceType)
		}
	}
}

// triggerAcceptanceApproval Sprint11 任务#10：验收通过时触发 project_acceptance 审批流。
// P0-6 修复：流程解析失败时返回错误（调用方中断验收并提示），禁止静默吞掉。
func (h *Handler) triggerAcceptanceApproval(c *gin.Context, acceptance *model.ProjectAcceptance) error {
	proj, ok := h.repo.GetProject(acceptance.ProjectID)
	if !ok {
		return nil // 历史验收数据可能无项目关联，不阻断验收本身
	}
	userID := c.GetString("userID")
	applicantName := ""
	if user := h.repo.GetUserByID(userID); user != nil {
		applicantName = user.Name
	}
	payloadBytes, _ := json.Marshal(map[string]interface{}{
		"projectName": proj.Name,
		"amount":      proj.BudgetAmount,
	})
	approval := model.Approval{
		ID:            fmt.Sprintf("appr-accept-%d", time.Now().UnixNano()),
		Title:         fmt.Sprintf("项目「%s」验收审批", proj.Name),
		Desc:          fmt.Sprintf("验收项：%s · 预算 ¥%.2f", acceptance.Name, proj.BudgetAmount),
		Status:        "pending",
		Type:          "project_acceptance",
		ResourceID:    acceptance.ProjectID,
		ResourceType:  "project",
		ApplicantID:   userID,
		ApplicantName: applicantName,
		Payload:       string(payloadBytes),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	return h.createApprovalWithFlow(&approval)
}

// autoCreateInvoiceOnAcceptance A9-02：验收通过 → 幂等创建开票申请草稿。
// 金额优先取验收款期次（payment_type=acceptance 且未开票），否则取合同未开票余额。
func (h *Handler) autoCreateInvoiceOnAcceptance(cont *model.Contract, acceptance *model.ProjectAcceptance) {
	idemKey := fmt.Sprintf("验收%s自动生成", acceptance.ID)
	for _, inv := range h.repo.GetInvoices(cont.CustomerID) {
		if inv.ContractID == cont.ID && strings.Contains(inv.Remark, idemKey) {
			return // 已生成过，幂等跳过
		}
	}
	amount := 0.0
	planID := ""
	plans := h.repo.GetContractPaymentPlans(cont.ID)
	// P2：里程碑强关联——验收绑定里程碑时优先匹配该里程碑的未开票期次
	if acceptance.MilestoneID != "" {
		for _, p := range plans {
			if p.MilestoneID == acceptance.MilestoneID && p.Status != "invoiced" && p.Status != "paid" {
				amount = p.Amount
				planID = p.ID
				break
			}
		}
	}
	if planID == "" {
		for _, p := range plans {
			if p.PaymentType == "acceptance" && p.Status != "invoiced" && p.Status != "paid" {
				amount = p.Amount
				planID = p.ID
				break
			}
		}
	}
	if amount == 0 {
		invoiced := 0.0
		for _, inv := range h.repo.GetInvoices(cont.CustomerID) {
			if inv.ContractID == cont.ID && inv.Status != "voided" && inv.Status != "red_flushed" {
				invoiced += inv.Amount
			}
		}
		amount = float64(cont.Amount) - invoiced
	}
	if amount <= 0 {
		return
	}
	now := time.Now().Format(time.RFC3339)
	inv := model.Invoice{
		ID:            fmt.Sprintf("inv-%d", time.Now().UnixNano()),
		ContractID:    cont.ID,
		CustomerID:    cont.CustomerID,
		PaymentPlanID: planID,
		InvoiceType:   "special",
		Amount:        amount,
		BuyerName:     cont.CustomerName,
		Status:        "draft",
		ApplicantID:   cont.OwnerID,
		Remark:        idemKey,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if order := h.repo.GetOrderByContractID(cont.ID); order != nil {
		inv.OrderID = order.ID
	}
	// P0-6：发票创建失败则不标记计划为已开票，禁止静默断链
	if err := h.repo.CreateInvoice(&inv); err != nil {
		log.Printf("[P0-6] 验收自动生成开票申请失败 contract=%s: %v", cont.ID, err)
		return
	}
	if planID != "" {
		h.repo.UpdateContractPaymentPlan(planID, map[string]interface{}{
			"status":     "invoiced",
			"invoice_id": inv.ID,
		})
	}
}

// onPaymentConfirmed 回款确认事件（数据流步骤6/7，L7 回款核销闭环）：
// 应收冲销 → 付款计划置 paid → 合同回款进度 → 全额回款订单完成。
// 全量重算保证幂等：确认/撤销/删除回款后结果一致。
func (h *Handler) onPaymentConfirmed(contractID string) {
	cont := h.repo.GetContract(contractID)
	if cont == nil || cont.Amount <= 0 {
		return
	}
	confirmed := []model.PaymentRecord{}
	paid := 0.0
	lastPaidDate := ""
	for _, p := range h.repo.GetPaymentRecords(contractID) {
		if p.Status != "confirmed" {
			continue
		}
		confirmed = append(confirmed, p)
		paid += p.Amount
		if p.PaymentDate > lastPaidDate {
			lastPaidDate = p.PaymentDate
		}
	}
	sort.Slice(confirmed, func(i, j int) bool { return confirmed[i].PaymentDate < confirmed[j].PaymentDate })

	// 合同回款进度：四舍五入 + 浮点判断收敛，修复 int 截断卡 99%
	contractAmount := float64(cont.Amount)
	progress := int(math.Round(paid / contractAmount * 100))
	if progress > 100 {
		progress = 100
	}
	fullPaid := paid >= contractAmount-0.005

	// P0-5：冲销应收 + 付款计划置 paid + 合同进度 + 订单完成 四步同事务，中途失败整体回滚
	if err := h.repo.Transaction(func(tx *repository.Repository) error {
		writeOffAR(tx, cont, confirmed, paid)
		settlePaymentPlans(tx, cont, paid, lastPaidDate)
		tx.UpdateContract(contractID, map[string]interface{}{"payment_progress": progress})
		order := tx.GetOrderByContractID(contractID)
		if order == nil {
			return nil
		}
		// 修复 F12：全额回款时推进订单状态，非全额时回退 completed 状态
		if fullPaid {
			if order.Status != "completed" {
				tx.UpdateOrder(order.ID, map[string]interface{}{"status": "completed"})
			}
		} else if order.Status == "completed" {
			// 回款不足时，从 completed 回退到 delivered（允许重新确认回款后再次推进）
			tx.UpdateOrder(order.ID, map[string]interface{}{"status": "delivered"})
		}
		return nil
	}); err != nil {
		log.Printf("[P0-5] 回款核销事务失败 contract=%s: %v", contractID, err)
		h.notifyUser(cont.OwnerID, "contract", "P0",
			"回款核销失败",
			fmt.Sprintf("合同「%s」回款核销未完成，请检查数据后重试", cont.Name),
			fmt.Sprintf("/contracts/%s", cont.ID), cont.ID, "contract")
		return
	}

	// 事务提交成功后再发通知
	if fullPaid {
		h.notifyUser(cont.OwnerID, "contract", "P1",
			"合同回款完成",
			fmt.Sprintf("合同「%s」回款已全部核销，订单已标记完成", cont.Name),
			fmt.Sprintf("/contracts/%s", cont.ID), cont.ID, "contract")
	} else if paid > 0 {
		h.notifyUser(cont.OwnerID, "contract", "P2",
			"回款已核销",
			fmt.Sprintf("合同「%s」确认回款 %.0f 元，回款进度 %d%%", cont.Name, paid, progress),
			fmt.Sprintf("/contracts/%s", cont.ID), cont.ID, "contract")
	}
}

// writeOffAR 按确认回款重算合同应收冲销：发票直连优先，其余按到期日 FIFO。
// 坏账应收不参与冲销；无应收记录的合同以合同金额建立兜底应收，保证核销闭环。
// repo 须为绑定事务的仓储（P0-5），使冲销与其他核销写操作同事务。
func writeOffAR(repo *repository.Repository, cont *model.Contract, confirmed []model.PaymentRecord, totalPaid float64) {
	ars := repo.GetAccountsReceivableByContract(cont.ID)
	if len(ars) == 0 && totalPaid > 0 {
		now := time.Now().Format(time.RFC3339)
		repo.CreateAccountsReceivable(model.AccountsReceivable{
			CustomerID: cont.CustomerID, ContractID: cont.ID,
			OriginalAmount: float64(cont.Amount), Balance: float64(cont.Amount),
			Status: "open", CreatedAt: now, UpdatedAt: now,
		})
		ars = repo.GetAccountsReceivableByContract(cont.ID)
	}
	if len(ars) == 0 {
		return
	}
	remaining := map[string]float64{}
	for _, ar := range ars {
		if ar.Status != "bad_debt" {
			remaining[ar.ID] = ar.OriginalAmount
		}
	}
	for _, p := range confirmed {
		left := p.Amount
		if p.InvoiceID != "" {
			for _, ar := range ars {
				if ar.InvoiceID == p.InvoiceID && remaining[ar.ID] > 0.005 {
					take := math.Min(remaining[ar.ID], left)
					remaining[ar.ID] -= take
					left -= take
					break
				}
			}
		}
		for left > 0.005 {
			idx := -1
			for i, ar := range ars {
				if remaining[ar.ID] > 0.005 {
					idx = i
					break
				}
			}
			if idx < 0 {
				break
			}
			take := math.Min(remaining[ars[idx].ID], left)
			remaining[ars[idx].ID] -= take
			left -= take
		}
	}
	for _, ar := range ars {
		if ar.Status == "bad_debt" {
			continue
		}
		balance := remaining[ar.ID]
		received := ar.OriginalAmount - balance
		status := "open"
		if balance <= 0.005 {
			status, balance = "paid", 0
		} else if received > 0 {
			status = "partially_paid"
		}
		if received != ar.ReceivedAmount || balance != ar.Balance || status != ar.Status {
			repo.UpdateAccountsReceivable(ar.ID, map[string]interface{}{
				"received_amount": received, "balance": balance, "status": status,
			})
		}
	}
}

// settlePaymentPlans 按确认回款总额 FIFO 冲抵付款计划（按期次升序），
// 覆盖即置 paid；回款删除/撤销后复位 pending。
// repo 须为绑定事务的仓储（P0-5），使计划冲抵与其他核销写操作同事务。
func settlePaymentPlans(repo *repository.Repository, cont *model.Contract, paid float64, settleDate string) {
	if settleDate == "" {
		settleDate = time.Now().Format("2006-01-02")
	} else if len(settleDate) > 10 {
		settleDate = settleDate[:10]
	}
	left := paid
	for _, p := range repo.GetContractPaymentPlans(cont.ID) {
		updates := map[string]interface{}{}
		if left >= p.Amount-0.005 {
			left -= p.Amount
			if p.Status != "paid" {
				updates["status"] = "paid"
				if p.ActualDate == "" {
					updates["actual_date"] = settleDate
				}
			}
		} else if p.Status == "paid" {
			updates["status"] = "pending"
			updates["actual_date"] = nil // DATE 列写空串触发 22007，须置 NULL
		}
		if len(updates) > 0 {
			repo.UpdateContractPaymentPlan(p.ID, updates)
		}
	}
}

func (h *Handler) GetNotifications(c *gin.Context) {
	userID := c.GetString("userID")
	unreadOnly := c.Query("unread") == "true"
	items, err := h.repo.GetNotifications(userID, c.Query("category"), unreadOnly)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []model.Notification{}
	}
	response.OK(c, items)
}
func (h *Handler) GetUnreadCount(c *gin.Context) {
	count, err := h.repo.GetUnreadCount(c.GetString("userID"))
	if err != nil {
		count = 0
	}
	response.OK(c, gin.H{"count": count})
}
func (h *Handler) GetNotification(c *gin.Context) {
	// P2：占位实现替换为真实查询 + 属主校验
	user := c.MustGet("user").(*model.User)
	n := h.repo.GetNotificationByID(c.Param("notifId"))
	if n == nil || (n.UserID != user.ID && !user.IsAdmin) {
		response.NotFound(c, "通知不存在")
		return
	}
	response.OK(c, n)
}
func (h *Handler) CreateNotification(c *gin.Context) {
	var item model.Notification
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	user := c.MustGet("user").(*model.User)
	// P2：收件人校验——必须真实存在；非管理员仅可给自己发通知
	if item.UserID == "" {
		item.UserID = user.ID
	}
	if h.repo.GetUserByID(item.UserID) == nil {
		response.Fail(c, http.StatusBadRequest, "收件人不存在")
		return
	}
	if !user.IsAdmin && item.UserID != user.ID {
		response.Fail(c, http.StatusForbidden, "仅管理员可向其他用户发送通知")
		return
	}
	item.ID = fmt.Sprintf("notif-%d", time.Now().UnixNano())
	item.CreatedAt = time.Now().Format(time.RFC3339)
	if err := h.repo.CreateNotification(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) MarkNotificationRead(c *gin.Context) {
	if !h.repo.MarkNotificationRead(c.Param("notifId"), c.GetString("userID")) {
		response.NotFound(c, "通知不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) MarkAllNotificationsRead(c *gin.Context) {
	count := h.repo.MarkAllNotificationsRead(c.GetString("userID"))
	response.OK(c, gin.H{"marked": count})
}
func (h *Handler) DeleteNotification(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	id := c.Param("notifId")
	// P2：属主校验——仅可删除本人通知（管理员可清理任意通知）
	if user.IsAdmin {
		if !h.repo.DeleteNotification(id) {
			response.NotFound(c, "通知不存在")
			return
		}
	} else {
		if !h.repo.DeleteNotificationOwned(id, user.ID) {
			response.NotFound(c, "通知不存在")
			return
		}
	}
	response.OK(c, nil)
}

// GetNotificationsByPriority 按优先级获取通知
func (h *Handler) GetNotificationsByPriority(c *gin.Context) {
	userID := c.GetString("userID")
	priority := c.Query("priority")
	limit := 50
	if l := c.Query("limit"); l != "" {
		if n, err := fmt.Sscanf(l, "%d", &limit); err == nil && n > 0 {
			// use parsed limit
		}
	}
	items, err := h.repo.GetNotificationsByPriority(userID, priority, limit)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []model.Notification{}
	}
	response.OK(c, items)
}

// GetNotificationStats 通知分级统计
func (h *Handler) GetNotificationStats(c *gin.Context) {
	userID := c.GetString("userID")
	stats, err := h.repo.GetNotificationStats(userID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, stats)
}

// GetNotificationPreference 获取当前用户通知偏好
func (h *Handler) GetNotificationPreference(c *gin.Context) {
	userID := c.GetString("userID")
	pref := h.repo.GetNotificationPreference(userID)
	response.OK(c, pref)
}

// UpdateNotificationPreference 更新当前用户通知偏好
func (h *Handler) UpdateNotificationPreference(c *gin.Context) {
	userID := c.GetString("userID")
	var pref model.NotificationPreference
	if err := c.ShouldBindJSON(&pref); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	pref.UserID = userID
	if err := h.repo.UpsertNotificationPreference(&pref); err != nil {
		response.Fail(c, http.StatusInternalServerError, "保存失败")
		return
	}
	response.OK(c, pref)
}
func (h *Handler) GetNotificationTemplates(c *gin.Context) {
	items, err := h.repo.GetNotificationTemplates(c.Query("category"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []model.NotificationTemplate{}
	}
	response.OK(c, items)
}
func (h *Handler) GetNotificationTemplate(c *gin.Context) {
	item, err := h.repo.GetNotificationTemplate(c.Param("tplId"))
	if err != nil {
		response.NotFound(c, "模板不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateNotificationTemplate(c *gin.Context) {
	var item model.NotificationTemplate
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("ntpl-%d", time.Now().UnixNano())
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateNotificationTemplate(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateNotificationTemplate(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateNotificationTemplate(c.Param("tplId"), updates) {
		response.NotFound(c, "模板不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteNotificationTemplate(c *gin.Context) {
	if !h.repo.DeleteNotificationTemplate(c.Param("tplId")) {
		response.NotFound(c, "模板不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) GetNotificationRules(c *gin.Context) {
	items, err := h.repo.GetNotificationRules(c.Query("eventType"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []model.NotificationRule{}
	}
	response.OK(c, items)
}
func (h *Handler) GetNotificationRule(c *gin.Context) {
	item, err := h.repo.GetNotificationRule(c.Param("ruleId"))
	if err != nil {
		response.NotFound(c, "规则不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateNotificationRule(c *gin.Context) {
	var item model.NotificationRule
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("nrule-%d", time.Now().UnixNano())
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateNotificationRule(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateNotificationRule(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateNotificationRule(c.Param("ruleId"), updates) {
		response.NotFound(c, "规则不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteNotificationRule(c *gin.Context) {
	if !h.repo.DeleteNotificationRule(c.Param("ruleId")) {
		response.NotFound(c, "规则不存在")
		return
	}
	response.OK(c, nil)
}

// ============================================================
// P4: 销售目标与绩效
// ============================================================

func (h *Handler) GetSalesTargets(c *gin.Context) {
	items, err := h.repo.GetSalesTargets(c.Query("userId"), c.Query("periodType"), c.Query("period"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []model.SalesTarget{}
	}
	response.OK(c, items)
}
func (h *Handler) GetSalesTarget(c *gin.Context) {
	item, err := h.repo.GetSalesTarget(c.Param("targetId"))
	if err != nil {
		response.NotFound(c, "销售目标不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateSalesTarget(c *gin.Context) {
	var item model.SalesTarget
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("stgt-%d", time.Now().UnixNano())
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateSalesTarget(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateSalesTarget(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateSalesTarget(c.Param("targetId"), updates) {
		response.NotFound(c, "销售目标不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteSalesTarget(c *gin.Context) {
	if !h.repo.DeleteSalesTarget(c.Param("targetId")) {
		response.NotFound(c, "销售目标不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) GetSalesPerformances(c *gin.Context) {
	items, err := h.repo.GetSalesPerformances(c.Query("userId"), c.Query("periodType"), c.Query("period"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []model.SalesPerformance{}
	}
	response.OK(c, items)
}
func (h *Handler) GetSalesPerformance(c *gin.Context) {
	item, err := h.repo.GetSalesPerformance(c.Param("perfId"))
	if err != nil {
		response.NotFound(c, "业绩不存在")
		return
	}
	response.OK(c, item)
}
func (h *Handler) CreateSalesPerformance(c *gin.Context) {
	var item model.SalesPerformance
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	item.ID = fmt.Sprintf("sp-%d", time.Now().UnixNano())
	item.CreatedAt = time.Now().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	if err := h.repo.CreateSalesPerformance(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, item)
}
func (h *Handler) UpdateSalesPerformance(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateSalesPerformance(c.Param("perfId"), updates) {
		response.NotFound(c, "业绩不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) DeleteSalesPerformance(c *gin.Context) {
	if !h.repo.DeleteSalesPerformance(c.Param("perfId")) {
		response.NotFound(c, "业绩不存在")
		return
	}
	response.OK(c, nil)
}
func (h *Handler) GetSalesRanking(c *gin.Context) {
	items, err := h.repo.GetSalesRanking(c.Query("periodType"), c.Query("period"))
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []model.SalesPerformance{}
	}
	response.OK(c, items)
}

// ═══════════════════════════════════════════
// 数据导入向导 (Data Import Wizard)
// ═══════════════════════════════════════════

// GetImportTemplate 返回指定类型的 CSV 模板
func (h *Handler) GetImportTemplate(c *gin.Context) {
	type_ := c.Param("type")
	templates := map[string]struct {
		Headers []string
		Sample  []string
	}{
		"customers": {
			Headers: []string{"name", "type", "industry", "region", "owner", "level", "tier", "website", "phone", "source"},
			Sample:  []string{"华为技术有限公司", "enterprise", "信息技术", "深圳", "张三", "A", "strategic", "https://huawei.com", "0755-12345678", "direct"},
		},
		"leads": {
			Headers: []string{"companyName", "contactName", "phone", "email", "sourcePrimary", "sourceSecondary", "industry", "scale", "region", "demand"},
			Sample:  []string{"腾讯科技", "李四", "13800138000", "lisi@tencent.com", "market", "ad", "互联网", "1000+", "深圳", "需要CRM系统"},
		},
		"products": {
			Headers: []string{"name", "code", "category", "unit", "price", "description"},
			Sample:  []string{"CRM 标准版", "CRM-STD", "软件", "套", "50000", "标准版CRM系统"},
		},
		"contacts": {
			Headers: []string{"customerName", "name", "title", "department", "phone", "email", "role", "isKeyContact"},
			Sample:  []string{"华为技术有限公司", "王五", "CTO", "技术部", "13900139000", "wangwu@huawei.com", "EB", "true"},
		},
	}

	tpl, ok := templates[type_]
	if !ok {
		response.Fail(c, http.StatusBadRequest, "不支持的导入类型")
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s_template.csv", type_))
	// BOM for Excel
	c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})
	c.Writer.WriteString(strings.Join(tpl.Headers, ",") + "\n")
	c.Writer.WriteString(strings.Join(tpl.Sample, ",") + "\n")
}

// PreviewImport 预览 CSV 导入数据（校验+错误报告）
func (h *Handler) PreviewImport(c *gin.Context) {
	var req struct {
		Type string     `json:"type" binding:"required"`
		Rows [][]string `json:"rows" binding:"required"` // 已解析的 CSV 行
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	type rowResult struct {
		Row    int      `json:"row"`
		Data   []string `json:"data"`
		Valid  bool     `json:"valid"`
		Errors []string `json:"errors"`
	}

	var results []rowResult
	validCount := 0

	for i, row := range req.Rows {
		if len(row) == 0 || (len(row) == 1 && strings.TrimSpace(row[0]) == "") {
			continue // skip empty lines
		}
		res := rowResult{Row: i + 1, Data: row, Valid: true}

		switch req.Type {
		case "customers":
			if len(row) < 1 || strings.TrimSpace(row[0]) == "" {
				res.Valid = false
				res.Errors = append(res.Errors, "客户名称不能为空")
			}
		case "leads":
			if len(row) < 3 {
				res.Valid = false
				res.Errors = append(res.Errors, "至少需要 companyName/contactName/phone 三列")
			} else {
				if strings.TrimSpace(row[0]) == "" {
					res.Valid = false
					res.Errors = append(res.Errors, "公司名称不能为空")
				}
				if strings.TrimSpace(row[1]) == "" {
					res.Valid = false
					res.Errors = append(res.Errors, "联系人不能为空")
				}
				if strings.TrimSpace(row[2]) == "" {
					res.Valid = false
					res.Errors = append(res.Errors, "电话不能为空")
				}
			}
		case "products":
			if len(row) < 2 || strings.TrimSpace(row[0]) == "" {
				res.Valid = false
				res.Errors = append(res.Errors, "产品名称不能为空")
			}
		case "contacts":
			if len(row) < 2 || strings.TrimSpace(row[0]) == "" || strings.TrimSpace(row[1]) == "" {
				res.Valid = false
				res.Errors = append(res.Errors, "客户名称和联系人姓名不能为空")
			}
		default:
			res.Valid = false
			res.Errors = append(res.Errors, "不支持的导入类型")
		}

		if res.Valid {
			validCount++
		}
		results = append(results, res)
	}

	response.OK(c, gin.H{
		"total":      len(results),
		"validCount": validCount,
		"errorCount": len(results) - validCount,
		"results":    results,
	})
}

// CommitImport 确认导入数据
func (h *Handler) CommitImport(c *gin.Context) {
	var req struct {
		Type string     `json:"type" binding:"required"`
		Rows [][]string `json:"rows" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	imported := 0
	failed := 0
	duplicate := 0
	var errors []string

	switch req.Type {
	case "customers":
		for _, row := range req.Rows {
			if len(row) < 1 || strings.TrimSpace(row[0]) == "" {
				failed++
				continue
			}
			name := strings.TrimSpace(row[0])
			// 冷启动规则：自动去重（客户名称），跳过已存在客户
			if h.repo.CustomerNameExists(name) {
				duplicate++
				continue
			}
			cust := model.Customer{
				Name:     name,
				Type:     getColSafe(row, 1),
				Industry: getColSafe(row, 2),
				Region:   getColSafe(row, 3),
				Owner:    getColSafe(row, 4),
				Level:    getColSafe(row, 5),
				Tier:     getColSafe(row, 6),
				Website:  getColSafe(row, 7),
				Phone:    getColSafe(row, 8),
				Source:   getColSafe(row, 9),
			}
			if err := h.repo.CreateCustomer(&cust); err != nil {
				failed++
				continue
			}
			imported++
		}
	case "leads":
		for i, row := range req.Rows {
			if len(row) < 3 {
				failed++
				continue
			}
			lead := model.Lead{
				CompanyName:     strings.TrimSpace(row[0]),
				ContactName:     strings.TrimSpace(row[1]),
				Phone:           strings.TrimSpace(row[2]),
				Email:           getColSafe(row, 3),
				SourcePrimary:   getColSafe(row, 4),
				SourceSecondary: getColSafe(row, 5),
				Industry:        getColSafe(row, 6),
				Scale:           getColSafe(row, 7),
				Region:          getColSafe(row, 8),
				Demand:          getColSafe(row, 9),
				Status:          "new",
			}
			if lead.CompanyName == "" || lead.ContactName == "" || lead.Phone == "" {
				failed++
				errors = append(errors, fmt.Sprintf("行%d: 必填字段缺失", i+1))
				continue
			}
			if err := h.repo.CreateLead(lead); err != nil {
				failed++
				errors = append(errors, fmt.Sprintf("行%d: %v", i+1, err))
			} else {
				imported++
			}
		}
	case "products":
		for i, row := range req.Rows {
			name := getColSafe(row, 0)
			if name == "" {
				failed++
				errors = append(errors, fmt.Sprintf("行%d: 产品名称不能为空", i+1))
				continue
			}
			code := getColSafe(row, 1)
			if code == "" {
				day := time.Now().Format("20060102")
				code = fmt.Sprintf("PRD-%s-%03d", day, h.repo.NextBizNumber("product", day))
			}
			if h.repo.ProductDuplicateHit(code, name) {
				duplicate++
				continue
			}
			price, _ := strconv.ParseFloat(getColSafe(row, 4), 64)
			category := getColSafe(row, 2)
			if category == "" {
				category = "product"
			}
			unit := getColSafe(row, 3)
			if unit == "" {
				unit = "套"
			}
			item := model.Product{
				ID:          fmt.Sprintf("prod-%d-%d", time.Now().UnixNano(), i),
				ProductCode: code,
				Name:        name,
				Category:    category,
				Unit:        unit,
				UnitPrice:   price,
				Description: getColSafe(row, 5),
			}
			if err := h.repo.CreateProduct(&item); err != nil {
				failed++
				errors = append(errors, fmt.Sprintf("行%d: %v", i+1, err))
			} else {
				imported++
			}
		}
	case "contacts":
		for i, row := range req.Rows {
			custName := getColSafe(row, 0)
			ctName := getColSafe(row, 1)
			if custName == "" || ctName == "" {
				failed++
				errors = append(errors, fmt.Sprintf("行%d: 客户名称和联系人姓名不能为空", i+1))
				continue
			}
			custID, ok := h.repo.FindCustomerIDByName(custName)
			if !ok {
				failed++
				errors = append(errors, fmt.Sprintf("行%d: 客户「%s」不存在，请先导入客户", i+1, custName))
				continue
			}
			contact := model.Contact{
				ID:           fmt.Sprintf("ct-%d-%d", time.Now().UnixNano(), i),
				Name:         ctName,
				Title:        getColSafe(row, 2),
				Department:   getColSafe(row, 3),
				Phone:        getColSafe(row, 4),
				Email:        getColSafe(row, 5),
				Role:         getColSafe(row, 6),
				IsKeyContact: strings.EqualFold(getColSafe(row, 7), "true") || getColSafe(row, 7) == "是",
			}
			if !h.repo.AddContact(custID, contact) {
				failed++
				errors = append(errors, fmt.Sprintf("行%d: 联系人写入失败", i+1))
			} else {
				imported++
			}
		}
	default:
		response.Fail(c, http.StatusBadRequest, "暂不支持的导入类型: "+req.Type)
		return
	}

	response.OK(c, gin.H{
		"imported":  imported,
		"failed":    failed,
		"duplicate": duplicate,
		"errors":    errors,
	})
}

func getColSafe(row []string, idx int) string {
	if idx < len(row) {
		return strings.TrimSpace(row[idx])
	}
	return ""
}

// SeedDemoData 一键填充演示数据
func (h *Handler) SeedDemoData(c *gin.Context) {
	var req struct {
		DataTypes []string `json:"dataTypes"` // customers/leads/opportunities/all
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		req.DataTypes = []string{"all"}
	}

	seeded := gin.H{}
	include := func(t string) bool {
		for _, x := range req.DataTypes {
			if x == t || x == "all" {
				return true
			}
		}
		return false
	}

	if include("customers") {
		count := h.seedDemoCustomers()
		seeded["customers"] = count
	}
	if include("leads") {
		count := h.seedDemoLeads()
		seeded["leads"] = count
	}
	if include("opportunities") {
		count := h.seedDemoOpportunities()
		seeded["opportunities"] = count
	}

	response.OK(c, seeded)
}

func (h *Handler) seedDemoCustomers() int {
	demos := []model.Customer{
		{Name: "华为技术有限公司", Type: "enterprise", Industry: "信息技术", Region: "深圳", Level: "A", Tier: "strategic", Website: "https://huawei.com", Source: "direct"},
		{Name: "腾讯科技（深圳）有限公司", Type: "enterprise", Industry: "互联网", Region: "深圳", Level: "A", Tier: "strategic", Website: "https://tencent.com", Source: "direct"},
		{Name: "阿里巴巴集团", Type: "enterprise", Industry: "互联网", Region: "杭州", Level: "A", Tier: "key", Website: "https://alibaba.com", Source: "referral"},
		{Name: "字节跳动", Type: "enterprise", Industry: "互联网", Region: "北京", Level: "B", Tier: "key", Website: "https://bytedance.com", Source: "market"},
		{Name: "美团", Type: "enterprise", Industry: "O2O", Region: "北京", Level: "B", Tier: "normal", Source: "exhibition"},
	}
	count := 0
	for i := range demos {
		if err := h.repo.CreateCustomer(&demos[i]); err != nil {
			log.Printf("[seed] demo customer create failed: %v", err)
			continue
		}
		count++
	}
	return count
}

func (h *Handler) seedDemoLeads() int {
	demos := []model.Lead{
		{CompanyName: "小米科技", ContactName: "雷军", Phone: "13800000001", SourcePrimary: "market", SourceSecondary: "ad", Industry: "硬件", Status: "new", Score: 75},
		{CompanyName: "京东集团", ContactName: "刘强东", Phone: "13800000002", SourcePrimary: "sales", SourceSecondary: "outbound", Industry: "电商", Status: "assigned", Score: 82},
		{CompanyName: "拼多多", ContactName: "黄峥", Phone: "13800000003", SourcePrimary: "partner", SourceSecondary: "referral", Industry: "电商", Status: "following", Score: 68},
		{CompanyName: "网易", ContactName: "丁磊", Phone: "13800000004", SourcePrimary: "market", SourceSecondary: "exhibition", Industry: "互联网", Status: "new", Score: 71},
		{CompanyName: "百度", ContactName: "李彦宏", Phone: "13800000005", SourcePrimary: "customer", SourceSecondary: "referral", Industry: "互联网", Status: "following", Score: 88},
	}
	count := 0
	for _, l := range demos {
		if err := h.repo.CreateLead(l); err == nil {
			count++
		}
	}
	return count
}

func (h *Handler) seedDemoOpportunities() int {
	// 需要先有一个客户
	customers := h.repo.GetCustomers(repository.AllScope())
	if len(customers) == 0 {
		return 0
	}
	custID := customers[0].ID
	custName := customers[0].Name

	demos := []model.Opportunity{
		{Name: "CRM 系统采购", CustomerID: custID, CustomerName: custName, Amount: 500000, Stage: "qualification", Probability: 40, Owner: "张三"},
		{Name: "ERP 升级项目", CustomerID: custID, CustomerName: custName, Amount: 1200000, Stage: "proposal", Probability: 60, Owner: "李四"},
		{Name: "数据中台建设", CustomerID: custID, CustomerName: custName, Amount: 2500000, Stage: "negotiation", Probability: 80, Owner: "王五"},
	}
	count := 0
	for i := range demos {
		if err := h.repo.CreateOpportunity(&demos[i]); err == nil {
			count++
		}
	}
	return count
}

// ═══════════════════════════════════════════
// 商机分析 (Opportunity Analytics)
// ═══════════════════════════════════════════

// GetOpportunityAnalytics 商机赢率/输单/阶段转化率分析
func (h *Handler) GetOpportunityAnalytics(c *gin.Context) {
	opps := h.repo.GetOpportunities(h.dataScope(c))

	totalCount := len(opps)
	var wonCount, lostCount, activeCount int
	var totalAmount, wonAmount, lostAmount float64
	var totalCycleDays, closedCount int

	stageMap := map[string]int{}
	stageAmount := map[string]float64{}
	stageConversion := map[string]int{} // stage -> count of opps that reached this stage or beyond
	loseReasons := map[string]int{}
	industryStats := map[string]struct{ won, lost, total int }{}
	regionStats := map[string]struct{ won, lost, total int }{}
	sourceStats := map[string]struct{ won, lost, total int }{}

	stages := model.GetOpportunityStages()
	stageOrder := map[string]int{}
	for _, s := range stages {
		stageOrder[s.Key] = s.Sort
	}

	for _, o := range opps {
		totalAmount += o.Amount
		stageMap[o.Stage]++
		stageAmount[o.Stage] += o.Amount

		// 累计到达该阶段及以后的数量
		currentOrder := stageOrder[o.Stage]
		for k, ord := range stageOrder {
			if ord <= currentOrder {
				stageConversion[k]++
			}
		}

		// Win/Loss
		if o.Stage == "closed_won" {
			wonCount++
			wonAmount += o.Amount
			if o.CreatedAt != "" && o.UpdatedAt != "" {
				created, err1 := time.Parse(time.RFC3339, o.CreatedAt)
				updated, err2 := time.Parse(time.RFC3339, o.UpdatedAt)
				if err1 == nil && err2 == nil {
					totalCycleDays += int(updated.Sub(created).Hours() / 24)
					closedCount++
				}
			}
		} else if o.Stage == "closed_lost" {
			lostCount++
			lostAmount += o.Amount
			if o.CloseReason != "" {
				loseReasons[o.CloseReason]++
			} else {
				loseReasons["未填写原因"]++
			}
		} else {
			activeCount++
		}

		// 维度统计
		cust := h.repo.GetCustomer(o.CustomerID)
		industry := "未知"
		region := "未知"
		if cust != nil {
			if cust.Industry != "" {
				industry = cust.Industry
			}
			if cust.Region != "" {
				region = cust.Region
			}
		}
		source := o.SourceChannel
		if source == "" {
			source = "未知"
		}

		is := industryStats[industry]
		is.total++
		if o.Stage == "closed_won" {
			is.won++
		} else if o.Stage == "closed_lost" {
			is.lost++
		}
		industryStats[industry] = is

		rs := regionStats[region]
		rs.total++
		if o.Stage == "closed_won" {
			rs.won++
		} else if o.Stage == "closed_lost" {
			rs.lost++
		}
		regionStats[region] = rs

		ss := sourceStats[source]
		ss.total++
		if o.Stage == "closed_won" {
			ss.won++
		} else if o.Stage == "closed_lost" {
			ss.lost++
		}
		sourceStats[source] = ss
	}

	// 阶段转化率
	stageConvList := []gin.H{}
	for _, s := range stages {
		count := stageConversion[s.Key]
		rate := 0.0
		if totalCount > 0 {
			rate = float64(count) / float64(totalCount) * 100
		}
		stageConvList = append(stageConvList, gin.H{
			"stage":  s.Key,
			"label":  s.Label,
			"count":  count,
			"rate":   rate,
			"amount": stageAmount[s.Key],
		})
	}

	// 维度排行
	type dimStat struct {
		name             string
		won, lost, total int
	}
	mkList := func(m map[string]struct{ won, lost, total int }) []gin.H {
		var list []dimStat
		for name, v := range m {
			list = append(list, dimStat{name, v.won, v.lost, v.total})
		}
		sort.Slice(list, func(i, j int) bool { return list[i].total > list[j].total })
		if len(list) > 10 {
			list = list[:10]
		}
		var out []gin.H
		for _, d := range list {
			winRate := 0.0
			if d.won+d.lost > 0 {
				winRate = float64(d.won) / float64(d.won+d.lost) * 100
			}
			out = append(out, gin.H{
				"name": d.name, "won": d.won, "lost": d.lost, "total": d.total, "winRate": winRate,
			})
		}
		return out
	}

	avgCycle := 0
	if closedCount > 0 {
		avgCycle = totalCycleDays / closedCount
	}
	overallWinRate := 0.0
	if wonCount+lostCount > 0 {
		overallWinRate = float64(wonCount) / float64(wonCount+lostCount) * 100
	}
	avgDealSize := 0.0
	if wonCount > 0 {
		avgDealSize = wonAmount / float64(wonCount)
	}

	// 输单原因 TOP
	type reasonCount struct {
		reason string
		count  int
	}
	var reasonList []reasonCount
	for r, c := range loseReasons {
		reasonList = append(reasonList, reasonCount{r, c})
	}
	sort.Slice(reasonList, func(i, j int) bool { return reasonList[i].count > reasonList[j].count })
	if len(reasonList) > 8 {
		reasonList = reasonList[:8]
	}
	var loseReasonsOut []gin.H
	for _, r := range reasonList {
		loseReasonsOut = append(loseReasonsOut, gin.H{"reason": r.reason, "count": r.count})
	}

	response.OK(c, gin.H{
		"overview": gin.H{
			"totalCount":     totalCount,
			"wonCount":       wonCount,
			"lostCount":      lostCount,
			"activeCount":    activeCount,
			"totalAmount":    totalAmount,
			"wonAmount":      wonAmount,
			"lostAmount":     lostAmount,
			"overallWinRate": overallWinRate,
			"avgDealSize":    avgDealSize,
			"avgCycleDays":   avgCycle,
		},
		"stageConversion": stageConvList,
		"loseReasons":     loseReasonsOut,
		"byIndustry":      mkList(industryStats),
		"byRegion":        mkList(regionStats),
		"bySource":        mkList(sourceStats),
	})
}

// ═══════════════════════════════════════════
// 客户拜访计划 (Visit Plan)
// ═══════════════════════════════════════════

func (h *Handler) GetVisitPlans(c *gin.Context) {
	customerID := c.Query("customerId")
	status := c.Query("status")
	response.OK(c, h.repo.GetVisitPlans(customerID, status))
}

func (h *Handler) GetUpcomingVisitPlans(c *gin.Context) {
	days := 7
	if d := c.Query("days"); d != "" {
		fmt.Sscanf(d, "%d", &days)
	}
	response.OK(c, h.repo.GetUpcomingVisitPlans(days))
}

func (h *Handler) GetVisitPlan(c *gin.Context) {
	p := h.repo.GetVisitPlan(c.Param("id"))
	if p == nil {
		response.NotFound(c, "拜访计划不存在")
		return
	}
	response.OK(c, p)
}

func (h *Handler) CreateVisitPlan(c *gin.Context) {
	var p model.VisitPlan
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if p.Status == "" {
		p.Status = "planned"
	}
	// 自动填充客户名
	if p.CustomerName == "" && p.CustomerID != "" {
		if cust := h.repo.GetCustomer(p.CustomerID); cust != nil {
			p.CustomerName = cust.Name
		}
	}
	h.repo.CreateVisitPlan(p)
	response.Created(c, p)
}

func (h *Handler) UpdateVisitPlan(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateVisitPlan(id, updates) {
		response.NotFound(c, "拜访计划不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteVisitPlan(c *gin.Context) {
	if !h.repo.DeleteVisitPlan(c.Param("id")) {
		response.NotFound(c, "拜访计划不存在")
		return
	}
	response.OK(c, nil)
}

// ApproveVisitPlan 审批拜访计划
func (h *Handler) ApproveVisitPlan(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Approved bool   `json:"approved"`
		Comment  string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	user := h.getCurrentUser(c)
	updates := map[string]interface{}{
		"approved_at": time.Now().Format(time.RFC3339),
	}
	if user != nil {
		updates["approver_id"] = user.ID
		updates["approver_name"] = user.Name
	}
	if req.Approved {
		updates["approval_status"] = "approved"
		updates["status"] = "approved"
	} else {
		updates["approval_status"] = "rejected"
		updates["status"] = "cancelled"
	}
	if !h.repo.UpdateVisitPlan(id, updates) {
		response.NotFound(c, "拜访计划不存在")
		return
	}
	response.OK(c, nil)
}

// CompleteVisitPlan 完成拜访（关联实际拜访记录）
func (h *Handler) CompleteVisitPlan(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		VisitRecordID string `json:"visitRecordId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	updates := map[string]interface{}{
		"status":          "completed",
		"visit_record_id": req.VisitRecordID,
	}
	if !h.repo.UpdateVisitPlan(id, updates) {
		response.NotFound(c, "拜访计划不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) getCurrentUser(c *gin.Context) *model.User {
	if v, exists := c.Get("user"); exists {
		if u, ok := v.(*model.User); ok {
			return u
		}
	}
	return nil
}

// ═══════════════════════════════════════════
// 客户关怀 (Customer Care)
// ═══════════════════════════════════════════

func (h *Handler) GetCustomerCares(c *gin.Context) {
	customerID := c.Query("customerId")
	status := c.Query("status")
	careType := c.Query("careType")
	response.OK(c, h.repo.GetCustomerCares(customerID, status, careType))
}

func (h *Handler) GetUpcomingCustomerCares(c *gin.Context) {
	days := 30
	if d := c.Query("days"); d != "" {
		fmt.Sscanf(d, "%d", &days)
	}
	response.OK(c, h.repo.GetUpcomingCustomerCares(days))
}

func (h *Handler) GetCustomerCare(c *gin.Context) {
	item := h.repo.GetCustomerCare(c.Param("id"))
	if item == nil {
		response.NotFound(c, "关怀记录不存在")
		return
	}
	response.OK(c, item)
}

func (h *Handler) CreateCustomerCare(c *gin.Context) {
	var item model.CustomerCare
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if item.Status == "" {
		item.Status = "pending"
	}
	if item.CustomerName == "" && item.CustomerID != "" {
		if cust := h.repo.GetCustomer(item.CustomerID); cust != nil {
			item.CustomerName = cust.Name
		}
	}
	if err := h.repo.CreateCustomerCare(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建客户关怀失败")
		return
	}
	response.Created(c, item)
}

func (h *Handler) UpdateCustomerCare(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCustomerCare(id, updates) {
		response.NotFound(c, "关怀记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteCustomerCare(c *gin.Context) {
	if !h.repo.DeleteCustomerCare(c.Param("id")) {
		response.NotFound(c, "关怀记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) CompleteCustomerCare(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Result   string `json:"result"`
		Feedback string `json:"feedback"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	updates := map[string]interface{}{
		"status":         "completed",
		"completed_date": time.Now().Format("2006-01-02"),
		"result":         req.Result,
		"feedback":       req.Feedback,
	}
	if !h.repo.UpdateCustomerCare(id, updates) {
		response.NotFound(c, "关怀记录不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// 审批工作流引擎 (Approval Workflow Engine)
// ═══════════════════════════════════════════

// payloadNumericVars 从审批 payload(JSON) 中提取数值型变量，用于条件分支求值
func payloadNumericVars(payload string) map[string]float64 {
	vars := map[string]float64{}
	if payload == "" {
		return vars
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(payload), &m); err != nil {
		return vars
	}
	for k, v := range m {
		switch n := v.(type) {
		case float64:
			vars[k] = n
		case int:
			vars[k] = float64(n)
		case int64:
			vars[k] = float64(n)
		case string:
			if f, err := strconv.ParseFloat(n, 64); err == nil {
				vars[k] = f
			}
		}
	}
	return vars
}

// evalFlowCondition 求值形如 "amount >= 1000000" 或 "amount > 500000 && discount >= 0.3"
// 的条件表达式。仅支持字段与数字的比较（>/>=/</<=/==/!=）与 && 连接，不做任意表达式解析。
// 空条件视为通过；无法解析的条件视为不通过（安全侧）。
func evalFlowCondition(cond string, vars map[string]float64) bool {
	cond = strings.TrimSpace(cond)
	if cond == "" {
		return true
	}
	for _, part := range strings.Split(cond, "&&") {
		if !evalAtomicCondition(strings.TrimSpace(part), vars) {
			return false
		}
	}
	return true
}

func evalAtomicCondition(expr string, vars map[string]float64) bool {
	ops := []string{">=", "<=", "==", "!=", ">", "<"}
	for _, op := range ops {
		idx := strings.Index(expr, op)
		if idx <= 0 {
			continue
		}
		field := strings.TrimSpace(expr[:idx])
		valStr := strings.TrimSpace(expr[idx+len(op):])
		if field == "" || valStr == "" {
			return false
		}
		rhs, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			return false
		}
		lhs, ok := vars[field]
		if !ok {
			return false
		}
		switch op {
		case ">":
			return lhs > rhs
		case ">=":
			return lhs >= rhs
		case "<":
			return lhs < rhs
		case "<=":
			return lhs <= rhs
		case "==":
			return lhs == rhs
		case "!=":
			return lhs != rhs
		}
	}
	return false
}

// findApprovalFlow 为审批匹配流程定义：先按 code(=审批type) 精确匹配，再按 resourceType 匹配；
// 同组内按 priority 升序取第一个条件通过的流程。
func (h *Handler) findApprovalFlow(approval *model.Approval, vars map[string]float64) *model.ApprovalFlow {
	match := func(flows []model.ApprovalFlow) *model.ApprovalFlow {
		for i := range flows {
			if evalFlowCondition(flows[i].Condition, vars) {
				return &flows[i]
			}
		}
		return nil
	}
	if approval.Type != "" {
		if f := h.repo.GetApprovalFlowByCode(approval.Type); f != nil && evalFlowCondition(f.Condition, vars) {
			return f
		}
	}
	if approval.ResourceType != "" {
		if f := match(h.repo.GetApprovalFlows(approval.ResourceType, true)); f != nil {
			return f
		}
	}
	return nil
}

// createApprovalWithFlow 创建审批并启动多级流程（各提审路径统一入口）。
// L2/P0-6 修复：流程定义匹配但解析失败（节点无可用审批人/全部被条件排除）时，
// 回滚已创建的审批与步骤并返回错误——调用方必须同时回滚业务状态，
// 防止"业务已置 pending 却无审批单"的卡死孤岛，也禁止静默降级单级。
func (h *Handler) createApprovalWithFlow(approval *model.Approval) error {
	return h.repo.Transaction(func(r *repository.Repository) error {
		tx := *h
		tx.repo = r
		if err := r.CreateApproval(*approval); err != nil { return err }
		if _, err := tx.startApprovalFlow(approval); err != nil { return err }
		if updated := r.GetApprovalByID(approval.ID); updated != nil { *approval = *updated }
		tx.notifyPendingApprovers(approval)
		return nil
	})
}

// validateApprovalResource L1：审批创建必须指向白名单内的真实资源，
// 防止客户端伪造任意 type/resourceId 的审批单（经 executeApprovalBusinessAction 回写他人业务数据）。
func (h *Handler) validateApprovalResource(resourceType, resourceID string) bool {
	if resourceID == "" {
		return true // 无资源指向的通用审批放行
	}
	switch resourceType {
	case "contract":
		return h.repo.GetContract(resourceID) != nil
	case "quotation":
		return h.repo.GetQuotation(resourceID) != nil
	case "bid_project":
		_, ok := h.repo.GetBidProject(resourceID)
		return ok
	case "order":
		_, ok := h.repo.GetOrder(resourceID)
		return ok
	case "invoice":
		_, ok := h.repo.GetInvoice(resourceID)
		return ok
	case "opportunity":
		return h.repo.GetOpportunity(resourceID) != nil
	case "project":
		_, ok := h.repo.GetProject(resourceID)
		return ok
	default:
		return false // 未知资源类型一律拒绝
	}
}

// startApprovalFlow 根据匹配到的流程定义为审批生成多级步骤。
// 支持：节点级条件分支（node.condition）、任签/会签/顺序模式、委托规则自动转派。
// 返回 (started, err)：started=false 且 err=nil 表示无匹配流程（合法走单级兜底）；
// err 非空表示流程定义已匹配但解析失败（条件命中的节点无可用审批人，或全部节点被条件排除），
// 调用方必须失败并回滚——禁止静默降级导致必经审批节点被跳过。
func (h *Handler) startApprovalFlow(approval *model.Approval) (bool, error) {
	vars, err := h.approvalConditionVars(approval)
	if err != nil { return false, err }
	// 缺少可信变量不能被当作“条件不满足”降级至低门槛流程。
	for _, candidate := range h.repo.GetApprovalFlows("", true) {
		if candidate.Code == approval.Type || (approval.ResourceType != "" && candidate.ResourceType == approval.ResourceType) {
			if err := validateApprovalConditionVars(candidate.Condition, vars); err != nil { return false, err }
		}
	}
	flow := h.findApprovalFlow(approval, vars)
	if flow == nil { return false, nil }
	if len(flow.Nodes) == 0 { return false, fmt.Errorf("审批流无节点") }
	for _, node := range flow.Nodes {
		if err := validateApprovalConditionVars(node.Condition, vars); err != nil { return false, err }
	}
	now := time.Now()
	snapshot, err := json.Marshal(flow)
	if err != nil { return false, err }
	approval.FlowID, approval.FlowSnapshot = flow.ID, string(snapshot)

	users := h.repo.GetUsers()
	userByID := map[string]model.User{}
	for _, u := range users {
		userByID[u.ID] = u
	}

	nodes := sortedApprovalNodes(flow.Nodes)

	firstPendingSet := false
	firstNode := true // 仅首个生效节点的步骤立即激活，后续节点等待前序完成
	sortIdx := 0
	nodeErrs := []string{} // 条件命中但解析不到审批人的节点（配置缺陷，须失败告警）
	for _, node := range nodes {
		// 节点级条件分支：条件不满足则跳过该节点
		if !evalFlowCondition(node.Condition, vars) {
			continue
		}
		// 解析审批人（排除已停用账号）
		approverIDs := []string{}
		for _, uid := range node.ApproverIDs {
			if u, ok := userByID[uid]; ok && u.Status == 1 {
				approverIDs = append(approverIDs, uid)
			}
		}
		if node.ApproverType == "role" && node.ApproverRole != "" {
			approverIDs = nil
			for _, u := range users {
				if u.Status == 1 && (u.RoleID == node.ApproverRole || u.RoleName == node.ApproverRole) {
					approverIDs = append(approverIDs, u.ID)
				}
			}
		}
		// P2 maker-checker：存在其他候选审批人时排除申请人本人，避免自审自批
		// （仅当唯一审批人就是申请人时保留，防止节点无人可批）
		if len(approverIDs) > 1 && approval.ApplicantID != "" {
			filtered := make([]string, 0, len(approverIDs))
			for _, uid := range approverIDs {
				if uid != approval.ApplicantID {
					filtered = append(filtered, uid)
				}
			}
			approverIDs = filtered
		}
		if len(approverIDs) == 0 {
			// L2：条件命中的节点解析不到审批人——记录缺陷，流程整体失败，
			// 禁止静默跳过必经审批节点
			nodeErrs = append(nodeErrs, node.Name)
			continue
		}

		mode := node.Mode
		if mode == "" {
			mode = "all"
		}
		assignedApprovers := map[string]bool{}
		for i, uid := range approverIDs {
			approverID, approverName := uid, userByID[uid].Name
			nodeName := node.Name
			// 委托规则自动转派
			if node.AllowDelegate {
				if d := h.repo.FindActiveDelegateForUser(uid, flow.Code); d != nil && d.DelegateToID != uid && d.DelegateToID != approval.ApplicantID && userByID[d.DelegateToID].Status == 1 {
					approverID = d.DelegateToID
					approverName = userByID[d.DelegateToID].Name
					nodeName = nodeName + fmt.Sprintf("（%s 委托）", userByID[uid].Name)
				}
			}
			if assignedApprovers[approverID] {
				return false, fmt.Errorf("审批节点 %s 存在重复审批人或冲突委托，请调整流程/委托规则", node.Key)
			}
			assignedApprovers[approverID] = true
			status := "waiting"
			if firstNode {
				status = "pending"
				if mode == "sequential" && i > 0 {
					status = "waiting" // 顺序会签：前一个处理完才激活下一个
				}
			}
			var activatedAt *time.Time
			if status == "pending" { activatedAt = &now; approval.ActiveNodeKey, approval.ActiveSince = node.Key, &now }
			if err := h.repo.CreateApprovalStep(model.ApprovalStep{
				ApprovalID:   approval.ID,
				NodeKey:      node.Key,
				NodeName:     nodeName,
				ApproverID:   approverID,
				ApproverName: approverName,
				Status:       status,
				Sort:         sortIdx,
				ActivatedAt:  activatedAt,
			}); err != nil { return false, err }
			sortIdx++
			if !firstPendingSet && status == "pending" {
				approval.ApproverID = approverID
				approval.ApproverName = approverName
				firstPendingSet = true
			}
		}
		firstNode = false
	}

	if len(nodeErrs) > 0 {
		return false, fmt.Errorf("审批流「%s」节点 %v 无可用审批人，请检查流程定义或为对应角色配置人员", flow.Name, nodeErrs)
	}
	if sortIdx == 0 {
		// 流程匹配但所有节点均被条件排除：同样显式失败，防止审批悬空
		return false, fmt.Errorf("审批流「%s」无生效节点（全部被条件排除），请检查流程条件配置", flow.Name)
	}
	if !h.repo.UpdateApproval(approval.ID, map[string]interface{}{
		"flow_id": approval.FlowID, "flow_snapshot": approval.FlowSnapshot,
		"active_node_key": approval.ActiveNodeKey, "active_since": approval.ActiveSince,
		"timeout_stage": "", "timeout_notified": false,
	}) { return false, fmt.Errorf("保存审批运行态失败") }
	return true, h.repo.RefreshApprovalAssignees(approval.ID)
}

// approvalNodeMode 查询审批对应流程中某节点的签署模式，找不到时默认会签(all)
func (h *Handler) approvalNodeMode(approval *model.Approval, nodeKey string) string {
	flow := h.runtimeApprovalFlow(approval, h.repo.GetApprovalSteps(approval.ID))
	if flow != nil {
		for _, n := range flow.Nodes {
			if n.Key == nodeKey {
				if n.Mode == "" {
					return "all"
				}
				return n.Mode
			}
		}
	}
	return "all"
}

// executeApprovalBusinessAction 审批全部通过后执行业务动作（如推进商机阶段、报价转已审批）
func (h *Handler) executeApprovalBusinessAction(approval *model.Approval, user *model.User) {
	if approval.ResourceType == "quotation" {
		// #189/#200：报价审批通过 → 状态回写 approved（含 approved_at）
		h.repo.UpdateQuotationStatus(approval.ResourceID, "approved")
		h.repo.CreateActivity(model.Activity{
			ID: newSeqID("act"), UserID: user.ID,
			Type: "approve", Icon: "✓", Text: fmt.Sprintf("报价审批通过「%s」", approval.Title), Time: "刚刚",
		})
		return
	}
	if approval.ResourceType == "bid_project" && approval.Type == "bid_decision" {
		// #211：投标决策审批通过 → 状态推进至 preparing（开始标书编制）
		h.repo.AdvanceBidStatus(approval.ResourceID, "preparing")
		h.repo.CreateActivity(model.Activity{
			ID: newSeqID("act"), UserID: user.ID,
			Type: "approve", Icon: "✓", Text: fmt.Sprintf("投标决策审批通过「%s」", approval.Title), Time: "刚刚",
		})
		return
	}
	if approval.ResourceType == "contract" && approval.Type == "contract_sign" {
		// #293：合同签署审批通过 → pending → approved
		h.repo.UpdateContract(approval.ResourceID, map[string]interface{}{"status": "approved"})
		h.repo.CreateActivity(model.Activity{
			ID: newSeqID("act"), UserID: user.ID,
			Type: "approve", Icon: "✓", Text: fmt.Sprintf("合同签署审批通过「%s」", approval.Title), Time: "刚刚",
		})
		return
	}
	if approval.ResourceType == "order" && approval.Type == "order_confirm" {
		// #306：订单审批通过 → approved
		h.repo.UpdateOrder(approval.ResourceID, map[string]interface{}{"status": "approved"})
		h.repo.CreateActivity(model.Activity{
			ID: newSeqID("act"), UserID: user.ID,
			Type: "approve", Icon: "✓", Text: fmt.Sprintf("订单审批通过「%s」", approval.Title), Time: "刚刚",
		})
		return
	}
	if approval.ResourceType == "invoice" && approval.Type == "invoice_issue" {
		// #314/#509：开票审批通过 → approved，可开具
		h.repo.UpdateInvoice(approval.ResourceID, map[string]interface{}{"status": "approved"})
		h.repo.CreateActivity(model.Activity{
			ID: newSeqID("act"), UserID: user.ID,
			Type: "approve", Icon: "✓", Text: fmt.Sprintf("开票审批通过「%s」", approval.Title), Time: "刚刚",
		})
		return
	}
	if approval.ResourceType == "project" && approval.Type == "project_initiation" {
		// Sprint3 L5（#336/#341）：立项审批通过 → pending_initiation → initiated（正式立项）
		h.onProjectInitiationApproved(approval, user)
		return
	}
	if approval.ResourceType == "opportunity" && approval.Type == "opportunity_stage" {
		var payload struct {
			Stage       string `json:"stage"`
			CloseType   string `json:"closeType"`
			CloseReason string `json:"closeReason"`
		}
		if approval.Payload != "" {
			json.Unmarshal([]byte(approval.Payload), &payload)
		}
		if payload.Stage != "" {
			updates := map[string]interface{}{
				"close_approval_status": "approved",
			}
			if payload.CloseType != "" {
				updates["close_type"] = payload.CloseType
			}
			if payload.CloseReason != "" {
				updates["close_reason"] = payload.CloseReason
			}
			updates["closed_at"] = time.Now().Format("2006-01-02")
			h.repo.UpdateOpportunity(approval.ResourceID, updates)
			h.moveStageWithHistory(approval.ResourceID, payload.Stage, approval.ApplicantID, approval.ApplicantName)
			h.repo.CreateActivity(model.Activity{
				ID: newSeqID("act"), UserID: user.ID,
				Type: "update", Icon: "✓", Text: "审批通过并推进商机阶段", Time: "刚刚",
			})
		}
		return
	}
	if approval.ResourceType == "opportunity" && approval.Type == "opportunity_transfer" {
		var payload struct {
			OwnerID string `json:"ownerId"`
			Owner   string `json:"owner"`
		}
		if approval.Payload != "" {
			json.Unmarshal([]byte(approval.Payload), &payload)
		}
		if payload.OwnerID != "" {
			h.repo.UpdateOpportunity(approval.ResourceID, map[string]interface{}{
				"owner_id":                 payload.OwnerID,
				"owner":                    payload.Owner,
				"transfer_approval_status": "approved",
				"updated_at":               time.Now().Format(time.RFC3339),
			})
			if opp := h.repo.GetOpportunity(approval.ResourceID); opp != nil {
				h.notifyUser(payload.OwnerID, "opportunity", "P2",
					"商机已转交给您",
					fmt.Sprintf("商机「%s」负责人已转交给您，请及时跟进", opp.Name),
					fmt.Sprintf("/opportunities/%s", opp.ID), opp.ID, "opportunity")
			}
			h.repo.CreateActivity(model.Activity{
				ID: newSeqID("act"), UserID: user.ID,
				Type: "update", Icon: "✓", Text: fmt.Sprintf("审批通过：商机负责人转交至 %s", orDash(payload.Owner)), Time: "刚刚",
			})
		}
		return
	}
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "approve", Icon: "✓", Text: fmt.Sprintf("审批通过「%s」", approval.Title), Time: "刚刚",
	})
}

// advanceApprovalSteps 在某步骤被处理后推进整个审批：
// 任签节点一人通过即完成该节点；顺序节点激活下一个等待步骤；
// 任一拒绝则整体拒绝；全部通过则整体通过并执行业务动作。
func (h *Handler) advanceApprovalSteps(approval *model.Approval, acted *model.ApprovalStep, user *model.User) error {
	if acted.Status == "rejected" {
		return h.finishApproval(approval, "rejected", acted.Comment, user)
	}
	steps := h.repo.GetApprovalSteps(approval.ID)
	mode := h.approvalNodeMode(approval, acted.NodeKey)
	for _, s := range steps {
		if s.NodeKey != acted.NodeKey || s.ID == acted.ID { continue }
		if mode == "any" && (s.Status == "pending" || s.Status == "waiting") {
			if !h.repo.UpdateApprovalStep(s.ID, map[string]interface{}{"status": "skipped"}) { return repository.ErrApprovalConflict }
		} else if s.Status == "pending" {
			return h.repo.RefreshApprovalAssignees(approval.ID)
		} else if s.Status == "waiting" {
			if mode == "sequential" { return h.activateNextApprovalNode(approval, steps, acted.NodeKey) }
			return h.repo.RefreshApprovalAssignees(approval.ID)
		}
	}
	steps = h.repo.GetApprovalSteps(approval.ID)
	for _, s := range steps {
		if s.Status == "pending" { return h.repo.RefreshApprovalAssignees(approval.ID) }
	}
	for _, s := range steps {
		if s.Status == "waiting" { return h.activateNextApprovalNode(approval, steps, s.NodeKey) }
		if s.Status != "approved" && s.Status != "skipped" && s.Status != "delegated" { return fmt.Errorf("审批步骤状态异常") }
	}
	return h.finishApproval(approval, "approved", acted.Comment, user)
}

// GetApprovalFlows 获取审批流程列表
func (h *Handler) GetApprovalFlows(c *gin.Context) {
	resourceType := c.Query("resourceType")
	activeOnly := c.Query("activeOnly") == "true"
	response.OK(c, h.repo.GetApprovalFlows(resourceType, activeOnly))
}

func (h *Handler) GetApprovalFlow(c *gin.Context) {
	f := h.repo.GetApprovalFlow(c.Param("id"))
	if f == nil {
		response.NotFound(c, "审批流程不存在")
		return
	}
	response.OK(c, f)
}

func (h *Handler) CreateApprovalFlow(c *gin.Context) {
	var f model.ApprovalFlow
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if err := h.repo.CreateApprovalFlow(&f); err != nil {
		response.Fail(c, http.StatusConflict, "流程创建失败（编码可能重复）")
		return
	}
	response.Created(c, f)
}

func (h *Handler) UpdateApprovalFlow(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateApprovalFlow(id, updates) {
		response.NotFound(c, "审批流程不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteApprovalFlow(c *gin.Context) {
	if !h.repo.DeleteApprovalFlow(c.Param("id")) {
		response.NotFound(c, "审批流程不存在")
		return
	}
	response.OK(c, nil)
}

// GetApprovalSteps 获取审批的多级步骤
func (h *Handler) GetApprovalSteps(c *gin.Context) {
	response.OK(c, h.repo.GetApprovalSteps(c.Param("id")))
}

// GetApprovalDelegates 获取委托规则（L2：非管理员仅可查询本人委托，防止刺探他人审批委托关系）
func (h *Handler) GetApprovalDelegates(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	delegatorID := c.Query("delegatorId")
	if !user.IsAdmin || delegatorID == "" {
		delegatorID = user.ID
	}
	activeOnly := c.Query("activeOnly") == "true"
	response.OK(c, h.repo.GetApprovalDelegates(delegatorID, activeOnly))
}

func (h *Handler) CreateApprovalDelegate(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var d model.ApprovalDelegate
	if err := c.ShouldBindJSON(&d); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if d.DelegateToID == "" {
		response.Fail(c, http.StatusBadRequest, "受托人不能为空")
		return
	}
	// L2：委托人强制绑定当前用户，禁止伪造他人委托劫持其未来审批节点
	d.DelegatorID = user.ID
	d.DelegatorName = user.Name
	if d.DelegateToName == "" {
		if u := h.repo.GetUserByID(d.DelegateToID); u != nil {
			d.DelegateToName = u.Name
		}
	}
	if err := h.repo.CreateApprovalDelegate(&d); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建委托规则失败")
		return
	}
	response.Created(c, d)
}

// checkDelegateOwnership L2：委托规则仅委托人本人或管理员可修改/删除
func (h *Handler) checkDelegateOwnership(c *gin.Context, id string) (*model.ApprovalDelegate, bool) {
	d := h.repo.GetApprovalDelegateByID(id)
	if d == nil {
		response.NotFound(c, "委托规则不存在")
		return nil, false
	}
	user := c.MustGet("user").(*model.User)
	if d.DelegatorID != user.ID && !user.IsAdmin {
		response.Fail(c, http.StatusForbidden, "仅委托人本人或管理员可操作该委托规则")
		return nil, false
	}
	return d, true
}

func (h *Handler) UpdateApprovalDelegate(c *gin.Context) {
	id := c.Param("id")
	if _, ok := h.checkDelegateOwnership(c, id); !ok {
		return
	}
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	// 委托人身份不可变更
	delete(updates, "delegator_id")
	delete(updates, "delegator_name")
	delete(updates, "delegatorId")
	delete(updates, "delegatorName")
	if !h.repo.UpdateApprovalDelegate(id, updates) {
		response.NotFound(c, "委托规则不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteApprovalDelegate(c *gin.Context) {
	if _, ok := h.checkDelegateOwnership(c, c.Param("id")); !ok {
		return
	}
	if !h.repo.DeleteApprovalDelegate(c.Param("id")) {
		response.NotFound(c, "委托规则不存在")
		return
	}
	response.OK(c, nil)
}

// DelegateApproval 将当前用户待处理的审批（步骤）委托给其他人
func (h *Handler) DelegateApproval(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		DelegateToID   string `json:"delegateToId" binding:"required"`
		DelegateToName string `json:"delegateToName"`
		Comment        string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}

	user := c.MustGet("user").(*model.User)
	h.delegateApprovalRuntime(c, id, req.DelegateToID, req.Comment, user)
}

// ActApprovalStep 多级审批操作（对某个步骤进行批准/拒绝）
func (h *Handler) ActApprovalStep(c *gin.Context) {
	approvalID := c.Param("id")
	stepID := c.Param("stepId")
	var req struct {
		Action  string `json:"action" binding:"required"` // approve / reject
		Comment string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if req.Action != "approve" && req.Action != "reject" {
		response.Fail(c, http.StatusBadRequest, "操作类型无效")
		return
	}

	user := c.MustGet("user").(*model.User)
	approval := h.repo.GetApprovalByID(approvalID)
	if approval == nil {
		response.NotFound(c, "审批项不存在")
		return
	}
	if approval.Status != "pending" {
		response.Fail(c, http.StatusBadRequest, "该审批已处理")
		return
	}
	// P2 maker-checker：申请人不得批准本人提交的审批（驳回/撤回不受限）
	if req.Action == "approve" && h.isSelfApproval(approval, user) {
		response.Fail(c, http.StatusForbidden, "禁止自审自批：申请人不能批准本人提交的审批")
		return
	}

	var step *model.ApprovalStep
	for _, s := range h.repo.GetApprovalSteps(approvalID) {
		if s.ID == stepID {
			step = &s
			break
		}
	}
	if step == nil {
		response.NotFound(c, "审批步骤不存在")
		return
	}
	if step.Status != "pending" {
		response.Fail(c, http.StatusBadRequest, "该步骤已处理或未激活")
		return
	}
	if step.ApproverID != user.ID && !user.IsAdmin {
		response.Fail(c, http.StatusForbidden, "该步骤不由您审批")
		return
	}

	h.actStepInternal(c, approval, step, req.Action, req.Comment, user)
}

// actStepInternal 执行步骤动作并推进审批流
func (h *Handler) actStepInternal(c *gin.Context, approval *model.Approval, step *model.ApprovalStep, action, comment string, user *model.User) {
	status := "approved"
	if action == "reject" {
		status = "rejected"
	}
	err := h.withApprovalLock(approval.ID, func(tx *Handler, fresh *model.Approval) error {
		var current *model.ApprovalStep
		for _, s := range tx.repo.GetApprovalSteps(approval.ID) {
			if s.ID == step.ID { copy := s; current = &copy; break }
		}
		if current == nil || current.Status != "pending" || (current.ApproverID != user.ID && !user.IsAdmin) { return repository.ErrApprovalConflict }
		if action == "approve" && tx.isSelfApproval(fresh, user) { return repository.ErrApprovalConflict }
		if !tx.repo.ClaimApprovalStep(current.ID, map[string]interface{}{
			"status": status, "action": action, "comment": comment, "acted_at": time.Now().Format(time.RFC3339),
		}) { return repository.ErrApprovalConflict }
		current.Status, current.Comment = status, comment
		return tx.advanceApprovalSteps(fresh, current, user)
	})
	if err != nil {
		log.Printf("[Approval] action %s/%s: %v", approval.ID, step.ID, err)
		response.Fail(c, http.StatusConflict, "审批处理失败，未提交，请刷新后重试")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// 数据洞察增强 (Insights Enhancement)
// ═══════════════════════════════════════════

// GetChannelROI 渠道 ROI 分析（线索 → 商机 → 赢单）
func (h *Handler) GetChannelROI(c *gin.Context) {
	leads := h.repo.GetLeads(repository.AllScope())
	opps := h.repo.GetOpportunities(h.dataScope(c))

	type channelStat struct {
		leadCount   int
		oppCount    int
		wonCount    int
		wonAmount   float64
		totalAmount float64
	}
	channels := map[string]*channelStat{}

	// 按线索一级来源统计
	for _, l := range leads {
		src := l.SourcePrimary
		if src == "" {
			src = "unknown"
		}
		if _, ok := channels[src]; !ok {
			channels[src] = &channelStat{}
		}
		channels[src].leadCount++
	}

	// 按商机来源统计（关联线索的转化）
	for _, o := range opps {
		src := o.SourceChannel
		if src == "" {
			src = "unknown"
		}
		if _, ok := channels[src]; !ok {
			channels[src] = &channelStat{}
		}
		channels[src].oppCount++
		channels[src].totalAmount += o.Amount
		if o.Stage == "closed_won" {
			channels[src].wonCount++
			channels[src].wonAmount += o.Amount
		}
	}

	type roiRow struct {
		Channel        string  `json:"channel"`
		LeadCount      int     `json:"leadCount"`
		OppCount       int     `json:"oppCount"`
		WonCount       int     `json:"wonCount"`
		ConversionRate float64 `json:"conversionRate"` // lead->opp
		WinRate        float64 `json:"winRate"`        // opp->won
		TotalAmount    float64 `json:"totalAmount"`
		WonAmount      float64 `json:"wonAmount"`
		ROI            float64 `json:"roi"` // wonAmount / leadCount (平均每条线索产出)
	}

	var list []roiRow
	for ch, s := range channels {
		r := roiRow{
			Channel:     ch,
			LeadCount:   s.leadCount,
			OppCount:    s.oppCount,
			WonCount:    s.wonCount,
			TotalAmount: s.totalAmount,
			WonAmount:   s.wonAmount,
		}
		if s.leadCount > 0 {
			r.ConversionRate = float64(s.oppCount) / float64(s.leadCount) * 100
			r.ROI = float64(s.wonAmount) / float64(s.leadCount)
		}
		if s.oppCount > 0 {
			r.WinRate = float64(s.wonCount) / float64(s.oppCount) * 100
		}
		list = append(list, r)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].WonAmount > list[j].WonAmount })

	response.OK(c, gin.H{
		"channels":   list,
		"totalLeads": len(leads),
		"totalOpps":  len(opps),
	})
}

// GetPresalesEfficiency 售前效率分析
func (h *Handler) GetPresalesEfficiency(c *gin.Context) {
	opps := h.repo.GetOpportunities(h.dataScope(c))

	// 统计售前任务
	type taskStat struct {
		TotalTasks      int
		CompletedTasks  int
		PendingTasks    int
		TotalHours      float64
		AvgResponseHrs  float64
		TasksByType     map[string]int
		TasksByAssignee map[string]int
	}
	stat := taskStat{
		TasksByType:     map[string]int{},
		TasksByAssignee: map[string]int{},
	}

	// P2：批量查询替代逐商机循环（原 2N+1 次 DB 往返 → 2 次）
	oppIDs := make([]string, 0, len(opps))
	for _, o := range opps {
		oppIDs = append(oppIDs, o.ID)
	}
	for _, t := range h.repo.GetPresalesTasksByOppIDs(oppIDs) {
		stat.TotalTasks++
		if t.Status == "completed" {
			stat.CompletedTasks++
		} else if t.Status == "pending" || t.Status == "in_progress" {
			stat.PendingTasks++
		}
		stat.TasksByType[t.TaskType]++
		if t.AssigneeName != "" {
			stat.TasksByAssignee[t.AssigneeName]++
		}
	}
	for _, wh := range h.repo.GetPresalesWorkHoursByOppIDs(oppIDs) {
		stat.TotalHours += wh.Hours
	}

	completionRate := 0.0
	if stat.TotalTasks > 0 {
		completionRate = float64(stat.CompletedTasks) / float64(stat.TotalTasks) * 100
	}

	// 按类型的分布
	type kv struct {
		Key   string `json:"key"`
		Value int    `json:"value"`
	}
	var typeList []kv
	for k, v := range stat.TasksByType {
		typeList = append(typeList, kv{k, v})
	}
	sort.Slice(typeList, func(i, j int) bool { return typeList[i].Value > typeList[j].Value })

	var assigneeList []kv
	for k, v := range stat.TasksByAssignee {
		assigneeList = append(assigneeList, kv{k, v})
	}
	sort.Slice(assigneeList, func(i, j int) bool { return assigneeList[i].Value > assigneeList[j].Value })
	if len(assigneeList) > 10 {
		assigneeList = assigneeList[:10]
	}

	response.OK(c, gin.H{
		"totalTasks":      stat.TotalTasks,
		"completedTasks":  stat.CompletedTasks,
		"pendingTasks":    stat.PendingTasks,
		"completionRate":  completionRate,
		"totalHours":      stat.TotalHours,
		"avgHoursPerTask": safeDiv(stat.TotalHours, float64(stat.TotalTasks)),
		"tasksByType":     typeList,
		"tasksByAssignee": assigneeList,
	})
}

// ═══════════════════════════════════════════
// Sprint12 AI Agent3：B4 — AI 合同变更影响分析
// ═══════════════════════════════════════════

// AIImpactAnalysis AI 合同变更影响分析（POST /contracts/:id/impact-analysis）
func (h *Handler) AIImpactAnalysis(c *gin.Context) {
	contractID := c.Param("id")
	cont := h.repo.GetContract(contractID)
	if cont == nil {
		response.NotFound(c, "合同不存在")
		return
	}
	user := c.MustGet("user").(*model.User)

	// L1 规则版：级联影响清单
	impacts := ruleBasedImpactAnalysis(contractID, h.repo)

	// L2 AI
	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err == nil {
		orderCount := 0
		if ids, ok := impacts["orders"].([]string); ok {
			orderCount = len(ids)
		}
		userPrompt := fmt.Sprintf("合同编号：%s\n合同金额：%.0f\n关联订单：%d个\n未付款计划：%v个\n请分析变更影响范围和风险。",
			cont.Code, cont.Amount, orderCount, impacts["unpaidPlanCount"])
		systemPrompt := "你是资深合同管理专家，分析合同变更的级联影响和风险。"
		if out, aiErr := aiSvc.Chat("impact_analysis", "AI影响分析", systemPrompt, userPrompt, contractID, "contract", user.ID); aiErr == nil && out != "" {
			impacts["aiAnalysis"] = out
			impacts["generatedBy"] = "ai"
		}
	}

	response.OK(c, impacts)
}
