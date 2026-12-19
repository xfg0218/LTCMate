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
	"ltcmate/internal/service"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 阶段 7（招投标）补强 Handler
// #224 资质证件库台账；AI 招标解读/标书生成（模拟引擎）；
// #229 标书 PPT 大纲；#230 标书打印装订排版 HTML。
// ═══════════════════════════════════════════

// ── #224 资质证件库 ──

func (h *Handler) GetQualifications(c *gin.Context) {
	response.OK(c, h.repo.GetQualifications())
}

func (h *Handler) CreateQualification(c *gin.Context) {
	var q model.Qualification
	if err := c.ShouldBindJSON(&q); err != nil || q.Name == "" {
		response.Fail(c, http.StatusBadRequest, "参数错误：名称必填")
		return
	}
	if err := h.repo.CreateQualification(&q); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建资质失败")
		return
	}
	response.Created(c, q)
}

func (h *Handler) UpdateQualification(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	// H5 并发写互斥：调度器管理的到期提醒阶段禁止 API 直写
	stripProtectedFields(updates,
		"id", "createdAt", "updatedAt",
		"remindStage", // 调度器管理的到期提醒阶段
	)
	if !h.repo.UpdateQualification(c.Param("id"), updates) {
		response.NotFound(c, "资质不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteQualification(c *gin.Context) {
	if !h.repo.DeleteQualification(c.Param("id")) {
		response.NotFound(c, "资质不存在")
		return
	}
	response.OK(c, nil)
}

// ── AI 招标解读（模拟引擎，标注 simulated；真实大模型接入归口 AI 专项） ──

// AIInterpretBid 基于投标项目要素自动生成招标文件解读，写回 interpretation 字段
func (h *Handler) AIInterpretBid(c *gin.Context) {
	p, ok := h.repo.GetBidProject(c.Param("id"))
	if !ok {
		response.NotFound(c, "投标项目不存在")
		return
	}
	log.Printf("[Bid] AI interpret (simulated): id=%s title=%s", p.ID, p.Title)

	keyPoints := fmt.Sprintf("项目名称：%s；招标方式：%s；预算金额 ¥%.0f；投标截止 %s；开标时间 %s；地点 %s。核心交付内容需围绕采购需求编制技术与商务响应，重点关注评分办法中技术分权重与资质加分项。",
		p.Title, firstNonEmpty(p.TenderType, "公开招标"), p.BudgetAmount,
		firstNonEmpty(p.BidDeadline, "待确认"), firstNonEmpty(p.OpenBidTime, "待确认"), firstNonEmpty(p.BidLocation, "待定"))

	quals := h.repo.GetQualifications()
	validCount := 0
	for _, q := range quals {
		if q.Status != "expired" {
			validCount++
		}
	}
	qualification := fmt.Sprintf("常规资格要求：营业执照、依法缴纳税收和社保的证明、无重大违法记录声明；建议核查我方资质库（现有有效资质 %d 项）是否覆盖公告要求的行业资质与体系认证，缺项需在投标截止前完成补办或联合体补强。", validCount)

	risks := "主要风险：① 投标截止临近时材料未齐；② 保证金缴纳/退还衔接；③ 评分办法中的业绩证明不足；④ 偏离表未逐条响应实质性条款可能被判无效标。建议在决策评审阶段逐条确认。"

	interp := map[string]interface{}{
		"keyPoints":     keyPoints,
		"qualification": qualification,
		"risks":         risks,
		"generatedBy":   "simulated-ai",
		"generatedAt":   time.Now().Format(time.RFC3339),
	}

	// L2 AI 增强：尝试真实 LLM 调用，成功则覆盖模拟结果
	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err == nil {
		userPrompt := fmt.Sprintf("项目名称：%s\n招标方式：%s\n预算金额：%.2f万元\n投标截止：%s\n开标时间：%s\n开标地点：%s",
			p.Title, firstNonEmpty(p.TenderType, "公开招标"), p.BudgetAmount,
			firstNonEmpty(p.BidDeadline, "待确认"), firstNonEmpty(p.OpenBidTime, "待确认"), firstNonEmpty(p.BidLocation, "待定"))
		systemPrompt := "你是资深招投标分析专家，擅长解读招标文件并提取关键信息。请以JSON格式输出：{keyPoints, qualification, risks, scoringStrategy}"
		userID := ""
		if u, ok := c.Get("user"); ok {
			userID = u.(*model.User).ID
		}
		if out, aiErr := aiSvc.Chat("bid_gen", "招标AI解读", systemPrompt, userPrompt, p.ID, "bid", userID); aiErr == nil && out != "" {
			// 尝试解析 AI 输出为 JSON，成功则覆盖模拟结果
			var aiResult map[string]interface{}
			if json.Unmarshal([]byte(out), &aiResult) == nil {
				interp = aiResult
				interp["generatedBy"] = "ai"
				interp["generatedAt"] = time.Now().Format(time.RFC3339)
			}
		}
	}

	h.repo.UpdateBidProject(p.ID, map[string]interface{}{"interpretation": interp})
	response.OK(c, interp)
}

// GenerateBidDocOutline 标书编制 PPT 大纲（#229，模拟引擎；章节依据投标要素与资质库生成）
func (h *Handler) GenerateBidDocOutline(c *gin.Context) {
	p, ok := h.repo.GetBidProject(c.Param("id"))
	if !ok {
		response.NotFound(c, "投标项目不存在")
		return
	}
	log.Printf("[Bid] doc outline (simulated): id=%s title=%s", p.ID, p.Title)

	quals := h.repo.GetQualifications()
	qualBullets := make([]string, 0, 4)
	for _, q := range quals {
		if q.Status == "expired" {
			continue
		}
		qualBullets = append(qualBullets, fmt.Sprintf("%s（%s，有效至 %s）", q.Name, firstNonEmpty(q.CertNo, "证书编号待补"), firstNonEmpty(q.ExpireDate, "长期")))
		if len(qualBullets) >= 6 {
			break
		}
	}
	if len(qualBullets) == 0 {
		qualBullets = append(qualBullets, "请先在资质证件库维护公司资质台账")
	}

	respCount := len(h.repo.GetBidResponseItems(p.ID))
	slides := []pptSlide{
		{Title: fmt.Sprintf("投标文件 · %s", p.Title), Bullets: []string{
			fmt.Sprintf("投标人：%s", companyName()),
			fmt.Sprintf("项目编号：%s", p.BidNumber),
			fmt.Sprintf("编制日期：%s", time.Now().Format("2006-01-02")),
		}},
		{Title: "一、投标函与承诺", Bullets: []string{
			fmt.Sprintf("响应招标编号：%s", firstNonEmpty(p.WinNoticeNo, p.BidNumber)),
			fmt.Sprintf("投标报价：¥%.0f", p.BidAmount),
			"承诺完全响应招标文件实质性条款",
		}},
		{Title: "二、项目理解与总体方案", Bullets: []string{
			fmt.Sprintf("项目预算：¥%.0f", p.BudgetAmount),
			fmt.Sprintf("招标方式：%s", firstNonEmpty(p.TenderType, "公开招标")),
			"需求理解 / 建设目标 / 总体架构 / 实施边界",
		}},
		{Title: "三、商务与资质文件", Bullets: qualBullets},
		{Title: "四、技术响应与偏离表", Bullets: []string{
			fmt.Sprintf("已编制应标响应条目：%d 项", respCount),
			"逐条响应实质性条款，偏离项单独说明",
		}},
		{Title: "五、实施计划与服务承诺", Bullets: []string{
			"项目里程碑与人员投入计划",
			"质保期服务与应急响应承诺",
		}},
	}
	result := gin.H{"slides": slides, "generatedBy": "simulated-ai"}

	// L2 AI 增强：尝试真实 LLM 生成大纲
	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err == nil {
		// 构建解读摘要作为 AI 输入
		interpretation := ""
		if kp, ok := p.Interpretation["keyPoints"].(string); ok {
			interpretation = kp
		}
		userPrompt := fmt.Sprintf("招标项目名称：%s\n预算金额：%.2f万元\n解读摘要：%s\n请生成投标文件大纲，包含章节标题和每章要点。",
			p.Title, p.BudgetAmount, interpretation)
		systemPrompt := "你是资深投标方案编写专家，根据招标要求生成投标文件大纲。输出JSON数组：[{chapter, title, points:[...]}]"
		userID := ""
		if u, ok := c.Get("user"); ok {
			userID = u.(*model.User).ID
		}
		if out, aiErr := aiSvc.Chat("bid_gen", "投标大纲AI生成", systemPrompt, userPrompt, p.ID, "bid", userID); aiErr == nil && out != "" {
			var aiOutline interface{}
			if json.Unmarshal([]byte(out), &aiOutline) == nil {
				result["outline"] = aiOutline
				result["generatedBy"] = "ai"
			}
		}
	}

	response.OK(c, result)
}

// GetBidDocPrintHTML 标书打印装订排版页（#230）：A4 打印样式，封面+章节+签署页
func (h *Handler) GetBidDocPrintHTML(c *gin.Context) {
	p, ok := h.repo.GetBidProject(c.Param("id"))
	if !ok {
		response.NotFound(c, "投标项目不存在")
		return
	}
	esc := html.EscapeString
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>投标文件打印版 - ` + esc(p.Title) + `</title><style>`)
	b.WriteString(`@page{size:A4;margin:24mm 18mm}@media print{.no-print{display:none}}
body{font-family:"SimSun","Songti SC",serif;color:#111;line-height:1.9;font-size:14px}
.cover{page-break-after:always;text-align:center;padding-top:140px}
.cover h1{font-size:30px;letter-spacing:6px;margin-bottom:60px}
.cover .proj{font-size:20px;margin:14px 0}
.cover .meta{margin-top:90px;font-size:15px}
h2{font-size:18px;border-bottom:2px solid #111;padding-bottom:6px;margin-top:48px}
table{border-collapse:collapse;width:100%;margin:12px 0;font-size:13px}
th,td{border:1px solid #333;padding:6px 10px;text-align:left}
th{background:#f2f2f2}
.sign{page-break-before:always;margin-top:80px;display:flex;justify-content:space-between}
.hint{text-align:center;color:#666;font-size:12px;margin:16px 0}</style></head><body>`)
	b.WriteString(`<div class="no-print hint">浏览器打印（Ctrl/Cmd+P）即为装订排版稿，建议双面打印左侧胶装</div>`)

	b.WriteString(`<div class="cover"><h1>投 标 文 件</h1>`)
	b.WriteString(`<div class="proj">项目名称：` + esc(p.Title) + `</div>`)
	b.WriteString(`<div class="proj">项目编号：` + esc(p.BidNumber) + `</div>`)
	b.WriteString(`<div class="meta">投标人：` + esc(companyName()) + `<br>编制日期：` + time.Now().Format("2006年01月02日") + `</div></div>`)

	b.WriteString(`<h2>一、投标函</h2><p>致：` + esc(firstNonEmpty(p.TenderAgency, "招标人")) + `</p>`)
	b.WriteString(fmt.Sprintf(`<p>我方已仔细研究「%s」招标文件的全部内容，愿意以投标总价人民币 ¥%.0f 响应本项目，`+
		`并承诺在投标有效期内（截止 %s）不撤销投标文件。</p>`, esc(p.Title), p.BidAmount, firstNonEmpty(p.BidDeadline, "以公告为准")))

	b.WriteString(`<h2>二、资格与商务文件清单</h2><table><tr><th>序号</th><th>文件名称</th><th>备注</th></tr>`)
	for i, name := range []string{"营业执照副本", "资质证书", "近年类似业绩证明", "财务状况报告", "依法缴纳税收和社保的证明材料", "无重大违法记录书面声明", "投标保证金缴纳凭证"} {
		b.WriteString(fmt.Sprintf(`<tr><td>%d</td><td>%s</td><td>复印件加盖公章</td></tr>`, i+1, name))
	}
	b.WriteString(`</table>`)

	if len(p.Interpretation) > 0 {
		b.WriteString(`<h2>三、招标文件要点解读</h2><ul>`)
		if kp, ok2 := p.Interpretation["keyPoints"].(string); ok2 && kp != "" {
			b.WriteString(`<li>关键要点：` + esc(kp) + `</li>`)
		}
		if ql, ok2 := p.Interpretation["qualification"].(string); ok2 && ql != "" {
			b.WriteString(`<li>资格要求：` + esc(ql) + `</li>`)
		}
		if rk, ok2 := p.Interpretation["risks"].(string); ok2 && rk != "" {
			b.WriteString(`<li>风险提示：` + esc(rk) + `</li>`)
		}
		b.WriteString(`</ul>`)
	}

	items := h.repo.GetBidResponseItems(p.ID)
	if len(items) > 0 {
		b.WriteString(`<h2>四、技术响应偏离表</h2><table><tr><th>序号</th><th>招标要求</th><th>响应程度</th><th>响应内容</th></tr>`)
		for _, it := range items {
			b.WriteString(fmt.Sprintf(`<tr><td>%d</td><td>%s</td><td>%s</td><td>%s</td></tr>`,
				it.SeqNo, esc(it.Requirement), responseTypeLabel(it.ResponseType), esc(it.ResponseContent)))
		}
		b.WriteString(`</table>`)
	}

	b.WriteString(`<div class="sign"><div>投标人（盖章）：` + esc(companyName()) + `</div><div>法定代表人或授权代表（签字）：__________</div></div>`)
	b.WriteString(`</body></html>`)
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(b.String()))
}

func responseTypeLabel(rt string) string {
	switch rt {
	case "full":
		return "完全响应"
	case "exceed":
		return "优于要求"
	case "deviate":
		return "偏离（见说明）"
	}
	return rt
}

// companyName 投标文件抬头公司名（全局配置常量，后续可挪到系统设置）
func companyName() string { return "LTC 科技有限公司" }

// ═══════════════════════════════════════════
// 业绩库检索 Handler
// ═══════════════════════════════════════════

func (h *Handler) GetPerformanceRecords(c *gin.Context) {
	list := h.repo.GetPerformanceRecords(
		c.Query("industry"), c.Query("region"),
		c.Query("keyword"), parseFloat(c.Query("minAmount")),
	)
	response.OK(c, list)
}

func (h *Handler) CreatePerformanceRecord(c *gin.Context) {
	var p model.PerformanceRecord
	if err := c.ShouldBindJSON(&p); err != nil || p.ProjectName == "" {
		response.Fail(c, http.StatusBadRequest, "参数错误：项目名称必填")
		return
	}
	if err := h.repo.CreatePerformanceRecord(&p); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建业绩记录失败")
		return
	}
	response.Created(c, p)
}

func (h *Handler) UpdatePerformanceRecord(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdatePerformanceRecord(c.Param("id"), updates) {
		response.NotFound(c, "业绩记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeletePerformanceRecord(c *gin.Context) {
	if !h.repo.DeletePerformanceRecord(c.Param("id")) {
		response.NotFound(c, "业绩记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) VerifyPerformanceRecord(c *gin.Context) {
	uid, _ := c.Get("user_id")
	uname, _ := c.Get("user_name")
	ok := h.repo.UpdatePerformanceRecord(c.Param("id"), map[string]interface{}{
		"status":      "verified",
		"verified_by": uid,
		"verified_at": time.Now().Format(time.RFC3339),
	})
	if !ok {
		response.NotFound(c, "业绩记录不存在")
		return
	}
	log.Printf("[Bid] performance verified: id=%s by=%s(%s)", c.Param("id"), uid, uname)
	response.OK(c, nil)
}

func (h *Handler) GetBidPerformanceRefs(c *gin.Context) {
	response.OK(c, h.repo.GetBidPerformanceRefs(c.Param("id")))
}

func (h *Handler) SetBidPerformanceRefs(c *gin.Context) {
	var body struct {
		PerformanceIDs []string `json:"performanceIds"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.SetBidPerformanceRefs(c.Param("id"), body.PerformanceIDs)
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// 人员简历库 Handler
// ═══════════════════════════════════════════

func (h *Handler) GetPersonnelProfiles(c *gin.Context) {
	response.OK(c, h.repo.GetPersonnelProfiles(c.Query("availability")))
}

func (h *Handler) CreatePersonnelProfile(c *gin.Context) {
	var p model.PersonnelProfile
	if err := c.ShouldBindJSON(&p); err != nil || p.Name == "" {
		response.Fail(c, http.StatusBadRequest, "参数错误：姓名必填")
		return
	}
	if err := h.repo.CreatePersonnelProfile(&p); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建人员档案失败")
		return
	}
	response.Created(c, p)
}

func (h *Handler) UpdatePersonnelProfile(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdatePersonnelProfile(c.Param("id"), updates) {
		response.NotFound(c, "人员档案不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeletePersonnelProfile(c *gin.Context) {
	if !h.repo.DeletePersonnelProfile(c.Param("id")) {
		response.NotFound(c, "人员档案不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetBidPersonnel(c *gin.Context) {
	response.OK(c, h.repo.GetBidPersonnel(c.Param("id")))
}

func (h *Handler) SetBidPersonnel(c *gin.Context) {
	var body struct {
		Assignments []model.BidPersonnelAssignment `json:"assignments"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	h.repo.SetBidPersonnel(c.Param("id"), body.Assignments)
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// 联合体管理 Handler
// ═══════════════════════════════════════════

func (h *Handler) GetBidConsortia(c *gin.Context) {
	response.OK(c, h.repo.GetBidConsortia(c.Param("id")))
}

func (h *Handler) CreateBidConsortium(c *gin.Context) {
	var cs model.BidConsortium
	if err := c.ShouldBindJSON(&cs); err != nil || cs.PartnerName == "" {
		response.Fail(c, http.StatusBadRequest, "参数错误：伙伴名称必填")
		return
	}
	cs.BidProjectID = c.Param("id")
	if err := h.repo.CreateBidConsortium(&cs); err != nil {
		response.Fail(c, http.StatusInternalServerError, "添加联合体成员失败")
		return
	}
	response.Created(c, cs)
}

func (h *Handler) UpdateBidConsortium(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateBidConsortium(c.Param("cid"), updates) {
		response.NotFound(c, "联合体成员不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteBidConsortium(c *gin.Context) {
	if !h.repo.DeleteBidConsortium(c.Param("cid")) {
		response.NotFound(c, "联合体成员不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// 标书保密管理 Handler
// ═══════════════════════════════════════════

func (h *Handler) GetBidSecurity(c *gin.Context) {
	p, ok := h.repo.GetBidProject(c.Param("id"))
	if !ok {
		response.NotFound(c, "投标项目不存在")
		return
	}
	response.OK(c, gin.H{
		"securityLevel":  p.SecurityLevel,
		"isConsortium":   p.IsConsortium,
		"consortiumRole": p.ConsortiumRole,
	})
}

func (h *Handler) UpdateBidSecurity(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateBidProject(c.Param("id"), updates) {
		response.NotFound(c, "投标项目不存在")
		return
	}
	response.OK(c, nil)
}

// ═══════════════════════════════════════════
// 投标纪律管理 Handler
// ═══════════════════════════════════════════

func (h *Handler) GetBidDisciplineRecords(c *gin.Context) {
	response.OK(c, h.repo.GetBidDisciplineRecords(c.Query("bidProjectId")))
}

func (h *Handler) CreateBidDisciplineRecord(c *gin.Context) {
	var d model.BidDisciplineRecord
	if err := c.ShouldBindJSON(&d); err != nil || d.Title == "" {
		response.Fail(c, http.StatusBadRequest, "参数错误：标题必填")
		return
	}
	if d.Type == "" {
		d.Type = "violation"
	}
	uid, _ := c.Get("user_id")
	uname, _ := c.Get("user_name")
	if d.ReportedBy == "" {
		d.ReportedBy = fmt.Sprintf("%v", uid)
	}
	if d.ReportedByName == "" {
		d.ReportedByName = fmt.Sprintf("%v", uname)
	}
	if err := h.repo.CreateBidDisciplineRecord(&d); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建纪律记录失败")
		return
	}
	response.Created(c, d)
}

func (h *Handler) UpdateBidDisciplineRecord(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateBidDisciplineRecord(c.Param("did"), updates) {
		response.NotFound(c, "纪律记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteBidDisciplineRecord(c *gin.Context) {
	if !h.repo.DeleteBidDisciplineRecord(c.Param("did")) {
		response.NotFound(c, "纪律记录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetBidComplianceChecklist(c *gin.Context) {
	response.OK(c, h.repo.GetBidComplianceChecklist(c.Param("id")))
}

func (h *Handler) InitBidComplianceChecklist(c *gin.Context) {
	items := h.repo.InitBidComplianceChecklist(c.Param("id"))
	response.Created(c, items)
}

func (h *Handler) UpdateBidComplianceItem(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateBidComplianceItem(c.Param("cid"), updates) {
		response.NotFound(c, "检查项不存在")
		return
	}
	response.OK(c, nil)
}

// parseFloat 辅助函数
func parseFloat(s string) float64 {
	var v float64
	fmt.Sscanf(s, "%f", &v)
	return v
}

// ═══════════════════════════════════════════
// Sprint9：投标评分系统 Handler（#57）
// ═══════════════════════════════════════════

func (h *Handler) GetBidScoringCriteria(c *gin.Context) {
	list := h.repo.GetBidScoringCriteria(c.Param("id"))
	response.OK(c, list)
}

func (h *Handler) CreateBidScoringCriteria(c *gin.Context) {
	var body struct {
		Name     string `json:"name" binding:"required"`
		Weight   int    `json:"weight"`
		MaxScore int    `json:"maxScore"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Name == "" {
		response.Fail(c, http.StatusBadRequest, "参数错误：名称必填")
		return
	}
	criteria := model.BidScoringCriteria{
		BidID:    c.Param("id"),
		Name:     body.Name,
		Weight:   body.Weight,
		MaxScore: body.MaxScore,
	}
	if criteria.Weight <= 0 {
		criteria.Weight = 10
	}
	if criteria.MaxScore <= 0 {
		criteria.MaxScore = 100
	}
	h.repo.CreateBidScoringCriteria(&criteria)
	response.Created(c, criteria)
}

func (h *Handler) SubmitBidScore(c *gin.Context) {
	var body struct {
		CriteriaID string `json:"criteriaId" binding:"required"`
		Score      int    `json:"score"`
		Comment    string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.CriteriaID == "" {
		response.Fail(c, http.StatusBadRequest, "参数错误：评分标准必填")
		return
	}
	uid, _ := c.Get("user_id")
	evaluatorID := fmt.Sprintf("%v", uid)

	// 如果已有评分记录则更新（先删后建）
	existing := h.repo.GetBidScoreByCriteriaAndEvaluator(c.Param("id"), body.CriteriaID, evaluatorID)
	if existing != nil {
		existing.Score = body.Score
		existing.Comment = body.Comment
		existing.CreatedAt = time.Now().Format(time.RFC3339)
		h.repo.UpdateBidScore(existing)
		response.OK(c, existing)
		return
	}

	score := model.BidScore{
		BidID:       c.Param("id"),
		CriteriaID:  body.CriteriaID,
		EvaluatorID: evaluatorID,
		Score:       body.Score,
		Comment:     body.Comment,
	}
	h.repo.CreateBidScore(&score)
	response.Created(c, score)
}

func (h *Handler) GetBidScoreSummary(c *gin.Context) {
	bidID := c.Param("id")
	criteria := h.repo.GetBidScoringCriteria(bidID)
	scores := h.repo.GetBidScores(bidID)

	// 按评审人分组
	evaluatorScores := make(map[string][]model.BidScore)
	for _, s := range scores {
		evaluatorScores[s.EvaluatorID] = append(evaluatorScores[s.EvaluatorID], s)
	}

	// 计算每个评审人的加权总分
	type EvaluatorSummary struct {
		EvaluatorID  string  `json:"evaluatorId"`
		WeightedScore float64 `json:"weightedScore"`
	}
	var summaries []EvaluatorSummary
	totalWeight := 0
	for _, crit := range criteria {
		totalWeight += crit.Weight
	}

	evaluatorWeightedScores := make(map[string]float64)
	for evaluatorID, evalScores := range evaluatorScores {
		weightedSum := 0.0
		for _, s := range evalScores {
			// 找到对应标准的 maxScore 和 weight
			for _, crit := range criteria {
				if crit.ID == s.CriteriaID && crit.MaxScore > 0 {
					weightedSum += float64(s.Score) / float64(crit.MaxScore) * float64(crit.Weight)
					break
				}
			}
		}
		if totalWeight > 0 {
			evaluatorWeightedScores[evaluatorID] = weightedSum / float64(totalWeight) * 100
		}
		summaries = append(summaries, EvaluatorSummary{
			EvaluatorID:  evaluatorID,
			WeightedScore: evaluatorWeightedScores[evaluatorID],
		})
	}

	response.OK(c, gin.H{
		"criteria":          criteria,
		"scores":            scores,
		"evaluatorSummaries": summaries,
	})
}
