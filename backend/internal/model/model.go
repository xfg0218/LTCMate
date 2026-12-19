package model

import (
	"encoding/json"
	"time"
)

// ── RBAC Models ────────────────────────────

// User represents a system user
type User struct {
	ID                 string     `json:"id" gorm:"primaryKey;size:64"`
	Username           string     `json:"username" gorm:"uniqueIndex;size:64;not null"`
	Password           string     `json:"-" gorm:"size:256;not null"`
	Name               string     `json:"name" gorm:"size:128;not null"`
	Email              string     `json:"email,omitempty" gorm:"size:256"`
	Phone              string     `json:"phone,omitempty" gorm:"size:32"`
	RoleID             string     `json:"roleId" gorm:"size:64"`
	RoleName           string     `json:"roleName,omitempty" gorm:"size:128"`
	DeptID             string     `json:"deptId,omitempty" gorm:"size:64;index"`
	Status             int        `json:"status" gorm:"default:1;not null"`
	IsAdmin            bool       `json:"isAdmin" gorm:"default:false"`
	TotpSecret         string     `json:"-" gorm:"size:200"`                       // TOTP 密钥（敏感，不出网）
	TotpEnabled        bool       `json:"totpEnabled" gorm:"default:false"`        // TOTP 双因子已启用
	MustChangePassword bool       `json:"mustChangePassword" gorm:"default:false"` // 下次登录强制改密
	TokenVersion       int        `json:"-" gorm:"default:0"`                      // Token 版本号，登出/改密时递增以吊销旧 token
	LoginFailCount     int        `json:"-" gorm:"default:0"`                      // 连续登录失败次数
	LockedUntil        *time.Time `json:"-"`                                       // 登录锁定截止时间
	Roles              []Role     `json:"roles,omitempty" gorm:"-"`                // 全部角色（主角色在首位），非持久化
	Level              int        `json:"level,omitempty" gorm:"-"`                // 多角色取最高层级（L1 最小），非持久化
	CreatedAt          time.Time  `json:"createdAt" gorm:"autoCreateTime"`
	UpdatedAt          time.Time  `json:"updatedAt" gorm:"autoUpdateTime"`
}

func (User) TableName() string { return "users" }

// 角色层级（L1 最高，数值越小层级越高）
const (
	RoleLevelSuperAdmin = 1 // L1 超级管理层
	RoleLevelExecutive  = 2 // L2 决策层
	RoleLevelManager    = 3 // L3 管理层
	RoleLevelSpecialist = 4 // L4 专业层
	RoleLevelOperator   = 5 // L5 执行层
)

// 角色数据范围（元数据，行级过滤待数据权限层实现后生效）
const (
	DataScopeSelf    = "SELF"     // 仅本人
	DataScopeDept    = "DEPT"     // 部门
	DataScopeAllRead = "ALL_READ" // 全公司只读
	DataScopeAll     = "ALL"      // 全公司
	DataScopeDomain  = "DOMAIN"   // 业务域（财务/项目等）
)

// LoginRequest represents login credentials
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	TotpCode string `json:"totpCode"` // TOTP 双因子验证码（已绑定用户必填）
}

// LoginResponse represents login result
type LoginResponse struct {
	Token         string   `json:"token"`
	RefreshToken  string   `json:"refreshToken,omitempty"`
	MustSetupTotp bool     `json:"mustSetupTotp,omitempty"` // 所属角色强制 TOTP 但尚未绑定
	User          User     `json:"user"`
	Menus         []Menu   `json:"menus"`
	Perms         []string `json:"perms"`
}

// Menu represents a system menu item
type Menu struct {
	ID       string `json:"id" gorm:"primaryKey;size:64"`
	Name     string `json:"name" gorm:"size:128;not null"`
	Path     string `json:"path" gorm:"size:256"`
	Icon     string `json:"icon" gorm:"size:16"`
	ParentID string `json:"parentId,omitempty" gorm:"column:parent_id;size:64;index"`
	Sort     int    `json:"sort" gorm:"default:0"`
	Type     string `json:"type" gorm:"size:32;default:menu"`
	PermKey  string `json:"permKey,omitempty" gorm:"size:64;index"`
	Visible  bool   `json:"visible" gorm:"default:true"`
	Children []Menu `json:"children,omitempty" gorm:"-"`
}

func (Menu) TableName() string { return "menus" }

// Role represents a user role
type Role struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Name        string    `json:"name" gorm:"size:128;not null"`
	Code        string    `json:"code" gorm:"uniqueIndex;size:64;not null"`
	Description string    `json:"description" gorm:"size:512"`
	Status      int       `json:"status" gorm:"default:1;not null"`
	Level       int       `json:"level" gorm:"default:0"`                // 层级 L1-L5（1 最高），0=未设置
	DataScope   string    `json:"dataScope" gorm:"size:20;default:SELF"` // SELF/DEPT/ALL_READ/ALL/DOMAIN
	MenuIDs     []string  `json:"menuIds" gorm:"-"`
	MenuIDsJSON string    `json:"-" gorm:"column:menu_ids;type:text"`
	CreatedAt   time.Time `json:"createdAt" gorm:"autoCreateTime"`
}

func (Role) TableName() string { return "roles" }

// UserRole 用户-角色多对多（1 主角色 + N 附加角色）
type UserRole struct {
	UserID    string     `json:"userId" gorm:"primaryKey;size:64"`
	RoleID    string     `json:"roleId" gorm:"primaryKey;size:64;index"`
	IsPrimary bool       `json:"isPrimary" gorm:"default:false"`
	GrantedBy string     `json:"grantedBy,omitempty" gorm:"size:64"`
	GrantedAt time.Time  `json:"grantedAt" gorm:"autoCreateTime"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"` // 临时授权到期时间，nil=永久
}

func (UserRole) TableName() string { return "user_roles" }

// Active 判断授权是否在有效期内
func (ur UserRole) Active(now time.Time) bool {
	return ur.ExpiresAt == nil || ur.ExpiresAt.After(now)
}

// Department 部门（组织架构，DEPT 数据范围的过滤依据，设计文档 §4.3）
type Department struct {
	ID        string    `json:"id" gorm:"primaryKey;size:64"`
	Name      string    `json:"name" gorm:"size:100;not null"`
	ParentID  string    `json:"parentId,omitempty" gorm:"size:64;index"`
	ManagerID string    `json:"managerId,omitempty" gorm:"size:64"`
	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime"`
}

func (Department) TableName() string { return "departments" }

// RoleDataDomain 角色业务域（data_scope=DOMAIN 时生效）
type RoleDataDomain struct {
	RoleID string `json:"roleId" gorm:"primaryKey;size:64"`
	Domain string `json:"domain" gorm:"primaryKey;size:50"` // finance/project 等
}

func (RoleDataDomain) TableName() string { return "role_data_domains" }

// Permission 独立权限点（脱离菜单，设计文档 §4.2 Layer 1）
type Permission struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Code        string    `json:"code" gorm:"uniqueIndex;size:100;not null"`
	Name        string    `json:"name" gorm:"size:100;not null"`
	Module      string    `json:"module" gorm:"size:50;not null;index"`
	Action      string    `json:"action" gorm:"size:20;not null"`
	Description string    `json:"description,omitempty" gorm:"size:512"`
	CreatedAt   time.Time `json:"createdAt" gorm:"autoCreateTime"`
}

func (Permission) TableName() string { return "permissions" }

// RolePermission 角色-权限点多对多
type RolePermission struct {
	RoleID       string `json:"roleId" gorm:"primaryKey;size:64"`
	PermissionID string `json:"permissionId" gorm:"primaryKey;size:64;index"`
}

func (RolePermission) TableName() string { return "role_permissions" }

// 字段权限策略取值（设计文档 §4.4 Layer 3）
const (
	FieldPolicyVisible = "VISIBLE" // 明文可见
	FieldPolicyMasked  = "MASKED"  // 按 mask_rule 脱敏
	FieldPolicyHidden  = "HIDDEN"  // 隐藏（响应置空）
)

// FieldPolicy 字段权限策略：模块+字段×角色 的可见性与脱敏规则（设计文档 §4.4）
type FieldPolicy struct {
	ID        string    `json:"id" gorm:"primaryKey;size:64"`
	Module    string    `json:"module" gorm:"size:50;not null;uniqueIndex:uni_field_policies_target"`
	FieldName string    `json:"fieldName" gorm:"size:100;not null;uniqueIndex:uni_field_policies_target"`
	RoleID    string    `json:"roleId" gorm:"size:64;not null;uniqueIndex:uni_field_policies_target"`
	Policy    string    `json:"policy" gorm:"size:20;not null"`    // VISIBLE / MASKED / HIDDEN
	MaskRule  string    `json:"maskRule,omitempty" gorm:"size:50"` // phone/email/amount/bank_card/text
	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime"`
}

func (FieldPolicy) TableName() string { return "field_policies" }

// ── Business Models ────────────────────────

// Lead represents a sales lead (线索) before qualification
type Lead struct {
	ID                    string            `json:"id" gorm:"primaryKey;size:64"`
	CompanyName           string            `json:"companyName" gorm:"size:256;not null;index"`
	ContactName           string            `json:"contactName" gorm:"size:128;not null"`
	Phone                 string            `json:"phone" gorm:"size:32;not null;index"`
	Email                 string            `json:"email,omitempty" gorm:"size:256"`
	SourcePrimary         string            `json:"sourcePrimary" gorm:"size:32;index"`        // 一级来源: market/sales/partner/customer
	SourceSecondary       string            `json:"sourceSecondary" gorm:"size:32"`            // 二级来源: ad/exhibition/outbound/referral
	SourceActivity        string            `json:"sourceActivity" gorm:"size:256"`            // 具体活动/渠道
	ReferrerType          string            `json:"referrerType,omitempty" gorm:"size:16"`     // 介绍人类型（#8）: customer/partner/user
	ReferrerID            string            `json:"referrerId,omitempty" gorm:"size:64;index"` // 介绍人ID（#8）
	ReferrerName          string            `json:"referrerName,omitempty" gorm:"size:128"`    // 介绍人名称（#8）
	UTMSource             string            `json:"utmSource,omitempty" gorm:"size:128"`
	UTMMedium             string            `json:"utmMedium,omitempty" gorm:"size:128"`
	UTMCampaign           string            `json:"utmCampaign,omitempty" gorm:"size:128"`
	Industry              string            `json:"industry,omitempty" gorm:"size:128"`
	Scale                 string            `json:"scale,omitempty" gorm:"size:32"`
	Region                string            `json:"region,omitempty" gorm:"size:64"`
	Demand                string            `json:"demand,omitempty" gorm:"size:1024"`
	Status                string            `json:"status" gorm:"size:32;index;default:new"` // new/assigned/following/converted/closed
	Score                 int               `json:"score" gorm:"default:0"`
	Grade                 string            `json:"grade" gorm:"size:16"` // hot/warm/cold (热/温/冷)
	Owner                 string            `json:"owner,omitempty" gorm:"size:128"`
	OwnerID               string            `json:"ownerId,omitempty" gorm:"size:64;index"`
	NextFollowUp          string            `json:"nextFollowUp,omitempty" gorm:"size:32"` // next follow-up date
	CloseReason           string            `json:"closeReason,omitempty" gorm:"size:256"`
	ConvertedCustID       string            `json:"convertedCustId,omitempty" gorm:"size:64"` // converted customer id
	ConvertedOppID        string            `json:"convertedOppId,omitempty" gorm:"size:64"`  // converted opportunity id
	ConvertedAt           string            `json:"convertedAt,omitempty" gorm:"size:32"`
	PooledAt              string            `json:"pooledAt,omitempty" gorm:"size:32"`                     // 进入公海时间
	ClaimedAt             string            `json:"claimedAt,omitempty" gorm:"size:32"`                    // 领取时间
	ClaimsCount           int               `json:"claimedCount" gorm:"column:claims_count;default:0"`     // 被领取次数（P2：拼写修正，原 claimes_count）
	Validated             bool              `json:"validated" gorm:"default:false"`                        // 已验证
	VerifyMethod          string            `json:"verifyMethod,omitempty" gorm:"size:16"`                 // phone/sms/email 验证方式
	VerifiedAt            string            `json:"verifiedAt,omitempty" gorm:"size:32"`                   // 验证时间
	CleaningStatus        string            `json:"cleaningStatus,omitempty" gorm:"size:32;default:clean"` // clean/needs_cleaning/invalid_phone/wrong_industry/no_demand/duplicate
	CleaningNotes         string            `json:"cleaningNotes,omitempty" gorm:"size:512"`               // 清洗备注
	AutoCompleted         bool              `json:"autoCompleted" gorm:"default:false"`                    // 是否自动补全
	CompletedFields       []string          `json:"completedFields" gorm:"-"`                              // 已补全字段列表
	CompletedJSON         string            `json:"-" gorm:"column:completed_fields;type:jsonb;default:'[]'"`
	AssignedAt            string            `json:"assignedAt,omitempty" gorm:"size:32"`      // 分配时间
	AssignedAtTime        string            `json:"assignedAtTime,omitempty" gorm:"size:32"`  // 精确分配时间（#30 响应时效基准）
	ResponseRemindedLevel int               `json:"responseRemindedLevel" gorm:"default:0"`   // 已提醒档位 0/5/15/30（#30 幂等）
	FirstResponseAt       string            `json:"firstResponseAt,omitempty" gorm:"size:32"` // 首次响应时间
	ResponseMinutes       int               `json:"responseMinutes" gorm:"default:0"`         // 响应时长(分钟)
	MQLStatus             string            `json:"mqlStatus,omitempty" gorm:"size:16"`       // mql（MQL判定 #40）
	MQLAt                 string            `json:"mqlAt,omitempty" gorm:"size:32"`           // MQL 判定时间
	SQLStatus             string            `json:"sqlStatus,omitempty" gorm:"size:16"`       // sql（BANT判定 #41）
	SQLAt                 string            `json:"sqlAt,omitempty" gorm:"size:32"`           // SQL 判定时间
	Bant                  map[string]string `json:"bant,omitempty" gorm:"-"`                  // budget/authority/need/timeline
	BantJSON              string            `json:"-" gorm:"column:bant;type:jsonb;default:'{}'"`
	LastInteractionAt     string            `json:"lastInteractionAt,omitempty" gorm:"size:32"` // 最近互动时间（回收/衰减基准）
	AIScore               int               `json:"aiScore,omitempty"`                          // AI 评分（增量6 AI-L3）
	AIScoreReason         string            `json:"aiScoreReason,omitempty" gorm:"type:text"`   // AI 评分理由
	AIScoredAt            string            `json:"aiScoredAt,omitempty" gorm:"size:32"`        // AI 评分时间
	DecayLevel            int               `json:"decayLevel" gorm:"default:0"`                // 已衰减档位 0/1/2/3（#48 三级衰减幂等）
	IsCold                bool              `json:"isCold" gorm:"default:false"`                // 冷池标记（#48）
	ColdAt                string            `json:"coldAt,omitempty" gorm:"size:32"`            // 进入冷池时间
	Tags                  []string          `json:"tags" gorm:"-"`
	TagsJSON              string            `json:"-" gorm:"column:tags;type:jsonb;default:'[]'"`
	FollowUps             []LeadFollowUp    `json:"followUps" gorm:"-"`
	FollowUpsJSON         string            `json:"-" gorm:"column:follow_ups;type:jsonb;default:'[]'"`
	CreatedAt             string            `json:"createdAt" gorm:"size:32"`
	UpdatedAt             string            `json:"updatedAt" gorm:"size:32"`
}

func (Lead) TableName() string { return "leads" }

// LeadFollowUp represents a lead follow-up record
type LeadFollowUp struct {
	ID       string `json:"id"`
	Date     string `json:"date"`
	Type     string `json:"type"` // call/email/wechat/visit/message
	Content  string `json:"content"`
	Feedback string `json:"feedback,omitempty"` // 客户反馈
	NextStep string `json:"nextStep,omitempty"` // 下一步
}

// LeadStage defines a lead status stage in the state machine
type LeadStage struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Color string `json:"color"`
	Sort  int    `json:"sort"`
}

// GetLeadStages returns the lead status stages
func GetLeadStages() []LeadStage {
	return []LeadStage{
		{Key: "new", Label: "新建", Color: "#8b5cf6", Sort: 1},
		{Key: "assigned", Label: "已分配", Color: "#3b82f6", Sort: 2},
		{Key: "following", Label: "跟进中", Color: "#06b6d4", Sort: 3},
		{Key: "converted", Label: "已转化", Color: "#10b981", Sort: 4},
		{Key: "closed", Label: "已关闭", Color: "#ef4444", Sort: 5},
	}
}

// LeadSource defines the two-level source classification
type LeadSourceCategory struct {
	Key      string             `json:"key"`
	Label    string             `json:"label"`
	Children []LeadSourceOption `json:"children"`
}

// LeadSourceOption is a second-level source option
type LeadSourceOption struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// GetLeadSources returns the lead source classification tree
func GetLeadSources() []LeadSourceCategory {
	return []LeadSourceCategory{
		{
			Key: "market", Label: "市场活动",
			Children: []LeadSourceOption{
				{Key: "ad", Label: "线上广告"},
				{Key: "content", Label: "内容营销"},
				{Key: "seo_sem", Label: "SEO/SEM"},
				{Key: "webinar", Label: "线上研讨会"},
				{Key: "exhibition", Label: "线下展会"},
				{Key: "salon", Label: "线下沙龙"},
				{Key: "social", Label: "社交媒体"},
				{Key: "edm", Label: "邮件营销"},
			},
		},
		{
			Key: "sales", Label: "销售自拓",
			Children: []LeadSourceOption{
				{Key: "outbound", Label: "电话外呼"},
				{Key: "visit", Label: "陌生拜访"},
				{Key: "network", Label: "人脉介绍"},
				{Key: "bid", Label: "招投标网站"},
			},
		},
		{
			Key: "partner", Label: "合作伙伴",
			Children: []LeadSourceOption{
				{Key: "partner_ref", Label: "合作伙伴推荐"},
				{Key: "industry", Label: "行业协会"},
				{Key: "gov", Label: "政府资源"},
			},
		},
		{
			Key: "customer", Label: "客户推荐",
			Children: []LeadSourceOption{
				{Key: "referral", Label: "老客户转介绍"},
				{Key: "compete", Label: "竞品客户挖掘"},
			},
		},
	}
}

// Customer represents a customer entity
type Customer struct {
	ID                   string               `json:"id" gorm:"primaryKey;size:64"`
	Name                 string               `json:"name" gorm:"size:256;not null"`
	Type                 string               `json:"type" gorm:"size:32"`
	Industry             string               `json:"industry" gorm:"size:128"`
	IndustrySub          string               `json:"industrySub,omitempty" gorm:"size:128"` // 二级行业
	Region               string               `json:"region" gorm:"size:64"`
	Owner                string               `json:"owner" gorm:"size:128"`
	OwnerID              string               `json:"ownerId,omitempty" gorm:"size:64;index"`
	Level                string               `json:"level" gorm:"size:16"`          // A/B/C/D strategic/key/normal/small
	Tier                 string               `json:"tier,omitempty" gorm:"size:16"` // strategic/key/normal/small
	Website              string               `json:"website,omitempty" gorm:"size:512"`
	Phone                string               `json:"phone,omitempty" gorm:"size:32"`
	Source               string               `json:"source,omitempty" gorm:"size:128"`           // 客户来源（从线索转化时记录）
	CreditCode           string               `json:"creditCode,omitempty" gorm:"size:32"`        // 统一社会信用代码（工商补全）
	LegalPerson          string               `json:"legalPerson,omitempty" gorm:"size:64"`       // 法定代表人
	RegisteredCapital    string               `json:"registeredCapital,omitempty" gorm:"size:64"` // 注册资本
	EstablishDate        string               `json:"establishDate,omitempty" gorm:"size:32"`     // 成立日期
	RegStatus            string               `json:"regStatus,omitempty" gorm:"size:16"`         // 经营状态：存续/注销等
	RegSource            string               `json:"regSource,omitempty" gorm:"size:16"`         // 补全来源：dictionary/rule/manual
	HealthScore          int                  `json:"healthScore" gorm:"default:0"`
	Completeness         int                  `json:"completeness" gorm:"default:0"`           // 档案完善度 0-100
	LifecycleStage       string               `json:"lifecycleStage,omitempty" gorm:"size:16"` // potential/new/growth/mature/decline/lost
	Tags                 []string             `json:"tags" gorm:"-"`
	TagsJSON             string               `json:"-" gorm:"column:tags;type:jsonb;default:'[]'"`
	MergeSourceID        string               `json:"mergeSourceId,omitempty" gorm:"size:64"`           // 合并来源ID
	MergedAt             string               `json:"mergedAt,omitempty" gorm:"size:32"`                // 合并时间
	MergedIntoID         string               `json:"mergedIntoId,omitempty" gorm:"size:64"`            // 被合并进的目标客户ID（#60）
	Status               string               `json:"status,omitempty" gorm:"size:16;default:'active'"` // active/merged（#60）
	Contacts             []Contact            `json:"contacts" gorm:"-"`
	ContactsJSON         string               `json:"-" gorm:"column:contacts;type:jsonb;default:'[]'"`
	FollowUps            []FollowUp           `json:"followUps" gorm:"-"`
	FollowUpsJSON        string               `json:"-" gorm:"column:follow_ups;type:jsonb;default:'[]'"`
	CustNumber           string               `json:"custNumber,omitempty" gorm:"size:32"` // 客户编号 CUS-YYYYMMDD-XXX
	ContactRelations     []ContactRelation    `json:"contactRelations" gorm:"-"`           // 联系人关系边（#65）
	ContactRelationsJSON string               `json:"-" gorm:"column:contact_relations;type:jsonb;default:'[]'"`
	Departments          []CustomerDepartment `json:"departments" gorm:"-"` // 组织架构（#78）
	DepartmentsJSON      string               `json:"-" gorm:"column:departments;type:jsonb;default:'[]'"`
	BusinessInsight      *BusinessInsight     `json:"businessInsight,omitempty" gorm:"-"` // 业务理解（#79）
	BusinessInsightJSON  string               `json:"-" gorm:"column:business_insight;type:jsonb;default:'{}'"`
	CLVValue             float64              `json:"clvValue" gorm:"column:clv_value;default:0"`        // 客户终身价值（#80）
	CLVLevel             string               `json:"clvLevel,omitempty" gorm:"column:clv_level;size:8"` // high/mid/low
	ChurnRisk            string               `json:"churnRisk" gorm:"default:none"`                     // none/yellow/red（#84）
	ChurnSignals         []string             `json:"churnSignals" gorm:"-"`
	ChurnSignalsJSON     string               `json:"-" gorm:"column:churn_signals;type:jsonb;default:'[]'"`
	HealthAlertedAt      string               `json:"healthAlertedAt,omitempty" gorm:"size:32"` // 最近健康度预警时间（A11-05 7天窗口幂等）
	CreatedAt            string               `json:"createdAt" gorm:"size:32"`
	UpdatedAt            string               `json:"updatedAt" gorm:"size:32"`
	CompletedFields      []string             `json:"completedFields" gorm:"-"`
	CompletedJSON        string               `json:"-" gorm:"column:completed_fields;type:jsonb;default:'[]'"`
}

// CustomerDepartment 客户组织架构部门（#78）
type CustomerDepartment struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	ParentID    string   `json:"parentId,omitempty"`
	KeyContacts []string `json:"keyContacts,omitempty"`
}

// BusinessInsight 客户业务理解（#79）
type BusinessInsight struct {
	BusinessModel string `json:"businessModel,omitempty"` // 业务模式
	PainPoints    string `json:"painPoints,omitempty"`    // 痛点与挑战
	Goals         string `json:"goals,omitempty"`         // 战略目标
	MatchScore    int    `json:"matchScore,omitempty"`    // 方案匹配度 0-100
	Note          string `json:"note,omitempty"`
	UpdatedAt     string `json:"updatedAt,omitempty"`
}

// ContactRelation 联系人之间的关系边（#65 关系图）
type ContactRelation struct {
	From string `json:"from"` // 联系人姓名
	To   string `json:"to"`
	Type string `json:"type"` // superior/subordinate/colleague/opposed/relative
	Note string `json:"note,omitempty"`
}

func (Customer) TableName() string { return "customers" }

// Contact represents a customer contact
type Contact struct {
	ID            string               `json:"id"`
	Name          string               `json:"name"`
	Title         string               `json:"title"`
	Department    string               `json:"department,omitempty"`
	Phone         string               `json:"phone"`
	Email         string               `json:"email,omitempty"`
	Wechat        string               `json:"wechat,omitempty"`
	Birthday      string               `json:"birthday,omitempty"`      // 生日（#73 关怀日期源）
	Role          string               `json:"role,omitempty"`          // EB/TB/UB/influencer/gatekeeper/coach（旧单值，向后兼容）
	Roles         []string             `json:"roles,omitempty"`         // 多角色（#62）：非空时优先于 Role
	Stance        string               `json:"stance,omitempty"`        // 立场（#63）：support/neutral/oppose/unknown
	RelationDepth string               `json:"relationDepth,omitempty"` // 关系深度（#121）：strong/medium/weak/none/opposed
	IsPrimary     bool                 `json:"isPrimary,omitempty"`     // 主联系人（#70）
	ReportsTo     string               `json:"reportsTo,omitempty"`     // 汇报对象姓名（#63 决策链）
	Successor     string               `json:"successor,omitempty"`     // 接替人（#68）
	IsKeyContact  bool                 `json:"isKeyContact"`            // 是否关键联系人
	Preferences   string               `json:"preferences,omitempty"`   // JSON: {commMethod, commTime, focus, taboo}
	Interactions  []ContactInteraction `json:"interactions,omitempty"`
	Notes         string               `json:"notes,omitempty"`
	Status        string               `json:"status,omitempty"` // active/left/transferred
	CreatedAt     string               `json:"createdAt,omitempty"`
}

// EffectiveRoles 返回联系人角色列表（Roles 非空优先，否则回退旧 Role 单值）
func (c *Contact) EffectiveRoles() []string {
	if len(c.Roles) > 0 {
		return c.Roles
	}
	if c.Role != "" {
		return []string{c.Role}
	}
	return nil
}

// ContactInteraction represents an interaction record with a contact
type ContactInteraction struct {
	Date    string `json:"date"`
	Type    string `json:"type"` // call/email/wechat/meeting
	Content string `json:"content"`
}

// FollowUp represents a follow-up record
type FollowUp struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Type    string `json:"type"`
	Content string `json:"content"`
}

// CustomerContact P2 JSONB 关系化：客户联系人关系表实体
// （替代 customers.contacts JSONB 内嵌；API 层仍以 Contact 结构内嵌返回，保持兼容）
type CustomerContact struct {
	ID               string               `json:"id" gorm:"primaryKey;size:64"`
	CustomerID       string               `json:"customerId" gorm:"size:64;not null;index"`
	Name             string               `json:"name" gorm:"size:128"`
	Title            string               `json:"title" gorm:"size:128"`
	Department       string               `json:"department,omitempty" gorm:"size:128"`
	Phone            string               `json:"phone" gorm:"size:64"`
	Email            string               `json:"email,omitempty" gorm:"size:256"`
	Wechat           string               `json:"wechat,omitempty" gorm:"size:128"`
	Birthday         string               `json:"birthday,omitempty" gorm:"size:32"`
	Role             string               `json:"role,omitempty" gorm:"size:32"`
	Roles            []string             `json:"roles,omitempty" gorm:"-"`
	RolesJSON        string               `json:"-" gorm:"column:roles_json;type:jsonb;default:'[]'"`
	Stance           string               `json:"stance,omitempty" gorm:"size:16"`
	RelationDepth    string               `json:"relationDepth,omitempty" gorm:"size:16"`
	IsPrimary        bool                 `json:"isPrimary,omitempty" gorm:"default:false"`
	ReportsTo        string               `json:"reportsTo,omitempty" gorm:"size:128"`
	Successor        string               `json:"successor,omitempty" gorm:"size:128"`
	IsKeyContact     bool                 `json:"isKeyContact" gorm:"default:false"`
	Preferences      string               `json:"preferences,omitempty" gorm:"type:text"`
	Interactions     []ContactInteraction `json:"interactions,omitempty" gorm:"-"`
	InteractionsJSON string               `json:"-" gorm:"column:interactions_json;type:jsonb;default:'[]'"`
	Notes            string               `json:"notes,omitempty" gorm:"type:text"`
	Status           string               `json:"status,omitempty" gorm:"size:16;default:active"`
	CreatedAt        string               `json:"createdAt,omitempty" gorm:"size:32"`
}

func (CustomerContact) TableName() string { return "customer_contacts" }

// CustomerFollowUpRecord P2 JSONB 关系化：客户跟进记录关系表实体
type CustomerFollowUpRecord struct {
	ID         string `json:"id" gorm:"primaryKey;size:64"`
	CustomerID string `json:"customerId" gorm:"size:64;not null;index"`
	Date       string `json:"date" gorm:"size:32"`
	Type       string `json:"type" gorm:"size:32"`
	Content    string `json:"content" gorm:"type:text"`
}

func (CustomerFollowUpRecord) TableName() string { return "customer_follow_ups" }

// Opportunity represents a sales opportunity
type Opportunity struct {
	ID                     string   `json:"id" gorm:"primaryKey;size:64"`
	OppNumber              string   `json:"oppNumber,omitempty" gorm:"size:32;uniqueIndex"`
	Name                   string   `json:"name" gorm:"size:256;not null"`
	CustomerID             string   `json:"customerId" gorm:"size:64;index"`
	CustomerName           string   `json:"customerName,omitempty" gorm:"size:256"`
	Amount                 float64  `json:"amount" gorm:"type:decimal(14,2);default:0"`
	Stage                  string   `json:"stage" gorm:"size:32;index"`
	Probability            int      `json:"probability" gorm:"default:0"`
	Owner                  string   `json:"owner" gorm:"size:128"`
	OwnerID                string   `json:"ownerId,omitempty" gorm:"size:64;index"`
	OppType                string   `json:"oppType,omitempty" gorm:"size:16;default:new"`
	SourceChannel          string   `json:"sourceChannel,omitempty" gorm:"size:32;default:direct"`
	SourcePartner          string   `json:"sourcePartner,omitempty" gorm:"size:256"`
	SourceBidRef           string   `json:"sourceBidRef,omitempty" gorm:"size:64"`
	SourceLeadID           string   `json:"sourceLeadId,omitempty" gorm:"size:64"`
	ProductLines           []string `json:"productLines" gorm:"-"`
	ProductLinesJSON       string   `json:"-" gorm:"column:product_lines;type:jsonb;default:'[]'"`
	NeedOverview           string   `json:"needOverview,omitempty" gorm:"type:text"`
	OppGrade               string   `json:"oppGrade,omitempty" gorm:"size:4;default:C"`
	WinRateSys             float64  `json:"winRateSys" gorm:"column:win_rate_sys;type:decimal(5,2);default:10.00"`
	WinRateManual          *float64 `json:"winRateManual" gorm:"column:win_rate_manual;type:decimal(5,2)"`
	WeightedAmount         float64  `json:"weightedAmount" gorm:"column:weighted_amount;type:decimal(12,2);default:0"`
	TechFeasibility        string   `json:"techFeasibility,omitempty" gorm:"size:16;default:pending"`
	DeliveryFeasibility    string   `json:"deliveryFeasibility,omitempty" gorm:"size:16;default:pending"`
	ResourceFeasibility    string   `json:"resourceFeasibility,omitempty" gorm:"size:16;default:pending"`
	FeasibilityConclusion  string   `json:"feasibilityConclusion,omitempty" gorm:"size:16"`
	ValueRating            string   `json:"valueRating,omitempty" gorm:"size:4"`
	IsKeyOpp               bool     `json:"isKeyOpp" gorm:"default:false"`
	IsSelectOpp            bool     `json:"isSelectOpp" gorm:"default:false"`
	ContactIDs             []string `json:"contactIds" gorm:"-"`
	ContactIDsJSON         string   `json:"-" gorm:"column:contact_ids;type:jsonb;default:'[]'"`
	CollaboratorIDs        []string `json:"collaboratorIds" gorm:"-"`
	CollaboratorJSON       string   `json:"-" gorm:"column:collaborator_ids;type:jsonb;default:'[]'"`
	EstimatedCloseDate     string   `json:"estimatedCloseDate,omitempty" gorm:"size:32"`
	ClosedAt               string   `json:"closedAt,omitempty" gorm:"size:32"`
	CloseType              string   `json:"closeType,omitempty" gorm:"size:16"`
	CloseReason            string   `json:"closeReason,omitempty" gorm:"type:text"`
	WonCompetitorID        string   `json:"wonCompetitorId,omitempty" gorm:"size:64"`
	StageEnteredAt         string   `json:"stageEnteredAt,omitempty" gorm:"size:32"`
	StageDays              int      `json:"stageDays" gorm:"default:0"`
	LastActivityAt         string   `json:"lastActivityAt,omitempty" gorm:"size:32"`
	Notes                  string   `json:"notes,omitempty" gorm:"type:text"`
	PartnerID              string   `json:"partnerId,omitempty" gorm:"size:64;index"`                               // 关联合作伙伴（#119）
	DupConfirmed           bool     `json:"dupConfirmed" gorm:"default:false"`                                      // 查重确认非重复（#94）
	StallAlertLevel        string   `json:"stallAlertLevel" gorm:"default:none"`                                    // 阶段停留预警（#108）：none/yellow/orange/red
	EstGrossMargin         *float64 `json:"estGrossMargin,omitempty" gorm:"type:decimal(5,2)"`                      // 预估毛利率%（#103）
	StrategicValue         string   `json:"strategicValue,omitempty" gorm:"size:8"`                                 // high/mid/low（#103）
	DerivativeValue        string   `json:"derivativeValue,omitempty" gorm:"type:text"`                             // 衍生价值（#103）
	BattleStrategy         string   `json:"battleStrategy,omitempty" gorm:"type:text"`                              // 作战地图赢单策略（#121）
	CustomerBudget         *float64 `json:"customerBudget,omitempty" gorm:"type:decimal(14,2)"`                     // 客户预算金额（#180）
	BudgetSource           string   `json:"budgetSource,omitempty" gorm:"size:32"`                                  // 预算来源（#180）：direct/bid_file/history/industry/indirect
	PriceSensitivity       string   `json:"priceSensitivity,omitempty" gorm:"size:8"`                               // 价格敏感度（#180）：high/mid/low
	WinFactors             string   `json:"winFactors,omitempty" gorm:"column:win_factors;type:jsonb;default:'{}'"` // 系统赢率因子明细（阶段4赢率引擎）
	CloseApprovalID        string   `json:"closeApprovalId,omitempty" gorm:"size:64"`                               // 关闭审批单 ID（阶段4）
	CloseApprovalStatus    string   `json:"closeApprovalStatus" gorm:"size:16;default:none"`                        // none/pending/approved/rejected
	TransferApprovalID     string   `json:"transferApprovalId,omitempty" gorm:"size:64"`                            // 负责人转交审批单 ID（阶段4）
	TransferApprovalStatus string   `json:"transferApprovalStatus" gorm:"size:16;default:none"`                     // none/pending/approved/rejected
	NextFollowUp           string   `json:"nextFollowUp,omitempty" gorm:"size:32"`                                  // 下次跟进日期
	FollowUpRemindStage    string   `json:"followUpRemindStage" gorm:"size:16"`                                     // 跟进提醒阶段（1d/0d/over7d/over14d）
	CreatedAt              string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt              string   `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (Opportunity) TableName() string { return "opportunities" }

// BANTAssessment records BANT qualification evaluation
type BANTAssessment struct {
	ID             string `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID  string `json:"opportunityId" gorm:"size:64;not null;index"`
	BudgetScore    int    `json:"budgetScore" gorm:"default:1"`
	AuthorityScore int    `json:"authorityScore" gorm:"default:1"`
	NeedScore      int    `json:"needScore" gorm:"default:1"`
	TimelineScore  int    `json:"timelineScore" gorm:"default:1"`
	TotalScore     int    `json:"totalScore" gorm:"default:4"`
	BudgetNote     string `json:"budgetNote,omitempty" gorm:"type:text"`
	AuthorityNote  string `json:"authorityNote,omitempty" gorm:"type:text"`
	NeedNote       string `json:"needNote,omitempty" gorm:"type:text"`
	TimelineNote   string `json:"timelineNote,omitempty" gorm:"type:text"`
	AssessedBy     string `json:"assessedBy,omitempty" gorm:"size:128"`
	AssessedAt     string `json:"assessedAt,omitempty" gorm:"size:32"`
	CreatedAt      string `json:"createdAt" gorm:"size:32"`
}

func (BANTAssessment) TableName() string { return "bant_assessments" }

