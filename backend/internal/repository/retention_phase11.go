package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 增量5：阶段11/12 留存闭环
// 工单SLA / 服务报告 / 改进计划 / 挽留计划 / 续约记录 / 续约统计
// ═══════════════════════════════════════════

// ── 工单 SLA 支持 ──

var ErrTicketState = errors.New("invalid support ticket state")

// ParseTicketTime 对无时区历史时间使用本地业务时区；兼容 PostgreSQL TIMESTAMPTZ 回读。
func ParseTicketTime(value string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05.999999999Z07:00", "2006-01-02 15:04:05.999999999-07", "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, strings.TrimSpace(value), time.Local); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid ticket time %q", value)
}

// WithSupportTicketLock 所有人工状态动作与调度读取相同的最新行，避免旧快照覆盖 waiting。
func (r *Repository) WithSupportTicketLock(id string, fn func(*Repository, *model.SupportTicket) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var ticket model.SupportTicket
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&ticket, "id = ?", id).Error; err != nil {
			return err
		}
		if ticket.Status == "waiting" && ticket.SlaPausedAt == nil {
			// 旧数据没有可证明的等待起点，仅从首次锁内处理时计时。
			now := time.Now().UTC().Truncate(time.Second)
			if err := tx.Model(&ticket).Update("sla_paused_at", now).Error; err != nil {
				return err
			}
			ticket.SlaPausedAt = &now
		}
		return fn(r.WithTx(tx), &ticket)
	})
}

// UpdateSupportTicketState 只能在 WithSupportTicketLock 回调内使用。
// 秒级窗口与旧 RFC3339 截止时间精度一致。多次等待累加，但重复更新同一状态不重置起点。
func (r *Repository) UpdateSupportTicketState(ticket *model.SupportTicket, input map[string]interface{}, now time.Time) error {
	now = now.UTC().Truncate(time.Second)
	updates := make(map[string]interface{}, len(input)+6)
	for key, value := range input {
		updates[key] = value
	}
	next := ticket.Status
	if value, ok := updates["status"]; ok {
		var valid bool
		next, valid = value.(string)
		if !valid || !ticketTransitionAllowed(ticket.Status, next) {
			return ErrTicketState
		}
	}
	if ticket.Status != "waiting" && next == "waiting" {
		updates["sla_paused_at"] = now
		// 等待不能抹除已经发生、但调度器尚未扫描到的违约。
		for index, value := range []string{ticket.SlaDueAt, ticket.SlaResponseDueAt} {
			if index == 1 && ticket.FirstResponseAt != "" {
				continue
			}
			if due, err := ParseTicketTime(value); err == nil && now.After(due) {
				updates["sla_breached"] = true
			}
		}
	}
	if ticket.Status == "waiting" && next != "waiting" {
		seconds := int64(0)
		if ticket.SlaPausedAt != nil && now.After(*ticket.SlaPausedAt) {
			seconds = int64(now.Sub(*ticket.SlaPausedAt) / time.Second)
		}
		shift := func(column, value string) error {
			if value == "" {
				return nil
			}
			due, err := ParseTicketTime(value)
			if err != nil {
				return err
			}
			updates[column] = due.Add(time.Duration(seconds) * time.Second).Format(time.RFC3339Nano)
			return nil
		}
		if err := shift("sla_due_at", ticket.SlaDueAt); err != nil {
			return err
		}
		updates["sla_paused_seconds"] = ticket.SlaPausedSeconds + seconds
		if ticket.FirstResponseAt == "" {
			if err := shift("sla_response_due_at", ticket.SlaResponseDueAt); err != nil {
				return err
			}
			updates["response_paused_seconds"] = ticket.ResponsePausedSeconds + seconds
		}
		updates["sla_paused_at"] = nil
	}
	if next != ticket.Status {
		switch next {
		case "resolved":
			updates["resolved_at"] = now.Format(time.RFC3339)
		case "closed":
			updates["closed_at"] = now.Format(time.RFC3339)
		case "reopened":
			updates["resolved_at"], updates["closed_at"], updates["verified_at"] = nil, nil, nil
		}
	}
	if tags, ok := updates["tags"]; ok {
		encoded, err := json.Marshal(tags)
		if err != nil {
			return err
		}
		updates["tags"] = string(encoded)
	}
	updates["updated_at"] = now.Format(time.RFC3339)
	return r.db.Model(&model.SupportTicket{}).Where("id = ?", ticket.ID).Updates(updates).Error
}

