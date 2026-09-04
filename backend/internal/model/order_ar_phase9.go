package model

// ═══════════════════════════════════════════
// 增量3：阶段9 订单回款闭环（事项#304-335）
// 新表：催收记录/对账单/坏账台账/客户开票信息库
// DDL：sql/schema/11_order_payment.sql
// ═══════════════════════════════════════════

// DunningRecord 催收记录（#326/#327/#520）
type DunningRecord struct {
	ID             string  `json:"id" gorm:"primaryKey;size:64"`
	ContractID     string  `json:"contractId" gorm:"size:64;not null;index"`
	CustomerID     string  `json:"customerId" gorm:"size:64;not null;index"`
	PaymentPlanID  string  `json:"paymentPlanId,omitempty" gorm:"size:64"`
	ArID           string  `json:"arId,omitempty" gorm:"size:64"`
	Stage          string  `json:"stage" gorm:"size:16;not null;index"` // L1/L2/L3/L4
	Method         string  `json:"method,omitempty" gorm:"size:32"`     // phone/email/letter/visit/system
	OverdueAmount  float64 `json:"overdueAmount,omitempty" gorm:"type:decimal(14,2)"`
	OverdueDays    int     `json:"overdueDays,omitempty"`
	ContactPerson  string  `json:"contactPerson,omitempty" gorm:"size:128"`
	Content        string  `json:"content,omitempty" gorm:"type:text"`
	AIScript       string  `json:"aiScript,omitempty" gorm:"type:text"`
	Result         string  `json:"result,omitempty" gorm:"size:32"` // promised/disputed/unreachable/paid/other
	PromisedDate   string  `json:"promisedDate,omitempty" gorm:"size:32"`
	NextStep       string  `json:"nextStep,omitempty" gorm:"type:text"`
	OperatorID     string  `json:"operatorId,omitempty" gorm:"size:64"`
	OperatorName   string  `json:"operatorName,omitempty" gorm:"size:128"`
	CreatedAt      string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string  `json:"updatedAt" gorm:"size:32"`
}

func (DunningRecord) TableName() string { return "dunning_records" }

// ReconciliationStatement 对账单（#333）
type ReconciliationStatement struct {
	ID             string  `json:"id" gorm:"primaryKey;size:64"`
	StatementNo    string  `json:"statementNo" gorm:"size:64;uniqueIndex"`
	CustomerID     string  `json:"customerId" gorm:"size:64;not null;index"`
	ContractID     string  `json:"contractId,omitempty" gorm:"size:64"`
	PeriodStart    string  `json:"periodStart" gorm:"size:32;not null"`
	PeriodEnd      string  `json:"periodEnd" gorm:"size:32;not null"`
	SystemAmount   float64 `json:"systemAmount" gorm:"type:decimal(14,2);not null"`
	CustomerAmount float64 `json:"customerAmount,omitempty" gorm:"type:decimal(14,2)"`
	Difference     float64 `json:"difference,omitempty" gorm:"type:decimal(14,2);default:0"`
	Discrepancies  string  `json:"discrepancies,omitempty" gorm:"column:discrepancies;type:jsonb"`
	Status         string  `json:"status" gorm:"size:32;default:draft;index"` // draft/sent/confirmed/disputed
	CreatedBy      string  `json:"createdBy,omitempty" gorm:"size:64"`
	ConfirmedBy    string  `json:"confirmedBy,omitempty" gorm:"size:64"`
	ConfirmedAt    string  `json:"confirmedAt,omitempty" gorm:"size:32"`
	Remark         string  `json:"remark,omitempty"`
	CreatedAt      string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string  `json:"updatedAt" gorm:"size:32"`
}

func (ReconciliationStatement) TableName() string { return "reconciliation_statements" }