// OpportunityScore records multi-dimensional scoring
type OpportunityScore struct {
	ID            string  `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID string  `json:"opportunityId" gorm:"size:64;not null;index"`
	TotalScore    float64 `json:"totalScore" gorm:"type:decimal(5,2);default:0"`
	CustomerValue float64 `json:"customerValue" gorm:"type:decimal(5,2);default:0"`
	AmountScore   float64 `json:"amountScore" gorm:"type:decimal(5,2);default:0"`
	Competition   float64 `json:"competition" gorm:"type:decimal(5,2);default:0"`
	SolutionMatch float64 `json:"solutionMatch" gorm:"type:decimal(5,2);default:0"`
	Feasibility   float64 `json:"feasibility" gorm:"type:decimal(5,2);default:0"`
	PaymentRisk   float64 `json:"paymentRisk" gorm:"type:decimal(5,2);default:0"`
	CalcTime      string  `json:"calcTime,omitempty" gorm:"size:32"`
	Note          string  `json:"note,omitempty" gorm:"type:text"`
	CreatedAt     string  `json:"createdAt" gorm:"size:32"`
}

func (OpportunityScore) TableName() string { return "opportunity_scores" }

// OpportunityCompetitor records competitor analysis per opportunity
type OpportunityCompetitor struct {
	ID                  string   `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID       string   `json:"opportunityId" gorm:"size:64;not null;index"`
	CompetitorName      string   `json:"competitorName" gorm:"size:256;not null"`
	CompetitorProduct   string   `json:"competitorProduct,omitempty" gorm:"size:256"`
	EstimatedPrice      float64  `json:"estimatedPrice" gorm:"type:decimal(12,2)"`
	PriceLevel          string   `json:"priceLevel,omitempty" gorm:"size:8;default:mid"`
	OurStanding         string   `json:"ourStanding,omitempty" gorm:"size:16;default:unknown"`
	OurAdvantage        string   `json:"ourAdvantage,omitempty" gorm:"type:text"`
	OurDisadvantage     string   `json:"ourDisadvantage,omitempty" gorm:"type:text"`
	Strategy            string   `json:"strategy,omitempty" gorm:"type:text"`
	WinRate             int      `json:"winRate" gorm:"default:0"`
	Status              string   `json:"status,omitempty" gorm:"size:16;default:active"`
	IsWinner            bool     `json:"isWinner" gorm:"default:false"`
	CoveredContacts     []string `json:"coveredContacts" gorm:"-"` // 竞品覆盖的联系人（#121）
	CoveredContactsJSON string   `json:"-" gorm:"column:covered_contacts;type:jsonb;default:'[]'"`
	CreatedAt           string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt           string   `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (OpportunityCompetitor) TableName() string { return "opportunity_competitors" }

// OpportunityCollaboration records collaboration team members
type OpportunityCollaboration struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID string `json:"opportunityId" gorm:"size:64;not null;index"`
	UserID        string `json:"userId" gorm:"size:64;not null;index"`
	UserName      string `json:"userName,omitempty" gorm:"size:128"`
	Role          string `json:"role" gorm:"size:32;not null"`
	JoinedAt      string `json:"joinedAt,omitempty" gorm:"size:32"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
}

func (OpportunityCollaboration) TableName() string { return "opportunity_collaboration" }

// OpportunityStageHistory records stage change log
type OpportunityStageHistory struct {
	ID            string   `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID string   `json:"opportunityId" gorm:"size:64;not null;index"`
	FromStage     string   `json:"fromStage,omitempty" gorm:"size:32"`
	ToStage       string   `json:"toStage" gorm:"size:32;not null"`
	Reason        string   `json:"reason,omitempty" gorm:"type:text"`
	Evidence      []string `json:"evidence" gorm:"-"`
	EvidenceJSON  string   `json:"-" gorm:"column:evidence;type:jsonb;default:'[]'"`
	NextPlan      string   `json:"nextPlan,omitempty" gorm:"type:text"`
	OperatorID    string   `json:"operatorId,omitempty" gorm:"size:64"`
	OperatorName  string   `json:"operatorName,omitempty" gorm:"size:128"`
	OperatedAt    string   `json:"operatedAt,omitempty" gorm:"size:32"`
	CreatedAt     string   `json:"createdAt" gorm:"size:32"`
}

func (OpportunityStageHistory) TableName() string { return "opportunity_stage_history" }

// OpportunityCloseRecord records close/win/loss details
type OpportunityCloseRecord struct {
	ID                string  `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID     string  `json:"opportunityId" gorm:"size:64;not null;index"`
	CloseType         string  `json:"closeType" gorm:"size:16;not null"`
	CloseReason       string  `json:"closeReason,omitempty" gorm:"type:text"`
	FinalAmount       float64 `json:"finalAmount" gorm:"type:decimal(12,2)"`
	WonCompetitorID   string  `json:"wonCompetitorId,omitempty" gorm:"size:64"`
	WonCompetitorName string  `json:"wonCompetitorName,omitempty" gorm:"size:256"`
	CompetitorPrice   float64 `json:"competitorPrice" gorm:"type:decimal(12,2)"`
	GapAnalysis       string  `json:"gapAnalysis,omitempty" gorm:"type:text"`
	LessonsLearned    string  `json:"lessonsLearned,omitempty" gorm:"type:text"`
	Improvement       string  `json:"improvement,omitempty" gorm:"type:text"`
	ClosedBy          string  `json:"closedBy,omitempty" gorm:"size:128"`
	ClosedAt          string  `json:"closedAt,omitempty" gorm:"size:32"`
	CreatedAt         string  `json:"createdAt" gorm:"size:32"`
}

func (OpportunityCloseRecord) TableName() string { return "opportunity_close_records" }

