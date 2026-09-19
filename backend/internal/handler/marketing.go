package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/pkg/response"

	"github.com/gin-gonic/gin"
)

// ═══════════════════════════════════════════
// 营销自动化（增量4 获客线，WBS 模块2）
// 线索获取 #1-32 / 线索培育 #33-50：
// 活动管理、评分规则引擎、分配规则引擎、公海规则、行为追踪、
// MQL/BANT-SQL 判定、交接单、培育流程引擎（站内动作）、培育漏斗分析
// ═══════════════════════════════════════════

const maTimeLayout = "2006-01-02 15:04"

// ── 评分/分级/资格引擎（handler 与调度器共用） ──

// applyLeadScoreChange 评分变更统一入口：写评分+历史 → 重算分级 → 毕业检查 → MQL 检查 → 自动入池培育
func (h *Handler) applyLeadScoreChange(lead *model.Lead, newScore int, reason string) {
	newScore = max(0, min(100, newScore))
	oldGrade := lead.Grade
	if newScore != lead.Score {
		h.repo.UpdateLeadScore(lead.ID, lead.Score, newScore, reason)
		lead.Score = newScore
	}
	lead.Grade = h.repo.UpdateLeadGrade(lead.ID, lead.Score)
	h.checkLeadGraduation(lead)
	h.checkAndMarkMQL(lead)
	if lead.Grade != oldGrade {
		h.autoEnrollNurture(lead)
	}
}

// rescoreLead 按规则引擎全量重算：属性分 + 已记录行为分（#22/#47）
func (h *Handler) rescoreLead(lead *model.Lead, reason string) {
	attr := h.repo.ComputeLeadAttributeScore(lead)
	beh := repository.LeadBehaviorScore(h.repo.GetLeadBehaviors(lead.ID))
	h.applyLeadScoreChange(lead, attr+beh, reason)
}

// checkAndMarkMQL MQL 自动判定（#40）：评分≥阈值 AND 有需求 AND 已验证 AND 行业完整
func (h *Handler) checkAndMarkMQL(lead *model.Lead) {
	if lead.MQLStatus == "mql" {
		return
	}
	cfg := h.repo.GetMAConfig()
	if lead.Score >= cfg.MQLScore &&
		strings.TrimSpace(lead.Demand) != "" &&
		lead.Validated &&
		strings.TrimSpace(lead.Industry) != "" {
		now := time.Now().Format(maTimeLayout)
		h.repo.UpdateLead(lead.ID, map[string]interface{}{"mql_status": "mql", "mql_at": now})
		lead.MQLStatus = "mql"
		lead.MQLAt = now
		h.notifyUser(lead.OwnerID, "nurture", "P1",
			"线索达到 MQL 标准",
			fmt.Sprintf("线索「%s」评分 %d 已达标 MQL，请确认后交接给销售", lead.CompanyName, lead.Score),
			"/leads/"+lead.ID, lead.ID, "lead")
		h.repo.CreateActivity(model.Activity{
			ID: newSeqID("act"), UserID: lead.OwnerID,
			Type: "update", Icon: "★", Text: fmt.Sprintf("线索「%s」自动判定为 MQL", lead.CompanyName), Time: "刚刚",
		})
	}
}

// checkLeadGraduation 培育毕业（#49）：在培育中且评分≥毕业线 → 标记毕业并通知负责人
func (h *Handler) checkLeadGraduation(lead *model.Lead) {
	cfg := h.repo.GetMAConfig()
	if lead.Score < cfg.GraduateScore {
		return
	}
	exec := h.repo.GetActiveNurtureExecution(lead.ID)
	if exec == nil {
		return
	}
	h.appendExecutionLog(exec, fmt.Sprintf("评分达到毕业线 %d，自动毕业", cfg.GraduateScore))
	h.repo.UpdateNurtureExecution(exec.ID, map[string]interface{}{
		"status": "graduated", "log": exec.Log, "next_action_at": "",
	})
	h.notifyUser(lead.OwnerID, "nurture", "P1",
		"培育线索毕业",
		fmt.Sprintf("线索「%s」评分 %d 达到毕业标准，请及时跟进", lead.CompanyName, lead.Score),
		"/leads/"+lead.ID, lead.ID, "lead")
}

// ── 分配规则引擎（#23） ──

// autoAssignLead 按启用的分配规则自动分配（区域/行业匹配 → 轮询/负载兜底），成功返回 true
func (h *Handler) autoAssignLead(lead *model.Lead) bool {
	rules := h.repo.GetLeadAssignRules(true)
	users := h.repo.GetUsers()
	userByID := map[string]model.User{}
	for _, u := range users {
		userByID[u.ID] = u
	}
	openLeadCount := map[string]int{}
	for _, l := range h.repo.GetAllLeadsRaw() {
		if l.OwnerID != "" && (l.Status == "assigned" || l.Status == "following") {
			openLeadCount[l.OwnerID]++
		}
	}

	for i := range rules {
		rule := &rules[i]
		var userIDs []string
		json.Unmarshal([]byte(rule.UserIDs), &userIDs)
		candidates := []model.User{}
		for _, uid := range userIDs {
			if u, ok := userByID[uid]; ok && u.Status == 1 {
				candidates = append(candidates, u)
			}
		}
		if len(candidates) == 0 {
			continue
		}
		switch rule.Type {
		case "region", "industry":
			var mc struct {
				Field string `json:"field"`
				Value string `json:"value"`
			}
			json.Unmarshal([]byte(rule.MatchConfig), &mc)
			field := mc.Field
			if field == "" {
				field = rule.Type
			}
			leadVal := ""
			switch field {
			case "region":
				leadVal = lead.Region
			case "industry":
				leadVal = lead.Industry
			}
			if mc.Value == "" || !strings.Contains(leadVal, mc.Value) {
				continue
			}
		case "round_robin", "load":
			// 无条件匹配（兜底规则）
		default:
			continue
		}

		var chosen model.User
		if rule.Type == "load" {
			sort.Slice(candidates, func(a, b int) bool {
				return openLeadCount[candidates[a].ID] < openLeadCount[candidates[b].ID]
			})
			chosen = candidates[0]
		} else {
			idx := rule.LastUserIndex % len(candidates)
			chosen = candidates[idx]
			if rule.Type == "round_robin" {
				h.repo.UpdateLeadAssignRule(rule.ID, map[string]interface{}{
					"last_user_index": rule.LastUserIndex + 1,
				})
			}
		}
		if h.repo.AssignLead(lead.ID, chosen.ID, chosen.Name) {
			lead.OwnerID = chosen.ID
			lead.Owner = chosen.Name
			lead.Status = "assigned"
			h.notifyUser(chosen.ID, "lead", "P1",
				"您有新的线索（规则自动分配）",
				fmt.Sprintf("线索「%s」已按规则「%s」分配给您，请及时跟进", lead.CompanyName, rule.Name),
				"/leads/"+lead.ID, lead.ID, "lead")
			return true
		}
	}
	return false
}

