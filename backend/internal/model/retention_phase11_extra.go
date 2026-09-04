package model

// ═══════════════════════════════════════════
// 增量6：阶段11 售后客户成功剩余事项
// 项目交接（A11-01 #415-422）/ 应急预案
// ═══════════════════════════════════════════

// OpsHandover 项目→运维交接单（A11-01）
type OpsHandover struct {
	ID              string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID       string `json:"projectId" gorm:"size:64;not null;index"`
	CustomerID      string `json:"customerId" gorm:"size:64;not null;index"`
	ContractID      string `json:"contractId,omitempty" gorm:"size:64"`
	Title           string `json:"title" gorm:"size:256;not null"`
	Status          string `json:"status" gorm:"size:32;default:draft;index"` // draft/submitted/accepted
	HandoverManager string `json:"handoverManager,omitempty" gorm:"size:64"`
	OpsManager      string `json:"opsManager,omitempty" gorm:"size:64"`
	HandoverDate    string `json:"handoverDate,omitempty" gorm:"size:32"`
	AcceptedAt      string `json:"acceptedAt,omitempty" gorm:"size:32"`
	Remark          string `json:"remark,omitempty" gorm:"type:text"`
	CreatedAt       string `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string `json:"updatedAt" gorm:"size:32"`
}

func (OpsHandover) TableName() string { return "ops_handovers" }

// OpsHandoverItem 交接检查项（文档/配置/权限/凭证/培训/监控）
type OpsHandoverItem struct {
	ID          string `json:"id" gorm:"primaryKey;size:64"`
	HandoverID  string `json:"handoverId" gorm:"size:64;not null;index"`
	Category    string `json:"category" gorm:"size:32"` // document/config/access/credential/training/monitoring
	Item        string `json:"item" gorm:"size:512;not null"`
	CheckStatus string `json:"checkStatus" gorm:"size:16;default:unchecked"` // checked/unchecked
	Remark      string `json:"remark,omitempty" gorm:"type:text"`
	CreatedAt   string `json:"createdAt" gorm:"size:32"`
}

func (OpsHandoverItem) TableName() string { return "ops_handover_items" }

// OpsEmergencyPlan 运维应急预案
type OpsEmergencyPlan struct {
	ID                string `json:"id" gorm:"primaryKey;size:64"`
	CustomerID        string `json:"customerId" gorm:"size:64;not null;index"`
	ProjectID         string `json:"projectId,omitempty" gorm:"size:64"`
	Scenario          string `json:"scenario" gorm:"size:256;not null"`
	ContactPerson     string `json:"contactPerson,omitempty" gorm:"size:128"`
	Phone             string `json:"phone,omitempty" gorm:"size:32"`
	StepsJSON         string `json:"steps,omitempty" gorm:"column:steps_json;type:jsonb"`
	EstimatedDuration string `json:"estimatedDuration,omitempty" gorm:"size:64"`
	CreatedAt         string `json:"createdAt" gorm:"size:32"`
	UpdatedAt         string `json:"updatedAt" gorm:"size:32"`
}

func (OpsEmergencyPlan) TableName() string { return "ops_emergency_plans" }