// BadDebt 坏账台账与计提（#328/#334）
type BadDebt struct {
	ID              string  `json:"id" gorm:"primaryKey;size:64"`
	ArID            string  `json:"arId,omitempty" gorm:"size:64"`
	ContractID      string  `json:"contractId" gorm:"size:64;not null"`
	CustomerID      string  `json:"customerId" gorm:"size:64;not null;index"`
	Amount          float64 `json:"amount" gorm:"type:decimal(14,2);not null"`
	Reason          string  `json:"reason,omitempty" gorm:"type:text"`
	Evidence        string  `json:"evidence,omitempty" gorm:"column:evidence;type:jsonb"`
	ProvisionRatio  float64 `json:"provisionRatio,omitempty" gorm:"type:decimal(5,2);default:0"`
	ProvisionAmount float64 `json:"provisionAmount,omitempty" gorm:"type:decimal(14,2);default:0"`
	Status          string  `json:"status" gorm:"size:32;default:draft;index"` // draft/submitted/approved/rejected/written_off
	ApplicantID     string  `json:"applicantId,omitempty" gorm:"size:64"`
	ApproverID      string  `json:"approverId,omitempty" gorm:"size:64"`
	ApprovedAt      string  `json:"approvedAt,omitempty" gorm:"size:32"`
	RecoveryRecords string  `json:"recoveryRecords,omitempty" gorm:"column:recovery_records;type:jsonb"`
	Remark          string  `json:"remark,omitempty"`
	CreatedAt       string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt       string  `json:"updatedAt" gorm:"size:32"`
}

func (BadDebt) TableName() string { return "bad_debts" }

// CustomerInvoiceProfile 客户开票信息库（#313）
type CustomerInvoiceProfile struct {
	ID         string `json:"id" gorm:"primaryKey;size:64"`
	CustomerID string `json:"customerId" gorm:"size:64;not null;index"`
	Title      string `json:"title" gorm:"size:256;not null"`
	TaxNo      string `json:"taxNo,omitempty" gorm:"size:64"`
	Bank       string `json:"bank,omitempty" gorm:"size:256"`
	Account    string `json:"account,omitempty" gorm:"size:64"`
	Address    string `json:"address,omitempty" gorm:"size:512"`
	Phone      string `json:"phone,omitempty" gorm:"size:64"`
	IsDefault  bool   `json:"isDefault" gorm:"default:false"`
	Remark     string `json:"remark,omitempty"`
	CreatedAt  string `json:"createdAt" gorm:"size:32"`
	UpdatedAt  string `json:"updatedAt" gorm:"size:32"`
}

func (CustomerInvoiceProfile) TableName() string { return "customer_invoice_profiles" }

// BadDebtProvision 坏账准备计提（#334，账龄比例法批量计提）
type BadDebtProvision struct {
	ID             string  `json:"id" gorm:"primaryKey;size:64"`
	Period         string  `json:"period" gorm:"size:16;not null;index"` // YYYY-MM
	CustomerID     string  `json:"customerId" gorm:"size:64;not null;index"`
	CustomerName   string  `json:"customerName,omitempty" gorm:"size:256"`
	AgingBucket    string  `json:"agingBucket" gorm:"size:32"` // current/d31_60/d61_90/d91_180/d180_plus
	ProvisionRatio float64 `json:"provisionRatio" gorm:"type:decimal(5,2)"`
	ProvisionAmount float64 `json:"provisionAmount" gorm:"type:decimal(14,2)"`
	TotalArAmount  float64 `json:"totalArAmount" gorm:"type:decimal(14,2)"`
	Status         string  `json:"status" gorm:"size:32;default:draft;index"` // draft/submitted/approved
	ApprovedBy     string  `json:"approvedBy,omitempty" gorm:"size:64"`
	ApprovedAt     string  `json:"approvedAt,omitempty" gorm:"size:32"`
	Remark         string  `json:"remark,omitempty"`
	CreatedAt      string  `json:"createdAt" gorm:"size:32"`
	UpdatedAt      string  `json:"updatedAt" gorm:"size:32"`
}

func (BadDebtProvision) TableName() string { return "bad_debt_provisions" }

// ShippingItem 发货清单明细（#309）
type ShippingItem struct {
	ID          string `json:"id" gorm:"primaryKey;size:64"`
	OrderID     string `json:"orderId" gorm:"size:64;not null;index"`
	ProductName string `json:"productName" gorm:"size:256;not null"`
	Quantity    float64 `json:"quantity" gorm:"type:decimal(10,2);not null"`
	ShippedAt   string `json:"shippedAt,omitempty" gorm:"size:32"`
	DeliveredAt string `json:"deliveredAt,omitempty" gorm:"size:32"`
	Status      string `json:"status" gorm:"size:16;default:pending"` // pending/shipped/delivered
	CreatedAt   string `json:"createdAt" gorm:"size:32"`
}

func (ShippingItem) TableName() string { return "shipping_items" }
