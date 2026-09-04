package model

// ═══════════════════════════════════════════
// 阶段三模型：附件 / 自动化规则 / 联系人变更日志 / 竞品情报 /
// 行业树 / 标签实体 / 高层互访 / 活动邀请
// ═══════════════════════════════════════════

// Attachment 附件（跨资源：customer/opportunity/lead/contract/bid/quotation）
type Attachment struct {
	ID             string `json:"id" gorm:"primaryKey;size:64"`
	ResourceType   string `json:"resourceType" gorm:"size:32;index"`
	ResourceID     string `json:"resourceId" gorm:"size:64;index"`
	FileName       string `json:"fileName" gorm:"size:255"`
	FilePath       string `json:"filePath" gorm:"size:512"`
	FileSize       int64  `json:"fileSize"`
	ContentType    string `json:"contentType" gorm:"size:128"`
	Category       string `json:"category" gorm:"size:32;default:'other'"` // contract/qualification/screenshot/other
	UploadedBy     string `json:"uploadedBy" gorm:"size:64"`
	UploadedByName string `json:"uploadedByName" gorm:"size:64"`
	CreatedAt      string `json:"createdAt" gorm:"size:32"`
}

// AutomationRule 自动化规则包（#36）
type AutomationRule struct {
	ID            string                 `json:"id" gorm:"primaryKey;size:64"`
	Name          string                 `json:"name" gorm:"size:128"`
	Description   string                 `json:"description" gorm:"size:255"`
	TriggerType   string                 `json:"triggerType" gorm:"size:64;index"`
	Condition     map[string]interface{} `json:"condition,omitempty" gorm:"-"`
	ConditionJSON string                 `json:"-" gorm:"column:condition;type:jsonb;default:'{}'"`
	Action        map[string]interface{} `json:"action,omitempty" gorm:"-"`
	ActionJSON    string                 `json:"-" gorm:"column:action;type:jsonb;default:'{}'"`
	IsActive      bool                   `json:"isActive" gorm:"default:true"`
	Priority      int                    `json:"priority" gorm:"default:0"`
	FireCount     int                    `json:"fireCount" gorm:"default:0"`
	LastRunAt     string                 `json:"lastRunAt,omitempty" gorm:"size:32"`
	LastResult    string                 `json:"lastResult,omitempty" gorm:"size:255"`
	CreatedBy     string                 `json:"createdBy" gorm:"size:64"`
	CreatedAt     string                 `json:"createdAt" gorm:"size:32"`
}

// AutomationRuleLog 自动化规则执行日志（幂等依据）
type AutomationRuleLog struct {
	ID         string `json:"id" gorm:"primaryKey;size:64"`
	RuleID     string `json:"ruleId" gorm:"size:64;index"`
	RuleName   string `json:"ruleName" gorm:"size:128"`
	TargetType string `json:"targetType" gorm:"size:32"`
	TargetID   string `json:"targetId" gorm:"size:64;index"`
	TargetName string `json:"targetName" gorm:"size:128"`
	Action     string `json:"action" gorm:"size:64"`
	Result     string `json:"result" gorm:"size:255"`
	OwnerName  string `json:"ownerName" gorm:"size:64"`
	CreatedAt  string `json:"createdAt" gorm:"size:32;index"`
}

// ContactChangeLog 联系人变更跟踪（#67-69）
type ContactChangeLog struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	CustomerID   string `json:"customerId" gorm:"size:64;index"`
	CustomerName string `json:"customerName" gorm:"size:128"`
	ContactID    string `json:"contactId" gorm:"size:64;index"`
	ContactName  string `json:"contactName" gorm:"size:64"`
	ChangeType   string `json:"changeType" gorm:"size:32"` // created/updated/deleted/status_changed/role_changed/successor_set
	FieldName    string `json:"fieldName" gorm:"size:64"`
	OldValue     string `json:"oldValue" gorm:"size:512"`
	NewValue     string `json:"newValue" gorm:"size:512"`
	OperatorID   string `json:"operatorId" gorm:"size:64"`
	OperatorName string `json:"operatorName" gorm:"size:64"`
	CreatedAt    string `json:"createdAt" gorm:"size:32;index"`
}

