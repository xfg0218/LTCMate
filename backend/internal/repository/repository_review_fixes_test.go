package repository

// P3 补齐：合同手工推进显式转移表单元测试（审查报告 P1 修复点）

import "testing"

func TestContractManualTransitions(t *testing.T) {
	// 合同手工推进仅 approved→sealing→signed→completed；
	// draft/pending 无手工推进项（须走提审/审批流），终态无出边
	if len(contractManualTransitions["draft"]) != 0 {
		t.Error("draft 不应有手工推进项")
	}
	if len(contractManualTransitions["pending"]) != 0 {
		t.Error("pending 不应有手工推进项")
	}
	next := contractManualTransitions["approved"]
	if len(next) != 1 || next[0] != "sealing" {
		t.Errorf("approved 手工推进应为 [sealing]，实际 %v", next)
	}
	if got := contractManualTransitions["sealing"]; len(got) != 1 || got[0] != "signed" {
		t.Errorf("sealing 手工推进应为 [signed]，实际 %v", got)
	}
	if got := contractManualTransitions["signed"]; len(got) != 1 || got[0] != "completed" {
		t.Errorf("signed 手工推进应为 [completed]，实际 %v", got)
	}
	if len(contractManualTransitions["completed"]) != 0 || len(contractManualTransitions["terminated"]) != 0 {
		t.Error("终态（completed/terminated）不应有出边")
	}
}
