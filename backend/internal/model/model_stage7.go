package model

// Qualification 资质证件库台账（#224，阶段 7 补强）。
// status/remind_stage 由 runQualificationSweep 按有效期分级维护（90/60/30/X，只升级不降级）。
type Qualification struct {
	ID          string `json:"id" gorm:"primaryKey;size:64"`
	Name        string `json:"name" gorm:"size:256;not null"`
	Category    string `json:"category,omitempty" gorm:"size:32;default:qualification"` // license/qualification/certification/iso/other
	CertNo      string `json:"certNo,omitempty" gorm:"size:128"`
	Issuer      string `json:"issuer,omitempty" gorm:"size:256"`
	IssueDate   string `json:"issueDate,omitempty" gorm:"size:32"`
	ExpireDate  string `json:"expireDate,omitempty" gorm:"size:32;index"`
	OwnerID     string `json:"ownerId,omitempty" gorm:"size:64"`
	OwnerName   string `json:"ownerName,omitempty" gorm:"size:128"`
	FileURL     string `json:"fileUrl,omitempty" gorm:"size:512"`
	Status      string `json:"status" gorm:"size:16;default:valid"` // valid/expiring/expired
	RemindStage string `json:"remindStage,omitempty" gorm:"size:8"`
	Remark      string `json:"remark,omitempty"`
	CreatedAt   string `json:"createdAt" gorm:"size:32"`
	UpdatedAt   string `json:"updatedAt" gorm:"size:32"`
}

func (Qualification) TableName() string { return "qualifications" }

// ── 业绩库检索 ──

type PerformanceRecord struct {
	ID               string   `json:"id" gorm:"primaryKey;size:64"`
	ProjectName      string   `json:"projectName" gorm:"size:256;not null"`
	CustomerName     string   `json:"customerName,omitempty" gorm:"size:256"`
	CustomerID       string   `json:"customerId,omitempty" gorm:"size:64;index"`
	ContractID       string   `json:"contractId,omitempty" gorm:"size:64;index"`
	Industry         string   `json:"industry,omitempty" gorm:"size:64;index"`
	Region           string   `json:"region,omitempty" gorm:"size:64;index"`
	ContractAmount   float64  `json:"contractAmount" gorm:"decimal(14,2);default:0"`
	SignDate         string   `json:"signDate,omitempty" gorm:"size:32"`
	CompletionDate   string   `json:"completionDate,omitempty" gorm:"size:32"`
	ProjectScope     string   `json:"projectScope,omitempty" gorm:"type:text"`
	TechStack        string   `json:"techStack,omitempty" gorm:"size:512"`
	Tags             []string `json:"tags,omitempty" gorm:"-"`
	TagsJSON         string   `json:"-" gorm:"column:tags;type:jsonb;default:'[]'"`
	AttachmentURLs   []string `json:"attachmentUrls,omitempty" gorm:"-"`
	AttachmentURLsJS string   `json:"-" gorm:"column:attachment_urls;type:jsonb;default:'[]'"`
	ContactName      string   `json:"contactName,omitempty" gorm:"size:128"`
	ContactPhone     string   `json:"contactPhone,omitempty" gorm:"size:32"`
	Status           string   `json:"status" gorm:"size:16;default:draft"`
	VerifiedBy       string   `json:"verifiedBy,omitempty" gorm:"size:64"`
	VerifiedAt       string   `json:"verifiedAt,omitempty" gorm:"size:32"`
	Remark           string   `json:"remark,omitempty" gorm:"type:text"`
	CreatedAt        string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string   `json:"updatedAt" gorm:"size:32"`
}

func (PerformanceRecord) TableName() string { return "performance_records" }

