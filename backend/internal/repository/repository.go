package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"ltcmate/internal/auth"
	"ltcmate/internal/crypto"
	"ltcmate/internal/model"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Repository holds GORM-based data access methods
type Repository struct {
	db *gorm.DB
}

// DB 返回底层的 gorm.DB 实例，用于需要直接访问数据库的场景
func (r *Repository) DB() *gorm.DB {
	return r.db
}

// WithTx 返回绑定到给定事务连接的仓储，用于把多个仓储写操作纳入同一事务。
func (r *Repository) WithTx(tx *gorm.DB) *Repository {
	return &Repository{db: tx}
}

// Transaction 在单个数据库事务内执行 fn：fn 收到绑定事务的仓储，
// 其内部所有写操作共享同一事务，任一错误触发整体回滚。
func (r *Repository) Transaction(fn func(txRepo *Repository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(r.WithTx(tx))
	})
}

// EncryptField encrypts a string field using AES-GCM
func (r *Repository) EncryptField(s string) string {
	return crypto.Encrypt(s)
}

// DecryptField decrypts a string field using AES-GCM
func (r *Repository) DecryptField(s string) string {
	return crypto.Decrypt(s)
}

// NewRepository creates a repository and optionally seeds the database
func NewRepository(db *gorm.DB) *Repository {
	r := &Repository{db: db}
	if r.shouldLoadSQL() {
		r.loadSQLFiles()
	} else {
		if r.shouldAutoMigrate() {
			r.autoMigrate()
		} else {
			log.Println("[DB] Auto-migrate skipped（已有表结构，schema 由 sql/ 脚本维护；AUTOMIGRATE=1 可强制执行）")
		}
	}
	r.ensureAuthSchema()
	r.ensureLateSchema()
	r.seedIfEmpty()
	r.ensureRolesAndUserRoles()
	r.ensureDepartments()
	r.ensurePermissions()
	r.ensureFieldPolicies()
	r.ensureMASetup()
	r.ensureMessageChannels()
	r.ensureQuotationApprovalFlows()
	r.ensureBidContractApprovalFlows()
	return r
}

// ensureAuthSchema 显式补齐登录安全相关列（设计文档 §3.3）。
// SQL 建表的约束名与 GORM 期望不符导致 AutoMigrate 无法为 users 表加列，
// 此处用原生 DDL 幂等补齐。
func (r *Repository) ensureAuthSchema() {
	stmts := []string{
		"ALTER TABLE users ADD COLUMN IF NOT EXISTS totp_secret VARCHAR(200)",
		"ALTER TABLE users ADD COLUMN IF NOT EXISTS totp_enabled BOOLEAN DEFAULT FALSE",
		"ALTER TABLE users ADD COLUMN IF NOT EXISTS must_change_password BOOLEAN DEFAULT FALSE",
		"ALTER TABLE users ADD COLUMN IF NOT EXISTS login_fail_count INTEGER DEFAULT 0",
		"ALTER TABLE users ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ",
		"ALTER TABLE users ADD COLUMN IF NOT EXISTS dept_id VARCHAR(64)",
		"CREATE INDEX IF NOT EXISTS idx_users_dept_id ON users(dept_id)",
	}
	for _, stmt := range stmts {
		if err := r.db.Exec(stmt).Error; err != nil {
			log.Printf("[AUTH] ensure schema failed: %v", err)
		}
	}
}

// ensureLateSchema 幂等补齐后续迭代新增的列（同 ensureAuthSchema 的原因：
// SQL 建表约束名与 GORM 期望不符，AutoMigrate 无法对 sql/ 脚本建出的表加列）。
// 新库由 00_schema.sql 直接建出这些列，此处仅兜底旧库。
func (r *Repository) ensureLateSchema() {
	stmts := []string{
		// quotations：#194 谈判字段 + #184/#193 到期提醒
		"ALTER TABLE quotations ADD COLUMN IF NOT EXISTS floor_amount DECIMAL(12,2)",
		"ALTER TABLE quotations ADD COLUMN IF NOT EXISTS target_amount DECIMAL(12,2)",
		"ALTER TABLE quotations ADD COLUMN IF NOT EXISTS nego_strategy TEXT",
		"ALTER TABLE quotations ADD COLUMN IF NOT EXISTS expiry_notified BOOLEAN DEFAULT FALSE",
		"ALTER TABLE quotations ADD COLUMN IF NOT EXISTS followup_notified BOOLEAN DEFAULT FALSE",
		// support_tickets：SLA 响应/预警/违约闭环
		"ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS sla_response_due_at VARCHAR(32)",
		"ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS first_response_at VARCHAR(32)",
		"ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS sla_warn_stage VARCHAR(8)",
		"ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS response_warn_stage VARCHAR(8)",
		"ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS sla_breached BOOLEAN DEFAULT FALSE",
		"ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS complaint_level VARCHAR(16)",
		"ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS reopen_count INTEGER NOT NULL DEFAULT 0",
		"ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS verified_at VARCHAR(32)",
		// renewal_opportunities：合同关联
		"ALTER TABLE renewal_opportunities ADD COLUMN IF NOT EXISTS contract_id VARCHAR(64)",
		"CREATE INDEX IF NOT EXISTS idx_renewal_opps_contract_id ON renewal_opportunities(contract_id)",
		// projects：#4 订单关联与交付范围 + 模板实例化溯源
		"ALTER TABLE projects ADD COLUMN IF NOT EXISTS order_id VARCHAR(64)",
		"ALTER TABLE projects ADD COLUMN IF NOT EXISTS delivery_scope TEXT",
		"ALTER TABLE projects ADD COLUMN IF NOT EXISTS template_id VARCHAR(64)",
		"CREATE INDEX IF NOT EXISTS idx_projects_order ON projects(order_id)",
		// project_milestones：改期基线（偏差比对）
		"ALTER TABLE project_milestones ADD COLUMN IF NOT EXISTS baseline_date DATE",
		// weekly_reports：成本快照 + 上期计划（承诺核对）
		"ALTER TABLE weekly_reports ADD COLUMN IF NOT EXISTS cost_to_date NUMERIC(14,2) DEFAULT 0",
		"ALTER TABLE weekly_reports ADD COLUMN IF NOT EXISTS last_week_plan TEXT",
		// monthly_reports：EVM 指数 + 成本快照
		"ALTER TABLE monthly_reports ADD COLUMN IF NOT EXISTS cpi NUMERIC(6,3) DEFAULT 0",
		"ALTER TABLE monthly_reports ADD COLUMN IF NOT EXISTS spi NUMERIC(6,3) DEFAULT 0",
		"ALTER TABLE monthly_reports ADD COLUMN IF NOT EXISTS cost_to_date NUMERIC(14,2) DEFAULT 0",
		// work_reports：四角色日报/周报（新表兜底，新库由 29_work_reports.sql 建）
		`CREATE TABLE IF NOT EXISTS work_reports (
			id varchar(64) PRIMARY KEY,
			report_type varchar(8) NOT NULL,
			role_type varchar(16) NOT NULL,
			author_id varchar(64),
			author_name varchar(128),
			report_date varchar(16) NOT NULL,
			customer_id varchar(64), customer_name varchar(256),
			opportunity_id varchar(64), opportunity_name varchar(256),
			project_id varchar(64), project_name varchar(256),
			ticket_id varchar(64), ticket_number varchar(64),
			done text NOT NULL, plan text, issues text,
			hours decimal(5,1),
			status varchar(16) DEFAULT 'draft',
			created_at varchar(32), updated_at varchar(32)
		)`,
		"CREATE INDEX IF NOT EXISTS idx_work_reports_type_date ON work_reports(report_type, report_date)",
		"CREATE INDEX IF NOT EXISTS idx_work_reports_role ON work_reports(role_type)",
		"CREATE INDEX IF NOT EXISTS idx_work_reports_project ON work_reports(project_id)",
		"CREATE INDEX IF NOT EXISTS idx_work_reports_opp ON work_reports(opportunity_id)",
	}
	for _, stmt := range stmts {
		if err := r.db.Exec(stmt).Error; err != nil {
			log.Printf("[DB] ensure late schema failed: %v", err)
		}
	}
}

// ensureMessageChannels 幂等预置默认消息渠道（log 模拟网关）：
// 新环境 message_channels 为空会导致所有消息发送失败（ErrChannelDisabled），
// 此处按 channel 唯一键只增不改，生产可通过渠道管理接口切换真实供应商。
func (r *Repository) ensureMessageChannels() {
	now := time.Now().Format("2006-01-02 15:04")
	defaults := []model.MessageChannel{
		{ID: "chan-email", Channel: "email", Provider: "log", Enabled: true, Remark: "默认邮件渠道（log 模拟）", CreatedAt: now, UpdatedAt: now},
		{ID: "chan-sms", Channel: "sms", Provider: "log", Enabled: true, Remark: "默认短信渠道（log 模拟）", CreatedAt: now, UpdatedAt: now},
		{ID: "chan-wechat", Channel: "wechat", Provider: "log", Enabled: true, Remark: "默认企业微信渠道（log 模拟）", CreatedAt: now, UpdatedAt: now},
	}
	for _, ch := range defaults {
		var count int64
		r.db.Model(&model.MessageChannel{}).Where("channel = ?", ch.Channel).Count(&count)
		if count > 0 {
			continue
		}
		if err := r.db.Create(&ch).Error; err != nil {
			log.Printf("[MSG] seed channel %s failed: %v", ch.Channel, err)
		}
	}
}

// shouldAutoMigrate 决定是否在启动时执行 GORM AutoMigrate。
// AUTOMIGRATE=1 强制执行；AUTOMIGRATE=0 强制跳过；
// 默认：库中已有表时跳过（本项目 DDL-first，schema 由 sql/ 脚本维护，
// 远程库全量 AutoMigrate 需数分钟，会拖慢每次重启），空库（全新部署）仍执行以引导建表。
func (r *Repository) shouldAutoMigrate() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("AUTOMIGRATE"))) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	}
	var tables int64
	if err := r.db.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'").Scan(&tables).Error; err != nil {
		log.Printf("[DB] table probe failed, fallback to auto-migrate: %v", err)
		return true
	}
	return tables == 0
}

func (r *Repository) autoMigrate() {
	models := []interface{}{
		&model.User{}, &model.Role{}, &model.Menu{}, &model.UserRole{},
		&model.Department{}, &model.RoleDataDomain{},
		&model.Permission{}, &model.RolePermission{}, &model.FieldPolicy{},
		&model.Lead{}, &model.Customer{}, &model.Opportunity{}, &model.Contract{},
		// P2 JSONB 关系化：客户联系人/跟进关系表
		&model.CustomerContact{}, &model.CustomerFollowUpRecord{},
		&model.Todo{}, &model.Activity{}, &model.Approval{},
		&model.AuditLog{}, &model.VisitRecord{},
		// Phase A: LTC pipeline extensions
		&model.BANTAssessment{}, &model.OpportunityScore{}, &model.OpportunityCompetitor{},
		&model.OpportunityCollaboration{}, &model.OpportunityStageHistory{}, &model.OpportunityCloseRecord{},
		&model.OpportunityFollowUp{}, &model.OpportunityResource{},
		&model.Requirement{}, &model.PresalesTask{}, &model.PresalesWorkHour{},
		&model.Quotation{}, &model.QuotationItem{}, &model.QuotationVersion{},
		&model.CostEstimation{}, &model.NegotiationRecord{}, &model.OpportunityPrediction{},
		// Phase 1: Bidding
		&model.BidProject{}, &model.BidDocument{}, &model.BidReview{},
		&model.BidGuarantee{}, &model.BidCompetitor{}, &model.BidOpeningRecord{},
		// Phase 2: Contract Enhancement
		&model.ContractTemplate{}, &model.ContractClause{}, &model.ContractReview{},
		&model.ContractChange{}, &model.ContractObligation{}, &model.ContractPaymentPlan{},
		// Phase 3: Order & Collection
		&model.Order{}, &model.OrderItem{}, &model.Invoice{},
		&model.PaymentRecord{}, &model.AccountsReceivable{},
		// 增量3: 订单回款闭环（阶段9）
		&model.DunningRecord{}, &model.ReconciliationStatement{},
		&model.BadDebt{}, &model.CustomerInvoiceProfile{},
		&model.BadDebtProvision{}, &model.ShippingItem{},
		// Phase 4: Project Delivery
		&model.Project{}, &model.ProjectMember{}, &model.ProjectMilestone{},
		&model.ProjectTask{}, &model.ProjectDeliverable{}, &model.ProjectRisk{},
		&model.ProjectIssue{}, &model.ProjectChange{}, &model.ProjectDocument{},
		&model.ProjectAcceptance{}, &model.TestCase{}, &model.Bug{},
		&model.DeploymentRecord{}, &model.TrainingRecord{},
		// Phase 5: After-sales & Customer Success
		&model.SupportTicket{}, &model.SLAConfig{}, &model.ChangeRequest{},
		&model.CustomerSatisfactionSurvey{}, &model.KnowledgeBaseArticle{},
		&model.OperationLog{}, &model.IncidentReport{},
		// Phase 6: Renewal & Expansion
		&model.RenewalOpportunity{}, &model.UpsellOpportunity{},
		&model.CrossSellOpportunity{}, &model.CustomerExpansionRecord{},
		&model.WalletShareAnalysis{},
		// 贯穿性管理实践
		&model.WeeklyReport{}, &model.MonthlyReport{}, &model.WorkReport{},
		&model.Meeting{}, &model.ActionItem{}, &model.CommunicationPlan{}, &model.CommunicationRecord{},
		// 批C: 成本+质量（CostBudget 与表均已下线；CostEntry 保留供 GetEVM 计算）
		&model.CostEntry{},
		&model.StageGateCheck{}, &model.QualityMetric{},
		// 批D: CCB变更增强
		&model.ChangeImpactAnalysis{}, &model.CCBApprovalRecord{}, &model.ChangeImplementationTask{},
		// 批E: 模板
		&model.DocumentTemplate{},
		// 批F: 知识库增强
		&model.CaseStudy{}, &model.LessonsLearned{},
		// 产品/服务目录
		&model.Product{},
		// P1: AI能力基础层
		&model.AIProvider{}, &model.AITask{},
		// P2: 项目管理增强
		&model.ProjectWBS{}, &model.TaskDependency{}, &model.ProjectInitiation{},
		// P3: 通知消息系统
		&model.Notification{}, &model.NotificationTemplate{}, &model.NotificationRule{},
		&model.NotificationPreference{},
		// P4: 销售目标绩效
		&model.SalesTarget{}, &model.SalesPerformance{},
		// 商机收入预测与评审会
		&model.OpportunityReview{}, &model.RevenueForecast{},
		// 客户拜访计划
		&model.VisitPlan{},
		// 客户关怀
		&model.CustomerCare{},
		// 审批工作流引擎
		&model.ApprovalFlow{}, &model.ApprovalStep{}, &model.ApprovalDelegate{},
		// MVP v2 闭环：合同规则版审查（L1）
		&model.ContractRuleReview{},
		// 增量4 获客线：营销自动化（WBS 模块2）
		&model.Campaign{}, &model.CampaignRegistration{},
		&model.LeadScoreRule{}, &model.LeadAssignRule{}, &model.MAConfig{},
		&model.LeadBehavior{}, &model.LeadScoreHistory{},
		&model.NurtureFlow{}, &model.NurtureExecution{}, &model.LeadHandoff{},
		// 阶段三/四补强：客户开发 + 商机建立 16 项缺口
		&model.CustomerTeamMember{}, &model.CustomerSegment{},
		&model.ActionTask{}, &model.Partner{}, &model.PartnerCommission{},
		&model.NumberSequence{},
		// 阶段五/六补强：售前支持 + 报价方案缺口
		&model.PresalesResearchTask{}, &model.PresalesResearchRecord{},
		&model.Solution{}, &model.Demo{},
		&model.POCProject{}, &model.POCIssue{},
		&model.TechExchange{}, &model.TechQuestion{},
		// 阶段七/八补强：招投标 + 合同签约缺口
		&model.BidTask{}, &model.BidQuestion{}, &model.BidResponseItem{},
		&model.ContractNegotiation{}, &model.ContractSeal{},
		&model.BidProject{}, // Sprint2 L1：contract_id 回写列同步（2026-08-07）
		// 增量5 留存闭环：服务报告/改进计划/挽留计划/续约记录
		&model.ServiceReport{}, &model.ServiceImprovementPlan{},
		&model.RetentionPlan{}, &model.RenewalRecord{},
		// 增量6 获客闭环：消息网关/送达/A-B测试/赢回计划
		&model.MessageChannel{}, &model.MessageDelivery{},
		&model.ABTest{}, &model.WinbackPlan{},
		// 阶段1 深化：转介绍/伙伴推荐奖励（#8/#7）
		&model.ReferralReward{},
		// 阶段1 深化：名录管理（#9/#14）
		&model.ResourceDirectory{}, &model.DirectoryEntry{},
		// 阶段1 剩余缺口：外呼/EDM/内容营销/竞品库/关键词/落地页/社媒/招投标监控
		&model.OutboundTask{}, &model.OutboundScript{}, &model.CallRecord{},
		&model.EmailTemplate{}, &model.EdmCampaign{}, &model.EdmOpenLog{}, &model.Unsubscribe{},
		&model.ContentAsset{}, &model.ContentDownload{},
		&model.Competitor{}, &model.CompetitorCustomer{}, &model.CompetitorReach{},
		&model.SeoKeyword{}, &model.LandingPage{}, &model.LandingSubmission{},
		&model.SocialPost{}, &model.BidSource{}, &model.BidMonitorResult{},
		// 阶段2 补强：培育内容库（#34）
		&model.NurtureContent{},
		// 阶段3 补强：附件/自动化规则/联系人日志/竞品情报/行业树/标签/互访/邀请
		&model.Attachment{}, &model.AutomationRule{}, &model.AutomationRuleLog{},
		&model.ContactChangeLog{}, &model.CompetitorIntel{}, &model.IndustryNode{},
		&model.Tag{}, &model.ExecutiveVisit{}, &model.EventInvitation{},
		// 阶段7 补强：业绩库/人员简历库/联合体/纪律/合规
		&model.PerformanceRecord{}, &model.BidPerformanceRef{},
		&model.PersonnelProfile{}, &model.BidPersonnelAssignment{},
		&model.BidConsortium{},
		&model.BidDisciplineRecord{}, &model.BidComplianceChecklist{},
		&model.Qualification{},
		// Sprint9：投标评分系统
		&model.BidScoringCriteria{}, &model.BidScore{},
		// Sprint9：合同变更审批流（#61）
		&model.ContractAmendment{},
		// 阶段10 剩余：需求管理/测试增强/部署深化/结项/工时/采购
		&model.ProjectRequirement{}, &model.ProjectRequirementReview{},
		&model.ProjectRequirementBaseline{}, &model.ProjectRequirementTraceLink{},
		&model.TestPlan{}, &model.TestEnvironment{}, &model.TestReport{},
		&model.DeployChecklist{}, &model.RollbackPlan{},
		&model.ProjectClosure{},
		&model.Procurement{},
		// 阶段10 增量6：项目空间/交付物移交
		&model.ProjectSpace{}, &model.DeliverableTransfer{}, &model.DeliverableTransferItem{},
		// PL2 项目全周期第二期：阶段门/整改行动项/基线/健康度/验收条件
		&model.ProjectStageGate{}, &model.GateCondition{},
		&model.ProjectBaseline{}, &model.ProjectHealthSnapshot{},
		&model.AcceptanceCondition{},
		// PL2 项目模板体系：模板/模板里程碑/模板任务/模板风险检查项（#115）
		&model.ProjectTemplate{}, &model.TemplateMilestone{},
		&model.TemplateTask{}, &model.TemplateRiskCheck{},
		// 阶段11 售后客户成功：运维交接/应急预案
		&model.OpsHandover{}, &model.OpsHandoverItem{}, &model.OpsEmergencyPlan{},
	}
	for _, m := range models {
		if err := r.db.AutoMigrate(m); err != nil {
			log.Printf("[DB] Migration warning for %T: %v", m, err)
		}
	}
	log.Println("[DB] Auto-migration completed")
}

func (r *Repository) seedIfEmpty() {
	var count int64
	r.db.Model(&model.User{}).Count(&count)
	if count > 0 {
		log.Printf("[DB] Database already has %d users, skipping seed", count)
		return
	}
	// P0-4 凭据治理：空库种子仅限显式 DEMO_MODE=1（含弱口令演示账号，生产不得自动种入）
	if os.Getenv("DEMO_MODE") != "1" {
		log.Println("[DB] users 表为空且未开启 DEMO_MODE=1，跳过演示种子数据；如需演示账号请设置 DEMO_MODE=1 重启")
		return
	}
	log.Println("[DB] Seeding initial data (DEMO_MODE)...")
	r.seed()
	log.Println("[DB] Seed completed")
}

func (r *Repository) seed() {
	now := time.Now()

	// ── Menus ────────────────────────────────
	menus := []model.Menu{
		{ID: "menu-workbench", Name: "工作台", Path: "/workbench", Icon: "◈", Sort: 1, Type: "menu", PermKey: "workbench:view", Visible: true},
		{ID: "menu-leads", Name: "线索管理", Path: "/leads", Icon: "◎", Sort: 2, Type: "menu", PermKey: "lead:view", Visible: true},
		{ID: "menu-leads-edit", Name: "线索编辑", Path: "", Icon: "", ParentID: "menu-leads", Sort: 2, Type: "button", PermKey: "lead:edit", Visible: false},
		{ID: "menu-leads-detail", Name: "线索详情", Path: "/leads/:id", Icon: "", ParentID: "menu-leads", Sort: 1, Type: "menu", PermKey: "lead:view", Visible: false},
		{ID: "menu-customer", Name: "客户管理", Path: "/customers", Icon: "◉", Sort: 3, Type: "menu", PermKey: "customer:view", Visible: true},
		{ID: "menu-customer-edit", Name: "客户编辑", Path: "", Icon: "", ParentID: "menu-customer", Sort: 2, Type: "button", PermKey: "customer:edit", Visible: false},
		{ID: "menu-customer-detail", Name: "客户详情", Path: "/customers/:id", Icon: "", ParentID: "menu-customer", Sort: 1, Type: "menu", PermKey: "customer:view", Visible: false},
		{ID: "menu-opportunity", Name: "商机管理", Path: "/opportunities", Icon: "◇", Sort: 4, Type: "menu", PermKey: "opportunity:view", Visible: true},
		{ID: "menu-opportunity-edit", Name: "商机编辑", Path: "", Icon: "", ParentID: "menu-opportunity", Sort: 2, Type: "button", PermKey: "opportunity:edit", Visible: false},
		{ID: "menu-presales", Name: "售前支持", Path: "/presales", Icon: "◆", Sort: 5, Type: "menu", PermKey: "opportunity:view", Visible: true},
		{ID: "menu-quotation", Name: "报价管理", Path: "/quotations", Icon: "¥", Sort: 6, Type: "menu", PermKey: "opportunity:view", Visible: true},
		{ID: "menu-approvals", Name: "审批管理", Path: "/approvals", Icon: "✓", Sort: 7, Type: "menu", PermKey: "workbench:view", Visible: true},
		{ID: "menu-bid", Name: "招投标管理", Path: "/bids", Icon: "⚖", Sort: 8, Type: "menu", PermKey: "bidding:view", Visible: true},
		{ID: "menu-bid-detail", Name: "投标详情", Path: "/bids/:id", Icon: "", ParentID: "menu-bid", Sort: 1, Type: "menu", PermKey: "bidding:view", Visible: false},
		{ID: "menu-contract", Name: "合同管理", Path: "/contracts", Icon: "▤", Sort: 9, Type: "menu", PermKey: "contract:view", Visible: true},
		{ID: "menu-contract-edit", Name: "合同编辑", Path: "", Icon: "", ParentID: "menu-contract", Sort: 2, Type: "button", PermKey: "contract:edit", Visible: false},
		{ID: "menu-contract-detail", Name: "合同详情", Path: "/contracts/:id", Icon: "", ParentID: "menu-contract", Sort: 1, Type: "menu", PermKey: "contract:view", Visible: false},
		{ID: "menu-renewals", Name: "续约增购", Path: "/customers/renewals", Icon: "↻", Sort: 10, Type: "menu", PermKey: "customer:view", Visible: true},
		{ID: "menu-insights", Name: "数据洞察", Path: "/insights", Icon: "◉", Sort: 11, Type: "menu", PermKey: "insights:view", Visible: true},
		{ID: "menu-admin", Name: "系统管理", Path: "/admin", Icon: "⚙", Sort: 12, Type: "menu", PermKey: "admin:view", Visible: true},
		{ID: "menu-admin-user", Name: "用户管理", Path: "/admin/users", Icon: "", ParentID: "menu-admin", Sort: 1, Type: "menu", PermKey: "admin:user", Visible: true},
		{ID: "menu-admin-role", Name: "角色管理", Path: "/admin/roles", Icon: "", ParentID: "menu-admin", Sort: 2, Type: "menu", PermKey: "admin:role", Visible: true},
		{ID: "menu-admin-audit", Name: "审计日志", Path: "/admin/audit", Icon: "", ParentID: "menu-admin", Sort: 3, Type: "menu", PermKey: "admin:audit", Visible: true},
	}
	for _, m := range menus {
		r.db.Create(&m)
	}

	// 角色由 ensureRolesAndUserRoles 统一创建（14 角色，单一数据源）

	// Users - bcrypt hashed passwords
	// P0-4：种子账号全部置 must_change_password，首登强制改密；
	// CEO/财务账号保证审批流（大额合同/低毛利报价/结项/费用）的节点有可用审批人。
	adminHash, _ := auth.HashPassword("admin123")
	userHash, _ := auth.HashPassword("123456")
	users := []model.User{
		{ID: "user-admin", Username: "admin", Password: adminHash, Name: "系统管理员", Email: "admin@ltc.com", RoleID: "role-admin", RoleName: "系统管理员", Status: 1, IsAdmin: true, MustChangePassword: true, CreatedAt: now, UpdatedAt: now},
		{ID: "user-director", Username: "director", Password: userHash, Name: "王总", Email: "wangz@ltc.com", Phone: "138-0001-0001", RoleID: "role-director", RoleName: "销售总监", Status: 1, IsAdmin: false, MustChangePassword: true, CreatedAt: now, UpdatedAt: now},
		{ID: "user-ceo", Username: "ceo", Password: userHash, Name: "陈CEO", Email: "ceoc@ltc.com", Phone: "138-0001-0000", RoleID: "role-ceo", RoleName: "CEO", Status: 1, IsAdmin: false, MustChangePassword: true, CreatedAt: now, UpdatedAt: now},
		{ID: "user-finance", Username: "finance", Password: userHash, Name: "财务赵经理", Email: "financez@ltc.com", Phone: "138-0005-0001", RoleID: "role-finance", RoleName: "财务", Status: 1, IsAdmin: false, MustChangePassword: true, CreatedAt: now, UpdatedAt: now},
		{ID: "user-sales1", Username: "zhangwei", Password: userHash, Name: "张伟", Email: "zhangw@ltc.com", Phone: "138-0002-0001", RoleID: "role-sales", RoleName: "销售人员", Status: 1, IsAdmin: false, MustChangePassword: true, CreatedAt: now, UpdatedAt: now},
		{ID: "user-sales2", Username: "lina", Password: userHash, Name: "李娜", Email: "lin@ltc.com", Phone: "138-0002-0002", RoleID: "role-sales", RoleName: "销售人员", Status: 1, IsAdmin: false, MustChangePassword: true, CreatedAt: now, UpdatedAt: now},
		{ID: "user-pm", Username: "wanglei", Password: userHash, Name: "王磊", Email: "wangl@ltc.com", Phone: "138-0003-0001", RoleID: "role-pm", RoleName: "项目经理", Status: 1, IsAdmin: false, MustChangePassword: true, CreatedAt: now, UpdatedAt: now},
		{ID: "user-presales", Username: "zhaomin", Password: userHash, Name: "赵敏", Email: "zhaom@ltc.com", Phone: "138-0004-0001", RoleID: "role-presales", RoleName: "售前顾问", Status: 1, IsAdmin: false, MustChangePassword: true, CreatedAt: now, UpdatedAt: now},
	}
	for _, u := range users {
		r.db.Create(&u)
	}

	// ── Customers ────────────────────────────
	customers := []model.Customer{
		{
			ID: "cust-001", Name: "华为技术有限公司", Type: "enterprise", Industry: "通信/ICT",
			Region: "深圳", Owner: "张伟", OwnerID: "user-sales1", Level: "A",
			Website: "huawei.com", Phone: "0755-28780808", HealthScore: 92, CreatedAt: "2024-03-15",
			Contacts: []model.Contact{
				{ID: "ct-1", Name: "李明", Title: "CTO", Phone: "138-0000-1111", Email: "liming@huawei.com"},
				{ID: "ct-2", Name: "王芳", Title: "采购总监", Phone: "139-0000-2222", Email: "wangfang@huawei.com"},
			},
			FollowUps: []model.FollowUp{
				{ID: "fu-1", Date: "2024-12-20", Type: "meeting", Content: "讨论2025年数字化转型合作框架"},
				{ID: "fu-2", Date: "2024-12-15", Type: "call", Content: "确认技术方案需求"},
			},
		},
		{
			ID: "cust-002", Name: "招商银行", Type: "enterprise", Industry: "金融",
			Region: "深圳", Owner: "张伟", OwnerID: "user-sales1", Level: "A",
			Website: "cmbchina.com", Phone: "0755-83198888", HealthScore: 88, CreatedAt: "2024-04-20",
			Contacts: []model.Contact{
				{ID: "ct-3", Name: "陈刚", Title: "IT总监", Phone: "136-0000-3333", Email: "chengang@cmbchina.com"},
			},
			FollowUps: []model.FollowUp{
				{ID: "fu-3", Date: "2024-12-18", Type: "demo", Content: "演示风控系统模块"},
			},
		},
		{
			ID: "cust-003", Name: "比亚迪股份有限公司", Type: "enterprise", Industry: "新能源汽车",
			Region: "深圳", Owner: "李娜", OwnerID: "user-sales2", Level: "A",
			Website: "byd.com", Phone: "0755-89888888", HealthScore: 78, CreatedAt: "2024-06-10",
			Contacts: []model.Contact{
				{ID: "ct-4", Name: "刘强", Title: "数字化负责人", Phone: "137-0000-4444", Email: "liuqiang@byd.com"},
			},
			FollowUps: []model.FollowUp{
				{ID: "fu-4", Date: "2024-12-22", Type: "meeting", Content: "初步需求调研"},
			},
		},
		{
			ID: "cust-004", Name: "智慧城市科技集团", Type: "partner", Industry: "智慧城市",
			Region: "北京", Owner: "王磊", OwnerID: "user-pm", Level: "B",
			Website: "smartcity-tech.com", HealthScore: 65, CreatedAt: "2024-08-05",
			Contacts:  []model.Contact{{ID: "ct-5", Name: "赵敏", Title: "项目经理", Phone: "135-0000-5555", Email: "zhaomin@smartcity.com"}},
			FollowUps: []model.FollowUp{},
		},
	}
	for i := range customers {
		customers[i].ContactsJSON = marshalToString(customers[i].Contacts)
		customers[i].FollowUpsJSON = marshalToString(customers[i].FollowUps)
		r.db.Create(&customers[i])
	}

	// ── Opportunities ────────────────────────
	opps := []model.Opportunity{
		{ID: "opp-001", Name: "华为云平台升级项目", CustomerID: "cust-001", CustomerName: "华为技术有限公司", Amount: 3500000, Stage: "negotiation", Probability: 70, Owner: "张伟", OwnerID: "user-sales1", CreatedAt: "2024-10-01"},
		{ID: "opp-002", Name: "华为5G核心网优化", CustomerID: "cust-001", CustomerName: "华为技术有限公司", Amount: 2800000, Stage: "proposal", Probability: 50, Owner: "张伟", OwnerID: "user-sales1", CreatedAt: "2024-11-15"},
		{ID: "opp-003", Name: "招行风控系统升级", CustomerID: "cust-002", CustomerName: "招商银行", Amount: 1800000, Stage: "qualification", Probability: 30, Owner: "张伟", OwnerID: "user-sales1", CreatedAt: "2024-11-20"},
		{ID: "opp-004", Name: "比亚迪MES系统", CustomerID: "cust-003", CustomerName: "比亚迪股份有限公司", Amount: 2200000, Stage: "discovery", Probability: 20, Owner: "李娜", OwnerID: "user-sales2", CreatedAt: "2024-12-01"},
		{ID: "opp-005", Name: "招行移动银行优化", CustomerID: "cust-002", CustomerName: "招商银行", Amount: 950000, Stage: "closed_won", Probability: 100, Owner: "张伟", OwnerID: "user-sales1", CreatedAt: "2024-08-10"},
		{ID: "opp-006", Name: "智慧城市数据中台", CustomerID: "cust-004", CustomerName: "智慧城市科技集团", Amount: 1500000, Stage: "discovery", Probability: 15, Owner: "王磊", OwnerID: "user-pm", CreatedAt: "2024-12-10"},
		{ID: "opp-007", Name: "比亚迪供应链管理", CustomerID: "cust-003", CustomerName: "比亚迪股份有限公司", Amount: 1200000, Stage: "closed_lost", Probability: 0, Owner: "李娜", OwnerID: "user-sales2", CreatedAt: "2024-09-01"},
	}
	for _, o := range opps {
		r.db.Create(&o)
	}

	// ── Contracts ────────────────────────────
	contracts := []model.Contract{
		{
			ID: "cont-001", Code: "CT-2024-001", Name: "华为云服务年度合同", CustomerID: "cust-001", CustomerName: "华为技术有限公司",
			Amount: 3200000, Status: "signed", Owner: "张伟", OwnerID: "user-sales1",
			SignDate: "2024-11-01", StartDate: "2024-11-01", EndDate: "2025-10-31", CreatedAt: "2024-10-15",
			Milestones: []model.Milestone{
				{ID: "ms-1", Name: "首付款 30%", Amount: 960000, Date: "2024-11-15", Status: "done"},
				{ID: "ms-2", Name: "验收款 50%", Amount: 1600000, Date: "2025-03-01", Status: "pending"},
				{ID: "ms-3", Name: "尾款 20%", Amount: 640000, Date: "2025-10-31", Status: "upcoming"},
			},
			Documents: []model.Document{
				{ID: "doc-1", Name: "华为云服务合同.pdf", Size: "2.3MB"},
				{ID: "doc-2", Name: "技���附件.docx", Size: "856KB"},
			},
		},
		{
			ID: "cont-002", Code: "CT-2024-002", Name: "招行移动银行优化项目", CustomerID: "cust-002", CustomerName: "招商银行",
			Amount: 950000, Status: "completed", Owner: "张伟", OwnerID: "user-sales1",
			SignDate: "2024-09-15", StartDate: "2024-10-01", EndDate: "2024-12-31", CreatedAt: "2024-09-01",
			Milestones: []model.Milestone{
				{ID: "ms-4", Name: "首付款 50%", Amount: 475000, Date: "2024-10-01", Status: "done"},
				{ID: "ms-5", Name: "验收款 50%", Amount: 475000, Date: "2024-12-31", Status: "done"},
			},
			Documents: []model.Document{{ID: "doc-3", Name: "招行项目合同.pdf", Size: "1.8MB"}},
		},
		{
			ID: "cont-003", Code: "CT-2025-001", Name: "比亚迪数字化转型咨询", CustomerID: "cust-003", CustomerName: "比亚迪股份有限公司",
			Amount: 580000, Status: "pending", Owner: "李娜", OwnerID: "user-sales2",
			StartDate: "2025-02-01", EndDate: "2025-07-31", CreatedAt: "2025-01-10",
			Milestones: []model.Milestone{
				{ID: "ms-6", Name: "首付款 40%", Amount: 232000, Date: "2025-02-01", Status: "upcoming"},
				{ID: "ms-7", Name: "中期款 30%", Amount: 174000, Date: "2025-04-15", Status: "upcoming"},
				{ID: "ms-8", Name: "尾款 30%", Amount: 174000, Date: "2025-07-31", Status: "upcoming"},
			},
			Documents: []model.Document{},
		},
	}
	for i := range contracts {
		contracts[i].MilestonesJSON = marshalToString(contracts[i].Milestones)
		contracts[i].DocumentsJSON = marshalToString(contracts[i].Documents)
		r.db.Create(&contracts[i])
	}

	// ── Todos ────────────────────────────────
	todos := []model.Todo{
		{ID: "todo-1", UserID: "user-sales1", Text: "准备华为云平台项目投标材料", Due: "今天", Overdue: false, Done: false},
		{ID: "todo-2", UserID: "user-sales1", Text: "跟进招行风控系统需求确认", Due: "明天", Overdue: false, Done: false},
		{ID: "todo-3", UserID: "user-sales2", Text: "比亚迪MES方案评审", Due: "12月25日", Overdue: false, Done: false},
		{ID: "todo-4", UserID: "user-sales1", Text: "提交Q4销售报告", Due: "12月20日", Overdue: true, Done: false},
		{ID: "todo-5", UserID: "user-sales1", Text: "客户回访-华为李明", Due: "12月28日", Overdue: false, Done: true},
		{ID: "todo-6", UserID: "user-pm", Text: "智慧城市项目立项申请", Due: "1月5日", Overdue: false, Done: false},
	}
	for _, t := range todos {
		r.db.Create(&t)
	}

	// ── Activities ───────────────────────────
	activities := []model.Activity{
		{ID: "act-1", UserID: "user-pm", Type: "create", Icon: "+", Text: "新建商机「智慧城市数据中台」", Time: "2小时前"},
		{ID: "act-2", UserID: "user-sales1", Type: "update", Icon: "↻", Text: "更新「华为云平台升级」阶段至谈判中", Time: "3小时前"},
		{ID: "act-3", UserID: "user-sales2", Type: "approve", Icon: "✓", Text: "合同 CT-2025-001 提交审批", Time: "5小时前"},
		{ID: "act-4", UserID: "user-sales2", Type: "alert", Icon: "!", Text: "商机「比亚迪MES」7天未跟进", Time: "1天前"},
		{ID: "act-5", UserID: "user-pm", Type: "create", Icon: "+", Text: "新客户「智慧城市科技集团」录入", Time: "2天前"},
	}
	for _, a := range activities {
		r.db.Create(&a)
	}

	// ── Leads ────────────────────────────────
	leads := []model.Lead{
		{
			ID: "lead-001", CompanyName: "腾讯科技有限公司", ContactName: "周明", Phone: "138-0000-6666",
			Email: "zhouming@tencent.com", SourcePrimary: "market", SourceSecondary: "ad",
			SourceActivity: "百度SEM投放-云计算关键词", Industry: "互联网", Scale: "large", Region: "深圳",
			Demand: "需要云原生架构升级方案", Status: "following", Score: 72, Grade: "warm",
			Owner: "张伟", OwnerID: "user-sales1", NextFollowUp: "2025-01-10",
			Validated: true, Tags: []string{"互联网", "云计算", "架构升级"},
			FollowUps: []model.LeadFollowUp{
				{ID: "lfu-1", Date: "2025-01-02", Type: "call", Content: "首次电话沟通，了解IT架构现状", Feedback: "对云原生方案感兴趣", NextStep: "发送技术白皮书"},
				{ID: "lfu-2", Date: "2025-01-05", Type: "email", Content: "发送云计算方案白皮书和案例", Feedback: "已收到，内部评估中"},
			},
			CreatedAt: "2025-01-01", UpdatedAt: "2025-01-05",
		},
		{
			ID: "lead-002", CompanyName: "中兴通讯股份有限公司", ContactName: "吴强", Phone: "139-0000-7777",
			Email: "wuqiang@zte.com.cn", SourcePrimary: "sales", SourceSecondary: "outbound",
			SourceActivity: "Q1通讯行业外呼专项", Industry: "通信", Scale: "large", Region: "深圳",
			Demand: "数据库迁移和优化需求", Status: "assigned", Score: 55, Grade: "warm",
			Owner: "李娜", OwnerID: "user-sales2", NextFollowUp: "2025-01-08",
			Validated: true, Tags: []string{"通信", "数据库", "迁移"},
			FollowUps: []model.LeadFollowUp{
				{ID: "lfu-3", Date: "2025-01-03", Type: "call", Content: "外呼触达，IT负责人表示有数据库迁移需求", Feedback: "目前在用Oracle，考虑迁移到PostgreSQL"},
			},
			CreatedAt: "2025-01-03", UpdatedAt: "2025-01-03",
		},
		{
			ID: "lead-003", CompanyName: "美的集团", ContactName: "陈静", Phone: "136-0000-8888",
			Email: "chenjing@midea.com", SourcePrimary: "market", SourceSecondary: "webinar",
			SourceActivity: "智能制���线上研讨会-第3期", Industry: "制造", Scale: "large", Region: "佛山",
			Demand: "智能制造MES系统需求", Status: "new", Score: 85, Grade: "hot",
			Validated: false, Tags: []string{"制造", "MES", "智能制造"},
			FollowUps: []model.LeadFollowUp{},
			CreatedAt: "2025-01-04", UpdatedAt: "2025-01-04",
		},
		{
			ID: "lead-004", CompanyName: "平安科技", ContactName: "林峰", Phone: "137-0000-9999",
			Email: "linfeng@pingan.com.cn", SourcePrimary: "partner", SourceSecondary: "partner_ref",
			SourceActivity: "深圳IT协会推荐", Industry: "金融", Scale: "large", Region: "深圳",
			Demand: "风控系统技术选型评估", Status: "new", Score: 65, Grade: "warm",
			Validated: true, Tags: []string{"金融", "风控", "技术选型"},
			FollowUps: []model.LeadFollowUp{},
			CreatedAt: "2025-01-04", UpdatedAt: "2025-01-04",
		},
		{
			ID: "lead-005", CompanyName: "广州医药集团", ContactName: "黄丽", Phone: "135-0000-1111",
			SourcePrimary: "market", SourceSecondary: "exhibition",
			SourceActivity: "2024深圳高交会-医疗展区", Industry: "医疗", Scale: "medium", Region: "广州",
			Demand: "医药供应链数字化改造", Status: "closed", Score: 30, Grade: "cold",
			CloseReason: "预算不足，暂缓至下半年", Validated: true,
			Tags: []string{"医疗", "供应链", "数字化"}, FollowUps: []model.LeadFollowUp{},
			CreatedAt: "2024-12-15", UpdatedAt: "2025-01-02",
		},
		{
			ID: "lead-006", CompanyName: "字节跳动", ContactName: "孙涛", Phone: "138-0000-2222",
			Email: "suntao@bytedance.com", SourcePrimary: "customer", SourceSecondary: "referral",
			SourceActivity: "华为技术-李明推荐", Industry: "互联网", Scale: "large", Region: "北京",
			Demand: "大规模数据仓库性能优化", Status: "assigned", Score: 78, Grade: "hot",
			Owner: "张伟", OwnerID: "user-sales1", NextFollowUp: "2025-01-07",
			Validated: true, Tags: []string{"互联网", "数据仓库", "性能优化", "转介绍"},
			FollowUps: []model.LeadFollowUp{
				{ID: "lfu-4", Date: "2025-01-04", Type: "wechat", Content: "通过华为李明介绍，初步微信沟通", Feedback: "需要高性能数据仓库方案，目前用ClickHouse遇到瓶颈"},
			},
			CreatedAt: "2025-01-04", UpdatedAt: "2025-01-04",
		},
		{
			ID: "lead-007", CompanyName: "万科企业股份有限公司", ContactName: "赵鑫", Phone: "139-0000-3333",
			SourcePrimary: "sales", SourceSecondary: "bid", SourceActivity: "深圳政府采购网-智慧园区项目",
			Industry: "房地产", Scale: "large", Region: "深圳",
			Demand: "智慧园区管理平台建设", Status: "new", Score: 60, Grade: "warm",
			Validated: false, Tags: []string{"房地产", "智慧园区", "招投标"},
			FollowUps: []model.LeadFollowUp{},
			CreatedAt: "2025-01-05", UpdatedAt: "2025-01-05",
		},
		{
			ID: "lead-008", CompanyName: "一家小型科技公司", ContactName: "刘洋", Phone: "136-0000-4444",
			SourcePrimary: "market", SourceSecondary: "social", SourceActivity: "LinkedIn内容营销-技术文章",
			Industry: "软件", Scale: "small", Region: "杭州",
			Demand: "想了解我们的SaaS产品", Status: "closed", Score: 15, Grade: "cold",
			CloseReason: "非目标客户(规模不匹配)", Validated: true,
			Tags: []string{"软件", "SaaS"}, FollowUps: []model.LeadFollowUp{},
			CreatedAt: "2024-12-20", UpdatedAt: "2024-12-28",
		},
	}
	for i := range leads {
		leads[i].TagsJSON = marshalToString(leads[i].Tags)
		leads[i].FollowUpsJSON = marshalToString(leads[i].FollowUps)
		leads[i].CompletedJSON = marshalToString(leads[i].CompletedFields)
		r.db.Create(&leads[i])
	}

	// ── Approvals ────────────────────────────
	approvals := []model.Approval{
		{
			ID: "appr-1", Title: "比亚迪数字化转型咨询合同", Desc: "金额 ¥580,000 · 客户: 比亚迪 · 待审批",
			Status: "pending", Type: "contract_sign", ResourceID: "cont-003", ResourceType: "contract",
			ApplicantID: "user-sales2", ApplicantName: "李娜",
			CreatedAt: now.Add(-5 * time.Hour), UpdatedAt: now.Add(-5 * time.Hour),
		},
		{
			ID: "appr-2", Title: "华为云平台折扣申请", Desc: "申请15%折扣 · 年度框架客户",
			Status: "pending", Type: "discount", ResourceID: "cust-001", ResourceType: "customer",
			ApplicantID: "user-sales1", ApplicantName: "张伟",
			CreatedAt: now.Add(-24 * time.Hour), UpdatedAt: now.Add(-24 * time.Hour),
		},
	}
	for _, a := range approvals {
		r.db.Create(&a)
	}
}

// ═══════════════════════════════════════════
// 角色体系（14 角色 + 层级 + 多角色）
// ═══════════════════════════════════════════

// ensureRBACSchema 显式补齐 RBAC 相关列/表。
// SQL 建表的唯一约束名为 roles_code_key，GORM AutoMigrate 按 uni_roles_code
// 查找会整体中断 Role 迁移，因此新列在此用原生 DDL 幂等补齐。
func (r *Repository) ensureRBACSchema() {
	stmts := []string{
		"ALTER TABLE roles ADD COLUMN IF NOT EXISTS level INTEGER DEFAULT 0",
		"ALTER TABLE roles ADD COLUMN IF NOT EXISTS data_scope VARCHAR(20) DEFAULT 'SELF'",
		`CREATE TABLE IF NOT EXISTS user_roles (
			user_id    VARCHAR(64) NOT NULL,
			role_id    VARCHAR(64) NOT NULL,
			is_primary BOOLEAN DEFAULT FALSE,
			granted_by VARCHAR(64),
			granted_at TIMESTAMPTZ DEFAULT NOW(),
			expires_at TIMESTAMPTZ,
			PRIMARY KEY (user_id, role_id)
		)`,
		"CREATE INDEX IF NOT EXISTS idx_user_roles_role_id ON user_roles(role_id)",
	}
	for _, stmt := range stmts {
		if err := r.db.Exec(stmt).Error; err != nil {
			log.Printf("[RBAC] ensure schema failed: %v", err)
		}
	}
}

// roleDefinitions 返回全部 14 个角色的权威定义（设计文档 §二）。
// MenuIDs 为两个种子源菜单的并集，创建时按库内实际菜单过滤。
func roleDefinitions() []model.Role {
	return []model.Role{
		// ── 既有 5 角色（保留原菜单集，补齐层级/数据范围）──
		{
			ID: "role-admin", Name: "系统管理员", Code: "admin", Level: model.RoleLevelSuperAdmin, DataScope: model.DataScopeAll,
			Description: "拥有全部权限",
			MenuIDs:     []string{"menu-workbench", "menu-leads", "menu-leads-edit", "menu-leads-detail", "menu-customer", "menu-customer-edit", "menu-customer-detail", "menu-opportunity", "menu-opportunity-edit", "menu-bid", "menu-bid-detail", "menu-presales", "menu-quotation", "menu-approvals", "menu-contract", "menu-contract-edit", "menu-contract-detail", "menu-insights", "menu-admin", "menu-admin-user", "menu-admin-role", "menu-admin-audit"},
		},
		{
			ID: "role-director", Name: "销售总监", Code: "director", Level: model.RoleLevelManager, DataScope: model.DataScopeDept,
			Description: "查看所有业务数据，数据洞察",
			MenuIDs:     []string{"menu-workbench", "menu-leads", "menu-leads-edit", "menu-leads-detail", "menu-customer", "menu-customer-edit", "menu-customer-detail", "menu-opportunity", "menu-opportunity-edit", "menu-bid", "menu-bid-detail", "menu-presales", "menu-quotation", "menu-approvals", "menu-contract", "menu-contract-edit", "menu-contract-detail", "menu-insights"},
		},
		{
			ID: "role-sales", Name: "销售人员", Code: "sales", Level: model.RoleLevelSpecialist, DataScope: model.DataScopeSelf,
			Description: "管理客户、商机和合同",
			MenuIDs:     []string{"menu-workbench", "menu-leads", "menu-leads-edit", "menu-leads-detail", "menu-customer", "menu-customer-edit", "menu-customer-detail", "menu-opportunity", "menu-opportunity-edit", "menu-bid", "menu-bid-detail", "menu-presales", "menu-quotation", "menu-approvals", "menu-contract", "menu-contract-edit", "menu-contract-detail"},
		},
		{
			ID: "role-pm", Name: "项目经理", Code: "pm", Level: model.RoleLevelSpecialist, DataScope: model.DataScopeDomain,
			Description: "管理合同和项目交付",
			MenuIDs:     []string{"menu-workbench", "menu-contract", "menu-contract-edit", "menu-contract-detail", "menu-customer", "menu-customer-edit", "menu-customer-detail", "menu-leads", "menu-leads-detail"},
		},
		{
			ID: "role-presales", Name: "售前顾问", Code: "presales", Level: model.RoleLevelSpecialist, DataScope: model.DataScopeSelf,
			Description: "查看客户和商机",
			MenuIDs:     []string{"menu-workbench", "menu-customer", "menu-customer-detail", "menu-opportunity", "menu-bid", "menu-bid-detail", "menu-presales", "menu-quotation", "menu-leads", "menu-leads-detail"},
		},
		// ── 待建 9 角色（设计文档 §2.1）──
		{
			ID: "role-ceo", Name: "CEO/总经理", Code: "ceo", Level: model.RoleLevelExecutive, DataScope: model.DataScopeAllRead,
			Description: "经营驾驶舱/全局审批/战略决策",
			MenuIDs:     []string{"menu-workbench", "menu-leads", "menu-leads-detail", "menu-customer", "menu-customer-detail", "menu-opportunity", "menu-bid", "menu-bid-detail", "menu-presales", "menu-quotation", "menu-approvals", "menu-contract", "menu-contract-detail", "menu-insights", "menu-projects", "menu-project-detail", "menu-admin", "menu-admin-audit"},
		},
		{
			ID: "role-finance", Name: "财务人员", Code: "finance", Level: model.RoleLevelManager, DataScope: model.DataScopeDomain,
			Description: "订单/开票/回款/应收/成本核算",
			MenuIDs:     []string{"menu-workbench", "menu-approvals", "menu-contract", "menu-contract-detail", "menu-quotation", "menu-insights"},
		},
		{
			ID: "role-marketing", Name: "市场专员", Code: "marketing", Level: model.RoleLevelSpecialist, DataScope: model.DataScopeSelf,
			Description: "渠道投放/线索导入/清洗/培育流程/ROI分析",
			MenuIDs:     []string{"menu-workbench", "menu-leads", "menu-leads-edit", "menu-leads-detail", "menu-customer", "menu-customer-detail", "menu-insights"},
		},
		{
			ID: "role-bidding", Name: "投标专员", Code: "bidding", Level: model.RoleLevelSpecialist, DataScope: model.DataScopeSelf,
			Description: "招标监控/标书编制/资质管理/投标提交/开标",
			MenuIDs:     []string{"menu-workbench", "menu-opportunity", "menu-opportunity-edit", "menu-bid", "menu-bid-detail", "menu-presales", "menu-quotation", "menu-contract", "menu-contract-detail", "menu-approvals"},
		},
		{
			ID: "role-legal", Name: "法务专员", Code: "legal", Level: model.RoleLevelSpecialist, DataScope: model.DataScopeSelf,
			Description: "合同审查/条款修改/合规审核/用印管理",
			MenuIDs:     []string{"menu-workbench", "menu-contract", "menu-contract-edit", "menu-contract-detail", "menu-approvals"},
		},
		{
			ID: "role-ops", Name: "运维工程师", Code: "ops", Level: model.RoleLevelSpecialist, DataScope: model.DataScopeSelf,
			Description: "工单处理/日常巡检/监控告警/应急响应",
			MenuIDs:     []string{"menu-workbench", "menu-projects", "menu-project-detail"},
		},
		{
			ID: "role-csm", Name: "客户成功经理", Code: "csm", Level: model.RoleLevelSpecialist, DataScope: model.DataScopeSelf,
			Description: "健康度监控/NPS/续约/增购/流失预警/挽留",
			MenuIDs:     []string{"menu-workbench", "menu-customer", "menu-customer-detail", "menu-opportunity", "menu-bid", "menu-bid-detail", "menu-presales", "menu-quotation", "menu-insights", "menu-projects", "menu-project-detail"},
		},
		{
			ID: "role-member", Name: "项目成员", Code: "member", Level: model.RoleLevelOperator, DataScope: model.DataScopeSelf,
			Description: "任务领取/工时填报/文档上传/缺陷提交/站会",
			MenuIDs:     []string{"menu-workbench", "menu-projects", "menu-project-detail", "menu-project-reports", "menu-project-meetings", "menu-project-comm", "menu-knowledge", "menu-kb-lessons", "menu-template"},
		},
		{
			ID: "role-customer", Name: "外部客户", Code: "customer", Level: model.RoleLevelOperator, DataScope: model.DataScopeSelf,
			Description: "查看项目进度/提交工单/确认验收/查看报告（独立门户）",
			MenuIDs:     []string{"menu-workbench", "menu-projects", "menu-project-detail"},
		},
	}
}

// ensureRolesAndUserRoles 幂等地保证 14 个角色与 user_roles 回填存在：
//   - 角色已存在（按 code）：同步 name/description/level/data_scope，保留现有 menu_ids（可能已被管理员定制）
//   - 角色不存在：按库内实际菜单过滤后创建
//   - user_roles：为所有 users.role_id 回填主角色记录
func (r *Repository) ensureRolesAndUserRoles() {
	r.ensureRBACSchema()

	existingMenus := map[string]bool{}
	for _, m := range r.GetMenus() {
		existingMenus[m.ID] = true
	}

	created := 0
	for _, def := range roleDefinitions() {
		var found model.Role
		if err := r.db.Where("code = ?", def.Code).First(&found).Error; err == nil {
			r.db.Model(&model.Role{}).Where("id = ?", found.ID).Updates(map[string]interface{}{
				"name":        def.Name,
				"description": def.Description,
				"level":       def.Level,
				"data_scope":  def.DataScope,
			})
			continue
		}
		menuIDs := make([]string, 0, len(def.MenuIDs))
		for _, id := range def.MenuIDs {
			if existingMenus[id] {
				menuIDs = append(menuIDs, id)
			}
		}
		def.MenuIDs = menuIDs
		def.MenuIDsJSON = marshalToString(menuIDs)
		def.Status = 1
		def.CreatedAt = time.Now()
		if err := r.db.Create(&def).Error; err != nil {
			log.Printf("[RBAC] ensure role %s failed: %v", def.Code, err)
			continue
		}
		created++
	}
	if created > 0 {
		log.Printf("[RBAC] Created %d new roles (total defined: 14)", created)
	}

	// 回填 user_roles（users.role_id → 主角色）
	var users []model.User
	r.db.Where("role_id IS NOT NULL AND role_id != ''").Find(&users)
	for _, u := range users {
		var count int64
		r.db.Model(&model.UserRole{}).Where("user_id = ? AND role_id = ?", u.ID, u.RoleID).Count(&count)
		if count == 0 {
			if err := r.db.Create(&model.UserRole{UserID: u.ID, RoleID: u.RoleID, IsPrimary: true, GrantedBy: "system"}).Error; err != nil {
				log.Printf("[RBAC] backfill user_roles for %s failed: %v", u.ID, err)
			}
		}
	}
}

// ═══════════════════════════════════════════
// JSON helpers
// ═══════════════════════════════════════════

func marshalToString(v interface{}) string {
	data, err := json.Marshal(v)
	if err != nil {
		return "[]"
	}
	return string(data)
}

// repoFloat64 将 JSON 反序列化出的数值（float64/string/int 等）统一转为 float64
func repoFloat64(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case string:
		f, _ := strconv.ParseFloat(n, 64)
		return f
	}
	return 0
}

func (r *Repository) loadCustomerJSON(c *model.Customer) {
	// P2 JSONB 关系化：联系人/跟进改从 customer_contacts/customer_follow_ups 关系表读取，
	// 不再解析 customers.contacts / follow_ups JSONB 列（存量数据已由 25_review_fixes_p2p3.sql 迁移）
	c.Contacts = r.getContactsRel(c.ID)
	c.FollowUps = r.getFollowUpsRel(c.ID)
	json.Unmarshal([]byte(c.TagsJSON), &c.Tags)
	json.Unmarshal([]byte(c.CompletedJSON), &c.CompletedFields)
	json.Unmarshal([]byte(c.ContactRelationsJSON), &c.ContactRelations)
	json.Unmarshal([]byte(c.DepartmentsJSON), &c.Departments)
	json.Unmarshal([]byte(c.BusinessInsightJSON), &c.BusinessInsight)
	json.Unmarshal([]byte(c.ChurnSignalsJSON), &c.ChurnSignals)
	if c.Contacts == nil {
		c.Contacts = []model.Contact{}
	}
	for i := range c.Contacts {
		if c.Contacts[i].Interactions == nil {
			c.Contacts[i].Interactions = []model.ContactInteraction{}
		}
	}
	if c.FollowUps == nil {
		c.FollowUps = []model.FollowUp{}
	}
	if c.Tags == nil {
		c.Tags = []string{}
	}
	if c.CompletedFields == nil {
		c.CompletedFields = []string{}
	}
	if c.ContactRelations == nil {
		c.ContactRelations = []model.ContactRelation{}
	}
	if c.Departments == nil {
		c.Departments = []model.CustomerDepartment{}
	}
	if c.ChurnSignals == nil {
		c.ChurnSignals = []string{}
	}
}

// loadCustomerJSONBatch 批量加载客户关系数据，避免 N+1 查询
func (r *Repository) loadCustomerJSONBatch(customers []model.Customer) {
	// 收集所有客户 ID
	ids := make([]string, len(customers))
	for i := range customers {
		ids[i] = customers[i].ID
	}
	// 批量加载联系人和跟进记录
	contactsMap := r.batchGetContactsRel(ids)
	followUpsMap := r.batchGetFollowUpsRel(ids)
	// 填充每个客户
	for i := range customers {
		c := &customers[i]
		// 关系数据
		if contacts, ok := contactsMap[c.ID]; ok {
			c.Contacts = contacts
		} else {
			c.Contacts = []model.Contact{}
		}
		if followUps, ok := followUpsMap[c.ID]; ok {
			c.FollowUps = followUps
		} else {
			c.FollowUps = []model.FollowUp{}
		}
		// JSON 字段解析
		json.Unmarshal([]byte(c.TagsJSON), &c.Tags)
		json.Unmarshal([]byte(c.CompletedJSON), &c.CompletedFields)
		json.Unmarshal([]byte(c.ContactRelationsJSON), &c.ContactRelations)
		json.Unmarshal([]byte(c.DepartmentsJSON), &c.Departments)
		json.Unmarshal([]byte(c.BusinessInsightJSON), &c.BusinessInsight)
		json.Unmarshal([]byte(c.ChurnSignalsJSON), &c.ChurnSignals)
		// 空值保护
		for j := range c.Contacts {
			if c.Contacts[j].Interactions == nil {
				c.Contacts[j].Interactions = []model.ContactInteraction{}
			}
		}
		if c.Tags == nil {
			c.Tags = []string{}
		}
		if c.CompletedFields == nil {
			c.CompletedFields = []string{}
		}
		if c.ContactRelations == nil {
			c.ContactRelations = []model.ContactRelation{}
		}
		if c.Departments == nil {
			c.Departments = []model.CustomerDepartment{}
		}
		if c.ChurnSignals == nil {
			c.ChurnSignals = []string{}
		}
	}
}

// batchGetContactsRel 批量加载多个客户的联系人
func (r *Repository) batchGetContactsRel(customerIDs []string) map[string][]model.Contact {
	var rows []model.CustomerContact
	r.db.Where("customer_id IN ?", customerIDs).Order("id").Find(&rows)
	result := make(map[string][]model.Contact)
	for i := range rows {
		cid := rows[i].CustomerID
		result[cid] = append(result[cid], contactFromRel(&rows[i]))
	}
	return result
}

// batchGetFollowUpsRel 批量加载多个客户的跟进记录
func (r *Repository) batchGetFollowUpsRel(customerIDs []string) map[string][]model.FollowUp {
	var rows []model.CustomerFollowUpRecord
	r.db.Where("customer_id IN ?", customerIDs).Order("date DESC").Find(&rows)
	result := make(map[string][]model.FollowUp)
	for _, row := range rows {
		result[row.CustomerID] = append(result[row.CustomerID], model.FollowUp{
			ID: row.ID, Date: row.Date, Type: row.Type, Content: row.Content,
		})
	}
	return result
}

func (r *Repository) loadContractJSON(c *model.Contract) {
	json.Unmarshal([]byte(c.MilestonesJSON), &c.Milestones)
	json.Unmarshal([]byte(c.DocumentsJSON), &c.Documents)
	if c.Milestones == nil {
		c.Milestones = []model.Milestone{}
	}
	if c.Documents == nil {
		c.Documents = []model.Document{}
	}
}

func (r *Repository) loadRoleJSON(role *model.Role) {
	json.Unmarshal([]byte(role.MenuIDsJSON), &role.MenuIDs)
	if role.MenuIDs == nil {
		role.MenuIDs = []string{}
	}
}

func (r *Repository) loadLeadJSON(l *model.Lead) {
	json.Unmarshal([]byte(l.TagsJSON), &l.Tags)
	json.Unmarshal([]byte(l.FollowUpsJSON), &l.FollowUps)
	json.Unmarshal([]byte(l.CompletedJSON), &l.CompletedFields)
	json.Unmarshal([]byte(l.BantJSON), &l.Bant)
	if l.Tags == nil {
		l.Tags = []string{}
	}
	if l.FollowUps == nil {
		l.FollowUps = []model.LeadFollowUp{}
	}
	if l.CompletedFields == nil {
		l.CompletedFields = []string{}
	}
}

// ═══════════════════════════════════════════
// Auth & RBAC
// ═══════════════════════════════════════════

func (r *Repository) GetUserByUsername(username string) *model.User {
	var user model.User
	if err := r.db.Where("username = ? AND status = 1", username).First(&user).Error; err != nil {
		return nil
	}
	return &user
}

func (r *Repository) GetUserByID(id string) *model.User {
	var user model.User
	if err := r.db.Where("id = ?", id).First(&user).Error; err != nil {
		return nil
	}
	return &user
}

func (r *Repository) GetUsers() []model.User {
	var users []model.User
	r.db.Order("created_at DESC").Find(&users)
	return users
}

func (r *Repository) GetUsersByRoleIDs(roleIDs []string) []model.User {
	var users []model.User
	r.db.Where("role_id IN ? AND status = 1", roleIDs).Find(&users)
	return users
}

func (r *Repository) CountOpenTicketsByAssignee(userID string) int {
	var count int64
	r.db.Model(&model.SupportTicket{}).Where(
		"assignee_id = ? AND status IN ?",
		userID, []string{"open", "assigned", "in_progress", "escalated"},
	).Count(&count)
	return int(count)
}

func (r *Repository) CreateUser(u model.User) {
	r.db.Create(&u)
}

func (r *Repository) UpdateUser(id string, updates map[string]interface{}) bool {
	result := r.db.Model(&model.User{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteUser(id string) bool {
	result := r.db.Where("id = ? AND is_admin = false", id).Delete(&model.User{})
	return result.RowsAffected > 0
}

func (r *Repository) GetMenus() []model.Menu {
	var menus []model.Menu
	r.db.Order("sort ASC").Find(&menus)
	return menus
}

func (r *Repository) GetMenusByIDs(ids []string) []model.Menu {
	if len(ids) == 0 {
		return nil
	}
	var menus []model.Menu
	r.db.Where("id IN ?", ids).Order("sort ASC").Find(&menus)
	return menus
}

func (r *Repository) GetRoles() []model.Role {
	var roles []model.Role
	r.db.Order("created_at DESC").Find(&roles)
	for i := range roles {
		r.loadRoleJSON(&roles[i])
	}
	return roles
}

func (r *Repository) GetRole(id string) *model.Role {
	var role model.Role
	if err := r.db.Where("id = ?", id).First(&role).Error; err != nil {
		return nil
	}
	r.loadRoleJSON(&role)
	return &role
}

func (r *Repository) CreateRole(role model.Role) {
	role.MenuIDsJSON = marshalToString(role.MenuIDs)
	r.db.Create(&role)
}

func (r *Repository) UpdateRole(id string, updates map[string]interface{}) bool {
	// Handle menuIds specially — marshal to JSON string
	if menuIDsRaw, ok := updates["menuIds"]; ok {
		menuIDs, _ := menuIDsRaw.([]string)
		updates["menu_ids"] = marshalToString(menuIDs)
		delete(updates, "menuIds")
	}
	result := r.db.Model(&model.Role{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteRole(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.Role{})
	return result.RowsAffected > 0
}

// GetUserRoleIDs 返回用户生效角色 ID（主角色在首位）：
// 合并 users.role_id（过渡期兼容）与 user_roles（剔除已过期授权）。
func (r *Repository) GetUserRoleIDs(userID string) []string {
	user := r.GetUserByID(userID)
	if user == nil {
		return nil
	}
	now := time.Now()
	var assignments []model.UserRole
	r.db.Where("user_id = ?", userID).Find(&assignments)

	seen := map[string]bool{}
	ids := []string{}
	appendID := func(id string) {
		if id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	appendID(user.RoleID)
	for _, a := range assignments {
		if a.IsPrimary && a.Active(now) {
			appendID(a.RoleID)
		}
	}
	for _, a := range assignments {
		if !a.IsPrimary && a.Active(now) {
			appendID(a.RoleID)
		}
	}
	return ids
}

// GetUserRoles 返回用户生效角色（主角色在首位）
func (r *Repository) GetUserRoles(userID string) []model.Role {
	ids := r.GetUserRoleIDs(userID)
	if len(ids) == 0 {
		return nil
	}
	var roles []model.Role
	r.db.Where("id IN ?", ids).Find(&roles)
	byID := map[string]model.Role{}
	for _, ro := range roles {
		r.loadRoleJSON(&ro)
		byID[ro.ID] = ro
	}
	ordered := make([]model.Role, 0, len(ids))
	for _, id := range ids {
		if ro, ok := byID[id]; ok {
			ordered = append(ordered, ro)
		}
	}
	return ordered
}

// GetUserMenus 返回用户全部角色的菜单并集（主角色菜单优先排序）
func (r *Repository) GetUserMenus(userID string) []model.Menu {
	roles := r.GetUserRoles(userID)
	if len(roles) == 0 {
		return nil
	}

	seen := map[string]bool{}
	menuIDs := []string{}
	for _, role := range roles {
		for _, id := range role.MenuIDs {
			if !seen[id] {
				seen[id] = true
				menuIDs = append(menuIDs, id)
			}
		}
	}

	menus := r.GetMenusByIDs(menuIDs)
	order := map[string]int{}
	for i, id := range menuIDs {
		order[id] = i
	}
	sort.SliceStable(menus, func(i, j int) bool {
		return order[menus[i].ID] < order[menus[j].ID]
	})
	return menus
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (r *Repository) GetUserPerms(userID string) []string {
	seen := map[string]bool{}
	perms := []string{}
	// 1) 独立权限点（role_permissions，设计文档 §4.2）
	roleIDs := r.GetUserRoleIDs(userID)
	if len(roleIDs) > 0 {
		var codes []string
		r.db.Raw(
			"SELECT p.code FROM role_permissions rp JOIN permissions p ON p.id = rp.permission_id WHERE rp.role_id IN ?",
			roleIDs,
		).Scan(&codes)
		for _, code := range codes {
			if code != "" && !seen[code] {
				seen[code] = true
				perms = append(perms, code)
			}
		}
	}
	// 2) 菜单权限点（过渡期兼容：角色 menu_ids 派生的 perm_key 仍生效）
	for _, m := range r.GetUserMenus(userID) {
		if m.PermKey != "" && !seen[m.PermKey] {
			seen[m.PermKey] = true
			perms = append(perms, m.PermKey)
		}
	}
	return perms
}

// GetUserLevel 多角色取最高层级（数值最小），未设置返回 0
func (r *Repository) GetUserLevel(userID string) int {
	level := 0
	for _, role := range r.GetUserRoles(userID) {
		if role.Level > 0 && (level == 0 || role.Level < level) {
			level = role.Level
		}
	}
	return level
}

// GetUserRoleAssignments 返回用户全部角色授权记录（含过期，供管理端展示）
func (r *Repository) GetUserRoleAssignments(userID string) []model.UserRole {
	var list []model.UserRole
	r.db.Where("user_id = ?", userID).Order("granted_at ASC").Find(&list)
	return list
}

// DeleteUserRoles 清理用户全部角色授权（用户删除时级联）
func (r *Repository) DeleteUserRoles(userID string) {
	r.db.Where("user_id = ?", userID).Delete(&model.UserRole{})
}

// SetUserRoles 全量替换用户角色（roleIDs 去重过滤非法值，primaryRoleID 为主角色），
// 并同步 users.role_id/role_name 到主角色。
func (r *Repository) SetUserRoles(userID string, roleIDs []string, primaryRoleID string, grantedBy string) error {
	if r.GetUserByID(userID) == nil {
		return fmt.Errorf("用户不存在")
	}
	valid := map[string]bool{}
	if len(roleIDs) > 0 {
		var roles []model.Role
		r.db.Where("id IN ?", roleIDs).Find(&roles)
		for _, ro := range roles {
			valid[ro.ID] = true
		}
	}
	seen := map[string]bool{}
	filtered := []string{}
	for _, id := range roleIDs {
		if valid[id] && !seen[id] {
			seen[id] = true
			filtered = append(filtered, id)
		}
	}
	if len(filtered) == 0 {
		primaryRoleID = ""
	} else if primaryRoleID == "" {
		primaryRoleID = filtered[0]
	} else if !seen[primaryRoleID] {
		return fmt.Errorf("主角色必须包含在角色列表中")
	}

	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&model.UserRole{}).Error; err != nil {
			return err
		}
		for _, id := range filtered {
			ur := model.UserRole{UserID: userID, RoleID: id, IsPrimary: id == primaryRoleID, GrantedBy: grantedBy}
			if err := tx.Create(&ur).Error; err != nil {
				return err
			}
		}
		if primaryRoleID != "" {
			var role model.Role
			if err := tx.Where("id = ?", primaryRoleID).First(&role).Error; err != nil {
				return err
			}
			return tx.Model(&model.User{}).Where("id = ?", userID).
				Updates(map[string]interface{}{"role_id": role.ID, "role_name": role.Name}).Error
		}
		return tx.Model(&model.User{}).Where("id = ?", userID).
			Updates(map[string]interface{}{"role_id": "", "role_name": ""}).Error
	})
}

// FillUserRoles 批量填充 User.Roles（主角色在首位）与 User.Level
func (r *Repository) FillUserRoles(users []model.User) {
	if len(users) == 0 {
		return
	}
	ids := make([]string, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
	}
	now := time.Now()
	var assignments []model.UserRole
	r.db.Where("user_id IN ?", ids).Find(&assignments)
	var allRoles []model.Role
	r.db.Find(&allRoles)
	roleByID := map[string]model.Role{}
	for _, ro := range allRoles {
		roleByID[ro.ID] = ro
	}
	activeByUser := map[string][]model.UserRole{}
	for _, a := range assignments {
		if a.Active(now) {
			activeByUser[a.UserID] = append(activeByUser[a.UserID], a)
		}
	}
	for i := range users {
		u := &users[i]
		seen := map[string]bool{}
		roles := []model.Role{}
		addRole := func(id string) {
			if id == "" || seen[id] {
				return
			}
			if ro, ok := roleByID[id]; ok {
				seen[id] = true
				ro.MenuIDs = nil // 用户列表无需菜单明细
				roles = append(roles, ro)
			}
		}
		addRole(u.RoleID)
		for _, a := range activeByUser[u.ID] {
			if a.IsPrimary {
				addRole(a.RoleID)
			}
		}
		for _, a := range activeByUser[u.ID] {
			if !a.IsPrimary {
				addRole(a.RoleID)
			}
		}
		u.Roles = roles
		level := 0
		for _, ro := range roles {
			if ro.Level > 0 && (level == 0 || ro.Level < level) {
				level = ro.Level
			}
		}
		u.Level = level
	}
}

// FillUserRole 单用户版本的 FillUserRoles
func (r *Repository) FillUserRole(user *model.User) {
	if user == nil {
		return
	}
	users := []model.User{*user}
	r.FillUserRoles(users)
	*user = users[0]
}

// ═══════════════════════════════════════════
// 数据范围（Layer 2 数据权限，设计文档 §4.3）
// ═══════════════════════════════════════════

// Scope 行级数据范围过滤器。
// Mode 取值：ALL/ALL_READ（不过滤）、DEPT（部门内用户）、SELF/DOMAIN（仅本人，
// DOMAIN 的业务域细化过滤为后续增量，当前等价 SELF）。
type Scope struct {
	Mode    string
	UserID  string
	UserIDs []string // DEPT：部门内全部用户 ID（含本人）
}

// AllScope 不过滤（内部无权限上下文调用使用）
func AllScope() Scope { return Scope{Mode: model.DataScopeAll} }

// SelfScope 仅本人
func SelfScope(userID string) Scope { return Scope{Mode: model.DataScopeSelf, UserID: userID} }

// scopeRank 数据范围宽度排序（越大越宽）
func scopeRank(scope string) int {
	switch scope {
	case model.DataScopeAll:
		return 4
	case model.DataScopeAllRead:
		return 3
	case model.DataScopeDept:
		return 2
	default: // SELF / DOMAIN / 未设置
		return 1
	}
}

// applyOwnerScope 按数据范围收窄 owner 列查询
func applyOwnerScope(q *gorm.DB, column string, s Scope) *gorm.DB {
	switch s.Mode {
	case model.DataScopeAll, model.DataScopeAllRead:
		return q
	case model.DataScopeDept:
		if len(s.UserIDs) == 0 {
			return q.Where(column+" = ?", s.UserID) // 未设置部门时回退 SELF
		}
		return q.Where(column+" IN ?", s.UserIDs)
	default: // SELF / DOMAIN（DOMAIN 域过滤待增量细化）
		return q.Where(column+" = ?", s.UserID)
	}
}

// CheckWriteAccess 检查当前用户是否有权写（UPDATE/DELETE）指定记录
// 返回 true 表示允许（ALL 或 owner 匹配），false 表示越权（ALL_READ 仅可读）
func (r *Repository) CheckWriteAccess(table string, id string, scope Scope) bool {
	switch scope.Mode {
	case model.DataScopeAll:
		return true
	case model.DataScopeAllRead:
		return false // ALL_READ 仅可读，不可写
	}
	if table == "support_tickets" {
		var ticket model.SupportTicket
		if err := r.db.First(&ticket, "id = ?", id).Error; err != nil {
			return false
		}
		ids := []string{scope.UserID}
		if scope.Mode == model.DataScopeDept && len(scope.UserIDs) > 0 {
			ids = scope.UserIDs
		}
		for _, uid := range ids {
			if uid != "" && (ticket.AssigneeID == uid || ticket.ReporterID == uid) {
				return true
			}
		}
		return false
	}
	allowedTables := map[string]bool{
		"customers": true, "opportunities": true, "contracts": true,
		"orders": true, "invoices": true, "payment_records": true,
		"leads": true, "quotations": true, // P0-3 补齐：线索/报价纳入写侧数据范围
		"support_tickets": true, "project_tasks": true, "project_risks": true,
		"project_issues": true, "meetings": true, "action_items": true,
	}
	if !allowedTables[table] {
		return true // 未列入的表不做写限制
	}
	var ownerID string
	err := r.db.Table(table).Where("id = ?", id).Pluck("owner_id", &ownerID).Error
	if err != nil || ownerID == "" {
		return true // 无 owner_id 字段的表不做限制
	}
	if scope.Mode == model.DataScopeDept {
		for _, uid := range scope.UserIDs {
			if uid == ownerID {
				return true
			}
		}
		return false
	}
	return ownerID == scope.UserID
}

// GetDeptUserIDs 返回部门内全部启用用户 ID
func (r *Repository) GetDeptUserIDs(deptID string) []string {
	if deptID == "" {
		return nil
	}
	var ids []string
	r.db.Model(&model.User{}).Where("dept_id = ? AND status = 1", deptID).Pluck("id", &ids)
	return ids
}

// GetAllSubDeptIDs 递归获取部门及所有子部门 ID
func (r *Repository) GetAllSubDeptIDs(deptID string) []string {
	if deptID == "" {
		return nil
	}
	result := []string{deptID}
	queue := []string{deptID}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		var childIDs []string
		r.db.Model(&model.Department{}).Where("parent_id = ?", current).Pluck("id", &childIDs)
		for _, cid := range childIDs {
			result = append(result, cid)
			queue = append(queue, cid)
		}
	}
	return result
}

// GetDeptUsersByIDs 返回多个部门内全部启用用户 ID
func (r *Repository) GetDeptUsersByIDs(deptIDs []string) []string {
	if len(deptIDs) == 0 {
		return nil
	}
	var ids []string
	r.db.Model(&model.User{}).Where("dept_id IN ? AND status = 1", deptIDs).Pluck("id", &ids)
	return ids
}

// CountUsersInDept 统计部门下全部用户数（含禁用，用于删除保护）
func (r *Repository) CountUsersInDept(deptID string) int64 {
	var count int64
	r.db.Model(&model.User{}).Where("dept_id = ?", deptID).Count(&count)
	return count
}

// DecommissionUserData 离职一键回收：停用账号 + 批量转移数据给接手人
func (r *Repository) DecommissionUserData(userID, successorID string) error {
	tx := r.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	// 停用账号
	if err := tx.Model(&model.User{}).Where("id = ?", userID).Update("status", 0).Error; err != nil {
		tx.Rollback()
		return err
	}
	// 批量转移 owner_id（仅对有 owner_id 列的表执行）
	ownerTables := []string{
		"customers", "opportunities", "contracts", "orders",
		"support_tickets", "invoices",
	}
	for _, table := range ownerTables {
		// 先检查列是否存在（GORM 对不存在的列会报错）
		if tx.Migrator().HasColumn(table, "owner_id") {
			tx.Table(table).Where("owner_id = ?", userID).Update("owner_id", successorID)
		}
	}
	// 转移指派任务（assigned_to 列）
	taskTables := []string{"project_tasks", "action_items"}
	for _, table := range taskTables {
		if tx.Migrator().HasColumn(table, "assigned_to") {
			tx.Table(table).Where("assigned_to = ?", userID).Update("assigned_to", successorID)
		}
	}
	// 转移审批单中待审批的步骤
	tx.Model(&model.ApprovalStep{}).Where("approver_id = ? AND status = ?", userID, "pending").
		Updates(map[string]interface{}{"approver_id": successorID})
	return tx.Commit().Error
}

// GetUserScope 解析用户数据范围：admin=ALL，否则多角色取最大范围（设计文档 §2.3）
// Sprint7 补强：DEPT 模式递归包含子部门；角色 level ≤ 2 时 DEPT 升级为 ALL_READ。
func (r *Repository) GetUserScope(userID string) Scope {
	user := r.GetUserByID(userID)
	if user == nil {
		return SelfScope(userID)
	}
	if user.IsAdmin {
		return AllScope()
	}
	widest := model.DataScopeSelf
	minLevel := 99
	for _, role := range r.GetUserRoles(userID) {
		if scopeRank(role.DataScope) > scopeRank(widest) {
			widest = role.DataScope
		}
		if role.Level > 0 && role.Level < minLevel {
			minLevel = role.Level
		}
	}
	// level ≤ 2 的高管（CEO/VP）DEPT 自动升级为 ALL_READ
	if widest == model.DataScopeDept && minLevel <= 2 {
		widest = model.DataScopeAllRead
	}
	scope := Scope{Mode: widest, UserID: userID}
	if widest == model.DataScopeDept && user.DeptID != "" {
		// 递归包含子部门用户
		allDeptIDs := r.GetAllSubDeptIDs(user.DeptID)
		ids := r.GetDeptUsersByIDs(allDeptIDs)
		hasSelf := false
		for _, id := range ids {
			if id == userID {
				hasSelf = true
				break
			}
		}
		if !hasSelf {
			ids = append(ids, userID)
		}
		scope.UserIDs = ids
	}
	return scope
}

// ── 部门管理 ──

func (r *Repository) GetDepartments() []model.Department {
	var depts []model.Department
	r.db.Order("created_at ASC").Find(&depts)
	return depts
}

func (r *Repository) CreateDepartment(d model.Department) {
	r.db.Create(&d)
}

func (r *Repository) UpdateDepartment(id string, updates map[string]interface{}) bool {
	result := r.db.Model(&model.Department{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteDepartment(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.Department{})
	return result.RowsAffected > 0
}

// departmentDefinitions 部门种子（与 schema/01_seed.sql 对齐）
func departmentDefinitions() []model.Department {
	return []model.Department{
		{ID: "dept-exec", Name: "总经办", ManagerID: "user-admin"},
		{ID: "dept-sales", Name: "销售管理部", ManagerID: "user-director"},
		{ID: "dept-presales", Name: "售前部", ManagerID: "user-presales"},
		{ID: "dept-delivery", Name: "交付部", ManagerID: "user-pm"},
		{ID: "dept-finance", Name: "财务部"},
	}
}

// ensureDepartments 幂等补齐部门种子，并为种子用户回填部门归属（不覆盖已有设置）
func (r *Repository) ensureDepartments() {
	for _, def := range departmentDefinitions() {
		var count int64
		r.db.Model(&model.Department{}).Where("id = ?", def.ID).Count(&count)
		if count == 0 {
			if err := r.db.Create(&def).Error; err != nil {
				log.Printf("[RBAC] ensure department %s failed: %v", def.ID, err)
			}
		}
	}
	backfill := map[string]string{
		"user-admin": "dept-exec", "user-director": "dept-sales",
		"user-sales1": "dept-sales", "user-sales2": "dept-sales",
		"user-pm": "dept-delivery", "user-presales": "dept-presales",
	}
	for uid, deptID := range backfill {
		r.db.Model(&model.User{}).
			Where("id = ? AND (dept_id IS NULL OR dept_id = '')", uid).
			Update("dept_id", deptID)
	}
}

// ═══════════════════════════════════════════
// 独立权限点与角色权限矩阵（设计文档 §4.2 Layer 1）
// ═══════════════════════════════════════════

type permDef struct {
	Code   string
	Name   string
	Module string
	Action string
}

func permID(code string) string {
	return "perm-" + strings.ReplaceAll(code, ":", "-")
}

// permissionDefinitions 权限点全集（设计文档 §4.2 矩阵 36 项 + 既有模块补充）
func permissionDefinitions() []permDef {
	return []permDef{
		{"lead:view", "查看线索", "lead", "view"},
		{"lead:edit", "编辑线索", "lead", "edit"},
		{"lead:assign", "分配线索", "lead", "assign"},
		{"lead:export", "导出线索", "lead", "export"},
		{"customer:view", "查看客户", "customer", "view"},
		{"customer:edit", "编辑客户", "customer", "edit"},
		{"customer:transfer", "转移客户", "customer", "transfer"},
		{"customer:export", "导出客户", "customer", "export"},
		{"opportunity:view", "查看商机", "opportunity", "view"},
		{"opportunity:edit", "编辑商机", "opportunity", "edit"},
		{"opportunity:approve", "审批商机", "opportunity", "approve"},
		{"presales:view", "查看售前", "presales", "view"},
		{"presales:edit", "编辑售前", "presales", "edit"},
		{"quotation:view", "查看报价", "quotation", "view"},
		{"quotation:edit", "编辑报价", "quotation", "edit"},
		{"quotation:approve", "审批报价", "quotation", "approve"},
		{"bidding:view", "查看招投标", "bidding", "view"},
		{"bidding:edit", "编辑招投标", "bidding", "edit"},
		{"bidding:submit", "提交投标", "bidding", "submit"},
		{"contract:view", "查看合同", "contract", "view"},
		{"contract:edit", "编辑合同", "contract", "edit"},
		{"contract:approve", "审批合同", "contract", "approve"},
		{"contract:sign", "合同用印", "contract", "sign"},
		{"order:view", "查看订单", "order", "view"},
		{"order:edit", "编辑订单", "order", "edit"},
		{"payment:view", "查看回款", "payment", "view"},
		{"payment:edit", "编辑回款", "payment", "edit"},
		{"payment:remind", "回款提醒", "payment", "remind"},
		{"project:view", "查看项目", "project", "view"},
		{"project:edit", "编辑项目", "project", "edit"},
		{"project:approve", "项目验收审批", "project", "approve"},
		{"task:view", "查看任务", "task", "view"},
		{"task:edit", "编辑任务", "task", "edit"},
		{"ticket:view", "查看工单", "ticket", "view"},
		{"ticket:edit", "编辑工单", "ticket", "edit"},
		{"ticket:assign", "分配工单", "ticket", "assign"},
		{"report:view", "查看报表", "report", "view"},
		{"report:export", "导出报表", "report", "export"},
		{"approval:process", "审批处理", "approval", "process"},
		{"admin:user", "用户管理", "admin", "user"},
		{"admin:role", "角色管理", "admin", "role"},
		{"admin:audit", "审计日志", "admin", "audit"},
		{"admin:config", "系统配置", "admin", "config"},
	}
}

// rolePermissionMatrix 14 角色权限矩阵（设计文档 §4.2，逐行转录）
func rolePermissionMatrix() map[string][]string {
	return map[string][]string{
		"admin": {
			"lead:view", "lead:edit", "lead:assign", "lead:export",
			"customer:view", "customer:edit", "customer:transfer", "customer:export",
			"opportunity:view", "opportunity:edit", "opportunity:approve",
			"presales:view", "presales:edit",
			"quotation:view", "quotation:edit", "quotation:approve",
			"bidding:view", "bidding:edit", "bidding:submit",
			"contract:view", "contract:edit", "contract:approve", "contract:sign",
			"order:view", "order:edit",
			"payment:view", "payment:edit", "payment:remind",
			"project:view", "project:edit", "project:approve",
			"task:view", "task:edit",
			"ticket:view", "ticket:edit", "ticket:assign",
			"report:view", "report:export",
			"approval:process",
			"admin:user", "admin:role", "admin:audit", "admin:config",
		},
		"ceo": {
			"lead:view", "lead:export",
			"customer:view", "customer:export",
			"opportunity:view", "opportunity:approve",
			"presales:view",
			"quotation:view", "quotation:approve",
			"bidding:view",
			"contract:view", "contract:approve",
			"order:view",
			"payment:view", "payment:remind",
			"project:view", "project:approve",
			"ticket:view",
			"report:view", "report:export",
			"approval:process",
			"admin:audit",
		},
		"director": {
			"lead:view", "lead:edit", "lead:assign", "lead:export",
			"customer:view", "customer:edit", "customer:transfer", "customer:export",
			"opportunity:view", "opportunity:edit", "opportunity:approve",
			"presales:view", "presales:edit",
			"quotation:view", "quotation:edit", "quotation:approve",
			"bidding:view", "bidding:submit",
			"contract:view", "contract:edit", "contract:approve",
			"payment:view", "payment:remind",
			"report:view", "report:export",
			"approval:process",
		},
		"sales": {
			"lead:view", "lead:edit",
			"customer:view", "customer:edit",
			"opportunity:view", "opportunity:edit",
			"quotation:view", "quotation:edit",
			"contract:view", "contract:edit",
			"payment:remind",
		},
		"pm": {
			"customer:view",
			"contract:view",
			"project:view", "project:edit",
			"task:view", "task:edit",
			"ticket:view", "ticket:assign",
			"report:view",
		},
		"finance": {
			"quotation:view",
			"contract:view",
			"order:view", "order:edit",
			"payment:view", "payment:edit", "payment:remind",
			"report:view", "report:export",
		},
		"presales": {
			"customer:view",
			"opportunity:view", "opportunity:edit",
			"presales:view", "presales:edit",
			"quotation:view", "quotation:edit",
			"bidding:view",
		},
		"marketing": {
			"lead:view", "lead:edit", "lead:assign", "lead:export",
			"report:view",
		},
		"bidding": {
			"bidding:view", "bidding:edit", "bidding:submit",
			"contract:view",
		},
		"legal": {
			"customer:view",
			"bidding:view",
			"contract:view", "contract:edit", "contract:approve",
			"approval:process",
		},
		"ops": {
			"ticket:view", "ticket:edit", "ticket:assign",
		},
		"csm": {
			"customer:view", "customer:edit",
			"opportunity:view",
			"payment:remind",
			"ticket:view", "ticket:edit",
			"report:view",
		},
		"member": {
			"project:view",
			"task:view", "task:edit",
		},
		"customer": {
			"project:view",
			"ticket:view",
		},
	}
}

// ensurePermissions 幂等补齐权限点与角色权限矩阵（只增不删，避免覆盖管理员自定义授权）
func (r *Repository) ensurePermissions() {
	for _, def := range permissionDefinitions() {
		var count int64
		r.db.Model(&model.Permission{}).Where("id = ?", permID(def.Code)).Count(&count)
		if count == 0 {
			p := model.Permission{ID: permID(def.Code), Code: def.Code, Name: def.Name, Module: def.Module, Action: def.Action}
			if err := r.db.Create(&p).Error; err != nil {
				log.Printf("[RBAC] ensure permission %s failed: %v", def.Code, err)
			}
		}
	}
	for roleCode, codes := range rolePermissionMatrix() {
		var role model.Role
		if err := r.db.Where("code = ?", roleCode).First(&role).Error; err != nil {
			continue
		}
		for _, code := range codes {
			rp := model.RolePermission{RoleID: role.ID, PermissionID: permID(code)}
			r.db.Where("role_id = ? AND permission_id = ?", rp.RoleID, rp.PermissionID).FirstOrCreate(&rp)
		}
	}
}

// ═══════════════════════════════════════════
// 字段权限（Layer 3 字段权限与脱敏，设计文档 §4.4）
// ═══════════════════════════════════════════

// fieldPolicyDefinitions 返回预置字段脱敏策略的权威定义（设计文档 §4.4 矩阵）。
// 未枚举的 (module, field, role) 组合默认 VISIBLE；mask_rule 见 schema/01_seed.sql。
func fieldPolicyDefinitions() []model.FieldPolicy {
	type fpDef struct {
		module, field, role, policy, rule string
	}
	defs := []fpDef{
		// customer.phone（客户主电话 + 联系人电话同策略）
		{"customer", "phone", "role-admin", model.FieldPolicyVisible, "phone"},
		{"customer", "phone", "role-ceo", model.FieldPolicyMasked, "phone"},
		{"customer", "phone", "role-director", model.FieldPolicyVisible, "phone"},
		{"customer", "phone", "role-sales", model.FieldPolicyVisible, "phone"},
		{"customer", "phone", "role-pm", model.FieldPolicyMasked, "phone"},
		{"customer", "phone", "role-finance", model.FieldPolicyHidden, "phone"},
		// customer.email（客户联系人邮箱）
		{"customer", "email", "role-admin", model.FieldPolicyVisible, "email"},
		{"customer", "email", "role-ceo", model.FieldPolicyMasked, "email"},
		{"customer", "email", "role-director", model.FieldPolicyVisible, "email"},
		{"customer", "email", "role-sales", model.FieldPolicyVisible, "email"},
		{"customer", "email", "role-pm", model.FieldPolicyMasked, "email"},
		{"customer", "email", "role-finance", model.FieldPolicyHidden, "email"},
		// quotation.cost（成本估算 totalCost 及成本构成）
		{"quotation", "cost", "role-admin", model.FieldPolicyVisible, "amount"},
		{"quotation", "cost", "role-ceo", model.FieldPolicyVisible, "amount"},
		{"quotation", "cost", "role-director", model.FieldPolicyVisible, "amount"},
		{"quotation", "cost", "role-sales", model.FieldPolicyHidden, "amount"},
		{"quotation", "cost", "role-pm", model.FieldPolicyHidden, "amount"},
		{"quotation", "cost", "role-finance", model.FieldPolicyVisible, "amount"},
		// quotation.margin（成本估算利润率 profitRate）
		{"quotation", "margin", "role-admin", model.FieldPolicyVisible, "amount"},
		{"quotation", "margin", "role-ceo", model.FieldPolicyVisible, "amount"},
		{"quotation", "margin", "role-director", model.FieldPolicyVisible, "amount"},
		{"quotation", "margin", "role-sales", model.FieldPolicyHidden, "amount"},
		{"quotation", "margin", "role-pm", model.FieldPolicyHidden, "amount"},
		{"quotation", "margin", "role-finance", model.FieldPolicyVisible, "amount"},
		// contract.penalty_terms（合同条款文本 terms）
		{"contract", "penalty_terms", "role-admin", model.FieldPolicyVisible, "text"},
		{"contract", "penalty_terms", "role-ceo", model.FieldPolicyVisible, "text"},
		{"contract", "penalty_terms", "role-director", model.FieldPolicyMasked, "text"},
		{"contract", "penalty_terms", "role-sales", model.FieldPolicyHidden, "text"},
		{"contract", "penalty_terms", "role-pm", model.FieldPolicyHidden, "text"},
		{"contract", "penalty_terms", "role-finance", model.FieldPolicyHidden, "text"},
		// payment.bank_account（回款记录收款账号）
		{"payment", "bank_account", "role-admin", model.FieldPolicyVisible, "bank_card"},
		{"payment", "bank_account", "role-ceo", model.FieldPolicyMasked, "bank_card"},
		{"payment", "bank_account", "role-director", model.FieldPolicyHidden, "bank_card"},
		{"payment", "bank_account", "role-sales", model.FieldPolicyHidden, "bank_card"},
		{"payment", "bank_account", "role-pm", model.FieldPolicyHidden, "bank_card"},
		{"payment", "bank_account", "role-finance", model.FieldPolicyVisible, "bank_card"},
	}
	policies := make([]model.FieldPolicy, 0, len(defs))
	for _, d := range defs {
		policies = append(policies, model.FieldPolicy{
			ID:        "fp-" + d.module + "-" + strings.ReplaceAll(d.field, "_", "-") + "-" + strings.TrimPrefix(d.role, "role-"),
			Module:    d.module,
			FieldName: d.field,
			RoleID:    d.role,
			Policy:    d.policy,
			MaskRule:  d.rule,
		})
	}
	return policies
}

// ensureFieldPolicies 幂等补齐字段权限策略种子（只增不删，避免覆盖管理员自定义策略）
func (r *Repository) ensureFieldPolicies() {
	for _, fp := range fieldPolicyDefinitions() {
		existing := model.FieldPolicy{}
		result := r.db.Where("module = ? AND field_name = ? AND role_id = ?", fp.Module, fp.FieldName, fp.RoleID).First(&existing)
		if result.Error != nil {
			if err := r.db.Create(&fp).Error; err != nil {
				log.Printf("[RBAC] ensure field policy %s/%s/%s failed: %v", fp.Module, fp.FieldName, fp.RoleID, err)
			}
		}
	}
}

// fieldPolicyRank 策略宽松度排序（多角色取最宽松，与功能权限并集一致）
func fieldPolicyRank(policy string) int {
	switch policy {
	case model.FieldPolicyVisible:
		return 2
	case model.FieldPolicyMasked:
		return 1
	default: // HIDDEN / 未知
		return 0
	}
}

// GetUserFieldPolicies 解析用户在指定模块的字段策略：field_name → policy/mask_rule。
// admin 或未配置策略时返回 nil（全部明文可见）；多角色取最宽松（VISIBLE > MASKED > HIDDEN）。
// 返回 map 中每个字段的策略取自 field_policies.policy，mask_rule 通过 GetFieldMaskRule 获取。
func (r *Repository) GetUserFieldPolicies(userID, module string) map[string]string {
	user := r.GetUserByID(userID)
	if user != nil && user.IsAdmin {
		return nil
	}
	roles := r.GetUserRoles(userID)
	if len(roles) == 0 {
		return map[string]string{}
	}
	roleIDs := make([]string, 0, len(roles))
	for _, role := range roles {
		roleIDs = append(roleIDs, role.ID)
	}
	var policies []model.FieldPolicy
	r.db.Where("module = ? AND role_id IN ?", module, roleIDs).Find(&policies)
	merged := map[string]string{}
	for _, fp := range policies {
		existing, ok := merged[fp.FieldName]
		// 首条策略直接写入（HIDDEN 的宽松度为 0，不能与缺省空值比较）
		if !ok || fieldPolicyRank(fp.Policy) > fieldPolicyRank(existing) {
			merged[fp.FieldName] = fp.Policy
		}
	}
	return merged
}

// GetFieldMaskRule 返回 (module, field) 预置的脱敏规则（取任一角色配置，规则与角色无关）
func (r *Repository) GetFieldMaskRule(module, field string) string {
	var fp model.FieldPolicy
	if err := r.db.Where("module = ? AND field_name = ?", module, field).First(&fp).Error; err != nil {
		return "text"
	}
	if fp.MaskRule == "" {
		return "text"
	}
	return fp.MaskRule
}

// ═══════════════════════════════════════════
// Business Data — Read
// ═══════════════════════════════════════════

func (r *Repository) GetCustomers(s Scope) []model.Customer {
	var customers []model.Customer
	query := applyOwnerScope(r.db.Where("COALESCE(status,'') <> ?", "merged").Order("created_at DESC"), "owner_id", s)
	query.Find(&customers)
	if len(customers) == 0 {
		return customers
	}
	// 批量加载关系数据，避免 N+1 查询
	r.loadCustomerJSONBatch(customers)
	return customers
}

func (r *Repository) GetCustomer(id string) *model.Customer {
	return r.GetCustomerOwnedBy(id, AllScope())
}

func (r *Repository) GetCustomerOwnedBy(id string, s Scope) *model.Customer {
	var cust model.Customer
	query := applyOwnerScope(r.db.Where("id = ?", id), "owner_id", s)
	if err := query.First(&cust).Error; err != nil {
		return nil
	}
	r.loadCustomerJSON(&cust)
	return &cust
}

func (r *Repository) GetOpportunities(s Scope) []model.Opportunity {
	var opps []model.Opportunity
	query := applyOwnerScope(r.db.Order("created_at DESC"), "owner_id", s)
	query.Find(&opps)
	return opps
}

func (r *Repository) GetOpportunity(id string) *model.Opportunity {
	return r.GetOpportunityOwnedBy(id, AllScope())
}

func (r *Repository) GetOpportunityOwnedBy(id string, s Scope) *model.Opportunity {
	var opp model.Opportunity
	query := applyOwnerScope(r.db.Where("id = ?", id), "owner_id", s)
	if err := query.First(&opp).Error; err != nil {
		return nil
	}
	return &opp
}

func (r *Repository) GetContracts(s Scope) []model.Contract {
	var contracts []model.Contract
	query := applyOwnerScope(r.db.Order("created_at DESC"), "owner_id", s)
	query.Find(&contracts)
	for i := range contracts {
		r.loadContractJSON(&contracts[i])
	}
	return contracts
}

func (r *Repository) GetContract(id string) *model.Contract {
	return r.GetContractOwnedBy(id, AllScope())
}

func (r *Repository) GetContractOwnedBy(id string, s Scope) *model.Contract {
	var cont model.Contract
	query := applyOwnerScope(r.db.Where("id = ?", id), "owner_id", s)
	if err := query.First(&cont).Error; err != nil {
		return nil
	}
	r.loadContractJSON(&cont)
	return &cont
}

func (r *Repository) GetTodos() []model.Todo {
	var todos []model.Todo
	r.db.Order("done ASC, due ASC, id ASC").Find(&todos)
	return todos
}

func (r *Repository) GetActivities() []model.Activity {
	var activities []model.Activity
	r.db.Order("id DESC").Limit(50).Find(&activities)
	return activities
}

// GetActivitiesByScope 根据数据范围过滤活动记录
func (r *Repository) GetActivitiesByScope(scope Scope) []model.Activity {
	var activities []model.Activity
	query := r.db.Order("id DESC").Limit(50)
	switch scope.Mode {
	case model.DataScopeSelf:
		query = query.Where("user_id = ?", scope.UserID)
	case model.DataScopeDept:
		if len(scope.UserIDs) > 0 {
			query = query.Where("user_id IN ?", scope.UserIDs)
		}
	}
	query.Find(&activities)
	return activities
}

func (r *Repository) GetApprovals() []model.Approval {
	var approvals []model.Approval
	r.db.Order("created_at DESC").Find(&approvals)
	return approvals
}

func (r *Repository) GetApprovalsByStatus(status string) []model.Approval {
	var approvals []model.Approval
	if status == "" {
		r.db.Order("created_at DESC").Find(&approvals)
	} else {
		r.db.Where("status = ?", status).Order("created_at DESC").Find(&approvals)
	}
	return approvals
}

// GetApprovalsInvolved 审批列表数据范围：仅返回用户参与的审批
// （本人提交，或本人是任一步骤的审批人/受托人），防止普通用户全表可见（P1 数据范围修复）。
func (r *Repository) GetApprovalsInvolved(userID, status string) []model.Approval {
	stepQ := r.db.Model(&model.ApprovalStep{}).Select("approval_id").Where("approver_id = ?", userID)
	q := r.db.Where("applicant_id = ? OR id IN (?)", userID, stepQ)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var approvals []model.Approval
	q.Order("created_at DESC").Find(&approvals)
	return approvals
}

func (r *Repository) GetApprovalByID(id string) *model.Approval {
	var approval model.Approval
	if err := r.db.Where("id = ?", id).First(&approval).Error; err != nil {
		return nil
	}
	return &approval
}

func (r *Repository) CreateApproval(a model.Approval) error {
	return r.db.Create(&a).Error
}

func (r *Repository) UpdateApprovalStatus(id, status, comment, approverID, approverName string) bool {
	updates := map[string]interface{}{
		"status":        status,
		"comment":       comment,
		"approver_id":   approverID,
		"approver_name": approverName,
		"updated_at":    time.Now(),
	}
	result := r.db.Model(&model.Approval{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

// UpdateApprovalStatusCAS 审批状态 CAS：仅当当前状态为 from 时才推进到 to，
// 防止双人同时审批/双击重复推进导致业务动作重复执行（P1 并发竞态修复）。
func (r *Repository) UpdateApprovalStatusCAS(id, from, to, comment, approverID, approverName string) bool {
	updates := map[string]interface{}{
		"status":        to,
		"comment":       comment,
		"approver_id":   approverID,
		"approver_name": approverName,
		"updated_at":    time.Now(),
	}
	return r.db.Model(&model.Approval{}).Where("id = ? AND status = ?", id, from).Updates(updates).RowsAffected > 0
}

func (r *Repository) RemoveApproval(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.Approval{})
	return result.RowsAffected > 0
}

// UpdateApproval 通用更新审批字段
func (r *Repository) UpdateApproval(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now()
	return r.db.Model(&model.Approval{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// MoveOpportunityStage updates opportunity stage and probability atomically
func (r *Repository) MoveOpportunityStage(id, stage string) bool {
	stages := model.GetOpportunityStages()
	var prob int
	for _, s := range stages {
		if s.Key == stage {
			prob = s.Probability
			break
		}
	}
	updates := map[string]interface{}{
		"stage":            stage,
		"probability":      prob,
		"stage_entered_at": time.Now().Format("2006-01-02"), // #108 停留预警基准
		"stage_days":       0,
	}
	if stage != "closed_won" && stage != "closed_lost" {
		updates["stall_alert_level"] = "none"
	}
	result := r.db.Model(&model.Opportunity{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) ToggleTodo(id string) {
	var todo model.Todo
	if err := r.db.Where("id = ?", id).First(&todo).Error; err != nil {
		return
	}
	r.db.Model(&todo).Update("done", !todo.Done)
}

// contractManualTransitions P1 状态机收敛：合同手工推进（advance 端点）的显式转移表，
// 替代原固定数组盲推。draft→pending 由提审端点、pending→approved 由审批回调写入，
// 均不在手工推进范围内；电子签 sealing→signed 由 CompleteESign 的 CAS 完成（handler 侧另行守卫）。
var contractManualTransitions = map[string][]string{
	"draft":      {},
	"pending":    {},
	"approved":   {"sealing"},
	"sealing":    {"signed"},
	"signed":     {"completed"},
	"completed":  {},
	"terminated": {},
}

// AdvanceContractStatus 按显式转移表推进合同状态，返回是否真正推进（CAS 失败=false）。
func (r *Repository) AdvanceContractStatus(id string) bool {
	var cont model.Contract
	if err := r.db.Where("id = ?", id).First(&cont).Error; err != nil {
		return false
	}
	next := ""
	for _, to := range contractManualTransitions[cont.Status] {
		next = to
		break
	}
	if next == "" {
		return false
	}
	// L4：CAS 推进（WHERE status=当前态），并发双击仅一方生效
	return r.db.Model(&model.Contract{}).Where("id = ? AND status = ?", id, cont.Status).
		Update("status", next).RowsAffected > 0
}

// CASContractStatus 指定 from→to 的 CAS 状态推进（电子签完成 sealing→signed 等）。
func (r *Repository) CASContractStatus(id, from, to string) bool {
	return r.db.Model(&model.Contract{}).Where("id = ? AND status = ?", id, from).
		Update("status", to).RowsAffected > 0
}

// ═══════════════════════════════════════════
// 业务编号引擎（并发安全：事务 + 行锁原子递增）
// ═══════════════════════════════════════════

// NextBizNumber 返回 bizType 在 period 内的下一个流水号（从 1 开始）。
// period 形如 "20260804"（日）或 "202608"（月），由调用方决定编号格式。
func (r *Repository) NextBizNumber(bizType, period string) int {
	next := 1
	_ = r.db.Transaction(func(tx *gorm.DB) error {
		var seq model.NumberSequence
		err := tx.Where("biz_type = ? AND period = ?", bizType, period).
			Clauses(clause.Locking{Strength: "UPDATE"}).First(&seq).Error
		if err != nil {
			seq = model.NumberSequence{BizType: bizType, Period: period, LastValue: 1}
			if cErr := tx.Create(&seq).Error; cErr != nil {
				return cErr
			}
			next = 1
			return nil
		}
		next = seq.LastValue + 1
		return tx.Model(&model.NumberSequence{}).
			Where("biz_type = ? AND period = ?", bizType, period).
			Update("last_value", next).Error
	})
	return next
}

// ═══════════════════════════════════════════
// Customer CRUD
// ═══════════════════════════════════════════

func (r *Repository) CreateCustomer(c *model.Customer) error {
	if c.ID == "" {
		c.ID = fmt.Sprintf("cust-%d", time.Now().UnixNano())
	}
	if c.LifecycleStage == "" {
		c.LifecycleStage = "new"
	}
	if c.CustNumber == "" {
		// CUS-YYYYMMDD-XXX（事项#51 编号规则，并发安全）
		day := time.Now().Format("20060102")
		c.CustNumber = fmt.Sprintf("CUS-%s-%03d", day, r.NextBizNumber("customer", day))
	}
	if c.UpdatedAt == "" {
		c.UpdatedAt = time.Now().Format("2006-01-02 15:04")
	}
	c.ContactsJSON = marshalToString(c.Contacts)
	c.FollowUpsJSON = marshalToString(c.FollowUps)
	c.TagsJSON = marshalToString(c.Tags)
	c.CompletedJSON = marshalToString(c.CompletedFields)
	c.ContactRelationsJSON = marshalToString(c.ContactRelations)
	c.DepartmentsJSON = marshalToString(c.Departments)
	if c.BusinessInsight != nil {
		c.BusinessInsightJSON = marshalToString(c.BusinessInsight)
	}
	c.ChurnSignalsJSON = marshalToString(c.ChurnSignals)
	if c.Completeness == 0 {
		c.Completeness = calculateCompleteness(c)
	}
	// P0-6/P2：写入错误上抛，禁止静默丢客户（线索转化等联动依赖该结果）
	if err := r.db.Create(c).Error; err != nil {
		return err
	}
	// P2 JSONB 关系化：携带的内嵌联系人/跟进同步落关系表（种子/导入兼容）
	if len(c.Contacts) > 0 || len(c.FollowUps) > 0 {
		r.syncCustomerRelFromArrays(c.ID, c.Contacts, c.FollowUps)
	}
	return nil
}

// CountContractDependencies P2：合同删除前依赖检查（订单/发票/回款计划/应收/项目），
// 防止删除后产生孤儿数据
func (r *Repository) CountContractDependencies(contractID string) map[string]int64 {
	deps := map[string]int64{}
	var orders, invoices, plans, receivables, projects int64
	r.db.Model(&model.Order{}).Where("contract_id = ?", contractID).Count(&orders)
	r.db.Model(&model.Invoice{}).Where("contract_id = ?", contractID).Count(&invoices)
	r.db.Model(&model.ContractPaymentPlan{}).Where("contract_id = ?", contractID).Count(&plans)
	r.db.Model(&model.AccountsReceivable{}).Where("contract_id = ?", contractID).Count(&receivables)
	r.db.Model(&model.Project{}).Where("contract_id = ?", contractID).Count(&projects)
	deps["orders"], deps["invoices"], deps["plans"], deps["receivables"], deps["projects"] =
		orders, invoices, plans, receivables, projects
	return deps
}

// CustomerNameExists 客户名称判重（导入去重 / 场景六冷启动规则）
func (r *Repository) CustomerNameExists(name string) bool {
	var count int64
	r.db.Model(&model.Customer{}).Where("name = ?", name).Count(&count)
	return count > 0
}

// FindCustomerIDByName 按名称精确查找客户 ID（导入联系人时关联客户）
func (r *Repository) FindCustomerIDByName(name string) (string, bool) {
	var cust model.Customer
	if err := r.db.Select("id").Where("name = ?", name).First(&cust).Error; err != nil {
		return "", false
	}
	return cust.ID, true
}

// ProductDuplicateHit 产品导入判重（编码或名称命中）
func (r *Repository) ProductDuplicateHit(code, name string) bool {
	var count int64
	q := r.db.Model(&model.Product{})
	if code != "" {
		q = q.Where("product_code = ? OR name = ?", code, name)
	} else {
		q = q.Where("name = ?", name)
	}
	q.Count(&count)
	return count > 0
}

func (r *Repository) UpdateCustomer(id string, updates map[string]interface{}) bool {
	if tagsRaw, ok := updates["tags"]; ok {
		updates["tags"] = marshalToString(tagsRaw)
	}
	if cfRaw, ok := updates["completedFields"]; ok {
		updates["completed_fields"] = marshalToString(cfRaw)
		delete(updates, "completedFields")
	}
	if contactsRaw, ok := updates["contacts"]; ok {
		// P2 JSONB 关系化：contacts 改为关系表全量重写（原 JSONB 列停用）
		var cts []model.Contact
		b, _ := json.Marshal(contactsRaw)
		_ = json.Unmarshal(b, &cts)
		r.syncCustomerRelFromArrays(id, cts, r.getFollowUpsRel(id))
		delete(updates, "contacts")
	}
	if fuRaw, ok := updates["followUps"]; ok {
		var fus []model.FollowUp
		b, _ := json.Marshal(fuRaw)
		_ = json.Unmarshal(b, &fus)
		r.syncCustomerRelFromArrays(id, r.getContactsRel(id), fus)
		delete(updates, "followUps")
	}
	if relRaw, ok := updates["contactRelations"]; ok {
		updates["contact_relations"] = marshalToString(relRaw)
		delete(updates, "contactRelations")
	}
	if deptRaw, ok := updates["departments"]; ok {
		// departments 键名与列名一致，就地序列化即可，勿 delete
		updates["departments"] = marshalToString(deptRaw)
	}
	if insightRaw, ok := updates["businessInsight"]; ok {
		updates["business_insight"] = marshalToString(insightRaw)
		delete(updates, "businessInsight")
	}
	if sigRaw, ok := updates["churnSignals"]; ok {
		updates["churn_signals"] = marshalToString(sigRaw)
		delete(updates, "churnSignals")
	}

	// Always bump updated_at
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")

	result := r.db.Model(&model.Customer{}).Where("id = ?", id).Updates(updates)
	if result.RowsAffected == 0 {
		return false
	}

	// Recalculate completeness if relevant fields changed
	recalcFields := []string{"name", "industry", "industry_sub", "region", "type", "level", "tier",
		"website", "phone", "owner", "lifecycle_stage", "source", "tags", "contacts"}
	shouldRecalc := false
	for _, k := range recalcFields {
		if _, ok := updates[k]; ok {
			shouldRecalc = true
			break
		}
	}
	if shouldRecalc {
		var cust model.Customer
		if err := r.db.Where("id = ?", id).First(&cust).Error; err == nil {
			r.loadCustomerJSON(&cust)
			cust.Completeness = calculateCompleteness(&cust)
			r.db.Model(&model.Customer{}).Where("id = ?", id).Update("completeness", cust.Completeness)
		}
	}

	return true
}

func (r *Repository) DeleteCustomer(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.Customer{})
	return result.RowsAffected > 0
}

// CheckCustomerDuplicate checks for duplicate customers by name similarity
func (r *Repository) CheckCustomerDuplicate(name string) ([]model.Customer, bool) {
	var custs []model.Customer
	r.db.Where("name = ?", name).Find(&custs)
	if len(custs) > 0 {
		for i := range custs {
			r.loadCustomerJSON(&custs[i])
		}
		return custs, true
	}
	// Fuzzy: name contains substring
	r.db.Where("name LIKE ?", "%"+name+"%").Find(&custs)
	if len(custs) > 1 {
		for i := range custs {
			r.loadCustomerJSON(&custs[i])
		}
		return custs, true
	}
	return nil, false
}

// MergeCustomers merges source into target, returning updated target
func (r *Repository) MergeCustomers(sourceID, targetID string) (*model.Customer, error) {
	var source, target model.Customer
	if err := r.db.Where("id = ?", sourceID).First(&source).Error; err != nil {
		return nil, err
	}
	if err := r.db.Where("id = ?", targetID).First(&target).Error; err != nil {
		return nil, err
	}
	r.loadCustomerJSON(&source)
	r.loadCustomerJSON(&target)
	// Merge contacts (dedup by name+phone)
	contactSet := make(map[string]bool)
	for _, c := range target.Contacts {
		contactSet[c.Name+c.Phone] = true
	}
	for _, c := range source.Contacts {
		if !contactSet[c.Name+c.Phone] {
			target.Contacts = append(target.Contacts, c)
		}
	}
	// Merge followUps
	target.FollowUps = append(target.FollowUps, source.FollowUps...)
	// Merge tags
	tagSet := make(map[string]bool)
	for _, t := range target.Tags {
		tagSet[t] = true
	}
	for _, t := range source.Tags {
		if !tagSet[t] {
			target.Tags = append(target.Tags, t)
		}
	}
	// Update target
	target.TagsJSON = marshalToString(target.Tags)
	target.ContactsJSON = marshalToString(target.Contacts)
	target.FollowUpsJSON = marshalToString(target.FollowUps)
	target.MergeSourceID = sourceID
	target.MergedAt = time.Now().Format("2006-01-02")
	target.UpdatedAt = time.Now().Format("2006-01-02")
	target.Completeness = calculateCompleteness(&target)
	r.db.Save(&target)
	// P2 JSONB 关系化：合并后全量重写目标客户关系表，并清空源客户行
	r.syncCustomerRelFromArrays(targetID, target.Contacts, target.FollowUps)
	r.db.Where("customer_id = ?", sourceID).Delete(&model.CustomerContact{})
	r.db.Where("customer_id = ?", sourceID).Delete(&model.CustomerFollowUpRecord{})
	// 迁移商机与附件归属，并标记源客户为 merged（#60）
	r.MigrateOpportunitiesToCustomer(sourceID, targetID)
	r.MigrateAttachments("customer", sourceID, targetID)
	r.MarkCustomerMerged(sourceID, targetID)
	return &target, nil
}

// calculateCompleteness calculates customer profile completeness (0-100)
func calculateCompleteness(c *model.Customer) int {
	fields := []bool{
		c.Name != "",
		c.Industry != "",
		c.Region != "",
		c.Type != "",
		c.Level != "" || c.Tier != "",
		c.Website != "",
		c.Phone != "",
		c.Owner != "",
		len(c.Contacts) > 0,
		len(c.Tags) > 0,
		c.Tier != "",
		c.LifecycleStage != "",
		c.Source != "",
		c.CreditCode != "",
		c.IndustrySub != "",
	}
	filled := 0
	for _, f := range fields {
		if f {
			filled++
		}
	}
	return filled * 100 / len(fields)
}

// CalcCustomerCompleteness 导出档案完善度并重算入库（#59）
func (r *Repository) CalcCustomerCompleteness(id string) int {
	cust := r.GetCustomer(id)
	if cust == nil {
		return 0
	}
	score := calculateCompleteness(cust)
	r.db.Model(&model.Customer{}).Where("id = ?", id).Update("completeness", score)
	return score
}

// calculateCustomerHealth computes health score 0-100 based on:
// Follow-up recency (30%) + Activity level (30%) + Active opportunities (20%) + Completeness (20%)
func (r *Repository) calculateCustomerHealth(cust *model.Customer) int {
	cfg := r.GetHealthScoreConfig()
	cw, fw, aw, ow := cfg.CompletenessWeight, cfg.FollowUpWeight, cfg.ActivityWeight, cfg.OpportunityWeight
	if cw+fw+aw+ow == 0 {
		cw, fw, aw, ow = 20, 30, 30, 20
	}
	fuThresholds := parseInts(cfg.FollowUpThresholds, []int{7, 14, 30, 60})
	actThresholds := parseInts(cfg.ActivityThresholds, []int{10, 5, 2})

	score := 0

	// 1. Completeness
	comp := calculateCompleteness(cust)
	score += comp * cw / 100

	// 2. Follow-up recency
	if len(cust.FollowUps) > 0 {
		latest := latestFollowUpDate(cust.FollowUps)
		daysSince := daysBetween(latest, time.Now().Format("2006-01-02"))
		switch {
		case daysSince <= fuThresholds[0]:
			score += fw
		case daysSince <= fuThresholds[1]:
			score += fw * 75 / 100
		case daysSince <= fuThresholds[2]:
			score += fw * 50 / 100
		case daysSince <= fuThresholds[3]:
			score += fw * 25 / 100
		default:
			score += fw * 7 / 100
		}
	}

	// 3. Activity level
	recentCount := 0
	cutoff := time.Now().AddDate(0, 0, -90).Format("2006-01-02")
	for _, fu := range cust.FollowUps {
		if fu.Date >= cutoff {
			recentCount++
		}
	}
	switch {
	case recentCount >= actThresholds[0]:
		score += aw
	case recentCount >= actThresholds[1]:
		score += aw * 66 / 100
	case recentCount >= actThresholds[2]:
		score += aw * 33 / 100
	case recentCount >= 1:
		score += aw * 16 / 100
	}

	// 4. Active opportunities
	var oppCount int64
	r.db.Model(&model.Opportunity{}).Where("customer_id = ? AND stage NOT IN (?, ?)", cust.ID, "closed_won", "closed_lost").Count(&oppCount)
	switch {
	case oppCount >= 3:
		score += ow
	case oppCount >= 2:
		score += ow * 70 / 100
	case oppCount >= 1:
		score += ow * 40 / 100
	}

	// 5. Satisfaction adjustment (#29)：近 90 天已评分工单的平均满意度纳入健康分
	var satScores []int
	satCutoff := time.Now().AddDate(0, 0, -90).Format(time.RFC3339)
	r.db.Model(&model.SupportTicket{}).
		Where("customer_id = ? AND satisfaction_score > 0 AND updated_at >= ?", cust.ID, satCutoff).
		Pluck("satisfaction_score", &satScores)
	if len(satScores) > 0 {
		sum := 0
		for _, s := range satScores {
			sum += s
		}
		avg := float64(sum) / float64(len(satScores))
		switch {
		case avg <= 2:
			score -= 15
		case avg < 3.5:
			score -= 8
		case avg >= 4.5:
			score += 5
		}
	}

	if score > 100 {
		score = 100
	}
	if score < 0 {
		score = 0
	}
	return score
}

func parseInts(s string, defaults []int) []int {
	if s == "" {
		return defaults
	}
	parts := strings.Split(s, ",")
	result := make([]int, len(parts))
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if v, err := strconv.Atoi(p); err == nil {
			result[i] = v
		} else if i < len(defaults) {
			result[i] = defaults[i]
		}
	}
	for len(result) < len(defaults) {
		result = append(result, defaults[len(result)])
	}
	return result
}

func (r *Repository) GetHealthScoreConfig() model.HealthScoreConfig {
	var cfg model.HealthScoreConfig
	if r.db.First(&cfg).Error == nil {
		return cfg
	}
	cfg = model.HealthScoreConfig{
		ID:                 "default",
		CompletenessWeight: 20,
		FollowUpWeight:     30,
		ActivityWeight:     30,
		OpportunityWeight:  20,
		FollowUpThresholds: "7,14,30,60",
		ActivityThresholds: "10,5,2",
	}
	r.db.Create(&cfg)
	return cfg
}

func (r *Repository) UpdateHealthScoreConfig(updates map[string]interface{}) {
	cfg := r.GetHealthScoreConfig()
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	r.db.Model(&cfg).Updates(updates)
}

// recalcLifecycleStage determines and updates lifecycle stage based on data signals
func (r *Repository) recalcLifecycleStage(cust *model.Customer) string {
	stage := cust.LifecycleStage
	if stage == "" {
		stage = "new"
	}

	// Count active opportunities
	var oppCount int64
	r.db.Model(&model.Opportunity{}).Where("customer_id = ? AND stage NOT IN (?, ?)", cust.ID, "closed_won", "closed_lost").Count(&oppCount)

	// Count won deals
	var wonCount int64
	r.db.Model(&model.Opportunity{}).Where("customer_id = ? AND stage = ?", cust.ID, "closed_won").Count(&wonCount)

	// Days since last follow-up
	daysSinceLastFU := 999
	if len(cust.FollowUps) > 0 {
		daysSinceLastFU = daysBetween(latestFollowUpDate(cust.FollowUps), time.Now().Format("2006-01-02"))
	}

	newStage := stage
	switch {
	case wonCount > 0 && oppCount > 0:
		newStage = "mature"
	case wonCount > 0:
		newStage = "mature"
	case oppCount > 0:
		newStage = "growth"
	case daysSinceLastFU > 180 && stage == "mature":
		newStage = "decline"
	case daysSinceLastFU > 365 && stage == "decline":
		newStage = "lost"
	case daysSinceLastFU <= 30 && (stage == "lost" || stage == "decline"):
		newStage = "growth" // re-engaged → win-back
	case stage == "new" && (oppCount > 0 || len(cust.FollowUps) >= 3):
		newStage = "growth"
	default:
		newStage = stage
	}

	if newStage != stage {
		r.db.Model(&model.Customer{}).Where("id = ?", cust.ID).Update("lifecycle_stage", newStage)
	}
	return newStage
}

// CustomerPortrait aggregates all customer data for 360° view
type CustomerPortrait struct {
	Customer        model.Customer `json:"customer"`
	Completeness    int            `json:"completeness"`
	HealthScore     int            `json:"healthScore"`
	HealthBreakdown map[string]int `json:"healthBreakdown"`
	LifecycleStage  string         `json:"lifecycleStage"`
	ActiveOpps      int            `json:"activeOpps"`
	WonOpps         int            `json:"wonOpps"`
	ContactCount    int            `json:"contactCount"`
	KeyContactCount int            `json:"keyContactCount"`
	FollowUpCount   int            `json:"followUpCount"`
	LastFollowUp    string         `json:"lastFollowUp,omitempty"`
	Tags            []string       `json:"tags"`
}

// GetCustomerPortrait builds a 360° portrait of a customer
func (r *Repository) GetCustomerPortrait(id string) (*CustomerPortrait, error) {
	cust := r.GetCustomer(id)
	if cust == nil {
		return nil, fmt.Errorf("customer not found")
	}

	// Recalc health & lifecycle
	health := r.calculateCustomerHealth(cust)
	stage := r.recalcLifecycleStage(cust)

	// Update stored healthScore if it changed
	if cust.HealthScore != health {
		r.db.Model(&model.Customer{}).Where("id = ?", id).Update("health_score", health)
	}

	// Compute health breakdown
	breakdown := map[string]int{
		"completeness":  calculateCompleteness(cust) * 20 / 100,
		"followUp":      0,
		"activity":      0,
		"opportunities": 0,
	}
	if len(cust.FollowUps) > 0 {
		daysSince := daysBetween(latestFollowUpDate(cust.FollowUps), time.Now().Format("2006-01-02"))
		if daysSince <= 7 {
			breakdown["followUp"] = 30
		} else if daysSince <= 14 {
			breakdown["followUp"] = 22
		} else if daysSince <= 30 {
			breakdown["followUp"] = 15
		} else if daysSince <= 60 {
			breakdown["followUp"] = 8
		} else {
			breakdown["followUp"] = 2
		}
	}
	recentCount := 0
	cutoff := time.Now().AddDate(0, 0, -90).Format("2006-01-02")
	for _, fu := range cust.FollowUps {
		if fu.Date >= cutoff {
			recentCount++
		}
	}
	if recentCount >= 10 {
		breakdown["activity"] = 30
	} else if recentCount >= 5 {
		breakdown["activity"] = 20
	} else if recentCount >= 2 {
		breakdown["activity"] = 10
	} else if recentCount >= 1 {
		breakdown["activity"] = 5
	}

	var oppCount int64
	r.db.Model(&model.Opportunity{}).Where("customer_id = ? AND stage NOT IN (?, ?)", id, "closed_won", "closed_lost").Count(&oppCount)
	if oppCount >= 3 {
		breakdown["opportunities"] = 20
	} else if oppCount >= 2 {
		breakdown["opportunities"] = 14
	} else if oppCount >= 1 {
		breakdown["opportunities"] = 8
	}

	// Count won opps
	var wonCount int64
	r.db.Model(&model.Opportunity{}).Where("customer_id = ? AND stage = ?", id, "closed_won").Count(&wonCount)

	// Key contacts
	keyCount := 0
	for _, c := range cust.Contacts {
		if c.IsKeyContact {
			keyCount++
		}
	}

	lastFU := ""
	if len(cust.FollowUps) > 0 {
		lastFU = latestFollowUpDate(cust.FollowUps)
	}

	return &CustomerPortrait{
		Customer:        *cust,
		Completeness:    calculateCompleteness(cust),
		HealthScore:     health,
		HealthBreakdown: breakdown,
		LifecycleStage:  stage,
		ActiveOpps:      int(oppCount),
		WonOpps:         int(wonCount),
		ContactCount:    len(cust.Contacts),
		KeyContactCount: keyCount,
		FollowUpCount:   len(cust.FollowUps),
		LastFollowUp:    lastFU,
		Tags:            cust.Tags,
	}, nil
}

// RecalcCustomerHealth recalculates health score and lifecycle for a customer
func (r *Repository) RecalcCustomerHealth(id string) error {
	cust := r.GetCustomer(id)
	if cust == nil {
		return fmt.Errorf("customer not found")
	}
	health := r.calculateCustomerHealth(cust)
	stage := r.recalcLifecycleStage(cust)
	updates := map[string]interface{}{
		"health_score":    health,
		"lifecycle_stage": stage,
	}
	r.db.Model(&model.Customer{}).Where("id = ?", id).Updates(updates)
	return nil
}

// daysBetween calculates days between two date strings (YYYY-MM-DD)
func daysBetween(d1, d2 string) int {
	t1, _ := time.Parse("2006-01-02", d1)
	t2, _ := time.Parse("2006-01-02", d2)
	return int(t2.Sub(t1).Hours() / 24)
}

// ═══════════════════════════════════════════
// Opportunity CRUD
// ═══════════════════════════════════════════

func (r *Repository) CreateOpportunity(o *model.Opportunity) error {
	// opp_number 带唯一索引：OPP-YYYYMM-XXXX 月流水（事项#93，事务行锁并发安全）
	if o.OppNumber == "" {
		month := time.Now().Format("200601")
		o.OppNumber = fmt.Sprintf("OPP-%s-%04d", month, r.NextBizNumber("opportunity", month))
	}
	o.ProductLinesJSON = marshalToString(o.ProductLines)
	o.ContactIDsJSON = marshalToString(o.ContactIDs)
	o.CollaboratorJSON = marshalToString(o.CollaboratorIDs)
	if o.StageEnteredAt == "" {
		o.StageEnteredAt = time.Now().Format("2006-01-02")
	}
	if o.StallAlertLevel == "" {
		o.StallAlertLevel = "none"
	}
	return r.db.Create(&o).Error
}

func (r *Repository) UpdateOpportunity(id string, updates map[string]interface{}) bool {
	// Handle JSONB fields
	if raw, ok := updates["productLines"]; ok {
		updates["product_lines"] = marshalToString(raw)
		delete(updates, "productLines")
	}
	if raw, ok := updates["contactIds"]; ok {
		updates["contact_ids"] = marshalToString(raw)
		delete(updates, "contactIds")
	}
	if raw, ok := updates["collaboratorIds"]; ok {
		updates["collaborator_ids"] = marshalToString(raw)
		delete(updates, "collaboratorIds")
	}
	result := r.db.Model(&model.Opportunity{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

// UpdateOpportunityWhere H5 乐观更新：在 WHERE id = ? 基础上追加 cond 条件（如 stage = 扫描时值），
// 避免调度器与 API 并发写互相覆盖。cond 中的键须为数据库列名（snake_case）。
func (r *Repository) UpdateOpportunityWhere(id string, cond, updates map[string]interface{}) bool {
	if raw, ok := updates["productLines"]; ok {
		updates["product_lines"] = marshalToString(raw)
		delete(updates, "productLines")
	}
	if raw, ok := updates["contactIds"]; ok {
		updates["contact_ids"] = marshalToString(raw)
		delete(updates, "contactIds")
	}
	if raw, ok := updates["collaboratorIds"]; ok {
		updates["collaborator_ids"] = marshalToString(raw)
		delete(updates, "collaboratorIds")
	}
	q := r.db.Model(&model.Opportunity{}).Where("id = ?", id)
	for k, v := range cond {
		q = q.Where(k+" = ?", v)
	}
	result := q.Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteOpportunity(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.Opportunity{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Contract CRUD
// ═══════════════════════════════════════════

func (r *Repository) CreateContract(c model.Contract) error {
	c.MilestonesJSON = marshalToString(c.Milestones)
	c.DocumentsJSON = marshalToString(c.Documents)
	return r.db.Create(&c).Error
}

func (r *Repository) UpdateContract(id string, updates map[string]interface{}) bool {
	result := r.db.Model(&model.Contract{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

// UpdateContractWhere H5 乐观更新：追加 cond 条件防止调度器与 API 并发覆盖。
func (r *Repository) UpdateContractWhere(id string, cond, updates map[string]interface{}) bool {
	q := r.db.Model(&model.Contract{}).Where("id = ?", id)
	for k, v := range cond {
		q = q.Where(k+" = ?", v)
	}
	result := q.Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteContract(id string) bool {
	r.db.Where("contract_id = ?", id).Delete(&model.ContractNegotiation{})
	r.db.Where("contract_id = ?", id).Delete(&model.ContractSeal{})
	result := r.db.Where("id = ?", id).Delete(&model.Contract{})
	return result.RowsAffected > 0
}

// GetContractByOpportunityID 按来源商机查合同（赢单自动生成草稿的幂等判断）
func (r *Repository) GetContractByOpportunityID(oppID string) *model.Contract {
	var c model.Contract
	if err := r.db.Where("opportunity_id = ?", oppID).First(&c).Error; err != nil {
		return nil
	}
	return &c
}

// ── ContractRuleReview（L1 规则版审查） ──

func (r *Repository) CreateContractRuleReview(rv *model.ContractRuleReview) error {
	rv.ItemsJSON = marshalToString(rv.Items)
	return r.db.Create(rv).Error
}

func (r *Repository) GetLatestContractRuleReview(contractID string) *model.ContractRuleReview {
	var rv model.ContractRuleReview
	if err := r.db.Where("contract_id = ?", contractID).Order("created_at desc").First(&rv).Error; err != nil {
		return nil
	}
	if err := json.Unmarshal([]byte(rv.ItemsJSON), &rv.Items); err != nil {
		rv.Items = []model.ContractRuleItem{}
	}
	return &rv
}

// ═══════════════════════════════════════════
// Todo & Activity
// ═══════════════════════════════════════════

func (r *Repository) CreateTodo(t model.Todo) {
	r.db.Create(&t)
}

// TodoExistsByResource PL4：按资源+类型判断系统待办是否已存在（用于去重，
// 避免验收状态反复更新时重复生成"开票条件核对"待办）。
func (r *Repository) TodoExistsByResource(resourceType, resourceID, todoType string) bool {
	if resourceID == "" {
		return false
	}
	var n int64
	r.db.Model(&model.Todo{}).
		Where("resource_type = ? AND resource_id = ? AND type = ?", resourceType, resourceID, todoType).
		Count(&n)
	return n > 0
}

func (r *Repository) CreateActivity(a model.Activity) {
	r.db.Create(&a)
}

// ═══════════════════════════════════════════
// Contact CRUD
// ═══════════════════════════════════════════

// ── P2 JSONB 关系化转换助手（Contact ↔ customer_contacts 行） ──

func contactToRel(customerID string, ct model.Contact) *model.CustomerContact {
	rc := &model.CustomerContact{
		ID: ct.ID, CustomerID: customerID, Name: ct.Name, Title: ct.Title,
		Department: ct.Department, Phone: ct.Phone, Email: ct.Email, Wechat: ct.Wechat,
		Birthday: ct.Birthday, Role: ct.Role, Stance: ct.Stance, RelationDepth: ct.RelationDepth,
		IsPrimary: ct.IsPrimary, ReportsTo: ct.ReportsTo, Successor: ct.Successor,
		IsKeyContact: ct.IsKeyContact, Preferences: ct.Preferences, Notes: ct.Notes,
		Status: ct.Status, CreatedAt: ct.CreatedAt,
	}
	if rc.ID == "" {
		rc.ID = fmt.Sprintf("ct-%d", time.Now().UnixNano())
	}
	if rc.Status == "" {
		rc.Status = "active"
	}
	rc.RolesJSON = marshalToString(ct.EffectiveRoles())
	rc.InteractionsJSON = marshalToString(ct.Interactions)
	return rc
}

func contactFromRel(rc *model.CustomerContact) model.Contact {
	ct := model.Contact{
		ID: rc.ID, Name: rc.Name, Title: rc.Title, Department: rc.Department,
		Phone: rc.Phone, Email: rc.Email, Wechat: rc.Wechat, Birthday: rc.Birthday,
		Role: rc.Role, Stance: rc.Stance, RelationDepth: rc.RelationDepth,
		IsPrimary: rc.IsPrimary, ReportsTo: rc.ReportsTo, Successor: rc.Successor,
		IsKeyContact: rc.IsKeyContact, Preferences: rc.Preferences, Notes: rc.Notes,
		Status: rc.Status, CreatedAt: rc.CreatedAt,
	}
	json.Unmarshal([]byte(rc.RolesJSON), &ct.Roles)
	json.Unmarshal([]byte(rc.InteractionsJSON), &ct.Interactions)
	if ct.Interactions == nil {
		ct.Interactions = []model.ContactInteraction{}
	}
	return ct
}

// contactRelUpdates 全字段显式更新 map（含零值，避免 struct 更新跳过 false/空串）
func contactRelUpdates(ct model.Contact) map[string]interface{} {
	return map[string]interface{}{
		"name": ct.Name, "title": ct.Title, "department": ct.Department,
		"phone": ct.Phone, "email": ct.Email, "wechat": ct.Wechat, "birthday": ct.Birthday,
		"role": ct.Role, "roles_json": marshalToString(ct.EffectiveRoles()),
		"stance": ct.Stance, "relation_depth": ct.RelationDepth,
		"is_primary": ct.IsPrimary, "reports_to": ct.ReportsTo, "successor": ct.Successor,
		"is_key_contact": ct.IsKeyContact, "preferences": ct.Preferences,
		"interactions_json": marshalToString(ct.Interactions),
		"notes":             ct.Notes, "status": ct.Status,
	}
}

func (r *Repository) getContactsRel(customerID string) []model.Contact {
	var rows []model.CustomerContact
	r.db.Where("customer_id = ?", customerID).Order("id").Find(&rows)
	out := make([]model.Contact, 0, len(rows))
	for i := range rows {
		out = append(out, contactFromRel(&rows[i]))
	}
	return out
}

func (r *Repository) getFollowUpsRel(customerID string) []model.FollowUp {
	var rows []model.CustomerFollowUpRecord
	r.db.Where("customer_id = ?", customerID).Order("date DESC").Find(&rows)
	out := make([]model.FollowUp, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.FollowUp{ID: row.ID, Date: row.Date, Type: row.Type, Content: row.Content})
	}
	return out
}

// syncCustomerRelFromArrays 关系表全量重写（创建客户/客户合并时使用）
func (r *Repository) syncCustomerRelFromArrays(customerID string, contacts []model.Contact, followUps []model.FollowUp) {
	r.db.Where("customer_id = ?", customerID).Delete(&model.CustomerContact{})
	for _, ct := range contacts {
		r.db.Create(contactToRel(customerID, ct))
	}
	r.db.Where("customer_id = ?", customerID).Delete(&model.CustomerFollowUpRecord{})
	for _, fu := range followUps {
		if fu.ID == "" {
			fu.ID = fmt.Sprintf("fu-%d", time.Now().UnixNano())
		}
		r.db.Create(&model.CustomerFollowUpRecord{
			ID: fu.ID, CustomerID: customerID, Date: fu.Date, Type: fu.Type, Content: fu.Content,
		})
	}
}

func (r *Repository) AddContact(customerID string, contact model.Contact) bool {
	// P2 JSONB 关系化：写入 customer_contacts 关系表（原 customers.contacts JSONB 列停用）
	if r.GetCustomer(customerID) == nil {
		return false
	}
	return r.db.Create(contactToRel(customerID, contact)).Error == nil
}

func (r *Repository) UpdateContact(customerID, contactID string, updates map[string]interface{}) bool {
	var rc model.CustomerContact
	if err := r.db.Where("id = ? AND customer_id = ?", contactID, customerID).First(&rc).Error; err != nil {
		return false
	}
	ct := contactFromRel(&rc)
	// 通用 JSON 合并：支持全部 Contact 字段（roles/status/successor/stance 等，#64/#67-69）
	b, _ := json.Marshal(ct)
	var m map[string]interface{}
	_ = json.Unmarshal(b, &m)
	for k, v := range updates {
		m[k] = v
	}
	b2, _ := json.Marshal(m)
	var merged model.Contact
	_ = json.Unmarshal(b2, &merged)
	merged.ID = contactID
	return r.db.Model(&model.CustomerContact{}).
		Where("id = ? AND customer_id = ?", contactID, customerID).
		Updates(contactRelUpdates(merged)).Error == nil
}

func (r *Repository) DeleteContact(customerID, contactID string) bool {
	return r.db.Where("id = ? AND customer_id = ?", contactID, customerID).
		Delete(&model.CustomerContact{}).RowsAffected > 0
}

// ═══════════════════════════════════════════
// FollowUp CRUD
// ═══════════════════════════════════════════

func (r *Repository) AddFollowUp(customerID string, fu model.FollowUp) bool {
	// P2 JSONB 关系化：写入 customer_follow_ups 关系表（原 customers.follow_ups JSONB 列停用）
	if r.GetCustomer(customerID) == nil {
		return false
	}
	return r.db.Create(&model.CustomerFollowUpRecord{
		ID: fu.ID, CustomerID: customerID, Date: fu.Date, Type: fu.Type, Content: fu.Content,
	}).Error == nil
}

func (r *Repository) UpdateFollowUp(customerID, fuID string, updates map[string]interface{}) bool {
	allowed := map[string]interface{}{}
	for _, k := range []string{"date", "type", "content"} {
		if v, ok := updates[k]; ok {
			allowed[k] = v
		}
	}
	if len(allowed) == 0 {
		// 无可更新字段：按存在性语义返回
		var count int64
		r.db.Model(&model.CustomerFollowUpRecord{}).
			Where("id = ? AND customer_id = ?", fuID, customerID).Count(&count)
		return count > 0
	}
	return r.db.Model(&model.CustomerFollowUpRecord{}).
		Where("id = ? AND customer_id = ?", fuID, customerID).
		Updates(allowed).RowsAffected > 0
}

func (r *Repository) DeleteFollowUp(customerID, fuID string) bool {
	return r.db.Where("id = ? AND customer_id = ?", fuID, customerID).
		Delete(&model.CustomerFollowUpRecord{}).RowsAffected > 0
}

// ═══════════════════════════════════════════
// Lead CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetLeads(s Scope) []model.Lead {
	var leads []model.Lead
	query := applyOwnerScope(r.db.Order("created_at DESC"), "owner_id", s)
	query.Find(&leads)
	for i := range leads {
		r.loadLeadJSON(&leads[i])
	}
	return leads
}

// GetPoolLeads returns unassigned leads in the public pool
func (r *Repository) GetPoolLeads() []model.Lead {
	var leads []model.Lead
	r.db.Where("owner_id = '' OR owner_id IS NULL").Where("status IN ?", []string{"new", "assigned"}).Order("created_at DESC").Find(&leads)
	for i := range leads {
		r.loadLeadJSON(&leads[i])
	}
	return leads
}

func (r *Repository) GetLead(id string) *model.Lead {
	return r.GetLeadOwnedBy(id, AllScope())
}

func (r *Repository) GetLeadOwnedBy(id string, s Scope) *model.Lead {
	var lead model.Lead
	query := applyOwnerScope(r.db.Where("id = ?", id), "owner_id", s)
	if err := query.First(&lead).Error; err != nil {
		return nil
	}
	r.loadLeadJSON(&lead)
	return &lead
}

// CheckLeadDuplicate checks for duplicate leads by phone or company name similarity
func (r *Repository) CheckLeadDuplicate(phone, companyName string) ([]model.Lead, bool) {
	var leads []model.Lead
	phone, companyName = strings.TrimSpace(phone), strings.TrimSpace(companyName)
	// 空值不是查重键，否则会关联所有未填电话/公司的线索。
	if phone != "" {
		r.db.Where("phone = ? AND status != 'closed'", phone).Find(&leads)
	}
	if len(leads) > 0 {
		for i := range leads {
			r.loadLeadJSON(&leads[i])
		}
		return leads, true
	}
	// Exact company name match
	if companyName != "" {
		r.db.Where("company_name = ? AND status != 'closed'", companyName).Find(&leads)
	}
	if len(leads) > 0 {
		for i := range leads {
			r.loadLeadJSON(&leads[i])
		}
		return leads, true
	}
	return nil, false
}

func (r *Repository) CreateLead(l model.Lead) error {
	if l.ID == "" {
		l.ID = fmt.Sprintf("lead-%d", time.Now().UnixNano())
	}
	l.TagsJSON = marshalToString(l.Tags)
	l.FollowUpsJSON = marshalToString(l.FollowUps)
	if l.Bant != nil {
		l.BantJSON = marshalToString(l.Bant)
	}
	return r.db.Create(&l).Error
}

func (r *Repository) UpdateLead(id string, updates map[string]interface{}) bool {
	// Handle tags specially
	if tagsRaw, ok := updates["tags"]; ok {
		updates["tags"] = marshalToString(tagsRaw)
	}
	// Handle followUps specially
	if fuRaw, ok := updates["followUps"]; ok {
		updates["follow_ups"] = marshalToString(fuRaw)
		delete(updates, "followUps")
	}
	// Handle completedFields specially
	if cfRaw, ok := updates["completedFields"]; ok {
		updates["completed_fields"] = marshalToString(cfRaw)
		delete(updates, "completedFields")
	}
	// Handle completed_fields from autocomplete (already serialized string)
	if cfStr, ok := updates["completed_fields"]; ok {
		if _, isStr := cfStr.(string); !isStr {
			updates["completed_fields"] = marshalToString(cfStr)
		}
	}
	// Handle bant specially (JSONB)
	if bantRaw, ok := updates["bant"]; ok {
		updates["bant"] = marshalToString(bantRaw)
	}
	result := r.db.Model(&model.Lead{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteLead(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.Lead{})
	return result.RowsAffected > 0
}

// MoveLeadStage updates lead stage
func (r *Repository) MoveLeadStage(id, stage string) bool {
	result := r.db.Model(&model.Lead{}).Where("id = ?", id).Update("status", stage)
	return result.RowsAffected > 0
}

// AssignLead assigns a lead to a specific owner
func (r *Repository) AssignLead(id, ownerID, ownerName string) bool {
	updates := leadAssignmentUpdates(ownerID, ownerName, time.Now())
	result := r.db.Model(&model.Lead{}).Where("id = ? AND status NOT IN ?", id, []string{"converted", "closed"}).Updates(updates)
	return result.Error == nil && result.RowsAffected > 0
}

// ReclaimLead returns a lead to the public pool
func (r *Repository) ReclaimLead(id string) bool {
	updates := map[string]interface{}{
		"owner_id":  "",
		"owner":     "",
		"status":    "new",
		"pooled_at": time.Now().Format("2006-01-02"),
	}
	result := r.db.Model(&model.Lead{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

// ClaimLead allows a sales person to claim a lead from the pool.
// P2 修复：原子条件更新（WHERE 含"无主"约束），并发双领取仅一方成功；
// 领取计数用数据库自增表达式，消除读改写竞态（列名拼写修正为 claims_count）。
func (r *Repository) ClaimLead(id, ownerID, ownerName string) bool {
	now := time.Now()
	updates := leadAssignmentUpdates(ownerID, ownerName, now)
	updates["claimed_at"] = now.Format("2006-01-02")
	updates["claims_count"] = gorm.Expr("claims_count + 1")
	result := r.db.Model(&model.Lead{}).
		Where("id = ? AND (owner_id = '' OR owner_id IS NULL) AND status IN ?", id, []string{"new", "assigned"}).
		Updates(updates)
	return result.Error == nil && result.RowsAffected > 0
}

// ScoreLead updates lead score and grade
func (r *Repository) ScoreLead(id string, score int) bool {
	grade := "cold"
	if score >= 80 {
		grade = "hot"
	} else if score >= 50 {
		grade = "warm"
	}
	updates := map[string]interface{}{
		"score": score,
		"grade": grade,
	}
	result := r.db.Model(&model.Lead{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

// AddLeadFollowUp adds a follow-up record to a lead
func (r *Repository) AddLeadFollowUp(leadID string, fu model.LeadFollowUp) bool {
	lead := r.GetLead(leadID)
	if lead == nil {
		return false
	}
	lead.FollowUps = append([]model.LeadFollowUp{fu}, lead.FollowUps...)
	r.db.Model(&model.Lead{}).Where("id = ?", leadID).Update("follow_ups", marshalToString(lead.FollowUps))
	return true
}

// UpdateLeadFollowUp updates an existing follow-up record
func (r *Repository) UpdateLeadFollowUp(leadID, fuID string, updates map[string]interface{}) bool {
	lead := r.GetLead(leadID)
	if lead == nil {
		return false
	}
	for j := range lead.FollowUps {
		if lead.FollowUps[j].ID == fuID {
			if v, ok := updates["date"]; ok {
				lead.FollowUps[j].Date = v.(string)
			}
			if v, ok := updates["type"]; ok {
				lead.FollowUps[j].Type = v.(string)
			}
			if v, ok := updates["content"]; ok {
				lead.FollowUps[j].Content = v.(string)
			}
			if v, ok := updates["feedback"]; ok {
				lead.FollowUps[j].Feedback = v.(string)
			}
			if v, ok := updates["nextStep"]; ok {
				lead.FollowUps[j].NextStep = v.(string)
			}
			r.db.Model(&model.Lead{}).Where("id = ?", leadID).Update("follow_ups", marshalToString(lead.FollowUps))
			return true
		}
	}
	return false
}

// DeleteLeadFollowUp deletes a follow-up record
func (r *Repository) DeleteLeadFollowUp(leadID, fuID string) bool {
	lead := r.GetLead(leadID)
	if lead == nil {
		return false
	}
	for j := range lead.FollowUps {
		if lead.FollowUps[j].ID == fuID {
			lead.FollowUps = append(lead.FollowUps[:j], lead.FollowUps[j+1:]...)
			r.db.Model(&model.Lead{}).Where("id = ?", leadID).Update("follow_ups", marshalToString(lead.FollowUps))
			return true
		}
	}
	return false
}

// ConvertLeadToCustomer converts a lead into a customer
func (r *Repository) ConvertLeadToCustomer(leadID string, cust *model.Customer) error {
	leadRaw := r.GetLead(leadID)
	if leadRaw == nil {
		return fmt.Errorf("lead not found")
	}

	if cust.ID == "" {
		cust.ID = fmt.Sprintf("cust-%d", time.Now().UnixNano())
	}
	if cust.CreatedAt == "" {
		cust.CreatedAt = time.Now().Format("2006-01-02")
	}
	if cust.UpdatedAt == "" {
		cust.UpdatedAt = time.Now().Format("2006-01-02")
	}
	if cust.Industry == "" {
		cust.Industry = leadRaw.Industry
	}
	if cust.Region == "" {
		cust.Region = leadRaw.Region
	}
	if cust.Owner == "" {
		cust.Owner = leadRaw.Owner
	}
	if cust.OwnerID == "" {
		cust.OwnerID = leadRaw.OwnerID
	}
	if cust.Phone == "" {
		cust.Phone = leadRaw.Phone
	}

	// Source: combine primary + secondary from lead
	if cust.Source == "" && leadRaw.SourcePrimary != "" {
		src := leadRaw.SourcePrimary
		if leadRaw.SourceSecondary != "" {
			src = src + "/" + leadRaw.SourceSecondary
		}
		cust.Source = src
	}

	// Copy tags from lead
	if len(cust.Tags) == 0 && len(leadRaw.Tags) > 0 {
		cust.Tags = leadRaw.Tags
	}

	// Default lifecycle stage for new customer
	if cust.LifecycleStage == "" {
		cust.LifecycleStage = "new"
	}

	// Default tier from lead scale
	if cust.Tier == "" && leadRaw.Scale != "" {
		// Map lead scale (startup/small/medium/large/enterprise) to tier
		switch leadRaw.Scale {
		case "startup", "small":
			cust.Tier = "small"
		case "medium":
			cust.Tier = "normal"
		case "large", "enterprise":
			cust.Tier = "key"
		}
	}
	// P2 level/tier 收敛：两字段同源派生，避免各走各的
	// （Level=客户等级 A/B/C/D，Tier=价值分层 strategic/key/normal/small）
	if cust.Level == "" && cust.Tier != "" {
		switch cust.Tier {
		case "strategic":
			cust.Level = "A"
		case "key":
			cust.Level = "B"
		case "normal":
			cust.Level = "C"
		case "small":
			cust.Level = "D"
		}
	}

	// Serialize tags & completed fields before create
	cust.TagsJSON = marshalToString(cust.Tags)

	// Calculate completeness
	cust.Completeness = calculateCompleteness(cust)

	// P2：建客户与改线索状态同事务，杜绝"客户已建、线索未转"的半截状态；
	// 错误真实上抛（原实现恒返回 nil，handler 的 500 分支是死代码）
	now := time.Now().Format("2006-01-02")
	return r.db.Transaction(func(tx *gorm.DB) error {
		c := *cust
		if c.ID == "" {
			c.ID = fmt.Sprintf("cust-%d", time.Now().UnixNano())
		}
		if c.LifecycleStage == "" {
			c.LifecycleStage = "new"
		}
		if c.CustNumber == "" {
			day := time.Now().Format("20060102")
			// 编号引擎自带事务+行锁（GORM 嵌套事务走 savepoint，号段允许空洞）
			c.CustNumber = fmt.Sprintf("CUS-%s-%03d", day, r.NextBizNumber("customer", day))
		}
		if c.UpdatedAt == "" {
			c.UpdatedAt = time.Now().Format("2006-01-02 15:04")
		}
		if c.Completeness == 0 {
			c.Completeness = calculateCompleteness(&c)
		}
		if err := tx.Create(&c).Error; err != nil {
			return err
		}
		*cust = c
		return tx.Model(&model.Lead{}).Where("id = ?", leadID).Updates(map[string]interface{}{
			"status":            "converted",
			"converted_cust_id": cust.ID,
			"converted_at":      now,
			"updated_at":        time.Now().Format(time.RFC3339),
		}).Error
	})
}

// init registers GORM model tables (needed for AutoMigrate)
func init() {
	// Empty init — AutoMigrate is called explicitly in NewRepository
	_ = fmt.Sprintf("repository ready")
}

// ── AuditLog ──────────────────────────────

func (r *Repository) CreateAuditLog(log *model.AuditLog) {
	r.db.Create(log)
}

func (r *Repository) GetAuditLogs(limit, offset int, filters map[string]string, status string) ([]model.AuditLog, int64) {
	var logs []model.AuditLog
	var total int64
	query := r.db.Model(&model.AuditLog{})

	if userID := filters["userId"]; userID != "" {
		query = query.Where("user_id = ?", userID)
	}
	if action := filters["action"]; action != "" {
		query = query.Where("action = ?", action)
	}
	if method := filters["method"]; method != "" {
		query = query.Where("method = ?", method)
	}
	if path := filters["path"]; path != "" {
		query = query.Where("path ILIKE ?", "%"+path+"%")
	}
	if resource := filters["resource"]; resource != "" {
		query = query.Where("resource = ?", resource)
	}
	if startTime := filters["startTime"]; startTime != "" {
		query = query.Where("created_at >= ?", startTime)
	}
	if endTime := filters["endTime"]; endTime != "" {
		query = query.Where("created_at <= ?", endTime)
	}
	if status != "" {
		if status == "success" {
			query = query.Where("status < 400")
		} else if status == "error" {
			query = query.Where("status >= 400")
		}
	}

	query.Count(&total)
	query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&logs)
	return logs, total
}

// ═══════════════════════════════════════════
// VisitRecord CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetVisitRecords(customerID string) []model.VisitRecord {
	var visits []model.VisitRecord
	r.db.Where("customer_id = ?", customerID).Order("date DESC").Find(&visits)
	for i := range visits {
		loadVisitJSON(&visits[i])
	}
	return visits
}

func (r *Repository) GetVisitRecord(id string) *model.VisitRecord {
	var v model.VisitRecord
	if err := r.db.First(&v, "id = ?", id).Error; err != nil {
		return nil
	}
	loadVisitJSON(&v)
	return &v
}

func (r *Repository) CreateVisitRecord(v model.VisitRecord) {
	v.PhotosJSON = marshalToString(v.Photos)
	r.db.Create(&v)
}

func (r *Repository) UpdateVisitRecord(id string, updates map[string]interface{}) bool {
	if photosRaw, ok := updates["photos"]; ok {
		updates["photos"] = marshalToString(photosRaw)
	}
	result := r.db.Model(&model.VisitRecord{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteVisitRecord(id string) bool {
	result := r.db.Delete(&model.VisitRecord{}, "id = ?", id)
	return result.RowsAffected > 0
}

// ── VisitPlan ──
func (r *Repository) GetVisitPlans(customerID string, status string) []model.VisitPlan {
	var plans []model.VisitPlan
	q := r.db.Order("planned_date DESC")
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Find(&plans)
	for i := range plans {
		json.Unmarshal([]byte(plans[i].AttendeeIDsJSON), &plans[i].AttendeeIDs)
		json.Unmarshal([]byte(plans[i].CustomerContactsJSON), &plans[i].CustomerContacts)
	}
	return plans
}

func (r *Repository) GetVisitPlan(id string) *model.VisitPlan {
	var p model.VisitPlan
	if err := r.db.First(&p, "id = ?", id).Error; err != nil {
		return nil
	}
	json.Unmarshal([]byte(p.AttendeeIDsJSON), &p.AttendeeIDs)
	json.Unmarshal([]byte(p.CustomerContactsJSON), &p.CustomerContacts)
	return &p
}

func (r *Repository) CreateVisitPlan(p model.VisitPlan) {
	if p.ID == "" {
		p.ID = fmt.Sprintf("vp-%d", time.Now().UnixNano())
	}
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format(time.RFC3339)
	}
	b, _ := json.Marshal(p.AttendeeIDs)
	p.AttendeeIDsJSON = string(b)
	b, _ = json.Marshal(p.CustomerContacts)
	p.CustomerContactsJSON = string(b)
	// 生产 DDL 对可选外键有 not_empty CHECK：空串必须 Omit 落 NULL，否则事务内插入失败会连累整个事务回滚
	omits := []string{}
	if p.OpportunityID == "" {
		omits = append(omits, "OpportunityID")
	}
	if p.ApproverID == "" {
		omits = append(omits, "ApproverID")
	}
	if p.VisitRecordID == "" {
		omits = append(omits, "VisitRecordID")
	}
	q := r.db
	if len(omits) > 0 {
		q = q.Omit(omits...)
	}
	q.Create(&p)
}

func (r *Repository) UpdateVisitPlan(id string, updates map[string]interface{}) bool {
	if v, ok := updates["attendeeIds"]; ok {
		b, _ := json.Marshal(v)
		updates["attendee_ids"] = string(b)
		delete(updates, "attendeeIds")
	}
	if v, ok := updates["customerContacts"]; ok {
		b, _ := json.Marshal(v)
		updates["customer_contacts"] = string(b)
		delete(updates, "customerContacts")
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.VisitPlan{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteVisitPlan(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.VisitPlan{}).RowsAffected > 0
}

// GetUpcomingVisitPlans 即将到来的拜访（未来 N 天）
func (r *Repository) GetUpcomingVisitPlans(days int) []model.VisitPlan {
	if days <= 0 {
		days = 7
	}
	now := time.Now()
	end := now.AddDate(0, 0, days)
	var plans []model.VisitPlan
	r.db.Where("status IN ('planned', 'approved', 'ongoing')").
		Where("planned_date >= ?", now.Format("2006-01-02")).
		Where("planned_date <= ?", end.Format("2006-01-02")).
		Order("planned_date ASC").
		Find(&plans)
	for i := range plans {
		json.Unmarshal([]byte(plans[i].AttendeeIDsJSON), &plans[i].AttendeeIDs)
		json.Unmarshal([]byte(plans[i].CustomerContactsJSON), &plans[i].CustomerContacts)
	}
	return plans
}

func loadVisitJSON(v *model.VisitRecord) {
	if v.PhotosJSON != "" {
		json.Unmarshal([]byte(v.PhotosJSON), &v.Photos)
	}
}

func (r *Repository) loadOppJSON(o *model.Opportunity) {
	json.Unmarshal([]byte(o.ProductLinesJSON), &o.ProductLines)
	json.Unmarshal([]byte(o.ContactIDsJSON), &o.ContactIDs)
	json.Unmarshal([]byte(o.CollaboratorJSON), &o.CollaboratorIDs)
	if o.ProductLines == nil {
		o.ProductLines = []string{}
	}
	if o.ContactIDs == nil {
		o.ContactIDs = []string{}
	}
	if o.CollaboratorIDs == nil {
		o.CollaboratorIDs = []string{}
	}
}

// ═══════════════════════════════════════════
// BANT Assessment CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetBANTAssessment(oppID string) *model.BANTAssessment {
	var b model.BANTAssessment
	if err := r.db.Where("opportunity_id = ?", oppID).Order("created_at DESC").First(&b).Error; err != nil {
		return nil
	}
	return &b
}

func (r *Repository) GetBANTAssessments(oppID string) []model.BANTAssessment {
	var list []model.BANTAssessment
	r.db.Where("opportunity_id = ?", oppID).Order("created_at DESC").Find(&list)
	return list
}

func (r *Repository) CreateBANTAssessment(b model.BANTAssessment) error {
	if b.ID == "" {
		b.ID = fmt.Sprintf("bant-%d", time.Now().UnixNano())
	}
	if b.CreatedAt == "" {
		b.CreatedAt = time.Now().Format("2006-01-02")
	}
	b.TotalScore = b.BudgetScore + b.AuthorityScore + b.NeedScore + b.TimelineScore
	return r.db.Create(&b).Error
}

func (r *Repository) DeleteBANTAssessment(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.BANTAssessment{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Opportunity Score CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetOppScore(oppID string) *model.OpportunityScore {
	var s model.OpportunityScore
	if err := r.db.Where("opportunity_id = ?", oppID).Order("created_at DESC").First(&s).Error; err != nil {
		return nil
	}
	return &s
}

func (r *Repository) GetOppScores(oppID string) []model.OpportunityScore {
	var list []model.OpportunityScore
	r.db.Where("opportunity_id = ?", oppID).Order("created_at DESC").Find(&list)
	return list
}

func (r *Repository) CreateOppScore(s model.OpportunityScore) error {
	if s.ID == "" {
		s.ID = fmt.Sprintf("score-%d", time.Now().UnixNano())
	}
	if s.CreatedAt == "" {
		s.CreatedAt = time.Now().Format("2006-01-02")
	}
	s.CalcTime = time.Now().Format("2006-01-02 15:04")
	// Weighted composite: customerValue(20) + amount(20) + competition(15) + solution(15) + feasibility(15) + payment(15)
	s.TotalScore = s.CustomerValue*0.2 + s.AmountScore*0.2 + s.Competition*0.15 + s.SolutionMatch*0.15 + s.Feasibility*0.15 + s.PaymentRisk*0.15
	return r.db.Create(&s).Error
}

// CalculateOppGrade determines grade from score
func (r *Repository) CalculateOppGrade(oppID string) string {
	score := r.GetOppScore(oppID)
	if score == nil {
		return "C"
	}
	switch {
	case score.TotalScore >= 80:
		return "A"
	case score.TotalScore >= 60:
		return "B"
	case score.TotalScore >= 40:
		return "C"
	default:
		return "D"
	}
}

// ═══════════════════════════════════════════
// Opportunity Competitor CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetCompetitors(oppID string) []model.OpportunityCompetitor {
	var list []model.OpportunityCompetitor
	r.db.Where("opportunity_id = ?", oppID).Order("created_at DESC").Find(&list)
	for i := range list {
		loadCompetitorJSON(&list[i])
	}
	return list
}

func (r *Repository) GetCompetitor(id string) *model.OpportunityCompetitor {
	var c model.OpportunityCompetitor
	if err := r.db.Where("id = ?", id).First(&c).Error; err != nil {
		return nil
	}
	loadCompetitorJSON(&c)
	return &c
}

func loadCompetitorJSON(c *model.OpportunityCompetitor) {
	json.Unmarshal([]byte(c.CoveredContactsJSON), &c.CoveredContacts)
	if c.CoveredContacts == nil {
		c.CoveredContacts = []string{}
	}
}

func (r *Repository) CreateCompetitor(c model.OpportunityCompetitor) error {
	if c.ID == "" {
		c.ID = fmt.Sprintf("comp-%d", time.Now().UnixNano())
	}
	if c.CreatedAt == "" {
		c.CreatedAt = time.Now().Format("2006-01-02")
	}
	c.CoveredContactsJSON = marshalToString(c.CoveredContacts)
	return r.db.Create(&c).Error
}

func (r *Repository) UpdateCompetitor(id string, updates map[string]interface{}) bool {
	if raw, ok := updates["coveredContacts"]; ok {
		updates["covered_contacts"] = marshalToString(raw)
		delete(updates, "coveredContacts")
	}
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.OpportunityCompetitor{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteCompetitor(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.OpportunityCompetitor{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Opportunity Collaboration CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetCollaborators(oppID string) []model.OpportunityCollaboration {
	var list []model.OpportunityCollaboration
	r.db.Where("opportunity_id = ?", oppID).Order("created_at DESC").Find(&list)
	return list
}

func (r *Repository) AddCollaborator(c model.OpportunityCollaboration) error {
	if c.ID == "" {
		c.ID = fmt.Sprintf("collab-%d", time.Now().UnixNano())
	}
	if c.CreatedAt == "" {
		c.CreatedAt = time.Now().Format("2006-01-02")
	}
	if c.JoinedAt == "" {
		c.JoinedAt = c.CreatedAt
	}
	return r.db.Create(&c).Error
}

func (r *Repository) RemoveCollaborator(oppID, userID string) bool {
	result := r.db.Where("opportunity_id = ? AND user_id = ?", oppID, userID).Delete(&model.OpportunityCollaboration{})
	return result.RowsAffected > 0
}

func (r *Repository) GetMyCollabOpps(userID string) []model.OpportunityCollaboration {
	var list []model.OpportunityCollaboration
	r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&list)
	return list
}

// ═══════════════════════════════════════════
// Opportunity Stage History
// ═══════════════════════════════════════════

func (r *Repository) GetStageHistory(oppID string) []model.OpportunityStageHistory {
	var list []model.OpportunityStageHistory
	r.db.Where("opportunity_id = ?", oppID).Order("created_at DESC").Find(&list)
	for i := range list {
		json.Unmarshal([]byte(list[i].EvidenceJSON), &list[i].Evidence)
		if list[i].Evidence == nil {
			list[i].Evidence = []string{}
		}
	}
	return list
}

func (r *Repository) CreateStageHistory(h model.OpportunityStageHistory) error {
	if h.ID == "" {
		h.ID = fmt.Sprintf("stage-%d", time.Now().UnixNano())
	}
	if h.CreatedAt == "" {
		h.CreatedAt = time.Now().Format("2006-01-02")
	}
	if h.OperatedAt == "" {
		h.OperatedAt = time.Now().Format("2006-01-02 15:04")
	}
	h.EvidenceJSON = marshalToString(h.Evidence)
	return r.db.Create(&h).Error
}

// ═══════════════════════════════════════════
// Opportunity Close Record CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetCloseRecord(oppID string) *model.OpportunityCloseRecord {
	var cr model.OpportunityCloseRecord
	if err := r.db.Where("opportunity_id = ?", oppID).Order("created_at DESC").First(&cr).Error; err != nil {
		return nil
	}
	return &cr
}

func (r *Repository) CreateCloseRecord(cr model.OpportunityCloseRecord) error {
	if cr.ID == "" {
		cr.ID = fmt.Sprintf("close-%d", time.Now().UnixNano())
	}
	if cr.CreatedAt == "" {
		cr.CreatedAt = time.Now().Format("2006-01-02")
	}
	if cr.ClosedAt == "" {
		cr.ClosedAt = cr.CreatedAt
	}
	return r.db.Create(&cr).Error
}

// ═══════════════════════════════════════════
// Opportunity FollowUp CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetOppFollowUps(oppID string) []model.OpportunityFollowUp {
	var list []model.OpportunityFollowUp
	r.db.Where("opportunity_id = ?", oppID).Order("created_at DESC").Find(&list)
	for i := range list {
		json.Unmarshal([]byte(list[i].AttachmentsJSON), &list[i].Attachments)
		json.Unmarshal([]byte(list[i].ContactIDsJSON), &list[i].ContactIDs)
		if list[i].Attachments == nil {
			list[i].Attachments = []string{}
		}
		if list[i].ContactIDs == nil {
			list[i].ContactIDs = []string{}
		}
	}
	return list
}

func (r *Repository) CreateOppFollowUp(fu *model.OpportunityFollowUp) error {
	if fu.ID == "" {
		fu.ID = fmt.Sprintf("fu-%d", time.Now().UnixNano())
	}
	if fu.CreatedAt == "" {
		fu.CreatedAt = time.Now().Format("2006-01-02")
	}
	fu.AttachmentsJSON = marshalToString(fu.Attachments)
	fu.ContactIDsJSON = marshalToString(fu.ContactIDs)
	return r.db.Create(&fu).Error
}

func (r *Repository) UpdateOppFollowUp(id string, updates map[string]interface{}) bool {
	if raw, ok := updates["attachments"]; ok {
		updates["attachments"] = marshalToString(raw)
	}
	if raw, ok := updates["contactIds"]; ok {
		updates["contact_ids"] = marshalToString(raw)
		delete(updates, "contactIds")
	}
	result := r.db.Model(&model.OpportunityFollowUp{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteOppFollowUp(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.OpportunityFollowUp{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Opportunity Resource CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetOppResources(oppID string) []model.OpportunityResource {
	var list []model.OpportunityResource
	r.db.Where("opportunity_id = ?", oppID).Order("created_at DESC").Find(&list)
	return list
}

func (r *Repository) CreateOppResource(res model.OpportunityResource) error {
	if res.ID == "" {
		res.ID = fmt.Sprintf("res-%d", time.Now().UnixNano())
	}
	if res.CreatedAt == "" {
		res.CreatedAt = time.Now().Format("2006-01-02")
	}
	return r.db.Create(&res).Error
}

func (r *Repository) UpdateOppResource(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.OpportunityResource{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteOppResource(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.OpportunityResource{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Requirement CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetRequirements(oppID string) []model.Requirement {
	var list []model.Requirement
	r.db.Where("opportunity_id = ?", oppID).Order("sort_order ASC, created_at DESC").Find(&list)
	return list
}

func (r *Repository) GetRequirement(id string) *model.Requirement {
	var req model.Requirement
	if err := r.db.Where("id = ?", id).First(&req).Error; err != nil {
		return nil
	}
	return &req
}

func (r *Repository) CreateRequirement(req model.Requirement) error {
	if req.ID == "" {
		req.ID = fmt.Sprintf("req-%d", time.Now().UnixNano())
	}
	if req.CreatedAt == "" {
		req.CreatedAt = time.Now().Format("2006-01-02")
	}
	return r.db.Create(&req).Error
}

func (r *Repository) UpdateRequirement(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.Requirement{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteRequirement(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.Requirement{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Presales Task CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetPresalesTasks(oppID string) []model.PresalesTask {
	var list []model.PresalesTask
	r.db.Where("opportunity_id = ?", oppID).Order("created_at DESC").Find(&list)
	for i := range list {
		json.Unmarshal([]byte(list[i].DeliverJSON), &list[i].Deliverables)
		if list[i].Deliverables == nil {
			list[i].Deliverables = []string{}
		}
	}
	return list
}

func (r *Repository) CreatePresalesTask(t *model.PresalesTask) error {
	if t.ID == "" {
		t.ID = fmt.Sprintf("task-%d", time.Now().UnixNano())
	}
	if t.CreatedAt == "" {
		t.CreatedAt = time.Now().Format("2006-01-02")
	}
	t.DeliverJSON = marshalToString(t.Deliverables)
	return r.db.Create(&t).Error
}

func (r *Repository) UpdatePresalesTask(id string, updates map[string]interface{}) bool {
	if raw, ok := updates["deliverables"]; ok {
		updates["deliverables"] = marshalToString(raw)
	}
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.PresalesTask{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeletePresalesTask(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.PresalesTask{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Presales Work Hour CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetPresalesWorkHours(oppID string) []model.PresalesWorkHour {
	var list []model.PresalesWorkHour
	r.db.Where("opportunity_id = ?", oppID).Order("work_date DESC, created_at DESC").Find(&list)
	return list
}

// GetPresalesTasksByOppIDs P2：批量取售前任务（售前效率接口 2N+1 查询合并为 2 次）
func (r *Repository) GetPresalesTasksByOppIDs(oppIDs []string) []model.PresalesTask {
	if len(oppIDs) == 0 {
		return nil
	}
	var list []model.PresalesTask
	r.db.Where("opportunity_id IN ?", oppIDs).Find(&list)
	return list
}

// GetPresalesWorkHoursByOppIDs P2：批量取售前工时
func (r *Repository) GetPresalesWorkHoursByOppIDs(oppIDs []string) []model.PresalesWorkHour {
	if len(oppIDs) == 0 {
		return nil
	}
	var list []model.PresalesWorkHour
	r.db.Where("opportunity_id IN ?", oppIDs).Find(&list)
	return list
}

func (r *Repository) CreatePresalesWorkHour(h *model.PresalesWorkHour) error {
	if h.ID == "" {
		h.ID = fmt.Sprintf("wh-%d", time.Now().UnixNano())
	}
	if h.CreatedAt == "" {
		h.CreatedAt = time.Now().Format("2006-01-02")
	}
	return r.db.Create(&h).Error
}

func (r *Repository) UpdatePresalesWorkHour(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.PresalesWorkHour{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeletePresalesWorkHour(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.PresalesWorkHour{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Presales Research Task CRUD（#122 调研任务单）
// ═══════════════════════════════════════════

func (r *Repository) GetPresalesResearchTasks(oppID string) []model.PresalesResearchTask {
	var list []model.PresalesResearchTask
	q := r.db.Order("created_at DESC")
	if oppID != "" {
		q = q.Where("opportunity_id = ?", oppID)
	}
	q.Find(&list)
	for i := range list {
		json.Unmarshal([]byte(list[i].ParticipantsJSON), &list[i].Participants)
		if list[i].Participants == nil {
			list[i].Participants = []string{}
		}
	}
	return list
}

func (r *Repository) GetPresalesResearchTask(id string) *model.PresalesResearchTask {
	var t model.PresalesResearchTask
	if err := r.db.Where("id = ?", id).First(&t).Error; err != nil {
		return nil
	}
	json.Unmarshal([]byte(t.ParticipantsJSON), &t.Participants)
	if t.Participants == nil {
		t.Participants = []string{}
	}
	return &t
}

func (r *Repository) CreatePresalesResearchTask(t *model.PresalesResearchTask) error {
	if t.ID == "" {
		t.ID = fmt.Sprintf("rtask-%d", time.Now().UnixNano())
	}
	if t.CreatedAt == "" {
		t.CreatedAt = time.Now().Format("2006-01-02")
	}
	t.ParticipantsJSON = marshalToString(t.Participants)
	return r.db.Create(t).Error
}

func (r *Repository) UpdatePresalesResearchTask(id string, updates map[string]interface{}) bool {
	if raw, ok := updates["participants"]; ok {
		updates["participants"] = marshalToString(raw)
	}
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.PresalesResearchTask{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeletePresalesResearchTask(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.PresalesResearchTask{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Presales Research Record CRUD（#123/#124 调研记录）
// ═══════════════════════════════════════════

func (r *Repository) GetPresalesResearchRecords(oppID string) []model.PresalesResearchRecord {
	var list []model.PresalesResearchRecord
	q := r.db.Order("created_at DESC")
	if oppID != "" {
		q = q.Where("opportunity_id = ?", oppID)
	}
	q.Find(&list)
	for i := range list {
		json.Unmarshal([]byte(list[i].KeyRequirementsJSON), &list[i].KeyRequirements)
		json.Unmarshal([]byte(list[i].IssuesJSON), &list[i].Issues)
		if list[i].KeyRequirements == nil {
			list[i].KeyRequirements = []string{}
		}
		if list[i].Issues == nil {
			list[i].Issues = []string{}
		}
	}
	return list
}

func (r *Repository) CreatePresalesResearchRecord(rec *model.PresalesResearchRecord) error {
	if rec.ID == "" {
		rec.ID = fmt.Sprintf("rrec-%d", time.Now().UnixNano())
	}
	if rec.CreatedAt == "" {
		rec.CreatedAt = time.Now().Format("2006-01-02")
	}
	rec.KeyRequirementsJSON = marshalToString(rec.KeyRequirements)
	rec.IssuesJSON = marshalToString(rec.Issues)
	return r.db.Create(rec).Error
}

func (r *Repository) UpdatePresalesResearchRecord(id string, updates map[string]interface{}) bool {
	for _, key := range []string{"keyRequirements", "issues"} {
		if raw, ok := updates[key]; ok {
			updates[key] = marshalToString(raw)
		}
	}
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.PresalesResearchRecord{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeletePresalesResearchRecord(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.PresalesResearchRecord{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Solution CRUD（#132-#145 方案文档）
// ═══════════════════════════════════════════

func (r *Repository) GetSolutions(oppID string) []model.Solution {
	var list []model.Solution
	q := r.db.Order("created_at DESC")
	if oppID != "" {
		q = q.Where("opportunity_id = ?", oppID)
	}
	q.Find(&list)
	for i := range list {
		json.Unmarshal([]byte(list[i].ChangeLogJSON), &list[i].ChangeLog)
		json.Unmarshal([]byte(list[i].ReviewsJSON), &list[i].Reviews)
		if list[i].ChangeLog == nil {
			list[i].ChangeLog = []model.SolutionChangeEntry{}
		}
		if list[i].Reviews == nil {
			list[i].Reviews = []model.SolutionReviewEntry{}
		}
	}
	return list
}

func (r *Repository) GetSolution(id string) *model.Solution {
	var s model.Solution
	if err := r.db.Where("id = ?", id).First(&s).Error; err != nil {
		return nil
	}
	json.Unmarshal([]byte(s.ChangeLogJSON), &s.ChangeLog)
	json.Unmarshal([]byte(s.ReviewsJSON), &s.Reviews)
	if s.ChangeLog == nil {
		s.ChangeLog = []model.SolutionChangeEntry{}
	}
	if s.Reviews == nil {
		s.Reviews = []model.SolutionReviewEntry{}
	}
	return &s
}

func (r *Repository) CreateSolution(s *model.Solution) error {
	if s.ID == "" {
		s.ID = fmt.Sprintf("sol-%d", time.Now().UnixNano())
	}
	if s.CreatedAt == "" {
		s.CreatedAt = time.Now().Format("2006-01-02")
	}
	s.ChangeLogJSON = marshalToString(s.ChangeLog)
	s.ReviewsJSON = marshalToString(s.Reviews)
	return r.db.Create(s).Error
}

func (r *Repository) UpdateSolution(id string, updates map[string]interface{}) bool {
	for _, key := range []string{"changeLog", "reviews"} {
		if raw, ok := updates[key]; ok {
			updates[key] = marshalToString(raw)
		}
	}
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.Solution{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteSolution(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.Solution{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Demo CRUD（#146-#152 产品演示）
// ═══════════════════════════════════════════

func (r *Repository) GetDemos(oppID string) []model.Demo {
	var list []model.Demo
	q := r.db.Order("created_at DESC")
	if oppID != "" {
		q = q.Where("opportunity_id = ?", oppID)
	}
	q.Find(&list)
	for i := range list {
		json.Unmarshal([]byte(list[i].ParticipantsJSON), &list[i].Participants)
		json.Unmarshal([]byte(list[i].FeedbacksJSON), &list[i].Feedbacks)
		if list[i].Participants == nil {
			list[i].Participants = []string{}
		}
		if list[i].Feedbacks == nil {
			list[i].Feedbacks = []model.DemoFeedbackEntry{}
		}
	}
	return list
}

func (r *Repository) CreateDemo(d *model.Demo) error {
	if d.ID == "" {
		d.ID = fmt.Sprintf("demo-%d", time.Now().UnixNano())
	}
	if d.CreatedAt == "" {
		d.CreatedAt = time.Now().Format("2006-01-02")
	}
	d.ParticipantsJSON = marshalToString(d.Participants)
	d.FeedbacksJSON = marshalToString(d.Feedbacks)
	return r.db.Create(d).Error
}

func (r *Repository) UpdateDemo(id string, updates map[string]interface{}) bool {
	for _, key := range []string{"participants", "feedbacks"} {
		if raw, ok := updates[key]; ok {
			updates[key] = marshalToString(raw)
		}
	}
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.Demo{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteDemo(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.Demo{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// POC CRUD（#153-#164 POC验证）
// ═══════════════════════════════════════════

func (r *Repository) GetPOCProjects(oppID string) []model.POCProject {
	var list []model.POCProject
	q := r.db.Order("created_at DESC")
	if oppID != "" {
		q = q.Where("opportunity_id = ?", oppID)
	}
	q.Find(&list)
	for i := range list {
		json.Unmarshal([]byte(list[i].SuccessCriteriaJSON), &list[i].SuccessCriteria)
		if list[i].SuccessCriteria == nil {
			list[i].SuccessCriteria = []model.POCCriterion{}
		}
	}
	return list
}

func (r *Repository) GetPOCProject(id string) *model.POCProject {
	var p model.POCProject
	if err := r.db.Where("id = ?", id).First(&p).Error; err != nil {
		return nil
	}
	json.Unmarshal([]byte(p.SuccessCriteriaJSON), &p.SuccessCriteria)
	if p.SuccessCriteria == nil {
		p.SuccessCriteria = []model.POCCriterion{}
	}
	return &p
}

func (r *Repository) CreatePOCProject(p *model.POCProject) error {
	if p.ID == "" {
		p.ID = fmt.Sprintf("poc-%d", time.Now().UnixNano())
	}
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format("2006-01-02")
	}
	p.SuccessCriteriaJSON = marshalToString(p.SuccessCriteria)
	p.TotalCost = p.LaborCost + p.EnvCost + p.LicenseCost + p.TravelCost
	return r.db.Create(p).Error
}

func (r *Repository) UpdatePOCProject(id string, updates map[string]interface{}) bool {
	if raw, ok := updates["successCriteria"]; ok {
		updates["success_criteria"] = marshalToString(raw)
		delete(updates, "successCriteria")
	}
	// 成本键改列名；任一成本变更时重算总成本
	costCols := map[string]string{"laborCost": "labor_cost", "envCost": "env_cost", "licenseCost": "license_cost", "travelCost": "travel_cost"}
	costChanged := false
	for k, col := range costCols {
		if v, ok := updates[k]; ok {
			updates[col] = v
			delete(updates, k)
			costChanged = true
		}
	}
	if costChanged {
		var p model.POCProject
		if err := r.db.Where("id = ?", id).First(&p).Error; err == nil {
			if v, ok := updates["labor_cost"]; ok {
				p.LaborCost = repoFloat64(v)
			}
			if v, ok := updates["env_cost"]; ok {
				p.EnvCost = repoFloat64(v)
			}
			if v, ok := updates["license_cost"]; ok {
				p.LicenseCost = repoFloat64(v)
			}
			if v, ok := updates["travel_cost"]; ok {
				p.TravelCost = repoFloat64(v)
			}
			updates["total_cost"] = p.LaborCost + p.EnvCost + p.LicenseCost + p.TravelCost
		}
	}
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.POCProject{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeletePOCProject(id string) bool {
	r.db.Where("poc_id = ?", id).Delete(&model.POCIssue{})
	result := r.db.Where("id = ?", id).Delete(&model.POCProject{})
	return result.RowsAffected > 0
}

func (r *Repository) GetPOCIssues(pocID string) []model.POCIssue {
	var list []model.POCIssue
	r.db.Where("poc_id = ?", pocID).Order("created_at DESC").Find(&list)
	return list
}

func (r *Repository) CreatePOCIssue(issue *model.POCIssue) error {
	if issue.ID == "" {
		issue.ID = fmt.Sprintf("pociss-%d", time.Now().UnixNano())
	}
	if issue.CreatedAt == "" {
		issue.CreatedAt = time.Now().Format("2006-01-02")
	}
	return r.db.Create(issue).Error
}

func (r *Repository) UpdatePOCIssue(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.POCIssue{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeletePOCIssue(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.POCIssue{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Tech Exchange / Question CRUD（#165-#170 技术交流）
// ═══════════════════════════════════════════

func (r *Repository) GetTechExchanges(oppID string) []model.TechExchange {
	var list []model.TechExchange
	q := r.db.Order("created_at DESC")
	if oppID != "" {
		q = q.Where("opportunity_id = ?", oppID)
	}
	q.Find(&list)
	for i := range list {
		json.Unmarshal([]byte(list[i].ActionItemsJSON), &list[i].ActionItems)
		if list[i].ActionItems == nil {
			list[i].ActionItems = []model.TechActionItem{}
		}
	}
	return list
}

func (r *Repository) CreateTechExchange(t *model.TechExchange) error {
	if t.ID == "" {
		t.ID = fmt.Sprintf("tex-%d", time.Now().UnixNano())
	}
	if t.CreatedAt == "" {
		t.CreatedAt = time.Now().Format("2006-01-02")
	}
	t.ActionItemsJSON = marshalToString(t.ActionItems)
	return r.db.Create(t).Error
}

func (r *Repository) UpdateTechExchange(id string, updates map[string]interface{}) bool {
	if raw, ok := updates["actionItems"]; ok {
		updates["action_items"] = marshalToString(raw)
		delete(updates, "actionItems")
	}
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.TechExchange{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteTechExchange(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.TechExchange{})
	return result.RowsAffected > 0
}

func (r *Repository) GetTechQuestions(oppID string) []model.TechQuestion {
	var list []model.TechQuestion
	q := r.db.Order("created_at DESC")
	if oppID != "" {
		q = q.Where("opportunity_id = ?", oppID)
	}
	q.Find(&list)
	return list
}

func (r *Repository) CreateTechQuestion(q *model.TechQuestion) error {
	if q.ID == "" {
		q.ID = fmt.Sprintf("tq-%d", time.Now().UnixNano())
	}
	if q.CreatedAt == "" {
		q.CreatedAt = time.Now().Format("2006-01-02")
	}
	return r.db.Create(q).Error
}

func (r *Repository) UpdateTechQuestion(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.TechQuestion{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteTechQuestion(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.TechQuestion{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Quotation CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetQuotations(oppID string) []model.Quotation {
	var list []model.Quotation
	r.db.Where("opportunity_id = ?", oppID).Order("created_at DESC").Find(&list)
	return list
}

// GetAllQuotations 全量报价单列表（oppId 非空时按商机过滤）
func (r *Repository) GetAllQuotations(oppID string) []model.Quotation {
	var list []model.Quotation
	q := r.db.Model(&model.Quotation{})
	if oppID != "" {
		q = q.Where("opportunity_id = ?", oppID)
	}
	q.Order("created_at DESC").Find(&list)
	return list
}

func (r *Repository) GetQuotation(id string) *model.Quotation {
	var q model.Quotation
	if err := r.db.Where("id = ?", id).First(&q).Error; err != nil {
		return nil
	}
	return &q
}

func (r *Repository) CreateQuotation(q *model.Quotation) error {
	if q.ID == "" {
		q.ID = fmt.Sprintf("quot-%d", time.Now().UnixNano())
	}
	if q.QuotNumber == "" {
		// QT-YYYYMM-XXXX（#185/A6-01 报价编号自动生成，并发安全）
		month := time.Now().Format("200601")
		q.QuotNumber = fmt.Sprintf("QT-%s-%04d", month, r.NextBizNumber("quotation", month))
	}
	if q.CreatedAt == "" {
		q.CreatedAt = time.Now().Format("2006-01-02")
	}
	if q.Status == "" {
		q.Status = "draft"
	}
	if q.Version == 0 {
		q.Version = 1
	}
	return r.db.Create(q).Error
}

func (r *Repository) UpdateQuotation(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.Quotation{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteQuotation(id string) bool {
	// Also delete items and versions
	r.db.Where("quotation_id = ?", id).Delete(&model.QuotationItem{})
	r.db.Where("quotation_id = ?", id).Delete(&model.QuotationVersion{})
	result := r.db.Where("id = ?", id).Delete(&model.Quotation{})
	return result.RowsAffected > 0
}

func (r *Repository) UpdateQuotationStatus(id, status string) bool {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now().Format("2006-01-02"),
	}
	now := time.Now().Format("2006-01-02")
	switch status {
	case "approved":
		updates["approved_at"] = now
	case "sent":
		updates["sent_at"] = now
	case "confirmed":
		updates["confirmed_at"] = now
	}
	result := r.db.Model(&model.Quotation{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

// UpdateQuotationStatusWhere H5 乐观更新：仅当当前状态与扫描时一致才变更，
// 避免调度器与 API 并发覆盖（如 API 已确认但调度器仍置 expired）。
func (r *Repository) UpdateQuotationStatusWhere(id, expectedStatus, newStatus string) bool {
	updates := map[string]interface{}{
		"status":     newStatus,
		"updated_at": time.Now().Format("2006-01-02"),
	}
	result := r.db.Model(&model.Quotation{}).Where("id = ? AND status = ?", id, expectedStatus).Updates(updates)
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// Quotation Item CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetQuotationItems(quotID string) []model.QuotationItem {
	var list []model.QuotationItem
	r.db.Where("quotation_id = ?", quotID).Order("sort_order ASC, created_at ASC").Find(&list)
	return list
}

func (r *Repository) CreateQuotationItem(item *model.QuotationItem) error {
	if item.ID == "" {
		item.ID = fmt.Sprintf("qitem-%d", time.Now().UnixNano())
	}
	if item.CreatedAt == "" {
		item.CreatedAt = time.Now().Format("2006-01-02")
	}
	if item.Subtotal == 0 && item.UnitPrice > 0 && item.Quantity > 0 {
		item.Subtotal = item.UnitPrice * item.Quantity
	}
	return r.db.Create(&item).Error
}

func (r *Repository) UpdateQuotationItem(id string, updates map[string]interface{}) bool {
	result := r.db.Model(&model.QuotationItem{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteQuotationItem(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.QuotationItem{})
	return result.RowsAffected > 0
}

func (r *Repository) BatchCreateQuotationItems(items []model.QuotationItem) error {
	for i := range items {
		if items[i].ID == "" {
			items[i].ID = fmt.Sprintf("qitem-%d", time.Now().UnixNano()+int64(i))
		}
		if items[i].CreatedAt == "" {
			items[i].CreatedAt = time.Now().Format("2006-01-02")
		}
		if items[i].Subtotal == 0 && items[i].UnitPrice > 0 && items[i].Quantity > 0 {
			items[i].Subtotal = items[i].UnitPrice * items[i].Quantity
		}
	}
	return r.db.Create(&items).Error
}

// RecalcQuotationTotal recalculates total amount from items（final_amount 应用折扣率）
func (r *Repository) RecalcQuotationTotal(quotID string) float64 {
	items := r.GetQuotationItems(quotID)
	var total float64
	for _, item := range items {
		total += item.Subtotal
	}
	discountRate := 100.0
	if q := r.GetQuotation(quotID); q != nil && q.DiscountRate > 0 {
		discountRate = q.DiscountRate
	}
	final := total * discountRate / 100
	r.db.Model(&model.Quotation{}).Where("id = ?", quotID).Updates(map[string]interface{}{
		"total_amount": total,
		"final_amount": final,
	})
	return final
}

// ═══════════════════════════════════════════
// Quotation Version CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetQuotationVersions(quotID string) []model.QuotationVersion {
	var list []model.QuotationVersion
	r.db.Where("quotation_id = ?", quotID).Order("version DESC").Find(&list)
	return list
}

func (r *Repository) CreateQuotationVersion(v model.QuotationVersion) error {
	if v.ID == "" {
		v.ID = fmt.Sprintf("qv-%d", time.Now().UnixNano())
	}
	if v.CreatedAt == "" {
		v.CreatedAt = time.Now().Format("2006-01-02")
	}
	return r.db.Create(&v).Error
}

// ═══════════════════════════════════════════
// Cost Estimation CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetCostEstimations(oppID string) []model.CostEstimation {
	var list []model.CostEstimation
	r.db.Where("opportunity_id = ?", oppID).Order("created_at DESC").Find(&list)
	return list
}

func (r *Repository) GetCostEstimation(id string) *model.CostEstimation {
	var e model.CostEstimation
	if err := r.db.Where("id = ?", id).First(&e).Error; err != nil {
		return nil
	}
	return &e
}

func (r *Repository) CreateCostEstimation(e model.CostEstimation) error {
	if e.ID == "" {
		e.ID = fmt.Sprintf("cost-%d", time.Now().UnixNano())
	}
	if e.CreatedAt == "" {
		e.CreatedAt = time.Now().Format("2006-01-02")
	}
	e.TotalCost = e.LaborCost + e.HardwareCost + e.SoftwareCost + e.Outsourcing + e.TravelCost + e.ManagementCost + e.RiskReserve
	// #178 利润率测算：未手填且关联报价单时自动计算毛利率
	if e.ProfitRate == 0 && e.QuotationID != "" {
		if q := r.GetQuotation(e.QuotationID); q != nil && q.FinalAmount > 0 {
			e.ProfitRate = (q.FinalAmount - e.TotalCost) / q.FinalAmount * 100
		}
	}
	return r.db.Create(&e).Error
}

func (r *Repository) UpdateCostEstimation(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02")
	result := r.db.Model(&model.CostEstimation{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteCostEstimation(id string) bool {
	result := r.db.Where("id = ?", id).Delete(&model.CostEstimation{})
	return result.RowsAffected > 0
}

// ═══════════════════════════════════════════
// 阶段五/六补强：基线确认 / 报价扫描 / 售前成本聚合
// ═══════════════════════════════════════════

// ConfirmRequirementsBaseline #129 需求确认：整单需求批量确认并锁定基线
func (r *Repository) ConfirmRequirementsBaseline(oppID string, confirmedBy string) int64 {
	result := r.db.Model(&model.Requirement{}).
		Where("opportunity_id = ? AND status <> ?", oppID, "confirmed").
		Updates(map[string]interface{}{
			"status":     "confirmed",
			"note":       fmt.Sprintf("基线锁定@%s by %s", time.Now().Format("2006-01-02"), confirmedBy),
			"updated_at": time.Now().Format("2006-01-02"),
		})
	return result.RowsAffected
}

// GetSweepQuotations 取活跃且有有效期的报价单（到期/跟进扫描用）
func (r *Repository) GetSweepQuotations() []model.Quotation {
	var list []model.Quotation
	r.db.Where("status IN ? AND valid_until <> ''",
		[]string{"approved", "sent", "feedback", "negotiating"}).Find(&list)
	return list
}

// PresalesCostSummary #172 售前成本归集（按商机聚合）
type PresalesCostSummary struct {
	OpportunityID     string  `json:"opportunityId"`
	OpportunityName   string  `json:"opportunityName"`
	TaskCount         int64   `json:"taskCount"`
	WorkHourEntries   int64   `json:"workHourEntries"`
	TotalHours        float64 `json:"totalHours"`
	EstimatedCost     float64 `json:"estimatedCost"`
	QuotationCost     float64 `json:"quotationCost"`
	POCCost           float64 `json:"pocCost"`
	TotalPresalesCost float64 `json:"totalPresalesCost"`
}

// GetPresalesCostSummaries 按商机聚合售前投入；oppID 非空时仅返回该商机
func (r *Repository) GetPresalesCostSummaries(oppID string, hourlyRate float64) []PresalesCostSummary {
	oppFilter := ""
	args := []interface{}{}
	if oppID != "" {
		oppFilter = "WHERE w.opportunity_id = ?"
		args = append(args, oppID)
	}
	type hourRow struct {
		OpportunityID string
		Entries       int64
		Hours         float64
	}
	var hourRows []hourRow
	r.db.Raw(`SELECT w.opportunity_id, count(*) AS entries, coalesce(sum(w.hours),0) AS hours
		FROM presales_work_hours w `+oppFilter+` GROUP BY w.opportunity_id`, args...).Scan(&hourRows)

	byOpp := map[string]*PresalesCostSummary{}
	for _, hr := range hourRows {
		s := &PresalesCostSummary{OpportunityID: hr.OpportunityID, WorkHourEntries: hr.Entries, TotalHours: hr.Hours}
		s.EstimatedCost = hr.Hours * hourlyRate
		byOpp[hr.OpportunityID] = s
	}

	var taskRows []struct {
		OpportunityID string
		Cnt           int64
	}
	taskFilter := strings.Replace(oppFilter, "w.opportunity_id", "opportunity_id", 1)
	r.db.Raw(`SELECT opportunity_id, count(*) AS cnt FROM presales_tasks `+taskFilter+` GROUP BY opportunity_id`, args...).Scan(&taskRows)
	for _, tr := range taskRows {
		if s, ok := byOpp[tr.OpportunityID]; ok {
			s.TaskCount = tr.Cnt
		} else {
			byOpp[tr.OpportunityID] = &PresalesCostSummary{OpportunityID: tr.OpportunityID, TaskCount: tr.Cnt}
		}
	}

	var costRows []struct {
		OpportunityID string
		Cost          float64
	}
	r.db.Raw(`SELECT opportunity_id, coalesce(sum(total_cost),0) AS cost FROM cost_estimations `+taskFilter+` GROUP BY opportunity_id`, args...).Scan(&costRows)
	for _, cr := range costRows {
		if s, ok := byOpp[cr.OpportunityID]; ok {
			s.QuotationCost = cr.Cost
		} else {
			byOpp[cr.OpportunityID] = &PresalesCostSummary{OpportunityID: cr.OpportunityID, QuotationCost: cr.Cost}
		}
	}

	var pocRows []struct {
		OpportunityID string
		Cost          float64
	}
	r.db.Raw(`SELECT opportunity_id, coalesce(sum(total_cost),0) AS cost FROM poc_projects `+taskFilter+` GROUP BY opportunity_id`, args...).Scan(&pocRows)
	for _, pr := range pocRows {
		if s, ok := byOpp[pr.OpportunityID]; ok {
			s.POCCost = pr.Cost
		} else {
			byOpp[pr.OpportunityID] = &PresalesCostSummary{OpportunityID: pr.OpportunityID, POCCost: pr.Cost}
		}
	}

	list := make([]PresalesCostSummary, 0, len(byOpp))
	oppIDs := make([]string, 0, len(byOpp))
	for id := range byOpp {
		oppIDs = append(oppIDs, id)
	}
	if len(oppIDs) > 0 {
		var opps []model.Opportunity
		r.db.Where("id IN ?", oppIDs).Find(&opps)
		nameByID := map[string]string{}
		for _, o := range opps {
			nameByID[o.ID] = o.Name
		}
		for id, s := range byOpp {
			s.OpportunityName = nameByID[id]
			s.TotalPresalesCost = s.EstimatedCost + s.POCCost
			list = append(list, *s)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].TotalPresalesCost > list[j].TotalPresalesCost })
	return list
}

// ═══════════════════════════════════════════
// Negotiation Record CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetNegotiationRecords(oppID string) []model.NegotiationRecord {
	var list []model.NegotiationRecord
	r.db.Where("opportunity_id = ?", oppID).Order("round DESC, created_at DESC").Find(&list)
	return list
}

func (r *Repository) CreateNegotiationRecord(nr model.NegotiationRecord) error {
	if nr.ID == "" {
		nr.ID = fmt.Sprintf("nego-%d", time.Now().UnixNano())
	}
	if nr.CreatedAt == "" {
		nr.CreatedAt = time.Now().Format("2006-01-02")
	}
	if nr.Round == 0 {
		// Auto-increment round for this opp
		var maxRound int
		r.db.Model(&model.NegotiationRecord{}).Where("opportunity_id = ?", nr.OpportunityID).Select("COALESCE(MAX(round), 0)").Scan(&maxRound)
		nr.Round = maxRound + 1
	}
	return r.db.Create(&nr).Error
}

func (r *Repository) UpdateNegotiationRecord(id string, updates map[string]interface{}) bool {
	result := r.db.Model(&model.NegotiationRecord{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteNegotiationRecord(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.NegotiationRecord{}).RowsAffected > 0
}

// ═══════════════════════════════════════════
// Opportunity Prediction CRUD
// ═══════════════════════════════════════════

func (r *Repository) GetPredictions(period string) []model.OpportunityPrediction {
	var list []model.OpportunityPrediction
	query := r.db.Order("created_at DESC")
	if period != "" {
		query = query.Where("period = ?", period)
	}
	query.Find(&list)
	return list
}

func (r *Repository) CreatePrediction(p model.OpportunityPrediction) error {
	if p.ID == "" {
		p.ID = fmt.Sprintf("pred-%d", time.Now().UnixNano())
	}
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format("2006-01-02")
	}
	return r.db.Create(&p).Error
}

func (r *Repository) UpdatePrediction(id string, updates map[string]interface{}) bool {
	result := r.db.Model(&model.OpportunityPrediction{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

// ============================================================
// 商机评审会 (Opportunity Review) Repository
// ============================================================

func (r *Repository) GetOpportunityReviews(status string) []model.OpportunityReview {
	var list []model.OpportunityReview
	q := r.db.Order("review_date DESC")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Find(&list)
	for i := range list {
		json.Unmarshal([]byte(list[i].AttendeeIDsJSON), &list[i].AttendeeIDs)
		json.Unmarshal([]byte(list[i].OpportunityIDsJSON), &list[i].OpportunityIDs)
		json.Unmarshal([]byte(list[i].DecisionsJSON), &list[i].Decisions)
	}
	return list
}

func (r *Repository) GetOpportunityReview(id string) *model.OpportunityReview {
	var item model.OpportunityReview
	if err := r.db.Where("id = ?", id).First(&item).Error; err != nil {
		return nil
	}
	json.Unmarshal([]byte(item.AttendeeIDsJSON), &item.AttendeeIDs)
	json.Unmarshal([]byte(item.OpportunityIDsJSON), &item.OpportunityIDs)
	json.Unmarshal([]byte(item.DecisionsJSON), &item.Decisions)
	return &item
}

func (r *Repository) CreateOpportunityReview(rev *model.OpportunityReview) error {
	if rev.ID == "" {
		rev.ID = fmt.Sprintf("rev-%d", time.Now().UnixNano())
	}
	if rev.CreatedAt == "" {
		rev.CreatedAt = time.Now().Format(time.RFC3339)
	}
	b, _ := json.Marshal(rev.AttendeeIDs)
	rev.AttendeeIDsJSON = string(b)
	b, _ = json.Marshal(rev.OpportunityIDs)
	rev.OpportunityIDsJSON = string(b)
	b, _ = json.Marshal(rev.Decisions)
	rev.DecisionsJSON = string(b)
	return r.db.Create(&rev).Error
}

func (r *Repository) UpdateOpportunityReview(id string, updates map[string]interface{}) bool {
	if v, ok := updates["attendeeIds"]; ok {
		b, _ := json.Marshal(v)
		updates["attendee_ids"] = string(b)
		delete(updates, "attendeeIds")
	}
	if v, ok := updates["opportunityIds"]; ok {
		b, _ := json.Marshal(v)
		updates["opportunity_ids"] = string(b)
		delete(updates, "opportunityIds")
	}
	if v, ok := updates["decisions"]; ok {
		b, _ := json.Marshal(v)
		updates["decisions"] = string(b)
		delete(updates, "decisions")
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.OpportunityReview{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteOpportunityReview(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.OpportunityReview{}).RowsAffected > 0
}

// ============================================================
// 收入预测 (Revenue Forecast) Repository
// ============================================================

func (r *Repository) GetRevenueForecasts(period, ownerID string) []model.RevenueForecast {
	var list []model.RevenueForecast
	q := r.db.Order("period DESC")
	if period != "" {
		q = q.Where("period = ?", period)
	}
	if ownerID != "" {
		q = q.Where("owner_id = ? OR owner_id = '' OR owner_id IS NULL", ownerID)
	}
	q.Find(&list)
	return list
}

func (r *Repository) UpsertRevenueForecast(f model.RevenueForecast) error {
	var existing model.RevenueForecast
	q := r.db.Where("period = ?", f.Period)
	if f.OwnerID != "" {
		q = q.Where("owner_id = ?", f.OwnerID)
	} else {
		q = q.Where("owner_id = '' OR owner_id IS NULL")
	}
	if err := q.First(&existing).Error; err == nil {
		// Update
		updates := map[string]interface{}{
			"commit_amount":    f.CommitAmount,
			"best_case_amount": f.BestCaseAmount,
			"pipeline_amount":  f.PipelineAmount,
			"weighted_amount":  f.WeightedAmount,
			"target_amount":    f.TargetAmount,
			"closed_amount":    f.ClosedAmount,
			"note":             f.Note,
			"updated_at":       time.Now().Format(time.RFC3339),
		}
		return r.db.Model(&model.RevenueForecast{}).Where("id = ?", existing.ID).Updates(updates).Error
	}
	// Create
	if f.ID == "" {
		f.ID = fmt.Sprintf("fc-%d", time.Now().UnixNano())
	}
	f.CreatedAt = time.Now().Format(time.RFC3339)
	return r.db.Create(&f).Error
}

// ComputeRevenueForecast 从商机数据自动计算收入预测
func (r *Repository) ComputeRevenueForecast(period string, stages []model.OpportunityStage) model.RevenueForecast {
	var opps []model.Opportunity
	r.db.Where("stage NOT IN ('closed_lost')").Find(&opps)

	fc := model.RevenueForecast{Period: period}
	for _, opp := range opps {
		amount := float64(opp.Amount)
		fc.PipelineAmount += amount

		prob := float64(opp.Probability) / 100.0
		if opp.WinRateManual != nil {
			prob = *opp.WinRateManual / 100.0
		} else if opp.WinRateSys > 0 {
			prob = opp.WinRateSys / 100.0
		}
		fc.WeightedAmount += amount * prob

		if opp.Stage == "closed_won" {
			fc.ClosedAmount += amount
		} else if prob >= 0.8 {
			fc.CommitAmount += amount
		} else if prob >= 0.5 {
			fc.BestCaseAmount += amount
		}
	}
	return fc
}

// ============================================================
// Phase 1: 招投标管理 (Bidding & Tendering) Repository
// ============================================================

func (r *Repository) GetBidProjects() []model.BidProject {
	var items []model.BidProject
	r.db.Order("created_at DESC").Find(&items)
	for i := range items {
		loadBidJSON(&items[i])
	}
	return items
}

func (r *Repository) GetBidProject(id string) (model.BidProject, bool) {
	var p model.BidProject
	if r.db.First(&p, "id = ?", id).Error != nil {
		return p, false
	}
	loadBidJSON(&p)
	return p, true
}

func (r *Repository) CreateBidProject(p *model.BidProject) {
	if p.ID == "" {
		p.ID = fmt.Sprintf("bid-%d", time.Now().UnixNano())
	}
	if p.BidNumber == "" {
		month := time.Now().Format("200601")
		p.BidNumber = fmt.Sprintf("BID-%s-%04d", month, r.NextBizNumber("bid", month))
	}
	if p.Status == "" {
		p.Status = "draft"
	}
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format(time.RFC3339)
	}
	p.UpdatedAt = p.CreatedAt
	if len(p.TeamMembers) > 0 {
		b, _ := json.Marshal(p.TeamMembers)
		p.TeamMembersJSON = string(b)
	}
	if len(p.Interpretation) > 0 {
		b, _ := json.Marshal(p.Interpretation)
		p.InterpretationJSON = string(b)
	}
	r.db.Create(p)
}

func (r *Repository) UpdateBidProject(id string, updates map[string]interface{}) bool {
	if teamMembers, ok := updates["teamMembers"]; ok {
		b, _ := json.Marshal(teamMembers)
		updates["team_members"] = string(b)
		delete(updates, "teamMembers")
	}
	if interpretation, ok := updates["interpretation"]; ok {
		b, _ := json.Marshal(interpretation)
		updates["interpretation"] = string(b)
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	result := r.db.Model(&model.BidProject{}).Where("id = ?", id).Updates(updates)
	return result.RowsAffected > 0
}

func (r *Repository) DeleteBidProject(id string) bool {
	r.db.Where("bid_project_id = ?", id).Delete(&model.BidDocument{})
	r.db.Where("bid_project_id = ?", id).Delete(&model.BidReview{})
	r.db.Where("bid_project_id = ?", id).Delete(&model.BidGuarantee{})
	r.db.Where("bid_project_id = ?", id).Delete(&model.BidCompetitor{})
	r.db.Where("bid_project_id = ?", id).Delete(&model.BidOpeningRecord{})
	r.db.Where("bid_project_id = ?", id).Delete(&model.BidTask{})
	r.db.Where("bid_project_id = ?", id).Delete(&model.BidQuestion{})
	r.db.Where("bid_project_id = ?", id).Delete(&model.BidResponseItem{})
	result := r.db.Delete(&model.BidProject{}, "id = ?", id)
	return result.RowsAffected > 0
}

func loadBidJSON(p *model.BidProject) {
	json.Unmarshal([]byte(p.TeamMembersJSON), &p.TeamMembers)
	if p.TeamMembers == nil {
		p.TeamMembers = []string{}
	}
	json.Unmarshal([]byte(p.InterpretationJSON), &p.Interpretation)
	if p.Interpretation == nil {
		p.Interpretation = map[string]interface{}{}
	}
}

// AdvanceBidStatus 投标项目状态机流转（#231-#234 状态管理）。
// draft→decision→preparing→reviewing→submitted→opened→won/lost→archived，canceled 任意可达。
func (r *Repository) AdvanceBidStatus(id, to string) bool {
	transitions := map[string][]string{
		"draft":     {"decision", "canceled"},
		"decision":  {"preparing", "canceled"},
		"preparing": {"reviewing", "canceled"},
		"reviewing": {"submitted", "preparing", "canceled"},
		"submitted": {"opened", "canceled"},
		"opened":    {"won", "lost"},
		"won":       {"archived"},
		"lost":      {"archived"},
		"canceled":  {},
		"archived":  {},
	}
	var p model.BidProject
	if err := r.db.Where("id = ?", id).First(&p).Error; err != nil {
		return false
	}
	allowed := false
	for _, s := range transitions[p.Status] {
		if s == to {
			allowed = true
			break
		}
	}
	if !allowed {
		return false
	}
	updates := map[string]interface{}{"status": to, "updated_at": time.Now().Format(time.RFC3339)}
	if to == "archived" {
		updates["archived_at"] = time.Now().Format("2006-01-02 15:04")
	}
	return r.db.Model(&model.BidProject{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// BidDocument CRUD
func (r *Repository) GetBidDocuments(bidProjectID string) []model.BidDocument {
	var items []model.BidDocument
	r.db.Where("bid_project_id = ?", bidProjectID).Order("sort_order ASC").Find(&items)
	return items
}
func (r *Repository) CreateBidDocument(d model.BidDocument) {
	if d.ID == "" {
		d.ID = fmt.Sprintf("bdoc-%d", time.Now().UnixNano())
	}
	if d.CreatedAt == "" {
		d.CreatedAt = time.Now().Format(time.RFC3339)
	}
	d.UpdatedAt = d.CreatedAt
	r.db.Create(&d)
}
func (r *Repository) UpdateBidDocument(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.BidDocument{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteBidDocument(id string) bool {
	return r.db.Delete(&model.BidDocument{}, "id = ?", id).RowsAffected > 0
}

// BidReview CRUD
func (r *Repository) GetBidReviews(bidProjectID string) []model.BidReview {
	var items []model.BidReview
	r.db.Where("bid_project_id = ?", bidProjectID).Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].IssuesFoundJSON), &items[i].IssuesFound)
	}
	return items
}
func (r *Repository) CreateBidReview(rv model.BidReview) {
	if rv.ID == "" {
		rv.ID = fmt.Sprintf("brev-%d", time.Now().UnixNano())
	}
	if rv.CreatedAt == "" {
		rv.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(rv.IssuesFound) > 0 {
		b, _ := json.Marshal(rv.IssuesFound)
		rv.IssuesFoundJSON = string(b)
	}
	r.db.Create(&rv)
}

// BidGuarantee CRUD
func (r *Repository) GetBidGuarantees(bidProjectID string) []model.BidGuarantee {
	var items []model.BidGuarantee
	r.db.Where("bid_project_id = ?", bidProjectID).Find(&items)
	return items
}
func (r *Repository) CreateBidGuarantee(g model.BidGuarantee) {
	if g.ID == "" {
		g.ID = fmt.Sprintf("bguar-%d", time.Now().UnixNano())
	}
	if g.CreatedAt == "" {
		g.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(&g)
}
func (r *Repository) UpdateBidGuarantee(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.BidGuarantee{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// BidCompetitor CRUD
func (r *Repository) GetBidCompetitors(bidProjectID string) []model.BidCompetitor {
	var items []model.BidCompetitor
	r.db.Where("bid_project_id = ?", bidProjectID).Find(&items)
	return items
}
func (r *Repository) CreateBidCompetitor(c model.BidCompetitor) {
	if c.ID == "" {
		c.ID = fmt.Sprintf("bcomp-%d", time.Now().UnixNano())
	}
	if c.CreatedAt == "" {
		c.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(&c)
}
func (r *Repository) UpdateBidCompetitor(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.BidCompetitor{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteBidCompetitor(id string) bool {
	return r.db.Delete(&model.BidCompetitor{}, "id = ?", id).RowsAffected > 0
}

// BidOpeningRecord CRUD
func (r *Repository) GetBidOpeningRecords(bidProjectID string) []model.BidOpeningRecord {
	var items []model.BidOpeningRecord
	r.db.Where("bid_project_id = ?", bidProjectID).Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].AttendeesJSON), &items[i].Attendees)
		json.Unmarshal([]byte(items[i].JudgeQuestionsJSON), &items[i].JudgeQuestions)
		json.Unmarshal([]byte(items[i].OurAnswersJSON), &items[i].OurAnswers)
	}
	return items
}
func (r *Repository) CreateBidOpeningRecord(o model.BidOpeningRecord) {
	if o.ID == "" {
		o.ID = fmt.Sprintf("bopen-%d", time.Now().UnixNano())
	}
	if o.CreatedAt == "" {
		o.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(o.Attendees) > 0 {
		b, _ := json.Marshal(o.Attendees)
		o.AttendeesJSON = string(b)
	}
	if len(o.JudgeQuestions) > 0 {
		b, _ := json.Marshal(o.JudgeQuestions)
		o.JudgeQuestionsJSON = string(b)
	}
	if len(o.OurAnswers) > 0 {
		b, _ := json.Marshal(o.OurAnswers)
		o.OurAnswersJSON = string(b)
	}
	r.db.Create(&o)
}

// BidTask CRUD（#217/#218 投标分工）
func (r *Repository) GetBidTasks(bidProjectID string) []model.BidTask {
	var items []model.BidTask
	r.db.Where("bid_project_id = ?", bidProjectID).Order("due_date ASC, created_at ASC").Find(&items)
	return items
}
func (r *Repository) CreateBidTask(t model.BidTask) {
	if t.ID == "" {
		t.ID = fmt.Sprintf("btask-%d", time.Now().UnixNano())
	}
	if t.CreatedAt == "" {
		t.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if t.Status == "" {
		t.Status = "pending"
	}
	t.UpdatedAt = t.CreatedAt
	r.db.Create(&t)
}
func (r *Repository) UpdateBidTask(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.BidTask{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteBidTask(id string) bool {
	return r.db.Delete(&model.BidTask{}, "id = ?", id).RowsAffected > 0
}

// BidQuestion CRUD（#220 答疑澄清）
func (r *Repository) GetBidQuestions(bidProjectID string) []model.BidQuestion {
	var items []model.BidQuestion
	r.db.Where("bid_project_id = ?", bidProjectID).Order("created_at ASC").Find(&items)
	return items
}
func (r *Repository) CreateBidQuestion(q model.BidQuestion) {
	if q.ID == "" {
		q.ID = fmt.Sprintf("bq-%d", time.Now().UnixNano())
	}
	if q.CreatedAt == "" {
		q.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if q.Status == "" {
		q.Status = "open"
	}
	if q.Category == "" {
		q.Category = "technical"
	}
	q.UpdatedAt = q.CreatedAt
	r.db.Create(&q)
}
func (r *Repository) UpdateBidQuestion(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.BidQuestion{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteBidQuestion(id string) bool {
	return r.db.Delete(&model.BidQuestion{}, "id = ?", id).RowsAffected > 0
}

// BidResponseItem CRUD（#221/#228 应标矩阵）
func (r *Repository) GetBidResponseItems(bidProjectID string) []model.BidResponseItem {
	var items []model.BidResponseItem
	r.db.Where("bid_project_id = ?", bidProjectID).Order("seq_no ASC, created_at ASC").Find(&items)
	return items
}
func (r *Repository) CreateBidResponseItem(it model.BidResponseItem) {
	if it.ID == "" {
		it.ID = fmt.Sprintf("bresp-%d", time.Now().UnixNano())
	}
	if it.CreatedAt == "" {
		it.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if it.Status == "" {
		it.Status = "pending"
	}
	if it.ReqType == "" {
		it.ReqType = "normal"
	}
	if it.ResponseType == "" {
		it.ResponseType = "full"
	}
	it.UpdatedAt = it.CreatedAt
	r.db.Create(&it)
}
func (r *Repository) UpdateBidResponseItem(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.BidResponseItem{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteBidResponseItem(id string) bool {
	return r.db.Delete(&model.BidResponseItem{}, "id = ?", id).RowsAffected > 0
}

// ============================================================
// Phase 2: 合同签约增强 Repository
// ============================================================

// ContractTemplate CRUD
func (r *Repository) GetContractTemplates() []model.ContractTemplate {
	var items []model.ContractTemplate
	r.db.Where("status = ?", "active").Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].ClausesJSON), &items[i].Clauses)
	}
	return items
}
func (r *Repository) CreateContractTemplate(t model.ContractTemplate) {
	if t.ID == "" {
		t.ID = fmt.Sprintf("ctmpl-%d", time.Now().UnixNano())
	}
	if t.CreatedAt == "" {
		t.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(t.Clauses) > 0 {
		b, _ := json.Marshal(t.Clauses)
		t.ClausesJSON = string(b)
	}
	r.db.Create(&t)
}
func (r *Repository) UpdateContractTemplate(id string, updates map[string]interface{}) bool {
	if c, ok := updates["clauses"]; ok {
		b, _ := json.Marshal(c)
		updates["clauses"] = string(b)
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ContractTemplate{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteContractTemplate(id string) bool {
	return r.db.Model(&model.ContractTemplate{}).Where("id = ?", id).Update("status", "archived").RowsAffected > 0
}

// ContractClause CRUD
func (r *Repository) GetContractClauses(category string) []model.ContractClause {
	var items []model.ContractClause
	q := r.db
	if category != "" {
		q = q.Where("clause_category = ?", category)
	}
	q.Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].AlternativesJSON), &items[i].Alternatives)
	}
	return items
}
func (r *Repository) CreateContractClause(c model.ContractClause) {
	if c.ID == "" {
		c.ID = fmt.Sprintf("clause-%d", time.Now().UnixNano())
	}
	if c.CreatedAt == "" {
		c.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(c.Alternatives) > 0 {
		b, _ := json.Marshal(c.Alternatives)
		c.AlternativesJSON = string(b)
	}
	r.db.Create(&c)
}
func (r *Repository) UpdateContractClause(id string, updates map[string]interface{}) bool {
	if a, ok := updates["alternatives"]; ok {
		b, _ := json.Marshal(a)
		updates["alternatives"] = string(b)
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ContractClause{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteContractClause(id string) bool {
	return r.db.Delete(&model.ContractClause{}, "id = ?", id).RowsAffected > 0
}

// ContractReview CRUD
func (r *Repository) GetContractReviews(contractID string) []model.ContractReview {
	var items []model.ContractReview
	r.db.Where("contract_id = ?", contractID).Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].RiskItemsJSON), &items[i].RiskItems)
	}
	return items
}
func (r *Repository) CreateContractReview(rv model.ContractReview) {
	if rv.ID == "" {
		rv.ID = fmt.Sprintf("crev-%d", time.Now().UnixNano())
	}
	if rv.CreatedAt == "" {
		rv.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(rv.RiskItems) > 0 {
		b, _ := json.Marshal(rv.RiskItems)
		rv.RiskItemsJSON = string(b)
	}
	r.db.Create(&rv)
}

// ContractChange CRUD
func (r *Repository) GetContractChanges(contractID string) []model.ContractChange {
	var items []model.ContractChange
	r.db.Where("contract_id = ?", contractID).Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].OriginalTermsJSON), &items[i].OriginalTerms)
		json.Unmarshal([]byte(items[i].NewTermsJSON), &items[i].NewTerms)
	}
	return items
}
func (r *Repository) CreateContractChange(c model.ContractChange) {
	if c.ID == "" {
		c.ID = fmt.Sprintf("cchg-%d", time.Now().UnixNano())
	}
	if c.CreatedAt == "" {
		c.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(c.OriginalTerms) > 0 {
		b, _ := json.Marshal(c.OriginalTerms)
		c.OriginalTermsJSON = string(b)
	}
	if len(c.NewTerms) > 0 {
		b, _ := json.Marshal(c.NewTerms)
		c.NewTermsJSON = string(b)
	}
	r.db.Create(&c)
}
func (r *Repository) UpdateContractChange(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ContractChange{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ContractAmendment CRUD（Sprint9 #61）
func (r *Repository) GetContractAmendments(contractID string) []model.ContractAmendment {
	var items []model.ContractAmendment
	r.db.Where("contract_id = ?", contractID).Order("created_at DESC").Find(&items)
	return items
}
func (r *Repository) CreateContractAmendment(a *model.ContractAmendment) {
	if a.ID == "" {
		a.ID = fmt.Sprintf("camend-%d", time.Now().UnixNano())
	}
	if a.CreatedAt == "" {
		a.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(a)
}
func (r *Repository) UpdateContractAmendment(a *model.ContractAmendment) {
	a.UpdatedAt = time.Now().Format(time.RFC3339)
	r.db.Save(a)
}
func (r *Repository) GetContractAmendment(id string) *model.ContractAmendment {
	var a model.ContractAmendment
	if err := r.db.Where("id = ?", id).First(&a).Error; err != nil {
		return nil
	}
	return &a
}

// ContractObligation CRUD
func (r *Repository) GetContractObligations(contractID string) []model.ContractObligation {
	var items []model.ContractObligation
	r.db.Where("contract_id = ?", contractID).Order("due_date ASC").Find(&items)
	return items
}
func (r *Repository) CreateContractObligation(o model.ContractObligation) {
	if o.ID == "" {
		o.ID = fmt.Sprintf("coblig-%d", time.Now().UnixNano())
	}
	if o.CreatedAt == "" {
		o.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(&o)
}
func (r *Repository) UpdateContractObligation(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ContractObligation{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteContractObligation(id string) bool {
	return r.db.Delete(&model.ContractObligation{}, "id = ?", id).RowsAffected > 0
}

// ContractPaymentPlan CRUD
func (r *Repository) GetContractPaymentPlans(contractID string) []model.ContractPaymentPlan {
	var items []model.ContractPaymentPlan
	r.db.Where("contract_id = ?", contractID).Order("installment_no ASC").Find(&items)
	return items
}
func (r *Repository) CreateContractPaymentPlan(p model.ContractPaymentPlan) {
	if p.ID == "" {
		p.ID = fmt.Sprintf("cpp-%d", time.Now().UnixNano())
	}
	now := time.Now().Format(time.RFC3339)
	if p.CreatedAt == "" {
		p.CreatedAt = now
	}
	if p.UpdatedAt == "" {
		p.UpdatedAt = now
	}
	if p.Status == "" {
		p.Status = "pending"
	}
	// 存量库 DATE 列写空串报 SQLSTATE 22007 且被静默吞掉，空值一律 Omit（一次性传入）
	q := r.db
	omits := []string{}
	if p.PlannedDate == "" {
		omits = append(omits, "PlannedDate")
	}
	if p.ActualDate == "" {
		omits = append(omits, "ActualDate")
	}
	if p.ExpectedDate == "" {
		omits = append(omits, "ExpectedDate")
	}
	if len(omits) > 0 {
		q = q.Omit(omits...)
	}
	q.Create(&p)
}
func (r *Repository) UpdateContractPaymentPlan(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ContractPaymentPlan{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteContractPaymentPlan(id string) bool {
	return r.db.Delete(&model.ContractPaymentPlan{}, "id = ?", id).RowsAffected > 0
}

// ContractNegotiation CRUD（#260-#265 合同谈判）
func (r *Repository) GetContractNegotiations(contractID string) []model.ContractNegotiation {
	var items []model.ContractNegotiation
	r.db.Where("contract_id = ?", contractID).Order("round ASC, created_at ASC").Find(&items)
	return items
}
func (r *Repository) CreateContractNegotiation(n model.ContractNegotiation) {
	if n.ID == "" {
		n.ID = fmt.Sprintf("cnego-%d", time.Now().UnixNano())
	}
	if n.CreatedAt == "" {
		n.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if n.Status == "" {
		n.Status = "ongoing"
	}
	if n.Round == 0 {
		n.Round = 1
	}
	n.UpdatedAt = n.CreatedAt
	r.db.Create(&n)
}
func (r *Repository) UpdateContractNegotiation(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ContractNegotiation{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteContractNegotiation(id string) bool {
	return r.db.Delete(&model.ContractNegotiation{}, "id = ?", id).RowsAffected > 0
}

// ContractSeal CRUD（#285-#287 用印管理）
func (r *Repository) GetContractSeals(contractID string) []model.ContractSeal {
	var items []model.ContractSeal
	r.db.Where("contract_id = ?", contractID).Order("created_at DESC").Find(&items)
	return items
}
func (r *Repository) CreateContractSeal(s model.ContractSeal) {
	if s.ID == "" {
		s.ID = fmt.Sprintf("cseal-%d", time.Now().UnixNano())
	}
	if s.CreatedAt == "" {
		s.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if s.Status == "" {
		s.Status = "draft"
	}
	if s.SealType == "" {
		s.SealType = "contract_seal"
	}
	if s.Copies == 0 {
		s.Copies = 2
	}
	s.UpdatedAt = s.CreatedAt
	r.db.Create(&s)
}
func (r *Repository) UpdateContractSeal(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ContractSeal{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteContractSeal(id string) bool {
	return r.db.Delete(&model.ContractSeal{}, "id = ?", id).RowsAffected > 0
}

// SweepObligations 返回所有未完成的履约义务（调度器扫描，A8-05）
func (r *Repository) SweepObligations() []model.ContractObligation {
	var items []model.ContractObligation
	r.db.Where("status IN ?", []string{"pending", "in_progress", "overdue"}).Find(&items)
	return items
}

// SweepPaymentPlans 返回所有未回款的付款计划（调度器扫描，A8-04）
func (r *Repository) SweepPaymentPlans() []model.ContractPaymentPlan {
	var items []model.ContractPaymentPlan
	r.db.Where("status IN ?", []string{"pending", "invoiced", "overdue"}).Find(&items)
	return items
}

// SweepPaperContracts 返回纸质签署中已寄出但未回收的合同（7/14 天升级提醒）
func (r *Repository) SweepPaperContracts() []model.Contract {
	var items []model.Contract
	r.db.Where("sign_method = ? AND status = ? AND shipped_at != ''", "paper", "sealing").Find(&items)
	return items
}

// ============================================================
// Phase 3: 订单与回款 Repository
// ============================================================

// Order CRUD
func (r *Repository) GetOrders(contractID string) []model.Order {
	var items []model.Order
	q := r.db
	if contractID != "" {
		q = q.Where("contract_id = ?", contractID)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}

// GetOrdersByScope 根据数据范围过滤订单记录
func (r *Repository) GetOrdersByScope(contractID string, scope Scope) []model.Order {
	var items []model.Order
	q := r.db
	if contractID != "" {
		q = q.Where("contract_id = ?", contractID)
	}
	switch scope.Mode {
	case model.DataScopeSelf:
		q = q.Where("owner_id = ?", scope.UserID)
	case model.DataScopeDept:
		if len(scope.UserIDs) > 0 {
			q = q.Where("owner_id IN ?", scope.UserIDs)
		}
	}
	q.Order("created_at DESC").Find(&items)
	return items
}
func (r *Repository) GetOrder(id string) (model.Order, bool) {
	var o model.Order
	if r.db.First(&o, "id = ?", id).Error != nil {
		return o, false
	}
	return o, true
}
func (r *Repository) CreateOrder(o model.Order) error {
	if o.ID == "" {
		o.ID = fmt.Sprintf("ord-%d", time.Now().UnixNano())
	}
	if o.OrderNumber == "" {
		// ORD-YYYYMM-XXXX（事项#304 编号规则，并发安全：事务+行锁）
		month := time.Now().Format("200601")
		o.OrderNumber = fmt.Sprintf("ORD-%s-%04d", month, r.NextBizNumber("order", month))
	}
	if o.CreatedAt == "" {
		o.CreatedAt = time.Now().Format(time.RFC3339)
	}
	q := r.db
	// 存量库日期列为 date 类型：空串跳过写入，避免 SQLSTATE 22007（Omit 为覆盖语义，需一次传入）
	omits := []string{}
	if o.ShippingDate == "" {
		omits = append(omits, "ShippingDate")
	}
	if o.DeliveryDate == "" {
		omits = append(omits, "DeliveryDate")
	}
	if o.SignoffDate == "" {
		omits = append(omits, "SignoffDate")
	}
	if len(omits) > 0 {
		q = q.Omit(omits...)
	}
	// P0-6：写入错误上抛，禁止静默丢单
	return q.Create(&o).Error
}
func (r *Repository) UpdateOrder(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.Order{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// CreateOrderForContract L4：合同签署建订单事务化——advisory 事务锁内做存在性检查+创建，
// 并发双签署路径仅生成一笔订单。返回（订单, 本次是否新建, 错误）。
// P0-6：事务错误上抛，调用方须告警，禁止静默吞掉（否则签署后无订单且无感知）。
func (r *Repository) CreateOrderForContract(o model.Order) (model.Order, bool, error) {
	created := false
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "order-for-contract:"+o.ContractID).Error; err != nil {
			return err
		}
		var existing model.Order
		if err := tx.Where("contract_id = ?", o.ContractID).First(&existing).Error; err == nil {
			o = existing
			// 幂等复用订单：仍回填付款计划关联（P0-6 补写兜底）
			return backfillPaymentPlanOrder(tx, o)
		}
		if o.ID == "" {
			o.ID = fmt.Sprintf("ord-%d", time.Now().UnixNano())
		}
		if o.OrderNumber == "" {
			month := time.Now().Format("200601")
			o.OrderNumber = fmt.Sprintf("ORD-%s-%04d", month, r.NextBizNumber("order", month))
		}
		now := time.Now().Format(time.RFC3339)
		if o.CreatedAt == "" {
			o.CreatedAt = now
		}
		if o.UpdatedAt == "" {
			o.UpdatedAt = now
		}
		q := tx
		omits := []string{}
		if o.ShippingDate == "" {
			omits = append(omits, "ShippingDate")
		}
		if o.DeliveryDate == "" {
			omits = append(omits, "DeliveryDate")
		}
		if o.SignoffDate == "" {
			omits = append(omits, "SignoffDate")
		}
		if len(omits) > 0 {
			q = q.Omit(omits...)
		}
		if err := q.Create(&o).Error; err != nil {
			return err
		}
		created = true
		// P0-6：建订单与回款计划回填同事务，任一失败整体回滚（避免订单与付款计划脱节）
		return backfillPaymentPlanOrder(tx, o)
	})
	if err != nil {
		return o, false, err
	}
	return o, created, nil
}

// backfillPaymentPlanOrder 将合同付款计划回填订单关联（同事务内执行），
// 仅回填尚未关联的期次，幂等可重复执行。
func backfillPaymentPlanOrder(tx *gorm.DB, o model.Order) error {
	return tx.Model(&model.ContractPaymentPlan{}).
		Where("contract_id = ? AND (order_id IS NULL OR order_id = '')", o.ContractID).
		Updates(map[string]interface{}{
			"order_id":   o.ID,
			"updated_at": time.Now().Format(time.RFC3339),
		}).Error
}

func (r *Repository) DeleteOrder(id string) bool {
	r.db.Where("order_id = ?", id).Delete(&model.OrderItem{})
	return r.db.Delete(&model.Order{}, "id = ?", id).RowsAffected > 0
}

// GetOrderByContractID 按合同查订单（签署自动生成订单的幂等判断，数据流步骤3）
func (r *Repository) GetOrderByContractID(contractID string) *model.Order {
	var o model.Order
	if err := r.db.Where("contract_id = ?", contractID).First(&o).Error; err != nil {
		return nil
	}
	return &o
}

// OrderItem CRUD
func (r *Repository) GetOrderItems(orderID string) []model.OrderItem {
	var items []model.OrderItem
	r.db.Where("order_id = ?", orderID).Order("sort_order ASC").Find(&items)
	return items
}
func (r *Repository) GetOrderItemByID(id string) *model.OrderItem {
	var item model.OrderItem
	if err := r.db.Where("id = ?", id).First(&item).Error; err != nil {
		return nil
	}
	return &item
}
func (r *Repository) CreateOrderItem(i model.OrderItem) {
	if i.ID == "" {
		i.ID = fmt.Sprintf("oitem-%d", time.Now().UnixNano())
	}
	r.db.Create(&i)
}
func (r *Repository) UpdateOrderItem(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.OrderItem{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteOrderItem(id string) bool {
	return r.db.Delete(&model.OrderItem{}, "id = ?", id).RowsAffected > 0
}

// Invoice CRUD
func (r *Repository) GetInvoices(customerID string) []model.Invoice {
	var items []model.Invoice
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}

// GetContractInvoicedTotal P2：合同已开票总额（排除作废/红冲发票），用于开票额度校验
func (r *Repository) GetContractInvoicedTotal(contractID string) float64 {
	var total float64
	r.db.Model(&model.Invoice{}).
		Where("contract_id = ? AND status NOT IN ?", contractID, []string{"voided", "red_flushed"}).
		Select("COALESCE(SUM(amount), 0)").Scan(&total)
	return total
}

// GetInvoicesByContract PL4：按合同取发票（排除作废/红冲），用于开票条件核对视图。
func (r *Repository) GetInvoicesByContract(contractID string) []model.Invoice {
	var items []model.Invoice
	if contractID == "" {
		return items
	}
	r.db.Where("contract_id = ? AND status NOT IN ?", contractID, []string{"voided", "red_flushed"}).
		Order("created_at ASC").Find(&items)
	return items
}

// GetInvoicesFiltered 发票多条件过滤（搜索/状态/类型/日期/金额）
func (r *Repository) GetInvoicesFiltered(search, status, invoiceType, dateFrom, dateTo string, minAmount, maxAmount float64) ([]model.Invoice, error) {
	var items []model.Invoice
	q := r.db
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("invoice_number LIKE ? OR buyer_name LIKE ?", like, like)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if invoiceType != "" {
		q = q.Where("invoice_type = ?", invoiceType)
	}
	if dateFrom != "" {
		q = q.Where("issue_date >= ?", dateFrom)
	}
	if dateTo != "" {
		q = q.Where("issue_date <= ?", dateTo)
	}
	if minAmount > 0 {
		q = q.Where("amount >= ?", minAmount)
	}
	if maxAmount > 0 {
		q = q.Where("amount <= ?", maxAmount)
	}
	if err := q.Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
func (r *Repository) GetInvoice(id string) (model.Invoice, bool) {
	var inv model.Invoice
	if r.db.First(&inv, "id = ?", id).Error != nil {
		return inv, false
	}
	return inv, true
}
func (r *Repository) CreateInvoice(inv *model.Invoice) error {
	if inv.ID == "" {
		inv.ID = fmt.Sprintf("inv-%d", time.Now().UnixNano())
	}
	if inv.InvoiceNumber == "" {
		inv.InvoiceNumber = fmt.Sprintf("INV-%d", time.Now().UnixNano())
	}
	if inv.CreatedAt == "" {
		inv.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if inv.UpdatedAt == "" {
		inv.UpdatedAt = inv.CreatedAt
	}
	q := r.db
	// 存量库日期列为 date 类型：空串跳过写入，避免 SQLSTATE 22007
	if inv.IssueDate == "" {
		q = q.Omit("IssueDate")
	}
	// P0-6：写入错误上抛，禁止静默丢开票申请
	return q.Create(inv).Error
}
func (r *Repository) UpdateInvoice(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.Invoice{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteInvoice(id string) bool {
	return r.db.Delete(&model.Invoice{}, "id = ?", id).RowsAffected > 0
}

// PaymentRecord CRUD
func (r *Repository) GetPaymentRecords(contractID string) []model.PaymentRecord {
	var items []model.PaymentRecord
	q := r.db
	if contractID != "" {
		q = q.Where("contract_id = ?", contractID)
	}
	q.Order("payment_date DESC").Find(&items)
	return items
}
func (r *Repository) CreatePaymentRecord(p *model.PaymentRecord) error {
	if p.ID == "" {
		p.ID = fmt.Sprintf("pay-%d", time.Now().UnixNano())
	}
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format(time.RFC3339)
	}
	q := r.db
	if p.PaymentDate == "" {
		q = q.Omit("PaymentDate")
	}
	if p.EvidenceJSON == "" {
		q = q.Omit("EvidenceJSON") // 空串不是合法 jsonb，跳过写入走列默认值
	}
	// P0-6：写入错误上抛，禁止静默丢回款记录（否则核销闭环缺数据）
	return q.Create(p).Error
}
func (r *Repository) UpdatePaymentRecord(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.PaymentRecord{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// GetPaymentRecord 单条回款记录（确认回款事件需要合同ID）
func (r *Repository) GetPaymentRecord(id string) (model.PaymentRecord, bool) {
	var p model.PaymentRecord
	if err := r.db.First(&p, "id = ?", id).Error; err != nil {
		return p, false
	}
	return p, true
}

func (r *Repository) DeletePaymentRecord(id string) bool {
	return r.db.Delete(&model.PaymentRecord{}, "id = ?", id).RowsAffected > 0
}

// AccountsReceivable CRUD
func (r *Repository) GetAccountsReceivable(customerID string) []model.AccountsReceivable {
	var items []model.AccountsReceivable
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].CollectionActionsJSON), &items[i].CollectionActions)
	}
	return items
}
func (r *Repository) CreateAccountsReceivable(ar model.AccountsReceivable) {
	if ar.ID == "" {
		ar.ID = fmt.Sprintf("ar-%d", time.Now().UnixNano())
	}
	if ar.CreatedAt == "" {
		ar.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(ar.CollectionActions) > 0 {
		b, _ := json.Marshal(ar.CollectionActions)
		ar.CollectionActionsJSON = string(b)
	}
	r.db.Create(&ar)
}

// GetAccountsReceivableFiltered 应收多条件过滤（搜索/状态/账龄/日期）
func (r *Repository) GetAccountsReceivableFiltered(search, status, agingBucket string, dateFrom, dateTo string) ([]model.AccountsReceivable, error) {
	var items []model.AccountsReceivable
	q := r.db
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("customer_id LIKE ? OR contract_id LIKE ? OR invoice_id LIKE ?", like, like, like)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if agingBucket != "" {
		q = q.Where("aging_bucket = ?", agingBucket)
	}
	if dateFrom != "" {
		q = q.Where("due_date >= ?", dateFrom)
	}
	if dateTo != "" {
		q = q.Where("due_date <= ?", dateTo)
	}
	if err := q.Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	for i := range items {
		json.Unmarshal([]byte(items[i].CollectionActionsJSON), &items[i].CollectionActions)
	}
	return items, nil
}
func (r *Repository) GetAccountsReceivableByContract(contractID string) []model.AccountsReceivable {
	var items []model.AccountsReceivable
	r.db.Where("contract_id = ?", contractID).Order("due_date ASC, created_at ASC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].CollectionActionsJSON), &items[i].CollectionActions)
	}
	return items
}
func (r *Repository) GetAccountsReceivableByInvoice(invoiceID string) *model.AccountsReceivable {
	var ar model.AccountsReceivable
	if r.db.Where("invoice_id = ?", invoiceID).First(&ar).Error != nil {
		return nil
	}
	return &ar
}
func (r *Repository) DeleteAccountsReceivable(id string) bool {
	return r.db.Delete(&model.AccountsReceivable{}, "id = ?", id).RowsAffected > 0
}
func (r *Repository) UpdateAccountsReceivable(id string, updates map[string]interface{}) bool {
	if ca, ok := updates["collectionActions"]; ok {
		b, _ := json.Marshal(ca)
		updates["collection_actions"] = string(b)
		delete(updates, "collectionActions")
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.AccountsReceivable{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ============================================================
// Phase 4: 项目交付 Repository
// ============================================================

// Project CRUD
func (r *Repository) GetProjects() []model.Project {
	var items []model.Project
	r.db.Order("created_at DESC").Find(&items)
	return items
}
func (r *Repository) GetProject(id string) (model.Project, bool) {
	var p model.Project
	if r.db.First(&p, "id = ?", id).Error != nil {
		return p, false
	}
	return p, true
}
// CreateProject 创建项目（#2）：必填/外键校验，强制 draft（须走立项审批），
// 同合同重复创建幂等跳过（#3：DDL 部分唯一索引 uniq_projects_contract 兜底并发）。
// nextProjectNumber #9 生成业务项目编号：PRJ-YYYYMMDD-NNN（当日最大序号+1）。
// 并发撞号由 project_number 唯一索引兜底（Create 报错，调用方可重试）。
func (r *Repository) nextProjectNumber() string {
	prefix := "PRJ-" + time.Now().Format("20060102") + "-"
	var nums []string
	r.db.Model(&model.Project{}).Where("project_number LIKE ?", prefix+"%").
		Order("project_number DESC").Limit(1).Pluck("project_number", &nums)
	seq := 1
	if len(nums) > 0 && len(nums[0]) > len(prefix) {
		if n, err := strconv.Atoi(nums[0][len(prefix):]); err == nil {
			seq = n + 1
		}
	}
	return fmt.Sprintf("%s%03d", prefix, seq)
}

func (r *Repository) CreateProject(p *model.Project) error {
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("项目名称不能为空")
	}
	if p.CustomerID == "" {
		return errors.New("客户不能为空")
	}
	if r.GetCustomer(p.CustomerID) == nil {
		return errors.New("客户不存在：" + p.CustomerID)
	}
	if p.ContractID != "" {
		cont := r.GetContract(p.ContractID)
		if cont == nil {
			return errors.New("合同不存在：" + p.ContractID)
		}
		if cont.CustomerID != p.CustomerID {
			return errors.New("合同与项目客户不一致")
		}
		if existing := r.GetProjectByContractID(p.ContractID); existing != nil {
			*p = *existing
			return nil // 同合同已有项目，幂等跳过
		}
	}
	p.Status = "draft"
	if p.ID == "" {
		p.ID = fmt.Sprintf("proj-%d", time.Now().UnixNano())
	}
	if p.ProjectNumber == "" {
		p.ProjectNumber = r.nextProjectNumber() // #9 业务序列：PRJ-日期-序号
	}
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if p.UpdatedAt == "" {
		p.UpdatedAt = time.Now().Format(time.RFC3339)
	}
	q := r.db
	// 存量库日期列为 date 类型：空串跳过写入，避免 SQLSTATE 22007（Omit 为覆盖语义，需一次传入）
	omits := []string{}
	if p.StartDate == "" {
		omits = append(omits, "StartDate")
	}
	if p.PlannedEndDate == "" {
		omits = append(omits, "PlannedEndDate")
	}
	if p.ActualEndDate == "" {
		omits = append(omits, "ActualEndDate")
	}
	if len(omits) > 0 {
		q = q.Omit(omits...)
	}
	// #6 创建即置 G0/pending：避免懒初始化（首次 advance 才建门）导致滞留无升级
	if p.CurrentGate == "" {
		p.CurrentGate = model.StageGateG0
	}
	if err := q.Create(p).Error; err != nil {
		return err
	}
	if _, err := r.EnsureStageGate(p.ID, model.StageGateG0, p.ProjectManager); err != nil {
		// 门记录初始化失败不阻断项目创建（EnsureStageGate 幂等，advance 时仍会补建）
		log.Printf("[Project] init G0 gate for %s: %v", p.ID, err)
	}
	return nil
}
func (r *Repository) UpdateProject(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.Project{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// CASProjectStatus 指定 from→to 的 CAS 状态推进（Sprint3 L5 立项审批通过幂等）。
func (r *Repository) CASProjectStatus(id, from, to string) bool {
	return r.db.Model(&model.Project{}).Where("id = ? AND status = ?", id, from).
		Updates(map[string]interface{}{"status": to, "updated_at": time.Now().Format(time.RFC3339)}).RowsAffected > 0
}
func (r *Repository) DeleteProject(id string) bool {
	r.db.Where("project_id = ?", id).Delete(&model.ProjectMember{})
	r.db.Where("project_id = ?", id).Delete(&model.ProjectMilestone{})
	r.db.Where("project_id = ?", id).Delete(&model.ProjectTask{})
	r.db.Where("project_id = ?", id).Delete(&model.ProjectDeliverable{})
	r.db.Where("project_id = ?", id).Delete(&model.ProjectRisk{})
	r.db.Where("project_id = ?", id).Delete(&model.ProjectIssue{})
	r.db.Where("project_id = ?", id).Delete(&model.ProjectChange{})
	r.db.Where("project_id = ?", id).Delete(&model.ProjectDocument{})
	r.db.Where("project_id = ?", id).Delete(&model.ProjectAcceptance{})
	r.db.Where("project_id = ?", id).Delete(&model.TestCase{})
	r.db.Where("project_id = ?", id).Delete(&model.Bug{})
	r.db.Where("project_id = ?", id).Delete(&model.DeploymentRecord{})
	r.db.Where("project_id = ?", id).Delete(&model.TrainingRecord{})
	return r.db.Delete(&model.Project{}, "id = ?", id).RowsAffected > 0
}

// ProjectMember CRUD
func (r *Repository) GetProjectMembers(projectID string) []model.ProjectMember {
	var items []model.ProjectMember
	r.db.Where("project_id = ?", projectID).Find(&items)
	return items
}
func (r *Repository) CreateProjectMember(m model.ProjectMember) {
	if m.ID == "" {
		m.ID = fmt.Sprintf("pmem-%d", time.Now().UnixNano())
	}
	r.db.Create(&m)
}
func (r *Repository) DeleteProjectMember(id string) bool {
	return r.db.Delete(&model.ProjectMember{}, "id = ?", id).RowsAffected > 0
}

// ProjectMilestone CRUD
func (r *Repository) GetProjectMilestones(projectID string) []model.ProjectMilestone {
	var items []model.ProjectMilestone
	r.db.Where("project_id = ?", projectID).Order("sort_order ASC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].DeliverablesJSON), &items[i].Deliverables)
	}
	return items
}

func (r *Repository) CreateProjectMilestone(m model.ProjectMilestone) {
	if m.ID == "" {
		m.ID = fmt.Sprintf("ms-%d", time.Now().UnixNano())
	}
	if m.CreatedAt == "" {
		m.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(m.Deliverables) > 0 {
		b, _ := json.Marshal(m.Deliverables)
		m.DeliverablesJSON = string(b)
	}
	r.db.Create(&m)
}

// GetProjectMilestoneByID P2：单条查询（状态机校验需要当前态）
func (r *Repository) GetProjectMilestoneByID(id string) *model.ProjectMilestone {
	var m model.ProjectMilestone
	if err := r.db.Where("id = ?", id).First(&m).Error; err != nil {
		return nil
	}
	return &m
}

// GetProjectTaskByID P2：单条查询（状态机校验需要当前态）
func (r *Repository) GetProjectTaskByID(id string) *model.ProjectTask {
	var t model.ProjectTask
	if err := r.db.Where("id = ?", id).First(&t).Error; err != nil {
		return nil
	}
	return &t
}

// GetProjectRiskByID P2：单条查询（状态机校验需要当前态）
func (r *Repository) GetProjectRiskByID(id string) *model.ProjectRisk {
	var rk model.ProjectRisk
	if err := r.db.Where("id = ?", id).First(&rk).Error; err != nil {
		return nil
	}
	return &rk
}

func (r *Repository) UpdateProjectMilestone(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectMilestone{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteProjectMilestone(id string) bool {
	return r.db.Delete(&model.ProjectMilestone{}, "id = ?", id).RowsAffected > 0
}

// ProjectTask CRUD
func (r *Repository) GetProjectTasks(projectID string) []model.ProjectTask {
	var items []model.ProjectTask
	r.db.Where("project_id = ?", projectID).Order("sort_order ASC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].TagsJSON), &items[i].Tags)
	}
	return items
}
func (r *Repository) CreateProjectTask(t model.ProjectTask) {
	if t.ID == "" {
		t.ID = fmt.Sprintf("ptask-%d", time.Now().UnixNano())
	}
	if t.CreatedAt == "" {
		t.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if (t.Status == "completed" || t.Status == "done") && t.CompletedAt == "" {
		t.CompletedAt = time.Now().Format(time.RFC3339)
	}
	if len(t.Tags) > 0 {
		b, _ := json.Marshal(t.Tags)
		t.TagsJSON = string(b)
	}
	r.db.Create(&t)
	r.recalcProjectProgress(t.ProjectID)
}
func (r *Repository) UpdateProjectTask(id string, updates map[string]interface{}) bool {
	if tg, ok := updates["tags"]; ok {
		b, _ := json.Marshal(tg)
		updates["tags"] = string(b)
	}
	// 状态进入/离开 completed 时自动维护完成时间（显式传入则尊重调用方；历史 done 视同完成）
	if st, ok := updates["status"].(string); ok {
		if _, has := updates["completed_at"]; !has {
			if st == "completed" || st == "done" {
				updates["completed_at"] = time.Now().Format(time.RFC3339)
			} else {
				updates["completed_at"] = ""
			}
		}
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	if r.db.Model(&model.ProjectTask{}).Where("id = ?", id).Updates(updates).RowsAffected == 0 {
		return false
	}
	if t := r.GetProjectTaskByID(id); t != nil {
		r.recalcProjectProgress(t.ProjectID)
	}
	return true
}
func (r *Repository) DeleteProjectTask(id string) bool {
	t := r.GetProjectTaskByID(id)
	if r.db.Delete(&model.ProjectTask{}, "id = ?", id).RowsAffected == 0 {
		return false
	}
	if t != nil {
		r.recalcProjectProgress(t.ProjectID)
	}
	return true
}

// recalcProjectProgress 按任务完成占比自动汇总项目进度（#10：禁止手工直写，任务 CUD 后重算）
func (r *Repository) recalcProjectProgress(projectID string) {
	if projectID == "" {
		return
	}
	var total, completed int64
	r.db.Model(&model.ProjectTask{}).Where("project_id = ?", projectID).Count(&total)
	// #18/#8：统计口径 completed，历史 done 视同已完成
	r.db.Model(&model.ProjectTask{}).Where("project_id = ? AND status IN ?", projectID, []string{"completed", "done"}).Count(&completed)
	pct := 0
	if total > 0 {
		pct = int((completed*200 + total) / (2 * total)) // 四舍五入的整数除法
	}
	r.db.Model(&model.Project{}).Where("id = ?", projectID).Update("progress_pct", pct)
}

// ProjectDeliverable CRUD
func (r *Repository) GetProjectDeliverables(projectID string) []model.ProjectDeliverable {
	var items []model.ProjectDeliverable
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	return items
}
func (r *Repository) CreateProjectDeliverable(d model.ProjectDeliverable) {
	if d.ID == "" {
		d.ID = fmt.Sprintf("deliv-%d", time.Now().UnixNano())
	}
	if d.CreatedAt == "" {
		d.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(&d)
}
func (r *Repository) UpdateProjectDeliverable(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectDeliverable{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteProjectDeliverable(id string) bool {
	return r.db.Delete(&model.ProjectDeliverable{}, "id = ?", id).RowsAffected > 0
}

// ProjectRisk CRUD
func (r *Repository) GetProjectRisks(projectID string) []model.ProjectRisk {
	var items []model.ProjectRisk
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	return items
}
func (r *Repository) CreateProjectRisk(rk model.ProjectRisk) {
	if rk.ID == "" {
		rk.ID = fmt.Sprintf("risk-%d", time.Now().UnixNano())
	}
	if rk.CreatedAt == "" {
		rk.CreatedAt = time.Now().Format(time.RFC3339)
	}
	// Auto-calculate risk level
	rk.RiskLevel = calcRiskLevel(rk.Probability, rk.Impact)
	q := r.db
	// 存量库 alerted_at 为 timestamptz：空串跳过写入，避免 SQLSTATE 22007
	if rk.AlertedAt == "" {
		q = q.Omit("AlertedAt")
	}
	q.Create(&rk)
}
func (r *Repository) UpdateProjectRisk(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectRisk{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteProjectRisk(id string) bool {
	return r.db.Delete(&model.ProjectRisk{}, "id = ?", id).RowsAffected > 0
}

func calcRiskLevel(prob, impact string) string {
	score := 0
	switch prob {
	case "low":
		score += 1
	case "medium":
		score += 2
	case "high":
		score += 3
	}
	switch impact {
	case "low":
		score += 1
	case "medium":
		score += 2
	case "high":
		score += 3
	}
	switch {
	case score >= 5:
		return "high"
	case score >= 3:
		return "medium"
	default:
		return "low"
	}
}

// ProjectIssue CRUD
func (r *Repository) GetProjectIssues(projectID string) []model.ProjectIssue {
	var items []model.ProjectIssue
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	return items
}
func (r *Repository) CreateProjectIssue(i model.ProjectIssue) {
	if i.ID == "" {
		i.ID = fmt.Sprintf("issue-%d", time.Now().UnixNano())
	}
	if i.CreatedAt == "" {
		i.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if i.RaisedAt == "" {
		i.RaisedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(&i)
}
func (r *Repository) UpdateProjectIssue(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectIssue{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteProjectIssue(id string) bool {
	return r.db.Delete(&model.ProjectIssue{}, "id = ?", id).RowsAffected > 0
}

// EscalateRiskToIssue 风险升级为问题（事务内同时写入双向引用）。
// 设计依据：docs/project-lifecycle-design-2026-09-18.md §4 "Risk → Issue → Action Item"
func (r *Repository) EscalateRiskToIssue(riskID string, issue *model.ProjectIssue) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 1. 锁定风险行，确认存在且尚未升级
		var rk model.ProjectRisk
		if err := tx.Set("gorm:query_option", "FOR UPDATE").Where("id = ?", riskID).First(&rk).Error; err != nil {
			return fmt.Errorf("风险不存在")
		}
		if rk.EscalatedIssueID != "" {
			return fmt.Errorf("该风险已升级为问题 %s", rk.EscalatedIssueID)
		}

		// 2. 创建问题，回填来源风险
		if issue.ID == "" {
			issue.ID = fmt.Sprintf("issue-%d", time.Now().UnixNano())
		}
		if issue.CreatedAt == "" {
			issue.CreatedAt = time.Now().Format(time.RFC3339)
		}
		if issue.RaisedAt == "" {
			issue.RaisedAt = time.Now().Format(time.RFC3339)
		}
		issue.ProjectID = rk.ProjectID
		issue.SourceRiskID = riskID
		if issue.Description == "" {
			issue.Description = rk.Description
		}
		if err := tx.Create(issue).Error; err != nil {
			return fmt.Errorf("创建问题失败: %w", err)
		}

		// 3. 回写风险的升级字段并标记状态为 occurred
		now := time.Now().Format(time.RFC3339)
		if err := tx.Model(&model.ProjectRisk{}).Where("id = ?", riskID).
			Updates(map[string]interface{}{
				"escalated_issue_id": issue.ID,
				"status":             "occurred",
				"updated_at":         now,
			}).Error; err != nil {
			return fmt.Errorf("回写风险失败: %w", err)
		}
		return nil
	})
}

// GetActionItemsByIssue 按问题 ID 查询关联的行动项（风险升级链路）
func (r *Repository) GetActionItemsByIssue(projectID, issueID string) []model.ActionItem {
	var items []model.ActionItem
	r.db.Where("project_id = ? AND issue_id = ?", projectID, issueID).
		Order("due_date ASC, priority DESC").Find(&items)
	return items
}

// ProjectChange CRUD
func (r *Repository) GetProjectChange(id string) (*model.ProjectChange, bool) {
	var c model.ProjectChange
	if err := r.db.Where("id = ?", id).First(&c).Error; err != nil {
		return nil, false
	}
	json.Unmarshal([]byte(c.CCBMembersJSON), &c.CCBMembers)
	return &c, true
}

func (r *Repository) GetProjectChanges(projectID string) []model.ProjectChange {
	var items []model.ProjectChange
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].CCBMembersJSON), &items[i].CCBMembers)
	}
	return items
}
func (r *Repository) CreateProjectChange(c model.ProjectChange) {
	if c.ID == "" {
		c.ID = fmt.Sprintf("pchg-%d", time.Now().UnixNano())
	}
	if c.CreatedAt == "" {
		c.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(c.CCBMembers) > 0 {
		b, _ := json.Marshal(c.CCBMembers)
		c.CCBMembersJSON = string(b)
	}
	r.db.Create(&c)
}
func (r *Repository) UpdateProjectChange(id string, updates map[string]interface{}) bool {
	if m, ok := updates["ccbMembers"]; ok {
		b, _ := json.Marshal(m)
		updates["ccb_members"] = string(b)
		delete(updates, "ccbMembers")
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectChange{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ProjectDocument CRUD
func (r *Repository) GetProjectDocuments(projectID string) []model.ProjectDocument {
	var items []model.ProjectDocument
	r.db.Where("project_id = ?", projectID).Order("sort_order ASC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].TagsJSON), &items[i].Tags)
	}
	return items
}
func (r *Repository) CreateProjectDocument(d model.ProjectDocument) {
	if d.ID == "" {
		d.ID = fmt.Sprintf("pdoc-%d", time.Now().UnixNano())
	}
	if d.CreatedAt == "" {
		d.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(d.Tags) > 0 {
		b, _ := json.Marshal(d.Tags)
		d.TagsJSON = string(b)
	}
	r.db.Create(&d)
}
func (r *Repository) UpdateProjectDocument(id string, updates map[string]interface{}) bool {
	if tg, ok := updates["tags"]; ok {
		b, _ := json.Marshal(tg)
		updates["tags"] = string(b)
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectDocument{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteProjectDocument(id string) bool {
	return r.db.Delete(&model.ProjectDocument{}, "id = ?", id).RowsAffected > 0
}

// ProjectAcceptance CRUD
func (r *Repository) GetProjectAcceptances(projectID string) []model.ProjectAcceptance {
	var items []model.ProjectAcceptance
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].DeliverableIDsJSON), &items[i].DeliverableIDs)
		json.Unmarshal([]byte(items[i].IssuesFoundJSON), &items[i].IssuesFound)
	}
	return items
}
func (r *Repository) CreateProjectAcceptance(a *model.ProjectAcceptance) {
	if a.ID == "" {
		a.ID = fmt.Sprintf("acc-%d", time.Now().UnixNano())
	}
	if a.CreatedAt == "" {
		a.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(a.DeliverableIDs) > 0 {
		b, _ := json.Marshal(a.DeliverableIDs)
		a.DeliverableIDsJSON = string(b)
	}
	if len(a.IssuesFound) > 0 {
		b, _ := json.Marshal(a.IssuesFound)
		a.IssuesFoundJSON = string(b)
	}
	q := r.db
	// 存量库日期列为 date 类型：空串跳过写入，避免 SQLSTATE 22007（Omit 为覆盖语义，需一次传入）
	omits := []string{}
	if a.PlannedDate == "" {
		omits = append(omits, "PlannedDate")
	}
	if a.ActualDate == "" {
		omits = append(omits, "ActualDate")
	}
	if len(omits) > 0 {
		q = q.Omit(omits...)
	}
	q.Create(a)
}
func (r *Repository) UpdateProjectAcceptance(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectAcceptance{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// GetProjectAcceptance 单条验收记录（验收通过事件需要项目ID）
func (r *Repository) GetProjectAcceptance(id string) (model.ProjectAcceptance, bool) {
	var a model.ProjectAcceptance
	if err := r.db.First(&a, "id = ?", id).Error; err != nil {
		return a, false
	}
	json.Unmarshal([]byte(a.DeliverableIDsJSON), &a.DeliverableIDs)
	json.Unmarshal([]byte(a.IssuesFoundJSON), &a.IssuesFound)
	return a, true
}

func (r *Repository) DeleteProjectAcceptance(id string) bool {
	return r.db.Delete(&model.ProjectAcceptance{}, "id = ?", id).RowsAffected > 0
}

// TestCase CRUD
func (r *Repository) GetTestCases(projectID string) []model.TestCase {
	var items []model.TestCase
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].TestStepsJSON), &items[i].TestSteps)
	}
	return items
}
func (r *Repository) CreateTestCase(tc model.TestCase) {
	if tc.ID == "" {
		tc.ID = fmt.Sprintf("tc-%d", time.Now().UnixNano())
	}
	if tc.CreatedAt == "" {
		tc.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(tc.TestSteps) > 0 {
		b, _ := json.Marshal(tc.TestSteps)
		tc.TestStepsJSON = string(b)
	}
	r.db.Create(&tc)
}
func (r *Repository) UpdateTestCase(id string, updates map[string]interface{}) bool {
	if ts, ok := updates["testSteps"]; ok {
		b, _ := json.Marshal(ts)
		updates["test_steps"] = string(b)
		delete(updates, "testSteps")
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.TestCase{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteTestCase(id string) bool {
	return r.db.Delete(&model.TestCase{}, "id = ?", id).RowsAffected > 0
}

// Bug CRUD
func (r *Repository) GetBugs(projectID string) []model.Bug {
	var items []model.Bug
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	return items
}
func (r *Repository) CreateBug(b model.Bug) {
	if b.ID == "" {
		b.ID = fmt.Sprintf("bug-%d", time.Now().UnixNano())
	}
	if b.CreatedAt == "" {
		b.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if b.ReportedAt == "" {
		b.ReportedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(&b)
}
func (r *Repository) UpdateBug(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.Bug{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteBug(id string) bool {
	return r.db.Delete(&model.Bug{}, "id = ?", id).RowsAffected > 0
}

// DeploymentRecord CRUD
func (r *Repository) GetDeploymentRecords(projectID string) []model.DeploymentRecord {
	var items []model.DeploymentRecord
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].ChecklistJSON), &items[i].Checklist)
	}
	return items
}
func (r *Repository) CreateDeploymentRecord(d model.DeploymentRecord) {
	if d.ID == "" {
		d.ID = fmt.Sprintf("deploy-%d", time.Now().UnixNano())
	}
	if d.CreatedAt == "" {
		d.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(d.Checklist) > 0 {
		b, _ := json.Marshal(d.Checklist)
		d.ChecklistJSON = string(b)
	}
	r.db.Create(&d)
}
func (r *Repository) GetDeploymentRecord(id string) (model.DeploymentRecord, bool) {
	var d model.DeploymentRecord
	if r.db.First(&d, "id = ?", id).Error != nil {
		return d, false
	}
	json.Unmarshal([]byte(d.ChecklistJSON), &d.Checklist)
	return d, true
}
func (r *Repository) UpdateDeploymentRecord(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.DeploymentRecord{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// TrainingRecord CRUD
func (r *Repository) GetTrainingRecords(projectID string) []model.TrainingRecord {
	var items []model.TrainingRecord
	r.db.Where("project_id = ?", projectID).Order("training_date DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].TraineesJSON), &items[i].Trainees)
	}
	return items
}
func (r *Repository) CreateTrainingRecord(t model.TrainingRecord) {
	if t.ID == "" {
		t.ID = fmt.Sprintf("train-%d", time.Now().UnixNano())
	}
	if t.CreatedAt == "" {
		t.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(t.Trainees) > 0 {
		b, _ := json.Marshal(t.Trainees)
		t.TraineesJSON = string(b)
	}
	r.db.Create(&t)
}
func (r *Repository) UpdateTrainingRecord(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.TrainingRecord{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ============================================================
// Phase 5: 售后客户成功 Repository
// ============================================================

// SupportTicket CRUD
func (r *Repository) GetSupportTickets(customerID string) []model.SupportTicket {
	var items []model.SupportTicket
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].TagsJSON), &items[i].Tags)
	}
	return items
}

// GetSupportTicketsByUser 返回与指定用户相关(经办或上报)的工单,用于非管理员的工单列表数据范围
func (r *Repository) GetSupportTicketsByUser(userID string) []model.SupportTicket {
	var items []model.SupportTicket
	r.db.Where("assignee_id = ? OR reporter_id = ?", userID, userID).
		Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].TagsJSON), &items[i].Tags)
	}
	return items
}
func (r *Repository) GetSupportTicket(id string) (model.SupportTicket, bool) {
	var t model.SupportTicket
	if r.db.First(&t, "id = ?", id).Error != nil {
		return t, false
	}
	json.Unmarshal([]byte(t.TagsJSON), &t.Tags)
	return t, true
}
func (r *Repository) CreateSupportTicket(t *model.SupportTicket) error {
	if t.ID == "" {
		t.ID = fmt.Sprintf("tkt-%d", time.Now().UnixNano())
	}
	if t.TicketNumber == "" {
		t.TicketNumber = fmt.Sprintf("TKT-%d", time.Now().UnixNano())
	}
	if t.CreatedAt == "" {
		t.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(t.Tags) > 0 {
		b, _ := json.Marshal(t.Tags)
		t.TagsJSON = string(b)
	}
	return r.db.Create(t).Error
}
func (r *Repository) UpdateSupportTicket(id string, updates map[string]interface{}) bool {
	return r.WithSupportTicketLock(id, func(tx *Repository, ticket *model.SupportTicket) error {
		return tx.UpdateSupportTicketState(ticket, updates, time.Now())
	}) == nil
}
func (r *Repository) DeleteSupportTicket(id string) bool {
	return r.db.Delete(&model.SupportTicket{}, "id = ?", id).RowsAffected > 0
}

// SLAConfig CRUD
func (r *Repository) GetSLAConfigs() []model.SLAConfig {
	var items []model.SLAConfig
	r.db.Where("status = ?", "active").Find(&items)
	return items
}
func (r *Repository) CreateSLAConfig(s model.SLAConfig) {
	if s.ID == "" {
		s.ID = fmt.Sprintf("sla-%d", time.Now().UnixNano())
	}
	if s.CreatedAt == "" {
		s.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if s.UpdatedAt == "" {
		s.UpdatedAt = s.CreatedAt
	}
	r.db.Create(&s)
}
func (r *Repository) UpdateSLAConfig(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.SLAConfig{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ChangeRequest CRUD
func (r *Repository) GetChangeRequests(customerID string) []model.ChangeRequest {
	var items []model.ChangeRequest
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].CCBMembersJSON), &items[i].CCBMembers)
	}
	return items
}
func (r *Repository) CreateChangeRequest(c model.ChangeRequest) {
	if c.ID == "" {
		c.ID = fmt.Sprintf("cr-%d", time.Now().UnixNano())
	}
	if c.CreatedAt == "" {
		c.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(c.CCBMembers) > 0 {
		b, _ := json.Marshal(c.CCBMembers)
		c.CCBMembersJSON = string(b)
	}
	r.db.Create(&c)
}
func (r *Repository) UpdateChangeRequest(id string, updates map[string]interface{}) bool {
	if m, ok := updates["ccbMembers"]; ok {
		b, _ := json.Marshal(m)
		updates["ccb_members"] = string(b)
		delete(updates, "ccbMembers")
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ChangeRequest{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// CustomerSatisfactionSurvey CRUD
func (r *Repository) GetCustomerSatisfactionSurveys(customerID string) []model.CustomerSatisfactionSurvey {
	var items []model.CustomerSatisfactionSurvey
	r.db.Where("customer_id = ?", customerID).Order("conducted_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].ResponsesJSON), &items[i].Responses)
		json.Unmarshal([]byte(items[i].ActionItemsJSON), &items[i].ActionItems)
	}
	return items
}
func (r *Repository) CreateCustomerSatisfactionSurvey(s model.CustomerSatisfactionSurvey) {
	if s.ID == "" {
		s.ID = fmt.Sprintf("csat-%d", time.Now().UnixNano())
	}
	if s.CreatedAt == "" {
		s.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if s.UpdatedAt == "" {
		s.UpdatedAt = s.CreatedAt
	}
	if len(s.Responses) > 0 {
		b, _ := json.Marshal(s.Responses)
		s.ResponsesJSON = string(b)
	}
	if len(s.ActionItems) > 0 {
		b, _ := json.Marshal(s.ActionItems)
		s.ActionItemsJSON = string(b)
	}
	r.db.Create(&s)
}

// KnowledgeBaseArticle CRUD
func (r *Repository) GetKBArticles(category string) []model.KnowledgeBaseArticle {
	var items []model.KnowledgeBaseArticle
	q := r.db.Where("status = ?", "published")
	if category != "" {
		q = q.Where("category = ?", category)
	}
	q.Order("published_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].TagsJSON), &items[i].Tags)
		json.Unmarshal([]byte(items[i].RelatedTicketIDsJSON), &items[i].RelatedTicketIDs)
	}
	return items
}
func (r *Repository) GetKBArticle(id string) (model.KnowledgeBaseArticle, bool) {
	var a model.KnowledgeBaseArticle
	if r.db.First(&a, "id = ?", id).Error != nil {
		return a, false
	}
	json.Unmarshal([]byte(a.TagsJSON), &a.Tags)
	json.Unmarshal([]byte(a.RelatedTicketIDsJSON), &a.RelatedTicketIDs)
	r.db.Model(&a).Where("id = ?", id).UpdateColumn("view_count", a.ViewCount+1)
	return a, true
}
func (r *Repository) CreateKBArticle(a model.KnowledgeBaseArticle) {
	if a.ID == "" {
		a.ID = fmt.Sprintf("kb-%d", time.Now().UnixNano())
	}
	if a.CreatedAt == "" {
		a.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(a.Tags) > 0 {
		b, _ := json.Marshal(a.Tags)
		a.TagsJSON = string(b)
	}
	if len(a.RelatedTicketIDs) > 0 {
		b, _ := json.Marshal(a.RelatedTicketIDs)
		a.RelatedTicketIDsJSON = string(b)
	}
	// 生产 DDL 的 published_at/updated_at 为 timestamptz：空串必须 Omit 落 NULL/默认值
	omits := []string{}
	if a.PublishedAt == "" {
		omits = append(omits, "PublishedAt")
	}
	if a.UpdatedAt == "" {
		omits = append(omits, "UpdatedAt")
	}
	q := r.db
	if len(omits) > 0 {
		q = q.Omit(omits...)
	}
	q.Create(&a)
}

// FindSimilarOpenTickets #30 建单预检：同客户未关闭工单中标题互相包含的相似单（排除自身）
func (r *Repository) FindSimilarOpenTickets(customerID, title, excludeID string) []model.SupportTicket {
	var items []model.SupportTicket
	q := r.db.Where("customer_id = ? AND status <> ? AND title <> ''", customerID, "closed").
		Where("title ILIKE ? OR ? ILIKE '%' || title || '%'", "%"+title+"%", title)
	if excludeID != "" {
		q = q.Where("id <> ?", excludeID)
	}
	q.Order("created_at DESC").Limit(5).Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].TagsJSON), &items[i].Tags)
	}
	return items
}
func (r *Repository) UpdateKBArticle(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.KnowledgeBaseArticle{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteKBArticle(id string) bool {
	return r.db.Delete(&model.KnowledgeBaseArticle{}, "id = ?", id).RowsAffected > 0
}

// OperationLog CRUD
func (r *Repository) GetOperationLogs(projectID string) []model.OperationLog {
	var items []model.OperationLog
	r.db.Where("project_id = ?", projectID).Order("log_date DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].AttachmentsJSON), &items[i].Attachments)
	}
	return items
}
func (r *Repository) CreateOperationLog(l model.OperationLog) {
	if l.ID == "" {
		l.ID = fmt.Sprintf("oplog-%d", time.Now().UnixNano())
	}
	if l.CreatedAt == "" {
		l.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(l.Attachments) > 0 {
		b, _ := json.Marshal(l.Attachments)
		l.AttachmentsJSON = string(b)
	}
	r.db.Create(&l)
}
func (r *Repository) UpdateOperationLog(id string, updates map[string]interface{}) bool {
	if att, ok := updates["attachments"]; ok {
		b, _ := json.Marshal(att)
		updates["attachments"] = string(b)
	}
	return r.db.Model(&model.OperationLog{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// IncidentReport CRUD
func (r *Repository) GetIncidentReports(projectID string) []model.IncidentReport {
	var items []model.IncidentReport
	q := r.db
	if projectID != "" {
		q = q.Where("project_id = ?", projectID)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}
func (r *Repository) CreateIncidentReport(i model.IncidentReport) {
	if i.ID == "" {
		i.ID = fmt.Sprintf("inc-%d", time.Now().UnixNano())
	}
	if i.CreatedAt == "" {
		i.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(&i)
}
func (r *Repository) UpdateIncidentReport(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.IncidentReport{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ============================================================
// Phase 6: 续约增购 Repository
// ============================================================

// RenewalOpportunity CRUD
func (r *Repository) GetRenewalOpportunities() []model.RenewalOpportunity {
	var items []model.RenewalOpportunity
	r.db.Order("expiry_date ASC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].RiskFactorsJSON), &items[i].RiskFactors)
	}
	return items
}
func (r *Repository) GetRenewalOpportunity(id string) (model.RenewalOpportunity, bool) {
	var o model.RenewalOpportunity
	if r.db.First(&o, "id = ?", id).Error != nil {
		return o, false
	}
	json.Unmarshal([]byte(o.RiskFactorsJSON), &o.RiskFactors)
	return o, true
}
func (r *Repository) CreateRenewalOpportunity(o *model.RenewalOpportunity) {
	if o.ID == "" {
		o.ID = fmt.Sprintf("rnw-%d", time.Now().UnixNano())
	}
	if o.RenewalNumber == "" {
		o.RenewalNumber = fmt.Sprintf("RNW-%d", time.Now().UnixNano())
	}
	if o.CreatedAt == "" {
		o.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if o.UpdatedAt == "" {
		o.UpdatedAt = o.CreatedAt
	}
	if len(o.RiskFactors) > 0 {
		b, _ := json.Marshal(o.RiskFactors)
		o.RiskFactorsJSON = string(b)
	}
	// 空 DATE 列 Omit（GORM Omit 为替换语义，须一次传入），避免空串写入 DATE 报 22007
	omits := []string{}
	if o.ExpiryDate == "" {
		omits = append(omits, "ExpiryDate")
	}
	if o.RenewalStartDate == "" {
		omits = append(omits, "RenewalStartDate")
	}
	if o.RenewalEndDate == "" {
		omits = append(omits, "RenewalEndDate")
	}
	q := r.db
	if len(omits) > 0 {
		q = q.Omit(omits...)
	}
	q.Create(o)
}
func (r *Repository) UpdateRenewalOpportunity(id string, updates map[string]interface{}) bool {
	if rf, ok := updates["riskFactors"]; ok {
		b, _ := json.Marshal(rf)
		updates["risk_factors"] = string(b)
		delete(updates, "riskFactors")
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.RenewalOpportunity{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ClaimRenewalWon Sprint4 L9：CAS 置 won（WHERE status <> 'won'），并发赢单仅一方成功。
func (r *Repository) ClaimRenewalWon(id string) bool {
	return r.db.Model(&model.RenewalOpportunity{}).Where("id = ? AND status <> ?", id, "won").
		Updates(map[string]interface{}{"status": "won", "updated_at": time.Now().Format(time.RFC3339)}).RowsAffected > 0
}

// GetRenewalOpportunityByContract 按赢单回写的合同ID查续约商机（签署联动用）。
func (r *Repository) GetRenewalOpportunityByContract(contractID string) (*model.RenewalOpportunity, bool) {
	var o model.RenewalOpportunity
	if err := r.db.Where("contract_id = ?", contractID).First(&o).Error; err != nil {
		return nil, false
	}
	return &o, true
}
func (r *Repository) DeleteRenewalOpportunity(id string) bool {
	return r.db.Delete(&model.RenewalOpportunity{}, "id = ?", id).RowsAffected > 0
}

// UpsellOpportunity CRUD
func (r *Repository) GetUpsellOpportunity(id string) (model.UpsellOpportunity, bool) {
	var o model.UpsellOpportunity
	if r.db.First(&o, "id = ?", id).Error != nil {
		return o, false
	}
	return o, true
}
func (r *Repository) GetUpsellOpportunities(customerID string) []model.UpsellOpportunity {
	var items []model.UpsellOpportunity
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}
func (r *Repository) CreateUpsellOpportunity(o model.UpsellOpportunity) {
	if o.ID == "" {
		o.ID = fmt.Sprintf("upsell-%d", time.Now().UnixNano())
	}
	if o.CreatedAt == "" {
		o.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(&o)
}
func (r *Repository) UpdateUpsellOpportunity(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.UpsellOpportunity{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteUpsellOpportunity(id string) bool {
	return r.db.Delete(&model.UpsellOpportunity{}, "id = ?", id).RowsAffected > 0
}

// CrossSellOpportunity CRUD
func (r *Repository) GetCrossSellOpportunities(customerID string) []model.CrossSellOpportunity {
	var items []model.CrossSellOpportunity
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}
func (r *Repository) CreateCrossSellOpportunity(o model.CrossSellOpportunity) {
	if o.ID == "" {
		o.ID = fmt.Sprintf("cs-%d", time.Now().UnixNano())
	}
	if o.CreatedAt == "" {
		o.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(&o)
}
func (r *Repository) UpdateCrossSellOpportunity(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.CrossSellOpportunity{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteCrossSellOpportunity(id string) bool {
	return r.db.Delete(&model.CrossSellOpportunity{}, "id = ?", id).RowsAffected > 0
}

// CustomerExpansionRecord CRUD
func (r *Repository) GetCustomerExpansionRecords(customerID string) []model.CustomerExpansionRecord {
	var items []model.CustomerExpansionRecord
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}
func (r *Repository) CreateCustomerExpansionRecord(e model.CustomerExpansionRecord) {
	if e.ID == "" {
		e.ID = fmt.Sprintf("exp-%d", time.Now().UnixNano())
	}
	if e.CreatedAt == "" {
		e.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(&e)
}
func (r *Repository) UpdateCustomerExpansionRecord(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.CustomerExpansionRecord{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// WalletShareAnalysis CRUD
func (r *Repository) GetWalletShareAnalyses(customerID string) []model.WalletShareAnalysis {
	var items []model.WalletShareAnalysis
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("analyzed_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].CompetitorSharesJSON), &items[i].CompetitorShares)
	}
	return items
}
func (r *Repository) CreateWalletShareAnalysis(w model.WalletShareAnalysis) {
	if w.ID == "" {
		w.ID = fmt.Sprintf("ws-%d", time.Now().UnixNano())
	}
	if w.CreatedAt == "" {
		w.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if len(w.CompetitorShares) > 0 {
		b, _ := json.Marshal(w.CompetitorShares)
		w.CompetitorSharesJSON = string(b)
	}
	r.db.Create(&w)
}
func (r *Repository) UpdateWalletShareAnalysis(id string, updates map[string]interface{}) bool {
	if cs, ok := updates["competitorShares"]; ok {
		b, _ := json.Marshal(cs)
		updates["competitor_shares"] = string(b)
		delete(updates, "competitorShares")
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.WalletShareAnalysis{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ── WeeklyReport CRUD ──────────────────────

func (r *Repository) GetWeeklyReports(projectID string) []model.WeeklyReport {
	var items []model.WeeklyReport
	q := r.db
	if projectID != "" {
		q = q.Where("project_id = ?", projectID)
	}
	q.Order("report_period DESC").Find(&items)
	for i := range items {
		r.unmarshalWeeklyReportJSON(&items[i])
	}
	return items
}

func (r *Repository) GetWeeklyReport(id string) (model.WeeklyReport, bool) {
	var wr model.WeeklyReport
	if err := r.db.First(&wr, "id = ?", id).Error; err != nil {
		return wr, false
	}
	r.unmarshalWeeklyReportJSON(&wr)
	return wr, true
}

// GetWeeklyReportByPeriod 按项目+周期（如 2026-W39）查周报，用于 5 分钟周更新的幂等 upsert
func (r *Repository) GetWeeklyReportByPeriod(projectID, period string) (model.WeeklyReport, bool) {
	var wr model.WeeklyReport
	if err := r.db.Where("project_id = ? AND report_period = ?", projectID, period).
		Order("created_at ASC").First(&wr).Error; err != nil {
		return wr, false
	}
	r.unmarshalWeeklyReportJSON(&wr)
	return wr, true
}

func (r *Repository) CreateWeeklyReport(wr model.WeeklyReport) {
	if wr.ID == "" {
		wr.ID = fmt.Sprintf("wr-%d", time.Now().UnixNano())
	}
	if wr.CreatedAt == "" {
		wr.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.marshalWeeklyReportJSON(&wr)
	r.db.Create(&wr)
}

func (r *Repository) UpdateWeeklyReport(id string, updates map[string]interface{}) bool {
	r.normalizeWeeklyReportUpdates(updates)
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.WeeklyReport{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteWeeklyReport(id string) bool {
	return r.db.Delete(&model.WeeklyReport{}, "id = ?", id).RowsAffected > 0
}

// AutoGenerateWeeklyReportDraft 自动生成周报草稿 (聚合9大数据源)
func (r *Repository) AutoGenerateWeeklyReportDraft(projectID string) model.WeeklyReport {
	now := time.Now()
	year, week := now.ISOWeek()
	wr := model.WeeklyReport{
		ProjectID:       projectID,
		ReportPeriod:    fmt.Sprintf("%d-W%02d", year, week),
		Status:          "draft",
		IsAutoGenerated: true,
		CreatedAt:       now.Format(time.RFC3339),
		UpdatedAt:       now.Format(time.RFC3339),
	}

	// 计算本周起止日期
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	wr.WeekStart = now.AddDate(0, 0, -(weekday - 1)).Format("2006-01-02")
	wr.WeekEnd = now.AddDate(0, 0, (7 - weekday)).Format("2006-01-02")

	// 0. 上期承诺（#13）：取最近一份已提交周报的下周计划，供本期核对
	var prevSubmitted model.WeeklyReport
	if err := r.db.Where("project_id = ? AND status = ? AND report_period < ?", projectID, "submitted", wr.ReportPeriod).
		Order("report_period DESC").First(&prevSubmitted).Error; err == nil {
		wr.LastWeekPlan = prevSubmitted.PlanForNextWeek
	}

	// 1. 任务看板数据
	var tasks []model.ProjectTask
	r.db.Where("project_id = ?", projectID).Find(&tasks)
	for _, t := range tasks {
		switch t.Status {
		case "completed", "done": // 历史 done 视同已完成
			// #12：仅统计本周完成的任务；历史数据缺完成时间时以更新时间兜底
			completedAt := t.CompletedAt
			if completedAt == "" {
				completedAt = t.UpdatedAt
			}
			if completedAt >= wr.WeekStart && completedAt <= wr.WeekEnd+"T23:59:59" {
				wr.TasksCompleted++
			}
		case "in_progress":
			wr.TasksInProgress++
		case "delayed":
			wr.TasksDelayed++
		}
		if t.CreatedAt >= wr.WeekStart && t.CreatedAt <= wr.WeekEnd+"T23:59:59" {
			wr.NewTasks = append(wr.NewTasks, t.Title)
		}
	}

	// 2. 风险登记册
	var risks []model.ProjectRisk
	r.db.Where("project_id = ? AND created_at >= ? AND created_at <= ?", projectID, wr.WeekStart, wr.WeekEnd+"T23:59:59").Find(&risks)
	for _, risk := range risks {
		wr.RisksNew = append(wr.RisksNew, risk.Title)
	}

	// 3. 风险状态变化 (近期更新的风险)
	var changedRisks []model.ProjectRisk
	r.db.Where("project_id = ? AND updated_at >= ? AND updated_at <= ? AND created_at < ?", projectID, wr.WeekStart, wr.WeekEnd+"T23:59:59", wr.WeekStart).Limit(5).Find(&changedRisks)
	for _, cr := range changedRisks {
		wr.RisksChanged = append(wr.RisksChanged, cr.Title+" → "+cr.Status)
	}

	// 4. 问题日志
	var issues []model.ProjectIssue
	r.db.Where("project_id = ? AND created_at >= ? AND created_at <= ?", projectID, wr.WeekStart, wr.WeekEnd+"T23:59:59").Find(&issues)
	for _, iss := range issues {
		wr.IssuesNew = append(wr.IssuesNew, iss.Title)
	}

	// 5. 未解决问题 Top5
	var unresolved []model.ProjectIssue
	r.db.Where("project_id = ? AND (status = ? OR status = ?)", projectID, "open", "in_progress").Order("severity DESC").Limit(5).Find(&unresolved)
	for _, iss := range unresolved {
		wr.IssuesUnresolved = append(wr.IssuesUnresolved, iss.Title)
	}

	// 6. 里程碑
	var milestones []model.ProjectMilestone
	r.db.Where("project_id = ? AND actual_date >= ? AND actual_date <= ?", projectID, wr.WeekStart, wr.WeekEnd).Find(&milestones)
	for _, m := range milestones {
		wr.MilestonesReached = append(wr.MilestonesReached, m.Name)
	}

	// 7. 交付物
	var deliverables []model.ProjectDeliverable
	r.db.Where("project_id = ? AND actual_delivery_date >= ? AND actual_delivery_date <= ?", projectID, wr.WeekStart, wr.WeekEnd).Find(&deliverables)
	for _, d := range deliverables {
		wr.DeliverablesCompleted = append(wr.DeliverablesCompleted, d.Name)
	}

	// 8. 本周变更
	var changes []model.ProjectChange
	r.db.Where("project_id = ? AND created_at >= ? AND created_at <= ?", projectID, wr.WeekStart, wr.WeekEnd+"T23:59:59").Find(&changes)
	for _, ch := range changes {
		wr.ChangesThisWeek = append(wr.ChangesThisWeek, ch.Title)
	}

	// 9. 获取项目名称和预算
	var proj model.Project
	if err := r.db.First(&proj, "id = ?", projectID).Error; err == nil {
		wr.ProjectName = proj.Name
		if proj.BudgetAmount > 0 {
			wr.BudgetConsumptionRate = (proj.ActualCost / proj.BudgetAmount) * 100
		}
		// #20：周成本=累计成本增量（本期快照-上期快照）；首份周报取累计值；累计下修时钳为 0
		wr.CostToDate = proj.ActualCost
		wr.CostThisWeek = proj.ActualCost
		var prev model.WeeklyReport
		if err := r.db.Where("project_id = ? AND report_period < ?", projectID, wr.ReportPeriod).
			Order("report_period DESC").First(&prev).Error; err == nil {
			wr.CostThisWeek = proj.ActualCost - prev.CostToDate
			if wr.CostThisWeek < 0 {
				wr.CostThisWeek = 0
			}
		}
	}

	return wr
}

// ── MonthlyReport CRUD ──────────────────────

func (r *Repository) GetMonthlyReports(projectID string) []model.MonthlyReport {
	var items []model.MonthlyReport
	q := r.db
	if projectID != "" {
		q = q.Where("project_id = ?", projectID)
	}
	q.Order("report_period DESC").Find(&items)
	for i := range items {
		r.unmarshalMonthlyReportJSON(&items[i])
	}
	return items
}

func (r *Repository) GetMonthlyReport(id string) (model.MonthlyReport, bool) {
	var mr model.MonthlyReport
	if err := r.db.First(&mr, "id = ?", id).Error; err != nil {
		return mr, false
	}
	r.unmarshalMonthlyReportJSON(&mr)
	return mr, true
}

func (r *Repository) CreateMonthlyReport(mr model.MonthlyReport) {
	if mr.ID == "" {
		mr.ID = fmt.Sprintf("mr-%d", time.Now().UnixNano())
	}
	if mr.CreatedAt == "" {
		mr.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.marshalMonthlyReportJSON(&mr)
	r.db.Create(&mr)
}

func (r *Repository) UpdateMonthlyReport(id string, updates map[string]interface{}) bool {
	r.normalizeMonthlyReportUpdates(updates)
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.MonthlyReport{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteMonthlyReport(id string) bool {
	return r.db.Delete(&model.MonthlyReport{}, "id = ?", id).RowsAffected > 0
}

// AutoGenerateMonthlyReportDraft 自动生成月报草稿 (聚合4期周报+EVM计算)
func (r *Repository) AutoGenerateMonthlyReportDraft(projectID string) model.MonthlyReport {
	now := time.Now()
	lastMonth := now.AddDate(0, -1, 0)
	mr := model.MonthlyReport{
		ProjectID:       projectID,
		ReportPeriod:    lastMonth.Format("2006-01"),
		MonthStart:      lastMonth.Format("2006-01") + "-01",
		MonthEnd:        now.Format("2006-01") + "-01",
		Status:          "draft",
		IsAutoGenerated: true,
		CreatedAt:       now.Format(time.RFC3339),
		UpdatedAt:       now.Format(time.RFC3339),
	}

	// 1. 聚合4期周报
	var weeklyReports []model.WeeklyReport
	r.db.Where("project_id = ? AND report_period LIKE ?", projectID, lastMonth.Format("2006-01")+"%").Find(&weeklyReports)
	for _, wr := range weeklyReports {
		mr.WeeklyReportIDs = append(mr.WeeklyReportIDs, wr.ID)
		mr.TasksCompleted += wr.TasksCompleted
		mr.TasksInProgress += wr.TasksInProgress
		mr.TasksDelayed += wr.TasksDelayed
	}

	// 2. EVM 计算
	var proj model.Project
	if err := r.db.First(&proj, "id = ?", projectID).Error; err == nil {
		mr.ProjectName = proj.Name
		mr.BudgetTotal = proj.BudgetAmount
		mr.CostToDate = proj.ActualCost
		if proj.BudgetAmount > 0 {
			mr.BudgetConsumptionRate = (proj.ActualCost / proj.BudgetAmount) * 100
		}
		// PV = 按计划完成率 * 预算总额 (简化计算)
		plannedDuration := daysBetween(proj.StartDate, proj.PlannedEndDate)
		elapsedDuration := daysBetween(proj.StartDate, now.Format("2006-01-02"))
		if plannedDuration > 0 {
			mr.PV = (float64(elapsedDuration) / float64(plannedDuration)) * proj.BudgetAmount
		}
		// EV = 实际进度% * 预算总额
		mr.EV = float64(proj.ProgressPct) / 100 * proj.BudgetAmount
		// AC = 实际成本
		mr.AC = proj.ActualCost
		// CPI = EV / AC
		if mr.AC > 0 {
			mr.CPI = mr.EV / mr.AC
		}
		// SPI = EV / PV
		if mr.PV > 0 {
			mr.SPI = mr.EV / mr.PV
		}
		// EAC = AC + (BAC - EV) / CPI
		if mr.CPI > 0 && mr.SPI > 0 {
			mr.EAC = mr.AC + (mr.BudgetTotal-mr.EV)/(mr.CPI*mr.SPI)
		}
	}

	// 3. 质量数据
	var bugs []model.Bug
	r.db.Where("project_id = ? AND created_at >= ? AND created_at < ?", projectID, mr.MonthStart, mr.MonthEnd).Find(&bugs)
	for _, b := range bugs {
		mr.QualityDefectsNew++
		if b.Status == "closed" {
			mr.QualityDefectsClosed++
		}
		if b.Status == "open" || b.Status == "in_progress" {
			mr.QualityDefectsOpen++
		}
	}
	// Defect density = defects / kLOC (简化)
	totalTasks := mr.TasksCompleted + mr.TasksInProgress + mr.TasksDelayed
	if totalTasks > 0 {
		mr.QualityDefectDensity = float64(mr.QualityDefectsNew) / float64(totalTasks)
	}
	if mr.QualityDefectsNew > 0 {
		mr.QualityTestPassRate = 1 - float64(mr.QualityDefectsOpen)/float64(mr.QualityDefectsNew)
	}

	// 4. 范围变更统计
	var scopeChanges []model.ProjectChange
	r.db.Where("project_id = ? AND created_at >= ? AND created_at < ?", projectID, mr.MonthStart, mr.MonthEnd).Find(&scopeChanges)
	for _, sc := range scopeChanges {
		switch sc.ChangeType {
		case "new":
			mr.ScopeChangesNew++
		case "modified":
			mr.ScopeChangesModified++
		case "deleted":
			mr.ScopeChangesDeleted++
		}
	}
	if mr.ScopeChangesNew+mr.ScopeChangesModified+mr.ScopeChangesDeleted > 5 {
		mr.ScopeCreepWarning = true
	}

	// 5. 风险态势
	var monthlyRisks []model.ProjectRisk
	r.db.Where("project_id = ? AND created_at >= ? AND created_at < ?", projectID, mr.MonthStart, mr.MonthEnd).Find(&monthlyRisks)
	for _, risk := range monthlyRisks {
		mr.RisksNew = append(mr.RisksNew, risk.Title)
		if risk.Status == "closed" {
			mr.RisksClosed++
		}
	}
	// Top 5 活跃风险
	var activeRisks []model.ProjectRisk
	r.db.Where("project_id = ? AND status != ?", projectID, "closed").Order("priority DESC, created_at DESC").Limit(5).Find(&activeRisks)
	for _, ar := range activeRisks {
		mr.Top5Risks = append(mr.Top5Risks, ar.Title)
	}

	// 6. 问题统计
	var monthlyIssues []model.ProjectIssue
	r.db.Where("project_id = ? AND created_at >= ? AND created_at < ?", projectID, mr.MonthStart, mr.MonthEnd).Find(&monthlyIssues)
	for _, iss := range monthlyIssues {
		mr.IssuesNew++
		if iss.Status == "closed" || iss.Status == "resolved" {
			mr.IssuesResolved++
		}
		if iss.Status == "open" || iss.Status == "in_progress" {
			mr.IssuesUnresolved++
		}
	}

	// 7. 里程碑
	var milestones []model.ProjectMilestone
	r.db.Where("project_id = ? AND actual_date >= ? AND actual_date < ?", projectID, mr.MonthStart, mr.MonthEnd).Find(&milestones)
	for _, m := range milestones {
		mr.MilestonesReached = append(mr.MilestonesReached, m.Name)
	}

	return mr
}

// ── WeeklyReport JSON helpers ────────────────

func (r *Repository) marshalWeeklyReportJSON(wr *model.WeeklyReport) {
	b, _ := json.Marshal(wr.NewTasks)
	wr.NewTasksJSON = string(b)
	b, _ = json.Marshal(wr.RisksNew)
	wr.RisksNewJSON = string(b)
	b, _ = json.Marshal(wr.RisksChanged)
	wr.RisksChangedJSON = string(b)
	b, _ = json.Marshal(wr.IssuesNew)
	wr.IssuesNewJSON = string(b)
	b, _ = json.Marshal(wr.IssuesUnresolved)
	wr.IssuesUnresolvedJSON = string(b)
	b, _ = json.Marshal(wr.MilestonesReached)
	wr.MilestonesReachedJSON = string(b)
	b, _ = json.Marshal(wr.DeliverablesCompleted)
	wr.DeliverablesCompletedJSON = string(b)
	b, _ = json.Marshal(wr.ChangesThisWeek)
	wr.ChangesThisWeekJSON = string(b)
}

func (r *Repository) unmarshalWeeklyReportJSON(wr *model.WeeklyReport) {
	json.Unmarshal([]byte(wr.NewTasksJSON), &wr.NewTasks)
	json.Unmarshal([]byte(wr.RisksNewJSON), &wr.RisksNew)
	json.Unmarshal([]byte(wr.RisksChangedJSON), &wr.RisksChanged)
	json.Unmarshal([]byte(wr.IssuesNewJSON), &wr.IssuesNew)
	json.Unmarshal([]byte(wr.IssuesUnresolvedJSON), &wr.IssuesUnresolved)
	json.Unmarshal([]byte(wr.MilestonesReachedJSON), &wr.MilestonesReached)
	json.Unmarshal([]byte(wr.DeliverablesCompletedJSON), &wr.DeliverablesCompleted)
	json.Unmarshal([]byte(wr.ChangesThisWeekJSON), &wr.ChangesThisWeek)
}

func (r *Repository) normalizeWeeklyReportUpdates(updates map[string]interface{}) {
	jsonFields := map[string]string{
		"newTasks":              "new_tasks",
		"risksNew":              "risks_new",
		"risksChanged":          "risks_changed",
		"issuesNew":             "issues_new",
		"issuesUnresolved":      "issues_unresolved",
		"milestonesReached":     "milestones_reached",
		"deliverablesCompleted": "deliverables_completed",
		"changesThisWeek":       "changes_this_week",
	}
	for camel, snake := range jsonFields {
		if v, ok := updates[camel]; ok {
			b, _ := json.Marshal(v)
			updates[snake] = string(b)
			delete(updates, camel)
		}
	}
}

// ── MonthlyReport JSON helpers ────────────────

func (r *Repository) marshalMonthlyReportJSON(mr *model.MonthlyReport) {
	b, _ := json.Marshal(mr.MilestonesReached)
	mr.MilestonesReachedJSON = string(b)
	b, _ = json.Marshal(mr.RisksNew)
	mr.RisksNewJSON = string(b)
	b, _ = json.Marshal(mr.Top5Risks)
	mr.Top5RisksJSON = string(b)
	b, _ = json.Marshal(mr.WeeklyReportIDs)
	mr.WeeklyReportIDsJSON = string(b)
}

func (r *Repository) unmarshalMonthlyReportJSON(mr *model.MonthlyReport) {
	json.Unmarshal([]byte(mr.MilestonesReachedJSON), &mr.MilestonesReached)
	json.Unmarshal([]byte(mr.RisksNewJSON), &mr.RisksNew)
	json.Unmarshal([]byte(mr.Top5RisksJSON), &mr.Top5Risks)
	json.Unmarshal([]byte(mr.WeeklyReportIDsJSON), &mr.WeeklyReportIDs)
}

func (r *Repository) normalizeMonthlyReportUpdates(updates map[string]interface{}) {
	jsonFields := map[string]string{
		"milestonesReached": "milestones_reached",
		"risksNew":          "risks_new",
		"top5Risks":         "top5_risks",
		"weeklyReportIds":   "weekly_report_ids",
	}
	for camel, snake := range jsonFields {
		if v, ok := updates[camel]; ok {
			b, _ := json.Marshal(v)
			updates[snake] = string(b)
			delete(updates, camel)
		}
	}
}

// ── 会议管理 (PRAC-04) ──────────────────────────────────────────────

func (r *Repository) GetMeetings(projectID string, status string) []model.Meeting {
	var items []model.Meeting
	q := r.db
	if projectID != "" {
		q = q.Where("project_id = ?", projectID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Order("schedule_date DESC, start_time DESC").Find(&items)
	for i := range items {
		r.unmarshalMeetingJSON(&items[i])
	}
	return items
}

func (r *Repository) GetMeeting(id string) (model.Meeting, bool) {
	var m model.Meeting
	if err := r.db.First(&m, "id = ?", id).Error; err != nil {
		return m, false
	}
	r.unmarshalMeetingJSON(&m)
	return m, true
}

func (r *Repository) CreateMeeting(m model.Meeting) {
	if m.ID == "" {
		m.ID = fmt.Sprintf("mt-%d", time.Now().UnixNano())
	}
	if m.CreatedAt == "" {
		m.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.marshalMeetingJSON(&m)
	r.db.Create(&m)
}

func (r *Repository) UpdateMeeting(id string, updates map[string]interface{}) bool {
	r.normalizeMeetingUpdates(updates)
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.Meeting{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteMeeting(id string) bool {
	return r.db.Delete(&model.Meeting{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) marshalMeetingJSON(m *model.Meeting) {
	if b, err := json.Marshal(m.Agenda); err == nil {
		m.AgendaJSON = string(b)
	}
	if b, err := json.Marshal(m.Participants); err == nil {
		m.ParticipantsJSON = string(b)
	}
	if b, err := json.Marshal(m.Decisions); err == nil {
		m.DecisionsJSON = string(b)
	}
	if b, err := json.Marshal(m.RelatedTasks); err == nil {
		m.RelatedTasksJSON = string(b)
	}
	if b, err := json.Marshal(m.RelatedRisks); err == nil {
		m.RelatedRisksJSON = string(b)
	}
	if b, err := json.Marshal(m.RelatedIssues); err == nil {
		m.RelatedIssuesJSON = string(b)
	}
}

func (r *Repository) unmarshalMeetingJSON(m *model.Meeting) {
	json.Unmarshal([]byte(m.AgendaJSON), &m.Agenda)
	json.Unmarshal([]byte(m.ParticipantsJSON), &m.Participants)
	json.Unmarshal([]byte(m.DecisionsJSON), &m.Decisions)
	json.Unmarshal([]byte(m.RelatedTasksJSON), &m.RelatedTasks)
	json.Unmarshal([]byte(m.RelatedRisksJSON), &m.RelatedRisks)
	json.Unmarshal([]byte(m.RelatedIssuesJSON), &m.RelatedIssues)
}

func (r *Repository) normalizeMeetingUpdates(updates map[string]interface{}) {
	jsonFields := map[string]string{
		"agenda": "agenda", "participants": "participants",
		"decisions": "decisions", "relatedTasks": "related_tasks",
		"relatedRisks": "related_risks", "relatedIssues": "related_issues",
	}
	for camel, snake := range jsonFields {
		if v, ok := updates[camel]; ok {
			b, _ := json.Marshal(v)
			updates[snake] = string(b)
			delete(updates, camel)
		}
	}
}

// ── 行动项 CRUD ────────────────────────────────────────────────────

func (r *Repository) GetActionItems(projectID string, meetingID string, status string) []model.ActionItem {
	var items []model.ActionItem
	q := r.db
	if projectID != "" {
		q = q.Where("project_id = ?", projectID)
	}
	if meetingID != "" {
		q = q.Where("meeting_id = ?", meetingID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Order("due_date ASC, priority DESC").Find(&items)
	return items
}

// GetAllPendingActionItems #16 到期扫描用：全部未完成且有截止日的行动项
func (r *Repository) GetAllPendingActionItems() []model.ActionItem {
	var items []model.ActionItem
	r.db.Where("status IN ? AND due_date <> ''", []string{"pending", "in_progress"}).Find(&items)
	return items
}

func (r *Repository) GetActionItem(id string) (model.ActionItem, bool) {
	var ai model.ActionItem
	if err := r.db.First(&ai, "id = ?", id).Error; err != nil {
		return ai, false
	}
	return ai, true
}

func (r *Repository) CreateActionItem(ai model.ActionItem) {
	if ai.ID == "" {
		ai.ID = fmt.Sprintf("ai-%d", time.Now().UnixNano())
	}
	if ai.CreatedAt == "" {
		ai.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(&ai)
}

func (r *Repository) UpdateActionItem(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ActionItem{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteActionItem(id string) bool {
	return r.db.Delete(&model.ActionItem{}, "id = ?", id).RowsAffected > 0
}

// GetActionItemStats returns stats for a meeting or project
func (r *Repository) GetActionItemStats(projectID string) map[string]int {
	stats := map[string]int{"total": 0, "pending": 0, "in_progress": 0, "completed": 0, "overdue": 0}
	var items []model.ActionItem
	q := r.db
	if projectID != "" {
		q = q.Where("project_id = ?", projectID)
	}
	q.Find(&items)
	today := time.Now().Format("2006-01-02")
	for _, ai := range items {
		stats["total"]++
		switch ai.Status {
		case "pending":
			stats["pending"]++
		case "in_progress":
			stats["in_progress"]++
		case "completed":
			stats["completed"]++
		}
		if ai.Status != "completed" && ai.DueDate != "" && ai.DueDate < today {
			stats["overdue"]++
		}
	}
	return stats
}

// ── 沟通计划 CRUD ──────────────────────────────────────────────────

func (r *Repository) GetCommunicationPlans(projectID string) []model.CommunicationPlan {
	var items []model.CommunicationPlan
	q := r.db
	if projectID != "" {
		q = q.Where("project_id = ?", projectID)
	}
	q.Order("sort_order ASC").Find(&items)
	return items
}

func (r *Repository) GetCommunicationPlan(id string) (model.CommunicationPlan, bool) {
	var cp model.CommunicationPlan
	if err := r.db.First(&cp, "id = ?", id).Error; err != nil {
		return cp, false
	}
	return cp, true
}

func (r *Repository) CreateCommunicationPlan(cp model.CommunicationPlan) {
	if cp.ID == "" {
		cp.ID = fmt.Sprintf("cp-%d", time.Now().UnixNano())
	}
	if cp.CreatedAt == "" {
		cp.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(&cp)
}

func (r *Repository) UpdateCommunicationPlan(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.CommunicationPlan{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteCommunicationPlan(id string) bool {
	return r.db.Delete(&model.CommunicationPlan{}, "id = ?", id).RowsAffected > 0
}

// ── 沟通记录 CRUD ──────────────────────────────────────────────────

func (r *Repository) GetCommunicationRecords(projectID string, commPlanID string) []model.CommunicationRecord {
	var items []model.CommunicationRecord
	q := r.db
	if projectID != "" {
		q = q.Where("project_id = ?", projectID)
	}
	if commPlanID != "" {
		q = q.Where("comm_plan_id = ?", commPlanID)
	}
	q.Order("event_date DESC").Find(&items)
	for i := range items {
		r.unmarshalCommRecordJSON(&items[i])
	}
	return items
}

func (r *Repository) GetCommunicationRecord(id string) (model.CommunicationRecord, bool) {
	var cr model.CommunicationRecord
	if err := r.db.First(&cr, "id = ?", id).Error; err != nil {
		return cr, false
	}
	r.unmarshalCommRecordJSON(&cr)
	return cr, true
}

func (r *Repository) CreateCommunicationRecord(cr model.CommunicationRecord) {
	if cr.ID == "" {
		cr.ID = fmt.Sprintf("cr-%d", time.Now().UnixNano())
	}
	if cr.CreatedAt == "" {
		cr.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.marshalCommRecordJSON(&cr)
	r.db.Create(&cr)
}

func (r *Repository) UpdateCommunicationRecord(id string, updates map[string]interface{}) bool {
	r.normalizeCommRecordUpdates(updates)
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.CommunicationRecord{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteCommunicationRecord(id string) bool {
	return r.db.Delete(&model.CommunicationRecord{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) marshalCommRecordJSON(cr *model.CommunicationRecord) {
	if b, err := json.Marshal(cr.Participants); err == nil {
		cr.ParticipantsJSON = string(b)
	}
	if b, err := json.Marshal(cr.InlineActions); err == nil {
		cr.InlineActionsJSON = string(b)
	}
}

func (r *Repository) unmarshalCommRecordJSON(cr *model.CommunicationRecord) {
	json.Unmarshal([]byte(cr.ParticipantsJSON), &cr.Participants)
	json.Unmarshal([]byte(cr.InlineActionsJSON), &cr.InlineActions)
}

func (r *Repository) normalizeCommRecordUpdates(updates map[string]interface{}) {
	for _, field := range []string{"participants", "inlineActions"} {
		if v, ok := updates[field]; ok {
			b, _ := json.Marshal(v)
			snake := field
			if field == "inlineActions" {
				snake = "inline_actions"
			}
			updates[snake] = string(b)
			delete(updates, field)
		}
	}
}

// ============================================================
// 批C：成本管理(EVM) + 质量管理
// ============================================================

// 注：CostBudget/CostEntry 的 CRUD 端点已下线（Group B 反膨胀删除）。
// CostEntry 表与模型保留：GetEVM（健康度 #113、交付预警 #114）直接汇总 cost_entries。

// EVM计算: 获取PV/EV/AC/CPI/SPI
// plannedValueByTime 按时间进度推导计划价值（#18 无里程碑时的 PV 回退）：
// 起止日期合法时 PV = clamp(已过天数/总工期, 0, 1) × BAC，否则 0。
func plannedValueByTime(startDate, plannedEndDate string, bac float64) float64 {
	start, err1 := time.Parse("2006-01-02", startDate)
	end, err2 := time.Parse("2006-01-02", plannedEndDate)
	if err1 != nil || err2 != nil || bac <= 0 {
		return 0
	}
	total := end.Sub(start).Hours() / 24
	if total <= 0 {
		return 0
	}
	elapsed := time.Since(start).Hours() / 24
	ratio := elapsed / total
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	return bac * ratio
}

func (r *Repository) GetEVM(projectID string) (map[string]float64, error) {
	type evmRow struct {
		EntryType string
		Amount    float64
	}
	var rows []evmRow
	if err := r.db.Model(&model.CostEntry{}).Select("entry_type, COALESCE(SUM(amount),0) as amount").
		Where("project_id = ?", projectID).Group("entry_type").Scan(&rows).Error; err != nil {
		return nil, err
	}
	var pv, ev, ac float64
	for _, row := range rows {
		switch row.EntryType {
		case "planned":
			pv = row.Amount
		case "ev":
			ev = row.Amount
		case "actual":
			ac = row.Amount
		}
	}
	var bac float64
	var proj model.Project
	hasProj := r.db.First(&proj, "id = ?", projectID).Error == nil
	if hasProj {
		bac = proj.BudgetAmount
	}
	// #18 轻量 EVM 替代：成本录入 CRUD 已删除，cost_entries 通常无数据。
	// 无任何成本分录时回退推导：PV/EV 按里程碑等权（到期/达成比例×BAC），
	// 无里程碑时 EV 按任务进度%、PV 按时间进度；AC 取手工维护的累计实际成本。
	if pv == 0 && ev == 0 && ac == 0 && hasProj {
		ac = proj.ActualCost
		var milestones []model.ProjectMilestone
		r.db.Where("project_id = ?", projectID).Find(&milestones)
		if len(milestones) > 0 {
			today := time.Now().Format("2006-01-02")
			var due, reached int
			for _, m := range milestones {
				if len(m.PlannedDate) >= 10 && m.PlannedDate[:10] <= today {
					due++
				}
				if m.Status == "completed" || m.ActualDate != "" {
					reached++
				}
			}
			pv = bac * float64(due) / float64(len(milestones))
			ev = bac * float64(reached) / float64(len(milestones))
		} else {
			ev = bac * float64(proj.ProgressPct) / 100
			pv = plannedValueByTime(proj.StartDate, proj.PlannedEndDate, bac)
		}
	}
	m := map[string]float64{"PV": pv, "EV": ev, "AC": ac, "BAC": bac}
	if pv > 0 {
		m["SPI"] = ev / pv
	} else {
		m["SPI"] = 0
	}
	if ac > 0 {
		m["CPI"] = ev / ac
	} else {
		m["CPI"] = 0
	}
	cpi := m["CPI"]
	if cpi > 0 {
		m["EAC"] = ac + (bac-ev)/cpi
	} else {
		m["EAC"] = 0
	}
	m["ETC"] = m["EAC"] - ac
	m["VAC"] = bac - m["EAC"]
	if bac != ac {
		m["TCPI"] = (bac - ev) / (bac - ac)
	} else {
		m["TCPI"] = 0
	}
	m["SV"] = ev - pv
	m["CV"] = ev - ac
	return m, nil
}

// --- StageGateCheck CRUD ---
func (r *Repository) GetStageGateChecks(projectID, stageGate string) ([]model.StageGateCheck, error) {
	var items []model.StageGateCheck
	q := r.db.Where("project_id = ?", projectID)
	if stageGate != "" {
		q = q.Where("stage_gate = ?", stageGate)
	}
	if err := q.Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
func (r *Repository) GetStageGateCheck(id string) (*model.StageGateCheck, error) {
	var item model.StageGateCheck
	if err := r.db.First(&item, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}
func (r *Repository) CreateStageGateCheck(item *model.StageGateCheck) error {
	return r.db.Create(item).Error
}
func (r *Repository) UpdateStageGateCheck(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.StageGateCheck{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteStageGateCheck(id string) bool {
	return r.db.Delete(&model.StageGateCheck{}, "id = ?", id).RowsAffected > 0
}

// --- QualityMetric CRUD ---
func (r *Repository) GetQualityMetrics(projectID, metricType, period string) ([]model.QualityMetric, error) {
	var items []model.QualityMetric
	q := r.db.Where("project_id = ?", projectID)
	if metricType != "" {
		q = q.Where("metric_type = ?", metricType)
	}
	if period != "" {
		q = q.Where("measure_period = ?", period)
	}
	if err := q.Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
func (r *Repository) GetQualityMetric(id string) (*model.QualityMetric, error) {
	var item model.QualityMetric
	if err := r.db.First(&item, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}
func (r *Repository) CreateQualityMetric(item *model.QualityMetric) error {
	return r.db.Create(item).Error
}
func (r *Repository) UpdateQualityMetric(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.QualityMetric{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteQualityMetric(id string) bool {
	return r.db.Delete(&model.QualityMetric{}, "id = ?", id).RowsAffected > 0
}

// ============================================================
// 批D：变更管理增强(CCB工作流)
// ============================================================

// --- ChangeImpactAnalysis CRUD ---
func (r *Repository) GetChangeImpactAnalysis(changeID string) (*model.ChangeImpactAnalysis, error) {
	var item model.ChangeImpactAnalysis
	if err := r.db.First(&item, "change_id = ?", changeID).Error; err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(item.AffectedTasksJSON), &item.AffectedTasks)
	json.Unmarshal([]byte(item.AffectedDeliverablesJSON), &item.AffectedDeliverables)
	json.Unmarshal([]byte(item.AffectedMilestonesJSON), &item.AffectedMilestones)
	return &item, nil
}
func (r *Repository) CreateChangeImpactAnalysis(item *model.ChangeImpactAnalysis) error {
	b1, _ := json.Marshal(item.AffectedTasks)
	item.AffectedTasksJSON = string(b1)
	b2, _ := json.Marshal(item.AffectedDeliverables)
	item.AffectedDeliverablesJSON = string(b2)
	b3, _ := json.Marshal(item.AffectedMilestones)
	item.AffectedMilestonesJSON = string(b3)
	return r.db.Create(item).Error
}
func (r *Repository) UpdateChangeImpactAnalysis(id string, updates map[string]interface{}) bool {
	jsonFields := map[string]string{"affectedTasks": "affected_tasks", "affectedDeliverables": "affected_deliverables", "affectedMilestones": "affected_milestones"}
	for camel, snake := range jsonFields {
		if v, ok := updates[camel]; ok {
			b, _ := json.Marshal(v)
			updates[snake] = string(b)
			delete(updates, camel)
		}
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ChangeImpactAnalysis{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteChangeImpactAnalysis(id string) bool {
	return r.db.Delete(&model.ChangeImpactAnalysis{}, "id = ?", id).RowsAffected > 0
}

// --- CCBApprovalRecord CRUD ---
func (r *Repository) GetCCBApprovalRecords(changeID string) ([]model.CCBApprovalRecord, error) {
	var items []model.CCBApprovalRecord
	if err := r.db.Where("change_id = ?", changeID).Order("created_at ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
func (r *Repository) GetCCBApprovalRecord(id string) (*model.CCBApprovalRecord, error) {
	var item model.CCBApprovalRecord
	if err := r.db.First(&item, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}
func (r *Repository) CreateCCBApprovalRecord(item *model.CCBApprovalRecord) error {
	return r.db.Create(item).Error
}
func (r *Repository) UpdateCCBApprovalRecord(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.CCBApprovalRecord{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteCCBApprovalRecord(id string) bool {
	return r.db.Delete(&model.CCBApprovalRecord{}, "id = ?", id).RowsAffected > 0
}

// --- ChangeImplementationTask CRUD ---
func (r *Repository) GetChangeImplementationTasks(changeID string) ([]model.ChangeImplementationTask, error) {
	var items []model.ChangeImplementationTask
	if err := r.db.Where("change_id = ?", changeID).Order("created_at ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
func (r *Repository) GetChangeImplementationTask(id string) (*model.ChangeImplementationTask, error) {
	var item model.ChangeImplementationTask
	if err := r.db.First(&item, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}
func (r *Repository) CreateChangeImplementationTask(item *model.ChangeImplementationTask) error {
	return r.db.Create(item).Error
}
func (r *Repository) UpdateChangeImplementationTask(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ChangeImplementationTask{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteChangeImplementationTask(id string) bool {
	return r.db.Delete(&model.ChangeImplementationTask{}, "id = ?", id).RowsAffected > 0
}

// ============================================================
// 批E：模板管理
// ============================================================

// --- DocumentTemplate CRUD ---
func (r *Repository) GetDocumentTemplates(category string) ([]model.DocumentTemplate, error) {
	var items []model.DocumentTemplate
	q := r.db
	if category != "" {
		q = q.Where("doc_category = ?", category)
	}
	if err := q.Order("usage_count DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	for i := range items {
		json.Unmarshal([]byte(items[i].TagsJSON), &items[i].Tags)
	}
	return items, nil
}
func (r *Repository) GetDocumentTemplate(id string) (*model.DocumentTemplate, error) {
	var item model.DocumentTemplate
	if err := r.db.First(&item, "id = ?", id).Error; err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(item.TagsJSON), &item.Tags)
	return &item, nil
}
func (r *Repository) CreateDocumentTemplate(item *model.DocumentTemplate) error {
	b, _ := json.Marshal(item.Tags)
	item.TagsJSON = string(b)
	return r.db.Create(item).Error
}
func (r *Repository) UpdateDocumentTemplate(id string, updates map[string]interface{}) bool {
	if v, ok := updates["tags"]; ok {
		b, _ := json.Marshal(v)
		updates["tags"] = string(b)
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.DocumentTemplate{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteDocumentTemplate(id string) bool {
	return r.db.Delete(&model.DocumentTemplate{}, "id = ?", id).RowsAffected > 0
}
func (r *Repository) IncrementTemplateUsage(id string) {
	r.db.Model(&model.DocumentTemplate{}).Where("id = ?", id).UpdateColumn("usage_count", gorm.Expr("usage_count + 1"))
}

// ============================================================
// 批F：知识库增强
// ============================================================

// --- CaseStudy CRUD ---
func (r *Repository) GetCaseStudies(category, industry, status string) ([]model.CaseStudy, error) {
	var items []model.CaseStudy
	q := r.db
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if industry != "" {
		q = q.Where("industry = ?", industry)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Order("rating DESC, created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	for i := range items {
		json.Unmarshal([]byte(items[i].TagsJSON), &items[i].Tags)
	}
	return items, nil
}
func (r *Repository) GetCaseStudy(id string) (*model.CaseStudy, error) {
	var item model.CaseStudy
	if err := r.db.First(&item, "id = ?", id).Error; err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(item.TagsJSON), &item.Tags)
	return &item, nil
}
func (r *Repository) CreateCaseStudy(item *model.CaseStudy) error {
	b, _ := json.Marshal(item.Tags)
	item.TagsJSON = string(b)
	return r.db.Create(item).Error
}
func (r *Repository) UpdateCaseStudy(id string, updates map[string]interface{}) bool {
	if v, ok := updates["tags"]; ok {
		b, _ := json.Marshal(v)
		updates["tags"] = string(b)
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.CaseStudy{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteCaseStudy(id string) bool {
	return r.db.Delete(&model.CaseStudy{}, "id = ?", id).RowsAffected > 0
}

// --- LessonsLearned CRUD ---
func (r *Repository) GetLessonsLearned(projectID, category, ltype string) ([]model.LessonsLearned, error) {
	var items []model.LessonsLearned
	q := r.db
	if projectID != "" {
		q = q.Where("project_id = ?", projectID)
	}
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if ltype != "" {
		q = q.Where("type = ?", ltype)
	}
	if err := q.Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	for i := range items {
		json.Unmarshal([]byte(items[i].RelatedRisksJSON), &items[i].RelatedRisks)
		json.Unmarshal([]byte(items[i].RelatedIssuesJSON), &items[i].RelatedIssues)
	}
	return items, nil
}
func (r *Repository) GetLessonsLearnedItem(id string) (*model.LessonsLearned, error) {
	var item model.LessonsLearned
	if err := r.db.First(&item, "id = ?", id).Error; err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(item.RelatedRisksJSON), &item.RelatedRisks)
	json.Unmarshal([]byte(item.RelatedIssuesJSON), &item.RelatedIssues)
	return &item, nil
}
func (r *Repository) CreateLessonsLearned(item *model.LessonsLearned) error {
	b1, _ := json.Marshal(item.RelatedRisks)
	item.RelatedRisksJSON = string(b1)
	b2, _ := json.Marshal(item.RelatedIssues)
	item.RelatedIssuesJSON = string(b2)
	return r.db.Create(item).Error
}
func (r *Repository) UpdateLessonsLearned(id string, updates map[string]interface{}) bool {
	for _, f := range []string{"relatedRisks", "relatedIssues"} {
		if v, ok := updates[f]; ok {
			b, _ := json.Marshal(v)
			snake := "related_risks"
			if f == "relatedIssues" {
				snake = "related_issues"
			}
			updates[snake] = string(b)
			delete(updates, f)
		}
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.LessonsLearned{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteLessonsLearned(id string) bool {
	return r.db.Delete(&model.LessonsLearned{}, "id = ?", id).RowsAffected > 0
}

// ---- Product Catalog ----

func (r *Repository) GetProducts(category, status, search string) ([]model.Product, error) {
	var items []model.Product
	q := r.db.Model(&model.Product{})
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if search != "" {
		q = q.Where("name ILIKE ? OR product_code ILIKE ? OR description ILIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if err := q.Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	for i := range items {
		json.Unmarshal([]byte(items[i].SpecsJSON), &items[i].Specifications)
		json.Unmarshal([]byte(items[i].TagsJSON), &items[i].Tags)
		json.Unmarshal([]byte(items[i].RelatedProductsJSON), &items[i].RelatedProducts)
	}
	return items, nil
}
func (r *Repository) GetProduct(id string) (*model.Product, error) {
	var item model.Product
	if err := r.db.First(&item, "id = ?", id).Error; err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(item.SpecsJSON), &item.Specifications)
	json.Unmarshal([]byte(item.TagsJSON), &item.Tags)
	json.Unmarshal([]byte(item.RelatedProductsJSON), &item.RelatedProducts)
	return &item, nil
}
func (r *Repository) CreateProduct(item *model.Product) error {
	b1, _ := json.Marshal(item.Specifications)
	item.SpecsJSON = string(b1)
	b2, _ := json.Marshal(item.Tags)
	item.TagsJSON = string(b2)
	b3, _ := json.Marshal(item.RelatedProducts)
	item.RelatedProductsJSON = string(b3)
	return r.db.Create(item).Error
}
func (r *Repository) UpdateProduct(id string, updates map[string]interface{}) bool {
	if v, ok := updates["specifications"]; ok {
		b, _ := json.Marshal(v)
		updates["specifications"] = string(b)
		delete(updates, "specifications")
	}
	if v, ok := updates["tags"]; ok {
		b, _ := json.Marshal(v)
		updates["tags"] = string(b)
		delete(updates, "tags")
	}
	if v, ok := updates["relatedProducts"]; ok {
		b, _ := json.Marshal(v)
		updates["related_products"] = string(b)
		delete(updates, "relatedProducts")
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.Product{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteProduct(id string) bool {
	return r.db.Delete(&model.Product{}, "id = ?", id).RowsAffected > 0
}

// ============================================================
// P1: AI 能力集成基础层
// ============================================================

// ── AIProvider ──
func (r *Repository) GetAIProviders() ([]model.AIProvider, error) {
	var items []model.AIProvider
	err := r.db.Order("priority DESC").Find(&items).Error
	return items, err
}
func (r *Repository) GetAIProvider(id string) (*model.AIProvider, error) {
	var item model.AIProvider
	err := r.db.First(&item, "id = ?", id).Error
	return &item, err
}
func (r *Repository) CreateAIProvider(item *model.AIProvider) error { return r.db.Create(item).Error }
func (r *Repository) UpdateAIProvider(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.AIProvider{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteAIProvider(id string) bool {
	return r.db.Delete(&model.AIProvider{}, "id = ?", id).RowsAffected > 0
}

// ── AITask ──
func (r *Repository) GetAITasks(taskType string, status string, resourceID string) ([]model.AITask, error) {
	q := r.db.Model(&model.AITask{})
	if taskType != "" {
		q = q.Where("task_type = ?", taskType)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if resourceID != "" {
		q = q.Where("resource_id = ?", resourceID)
	}
	var items []model.AITask
	err := q.Order("created_at DESC").Limit(100).Find(&items).Error
	return items, err
}
func (r *Repository) GetAITask(id string) (*model.AITask, error) {
	var item model.AITask
	err := r.db.First(&item, "id = ?", id).Error
	return &item, err
}
func (r *Repository) CreateAITask(item *model.AITask) error { return r.db.Create(item).Error }
func (r *Repository) UpdateAITask(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.AITask{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) GetPendingAITasks(limit int) ([]model.AITask, error) {
	var items []model.AITask
	err := r.db.Where("status = ?", "pending").Order("created_at ASC").Limit(limit).Find(&items).Error
	return items, err
}

// ============================================================
// P2: 项目管理核心增强
// ============================================================

// ── ProjectWBS ──
func (r *Repository) GetProjectWBS(projectID string) ([]model.ProjectWBS, error) {
	var items []model.ProjectWBS
	err := r.db.Where("project_id = ?", projectID).Order("sort_order ASC").Find(&items).Error
	for i := range items {
		json.Unmarshal([]byte(items[i].TagsJSON), &items[i].Tags)
	}
	return items, err
}
func (r *Repository) GetWBSNode(id string) (*model.ProjectWBS, error) {
	var item model.ProjectWBS
	err := r.db.First(&item, "id = ?", id).Error
	json.Unmarshal([]byte(item.TagsJSON), &item.Tags)
	return &item, err
}
func (r *Repository) CreateWBSNode(item *model.ProjectWBS) error {
	b, _ := json.Marshal(item.Tags)
	item.TagsJSON = string(b)
	return r.db.Create(item).Error
}
func (r *Repository) UpdateWBSNode(id string, updates map[string]interface{}) bool {
	if v, ok := updates["tags"]; ok {
		b, _ := json.Marshal(v)
		updates["tags"] = string(b)
		delete(updates, "tags")
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectWBS{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteWBSNode(id string) bool {
	return r.db.Delete(&model.ProjectWBS{}, "id = ?", id).RowsAffected > 0
}

// ── TaskDependency ──
func (r *Repository) GetTaskDependencies(projectID string) ([]model.TaskDependency, error) {
	var items []model.TaskDependency
	err := r.db.Where("project_id = ?", projectID).Find(&items).Error
	return items, err
}
func (r *Repository) CreateTaskDependency(item *model.TaskDependency) error {
	return r.db.Create(item).Error
}
func (r *Repository) DeleteTaskDependency(id string) bool {
	return r.db.Delete(&model.TaskDependency{}, "id = ?", id).RowsAffected > 0
}
func (r *Repository) GetTaskSuccessors(taskID string) ([]model.TaskDependency, error) {
	var items []model.TaskDependency
	err := r.db.Where("predecessor_id = ?", taskID).Find(&items).Error
	return items, err
}
func (r *Repository) GetTaskPredecessors(taskID string) ([]model.TaskDependency, error) {
	var items []model.TaskDependency
	err := r.db.Where("successor_id = ?", taskID).Find(&items).Error
	return items, err
}

// ── ProjectInitiation ──
func (r *Repository) GetProjectInitiation(projectID string) (*model.ProjectInitiation, error) {
	var item model.ProjectInitiation
	err := r.db.First(&item, "project_id = ?", projectID).Error
	if err == nil {
		json.Unmarshal([]byte(item.ObjectivesJSON), &item.Objectives)
		json.Unmarshal([]byte(item.RisksJSON), &item.Risks)
		json.Unmarshal([]byte(item.StakeholdersJSON), &item.Stakeholders)
	}
	return &item, err
}
func (r *Repository) CreateProjectInitiation(item *model.ProjectInitiation) error {
	b1, _ := json.Marshal(item.Objectives)
	item.ObjectivesJSON = string(b1)
	b2, _ := json.Marshal(item.Risks)
	item.RisksJSON = string(b2)
	b3, _ := json.Marshal(item.Stakeholders)
	item.StakeholdersJSON = string(b3)
	return r.db.Create(item).Error
}
func (r *Repository) UpdateProjectInitiation(projectID string, updates map[string]interface{}) bool {
	normalizeInitiationUpdates(updates)
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectInitiation{}).Where("project_id = ?", projectID).Updates(updates).RowsAffected > 0
}
func (r *Repository) SubmitProjectInitiation(projectID string, userID string) bool {
	now := time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectInitiation{}).Where("project_id = ?", projectID).Updates(map[string]interface{}{
		"status": "submitted", "submitted_by": userID, "submitted_at": now, "updated_at": now,
	}).RowsAffected > 0
}
func (r *Repository) ApproveProjectInitiation(projectID string, approverID string, comment string) bool {
	now := time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ProjectInitiation{}).Where("project_id = ?", projectID).Updates(map[string]interface{}{
		"status": "approved", "approved_by": approverID, "approved_at": now, "approval_comment": comment, "updated_at": now,
	}).RowsAffected > 0
}
func normalizeInitiationUpdates(updates map[string]interface{}) {
	if v, ok := updates["objectives"]; ok {
		b, _ := json.Marshal(v)
		updates["objectives"] = string(b)
		delete(updates, "objectives")
	}
	if v, ok := updates["risks"]; ok {
		b, _ := json.Marshal(v)
		updates["risks"] = string(b)
		delete(updates, "risks")
	}
	if v, ok := updates["stakeholders"]; ok {
		b, _ := json.Marshal(v)
		updates["stakeholders"] = string(b)
		delete(updates, "stakeholders")
	}
}

// ============================================================
// P3: 通知与消息系统
// ============================================================

// ── Notification ──
func (r *Repository) GetNotifications(userID string, category string, unreadOnly bool) ([]model.Notification, error) {
	q := r.db.Where("user_id = ?", userID)
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if unreadOnly {
		q = q.Where("is_read = ?", false)
	}
	var items []model.Notification
	err := q.Order("created_at DESC").Limit(50).Find(&items).Error
	return items, err
}
func (r *Repository) GetUnreadCount(userID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Notification{}).Where("user_id = ? AND is_read = ?", userID, false).Count(&count).Error
	return count, err
}
func (r *Repository) CreateNotification(item *model.Notification) error {
	omits := []string{}
	if item.TemplateID == "" {
		omits = append(omits, "TemplateID")
	}
	if item.ReadAt == "" {
		omits = append(omits, "ReadAt")
	}
	if item.ExpireAt == "" {
		omits = append(omits, "ExpireAt")
	}
	return r.db.Omit(omits...).Create(item).Error
}
func (r *Repository) MarkNotificationRead(id string, userID string) bool {
	now := time.Now().Format(time.RFC3339)
	return r.db.Model(&model.Notification{}).Where("id = ? AND user_id = ?", id, userID).Update("is_read", true).Update("read_at", now).RowsAffected > 0
}
func (r *Repository) MarkAllNotificationsRead(userID string) int64 {
	now := time.Now().Format(time.RFC3339)
	result := r.db.Model(&model.Notification{}).Where("user_id = ? AND is_read = ?", userID, false).Updates(map[string]interface{}{"is_read": true, "read_at": now})
	return result.RowsAffected
}
func (r *Repository) DeleteNotification(id string) bool {
	return r.db.Delete(&model.Notification{}, "id = ?", id).RowsAffected > 0
}

// GetNotificationByID 按 ID 查询单条通知
func (r *Repository) GetNotificationByID(id string) *model.Notification {
	var n model.Notification
	if err := r.db.Where("id = ?", id).First(&n).Error; err != nil {
		return nil
	}
	return &n
}

// DeleteNotificationOwned P2：删除通知附带属主条件，禁止删除他人通知
func (r *Repository) DeleteNotificationOwned(id, userID string) bool {
	return r.db.Delete(&model.Notification{}, "id = ? AND user_id = ?", id, userID).RowsAffected > 0
}

// ── NotificationPreference ──
func (r *Repository) GetNotificationPreference(userID string) *model.NotificationPreference {
	var pref model.NotificationPreference
	if err := r.db.Where("user_id = ?", userID).First(&pref).Error; err != nil {
		// 返回默认偏好
		return &model.NotificationPreference{
			UserID:        userID,
			EnableP0:      true,
			EnableP1:      true,
			EnableP2:      true,
			EnableP3:      false,
			DndEnabled:    false,
			DndStartHour:  22,
			DndEndHour:    8,
			DndAllowP0:    true,
			DigestEnabled: true,
			DigestHour:    9,
		}
	}
	json.Unmarshal([]byte(pref.MutedCategoriesJSON), &pref.MutedCategories)
	return &pref
}

func (r *Repository) UpsertNotificationPreference(pref *model.NotificationPreference) error {
	if pref.ID == "" {
		pref.ID = fmt.Sprintf("np-%d", time.Now().UnixNano())
	}
	pref.UpdatedAt = time.Now().Format(time.RFC3339)
	b, _ := json.Marshal(pref.MutedCategories)
	pref.MutedCategoriesJSON = string(b)

	var existing model.NotificationPreference
	if err := r.db.Where("user_id = ?", pref.UserID).First(&existing).Error; err == nil {
		pref.ID = existing.ID
		pref.CreatedAt = existing.CreatedAt
		return r.db.Model(&model.NotificationPreference{}).Where("id = ?", existing.ID).Updates(map[string]interface{}{
			"enable_p0":        pref.EnableP0,
			"enable_p1":        pref.EnableP1,
			"enable_p2":        pref.EnableP2,
			"enable_p3":        pref.EnableP3,
			"dnd_enabled":      pref.DndEnabled,
			"dnd_start_hour":   pref.DndStartHour,
			"dnd_end_hour":     pref.DndEndHour,
			"dnd_allow_p0":     pref.DndAllowP0,
			"digest_enabled":   pref.DigestEnabled,
			"digest_hour":      pref.DigestHour,
			"muted_categories": pref.MutedCategoriesJSON,
			"updated_at":       pref.UpdatedAt,
		}).Error
	}
	pref.CreatedAt = time.Now().Format(time.RFC3339)
	return r.db.Create(pref).Error
}

// GetNotificationsByPriority 按优先级获取通知（用于分级视图）
func (r *Repository) GetNotificationsByPriority(userID string, priority string, limit int) ([]model.Notification, error) {
	q := r.db.Where("user_id = ?", userID)
	if priority != "" {
		q = q.Where("priority = ?", priority)
	}
	var items []model.Notification
	if limit <= 0 {
		limit = 50
	}
	err := q.Order("created_at DESC").Limit(limit).Find(&items).Error
	return items, err
}

// GetNotificationStats 通知分级统计
func (r *Repository) GetNotificationStats(userID string) (map[string]int64, error) {
	stats := map[string]int64{}
	for _, p := range []string{"P0", "P1", "P2", "P3"} {
		var count int64
		r.db.Model(&model.Notification{}).Where("user_id = ? AND priority = ? AND is_read = ?", userID, p, false).Count(&count)
		stats[p] = count
	}
	return stats, nil
}

// ── NotificationTemplate ──
func (r *Repository) GetNotificationTemplates(category string) ([]model.NotificationTemplate, error) {
	q := r.db.Model(&model.NotificationTemplate{})
	if category != "" {
		q = q.Where("category = ?", category)
	}
	var items []model.NotificationTemplate
	err := q.Order("category ASC, name ASC").Find(&items).Error
	for i := range items {
		json.Unmarshal([]byte(items[i].ChannelsJSON), &items[i].Channels)
	}
	return items, err
}
func (r *Repository) GetNotificationTemplate(id string) (*model.NotificationTemplate, error) {
	var item model.NotificationTemplate
	err := r.db.First(&item, "id = ?", id).Error
	json.Unmarshal([]byte(item.ChannelsJSON), &item.Channels)
	return &item, err
}
func (r *Repository) CreateNotificationTemplate(item *model.NotificationTemplate) error {
	b, _ := json.Marshal(item.Channels)
	item.ChannelsJSON = string(b)
	return r.db.Create(item).Error
}
func (r *Repository) UpdateNotificationTemplate(id string, updates map[string]interface{}) bool {
	if v, ok := updates["channels"]; ok {
		b, _ := json.Marshal(v)
		updates["channels"] = string(b)
		delete(updates, "channels")
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.NotificationTemplate{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteNotificationTemplate(id string) bool {
	return r.db.Delete(&model.NotificationTemplate{}, "id = ?", id).RowsAffected > 0
}

// ── NotificationRule ──
func (r *Repository) GetNotificationRules(eventType string) ([]model.NotificationRule, error) {
	q := r.db.Model(&model.NotificationRule{})
	if eventType != "" {
		q = q.Where("event_type = ?", eventType)
	}
	var items []model.NotificationRule
	err := q.Order("event_type ASC").Find(&items).Error
	for i := range items {
		json.Unmarshal([]byte(items[i].TargetRolesJSON), &items[i].TargetRoles)
		json.Unmarshal([]byte(items[i].ChannelsJSON), &items[i].Channels)
	}
	return items, err
}
func (r *Repository) GetNotificationRule(id string) (*model.NotificationRule, error) {
	var item model.NotificationRule
	err := r.db.First(&item, "id = ?", id).Error
	json.Unmarshal([]byte(item.TargetRolesJSON), &item.TargetRoles)
	json.Unmarshal([]byte(item.ChannelsJSON), &item.Channels)
	return &item, err
}
func (r *Repository) CreateNotificationRule(item *model.NotificationRule) error {
	b1, _ := json.Marshal(item.TargetRoles)
	item.TargetRolesJSON = string(b1)
	b2, _ := json.Marshal(item.Channels)
	item.ChannelsJSON = string(b2)
	return r.db.Create(item).Error
}
func (r *Repository) UpdateNotificationRule(id string, updates map[string]interface{}) bool {
	normalizeNotifRuleUpdates(updates)
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.NotificationRule{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteNotificationRule(id string) bool {
	return r.db.Delete(&model.NotificationRule{}, "id = ?", id).RowsAffected > 0
}
func normalizeNotifRuleUpdates(updates map[string]interface{}) {
	if v, ok := updates["targetRoles"]; ok {
		b, _ := json.Marshal(v)
		updates["target_roles"] = string(b)
		delete(updates, "targetRoles")
	}
	if v, ok := updates["channels"]; ok {
		b, _ := json.Marshal(v)
		updates["channels"] = string(b)
		delete(updates, "channels")
	}
}

// ============================================================
// P4: 销售目标与绩效
// ============================================================

// ── SalesTarget ──
func (r *Repository) GetSalesTargets(userID string, periodType string, period string) ([]model.SalesTarget, error) {
	q := r.db.Model(&model.SalesTarget{})
	if userID != "" {
		q = q.Where("user_id = ?", userID)
	}
	if periodType != "" {
		q = q.Where("period_type = ?", periodType)
	}
	if period != "" {
		q = q.Where("period = ?", period)
	}
	var items []model.SalesTarget
	err := q.Order("period DESC").Find(&items).Error
	return items, err
}
func (r *Repository) GetSalesTarget(id string) (*model.SalesTarget, error) {
	var item model.SalesTarget
	err := r.db.First(&item, "id = ?", id).Error
	return &item, err
}
func (r *Repository) CreateSalesTarget(item *model.SalesTarget) error { return r.db.Create(item).Error }
func (r *Repository) UpdateSalesTarget(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.SalesTarget{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteSalesTarget(id string) bool {
	return r.db.Delete(&model.SalesTarget{}, "id = ?", id).RowsAffected > 0
}

// ── SalesPerformance ──
func (r *Repository) GetSalesPerformances(userID string, periodType string, period string) ([]model.SalesPerformance, error) {
	q := r.db.Model(&model.SalesPerformance{})
	if userID != "" {
		q = q.Where("user_id = ?", userID)
	}
	if periodType != "" {
		q = q.Where("period_type = ?", periodType)
	}
	if period != "" {
		q = q.Where("period = ?", period)
	}
	var items []model.SalesPerformance
	err := q.Order("revenue_actual DESC").Find(&items).Error
	// Compute achievement %
	for i := range items {
		if items[i].TargetID != "" {
			var t model.SalesTarget
			if r.db.First(&t, "id = ?", items[i].TargetID).Error == nil && t.RevenueTarget > 0 {
				items[i].AchievementPct = items[i].RevenueActual / t.RevenueTarget * 100
			}
		}
	}
	return items, err
}
func (r *Repository) GetSalesPerformance(id string) (*model.SalesPerformance, error) {
	var item model.SalesPerformance
	err := r.db.First(&item, "id = ?", id).Error
	if item.TargetID != "" {
		var t model.SalesTarget
		if r.db.First(&t, "id = ?", item.TargetID).Error == nil && t.RevenueTarget > 0 {
			item.AchievementPct = item.RevenueActual / t.RevenueTarget * 100
		}
	}
	return &item, err
}
func (r *Repository) CreateSalesPerformance(item *model.SalesPerformance) error {
	return r.db.Create(item).Error
}
func (r *Repository) UpdateSalesPerformance(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.SalesPerformance{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
func (r *Repository) DeleteSalesPerformance(id string) bool {
	return r.db.Delete(&model.SalesPerformance{}, "id = ?", id).RowsAffected > 0
}

// GetSalesRanking 销售排行榜
func (r *Repository) GetSalesRanking(periodType string, period string) ([]model.SalesPerformance, error) {
	var items []model.SalesPerformance
	q := r.db.Model(&model.SalesPerformance{})
	if periodType != "" {
		q = q.Where("period_type = ?", periodType)
	}
	if period != "" {
		q = q.Where("period = ?", period)
	}
	q.Order("revenue_actual DESC").Limit(50).Find(&items)
	for i := range items {
		items[i].Rank = i + 1
	}
	return items, nil
}

// ── CustomerCare ──
func (r *Repository) GetCustomerCares(customerID, status, careType string) []model.CustomerCare {
	var items []model.CustomerCare
	q := r.db.Order("planned_date ASC")
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if careType != "" {
		q = q.Where("care_type = ?", careType)
	}
	q.Find(&items)
	return items
}

func (r *Repository) GetCustomerCare(id string) *model.CustomerCare {
	var item model.CustomerCare
	if err := r.db.First(&item, "id = ?", id).Error; err != nil {
		return nil
	}
	return &item
}

func (r *Repository) CreateCustomerCare(c *model.CustomerCare) error {
	if c.ID == "" {
		c.ID = fmt.Sprintf("care-%d", time.Now().UnixNano())
	}
	if c.CreatedAt == "" {
		c.CreatedAt = time.Now().Format(time.RFC3339)
	}
	return r.db.Create(c).Error
}

func (r *Repository) UpdateCustomerCare(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.CustomerCare{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteCustomerCare(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.CustomerCare{}).RowsAffected > 0
}

// GetUpcomingCustomerCares 即将到来的关怀（未来 N 天）
func (r *Repository) GetUpcomingCustomerCares(days int) []model.CustomerCare {
	if days <= 0 {
		days = 30
	}
	now := time.Now()
	end := now.AddDate(0, 0, days)
	var items []model.CustomerCare
	r.db.Where("status = ?", "pending").
		Where("planned_date >= ?", now.Format("2006-01-02")).
		Where("planned_date <= ?", end.Format("2006-01-02")).
		Order("planned_date ASC").
		Find(&items)
	return items
}

// ── ApprovalFlow ──
func (r *Repository) GetApprovalFlows(resourceType string, activeOnly bool) []model.ApprovalFlow {
	var items []model.ApprovalFlow
	q := r.db.Order("priority ASC, created_at DESC")
	if resourceType != "" {
		q = q.Where("resource_type = ?", resourceType)
	}
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	q.Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].NodesJSON), &items[i].Nodes)
	}
	return items
}

func (r *Repository) GetApprovalFlow(id string) *model.ApprovalFlow {
	var f model.ApprovalFlow
	if err := r.db.First(&f, "id = ?", id).Error; err != nil {
		return nil
	}
	json.Unmarshal([]byte(f.NodesJSON), &f.Nodes)
	return &f
}

func (r *Repository) GetApprovalFlowByCode(code string) *model.ApprovalFlow {
	var f model.ApprovalFlow
	if err := r.db.Where("code = ? AND is_active = ?", code, true).Order("priority ASC").First(&f).Error; err != nil {
		return nil
	}
	json.Unmarshal([]byte(f.NodesJSON), &f.Nodes)
	return &f
}

func (r *Repository) CreateApprovalFlow(f *model.ApprovalFlow) error {
	if f.ID == "" {
		f.ID = fmt.Sprintf("flow-%d", time.Now().UnixNano())
	}
	if f.CreatedAt == "" {
		f.CreatedAt = time.Now().Format(time.RFC3339)
	}
	b, _ := json.Marshal(f.Nodes)
	f.NodesJSON = string(b)
	return r.db.Create(f).Error
}

func (r *Repository) UpdateApprovalFlow(id string, updates map[string]interface{}) bool {
	if v, ok := updates["nodes"]; ok {
		b, _ := json.Marshal(v)
		updates["nodes"] = string(b)
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ApprovalFlow{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteApprovalFlow(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.ApprovalFlow{}).RowsAffected > 0
}

// ensureQuotationApprovalFlows 确保报价审批流存在（#189/#200；A6-07 毛利率<20% 需 CEO 加签）。
// 幂等：已存在的 code 不覆盖（避免冲掉管理端自定义）。
func (r *Repository) ensureQuotationApprovalFlows() {
	directorNode := model.ApprovalFlowNode{Key: "director", Name: "销售总监审批", ApproverType: "role", ApproverRole: "role-director", Mode: "any", AllowDelegate: true, Sort: 1}
	ceoNode := model.ApprovalFlowNode{Key: "ceo", Name: "CEO审批（低毛利）", ApproverType: "role", ApproverRole: "role-ceo", Mode: "any", AllowDelegate: true, Sort: 2}
	defs := []model.ApprovalFlow{
		{
			ID: "flow-quotation-default", Name: "报价审批", Code: "quotation_approve", ResourceType: "quotation",
			Description: "报价单默认审批流（销售总监任签）", Priority: 100, IsActive: true,
			Nodes: []model.ApprovalFlowNode{directorNode},
		},
		{
			ID: "flow-quotation-low-margin", Name: "报价审批（低毛利）", Code: "quotation_approve_low_margin", ResourceType: "quotation",
			Description: "毛利率<20% 需总监+CEO 两级审批（A6-07）", Condition: "profitRate < 20", Priority: 10, IsActive: true,
			Nodes: []model.ApprovalFlowNode{directorNode, ceoNode},
		},
	}
	for i := range defs {
		var count int64
		r.db.Model(&model.ApprovalFlow{}).Where("code = ?", defs[i].Code).Count(&count)
		if count == 0 {
			if err := r.CreateApprovalFlow(&defs[i]); err != nil {
				log.Printf("[Seed] quotation approval flow %s failed: %v", defs[i].Code, err)
			}
		}
	}
}

// ensureBidContractApprovalFlows 确保投标决策与合同签署审批流存在（事项#211/#293）。
// 投标决策：总监任签；预算≥200万 追加 CEO 节点（节点级条件分支）。
// 合同签署：code=contract_sign 与 schema/01_seed.sql 对齐；金额≥100万 追加 CEO 节点。
// 幂等：已存在的 code 不覆盖（避免冲掉管理端自定义）。
func (r *Repository) ensureBidContractApprovalFlows() {
	directorNode := model.ApprovalFlowNode{Key: "director", Name: "销售总监审批", ApproverType: "role", ApproverRole: "role-director", Mode: "any", AllowDelegate: true, Sort: 1}
	defs := []model.ApprovalFlow{
		{
			ID: "flow-bid-decision", Name: "投标决策审批", Code: "bid_decision", ResourceType: "bid_project",
			Description: "投标决策审批（预算≥200万追加CEO审批）", Priority: 10, IsActive: true,
			Nodes: []model.ApprovalFlowNode{
				directorNode,
				{Key: "ceo", Name: "CEO审批（大额投标）", ApproverType: "role", ApproverRole: "role-ceo", Mode: "any", AllowDelegate: true, Condition: "budget >= 2000000", Sort: 2},
			},
		},
		{
			ID: "flow-contract-sign", Name: "合同签署审批流程", Code: "contract_sign", ResourceType: "contract",
			Description: "所有合同签署必经流程；金额≥100万追加CEO审批", Priority: 10, IsActive: true,
			Nodes: []model.ApprovalFlowNode{
				directorNode,
				{Key: "ceo", Name: "CEO审批（大额合同）", ApproverType: "role", ApproverRole: "role-ceo", Mode: "any", AllowDelegate: true, Condition: "amount >= 1000000", Sort: 2},
			},
		},
	}
	for i := range defs {
		var count int64
		r.db.Model(&model.ApprovalFlow{}).Where("code = ?", defs[i].Code).Count(&count)
		if count == 0 {
			if err := r.CreateApprovalFlow(&defs[i]); err != nil {
				log.Printf("[Seed] bid/contract approval flow %s failed: %v", defs[i].Code, err)
			}
		}
	}
	r.ensureProjectApprovalFlows()
}

// ensureProjectApprovalFlows 确保项目验收、结项、变更、费用凭证审批流存在（Sprint11 任务#10）。
// 幂等：已存在的 code 不覆盖。
func (r *Repository) ensureProjectApprovalFlows() {
	defs := []model.ApprovalFlow{
		{
			ID: "flow-project-acceptance", Name: "项目验收审批", Code: "project_acceptance",
			ResourceType: "project", Description: "项目验收需 PM 提交 → 总监审批",
			IsActive: true, Priority: 100,
			Nodes: []model.ApprovalFlowNode{
				{Key: "pm", Name: "PM提交确认", ApproverType: "role", ApproverRole: "role-pm", Mode: "any", AllowDelegate: true, TimeoutHours: 48, AutoAction: "escalate", Sort: 1},
				{Key: "director", Name: "总监审批", ApproverType: "role", ApproverRole: "role-director", Mode: "any", AllowDelegate: true, TimeoutHours: 48, AutoAction: "escalate", Sort: 2},
			},
		},
		{
			ID: "flow-project-closure", Name: "项目结项审批", Code: "project_closure",
			ResourceType: "project", Description: "项目结项需 PM → 总监 → 财务审批",
			IsActive: true, Priority: 100,
			Nodes: []model.ApprovalFlowNode{
				{Key: "pm", Name: "PM提交确认", ApproverType: "role", ApproverRole: "role-pm", Mode: "any", AllowDelegate: true, TimeoutHours: 48, Sort: 1},
				{Key: "director", Name: "总监审批", ApproverType: "role", ApproverRole: "role-director", Mode: "any", AllowDelegate: true, TimeoutHours: 48, Sort: 2},
				{Key: "finance", Name: "财务审批", ApproverType: "role", ApproverRole: "role-finance", Mode: "any", AllowDelegate: true, TimeoutHours: 48, Sort: 3},
			},
		},
		{
			ID: "flow-change-request", Name: "变更审批", Code: "change_request",
			ResourceType: "project_change", Description: "项目变更审批（分级路由）",
			IsActive: true, Priority: 100,
			Nodes: []model.ApprovalFlowNode{
				{Key: "pm", Name: "PM审批（小额变更）", ApproverType: "role", ApproverRole: "role-pm", Mode: "any", AllowDelegate: true, TimeoutHours: 24, Condition: "cost < 50000", Sort: 1},
				{Key: "director", Name: "总监审批（大额变更）", ApproverType: "role", ApproverRole: "role-director", Mode: "any", AllowDelegate: true, TimeoutHours: 48, Condition: "cost >= 50000", Sort: 1},
			},
		},
		{
			ID: "flow-expense-claim", Name: "费用凭证审批", Code: "expense_claim",
			ResourceType: "expense", Description: "费用报销审批：PM → 财务",
			IsActive: true, Priority: 100,
			Nodes: []model.ApprovalFlowNode{
				{Key: "pm", Name: "PM审批", ApproverType: "role", ApproverRole: "role-pm", Mode: "any", AllowDelegate: true, TimeoutHours: 24, Sort: 1},
				{Key: "finance", Name: "财务审批", ApproverType: "role", ApproverRole: "role-finance", Mode: "any", AllowDelegate: true, TimeoutHours: 48, Sort: 2},
			},
		},
	}
	for i := range defs {
		var count int64
		r.db.Model(&model.ApprovalFlow{}).Where("code = ?", defs[i].Code).Count(&count)
		if count == 0 {
			if err := r.CreateApprovalFlow(&defs[i]); err != nil {
				log.Printf("[Seed] project approval flow %s failed: %v", defs[i].Code, err)
			}
		}
	}
}

// ── ApprovalStep ──
func (r *Repository) GetApprovalSteps(approvalID string) []model.ApprovalStep {
	var items []model.ApprovalStep
	r.db.Where("approval_id = ?", approvalID).Order("sort ASC, created_at ASC, id ASC").Find(&items)
	return items
}

func (r *Repository) CreateApprovalStep(s model.ApprovalStep) error {
	if s.ID == "" {
		s.ID = fmt.Sprintf("step-%d", time.Now().UnixNano())
	}
	if s.CreatedAt == "" {
		s.CreatedAt = time.Now().Format(time.RFC3339)
	}
	return r.db.Create(&s).Error
}

func (r *Repository) UpdateApprovalStep(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.ApprovalStep{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ClaimApprovalStep L2：CAS 抢占审批节点，仅 pending 状态可更新，并发下仅一方成功
func (r *Repository) ClaimApprovalStep(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.ApprovalStep{}).Where("id = ? AND status = ?", id, "pending").Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteApprovalSteps(approvalID string) {
	r.db.Where("approval_id = ?", approvalID).Delete(&model.ApprovalStep{})
}

// ── ApprovalDelegate ──
func (r *Repository) GetApprovalDelegates(delegatorID string, activeOnly bool) []model.ApprovalDelegate {
	var items []model.ApprovalDelegate
	q := r.db.Order("created_at DESC")
	if delegatorID != "" {
		q = q.Where("delegator_id = ?", delegatorID)
	}
	if activeOnly {
		now := time.Now().Format(time.RFC3339)
		q = q.Where("is_active = ? AND start_time <= ? AND end_time >= ?", true, now, now)
	}
	q.Find(&items)
	return items
}

// GetApprovalDelegateByID 按 ID 查询委托规则（用于属主校验）
func (r *Repository) GetApprovalDelegateByID(id string) *model.ApprovalDelegate {
	var d model.ApprovalDelegate
	if err := r.db.Where("id = ?", id).First(&d).Error; err != nil {
		return nil
	}
	return &d
}

func (r *Repository) FindActiveDelegateForUser(userID string, flowCode string) *model.ApprovalDelegate {
	var d model.ApprovalDelegate
	now := time.Now().Format(time.RFC3339)
	q := r.db.Where("delegator_id = ? AND is_active = ? AND start_time <= ? AND end_time >= ?",
		userID, true, now, now)
	if flowCode != "" {
		q = q.Where("(scope = 'all' OR flow_code = ?)", flowCode)
	} else {
		q = q.Where("scope = 'all'")
	}
	if err := q.Order("created_at DESC").First(&d).Error; err != nil {
		return nil
	}
	return &d
}

func (r *Repository) CreateApprovalDelegate(d *model.ApprovalDelegate) error {
	if d.ID == "" {
		d.ID = fmt.Sprintf("del-%d", time.Now().UnixNano())
	}
	if d.CreatedAt == "" {
		d.CreatedAt = time.Now().Format(time.RFC3339)
	}
	return r.db.Create(d).Error
}

func (r *Repository) UpdateApprovalDelegate(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ApprovalDelegate{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteApprovalDelegate(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.ApprovalDelegate{}).RowsAffected > 0
}

// ═══════════════════════════════════════════
// 阶段三/四补强：客户团队 / 分群 / CLV / 流失预警 / 行动任务 / 合作伙伴 / 商机查重
// ═══════════════════════════════════════════

// ── 客户团队（#58） ──

func (r *Repository) GetCustomerTeam(customerID string) []model.CustomerTeamMember {
	var list []model.CustomerTeamMember
	r.db.Where("customer_id = ?", customerID).Order("created_at ASC").Find(&list)
	return list
}

func (r *Repository) CreateCustomerTeamMember(m *model.CustomerTeamMember) error {
	if m.ID == "" {
		m.ID = fmt.Sprintf("ctm-%d", time.Now().UnixNano())
	}
	if m.JoinedAt == "" {
		m.JoinedAt = time.Now().Format("2006-01-02")
	}
	if m.CreatedAt == "" {
		m.CreatedAt = time.Now().Format("2006-01-02 15:04")
	}
	return r.db.Create(m).Error
}

func (r *Repository) DeleteCustomerTeamMember(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.CustomerTeamMember{}).RowsAffected > 0
}

// ── 客户分群（#82） ──

func loadSegmentJSON(s *model.CustomerSegment) {
	json.Unmarshal([]byte(s.RulesJSON), &s.Rules)
	if s.Rules == nil {
		s.Rules = []model.SegmentRule{}
	}
}

func (r *Repository) GetCustomerSegments() []model.CustomerSegment {
	var list []model.CustomerSegment
	r.db.Order("created_at DESC").Find(&list)
	for i := range list {
		loadSegmentJSON(&list[i])
	}
	return list
}

func (r *Repository) GetCustomerSegment(id string) *model.CustomerSegment {
	var s model.CustomerSegment
	if err := r.db.Where("id = ?", id).First(&s).Error; err != nil {
		return nil
	}
	loadSegmentJSON(&s)
	return &s
}

func (r *Repository) CreateCustomerSegment(s *model.CustomerSegment) error {
	if s.ID == "" {
		s.ID = fmt.Sprintf("seg-%d", time.Now().UnixNano())
	}
	s.RulesJSON = marshalToString(s.Rules)
	if s.CreatedAt == "" {
		s.CreatedAt = time.Now().Format("2006-01-02 15:04")
	}
	return r.db.Create(s).Error
}

func (r *Repository) UpdateCustomerSegment(id string, updates map[string]interface{}) bool {
	if raw, ok := updates["rules"]; ok {
		updates["rules"] = marshalToString(raw)
	}
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")
	return r.db.Model(&model.CustomerSegment{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteCustomerSegment(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.CustomerSegment{}).RowsAffected > 0
}

// EvaluateSegment 按规则求值客户集合（多条件 AND）
func (r *Repository) EvaluateSegment(rules []model.SegmentRule) []model.Customer {
	var all []model.Customer
	r.db.Find(&all)
	out := make([]model.Customer, 0)
	for _, c := range all {
		r.loadCustomerJSON(&c)
		if matchSegmentRules(&c, rules) {
			out = append(out, c)
		}
	}
	return out
}

func matchSegmentRules(c *model.Customer, rules []model.SegmentRule) bool {
	if len(rules) == 0 {
		return false
	}
	for _, rule := range rules {
		if !matchSegmentRule(c, rule) {
			return false
		}
	}
	return true
}

func matchSegmentRule(c *model.Customer, rule model.SegmentRule) bool {
	switch rule.Field {
	case "industry":
		return applyStringOp(c.Industry, rule.Op, rule.Value)
	case "tier":
		return applyStringOp(c.Tier, rule.Op, rule.Value)
	case "level":
		return applyStringOp(c.Level, rule.Op, rule.Value)
	case "lifecycle_stage":
		return applyStringOp(c.LifecycleStage, rule.Op, rule.Value)
	case "health_score":
		return applyIntOp(c.HealthScore, rule.Op, rule.Value)
	case "completeness":
		return applyIntOp(c.Completeness, rule.Op, rule.Value)
	case "tags":
		for _, t := range c.Tags {
			if strings.EqualFold(t, rule.Value) {
				return true
			}
		}
		return false
	}
	return false
}

func applyStringOp(actual, op, want string) bool {
	switch op {
	case "eq":
		return strings.EqualFold(actual, want)
	case "contains":
		return strings.Contains(strings.ToLower(actual), strings.ToLower(want))
	}
	return false
}

func applyIntOp(actual int, op, want string) bool {
	w := 0
	fmt.Sscanf(want, "%d", &w)
	switch op {
	case "eq":
		return actual == w
	case "gte":
		return actual >= w
	case "lte":
		return actual <= w
	}
	return false
}

// ── 客户价值评估 CLV（#80） ──
// CLV = 历史合同总额 + 在途商机加权额（金额×赢率） − 服务成本（按历史合同额×成本率，默认 0）

type CustomerValueBreakdown struct {
	HistContract float64 `json:"histContract"` // 历史合同总额
	Pipeline     float64 `json:"pipeline"`     // 在途商机加权额
	ServiceCost  float64 `json:"serviceCost"`  // 服务成本
	CLV          float64 `json:"clv"`
	Level        string  `json:"level"` // high/mid/low
	ContractCnt  int     `json:"contractCnt"`
	OpenOppCnt   int     `json:"openOppCnt"`
}

func (r *Repository) ComputeCustomerValue(customerID string) CustomerValueBreakdown {
	var b CustomerValueBreakdown
	var contracts []model.Contract
	r.db.Where("customer_id = ?", customerID).Find(&contracts)
	for _, ct := range contracts {
		b.HistContract += float64(ct.Amount)
	}
	b.ContractCnt = len(contracts)

	var opps []model.Opportunity
	r.db.Where("customer_id = ? AND stage NOT IN ?", customerID, []string{"closed_won", "closed_lost"}).Find(&opps)
	for _, o := range opps {
		prob := o.Probability
		if o.WinRateManual != nil {
			prob = int(*o.WinRateManual)
		} else if o.WinRateSys > 0 {
			prob = int(o.WinRateSys)
		}
		b.Pipeline += float64(o.Amount) * float64(prob) / 100.0
		b.OpenOppCnt++
	}

	const serviceCostRate = 0.0 // 服务成本率（暂无成本数据源，默认 0）
	b.ServiceCost = b.HistContract * serviceCostRate
	b.CLV = b.HistContract + b.Pipeline - b.ServiceCost
	switch {
	case b.CLV >= 5000000:
		b.Level = "high"
	case b.CLV >= 1000000:
		b.Level = "mid"
	default:
		b.Level = "low"
	}
	return b
}

// SaveCustomerValue 回写 CLV 到客户记录
func (r *Repository) SaveCustomerValue(customerID string, b CustomerValueBreakdown) {
	r.db.Model(&model.Customer{}).Where("id = ?", customerID).Updates(map[string]interface{}{
		"clv_value": b.CLV,
		"clv_level": b.Level,
	})
}

// GetCustomerValueRanking 按 CLV 降序返回客户价值排名
func (r *Repository) GetCustomerValueRanking(limit int) []model.Customer {
	var list []model.Customer
	q := r.db.Order("clv_value DESC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	q.Find(&list)
	for i := range list {
		r.loadCustomerJSON(&list[i])
	}
	return list
}

// ── 客户流失预警（#84） ──

func parseAnyDate(s string) (time.Time, bool) {
	layouts := []string{"2006-01-02 15:04", "2006-01-02", time.RFC3339}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// ComputeChurnRisk 计算客户流失风险（none/yellow/red）与触发信号
func (r *Repository) ComputeChurnRisk(c *model.Customer) (string, []string) {
	signals := []string{}

	// 信号1：超过 90 天无跟进
	lastActivity := ""
	for _, fu := range c.FollowUps {
		if fu.Date > lastActivity {
			lastActivity = fu.Date
		}
	}
	if t, ok := parseAnyDate(lastActivity); ok {
		if time.Since(t).Hours()/24 > 90 {
			signals = append(signals, "no_followup_90d")
		}
	} else if c.CreatedAt != "" {
		if t, ok := parseAnyDate(c.CreatedAt); ok && time.Since(t).Hours()/24 > 90 {
			signals = append(signals, "no_followup_90d")
		}
	}

	// 信号2：健康度 < 40
	if c.HealthScore > 0 && c.HealthScore < 40 {
		signals = append(signals, "low_health")
	}

	// 信号3：生命周期衰退/流失
	if c.LifecycleStage == "decline" {
		signals = append(signals, "lifecycle_decline")
	} else if c.LifecycleStage == "lost" {
		signals = append(signals, "lifecycle_lost")
	}

	// 信号4：最近 NPS ≤ 6
	var survey model.CustomerSatisfactionSurvey
	if err := r.db.Where("customer_id = ?", c.ID).Order("created_at DESC").First(&survey).Error; err == nil {
		if survey.NPSScore > 0 && survey.NPSScore <= 6 {
			signals = append(signals, "low_nps")
		}
	}

	// 信号5：未结工单 ≥ 3
	var openTickets int64
	r.db.Model(&model.SupportTicket{}).Where("customer_id = ? AND status IN ?", c.ID, []string{"open", "in_progress"}).Count(&openTickets)
	if openTickets >= 3 {
		signals = append(signals, "open_tickets")
	}

	level := "none"
	if len(signals) >= 3 {
		level = "red"
	} else if len(signals) == 2 {
		level = "yellow"
	}
	for _, s := range signals {
		if s == "lifecycle_lost" {
			level = "red"
		}
	}
	return level, signals
}

func (r *Repository) SaveCustomerChurn(customerID, oldLevel, level string, signals []string) bool {
	result := r.db.Model(&model.Customer{}).
		Where("id = ? AND churn_risk = ?", customerID, oldLevel).
		Updates(map[string]interface{}{
			"churn_risk":    level,
			"churn_signals": marshalToString(signals),
		})
	return result.RowsAffected > 0
}

// CustomerChurnChange 流失风险变化记录（定时任务通知用）
type CustomerChurnChange struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	OwnerID  string   `json:"ownerId"`
	OldLevel string   `json:"oldLevel"`
	NewLevel string   `json:"newLevel"`
	Signals  []string `json:"signals"`
}

// RefreshAllCustomerChurn 全量重算流失风险并回写，返回风险级别发生变化的客户
func (r *Repository) RefreshAllCustomerChurn() []CustomerChurnChange {
	changes := []CustomerChurnChange{}
	customers := r.GetAllCustomersRaw()
	if len(customers) == 0 {
		return changes
	}
	// 批量加载关系数据，避免 N+1 查询
	r.loadCustomerJSONBatch(customers)
	// 批量加载 NPS 和工单数据
	customerIDs := make([]string, len(customers))
	for i := range customers {
		customerIDs[i] = customers[i].ID
	}
	npsMap := r.batchGetLatestNPS(customerIDs)
	ticketMap := r.batchGetOpenTicketCounts(customerIDs)
	// 计算流失风险
	for i := range customers {
		c := &customers[i]
		level, signals := r.computeChurnRiskWithData(c, npsMap[c.ID], ticketMap[c.ID])
		if level != c.ChurnRisk {
			if r.SaveCustomerChurn(c.ID, c.ChurnRisk, level, signals) {
				changes = append(changes, CustomerChurnChange{
					ID: c.ID, Name: c.Name, OwnerID: c.OwnerID,
					OldLevel: c.ChurnRisk, NewLevel: level, Signals: signals,
				})
			}
		}
	}
	return changes
}

// batchGetLatestNPS 批量获取每个客户最新的 NPS 评分
func (r *Repository) batchGetLatestNPS(customerIDs []string) map[string]int {
	if len(customerIDs) == 0 {
		return map[string]int{}
	}
	type result struct {
		CustomerID string
		NPSScore   int
	}
	var results []result
	r.db.Model(&model.CustomerSatisfactionSurvey{}).
		Select("DISTINCT ON (customer_id) customer_id, nps_score").
		Where("customer_id IN ?", customerIDs).
		Order("customer_id, created_at DESC").
		Scan(&results)
	npsMap := make(map[string]int, len(results))
	for _, r := range results {
		npsMap[r.CustomerID] = r.NPSScore
	}
	return npsMap
}

// batchGetOpenTicketCounts 批量获取每个客户的未结工单数
func (r *Repository) batchGetOpenTicketCounts(customerIDs []string) map[string]int64 {
	if len(customerIDs) == 0 {
		return map[string]int64{}
	}
	type result struct {
		CustomerID string
		Count      int64
	}
	var results []result
	r.db.Model(&model.SupportTicket{}).
		Select("customer_id, COUNT(*) as count").
		Where("customer_id IN ? AND status IN ?", customerIDs, []string{"open", "in_progress"}).
		Group("customer_id").
		Scan(&results)
	ticketMap := make(map[string]int64, len(results))
	for _, r := range results {
		ticketMap[r.CustomerID] = r.Count
	}
	return ticketMap
}

// computeChurnRiskWithData 使用预加载数据计算流失风险
func (r *Repository) computeChurnRiskWithData(c *model.Customer, npsScore int, openTickets int64) (string, []string) {
	signals := []string{}

	// 信号1：超过 90 天无跟进
	lastActivity := ""
	for _, fu := range c.FollowUps {
		if fu.Date > lastActivity {
			lastActivity = fu.Date
		}
	}
	if t, ok := parseAnyDate(lastActivity); ok {
		if time.Since(t).Hours()/24 > 90 {
			signals = append(signals, "no_followup_90d")
		}
	} else if c.CreatedAt != "" {
		if t, ok := parseAnyDate(c.CreatedAt); ok && time.Since(t).Hours()/24 > 90 {
			signals = append(signals, "no_followup_90d")
		}
	}

	// 信号2：健康度 < 40
	if c.HealthScore > 0 && c.HealthScore < 40 {
		signals = append(signals, "low_health")
	}

	// 信号3：生命周期衰退/流失
	if c.LifecycleStage == "decline" {
		signals = append(signals, "lifecycle_decline")
	} else if c.LifecycleStage == "lost" {
		signals = append(signals, "lifecycle_lost")
	}

	// 信号4：最近 NPS ≤ 6
	if npsScore > 0 && npsScore <= 6 {
		signals = append(signals, "low_nps")
	}

	// 信号5：未结工单 ≥ 3
	if openTickets >= 3 {
		signals = append(signals, "open_tickets")
	}

	level := "none"
	if len(signals) >= 3 {
		level = "red"
	} else if len(signals) == 2 {
		level = "yellow"
	}
	for _, s := range signals {
		if s == "lifecycle_lost" {
			level = "red"
		}
	}
	return level, signals
}

// ── 行动任务（#111） ──

func (r *Repository) GetActionTasks(opportunityID, customerID, assigneeID, status string) []model.ActionTask {
	var list []model.ActionTask
	q := r.db.Model(&model.ActionTask{})
	if opportunityID != "" {
		q = q.Where("opportunity_id = ?", opportunityID)
	}
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	if assigneeID != "" {
		q = q.Where("assignee_id = ?", assigneeID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Order("created_at DESC").Find(&list)
	return list
}

func (r *Repository) CreateActionTask(t *model.ActionTask) error {
	if t.ID == "" {
		t.ID = fmt.Sprintf("task-%d", time.Now().UnixNano())
	}
	if t.Status == "" {
		t.Status = "open"
	}
	if t.Source == "" {
		t.Source = "manual"
	}
	if t.CreatedAt == "" {
		t.CreatedAt = time.Now().Format("2006-01-02 15:04")
	}
	return r.db.Create(t).Error
}

func (r *Repository) UpdateActionTask(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")
	return r.db.Model(&model.ActionTask{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteActionTask(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.ActionTask{}).RowsAffected > 0
}

// ── 合作伙伴（#119） ──

func (r *Repository) GetPartners(status string) []model.Partner {
	var list []model.Partner
	q := r.db.Model(&model.Partner{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Order("created_at DESC").Find(&list)
	return list
}

func (r *Repository) GetPartner(id string) *model.Partner {
	var p model.Partner
	if err := r.db.Where("id = ?", id).First(&p).Error; err != nil {
		return nil
	}
	return &p
}

func (r *Repository) CreatePartner(p *model.Partner) error {
	if p.ID == "" {
		p.ID = fmt.Sprintf("partner-%d", time.Now().UnixNano())
	}
	if p.Status == "" {
		p.Status = "active"
	}
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format("2006-01-02 15:04")
	}
	return r.db.Create(p).Error
}

func (r *Repository) UpdatePartner(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")
	return r.db.Model(&model.Partner{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeletePartner(id string) bool {
	return r.db.Where("id = ?", id).Delete(&model.Partner{}).RowsAffected > 0
}

func (r *Repository) GetPartnerCommissions(partnerID string) []model.PartnerCommission {
	var list []model.PartnerCommission
	q := r.db.Model(&model.PartnerCommission{})
	if partnerID != "" {
		q = q.Where("partner_id = ?", partnerID)
	}
	q.Order("created_at DESC").Find(&list)
	return list
}

func (r *Repository) CreatePartnerCommission(c model.PartnerCommission) error {
	if c.ID == "" {
		c.ID = fmt.Sprintf("comm-%d", time.Now().UnixNano())
	}
	if c.Status == "" {
		c.Status = "pending"
	}
	if c.CreatedAt == "" {
		c.CreatedAt = time.Now().Format("2006-01-02 15:04")
	}
	return r.db.Create(&c).Error
}

func (r *Repository) UpdatePartnerCommission(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")
	return r.db.Model(&model.PartnerCommission{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// SweepOpenOpportunities 返回所有未关闭商机（定时任务专用，不带数据范围）
func (r *Repository) SweepOpenOpportunities() []model.Opportunity {
	var list []model.Opportunity
	r.db.Where("stage NOT IN ?", []string{"closed_won", "closed_lost"}).Find(&list)
	return list
}

// GetAllCustomersRaw 返回全部客户（定时任务专用）
func (r *Repository) GetAllCustomersRaw() []model.Customer {
	var list []model.Customer
	r.db.Find(&list)
	return list
}

// ── 商机查重（#94） ──

// CheckOpportunityDuplicate 同客户下名称精确/包含匹配的未关闭商机
func (r *Repository) CheckOpportunityDuplicate(customerID, name string) []model.Opportunity {
	var list []model.Opportunity
	q := r.db.Where("stage NOT IN ?", []string{"closed_won", "closed_lost"})
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	if name != "" {
		q = q.Where("name = ? OR name LIKE ?", name, "%"+name+"%")
	}
	q.Order("created_at DESC").Limit(10).Find(&list)
	return list
}

// ── Sprint9：投标评分系统（#57） ──

func (r *Repository) GetBidScoringCriteria(bidID string) []model.BidScoringCriteria {
	var list []model.BidScoringCriteria
	r.db.Where("bid_id = ?", bidID).Order("created_at ASC").Find(&list)
	return list
}

func (r *Repository) CreateBidScoringCriteria(criteria *model.BidScoringCriteria) {
	if criteria.ID == "" {
		criteria.ID = fmt.Sprintf("crit-%d", time.Now().UnixNano())
	}
	if criteria.CreatedAt == "" {
		criteria.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(criteria)
}

func (r *Repository) GetBidScores(bidID string) []model.BidScore {
	var list []model.BidScore
	r.db.Where("bid_id = ?", bidID).Order("created_at ASC").Find(&list)
	return list
}

func (r *Repository) CreateBidScore(score *model.BidScore) {
	if score.ID == "" {
		score.ID = fmt.Sprintf("score-%d", time.Now().UnixNano())
	}
	if score.CreatedAt == "" {
		score.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(score)
}

func (r *Repository) GetBidScoreByCriteriaAndEvaluator(bidID, criteriaID, evaluatorID string) *model.BidScore {
	var score model.BidScore
	if err := r.db.Where("bid_id = ? AND criteria_id = ? AND evaluator_id = ?", bidID, criteriaID, evaluatorID).First(&score).Error; err != nil {
		return nil
	}
	return &score
}

func (r *Repository) UpdateBidScore(score *model.BidScore) {
	r.db.Save(score)
}

// --- Sprint12 AI Agent1 helpers ---

// AggregateMonthlyProjectData 聚合项目月度数据，供月报自动生成使用
func (r *Repository) AggregateMonthlyProjectData(projectID, yearMonth string) map[string]interface{} {
	data := map[string]interface{}{
		"tasksCompleted": 0, "newRisks": 0, "milestonesReached": 0, "budgetRate": 0.0,
		"totalTasks": 0, "newIssues": 0, "changesCount": 0,
	}
	// 任务统计
	var completed int64
	r.db.Model(&model.ProjectTask{}).Where("project_id = ? AND status IN ? AND updated_at LIKE ?", projectID, []string{"completed", "done"}, yearMonth+"%").Count(&completed)
	data["tasksCompleted"] = int(completed)
	var total int64
	r.db.Model(&model.ProjectTask{}).Where("project_id = ?", projectID).Count(&total)
	data["totalTasks"] = int(total)
	// 风险统计
	var newRisks int64
	r.db.Model(&model.ProjectRisk{}).Where("project_id = ? AND created_at LIKE ?", projectID, yearMonth+"%").Count(&newRisks)
	data["newRisks"] = int(newRisks)
	// 里程碑
	var milestones int64
	r.db.Model(&model.ProjectMilestone{}).Where("project_id = ? AND actual_date LIKE ?", projectID, yearMonth+"%").Count(&milestones)
	data["milestonesReached"] = int(milestones)
	// 预算消耗
	var project model.Project
	if r.db.First(&project, "id = ?", projectID).Error == nil && project.BudgetAmount > 0 {
		data["budgetRate"] = project.ActualCost / project.BudgetAmount * 100
	}
	return data
}

// HasMonthlyReportForMonth 检查项目某月是否已有月报（按 week_start 前缀匹配）
func (r *Repository) HasMonthlyReportForMonth(projectID, yearMonth string) bool {
	var count int64
	r.db.Model(&model.MonthlyReport{}).Where("project_id = ? AND report_period = ?", projectID, yearMonth).Count(&count)
	return count > 0
}

// AggregateProjectRiskData 聚合项目风险数据，供 AI 风险预测使用
func (r *Repository) AggregateProjectRiskData(projectID string) map[string]interface{} {
	data := map[string]interface{}{
		"openRisks": 0, "highRisks": 0, "recentRiskChanges": 0, "spi": 0.0, "cpi": 0.0, "overdueMilestones": 0,
	}
	var openRisks int64
	r.db.Model(&model.ProjectRisk{}).Where("project_id = ? AND status IN ?", projectID, []string{"identified", "open", "active"}).Count(&openRisks)
	data["openRisks"] = int(openRisks)
	var highRisks int64
	r.db.Model(&model.ProjectRisk{}).Where("project_id = ? AND risk_level IN ? AND status IN ?", projectID, []string{"high", "critical"}, []string{"identified", "open", "active"}).Count(&highRisks)
	data["highRisks"] = int(highRisks)
	// SPI/CPI from EVM 计算
	evm, err := r.GetEVM(projectID)
	if err == nil {
		if spi, ok := evm["SPI"]; ok && spi > 0 {
			data["spi"] = spi
		}
		if cpi, ok := evm["CPI"]; ok && cpi > 0 {
			data["cpi"] = cpi
		}
	}
	return data
}

// HasDailyRiskPrediction 检查项目当天是否已有 AI 风险预测记录（幂等控制）
func (r *Repository) HasDailyRiskPrediction(projectID, date string) bool {
	var count int64
	r.db.Model(&model.AITask{}).Where("task_type = ? AND resource_id = ? AND created_at LIKE ?", "risk_predict", projectID, date+"%").Count(&count)
	return count > 0
}

// --- Sprint12 AI Agent3 helpers ---

// GetAccountsReceivableByID 按 ID 获取单条应收记录（Sprint12 AI 坏账预测用）
func (r *Repository) GetAccountsReceivableByID(id string) (model.AccountsReceivable, bool) {
	var ar model.AccountsReceivable
	if err := r.db.First(&ar, "id = ?", id).Error; err != nil {
		return ar, false
	}
	return ar, true
}

// --- Sprint12 AI Agent2 helpers ---

// SupportTeamMember 客服团队成员信息（从人员简历库获取技能标签）
type SupportTeamMember struct {
	UserID   string `json:"userId" gorm:"column:user_id"`
	UserName string `json:"userName" gorm:"column:user_name"`
	Skills   string `json:"skills" gorm:"column:skills"`
	Status   string `json:"status" gorm:"column:status"`
}

// GetSupportTeamMembers 获取可用的客服团队成员（#22：personnel_profiles 已删除，
// 改从在职 CSM/OPS 用户取；技能矩阵已删除，Skills 降级为空数组）
func (r *Repository) GetSupportTeamMembers() []SupportTeamMember {
	var members []SupportTeamMember
	r.db.Table("users").
		Select("id as user_id, name as user_name, '[]' as skills, 'available' as status").
		Where("role_id IN ? AND status = 1", []string{"role-csm", "role-ops"}).
		Scan(&members)
	return members
}

// GetProjectPendingTasks 获取项目未完成任务（按优先级降序、创建时间升序排列）
func (r *Repository) GetProjectPendingTasks(projectID string) []model.ProjectTask {
	var tasks []model.ProjectTask
	r.db.Where("project_id = ? AND status NOT IN ?", projectID, []string{"completed", "done", "cancelled"}).
		Order("priority DESC, created_at ASC").
		Find(&tasks)
	for i := range tasks {
		json.Unmarshal([]byte(tasks[i].TagsJSON), &tasks[i].Tags)
	}
	return tasks
}

// ProjectMemberInfo 项目成员扩展信息（含技能与当前负载）
type ProjectMemberInfo struct {
	UserID      string `json:"userId" gorm:"column:user_id"`
	UserName    string `json:"userName" gorm:"column:user_name"`
	Skills      string `json:"skills" gorm:"column:skills"`
	CurrentLoad int    `json:"currentLoad" gorm:"column:current_load"`
}

// GetProjectMembersWithSkills 获取项目成员及其当前负载
// （#22：personnel_profiles/tasks 已不存在，技能降级为空、负载从 project_tasks 统计）
func (r *Repository) GetProjectMembersWithSkills(projectID string) []ProjectMemberInfo {
	var members []ProjectMemberInfo
	r.db.Table("project_members pm").
		Select("pm.user_id, COALESCE(u.name, pm.user_id) as user_name, '[]' as skills, COALESCE(t.load_count, 0) as current_load").
		Joins("LEFT JOIN users u ON u.id = pm.user_id").
		Joins("LEFT JOIN (SELECT assignee_id, COUNT(*) as load_count FROM project_tasks WHERE status NOT IN ('completed','done','cancelled') GROUP BY assignee_id) t ON t.assignee_id = pm.user_id").
		Where("pm.project_id = ? AND pm.status = ?", projectID, "active").
		Scan(&members)
	return members
}

// SearchKnowledgeArticles 按关键词搜索知识库文章（标题或内容模糊匹配，仅返回已发布文章）
func (r *Repository) SearchKnowledgeArticles(query string, limit int) []model.KnowledgeBaseArticle {
	var articles []model.KnowledgeBaseArticle
	keywords := strings.Split(query, " ")
	conditions := ""
	args := make([]interface{}, 0)
	for _, kw := range keywords {
		kw = strings.TrimSpace(kw)
		if kw == "" {
			continue
		}
		if conditions != "" {
			conditions += " OR "
		}
		conditions += "(title ILIKE ? OR content ILIKE ?)"
		args = append(args, "%"+kw+"%", "%"+kw+"%")
	}
	if conditions == "" {
		conditions = "1=0"
	}
	r.db.Where("status = ?", "published").
		Where(conditions, args...).
		Order("view_count DESC").
		Limit(limit).
		Find(&articles)
	for i := range articles {
		json.Unmarshal([]byte(articles[i].TagsJSON), &articles[i].Tags)
	}
	return articles
}
