package handler

// P3 补齐：全仓库首批 Go 单元测试，覆盖审查报告修复的关键纯逻辑
// （审批自审自批判定、账龄桶口径、报价转移表、审计脱敏、写路径白名单）。

import (
	"strings"
	"testing"

	"ltcmate/internal/model"
)

func TestArAgingBucket(t *testing.T) {
	cases := []struct {
		days int
		want string
	}{
		{0, "current"},
		{-5, "current"},
		{1, "1-30"}, // P2 修复点：调度器原缺 1-30 桶，逾期 1-30 天被错记 current
		{30, "1-30"},
		{31, "31-60"},
		{60, "31-60"},
		{61, "61-90"},
		{90, "61-90"},
		{91, "90+"},
		{400, "90+"},
	}
	for _, c := range cases {
		if got := arAgingBucket(c.days); got != c.want {
			t.Errorf("arAgingBucket(%d) = %q, want %q", c.days, got, c.want)
		}
	}
}

func TestQuotationTransitionAllowed(t *testing.T) {
	allowed := [][2]string{
		{"draft", "pending_approval"},
		{"approved", "sent"},
		{"sent", "feedback"},
		{"sent", "confirmed"},
		{"feedback", "negotiating"},
		{"negotiating", "confirmed"},
		{"confirmed", "contract"},
		{"expired", "draft"},
	}
	for _, c := range allowed {
		if !quotationTransitionAllowed(c[0], c[1]) {
			t.Errorf("报价转移 %s → %s 应允许", c[0], c[1])
		}
	}
	// P1 修复点：封死 draft 直跳 approved（绕过审批）
	blocked := [][2]string{
		{"draft", "approved"},
		{"pending_approval", "approved"}, // 仅审批回写可达，用户端点禁止
		{"draft", "sent"},
		{"approved", "contract"},
		{"contract", "draft"},
		{"confirmed", "sent"},
	}
	for _, c := range blocked {
		if quotationTransitionAllowed(c[0], c[1]) {
			t.Errorf("报价转移 %s → %s 应被拒绝", c[0], c[1])
		}
	}
}

func TestIsSelfApproval(t *testing.T) {
	h := &Handler{}
	appr := &model.Approval{ApplicantID: "user-a"}

	if !h.isSelfApproval(appr, &model.User{ID: "user-a"}) {
		t.Error("申请人本人审批自己的单应判定为自审自批")
	}
	if h.isSelfApproval(appr, &model.User{ID: "user-a", IsAdmin: true}) {
		t.Error("管理员豁免：不应判定为自审自批")
	}
	if h.isSelfApproval(appr, &model.User{ID: "user-b"}) {
		t.Error("他人审批不应判定为自审自批")
	}
	if h.isSelfApproval(&model.Approval{}, &model.User{ID: "user-a"}) {
		t.Error("无申请人的审批不应判定为自审自批")
	}
}

func TestAuditSanitizeBody(t *testing.T) {
	// 敏感字段脱敏
	raw := []byte(`{"username":"admin","password":"admin123","apiKey":"***","name":"x"}`)
	got := auditSanitizeBody(raw)
	if strings.Contains(got, "admin123") || strings.Contains(got, "sk-abc123") {
		t.Errorf("审计快照未脱敏敏感字段: %s", got)
	}
	if !strings.Contains(got, "***") {
		t.Errorf("审计快照应含脱敏占位符: %s", got)
	}
	if !strings.Contains(got, `"username":"admin"`) {
		t.Errorf("审计快照应保留非敏感字段: %s", got)
	}

	// 非 JSON 原样截断
	plain := []byte(strings.Repeat("a", 600))
	if len(auditSanitizeBody(plain)) > 480 {
		t.Error("非 JSON 请求体应截断到 480 字节内")
	}
}

func TestStripProtectedFields(t *testing.T) {
	updates := map[string]interface{}{
		"name": "新名称", "ownerId": "hijack", "owner_id": "hijack2",
		"status": "signed", "stage": "closed_won", "amount": 100,
	}
	removed := stripProtectedFields(updates, "ownerId", "owner", "status", "stage", "amount")
	if len(removed) != 5 {
		t.Errorf("应剔除 5 个受保护字段（含金额），实际 %v", removed)
	}
	if _, ok := updates["name"]; !ok {
		t.Error("业务字段 name 不应被剔除")
	}
	if _, ok := updates["ownerId"]; ok {
		t.Error("ownerId 应被剔除")
	}
	if _, ok := updates["owner_id"]; ok {
		t.Error("owner_id（下划线形态）应被剔除")
	}
	if _, ok := updates["amount"]; ok {
		t.Error("回款金额确认后不可经更新接口篡改")
	}
}

func TestPaymentPlanCanBecomeOverdue(t *testing.T) {
	for _, status := range []string{"pending", "overdue"} {
		if !paymentPlanCanBecomeOverdue(status) {
			t.Errorf("%s 付款计划应可进入或保持逾期", status)
		}
	}
	for _, status := range []string{"invoiced", "paid"} {
		if paymentPlanCanBecomeOverdue(status) {
			t.Errorf("%s 付款计划不可被催收调度器改写为 overdue", status)
		}
	}
}