// OpportunityFollowUp records follow-up activities for an opportunity
type OpportunityFollowUp struct {
	ID               string   `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID    string   `json:"opportunityId" gorm:"size:64;not null;index"`
	FollowType       string   `json:"followType" gorm:"size:16;not null"`
	Participants     string   `json:"participants,omitempty" gorm:"size:512"`
	Content          string   `json:"content,omitempty" gorm:"type:text"`
	CustomerFeedback string   `json:"customerFeedback,omitempty" gorm:"type:text"`
	NextAction       string   `json:"nextAction,omitempty" gorm:"type:text"`
	NextFollowTime   string   `json:"nextFollowTime,omitempty" gorm:"size:32"`
	Attachments      []string `json:"attachments" gorm:"-"`
	AttachmentsJSON  string   `json:"-" gorm:"column:attachments;type:jsonb;default:'[]'"`
	ContactIDs       []string `json:"contactIds" gorm:"-"`
	ContactIDsJSON   string   `json:"-" gorm:"column:contact_ids;type:jsonb;default:'[]'"`
	Sentiment        string   `json:"sentiment,omitempty" gorm:"size:16"`
	CreatedBy        string   `json:"createdBy,omitempty" gorm:"size:128"`
	CreatedAt        string   `json:"createdAt" gorm:"size:32"`
}

func (OpportunityFollowUp) TableName() string { return "opportunity_follow_ups" }

// OpportunityResource records resource allocation for an opportunity
type OpportunityResource struct {
	ID            string  `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID string  `json:"opportunityId" gorm:"size:64;not null;index"`
	ResourceType  string  `json:"resourceType" gorm:"size:32;not null"`
	ResourceDesc  string  `json:"resourceDesc,omitempty" gorm:"type:text"`
	AssigneeID    string  `json:"assigneeId,omitempty" gorm:"size:64;index"`
	AssigneeName  string  `json:"assigneeName,omitempty" gorm:"size:128"`
	Status        string  `json:"status" gorm:"size:16;default:requested"`
	StartDate     string  `json:"startDate,omitempty" gorm:"size:32"`
	EndDate       string  `json:"endDate,omitempty" gorm:"size:32"`
	Hours         float64 `json:"hours" gorm:"type:decimal(8,1);default:0"`
	Note          string  `json:"note,omitempty" gorm:"type:text"`
	Briefing      string  `json:"briefing,omitempty" gorm:"type:text"` // 管理层简报/背景材料（#117/#118）
	Outcome       string  `json:"outcome,omitempty" gorm:"type:text"`  // 参与结果（#117/#118）
	CreatedAt     string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string  `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (OpportunityResource) TableName() string { return "opportunity_resources" }

// Requirement represents a structured requirement item
type Requirement struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID string `json:"opportunityId" gorm:"size:64;not null;index"`
	ReqNumber     string `json:"reqNumber,omitempty" gorm:"size:20"`
	Title         string `json:"title" gorm:"size:256;not null"`
	Description   string `json:"description,omitempty" gorm:"type:text"`
	ReqType       string `json:"reqType" gorm:"size:32;default:functional"`
	Module        string `json:"module,omitempty" gorm:"size:128"`
	Priority      string `json:"priority" gorm:"size:8;default:could"`
	Complexity    string `json:"complexity" gorm:"size:8;default:medium"`
	RiskLevel     string `json:"riskLevel" gorm:"size:8;default:low"`
	Feasibility   string `json:"feasibility" gorm:"size:8;default:pending"`
	Source        string `json:"source,omitempty" gorm:"size:256"`
	Status        string `json:"status" gorm:"size:16;default:draft"`
	SortOrder     int    `json:"sortOrder" gorm:"default:0"`
	Note          string `json:"note,omitempty" gorm:"type:text"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (Requirement) TableName() string { return "requirements" }

// PresalesTask represents a pre-sales task
type PresalesTask struct {
	ID            string   `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID string   `json:"opportunityId" gorm:"size:64;not null;index"`
	TaskType      string   `json:"taskType" gorm:"size:32;not null"`
	Title         string   `json:"title" gorm:"size:256;not null"`
	Description   string   `json:"description,omitempty" gorm:"type:text"`
	Priority      string   `json:"priority" gorm:"size:8;default:normal"`
	AssigneeID    string   `json:"assigneeId,omitempty" gorm:"size:64;index"`
	AssigneeName  string   `json:"assigneeName,omitempty" gorm:"size:128"`
	Status        string   `json:"status" gorm:"size:16;default:pending"`
	StartDate     string   `json:"startDate,omitempty" gorm:"size:32"` // 甘特排期起始日（#138/#173）
	DueDate       string   `json:"dueDate,omitempty" gorm:"size:32"`
	CompletedAt   string   `json:"completedAt,omitempty" gorm:"size:32"`
	Deliverables  []string `json:"deliverables" gorm:"-"`
	DeliverJSON   string   `json:"-" gorm:"column:deliverables;type:jsonb;default:'[]'"`
	CreatedAt     string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string   `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (PresalesTask) TableName() string { return "presales_tasks" }

// PresalesWorkHour records pre-sales work hours
type PresalesWorkHour struct {
	ID            string  `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID string  `json:"opportunityId" gorm:"size:64;not null;index"`
	UserID        string  `json:"userId" gorm:"size:64;not null;index"`
	UserName      string  `json:"userName,omitempty" gorm:"size:128"`
	WorkType      string  `json:"workType" gorm:"size:32;not null"`
	Hours         float64 `json:"hours" gorm:"type:decimal(5,1);default:0"`
	Description   string  `json:"description,omitempty" gorm:"type:text"`
	WorkDate      string  `json:"workDate,omitempty" gorm:"size:32"`
	Status        string  `json:"status" gorm:"size:16;default:draft"`
	ApprovedBy    string  `json:"approvedBy,omitempty" gorm:"size:128"`
	CreatedAt     string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string  `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (PresalesWorkHour) TableName() string { return "presales_work_hours" }

// Quotation represents a quotation header
type Quotation struct {
	ID               string   `json:"id" gorm:"primaryKey;size:64"`
	QuotNumber       string   `json:"quotNumber,omitempty" gorm:"size:20;uniqueIndex"`
	OpportunityID    string   `json:"opportunityId" gorm:"size:64;not null;index"`
	CustomerID       string   `json:"customerId,omitempty" gorm:"size:64"`
	CustomerName     string   `json:"customerName,omitempty" gorm:"size:256"`
	Title            string   `json:"title,omitempty" gorm:"size:256"`
	TotalAmount      float64  `json:"totalAmount" gorm:"type:decimal(12,2);default:0"`
	DiscountRate     float64  `json:"discountRate" gorm:"type:decimal(5,2);default:100.00"`
	FinalAmount      float64  `json:"finalAmount" gorm:"type:decimal(12,2);default:0"`
	TaxRate          float64  `json:"taxRate" gorm:"type:decimal(5,2);default:0"`
	TaxAmount        float64  `json:"taxAmount" gorm:"type:decimal(12,2);default:0"`
	Status           string   `json:"status" gorm:"size:16;default:draft"`
	PricingStrategy  string   `json:"pricingStrategy,omitempty" gorm:"size:16"`
	PaymentTerms     string   `json:"paymentTerms,omitempty" gorm:"type:text"`
	ScopeIncluded    string   `json:"scopeIncluded,omitempty" gorm:"type:text"`
	ScopeExcluded    string   `json:"scopeExcluded,omitempty" gorm:"type:text"`
	Assumptions      string   `json:"assumptions,omitempty" gorm:"type:text"`
	ValidUntil       string   `json:"validUntil,omitempty" gorm:"size:32"`
	SentAt           string   `json:"sentAt,omitempty" gorm:"size:32"`
	ApprovedAt       string   `json:"approvedAt,omitempty" gorm:"size:32"`
	ConfirmedAt      string   `json:"confirmedAt,omitempty" gorm:"size:32"`
	CreatedBy        string   `json:"createdBy,omitempty" gorm:"size:128"`
	OwnerID          string   `json:"ownerId,omitempty" gorm:"size:64"`
	OwnerName        string   `json:"ownerName,omitempty" gorm:"size:128"`
	Version          int      `json:"version" gorm:"default:1"`
	Notes            string   `json:"notes,omitempty" gorm:"type:text"`
	FloorAmount      *float64 `json:"floorAmount,omitempty" gorm:"type:decimal(12,2)"`  // 谈判底线价（#194）
	TargetAmount     *float64 `json:"targetAmount,omitempty" gorm:"type:decimal(12,2)"` // 谈判目标价（#194）
	NegoStrategy     string   `json:"negoStrategy,omitempty" gorm:"type:text"`          // 谈判策略（#194）
	ExpiryNotified   bool     `json:"expiryNotified" gorm:"default:false"`              // 到期提醒已发（#184）
	FollowupNotified bool     `json:"followupNotified" gorm:"default:false"`            // 发送后跟进提醒已发（#193）
	CreatedAt        string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string   `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (Quotation) TableName() string { return "quotations" }

// QuotationItem represents a line item in a quotation
type QuotationItem struct {
	ID            string  `json:"id" gorm:"primaryKey;size:64"`
	QuotationID   string  `json:"quotationId" gorm:"size:64;not null;index"`
	ItemCategory  string  `json:"itemCategory" gorm:"size:32;not null"`
	ItemName      string  `json:"itemName" gorm:"size:256;not null"`
	Specification string  `json:"specification,omitempty" gorm:"size:512"`
	Quantity      float64 `json:"quantity" gorm:"type:decimal(8,1);default:1"`
	Unit          string  `json:"unit" gorm:"size:16;default:套"`
	UnitPrice     float64 `json:"unitPrice" gorm:"type:decimal(12,2);default:0"`
	Subtotal      float64 `json:"subtotal" gorm:"type:decimal(12,2);default:0"`
	IsCustom      bool    `json:"isCustom" gorm:"default:false"`
	Note          string  `json:"note,omitempty" gorm:"type:text"`
	SortOrder     int     `json:"sortOrder" gorm:"default:0"`
	CreatedAt     string  `json:"createdAt" gorm:"size:32"`
}

func (QuotationItem) TableName() string { return "quotation_items" }

// QuotationVersion records quotation version history
type QuotationVersion struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	QuotationID   string `json:"quotationId" gorm:"size:64;not null;index"`
	Version       int    `json:"version" gorm:"default:1"`
	ChangeContent string `json:"changeContent,omitempty" gorm:"type:text"`
	ChangeReason  string `json:"changeReason,omitempty" gorm:"type:text"`
	Snapshot      string `json:"snapshot,omitempty" gorm:"type:jsonb"`
	Status        string `json:"status,omitempty" gorm:"size:16"`
	ChangedBy     string `json:"changedBy,omitempty" gorm:"size:128"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
}

func (QuotationVersion) TableName() string { return "quotation_versions" }

// CostEstimation records cost breakdown for an opportunity
type CostEstimation struct {
	ID             string  `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID  string  `json:"opportunityId" gorm:"size:64;not null;index"`
	QuotationID    string  `json:"quotationId,omitempty" gorm:"size:64;index"`
	LaborCost      float64 `json:"laborCost" gorm:"type:decimal(12,2);default:0"`
	HardwareCost   float64 `json:"hardwareCost" gorm:"type:decimal(12,2);default:0"`
	SoftwareCost   float64 `json:"softwareCost" gorm:"type:decimal(12,2);default:0"`
	Outsourcing    float64 `json:"outsourcing" gorm:"type:decimal(12,2);default:0"`
	TravelCost     float64 `json:"travelCost" gorm:"type:decimal(12,2);default:0"`
	ManagementCost float64 `json:"managementCost" gorm:"type:decimal(12,2);default:0"`
	RiskReserve    float64 `json:"riskReserve" gorm:"type:decimal(12,2);default:0"`
	TotalCost      float64 `json:"totalCost" gorm:"type:decimal(12,2);default:0"`
	ProfitRate     float64 `json:"profitRate" gorm:"type:decimal(5,2)"`
	Note           string  `json:"note,omitempty" gorm:"type:text"`
	CreatedAt      string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string  `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (CostEstimation) TableName() string { return "cost_estimations" }

// NegotiationRecord tracks negotiation rounds
type NegotiationRecord struct {
	ID             string  `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID  string  `json:"opportunityId" gorm:"size:64;not null;index"`
	QuotationID    string  `json:"quotationId,omitempty" gorm:"size:64;index"`
	Round          int     `json:"round" gorm:"default:1"`
	Topic          string  `json:"topic,omitempty" gorm:"size:256"`
	Content        string  `json:"content,omitempty" gorm:"type:text"`
	Consensus      string  `json:"consensus,omitempty" gorm:"type:text"`
	Disagreement   string  `json:"disagreement,omitempty" gorm:"type:text"`
	Concession     float64 `json:"concession" gorm:"type:decimal(12,2);default:0"`
	ConcessionType string  `json:"concessionType,omitempty" gorm:"size:16"`
	ExchangeTerms  string  `json:"exchangeTerms,omitempty" gorm:"type:text"`
	Participants   string  `json:"participants,omitempty" gorm:"size:512"`
	NextRoundTime  string  `json:"nextRoundTime,omitempty" gorm:"size:32"`
	Status         string  `json:"status" gorm:"size:16;default:ongoing"`
	RecordedBy     string  `json:"recordedBy,omitempty" gorm:"size:128"`
	CreatedAt      string  `json:"createdAt" gorm:"size:32"`
}

func (NegotiationRecord) TableName() string { return "negotiation_records" }

// ───────────────────────────────────────────
// 阶段五售前支持 + 阶段六报价方案（2026-08-04 新增）
// ───────────────────────────────────────────

// PresalesResearchTask 售前调研任务单（#122）
type PresalesResearchTask struct {
	ID               string   `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID    string   `json:"opportunityId" gorm:"size:64;not null;index"`
	CustomerID       string   `json:"customerId,omitempty" gorm:"size:64"`
	Title            string   `json:"title" gorm:"size:256;not null"`
	ResearchType     string   `json:"researchType" gorm:"size:32;default:interview"`
	Background       string   `json:"background,omitempty" gorm:"type:text"`
	Outline          string   `json:"outline,omitempty" gorm:"type:text"`
	PlannedAt        string   `json:"plannedAt,omitempty" gorm:"size:32"`
	Location         string   `json:"location,omitempty" gorm:"size:256"`
	Participants     []string `json:"participants" gorm:"-"`
	ParticipantsJSON string   `json:"-" gorm:"column:participants;type:jsonb;default:'[]'"`
	Status           string   `json:"status" gorm:"size:16;default:pending"`
	AssigneeID       string   `json:"assigneeId,omitempty" gorm:"size:64"`
	AssigneeName     string   `json:"assigneeName,omitempty" gorm:"size:128"`
	CompletedAt      string   `json:"completedAt,omitempty" gorm:"size:32"`
	Note             string   `json:"note,omitempty" gorm:"type:text"`
	CreatedBy        string   `json:"createdBy,omitempty" gorm:"size:128"`
	CreatedAt        string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string   `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (PresalesResearchTask) TableName() string { return "presales_research_tasks" }

// PresalesResearchRecord 调研/访谈记录（#123/#124）
type PresalesResearchRecord struct {
	ID                  string   `json:"id" gorm:"primaryKey;size:64"`
	ResearchTaskID      string   `json:"researchTaskId,omitempty" gorm:"size:64;index"`
	OpportunityID       string   `json:"opportunityId" gorm:"size:64;not null;index"`
	RecordType          string   `json:"recordType" gorm:"size:32;default:interview"`
	Title               string   `json:"title,omitempty" gorm:"size:256"`
	IntervieweeRole     string   `json:"intervieweeRole,omitempty" gorm:"size:32"`
	Interviewee         string   `json:"interviewee,omitempty" gorm:"size:256"`
	Content             string   `json:"content,omitempty" gorm:"type:text"`
	KeyRequirements     []string `json:"keyRequirements" gorm:"-"`
	KeyRequirementsJSON string   `json:"-" gorm:"column:key_requirements;type:jsonb;default:'[]'"`
	Issues              []string `json:"issues" gorm:"-"`
	IssuesJSON          string   `json:"-" gorm:"column:issues;type:jsonb;default:'[]'"`
	NextAction          string   `json:"nextAction,omitempty" gorm:"type:text"`
	RecordingFile       string   `json:"recordingFile,omitempty" gorm:"size:256"`   // 录音文件名（#123）
	Transcript          string   `json:"transcript,omitempty" gorm:"type:text"`     // 转写文本（模拟）
	TranscribeStatus    string   `json:"transcribeStatus,omitempty" gorm:"size:16"` // none/pending/done
	ResearchedAt        string   `json:"researchedAt,omitempty" gorm:"size:32"`
	RecordedBy          string   `json:"recordedBy,omitempty" gorm:"size:128"`
	CreatedAt           string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt           string   `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (PresalesResearchRecord) TableName() string { return "presales_research_records" }

// SolutionChangeEntry 方案版本变更记录条目（#145）
type SolutionChangeEntry struct {
	Version   string `json:"version"`
	Change    string `json:"change"`
	Reason    string `json:"reason"`
	ChangedBy string `json:"changedBy"`
	ChangedAt string `json:"changedAt"`
}

// SolutionReviewEntry 方案内部评审记录条目（#142）
type SolutionReviewEntry struct {
	Reviewer   string `json:"reviewer"`
	Conclusion string `json:"conclusion"` // passed/conditional/rejected
	Comments   string `json:"comments"`
	ReviewedAt string `json:"reviewedAt"`
}

// Solution 售前方案文档（#132-#145）
type Solution struct {
	ID            string                `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID string                `json:"opportunityId" gorm:"size:64;not null;index"`
	Title         string                `json:"title" gorm:"size:256;not null"`
	SolutionType  string                `json:"solutionType" gorm:"size:32;default:overall"`
	Content       string                `json:"content,omitempty" gorm:"type:text"`
	Version       string                `json:"version" gorm:"size:16;default:V1.0"`
	ChangeLog     []SolutionChangeEntry `json:"changeLog" gorm:"-"`
	ChangeLogJSON string                `json:"-" gorm:"column:change_log;type:jsonb;default:'[]'"`
	Reviews       []SolutionReviewEntry `json:"reviews" gorm:"-"`
	ReviewsJSON   string                `json:"-" gorm:"column:reviews;type:jsonb;default:'[]'"`
	Status        string                `json:"status" gorm:"size:16;default:draft"`
	CoverageNote  string                `json:"coverageNote,omitempty" gorm:"type:text"`
	SentAt        string                `json:"sentAt,omitempty" gorm:"size:32"`
	OwnerID       string                `json:"ownerId,omitempty" gorm:"size:64"`
	OwnerName     string                `json:"ownerName,omitempty" gorm:"size:128"`
	CreatedAt     string                `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string                `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (Solution) TableName() string { return "solutions" }

// DemoFeedbackEntry 演示客户反馈条目（#150）
type DemoFeedbackEntry struct {
	Dimension   string `json:"dimension"`
	Score       int    `json:"score"`
	Comment     string `json:"comment"`
	CollectedAt string `json:"collectedAt"`
}

// Demo 产品演示（#146-#152）
type Demo struct {
	ID               string              `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID    string              `json:"opportunityId" gorm:"size:64;not null;index"`
	Title            string              `json:"title" gorm:"size:256;not null"`
	DemoType         string              `json:"demoType" gorm:"size:32;default:first"`
	Environment      string              `json:"environment,omitempty" gorm:"size:256"`
	ScriptOutline    string              `json:"scriptOutline,omitempty" gorm:"type:text"`
	Rehearsed        bool                `json:"rehearsed" gorm:"default:false"`
	RehearsalNote    string              `json:"rehearsalNote,omitempty" gorm:"type:text"`
	ScheduledAt      string              `json:"scheduledAt,omitempty" gorm:"size:32"`
	Participants     []string            `json:"participants" gorm:"-"`
	ParticipantsJSON string              `json:"-" gorm:"column:participants;type:jsonb;default:'[]'"`
	Status           string              `json:"status" gorm:"size:16;default:planned"`
	EffectRating     string              `json:"effectRating,omitempty" gorm:"size:8"`
	EnvStatus        string              `json:"envStatus,omitempty" gorm:"size:16"` // none/provisioning/running/recycled
	EnvURL           string              `json:"envUrl,omitempty" gorm:"size:256"`
	DeployedAt       string              `json:"deployedAt,omitempty" gorm:"size:32"`
	EnvExpireAt      string              `json:"envExpireAt,omitempty" gorm:"size:32"`
	RecycledAt       string              `json:"recycledAt,omitempty" gorm:"size:32"`
	Feedbacks        []DemoFeedbackEntry `json:"feedbacks" gorm:"-"`
	FeedbacksJSON    string              `json:"-" gorm:"column:feedbacks;type:jsonb;default:'[]'"`
	FollowUp         string              `json:"followUp,omitempty" gorm:"type:text"`
	CreatedBy        string              `json:"createdBy,omitempty" gorm:"size:128"`
	CreatedAt        string              `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string              `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (Demo) TableName() string { return "demos" }

// POCCriterion POC 成功标准条目（#155）
type POCCriterion struct {
	Name          string `json:"name"`
	CriterionType string `json:"criterionType"` // function/performance/compatibility/data
	Target        string `json:"target"`
	Actual        string `json:"actual"`
	Passed        bool   `json:"passed"`
}

// POCProject POC 验证项目（#153-#164）
type POCProject struct {
	ID                  string         `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID       string         `json:"opportunityId" gorm:"size:64;not null;index"`
	Name                string         `json:"name" gorm:"size:256;not null"`
	Objective           string         `json:"objective,omitempty" gorm:"type:text"`
	Scope               string         `json:"scope,omitempty" gorm:"type:text"`
	SuccessCriteria     []POCCriterion `json:"successCriteria" gorm:"-"`
	SuccessCriteriaJSON string         `json:"-" gorm:"column:success_criteria;type:jsonb;default:'[]'"`
	StartDate           string         `json:"startDate,omitempty" gorm:"size:32"`
	EndDate             string         `json:"endDate,omitempty" gorm:"size:32"`
	Status              string         `json:"status" gorm:"size:16;default:planned"`
	PlanContent         string         `json:"planContent,omitempty" gorm:"type:text"`
	ReportContent       string         `json:"reportContent,omitempty" gorm:"type:text"`
	CustomerConfirm     string         `json:"customerConfirm" gorm:"size:16;default:pending"`
	ConfirmNote         string         `json:"confirmNote,omitempty" gorm:"type:text"`
	ConfirmedAt         string         `json:"confirmedAt,omitempty" gorm:"size:32"`
	NextIntent          string         `json:"nextIntent,omitempty" gorm:"size:32"`
	LaborCost           float64        `json:"laborCost" gorm:"type:decimal(12,2);default:0"`
	EnvCost             float64        `json:"envCost" gorm:"type:decimal(12,2);default:0"`
	LicenseCost         float64        `json:"licenseCost" gorm:"type:decimal(12,2);default:0"`
	TravelCost          float64        `json:"travelCost" gorm:"type:decimal(12,2);default:0"`
	TotalCost           float64        `json:"totalCost" gorm:"type:decimal(12,2);default:0"`
	EnvStatus           string         `json:"envStatus,omitempty" gorm:"size:16"` // none/provisioning/running/recycled
	EnvURL              string         `json:"envUrl,omitempty" gorm:"size:256"`
	DeployedAt          string         `json:"deployedAt,omitempty" gorm:"size:32"`
	EnvExpireAt         string         `json:"envExpireAt,omitempty" gorm:"size:32"`
	RecycledAt          string         `json:"recycledAt,omitempty" gorm:"size:32"`
	OwnerID             string         `json:"ownerId,omitempty" gorm:"size:64"`
	OwnerName           string         `json:"ownerName,omitempty" gorm:"size:128"`
	CreatedAt           string         `json:"createdAt" gorm:"size:32"`
	UpdatedAt           string         `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (POCProject) TableName() string { return "poc_projects" }

// POCIssue POC 过程问题（#159）
type POCIssue struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	POCID        string `json:"pocId" gorm:"column:poc_id;size:64;not null;index"`
	Title        string `json:"title" gorm:"size:256;not null"`
	Description  string `json:"description,omitempty" gorm:"type:text"`
	Severity     string `json:"severity" gorm:"size:16;default:normal"`
	ImpactScope  string `json:"impactScope,omitempty" gorm:"type:text"`
	Workaround   string `json:"workaround,omitempty" gorm:"type:text"`
	AssigneeID   string `json:"assigneeId,omitempty" gorm:"size:64"`
	AssigneeName string `json:"assigneeName,omitempty" gorm:"size:128"`
	Status       string `json:"status" gorm:"size:16;default:open"`
	Resolution   string `json:"resolution,omitempty" gorm:"type:text"`
	ResolvedAt   string `json:"resolvedAt,omitempty" gorm:"size:32"`
	CreatedAt    string `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (POCIssue) TableName() string { return "poc_issues" }

// TechActionItem 技术交流待办条目（#168）
type TechActionItem struct {
	Action string `json:"action"`
	Owner  string `json:"owner"`
	Due    string `json:"due"`
}

// TechExchange 技术交流/纪要（#165-#170）
type TechExchange struct {
	ID              string           `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID   string           `json:"opportunityId" gorm:"size:64;not null;index"`
	ExchangeType    string           `json:"exchangeType" gorm:"size:32;default:meeting"`
	Topic           string           `json:"topic" gorm:"size:256;not null"`
	Content         string           `json:"content,omitempty" gorm:"type:text"`
	Conclusions     string           `json:"conclusions,omitempty" gorm:"type:text"`
	Concerns        string           `json:"concerns,omitempty" gorm:"type:text"`
	ActionItems     []TechActionItem `json:"actionItems" gorm:"-"`
	ActionItemsJSON string           `json:"-" gorm:"column:action_items;type:jsonb;default:'[]'"`
	Participants    string           `json:"participants,omitempty" gorm:"size:512"`
	ExchangedAt     string           `json:"exchangedAt,omitempty" gorm:"size:32"`
	RecordedBy      string           `json:"recordedBy,omitempty" gorm:"size:128"`
	CreatedAt       string           `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string           `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (TechExchange) TableName() string { return "tech_exchanges" }

// TechQuestion 技术答疑与客户疑虑（#167/#169/#205）
type TechQuestion struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID string `json:"opportunityId,omitempty" gorm:"size:64;index"`
	QuestionType  string `json:"questionType" gorm:"size:32;default:technical"`
	Question      string `json:"question" gorm:"type:text;not null"`
	Answer        string `json:"answer,omitempty" gorm:"type:text"`
	Reference     string `json:"reference,omitempty" gorm:"type:text"`
	Source        string `json:"source" gorm:"size:32;default:exchange"`
	AssigneeID    string `json:"assigneeId,omitempty" gorm:"size:64"`
	AssigneeName  string `json:"assigneeName,omitempty" gorm:"size:128"`
	DueDate       string `json:"dueDate,omitempty" gorm:"size:32"`
	Status        string `json:"status" gorm:"size:16;default:open"`
	Resolved      bool   `json:"resolved" gorm:"default:false"`
	AnsweredAt    string `json:"answeredAt,omitempty" gorm:"size:32"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (TechQuestion) TableName() string { return "tech_questions" }

// OpportunityPrediction records weighted forecast entries
type OpportunityPrediction struct {
	ID             string  `json:"id" gorm:"primaryKey;size:64"`
	Period         string  `json:"period" gorm:"size:16;not null;index"`
	OpportunityID  string  `json:"opportunityId,omitempty" gorm:"size:64"`
	WeightedAmount float64 `json:"weightedAmount" gorm:"type:decimal(12,2)"`
	TargetAmount   float64 `json:"targetAmount" gorm:"type:decimal(12,2)"`
	AchievedRate   float64 `json:"achievedRate" gorm:"type:decimal(5,2)"`
	AccuracyRate   float64 `json:"accuracyRate" gorm:"type:decimal(5,2)"`
	Note           string  `json:"note,omitempty" gorm:"type:text"`
	CreatedAt      string  `json:"createdAt" gorm:"size:32"`
}

func (OpportunityPrediction) TableName() string { return "opportunity_predictions" }

// OpportunityReview 商机评审会
type OpportunityReview struct {
	ID                 string           `json:"id" gorm:"primaryKey;size:64"`
	Title              string           `json:"title" gorm:"size:256;not null"` // 评审会主题
	Period             string           `json:"period" gorm:"size:16;index"`    // 周期 (2026-08 / 2026-W32)
	ReviewDate         string           `json:"reviewDate" gorm:"size:32"`      // 评审日期
	Organizer          string           `json:"organizer" gorm:"size:128"`      // 组织者
	OrganizerID        string           `json:"organizerId,omitempty" gorm:"size:64"`
	AttendeeIDs        []string         `json:"attendeeIds" gorm:"-"` // 参会人
	AttendeeIDsJSON    string           `json:"-" gorm:"column:attendee_ids;type:jsonb;default:'[]'"`
	OpportunityIDs     []string         `json:"opportunityIds" gorm:"-"` // 评审的商机列表
	OpportunityIDsJSON string           `json:"-" gorm:"column:opportunity_ids;type:jsonb;default:'[]'"`
	Status             string           `json:"status" gorm:"size:32;default:draft;index"` // draft/scheduled/in_progress/completed/cancelled
	Summary            string           `json:"summary,omitempty" gorm:"type:text"`        // 评审总结
	Decisions          []ReviewDecision `json:"decisions" gorm:"-"`                        // 评审决议
	DecisionsJSON      string           `json:"-" gorm:"column:decisions;type:jsonb;default:'[]'"`
	Remark             string           `json:"remark,omitempty"`
	CreatedAt          string           `json:"createdAt" gorm:"size:32"`
	UpdatedAt          string           `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (OpportunityReview) TableName() string { return "opportunity_reviews" }

// ReviewDecision 评审决议
type ReviewDecision struct {
	OpportunityID string `json:"opportunityId"`
	OppName       string `json:"oppName"`
	Decision      string `json:"decision"` // advance/hold/close/escalate/resource
	Note          string `json:"note"`
	Owner         string `json:"owner"`    // 责任人
	Deadline      string `json:"deadline"` // 跟进期限
}

// RevenueForecast 收入预测（按月/季度汇总）
type RevenueForecast struct {
	ID             string  `json:"id" gorm:"primaryKey;size:64"`
	Period         string  `json:"period" gorm:"size:16;not null;index"`               // 2026-08 / 2026-Q3
	ForecastType   string  `json:"forecastType" gorm:"size:32;default:monthly"`        // monthly/quarterly
	CommitAmount   float64 `json:"commitAmount" gorm:"type:decimal(14,2);default:0"`   // 承诺金额（高概率）
	BestCaseAmount float64 `json:"bestCaseAmount" gorm:"type:decimal(14,2);default:0"` // 最佳情况
	PipelineAmount float64 `json:"pipelineAmount" gorm:"type:decimal(14,2);default:0"` // 管道总额
	WeightedAmount float64 `json:"weightedAmount" gorm:"type:decimal(14,2);default:0"` // 加权金额
	TargetAmount   float64 `json:"targetAmount" gorm:"type:decimal(14,2);default:0"`   // 目标金额
	ClosedAmount   float64 `json:"closedAmount" gorm:"type:decimal(14,2);default:0"`   // 已关闭金额
	OwnerID        string  `json:"ownerId,omitempty" gorm:"size:64;index"`             // 为空表示全公司
	OwnerName      string  `json:"ownerName,omitempty" gorm:"size:128"`
	Note           string  `json:"note,omitempty" gorm:"type:text"`
	CreatedAt      string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string  `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (RevenueForecast) TableName() string { return "revenue_forecasts" }

// Contract represents a contract entity
type Contract struct {
	ID                    string      `json:"id" gorm:"primaryKey;size:64"`
	Code                  string      `json:"code" gorm:"size:64;index"`
	Name                  string      `json:"name" gorm:"size:256;not null"`
	CustomerID            string      `json:"customerId" gorm:"size:64;index"`
	CustomerName          string      `json:"customerName,omitempty" gorm:"size:256"`
	Amount                float64     `json:"amount" gorm:"type:decimal(14,2);default:0"`
	Status                string      `json:"status" gorm:"size:32;index"`
	Owner                 string      `json:"owner" gorm:"size:128"`
	OwnerID               string      `json:"ownerId,omitempty" gorm:"size:64;index"`
	OpportunityID         string      `json:"opportunityId,omitempty" gorm:"size:64;index"`                                         // 来源商机（赢单自动生成时回填）
	RenewalFromContractID string      `json:"renewalFromContractId,omitempty" gorm:"column:renewal_from_contract_id;size:64;index"` // Sprint4 L9：续约合同关联的原合同
	Terms                 string      `json:"terms,omitempty" gorm:"type:text"`                                                     // 合同条款文本（供规则版审查）
	PaymentProgress       int         `json:"paymentProgress" gorm:"default:0"`                                                     // 回款进度 0-100（回款核销自动更新，数据流步骤6）
	SignDate              string      `json:"signDate,omitempty" gorm:"size:32"`
	StartDate             string      `json:"startDate,omitempty" gorm:"size:32"`
	EndDate               string      `json:"endDate,omitempty" gorm:"size:32"`
	CreatedAt             string      `json:"createdAt" gorm:"size:32"`
	Milestones            []Milestone `json:"milestones" gorm:"-"`
	MilestonesJSON        string      `json:"-" gorm:"column:milestones;type:jsonb;default:'[]'"`
	Documents             []Document  `json:"documents" gorm:"-"`
	DocumentsJSON         string      `json:"-" gorm:"column:documents;type:jsonb;default:'[]'"`
	ShippingMethod        string      `json:"shippingMethod,omitempty" gorm:"size:32"`                   // #288 express/courier/electronic
	TrackingNo            string      `json:"trackingNo,omitempty" gorm:"size:128"`                      // #288 快递单号
	ShippedAt             string      `json:"shippedAt,omitempty" gorm:"size:32"`                        // #288 寄送时间
	ScanFileURL           string      `json:"scanFileUrl,omitempty" gorm:"size:512"`                     // #292 签署扫描件
	SignMethod            string      `json:"signMethod,omitempty" gorm:"size:32"`                       // Sprint3 L3：offline_seal 线下用印 / electronic 电子签
	ESignFlowID           string      `json:"esignFlowId,omitempty" gorm:"column:esign_flow_id;size:64"` // 电子签流程号（esign.Provider）
	ESignStatus           string      `json:"esignStatus,omitempty" gorm:"column:esign_status;size:16"`  // signing 签署中 / completed 已完成
	SignedFileURL         string      `json:"signedFileUrl,omitempty" gorm:"size:512"`                   // 电子签完成后的签署文件 URL
	ArchiveLocation       string      `json:"archiveLocation,omitempty" gorm:"size:256"`                 // #296 纸质归档位置
	ExpiryRemindStage     string      `json:"expiryRemindStage,omitempty" gorm:"size:8"`                 // A8-06 到期提醒幂等标记
	RenewalOppCreated     bool        `json:"renewalOppCreated" gorm:"default:false"`                    // A12-01 已自动建续约商机
	RenewalTaskCreated    bool        `json:"renewalTaskCreated" gorm:"default:false"`                   // A12-02 已自动建续约跟进任务
	ESignExpireAt         string      `json:"esignExpireAt,omitempty" gorm:"size:32"`                    // 电子签流程过期时间
	ESignURL              string      `json:"esignUrl,omitempty" gorm:"size:512"`                        // 电子签签署链接
	SentBackRemindStage   string      `json:"sentBackRemindStage,omitempty" gorm:"size:8"`               // 纸质签署回收提醒阶段（7/14/escalated）
}

func (Contract) TableName() string { return "contracts" }

// ContractRuleItem 规则版审查单条结果（L1 规则引擎，无 AI 依赖）
type ContractRuleItem struct {
	Rule     string `json:"rule"`     // 规则名
	Severity string `json:"severity"` // risk 风险 / warning 警告 / info 提示
	Passed   bool   `json:"passed"`   // 是否通过
	Message  string `json:"message"`  // 结论说明
}

// ContractRuleReview 合同规则版审查记录
type ContractRuleReview struct {
	ID           string             `json:"id" gorm:"primaryKey;size:64"`
	ContractID   string             `json:"contractId" gorm:"size:64;index"`
	RiskLevel    string             `json:"riskLevel" gorm:"size:16"` // high/medium/low/none
	RiskCount    int                `json:"riskCount" gorm:"default:0"`
	WarningCount int                `json:"warningCount" gorm:"default:0"`
	Items        []ContractRuleItem `json:"items" gorm:"-"`
	ItemsJSON    string             `json:"-" gorm:"column:items;type:jsonb;default:'[]'"`
	ReviewerID   string             `json:"reviewerId" gorm:"size:64"`
	ReviewerName string             `json:"reviewerName" gorm:"size:128"`
	ReviewedAt   string             `json:"reviewedAt" gorm:"size:32"`
	CreatedAt    string             `json:"createdAt" gorm:"size:32"`
}

func (ContractRuleReview) TableName() string { return "contract_rule_reviews" }

// ContractComparisonResult 合同与模板比对结果（AI 审查增强）
type ContractComparisonResult struct {
	TemplateID      string   `json:"templateId"`
	TemplateName    string   `json:"templateName"`
	MissingClauses  []string `json:"missingClauses"`  // 模板中有但合同中缺失的条款
	ModifiedClauses []string `json:"modifiedClauses"` // 与模板不一致的条款
	AddedClauses    []string `json:"addedClauses"`    // 合同中有但模板中没有的额外条款
	RiskLevel       string   `json:"riskLevel"`       // high/medium/low/none
	Summary         string   `json:"summary"`
	GeneratedBy     string   `json:"generatedBy"`
	GeneratedAt     string   `json:"generatedAt"`
}

// Milestone represents a payment milestone
type Milestone struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Amount int    `json:"amount"`
	Date   string `json:"date"`
	Status string `json:"status"`
}

// Document represents an attached document
type Document struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Size string `json:"size"`
}

// Todo represents a task/todo item
type Todo struct {
	ID      string `json:"id" gorm:"primaryKey;size:64"`
	UserID  string `json:"userId,omitempty" gorm:"size:64;index"`
	Text    string `json:"text" gorm:"size:1024;not null"`
	Due     string `json:"due" gorm:"size:64"`
	Overdue bool   `json:"overdue" gorm:"default:false"`
	Done    bool   `json:"done" gorm:"default:false"`
	// PL4：待办类型与资源关联，使"开票条件核对"等系统待办可被追踪、去重、按资源检索。
	// 历史个人待办这些列为空，行为不变。
	Type         string `json:"type,omitempty" gorm:"size:32;index"`          // 如 billing_check
	ResourceType string `json:"resourceType,omitempty" gorm:"size:32;index"` // 如 project_acceptance
	ResourceID   string `json:"resourceId,omitempty" gorm:"size:64;index"`
}

// Todo 类型字典（PL4）
const (
	TodoTypeBillingCheck = "billing_check" // 验收通过后的开票条件核对待办
)

func (Todo) TableName() string { return "todos" }

// Activity represents an activity log entry
type Activity struct {
	ID     string `json:"id" gorm:"primaryKey;size:64"`
	UserID string `json:"userId,omitempty" gorm:"size:64;index"`
	Type   string `json:"type" gorm:"size:32"`
	Icon   string `json:"icon" gorm:"size:16"`
	Text   string `json:"text" gorm:"size:1024"`
	Time   string `json:"time" gorm:"size:64"`
}

func (Activity) TableName() string { return "activities" }

// Approval represents an approval item with workflow support
type Approval struct {
	ID              string    `json:"id" gorm:"primaryKey;size:64"`
	Title           string    `json:"title" gorm:"size:256;not null"`
	Desc            string    `json:"desc" gorm:"size:1024"`
	Status          string    `json:"status" gorm:"size:32;index;default:pending"` // pending / approved / rejected
	Type            string    `json:"type" gorm:"size:32"`                         // opportunity_stage / contract_sign / discount / custom
	ResourceID      string    `json:"resourceId" gorm:"size:64;index"`             // related business object ID
	ResourceType    string    `json:"resourceType" gorm:"size:32"`                 // opportunity / contract
	ApplicantID     string    `json:"applicantId" gorm:"size:64"`
	ApplicantName   string    `json:"applicantName" gorm:"size:128"`
	ApproverID      string    `json:"approverId" gorm:"size:64"`
	ApproverName    string    `json:"approverName" gorm:"size:128"`
	Comment         string    `json:"comment" gorm:"size:1024"`             // approval/rejection comment
	Payload         string    `json:"payload" gorm:"type:text"`             // JSON payload for business action (e.g. target stage)
	TimeoutNotified bool      `json:"timeoutNotified" gorm:"default:false"` // A6-03 超时 48h 提醒已发（兼容旧字段）
	TimeoutStage    string    `json:"timeoutStage" gorm:"size:8;default:''"` // 当前节点的分级超时阶段
	FlowID          string    `json:"flowId,omitempty" gorm:"size:64"`
	FlowSnapshot    string    `json:"-" gorm:"type:text"` // 启动时选中的定义，避免运行中重新猜流程
	ActiveNodeKey   string    `json:"activeNodeKey,omitempty" gorm:"size:64"`
	ActiveSince     *time.Time `json:"activeSince,omitempty"`
	ReconcileRetries int       `json:"reconcileRetries" gorm:"default:0"` // 对账重试次数（A8 终态原子性兜底）
	CreatedAt       time.Time `json:"createdAt" gorm:"autoCreateTime"`
	UpdatedAt       time.Time `json:"updatedAt" gorm:"autoUpdateTime"`
}

func (Approval) TableName() string { return "approvals" }

// ApprovalFlow 审批流程定义（多级/条件分支）
type ApprovalFlow struct {
	ID           string             `json:"id" gorm:"primaryKey;size:64"`
	Name         string             `json:"name" gorm:"size:128;not null"`
	Code         string             `json:"code" gorm:"size:64;uniqueIndex"`   // contract_sign/discount/opp_stage/custom
	ResourceType string             `json:"resourceType" gorm:"size:32;index"` // contract/opportunity/quotation/order
	Description  string             `json:"description,omitempty"`
	Nodes        []ApprovalFlowNode `json:"nodes" gorm:"-"` // 审批节点定义
	NodesJSON    string             `json:"-" gorm:"column:nodes;type:jsonb;default:'[]'"`
	IsActive     bool               `json:"isActive" gorm:"default:true;index"`
	Priority     int                `json:"priority" gorm:"default:100"`         // 数字越小优先级越高
	Condition    string             `json:"condition,omitempty" gorm:"size:512"` // 触发条件（如 "amount > 1000000"）
	CreatedBy    string             `json:"createdBy" gorm:"size:64"`
	CreatedAt    string             `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string             `json:"updatedAt" gorm:"size:32"`
}

func (ApprovalFlow) TableName() string { return "approval_flows" }

// ApprovalFlowNode 审批流程节点定义
type ApprovalFlowNode struct {
	Key           string   `json:"key"`                    // 节点 key
	Name          string   `json:"name"`                   // 节点名称
	ApproverType  string   `json:"approverType"`           // user/role/dept_leader/dynamic
	ApproverIDs   []string `json:"approverIds"`            // 审批人 ID 列表
	ApproverRole  string   `json:"approverRole,omitempty"` // 角色 code
	Mode          string   `json:"mode"`                   // any（任签）/ all（会签）/ sequential（顺序）
	AllowDelegate bool     `json:"allowDelegate"`          // 允许委托
	AllowAddSign  bool     `json:"allowAddSign"`           // 允许加签
	TimeoutHours  int      `json:"timeoutHours,omitempty"` // 超时时间
	AutoAction    string   `json:"autoAction,omitempty"`   // 超时动作：approve/reject/remind
	Condition     string   `json:"condition,omitempty"`    // 节点生效条件（如 "amount > 500000"）
	Sort          int      `json:"sort"`
}

// ApprovalStep 审批步骤实例（具体审批的多级进度）
type ApprovalStep struct {
	ID              string `json:"id" gorm:"primaryKey;size:64"`
	ApprovalID      string `json:"approvalId" gorm:"size:64;not null;index"` // 关联 approvals.id
	NodeKey         string `json:"nodeKey" gorm:"size:64"`
	NodeName        string `json:"nodeName" gorm:"size:128"`
	ApproverID      string `json:"approverId" gorm:"size:64;index"`
	ApproverName    string `json:"approverName" gorm:"size:128"`
	Status          string `json:"status" gorm:"size:32;default:pending;index"` // pending/approved/rejected/skipped/delegated
	Action          string `json:"action,omitempty" gorm:"size:32"`             // approve/reject/delegate/add_sign
	Comment         string `json:"comment,omitempty"`
	DelegatedTo     string `json:"delegatedTo,omitempty" gorm:"size:64"` // 被委托人 ID
	DelegatedToName string `json:"delegatedToName,omitempty" gorm:"size:128"`
	Sort            int    `json:"sort" gorm:"default:0"`
	ActedAt         string `json:"actedAt,omitempty" gorm:"size:32"`
	ActivatedAt     *time.Time `json:"activatedAt,omitempty"`
	CreatedAt       string `json:"createdAt" gorm:"size:32"`
}

func (ApprovalStep) TableName() string { return "approval_steps" }

// ApprovalDelegate 审批委托规则
type ApprovalDelegate struct {
	ID             string `json:"id" gorm:"primaryKey;size:64"`
	DelegatorID    string `json:"delegatorId" gorm:"size:64;not null;index"` // 委托人
	DelegatorName  string `json:"delegatorName" gorm:"size:128"`
	DelegateToID   string `json:"delegateToId" gorm:"size:64;not null"` // 被委托人
	DelegateToName string `json:"delegateToName" gorm:"size:128"`
	StartTime      string `json:"startTime" gorm:"size:32;not null"`
	EndTime        string `json:"endTime" gorm:"size:32;not null"`
	Scope          string `json:"scope" gorm:"size:32;default:all"`  // all / flow_code
	FlowCode       string `json:"flowCode,omitempty" gorm:"size:64"` // 限定特定流程
	Reason         string `json:"reason,omitempty" gorm:"size:256"`
	IsActive       bool   `json:"isActive" gorm:"default:true;index"`
	CreatedAt      string `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string `json:"updatedAt" gorm:"size:32"`
}

func (ApprovalDelegate) TableName() string { return "approval_delegates" }

// OpportunityStage defines a stage in the opportunity pipeline
type OpportunityStage struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Probability int    `json:"probability"` // default win probability
	Color       string `json:"color"`
	Sort        int    `json:"sort"`
	IsTerminal  bool   `json:"isTerminal"` // closed_won / closed_lost are terminal
	StdCode     string `json:"stdCode"`    // LTC 标准阶段对齐（S1-S8，阶段4）
	StdLabel    string `json:"stdLabel"`   // 标准阶段名称
}

// GetOpportunityStages returns the defined opportunity pipeline stages
func GetOpportunityStages() []OpportunityStage {
	return []OpportunityStage{
		{Key: "discovery", Label: "发现", Probability: 20, Color: "#8b5cf6", Sort: 1, IsTerminal: false, StdCode: "S1", StdLabel: "线索验证/商机发现"},
		{Key: "qualification", Label: "确认", Probability: 40, Color: "#3b82f6", Sort: 2, IsTerminal: false, StdCode: "S2", StdLabel: "需求确认与引导"},
		{Key: "proposal", Label: "方案", Probability: 60, Color: "#06b6d4", Sort: 3, IsTerminal: false, StdCode: "S3-S4", StdLabel: "方案制定/标前引导"},
		{Key: "negotiation", Label: "谈判", Probability: 80, Color: "#f59e0b", Sort: 4, IsTerminal: false, StdCode: "S5-S6", StdLabel: "报价谈判/合同签订"},
		{Key: "closed_won", Label: "赢单", Probability: 100, Color: "#10b981", Sort: 5, IsTerminal: true, StdCode: "S7", StdLabel: "赢单移交交付"},
		{Key: "closed_lost", Label: "输单", Probability: 0, Color: "#ef4444", Sort: 6, IsTerminal: true, StdCode: "-", StdLabel: "输单复盘"},
	}
}

// AuditLog represents a user action audit record
type AuditLog struct {
	ID         uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID     string    `json:"userId" gorm:"size:64;index"`
	Username   string    `json:"username" gorm:"size:64"`
	Action     string    `json:"action" gorm:"size:16"`
	Method     string    `json:"method" gorm:"size:8"`
	Path       string    `json:"path" gorm:"size:256"`
	Resource   string    `json:"resource" gorm:"size:64"`
	ResourceID string    `json:"resourceId,omitempty" gorm:"size:64"`
	IP         string    `json:"ip" gorm:"size:64"`
	Status     int       `json:"status" gorm:"default:200"`
	Detail     string    `json:"detail,omitempty" gorm:"size:512"`
	CreatedAt  time.Time `json:"createdAt" gorm:"index"`
}

func (AuditLog) TableName() string { return "audit_logs" }

// VisitRecord represents a customer visit/meeting record
type VisitRecord struct {
	ID            string   `json:"id" gorm:"primaryKey;size:64"`
	CustomerID    string   `json:"customerId" gorm:"size:64;index;not null"`
	CustomerName  string   `json:"customerName" gorm:"size:256"`
	Date          string   `json:"date" gorm:"size:32;not null"`
	Type          string   `json:"type" gorm:"size:32;default:visit"` // visit/meeting/call/demo
	Purpose       string   `json:"purpose" gorm:"size:512"`
	Participants  string   `json:"participants" gorm:"size:512"` // comma-separated names
	Content       string   `json:"content" gorm:"type:text"`
	Feedback      string   `json:"feedback,omitempty" gorm:"size:1024"`
	NextStep      string   `json:"nextStep,omitempty" gorm:"size:512"`
	NextDate      string   `json:"nextDate,omitempty" gorm:"size:32"`
	Location      string   `json:"location,omitempty" gorm:"size:256"`
	GPSLat        string   `json:"gpsLat,omitempty" gorm:"size:32"` // sign-in latitude
	GPSLng        string   `json:"gpsLng,omitempty" gorm:"size:32"` // sign-in longitude
	Photos        []string `json:"photos" gorm:"-"`
	PhotosJSON    string   `json:"-" gorm:"column:photos;type:jsonb;default:'[]'"`
	OpportunityID string   `json:"opportunityId,omitempty" gorm:"size:64"` // related opportunity
	OwnerID       string   `json:"ownerId,omitempty" gorm:"size:64;index"`
	Owner         string   `json:"owner" gorm:"size:128"`
	CreatedAt     string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string   `json:"updatedAt" gorm:"size:32"`
}

func (VisitRecord) TableName() string { return "visit_records" }

// VisitPlan 客户拜访计划
type VisitPlan struct {
	ID                   string   `json:"id" gorm:"primaryKey;size:64"`
	CustomerID           string   `json:"customerId" gorm:"size:64;index;not null"`
	CustomerName         string   `json:"customerName,omitempty" gorm:"size:256"`
	Title                string   `json:"title" gorm:"size:256;not null"`            // 拜访主题
	PlannedDate          string   `json:"plannedDate" gorm:"size:32;not null;index"` // 计划日期
	PlannedTime          string   `json:"plannedTime,omitempty" gorm:"size:16"`      // 计划时间段
	Type                 string   `json:"type" gorm:"size:32;default:visit"`         // visit/meeting/demo/inspection
	Purpose              string   `json:"purpose,omitempty" gorm:"size:512"`         // 拜访目的
	AttendeeIDs          []string `json:"attendeeIds" gorm:"-"`                      // 我方参与人
	AttendeeIDsJSON      string   `json:"-" gorm:"column:attendee_ids;type:jsonb;default:'[]'"`
	CustomerContacts     []string `json:"customerContacts" gorm:"-"` // 客户方联系人
	CustomerContactsJSON string   `json:"-" gorm:"column:customer_contacts;type:jsonb;default:'[]'"`
	Location             string   `json:"location,omitempty" gorm:"size:256"`
	Agenda               string   `json:"agenda,omitempty" gorm:"type:text"`           // 议程
	Status               string   `json:"status" gorm:"size:32;default:planned;index"` // planned/approved/ongoing/completed/cancelled
	ApprovalStatus       string   `json:"approvalStatus,omitempty" gorm:"size:32"`     // pending/approved/rejected
	ApproverID           string   `json:"approverId,omitempty" gorm:"size:64"`
	ApproverName         string   `json:"approverName,omitempty" gorm:"size:128"`
	ApprovedAt           string   `json:"approvedAt,omitempty" gorm:"size:32"`
	VisitRecordID        string   `json:"visitRecordId,omitempty" gorm:"size:64"` // 关联的实际拜访记录
	OpportunityID        string   `json:"opportunityId,omitempty" gorm:"size:64"`
	OwnerID              string   `json:"ownerId,omitempty" gorm:"size:64;index"`
	Owner                string   `json:"owner" gorm:"size:128"`
	Remark               string   `json:"remark,omitempty"`
	VisitRemindSent      bool     `json:"visitRemindSent" gorm:"default:false"` // 到期前提醒已发送（#452 幂等标记）
	CreatedAt            string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt            string   `json:"updatedAt" gorm:"size:32"`
}

func (VisitPlan) TableName() string { return "visit_plans" }

// CustomerCare 客户关怀
type CustomerCare struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	CustomerID    string `json:"customerId" gorm:"size:64;index;not null"`
	CustomerName  string `json:"customerName,omitempty" gorm:"size:256"`
	ContactID     string `json:"contactId,omitempty" gorm:"size:64"` // 关联联系人
	ContactName   string `json:"contactName,omitempty" gorm:"size:128"`
	CareType      string `json:"careType" gorm:"size:32;not null;index"` // festival/birthday/visit/event/anniversary/custom
	Title         string `json:"title" gorm:"size:256;not null"`
	Description   string `json:"description,omitempty" gorm:"type:text"`
	PlannedDate   string `json:"plannedDate" gorm:"size:32;not null;index"`   // 计划日期
	CompletedDate string `json:"completedDate,omitempty" gorm:"size:32"`      // 完成日期
	Status        string `json:"status" gorm:"size:32;default:pending;index"` // pending/in_progress/completed/cancelled
	Priority      string `json:"priority" gorm:"size:16;default:normal"`      // low/normal/high
	OwnerID       string `json:"ownerId,omitempty" gorm:"size:64;index"`
	Owner         string `json:"owner,omitempty" gorm:"size:128"`
	Result        string `json:"result,omitempty" gorm:"type:text"`       // 执行结果
	Feedback      string `json:"feedback,omitempty" gorm:"type:text"`     // 客户反馈
	RecurringType string `json:"recurringType,omitempty" gorm:"size:16"`  // none/yearly/monthly/weekly
	RecurringRule string `json:"recurringRule,omitempty" gorm:"size:128"` // 例如 "每年春节前7天"
	Remark        string `json:"remark,omitempty"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string `json:"updatedAt" gorm:"size:32"`
}

func (CustomerCare) TableName() string { return "customer_cares" }

// ============================================================
// Phase 1: 招投标管理 (Bidding & Tendering)
// ============================================================

type BidProject struct {
	ID                   string                 `json:"id" gorm:"primaryKey;size:64"`
	BidNumber            string                 `json:"bidNumber" gorm:"size:64;uniqueIndex"`
	Title                string                 `json:"title" gorm:"size:256;not null"`
	CustomerID           string                 `json:"customerId,omitempty" gorm:"size:64;index"`
	OpportunityID        string                 `json:"opportunityId,omitempty" gorm:"size:64;index"`
	TenderType           string                 `json:"tenderType,omitempty" gorm:"size:32"`
	TenderAgency         string                 `json:"tenderAgency,omitempty" gorm:"size:256"`
	BudgetAmount         float64                `json:"budgetAmount,omitempty" gorm:"type:decimal(14,2)"`
	DepositAmount        float64                `json:"depositAmount,omitempty" gorm:"type:decimal(14,2)"`
	BidDeadline          string                 `json:"bidDeadline,omitempty" gorm:"size:32"`
	OpenBidTime          string                 `json:"openBidTime,omitempty" gorm:"size:32"`
	BidLocation          string                 `json:"bidLocation,omitempty" gorm:"size:256"`
	Status               string                 `json:"status" gorm:"size:32;default:draft;index"`
	Decision             string                 `json:"decision,omitempty" gorm:"size:16"`
	DecisionReason       string                 `json:"decisionReason,omitempty"`
	BidAmount            float64                `json:"bidAmount,omitempty" gorm:"type:decimal(14,2)"`
	WinAmount            float64                `json:"winAmount,omitempty" gorm:"type:decimal(14,2)"`
	WinNoticeNo          string                 `json:"winNoticeNo,omitempty" gorm:"size:128"`
	WinDate              string                 `json:"winDate,omitempty" gorm:"size:32"`
	ContractID           string                 `json:"contractId,omitempty" gorm:"column:contract_id;size:64;index"` // L1 中标→合同回写
	LostReason           string                 `json:"lostReason,omitempty"`
	OwnerID              string                 `json:"ownerId,omitempty" gorm:"size:64"`
	TeamMembers          []string               `json:"teamMembers" gorm:"-"`
	TeamMembersJSON      string                 `json:"-" gorm:"column:team_members;type:jsonb;default:'[]'"`
	TenderFileURL        string                 `json:"tenderFileUrl,omitempty" gorm:"size:512"`
	Interpretation       map[string]interface{} `json:"interpretation" gorm:"-"`
	InterpretationJSON   string                 `json:"-" gorm:"column:interpretation;type:jsonb;default:'{}'"`
	SubmitMethod         string                 `json:"submitMethod,omitempty" gorm:"size:32"`       // #240 onsite/mail/electronic
	SubmittedAt          string                 `json:"submittedAt,omitempty" gorm:"size:32"`        // #240 递交时间
	ReceiptNo            string                 `json:"receiptNo,omitempty" gorm:"size:128"`         // #242 投标回执号
	Retrospective        string                 `json:"retrospective,omitempty" gorm:"type:text"`    // #259 投标复盘
	ArchivedAt           string                 `json:"archivedAt,omitempty" gorm:"size:32"`         // #257 归档时间
	DeadlineRemindStage  string                 `json:"deadlineRemindStage,omitempty" gorm:"size:8"` // A7-03 截止提醒幂等标记
	GuaranteeRemindCount int                    `json:"guaranteeRemindCount" gorm:"default:0"`       // 保证金退还复提醒次数
	GuaranteeRemindAt    string                 `json:"guaranteeRemindAt,omitempty" gorm:"size:32"`  // 保证金最近一次提醒时间
	IsConsortium         bool                   `json:"isConsortium" gorm:"default:false"`           // 是否联合体投标
	ConsortiumRole       string                 `json:"consortiumRole,omitempty" gorm:"size:16"`     // 我方角色 lead/participant
	SecurityLevel        string                 `json:"securityLevel,omitempty" gorm:"size:16;default:internal"` // 项目级密级
	Remark               string                 `json:"remark,omitempty"`
	CreatedAt            string                 `json:"createdAt" gorm:"size:32"`
	UpdatedAt            string                 `json:"updatedAt" gorm:"size:32"`
}

func (BidProject) TableName() string { return "bid_projects" }

// BidTask 投标分工任务（#217/#218）
type BidTask struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	BidProjectID string `json:"bidProjectId" gorm:"size:64;not null;index"`
	Title        string `json:"title" gorm:"size:256;not null"`
	Chapter      string `json:"chapter,omitempty" gorm:"size:128"`
	AssigneeID   string `json:"assigneeId,omitempty" gorm:"size:64"`
	AssigneeName string `json:"assigneeName,omitempty" gorm:"size:128"`
	DueDate      string `json:"dueDate,omitempty" gorm:"size:32"`
	Status       string `json:"status" gorm:"size:16;default:pending;index"` // pending/in_progress/completed/overdue
	Note         string `json:"note,omitempty" gorm:"type:text"`
	CreatedAt    string `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string `json:"updatedAt" gorm:"size:32"`
}

func (BidTask) TableName() string { return "bid_tasks" }

// BidQuestion 投标答疑澄清（#220）
type BidQuestion struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	BidProjectID string `json:"bidProjectId" gorm:"size:64;not null;index"`
	Question     string `json:"question" gorm:"type:text;not null"`
	Category     string `json:"category,omitempty" gorm:"size:32;default:technical"` // technical/commercial/qualification/format/other
	Answer       string `json:"answer,omitempty" gorm:"type:text"`
	AnswerSource string `json:"answerSource,omitempty" gorm:"size:256"`
	DueDate      string `json:"dueDate,omitempty" gorm:"size:32"`
	Status       string `json:"status" gorm:"size:16;default:open;index"` // open/answered/closed
	CreatedAt    string `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string `json:"updatedAt" gorm:"size:32"`
}

func (BidQuestion) TableName() string { return "bid_questions" }

// BidResponseItem 应标矩阵条目（#221/#228）
type BidResponseItem struct {
	ID              string `json:"id" gorm:"primaryKey;size:64"`
	BidProjectID    string `json:"bidProjectId" gorm:"size:64;not null;index"`
	SeqNo           int    `json:"seqNo" gorm:"default:0"`
	Requirement     string `json:"requirement" gorm:"type:text;not null"`
	ReqType         string `json:"reqType,omitempty" gorm:"size:16;default:normal"`    // mandatory/bonus/normal
	ResponseType    string `json:"responseType,omitempty" gorm:"size:16;default:full"` // full/exceed/deviate
	ResponseContent string `json:"responseContent,omitempty" gorm:"type:text"`
	DeviationNote   string `json:"deviationNote,omitempty" gorm:"type:text"` // #228 偏离说明
	Chapter         string `json:"chapter,omitempty" gorm:"size:128"`
	OwnerName       string `json:"ownerName,omitempty" gorm:"size:128"`
	Status          string `json:"status" gorm:"size:16;default:pending;index"` // pending/responded/confirmed
	CreatedAt       string `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string `json:"updatedAt" gorm:"size:32"`
}

func (BidResponseItem) TableName() string { return "bid_response_items" }

type BidDocument struct {
	ID             string `json:"id" gorm:"primaryKey;size:64"`
	BidProjectID   string `json:"bidProjectId" gorm:"size:64;not null;index"`
	DocType        string `json:"docType,omitempty" gorm:"size:32;index"`
	Title          string `json:"title" gorm:"size:256;not null"`
	ContentSummary string `json:"contentSummary,omitempty"`
	FileURL        string `json:"fileUrl,omitempty" gorm:"size:512"`
	FileSize       int64  `json:"fileSize,omitempty"`
	Version        int    `json:"version" gorm:"default:1"`
	Status         string `json:"status" gorm:"size:32;default:draft"`
	AuthorID       string `json:"authorId,omitempty" gorm:"size:64"`
	ReviewerID     string `json:"reviewerId,omitempty" gorm:"size:64"`
	ReviewNotes    string `json:"reviewNotes,omitempty"`
	SortOrder      int    `json:"sortOrder" gorm:"default:0"`
	SecurityLevel  string `json:"securityLevel,omitempty" gorm:"size:16;default:internal"`
	WatermarkText  string `json:"watermarkText,omitempty" gorm:"size:256"`
	AccessControl  []string `json:"accessControl,omitempty" gorm:"-"`
	AccessCtrlJSON string `json:"-" gorm:"column:access_control;type:jsonb;default:'[]'"`
	DownloadAllowed bool  `json:"downloadAllowed" gorm:"default:true"`
	CreatedAt      string `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string `json:"updatedAt" gorm:"size:32"`
}

func (BidDocument) TableName() string { return "bid_documents" }

type BidReview struct {
	ID              string   `json:"id" gorm:"primaryKey;size:64"`
	BidProjectID    string   `json:"bidProjectId" gorm:"size:64;not null;index"`
	ReviewType      string   `json:"reviewType,omitempty" gorm:"size:32"`
	ReviewerID      string   `json:"reviewerId,omitempty" gorm:"size:64"`
	ReviewResult    string   `json:"reviewResult,omitempty" gorm:"size:32"`
	ReviewNotes     string   `json:"reviewNotes,omitempty"`
	IssuesFound     []string `json:"issuesFound" gorm:"-"`
	IssuesFoundJSON string   `json:"-" gorm:"column:issues_found;type:jsonb;default:'[]'"`
	ReviewedAt      string   `json:"reviewedAt,omitempty" gorm:"size:32"`
	CreatedAt       string   `json:"createdAt" gorm:"size:32"`
}

func (BidReview) TableName() string { return "bid_reviews" }

type BidGuarantee struct {
	ID           string  `json:"id" gorm:"primaryKey;size:64"`
	BidProjectID string  `json:"bidProjectId" gorm:"size:64;not null;index"`
	Amount       float64 `json:"amount" gorm:"type:decimal(14,2);not null"`
	PaymentType  string  `json:"paymentType,omitempty" gorm:"size:32"`
	PaymentDate  string  `json:"paymentDate,omitempty" gorm:"size:32"`
	ReceiptNo    string  `json:"receiptNo,omitempty" gorm:"size:128"`
	RefundStatus string  `json:"refundStatus" gorm:"size:32;default:pending"`
	RefundDate   string  `json:"refundDate,omitempty" gorm:"size:32"`
	RefundAmount float64 `json:"refundAmount,omitempty" gorm:"type:decimal(14,2)"`
	Remark       string  `json:"remark,omitempty"`
	CreatedAt    string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string  `json:"updatedAt" gorm:"size:32"`
}

func (BidGuarantee) TableName() string { return "bid_guarantees" }

type BidCompetitor struct {
	ID             string  `json:"id" gorm:"primaryKey;size:64"`
	BidProjectID   string  `json:"bidProjectId" gorm:"size:64;not null;index"`
	CompetitorName string  `json:"competitorName" gorm:"size:256;not null"`
	BidAmount      float64 `json:"bidAmount,omitempty" gorm:"type:decimal(14,2)"`
	IsWinner       bool    `json:"isWinner" gorm:"default:false"`
	Ranking        int     `json:"ranking,omitempty"`
	Advantage      string  `json:"advantage,omitempty"`
	Disadvantage   string  `json:"disadvantage,omitempty"`
	Remark         string  `json:"remark,omitempty"`
	CreatedAt      string  `json:"createdAt" gorm:"size:32"`
}

func (BidCompetitor) TableName() string { return "bid_competitors" }

type BidOpeningRecord struct {
	ID                 string   `json:"id" gorm:"primaryKey;size:64"`
	BidProjectID       string   `json:"bidProjectId" gorm:"size:64;not null;index"`
	OpeningTime        string   `json:"openingTime,omitempty" gorm:"size:32"`
	OpeningLocation    string   `json:"openingLocation,omitempty" gorm:"size:256"`
	Attendees          []string `json:"attendees" gorm:"-"`
	AttendeesJSON      string   `json:"-" gorm:"column:attendees;type:jsonb;default:'[]'"`
	OurRanking         int      `json:"ourRanking,omitempty"`
	OurScore           float64  `json:"ourScore,omitempty" gorm:"type:decimal(5,2)"`
	JudgeQuestions     []string `json:"judgeQuestions" gorm:"-"`
	JudgeQuestionsJSON string   `json:"-" gorm:"column:judge_questions;type:jsonb;default:'[]'"`
	OurAnswers         []string `json:"ourAnswers" gorm:"-"`
	OurAnswersJSON     string   `json:"-" gorm:"column:our_answers;type:jsonb;default:'[]'"`
	Remark             string   `json:"remark,omitempty"`
	CreatedAt          string   `json:"createdAt" gorm:"size:32"`
}

func (BidOpeningRecord) TableName() string { return "bid_opening_records" }

// ============================================================
// Phase 2: 合同签约增强 (Contract Enhancement)
// ============================================================

type ContractTemplate struct {
	ID                  string   `json:"id" gorm:"primaryKey;size:64"`
	Name                string   `json:"name" gorm:"size:256;not null"`
	Category            string   `json:"category,omitempty" gorm:"size:64;index"`
	TemplateContent     string   `json:"templateContent,omitempty"`
	Clauses             []string `json:"clauses" gorm:"-"`
	ClausesJSON         string   `json:"-" gorm:"column:clauses;type:jsonb;default:'[]'"`
	ApplicableScenarios string   `json:"applicableScenarios,omitempty"`
	Status              string   `json:"status" gorm:"size:32;default:active"`
	CreatorID           string   `json:"creatorId,omitempty" gorm:"size:64"`
	Version             int      `json:"version" gorm:"default:1"`
	CreatedAt           string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt           string   `json:"updatedAt" gorm:"size:32"`
}

func (ContractTemplate) TableName() string { return "contract_templates" }

type ContractClause struct {
	ID               string   `json:"id" gorm:"primaryKey;size:64"`
	ClauseName       string   `json:"clauseName" gorm:"size:256;not null"`
	ClauseCategory   string   `json:"clauseCategory,omitempty" gorm:"size:64;index"`
	ClauseContent    string   `json:"clauseContent" gorm:"not null"`
	RiskLevel        string   `json:"riskLevel,omitempty" gorm:"size:16"`
	RiskNotes        string   `json:"riskNotes,omitempty"`
	IsStandard       bool     `json:"isStandard" gorm:"default:true"`
	Alternatives     []string `json:"alternatives" gorm:"-"`
	AlternativesJSON string   `json:"-" gorm:"column:alternatives;type:jsonb;default:'[]'"`
	CreatedAt        string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string   `json:"updatedAt" gorm:"size:32"`
}

func (ContractClause) TableName() string { return "contract_clauses" }

type ContractReview struct {
	ID            string   `json:"id" gorm:"primaryKey;size:64"`
	ContractID    string   `json:"contractId" gorm:"size:64;not null;index"`
	ReviewType    string   `json:"reviewType,omitempty" gorm:"size:32"`
	ReviewerID    string   `json:"reviewerId,omitempty" gorm:"size:64"`
	ReviewResult  string   `json:"reviewResult,omitempty" gorm:"size:32"`
	ReviewNotes   string   `json:"reviewNotes,omitempty"`
	RiskItems     []string `json:"riskItems" gorm:"-"`
	RiskItemsJSON string   `json:"-" gorm:"column:risk_items;type:jsonb;default:'[]'"`
	ReviewedAt    string   `json:"reviewedAt,omitempty" gorm:"size:32"`
	CreatedAt     string   `json:"createdAt" gorm:"size:32"`
}

func (ContractReview) TableName() string { return "contract_reviews" }

type ContractChange struct {
	ID                string   `json:"id" gorm:"primaryKey;size:64"`
	ContractID        string   `json:"contractId" gorm:"size:64;not null;index"`
	ChangeType        string   `json:"changeType,omitempty" gorm:"size:32"`
	ChangeReason      string   `json:"changeReason" gorm:"not null"`
	ChangeContent     string   `json:"changeContent,omitempty"`
	OriginalTerms     []string `json:"originalTerms" gorm:"-"`
	OriginalTermsJSON string   `json:"-" gorm:"column:original_terms;type:jsonb;default:'[]'"`
	NewTerms          []string `json:"newTerms" gorm:"-"`
	NewTermsJSON      string   `json:"-" gorm:"column:new_terms;type:jsonb;default:'[]'"`
	Status            string   `json:"status" gorm:"size:32;default:draft;index"`
	ApplicantID       string   `json:"applicantId,omitempty" gorm:"size:64"`
	ApproverID        string   `json:"approverId,omitempty" gorm:"size:64"`
	ApprovedAt        string   `json:"approvedAt,omitempty" gorm:"size:32"`
	FileURL           string   `json:"fileUrl,omitempty" gorm:"size:512"`
	CreatedAt         string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt         string   `json:"updatedAt" gorm:"size:32"`
}

func (ContractChange) TableName() string { return "contract_changes" }

type ContractObligation struct {
	ID             string `json:"id" gorm:"primaryKey;size:64"`
	ContractID     string `json:"contractId" gorm:"size:64;not null;index"`
	ObligationType string `json:"obligationType,omitempty" gorm:"size:32"`
	Description    string `json:"description" gorm:"not null"`
	DueDate        string `json:"dueDate,omitempty" gorm:"size:32"`
	ResponsibleID  string `json:"responsibleId,omitempty" gorm:"size:64"`
	Status         string `json:"status" gorm:"size:32;default:pending;index"`
	CompletedAt    string `json:"completedAt,omitempty" gorm:"size:32"`
	Remark         string `json:"remark,omitempty"`
	RemindSent     bool   `json:"remindSent" gorm:"default:false"` // A8-05 到期提醒幂等
	CreatedAt      string `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string `json:"updatedAt" gorm:"size:32"`
}

func (ContractObligation) TableName() string { return "contract_obligations" }

type ContractPaymentPlan struct {
	ID               string  `json:"id" gorm:"primaryKey;size:64"`
	ContractID       string  `json:"contractId" gorm:"size:64;not null;index"`
	InstallmentNo    int     `json:"installmentNo" gorm:"not null"`
	PaymentType      string  `json:"paymentType,omitempty" gorm:"size:32"`
	MilestoneID      string  `json:"milestoneId,omitempty" gorm:"size:64"` // P2：关联项目里程碑（验收开票优先按里程碑匹配期次）
	Description      string  `json:"description,omitempty" gorm:"size:256"`
	Amount           float64 `json:"amount" gorm:"type:decimal(14,2);not null"`
	Percentage       float64 `json:"percentage,omitempty" gorm:"type:decimal(5,2)"`
	TriggerCondition string  `json:"triggerCondition,omitempty"`
	PlannedDate      string  `json:"plannedDate,omitempty" gorm:"size:32"`
	ActualDate       string  `json:"actualDate,omitempty" gorm:"size:32"`
	Status           string  `json:"status" gorm:"size:32;default:pending;index"`
	InvoiceID        string  `json:"invoiceId,omitempty" gorm:"size:64"`
	Remark           string  `json:"remark,omitempty"`
	RemindSent       bool    `json:"remindSent" gorm:"default:false"`        // A8-04 回款提醒幂等
	OrderID          string  `json:"orderId,omitempty" gorm:"size:64"`       // A9-01 关联订单
	RemindStage      string  `json:"remindStage,omitempty" gorm:"size:8"`    // A9-03 已提醒档位 14/7/0
	DunningStage     string  `json:"dunningStage,omitempty" gorm:"size:16"`  // A9-04~06 催收阶段标记
	OverdueDays      int     `json:"overdueDays,omitempty" gorm:"default:0"` // 逾期天数（调度器回写）
	OverdueRemindStage string `json:"overdueRemindStage,omitempty" gorm:"size:8"` // 逾期提醒档位: "" → "1d" → "7d" → "30d"
	ExpectedDate     string  `json:"expectedDate,omitempty" gorm:"size:32"`  // 预计回款日期（#323）
	CreatedAt        string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string  `json:"updatedAt" gorm:"size:32"`
}

func (ContractPaymentPlan) TableName() string { return "contract_payment_plans" }

// ContractNegotiation 合同谈判记录（#260-#265）
type ContractNegotiation struct {
	ID            string  `json:"id" gorm:"primaryKey;size:64"`
	ContractID    string  `json:"contractId" gorm:"size:64;not null;index"`
	Round         int     `json:"round" gorm:"default:1"`
	Topic         string  `json:"topic,omitempty" gorm:"size:256"`
	Content       string  `json:"content,omitempty" gorm:"type:text"`
	Consensus     string  `json:"consensus,omitempty" gorm:"type:text"`
	Disagreement  string  `json:"disagreement,omitempty" gorm:"type:text"`
	Concession    float64 `json:"concession,omitempty" gorm:"type:decimal(12,2);default:0"`
	ExchangeTerms string  `json:"exchangeTerms,omitempty" gorm:"type:text"`
	Participants  string  `json:"participants,omitempty" gorm:"size:512"`
	Status        string  `json:"status" gorm:"size:16;default:ongoing"` // ongoing/confirmed/closed
	RecordedBy    string  `json:"recordedBy,omitempty" gorm:"size:128"`
	CreatedAt     string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string  `json:"updatedAt" gorm:"size:32"`
}

func (ContractNegotiation) TableName() string { return "contract_negotiations" }

// ContractSeal 合同用印管理（#285-#287）
type ContractSeal struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	ContractID    string `json:"contractId" gorm:"size:64;not null;index"`
	SealType      string `json:"sealType,omitempty" gorm:"size:32;default:contract_seal"` // contract_seal/official_seal/legal_seal
	Copies        int    `json:"copies" gorm:"default:2"`
	Status        string `json:"status" gorm:"size:16;default:draft;index"` // draft/approved/stamped/rejected
	ApplicantID   string `json:"applicantId,omitempty" gorm:"size:64"`
	ApplicantName string `json:"applicantName,omitempty" gorm:"size:128"`
	ApproverName  string `json:"approverName,omitempty" gorm:"size:128"`
	AppliedAt     string `json:"appliedAt,omitempty" gorm:"size:32"`
	StampedAt     string `json:"stampedAt,omitempty" gorm:"size:32"`
	Remark        string `json:"remark,omitempty" gorm:"type:text"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string `json:"updatedAt" gorm:"size:32"`
}

func (ContractSeal) TableName() string { return "contract_seals" }

// ============================================================
// Phase 3: 订单与回款 (Order & Collection)
// ============================================================

type Order struct {
	ID              string  `json:"id" gorm:"primaryKey;size:64"`
	OrderNumber     string  `json:"orderNumber" gorm:"size:64;uniqueIndex"`
	ContractID      string  `json:"contractId" gorm:"size:64;not null;index"`
	CustomerID      string  `json:"customerId" gorm:"size:64;not null;index"`
	OrderType       string  `json:"orderType,omitempty" gorm:"size:32"`
	TotalAmount     float64 `json:"totalAmount" gorm:"type:decimal(14,2);not null"`
	DiscountAmount  float64 `json:"discountAmount,omitempty" gorm:"type:decimal(14,2);default:0"`
	FinalAmount     float64 `json:"finalAmount" gorm:"type:decimal(14,2);not null"`
	Status          string  `json:"status" gorm:"size:32;default:draft;index"`
	ShippingAddress string  `json:"shippingAddress,omitempty" gorm:"size:512"`
	ShippingDate    string  `json:"shippingDate,omitempty" gorm:"size:32"`
	DeliveryDate    string  `json:"deliveryDate,omitempty" gorm:"size:32"`
	SignoffDate     string  `json:"signoffDate,omitempty" gorm:"size:32"`
	SignoffBy       string  `json:"signoffBy,omitempty" gorm:"size:64"`
	ShippingCarrier string  `json:"shippingCarrier,omitempty" gorm:"size:128"`
	TrackingNumber  string  `json:"trackingNumber,omitempty" gorm:"size:128"`
	CloseReason     string  `json:"closeReason,omitempty" gorm:"type:text"`
	ClosedAt        string  `json:"closedAt,omitempty" gorm:"size:32"`
	ClosedBy        string  `json:"closedBy,omitempty" gorm:"size:64"`
	OwnerID         string  `json:"ownerId,omitempty" gorm:"size:64"`
	Remark          string  `json:"remark,omitempty"`
	CreatedAt       string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string  `json:"updatedAt" gorm:"size:32"`
}

func (Order) TableName() string { return "orders" }

type OrderItem struct {
	ID          string  `json:"id" gorm:"primaryKey;size:64"`
	OrderID     string  `json:"orderId" gorm:"size:64;not null;index"`
	ProductName string  `json:"productName" gorm:"size:256;not null"`
	Spec        string  `json:"spec,omitempty" gorm:"size:256"`
	Quantity    float64 `json:"quantity" gorm:"type:decimal(10,2);not null"`
	Unit        string  `json:"unit,omitempty" gorm:"size:32"`
	UnitPrice   float64 `json:"unitPrice" gorm:"type:decimal(14,2);not null"`
	Discount    float64 `json:"discount,omitempty" gorm:"type:decimal(5,2);default:0"`
	Subtotal    float64 `json:"subtotal" gorm:"type:decimal(14,2);not null"`
	Remark      string  `json:"remark,omitempty"`
	SortOrder   int     `json:"sortOrder" gorm:"default:0"`
	CreatedAt   string  `json:"createdAt" gorm:"size:32"`
}

func (OrderItem) TableName() string { return "order_items" }

type Invoice struct {
	ID             string  `json:"id" gorm:"primaryKey;size:64"`
	InvoiceNumber  string  `json:"invoiceNumber" gorm:"size:64;uniqueIndex"`
	ContractID     string  `json:"contractId,omitempty" gorm:"size:64;index"`
	CustomerID     string  `json:"customerId" gorm:"size:64;not null;index"`
	OrderID        string  `json:"orderId,omitempty" gorm:"size:64"`
	PaymentPlanID  string  `json:"paymentPlanId,omitempty" gorm:"size:64"`
	InvoiceType    string  `json:"invoiceType,omitempty" gorm:"size:32"`
	Amount         float64 `json:"amount" gorm:"type:decimal(14,2);not null"`
	TaxRate        float64 `json:"taxRate,omitempty" gorm:"type:decimal(5,2);default:13.00"`
	TaxAmount      float64 `json:"taxAmount,omitempty" gorm:"type:decimal(14,2)"`
	TotalWithTax   float64 `json:"totalWithTax,omitempty" gorm:"type:decimal(14,2)"`
	BuyerName      string  `json:"buyerName,omitempty" gorm:"size:256"`
	BuyerTaxNo     string  `json:"buyerTaxNo,omitempty" gorm:"size:64"`
	BuyerAddress   string  `json:"buyerAddress,omitempty" gorm:"size:512"`
	BuyerBank      string  `json:"buyerBank,omitempty" gorm:"size:256"`
	BuyerAccount   string  `json:"buyerAccount,omitempty" gorm:"size:64"`
	IssueDate      string  `json:"issueDate,omitempty" gorm:"size:32"`
	Status         string  `json:"status" gorm:"size:32;default:draft;index"`
	ApplicantID    string  `json:"applicantId,omitempty" gorm:"size:64"`
	ApproverID     string  `json:"approverId,omitempty" gorm:"size:64"`
	MailingAddress string  `json:"mailingAddress,omitempty" gorm:"size:512"`
	TrackingNo     string  `json:"trackingNo,omitempty" gorm:"size:128"`
	Remark         string  `json:"remark,omitempty"`
	CreatedAt      string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string  `json:"updatedAt" gorm:"size:32"`
}

func (Invoice) TableName() string { return "invoices" }

type PaymentRecord struct {
	ID            string  `json:"id" gorm:"primaryKey;size:64"`
	ContractID    string  `json:"contractId" gorm:"size:64;not null;index"`
	CustomerID    string  `json:"customerId" gorm:"size:64;not null;index"`
	PaymentPlanID string  `json:"paymentPlanId,omitempty" gorm:"size:64"`
	InvoiceID     string  `json:"invoiceId,omitempty" gorm:"size:64"`
	Amount        float64 `json:"amount" gorm:"type:decimal(14,2);not null"`
	PaymentDate   string  `json:"paymentDate" gorm:"size:32;not null"`
	PaymentMethod string  `json:"paymentMethod,omitempty" gorm:"size:32"`
	BankAccount   string  `json:"bankAccount,omitempty" gorm:"size:128"`
	ReferenceNo   string  `json:"referenceNo,omitempty" gorm:"size:128"`
	ConfirmerID   string  `json:"confirmerId,omitempty" gorm:"size:64"`
	ConfirmedAt   string  `json:"confirmedAt,omitempty" gorm:"size:32"`
	Status        string  `json:"status" gorm:"size:32;default:pending;index"`
	Remark        string  `json:"remark,omitempty"`
	EvidenceURLs  []string `json:"evidenceUrls,omitempty" gorm:"-"`
	EvidenceJSON  string  `json:"-" gorm:"column:evidence_urls;type:jsonb"`
	CreatedAt     string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string  `json:"updatedAt" gorm:"size:32"`
}

func (PaymentRecord) TableName() string { return "payment_records" }

func (p *PaymentRecord) AfterFind() error {
	if p.EvidenceJSON != "" {
		_ = json.Unmarshal([]byte(p.EvidenceJSON), &p.EvidenceURLs)
	}
	return nil
}

type AccountsReceivable struct {
	ID                    string   `json:"id" gorm:"primaryKey;size:64"`
	CustomerID            string   `json:"customerId" gorm:"size:64;not null;index"`
	ContractID            string   `json:"contractId,omitempty" gorm:"size:64"`
	InvoiceID             string   `json:"invoiceId,omitempty" gorm:"size:64"`
	OriginalAmount        float64  `json:"originalAmount" gorm:"type:decimal(14,2);not null"`
	ReceivedAmount        float64  `json:"receivedAmount,omitempty" gorm:"type:decimal(14,2);default:0"`
	Balance               float64  `json:"balance" gorm:"type:decimal(14,2);not null"`
	DueDate               string   `json:"dueDate,omitempty" gorm:"size:32"`
	AgingDays             int      `json:"agingDays,omitempty" gorm:"default:0"`
	AgingBucket           string   `json:"agingBucket,omitempty" gorm:"size:16;index"`
	Status                string   `json:"status" gorm:"size:32;default:open;index"`
	CollectionActions     []string `json:"collectionActions" gorm:"-"`
	CollectionActionsJSON string   `json:"-" gorm:"column:collection_actions;type:jsonb;default:'[]'"`
	Remark                string   `json:"remark,omitempty"`
	CreatedAt             string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt             string   `json:"updatedAt" gorm:"size:32"`
}

func (AccountsReceivable) TableName() string { return "accounts_receivable" }

// ============================================================
// Phase 4: 项目交付 (Project Delivery)
// ============================================================

type Project struct {
	ID             string  `json:"id" gorm:"primaryKey;size:64"`
	ProjectNumber  string  `json:"projectNumber" gorm:"size:64;uniqueIndex"`
	Name           string  `json:"name" gorm:"size:256;not null"`
	ContractID     string  `json:"contractId,omitempty" gorm:"size:64;index"`
	OrderID        string  `json:"orderId,omitempty" gorm:"size:64;index"` // #4 关联订单（立项时从合同带出）
	DeliveryScope  string  `json:"deliveryScope,omitempty"`                // #4 交付范围摘要（订单明细汇总）
	CustomerID     string  `json:"customerId" gorm:"size:64;not null;index"`
	OpportunityID  string  `json:"opportunityId,omitempty" gorm:"size:64"`
	ProjectType    string  `json:"projectType,omitempty" gorm:"size:32"`
	Description    string  `json:"description,omitempty"`
	StartDate      string  `json:"startDate,omitempty" gorm:"size:32"`
	PlannedEndDate string  `json:"plannedEndDate,omitempty" gorm:"size:32"`
	ActualEndDate  string  `json:"actualEndDate,omitempty" gorm:"size:32"`
	ProjectManager string  `json:"projectManager,omitempty" gorm:"size:64;index"`
	Status         string  `json:"status" gorm:"size:32;default:initiated;index"`
	Priority       string  `json:"priority" gorm:"size:16;default:medium"`
	BudgetAmount   float64 `json:"budgetAmount,omitempty" gorm:"type:decimal(14,2)"`
	ActualCost     float64 `json:"actualCost,omitempty" gorm:"type:decimal(14,2);default:0"`
	HealthStatus   string  `json:"healthStatus" gorm:"size:16;default:green"`
	ProgressPct    int     `json:"progressPct,omitempty" gorm:"default:0"`
	CharterURL     string  `json:"charterUrl,omitempty" gorm:"size:512"`
	Remark         string  `json:"remark,omitempty"`
	SpiAlerted     bool    `json:"spiAlerted" gorm:"default:false"` // A10-04 SPI<0.9 预警标记
	CpiAlerted     bool    `json:"cpiAlerted" gorm:"default:false"` // A10-05 CPI<0.9 预警标记
	// PL1 项目全周期治理字段
	CurrentGate            string `json:"currentGate,omitempty" gorm:"size:8;index"`              // G0/G1/G2/G3/G4
	HealthOverride         string `json:"healthOverride,omitempty" gorm:"size:16"`                // 人工覆盖健康度（空=用系统值）
	HealthOverrideReason   string `json:"healthOverrideReason,omitempty"`                         // 覆盖原因（覆盖时必填）
	HealthOverrideExpiresAt string `json:"healthOverrideExpiresAt,omitempty" gorm:"size:32"`      // 覆盖失效时间（RFC3339）
	HealthOverrideBy       string `json:"healthOverrideBy,omitempty" gorm:"size:64"`              // 覆盖人
	LastWeeklyUpdateAt     string `json:"lastWeeklyUpdateAt,omitempty" gorm:"size:32"`            // 最近周更新时间
	TemplateID             string `json:"templateId,omitempty" gorm:"size:64"`                    // 实例化来源模板（非空=已实例化，幂等标记）
	CreatedAt              string `json:"createdAt" gorm:"size:32"`
	UpdatedAt              string `json:"updatedAt" gorm:"size:32"`
}

func (Project) TableName() string { return "projects" }

type ProjectMember struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID     string `json:"projectId" gorm:"size:64;not null;index"`
	UserID        string `json:"userId" gorm:"size:64;not null;index"`
	Role          string `json:"role,omitempty" gorm:"size:32"`
	AllocationPct int    `json:"allocationPct,omitempty" gorm:"default:100"`
	JoinDate      string `json:"joinDate,omitempty" gorm:"size:32"`
	LeaveDate     string `json:"leaveDate,omitempty" gorm:"size:32"`
	Status        string `json:"status" gorm:"size:16;default:active"`
	Remark        string `json:"remark,omitempty"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
}

func (ProjectMember) TableName() string { return "project_members" }

type ProjectMilestone struct {
	ID               string   `json:"id" gorm:"primaryKey;size:64"`
	ProjectID        string   `json:"projectId" gorm:"size:64;not null;index"`
	Name             string   `json:"name" gorm:"size:256;not null"`
	Description      string   `json:"description,omitempty"`
	PlannedDate      string   `json:"plannedDate" gorm:"size:32;not null"`
	BaselineDate     string   `json:"baselineDate,omitempty" gorm:"size:32"` // #15 首次改期锁定的原计划日期（基线）
	ActualDate       string   `json:"actualDate,omitempty" gorm:"size:32"`
	Status           string   `json:"status" gorm:"size:32;default:planned;index"`
	Deliverables     []string `json:"deliverables" gorm:"-"`
	DeliverablesJSON string   `json:"-" gorm:"column:deliverables;type:jsonb;default:'[]'"`
	IsCritical       bool     `json:"isCritical" gorm:"default:false"`
	ReviewResult     string   `json:"reviewResult,omitempty"`
	ReviewerID       string   `json:"reviewerId,omitempty" gorm:"size:64"`
	ReviewedAt       string   `json:"reviewedAt,omitempty" gorm:"size:32"`
	SortOrder        int      `json:"sortOrder" gorm:"default:0"`
	RemindStage      string   `json:"remindStage,omitempty" gorm:"size:8"` // A10-03 已提醒档位 7/3/1/overdue
	CreatedAt        string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string   `json:"updatedAt" gorm:"size:32"`
}

func (ProjectMilestone) TableName() string { return "project_milestones" }

type ProjectTask struct {
	ID           string   `json:"id" gorm:"primaryKey;size:64"`
	ProjectID    string   `json:"projectId" gorm:"size:64;not null;index"`
	MilestoneID  string   `json:"milestoneId,omitempty" gorm:"size:64;index"`
	Title        string   `json:"title" gorm:"size:256;not null"`
	Description  string   `json:"description,omitempty"`
	TaskType     string   `json:"taskType,omitempty" gorm:"size:32"`
	Status       string   `json:"status" gorm:"size:32;default:todo;index"`
	Priority     string   `json:"priority" gorm:"size:16;default:medium"`
	AssigneeID   string   `json:"assigneeId,omitempty" gorm:"size:64;index"`
	ReporterID   string   `json:"reporterId,omitempty" gorm:"size:64"`
	PlannedHours float64  `json:"plannedHours,omitempty" gorm:"type:decimal(8,2)"`
	ActualHours  float64  `json:"actualHours,omitempty" gorm:"type:decimal(8,2);default:0"`
	StartDate    string   `json:"startDate,omitempty" gorm:"size:32"`
	DueDate      string   `json:"dueDate,omitempty" gorm:"size:32"`
	CompletedAt  string   `json:"completedAt,omitempty" gorm:"size:32"`
	Tags         []string `json:"tags" gorm:"-"`
	TagsJSON     string   `json:"-" gorm:"column:tags;type:jsonb;default:'[]'"`
	SortOrder    int      `json:"sortOrder" gorm:"default:0"`
	RemindStage  string   `json:"remindStage" gorm:"size:16"` // 到期提醒阶段（3d/1d/0d/over1d/over3d/over7d）
	CreatedAt    string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string   `json:"updatedAt" gorm:"size:32"`
}

func (ProjectTask) TableName() string { return "project_tasks" }

type ProjectDeliverable struct {
	ID              string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID       string `json:"projectId" gorm:"size:64;not null;index"`
	MilestoneID     string `json:"milestoneId,omitempty" gorm:"size:64"`
	Name            string `json:"name" gorm:"size:256;not null"`
	DeliverableType string `json:"deliverableType,omitempty" gorm:"size:32"`
	Description     string `json:"description,omitempty"`
	FileURL         string `json:"fileUrl,omitempty" gorm:"size:512"`
	FileSize        int64  `json:"fileSize,omitempty"`
	Version         string `json:"version,omitempty" gorm:"size:32;default:v1.0"`
	Status          string `json:"status" gorm:"size:32;default:draft;index"`
	SubmittedAt     string `json:"submittedAt,omitempty" gorm:"size:32"`
	AcceptedAt      string `json:"acceptedAt,omitempty" gorm:"size:32"`
	AcceptedBy      string `json:"acceptedBy,omitempty" gorm:"size:64"`
	Remark          string `json:"remark,omitempty"`
	CreatedAt       string `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string `json:"updatedAt" gorm:"size:32"`
}

func (ProjectDeliverable) TableName() string { return "project_deliverables" }

type ProjectRisk struct {
	ID                string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID         string `json:"projectId" gorm:"size:64;not null;index"`
	Title             string `json:"title" gorm:"size:256;not null"`
	Description       string `json:"description,omitempty"`
	RiskCategory      string `json:"riskCategory,omitempty" gorm:"size:32"`
	Probability       string `json:"probability,omitempty" gorm:"size:16"`
	Impact            string `json:"impact,omitempty" gorm:"size:16"`
	RiskLevel         string `json:"riskLevel,omitempty" gorm:"size:16;index"`
	ResponseStrategy  string `json:"responseStrategy,omitempty" gorm:"size:32"`
	ResponsePlan      string `json:"responsePlan,omitempty"`
	OwnerID           string `json:"ownerId,omitempty" gorm:"size:64"`
	Status            string `json:"status" gorm:"size:32;default:identified;index"`
	EscalatedIssueID  string `json:"escalatedIssueId,omitempty" gorm:"size:64"` // 风险升级为问题
	IdentifiedAt      string `json:"identifiedAt,omitempty" gorm:"size:32"`
	ClosedAt          string `json:"closedAt,omitempty" gorm:"size:32"`
	AlertedAt         string `json:"alertedAt,omitempty" gorm:"size:32"` // 风险预警最近提醒时间（7 天复提醒）
	CreatedAt         string `json:"createdAt" gorm:"size:32"`
	UpdatedAt         string `json:"updatedAt" gorm:"size:32"`
}

func (ProjectRisk) TableName() string { return "project_risks" }

type ProjectIssue struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID    string `json:"projectId" gorm:"size:64;not null;index"`
	Title        string `json:"title" gorm:"size:256;not null"`
	Description  string `json:"description,omitempty"`
	IssueType    string `json:"issueType,omitempty" gorm:"size:32"`
	Severity     string `json:"severity,omitempty" gorm:"size:16"`
	Status       string `json:"status" gorm:"size:32;default:open;index"`
	RaisedBy     string `json:"raisedBy,omitempty" gorm:"size:64"`
	AssignedTo   string `json:"assignedTo,omitempty" gorm:"size:64"`
	Resolution   string `json:"resolution,omitempty"`
	SourceRiskID string `json:"sourceRiskId,omitempty" gorm:"size:64;index"` // 风险升级来源
	RaisedAt     string `json:"raisedAt,omitempty" gorm:"size:32"`
	ResolvedAt   string `json:"resolvedAt,omitempty" gorm:"size:32"`
	CreatedAt    string `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string `json:"updatedAt" gorm:"size:32"`
}

func (ProjectIssue) TableName() string { return "project_issues" }

type ProjectChange struct {
	ID             string   `json:"id" gorm:"primaryKey;size:64"`
	ProjectID      string   `json:"projectId" gorm:"size:64;not null;index"`
	ChangeType     string   `json:"changeType,omitempty" gorm:"size:32"`
	Title          string   `json:"title" gorm:"size:256;not null"`
	Description    string   `json:"description" gorm:"not null"`
	Reason         string   `json:"reason,omitempty"`
	ImpactAnalysis string   `json:"impactAnalysis,omitempty"`
	ImpactCost     float64  `json:"impactCost,omitempty" gorm:"type:decimal(14,2)"`
	ImpactSchedule int      `json:"impactSchedule,omitempty"`
	Status         string   `json:"status" gorm:"size:32;default:submitted;index"`
	ApplicantID    string   `json:"applicantId,omitempty" gorm:"size:64"`
	CCBMembers     []string `json:"ccbMembers" gorm:"-"`
	CCBMembersJSON string   `json:"-" gorm:"column:ccb_members;type:jsonb;default:'[]'"`
	ApproverID     string   `json:"approverId,omitempty" gorm:"size:64"`
	ApprovedAt     string   `json:"approvedAt,omitempty" gorm:"size:32"`
	ImplementedAt  string   `json:"implementedAt,omitempty" gorm:"size:32"`
	VerifiedAt     string   `json:"verifiedAt,omitempty" gorm:"size:32"`
	CreatedAt      string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string   `json:"updatedAt" gorm:"size:32"`
}

func (ProjectChange) TableName() string { return "project_changes" }

type ProjectDocument struct {
	ID          string   `json:"id" gorm:"primaryKey;size:64"`
	ProjectID   string   `json:"projectId" gorm:"size:64;not null;index"`
	DocCategory string   `json:"docCategory,omitempty" gorm:"size:32;index"`
	Title       string   `json:"title" gorm:"size:256;not null"`
	Description string   `json:"description,omitempty"`
	FileURL     string   `json:"fileUrl" gorm:"size:512;not null"`
	FileSize    int64    `json:"fileSize,omitempty"`
	FileType    string   `json:"fileType,omitempty" gorm:"size:32"`
	Version     string   `json:"version,omitempty" gorm:"size:32;default:v1.0"`
	IsBaseline  bool     `json:"isBaseline" gorm:"default:false"`
	AuthorID    string   `json:"authorId,omitempty" gorm:"size:64"`
	Tags        []string `json:"tags" gorm:"-"`
	TagsJSON    string   `json:"-" gorm:"column:tags;type:jsonb;default:'[]'"`
	SortOrder   int      `json:"sortOrder" gorm:"default:0"`
	CreatedAt   string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt   string   `json:"updatedAt" gorm:"size:32"`
}

func (ProjectDocument) TableName() string { return "project_documents" }

type ProjectAcceptance struct {
	ID                 string   `json:"id" gorm:"primaryKey;size:64"`
	ProjectID          string   `json:"projectId" gorm:"size:64;not null;index"`
	AcceptanceType     string   `json:"acceptanceType,omitempty" gorm:"size:32"`
	MilestoneID        string   `json:"milestoneId,omitempty" gorm:"size:64"` // P2：关联里程碑（验收开票按里程碑匹配付款期次）
	Name               string   `json:"name" gorm:"size:256;not null"`
	Description        string   `json:"description,omitempty"`
	AcceptanceCriteria string   `json:"acceptanceCriteria,omitempty"`
	PlannedDate        string   `json:"plannedDate,omitempty" gorm:"size:32"`
	ActualDate         string   `json:"actualDate,omitempty" gorm:"size:32"`
	Status             string   `json:"status" gorm:"size:32;default:pending;index"`
	DeliverableIDs     []string `json:"deliverableIds" gorm:"-"`
	DeliverableIDsJSON string   `json:"-" gorm:"column:deliverable_ids;type:jsonb;default:'[]'"`
	IssuesFound        []string `json:"issuesFound" gorm:"-"`
	IssuesFoundJSON    string   `json:"-" gorm:"column:issues_found;type:jsonb;default:'[]'"`
	CustomerSignoffBy  string   `json:"customerSignoffBy,omitempty" gorm:"size:64"`
	CustomerSignoffAt  string   `json:"customerSignoffAt,omitempty" gorm:"size:32"`
	InternalSignoffBy  string   `json:"internalSignoffBy,omitempty" gorm:"size:64"`
	InternalSignoffAt  string   `json:"internalSignoffAt,omitempty" gorm:"size:32"`
	Remark             string   `json:"remark,omitempty"`
	CreatedAt          string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt          string   `json:"updatedAt" gorm:"size:32"`
}

func (ProjectAcceptance) TableName() string { return "project_acceptances" }

// AcceptanceCondition 验收有条件通过的整改行动项（PL2）
type AcceptanceCondition struct {
	ID                   string `json:"id" gorm:"primaryKey;size:64"`
	AcceptanceID         string `json:"acceptanceId" gorm:"size:64;not null;index"`
	ProjectID            string `json:"projectId" gorm:"size:64;not null;index"`
	Description          string `json:"description" gorm:"not null"`
	OwnerID              string `json:"ownerId" gorm:"size:64;not null;index"`
	DueDate              string `json:"dueDate" gorm:"size:32;not null"`
	Status               string `json:"status" gorm:"size:16;default:open;index"` // open/in_progress/done/overdue/waived
	ActionItemID         string `json:"actionItemId,omitempty" gorm:"size:64"`    // 关联行动项
	EvidenceAttachmentID string `json:"evidenceAttachmentId,omitempty" gorm:"size:64"`
	ResolvedAt           string `json:"resolvedAt,omitempty" gorm:"size:32"`
	ResolvedBy           string `json:"resolvedBy,omitempty" gorm:"size:64"`
	Remark               string `json:"remark,omitempty"`
	CreatedAt            string `json:"createdAt" gorm:"size:32"`
	UpdatedAt            string `json:"updatedAt" gorm:"size:32"`
}

func (AcceptanceCondition) TableName() string { return "acceptance_conditions" }

// ── PL1 项目全周期治理薄层对象 ─────────────────────────────

// ProjectStageGate 阶段门决定记录（G0-G4）
type ProjectStageGate struct {
	ID          string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID   string `json:"projectId" gorm:"size:64;not null;index"`
	GateCode    string `json:"gateCode" gorm:"size:8;not null"`         // G0/G1/G2/G3/G4
	Status      string `json:"status" gorm:"size:16;default:pending;index"` // pending/passed/conditional_pass/failed
	OwnerID     string `json:"ownerId,omitempty" gorm:"size:64"`
	DeciderID   string `json:"deciderId,omitempty" gorm:"size:64"`
	DecidedAt   string `json:"decidedAt,omitempty" gorm:"size:32"`
	Comment     string `json:"comment,omitempty"`
	Evidence    []string `json:"evidence" gorm:"-"`
	EvidenceJSON string  `json:"-" gorm:"column:evidence;type:jsonb;default:'[]'"`
	Artifacts    map[string]interface{} `json:"artifacts" gorm:"-"`
	ArtifactsJSON string `json:"-" gorm:"column:artifacts;type:jsonb;default:'{}'"`
	NextReviewAt string `json:"nextReviewAt,omitempty" gorm:"size:32"`
	CreatedAt   string `json:"createdAt" gorm:"size:32"`
	UpdatedAt   string `json:"updatedAt" gorm:"size:32"`
}

func (ProjectStageGate) TableName() string { return "project_stage_gates" }

// GateCondition 阶段门有条件通过的整改行动项
type GateCondition struct {
	ID                   string `json:"id" gorm:"primaryKey;size:64"`
	GateID               string `json:"gateId" gorm:"size:64;not null;index"`
	ProjectID            string `json:"projectId" gorm:"size:64;not null;index"`
	Description          string `json:"description" gorm:"not null"`
	OwnerID              string `json:"ownerId" gorm:"size:64;not null;index"`
	DueDate              string `json:"dueDate" gorm:"size:32;not null"`
	Status               string `json:"status" gorm:"size:16;default:open;index"` // open/in_progress/done/overdue/waived
	EvidenceAttachmentID string `json:"evidenceAttachmentId,omitempty" gorm:"size:64"`
	ResolvedAt           string `json:"resolvedAt,omitempty" gorm:"size:32"`
	ResolvedBy           string `json:"resolvedBy,omitempty" gorm:"size:64"`
	Remark               string `json:"remark,omitempty"`
	CreatedAt            string `json:"createdAt" gorm:"size:32"`
	UpdatedAt            string `json:"updatedAt" gorm:"size:32"`
}

func (GateCondition) TableName() string { return "gate_conditions" }

// ProjectBaseline 项目范围/计划基线版本
type ProjectBaseline struct {
	ID                string                 `json:"id" gorm:"primaryKey;size:64"`
	ProjectID         string                 `json:"projectId" gorm:"size:64;not null;index"`
	Version           int                    `json:"version" gorm:"not null"`
	ScopeSummary      string                 `json:"scopeSummary,omitempty"`
	ScheduleSnapshot  map[string]interface{} `json:"scheduleSnapshot" gorm:"-"`
	ScheduleSnapshotJSON string              `json:"-" gorm:"column:schedule_snapshot;type:jsonb;default:'{}'"`
	CostSnapshot      map[string]interface{} `json:"costSnapshot" gorm:"-"`
	CostSnapshotJSON  string                 `json:"-" gorm:"column:cost_snapshot;type:jsonb;default:'{}'"`
	ApprovedAt        string                 `json:"approvedAt,omitempty" gorm:"size:32"`
	ApprovedBy        string                 `json:"approvedBy,omitempty" gorm:"size:64"`
	ChangeRequestID   string                 `json:"changeRequestId,omitempty" gorm:"size:64"`
	Remark            string                 `json:"remark,omitempty"`
	CreatedAt         string                 `json:"createdAt" gorm:"size:32"`
}

func (ProjectBaseline) TableName() string { return "project_baselines" }

// ProjectHealthSnapshot 项目健康度趋势快照
type ProjectHealthSnapshot struct {
	ID             string                 `json:"id" gorm:"primaryKey;size:64"`
	ProjectID      string                 `json:"projectId" gorm:"size:64;not null;index"`
	Status         string                 `json:"status" gorm:"size:16;not null;index"` // green/yellow/red
	Score          int                    `json:"score,omitempty"`
	Dimensions     map[string]interface{} `json:"dimensions" gorm:"-"`
	DimensionsJSON string                 `json:"-" gorm:"column:dimensions;type:jsonb;default:'{}'"`
	Reasons        []string               `json:"reasons" gorm:"-"`
	ReasonsJSON    string                 `json:"-" gorm:"column:reasons;type:jsonb;default:'[]'"`
	NextActions    []string               `json:"nextActions" gorm:"-"`
	NextActionsJSON string                `json:"-" gorm:"column:next_actions;type:jsonb;default:'[]'"`
	Source         string                 `json:"source" gorm:"size:16;default:system"` // system/manual
	OverrideBy     string                 `json:"overrideBy,omitempty" gorm:"size:64"`
	OverrideReason string                 `json:"overrideReason,omitempty"`
	CreatedAt      string                 `json:"createdAt" gorm:"size:32;index"`
}

func (ProjectHealthSnapshot) TableName() string { return "project_health_snapshots" }

// ── PL2 项目模板体系 ─────────────────────────────────────
// 设计依据 §3.2："系统从模板生成初始任务，项目经理只调整例外"
// 设计依据 §5.2 #2："G1 通过后根据项目模板生成任务、里程碑和风险检查项；模板可调整，但系统保留基线版本"

// ProjectTemplate 项目模板（定义标准里程碑、任务、风险检查项）
type ProjectTemplate struct {
	ID              string `json:"id" gorm:"primaryKey;size:64"`
	Name            string `json:"name" gorm:"size:128;not null;uniqueIndex"`
	ProjectType     string `json:"projectType,omitempty" gorm:"size:32;index"`    // 适用项目类型（如 implementation/consulting/maintenance）
	Description     string `json:"description,omitempty"`
	IsDefault       bool   `json:"isDefault" gorm:"default:false"`                // 是否为该类型的默认模板
	Status          string `json:"status" gorm:"size:16;default:active;index"`    // active/archived
	MilestoneCount  int    `json:"milestoneCount" gorm:"-"`                       // 非持久化，列表展示用
	TaskCount       int    `json:"taskCount" gorm:"-"`                            // 非持久化
	RiskCheckCount  int    `json:"riskCheckCount" gorm:"-"`                       // 非持久化
	CreatedAt       string `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string `json:"updatedAt" gorm:"size:32"`
}

func (ProjectTemplate) TableName() string { return "project_templates" }

// TemplateMilestone 模板里程碑（实例化时生成 ProjectMilestone）
type TemplateMilestone struct {
	ID              string `json:"id" gorm:"primaryKey;size:64"`
	TemplateID      string `json:"templateId" gorm:"size:64;not null;index"`
	Name            string `json:"name" gorm:"size:256;not null"`
	Description     string `json:"description,omitempty"`
	OffsetDays      int    `json:"offsetDays" gorm:"default:0"`                   // 相对于项目启动日的偏移天数
	IsCritical      bool   `json:"isCritical" gorm:"default:false"`               // 是否关键里程碑
	SortOrder       int    `json:"sortOrder" gorm:"default:0"`
	Deliverables    []string `json:"deliverables" gorm:"-"`
	DeliverablesJSON string  `json:"-" gorm:"column:deliverables;type:jsonb;default:'[]'"`
	CreatedAt       string `json:"createdAt" gorm:"size:32"`
}

func (TemplateMilestone) TableName() string { return "template_milestones" }

// TemplateTask 模板任务（实例化时生成 ProjectTask）
type TemplateTask struct {
	ID              string `json:"id" gorm:"primaryKey;size:64"`
	TemplateID      string `json:"templateId" gorm:"size:64;not null;index"`
	MilestoneRef    string `json:"milestoneRef,omitempty" gorm:"size:64"`         // 对应 TemplateMilestone.ID（可选）
	Title           string `json:"title" gorm:"size:256;not null"`
	Description     string `json:"description,omitempty"`
	TaskType        string `json:"taskType,omitempty" gorm:"size:32"`
	Priority        string `json:"priority" gorm:"size:16;default:medium"`
	OffsetDays      int    `json:"offsetDays" gorm:"default:0"`                   // 相对于项目启动日
	DurationDays    int    `json:"durationDays" gorm:"default:1"`                 // 预计持续天数
	PlannedHours    float64 `json:"plannedHours,omitempty" gorm:"type:decimal(8,2)"`
	SortOrder       int    `json:"sortOrder" gorm:"default:0"`
	CreatedAt       string `json:"createdAt" gorm:"size:32"`
}

func (TemplateTask) TableName() string { return "template_tasks" }

// TemplateRiskCheck 模板风险检查项（实例化时生成 ProjectRisk）
type TemplateRiskCheck struct {
	ID               string `json:"id" gorm:"primaryKey;size:64"`
	TemplateID       string `json:"templateId" gorm:"size:64;not null;index"`
	Title            string `json:"title" gorm:"size:256;not null"`
	Description      string `json:"description,omitempty"`
	RiskCategory     string `json:"riskCategory,omitempty" gorm:"size:32"`
	DefaultLevel     string `json:"defaultLevel" gorm:"size:16;default:medium"`    // low/medium/high/critical
	ResponseStrategy string `json:"responseStrategy,omitempty" gorm:"size:32"`     // avoid/mitigate/transfer/accept
	SortOrder        int    `json:"sortOrder" gorm:"default:0"`
	CreatedAt        string `json:"createdAt" gorm:"size:32"`
}

func (TemplateRiskCheck) TableName() string { return "template_risk_checks" }

// InstantiateTemplateRequest 从模板实例化项目的请求体
// projectId 以路由 path 参数为准（/projects/:id/instantiate-template），故不强制 binding。
type InstantiateTemplateRequest struct {
	TemplateID string `json:"templateId" binding:"required"`
	ProjectID  string `json:"projectId,omitempty"`
	StartDate  string `json:"startDate,omitempty"` // 项目启动日（用于计算偏移日期），缺省以当前时间为基准
}

// ── PL5 统一状态字典 ─────────────────────────────────────

// 项目主状态（收敛后）
const (
	ProjectStatusDraft             = "draft"
	ProjectStatusPendingInitiation = "pending_initiation"
	ProjectStatusInitiated         = "initiated"
	ProjectStatusPlanning          = "planning"
	ProjectStatusInProgress        = "in_progress"
	ProjectStatusAccepting         = "accepting"
	ProjectStatusClosing           = "closing"
	ProjectStatusClosed            = "closed"
	ProjectStatusOnHold            = "on_hold"
	ProjectStatusCanceled          = "canceled"
)

// 阶段门代码
const (
	StageGateG0 = "G0" // 立项与销售交接
	StageGateG1 = "G1" // 计划基线
	StageGateG2 = "G2" // 交付就绪
	StageGateG3 = "G3" // 客户验收
	StageGateG4 = "G4" // 结项与复盘
)

// 阶段门决定
const (
	StageGateStatusPending         = "pending"
	StageGateStatusPassed          = "passed"
	StageGateStatusConditionalPass = "conditional_pass"
	StageGateStatusFailed          = "failed"
)

// 任务状态字典（PL5 统一）
const (
	TaskStatusTodo       = "todo"
	TaskStatusInProgress = "in_progress"
	TaskStatusInReview   = "in_review"
	TaskStatusBlocked    = "blocked"
	TaskStatusDone       = "done"
	TaskStatusCanceled   = "canceled"
)

// 里程碑状态字典
const (
	MilestoneStatusNotStarted = "not_started"
	MilestoneStatusInProgress = "in_progress"
	MilestoneStatusAchieved   = "achieved"
	MilestoneStatusDelayed    = "delayed"
	MilestoneStatusCanceled   = "canceled"
)

// 风险状态字典
const (
	RiskStatusOpen       = "open"
	RiskStatusMitigating = "mitigating"
	RiskStatusAccepted   = "accepted"
	RiskStatusClosed     = "closed"
)

// 问题状态字典
const (
	IssueStatusOpen      = "open"
	IssueStatusTriaged   = "triaged"
	IssueStatusResolving = "resolving"
	IssueStatusResolved  = "resolved"
	IssueStatusDeferred  = "deferred"
)

// 交付物状态字典
const (
	DeliverableStatusPlanned       = "planned"
	DeliverableStatusInProgress    = "in_progress"
	DeliverableStatusReadyForReview = "ready_for_review"
	DeliverableStatusAccepted      = "accepted"
	DeliverableStatusRejected      = "rejected"
)

// 变更状态字典
const (
	ChangeStatusDraft       = "draft"
	ChangeStatusAssessing   = "assessing"
	ChangeStatusApproved    = "approved"
	ChangeStatusRejected    = "rejected"
	ChangeStatusImplemented = "implemented"
	ChangeStatusWithdrawn   = "withdrawn"
)

// gate_conditions 状态字典
const (
	GateConditionStatusOpen       = "open"
	GateConditionStatusInProgress = "in_progress"
	GateConditionStatusDone       = "done"
	GateConditionStatusOverdue    = "overdue"
	GateConditionStatusWaived     = "waived"
)

// IsValidProjectStatus 校验项目主状态（含历史兼容值）
func IsValidProjectStatus(s string) bool {
	switch s {
	case ProjectStatusDraft, ProjectStatusPendingInitiation, ProjectStatusInitiated,
		ProjectStatusPlanning, ProjectStatusInProgress, ProjectStatusAccepting,
		ProjectStatusClosing, ProjectStatusClosed, ProjectStatusOnHold, ProjectStatusCanceled:
		return true
	// 历史兼容值（旧 schema 残留，新接口不应再写入）
	case "initiation_rejected", "testing", "deploying", "trial", "completed":
		return true
	}
	return false
}

// IsValidTaskStatus 校验任务状态（含历史 review→in_review 映射）
func IsValidTaskStatus(s string) bool {
	switch s {
	case TaskStatusTodo, TaskStatusInProgress, TaskStatusInReview,
		TaskStatusBlocked, TaskStatusDone, TaskStatusCanceled:
		return true
	case "review": // 历史值，等价 in_review
		return true
	}
	return false
}

// NormalizeTaskStatus 把历史状态映射到统一字典
func NormalizeTaskStatus(s string) string {
	if s == "review" {
		return TaskStatusInReview
	}
	return s
}

// IsValidMilestoneStatus 校验里程碑状态（含历史 planned/skipped 映射）
func IsValidMilestoneStatus(s string) bool {
	switch s {
	case MilestoneStatusNotStarted, MilestoneStatusInProgress,
		MilestoneStatusAchieved, MilestoneStatusDelayed, MilestoneStatusCanceled:
		return true
	case "planned", "skipped": // 历史值
		return true
	}
	return false
}

// NormalizeMilestoneStatus 历史→统一字典
func NormalizeMilestoneStatus(s string) string {
	switch s {
	case "planned":
		return MilestoneStatusNotStarted
	case "skipped":
		return MilestoneStatusCanceled
	}
	return s
}

// IsValidRiskStatus 校验风险状态（含历史 identified/assessing/responding/monitoring/occurred）
func IsValidRiskStatus(s string) bool {
	switch s {
	case RiskStatusOpen, RiskStatusMitigating, RiskStatusAccepted, RiskStatusClosed:
		return true
	case "identified", "assessing", "responding", "monitoring", "occurred":
		return true
	}
	return false
}

// NormalizeRiskStatus 历史→统一字典
func NormalizeRiskStatus(s string) string {
	switch s {
	case "identified", "assessing":
		return RiskStatusOpen
	case "responding", "monitoring":
		return RiskStatusMitigating
	case "occurred":
		return RiskStatusAccepted
	}
	return s
}

// IsValidIssueStatus 校验问题状态（含历史 in_progress/closed）
func IsValidIssueStatus(s string) bool {
	switch s {
	case IssueStatusOpen, IssueStatusTriaged, IssueStatusResolving,
		IssueStatusResolved, IssueStatusDeferred:
		return true
	case "in_progress", "closed":
		return true
	}
	return false
}

// NormalizeIssueStatus 历史→统一字典
func NormalizeIssueStatus(s string) string {
	switch s {
	case "in_progress":
		return IssueStatusResolving
	case "closed":
		return IssueStatusResolved
	}
	return s
}

// IsValidDeliverableStatus 校验交付物状态（含历史 draft/submitted/reviewed）
func IsValidDeliverableStatus(s string) bool {
	switch s {
	case DeliverableStatusPlanned, DeliverableStatusInProgress,
		DeliverableStatusReadyForReview, DeliverableStatusAccepted, DeliverableStatusRejected:
		return true
	case "draft", "submitted", "reviewed", "approved":
		return true
	}
	return false
}

// NormalizeDeliverableStatus 历史→统一字典
func NormalizeDeliverableStatus(s string) string {
	switch s {
	case "draft":
		return DeliverableStatusPlanned
	case "submitted":
		return DeliverableStatusReadyForReview
	case "reviewed", "approved":
		return DeliverableStatusAccepted
	}
	return s
}

// IsValidChangeStatus 校验变更状态（含历史 submitted/under_review/verified）
func IsValidChangeStatus(s string) bool {
	switch s {
	case ChangeStatusDraft, ChangeStatusAssessing, ChangeStatusApproved,
		ChangeStatusRejected, ChangeStatusImplemented, ChangeStatusWithdrawn:
		return true
	case "submitted", "under_review", "verified", "closed":
		return true
	}
	return false
}

// NormalizeChangeStatus 历史→统一字典
func NormalizeChangeStatus(s string) string {
	switch s {
	case "submitted":
		return ChangeStatusAssessing
	case "under_review":
		return ChangeStatusAssessing
	case "verified":
		return ChangeStatusImplemented
	case "closed":
		return ChangeStatusImplemented
	}
	return s
}

// IsValidGateConditionStatus 校验整改行动项状态
func IsValidGateConditionStatus(s string) bool {
	switch s {
	case GateConditionStatusOpen, GateConditionStatusInProgress,
		GateConditionStatusDone, GateConditionStatusOverdue, GateConditionStatusWaived:
		return true
	}
	return false
}

// IsValidStageGateCode 校验阶段门代码
func IsValidStageGateCode(s string) bool {
	switch s {
	case StageGateG0, StageGateG1, StageGateG2, StageGateG3, StageGateG4:
		return true
	}
	return false
}

// IsValidStageGateStatus 校验阶段门决定
func IsValidStageGateStatus(s string) bool {
	switch s {
	case StageGateStatusPending, StageGateStatusPassed,
		StageGateStatusConditionalPass, StageGateStatusFailed:
		return true
	}
	return false
}

// StageGateOrder 返回阶段门顺序（用于校验"只能推进到下一个门"）
func StageGateOrder(code string) int {
	switch code {
	case StageGateG0:
		return 0
	case StageGateG1:
		return 1
	case StageGateG2:
		return 2
	case StageGateG3:
		return 3
	case StageGateG4:
		return 4
	}
	return -1
}

// ProjectStatusForGate 返回阶段门通过后项目应进入的主状态
func ProjectStatusForGate(code string) string {
	switch code {
	case StageGateG0:
		return ProjectStatusInitiated
	case StageGateG1:
		return ProjectStatusPlanning
	case StageGateG2:
		return ProjectStatusInProgress
	case StageGateG3:
		return ProjectStatusAccepting
	case StageGateG4:
		return ProjectStatusClosed
	}
	return ""
}

type TestCase struct {
	ID             string   `json:"id" gorm:"primaryKey;size:64"`
	ProjectID      string   `json:"projectId" gorm:"size:64;not null;index"`
	RequirementID  string   `json:"requirementId,omitempty" gorm:"size:64"`
	Title          string   `json:"title" gorm:"size:256;not null"`
	TestType       string   `json:"testType,omitempty" gorm:"size:32"`
	Priority       string   `json:"priority" gorm:"size:16;default:medium"`
	Preconditions  string   `json:"preconditions,omitempty"`
	TestSteps      []string `json:"testSteps" gorm:"-"`
	TestStepsJSON  string   `json:"-" gorm:"column:test_steps;type:jsonb;default:'[]'"`
	ExpectedResult string   `json:"expectedResult,omitempty"`
	Status         string   `json:"status" gorm:"size:32;default:draft;index"`
	ExecutorID     string   `json:"executorId,omitempty" gorm:"size:64"`
	ExecutedAt     string   `json:"executedAt,omitempty" gorm:"size:32"`
	ActualResult   string   `json:"actualResult,omitempty"`
	BugID          string   `json:"bugId,omitempty" gorm:"size:64"`
	CreatedAt      string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string   `json:"updatedAt" gorm:"size:32"`
}

func (TestCase) TableName() string { return "test_cases" }

type Bug struct {
	ID               string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID        string `json:"projectId" gorm:"size:64;not null;index"`
	TestCaseID       string `json:"testCaseId,omitempty" gorm:"size:64"`
	Title            string `json:"title" gorm:"size:256;not null"`
	Description      string `json:"description,omitempty"`
	BugType          string `json:"bugType,omitempty" gorm:"size:32"`
	Severity         string `json:"severity,omitempty" gorm:"size:16;index"`
	Priority         string `json:"priority" gorm:"size:16;default:medium"`
	Status           string `json:"status" gorm:"size:32;default:new;index"`
	Environment      string `json:"environment,omitempty" gorm:"size:128"`
	StepsToReproduce string `json:"stepsToReproduce,omitempty"`
	ReporterID       string `json:"reporterId,omitempty" gorm:"size:64"`
	AssigneeID       string `json:"assigneeId,omitempty" gorm:"size:64;index"`
	FixerID          string `json:"fixerId,omitempty" gorm:"size:64"`
	FixDescription   string `json:"fixDescription,omitempty"`
	ReportedAt       string `json:"reportedAt,omitempty" gorm:"size:32"`
	AssignedAt       string `json:"assignedAt,omitempty" gorm:"size:32"`
	FixedAt          string `json:"fixedAt,omitempty" gorm:"size:32"`
	VerifiedAt       string `json:"verifiedAt,omitempty" gorm:"size:32"`
	ClosedAt         string `json:"closedAt,omitempty" gorm:"size:32"`
	CreatedAt        string `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string `json:"updatedAt" gorm:"size:32"`
}

func (Bug) TableName() string { return "bugs" }

type DeploymentRecord struct {
	ID                string   `json:"id" gorm:"primaryKey;size:64"`
	ProjectID         string   `json:"projectId" gorm:"size:64;not null;index"`
	Version           string   `json:"version" gorm:"size:64;not null"`
	Environment       string   `json:"environment,omitempty" gorm:"size:32"`
	DeployType        string   `json:"deployType,omitempty" gorm:"size:32"`
	Description       string   `json:"description,omitempty"`
	DeployPlan        string   `json:"deployPlan,omitempty"`
	RollbackPlan      string   `json:"rollbackPlan,omitempty"`
	Checklist         []string `json:"checklist" gorm:"-"`
	ChecklistJSON     string   `json:"-" gorm:"column:checklist;type:jsonb;default:'[]'"`
	Status            string   `json:"status" gorm:"size:32;default:planned;index"`
	DeployedBy        string   `json:"deployedBy,omitempty" gorm:"size:64"`
	DeployedAt        string   `json:"deployedAt,omitempty" gorm:"size:32"`
	VerifiedBy        string   `json:"verifiedBy,omitempty" gorm:"size:64"`
	VerifiedAt        string   `json:"verifiedAt,omitempty" gorm:"size:32"`
	IssuesEncountered string   `json:"issuesEncountered,omitempty"`
	CreatedAt         string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt         string   `json:"updatedAt" gorm:"size:32"`
}

func (DeploymentRecord) TableName() string { return "deployment_records" }

type TrainingRecord struct {
	ID              string   `json:"id" gorm:"primaryKey;size:64"`
	ProjectID       string   `json:"projectId" gorm:"size:64;not null;index"`
	TrainingType    string   `json:"trainingType,omitempty" gorm:"size:32"`
	Title           string   `json:"title" gorm:"size:256;not null"`
	Description     string   `json:"description,omitempty"`
	TrainerID       string   `json:"trainerId,omitempty" gorm:"size:64"`
	TraineeCount    int      `json:"traineeCount,omitempty" gorm:"default:0"`
	Trainees        []string `json:"trainees" gorm:"-"`
	TraineesJSON    string   `json:"-" gorm:"column:trainees;type:jsonb;default:'[]'"`
	TrainingDate    string   `json:"trainingDate,omitempty" gorm:"size:32"`
	DurationHours   float64  `json:"durationHours,omitempty" gorm:"type:decimal(5,2)"`
	Location        string   `json:"location,omitempty" gorm:"size:256"`
	MaterialURL     string   `json:"materialUrl,omitempty" gorm:"size:512"`
	VideoURL        string   `json:"videoUrl,omitempty" gorm:"size:512"`
	AssessmentScore float64  `json:"assessmentScore,omitempty" gorm:"type:decimal(5,2)"`
	FeedbackSummary string   `json:"feedbackSummary,omitempty"`
	Status          string   `json:"status" gorm:"size:32;default:planned"`
	CreatedAt       string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string   `json:"updatedAt" gorm:"size:32"`
}

func (TrainingRecord) TableName() string { return "training_records" }

// ============================================================
// Phase 5: 售后客户成功 (After-sales & Customer Success)
// ============================================================

type SupportTicket struct {
	ID                  string   `json:"id" gorm:"primaryKey;size:64"`
	TicketNumber        string   `json:"ticketNumber" gorm:"size:64;uniqueIndex"`
	CustomerID          string   `json:"customerId" gorm:"size:64;not null;index"`
	ContractID          string   `json:"contractId,omitempty" gorm:"size:64"`
	ProjectID           string   `json:"projectId,omitempty" gorm:"size:64"`
	Title               string   `json:"title" gorm:"size:256;not null"`
	Description         string   `json:"description,omitempty"`
	TicketType          string   `json:"ticketType,omitempty" gorm:"size:32"`
	Priority            string   `json:"priority" gorm:"size:16;default:medium;index"`
	Channel             string   `json:"channel,omitempty" gorm:"size:32"`
	Status              string   `json:"status" gorm:"size:32;default:open;index"`
	AssigneeID          string   `json:"assigneeId,omitempty" gorm:"size:64;index"`
	ReporterID          string   `json:"reporterId,omitempty" gorm:"size:64"`
	ReporterName        string   `json:"reporterName,omitempty" gorm:"size:128"`
	ReporterContact     string   `json:"reporterContact,omitempty" gorm:"size:128"`
	SlaDueAt            string   `json:"slaDueAt,omitempty" gorm:"size:32"`
	ResolvedAt          string   `json:"resolvedAt,omitempty" gorm:"size:32"`
	ClosedAt            string   `json:"closedAt,omitempty" gorm:"size:32"`
	Resolution          string   `json:"resolution,omitempty"`
	SatisfactionScore   int      `json:"satisfactionScore,omitempty"`
	SatisfactionComment string   `json:"satisfactionComment,omitempty"`
	RelatedKBID         string   `json:"relatedKbId,omitempty" gorm:"size:64"`
	EscalationLevel     int      `json:"escalationLevel,omitempty" gorm:"default:0"`
	SlaResponseDueAt    string   `json:"slaResponseDueAt,omitempty" gorm:"size:32"` // SLA响应截止（创建时按sla_configs计算）
	FirstResponseAt     string   `json:"firstResponseAt,omitempty" gorm:"size:32"`  // 首次响应时间
	SlaWarnStage        string   `json:"slaWarnStage,omitempty" gorm:"size:8"`      // SLA预警阶段 空/50/80/100
	ResponseWarnStage   string   `json:"responseWarnStage,omitempty" gorm:"size:8"` // 响应SLA预警阶段 空/50/80/100
	SlaBreached         bool     `json:"slaBreached" gorm:"default:false"`          // SLA是否违约
	SlaPausedAt         *time.Time `json:"slaPausedAt,omitempty" gorm:"type:timestamptz"`
	SlaPausedSeconds    int64    `json:"slaPausedSeconds" gorm:"not null;default:0"`
	ResponsePausedSeconds int64 `json:"responsePausedSeconds" gorm:"not null;default:0"`
	ComplaintLevel      string   `json:"complaintLevel,omitempty" gorm:"size:16"`   // 投诉级别 normal/serious/major
	ReopenCount         int      `json:"reopenCount" gorm:"not null;default:0"`     // 重开次数（#29 投诉自动升级依据）
	VerifiedAt          string   `json:"verifiedAt,omitempty" gorm:"size:32"`       // 客户验证时间
	Tags                []string `json:"tags" gorm:"-"`
	TagsJSON            string   `json:"-" gorm:"column:tags;type:jsonb;default:'[]'"`
	CreatedAt           string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt           string   `json:"updatedAt" gorm:"size:32"`
}

func (SupportTicket) TableName() string { return "support_tickets" }

type SLAConfig struct {
	ID                string  `json:"id" gorm:"primaryKey;size:64"`
	Name              string  `json:"name" gorm:"size:256;not null"`
	ContractID        string  `json:"contractId,omitempty" gorm:"size:64;index"`
	CustomerID        string  `json:"customerId,omitempty" gorm:"size:64"`
	Priority          string  `json:"priority,omitempty" gorm:"size:16"`
	ResponseTimeMin   int     `json:"responseTimeMin,omitempty"`
	ResolutionTimeMin int     `json:"resolutionTimeMin,omitempty"`
	AvailabilityPct   float64 `json:"availabilityPct,omitempty" gorm:"type:decimal(5,2)"`
	SupportHours      string  `json:"supportHours,omitempty" gorm:"size:32"`
	Description       string  `json:"description,omitempty"`
	Status            string  `json:"status" gorm:"size:32;default:active"`
	CreatedAt         string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt         string  `json:"updatedAt" gorm:"size:32"`
}

func (SLAConfig) TableName() string { return "sla_configs" }

type HealthScoreConfig struct {
	ID                 string `json:"id" gorm:"primaryKey;size:64"`
	CompletenessWeight int    `json:"completenessWeight" gorm:"default:20"`
	FollowUpWeight     int    `json:"followUpWeight" gorm:"default:30"`
	ActivityWeight     int    `json:"activityWeight" gorm:"default:30"`
	OpportunityWeight  int    `json:"opportunityWeight" gorm:"default:20"`
	FollowUpThresholds string `json:"followUpThresholds" gorm:"size:128;default:'7,14,30,60'"`
	ActivityThresholds string `json:"activityThresholds" gorm:"size:128;default:'10,5,2'"`
	UpdatedAt          string `json:"updatedAt" gorm:"size:32"`
}

func (HealthScoreConfig) TableName() string { return "health_score_configs" }

type ChangeRequest struct {
	ID                  string   `json:"id" gorm:"primaryKey;size:64"`
	CustomerID          string   `json:"customerId" gorm:"size:64;not null;index"`
	ContractID          string   `json:"contractId,omitempty" gorm:"size:64"`
	ProjectID           string   `json:"projectId,omitempty" gorm:"size:64"`
	TicketID            string   `json:"ticketId,omitempty" gorm:"size:64"`
	Title               string   `json:"title" gorm:"size:256;not null"`
	Description         string   `json:"description" gorm:"not null"`
	ChangeType          string   `json:"changeType,omitempty" gorm:"size:32"`
	ChangeCategory      string   `json:"changeCategory,omitempty" gorm:"size:32"`
	ImpactAnalysis      string   `json:"impactAnalysis,omitempty"`
	ImpactCost          float64  `json:"impactCost,omitempty" gorm:"type:decimal(14,2)"`
	ImpactSchedule      int      `json:"impactSchedule,omitempty"`
	RiskAssessment      string   `json:"riskAssessment,omitempty"`
	Status              string   `json:"status" gorm:"size:32;default:submitted;index"`
	ApplicantID         string   `json:"applicantId,omitempty" gorm:"size:64"`
	CCBMembers          []string `json:"ccbMembers" gorm:"-"`
	CCBMembersJSON      string   `json:"-" gorm:"column:ccb_members;type:jsonb;default:'[]'"`
	ApproverID          string   `json:"approverId,omitempty" gorm:"size:64"`
	ApprovedAt          string   `json:"approvedAt,omitempty" gorm:"size:32"`
	ImplementerID       string   `json:"implementerId,omitempty" gorm:"size:64"`
	ImplementedAt       string   `json:"implementedAt,omitempty" gorm:"size:32"`
	VerifiedAt          string   `json:"verifiedAt,omitempty" gorm:"size:32"`
	ImplementationNotes string   `json:"implementationNotes,omitempty"`
	CreatedAt           string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt           string   `json:"updatedAt" gorm:"size:32"`
}

func (ChangeRequest) TableName() string { return "change_requests" }

type CustomerSatisfactionSurvey struct {
	ID              string   `json:"id" gorm:"primaryKey;size:64"`
	CustomerID      string   `json:"customerId" gorm:"size:64;not null;index"`
	ContractID      string   `json:"contractId,omitempty" gorm:"size:64"`
	ProjectID       string   `json:"projectId,omitempty" gorm:"size:64"`
	SurveyType      string   `json:"surveyType,omitempty" gorm:"size:32;index"`
	SurveyPeriod    string   `json:"surveyPeriod,omitempty" gorm:"size:16"`
	NPSScore        int      `json:"npsScore,omitempty"`
	CSATScore       float64  `json:"csatScore,omitempty" gorm:"type:decimal(3,2)"`
	CESScore        float64  `json:"cesScore,omitempty" gorm:"type:decimal(3,2)"`
	ResponseRate    float64  `json:"responseRate,omitempty" gorm:"type:decimal(5,2)"`
	Responses       []string `json:"responses" gorm:"-"`
	ResponsesJSON   string   `json:"-" gorm:"column:responses;type:jsonb;default:'[]'"`
	Summary         string   `json:"summary,omitempty"`
	ActionItems     []string `json:"actionItems" gorm:"-"`
	ActionItemsJSON string   `json:"-" gorm:"column:action_items;type:jsonb;default:'[]'"`
	ConductedBy     string   `json:"conductedBy,omitempty" gorm:"size:64"`
	ConductedAt     string   `json:"conductedAt,omitempty" gorm:"size:32"`
	CreatedAt       string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string   `json:"updatedAt" gorm:"size:32"`
}

func (CustomerSatisfactionSurvey) TableName() string { return "customer_satisfaction_surveys" }

type KnowledgeBaseArticle struct {
	ID                   string   `json:"id" gorm:"primaryKey;size:64"`
	Title                string   `json:"title" gorm:"size:256;not null"`
	Category             string   `json:"category,omitempty" gorm:"size:64;index"`
	Content              string   `json:"content" gorm:"not null"`
	Tags                 []string `json:"tags" gorm:"-"`
	TagsJSON             string   `json:"-" gorm:"column:tags;type:jsonb;default:'[]'"`
	RelatedProduct       string   `json:"relatedProduct,omitempty" gorm:"size:256"`
	RelatedTicketIDs     []string `json:"relatedTicketIds" gorm:"-"`
	RelatedTicketIDsJSON string   `json:"-" gorm:"column:related_ticket_ids;type:jsonb;default:'[]'"`
	AuthorID             string   `json:"authorId,omitempty" gorm:"size:64"`
	ViewCount            int      `json:"viewCount,omitempty" gorm:"default:0"`
	HelpfulCount         int      `json:"helpfulCount,omitempty" gorm:"default:0"`
	UnhelpfulCount       int      `json:"unhelpfulCount,omitempty" gorm:"default:0"`
	Status               string   `json:"status" gorm:"size:32;default:draft;index"`
	PublishedAt          string   `json:"publishedAt,omitempty" gorm:"size:32"`
	CreatedAt            string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt            string   `json:"updatedAt" gorm:"size:32"`
}

func (KnowledgeBaseArticle) TableName() string { return "knowledge_base_articles" }

type OperationLog struct {
	ID              string   `json:"id" gorm:"primaryKey;size:64"`
	ProjectID       string   `json:"projectId,omitempty" gorm:"size:64;index"`
	CustomerID      string   `json:"customerId,omitempty" gorm:"size:64;index"`
	LogType         string   `json:"logType,omitempty" gorm:"size:32"`
	Title           string   `json:"title" gorm:"size:256;not null"`
	Description     string   `json:"description,omitempty"`
	LogDate         string   `json:"logDate" gorm:"size:32;not null;index"`
	OperatorID      string   `json:"operatorId,omitempty" gorm:"size:64"`
	DurationMin     int      `json:"durationMin,omitempty"`
	Result          string   `json:"result,omitempty" gorm:"size:32"`
	IssuesFound     string   `json:"issuesFound,omitempty"`
	ActionsTaken    string   `json:"actionsTaken,omitempty"`
	Attachments     []string `json:"attachments" gorm:"-"`
	AttachmentsJSON string   `json:"-" gorm:"column:attachments;type:jsonb;default:'[]'"`
	CreatedAt       string   `json:"createdAt" gorm:"size:32"`
}

func (OperationLog) TableName() string { return "operation_logs" }

type IncidentReport struct {
	ID                  string `json:"id" gorm:"primaryKey;size:64"`
	TicketID            string `json:"ticketId,omitempty" gorm:"size:64"`
	ProjectID           string `json:"projectId,omitempty" gorm:"size:64;index"`
	CustomerID          string `json:"customerId,omitempty" gorm:"size:64"`
	Title               string `json:"title" gorm:"size:256;not null"`
	IncidentType        string `json:"incidentType,omitempty" gorm:"size:32"`
	Severity            string `json:"severity,omitempty" gorm:"size:16;index"`
	DetectedAt          string `json:"detectedAt" gorm:"size:32;not null"`
	ResolvedAt          string `json:"resolvedAt,omitempty" gorm:"size:32"`
	DowntimeDurationMin int    `json:"downtimeDurationMin,omitempty"`
	AffectedUsers       int    `json:"affectedUsers,omitempty"`
	RootCause           string `json:"rootCause,omitempty"`
	ImpactAnalysis      string `json:"impactAnalysis,omitempty"`
	Resolution          string `json:"resolution,omitempty"`
	PreventiveActions   string `json:"preventiveActions,omitempty"`
	Postmortem          string `json:"postmortem,omitempty"`
	Status              string `json:"status" gorm:"size:32;default:investigating;index"`
	CreatedAt           string `json:"createdAt" gorm:"size:32"`
	UpdatedAt           string `json:"updatedAt" gorm:"size:32"`
}

func (IncidentReport) TableName() string { return "incident_reports" }

// ServiceReport 售后服务报告（增量5 CS-03，#461-463：运维月报/季度/年度）
type ServiceReport struct {
	ID               string  `json:"id" gorm:"primaryKey;size:64"`
	ReportNumber     string  `json:"reportNumber" gorm:"size:64;uniqueIndex"`
	CustomerID       string  `json:"customerId" gorm:"size:64;not null;index"`
	CustomerName     string  `json:"customerName,omitempty" gorm:"size:256"`
	ReportType       string  `json:"reportType" gorm:"size:16;not null"` // monthly/quarterly/annual
	Period           string  `json:"period" gorm:"size:16;not null"`     // 2026-07 / 2026-Q3 / 2026
	TicketTotal      int     `json:"ticketTotal" gorm:"default:0"`
	TicketResolved   int     `json:"ticketResolved" gorm:"default:0"`
	SlaCompliancePct float64 `json:"slaCompliancePct,omitempty" gorm:"type:decimal(5,2)"`
	IncidentCount    int     `json:"incidentCount" gorm:"default:0"`
	AvgSatisfaction  float64 `json:"avgSatisfaction,omitempty" gorm:"type:decimal(3,2)"`
	HealthScore      int     `json:"healthScore,omitempty"`
	OpsSummary       string  `json:"opsSummary,omitempty" gorm:"type:text"`
	Improvement      string  `json:"improvement,omitempty" gorm:"type:text"`
	Status           string  `json:"status" gorm:"size:16;default:draft"` // draft/published
	IsAuto           bool    `json:"isAuto" gorm:"default:false"`
	GeneratedBy      string  `json:"generatedBy,omitempty" gorm:"size:64"`
	PublishedAt      string  `json:"publishedAt,omitempty" gorm:"size:32"`
	Remark           string  `json:"remark,omitempty"`
	CreatedAt        string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string  `json:"updatedAt" gorm:"size:32"`
}

func (ServiceReport) TableName() string { return "service_reports" }

// ServiceImprovementPlan 服务改进计划（增量5 #464）
type ServiceImprovementPlan struct {
	ID         string `json:"id" gorm:"primaryKey;size:64"`
	CustomerID string `json:"customerId" gorm:"size:64;not null;index"`
	ReportID   string `json:"reportId,omitempty" gorm:"size:64"`
	Title      string `json:"title" gorm:"size:256;not null"`
	Priority   string `json:"priority" gorm:"size:16;default:medium"` // low/medium/high
	Measures   string `json:"measures,omitempty" gorm:"type:text"`
	OwnerID    string `json:"ownerId,omitempty" gorm:"size:64"`
	DueDate    string `json:"dueDate,omitempty" gorm:"size:32"`
	Status     string `json:"status" gorm:"size:16;default:open;index"` // open/in_progress/done/cancelled
	Result     string `json:"result,omitempty" gorm:"type:text"`
	CreatedAt  string `json:"createdAt" gorm:"size:32"`
	UpdatedAt  string `json:"updatedAt" gorm:"size:32"`
}

func (ServiceImprovementPlan) TableName() string { return "service_improvement_plans" }

// RetentionMeasure 挽留措施条目（retention_plans.measures JSON）
type RetentionMeasure struct {
	Measure string `json:"measure"`
	Owner   string `json:"owner,omitempty"`
	DueDate string `json:"dueDate,omitempty"`
	Done    bool   `json:"done"`
}

// RetentionPlan 客户挽留计划（增量5 CS-01，#458）
type RetentionPlan struct {
	ID           string             `json:"id" gorm:"primaryKey;size:64"`
	CustomerID   string             `json:"customerId" gorm:"size:64;not null;index"`
	PlanName     string             `json:"planName" gorm:"size:256;not null"`
	ChurnSignal  string             `json:"churnSignal,omitempty" gorm:"size:64"`
	Measures     []RetentionMeasure `json:"measures" gorm:"-"`
	MeasuresJSON string             `json:"-" gorm:"column:measures;type:jsonb;default:'[]'"`
	Status       string             `json:"status" gorm:"size:16;default:open;index"` // open/in_progress/won_back/cancelled
	OwnerID      string             `json:"ownerId,omitempty" gorm:"size:64"`
	StartDate    string             `json:"startDate,omitempty" gorm:"size:32"`
	EndDate      string             `json:"endDate,omitempty" gorm:"size:32"`
	Effect       string             `json:"effect,omitempty" gorm:"type:text"`
	CreatedAt    string             `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string             `json:"updatedAt" gorm:"size:32"`
}

func (RetentionPlan) TableName() string { return "retention_plans" }

// ============================================================
// Phase 6: 续约增购 (Renewal & Expansion)
// ============================================================

type RenewalOpportunity struct {
	ID                  string   `json:"id" gorm:"primaryKey;size:64"`
	RenewalNumber       string   `json:"renewalNumber" gorm:"size:64;uniqueIndex"`
	OriginalContractID  string   `json:"originalContractId" gorm:"size:64;not null;index"`
	CustomerID          string   `json:"customerId" gorm:"size:64;not null;index"`
	Title               string   `json:"title" gorm:"size:256;not null"`
	RenewalType         string   `json:"renewalType,omitempty" gorm:"size:32"`
	CurrentAmount       float64  `json:"currentAmount,omitempty" gorm:"type:decimal(14,2)"`
	ProposedAmount      float64  `json:"proposedAmount,omitempty" gorm:"type:decimal(14,2)"`
	FinalAmount         float64  `json:"finalAmount,omitempty" gorm:"type:decimal(14,2)"`
	ExpiryDate          string   `json:"expiryDate,omitempty" gorm:"size:32;index"`
	RenewalStartDate    string   `json:"renewalStartDate,omitempty" gorm:"size:32"`
	RenewalEndDate      string   `json:"renewalEndDate,omitempty" gorm:"size:32"`
	RenewalPeriodMonths int      `json:"renewalPeriodMonths,omitempty"`
	Status              string   `json:"status" gorm:"size:32;default:identified;index"`
	WinProbability      int      `json:"winProbability,omitempty" gorm:"default:50"`
	OwnerID             string   `json:"ownerId,omitempty" gorm:"size:64"`
	CompetitorInfo      string   `json:"competitorInfo,omitempty"`
	CustomerFeedback    string   `json:"customerFeedback,omitempty"`
	RiskFactors         []string `json:"riskFactors" gorm:"-"`
	RiskFactorsJSON     string   `json:"-" gorm:"column:risk_factors;type:jsonb;default:'[]'"`
	ActionPlan          string   `json:"actionPlan,omitempty"`
	ContractID          string   `json:"contractId,omitempty" gorm:"column:contract_id;size:64;index"` // Sprint4 L9：赢单生成的续约合同回写
	Remark              string   `json:"remark,omitempty"`
	CreatedAt           string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt           string   `json:"updatedAt" gorm:"size:32"`
}

func (RenewalOpportunity) TableName() string { return "renewal_opportunities" }

// RenewalRecord 续约沟通/谈判记录（增量5 RENEW-01，#466/#468）
type RenewalRecord struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	RenewalID    string `json:"renewalId" gorm:"size:64;not null;index"`
	RecordType   string `json:"recordType" gorm:"size:16;not null"` // contact/negotiation/concession
	Content      string `json:"content" gorm:"type:text;not null"`
	OperatorID   string `json:"operatorId,omitempty" gorm:"size:64"`
	OperatorName string `json:"operatorName,omitempty" gorm:"size:128"`
	CreatedAt    string `json:"createdAt" gorm:"size:32"`
}

func (RenewalRecord) TableName() string { return "renewal_records" }

type UpsellOpportunity struct {
	ID              string  `json:"id" gorm:"primaryKey;size:64"`
	CustomerID      string  `json:"customerId" gorm:"size:64;not null;index"`
	ContractID      string  `json:"contractId,omitempty" gorm:"size:64"`
	OpportunityID   string  `json:"opportunityId,omitempty" gorm:"size:64"`
	Title           string  `json:"title" gorm:"size:256;not null"`
	UpsellType      string  `json:"upsellType,omitempty" gorm:"size:32"`
	Description     string  `json:"description,omitempty"`
	EstimatedAmount float64 `json:"estimatedAmount,omitempty" gorm:"type:decimal(14,2)"`
	QuotedAmount    float64 `json:"quotedAmount,omitempty" gorm:"type:decimal(14,2)"`
	FinalAmount     float64 `json:"finalAmount,omitempty" gorm:"type:decimal(14,2)"`
	Status          string  `json:"status" gorm:"size:32;default:identified;index"`
	Probability     int     `json:"probability,omitempty" gorm:"default:50"`
	OwnerID         string  `json:"ownerId,omitempty" gorm:"size:64"`
	NeedDescription string  `json:"needDescription,omitempty"`
	Timeline        string  `json:"timeline,omitempty" gorm:"size:64"`
	Remark          string  `json:"remark,omitempty"`
	CreatedAt       string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string  `json:"updatedAt" gorm:"size:32"`
}

func (UpsellOpportunity) TableName() string { return "upsell_opportunities" }

type CrossSellOpportunity struct {
	ID              string  `json:"id" gorm:"primaryKey;size:64"`
	CustomerID      string  `json:"customerId" gorm:"size:64;not null;index"`
	Title           string  `json:"title" gorm:"size:256;not null"`
	ProductLine     string  `json:"productLine,omitempty" gorm:"size:128"`
	Description     string  `json:"description,omitempty"`
	EstimatedAmount float64 `json:"estimatedAmount,omitempty" gorm:"type:decimal(14,2)"`
	Status          string  `json:"status" gorm:"size:32;default:identified;index"`
	Probability     int     `json:"probability,omitempty" gorm:"default:30"`
	OwnerID         string  `json:"ownerId,omitempty" gorm:"size:64"`
	Source          string  `json:"source,omitempty" gorm:"size:32"`
	Remark          string  `json:"remark,omitempty"`
	CreatedAt       string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string  `json:"updatedAt" gorm:"size:32"`
}

func (CrossSellOpportunity) TableName() string { return "cross_sell_opportunities" }

type CustomerExpansionRecord struct {
	ID             string  `json:"id" gorm:"primaryKey;size:64"`
	CustomerID     string  `json:"customerId" gorm:"size:64;not null;index"`
	ExpansionType  string  `json:"expansionType,omitempty" gorm:"size:32"`
	TargetEntity   string  `json:"targetEntity,omitempty" gorm:"size:256"`
	Description    string  `json:"description,omitempty"`
	Status         string  `json:"status" gorm:"size:32;default:identified"`
	ContactPerson  string  `json:"contactPerson,omitempty" gorm:"size:128"`
	EstimatedValue float64 `json:"estimatedValue,omitempty" gorm:"type:decimal(14,2)"`
	ActualValue    float64 `json:"actualValue,omitempty" gorm:"type:decimal(14,2)"`
	OwnerID        string  `json:"ownerId,omitempty" gorm:"size:64"`
	Remark         string  `json:"remark,omitempty"`
	CreatedAt      string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string  `json:"updatedAt" gorm:"size:32"`
}

func (CustomerExpansionRecord) TableName() string { return "customer_expansion_records" }

type WalletShareAnalysis struct {
	ID                   string   `json:"id" gorm:"primaryKey;size:64"`
	CustomerID           string   `json:"customerId" gorm:"size:64;not null;index"`
	AnalysisPeriod       string   `json:"analysisPeriod,omitempty" gorm:"size:16"`
	CustomerTotalBudget  float64  `json:"customerTotalBudget,omitempty" gorm:"type:decimal(14,2)"`
	OurShare             float64  `json:"ourShare,omitempty" gorm:"type:decimal(14,2)"`
	CompetitorShares     []string `json:"competitorShares" gorm:"-"`
	CompetitorSharesJSON string   `json:"-" gorm:"column:competitor_shares;type:jsonb;default:'[]'"`
	OurPercentage        float64  `json:"ourPercentage,omitempty" gorm:"type:decimal(5,2)"`
	GrowthPotential      float64  `json:"growthPotential,omitempty" gorm:"type:decimal(14,2)"`
	AnalysisSummary      string   `json:"analysisSummary,omitempty"`
	Recommendations      string   `json:"recommendations,omitempty"`
	AnalyzedBy           string   `json:"analyzedBy,omitempty" gorm:"size:64"`
	AnalyzedAt           string   `json:"analyzedAt,omitempty" gorm:"size:32"`
	CreatedAt            string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt            string   `json:"updatedAt" gorm:"size:32"`
}

func (WalletShareAnalysis) TableName() string { return "wallet_share_analyses" }

// ── 贯穿性管理实践：周报/月报 ────────────────────

// WeeklyReport represents a project weekly report (PRAC-01)
type WeeklyReport struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID    string `json:"projectId" gorm:"size:64;not null;index"`
	ProjectName  string `json:"projectName" gorm:"size:256"`
	ReportPeriod string `json:"reportPeriod" gorm:"size:16;not null;index"` // "2026-W30"
	WeekStart    string `json:"weekStart" gorm:"size:16"`                   // "2026-07-27"
	WeekEnd      string `json:"weekEnd" gorm:"size:16"`                     // "2026-08-02"
	Status       string `json:"status" gorm:"size:16;default:draft;index"`  // draft/submitted/reviewed/archived
	Summary      string `json:"summary,omitempty"`                          // PM填写的总体摘要

	// ── 自动聚合数据 (Auto-populated) ──
	TasksCompleted            int      `json:"tasksCompleted" gorm:"default:0"`
	TasksInProgress           int      `json:"tasksInProgress" gorm:"default:0"`
	TasksDelayed              int      `json:"tasksDelayed" gorm:"default:0"`
	NewTasks                  []string `json:"newTasks" gorm:"-"` // 本周新增任务标题
	NewTasksJSON              string   `json:"-" gorm:"column:new_tasks;type:jsonb;default:'[]'"`
	RisksNew                  []string `json:"risksNew" gorm:"-"` // 本周新增风险
	RisksNewJSON              string   `json:"-" gorm:"column:risks_new;type:jsonb;default:'[]'"`
	RisksChanged              []string `json:"risksChanged" gorm:"-"` // 本周风险状态变化
	RisksChangedJSON          string   `json:"-" gorm:"column:risks_changed;type:jsonb;default:'[]'"`
	IssuesNew                 []string `json:"issuesNew" gorm:"-"` // 本周新增问题
	IssuesNewJSON             string   `json:"-" gorm:"column:issues_new;type:jsonb;default:'[]'"`
	IssuesUnresolved          []string `json:"issuesUnresolved" gorm:"-"` // 未解决问题Top5
	IssuesUnresolvedJSON      string   `json:"-" gorm:"column:issues_unresolved;type:jsonb;default:'[]'"`
	MilestonesReached         []string `json:"milestonesReached" gorm:"-"` // 本周达成的里程碑
	MilestonesReachedJSON     string   `json:"-" gorm:"column:milestones_reached;type:jsonb;default:'[]'"`
	DeliverablesCompleted     []string `json:"deliverablesCompleted" gorm:"-"` // 本周完成的交付物
	DeliverablesCompletedJSON string   `json:"-" gorm:"column:deliverables_completed;type:jsonb;default:'[]'"`
	ChangesThisWeek           []string `json:"changesThisWeek" gorm:"-"` // 本周变更
	ChangesThisWeekJSON       string   `json:"-" gorm:"column:changes_this_week;type:jsonb;default:'[]'"`
	CostThisWeek              float64  `json:"costThisWeek" gorm:"type:decimal(14,2);default:0"`         // 本周成本增量（#20：本期累计-上期累计快照）
	CostToDate                float64  `json:"costToDate" gorm:"type:decimal(14,2);default:0"`           // 生成时累计成本快照（#20：供下期算周增量）
	BudgetConsumptionRate     float64  `json:"budgetConsumptionRate" gorm:"type:decimal(5,2);default:0"` // 预算消耗率%

	// ── PM手动补充 ──
	LastWeekPlan       string `json:"lastWeekPlan,omitempty"`       // 上期提交的下周计划（#13：供本期承诺核对，自动生成）
	PlanForNextWeek    string `json:"planForNextWeek,omitempty"`    // 下周计划
	DeviationAnalysis  string `json:"deviationAnalysis,omitempty"`  // 进度偏差分析
	RiskOverview       string `json:"riskOverview,omitempty"`       // 风险概述
	CoordinationNeeded string `json:"coordinationNeeded,omitempty"` // 需上级协调事项
	CustomerFeedback   string `json:"customerFeedback,omitempty"`   // 客户反馈

	// ── 审批与元数据 ──
	SubmittedBy     string `json:"submittedBy,omitempty" gorm:"size:64"`
	SubmittedAt     string `json:"submittedAt,omitempty" gorm:"size:32"`
	ReviewedBy      string `json:"reviewedBy,omitempty" gorm:"size:64"`
	ReviewedAt      string `json:"reviewedAt,omitempty" gorm:"size:32"`
	ReviewComment   string `json:"reviewComment,omitempty"`
	IsAutoGenerated bool   `json:"isAutoGenerated" gorm:"default:false"`
	CreatedAt       string `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string `json:"updatedAt" gorm:"size:32"`
}

func (WeeklyReport) TableName() string { return "weekly_reports" }

// WorkReport 工作日报/周报（销售/售前/交付/售后四角色统一报告，关联相关业务实体）
// reportType: daily/weekly；roleType: sales/presales/delivery/support
// 关联实体四选多（至少其一）：客户/商机/项目/工单
type WorkReport struct {
	ID         string `json:"id" gorm:"primaryKey;size:64"`
	ReportType string `json:"reportType" gorm:"size:8;not null;index"`   // daily 日报 / weekly 周报
	RoleType   string `json:"roleType" gorm:"size:16;not null;index"`    // sales/presales/delivery/support
	AuthorID   string `json:"authorId,omitempty" gorm:"size:64;index"`
	AuthorName string `json:"authorName,omitempty" gorm:"size:128"`
	ReportDate string `json:"reportDate" gorm:"size:16;not null;index"` // 日报=2026-09-04；周报=2026-W36

	// ── 关联实体（按角色关联主实体，至少一项）──
	CustomerID      string `json:"customerId,omitempty" gorm:"size:64;index"`
	CustomerName    string `json:"customerName,omitempty" gorm:"size:256"`
	OpportunityID   string `json:"opportunityId,omitempty" gorm:"size:64;index"`
	OpportunityName string `json:"opportunityName,omitempty" gorm:"size:256"`
	ProjectID       string `json:"projectId,omitempty" gorm:"size:64;index"`
	ProjectName     string `json:"projectName,omitempty" gorm:"size:256"`
	TicketID        string `json:"ticketId,omitempty" gorm:"size:64;index"`
	TicketNumber    string `json:"ticketNumber,omitempty" gorm:"size:64"`

	// ── 内容 ──
	Done   string  `json:"done" gorm:"type:text;not null"`              // 已完成工作（必填）
	Plan   string  `json:"plan,omitempty" gorm:"type:text"`             // 明日/下周计划
	Issues string  `json:"issues,omitempty" gorm:"type:text"`           // 问题与所需支持
	Hours  float64 `json:"hours,omitempty" gorm:"type:decimal(5,1)"`    // 投入工时

	Status    string `json:"status" gorm:"size:16;default:draft;index"` // draft/submitted
	CreatedAt string `json:"createdAt" gorm:"size:32"`
	UpdatedAt string `json:"updatedAt" gorm:"size:32"`
}

func (WorkReport) TableName() string { return "work_reports" }

// MonthlyReport represents a project monthly report (PRAC-02)
type MonthlyReport struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID    string `json:"projectId" gorm:"size:64;not null;index"`
	ProjectName  string `json:"projectName" gorm:"size:256"`
	ReportPeriod string `json:"reportPeriod" gorm:"size:16;not null;index"` // "2026-07"
	MonthStart   string `json:"monthStart" gorm:"size:16"`
	MonthEnd     string `json:"monthEnd" gorm:"size:16"`
	Status       string `json:"status" gorm:"size:16;default:draft;index"` // draft/submitted/reviewed/archived
	Summary      string `json:"summary,omitempty"`                         // PM总体概述

	// ── EVM 挣值分析 (Auto-calculated) ──
	PV                    float64 `json:"pv" gorm:"column:pv;type:decimal(14,2);default:0"`   // 计划价值
	EV                    float64 `json:"ev" gorm:"column:ev;type:decimal(14,2);default:0"`   // 挣值
	AC                    float64 `json:"ac" gorm:"column:ac;type:decimal(14,2);default:0"`   // 实际成本
	CPI                   float64 `json:"cpi" gorm:"column:cpi;type:decimal(6,3);default:0"`  // 成本绩效指数（0=无度量，不得伪装健康值1）
	SPI                   float64 `json:"spi" gorm:"column:spi;type:decimal(6,3);default:0"`  // 进度绩效指数（0=无度量，不得伪装健康值1）
	EAC                   float64 `json:"eac" gorm:"column:eac;type:decimal(14,2);default:0"` // 完工估算
	BudgetTotal           float64 `json:"budgetTotal" gorm:"column:budget_total;type:decimal(14,2);default:0"`
	CostToDate            float64 `json:"costToDate" gorm:"column:cost_to_date;type:decimal(14,2);default:0"`
	BudgetConsumptionRate float64 `json:"budgetConsumptionRate" gorm:"column:budget_consumption_rate;type:decimal(5,2);default:0"`

	// ── 质量数据 (Auto) ──
	QualityDefectsNew    int     `json:"qualityDefectsNew" gorm:"default:0"`
	QualityDefectsClosed int     `json:"qualityDefectsClosed" gorm:"default:0"`
	QualityDefectsOpen   int     `json:"qualityDefectsOpen" gorm:"default:0"`
	QualityDefectDensity float64 `json:"qualityDefectDensity" gorm:"column:quality_defect_density;type:decimal(5,2)"`
	QualityTestPassRate  float64 `json:"qualityTestPassRate" gorm:"column:quality_test_pass_rate;type:decimal(5,2)"`
	QualityReworkRate    float64 `json:"qualityReworkRate" gorm:"column:quality_rework_rate;type:decimal(5,2)"`

	// ── 范围变更 (Auto) ──
	ScopeChangesNew      int  `json:"scopeChangesNew" gorm:"default:0"`
	ScopeChangesModified int  `json:"scopeChangesModified" gorm:"default:0"`
	ScopeChangesDeleted  int  `json:"scopeChangesDeleted" gorm:"default:0"`
	ScopeCreepWarning    bool `json:"scopeCreepWarning" gorm:"default:false"`

	// ── 自动聚合数据 ──
	TasksCompleted        int      `json:"tasksCompleted" gorm:"default:0"`
	TasksInProgress       int      `json:"tasksInProgress" gorm:"default:0"`
	TasksDelayed          int      `json:"tasksDelayed" gorm:"default:0"`
	MilestonesReached     []string `json:"milestonesReached" gorm:"-"`
	MilestonesReachedJSON string   `json:"-" gorm:"column:milestones_reached;type:jsonb;default:'[]'"`
	RisksNew              []string `json:"risksNew" gorm:"-"`
	RisksNewJSON          string   `json:"-" gorm:"column:risks_new;type:jsonb;default:'[]'"`
	RisksClosed           int      `json:"risksClosed" gorm:"default:0"`
	Top5Risks             []string `json:"top5Risks" gorm:"-"`
	Top5RisksJSON         string   `json:"-" gorm:"column:top5_risks;type:jsonb;default:'[]'"`
	IssuesNew             int      `json:"issuesNew" gorm:"default:0"`
	IssuesResolved        int      `json:"issuesResolved" gorm:"default:0"`
	IssuesUnresolved      int      `json:"issuesUnresolved" gorm:"default:0"`

	// ── PM手动补充 ──
	ScheduleAnalysis          string `json:"scheduleAnalysis,omitempty"`
	CostAnalysis              string `json:"costAnalysis,omitempty"`
	QualityAnalysis           string `json:"qualityAnalysis,omitempty"`
	ScopeAnalysis             string `json:"scopeAnalysis,omitempty"`
	RiskAnalysis              string `json:"riskAnalysis,omitempty"`
	ResourceAnalysis          string `json:"resourceAnalysis,omitempty"`
	CustomerCommunication     string `json:"customerCommunication,omitempty"`
	NextMonthPlan             string `json:"nextMonthPlan,omitempty"`
	ManagementRecommendations string `json:"managementRecommendations,omitempty"`

	// ── 审批与元数据 ──
	SubmittedBy         string   `json:"submittedBy,omitempty" gorm:"size:64"`
	SubmittedAt         string   `json:"submittedAt,omitempty" gorm:"size:32"`
	ReviewedBy          string   `json:"reviewedBy,omitempty" gorm:"size:64"`
	ReviewedAt          string   `json:"reviewedAt,omitempty" gorm:"size:32"`
	ReviewComment       string   `json:"reviewComment,omitempty"`
	IsAutoGenerated     bool     `json:"isAutoGenerated" gorm:"default:false"`
	WeeklyReportIDs     []string `json:"weeklyReportIds" gorm:"-"` // 聚合的周报ID列表
	WeeklyReportIDsJSON string   `json:"-" gorm:"column:weekly_report_ids;type:jsonb;default:'[]'"`
	CreatedAt           string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt           string   `json:"updatedAt" gorm:"size:32"`
}

func (MonthlyReport) TableName() string { return "monthly_reports" }

// ── 贯穿性管理实践：会议管理 (PRAC-04) ────────────────────

// Meeting represents a project meeting record
type Meeting struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID    string `json:"projectId" gorm:"size:64;not null;index"`
	ProjectName  string `json:"projectName" gorm:"size:256"`
	Type         string `json:"type" gorm:"size:32;default:weekly;index"` // daily_standup/weekly/monthly_review/milestone_review/requirement_review/design_review/ccb/risk_review/retrospective/customer_comm/other
	Title        string `json:"title" gorm:"size:512;not null"`
	ScheduleDate string `json:"scheduleDate" gorm:"size:16;index"`    // "2026-08-05"
	StartTime    string `json:"startTime" gorm:"size:8"`              // "09:00"
	EndTime      string `json:"endTime" gorm:"size:8"`                // "10:00"
	Location     string `json:"location,omitempty" gorm:"size:256"`   // 线下地点
	OnlineLink   string `json:"onlineLink,omitempty" gorm:"size:512"` // 线上链接

	// ── 议程 ──
	Agenda     []MeetingAgendaItem `json:"agenda" gorm:"-"`
	AgendaJSON string              `json:"-" gorm:"column:agenda;type:jsonb;default:'[]'"`

	// ── 参会人 + 签到 ──
	Participants     []MeetingParticipant `json:"participants" gorm:"-"`
	ParticipantsJSON string               `json:"-" gorm:"column:participants;type:jsonb;default:'[]'"`

	// ── 角色 ──
	HostID         string `json:"hostId" gorm:"size:64"` // 主持人
	HostName       string `json:"hostName" gorm:"size:128"`
	RecordedByID   string `json:"recordedById" gorm:"size:64"` // 记录人
	RecordedByName string `json:"recordedByName" gorm:"size:128"`

	// ── 纪要内容 ──
	DiscussionSummary string `json:"discussionSummary,omitempty"` // 讨论摘要
	KeyConclusions    string `json:"keyConclusions,omitempty"`    // 主要结论

	// ── 决策记录 (JSONB) ──
	Decisions     []MeetingDecision `json:"decisions" gorm:"-"`
	DecisionsJSON string            `json:"-" gorm:"column:decisions;type:jsonb;default:'[]'"`

	// ── 关联 ──
	RelatedTasks      []string `json:"relatedTasks" gorm:"-"` // 关联任务ID列表
	RelatedTasksJSON  string   `json:"-" gorm:"column:related_tasks;type:jsonb;default:'[]'"`
	RelatedRisks      []string `json:"relatedRisks" gorm:"-"`
	RelatedRisksJSON  string   `json:"-" gorm:"column:related_risks;type:jsonb;default:'[]'"`
	RelatedIssues     []string `json:"relatedIssues" gorm:"-"`
	RelatedIssuesJSON string   `json:"-" gorm:"column:related_issues;type:jsonb;default:'[]'"`

	// ── 状态与重复 ──
	Status         string `json:"status" gorm:"size:16;default:scheduled;index"` // scheduled/in_progress/completed/canceled
	IsRepeating    bool   `json:"isRepeating" gorm:"default:false"`              // 是否重复会议
	RecurrenceRule string `json:"recurrenceRule,omitempty" gorm:"size:64"`       // RRULE

	// ── 提醒 ──
	Reminder15Min bool `json:"reminder15Min" gorm:"default:true"` // 会前15分钟提醒
	Reminder1Day  bool `json:"reminder1Day" gorm:"default:true"`  // 会前1天提醒

	CreatedAt string `json:"createdAt" gorm:"size:32"`
	UpdatedAt string `json:"updatedAt" gorm:"size:32"`
}

type MeetingAgendaItem struct {
	Topic      string `json:"topic"`                // 议题
	Presenter  string `json:"presenter"`            // 主讲人
	Duration   int    `json:"duration"`             // 预计时长(分钟)
	Conclusion string `json:"conclusion,omitempty"` // 讨论结论
}

type MeetingParticipant struct {
	UserID   string `json:"userId,omitempty"`
	Name     string `json:"name"`
	Role     string `json:"role,omitempty"` // host/required/optional
	Attended bool   `json:"attended"`       // 是否签到出席
	SignedAt string `json:"signedAt,omitempty"`
}

type MeetingDecision struct {
	Item       string `json:"item"`      // 决策事项
	Result     string `json:"result"`    // 决策结果
	DecidedBy  string `json:"decidedBy"` // 决策人
	Impact     string `json:"impact"`    // 影响范围
	ResolvedAt string `json:"resolvedAt,omitempty"`
}

func (Meeting) TableName() string { return "meetings" }

// ActionItem represents a tracked action item from a meeting
type ActionItem struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	MeetingID    string `json:"meetingId" gorm:"size:64;index"`        // 来源会议（可选）
	ProjectID    string `json:"projectId" gorm:"size:64;not null;index"`
	IssueID      string `json:"issueId,omitempty" gorm:"size:64;index"` // 来源问题（风险升级链路）
	MeetingType  string `json:"meetingType" gorm:"size:32"`
	MeetingTitle string `json:"meetingTitle" gorm:"size:512"`

	Title       string `json:"title" gorm:"size:512;not null"`
	Description string `json:"description,omitempty"`

	AssignedTo   string `json:"assignedTo" gorm:"size:64;index"` // 负责人ID
	AssignedName string `json:"assignedName" gorm:"size:128"`
	DueDate      string `json:"dueDate" gorm:"size:16;index"`          // "2026-08-10"
	Priority     string `json:"priority" gorm:"size:8;default:medium"` // high/medium/low

	Status      string `json:"status" gorm:"size:16;default:pending;index"` // pending/in_progress/completed/deferred
	CompletedAt string `json:"completedAt,omitempty" gorm:"size:32"`
	VerifiedBy  string `json:"verifiedBy,omitempty" gorm:"size:64"` // 验证人
	VerifiedAt  string `json:"verifiedAt,omitempty" gorm:"size:32"`
	ResultNote  string `json:"resultNote,omitempty"` // 完成说明

	CreatedAt string `json:"createdAt" gorm:"size:32"`
	UpdatedAt string `json:"updatedAt" gorm:"size:32"`
}

func (ActionItem) TableName() string { return "action_items" }

// ── 贯穿性管理实践：沟通管理 (PRAC-11) ────────────────────

// CommunicationPlan represents a communication plan entry for a project
type CommunicationPlan struct {
	ID          string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID   string `json:"projectId" gorm:"size:64;not null;index"`
	ProjectName string `json:"projectName" gorm:"size:256"`

	Subject      string `json:"subject" gorm:"size:256;not null"`  // 沟通事项
	Frequency    string `json:"frequency" gorm:"size:32;not null"` // 频率: daily/weekly/biweekly/monthly/milestone/on_demand
	Method       string `json:"method" gorm:"size:64;not null"`    // 方式: meeting/email/im/phone/document/system_notice
	Participants string `json:"participants" gorm:"size:512"`      // 参与人描述
	Owner        string `json:"owner" gorm:"size:64"`              // 负责人ID
	OwnerName    string `json:"ownerName" gorm:"size:128"`
	Deliverable  string `json:"deliverable" gorm:"size:256"`  // 产出物
	Distribution string `json:"distribution" gorm:"size:512"` // 分发对象

	IsActive  bool   `json:"isActive" gorm:"default:true"`
	Notes     string `json:"notes,omitempty"` // 备注
	SortOrder int    `json:"sortOrder" gorm:"default:0"`

	CreatedAt string `json:"createdAt" gorm:"size:32"`
	UpdatedAt string `json:"updatedAt" gorm:"size:32"`
}

func (CommunicationPlan) TableName() string { return "communication_plans" }

// CommunicationRecord represents a single communication event
type CommunicationRecord struct {
	ID          string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID   string `json:"projectId" gorm:"size:64;not null;index"`
	ProjectName string `json:"projectName" gorm:"size:256"`
	CommPlanID  string `json:"commPlanId,omitempty" gorm:"size:64;index"` // 关联沟通计划

	Subject   string `json:"subject" gorm:"size:512;not null"`
	EventDate string `json:"eventDate" gorm:"size:32;index"` // "2026-08-05T14:00"
	Method    string `json:"method" gorm:"size:32"`          // meeting/call/email/im/onsite/other

	// ── 参与人 ──
	Participants     []string `json:"participants" gorm:"-"`
	ParticipantsJSON string   `json:"-" gorm:"column:participants;type:jsonb;default:'[]'"`

	Content          string `json:"content,omitempty"`          // 沟通内容
	Conclusion       string `json:"conclusion,omitempty"`       // 沟通结论
	CustomerFeedback string `json:"customerFeedback,omitempty"` // 客户反馈

	// ── 行动项 (inline) ──
	InlineActions     []InlineActionItem `json:"inlineActions" gorm:"-"`
	InlineActionsJSON string             `json:"-" gorm:"column:inline_actions;type:jsonb;default:'[]'"`

	RecordedBy   string `json:"recordedBy" gorm:"size:64"`
	RecordedName string `json:"recordedName" gorm:"size:128"`

	NextSteps string `json:"nextSteps,omitempty"` // 下一步计划

	CreatedAt string `json:"createdAt" gorm:"size:32"`
	UpdatedAt string `json:"updatedAt" gorm:"size:32"`
}

type InlineActionItem struct {
	Title      string `json:"title"`
	AssignedTo string `json:"assignedTo,omitempty"`
	DueDate    string `json:"dueDate,omitempty"`
	Status     string `json:"status"` // pending/completed
}

func (CommunicationRecord) TableName() string { return "communication_records" }

// ============================================================
// 批C：成本管理(EVM) + 质量管理
// ============================================================

// 注：CostBudget（成本预算）端点与 cost_budgets 表已随 Group B 反膨胀删除；
// CostEntry 仅保留供 EVM 只读计算。

// CostEntry 成本条目 — PRAC-09
type CostEntry struct {
	ID           string  `json:"id" gorm:"primaryKey;size:64"`
	ProjectID    string  `json:"projectId" gorm:"size:64;not null;index"`
	BudgetID     string  `json:"budgetId,omitempty" gorm:"size:64;index"`
	EntryType    string  `json:"entryType" gorm:"size:32;not null;index"` // planned/actual
	CostCategory string  `json:"costCategory" gorm:"size:32;not null"`    // labor/travel/procurement/other
	Description  string  `json:"description" gorm:"size:512;not null"`
	Amount       float64 `json:"amount" gorm:"type:decimal(14,2);not null"`
	Period       string  `json:"period" gorm:"size:7;index"` // YYYY-MM
	WBSItemID    string  `json:"wbsItemId,omitempty" gorm:"size:64"`
	WorkHours    float64 `json:"workHours,omitempty"`                          // 关联工时
	HourRate     float64 `json:"hourRate,omitempty" gorm:"type:decimal(10,2)"` // 人力单价
	PaidTo       string  `json:"paidTo,omitempty" gorm:"size:128"`             // 收款方
	PaymentDate  string  `json:"paymentDate,omitempty" gorm:"size:32"`
	ReceiptURL   string  `json:"receiptUrl,omitempty" gorm:"size:512"`
	ApprovedBy   string  `json:"approvedBy,omitempty" gorm:"size:64"`
	Status       string  `json:"status" gorm:"size:32;default:pending;index"`
	CreatedAt    string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string  `json:"updatedAt" gorm:"size:32"`
}

func (CostEntry) TableName() string { return "cost_entries" }

// StageGateCheck 阶段门检查记录 — PRAC-08
type StageGateCheck struct {
	ID             string  `json:"id" gorm:"primaryKey;size:64"`
	ProjectID      string  `json:"projectId" gorm:"size:64;not null;index"`
	MilestoneID    string  `json:"milestoneId,omitempty" gorm:"size:64;index"`
	StageGate      string  `json:"stageGate" gorm:"size:32;not null;index"` // requirement/design/development/testing/deployment/acceptance
	ChecklistID    string  `json:"checklistId,omitempty" gorm:"size:64"`
	OverallResult  string  `json:"overallResult" gorm:"size:32;default:pending"` // pending/pass/conditional_pass/fail
	QAReviewerID   string  `json:"qaReviewerId,omitempty" gorm:"size:64"`
	PMApproverID   string  `json:"pmApproverId,omitempty" gorm:"size:64"`
	QAComment      string  `json:"qaComment,omitempty"`
	PMComment      string  `json:"pmComment,omitempty"`
	DefectCount    int     `json:"defectCount,omitempty"`    // 缺陷数
	TestCoverage   float64 `json:"testCoverage,omitempty"`   // 测试覆盖率%
	ReviewCoverage float64 `json:"reviewCoverage,omitempty"` // 评审覆盖率%
	ReworkRate     float64 `json:"reworkRate,omitempty"`     // 返工率%
	QAApprovedAt   string  `json:"qaApprovedAt,omitempty" gorm:"size:32"`
	PMApprovedAt   string  `json:"pmApprovedAt,omitempty" gorm:"size:32"`
	CreatedAt      string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string  `json:"updatedAt" gorm:"size:32"`
}

func (StageGateCheck) TableName() string { return "stage_gate_checks" }

// QualityMetric 质量度量指标 — PRAC-08
type QualityMetric struct {
	ID               string  `json:"id" gorm:"primaryKey;size:64"`
	ProjectID        string  `json:"projectId" gorm:"size:64;not null;index"`
	MetricType       string  `json:"metricType" gorm:"size:32;not null;index"` // defect_density/case_pass_rate/fix_duration/rework_rate/review_defect_rate/coverage/vuln_count
	MetricName       string  `json:"metricName" gorm:"size:128;not null"`
	CurrentValue     float64 `json:"currentValue" gorm:"type:decimal(10,2)"`
	TargetValue      float64 `json:"targetValue" gorm:"type:decimal(10,2)"`
	WarningThreshold float64 `json:"warningThreshold" gorm:"type:decimal(10,2)"`
	Unit             string  `json:"unit,omitempty" gorm:"size:32"`
	MeasurePeriod    string  `json:"measurePeriod" gorm:"size:7;index"`    // YYYY-MM
	Trend            string  `json:"trend" gorm:"size:16"`                 // improving/stable/degrading
	Status           string  `json:"status" gorm:"size:32;default:normal"` // normal/warning/critical
	Dimension        string  `json:"dimension,omitempty" gorm:"size:32"`   // module/severity/introPhase/discoveryPhase
	DimensionValue   string  `json:"dimensionValue,omitempty" gorm:"size:128"`
	Note             string  `json:"note,omitempty"`
	CreatedAt        string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string  `json:"updatedAt" gorm:"size:32"`
}

func (QualityMetric) TableName() string { return "quality_metrics" }

// ============================================================
// 批D：变更管理增强(CCB工作流)
// ============================================================

// ChangeImpactAnalysis 变更影响分析 — PRAC-07
type ChangeImpactAnalysis struct {
	ID                       string   `json:"id" gorm:"primaryKey;size:64"`
	ChangeID                 string   `json:"changeId" gorm:"size:64;not null;uniqueIndex"`
	ProjectID                string   `json:"projectId" gorm:"size:64;not null;index"`
	ScopeImpact              string   `json:"scopeImpact,omitempty"`                          // 范围影响描述
	ScheduleImpact           int      `json:"scheduleImpact,omitempty"`                       // 进度影响天数
	CostImpact               float64  `json:"costImpact,omitempty" gorm:"type:decimal(14,2)"` // 成本影响金额
	QualityImpact            string   `json:"qualityImpact,omitempty"`                        // 质量影响描述
	RiskImpact               string   `json:"riskImpact,omitempty"`                           // 风险影响描述+新增风险
	ResourceImpact           string   `json:"resourceImpact,omitempty"`                       // 资源影响描述
	AffectedTasks            []string `json:"affectedTasks" gorm:"-"`
	AffectedTasksJSON        string   `json:"-" gorm:"column:affected_tasks;type:jsonb;default:'[]'"`
	AffectedDeliverables     []string `json:"affectedDeliverables" gorm:"-"`
	AffectedDeliverablesJSON string   `json:"-" gorm:"column:affected_deliverables;type:jsonb;default:'[]'"`
	AffectedMilestones       []string `json:"affectedMilestones" gorm:"-"`
	AffectedMilestonesJSON   string   `json:"-" gorm:"column:affected_milestones;type:jsonb;default:'[]'"`
	TotalScore               float64  `json:"totalScore,omitempty"`     // 综合影响评分
	Recommendation           string   `json:"recommendation,omitempty"` // 建议: approve/reject/delay
	AnalyzedBy               string   `json:"analyzedBy,omitempty" gorm:"size:64"`
	AnalyzedAt               string   `json:"analyzedAt,omitempty" gorm:"size:32"`
	CreatedAt                string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt                string   `json:"updatedAt" gorm:"size:32"`
}

func (ChangeImpactAnalysis) TableName() string { return "change_impact_analyses" }

// CCBApprovalRecord CCB审批记录 — PRAC-07
type CCBApprovalRecord struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	ChangeID      string `json:"changeId" gorm:"size:64;not null;index"`
	ProjectID     string `json:"projectId" gorm:"size:64;not null;index"`
	ChangeClass   string `json:"changeClass" gorm:"size:32;not null;index"` // standard/normal/emergency
	ApprovalStage string `json:"approvalStage" gorm:"size:32;not null"`     // pm_approval/ccb_review/final_decision/post_facto
	CCBMemberID   string `json:"ccbMemberId,omitempty" gorm:"size:64"`
	CCBMemberName string `json:"ccbMemberName,omitempty" gorm:"size:128"`
	Decision      string `json:"decision" gorm:"size:32;not null"` // approve/reject/defer/conditional_approve
	Opinion       string `json:"opinion,omitempty"`
	Conditions    string `json:"conditions,omitempty"` // 附条件通过的条件
	Vote          string `json:"vote" gorm:"size:16"`  // agree/disagree/abstain
	DecidedAt     string `json:"decidedAt,omitempty" gorm:"size:32"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
}

func (CCBApprovalRecord) TableName() string { return "ccb_approval_records" }

// ChangeImplementationTask 变更实施任务 — PRAC-07
type ChangeImplementationTask struct {
	ID                   string `json:"id" gorm:"primaryKey;size:64"`
	ChangeID             string `json:"changeId" gorm:"size:64;not null;index"`
	ProjectID            string `json:"projectId" gorm:"size:64;not null;index"`
	Title                string `json:"title" gorm:"size:256;not null"`
	Description          string `json:"description,omitempty"`
	AssigneeID           string `json:"assigneeId,omitempty" gorm:"size:64"`
	Status               string `json:"status" gorm:"size:32;default:pending;index"` // pending/in_progress/completed/verified
	PlannedStart         string `json:"plannedStart,omitempty" gorm:"size:32"`
	PlannedEnd           string `json:"plannedEnd,omitempty" gorm:"size:32"`
	ActualStart          string `json:"actualStart,omitempty" gorm:"size:32"`
	ActualEnd            string `json:"actualEnd,omitempty" gorm:"size:32"`
	VerificationCriteria string `json:"verificationCriteria,omitempty"`
	VerifiedBy           string `json:"verifiedBy,omitempty" gorm:"size:64"`
	VerifiedAt           string `json:"verifiedAt,omitempty" gorm:"size:32"`
	CreatedAt            string `json:"createdAt" gorm:"size:32"`
	UpdatedAt            string `json:"updatedAt" gorm:"size:32"`
}

func (ChangeImplementationTask) TableName() string { return "change_implementation_tasks" }

// ============================================================
// 批E：模板管理
// ============================================================

// DocumentTemplate 文档模板 — PRAC-10
type DocumentTemplate struct {
	ID              string   `json:"id" gorm:"primaryKey;size:64"`
	Name            string   `json:"name" gorm:"size:256;not null"`
	DocCategory     string   `json:"docCategory" gorm:"size:64;not null;index"` // 文档分类
	Description     string   `json:"description,omitempty"`
	ContentTemplate string   `json:"contentTemplate,omitempty"`                 // 内容模板(Markdown)
	FileTemplateURL string   `json:"fileTemplateUrl,omitempty" gorm:"size:512"` // 文件模板下载URL
	Tags            []string `json:"tags" gorm:"-"`
	TagsJSON        string   `json:"-" gorm:"column:tags;type:jsonb;default:'[]'"`
	UsageCount      int      `json:"usageCount" gorm:"default:0"`
	IsBuiltin       bool     `json:"isBuiltin" gorm:"default:false"` // 系统内置模板
	CreatedAt       string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string   `json:"updatedAt" gorm:"size:32"`
}

func (DocumentTemplate) TableName() string { return "document_templates" }

// ============================================================
// 批F：知识库增强
// ============================================================

// CaseStudy 案例库
type CaseStudy struct {
	ID                  string   `json:"id" gorm:"primaryKey;size:64"`
	ProjectID           string   `json:"projectId,omitempty" gorm:"size:64;index"`
	Title               string   `json:"title" gorm:"size:256;not null"`
	Category            string   `json:"category" gorm:"size:64;not null;index"` // success/failure/lesson/innovation
	Industry            string   `json:"industry,omitempty" gorm:"size:64;index"`
	Tags                []string `json:"tags" gorm:"-"`
	TagsJSON            string   `json:"-" gorm:"column:tags;type:jsonb;default:'[]'"`
	Background          string   `json:"background,omitempty"`       // 项目背景
	Challenge           string   `json:"challenge,omitempty"`        // 挑战与问题
	Solution            string   `json:"solution,omitempty"`         // 解决方案
	Result              string   `json:"result,omitempty"`           // 结果与成效
	KeyLearnings        string   `json:"keyLearnings,omitempty"`     // 关键经验教训
	ApplicableScopes    string   `json:"applicableScopes,omitempty"` // 适用场景
	Rating              int      `json:"rating" gorm:"default:0"`    // 评分
	AuthorID            string   `json:"authorId,omitempty" gorm:"size:64"`
	Status              string   `json:"status" gorm:"size:32;default:draft;index"`       // draft/published/archived
	AuthorizationStatus string   `json:"authorizationStatus" gorm:"size:16;default:none"` // none/pending/authorized/rejected（#456/#484）
	AuthorizedAt        string   `json:"authorizedAt,omitempty" gorm:"size:32"`
	CreatedAt           string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt           string   `json:"updatedAt" gorm:"size:32"`
}

func (CaseStudy) TableName() string { return "case_studies" }

// LessonsLearned 经验教训登记册
type LessonsLearned struct {
	ID                string   `json:"id" gorm:"primaryKey;size:64"`
	ProjectID         string   `json:"projectId" gorm:"size:64;not null;index"`
	Category          string   `json:"category" gorm:"size:64;not null;index"` // technical/management/process/communication/quality
	Type              string   `json:"type" gorm:"size:16;not null;index"`     // positive/negative
	Title             string   `json:"title" gorm:"size:256;not null"`
	Description       string   `json:"description,omitempty"`    // 具体情况
	RootCause         string   `json:"rootCause,omitempty"`      // 根本原因
	Impact            string   `json:"impact,omitempty"`         // 影响
	Recommendation    string   `json:"recommendation,omitempty"` // 改进建议
	ActionTaken       string   `json:"actionTaken,omitempty"`    // 已采取行动
	RelatedRisks      []string `json:"relatedRisks" gorm:"-"`
	RelatedRisksJSON  string   `json:"-" gorm:"column:related_risks;type:jsonb;default:'[]'"`
	RelatedIssues     []string `json:"relatedIssues" gorm:"-"`
	RelatedIssuesJSON string   `json:"-" gorm:"column:related_issues;type:jsonb;default:'[]'"`
	Phase             string   `json:"phase,omitempty" gorm:"size:32"` // 发生阶段
	RecordedBy        string   `json:"recordedBy,omitempty" gorm:"size:64"`
	CreatedAt         string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt         string   `json:"updatedAt" gorm:"size:32"`
}

func (LessonsLearned) TableName() string { return "lessons_learned" }

// ---- Product Catalog（产品/服务目录） ----

type Product struct {
	ID                  string     `json:"id" gorm:"primaryKey;size:64"`
	ProductCode         string     `json:"productCode" gorm:"size:64;uniqueIndex;not null"`
	Name                string     `json:"name" gorm:"size:256;not null;index"`
	Description         string     `json:"description,omitempty"`
	Category            string     `json:"category" gorm:"size:32;not null;index"` // product/service/solution
	SubCategory         string     `json:"subCategory,omitempty" gorm:"size:64;index"`
	Unit                string     `json:"unit" gorm:"size:32;default:套"`
	UnitPrice           float64    `json:"unitPrice" gorm:"type:decimal(15,2);default:0"`
	CostPrice           float64    `json:"costPrice" gorm:"type:decimal(15,2);default:0"`
	Currency            string     `json:"currency" gorm:"size:8;default:CNY"`
	Specifications      []SpecItem `json:"specifications" gorm:"-"`
	SpecsJSON           string     `json:"-" gorm:"column:specifications;type:jsonb;default:'[]'"`
	Tags                []string   `json:"tags" gorm:"-"`
	TagsJSON            string     `json:"-" gorm:"column:tags;type:jsonb;default:'[]'"`
	ImageURL            string     `json:"imageUrl,omitempty" gorm:"size:512"`
	Status              string     `json:"status" gorm:"size:32;default:active;index"` // active/inactive/archived
	MinOrderQty         int        `json:"minOrderQty" gorm:"default:1"`
	LeadTime            int        `json:"leadTime,omitempty" gorm:"default:0"` // 交付周期（天）
	RelatedProducts     []string   `json:"relatedProducts" gorm:"-"`
	RelatedProductsJSON string     `json:"-" gorm:"column:related_products;type:jsonb;default:'[]'"`
	CreatedAt           string     `json:"createdAt" gorm:"size:32"`
	UpdatedAt           string     `json:"updatedAt" gorm:"size:32"`
}

type SpecItem struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Unit  string `json:"unit,omitempty"`
}

func (Product) TableName() string { return "products" }

// ============================================================
// Phase 1: AI 能力集成基础层
// ============================================================

// AIProvider 外部AI服务配置
type AIProvider struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	Name         string `json:"name" gorm:"size:128;not null"`              // 显示名: DeepSeek / 通义千问 / Kimi
	Provider     string `json:"provider" gorm:"size:32;not null;index"`     // deepseek / qwen / kimi / hunyuan
	APIKey       string `json:"-" gorm:"size:512;not null"`                  // API Key（敏感，序列化层强制不对外输出）
	BaseURL      string `json:"baseUrl" gorm:"size:256"`                    // 自定义端点
	Model        string `json:"model" gorm:"size:64"`                       // 默认模型: deepseek-chat / qwen-plus / moonshot-v1
	MaxTokens    int    `json:"maxTokens" gorm:"default:4096"`              // 最大输出 token
	Priority     int    `json:"priority" gorm:"default:0"`                  // 优先级，数值越大越优先
	IsDefault    bool   `json:"isDefault" gorm:"default:false"`             // 是否默认
	Status       string `json:"status" gorm:"size:16;default:active;index"` // active/disabled
	QuotaLimit   int    `json:"quotaLimit" gorm:"default:1000"`             // 每日配额上限
	QuotaUsed    int    `json:"quotaUsed" gorm:"default:0"`                 // 当日已用配额
	QuotaResetAt string `json:"quotaResetAt" gorm:"size:32"`                // 配额重置时间
	CreatedAt    string `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string `json:"updatedAt" gorm:"size:32"`
}

func (AIProvider) TableName() string { return "ai_providers" }

// AITask AI异步任务
type AITask struct {
	ID               string `json:"id" gorm:"primaryKey;size:64"`
	TaskType         string `json:"taskType" gorm:"size:32;not null;index"` // bid_gen/report_gen/contract_review/risk_predict/knowledge_qa
	Title            string `json:"title" gorm:"size:256"`
	ProviderID       string `json:"providerId" gorm:"size:64;index"`
	Provider         string `json:"provider" gorm:"size:32"`
	Model            string `json:"model" gorm:"size:64"`
	Prompt           string `json:"prompt" gorm:"-"`
	PromptText       string `json:"-" gorm:"column:prompt;type:text"`
	SystemPrompt     string `json:"systemPrompt" gorm:"-"`
	SystemPromptText string `json:"-" gorm:"column:system_prompt;type:text"`
	InputData        string `json:"inputData" gorm:"type:jsonb;default:'{}'"`    // 输入数据JSON
	OutputData       string `json:"outputData" gorm:"type:jsonb;default:'{}'"`   // 输出结果JSON
	Status           string `json:"status" gorm:"size:16;default:pending;index"` // pending/processing/completed/failed
	TokensUsed       int    `json:"tokensUsed" gorm:"default:0"`                 // 消耗token数
	DurationMs       int    `json:"durationMs" gorm:"default:0"`                 // 执行耗时(ms)
	ErrorMessage     string `json:"errorMessage" gorm:"size:1024"`               // 错误信息
	ResourceID       string `json:"resourceId,omitempty" gorm:"size:64;index"`   // 关联业务对象
	ResourceType     string `json:"resourceType,omitempty" gorm:"size:32"`       // project/contract/opportunity
	CreatedBy        string `json:"createdBy" gorm:"size:64"`
	CreatedAt        string `json:"createdAt" gorm:"size:32"`
	CompletedAt      string `json:"completedAt" gorm:"size:32"`
}

func (AITask) TableName() string { return "ai_tasks" }

// ============================================================
// Phase 2: 项目管理核心增强
// ============================================================

// ProjectWBS 工作分解结构
type ProjectWBS struct {
	ID           string   `json:"id" gorm:"primaryKey;size:64"`
	ProjectID    string   `json:"projectId" gorm:"size:64;not null;index"`
	ParentID     string   `json:"parentId,omitempty" gorm:"size:64;index"` // 父节点，根为null
	Name         string   `json:"name" gorm:"size:256;not null"`
	Code         string   `json:"code" gorm:"size:64"`                          // WBS编号如 1.2.3
	Level        int      `json:"level" gorm:"default:0"`                       // 层级深度
	NodeType     string   `json:"nodeType" gorm:"size:16;default:work_package"` // phase/deliverable/work_package
	Description  string   `json:"description,omitempty"`
	Owner        string   `json:"owner,omitempty" gorm:"size:64"` // 负责人ID
	PlannedStart string   `json:"plannedStart,omitempty" gorm:"size:32"`
	PlannedEnd   string   `json:"plannedEnd,omitempty" gorm:"size:32"`
	EffortDays   int      `json:"effortDays,omitempty" gorm:"default:0"`     // 预估人天
	ProgressPct  int      `json:"progressPct" gorm:"default:0"`              // 完成百分比
	Status       string   `json:"status" gorm:"size:32;default:not_started"` // not_started/in_progress/completed/on_hold
	SortOrder    int      `json:"sortOrder" gorm:"default:0"`
	Tags         []string `json:"tags" gorm:"-"`
	TagsJSON     string   `json:"-" gorm:"column:tags;type:jsonb;default:'[]'"`
	CreatedAt    string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string   `json:"updatedAt" gorm:"size:32"`
}

func (ProjectWBS) TableName() string { return "project_wbs" }

// TaskDependency 任务依赖关系
type TaskDependency struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID     string `json:"projectId" gorm:"size:64;not null;index"`
	PredecessorID string `json:"predecessorId" gorm:"size:64;not null;index"` // 前置任务ID
	SuccessorID   string `json:"successorId" gorm:"size:64;not null;index"`   // 后置任务ID
	DepType       string `json:"depType" gorm:"size:16;default:FS"`           // FS/FF/SS/SF
	LagDays       int    `json:"lagDays" gorm:"default:0"`                    // 滞后天数（可为负表示超前）
	IsCritical    bool   `json:"isCritical" gorm:"default:false"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string `json:"updatedAt" gorm:"size:32"`
}