// ── 培育流程引擎（站内动作版，#32/#35/#46） ──

type nurtureStep struct {
	DelayDays int                    `json:"delay_days"`
	Action    string                 `json:"action"` // notify/todo/score/assign/status/graduate
	Config    map[string]interface{} `json:"config"`
}

func parseNurtureSteps(stepsJSON string) []nurtureStep {
	var steps []nurtureStep
	json.Unmarshal([]byte(stepsJSON), &steps)
	return steps
}

// cfgStr 培育步骤参数取值（兼容字符串/数字）
func cfgStr(cfg map[string]interface{}, key string) string {
	v, ok := cfg[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

// enrollLeadIntoFlow 将线索纳入培育流程；已有进行中执行则跳过（幂等）
func (h *Handler) enrollLeadIntoFlow(lead *model.Lead, flow *model.NurtureFlow, reason string) bool {
	if lead.Status == "converted" || lead.Status == "closed" {
		return false
	}
	if h.repo.GetActiveNurtureExecution(lead.ID) != nil {
		return false
	}
	steps := parseNurtureSteps(flow.Steps)
	if len(steps) == 0 {
		return false
	}
	now := time.Now()
	next := now.AddDate(0, 0, steps[0].DelayDays)
	exec := model.NurtureExecution{
		FlowID:       flow.ID,
		LeadID:       lead.ID,
		StepIndex:    0,
		Status:       "scheduled",
		NextActionAt: next.Format(maTimeLayout),
	}
	if err := h.repo.CreateNurtureExecution(&exec); err != nil {
		return false
	}
	h.appendExecutionLog(&exec, fmt.Sprintf("纳入培育（%s）：流程「%s」", reason, flow.Name))
	h.repo.UpdateNurtureExecution(exec.ID, map[string]interface{}{"log": exec.Log})
	h.repo.TouchLeadInteraction(lead.ID)
	return true
}

// autoEnrollNurture 分级/评分变化后按触发条件自动纳入培育
func (h *Handler) autoEnrollNurture(lead *model.Lead) {
	if lead.Status == "converted" || lead.Status == "closed" {
		return
	}
	if h.repo.GetActiveNurtureExecution(lead.ID) != nil {
		return
	}
	for _, f := range h.repo.GetNurtureFlows(true) {
		var cfg struct {
			MinScore float64 `json:"min_score"`
			MaxScore float64 `json:"max_score"`
		}
		json.Unmarshal([]byte(f.TriggerConfig), &cfg)
		match := false
		switch f.TriggerType {
		case "grade_warm":
			match = lead.Grade == "warm"
		case "grade_cold":
			match = lead.Grade == "cold"
		case "score":
			match = float64(lead.Score) >= cfg.MinScore && (cfg.MaxScore == 0 || float64(lead.Score) <= cfg.MaxScore)
		}
		if match {
			flow := f
			h.enrollLeadIntoFlow(lead, &flow, "自动触发")
			return
		}
	}
}

// autoEnrollByBehavior 行为触发型培育流程（trigger_type=behavior）
func (h *Handler) autoEnrollByBehavior(lead *model.Lead, behaviorType string) {
	if h.repo.GetActiveNurtureExecution(lead.ID) != nil {
		return
	}
	for _, f := range h.repo.GetNurtureFlows(true) {
		if f.TriggerType != "behavior" {
			continue
		}
		var cfg struct {
			Behavior string `json:"behavior"`
		}
		json.Unmarshal([]byte(f.TriggerConfig), &cfg)
		if cfg.Behavior == behaviorType {
			flow := f
			h.enrollLeadIntoFlow(lead, &flow, "行为触发:"+behaviorType)
			return
		}
	}
}

func (h *Handler) appendExecutionLog(exec *model.NurtureExecution, msg string) {
	var logs []string
	json.Unmarshal([]byte(exec.Log), &logs)
	logs = append(logs, fmt.Sprintf("[%s] %s", time.Now().Format(maTimeLayout), msg))
	b, _ := json.Marshal(logs)
	exec.Log = string(b)
}

// executeNurtureStep 执行培育当前步骤（调度器与手动推进共用）
func (h *Handler) executeNurtureStep(exec *model.NurtureExecution) {
	flow := h.repo.GetNurtureFlow(exec.FlowID)
	lead := h.repo.GetLead(exec.LeadID)
	if flow == nil || lead == nil || lead.Status == "converted" || lead.Status == "closed" {
		h.appendExecutionLog(exec, "流程或线索不存在/已转化，取消执行")
		h.repo.UpdateNurtureExecution(exec.ID, map[string]interface{}{"status": "cancelled", "log": exec.Log, "next_action_at": ""})
		return
	}
	steps := parseNurtureSteps(flow.Steps)
	if exec.StepIndex >= len(steps) {
		h.appendExecutionLog(exec, "全部步骤完成")
		h.repo.UpdateNurtureExecution(exec.ID, map[string]interface{}{"status": "completed", "log": exec.Log, "next_action_at": ""})
		return
	}
	step := steps[exec.StepIndex]
	result := h.runNurtureAction(lead, step, exec)
	h.appendExecutionLog(exec, fmt.Sprintf("步骤%d [%s]: %s", exec.StepIndex+1, step.Action, result))

	// 毕业动作或毕业检查可能已改变执行状态，重新读取
	if fresh := h.repo.GetNurtureExecution(exec.ID); fresh != nil {
		if fresh.Status == "graduated" || fresh.Status == "cancelled" {
			return
		}
	}
	nextIndex := exec.StepIndex + 1
	updates := map[string]interface{}{"step_index": nextIndex, "log": exec.Log}
	if nextIndex >= len(steps) {
		updates["status"] = "completed"
		updates["next_action_at"] = ""
		h.appendExecutionLog(exec, "全部步骤完成")
		updates["log"] = exec.Log
	} else {
		next := time.Now().AddDate(0, 0, steps[nextIndex].DelayDays)
		updates["next_action_at"] = next.Format(maTimeLayout)
	}
	h.repo.UpdateNurtureExecution(exec.ID, updates)
}

// runNurtureAction 执行单个培育动作（站内动作替代邮件/短信）
func (h *Handler) runNurtureAction(lead *model.Lead, step nurtureStep, exec *model.NurtureExecution) string {
	cfg := step.Config
	switch step.Action {
	case "notify":
		if lead.OwnerID == "" {
			return "跳过：线索无负责人"
		}
		title := cfgStr(cfg, "title")
		if title == "" {
			title = "培育提醒"
		}
		content := cfgStr(cfg, "content")
		if content == "" {
			content = fmt.Sprintf("线索「%s」培育动作提醒，请及时跟进", lead.CompanyName)
		}
		h.notifyUser(lead.OwnerID, "nurture", "P2", title, content, "/leads/"+lead.ID, lead.ID, "lead")
		return "已发送站内通知给 " + lead.Owner
	case "todo":
		if lead.OwnerID == "" {
			return "跳过：线索无负责人"
		}
		text := cfgStr(cfg, "text")
		if text == "" {
			text = fmt.Sprintf("跟进培育线索「%s」", lead.CompanyName)
		}
		h.repo.CreateTodo(model.Todo{
			ID:     fmt.Sprintf("todo-%d", time.Now().UnixNano()),
			UserID: lead.OwnerID,
			Text:   text,
			Due:    time.Now().AddDate(0, 0, 3).Format("2006-01-02"),
		})
		return "已为 " + lead.Owner + " 生成待办"
	case "score":
		points, _ := strconv.Atoi(cfgStr(cfg, "points"))
		if points == 0 {
			return "跳过：未配置分值"
		}
		h.applyLeadScoreChange(lead, lead.Score+points, fmt.Sprintf("培育动作加分 %+d", points))
		return fmt.Sprintf("评分 %+d（当前 %d）", points, lead.Score)
	case "assign":
		if uid := cfgStr(cfg, "userId"); uid != "" {
			if u := h.repo.GetUserByID(uid); u != nil {
				h.repo.AssignLead(lead.ID, u.ID, u.Name)
				lead.OwnerID, lead.Owner, lead.Status = u.ID, u.Name, "assigned"
				return "已转派给 " + u.Name
			}
			return "跳过：转派用户不存在"
		}
		if h.autoAssignLead(lead) {
			return "已按规则转派给 " + lead.Owner
		}
		return "跳过：无匹配分配规则"
	case "status":
		if st := cfgStr(cfg, "status"); st != "" {
			h.repo.MoveLeadStage(lead.ID, st)
			lead.Status = st
			return "状态变更为 " + st
		}
		return "跳过：未配置状态"
	case "graduate":
		h.appendExecutionLog(exec, "流程触发毕业")
		h.repo.UpdateNurtureExecution(exec.ID, map[string]interface{}{
			"status": "graduated", "log": exec.Log, "next_action_at": "",
		})
		h.notifyUser(lead.OwnerID, "nurture", "P1",
			"培育线索毕业",
			fmt.Sprintf("线索「%s」完成培育流程毕业，请及时跟进", lead.CompanyName),
			"/leads/"+lead.ID, lead.ID, "lead")
		return "已毕业并通知负责人"
	case "send":
		// 增量6 LEAD-05：经消息网关真实触达（短信/邮件/微信），失败降级站内通知
		return h.nurtureSendAction(lead, cfg, exec)
	case "call":
		// #37 电话培育 SDR：生成外呼任务，由 SDR 按话术回拨
		taskName := cfgStr(cfg, "taskName")
		if taskName == "" {
			taskName = "SDR电话培育-" + lead.CompanyName
		}
		task := model.OutboundTask{
			Name:       taskName,
			TargetDesc: fmt.Sprintf("培育流程「%s」电话触达：%s（%s）", exec.FlowID, lead.CompanyName, lead.ContactName),
			ScriptID:   cfgStr(cfg, "scriptId"),
			OwnerID:    lead.OwnerID,
			OwnerName:  lead.Owner,
			Status:     "pending",
			TotalCount: 1,
			Deadline:   time.Now().AddDate(0, 0, 3).Format("2006-01-02"),
			CreatedBy:  "nurture",
		}
		if err := h.repo.CreateOutboundTask(&task); err != nil {
			return "生成外呼任务失败：" + err.Error()
		}
		if lead.OwnerID != "" {
			h.notifyUser(lead.OwnerID, "nurture", "P2",
				"培育电话外呼任务已生成",
				fmt.Sprintf("线索「%s」进入电话培育环节，外呼任务「%s」已创建，请在 3 天内完成回拨", lead.CompanyName, taskName),
				"/outbound", lead.ID, "lead")
		}
		return "已生成外呼任务 " + task.ID
	}
	return "未知动作: " + step.Action
}

// ── 营销活动 handlers（#4-6） ──

func (h *Handler) GetCampaigns(c *gin.Context) {
	response.OK(c, h.repo.GetCampaigns())
}

func (h *Handler) GetCampaign(c *gin.Context) {
	item := h.repo.GetCampaign(c.Param("id"))
	if item == nil {
		response.NotFound(c, "活动不存在")
		return
	}
	response.OK(c, item)
}

func (h *Handler) CreateCampaign(c *gin.Context) {
	var item model.Campaign
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if item.Name == "" {
		response.Fail(c, http.StatusBadRequest, "活动名称不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	item.CreatedBy = user.ID
	if item.OwnerID == "" {
		item.OwnerID = user.ID
		item.OwnerName = user.Name
	}
	if err := h.repo.CreateCampaign(&item); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建失败")
		return
	}
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "create", Icon: "+", Text: fmt.Sprintf("创建营销活动「%s」", item.Name), Time: "刚刚",
	})
	response.Created(c, item)
}

func (h *Handler) UpdateCampaign(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateCampaign(c.Param("id"), updates) {
		response.NotFound(c, "活动不存在")
		return
	}
	response.OK(c, h.repo.GetCampaign(c.Param("id")))
}

func (h *Handler) DeleteCampaign(c *gin.Context) {
	if !h.repo.DeleteCampaign(c.Param("id")) {
		response.NotFound(c, "活动不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetCampaignRegistrations(c *gin.Context) {
	response.OK(c, h.repo.GetCampaignRegistrations(c.Param("id")))
}

func (h *Handler) CreateCampaignRegistration(c *gin.Context) {
	campaignID := c.Param("id")
	if h.repo.GetCampaign(campaignID) == nil {
		response.NotFound(c, "活动不存在")
		return
	}
	var reg model.CampaignRegistration
	if err := c.ShouldBindJSON(&reg); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if reg.ContactName == "" || reg.Phone == "" {
		response.Fail(c, http.StatusBadRequest, "联系人与电话不能为空")
		return
	}
	reg.CampaignID = campaignID
	reg.ImportedLeadID = ""
	if err := h.repo.CreateCampaignRegistration(&reg); err != nil {
		response.Fail(c, http.StatusInternalServerError, "报名失败")
		return
	}
	response.Created(c, reg)
}

func (h *Handler) UpdateCampaignRegistration(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	delete(updates, "importedLeadId") // 导入标记仅由导入接口写入
	if !h.repo.UpdateCampaignRegistration(c.Param("rid"), updates) {
		response.NotFound(c, "报名记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteCampaignRegistration(c *gin.Context) {
	if !h.repo.DeleteCampaignRegistration(c.Param("rid")) {
		response.NotFound(c, "报名记录不存在")
		return
	}
	response.OK(c, nil)
}

// CheckinCampaignRegistration 参会签到（#4：参会→线索评分+15）
func (h *Handler) CheckinCampaignRegistration(c *gin.Context) {
	campaign := h.repo.GetCampaign(c.Param("id"))
	if campaign == nil {
		response.NotFound(c, "活动不存在")
		return
	}
	rid := c.Param("rid")
	regs := h.repo.GetCampaignRegistrations(campaign.ID)
	var reg *model.CampaignRegistration
	for i := range regs {
		if regs[i].ID == rid {
			reg = &regs[i]
			break
		}
	}
	if reg == nil {
		response.NotFound(c, "报名记录不存在")
		return
	}
	h.repo.UpdateCampaignRegistration(rid, map[string]interface{}{
		"attended": true, "checked_in_at": time.Now().Format(maTimeLayout),
	})
	// 已导入线索：签到行为加分（参加活动 +15）
	if reg.ImportedLeadID != "" {
		if lead := h.repo.GetLead(reg.ImportedLeadID); lead != nil {
			h.recordBehaviorInternal(lead, "event_attend", "活动签到: "+campaign.Name)
		}
	}
	response.OK(c, nil)
}

// campaignTypeToLeadSource 活动类型 → 线索二级来源
func campaignTypeToLeadSource(t string) string {
	switch t {
	case "webinar", "exhibition", "salon", "content", "ad":
		return t
	case "outbound":
		return "outbound"
	}
	return t
}

// ImportCampaignLeads 一键导入报名者为线索（#4-6：报名→线索；幂等 + 查重）
func (h *Handler) ImportCampaignLeads(c *gin.Context) {
	campaign := h.repo.GetCampaign(c.Param("id"))
	if campaign == nil {
		response.NotFound(c, "活动不存在")
		return
	}
	user := c.MustGet("user").(*model.User)
	imported, skipped := h.importCampaignLeadsInternal(campaign)
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "create", Icon: "⇪", Text: fmt.Sprintf("活动「%s」导入线索 %d 条（跳过 %d）", campaign.Name, imported, skipped), Time: "刚刚",
	})
	response.OK(c, gin.H{"imported": imported, "skipped": skipped})
}

// importCampaignLeadsInternal 活动报名→线索导入（手动与调度器共用；imported_lead_id 幂等）
func (h *Handler) importCampaignLeadsInternal(campaign *model.Campaign) (int, int) {
	imported, skipped := 0, 0
	for _, reg := range h.repo.GetCampaignRegistrations(campaign.ID) {
		if reg.ImportedLeadID != "" {
			skipped++
			continue
		}
		// 查重（#18）：已存在则仅建立关联
		if dup, exists := h.repo.CheckLeadDuplicate(reg.Phone, reg.Company); exists && len(dup) > 0 {
			h.repo.UpdateCampaignRegistration(reg.ID, map[string]interface{}{"imported_lead_id": dup[0].ID})
			skipped++
			continue
		}
		lead := model.Lead{
			ID:              fmt.Sprintf("lead-%d", time.Now().UnixNano()+int64(imported)),
			CompanyName:     reg.Company,
			ContactName:     reg.ContactName,
			Phone:           reg.Phone,
			Email:           reg.Email,
			SourcePrimary:   "market",
			SourceSecondary: campaignTypeToLeadSource(campaign.Type),
			SourceActivity:  campaign.Name,
			Status:          "new",
			CreatedAt:       time.Now().Format("2006-01-02"),
			UpdatedAt:       time.Now().Format("2006-01-02"),
		}
		if lead.CompanyName == "" {
			lead.CompanyName = reg.ContactName + "（" + campaign.Name + "）"
		}
		if err := h.repo.CreateLead(lead); err != nil {
			continue
		}
		h.repo.UpdateCampaignRegistration(reg.ID, map[string]interface{}{"imported_lead_id": lead.ID})
		created := h.repo.GetLead(lead.ID)
		if created != nil {
			h.rescoreLead(created, "活动导入初始评分")
			if reg.Attended {
				h.recordBehaviorInternal(created, "event_attend", "参加活动: "+campaign.Name)
			}
			h.checkAndMarkMQL(created)
		}
		imported++
	}
	return imported, skipped
}

// ── 配置 / 规则 handlers ──

func (h *Handler) GetMAConfig(c *gin.Context) {
	response.OK(c, h.repo.GetMAConfig())
}

func (h *Handler) UpdateMAConfig(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	delete(updates, "id")
	if !h.repo.UpdateMAConfig(updates) {
		response.Fail(c, http.StatusInternalServerError, "更新失败")
		return
	}
	response.OK(c, h.repo.GetMAConfig())
}

func (h *Handler) GetLeadScoreRules(c *gin.Context) {
	response.OK(c, h.repo.GetLeadScoreRules())
}

func (h *Handler) CreateLeadScoreRule(c *gin.Context) {
	var rule model.LeadScoreRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if rule.Kind != "attribute" && rule.Kind != "behavior" {
		response.Fail(c, http.StatusBadRequest, "规则类型必须为 attribute 或 behavior")
		return
	}
	if rule.Name == "" || rule.Field == "" {
		response.Fail(c, http.StatusBadRequest, "规则名称与字段不能为空")
		return
	}
	if err := h.repo.CreateLeadScoreRule(&rule); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建失败")
		return
	}
	response.Created(c, rule)
}

func (h *Handler) UpdateLeadScoreRule(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateLeadScoreRule(c.Param("id"), updates) {
		response.NotFound(c, "规则不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteLeadScoreRule(c *gin.Context) {
	if !h.repo.DeleteLeadScoreRule(c.Param("id")) {
		response.NotFound(c, "规则不存在")
		return
	}
	response.OK(c, nil)
}

// RescoreLead 手动触发全量重算评分（规则调整后使用）
func (h *Handler) RescoreLead(c *gin.Context) {
	lead := h.repo.GetLeadOwnedBy(c.Param("id"), h.dataScope(c))
	if lead == nil {
		response.NotFound(c, "线索不存在")
		return
	}
	h.rescoreLead(lead, "手动重算评分")
	response.OK(c, h.repo.GetLead(lead.ID))
}

func (h *Handler) GetLeadAssignRules(c *gin.Context) {
	response.OK(c, h.repo.GetLeadAssignRules(false))
}

func (h *Handler) CreateLeadAssignRule(c *gin.Context) {
	var rule model.LeadAssignRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if rule.Name == "" || rule.Type == "" {
		response.Fail(c, http.StatusBadRequest, "规则名称与类型不能为空")
		return
	}
	switch rule.Type {
	case "round_robin", "load", "region", "industry":
	default:
		response.Fail(c, http.StatusBadRequest, "分配类型必须为 round_robin/load/region/industry")
		return
	}
	if rule.UserIDs == "" {
		rule.UserIDs = "[]"
	}
	if rule.MatchConfig == "" {
		rule.MatchConfig = "{}"
	}
	if err := h.repo.CreateLeadAssignRule(&rule); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建失败")
		return
	}
	response.Created(c, rule)
}

func (h *Handler) UpdateLeadAssignRule(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateLeadAssignRule(c.Param("id"), updates) {
		response.NotFound(c, "规则不存在")
		return
	}
	response.OK(c, h.repo.GetLeadAssignRule(c.Param("id")))
}

func (h *Handler) DeleteLeadAssignRule(c *gin.Context) {
	if !h.repo.DeleteLeadAssignRule(c.Param("id")) {
		response.NotFound(c, "规则不存在")
		return
	}
	response.OK(c, nil)
}

// ── 行为追踪 handlers（#38/#39） ──

func (h *Handler) GetLeadBehaviors(c *gin.Context) {
	response.OK(c, h.repo.GetLeadBehaviors(c.Param("id")))
}

// recordBehaviorInternal 行为记录统一入口：写事件 → 加分 → 高意向触发提醒 → 行为触发培育
func (h *Handler) recordBehaviorInternal(lead *model.Lead, behaviorType, detail string) int {
	behavior := &model.LeadBehavior{
		LeadID: lead.ID, Type: behaviorType, Detail: detail, Points: h.repo.BehaviorPoints(behaviorType),
	}
	score, err := h.repo.RecordScoredLeadBehavior(behavior)
	if err != nil {
		log.Printf("[MA] record behavior for %s: %v", lead.ID, err)
		return 0
	}
	points := behavior.Points
	// 评分与历史已在同一事务提交，此处仅运行分级/MQL/培育副作用。
	lead.Score = score
	h.applyLeadScoreChange(lead, score, "行为加分: "+behaviorType)
	// 触发规则（#39）：高意向行为即时通知负责人
	if (behaviorType == "pricing_view" || behaviorType == "inquiry") && lead.OwnerID != "" {
		h.notifyUser(lead.OwnerID, "lead", "P1",
			"线索高意向行为提醒",
			fmt.Sprintf("线索「%s」发生高意向行为（%s），建议立即跟进", lead.CompanyName, behaviorType),
			"/leads/"+lead.ID, lead.ID, "lead")
	}
	h.autoEnrollByBehavior(lead, behaviorType)
	return points
}

func (h *Handler) RecordLeadBehavior(c *gin.Context) {
	lead := h.repo.GetLeadOwnedBy(c.Param("id"), h.dataScope(c))
	if lead == nil {
		response.NotFound(c, "线索不存在")
		return
	}
	var req struct {
		Type   string `json:"type" binding:"required"`
		Detail string `json:"detail"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误：type 必填")
		return
	}
	points := h.recordBehaviorInternal(lead, req.Type, req.Detail)
	response.Created(c, gin.H{"points": points, "score": lead.Score, "grade": lead.Grade})
}

func (h *Handler) GetLeadScoreHistory(c *gin.Context) {
	response.OK(c, h.repo.GetLeadScoreHistory(c.Param("id")))
}

// ── MQL / BANT-SQL / 交接（#40-44） ──

// ConfirmLeadMQL SDR 手动确认 MQL（自动规则未覆盖场景）
func (h *Handler) ConfirmLeadMQL(c *gin.Context) {
	lead := h.repo.GetLeadOwnedBy(c.Param("id"), h.dataScope(c))
	if lead == nil {
		response.NotFound(c, "线索不存在")
		return
	}
	if lead.MQLStatus == "mql" {
		response.Fail(c, http.StatusBadRequest, "该线索已是 MQL")
		return
	}
	now := time.Now().Format(maTimeLayout)
	h.repo.UpdateLead(lead.ID, map[string]interface{}{"mql_status": "mql", "mql_at": now})
	lead.MQLStatus, lead.MQLAt = "mql", now
	user := c.MustGet("user").(*model.User)
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "update", Icon: "★", Text: fmt.Sprintf("确认线索「%s」为 MQL", lead.CompanyName), Time: "刚刚",
	})
	response.OK(c, lead)
}

// ConfirmLeadBANT BANT 四项确认（#41）：budget有 + need明确 + authority有角色 + timeline有期限 → SQL
func (h *Handler) ConfirmLeadBANT(c *gin.Context) {
	lead := h.repo.GetLeadOwnedBy(c.Param("id"), h.dataScope(c))
	if lead == nil {
		response.NotFound(c, "线索不存在")
		return
	}
	var bant map[string]string
	if err := c.ShouldBindJSON(&bant); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	qualified := bant["budget"] == "有" &&
		bant["need"] == "明确" &&
		bant["authority"] != "" &&
		(bant["timeline"] == "3月内" || bant["timeline"] == "6月内")
	updates := map[string]interface{}{"bant": bant}
	if qualified && lead.SQLStatus != "sql" {
		now := time.Now().Format(maTimeLayout)
		updates["sql_status"] = "sql"
		updates["sql_at"] = now
		lead.SQLStatus, lead.SQLAt = "sql", now
		h.notifyUser(lead.OwnerID, "nurture", "P1",
			"线索通过 BANT 判定（SQL）",
			fmt.Sprintf("线索「%s」BANT 四项达标，已标记 SQL，请推进商机", lead.CompanyName),
			"/leads/"+lead.ID, lead.ID, "lead")
	}
	h.repo.UpdateLead(lead.ID, updates)
	lead.Bant = bant
	response.OK(c, gin.H{"qualified": qualified, "lead": h.repo.GetLead(lead.ID)})
}

// buildHandoffSnapshot 交接单培育历史快照（#42：附培育历史+画像）
func (h *Handler) buildHandoffSnapshot(lead *model.Lead) string {
	snapshot := map[string]interface{}{
		"company":     lead.CompanyName,
		"contact":     lead.ContactName,
		"score":       lead.Score,
		"grade":       lead.Grade,
		"industry":    lead.Industry,
		"demand":      lead.Demand,
		"source":      lead.SourcePrimary + "/" + lead.SourceSecondary,
		"behaviors":   h.repo.GetLeadBehaviors(lead.ID),
		"scoreHistory": h.repo.GetLeadScoreHistory(lead.ID),
		"followUps":   lead.FollowUps,
	}
	b, _ := json.Marshal(snapshot)
	return string(b)
}

func (h *Handler) GetLeadHandoffs(c *gin.Context) {
	response.OK(c, h.repo.GetLeadHandoffs(c.Query("leadId")))
}

// CreateLeadHandoff 发起 MQL→SQL 交接（#42）
func (h *Handler) CreateLeadHandoff(c *gin.Context) {
	lead := h.repo.GetLeadOwnedBy(c.Param("id"), h.dataScope(c))
	if lead == nil {
		response.NotFound(c, "线索不存在")
		return
	}
	if lead.MQLStatus != "mql" {
		response.Fail(c, http.StatusBadRequest, "仅 MQL 线索可发起交接")
		return
	}
	if h.repo.GetPendingHandoffForLead(lead.ID) != nil {
		response.Fail(c, http.StatusBadRequest, "该线索已有待确认交接单")
		return
	}
	var req struct {
		ToUserID   string `json:"toUserId" binding:"required"`
		ToUserName string `json:"toUserName"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误：toUserId 必填")
		return
	}
	toUser := h.repo.GetUserByID(req.ToUserID)
	if toUser == nil {
		response.Fail(c, http.StatusBadRequest, "接收销售不存在")
		return
	}
	user := c.MustGet("user").(*model.User)
	handoff := model.LeadHandoff{
		LeadID:       lead.ID,
		FromUserID:   user.ID,
		FromUserName: user.Name,
		ToUserID:     toUser.ID,
		ToUserName:   toUser.Name,
		Status:       "pending",
		Snapshot:     h.buildHandoffSnapshot(lead),
	}
	if err := h.repo.CreateLeadHandoff(&handoff); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建交接单失败")
		return
	}
	h.notifyUser(toUser.ID, "nurture", "P1",
		"您有新的 MQL 线索交接单",
		fmt.Sprintf("线索「%s」已交接给您，请 24h 内确认接收", lead.CompanyName),
		"/leads/"+lead.ID, lead.ID, "lead")
	response.Created(c, handoff)
}

func (h *Handler) getHandoffAndActor(c *gin.Context) (*model.LeadHandoff, *model.User) {
	handoff := h.repo.GetLeadHandoff(c.Param("id"))
	if handoff == nil {
		response.NotFound(c, "交接单不存在")
		return nil, nil
	}
	return handoff, c.MustGet("user").(*model.User)
}

// AcceptLeadHandoff 销售确认接收（#43）：线索归属转至接收销售
func (h *Handler) AcceptLeadHandoff(c *gin.Context) {
	handoff, user := h.getHandoffAndActor(c)
	if handoff == nil {
		return
	}
	if handoff.Status != "pending" {
		response.Fail(c, http.StatusBadRequest, "交接单已处理")
		return
	}
	if handoff.ToUserID != user.ID && !user.IsAdmin {
		response.Fail(c, http.StatusForbidden, "仅接收销售本人可确认")
		return
	}
	if err := h.repo.Transaction(func(tx *repository.Repository) error {
		if !tx.AssignLead(handoff.LeadID, handoff.ToUserID, handoff.ToUserName) {
			return fmt.Errorf("线索已关闭、转化或分配失败")
		}
		if !tx.UpdateLeadHandoff(handoff.ID, map[string]interface{}{"status": "accepted"}) {
			return fmt.Errorf("交接确认失败")
		}
		return nil
	}); err != nil {
		response.Fail(c, http.StatusConflict, err.Error())
		return
	}
	if lead := h.repo.GetLead(handoff.LeadID); lead != nil {
		h.repo.UpdateLead(lead.ID, map[string]interface{}{"sql_status": lead.SQLStatus})
		h.notifyUser(handoff.FromUserID, "nurture", "P2",
			"交接单已接收",
			fmt.Sprintf("线索「%s」交接已被 %s 接收", lead.CompanyName, handoff.ToUserName),
			"/leads/"+lead.ID, lead.ID, "lead")
	}
	response.OK(c, nil)
}

// ReturnLeadHandoff 销售退回（#43/#44）：原因必填，回到市场审核
func (h *Handler) ReturnLeadHandoff(c *gin.Context) {
	handoff, user := h.getHandoffAndActor(c)
	if handoff == nil {
		return
	}
	if handoff.Status != "pending" {
		response.Fail(c, http.StatusBadRequest, "交接单已处理")
		return
	}
	if handoff.ToUserID != user.ID && !user.IsAdmin {
		response.Fail(c, http.StatusForbidden, "仅接收销售本人可退回")
		return
	}
	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "退回原因必填")
		return
	}
	h.repo.UpdateLeadHandoff(handoff.ID, map[string]interface{}{"status": "returned", "reason": req.Reason})
	h.notifyUser(handoff.FromUserID, "nurture", "P1",
		"交接单被退回",
		fmt.Sprintf("线索交接被 %s 退回，原因：%s", handoff.ToUserName, req.Reason),
		"/leads/"+handoff.LeadID, handoff.LeadID, "lead")
	response.OK(c, nil)
}

