package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/internal/service"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 增量5：阶段11/12 留存闭环（CS-01/02/03 + RENEW-01）
// 工单SLA与投诉专流 / 服务报告 / 改进计划 / 挽留计划 / 续约记录与统计
// 调度器见 retention_scheduler.go
// ═══════════════════════════════════════════

// ── 工单 SLA 与投诉（CS-02 #431-441 #459）──

// GetTicketStats 工单多维统计 + SLA 达成率（#440/#441）
func (h *Handler) GetTicketStats(c *gin.Context) {
	response.OK(c, h.repo.TicketStats())
}

// GetComplaintTickets 投诉专流列表（#459：ticket_type=complaint）
func (h *Handler) GetComplaintTickets(c *gin.Context) {
	status := c.Query("status")
	response.OK(c, h.repo.GetSupportTicketsByType("complaint", status))
}

// RespondSupportTicket 工单首次响应（#432 SLA 计时：记录 first_response_at 并受理）
func (h *Handler) RespondSupportTicket(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	h.mutateSupportTicket(c, func(tx *Handler, ticket *model.SupportTicket) error {
		if !ticketActiveStatuses[ticket.Status] {
			return repository.ErrTicketState
		}
		updates := map[string]interface{}{}
		if ticket.FirstResponseAt == "" {
			updates["first_response_at"] = time.Now().Format(time.RFC3339)
		}
		if ticket.Status == "open" || ticket.Status == "assigned" || ticket.Status == "waiting" || ticket.Status == "reopened" {
			updates["status"] = "in_progress"
		}
		if ticket.AssigneeID == "" {
			updates["assignee_id"] = user.ID
		}
		return tx.repo.UpdateSupportTicketState(ticket, updates, time.Now())
	})
}

var errTicketAccess = errors.New("support ticket access denied")

// 人工动作与调度共用工单行锁；权限也在锁内按最新经办人/上报人检查。
func (h *Handler) mutateSupportTicket(c *gin.Context, fn func(*Handler, *model.SupportTicket) error) {
	scope := h.dataScope(c)
	err := h.repo.WithSupportTicketLock(c.Param("id"), func(tx *repository.Repository, ticket *model.SupportTicket) error {
		if !tx.CheckWriteAccess("support_tickets", ticket.ID, scope) {
			return errTicketAccess
		}
		local := *h
		local.repo = tx
		return fn(&local, ticket)
	})
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		response.NotFound(c, "工单不存在")
	case errors.Is(err, errTicketAccess):
		response.Fail(c, http.StatusForbidden, "无权操作他人工单")
	case errors.Is(err, repository.ErrTicketState):
		response.Fail(c, http.StatusConflict, "当前工单状态不允许此操作")
	case err != nil:
		println("DEBUG mutate ticket err:", err.Error())
		response.Fail(c, http.StatusInternalServerError, "工单更新失败")
	default:
		response.OK(c, nil)
	}
}

// canVerifyTicket #27 客户侧验收：报障人可验证自己的工单，无需内部 ticket:edit 权限；
// 管理员与持 ticket:edit 权限者亦可。行级数据范围仍由 mutateSupportTicket 兜底。
func (h *Handler) canVerifyTicket(user *model.User, ticket *model.SupportTicket) bool {
	if user.IsAdmin || user.ID == ticket.ReporterID {
		return true
	}
	for _, p := range h.cachedUserPerms(user.ID) {
		if p == "ticket:edit" {
			return true
		}
	}
	return false
}