func (TaskDependency) TableName() string { return "task_dependencies" }

// ProjectInitiation 项目立项/章程
type ProjectInitiation struct {
	ID               string            `json:"id" gorm:"primaryKey;size:64"`
	ProjectID        string            `json:"projectId" gorm:"size:64;uniqueIndex"`
	BusinessCase     string            `json:"businessCase" gorm:"type:text"` // 商业论证
	Objectives       []string          `json:"objectives" gorm:"-"`
	ObjectivesJSON   string            `json:"-" gorm:"column:objectives;type:jsonb;default:'[]'"`
	Scope            string            `json:"scope" gorm:"type:text"`           // 项目范围
	Exclusions       string            `json:"exclusions" gorm:"type:text"`      // 除外范围
	Constraints      string            `json:"constraints" gorm:"type:text"`     // 约束条件
	Assumptions      string            `json:"assumptions" gorm:"type:text"`     // 假设条件
	Budget           float64           `json:"budget" gorm:"type:decimal(14,2)"` // 批准预算
	ROI              string            `json:"roi,omitempty"`                    // 投资回报分析
	Risks            []string          `json:"risks" gorm:"-"`
	RisksJSON        string            `json:"-" gorm:"column:risks;type:jsonb;default:'[]'"`
	Stakeholders     []StakeholderItem `json:"stakeholders" gorm:"-"`
	StakeholdersJSON string            `json:"-" gorm:"column:stakeholders;type:jsonb;default:'[]'"`
	CharterFile      string            `json:"charterFile,omitempty" gorm:"size:512"` // 章程文件URL
	Status           string            `json:"status" gorm:"size:32;default:draft"`   // draft/submitted/approved/rejected
	SubmittedBy      string            `json:"submittedBy" gorm:"size:64"`
	SubmittedAt      string            `json:"submittedAt" gorm:"size:32"`
	ApprovedBy       string            `json:"approvedBy,omitempty" gorm:"size:64"`
	ApprovedAt       string            `json:"approvedAt,omitempty" gorm:"size:32"`
	ApprovalComment  string            `json:"approvalComment,omitempty"`
	CreatedAt        string            `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string            `json:"updatedAt" gorm:"size:32"`
}

type StakeholderItem struct {
	Name  string `json:"name"`
	Role  string `json:"role"`
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
}

func (ProjectInitiation) TableName() string { return "project_initiations" }

// ============================================================
// Phase 3: 通知与消息系统
// ============================================================

// Notification 通知
type Notification struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	UserID       string `json:"userId" gorm:"size:64;not null;index"`
	Title        string `json:"title" gorm:"size:256;not null"`
	Content      string `json:"content" gorm:"type:text"`
	Category     string `json:"category" gorm:"size:32;index"`         // task/approval/risk/meeting/system/alert
	Priority     string `json:"priority" gorm:"size:16;default:P2"`    // P0紧急/P1重要/P2常规/P3资讯
	Channel      string `json:"channel" gorm:"size:32;default:in_app"` // in_app/email/sms/im
	IsRead       bool   `json:"isRead" gorm:"default:false"`
	ReadAt       string `json:"readAt" gorm:"size:32"`
	ActionURL    string `json:"actionUrl,omitempty" gorm:"size:512"`  // 点击跳转链接
	ActionLabel  string `json:"actionLabel,omitempty" gorm:"size:64"` // 按钮文字："去审批""查看详情"
	ResourceID   string `json:"resourceId,omitempty" gorm:"size:64;index"`
	ResourceType string `json:"resourceType,omitempty" gorm:"size:32"`
	TemplateID   string `json:"templateId,omitempty" gorm:"size:64"` // 使用的消息模板ID
	ExpireAt     string `json:"expireAt,omitempty" gorm:"size:32"`   // 过期时间
	CreatedAt    string `json:"createdAt" gorm:"size:32;index"`
}

func (Notification) TableName() string { return "notifications" }

// NotificationTemplate 消息模板
type NotificationTemplate struct {
	ID           string   `json:"id" gorm:"primaryKey;size:64"`
	Name         string   `json:"name" gorm:"size:128;not null"`
	Code         string   `json:"code" gorm:"size:64;uniqueIndex;not null"` // task_remind/approval_notify/risk_alert
	Category     string   `json:"category" gorm:"size:32"`
	Title        string   `json:"title" gorm:"size:256"`    // 支持 {{.projectName}} 变量
	Content      string   `json:"content" gorm:"type:text"` // 支持模板变量
	Channels     []string `json:"channels" gorm:"-"`
	ChannelsJSON string   `json:"-" gorm:"column:channels;type:jsonb;default:'[\"in_app\"]'"`
	Priority     string   `json:"priority" gorm:"size:16;default:P2"`
	IsSystem     bool     `json:"isSystem" gorm:"default:false"`
	CreatedAt    string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string   `json:"updatedAt" gorm:"size:32"`
}

func (NotificationTemplate) TableName() string { return "notification_templates" }

// NotificationRule 通知规则（事件→通知 映射）
type NotificationRule struct {
	ID              string   `json:"id" gorm:"primaryKey;size:64"`
	Name            string   `json:"name" gorm:"size:128;not null"`
	EventType       string   `json:"eventType" gorm:"size:32;not null;index"` // task_overdue/stage_change/approval_request/risk_new/meeting_today
	Description     string   `json:"description,omitempty"`
	TemplateID      string   `json:"templateId" gorm:"size:64"` // 关联模板
	TargetRoles     []string `json:"targetRoles" gorm:"-"`      // 通知角色
	TargetRolesJSON string   `json:"-" gorm:"column:target_roles;type:jsonb;default:'[]'"`
	Channels        []string `json:"channels" gorm:"-"`
	ChannelsJSON    string   `json:"-" gorm:"column:channels;type:jsonb;default:'[\"in_app\"]'"`
	DelayMinutes    int      `json:"delayMinutes" gorm:"default:0"` // 延迟发送（分钟），0=立即
	IsActive        bool     `json:"isActive" gorm:"default:true"`
	Priority        string   `json:"priority" gorm:"size:16;default:P2"`
	CreatedAt       string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string   `json:"updatedAt" gorm:"size:32"`
}

func (NotificationRule) TableName() string { return "notification_rules" }

// NotificationPreference 用户通知偏好（免打扰时段、分级接收）
type NotificationPreference struct {
	ID                  string   `json:"id" gorm:"primaryKey;size:64"`
	UserID              string   `json:"userId" gorm:"size:64;uniqueIndex;not null"` // 每个用户一条
	EnableP0            bool     `json:"enableP0" gorm:"default:true"`               // 接收 P0 紧急
	EnableP1            bool     `json:"enableP1" gorm:"default:true"`               // 接收 P1 重要
	EnableP2            bool     `json:"enableP2" gorm:"default:true"`               // 接收 P2 常规
	EnableP3            bool     `json:"enableP3" gorm:"default:false"`              // 接收 P3 资讯
	DndEnabled          bool     `json:"dndEnabled" gorm:"default:false"`            // 免打扰开关
	DndStartHour        int      `json:"dndStartHour" gorm:"default:22"`             // 免打扰开始（小时）
	DndEndHour          int      `json:"dndEndHour" gorm:"default:8"`                // 免打扰结束（小时）
	DndAllowP0          bool     `json:"dndAllowP0" gorm:"default:true"`             // 免打扰时仍接收 P0
	DigestEnabled       bool     `json:"digestEnabled" gorm:"default:true"`          // 每日摘要
	DigestHour          int      `json:"digestHour" gorm:"default:9"`                // 摘要发送时间（小时）
	MutedCategories     []string `json:"mutedCategories" gorm:"-"`                   // 屏蔽的分类
	MutedCategoriesJSON string   `json:"-" gorm:"column:muted_categories;type:jsonb;default:'[]'"`
	CreatedAt           string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt           string   `json:"updatedAt" gorm:"size:32"`
}

func (NotificationPreference) TableName() string { return "notification_preferences" }

// ============================================================
// Phase 4: 销售目标与绩效
// ============================================================

// SalesTarget 销售目标
type SalesTarget struct {
	ID                string  `json:"id" gorm:"primaryKey;size:64"`
	UserID            string  `json:"userId" gorm:"size:64;not null;index"`
	PeriodType        string  `json:"periodType" gorm:"size:16;not null;index"`   // quarter/year/half_year
	Period            string  `json:"period" gorm:"size:32;not null;index"`       // 2026-Q3 / 2026-H1 / 2026
	RevenueTarget     float64 `json:"revenueTarget" gorm:"type:decimal(14,2)"`    // 收入目标
	OrderTarget       float64 `json:"orderTarget" gorm:"type:decimal(14,2)"`      // 签约额目标
	NewCustomerTarget int     `json:"newCustomerTarget" gorm:"default:0"`         // 新客户数目标
	RenewalTarget     float64 `json:"renewalTarget" gorm:"type:decimal(14,2)"`    // 续约目标
	ProductMix        string  `json:"productMix" gorm:"type:jsonb;default:'[]'"`  // 产品组合目标
	Weight            int     `json:"weight" gorm:"default:100"`                  // 权重
	Status            string  `json:"status" gorm:"size:16;default:active;index"` // active/adjusted/closed
	CreatedBy         string  `json:"createdBy" gorm:"size:64"`
	CreatedAt         string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt         string  `json:"updatedAt" gorm:"size:32"`
}

func (SalesTarget) TableName() string { return "sales_targets" }

// SalesPerformance 销售业绩（实际vs目标）
type SalesPerformance struct {
	ID                string  `json:"id" gorm:"primaryKey;size:64"`
	UserID            string  `json:"userId" gorm:"size:64;not null;index"`
	TargetID          string  `json:"targetId" gorm:"size:64;index"`
	PeriodType        string  `json:"periodType" gorm:"size:16;not null;index"`
	Period            string  `json:"period" gorm:"size:32;not null;index"`
	RevenueActual     float64 `json:"revenueActual" gorm:"type:decimal(14,2)"`     // 实际收入
	OrderActual       float64 `json:"orderActual" gorm:"type:decimal(14,2)"`       // 实际签约额
	NewCustomers      int     `json:"newCustomers" gorm:"default:0"`               // 实际新客户
	RenewalActual     float64 `json:"renewalActual" gorm:"type:decimal(14,2)"`     // 实际续约
	WonDealsCount     int     `json:"wonDealsCount" gorm:"default:0"`              // 赢单数
	AvgDealSize       float64 `json:"avgDealSize" gorm:"type:decimal(14,2)"`       // 平均单额
	WinRate           float64 `json:"winRate" gorm:"type:decimal(5,2)"`            // 赢率%
	PipelineCoverage  float64 `json:"pipelineCoverage" gorm:"type:decimal(5,2)"`   // 管道覆盖率
	PendingDealAmount float64 `json:"pendingDealAmount" gorm:"type:decimal(14,2)"` // 待签金额
	AchievementPct    float64 `json:"achievementPct" gorm:"-"`                     // 达成率（计算字段，不存）
	Rank              int     `json:"rank" gorm:"-"`                               // 排名（计算字段，不存）
	Notes             string  `json:"notes,omitempty"`
	CreatedAt         string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt         string  `json:"updatedAt" gorm:"size:32"`
}

func (SalesPerformance) TableName() string { return "sales_performances" }

// ============================================================
// Phase 5: 营销自动化（增量4 获客线，WBS 模块2 / 线索获取 #1-32 / 线索培育 #33-50）
// ============================================================

// Campaign 营销活动（展会/沙龙/Webinar/内容/广告，#4-6）
type Campaign struct {
	ID          string  `json:"id" gorm:"primaryKey;size:64"`
	Name        string  `json:"name" gorm:"size:128;not null"`
	Type        string  `json:"type" gorm:"size:32;default:webinar;index"` // webinar/exhibition/salon/content/ad/outbound/seo_sem/social/edm
	StartDate   string  `json:"startDate,omitempty" gorm:"size:32"`
	EndDate     string  `json:"endDate,omitempty" gorm:"size:32"`
	Budget      float64 `json:"budget" gorm:"type:decimal(14,2);default:0"`
	Cost        float64 `json:"cost" gorm:"type:decimal(14,2);default:0"`     // 实际成本（渠道ROI/CAC 归集，#29）
	TargetLeads int     `json:"targetLeads" gorm:"default:0"`                 // 目标线索数（活动ROI目标，增量6）
	Status      string  `json:"status" gorm:"size:32;default:planning;index"` // planning/ongoing/finished/cancelled
	Description string  `json:"description,omitempty" gorm:"type:text"`
	OwnerID     string  `json:"ownerId,omitempty" gorm:"size:64"`
	OwnerName   string  `json:"ownerName,omitempty" gorm:"size:128"`
	CreatedBy   string  `json:"createdBy,omitempty" gorm:"size:64"`
	CreatedAt   string  `json:"createdAt,omitempty" gorm:"size:32"`
	UpdatedAt   string  `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (Campaign) TableName() string { return "campaigns" }

// CampaignRegistration 活动报名与签到（#4-6：报名→签到→导入线索）
type CampaignRegistration struct {
	ID             string `json:"id" gorm:"primaryKey;size:64"`
	CampaignID     string `json:"campaignId" gorm:"size:64;not null;index"`
	Company        string `json:"company,omitempty" gorm:"size:256"`
	ContactName    string `json:"contactName" gorm:"size:128;not null"`
	Phone          string `json:"phone" gorm:"size:32;not null"`
	Email          string `json:"email,omitempty" gorm:"size:256"`
	Attended       bool   `json:"attended" gorm:"default:false"`
	CheckedInAt    string `json:"checkedInAt,omitempty" gorm:"size:32"`
	ImportedLeadID string `json:"importedLeadId,omitempty" gorm:"size:64"` // 已导入线索ID（幂等）
	Notes          string `json:"notes,omitempty" gorm:"size:512"`
	CreatedAt      string `json:"createdAt,omitempty" gorm:"size:32"`
}

func (CampaignRegistration) TableName() string { return "campaign_registrations" }

// MessageChannel 消息渠道配置（增量6：短信/邮件/微信网关可插拔，生态基座）
type MessageChannel struct {
	ID         string                 `json:"id" gorm:"primaryKey;size:64"`
	Channel    string                 `json:"channel" gorm:"size:16;uniqueIndex;not null"` // sms/email/wechat
	Provider   string                 `json:"provider" gorm:"size:32;default:log"`         // log模拟网关/aliyun_sms/smtp/wecom…
	Enabled    bool                   `json:"enabled" gorm:"default:true"`
	Config     map[string]interface{} `json:"config" gorm:"-"`
	ConfigJSON string                 `json:"-" gorm:"column:config;type:jsonb;default:'{}'"`
	Remark     string                 `json:"remark,omitempty" gorm:"type:text"`
	CreatedAt  string                 `json:"createdAt,omitempty" gorm:"size:32"`
	UpdatedAt  string                 `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (MessageChannel) TableName() string { return "message_channels" }

// MessageDelivery 消息送达记录（增量6 LEAD-05 触达追踪）
type MessageDelivery struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	Channel      string `json:"channel" gorm:"size:16;not null;index"` // sms/email/wechat
	Provider     string `json:"provider,omitempty" gorm:"size:32"`
	ToAddr       string `json:"toAddr" gorm:"size:256;not null"`
	Subject      string `json:"subject,omitempty" gorm:"size:256"`
	Content      string `json:"content,omitempty" gorm:"type:text"`
	Status       string `json:"status" gorm:"size:16;default:pending;index"` // pending/sent/delivered/opened/failed
	Error        string `json:"error,omitempty" gorm:"type:text"`
	ResourceType string `json:"resourceType,omitempty" gorm:"size:32"` // lead/nurture_execution/campaign/ab_test
	ResourceID   string `json:"resourceId,omitempty" gorm:"size:64"`
	LeadID       string `json:"leadId,omitempty" gorm:"size:64;index"`
	AbTestID     string `json:"abTestId,omitempty" gorm:"size:64;index"`
	AbVariant    string `json:"abVariant,omitempty" gorm:"size:1"`        // a/b
	ContentID    string `json:"contentId,omitempty" gorm:"size:64;index"` // 培育内容归因（#34）
	SentAt       string `json:"sentAt,omitempty" gorm:"size:32"`
	OpenedAt     string `json:"openedAt,omitempty" gorm:"size:32"` // 打开时间（模拟追踪）
	CreatedAt    string `json:"createdAt,omitempty" gorm:"size:32"`
}

func (MessageDelivery) TableName() string { return "message_deliveries" }

// ABTest A/B 测试（增量6 #50：触达文案分组实验）
type ABTest struct {
	ID        string `json:"id" gorm:"primaryKey;size:64"`
	Name      string `json:"name" gorm:"size:256;not null"`
	Channel   string `json:"channel,omitempty" gorm:"size:16"`
	SubjectA  string `json:"subjectA,omitempty" gorm:"size:256"`
	ContentA  string `json:"contentA,omitempty" gorm:"type:text"`
	SubjectB  string `json:"subjectB,omitempty" gorm:"size:256"`
	ContentB  string `json:"contentB,omitempty" gorm:"type:text"`
	SplitPct  int    `json:"splitPct" gorm:"default:50"`
	Status    string `json:"status" gorm:"size:16;default:running"` // running/stopped
	CreatedBy string `json:"createdBy,omitempty" gorm:"size:64"`
	CreatedAt string `json:"createdAt,omitempty" gorm:"size:32"`
	UpdatedAt string `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (ABTest) TableName() string { return "ab_tests" }

// WinbackPlan 客户赢回计划（增量6 RENEW-03 #490）
type WinbackPlan struct {
	ID         string `json:"id" gorm:"primaryKey;size:64"`
	CustomerID string `json:"customerId" gorm:"size:64;not null;index"`
	PlanName   string `json:"planName" gorm:"size:256;not null"`
	Strategy   string `json:"strategy,omitempty" gorm:"type:text"`
	Status     string `json:"status" gorm:"size:16;default:open;index"` // open/in_progress/won/lost/cancelled
	OwnerID    string `json:"ownerId,omitempty" gorm:"size:64"`
	StartDate  string `json:"startDate,omitempty" gorm:"size:32"`
	WonDate    string `json:"wonDate,omitempty" gorm:"size:32"`
	Notes      string `json:"notes,omitempty" gorm:"type:text"`
	CreatedAt  string `json:"createdAt,omitempty" gorm:"size:32"`
	UpdatedAt  string `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (WinbackPlan) TableName() string { return "winback_plans" }

// LeadScoreRule 线索评分规则：属性规则 + 行为规则（#22/#47）
type LeadScoreRule struct {
	ID        string `json:"id" gorm:"primaryKey;size:64"`
	Kind      string `json:"kind" gorm:"size:16;not null;index"` // attribute / behavior
	Name      string `json:"name" gorm:"size:128;not null"`
	Field     string `json:"field,omitempty" gorm:"size:64"`  // attribute: 线索字段; behavior: 行为类型
	Op        string `json:"op,omitempty" gorm:"size:16"`     // eq/contains/not_empty
	Value     string `json:"value,omitempty" gorm:"size:256"` // 匹配值
	Score     int    `json:"score"`
	IsActive  bool   `json:"isActive" gorm:"default:true"`
	Sort      int    `json:"sort" gorm:"default:0"`
	CreatedAt string `json:"createdAt,omitempty" gorm:"size:32"`
}

func (LeadScoreRule) TableName() string { return "lead_score_rules" }

// LeadAssignRule 线索分配规则：区域/行业/轮询/负载（#23）
type LeadAssignRule struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	Name          string `json:"name" gorm:"size:128;not null"`
	Type          string `json:"type" gorm:"size:32;not null"`              // round_robin/load/region/industry
	MatchConfig   string `json:"matchConfig" gorm:"type:text;default:'{}'"` // {"field":"region","value":"华东"}
	UserIDs       string `json:"userIds" gorm:"type:text;default:'[]'"`     // 候选销售 ID 列表 JSON
	Priority      int    `json:"priority" gorm:"default:100"`
	IsActive      bool   `json:"isActive" gorm:"default:true"`
	LastUserIndex int    `json:"lastUserIndex" gorm:"default:0"` // 轮询指针
	CreatedAt     string `json:"createdAt,omitempty" gorm:"size:32"`
}

func (LeadAssignRule) TableName() string { return "lead_assign_rules" }

// MAConfig 营销自动化全局配置（单行，id 固定 ma-config）
type MAConfig struct {
	ID                    string  `json:"id" gorm:"primaryKey;size:64"`
	ClaimDailyLimit       int     `json:"claimDailyLimit" gorm:"default:5"` // 每人每日公海领取上限（#24）
	ReclaimDays           int     `json:"reclaimDays" gorm:"default:7"`     // N天未跟进自动回收（#31）
	ReclaimEnabled        bool    `json:"reclaimEnabled" gorm:"default:true"`
	DecayDays             int     `json:"decayDays" gorm:"default:30"`    // N天无互动触发衰减（#48）
	DecayPercent          int     `json:"decayPercent" gorm:"default:20"` // 衰减百分比
	DecayEnabled          bool    `json:"decayEnabled" gorm:"default:true"`
	DecayL2Days           int     `json:"decayL2Days" gorm:"default:60"`                               // 二级衰减阈值天数（#48）
	DecayL2Percent        int     `json:"decayL2Percent" gorm:"default:30"`                            // 二级衰减百分比
	DecayL3Days           int     `json:"decayL3Days" gorm:"default:90"`                               // 三级衰减阈值天数（#48）
	DecayL3Percent        int     `json:"decayL3Percent" gorm:"default:40"`                            // 三级衰减百分比
	ColdPoolEnabled       bool    `json:"coldPoolEnabled" gorm:"default:true"`                         // 三级衰减后转冷池开关（#48）
	GraduateScore         int     `json:"graduateScore" gorm:"default:80"`                             // 毕业分数线（#49）
	MQLScore              int     `json:"mqlScore" gorm:"default:60"`                                  // MQL 分数线（#40）
	HotScore              int     `json:"hotScore" gorm:"default:80"`                                  // 热线索分数线（#33）
	WarmScore             int     `json:"warmScore" gorm:"default:50"`                                 // 温线索分数线（#33）
	ReferralRewardEnabled bool    `json:"referralRewardEnabled" gorm:"default:true"`                   // 转介绍奖励开关（#8）
	ReferralConvertReward float64 `json:"referralConvertReward" gorm:"type:decimal(14,2);default:100"` // 转介绍线索转化奖励金额（#8）
	UpdatedAt             string  `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (MAConfig) TableName() string { return "ma_config" }

// ReferralReward 转介绍/伙伴推荐奖励记录（#8 老客户转介绍 / #7 伙伴推荐奖励引擎）
type ReferralReward struct {
	ID           string  `json:"id" gorm:"primaryKey;size:64"`
	ReferrerType string  `json:"referrerType" gorm:"size:16;index"` // customer/partner/user
	ReferrerID   string  `json:"referrerId" gorm:"size:64;index"`
	ReferrerName string  `json:"referrerName" gorm:"size:128"`
	LeadID       string  `json:"leadId" gorm:"size:64;index"`
	LeadName     string  `json:"leadName" gorm:"size:256"`
	Amount       float64 `json:"amount" gorm:"type:decimal(14,2);default:0"`
	Status       string  `json:"status" gorm:"size:16;default:pending"` // pending/approved/paid
	RuleName     string  `json:"ruleName" gorm:"size:128"`              // 触发的奖励规则
	CreatedAt    string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string  `json:"updatedAt" gorm:"size:32"`
}

func (ReferralReward) TableName() string { return "referral_rewards" }

// ResourceDirectory 名录（#9 行业协会/政府资源、#14 行业报告名录）
type ResourceDirectory struct {
	ID          string `json:"id" gorm:"primaryKey;size:64"`
	Name        string `json:"name" gorm:"size:256;not null"`
	Category    string `json:"category" gorm:"size:32;index"` // association/government/report/other
	Source      string `json:"source" gorm:"size:256"`        // 名录来源（网站/文件/购买渠道）
	Description string `json:"description" gorm:"type:text"`
	CreatedBy   string `json:"createdBy" gorm:"size:128"`
	CreatedAt   string `json:"createdAt" gorm:"size:32"`
	UpdatedAt   string `json:"updatedAt" gorm:"size:32"`
}

func (ResourceDirectory) TableName() string { return "resource_directories" }

// DirectoryEntry 名录条目（可一键转线索）
type DirectoryEntry struct {
	ID              string `json:"id" gorm:"primaryKey;size:64"`
	DirectoryID     string `json:"directoryId" gorm:"size:64;index"`
	CompanyName     string `json:"companyName" gorm:"size:256;not null"`
	ContactName     string `json:"contactName" gorm:"size:128"`
	Phone           string `json:"phone" gorm:"size:32"`
	Email           string `json:"email" gorm:"size:256"`
	Region          string `json:"region" gorm:"size:64"`
	Industry        string `json:"industry" gorm:"size:128"`
	Remark          string `json:"remark" gorm:"size:512"`
	ConvertedLeadID string `json:"convertedLeadId,omitempty" gorm:"size:64"` // 已转线索ID
	CreatedAt       string `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string `json:"updatedAt" gorm:"size:32"`
}

func (DirectoryEntry) TableName() string { return "directory_entries" }

// LeadBehavior 线索行为事件（行为追踪 #38、触发规则 #39）
type LeadBehavior struct {
	ID        string `json:"id" gorm:"primaryKey;size:64"`
	LeadID    string `json:"leadId" gorm:"size:64;not null;index"`
	Type      string `json:"type" gorm:"size:32;not null;index"` // page_view/pricing_view/download/event_attend/inquiry/email_open/email_click
	Detail    string `json:"detail,omitempty" gorm:"size:512"`
	Points    int    `json:"points" gorm:"default:0"`
	CreatedAt string `json:"createdAt,omitempty" gorm:"size:32"`
}

func (LeadBehavior) TableName() string { return "lead_behaviors" }

// LeadScoreHistory 线索评分历史（#47）
type LeadScoreHistory struct {
	ID        string `json:"id" gorm:"primaryKey;size:64"`
	LeadID    string `json:"leadId" gorm:"size:64;not null;index"`
	OldScore  int    `json:"oldScore"`
	NewScore  int    `json:"newScore"`
	Reason    string `json:"reason,omitempty" gorm:"size:256"`
	CreatedAt string `json:"createdAt,omitempty" gorm:"size:32"`
}

func (LeadScoreHistory) TableName() string { return "lead_score_history" }

// NurtureFlow 培育流程定义（培育自动化 #32/#46）
type NurtureFlow struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	Name          string `json:"name" gorm:"size:128;not null"`
	TriggerType   string `json:"triggerType" gorm:"size:32;not null"`         // grade_warm/grade_cold/score/behavior/manual
	TriggerConfig string `json:"triggerConfig" gorm:"type:text;default:'{}'"` // {"min_score":50,"max_score":79}
	Steps         string `json:"steps" gorm:"type:text;default:'[]'"`         // [{delay_days,action,config}]
	IsActive      bool   `json:"isActive" gorm:"default:true"`
	Description   string `json:"description,omitempty" gorm:"type:text"`
	CreatedBy     string `json:"createdBy,omitempty" gorm:"size:64"`
	CreatedAt     string `json:"createdAt,omitempty" gorm:"size:32"`
	UpdatedAt     string `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (NurtureFlow) TableName() string { return "nurture_flows" }

// NurtureExecution 培育执行记录（执行日志 #46）
type NurtureExecution struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	FlowID       string `json:"flowId" gorm:"size:64;not null;index"`
	LeadID       string `json:"leadId" gorm:"size:64;not null;index"`
	StepIndex    int    `json:"stepIndex" gorm:"default:0"`
	Status       string `json:"status" gorm:"size:32;default:scheduled;index"` // scheduled/completed/graduated/cancelled
	NextActionAt string `json:"nextActionAt,omitempty" gorm:"size:32"`
	Log          string `json:"log" gorm:"type:text;default:'[]'"`
	CreatedAt    string `json:"createdAt,omitempty" gorm:"size:32"`
	UpdatedAt    string `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (NurtureExecution) TableName() string { return "nurture_executions" }

// NurtureContent 培育内容库（#34：认知/考虑/决策分阶段内容与效果追踪）
type NurtureContent struct {
	ID             string `json:"id" gorm:"primaryKey;size:64"`
	Title          string `json:"title" gorm:"size:256;not null"`
	Stage          string `json:"stage" gorm:"size:16;index"`                    // awareness/consideration/decision
	Channel        string `json:"channel" gorm:"size:16;default:all"`            // sms/email/wechat/all
	Content        string `json:"content,omitempty" gorm:"type:text"`            // 触达文案正文
	URL            string `json:"url,omitempty" gorm:"size:512"`                 // 内容链接
	ContentAssetID string `json:"contentAssetId,omitempty" gorm:"size:64;index"` // 关联内容营销资产（#2）
	IsActive       bool   `json:"isActive" gorm:"default:true"`
	SendCount      int    `json:"sendCount" gorm:"default:0"`
	OpenCount      int    `json:"openCount" gorm:"default:0"`
	LeadCount      int    `json:"leadCount" gorm:"default:0"`
	Notes          string `json:"notes,omitempty" gorm:"size:512"`
	CreatedBy      string `json:"createdBy,omitempty" gorm:"size:64"`
	CreatedAt      string `json:"createdAt,omitempty" gorm:"size:32"`
	UpdatedAt      string `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (NurtureContent) TableName() string { return "nurture_contents" }

// LeadHandoff MQL→SQL 交接单（交接 #42、确认反馈 #43、退回 #44）
type LeadHandoff struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	LeadID       string `json:"leadId" gorm:"size:64;not null;index"`
	FromUserID   string `json:"fromUserId,omitempty" gorm:"size:64"`
	FromUserName string `json:"fromUserName,omitempty" gorm:"size:128"`
	ToUserID     string `json:"toUserId,omitempty" gorm:"size:64"`
	ToUserName   string `json:"toUserName,omitempty" gorm:"size:128"`
	Status       string `json:"status" gorm:"size:32;default:pending;index"` // pending/accepted/returned/renurtured/closed
	Snapshot     string `json:"snapshot" gorm:"type:text;default:'{}'"`      // 培育历史快照 JSON
	Reason       string `json:"reason,omitempty" gorm:"size:512"`            // 退回原因（必填）
	CreatedAt    string `json:"createdAt,omitempty" gorm:"size:32"`
	UpdatedAt    string `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (LeadHandoff) TableName() string { return "lead_handoffs" }

// ────────────────────────────────────────────────────────────
// 阶段三/四补强（2026-08-04，docs/03 客户开发 + docs/04 商机建立 16 项缺口）
// ────────────────────────────────────────────────────────────

// CustomerTeamMember 客户团队成员（#58 客户团队组建）
type CustomerTeamMember struct {
	ID         string `json:"id" gorm:"primaryKey;size:64"`
	CustomerID string `json:"customerId" gorm:"size:64;not null;index"`
	UserID     string `json:"userId" gorm:"size:64;not null;index"`
	UserName   string `json:"userName,omitempty" gorm:"size:128"`
	Role       string `json:"role" gorm:"size:32;not null"` // sales/presales/delivery/customer_success
	JoinedAt   string `json:"joinedAt,omitempty" gorm:"size:32"`
	CreatedAt  string `json:"createdAt" gorm:"size:32"`
}

func (CustomerTeamMember) TableName() string { return "customer_team_members" }

// SegmentRule 分群规则条件
type SegmentRule struct {
	Field string `json:"field"` // industry/tier/lifecycle_stage/health_score/tags/level
	Op    string `json:"op"`    // eq/contains/gte/lte
	Value string `json:"value"`
}

// CustomerSegment 客户分群（#82）
type CustomerSegment struct {
	ID            string        `json:"id" gorm:"primaryKey;size:64"`
	Name          string        `json:"name" gorm:"size:128;not null"`
	Description   string        `json:"description,omitempty" gorm:"type:text"`
	Rules         []SegmentRule `json:"rules" gorm:"-"`
	RulesJSON     string        `json:"-" gorm:"column:rules;type:jsonb;default:'[]'"`
	MemberCount   int           `json:"memberCount" gorm:"default:0"`
	Strategy      string        `json:"strategy,omitempty" gorm:"type:text"`
	CreatedBy     string        `json:"createdBy,omitempty" gorm:"size:64"`
	CreatedByName string        `json:"createdByName,omitempty" gorm:"size:128"`
	CreatedAt     string        `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string        `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (CustomerSegment) TableName() string { return "customer_segments" }

// ActionTask 行动任务（#111 下一步行动；#84 挽留任务共用）
type ActionTask struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	Title         string `json:"title" gorm:"size:256;not null"`
	Description   string `json:"description,omitempty" gorm:"type:text"`
	Source        string `json:"source" gorm:"size:32;default:manual"` // manual/follow_up/churn/review/lost_analysis
	OpportunityID string `json:"opportunityId,omitempty" gorm:"size:64;index"`
	CustomerID    string `json:"customerId,omitempty" gorm:"size:64;index"`
	AssigneeID    string `json:"assigneeId,omitempty" gorm:"size:64;index"`
	AssigneeName  string `json:"assigneeName,omitempty" gorm:"size:128"`
	DueDate       string `json:"dueDate,omitempty" gorm:"size:32"`
	Status        string `json:"status" gorm:"size:16;default:open;index"` // open/in_progress/done/cancelled
	Result        string `json:"result,omitempty" gorm:"type:text"`
	CreatedBy     string `json:"createdBy,omitempty" gorm:"size:64"`
	CreatedByName string `json:"createdByName,omitempty" gorm:"size:128"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (ActionTask) TableName() string { return "action_tasks" }

// Partner 合作伙伴（#119）
type Partner struct {
	ID             string  `json:"id" gorm:"primaryKey;size:64"`
	Name           string  `json:"name" gorm:"size:256;not null"`
	Type           string  `json:"type" gorm:"size:32;default:integrator"` // integrator/isv/channel
	ContactName    string  `json:"contactName,omitempty" gorm:"size:128"`
	Phone          string  `json:"phone,omitempty" gorm:"size:32"`
	Email          string  `json:"email,omitempty" gorm:"size:128"`
	CommissionRate float64 `json:"commissionRate" gorm:"type:decimal(5,2);default:0"` // 默认分成比例%
	Note           string  `json:"note,omitempty" gorm:"type:text"`
	Status         string  `json:"status" gorm:"size:16;default:active"`
	CreatedAt      string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string  `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (Partner) TableName() string { return "partners" }

// PartnerCommission 伙伴分成记录（#119 赢单级联）
type PartnerCommission struct {
	ID              string  `json:"id" gorm:"primaryKey;size:64"`
	PartnerID       string  `json:"partnerId" gorm:"size:64;not null;index"`
	OpportunityID   string  `json:"opportunityId" gorm:"size:64;not null;index"`
	OpportunityName string  `json:"opportunityName,omitempty" gorm:"size:256"`
	Amount          float64 `json:"amount" gorm:"type:decimal(14,2);default:0"`
	Rate            float64 `json:"rate" gorm:"type:decimal(5,2);default:0"`
	Status          string  `json:"status" gorm:"size:16;default:pending"` // pending/paid
	CreatedAt       string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string  `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (PartnerCommission) TableName() string { return "partner_commissions" }

// NumberSequence 业务编号序列（并发安全的月/日流水号）
type NumberSequence struct {
	BizType   string `json:"bizType" gorm:"primaryKey;size:32"`
	Period    string `json:"period" gorm:"primaryKey;size:16"`
	LastValue int    `json:"lastValue" gorm:"default:0"`
}

func (NumberSequence) TableName() string { return "number_sequences" }

// ═══════════════════════════════════════════
// 阶段 1 剩余缺口（2026-08-07）：外呼/EDM/内容营销/竞品客户库/
// 关键词台账/落地页/社媒台账/招投标监控 L1
// ═══════════════════════════════════════════

// OutboundTask 外呼任务（#11）
type OutboundTask struct {
	ID             string `json:"id" gorm:"primaryKey;size:64"`
	Name           string `json:"name" gorm:"size:256;not null"`
	TargetDesc     string `json:"targetDesc" gorm:"size:512"` // 目标客群描述
	ScriptID       string `json:"scriptId" gorm:"size:64"`    // 关联话术
	OwnerID        string `json:"ownerId" gorm:"size:64"`
	OwnerName      string `json:"ownerName" gorm:"size:128"`
	Status         string `json:"status" gorm:"size:16;default:pending;index"` // pending/in_progress/finished/cancelled
	TotalCount     int    `json:"totalCount" gorm:"default:0"`
	CalledCount    int    `json:"calledCount" gorm:"default:0"`
	ConnectedCount int    `json:"connectedCount" gorm:"default:0"`
	Deadline       string `json:"deadline" gorm:"size:32"`
	CreatedBy      string `json:"createdBy" gorm:"size:128"`
	CreatedAt      string `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string `json:"updatedAt" gorm:"size:32"`
}

func (OutboundTask) TableName() string { return "outbound_tasks" }

// OutboundScript 外呼话术库（#11）
type OutboundScript struct {
	ID        string `json:"id" gorm:"primaryKey;size:64"`
	Name      string `json:"name" gorm:"size:256;not null"`
	Scene     string `json:"scene" gorm:"size:64"` // 首呼/回访/活动邀约/唤醒
	Content   string `json:"content" gorm:"type:text"`
	CreatedBy string `json:"createdBy" gorm:"size:128"`
	CreatedAt string `json:"createdAt" gorm:"size:32"`
	UpdatedAt string `json:"updatedAt" gorm:"size:32"`
}

func (OutboundScript) TableName() string { return "outbound_scripts" }

// CallRecord 通话记录（#11）
type CallRecord struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	TaskID       string `json:"taskId" gorm:"size:64;index"`
	LeadID       string `json:"leadId" gorm:"size:64;index"`
	CompanyName  string `json:"companyName" gorm:"size:256"`
	ContactName  string `json:"contactName" gorm:"size:128"`
	Phone        string `json:"phone" gorm:"size:32"`
	ScriptID     string `json:"scriptId" gorm:"size:64"`
	Result       string `json:"result" gorm:"size:16"` // connected/no_answer/busy/rejected/wrong_number
	DurationSec  int    `json:"durationSec" gorm:"default:0"`
	Summary      string `json:"summary" gorm:"type:text"`
	NextAction   string `json:"nextAction" gorm:"size:256"`
	NextFollowAt string `json:"nextFollowAt" gorm:"size:32"`
	CallerID     string `json:"callerId" gorm:"size:64"`
	CallerName   string `json:"callerName" gorm:"size:128"`
	CalledAt     string `json:"calledAt" gorm:"size:32"`
	CreatedAt    string `json:"createdAt" gorm:"size:32"`
}

func (CallRecord) TableName() string { return "call_records" }

// EmailTemplate 邮件模板（#12 EDM）
type EmailTemplate struct {
	ID        string `json:"id" gorm:"primaryKey;size:64"`
	Name      string `json:"name" gorm:"size:256;not null"`
	Subject   string `json:"subject" gorm:"size:512"`
	Content   string `json:"content" gorm:"type:text"`
	Category  string `json:"category" gorm:"size:64"` // 培育/活动邀约/资讯/促销
	CreatedBy string `json:"createdBy" gorm:"size:128"`
	CreatedAt string `json:"createdAt" gorm:"size:32"`
	UpdatedAt string `json:"updatedAt" gorm:"size:32"`
}

func (EmailTemplate) TableName() string { return "email_templates" }

// EdmCampaign EDM 群发活动（#12）
type EdmCampaign struct {
	ID               string `json:"id" gorm:"primaryKey;size:64"`
	Name             string `json:"name" gorm:"size:256;not null"`
	TemplateID       string `json:"templateId" gorm:"size:64"`
	Subject          string `json:"subject" gorm:"size:512"`
	Content          string `json:"content" gorm:"type:text"`
	TargetScope      string `json:"targetScope" gorm:"size:32;default:all"`    // all/leads/customers
	Status           string `json:"status" gorm:"size:16;default:draft;index"` // draft/sent/cancelled
	TotalCount       int    `json:"totalCount" gorm:"default:0"`
	DeliveredCount   int    `json:"deliveredCount" gorm:"default:0"`
	OpenCount        int    `json:"openCount" gorm:"default:0"`
	UnsubscribeCount int    `json:"unsubscribeCount" gorm:"default:0"`
	SentAt           string `json:"sentAt" gorm:"size:32"`
	CreatedBy        string `json:"createdBy" gorm:"size:128"`
	CreatedAt        string `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string `json:"updatedAt" gorm:"size:32"`
}

func (EdmCampaign) TableName() string { return "edm_campaigns" }

// EdmOpenLog 邮件打开记录（模拟追踪，#12）
type EdmOpenLog struct {
	ID         string `json:"id" gorm:"primaryKey;size:64"`
	CampaignID string `json:"campaignId" gorm:"size:64;index"`
	ToAddr     string `json:"toAddr" gorm:"size:256"`
	LeadID     string `json:"leadId" gorm:"size:64"`
	OpenedAt   string `json:"openedAt" gorm:"size:32"`
}

func (EdmOpenLog) TableName() string { return "edm_open_logs" }

// Unsubscribe 退订台账（#12）
type Unsubscribe struct {
	ID         string `json:"id" gorm:"primaryKey;size:64"`
	Email      string `json:"email" gorm:"size:256;not null;index"`
	Name       string `json:"name" gorm:"size:128"`
	CampaignID string `json:"campaignId" gorm:"size:64"`
	Reason     string `json:"reason" gorm:"size:256"`
	Channel    string `json:"channel" gorm:"size:16;default:email"` // email/sms
	CreatedAt  string `json:"createdAt" gorm:"size:32"`
}

func (Unsubscribe) TableName() string { return "unsubscribes" }

// ContentAsset 内容资产（#2 内容营销）
type ContentAsset struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	Title         string `json:"title" gorm:"size:256;not null"`
	Type          string `json:"type" gorm:"size:32;index"` // whitepaper/case/video/report/article
	Summary       string `json:"summary" gorm:"type:text"`
	FileURL       string `json:"fileUrl" gorm:"size:512"`
	Gated         bool   `json:"gated" gorm:"default:true"` // 是否需要留资
	Tags          string `json:"tags" gorm:"size:256"`
	Status        string `json:"status" gorm:"size:16;default:published"`
	DownloadCount int    `json:"downloadCount" gorm:"default:0"`
	LeadCount     int    `json:"leadCount" gorm:"default:0"`
	CreatedBy     string `json:"createdBy" gorm:"size:128"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string `json:"updatedAt" gorm:"size:32"`
}

func (ContentAsset) TableName() string { return "content_assets" }

// ContentDownload 内容下载留资（#2）
type ContentDownload struct {
	ID              string `json:"id" gorm:"primaryKey;size:64"`
	ContentID       string `json:"contentId" gorm:"size:64;index"`
	CompanyName     string `json:"companyName" gorm:"size:256"`
	ContactName     string `json:"contactName" gorm:"size:128"`
	Phone           string `json:"phone" gorm:"size:32"`
	Email           string `json:"email" gorm:"size:256"`
	SourceChannel   string `json:"sourceChannel" gorm:"size:64"` // 官网/公众号/活动
	ConvertedLeadID string `json:"convertedLeadId" gorm:"size:64"`
	CreatedAt       string `json:"createdAt" gorm:"size:32"`
}

func (ContentDownload) TableName() string { return "content_downloads" }

// Competitor 竞品主数据（#13）
type Competitor struct {
	ID          string `json:"id" gorm:"primaryKey;size:64"`
	Name        string `json:"name" gorm:"size:256;not null"`
	Website     string `json:"website" gorm:"size:256"`
	Strengths   string `json:"strengths" gorm:"type:text"`
	Weaknesses  string `json:"weaknesses" gorm:"type:text"`
	ThreatLevel string `json:"threatLevel" gorm:"size:16;default:medium"` // high/medium/low
	Remark      string `json:"remark" gorm:"size:512"`
	CreatedAt   string `json:"createdAt" gorm:"size:32"`
	UpdatedAt   string `json:"updatedAt" gorm:"size:32"`
}

func (Competitor) TableName() string { return "competitors" }

// CompetitorCustomer 竞品客户（#13）
type CompetitorCustomer struct {
	ID              string `json:"id" gorm:"primaryKey;size:64"`
	CompetitorID    string `json:"competitorId" gorm:"size:64;index"`
	CompanyName     string `json:"companyName" gorm:"size:256;not null"`
	ContactName     string `json:"contactName" gorm:"size:128"`
	Phone           string `json:"phone" gorm:"size:32"`
	Region          string `json:"region" gorm:"size:64"`
	Industry        string `json:"industry" gorm:"size:128"`
	UsingProduct    string `json:"usingProduct" gorm:"size:256"` // 在用竞品产品
	PainPoint       string `json:"painPoint" gorm:"size:512"`
	Status          string `json:"status" gorm:"size:16;default:new;index"` // new/contacting/converted/closed
	ReachCount      int    `json:"reachCount" gorm:"default:0"`
	LastReachAt     string `json:"lastReachAt" gorm:"size:32"`
	ConvertedLeadID string `json:"convertedLeadId" gorm:"size:64"`
	CreatedAt       string `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string `json:"updatedAt" gorm:"size:32"`
}

func (CompetitorCustomer) TableName() string { return "competitor_customers" }

// CompetitorReach 竞品客户触达记录（#13）
type CompetitorReach struct {
	ID         string `json:"id" gorm:"primaryKey;size:64"`
	CustomerID string `json:"customerId" gorm:"size:64;index"` // competitor_customers.id
	Method     string `json:"method" gorm:"size:16"`           // phone/visit/email/wechat
	Content    string `json:"content" gorm:"type:text"`
	Result     string `json:"result" gorm:"size:256"`
	NextPlan   string `json:"nextPlan" gorm:"size:256"`
	Operator   string `json:"operator" gorm:"size:128"`
	ReachedAt  string `json:"reachedAt" gorm:"size:32"`
	CreatedAt  string `json:"createdAt" gorm:"size:32"`
}

func (CompetitorReach) TableName() string { return "competitor_reaches" }

// SeoKeyword SEO/SEM 关键词台账（#3）
type SeoKeyword struct {
	ID            string  `json:"id" gorm:"primaryKey;size:64"`
	Keyword       string  `json:"keyword" gorm:"size:256;not null"`
	Channel       string  `json:"channel" gorm:"size:16;default:sem;index"` // seo/sem
	URL           string  `json:"url" gorm:"size:512"`
	Position      int     `json:"position" gorm:"default:0"` // 排名
	MonthlySearch int     `json:"monthlySearch" gorm:"default:0"`
	Cost          float64 `json:"cost" gorm:"type:decimal(12,2);default:0"` // SEM 花费
	Clicks        int     `json:"clicks" gorm:"default:0"`
	FormLeads     int     `json:"formLeads" gorm:"default:0"`             // 表单线索数
	Status        string  `json:"status" gorm:"size:16;default:tracking"` // tracking/paused
	CreatedAt     string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string  `json:"updatedAt" gorm:"size:32"`
}

func (SeoKeyword) TableName() string { return "seo_keywords" }

// LandingPage 广告落地页登记（#1）
type LandingPage struct {
	ID          string `json:"id" gorm:"primaryKey;size:64"`
	CampaignID  string `json:"campaignId" gorm:"size:64;index"` // 关联市场活动
	Name        string `json:"name" gorm:"size:256;not null"`
	URL         string `json:"url" gorm:"size:512"`
	FormFields  string `json:"formFields" gorm:"size:512"` // 表单字段清单
	Status      string `json:"status" gorm:"size:16;default:active"`
	VisitCount  int    `json:"visitCount" gorm:"default:0"`
	SubmitCount int    `json:"submitCount" gorm:"default:0"`
	LeadCount   int    `json:"leadCount" gorm:"default:0"`
	CreatedBy   string `json:"createdBy" gorm:"size:128"`
	CreatedAt   string `json:"createdAt" gorm:"size:32"`
	UpdatedAt   string `json:"updatedAt" gorm:"size:32"`
}

func (LandingPage) TableName() string { return "landing_pages" }

// LandingSubmission 落地页表单提交（#1）
type LandingSubmission struct {
	ID              string `json:"id" gorm:"primaryKey;size:64"`
	PageID          string `json:"pageId" gorm:"size:64;index"`
	CompanyName     string `json:"companyName" gorm:"size:256"`
	ContactName     string `json:"contactName" gorm:"size:128"`
	Phone           string `json:"phone" gorm:"size:32"`
	Email           string `json:"email" gorm:"size:256"`
	UtmSource       string `json:"utmSource" gorm:"size:128"`
	ConvertedLeadID string `json:"convertedLeadId" gorm:"size:64"`
	CreatedAt       string `json:"createdAt" gorm:"size:32"`
}

func (LandingSubmission) TableName() string { return "landing_submissions" }

// SocialPost 社媒发布台账（#10）
type SocialPost struct {
	ID         string `json:"id" gorm:"primaryKey;size:64"`
	Platform   string `json:"platform" gorm:"size:32;index"` // wechat/weibo/douyin/xiaohongshu/zhihu
	Title      string `json:"title" gorm:"size:256;not null"`
	Content    string `json:"content" gorm:"type:text"`
	PublishURL string `json:"publishUrl" gorm:"size:512"`
	PublishAt  string `json:"publishAt" gorm:"size:32"`
	Views      int    `json:"views" gorm:"default:0"`
	Likes      int    `json:"likes" gorm:"default:0"`
	Comments   int    `json:"comments" gorm:"default:0"`
	LeadCount  int    `json:"leadCount" gorm:"default:0"`
	Status     string `json:"status" gorm:"size:16;default:published"`
	CreatedBy  string `json:"createdBy" gorm:"size:128"`
	CreatedAt  string `json:"createdAt" gorm:"size:32"`
	UpdatedAt  string `json:"updatedAt" gorm:"size:32"`
}

func (SocialPost) TableName() string { return "social_posts" }

// BidSource 招投标监控源登记（#15 L1）
type BidSource struct {
	ID        string `json:"id" gorm:"primaryKey;size:64"`
	Name      string `json:"name" gorm:"size:256;not null"`
	URL       string `json:"url" gorm:"size:512"`
	Region    string `json:"region" gorm:"size:64"`
	Keywords  string `json:"keywords" gorm:"size:512"`             // 监控关键词
	Status    string `json:"status" gorm:"size:16;default:active"` // active/paused
	Remark    string `json:"remark" gorm:"size:512"`
	CreatedAt string `json:"createdAt" gorm:"size:32"`
	UpdatedAt string `json:"updatedAt" gorm:"size:32"`
}

func (BidSource) TableName() string { return "bid_sources" }

// BidMonitorResult 招投标监控结果（人工录入，#15 L1）
type BidMonitorResult struct {
	ID            string  `json:"id" gorm:"primaryKey;size:64"`
	SourceID      string  `json:"sourceId" gorm:"size:64;index"`
	ProjectName   string  `json:"projectName" gorm:"size:512;not null"`
	Buyer         string  `json:"buyer" gorm:"size:256"`
	Budget        float64 `json:"budget" gorm:"type:decimal(14,2);default:0"`
	Region        string  `json:"region" gorm:"size:64"`
	PublishDate   string  `json:"publishDate" gorm:"size:32"`
	Deadline      string  `json:"deadline" gorm:"size:32"`
	Status        string  `json:"status" gorm:"size:16;default:new;index"` // new/qualified/converted/ignored
	ConvertedType string  `json:"convertedType" gorm:"size:16"`            // lead/opportunity
	ConvertedID   string  `json:"convertedId" gorm:"size:64"`
	Remark        string  `json:"remark" gorm:"size:512"`
	CreatedAt     string  `json:"createdAt" gorm:"size:32"`
}

func (BidMonitorResult) TableName() string { return "bid_monitor_results" }

// ContractAmendment 合同变更审批（Sprint9 #61）
type ContractAmendment struct {
	ID             string `json:"id" gorm:"primaryKey;size:64"`
	ContractID     string `json:"contractId" gorm:"size:64;index"`
	Type           string `json:"type" gorm:"size:32"`              // amount_change, term_change, scope_change, party_change, other
	Description    string `json:"description" gorm:"size:1024"`
	OriginalValue  string `json:"originalValue" gorm:"size:512"`
	NewValue       string `json:"newValue" gorm:"size:512"`
	Status         string `json:"status" gorm:"size:16;default:'draft'"` // draft/pending/approved/rejected
	RequestedBy    string `json:"requestedBy" gorm:"size:64"`
	RequesterName  string `json:"requesterName" gorm:"size:64"`
	ApprovedBy     string `json:"approvedBy" gorm:"size:64"`
	ApproverName   string `json:"approverName" gorm:"size:64"`
	ApproveComment string `json:"approveComment" gorm:"size:512"`
	ApprovedAt     string `json:"approvedAt" gorm:"size:32"`
	CreatedAt      string `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string `json:"updatedAt" gorm:"size:32"`
}

func (ContractAmendment) TableName() string { return "contract_amendments" }

// BidScoringCriteria 投标评分标准（Sprint9 #57）
type BidScoringCriteria struct {
	ID        string `json:"id" gorm:"primaryKey;size:64"`
	BidID     string `json:"bidId" gorm:"size:64;index"`
	Name      string `json:"name" gorm:"size:128"`
	Weight    int    `json:"weight" gorm:"default:10"`
	MaxScore  int    `json:"maxScore" gorm:"default:100"`
	CreatedAt string `json:"createdAt" gorm:"size:32"`
}

func (BidScoringCriteria) TableName() string { return "bid_scoring_criteria" }

// BidScore 投标评分记录（Sprint9 #57）
type BidScore struct {
	ID         string `json:"id" gorm:"primaryKey;size:64"`
	BidID      string `json:"bidId" gorm:"size:64;index"`
	CriteriaID string `json:"criteriaId" gorm:"size:64;index"`
	EvaluatorID string `json:"evaluatorId" gorm:"size:64"`
	Score      int    `json:"score"`
	Comment    string `json:"comment" gorm:"size:512"`
	CreatedAt  string `json:"createdAt" gorm:"size:32"`
}

func (BidScore) TableName() string { return "bid_scores" }