// ResolveLeadHandoff 市场审核退回单（#44）：renurture=重新培育 / close=关闭线索
func (h *Handler) ResolveLeadHandoff(c *gin.Context) {
	handoff, user := h.getHandoffAndActor(c)
	if handoff == nil {
		return
	}
	if handoff.Status != "returned" {
		response.Fail(c, http.StatusBadRequest, "仅退回状态的交接单可审核")
		return
	}
	if handoff.FromUserID != user.ID && !user.IsAdmin {
		response.Fail(c, http.StatusForbidden, "仅交接发起方（市场）可审核退回")
		return
	}
	var req struct {
		Action string `json:"action" binding:"required"` // renurture / close
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误：action 必填")
		return
	}
	lead := h.repo.GetLead(handoff.LeadID)
	switch req.Action {
	case "renurture":
		h.repo.UpdateLeadHandoff(handoff.ID, map[string]interface{}{"status": "renurtured"})
		if lead != nil {
			h.repo.UpdateLead(lead.ID, map[string]interface{}{"owner_id": "", "owner": "", "status": "new", "pooled_at": time.Now().Format("2006-01-02")})
			lead.OwnerID, lead.Status = "", "new"
			h.autoEnrollNurture(lead)
		}
	case "close":
		h.repo.UpdateLeadHandoff(handoff.ID, map[string]interface{}{"status": "closed"})
		if lead != nil {
			h.repo.UpdateLead(lead.ID, map[string]interface{}{"status": "closed", "close_reason": "退回审核：线索不合格"})
		}
	default:
		response.Fail(c, http.StatusBadRequest, "action 必须为 renurture 或 close")
		return
	}
	response.OK(c, nil)
}

