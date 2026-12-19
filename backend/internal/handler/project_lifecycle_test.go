package handler

import (
	"testing"

	"ltcmate/internal/model"
)

// TestValidateGateArtifacts 覆盖阶段门放行的产物校验规则（PL2）。
func TestValidateGateArtifacts(t *testing.T) {
	g0Full := map[string]interface{}{
		"contractId":         "ct-1",
		"scopeSummary":       "范围摘要",
		"projectManager":     "u-pm",
		"customerContact":    "客户接口人",
		"acceptanceCriteria": "验收标准",
	}
	g0Missing := map[string]interface{}{
		"contractId":     "ct-1",
		"scopeSummary":   "范围摘要",
		"projectManager": "u-pm",
		// 缺 customerContact / acceptanceCriteria
	}
	g0EmptyString := map[string]interface{}{
		"contractId":         "ct-1",
		"scopeSummary":       "",
		"projectManager":     "u-pm",
		"customerContact":    "客户接口人",
		"acceptanceCriteria": "验收标准",
	}

	tests := []struct {
		name       string
		gateCode   string
		decision   string
		artifacts  map[string]interface{}
		conditions int
		wantErr    bool
	}{
		{"G0 passed 产物齐全", model.StageGateG0, model.StageGateStatusPassed, g0Full, 0, false},
		{"G0 passed 缺产物", model.StageGateG0, model.StageGateStatusPassed, g0Missing, 0, true},
		{"G0 passed 空字符串视为缺", model.StageGateG0, model.StageGateStatusPassed, g0EmptyString, 0, true},
		{"G0 passed 空 artifacts", model.StageGateG0, model.StageGateStatusPassed, nil, 0, true},
		{"G0 failed 无需产物", model.StageGateG0, model.StageGateStatusFailed, nil, 0, false},
		{"G0 conditional_pass 有条件项", model.StageGateG0, model.StageGateStatusConditionalPass, g0Missing, 2, false},
		{"G0 conditional_pass 无条件项", model.StageGateG0, model.StageGateStatusConditionalPass, g0Full, 0, true},
		{"pending 非法决定", model.StageGateG0, model.StageGateStatusPending, g0Full, 0, true},
		{"非法门代码", "G9", model.StageGateStatusPassed, g0Full, 0, true},
		{"非法决定值", model.StageGateG0, "approved", g0Full, 0, true},
		{"G3 passed 缺验收记录", model.StageGateG3, model.StageGateStatusPassed, map[string]interface{}{
			"acceptanceAttachments": []interface{}{"a.pdf"},
			"customerConclusion":    "通过",
			"leftoverItems":         "无",
		}, 0, true},
		{"G3 passed 产物齐全（数组非空）", model.StageGateG3, model.StageGateStatusPassed, map[string]interface{}{
			"acceptanceRecord":      "acc-1",
			"acceptanceAttachments": []interface{}{"a.pdf"},
			"customerConclusion":    "通过",
			"leftoverItems":         "无",
		}, 0, false},
		{"G3 passed 空数组视为缺", model.StageGateG3, model.StageGateStatusPassed, map[string]interface{}{
			"acceptanceRecord":      "acc-1",
			"acceptanceAttachments": []interface{}{},
			"customerConclusion":    "通过",
			"leftoverItems":         "无",
		}, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateGateArtifacts(tt.gateCode, tt.decision, tt.artifacts, tt.conditions)
			if gotErr := err != nil; gotErr != tt.wantErr {
				t.Errorf("validateGateArtifacts(%q, %q) error = %v, want error presence = %t",
					tt.gateCode, tt.decision, err, tt.wantErr)
			}
		})
	}
}

// TestArtifactPresent 覆盖产物值的"非空"判定。
func TestArtifactPresent(t *testing.T) {
	tests := []struct {
		name string
		val  interface{}
		want bool
	}{
		{"nil", nil, false},
		{"空字符串", "", false},
		{"非空字符串", "x", true},
		{"空数组", []interface{}{}, false},
		{"非空数组", []interface{}{1}, true},
		{"空 map", map[string]interface{}{}, false},
		{"非空 map", map[string]interface{}{"k": "v"}, true},
		{"布尔 false 也算已提交", false, true},
		{"数字 0 也算已提交", float64(0), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := artifactPresent(tt.val); got != tt.want {
				t.Errorf("artifactPresent(%#v) = %t, want %t", tt.val, got, tt.want)
			}
		})
	}
}

