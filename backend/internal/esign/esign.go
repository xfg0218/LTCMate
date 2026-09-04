// Package esign 电子签服务抽象层（Sprint3 L3，#289/#544）。
// Provider 接口屏蔽具体签章厂商（e签宝/法大大等），当前提供 MockProvider
// 模拟实现；通过环境变量 ESIGN_PROVIDER 选择实现（默认 mock）。
package esign

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// SignParty 签署参与方
type SignParty struct {
	Name   string `json:"name"`            // 企业/个人名称
	IDCard string `json:"idCard,omitempty"` // 证件号（企业为统一信用代码）
	Role   string `json:"role,omitempty"`   // party_a 甲方 / party_b 乙方 / witness 见证
}

// Flow 签署流程状态
type Flow struct {
	FlowID      string      `json:"flowId"`
	SignURL     string      `json:"signUrl,omitempty"`     // 签署链接（参与方点击签署）
	SignedURL   string      `json:"signedUrl,omitempty"`   // 完成后的签署文件 URL
	Status      string      `json:"status"`                // signing 签署中 / signed 已签署 / revoked 已撤销 / expired 已过期
	Parties     []SignParty `json:"parties,omitempty"`     // 签署参与方
	ExpireAt    string      `json:"expireAt,omitempty"`    // 流程过期时间
	CompletedAt string      `json:"completedAt,omitempty"` // 完成时间
}

// Provider 电子签服务商抽象：发起签署流程 / 完成签署 / 查询状态 / 撤销流程。
// 真实对接时实现该接口并在 NewProvider 中按 ESIGN_PROVIDER 注册。
type Provider interface {
	Name() string
	StartFlow(contractID, contractName string, parties []SignParty) (*Flow, error)
	CompleteFlow(flowID string) (*Flow, error)
	CheckFlowStatus(flowID string) (*Flow, error)
	RevokeFlow(flowID string) error
}

// NewProvider 按环境变量选择实现；未知值回退 mock 并告警。
func NewProvider() Provider {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("ESIGN_PROVIDER"))) {
	case "", "mock":
		return newMockProvider()
	default:
		fmt.Printf("[ESIGN] 未实现的供应商 %q，回退 mock\n", os.Getenv("ESIGN_PROVIDER"))
		return newMockProvider()
	}
}

// MockProvider 模拟电子签：本地生成流程号与签署文件 URL，无外部依赖。
// 使用内存 map 跟踪流程状态，支持异步签署进度模拟。
type MockProvider struct {
	mu     sync.RWMutex
	flows  map[string]*mockFlow
}

type mockFlow struct {
	flow       Flow
	createdAt  time.Time
	revokeTime time.Time
}

func newMockProvider() *MockProvider {
	return &MockProvider{flows: make(map[string]*mockFlow)}
}

func (m *MockProvider) Name() string { return "mock" }

func (m *MockProvider) StartFlow(contractID, contractName string, parties []SignParty) (*Flow, error) {
	if contractID == "" {
		return nil, fmt.Errorf("contractID 不能为空")
	}
	flowID := fmt.Sprintf("esign-%d", time.Now().UnixNano())
	expireAt := time.Now().Add(72 * time.Hour)
	flow := Flow{
		FlowID:   flowID,
		SignURL:  fmt.Sprintf("https://esign.mock/sign/%s", flowID),
		Status:   "signing",
		Parties:  parties,
		ExpireAt: expireAt.Format(time.RFC3339),
	}
	m.mu.Lock()
	m.flows[flowID] = &mockFlow{flow: flow, createdAt: time.Now()}
	m.mu.Unlock()
	return &flow, nil
}

func (m *MockProvider) CompleteFlow(flowID string) (*Flow, error) {
	if flowID == "" {
		return nil, fmt.Errorf("flowID 不能为空")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	mf, ok := m.flows[flowID]
	if !ok {
		return &Flow{
			FlowID:      flowID,
			SignedURL:   fmt.Sprintf("/files/esign/%s/signed.pdf", flowID),
			Status:      "signed",
			CompletedAt: time.Now().Format(time.RFC3339),
		}, nil
	}
	if mf.flow.Status == "revoked" {
		return nil, fmt.Errorf("流程已撤销，无法完成签署")
	}
	mf.flow.Status = "signed"
	mf.flow.SignedURL = fmt.Sprintf("/files/esign/%s/signed.pdf", flowID)
	mf.flow.CompletedAt = time.Now().Format(time.RFC3339)
	return &mf.flow, nil
}

func (m *MockProvider) CheckFlowStatus(flowID string) (*Flow, error) {
	if flowID == "" {
		return nil, fmt.Errorf("flowID 不能为空")
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	mf, ok := m.flows[flowID]
	if !ok {
		return &Flow{FlowID: flowID, Status: "unknown"}, nil
	}
	if mf.flow.Status == "revoked" {
		return &mf.flow, nil
	}
	elapsed := time.Since(mf.createdAt)
	if elapsed > 72*time.Hour {
		mf.flow.Status = "expired"
		return &mf.flow, nil
	}
	if elapsed > 30*time.Second {
		mf.flow.Status = "signed"
	}
	return &mf.flow, nil
}

func (m *MockProvider) RevokeFlow(flowID string) error {
	if flowID == "" {
		return fmt.Errorf("flowID 不能为空")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	mf, ok := m.flows[flowID]
	if !ok {
		return fmt.Errorf("流程 %s 不存在", flowID)
	}
	if mf.flow.Status == "signed" {
		return fmt.Errorf("流程已完成签署，无法撤销")
	}
	mf.flow.Status = "revoked"
	mf.revokeTime = time.Now()
	return nil
}
