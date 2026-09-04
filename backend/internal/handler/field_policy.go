package handler

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/crypto"
	"ltcmate/internal/model"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 字段权限（Layer 3 字段权限与脱敏，设计文档 §4.4，增量3）
//
// 响应层拦截：各列表/详情 handler 在写出响应前调用 mask* 辅助函数，
// 按 field_policies 策略（VISIBLE/MASKED/HIDDEN）对敏感字段脱敏或隐藏；
// 明文查看走独立接口并记录敏感访问审计（设计文档 §六）。
// ═══════════════════════════════════════════

// fieldPolicies 返回当前用户在指定模块的字段策略（nil = admin，全部明文）
func (h *Handler) fieldPolicies(c *gin.Context, module string) map[string]string {
	userVal, exists := c.Get("user")
	if !exists {
		return map[string]string{}
	}
	user := userVal.(*model.User)
	return h.repo.GetUserFieldPolicies(user.ID, module)
}

// maskFieldValue 按脱敏规则处理字符串值（设计文档 §4.4 脱敏规则）
func maskFieldValue(rule, v string) string {
	if v == "" {
		return ""
	}
	switch rule {
	case "phone": // 138****1234
		rs := []rune(v)
		if len(rs) >= 7 {
			return string(rs[:3]) + "****" + string(rs[len(rs)-4:])
		}
		if len(rs) > 3 {
			return string(rs[:1]) + "****" + string(rs[len(rs)-2:])
		}
		return "***"
	case "email": // x**@example.com
		at := strings.Index(v, "@")
		if at <= 0 {
			return "***"
		}
		return string([]rune(v[:at])[:1]) + "**" + v[at:]
	case "amount": // ¥***.**
		return "¥***.**"
	case "bank_card": // 6222 **** **** 1234
		rs := []rune(v)
		if len(rs) > 8 {
			return string(rs[:4]) + " **** **** " + string(rs[len(rs)-4:])
		}
		return "****"
	default: // text
		return "***"
	}
}

// applyFieldPolicy 按策略处理字符串字段：VISIBLE/未配置=原值，MASKED=脱敏，HIDDEN=置空
func applyFieldPolicy(policy, rule, v string) string {
	switch policy {
	case model.FieldPolicyHidden:
		return ""
	case model.FieldPolicyMasked:
		return maskFieldValue(rule, v)
	default: // VISIBLE 或未配置
		return v
	}
}

// applyAmountPolicy 按策略处理数值金额字段（预置矩阵对金额类字段仅 VISIBLE/HIDDEN；
// MASKED 时数值无法表达 ¥***.**，与 HIDDEN 一致置零）
func applyAmountPolicy(policy string, v float64) float64 {
	if policy == model.FieldPolicyVisible || policy == "" {
		return v
	}
	return 0
}

// ── customer：phone（客户主电话+联系人电话）/ email（联系人邮箱）──

func (h *Handler) maskCustomer(c *gin.Context, cust *model.Customer) {
	if cust == nil {
		return
	}
	policies := h.fieldPolicies(c, "customer")
	if policies == nil {
		return
	}
	// 先解密敏感字段
	cust.Phone = crypto.Decrypt(cust.Phone)
	for i := range cust.Contacts {
		cust.Contacts[i].Phone = crypto.Decrypt(cust.Contacts[i].Phone)
		cust.Contacts[i].Email = crypto.Decrypt(cust.Contacts[i].Email)
	}
	phoneRule := h.repo.GetFieldMaskRule("customer", "phone")
	emailRule := h.repo.GetFieldMaskRule("customer", "email")
	cust.Phone = applyFieldPolicy(policies["phone"], phoneRule, cust.Phone)
	for i := range cust.Contacts {
		cust.Contacts[i].Phone = applyFieldPolicy(policies["phone"], phoneRule, cust.Contacts[i].Phone)
		cust.Contacts[i].Email = applyFieldPolicy(policies["email"], emailRule, cust.Contacts[i].Email)
	}
}

