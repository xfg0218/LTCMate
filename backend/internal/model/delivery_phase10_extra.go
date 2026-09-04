package model

// ═══════════════════════════════════════════
// 增量5：阶段10 项目交付剩余事项（#346-351/#363-370/#377-380/#402/#412/#413）
// 需求管理 / 测试增强 / 部署深化 / 结项管理 / 工时管理 / 采购管理
// ═══════════════════════════════════════════

// ── 需求管理（#346-351） ──

// ProjectRequirement 项目需求（SRS #346）
type ProjectRequirement struct {
	ID                 string  `json:"id" gorm:"primaryKey;size:64"`
	ProjectID          string  `json:"projectId" gorm:"size:64;not null;index"`
	Title              string  `json:"title" gorm:"size:512;not null"`
	Type               string  `json:"type" gorm:"size:32"` // feature/nonfunc/constraint
	Priority           string  `json:"priority" gorm:"size:16"` // high/medium/low
	Description        string  `json:"description,omitempty" gorm:"type:text"`
	Status             string  `json:"status" gorm:"size:32;default:draft;index"` // draft/in_review/baselined/changed
	Version            string  `json:"version,omitempty" gorm:"size:32"`
	Source             string  `json:"source,omitempty" gorm:"size:256"`
	AcceptanceCriteria string  `json:"acceptanceCriteria,omitempty" gorm:"type:text"`
	CreatedAt          string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt          string  `json:"updatedAt" gorm:"size:32"`
}

func (ProjectRequirement) TableName() string { return "project_requirements" }

// ProjectRequirementReview 需求评审（#347）
type ProjectRequirementReview struct {
	ID                   string `json:"id" gorm:"primaryKey;size:64"`
	ProjectRequirementID string `json:"projectRequirementId" gorm:"size:64;not null;index"`
	ReviewerID           string `json:"reviewerId,omitempty" gorm:"size:64"`
	ReviewerName         string `json:"reviewerName,omitempty" gorm:"size:128"`
	Comment              string `json:"comment,omitempty" gorm:"type:text"`
	Decision             string `json:"decision" gorm:"size:32"` // approved/rejected/conditional
	ReviewedAt           string `json:"reviewedAt" gorm:"size:32"`
}

func (ProjectRequirementReview) TableName() string { return "project_requirement_reviews" }

// ProjectRequirementBaseline 需求基线（#349）
type ProjectRequirementBaseline struct {
	ID        string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID string `json:"projectId" gorm:"size:64;not null;index"`
	Version   string `json:"version" gorm:"size:32"`
	LockedAt  string `json:"lockedAt" gorm:"size:32"`
	LockedBy  string `json:"lockedBy,omitempty" gorm:"size:64"`
	ItemsJSON string `json:"-" gorm:"column:items_json;type:jsonb"`
	CreatedAt string `json:"createdAt" gorm:"size:32"`
}

func (ProjectRequirementBaseline) TableName() string { return "project_requirement_baselines" }

// ProjectRequirementTraceLink 需求追踪关系（#350）
type ProjectRequirementTraceLink struct {
	ID        string `json:"id" gorm:"primaryKey;size:64"`
	SourceID  string `json:"sourceId" gorm:"size:64;not null;index"`
	TargetID  string `json:"targetId" gorm:"size:64;not null;index"`
	Type      string `json:"type" gorm:"size:32"` // derive/depend/conflict/test
	CreatedAt string `json:"createdAt" gorm:"size:32"`
}

func (ProjectRequirementTraceLink) TableName() string { return "project_requirement_trace_links" }

// ── 测试增强（#363/#364/#370） ──

// TestPlan 测试计划（#363）
type TestPlan struct {
	ID          string  `json:"id" gorm:"primaryKey;size:64"`
	ProjectID   string  `json:"projectId" gorm:"size:64;not null;index"`
	Name        string  `json:"name" gorm:"size:256;not null"`
	Scope       string  `json:"scope,omitempty" gorm:"type:text"`
	Strategy    string  `json:"strategy,omitempty" gorm:"type:text"`
	Environment string  `json:"environment,omitempty" gorm:"size:256"`
	StartDate   string  `json:"startDate,omitempty" gorm:"size:32"`
	EndDate     string  `json:"endDate,omitempty" gorm:"size:32"`
	Status      string  `json:"status" gorm:"size:32;default:draft;index"` // draft/active/completed
	OwnerID     string  `json:"ownerId,omitempty" gorm:"size:64"`
	CreatedAt   string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt   string  `json:"updatedAt" gorm:"size:32"`
}

func (TestPlan) TableName() string { return "test_plans" }

// TestEnvironment 测试环境（#364）
type TestEnvironment struct {
	ID         string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID  string `json:"projectId" gorm:"size:64;not null;index"`
	Name       string `json:"name" gorm:"size:256;not null"`
	EnvType    string `json:"envType" gorm:"size:32"` // dev/test/staging/prod
	URL        string `json:"url,omitempty" gorm:"size:512"`
	ConfigJSON string `json:"config,omitempty" gorm:"column:config_json;type:jsonb"`
	Status     string `json:"status" gorm:"size:32;default:active"` // active/inactive
	CreatedAt  string `json:"createdAt" gorm:"size:32"`
	UpdatedAt  string `json:"updatedAt" gorm:"size:32"`
}

func (TestEnvironment) TableName() string { return "test_environments" }

