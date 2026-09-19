package handler

import (
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 阶段 6 报价方案补强（2026-08-10）
// #191 报价单 PDF 排版（打印版 HTML）/ #192 客户阅读跟踪
// #179 竞品报价对标 / #201 报价 PPT 大纲 / #203 ROI 计算器
// ═══════════════════════════════════════════

// ── #191 报价单 PDF 排版：生成正式排版打印版 HTML（浏览器打印即可得 PDF） ──

func (h *Handler) GetQuotationPDFHTML(c *gin.Context) {
	quot := h.repo.GetQuotation(c.Param("id"))
	if quot == nil {
		response.NotFound(c, "报价单不存在")
		return
	}
	items := h.repo.GetQuotationItems(quot.ID)

	// 明细按分类分组（软件/硬件/服务/其他/定制）
	categoryOrder := []string{"software", "hardware", "service", "other", "custom"}
	categoryLabel := map[string]string{"software": "软件产品", "hardware": "硬件设备", "service": "实施与服务", "other": "其他", "custom": "定制项"}
	grouped := map[string][]model.QuotationItem{}
	for _, it := range items {
		cat := it.ItemCategory
		if _, ok := categoryLabel[cat]; !ok {
			cat = "other"
		}
		grouped[cat] = append(grouped[cat], it)
	}

	esc := html.EscapeString
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8">
<title>` + esc(firstNonEmpty(quot.Title, quot.QuotNumber)) + `</title>
<style>
@page { size: A4; margin: 18mm 16mm; }
body { font-family: "PingFang SC","Microsoft YaHei",sans-serif; color:#1f2937; font-size:12px; line-height:1.6; margin:0; padding:32px; }
.header { display:flex; justify-content:space-between; border-bottom:3px solid #2563eb; padding-bottom:12px; }
.brand { font-size:22px; font-weight:700; color:#2563eb; }
.brand small { display:block; font-size:11px; color:#6b7280; font-weight:400; margin-top:2px; }
.doc-meta { text-align:right; font-size:11px; color:#6b7280; }
h1 { font-size:18px; text-align:center; margin:20px 0 4px; letter-spacing:8px; }
h2 { font-size:13px; color:#2563eb; border-left:4px solid #2563eb; padding-left:8px; margin:22px 0 8px; }
.info-grid { display:grid; grid-template-columns:1fr 1fr; gap:4px 24px; font-size:12px; }
.info-grid .k { color:#6b7280; display:inline-block; width:70px; }
table { width:100%; border-collapse:collapse; margin-top:6px; }
th, td { border:1px solid #d1d5db; padding:6px 8px; text-align:left; }
th { background:#eff6ff; color:#1e40af; font-weight:600; }
.num { text-align:right; font-variant-numeric:tabular-nums; }
.cat-row td { background:#f9fafb; font-weight:600; }
.total-table td { border:none; padding:3px 8px; }
.total-table .final td { border-top:2px solid #2563eb; font-size:15px; font-weight:700; color:#1e40af; }
.text-block { white-space:pre-wrap; background:#f9fafb; border:1px solid #e5e7eb; border-radius:4px; padding:8px 12px; min-height:20px; }
.sign { display:flex; justify-content:space-between; margin-top:48px; page-break-inside:avoid; }
.sign-box { width:44%; }
.sign-line { border-bottom:1px solid #9ca3af; height:36px; margin-top:24px; }
.footer { margin-top:32px; text-align:center; color:#9ca3af; font-size:10px; border-top:1px solid #e5e7eb; padding-top:8px; }
@media print { body { padding:0; } }
</style></head><body>`)

	fmt.Fprintf(&b, `<div class="header"><div class="brand">LTC 科技有限公司<small>地址：北京市海淀区示例园区 · 电话：010-00000000</small></div>
<div class="doc-meta">报价单编号：<b>%s</b><br>版本：V%d<br>报价日期：%s<br>有效期至：%s</div></div>`,
		esc(firstNonEmpty(quot.QuotNumber, quot.ID)), quot.Version,
		esc(firstNonEmpty(quot.CreatedAt, "-")), esc(firstNonEmpty(quot.ValidUntil, "-")))

	fmt.Fprintf(&b, `<h1>报 价 单</h1><p style="text-align:center;color:#6b7280;margin:0 0 8px">%s</p>`, esc(firstNonEmpty(quot.Title, "")))

	fmt.Fprintf(&b, `<div class="info-grid">
<div><span class="k">客户名称</span>%s</div><div><span class="k">负责人</span>%s</div>
<div><span class="k">付款方式</span>%s</div><div><span class="k">报价状态</span>%s</div>
</div>`, esc(firstNonEmpty(quot.CustomerName, "-")), esc(firstNonEmpty(quot.OwnerName, "-")),
		esc(firstNonEmpty(quot.PaymentTerms, "-")), esc(quot.Status))

	b.WriteString(`<h2>报价明细</h2><table><tr><th style="width:34px">#</th><th>名称</th><th>规格说明</th><th class="num">数量</th><th>单位</th><th class="num">单价（元）</th><th class="num">小计（元）</th></tr>`)
	seq := 0
	for _, cat := range categoryOrder {
		list, ok := grouped[cat]
		if !ok {
			continue
		}
		catSub := 0.0
		for _, it := range list {
			catSub += it.Subtotal
		}
		fmt.Fprintf(&b, `<tr class="cat-row"><td colspan="7">%s（小计 ¥%.2f）</td></tr>`, categoryLabel[cat], catSub)
		for _, it := range list {
			seq++
			fmt.Fprintf(&b, `<tr><td>%d</td><td>%s</td><td>%s</td><td class="num">%.0f</td><td>%s</td><td class="num">%.2f</td><td class="num">%.2f</td></tr>`,
				seq, esc(it.ItemName), esc(it.Specification), it.Quantity, esc(it.Unit), it.UnitPrice, it.Subtotal)
		}
	}
	if seq == 0 {
		b.WriteString(`<tr><td colspan="7" style="text-align:center;color:#9ca3af">暂无明细</td></tr>`)
	}
	b.WriteString(`</table>`)

	fmt.Fprintf(&b, `<table class="total-table" style="width:320px;margin-left:auto"><tr><td>合计金额</td><td class="num">¥%.2f</td></tr>
<tr><td>折扣</td><td class="num">%.2f%%</td></tr>
<tr><td>折后金额</td><td class="num">¥%.2f</td></tr>
<tr><td>税率/税额</td><td class="num">%.2f%% / ¥%.2f</td></tr>
<tr class="final"><td>最终报价</td><td class="num">¥%.2f</td></tr></table>`,
		quot.TotalAmount, quot.DiscountRate, quot.FinalAmount, quot.TaxRate, quot.TaxAmount, quot.FinalAmount+quot.TaxAmount)

	writeBlock := func(title, content string) {
		b.WriteString(`<h2>` + title + `</h2><div class="text-block">` + esc(firstNonEmpty(content, "—")) + `</div>`)
	}
	writeBlock("报价范围（包含）", quot.ScopeIncluded)
	writeBlock("报价范围（不包含）", quot.ScopeExcluded)
	writeBlock("报价假设", quot.Assumptions)
	if quot.Notes != "" {
		writeBlock("备注", quot.Notes)
	}

	b.WriteString(`<div class="sign"><div class="sign-box"><b>甲方（客户）</b>：` + esc(firstNonEmpty(quot.CustomerName, "")) +
		`<div class="sign-line"></div><p style="color:#9ca3af">盖章 / 签字 · 日期</p></div>
<div class="sign-box"><b>乙方（供方）</b>：LTC 科技有限公司<div class="sign-line"></div><p style="color:#9ca3af">盖章 / 签字 · 日期</p></div></div>`)

	fmt.Fprintf(&b, `<div class="footer">本报价单在有效期内（至 %s）签署方为有效 · 文件编号 %s · 由 LTC CRM 平台生成</div></body></html>`,
		esc(firstNonEmpty(quot.ValidUntil, "未注明")), esc(firstNonEmpty(quot.QuotNumber, quot.ID)))

	if err := h.repo.CreateQuotationReadEvent(&model.QuotationReadEvent{
		ID:          fmt.Sprintf("qre-%d", time.Now().UnixNano()),
		QuotationID: quot.ID,
		EventType:   "viewed",
		Channel:     "print",
		Detail:      "生成/打开打印版报价单",
		IP:          c.ClientIP(),
	}); err != nil {
		log.Printf("[QUOT] 记录打印事件失败: quotation=%s err=%v", quot.ID, err)
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(b.String()))
}

// ── #192 客户阅读跟踪 ──

// TrackQuotationRead 客户经分享链接打开报价单时匿名上报阅读事件
func (h *Handler) TrackQuotationRead(c *gin.Context) {
	qid := c.Param("id")
	if h.repo.GetQuotation(qid) == nil {
		response.NotFound(c, "报价单不存在")
		return
	}
	var req struct {
		EventType    string `json:"eventType"`
		CustomerName string `json:"customerName"`
		Channel      string `json:"channel"`
		Detail       string `json:"detail"`
		Device       string `json:"device"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.EventType == "" {
		req.EventType = "opened"
	}
	if req.Channel == "" {
		req.Channel = "link"
	}
	if req.Device == "" {
		req.Device = c.Request.UserAgent()
		if len(req.Device) > 256 {
			req.Device = req.Device[:256]
		}
	}
	e := model.QuotationReadEvent{
		ID:           fmt.Sprintf("qre-%d", time.Now().UnixNano()),
		QuotationID:  qid,
		EventType:    req.EventType,
		CustomerName: req.CustomerName,
		Channel:      req.Channel,
		Detail:       req.Detail,
		IP:           c.ClientIP(),
		Device:       req.Device,
	}
	if err := h.repo.CreateQuotationReadEvent(&e); err != nil {
		response.Fail(c, http.StatusInternalServerError, "阅读事件记录失败")
		return
	}
	log.Printf("[QUOT] read-track: quotation=%s event=%s channel=%s ip=%s", qid, e.EventType, e.Channel, e.IP)
	response.OK(c, e)
}

// GetQuotationReadEvents 查询报价单阅读轨迹（#192）
func (h *Handler) GetQuotationReadEvents(c *gin.Context) {
	qid := c.Param("id")
	events := h.repo.GetQuotationReadEvents(qid)
	openCount := 0
	lastAt := ""
	for _, e := range events {
		if e.EventType == "opened" || e.EventType == "viewed" {
			openCount++
		}
		if lastAt == "" {
			lastAt = e.CreatedAt.Format("2006-01-02 15:04")
		}
	}
	response.OK(c, gin.H{"items": events, "openCount": openCount, "lastReadAt": lastAt})
}

// ── #179 竞品报价对标分析看板 ──

func (h *Handler) GetCompetitorQuoteInsights(c *gin.Context) {
	compRecords := h.repo.GetAllOpportunityCompetitors()
	quotations := h.repo.GetAllQuotations("")
	closeRecords := h.repo.GetAllCloseRecords()

	// 商机最新报价金额
	latestQuote := map[string]float64{}
	for _, q := range quotations {
		if v, ok := latestQuote[q.OpportunityID]; !ok || q.FinalAmount > 0 && v == 0 {
			latestQuote[q.OpportunityID] = q.FinalAmount
		}
	}
	// 商机关单结果
	closeByOpp := map[string]model.OpportunityCloseRecord{}
	for _, cr := range closeRecords {
		closeByOpp[cr.OpportunityID] = cr
	}

	type row struct {
		Name              string  `json:"name"`
		Encounters        int     `json:"encounters"`
		Wins              int     `json:"wins"`       // 该竞品胜出（我方丢标且败于它）
		Losses            int     `json:"losses"`     // 我方胜出（有该竞品参与的 closed_won）
		AvgEstimatedPrice float64 `json:"avgEstimatedPrice"`
		AvgOurPrice       float64 `json:"avgOurPrice"`
		PriceGapPct       float64 `json:"priceGapPct"` // (我方-竞品)/竞品*100
		WinRatePct        float64 `json:"winRatePct"`  // 对位胜负率
	}
	agg := map[string]*row{}
	var totalEncounters, totalWon, totalLost int
	for _, oc := range compRecords {
		r := agg[oc.CompetitorName]
		if r == nil {
			r = &row{Name: oc.CompetitorName}
			agg[oc.CompetitorName] = r
		}
		r.Encounters++
		totalEncounters++
		if cr, ok := closeByOpp[oc.OpportunityID]; ok {
			switch cr.CloseType {
			case "won":
				r.Losses++
				totalWon++
			case "lost":
				if cr.WonCompetitorName == "" || cr.WonCompetitorName == oc.CompetitorName || oc.IsWinner {
					r.Wins++
				}
				totalLost++
			}
		}
	}

	rows := make([]row, 0, len(agg))
	for _, r := range agg {
		if r.Encounters > 0 {
			priceSum := 0.0
			ourSum := 0.0
			for _, oc := range compRecords {
				if oc.CompetitorName == r.Name && oc.EstimatedPrice > 0 {
					priceSum += oc.EstimatedPrice
				}
			}
			r.AvgEstimatedPrice = priceSum / float64(r.Encounters)
			for _, oc := range compRecords {
				if oc.CompetitorName == r.Name {
					if our := latestQuote[oc.OpportunityID]; our > 0 {
						ourSum += our
					}
				}
			}
			if ourSum > 0 {
				r.AvgOurPrice = ourSum / float64(r.Encounters)
			}
			if r.AvgEstimatedPrice > 0 && r.AvgOurPrice > 0 {
				r.PriceGapPct = (r.AvgOurPrice - r.AvgEstimatedPrice) / r.AvgEstimatedPrice * 100
			}
			decided := r.Wins + r.Losses
			if decided > 0 {
				r.WinRatePct = float64(r.Losses) / float64(decided) * 100 // 我方胜出占比
			}
			rows = append(rows, *r)
		}
	}
	// 按对位数降序
	for i := 0; i < len(rows); i++ {
		for j := i + 1; j < len(rows); j++ {
			if rows[j].Encounters > rows[i].Encounters {
				rows[i], rows[j] = rows[j], rows[i]
			}
		}
	}
	overallWinRate := 0.0
	if totalWon+totalLost > 0 {
		overallWinRate = float64(totalWon) / float64(totalWon+totalLost) * 100
	}
	response.OK(c, gin.H{
		"items":          rows,
		"totalEncounters": totalEncounters,
		"totalWon":        totalWon,
		"totalLost":       totalLost,
		"overallWinRate":  overallWinRate,
	})
}

// ── #201 报价方案 PPT 大纲自动生成（结构化大纲，无真实 PPT 引擎） ──

func (h *Handler) GenerateQuotationPPT(c *gin.Context) {
	quot := h.repo.GetQuotation(c.Param("id"))
	if quot == nil {
		response.NotFound(c, "报价单不存在")
		return
	}
	items := h.repo.GetQuotationItems(quot.ID)
	slides := []pptSlide{}

	slides = append(slides, pptSlide{
		Title: fmt.Sprintf("%s · 报价方案", firstNonEmpty(quot.Title, quot.QuotNumber, "报价方案")),
		Bullets: []string{
			fmt.Sprintf("客户：%s", firstNonEmpty(quot.CustomerName, "客户")),
			fmt.Sprintf("报价编号：%s · 版本 V%d", firstNonEmpty(quot.QuotNumber, quot.ID), quot.Version),
			fmt.Sprintf("有效期：%s", firstNonEmpty(quot.ValidUntil, "未注明")),
		},
	})

	overview := []string{
		fmt.Sprintf("方案总价：¥%.2f（折后 ¥%.2f）", quot.TotalAmount, quot.FinalAmount),
		fmt.Sprintf("商务折扣：%.2f%%", quot.DiscountRate),
	}
	if quot.PricingStrategy != "" {
		overview = append(overview, fmt.Sprintf("定价策略：%s", quot.PricingStrategy))
	}
	if quot.PaymentTerms != "" {
		overview = append(overview, fmt.Sprintf("付款方式：%s", quot.PaymentTerms))
	}
	slides = append(slides, pptSlide{Title: "报价概览", Bullets: overview})

	byCategory := map[string]int{}
	catSum := map[string]float64{}
	for _, it := range items {
		byCategory[it.ItemCategory]++
		catSum[it.ItemCategory] += it.Subtotal
	}
	if len(byCategory) > 0 {
		bullets := []string{}
		for cat, n := range byCategory {
			bullets = append(bullets, fmt.Sprintf("%s：%d 项 · ¥%.2f", cat, n, catSum[cat]))
		}
		slides = append(slides, pptSlide{Title: "方案构成明细", Bullets: bullets})
	}

	if quot.ScopeIncluded != "" || quot.ScopeExcluded != "" {
		bullets := []string{}
		if quot.ScopeIncluded != "" {
			bullets = append(bullets, "范围包含："+truncateForSlide(quot.ScopeIncluded))
		}
		if quot.ScopeExcluded != "" {
			bullets = append(bullets, "范围排除："+truncateForSlide(quot.ScopeExcluded))
		}
		slides = append(slides, pptSlide{Title: "服务范围与边界", Bullets: bullets})
	}

	if roi := h.repo.GetQuotationROICalc(quot.ID); roi != nil && roi.Outputs != "" {
		var outputs map[string]float64
		if json.Unmarshal([]byte(roi.Outputs), &outputs) == nil {
			bullets := []string{
				fmt.Sprintf("预计年化收益：¥%.0f", outputs["annualBenefit"]),
				fmt.Sprintf("投资回收期：%.1f 个月", outputs["paybackMonths"]),
				fmt.Sprintf("3 年 ROI：%.0f%%", outputs["roi3yPct"]),
			}
			slides = append(slides, pptSlide{Title: "客户投资回报（ROI）", Bullets: bullets})
		}
	}

	slides = append(slides, pptSlide{Title: "下一步", Bullets: []string{
		"确认报价范围与商务条款",
		"合同签署与项目启动",
		"感谢聆听",
	}})

	log.Printf("[PPT] generated %d-slide quotation outline for %s (simulated engine)", len(slides), quot.ID)
	response.OK(c, gin.H{"quotationId": quot.ID, "slides": slides})
}

func truncateForSlide(s string) string {
	s = strings.ReplaceAll(s, "\n", "；")
	if len([]rune(s)) > 60 {
		return string([]rune(s)[:60]) + "…"
	}
	return s
}

// ── #203 ROI 计算器（客户视角回报测算） ──

func (h *Handler) GetQuotationROICalc(c *gin.Context) {
	qid := c.Param("id")
	calc := h.repo.GetQuotationROICalc(qid)
	if calc == nil {
		response.OK(c, nil)
		return
	}
	response.OK(c, calc)
}

func (h *Handler) SaveQuotationROICalc(c *gin.Context) {
	quot := h.repo.GetQuotation(c.Param("id"))
	if quot == nil {
		response.NotFound(c, "报价单不存在")
		return
	}
	var inputs struct {
		AnnualSaving    float64 `json:"annualSaving"`    // 年节省成本（元）
		EfficiencyGain  float64 `json:"efficiencyGainPct"` // 效率提升 %
		AnnualRevenue   float64 `json:"annualRevenueBase"` // 年营收/产值基数（元）
		OtherBenefit    float64 `json:"otherBenefit"`    // 其他年化收益（元）
		Years           float64 `json:"years"`           // 测算周期（年）
	}
	if err := c.ShouldBindJSON(&inputs); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if inputs.Years <= 0 {
		inputs.Years = 3
	}

	investment := quot.FinalAmount
	annualBenefit := inputs.AnnualSaving + inputs.AnnualRevenue*inputs.EfficiencyGain/100 + inputs.OtherBenefit
	paybackMonths := 0.0
	if annualBenefit > 0 {
		paybackMonths = investment / annualBenefit * 12
	}
	totalBenefit := annualBenefit * inputs.Years
	roiPct := 0.0
	if investment > 0 {
		roiPct = (totalBenefit - investment) / investment * 100
	}

	inputsJSON, _ := json.Marshal(map[string]interface{}{
		"annualSaving": inputs.AnnualSaving, "efficiencyGainPct": inputs.EfficiencyGain,
		"annualRevenueBase": inputs.AnnualRevenue, "otherBenefit": inputs.OtherBenefit, "years": inputs.Years,
	})
	outputsJSON, _ := json.Marshal(map[string]interface{}{
		"investment": investment, "annualBenefit": annualBenefit,
		"paybackMonths": paybackMonths, "totalBenefit": totalBenefit, "roi3yPct": roiPct,
	})

	user := c.MustGet("user").(*model.User)
	calc := &model.QuotationROICalc{
		ID:          fmt.Sprintf("qrc-%d", time.Now().UnixNano()),
		QuotationID: quot.ID,
		Inputs:      string(inputsJSON),
		Outputs:     string(outputsJSON),
		CreatedBy:   user.Name,
	}
	if err := h.repo.UpsertQuotationROICalc(calc); err != nil {
		response.Fail(c, http.StatusInternalServerError, "保存 ROI 测算失败")
		return
	}
	response.OK(c, h.repo.GetQuotationROICalc(quot.ID))
}