func (h *Handler) maskCustomers(c *gin.Context, customers []model.Customer) {
	for i := range customers {
		h.maskCustomer(c, &customers[i])
	}
}

// ── contract：penalty_terms（合同条款文本 Terms）──

func (h *Handler) maskContract(c *gin.Context, contract *model.Contract) {
	if contract == nil {
		return
	}
	policies := h.fieldPolicies(c, "contract")
	if policies == nil {
		return
	}
	// 先解密敏感字段
	contract.Terms = crypto.Decrypt(contract.Terms)
	rule := h.repo.GetFieldMaskRule("contract", "penalty_terms")
	contract.Terms = applyFieldPolicy(policies["penalty_terms"], rule, contract.Terms)
}

func (h *Handler) maskContracts(c *gin.Context, contracts []model.Contract) {
	for i := range contracts {
		h.maskContract(c, &contracts[i])
	}
}

// ── quotation：cost（成本估算各成本项）/ margin（利润率）──

func (h *Handler) maskCostEstimation(c *gin.Context, cost *model.CostEstimation) {
	if cost == nil {
		return
	}
	policies := h.fieldPolicies(c, "quotation")
	if policies == nil {
		return
	}
	cost.LaborCost = applyAmountPolicy(policies["cost"], cost.LaborCost)
	cost.HardwareCost = applyAmountPolicy(policies["cost"], cost.HardwareCost)
	cost.SoftwareCost = applyAmountPolicy(policies["cost"], cost.SoftwareCost)
	cost.Outsourcing = applyAmountPolicy(policies["cost"], cost.Outsourcing)
	cost.TravelCost = applyAmountPolicy(policies["cost"], cost.TravelCost)
	cost.ManagementCost = applyAmountPolicy(policies["cost"], cost.ManagementCost)
	cost.RiskReserve = applyAmountPolicy(policies["cost"], cost.RiskReserve)
	cost.TotalCost = applyAmountPolicy(policies["cost"], cost.TotalCost)
	cost.ProfitRate = applyAmountPolicy(policies["margin"], cost.ProfitRate)
}

func (h *Handler) maskCostEstimations(c *gin.Context, costs []model.CostEstimation) {
	for i := range costs {
		h.maskCostEstimation(c, &costs[i])
	}
}

// ── payment：bank_account（回款记录收款账号）──

func (h *Handler) maskPaymentRecord(c *gin.Context, p *model.PaymentRecord) {
	if p == nil {
		return
	}
	policies := h.fieldPolicies(c, "payment")
	if policies == nil {
		return
	}
	// 先解密敏感字段
	p.BankAccount = crypto.Decrypt(p.BankAccount)
	rule := h.repo.GetFieldMaskRule("payment", "bank_account")
	p.BankAccount = applyFieldPolicy(policies["bank_account"], rule, p.BankAccount)
}

func (h *Handler) maskPaymentRecords(c *gin.Context, records []model.PaymentRecord) {
	for i := range records {
		h.maskPaymentRecord(c, &records[i])
	}
}

// ── 敏感字段明文查看（记录敏感访问审计，设计文档 §六）──