func ticketTransitionAllowed(from, to string) bool {
	allowed := map[string][]string{
		"open":        {"assigned", "in_progress", "waiting", "resolved", "escalated"},
		"assigned":    {"in_progress", "waiting", "resolved", "escalated"},
		"in_progress": {"waiting", "resolved", "escalated"},
		"waiting":     {"open", "assigned", "in_progress", "resolved", "escalated"},
		"escalated":   {"in_progress", "waiting", "resolved"},
		"reopened":    {"assigned", "in_progress", "waiting", "resolved", "escalated"},
		"resolved":    {"verified", "closed", "reopened"},
		"verified":    {"closed", "reopened"},
		"closed":      {"reopened"},
	}
	choices, exists := allowed[from]
	if from == to {
		return exists
	}
	for _, value := range choices {
		if to == value {
			return true
		}
	}
	return false
}

// GetSupportTicketsByType 按类型/状态过滤工单（投诉专流 #459）
func (r *Repository) GetSupportTicketsByType(ticketType, status string) []model.SupportTicket {
	var items []model.SupportTicket
	q := r.db
	if ticketType != "" {
		q = q.Where("ticket_type = ?", ticketType)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].TagsJSON), &items[i].Tags)
	}
	return items
}

// ticketPriorityToSLALevel 工单优先级 → SLA 配置级别（兼容 P0-P3 与 urgent/high/medium/low 两套枚举）
func ticketPriorityToSLALevel(priority string) string {
	switch priority {
	case "urgent", "P0":
		return "P0"
	case "high", "P1":
		return "P1"
	case "medium", "P2":
		return "P2"
	case "low", "P3":
		return "P3"
	default:
		return "P2"
	}
}

// MatchSLAConfig 按 合同+级别 → 客户+级别 → 合同 → 客户 → 全局级别 顺序匹配 SLA 配置
func (r *Repository) MatchSLAConfig(customerID, contractID, priority string) (model.SLAConfig, bool) {
	level := ticketPriorityToSLALevel(priority)
	configs := r.GetSLAConfigs()
	var fallbackAny model.SLAConfig
	hasAny := false
	for _, cfg := range configs {
		if contractID != "" && cfg.ContractID == contractID && cfg.Priority == level {
			return cfg, true
		}
		if customerID != "" && cfg.CustomerID == customerID && cfg.Priority == level {
			return cfg, true
		}
		if !hasAny {
			fallbackAny = cfg
			hasAny = true
		}
	}
	for _, cfg := range configs {
		if contractID != "" && cfg.ContractID == contractID {
			return cfg, true
		}
	}
	for _, cfg := range configs {
		if customerID != "" && cfg.CustomerID == customerID {
			return cfg, true
		}
	}
	for _, cfg := range configs {
		if cfg.Priority == level {
			return cfg, true
		}
	}
	return fallbackAny, hasAny
}

// addSLABusinessMinutes 按支持时段推算 SLA 截止（#25）：
// 5x8=工作日 09:00-17:00，7x8=每日 09:00-17:00，窗口外时间不消耗时限；
// 7x24 与未知/空模式按自然时间（向后兼容）。
func addSLABusinessMinutes(start time.Time, minutes int, mode string) time.Time {
	if mode != "5x8" && mode != "7x8" || minutes <= 0 {
		return start.Add(time.Duration(minutes) * time.Minute)
	}
	const openHour, closeHour = 9, 17
	dayOpen := func(t time.Time) time.Time {
		return time.Date(t.Year(), t.Month(), t.Day(), openHour, 0, 0, 0, t.Location())
	}
	cur := start
	remaining := minutes
	for remaining > 0 {
		if mode == "5x8" && (cur.Weekday() == time.Saturday || cur.Weekday() == time.Sunday) {
			cur = dayOpen(cur.AddDate(0, 0, 1))
			continue
		}
		open := dayOpen(cur)
		closeAt := time.Date(cur.Year(), cur.Month(), cur.Day(), closeHour, 0, 0, 0, cur.Location())
		if cur.Before(open) {
			cur = open
		}
		if !cur.Before(closeAt) {
			cur = dayOpen(cur.AddDate(0, 0, 1))
			continue
		}
		avail := int(closeAt.Sub(cur).Minutes())
		if remaining <= avail {
			return cur.Add(time.Duration(remaining) * time.Minute)
		}
		remaining -= avail
		cur = dayOpen(cur.AddDate(0, 0, 1))
	}
	return cur
}