// VerifySupportTicket 客户验证关单（#436：resolved → verified/closed + 满意度）
func (h *Handler) VerifySupportTicket(c *gin.Context) {
	var body struct {
		Result            string `json:"result"`
		SatisfactionScore int    `json:"satisfactionScore"`
		Comment           string `json:"satisfactionComment"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || (body.Result != "pass" && body.Result != "fail") || body.SatisfactionScore < 0 || body.SatisfactionScore > 5 {
		response.Fail(c, http.StatusBadRequest, "请提供 pass/fail 验证结果及有效评分（1-5，可不填）")
		return
	}
	user := c.MustGet("user").(*model.User)
	h.mutateSupportTicket(c, func(tx *Handler, ticket *model.SupportTicket) error {
		if !tx.canVerifyTicket(user, ticket) {
			return errTicketAccess
		}
		if ticket.Status != "resolved" {
			return repository.ErrTicketState
		}
		updates := map[string]interface{}{"status": "reopened"}
		if body.Result == "pass" {
			updates["status"] = "closed"
			updates["verified_at"] = time.Now().Format(time.RFC3339)
			updates["satisfaction_score"] = body.SatisfactionScore
			updates["satisfaction_comment"] = body.Comment
		} else {
			updates["reopen_count"] = ticket.ReopenCount + 1
			if ticket.TicketType == "complaint" {
				// #29 投诉重开自动升级：重开 1 次 → serious，≥2 次 → major（只升级不降级）
				target := "serious"
				if ticket.ReopenCount+1 >= 2 {
					target = "major"
				}
				if lv := maxComplaintLevel(ticket.ComplaintLevel, target); lv != ticket.ComplaintLevel {
					updates["complaint_level"] = lv
				}
			}
		}
		if err := tx.repo.UpdateSupportTicketState(ticket, updates, time.Now()); err != nil {
			return err
		}
		if body.Result == "pass" {
			tx.archiveTicketToKB(ticket) // #30 关单沉淀 KB
		}
		// #29 低分（1-2）关单自动建 3 天内回访计划，确定性 ID 保证幂等
		if body.Result == "pass" && body.SatisfactionScore > 0 && body.SatisfactionScore <= 2 {
			vpID := "vp-lowcsat-" + ticket.ID
			if tx.repo.GetVisitPlan(vpID) == nil {
				owner := tx.ticketAssignee(ticket)
				tx.repo.CreateVisitPlan(model.VisitPlan{
					ID:          vpID,
					CustomerID:  ticket.CustomerID,
					Title:       "低满意度回访：" + ticket.Title,
					PlannedDate: time.Now().AddDate(0, 0, 3).Format("2006-01-02"),
					Type:        "visit",
					Status:      "planned",
					OwnerID:     owner,
					Purpose:     fmt.Sprintf("工单「%s」满意度仅 %d 分：%s", ticket.Title, body.SatisfactionScore, body.Comment),
				})
				tx.notifyUser(owner, "reminder", "P2", "低满意度工单回访："+ticket.Title,
					fmt.Sprintf("工单「%s」客户评分 %d 分，已安排 3 天内回访，请提前准备改进说明", ticket.Title, body.SatisfactionScore),
					"/tickets", ticket.ID, "ticket")
			}
		}
		if ticket.TicketType == "complaint" && ticket.AssigneeID != "" {
			title := "投诉工单验证未通过，已重新打开"
			if body.Result == "pass" {
				title = "投诉工单已验证关单"
			}
			tx.notifyUser(ticket.AssigneeID, "reminder", "P2", title,
				"投诉工单「"+ticket.Title+"」客户验证完成，请确认后续处理与改进项", "/tickets", ticket.ID, "ticket")
		}
		return nil
	})
}

// GetSimilarSupportTickets #30 建单预检：?title= 返回同客户相似的未关闭工单（最多 5 条）
func (h *Handler) GetSimilarSupportTickets(c *gin.Context) {
	title := strings.TrimSpace(c.Query("title"))
	if title == "" {
		response.OK(c, []model.SupportTicket{})
		return
	}
	response.OK(c, h.repo.FindSimilarOpenTickets(c.Param("id"), title, c.Query("excludeId")))
}

// archiveTicketToKB #30 关单沉淀：有解决方案的工单自动生成 KB 草稿并回填关联（确定性 ID 幂等）
func (h *Handler) archiveTicketToKB(ticket *model.SupportTicket) {
	if ticket.Resolution == "" || ticket.RelatedKBID != "" {
		return
	}
	kbID := "kb-ticket-" + ticket.ID
	if _, ok := h.repo.GetKBArticle(kbID); !ok {
		h.repo.CreateKBArticle(model.KnowledgeBaseArticle{
			ID:               kbID,
			Title:            ticket.Title,
			Category:         "troubleshooting",
			Content:          ticket.Resolution,
			RelatedTicketIDs: []string{ticket.ID},
			AuthorID:         ticket.AssigneeID,
			Status:           "draft",
		})
	}
	if err := h.repo.UpdateSupportTicketState(ticket, map[string]interface{}{"related_kb_id": kbID}, time.Now()); err != nil {
		log.Printf("[TicketKB] 回填 related_kb_id 失败 ticket=%s: %v", ticket.ID, err)
	}
}

// ── 服务报告（CS-03 #461-464）──

// GetServiceReports 服务报告列表（?customerId=&reportType=）
func (h *Handler) GetServiceReports(c *gin.Context) {
	response.OK(c, h.repo.GetServiceReports(c.Query("customerId"), c.Query("reportType")))
}

// GetServiceReport 服务报告详情
func (h *Handler) GetServiceReport(c *gin.Context) {
	sr, ok := h.repo.GetServiceReport(c.Param("id"))
	if !ok {
		response.NotFound(c, "服务报告不存在")
		return
	}
	response.OK(c, sr)
}

// CreateServiceReport 手工创建服务报告（字段缺省时自动汇总）
func (h *Handler) CreateServiceReport(c *gin.Context) {
	var sr model.ServiceReport
	if err := c.ShouldBindJSON(&sr); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if sr.CustomerID == "" || sr.ReportType == "" || sr.Period == "" {
		response.Fail(c, http.StatusBadRequest, "customerId/reportType/period 必填")
		return
	}
	user := c.MustGet("user").(*model.User)
	sr.GeneratedBy = user.ID
	if sr.TicketTotal == 0 && sr.TicketResolved == 0 {
		if agg, ok := h.repo.AggregateServiceReport(sr.CustomerID, sr.ReportType, sr.Period); ok {
			sr.TicketTotal = agg.TicketTotal
			sr.TicketResolved = agg.TicketResolved
			sr.SlaCompliancePct = agg.SlaCompliancePct
			sr.IncidentCount = agg.IncidentCount
			sr.AvgSatisfaction = agg.AvgSatisfaction
			if sr.CustomerName == "" {
				sr.CustomerName = agg.CustomerName
			}
			if sr.HealthScore == 0 {
				sr.HealthScore = agg.HealthScore
			}
		}
	}
	h.repo.CreateServiceReport(&sr)
	response.Created(c, sr)
}

// GenerateServiceReport 按客户+周期自动生成服务报告（幂等：同周期不重复）
func (h *Handler) GenerateServiceReport(c *gin.Context) {
	var body struct {
		CustomerID string `json:"customerId"`
		ReportType string `json:"reportType"`
		Period     string `json:"period"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.CustomerID == "" || body.ReportType == "" || body.Period == "" {
		response.Fail(c, http.StatusBadRequest, "customerId/reportType/period 必填")
		return
	}
	if existing, ok := h.repo.GetServiceReportByPeriod(body.CustomerID, body.ReportType, body.Period); ok {
		response.OK(c, existing)
		return
	}
	sr, ok := h.repo.AggregateServiceReport(body.CustomerID, body.ReportType, body.Period)
	if !ok {
		response.Fail(c, http.StatusBadRequest, "周期格式错误")
		return
	}
	user := c.MustGet("user").(*model.User)
	sr.GeneratedBy = user.ID
	sr.OpsSummary = "本报告由系统按周期数据自动汇总生成，请补充运维工作总结后发布。"
	h.repo.CreateServiceReport(&sr)
	response.Created(c, sr)
}

// UpdateServiceReport 更新服务报告（编辑总结/发布）
func (h *Handler) UpdateServiceReport(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if status, ok := updates["status"].(string); ok && status == "published" {
		sr, found := h.repo.GetServiceReport(id)
		if found && sr.PublishedAt == "" {
			updates["published_at"] = time.Now().Format(time.RFC3339)
		}
	}
	if !h.repo.UpdateServiceReport(id, updates) {
		response.NotFound(c, "服务报告不存在")
		return
	}
	response.OK(c, nil)
}

// DeleteServiceReport 删除服务报告
func (h *Handler) DeleteServiceReport(c *gin.Context) {
	if !h.repo.DeleteServiceReport(c.Param("id")) {
		response.NotFound(c, "服务报告不存在")
		return
	}
	response.OK(c, nil)
}

// ── 服务改进计划（#464）──

func (h *Handler) GetServiceImprovementPlans(c *gin.Context) {
	response.OK(c, h.repo.GetServiceImprovementPlans(c.Query("customerId")))
}

func (h *Handler) CreateServiceImprovementPlan(c *gin.Context) {
	var p model.ServiceImprovementPlan
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if p.CustomerID == "" || p.Title == "" {
		response.Fail(c, http.StatusBadRequest, "customerId/title 必填")
		return
	}
	h.repo.CreateServiceImprovementPlan(&p)
	response.Created(c, p)
}

func (h *Handler) UpdateServiceImprovementPlan(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateServiceImprovementPlan(c.Param("id"), updates) {
		response.NotFound(c, "改进计划不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteServiceImprovementPlan(c *gin.Context) {
	if !h.repo.DeleteServiceImprovementPlan(c.Param("id")) {
		response.NotFound(c, "改进计划不存在")
		return
	}
	response.OK(c, nil)
}

// ── 客户挽留计划（CS-01 #458）──

func (h *Handler) GetRetentionPlans(c *gin.Context) {
	response.OK(c, h.repo.GetRetentionPlans(c.Query("customerId")))
}

func (h *Handler) CreateRetentionPlan(c *gin.Context) {
	var p model.RetentionPlan
	if err := c.ShouldBindJSON(&p); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if p.CustomerID == "" || p.PlanName == "" {
		response.Fail(c, http.StatusBadRequest, "customerId/planName 必填")
		return
	}
	h.repo.CreateRetentionPlan(&p)
	response.Created(c, p)
}

func (h *Handler) UpdateRetentionPlan(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateRetentionPlan(c.Param("id"), updates) {
		response.NotFound(c, "挽留计划不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteRetentionPlan(c *gin.Context) {
	if !h.repo.DeleteRetentionPlan(c.Param("id")) {
		response.NotFound(c, "挽留计划不存在")
		return
	}
	response.OK(c, nil)
}

// ── 续约记录 / 统计 / 预警（RENEW-01 #465-472）──

// GetRenewalRecords 续约沟通/谈判/让步记录（#466/#468）
func (h *Handler) GetRenewalRecords(c *gin.Context) {
	response.OK(c, h.repo.GetRenewalRecords(c.Param("id")))
}

// CreateRenewalRecord 新增续约记录
func (h *Handler) CreateRenewalRecord(c *gin.Context) {
	var rec model.RenewalRecord
	if err := c.ShouldBindJSON(&rec); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if rec.RecordType == "" || rec.Content == "" {
		response.Fail(c, http.StatusBadRequest, "recordType/content 必填")
		return
	}
	rec.RenewalID = c.Param("id")
	if _, ok := h.repo.GetRenewalOpportunity(rec.RenewalID); !ok {
		response.NotFound(c, "续约商机不存在")
		return
	}
	user := c.MustGet("user").(*model.User)
	rec.OperatorID = user.ID
	rec.OperatorName = user.Name
	h.repo.CreateRenewalRecord(&rec)
	response.Created(c, rec)
}

// GetRenewalStats 续约数据统计（#472：续约率/状态分布/到期分布）
func (h *Handler) GetRenewalStats(c *gin.Context) {
	response.OK(c, h.repo.RenewalStats())
}

// GetRenewalAlerts 续约预警看板（#465：90 天内到期合同 + 健康度集成）
func (h *Handler) GetRenewalAlerts(c *gin.Context) {
	response.OK(c, h.repo.RenewalAlerts())
}

// ── Sprint10：续约统计增强 ──

// GetRenewalStatsTrend 最近 12 个月续约趋势（按月分组：数量 + 金额 + 赢率）
func (h *Handler) GetRenewalStatsTrend(c *gin.Context) {
	response.OK(c, h.repo.RenewalStatsTrend())
}

// GetRenewalStatsByTier 按客户层级聚合续约统计 + 流失原因分析
func (h *Handler) GetRenewalStatsByTier(c *gin.Context) {
	response.OK(c, h.repo.RenewalStatsByTier())
}

// ── Sprint12 AI Agent2：AI 智能工单分发 ──

// ClassifySupportTicket AI 工单分类（POST /tickets/:id/classify）
func (h *Handler) ClassifySupportTicket(c *gin.Context) {
	id := c.Param("id")
	ticket, ok := h.repo.GetSupportTicket(id)
	if !ok {
		response.NotFound(c, "工单不存在")
		return
	}
	user := c.MustGet("user").(*model.User)
	h.autoClassifyTicket(&ticket, user.ID)
	h.repo.UpdateSupportTicket(id, map[string]interface{}{
		"ticket_type": ticket.TicketType,
		"priority":    ticket.Priority,
		"assignee_id": ticket.AssigneeID,
	})
	response.OK(c, ticket)
}

// autoClassifyTicket AI 自动分类工单（L1规则+L2AI）
func (h *Handler) autoClassifyTicket(ticket *model.SupportTicket, userID string) {
	// L1 规则版分类
	category, priority := ruleBasedTicketClassify(ticket)
	ticket.TicketType = category
	ticket.Priority = priority

	// 查询客户行业用于 AI 上下文
	customerIndustry := ""
	if cust := h.repo.GetCustomer(ticket.CustomerID); cust != nil {
		customerIndustry = cust.Industry
	}

	// L2 AI 增强
	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err == nil {
		userPrompt := fmt.Sprintf("工单标题：%s\n工单内容：%s\n客户行业：%s",
			ticket.Title, ticket.Description, customerIndustry)
		systemPrompt := "你是资深客服工单分类专家，根据工单内容判断类型/优先级/建议处理组。输出格式：类型: 技术/业务/咨询/投诉 | 优先级: P0/P1/P2/P3 | 建议处理组: 组名 | 关键词: 关键词1,关键词2"
		if out, aiErr := aiSvc.Chat("ticket_classify", "工单AI分类", systemPrompt, userPrompt, ticket.ID, "ticket", userID); aiErr == nil && out != "" {
			// 解析 AI 分类结果
			if aiCategory, aiPriority := parseTicketClassification(out); aiCategory != "" {
				ticket.TicketType = aiCategory
				ticket.Priority = aiPriority
			}
		}
	}

	// 尝试技能匹配分配处理人
	if assignee := h.findBestAssignee(ticket.TicketType); assignee != "" {
		ticket.AssigneeID = assignee
	}
}

// ruleBasedTicketClassify 规则版工单分类（L1 降级路径）
func ruleBasedTicketClassify(ticket *model.SupportTicket) (category, priority string) {
	title := strings.ToLower(ticket.Title)
	category = "咨询"
	switch {
	case strings.Contains(title, "故障") || strings.Contains(title, "报错") || strings.Contains(title, "异常") || strings.Contains(title, "崩溃"):
		category = "技术"
	case strings.Contains(title, "投诉") || strings.Contains(title, "不满") || strings.Contains(title, "差评"):
		category = "投诉"
	case strings.Contains(title, "需求") || strings.Contains(title, "功能") || strings.Contains(title, "建议"):
		category = "业务"
	}
	priority = "P2"
	if category == "投诉" {
		priority = "P1"
	}
	if category == "技术" && (strings.Contains(title, "紧急") || strings.Contains(title, "严重")) {
		priority = "P0"
	}
	return
}

// parseTicketClassification 解析 AI 输出的工单分类结果
func parseTicketClassification(aiOutput string) (category, priority string) {
	parts := strings.Split(aiOutput, "|")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		// 统一中文冒号为 ASCII 冒号，防止 SplitN 找不到分隔符导致 panic
		normalized := strings.ReplaceAll(part, "：", ":")
		if strings.HasPrefix(normalized, "类型:") {
			segs := strings.SplitN(normalized, ":", 2)
			if len(segs) < 2 {
				continue
			}
			val := strings.TrimSpace(segs[1])
			if strings.Contains(val, "技术") {
				category = "技术"
			}
			if strings.Contains(val, "投诉") {
				category = "投诉"
			}
			if strings.Contains(val, "业务") {
				category = "业务"
			}
			if strings.Contains(val, "咨询") {
				category = "咨询"
			}
		}
		if strings.HasPrefix(normalized, "优先级:") {
			segs := strings.SplitN(normalized, ":", 2)
			if len(segs) < 2 {
				continue
			}
			val := strings.TrimSpace(segs[1])
			if regexp.MustCompile(`^P[0-3]$`).MatchString(val) {
				priority = val
			} else {
				priority = "P2"
			}
		}
	}
	return
}

// findBestAssignee 按工单类型匹配处理人；技能矩阵已删除（#22），
// 无技能匹配时回退最空闲的可用客服成员，不得永远空转。
func (h *Handler) findBestAssignee(category string) string {
	members := h.repo.GetSupportTeamMembers()
	for _, m := range members {
		if strings.Contains(m.Skills, category) && m.Status == "available" {
			return m.UserID
		}
	}
	bestID, bestCount := "", int(^uint(0)>>1)
	for _, m := range members {
		if m.Status != "available" {
			continue
		}
		if count := h.repo.CountOpenTicketsByAssignee(m.UserID); count < bestCount {
			bestID, bestCount = m.UserID, count
		}
	}
	return bestID
}

// ═══════════════════════════════════════════
// Sprint12 AI Agent3：批次 B — 散落 AI 能力（3 项）
// 流失概率 / CLV 预测 / 案例生成
// ═══════════════════════════════════════════

// AIPredictChurn AI 流失概率预测（POST /customers/:id/ai-churn）
func (h *Handler) AIPredictChurn(c *gin.Context) {
	customerID := c.Param("id")
	customer := h.repo.GetCustomer(customerID)
	if customer == nil {
		response.NotFound(c, "客户不存在")
		return
	}
	user := c.MustGet("user").(*model.User)

	// L1 规则版
	ruleProb := 0
	if customer.HealthScore < 40 {
		ruleProb = 80
	} else if customer.HealthScore < 60 {
		ruleProb = 50
	} else if customer.HealthScore < 80 {
		ruleProb = 20
	}

	// L2 AI 增强
	aiSvc := service.NewAIService(h.repo)
	probability := ruleProb
	factors := "健康分偏低"
	genBy := "rule"
	if _, err := aiSvc.ActiveProvider(); err == nil {
		userPrompt := fmt.Sprintf("客户名称：%s\n健康分：%d\n行业：%s\n流失风险等级：%s\n客户层级：%s\n请预测流失概率。格式：流失概率: XX%% | 关键风险因子: ...",
			customer.Name, customer.HealthScore, customer.Industry, customer.ChurnRisk, customer.Level)
		systemPrompt := "你是客户成功专家，分析客户流失风险。"
		if out, aiErr := aiSvc.Chat("churn_predict", "AI流失预测", systemPrompt, userPrompt, customerID, "customer", user.ID); aiErr == nil && out != "" {
			if parsed := parseChurnPrediction(out); parsed.probability > 0 {
				probability = parsed.probability
				factors = parsed.factors
				genBy = "ai"
			}
		}
	}

	response.OK(c, map[string]interface{}{
		"churnProbability": probability,
		"riskFactors":      factors,
		"healthScore":      customer.HealthScore,
		"generatedBy":      genBy,
	})
}

// AIPredictCLV AI 客户生命周期价值预测（POST /customers/:id/ai-clv）
func (h *Handler) AIPredictCLV(c *gin.Context) {
	customerID := c.Param("id")
	customer := h.repo.GetCustomer(customerID)
	if customer == nil {
		response.NotFound(c, "客户不存在")
		return
	}
	user := c.MustGet("user").(*model.User)

	// L1 规则版：基于已有 CLV 值
	ruleCLV := customer.CLVValue
	if ruleCLV <= 0 {
		ruleCLV = float64(customer.HealthScore) * 100 // 简易估算
	}

	// L2 AI
	aiSvc := service.NewAIService(h.repo)
	clv := ruleCLV
	genBy := "rule"
	if _, err := aiSvc.ActiveProvider(); err == nil {
		userPrompt := fmt.Sprintf("客户：%s\n行业：%s\n客户层级：%s\n健康分：%d\n当前CLV：%.2f\n流失风险：%s\n请预测客户生命周期价值。格式：预测CLV: XX万元 | 置信区间: XX-XX万元",
			customer.Name, customer.Industry, customer.Level, customer.HealthScore, customer.CLVValue, customer.ChurnRisk)
		systemPrompt := "你是客户价值分析专家。"
		if out, aiErr := aiSvc.Chat("clv_predict", "AI CLV预测", systemPrompt, userPrompt, customerID, "customer", user.ID); aiErr == nil && out != "" {
			if parsed := parseCLVPrediction(out); parsed.clv > 0 {
				clv = parsed.clv
				genBy = "ai"
			}
		}
	}

	response.OK(c, map[string]interface{}{
		"predictedCLV": clv,
		"generatedBy":  genBy,
	})
}

// AIGenerateCase AI 生成客户成功案例（POST /cases/ai-generate）
func (h *Handler) AIGenerateCase(c *gin.Context) {
	var req struct {
		CustomerID string `json:"customerId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "请提供客户ID")
		return
	}
	user := c.MustGet("user").(*model.User)

	customer := h.repo.GetCustomer(req.CustomerID)
	if customer == nil {
		response.NotFound(c, "客户不存在")
		return
	}

	// L1 规则版
	ruleCase := fmt.Sprintf("%s公司（%s行业）与我司合作，健康分%d分。通过我们的解决方案，客户实现了业务目标。",
		customer.Name, customer.Industry, customer.HealthScore)

	// L2 AI
	aiSvc := service.NewAIService(h.repo)
	caseContent := ruleCase
	if _, err := aiSvc.ActiveProvider(); err == nil {
		userPrompt := fmt.Sprintf("客户名称：%s\n行业：%s\n客户层级：%s\n健康分：%d\n请生成一篇500字左右的客户成功案例。",
			customer.Name, customer.Industry, customer.Level, customer.HealthScore)
		systemPrompt := "你是资深品牌文案专家，擅长撰写B2B客户成功案例。"
		if out, aiErr := aiSvc.Chat("case_gen", "AI案例生成", systemPrompt, userPrompt, req.CustomerID, "customer", user.ID); aiErr == nil && out != "" {
			caseContent = out
		}
	}

	response.OK(c, map[string]interface{}{
		"caseContent": caseContent,
		"customerId":  req.CustomerID,
		"generatedBy": "ai",
	})
}
