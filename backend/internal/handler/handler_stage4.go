package handler

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 阶段 4：赢率计算引擎 / 预测 vs 目标 / 关闭与转交审批
// ═══════════════════════════════════════════

// winRateFactor 赢率因子明细项
type winRateFactor struct {
	Name  string  `json:"name"`
	Delta float64 `json:"delta"`
	Note  string  `json:"note"`
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// calcOppWinRate 按阶段基线/BANT/竞品/关键人/重点商机因子计算系统赢率（终端阶段直接 100/0）
func (h *Handler) calcOppWinRate(opp *model.Opportunity) (float64, []winRateFactor) {
	if opp.Stage == "closed_won" {
		return 100, []winRateFactor{{Name: "赢单", Delta: 100, Note: "已关闭：赢单"}}
	}
	if opp.Stage == "closed_lost" {
		return 0, []winRateFactor{{Name: "输单", Delta: 0, Note: "已关闭：输单"}}
	}

	factors := []winRateFactor{}
	base := 20.0
	for _, s := range model.GetOpportunityStages() {
		if s.Key == opp.Stage {
			base = float64(s.Probability)
			break
		}
	}
	factors = append(factors, winRateFactor{Name: "阶段基线", Delta: base, Note: stageLabel(opp.Stage)})

	// BANT 因子：满分 16，基准 8 分，±1.5/分
	if bant := h.repo.GetBANTAssessment(opp.ID); bant != nil {
		delta := round1((float64(bant.TotalScore) - 8) * 1.5)
		factors = append(factors, winRateFactor{Name: "BANT 评估", Delta: delta, Note: fmt.Sprintf("总分 %d/16", bant.TotalScore)})
	} else {
		factors = append(factors, winRateFactor{Name: "BANT 评估", Delta: -10, Note: "未完成 BANT 评估"})
	}

	// 竞品因子：活跃竞品数量与相对站位
	comps := h.repo.GetCompetitors(opp.ID)
	active := 0
	hasLeading, hasLagging := false, false
	for _, cp := range comps {
		if cp.Status != "" && cp.Status != "active" {
			continue
		}
		active++
		switch cp.OurStanding {
		case "leading":
			hasLeading = true
		case "lagging":
			hasLagging = true
		}
	}
	if active > 0 {
		penalty := float64(active * 3)
		if penalty > 9 {
			penalty = 9
		}
		factors = append(factors, winRateFactor{Name: "竞品压力", Delta: -penalty, Note: fmt.Sprintf("%d 个活跃竞品", active)})
		if hasLeading {
			factors = append(factors, winRateFactor{Name: "相对站位", Delta: 3, Note: "存在领先站位"})
		}
		if hasLagging {
			factors = append(factors, winRateFactor{Name: "相对站位", Delta: -3, Note: "存在落后站位"})
		}
	}

	// 关键人 EB 覆盖因子
	if cust := h.repo.GetCustomer(opp.CustomerID); cust != nil {
		hasEB := false
		for _, ct := range cust.Contacts {
			if ct.Status == "left" || ct.Status == "transferred" {
				continue
			}
			for _, r := range ct.EffectiveRoles() {
				if r == "EB" {
					hasEB = true
				}
			}
		}
		if hasEB {
			factors = append(factors, winRateFactor{Name: "关键人覆盖", Delta: 5, Note: "已覆盖经济买家 EB"})
		} else {
			factors = append(factors, winRateFactor{Name: "关键人覆盖", Delta: -5, Note: "未覆盖经济买家 EB"})
		}
	}

	if opp.IsKeyOpp {
		factors = append(factors, winRateFactor{Name: "重点商机", Delta: 3, Note: "已标记重点商机"})
	}

	total := 0.0
	for _, f := range factors {
		total += f.Delta
	}
	if total < 5 {
		total = 5
	}
	if total > 95 {
		total = 95
	}
	return round1(total), factors
}

// recalcWinRate 重算并持久化系统赢率/加权金额/因子明细
func (h *Handler) recalcWinRate(oppID string) {
	opp := h.repo.GetOpportunity(oppID)
	if opp == nil {
		return
	}
	rate, factors := h.calcOppWinRate(opp)
	b, _ := json.Marshal(factors)
	h.repo.UpdateOpportunity(oppID, map[string]interface{}{
		"win_rate_sys":    rate,
		"weighted_amount": round2(float64(opp.Amount) * rate / 100),
		"win_factors":     string(b),
		"updated_at":      time.Now().Format(time.RFC3339),
	})
}

// GetWinRateBreakdown GET /opportunities/:id/win-rate
func (h *Handler) GetWinRateBreakdown(c *gin.Context) {
	id := c.Param("id")
	opp := h.repo.GetOpportunityOwnedBy(id, h.dataScope(c))
	if opp == nil {
		response.NotFound(c, "商机不存在")
		return
	}
	rate, factors := h.calcOppWinRate(opp)
	response.OK(c, map[string]interface{}{
		"winRateSys":     rate,
		"winRateManual":  opp.WinRateManual,
		"probability":    opp.Probability,
		"weightedAmount": round2(float64(opp.Amount) * rate / 100),
		"factors":        factors,
	})
}

// RecalcWinRate POST /opportunities/:id/win-rate/recalc
func (h *Handler) RecalcWinRate(c *gin.Context) {
	id := c.Param("id")
	opp := h.repo.GetOpportunityOwnedBy(id, h.dataScope(c))
	if opp == nil {
		response.NotFound(c, "商机不存在")
		return
	}
	h.recalcWinRate(id)
	response.OK(c, h.repo.GetOpportunityOwnedBy(id, h.dataScope(c)))
}

// ═══════════════════════════════════════════
// 预测 vs 目标打通
// ═══════════════════════════════════════════

// periodRange 解析 SalesTarget.Period（2026-Q3 / 2026-H1 / 2026）为起止日期
func periodRange(periodType, period string) (start, end time.Time, ok bool) {
	parse := func(sep string, months, max int) bool {
		parts := strings.Split(period, sep)
		if len(parts) != 2 {
			return false
		}
		year, err1 := strconv.Atoi(parts[0])
		idx, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil || idx < 1 || idx > max {
			return false
		}
		start = time.Date(year, time.Month((idx-1)*months+1), 1, 0, 0, 0, 0, time.Local)
		end = start.AddDate(0, months, 0).AddDate(0, 0, -1)
		return true
	}
	switch periodType {
	case "quarter":
		return start, end, parse("-Q", 3, 4)
	case "half_year":
		return start, end, parse("-H", 6, 2)
	case "year":
		year, err := strconv.Atoi(period)
		if err != nil {
			return start, end, false
		}
		start = time.Date(year, 1, 1, 0, 0, 0, 0, time.Local)
		end = time.Date(year, 12, 31, 0, 0, 0, 0, time.Local)
		return start, end, true
	}
	return start, end, false
}

// GetForecastVsTargets GET /forecasts-vs-targets?periodType=quarter
func (h *Handler) GetForecastVsTargets(c *gin.Context) {
	periodType := c.DefaultQuery("periodType", "quarter")
	targets, err := h.repo.GetSalesTargets("", periodType, "")
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "加载销售目标失败")
		return
	}
	opps := h.repo.GetOpportunities(repository.AllScope())
	rows := []map[string]interface{}{}
	for _, t := range targets {
		userName := ""
		if u := h.repo.GetUserByID(t.UserID); u != nil {
			userName = u.Name
		}
		start, end, ok := periodRange(t.PeriodType, t.Period)
		pipe, cnt := 0.0, 0
		weighted := 0.0
		won, wonCnt := 0.0, 0
		if ok {
			for _, o := range opps {
				if o.Stage == "closed_lost" || (t.UserID != "" && o.OwnerID != t.UserID) {
					continue
				}
				if o.Stage == "closed_won" {
					if dt, err := parseAnyDate(o.ClosedAt); err == nil && !dt.Before(start) && !dt.After(end) {
						won += o.Amount
						wonCnt++
					}
					continue
				}
				dt, err := parseAnyDate(o.EstimatedCloseDate)
				if err != nil || dt.Before(start) || dt.After(end) {
					continue
				}
				cnt++
				pipe += o.Amount
				rate := o.WinRateSys
				if rate <= 0 {
					rate = float64(stageProb(o.Stage))
				}
				weighted += float64(o.Amount) * rate / 100
			}
		}
		row := map[string]interface{}{
			"targetId":       t.ID,
			"period":         t.Period,
			"periodType":     t.PeriodType,
			"userId":         t.UserID,
			"userName":       userName,
			"revenueTarget":  t.RevenueTarget,
			"orderTarget":    t.OrderTarget,
			"pipelineAmount": pipe,
			"weightedAmount": round2(weighted),
			"wonAmount":      won,
			"wonCount":       wonCnt,
			"oppCount":       cnt,
		}
		if t.RevenueTarget > 0 {
			row["weightedAchievePct"] = round2(weighted / t.RevenueTarget * 100)
			row["wonAchievePct"] = round2(float64(won) / t.RevenueTarget * 100)
		}
		rows = append(rows, row)
	}
	response.OK(c, rows)
}