// RevealCustomerSensitive 明文查看客户敏感字段：仅策略为 VISIBLE 的字段可放行，
// 每次放行记录 action=sensitive_view 审计。fields 缺省为 phone,email。
func (h *Handler) RevealCustomerSensitive(c *gin.Context) {
	cust := h.repo.GetCustomerOwnedBy(c.Param("id"), h.dataScope(c))
	if cust == nil {
		response.NotFound(c, "customer not found")
		return
	}
	user := c.MustGet("user").(*model.User)
	policies := h.repo.GetUserFieldPolicies(user.ID, "customer") // nil = admin 全明文
	revealed := []string{}
	result := gin.H{}
	for _, f := range strings.Split(c.DefaultQuery("fields", "phone,email"), ",") {
		f = strings.TrimSpace(f)
		switch f {
		case "phone":
			if policies != nil && policies["phone"] != model.FieldPolicyVisible {
				response.Fail(c, http.StatusForbidden, "无权明文查看该字段")
				return
			}
			contactPhones := []gin.H{}
			for _, ct := range cust.Contacts {
				if ct.Phone != "" {
					contactPhones = append(contactPhones, gin.H{"id": ct.ID, "name": ct.Name, "phone": ct.Phone})
				}
			}
			result["phone"] = cust.Phone
			result["contactPhones"] = contactPhones
			revealed = append(revealed, "phone")
		case "email":
			if policies != nil && policies["email"] != model.FieldPolicyVisible {
				response.Fail(c, http.StatusForbidden, "无权明文查看该字段")
				return
			}
			contactEmails := []gin.H{}
			for _, ct := range cust.Contacts {
				if ct.Email != "" {
					contactEmails = append(contactEmails, gin.H{"id": ct.ID, "name": ct.Name, "email": ct.Email})
				}
			}
			result["contactEmails"] = contactEmails
			revealed = append(revealed, "email")
		default:
			response.Fail(c, http.StatusBadRequest, "不支持的字段: "+f)
			return
		}
	}
	h.repo.CreateAuditLog(&model.AuditLog{
		UserID:     user.ID,
		Username:   user.Username,
		Action:     "sensitive_view",
		Method:     "GET",
		Path:       c.Request.URL.Path,
		Resource:   "customers",
		ResourceID: cust.ID,
		IP:         c.ClientIP(),
		Status:     http.StatusOK,
		Detail:     "fields=" + strings.Join(revealed, ","),
		CreatedAt:  time.Now(),
	})
	response.OK(c, result)
}

// ── 导出控制 + 水印 + 导出审计（设计文档 §六）──

// ExportAuditLogs 导出审计日志 CSV：
//   - 导出控制：路由位于 admin 组（与审计日志查看同级）
//   - 水印：文件首行注释携带水印 ID（用户+时间戳），可追溯导出人
//   - 导出审计：记录 action=export，detail 含行数与水印 ID
func (h *Handler) ExportAuditLogs(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	filters := map[string]string{
		"userId":    c.Query("userId"),
		"action":    c.Query("action"),
		"method":    c.Query("method"),
		"path":      c.Query("path"),
		"resource":  c.Query("resource"),
		"startTime": c.Query("startTime"),
		"endTime":   c.Query("endTime"),
	}
	logs, _ := h.repo.GetAuditLogs(5000, 0, filters, c.Query("status"))

	watermarkID := fmt.Sprintf("wm-%s-%d", user.ID, time.Now().UnixNano())
	esc := func(s string) string {
		if strings.ContainsAny(s, ",\"\n") {
			return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
		}
		return s
	}
	var sb strings.Builder
	sb.WriteString("\ufeff") // BOM：Excel 中文兼容
	sb.WriteString(fmt.Sprintf("# WATERMARK id=%s user=%s ip=%s time=%s\n",
		watermarkID, user.Username, c.ClientIP(), time.Now().Format(time.RFC3339)))
	sb.WriteString("id,createdAt,username,action,method,path,resource,resourceId,ip,status,detail\n")
	for _, l := range logs {
		sb.WriteString(strings.Join([]string{
			fmt.Sprint(l.ID),
			esc(l.CreatedAt.Format(time.RFC3339)),
			esc(l.Username),
			esc(l.Action),
			esc(l.Method),
			esc(l.Path),
			esc(l.Resource),
			esc(l.ResourceID),
			esc(l.IP),
			fmt.Sprintf("%d", l.Status),
			esc(l.Detail),
		}, ",") + "\n")
	}

	h.repo.CreateAuditLog(&model.AuditLog{
		UserID:    user.ID,
		Username:  user.Username,
		Action:    "export",
		Method:    "GET",
		Path:      c.Request.URL.Path,
		Resource:  "audit_logs",
		IP:        c.ClientIP(),
		Status:    http.StatusOK,
		Detail:    fmt.Sprintf("rows=%d;watermark=%s", len(logs), watermarkID),
		CreatedAt: time.Now(),
	})

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=audit-logs-%s.csv", time.Now().Format("20060102")))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", []byte(sb.String()))
}