// ── 培育流程 handlers（#32/#46） ──

func (h *Handler) GetNurtureFlows(c *gin.Context) {
	flows := h.repo.GetNurtureFlows(false)
	type flowView struct {
		model.NurtureFlow
		StepsParsed []nurtureStep `json:"stepsParsed"`
	}
	out := make([]flowView, 0, len(flows))
	for _, f := range flows {
		out = append(out, flowView{NurtureFlow: f, StepsParsed: parseNurtureSteps(f.Steps)})
	}
	response.OK(c, out)
}

func (h *Handler) CreateNurtureFlow(c *gin.Context) {
	var flow model.NurtureFlow
	if err := c.ShouldBindJSON(&flow); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if flow.Name == "" || flow.TriggerType == "" {
		response.Fail(c, http.StatusBadRequest, "流程名称与触发类型不能为空")
		return
	}
	switch flow.TriggerType {
	case "grade_warm", "grade_cold", "score", "behavior", "manual":
	default:
		response.Fail(c, http.StatusBadRequest, "触发类型必须为 grade_warm/grade_cold/score/behavior/manual")
		return
	}
	if steps := parseNurtureSteps(flow.Steps); len(steps) == 0 {
		response.Fail(c, http.StatusBadRequest, "至少需要一个培育步骤")
		return
	}
	user := c.MustGet("user").(*model.User)
	flow.CreatedBy = user.ID
	if err := h.repo.CreateNurtureFlow(&flow); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建失败")
		return
	}
	response.Created(c, flow)
}