// CompetitorIntel 竞品情报条目（#77）
type CompetitorIntel struct {
	ID             string `json:"id" gorm:"primaryKey;size:64"`
	CompetitorID   string `json:"competitorId" gorm:"size:64;index"`
	CompetitorName string `json:"competitorName" gorm:"size:128"`
	Title          string `json:"title" gorm:"size:255"`
	Category       string `json:"category" gorm:"size:32"` // win/lose/product/price/personnel/market
	Content        string `json:"content" gorm:"type:text"`
	Source         string `json:"source" gorm:"size:128"`
	ImpactLevel    string `json:"impactLevel" gorm:"size:16;default:'medium'"` // high/medium/low
	OpportunityID  string `json:"opportunityId,omitempty" gorm:"size:64"`
	CreatedBy      string `json:"createdBy" gorm:"size:64"`
	CreatedByName  string `json:"createdByName" gorm:"size:64"`
	CreatedAt      string `json:"createdAt" gorm:"size:32;index"`
}

// IndustryNode 行业分类树节点（#53）
type IndustryNode struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	Name          string `json:"name" gorm:"size:64"`
	ParentID      string `json:"parentId" gorm:"size:64;index;default:''"`
	Level         int    `json:"level" gorm:"default:1"`
	Code          string `json:"code" gorm:"size:32"`
	Sort          int    `json:"sort" gorm:"default:0"`
	CustomerCount int    `json:"customerCount" gorm:"default:0"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
}

// Tag 标签实体（#55）
type Tag struct {
	ID          string `json:"id" gorm:"primaryKey;size:64"`
	Name        string `json:"name" gorm:"size:64"`
	Color       string `json:"color" gorm:"size:16;default:'#6366f1'"`
	Category    string `json:"category" gorm:"size:32;default:'customer'"` // customer/lead/opportunity
	Description string `json:"description" gorm:"size:255"`
	UseCount    int    `json:"useCount" gorm:"default:0"`
	CreatedBy   string `json:"createdBy" gorm:"size:64"`
	CreatedAt   string `json:"createdAt" gorm:"size:32"`
}

// ExecutiveVisit 高层互访记录（#74）
type ExecutiveVisit struct {
	ID                  string `json:"id" gorm:"primaryKey;size:64"`
	CustomerID          string `json:"customerId" gorm:"size:64;index"`
	CustomerName        string `json:"customerName" gorm:"size:128"`
	OurExecutive        string `json:"ourExecutive" gorm:"size:64"`
	OurExecutiveTitle   string `json:"ourExecutiveTitle" gorm:"size:64"`
	TheirExecutive      string `json:"theirExecutive" gorm:"size:64"`
	TheirExecutiveTitle string `json:"theirExecutiveTitle" gorm:"size:64"`
	VisitType           string `json:"visitType" gorm:"size:32"` // visit/reception/meal/conference
	Purpose             string `json:"purpose" gorm:"size:255"`
	VisitDate           string `json:"visitDate" gorm:"size:32"`
	Outcome             string `json:"outcome" gorm:"type:text"`
	FollowAction        string `json:"followAction" gorm:"size:255"`
	Status              string `json:"status" gorm:"size:16;default:'planned'"` // planned/done/cancelled
	Notes               string `json:"notes" gorm:"type:text"`
	CreatedBy           string `json:"createdBy" gorm:"size:64"`
	CreatedAt           string `json:"createdAt" gorm:"size:32"`
}

// EventInvitation 客户活动邀请（#75）
type EventInvitation struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	CustomerID   string `json:"customerId" gorm:"size:64;index"`
	CustomerName string `json:"customerName" gorm:"size:128"`
	ContactID    string `json:"contactId" gorm:"size:64"`
	ContactName  string `json:"contactName" gorm:"size:64"`
	EventName    string `json:"eventName" gorm:"size:128"`
	EventType    string `json:"eventType" gorm:"size:32"` // salon/conference/exhibition/dinner/online
	EventDate    string `json:"eventDate" gorm:"size:32"`
	Location     string `json:"location" gorm:"size:255"`
	Status       string `json:"status" gorm:"size:16;default:'invited'"` // invited/confirmed/attended/declined/cancelled
	InvitedBy    string `json:"invitedBy" gorm:"size:64"`
	Remark       string `json:"remark" gorm:"size:255"`
	CreatedAt    string `json:"createdAt" gorm:"size:32"`
}