// TestReport 测试报告（#370）
type TestReport struct {
	ID          string  `json:"id" gorm:"primaryKey;size:64"`
	ProjectID   string  `json:"projectId" gorm:"size:64;not null;index"`
	TestPlanID  string  `json:"testPlanId,omitempty" gorm:"size:64"`
	Summary     string  `json:"summary,omitempty" gorm:"type:text"`
	TotalCases  int     `json:"totalCases"`
	Passed      int     `json:"passed"`
	Failed      int     `json:"failed"`
	Blocked     int     `json:"blocked"`
	Skipped     int     `json:"skipped"`
	PassRate    float64 `json:"passRate" gorm:"type:decimal(5,2)"`
	GeneratedAt string  `json:"generatedAt" gorm:"size:32"`
	CreatedAt   string  `json:"createdAt" gorm:"size:32"`
}

func (TestReport) TableName() string { return "test_reports" }

// ── 部署上线深化（#377-380） ──

// DeployChecklist 上线检查清单（#378）
type DeployChecklist struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID    string `json:"projectId" gorm:"size:64;not null;index"`
	DeploymentID string `json:"deploymentId,omitempty" gorm:"size:64"`
	Item         string `json:"item" gorm:"size:512;not null"`
	CheckStatus  string `json:"checkStatus" gorm:"size:16;default:unchecked"` // checked/unchecked
	CheckedBy    string `json:"checkedBy,omitempty" gorm:"size:64"`
	CheckedAt    string `json:"checkedAt,omitempty" gorm:"size:32"`
	CreatedAt    string `json:"createdAt" gorm:"size:32"`
}

func (DeployChecklist) TableName() string { return "deploy_checklists" }

// RollbackPlan 回滚方案（#380）
type RollbackPlan struct {
	ID                string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID         string `json:"projectId" gorm:"size:64;not null;index"`
	DeploymentID      string `json:"deploymentId,omitempty" gorm:"size:64"`
	TriggerCondition  string `json:"triggerCondition,omitempty" gorm:"type:text"`
	StepsJSON         string `json:"steps,omitempty" gorm:"column:steps_json;type:jsonb"`
	EstimatedDuration string `json:"estimatedDuration,omitempty" gorm:"size:64"`
	ResponsibleID     string `json:"responsibleId,omitempty" gorm:"size:64"`
	CreatedAt         string `json:"createdAt" gorm:"size:32"`
	UpdatedAt         string `json:"updatedAt" gorm:"size:32"`
}

func (RollbackPlan) TableName() string { return "rollback_plans" }

// ── 结项管理（#402） ──

// ProjectClosure 结项申请（#402）
type ProjectClosure struct {
	ID                    string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID             string `json:"projectId" gorm:"size:64;not null;index"`
	RequestedBy           string `json:"requestedBy,omitempty" gorm:"size:64"`
	RequestedAt           string `json:"requestedAt,omitempty" gorm:"size:32"`
	ApprovedBy            string `json:"approvedBy,omitempty" gorm:"size:64"`
	ApprovedAt            string `json:"approvedAt,omitempty" gorm:"size:32"`
	Status                string `json:"status" gorm:"size:32;default:draft;index"` // draft/submitted/approved
	SummaryReport         string `json:"summaryReport,omitempty" gorm:"type:text"`
	LessonsLearnedSummary string `json:"lessonsLearnedSummary,omitempty" gorm:"type:text"`
	ResourceReleasePlan   string `json:"resourceReleasePlan,omitempty" gorm:"type:text"`
	CreatedAt             string `json:"createdAt" gorm:"size:32"`
	UpdatedAt             string `json:"updatedAt" gorm:"size:32"`
}

func (ProjectClosure) TableName() string { return "project_closures" }

// ── 项目工时管理（#413） ──

// TimeEntry 工时记录
type TimeEntry struct {
	ID         string  `json:"id" gorm:"primaryKey;size:64"`
	ProjectID  string  `json:"projectId" gorm:"size:64;not null;index"`
	TaskID     string  `json:"taskId,omitempty" gorm:"size:64"`
	UserID     string  `json:"userId" gorm:"size:64;not null;index"`
	UserName   string  `json:"userName,omitempty" gorm:"size:128"`
	Date       string  `json:"date" gorm:"size:32;not null"`
	Hours      float64 `json:"hours" gorm:"type:decimal(5,1);not null"`
	Description string `json:"description,omitempty" gorm:"type:text"`
	Status     string  `json:"status" gorm:"size:32;default:pending;index"` // pending/approved/rejected
	ApprovedBy string  `json:"approvedBy,omitempty" gorm:"size:64"`
	CreatedAt  string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt  string  `json:"updatedAt" gorm:"size:32"`
}

func (TimeEntry) TableName() string { return "time_entries" }

// ── 采购管理（#412） ──

// Procurement 采购记录
type Procurement struct {
	ID          string  `json:"id" gorm:"primaryKey;size:64"`
	ProjectID   string  `json:"projectId" gorm:"size:64;not null;index"`
	Item        string  `json:"item" gorm:"size:256;not null"`
	Description string  `json:"description,omitempty" gorm:"type:text"`
	Quantity    float64 `json:"quantity" gorm:"type:decimal(10,2);default:1"`
	UnitPrice   float64 `json:"unitPrice" gorm:"type:decimal(14,2)"`
	TotalAmount float64 `json:"totalAmount" gorm:"type:decimal(14,2)"`
	Vendor      string  `json:"vendor,omitempty" gorm:"size:256"`
	Status      string  `json:"status" gorm:"size:32;default:planned;index"` // planned/ordered/received
	OrderedAt   string  `json:"orderedAt,omitempty" gorm:"size:32"`
	ReceivedAt  string  `json:"receivedAt,omitempty" gorm:"size:32"`
	CreatedAt   string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt   string  `json:"updatedAt" gorm:"size:32"`
}

func (Procurement) TableName() string { return "procurements" }