func (h *Handler) UpdateNurtureFlow(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if stepsRaw, ok := updates["steps"]; ok {
		b, _ := json.Marshal(stepsRaw)
		if len(parseNurtureSteps(string(b))) == 0 {
			response.Fail(c, http.StatusBadRequest, "至少需要一个培育步骤")
			return
		}
	}
	if !h.repo.UpdateNurtureFlow(c.Param("id"), updates) {
		response.NotFound(c, "流程不存在")
		return
	}
	response.OK(c, h.repo.GetNurtureFlow(c.Param("id")))
}

func (h *Handler) DeleteNurtureFlow(c *gin.Context) {
	if !h.repo.DeleteNurtureFlow(c.Param("id")) {
		response.NotFound(c, "流程不存在")
		return
	}
	response.OK(c, nil)
}

// EnrollNurtureFlow 手动将线索纳入培育（trigger_type=manual 或强制纳入）
func (h *Handler) EnrollNurtureFlow(c *gin.Context) {
	flow := h.repo.GetNurtureFlow(c.Param("id"))
	if flow == nil {
		response.NotFound(c, "流程不存在")
		return
	}
	var req struct {
		LeadID string `json:"leadId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误：leadId 必填")
		return
	}
	lead := h.repo.GetLeadOwnedBy(req.LeadID, h.dataScope(c))
	if lead == nil {
		response.NotFound(c, "线索不存在")
		return
	}
	if !h.enrollLeadIntoFlow(lead, flow, "手动纳入") {
		response.Fail(c, http.StatusBadRequest, "线索已在培育中或已转化/关闭")
		return
	}
	response.Created(c, h.repo.GetActiveNurtureExecution(lead.ID))
}

func (h *Handler) GetNurtureExecutions(c *gin.Context) {
	items := h.repo.GetNurtureExecutions(c.Query("flowId"), c.Query("leadId"), c.Query("status"))
	leadByID := map[string]model.Lead{}
	for _, l := range h.repo.GetAllLeadsRaw() {
		leadByID[l.ID] = l
	}
	type execView struct {
		model.NurtureExecution
		LeadCompany string `json:"leadCompany"`
		FlowName    string `json:"flowName"`
	}
	out := make([]execView, 0, len(items))
	for _, e := range items {
		v := execView{NurtureExecution: e, LeadCompany: leadByID[e.LeadID].CompanyName}
		if f := h.repo.GetNurtureFlow(e.FlowID); f != nil {
			v.FlowName = f.Name
		}
		out = append(out, v)
	}
	response.OK(c, out)
}

// RunNurtureExecution 手动推进到期步骤（演示/调试用；正常由调度器推进）
func (h *Handler) RunNurtureExecution(c *gin.Context) {
	exec := h.repo.GetNurtureExecution(c.Param("id"))
	if exec == nil {
		response.NotFound(c, "执行记录不存在")
		return
	}
	if exec.Status != "scheduled" {
		response.Fail(c, http.StatusBadRequest, "该执行已结束")
		return
	}
	h.executeNurtureStep(exec)
	response.OK(c, h.repo.GetNurtureExecution(exec.ID))
}

// ── 培育漏斗与渠道 CAC（#29/#45） ──

func (h *Handler) GetNurtureAnalytics(c *gin.Context) {
	stats := h.repo.NurtureFunnelStats()
	// 渠道成本与 CAC（#29）：活动成本按二级来源归集
	costs := h.repo.CampaignCostBySource()
	leads := h.repo.GetAllLeadsRaw()
	leadCountBySecondary := map[string]int{}
	convertedBySecondary := map[string]int{}
	for _, l := range leads {
		src := l.SourceSecondary
		if src == "" {
			continue
		}
		leadCountBySecondary[src]++
		if l.Status == "converted" {
			convertedBySecondary[src]++
		}
	}
	type costRow struct {
		Channel        string  `json:"channel"`
		Cost           float64 `json:"cost"`
		LeadCount      int     `json:"leadCount"`
		ConvertedCount int     `json:"convertedCount"`
		CAC            float64 `json:"cac"` // 获客成本 = 渠道投入 / 转化数
	}
	var costRows []costRow
	for ch, cost := range costs {
		row := costRow{Channel: ch, Cost: cost, LeadCount: leadCountBySecondary[ch], ConvertedCount: convertedBySecondary[ch]}
		if row.ConvertedCount > 0 {
			row.CAC = float64(int(cost/float64(row.ConvertedCount)*100)) / 100
		}
		costRows = append(costRows, row)
	}
	sort.Slice(costRows, func(i, j int) bool { return costRows[i].Cost > costRows[j].Cost })
	stats["channelCosts"] = costRows
	response.OK(c, stats)
}

// GetChannelLedger 渠道台账（#21：#1-6/#10-12/#9·#14 获客渠道全景）
// 每个渠道：对应事项、活动数、预算/成本、线索数、转化数、转化率、CAC
func (h *Handler) GetChannelLedger(c *gin.Context) {
	type channelDef struct {
		Key  string `json:"key"`
		Name string `json:"name"`
		Item string `json:"item"`
	}
	defs := []channelDef{
		{"ad", "线上广告投放", "#1"},
		{"content", "内容营销获客", "#2"},
		{"seo_sem", "SEO/SEM 自然流量", "#3"},
		{"webinar", "线上研讨会/直播获客", "#4"},
		{"exhibition", "线下展会/峰会获客", "#5"},
		{"salon", "沙龙/路演获客", "#6"},
		{"partner", "合作伙伴推荐", "#7"},
		{"referral", "老客户转介绍", "#8"},
		{"social", "社交媒体获客", "#10"},
		{"outbound", "电话外呼 Outbound", "#11"},
		{"edm", "邮件营销 EDM", "#12"},
		{"directory", "名录资源（协会/政府/报告）", "#9/#14"},
	}

	leadBySecondary := map[string]int{}
	convertedBySecondary := map[string]int{}
	for _, l := range h.repo.GetAllLeadsRaw() {
		if l.Status == "closed" {
			continue
		}
		src := l.SourceSecondary
		if src == "" {
			src = l.SourcePrimary
		}
		if src == "" {
			continue
		}
		leadBySecondary[src]++
		if l.Status == "converted" {
			convertedBySecondary[src]++
		}
	}

	type ledgerRow struct {
		Key           string  `json:"key"`
		Name          string  `json:"name"`
		Item          string  `json:"item"`
		CampaignCount int     `json:"campaignCount"`
		Budget        float64 `json:"budget"`
		Cost          float64 `json:"cost"`
		LeadCount     int     `json:"leadCount"`
		Converted     int     `json:"converted"`
		ConvRate      float64 `json:"conversionRate"`
		CAC           float64 `json:"cac"`
	}
	rows := []ledgerRow{}
	for _, d := range defs {
		row := ledgerRow{
			Key:       d.Key,
			Name:      d.Name,
			Item:      d.Item,
			LeadCount: leadBySecondary[d.Key],
			Converted: convertedBySecondary[d.Key],
		}
		for _, cp := range h.repo.GetCampaigns() {
			if cp.Type == d.Key && cp.Status != "cancelled" {
				row.CampaignCount++
				row.Budget += cp.Budget
				row.Cost += cp.Cost
			}
		}
		if row.LeadCount > 0 {
			row.ConvRate = float64(int(float64(row.Converted)/float64(row.LeadCount)*1000+0.5)) / 10
		}
		if row.Converted > 0 {
			row.CAC = float64(int(row.Cost/float64(row.Converted)*100+0.5)) / 100
		}
		rows = append(rows, row)
	}
	response.OK(c, gin.H{"channels": rows})
}