func stageProb(stage string) int {
	for _, s := range model.GetOpportunityStages() {
		if s.Key == stage {
			return s.Probability
		}
	}
	return 0
}

func parseAnyDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty")
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unparsable: %s", s)
}

// ═══════════════════════════════════════════
// 关闭/转交审批约束
// ═══════════════════════════════════════════

// submitCloseApproval 商机关闭（赢单/输单）提交审批；返回审批单。
// P0-6：流程解析失败时返回错误，调用方不得写入关闭审批状态。
func (h *Handler) submitCloseApproval(opp *model.Opportunity, toStage string, updates map[string]interface{}, user *model.User) (*model.Approval, error) {
	payload := map[string]interface{}{"stage": toStage}
	for _, k := range []string{"closeType", "closeReason", "closedAt", "comment"} {
		if v, ok := updates[k]; ok && v != "" {
			payload[k] = v
		}
	}
	b, _ := json.Marshal(payload)
	name := stageLabel(toStage)
	desc := fmt.Sprintf("%s 申请将商机「%s」（金额 %.0f 元）置为%s", user.Name, opp.Name, opp.Amount, name)
	if cm, ok := updates["comment"].(string); ok && cm != "" {
		desc += "；备注：" + cm
	}
	approval := model.Approval{
		ID:            fmt.Sprintf("appr-%d", time.Now().UnixNano()),
		Title:         fmt.Sprintf("商机%s审批：%s", name, opp.Name),
		Desc:          desc,
		Status:        "pending",
		Type:          "opportunity_stage",
		ResourceID:    opp.ID,
		ResourceType:  "opportunity",
		ApplicantID:   user.ID,
		ApplicantName: user.Name,
		Payload:       string(b),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	if err := h.createApprovalWithFlow(&approval); err != nil {
		return nil, err
	}
	h.repo.UpdateOpportunity(opp.ID, map[string]interface{}{
		"close_approval_id":     approval.ID,
		"close_approval_status": "pending",
	})
	return &approval, nil
}

// submitTransferApproval 负责人转交提交审批。
// P0-6：流程解析失败时返回错误，调用方不得写入转交审批状态。
func (h *Handler) submitTransferApproval(opp *model.Opportunity, newOwnerID string, user *model.User) (*model.Approval, error) {
	ownerName := ""
	if u := h.repo.GetUserByID(newOwnerID); u != nil {
		ownerName = u.Name
	}
	b, _ := json.Marshal(map[string]interface{}{"ownerId": newOwnerID, "owner": ownerName})
	approval := model.Approval{
		ID:            fmt.Sprintf("appr-%d", time.Now().UnixNano()),
		Title:         fmt.Sprintf("商机负责人转交审批：%s", opp.Name),
		Desc:          fmt.Sprintf("%s 申请将商机「%s」负责人由 %s 转交为 %s", user.Name, opp.Name, orDash(opp.Owner), orDash(ownerName)),
		Status:        "pending",
		Type:          "opportunity_transfer",
		ResourceID:    opp.ID,
		ResourceType:  "opportunity",
		ApplicantID:   user.ID,
		ApplicantName: user.Name,
		Payload:       string(b),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	if err := h.createApprovalWithFlow(&approval); err != nil {
		return nil, err
	}
	h.repo.UpdateOpportunity(opp.ID, map[string]interface{}{
		"transfer_approval_id":     approval.ID,
		"transfer_approval_status": "pending",
	})
	return &approval, nil
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// moveStageWithHistory 执行阶段移动并补记阶段历史（审批通过回调与 PUT 阶段变更共用）。
// P1：统一在此校验目标阶段合法性，终端阶段须走审批路径（由调用方先行拦截）。
func (h *Handler) moveStageWithHistory(oppID, toStage, operatorID, operatorName string) error {
	valid := false
	for _, s := range model.GetOpportunityStages() {
		if s.Key == toStage {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("无效的商机阶段：%s", toStage)
	}
	opp := h.repo.GetOpportunity(oppID)
	if opp == nil {
		return fmt.Errorf("商机不存在：%s", oppID)
	}
	fromStage := opp.Stage
	if fromStage == toStage {
		return nil
	}
	for _, stage := range model.GetOpportunityStages() {
		if stage.Key == fromStage && stage.IsTerminal {
			return fmt.Errorf("已关闭商机不能变更阶段：%s", fromStage)
		}
	}
	if !h.repo.MoveOpportunityStage(oppID, toStage) {
		return fmt.Errorf("阶段更新失败")
	}
	now := time.Now().Format(time.RFC3339)
	h.repo.CreateStageHistory(model.OpportunityStageHistory{
		ID:            fmt.Sprintf("sh-%d", time.Now().UnixNano()),
		OpportunityID: oppID,
		FromStage:     fromStage,
		ToStage:       toStage,
		OperatorID:    operatorID,
		OperatorName:  operatorName,
		OperatedAt:    now,
		CreatedAt:     now,
	})
	if toStage == "closed_won" {
		if updated := h.repo.GetOpportunity(oppID); updated != nil {
			h.applyClosedWonCascade(updated)
		}
	}
	h.recalcWinRate(oppID)
	return nil
}