// CreateSupportTicketWithSLA 创建工单：缺省 SLA 时限按 sla_configs 计算；
// 空时间字段 Omit，避免空串写入 TIMESTAMPTZ 报 SQLSTATE 22007
func (r *Repository) CreateSupportTicketWithSLA(t *model.SupportTicket) error {
	// #26：合同/项目必须归属同一客户；合同服务期已过拒绝建单
	if t.ContractID != "" {
		cont := r.GetContract(t.ContractID)
		if cont == nil {
			return fmt.Errorf("合同不存在：%s", t.ContractID)
		}
		if cont.CustomerID != t.CustomerID {
			return errors.New("合同与工单客户不一致")
		}
		if cont.EndDate != "" {
			// 服务期含到期当日
			if end, err := ParseTicketTime(cont.EndDate); err == nil && end.AddDate(0, 0, 1).Before(time.Now()) {
				return errors.New("合同服务期已过，无法创建工单")
			}
		}
	}
	if t.ProjectID != "" {
		proj, ok := r.GetProject(t.ProjectID)
		if !ok {
			return fmt.Errorf("项目不存在：%s", t.ProjectID)
		}
		if proj.CustomerID != t.CustomerID {
			return errors.New("项目与工单客户不一致")
		}
	}
	if t.Status == "" {
		t.Status = "open"
	}
	if t.Status != "open" && t.Status != "waiting" {
		return ErrTicketState
	}
	t.SlaPausedAt, t.SlaPausedSeconds, t.ResponsePausedSeconds = nil, 0, 0
	if t.Status == "waiting" {
		now := time.Now().UTC().Truncate(time.Second)
		t.SlaPausedAt = &now
	}
	if t.ID == "" {
		t.ID = fmt.Sprintf("tkt-%d", time.Now().UnixNano())
	}
	if t.TicketNumber == "" {
		t.TicketNumber = fmt.Sprintf("TKT-%d", time.Now().UnixNano())
	}
	if t.CreatedAt == "" {
		t.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if t.UpdatedAt == "" {
		t.UpdatedAt = t.CreatedAt
	}
	if len(t.Tags) > 0 {
		b, _ := json.Marshal(t.Tags)
		t.TagsJSON = string(b)
	}
	if t.SlaDueAt == "" || t.SlaResponseDueAt == "" {
		if cfg, ok := r.MatchSLAConfig(t.CustomerID, t.ContractID, t.Priority); ok {
			now := time.Now()
			if t.SlaResponseDueAt == "" && cfg.ResponseTimeMin > 0 {
				t.SlaResponseDueAt = addSLABusinessMinutes(now, cfg.ResponseTimeMin, cfg.SupportHours).Format(time.RFC3339)
			}
			if t.SlaDueAt == "" && cfg.ResolutionTimeMin > 0 {
				t.SlaDueAt = addSLABusinessMinutes(now, cfg.ResolutionTimeMin, cfg.SupportHours).Format(time.RFC3339)
			}
		}
	}
	// 注意：GORM 的 Omit 为替换语义，必须一次性传入全部需忽略列
	omits := []string{}
	if t.SlaDueAt == "" {
		omits = append(omits, "SlaDueAt")
	}
	if t.SlaResponseDueAt == "" {
		omits = append(omits, "SlaResponseDueAt")
	}
	if t.ResolvedAt == "" {
		omits = append(omits, "ResolvedAt")
	}
	if t.ClosedAt == "" {
		omits = append(omits, "ClosedAt")
	}
	if t.ContractID == "" {
		omits = append(omits, "ContractID")
	}
	if t.ProjectID == "" {
		omits = append(omits, "ProjectID")
	}
	if t.AssigneeID == "" {
		omits = append(omits, "AssigneeID")
	}
	if t.ReporterID == "" {
		omits = append(omits, "ReporterID")
	}
	q := r.db
	if len(omits) > 0 {
		q = q.Omit(omits...)
	}
	return q.Create(t).Error
}

// TicketStats 工单多维统计（#441 工单统计 + #440 SLA 监控 + #503 售后分析数据源）
func (r *Repository) TicketStats() map[string]interface{} {
	stats := map[string]interface{}{}
	base := func() *gorm.DB { return r.db.Model(&model.SupportTicket{}) }

	var total, openCnt, resolvedCnt, breachedCnt, slaTracked int64
	base().Count(&total)
	base().Where("status IN ?", []string{"open", "assigned", "in_progress", "reopened", "escalated"}).Count(&openCnt)
	base().Where("status IN ?", []string{"resolved", "verified", "closed"}).Count(&resolvedCnt)
	base().Where("sla_breached = ?", true).Count(&breachedCnt)
	base().Where("sla_due_at IS NOT NULL").Count(&slaTracked)

	stats["total"] = total
	stats["open"] = openCnt
	stats["resolved"] = resolvedCnt
	stats["breached"] = breachedCnt
	stats["slaTracked"] = slaTracked

	// SLA 达成率：有 SLA 且已终结的工单中未违约占比；无完结样本返回 nil（前端显示"-"，不恒 100%）
	var done int64
	var doneBreached int64
	base().Where("sla_due_at IS NOT NULL AND status IN ?", []string{"resolved", "verified", "closed"}).Count(&done)
	base().Where("sla_due_at IS NOT NULL AND status IN ? AND sla_breached = ?", []string{"resolved", "verified", "closed"}, true).Count(&doneBreached)
	if done > 0 {
		stats["slaCompliancePct"] = fmt.Sprintf("%.1f", float64(done-doneBreached)/float64(done)*100)
	} else {
		stats["slaCompliancePct"] = nil
	}

	// 平均响应/解决时长（小时）与平均满意度：仅统计有效样本，无样本返回 nil
	avgTicketHours := func(timeColumn string) interface{} {
		var rows []model.SupportTicket
		base().Where("COALESCE(" + timeColumn + ",'') <> ''").Find(&rows)
		sum := 0.0
		n := 0
		for _, t := range rows {
			created, err1 := ParseTicketTime(t.CreatedAt)
			var endStr string
			if timeColumn == "first_response_at" {
				endStr = t.FirstResponseAt
			} else {
				endStr = t.ResolvedAt
			}
			end, err2 := ParseTicketTime(endStr)
			if err1 != nil || err2 != nil || end.Before(created) {
				continue
			}
			sum += end.Sub(created).Hours()
			n++
		}
		if n == 0 {
			return nil
		}
		return float64(int(sum/float64(n)*10+0.5)) / 10
	}
	stats["avgResponseHours"] = avgTicketHours("first_response_at")
	stats["avgResolutionHours"] = avgTicketHours("resolved_at")

	var scored []model.SupportTicket
	base().Where("satisfaction_score > 0").Find(&scored)
	if len(scored) > 0 {
		sum := 0
		for _, t := range scored {
			sum += t.SatisfactionScore
		}
		stats["avgSatisfaction"] = float64(int(float64(sum)/float64(len(scored))*10+0.5)) / 10
	} else {
		stats["avgSatisfaction"] = nil
	}

	// 按类型/优先级分组
	type kv struct {
		K string `json:"k"`
		V int64  `json:"v"`
	}
	var byType []kv
	base().Select("COALESCE(ticket_type,'other') AS k, COUNT(*) AS v").Group("COALESCE(ticket_type,'other')").Find(&byType)
	stats["byType"] = byType
	var byPriority []kv
	base().Select("COALESCE(priority,'medium') AS k, COUNT(*) AS v").Group("COALESCE(priority,'medium')").Find(&byPriority)
	stats["byPriority"] = byPriority
	var byStatus []kv
	base().Select("COALESCE(status,'open') AS k, COUNT(*) AS v").Group("COALESCE(status,'open')").Find(&byStatus)
	stats["byStatus"] = byStatus

	// 近 6 个月趋势
	type trend struct {
		Month    string `json:"month"`
		Created  int64  `json:"created"`
		Resolved int64  `json:"resolved"`
	}
	trends := []trend{}
	now := time.Now()
	for i := 5; i >= 0; i-- {
		t := now.AddDate(0, -i, 0)
		month := t.Format("2006-01")
		start := t.Format("2006-01") + "-01"
		end := t.AddDate(0, 1, 0).Format("2006-01") + "-01"
		var created, resolved int64
		r.db.Model(&model.SupportTicket{}).Where("created_at >= ? AND created_at < ?", start, end).Count(&created)
		r.db.Model(&model.SupportTicket{}).Where("resolved_at IS NOT NULL AND resolved_at >= ? AND resolved_at < ?", start, end).Count(&resolved)
		trends = append(trends, trend{Month: month, Created: created, Resolved: resolved})
	}
	stats["trend"] = trends
	return stats
}

// ── 服务报告（CS-03 #461-463）──

func (r *Repository) GetServiceReports(customerID, reportType string) []model.ServiceReport {
	var items []model.ServiceReport
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	if reportType != "" {
		q = q.Where("report_type = ?", reportType)
	}
	q.Order("period DESC, created_at DESC").Find(&items)
	return items
}

func (r *Repository) GetServiceReport(id string) (model.ServiceReport, bool) {
	var sr model.ServiceReport
	if r.db.First(&sr, "id = ?", id).Error != nil {
		return sr, false
	}
	return sr, true
}

// GetServiceReportByPeriod 幂等查询（customer+type+period 唯一）
func (r *Repository) GetServiceReportByPeriod(customerID, reportType, period string) (model.ServiceReport, bool) {
	var sr model.ServiceReport
	if r.db.First(&sr, "customer_id = ? AND report_type = ? AND period = ?", customerID, reportType, period).Error != nil {
		return sr, false
	}
	return sr, true
}

func (r *Repository) CreateServiceReport(sr *model.ServiceReport) {
	if sr.ID == "" {
		sr.ID = fmt.Sprintf("srv-%d", time.Now().UnixNano())
	}
	if sr.ReportNumber == "" {
		month := time.Now().Format("200601")
		sr.ReportNumber = fmt.Sprintf("SRV-%s-%04d", month, r.NextBizNumber("service_report", month))
	}
	if sr.Status == "" {
		sr.Status = "draft"
	}
	if sr.CreatedAt == "" {
		sr.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if sr.UpdatedAt == "" {
		sr.UpdatedAt = sr.CreatedAt
	}
	r.db.Create(sr)
}

func (r *Repository) UpdateServiceReport(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ServiceReport{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteServiceReport(id string) bool {
	return r.db.Delete(&model.ServiceReport{}, "id = ?", id).RowsAffected > 0
}

// reportPeriodWindow 报告周期 → [start, end) RFC3339 时间窗
func reportPeriodWindow(reportType, period string) (string, string, bool) {
	loc := time.Local
	switch reportType {
	case "monthly": // 2026-07
		st, err := time.ParseInLocation("2006-01", period, loc)
		if err != nil {
			return "", "", false
		}
		return st.Format(time.RFC3339), st.AddDate(0, 1, 0).Format(time.RFC3339), true
	case "quarterly": // 2026-Q3
		var year int
		var q int
		if _, err := fmt.Sscanf(period, "%d-Q%d", &year, &q); err != nil || q < 1 || q > 4 {
			return "", "", false
		}
		st := time.Date(year, time.Month((q-1)*3+1), 1, 0, 0, 0, 0, loc)
		return st.Format(time.RFC3339), st.AddDate(0, 3, 0).Format(time.RFC3339), true
	case "annual": // 2026
		var year int
		if _, err := fmt.Sscanf(period, "%d", &year); err != nil {
			return "", "", false
		}
		st := time.Date(year, 1, 1, 0, 0, 0, 0, loc)
		return st.Format(time.RFC3339), st.AddDate(1, 0, 0).Format(time.RFC3339), true
	}
	return "", "", false
}

// AggregateServiceReport 汇总客户指定周期的服务数据，组装报告内容
func (r *Repository) AggregateServiceReport(customerID, reportType, period string) (model.ServiceReport, bool) {
	start, end, ok := reportPeriodWindow(reportType, period)
	if !ok {
		return model.ServiceReport{}, false
	}
	sr := model.ServiceReport{
		CustomerID: customerID,
		ReportType: reportType,
		Period:     period,
	}
	if cust := r.GetCustomer(customerID); cust != nil {
		sr.CustomerName = cust.Name
		sr.HealthScore = cust.HealthScore
	}
	row := r.db.Model(&model.SupportTicket{}).
		Select("COUNT(*) AS t, COALESCE(SUM(CASE WHEN status IN ('resolved','verified','closed') THEN 1 ELSE 0 END),0) AS s").
		Where("customer_id = ? AND created_at >= ? AND created_at < ?", customerID, start, end).Row()
	var total, resolved int64
	_ = row.Scan(&total, &resolved)
	sr.TicketTotal = int(total)
	sr.TicketResolved = int(resolved)

	var breached int64
	r.db.Model(&model.SupportTicket{}).
		Where("customer_id = ? AND created_at >= ? AND created_at < ? AND sla_breached = ? AND status IN ?",
			customerID, start, end, true, []string{"resolved", "verified", "closed"}).
		Count(&breached)
	if resolved > 0 {
		sr.SlaCompliancePct = float64(resolved-breached) / float64(resolved) * 100
	} else {
		sr.SlaCompliancePct = 100
	}

	var avgSat float64
	r.db.Model(&model.SupportTicket{}).
		Where("customer_id = ? AND created_at >= ? AND created_at < ? AND satisfaction_score > 0", customerID, start, end).
		Select("COALESCE(AVG(satisfaction_score),0)").Scan(&avgSat)
	sr.AvgSatisfaction = avgSat

	var incidents int64
	r.db.Model(&model.IncidentReport{}).
		Where("customer_id = ? AND created_at >= ? AND created_at < ?", customerID, start, end).
		Count(&incidents)
	sr.IncidentCount = int(incidents)
	return sr, true
}

// ── 服务改进计划（#464）──

func (r *Repository) GetServiceImprovementPlans(customerID string) []model.ServiceImprovementPlan {
	var items []model.ServiceImprovementPlan
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) CreateServiceImprovementPlan(p *model.ServiceImprovementPlan) {
	if p.ID == "" {
		p.ID = fmt.Sprintf("sip-%d", time.Now().UnixNano())
	}
	if p.Status == "" {
		p.Status = "open"
	}
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if p.UpdatedAt == "" {
		p.UpdatedAt = p.CreatedAt
	}
	r.db.Create(p)
}

func (r *Repository) UpdateServiceImprovementPlan(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.ServiceImprovementPlan{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteServiceImprovementPlan(id string) bool {
	return r.db.Delete(&model.ServiceImprovementPlan{}, "id = ?", id).RowsAffected > 0
}

// ── 客户挽留计划（CS-01 #458）──

func (r *Repository) GetRetentionPlans(customerID string) []model.RetentionPlan {
	var items []model.RetentionPlan
	q := r.db
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("created_at DESC").Find(&items)
	for i := range items {
		json.Unmarshal([]byte(items[i].MeasuresJSON), &items[i].Measures)
	}
	return items
}

func (r *Repository) CreateRetentionPlan(p *model.RetentionPlan) {
	if p.ID == "" {
		p.ID = fmt.Sprintf("rtp-%d", time.Now().UnixNano())
	}
	if p.Status == "" {
		p.Status = "open"
	}
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if p.UpdatedAt == "" {
		p.UpdatedAt = p.CreatedAt
	}
	if len(p.Measures) > 0 {
		b, _ := json.Marshal(p.Measures)
		p.MeasuresJSON = string(b)
	}
	r.db.Create(p)
}

func (r *Repository) UpdateRetentionPlan(id string, updates map[string]interface{}) bool {
	if m, ok := updates["measures"]; ok {
		b, _ := json.Marshal(m)
		updates["measures"] = string(b)
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.RetentionPlan{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteRetentionPlan(id string) bool {
	return r.db.Delete(&model.RetentionPlan{}, "id = ?", id).RowsAffected > 0
}

// HasOpenRetentionPlan 客户是否存在未完结挽留计划（A12-05 自动建任务幂等）
func (r *Repository) HasOpenRetentionPlan(customerID string) bool {
	var cnt int64
	r.db.Model(&model.RetentionPlan{}).
		Where("customer_id = ? AND status IN ?", customerID, []string{"open", "in_progress"}).
		Count(&cnt)
	return cnt > 0
}

// ── 续约沟通/谈判记录（RENEW-01 #466/#468）──

func (r *Repository) GetRenewalRecords(renewalID string) []model.RenewalRecord {
	var items []model.RenewalRecord
	r.db.Where("renewal_id = ?", renewalID).Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) CreateRenewalRecord(rec *model.RenewalRecord) {
	if rec.ID == "" {
		rec.ID = fmt.Sprintf("rnr-%d", time.Now().UnixNano())
	}
	if rec.CreatedAt == "" {
		rec.CreatedAt = time.Now().Format(time.RFC3339)
	}
	r.db.Create(rec)
}

// ── 续约统计与预警看板（#465/#472）──

// RenewalStats 续约数据统计：状态分布/续约率/金额/到期分布
func (r *Repository) RenewalStats() map[string]interface{} {
	stats := map[string]interface{}{}
	base := func() *gorm.DB { return r.db.Model(&model.RenewalOpportunity{}) }

	type kv struct {
		K string `json:"k"`
		V int64  `json:"v"`
	}
	var byStatus []kv
	base().Select("COALESCE(status,'identified') AS k, COUNT(*) AS v").Group("COALESCE(status,'identified')").Find(&byStatus)
	stats["byStatus"] = byStatus

	var won, lost int64
	var wonAmount float64
	base().Where("status = ?", "won").Count(&won)
	base().Where("status = ?", "lost").Count(&lost)
	base().Where("status = ?", "won").Select("COALESCE(SUM(COALESCE(final_amount, proposed_amount, 0)),0)").Scan(&wonAmount)
	stats["won"] = won
	stats["lost"] = lost
	stats["wonAmount"] = wonAmount
	rate := 0.0
	if won+lost > 0 {
		rate = float64(won) / float64(won+lost) * 100
	}
	stats["renewalRate"] = fmt.Sprintf("%.1f", rate)

	// 未来 90 天到期合同分布（signed/completed）
	expiring := map[string]int64{"30d": 0, "60d": 0, "90d": 0}
	now := time.Now()
	for _, ct := range r.GetContracts(AllScope()) {
		if ct.EndDate == "" || (ct.Status != "signed" && ct.Status != "completed") {
			continue
		}
		end, err := time.ParseInLocation("2006-01-02", ct.EndDate, time.Local)
		if err != nil {
			continue
		}
		days := int(end.Sub(now).Hours() / 24)
		if days >= 0 && days <= 30 {
			expiring["30d"]++
		}
		if days >= 0 && days <= 60 {
			expiring["60d"]++
		}
		if days >= 0 && days <= 90 {
			expiring["90d"]++
		}
	}
	stats["expiring"] = expiring
	return stats
}

// RenewalAlertItem 续约预警看板条目
type RenewalAlertItem struct {
	ContractID    string  `json:"contractId"`
	ContractName  string  `json:"contractName"`
	CustomerID    string  `json:"customerId"`
	CustomerName  string  `json:"customerName"`
	EndDate       string  `json:"endDate"`
	DaysLeft      int     `json:"daysLeft"`
	Amount        float64 `json:"amount"`
	HealthScore   int     `json:"healthScore"`
	ChurnRisk     string  `json:"churnRisk"`
	RenewalID     string  `json:"renewalId,omitempty"`
	RenewalStatus string  `json:"renewalStatus,omitempty"`
}

// RenewalAlerts 到期 90 天内（含过期 7 天内）合同预警，按剩余天数升序
func (r *Repository) RenewalAlerts() []RenewalAlertItem {
	items := []RenewalAlertItem{}
	now := time.Now()
	// 已有续约商机按合同索引
	renewals := map[string]model.RenewalOpportunity{}
	var allRenewals []model.RenewalOpportunity
	r.db.Find(&allRenewals)
	for _, ro := range allRenewals {
		if _, exists := renewals[ro.OriginalContractID]; !exists {
			renewals[ro.OriginalContractID] = ro
		}
	}
	for _, ct := range r.GetContracts(AllScope()) {
		if ct.EndDate == "" || (ct.Status != "signed" && ct.Status != "completed" && ct.Status != "expired") {
			continue
		}
		end, err := time.ParseInLocation("2006-01-02", ct.EndDate, time.Local)
		if err != nil {
			continue
		}
		days := int(end.Sub(now).Hours() / 24)
		if days > 90 || days < -7 {
			continue
		}
		item := RenewalAlertItem{
			ContractID:   ct.ID,
			ContractName: ct.Name,
			CustomerID:   ct.CustomerID,
			CustomerName: ct.CustomerName,
			EndDate:      ct.EndDate,
			DaysLeft:     days,
			Amount:       ct.Amount,
		}
		if cust := r.GetCustomer(ct.CustomerID); cust != nil {
			item.HealthScore = cust.HealthScore
			item.ChurnRisk = cust.ChurnRisk
			if item.CustomerName == "" {
				item.CustomerName = cust.Name
			}
		}
		if ro, ok := renewals[ct.ID]; ok {
			item.RenewalID = ro.ID
			item.RenewalStatus = ro.Status
		}
		items = append(items, item)
	}
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].DaysLeft < items[i].DaysLeft {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
	return items
}

// ── 调度器幂等辅助 ──

// HasSurveyInPeriod 客户在指定周期（如 2026-Q3）是否已有调研（A11-08 幂等）
func (r *Repository) HasSurveyInPeriod(customerID, period string) bool {
	var cnt int64
	r.db.Model(&model.CustomerSatisfactionSurvey{}).
		Where("customer_id = ? AND survey_period = ?", customerID, period).Count(&cnt)
	return cnt > 0
}

// ── Sprint10：续约统计增强（趋势 / 客户层级）──

// RenewalTrendMonth 月度续约趋势行
type RenewalTrendMonth struct {
	Month       string  `json:"month"`
	Total       int64   `json:"total"`
	Won         int64   `json:"won"`
	Lost        int64   `json:"lost"`
	Completed   int64   `json:"completed"`
	WinRate     float64 `json:"win_rate"`
	TotalAmount float64 `json:"total_amount"`
	WonAmount   float64 `json:"won_amount"`
}

// RenewalStatsTrend 最近 12 个月续约趋势（按 created_at 月份分组）
func (r *Repository) RenewalStatsTrend() []RenewalTrendMonth {
	type row struct {
		Month       string  `gorm:"column:month"`
		Total       int64   `gorm:"column:total"`
		Won         int64   `gorm:"column:won"`
		Lost        int64   `gorm:"column:lost"`
		Completed   int64   `gorm:"column:completed"`
		TotalAmount float64 `gorm:"column:total_amount"`
		WonAmount   float64 `gorm:"column:won_amount"`
	}
	var rows []row
	r.db.Model(&model.RenewalOpportunity{}).
		Select(`TO_CHAR(DATE_TRUNC('month', created_at::timestamp), 'YYYY-MM') AS month,
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status = 'won') AS won,
			COUNT(*) FILTER (WHERE status = 'lost') AS lost,
			COUNT(*) FILTER (WHERE status = 'completed') AS completed,
			COALESCE(SUM(COALESCE(proposed_amount,0)),0) AS total_amount,
			COALESCE(SUM(CASE WHEN status='won' THEN COALESCE(final_amount, proposed_amount, 0) ELSE 0 END),0) AS won_amount`).
		Where("created_at >= TO_CHAR(DATE_TRUNC('month', NOW() - INTERVAL '11 months'), 'YYYY-MM-DD')").
		Group("TO_CHAR(DATE_TRUNC('month', created_at::timestamp), 'YYYY-MM')").Order("month ASC").Scan(&rows)

	result := make([]RenewalTrendMonth, 0, len(rows))
	for _, r := range rows {
		wr := 0.0
		if r.Won+r.Lost > 0 {
			wr = float64(r.Won) / float64(r.Won+r.Lost) * 100
		}
		result = append(result, RenewalTrendMonth{
			Month:       r.Month,
			Total:       r.Total,
			Won:         r.Won,
			Lost:        r.Lost,
			Completed:   r.Completed,
			WinRate:     wr,
			TotalAmount: r.TotalAmount,
			WonAmount:   r.WonAmount,
		})
	}
	return result
}

// RenewalTierRow 按客户层级的续约统计行
type RenewalTierRow struct {
	Tier        string   `json:"tier"`
	Total       int64    `json:"total"`
	Won         int64    `json:"won"`
	Lost        int64    `json:"lost"`
	WinRate     float64  `json:"win_rate"`
	TotalAmount float64  `json:"total_amount"`
	AvgAmount   float64  `json:"avg_amount"`
	RiskFactors []string `json:"risk_factors"`
}

// RenewalStatsByTier 按客户层级（strategic/key/normal/small）聚合续约统计
func (r *Repository) RenewalStatsByTier() []RenewalTierRow {
	type tierAgg struct {
		Tier        string  `gorm:"column:tier"`
		Total       int64   `gorm:"column:total"`
		Won         int64   `gorm:"column:won"`
		Lost        int64   `gorm:"column:lost"`
		TotalAmount float64 `gorm:"column:total_amount"`
		AvgAmount   float64 `gorm:"column:avg_amount"`
	}
	var aggs []tierAgg
	r.db.Table("renewal_opportunities ro").
		Select(`COALESCE(c.tier, 'unknown') AS tier,
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE ro.status = 'won') AS won,
			COUNT(*) FILTER (WHERE ro.status = 'lost') AS lost,
			COALESCE(SUM(COALESCE(ro.proposed_amount,0)),0) AS total_amount,
			COALESCE(AVG(COALESCE(ro.proposed_amount,0)),0) AS avg_amount`).
		Joins("LEFT JOIN customers c ON c.id = ro.customer_id").
		Group("1").Order("1").Scan(&aggs)

	// 聚合流失续约的 risk_factors（ churn reason 分析）
	type riskRow struct {
		Tier        string `gorm:"column:tier"`
		RiskFactors string `gorm:"column:risk_factors"`
	}
	var risks []riskRow
	r.db.Table("renewal_opportunities ro").
		Select("COALESCE(c.tier, 'unknown') AS tier, ro.risk_factors").
		Joins("LEFT JOIN customers c ON c.id = ro.customer_id").
		Where("ro.status = ?", "lost").Scan(&risks)

	riskByTier := map[string]map[string]int{}
	for _, rr := range risks {
		if rr.RiskFactors == "" {
			continue
		}
		var factors []string
		if err := json.Unmarshal([]byte(rr.RiskFactors), &factors); err != nil {
			continue
		}
		if riskByTier[rr.Tier] == nil {
			riskByTier[rr.Tier] = map[string]int{}
		}
		for _, f := range factors {
			riskByTier[rr.Tier][f]++
		}
	}

	result := make([]RenewalTierRow, 0, len(aggs))
	for _, a := range aggs {
		wr := 0.0
		if a.Won+a.Lost > 0 {
			wr = float64(a.Won) / float64(a.Won+a.Lost) * 100
		}
		// 按频次排序的 risk factors
		var topRisks []string
		if m, ok := riskByTier[a.Tier]; ok {
			type fc struct {
				F string
				C int
			}
			sorted := make([]fc, 0, len(m))
			for f, c := range m {
				sorted = append(sorted, fc{f, c})
			}
			for i := 0; i < len(sorted); i++ {
				for j := i + 1; j < len(sorted); j++ {
					if sorted[j].C > sorted[i].C {
						sorted[i], sorted[j] = sorted[j], sorted[i]
					}
				}
			}
			for _, s := range sorted {
				topRisks = append(topRisks, s.F)
			}
		}
		if topRisks == nil {
			topRisks = []string{}
		}
		result = append(result, RenewalTierRow{
			Tier:        a.Tier,
			Total:       a.Total,
			Won:         a.Won,
			Lost:        a.Lost,
			WinRate:     wr,
			TotalAmount: a.TotalAmount,
			AvgAmount:   a.AvgAmount,
			RiskFactors: topRisks,
		})
	}
	return result
}
