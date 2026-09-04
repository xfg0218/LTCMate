package model

// ProjectSpace 项目空间（A10-02 立项通过后自动开通）
type ProjectSpace struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID     string `json:"projectId" gorm:"size:64;not null;uniqueIndex"`
	SpaceType     string `json:"spaceType" gorm:"size:32;default:standard"`
	ProvisionedAt string `json:"provisionedAt" gorm:"size:32"`
	ConfigJSON    string `json:"config" gorm:"column:config;type:jsonb;default:'{}'"`
	Status        string `json:"status" gorm:"size:32;default:active"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string `json:"updatedAt" gorm:"size:32"`
}

func (ProjectSpace) TableName() string { return "project_spaces" }

// DeliverableTransfer 交付物移交（#400/#401）
type DeliverableTransfer struct {
	ID             string `json:"id" gorm:"primaryKey;size:64"`
	ProjectID      string `json:"projectId" gorm:"size:64;not null;index"`
	Title          string `json:"title" gorm:"size:256;not null"`
	TransferType   string `json:"transferType" gorm:"size:32;default:internal"` // internal/external
	FromParty      string `json:"fromParty,omitempty" gorm:"size:128"`
	ToParty        string `json:"toParty,omitempty" gorm:"size:128"`
	DeliverableIDs string `json:"deliverableIds" gorm:"column:deliverable_ids;type:jsonb;default:'[]'"`
	Status         string `json:"status" gorm:"size:32;default:draft;index"` // draft/submitted/accepted/rejected
	TransferDate   string `json:"transferDate,omitempty" gorm:"size:32"`
	AcceptedAt     string `json:"acceptedAt,omitempty" gorm:"size:32"`
	Remark         string `json:"remark,omitempty" gorm:"type:text"`
	CreatedAt      string `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string `json:"updatedAt" gorm:"size:32"`
}

func (DeliverableTransfer) TableName() string { return "deliverable_transfers" }

// DeliverableTransferItem 移交检查项
type DeliverableTransferItem struct {
	ID            string `json:"id" gorm:"primaryKey;size:64"`
	TransferID    string `json:"transferId" gorm:"size:64;not null;index"`
	DeliverableID string `json:"deliverableId,omitempty" gorm:"size:64"`
	CheckStatus   string `json:"checkStatus" gorm:"size:32;default:unchecked"` // checked/unchecked
	Remark        string `json:"remark,omitempty" gorm:"type:text"`
	CreatedAt     string `json:"createdAt" gorm:"size:32"`
	UpdatedAt     string `json:"updatedAt" gorm:"size:32"`
}

func (DeliverableTransferItem) TableName() string { return "deliverable_transfer_items" }
