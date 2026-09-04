package model

import "time"

// ═══════════════════════════════════════════
// 阶段 6 报价方案补强模型（#192 阅读跟踪 / #203 ROI 计算器）
// DDL：sql/schema/08_quotation.sql
// ═══════════════════════════════════════════

// QuotationReadEvent 报价单客户阅读跟踪事件（#192）
type QuotationReadEvent struct {
	ID           string    `json:"id" gorm:"primaryKey;size:64"`
	QuotationID  string    `json:"quotationId" gorm:"size:64;not null;index"`
	EventType    string    `json:"eventType" gorm:"size:16;default:opened"` // sent / opened / viewed
	CustomerName string    `json:"customerName,omitempty" gorm:"size:256"`
	Channel      string    `json:"channel,omitempty" gorm:"size:32"` // email / link / wechat / print
	Detail       string    `json:"detail,omitempty" gorm:"type:text"`
	IP           string    `json:"ip,omitempty" gorm:"size:64"`
	Device       string    `json:"device,omitempty" gorm:"size:256"`
	CreatedAt    time.Time `json:"createdAt" gorm:"autoCreateTime"`
}

func (QuotationReadEvent) TableName() string { return "quotation_read_events" }

// QuotationROICalc 报价 ROI 测算（客户视角回报，#203）
// inputs/outputs 为 JSON 串，字段含义见 handler_stage6.go calcQuotationROI
type QuotationROICalc struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	QuotationID string    `json:"quotationId" gorm:"size:64;not null;uniqueIndex"`
	Inputs      string    `json:"inputs" gorm:"type:jsonb;default:'{}'"`
	Outputs     string    `json:"outputs" gorm:"type:jsonb;default:'{}'"`
	CreatedBy   string    `json:"createdBy,omitempty" gorm:"size:128"`
	CreatedAt   time.Time `json:"createdAt" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updatedAt" gorm:"autoUpdateTime"`
}

func (QuotationROICalc) TableName() string { return "quotation_roi_calcs" }
