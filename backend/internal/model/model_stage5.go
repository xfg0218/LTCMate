package model

// ───────────────────────────────────────────
// 阶段五售前支持补强（2026-08-09 新增）
// ───────────────────────────────────────────

// SurveyQuestion 问卷题目条目（#125）
type SurveyQuestion struct {
	ID       string   `json:"id"`
	QType    string   `json:"qType"` // single/multiple/text/rating
	Title    string   `json:"title"`
	Options  []string `json:"options,omitempty"`
	Required bool     `json:"required"`
	Sort     int      `json:"sort"`
}

// Survey 调研问卷（#125 问卷设计器，多渠道分发）
type Survey struct {
	ID            string           `json:"id" gorm:"primaryKey;size:64"`
	OpportunityID string           `json:"opportunityId" gorm:"size:64;not null;index"`
	CustomerID    string           `json:"customerId,omitempty" gorm:"size:64"`
	Title         string           `json:"title" gorm:"size:256;not null"`
	Description   string           `json:"description,omitempty" gorm:"type:text"`
	Questions     []SurveyQuestion `json:"questions" gorm:"-"`
	QuestionsJSON string           `json:"-" gorm:"column:questions;type:jsonb;default:'[]'"`
	Channels      []string         `json:"channels" gorm:"-"` // link/email/sms/wechat
	ChannelsJSON  string           `json:"-" gorm:"column:channels;type:jsonb;default:'[]'"`
	Status        string           `json:"status" gorm:"size:16;default:draft"` // draft/published/closed
	PublishedAt   string           `json:"publishedAt,omitempty" gorm:"size:32"`
	Deadline      string           `json:"deadline,omitempty" gorm:"size:32"`
	ResponseCount int              `json:"responseCount" gorm:"default:0"`
	CreatedBy     string           `json:"createdBy,omitempty" gorm:"size:128"`
	CreatedAt     string           `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string           `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (Survey) TableName() string { return "surveys" }

// SurveyResponse 问卷回收答卷（#125）
type SurveyResponse struct {
	ID          string            `json:"id" gorm:"primaryKey;size:64"`
	SurveyID    string            `json:"surveyId" gorm:"size:64;not null;index"`
	Respondent  string            `json:"respondent,omitempty" gorm:"size:128"`
	Channel     string            `json:"channel,omitempty" gorm:"size:16"`
	Answers     map[string]string `json:"answers" gorm:"-"` // questionId -> answer
	AnswersJSON string            `json:"-" gorm:"column:answers;type:jsonb;default:'{}'"`
	SubmittedAt string            `json:"submittedAt,omitempty" gorm:"size:32"`
}

func (SurveyResponse) TableName() string { return "survey_responses" }

// SignRecord 电子签署记录（#129 需求基线电子签确认，签署渠道为模拟）
type SignRecord struct {
	ID           string `json:"id" gorm:"primaryKey;size:64"`
	ResourceType string `json:"resourceType" gorm:"size:32;not null;index"` // requirement_baseline
	ResourceID   string `json:"resourceId" gorm:"size:64;not null;index"`   // opportunityId
	DocTitle     string `json:"docTitle" gorm:"size:256"`
	SignerName   string `json:"signerName,omitempty" gorm:"size:128"` // 客户方签署人
	SignerSide   string `json:"signerSide,omitempty" gorm:"size:32"`  // customer/internal
	Status       string `json:"status" gorm:"size:16;default:pending"` // pending/signed/revoked
	SignHash     string `json:"signHash,omitempty" gorm:"size:64"`    // 模拟签署指纹
	SignedAt     string `json:"signedAt,omitempty" gorm:"size:32"`
	RequestedBy  string `json:"requestedBy,omitempty" gorm:"size:128"`
	CreatedAt    string `json:"createdAt" gorm:"size:32"`
	UpdatedAt    string `json:"updatedAt,omitempty" gorm:"size:32"`
}

func (SignRecord) TableName() string { return "sign_records" }