// TestComputeBillingNodes 覆盖 PL4 开票条件核对的纯计算逻辑：
// 验收按里程碑对齐付款期次，开票/回款按期次归集，BillingReady 仅在
// "验收通过且未全额开票"时为真。
func TestComputeBillingNodes(t *testing.T) {
	plans := []model.ContractPaymentPlan{
		{ID: "cpp-1", InstallmentNo: 1, MilestoneID: "m1", Amount: 100000, Status: "pending"},
		{ID: "cpp-2", InstallmentNo: 2, MilestoneID: "m2", Amount: 50000, Status: "pending"},
		{ID: "cpp-3", InstallmentNo: 3, MilestoneID: "", Amount: 30000, Status: "pending"}, // 无里程碑，无法对齐验收
	}
	acceptances := []model.ProjectAcceptance{
		{ID: "acc-1", MilestoneID: "m1", Status: "passed"},
		{ID: "acc-2", MilestoneID: "m2", Status: "pending"}, // 未通过
	}
	invoices := []model.Invoice{
		{ID: "inv-1", PaymentPlanID: "cpp-1", Amount: 100000, Status: "issued"}, // 期次1已全额开票
		{ID: "inv-2", PaymentPlanID: "cpp-2", Amount: 20000, Status: "issued"},  // 期次2部分开票
	}
	payments := []model.PaymentRecord{
		{ID: "pay-1", PaymentPlanID: "cpp-1", Amount: 100000, Status: "confirmed"},
		{ID: "pay-2", PaymentPlanID: "cpp-1", Amount: 999999, Status: "pending"}, // 非 confirmed 不计
	}

	nodes := computeBillingNodes(plans, acceptances, invoices, payments)
	if len(nodes) != 3 {
		t.Fatalf("computeBillingNodes() returned %d nodes, want 3", len(nodes))
	}
	byPlan := map[string]billingConditionNode{}
	for _, n := range nodes {
		byPlan[n.PaymentPlanID] = n
	}

	// 期次1：验收通过 + 已全额开票 + 已全额回款 → 不再 BillingReady
	n1 := byPlan["cpp-1"]
	if !n1.AcceptancePassed {
		t.Errorf("cpp-1 AcceptancePassed = false, want true")
	}
	if !n1.FullyInvoiced {
		t.Errorf("cpp-1 FullyInvoiced = false, want true (invoiced 100000 >= planned 100000)")
	}
	if n1.BillingReady {
		t.Errorf("cpp-1 BillingReady = true, want false (already fully invoiced)")
	}
	if n1.PaidAmount != 100000 {
		t.Errorf("cpp-1 PaidAmount = %v, want 100000 (pending payment excluded)", n1.PaidAmount)
	}
	if n1.AcceptanceID != "acc-1" {
		t.Errorf("cpp-1 AcceptanceID = %q, want acc-1", n1.AcceptanceID)
	}

	// 期次2：验收未通过 → 即便部分开票也不 BillingReady
	n2 := byPlan["cpp-2"]
	if n2.AcceptancePassed {
		t.Errorf("cpp-2 AcceptancePassed = true, want false (acceptance pending)")
	}
	if n2.BillingReady {
		t.Errorf("cpp-2 BillingReady = true, want false (acceptance not passed)")
	}
	if n2.InvoicedAmount != 20000 {
		t.Errorf("cpp-2 InvoicedAmount = %v, want 20000", n2.InvoicedAmount)
	}

	// 期次3：无里程碑 → 无法对齐验收，不 BillingReady
	n3 := byPlan["cpp-3"]
	if n3.AcceptancePassed || n3.BillingReady {
		t.Errorf("cpp-3 (no milestone) AcceptancePassed=%t BillingReady=%t, want both false",
			n3.AcceptancePassed, n3.BillingReady)
	}
}

// TestComputeBillingNodesReady 验证"验收通过且未开票"时 BillingReady 为真。
func TestComputeBillingNodesReady(t *testing.T) {
	plans := []model.ContractPaymentPlan{
		{ID: "cpp-1", InstallmentNo: 1, MilestoneID: "m1", Amount: 80000, Status: "pending"},
	}
	acceptances := []model.ProjectAcceptance{
		{ID: "acc-1", MilestoneID: "m1", Status: "passed"},
	}
	nodes := computeBillingNodes(plans, acceptances, nil, nil)
	if len(nodes) != 1 {
		t.Fatalf("computeBillingNodes() returned %d nodes, want 1", len(nodes))
	}
	if !nodes[0].BillingReady {
		t.Errorf("BillingReady = false, want true (passed acceptance, no invoice yet)")
	}
	if nodes[0].FullyInvoiced {
		t.Errorf("FullyInvoiced = true, want false")
	}
}

// TestComputeBillingNodesTolerance 验证容差：已开票额比计划额少半分钱以内视为全额。
func TestComputeBillingNodesTolerance(t *testing.T) {
	plans := []model.ContractPaymentPlan{
		{ID: "cpp-1", MilestoneID: "m1", Amount: 1000.00},
	}
	acceptances := []model.ProjectAcceptance{{ID: "acc-1", MilestoneID: "m1", Status: "passed"}}
	invoices := []model.Invoice{{ID: "inv-1", PaymentPlanID: "cpp-1", Amount: 999.998, Status: "issued"}}
	nodes := computeBillingNodes(plans, acceptances, invoices, nil)
	if !nodes[0].FullyInvoiced {
		t.Errorf("FullyInvoiced = false, want true (within 0.005 tolerance)")
	}
	if nodes[0].BillingReady {
		t.Errorf("BillingReady = true, want false (treated as fully invoiced)")
	}
}