type BidPerformanceRef struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	BidProjectID  string `json:"bidProjectId" gorm:"size:64;not null;index"`
	PerformanceID string `json:"performanceId" gorm:"size:64;not null;index"`
	SortOrder     int    `json:"sortOrder" gorm:"default:0"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
}

func (BidPerformanceRef) TableName() string { return "bid_performance_refs" }

// ── 人员简历库 ──

type PersonnelProfile struct {
	ID               string   `json:"id" gorm:"primaryKey;size:64"`
	UserID           string   `json:"userId,omitempty" gorm:"size:64;index"`
	Name             string   `json:"name" gorm:"size:128;not null"`
	Title            string   `json:"title,omitempty" gorm:"size:128"`
	Department       string   `json:"department,omitempty" gorm:"size:128"`
	Expertise        []string `json:"expertise,omitempty" gorm:"-"`
	ExpertiseJSON    string   `json:"-" gorm:"column:expertise;type:jsonb;default:'[]'"`
	Skills           []string `json:"skills,omitempty" gorm:"-"`
	SkillsJSON       string   `json:"-" gorm:"column:skills;type:jsonb;default:'[]'"`
	Certifications   []string `json:"certifications,omitempty" gorm:"-"`
	CertificationsJS string   `json:"-" gorm:"column:certifications;type:jsonb;default:'[]'"`
	Education        string   `json:"education,omitempty" gorm:"size:128"`
	YearsExperience  int      `json:"yearsExperience" gorm:"default:0"`
	Bio              string   `json:"bio,omitempty" gorm:"type:text"`
	AvatarURL        string   `json:"avatarUrl,omitempty" gorm:"size:512"`
	ResumeFileURL    string   `json:"resumeFileUrl,omitempty" gorm:"size:512"`
	AvailableStatus  string   `json:"availableStatus" gorm:"size:16;default:available"`
	BidProjectCount  int      `json:"bidProjectCount" gorm:"default:0"`
	Remark           string   `json:"remark,omitempty" gorm:"type:text"`
	CreatedAt        string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string   `json:"updatedAt" gorm:"size:32"`
}

func (PersonnelProfile) TableName() string { return "personnel_profiles" }

type BidPersonnelAssignment struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	BidProjectID string `json:"bidProjectId" gorm:"size:64;not null;index"`
	PersonnelID  string `json:"personnelId" gorm:"size:64;not null;index"`
	Role         string `json:"role,omitempty" gorm:"size:64"`
	Responsibility string `json:"responsibility,omitempty" gorm:"type:text"`
	SortOrder    int    `json:"sortOrder" gorm:"default:0"`
	CreatedAt    string `json:"createdAt" gorm:"size:32"`
}

func (BidPersonnelAssignment) TableName() string { return "bid_personnel_assignments" }

// ── 联合体管理 ──

type BidConsortium struct {
	ID               string   `json:"id" gorm:"primaryKey;size:64"`
	BidProjectID     string   `json:"bidProjectId" gorm:"size:64;not null;index"`
	PartnerID        string   `json:"partnerId,omitempty" gorm:"size:64"`
	PartnerName      string   `json:"partnerName" gorm:"size:256"`
	Role             string   `json:"role,omitempty" gorm:"size:32"`
	Scope            string   `json:"scope,omitempty" gorm:"type:text"`
	Qualifications   []string `json:"qualifications,omitempty" gorm:"-"`
	QualificationsJS string   `json:"-" gorm:"column:qualifications;type:jsonb;default:'[]'"`
	AgreementFileURL string   `json:"agreementFileUrl,omitempty" gorm:"size:512"`
	AgreementDate    string   `json:"agreementDate,omitempty" gorm:"size:32"`
	ContactName      string   `json:"contactName,omitempty" gorm:"size:128"`
	ContactPhone     string   `json:"contactPhone,omitempty" gorm:"size:32"`
	Status           string   `json:"status" gorm:"size:16;default:active"`
	Remark           string   `json:"remark,omitempty" gorm:"type:text"`
	CreatedAt        string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt        string   `json:"updatedAt" gorm:"size:32"`
}

func (BidConsortium) TableName() string { return "bid_consortia" }

// ── 投标纪律管理 ──

type BidDisciplineRecord struct {
	ID                string   `json:"id" gorm:"primaryKey;size:64"`
	BidProjectID      string   `json:"bidProjectId,omitempty" gorm:"size:64;index"`
	Type              string   `json:"type" gorm:"size:32;not null"`
	Category          string   `json:"category,omitempty" gorm:"size:64"`
	Severity          string   `json:"severity,omitempty" gorm:"size:16"`
	Title             string   `json:"title" gorm:"size:256;not null"`
	Description       string   `json:"description,omitempty" gorm:"type:text"`
	InvolvedPersons   []string `json:"involvedPersons,omitempty" gorm:"-"`
	InvolvedPersonsJS string   `json:"-" gorm:"column:involved_persons;type:jsonb;default:'[]'"`
	ReportedBy        string   `json:"reportedBy,omitempty" gorm:"size:64"`
	ReportedByName    string   `json:"reportedByName,omitempty" gorm:"size:128"`
	HandledBy         string   `json:"handledBy,omitempty" gorm:"size:64"`
	HandledByName     string   `json:"handledByName,omitempty" gorm:"size:128"`
	HandleResult      string   `json:"handleResult,omitempty" gorm:"type:text"`
	Status            string   `json:"status" gorm:"size:16;default:reported"`
	OccurredAt        string   `json:"occurredAt,omitempty" gorm:"size:32"`
	ResolvedAt        string   `json:"resolvedAt,omitempty" gorm:"size:32"`
	Remark            string   `json:"remark,omitempty" gorm:"type:text"`
	CreatedAt         string   `json:"createdAt" gorm:"size:32"`
	UpdatedAt         string   `json:"updatedAt" gorm:"size:32"`
}

func (BidDisciplineRecord) TableName() string { return "bid_discipline_records" }

type BidComplianceChecklist struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	BidProjectID string `json:"bidProjectId" gorm:"size:64;not null;index"`
	CheckItem    string `json:"checkItem" gorm:"size:256;not null"`
	CheckCategory string `json:"checkCategory,omitempty" gorm:"size:64"`
	Passed       bool   `json:"passed" gorm:"default:false"`
	CheckedBy    string `json:"checkedBy,omitempty" gorm:"size:64"`
	CheckedAt    string `json:"checkedAt,omitempty" gorm:"size:32"`
	Remark       string `json:"remark,omitempty" gorm:"type:text"`
	CreatedAt    string `json:"createdAt" gorm:"size:32"`
}

func (BidComplianceChecklist) TableName() string { return "bid_compliance_checklists" }
