package handler

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 阶段五售前支持补强（2026-08-09）
// #125 问卷设计器 / #123 录音转写（模拟）/ #129 电子签确认（模拟）
// #146/#156/#163 环境一键部署与自动回收 / #157 数据脱敏 / #161 方案 PPT 大纲
// ═══════════════════════════════════════════

// ── #125 问卷设计器 ──

func (h *Handler) GetSurveys(c *gin.Context) {
	response.OK(c, h.repo.GetSurveys(c.Param("id")))
}

func (h *Handler) CreateSurvey(c *gin.Context) {
	var s model.Survey
	if err := c.ShouldBindJSON(&s); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	s.OpportunityID = c.Param("id")
	if s.Title == "" {
		response.Fail(c, http.StatusBadRequest, "问卷标题不能为空")
		return
	}
	user := c.MustGet("user").(*model.User)
	s.CreatedBy = user.Name
	if s.Status == "" {
		s.Status = "draft"
	}
	if len(s.Channels) == 0 {
		s.Channels = []string{"link"}
	}
	if err := h.repo.CreateSurvey(&s); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建问卷失败")
		return
	}
	response.Created(c, s)
}

func (h *Handler) UpdateSurvey(c *gin.Context) {
	id := c.Param("sid")
	if h.repo.GetSurvey(id) == nil {
		response.Fail(c, http.StatusNotFound, "问卷不存在")
		return
	}
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	delete(payload, "id")
	delete(payload, "responseCount")
	if !h.repo.UpdateSurvey(id, payload) {
		response.Fail(c, http.StatusInternalServerError, "更新问卷失败")
		return
	}
	response.OK(c, h.repo.GetSurvey(id))
}

func (h *Handler) DeleteSurvey(c *gin.Context) {
	if !h.repo.DeleteSurvey(c.Param("sid")) {
		response.Fail(c, http.StatusNotFound, "问卷不存在")
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// PublishSurvey 发布问卷并按渠道分发（渠道分发为 log 模拟）
func (h *Handler) PublishSurvey(c *gin.Context) {
	s := h.repo.GetSurvey(c.Param("sid"))
	if s == nil {
		response.Fail(c, http.StatusNotFound, "问卷不存在")
		return
	}
	if s.Status == "published" {
		response.Fail(c, http.StatusBadRequest, "问卷已发布")
		return
	}
	if len(s.Questions) == 0 {
		response.Fail(c, http.StatusBadRequest, "问卷至少需要一道题目")
		return
	}
	now := time.Now().Format("2006-01-02 15:04")
	h.repo.UpdateSurvey(s.ID, map[string]interface{}{
		"status":       "published",
		"published_at": now,
	})
	for _, ch := range s.Channels {
		log.Printf("[SURVEY] dispatch survey %s (%s) via channel=%s opp=%s (simulated)", s.ID, s.Title, ch, s.OpportunityID)
	}
	response.OK(c, gin.H{"surveyId": s.ID, "status": "published", "channels": s.Channels, "shareUrl": fmt.Sprintf("/survey/%s", s.ID)})
}

func (h *Handler) GetSurveyResponses(c *gin.Context) {
	surveyID := c.Param("sid")
	if h.repo.GetSurvey(surveyID) == nil {
		response.Fail(c, http.StatusNotFound, "问卷不存在")
		return
	}
	response.OK(c, h.repo.GetSurveyResponses(surveyID))
}

func (h *Handler) SubmitSurveyResponse(c *gin.Context) {
	s := h.repo.GetSurvey(c.Param("sid"))
	if s == nil {
		response.Fail(c, http.StatusNotFound, "问卷不存在")
		return
	}
	if s.Status != "published" {
		response.Fail(c, http.StatusBadRequest, "问卷未发布或已关闭")
		return
	}
	var resp model.SurveyResponse
	if err := c.ShouldBindJSON(&resp); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	resp.SurveyID = s.ID
	if resp.Channel == "" {
		resp.Channel = "link"
	}
	if err := h.repo.CreateSurveyResponse(&resp); err != nil {
		response.Fail(c, http.StatusInternalServerError, "提交答卷失败")
		return
	}
	h.repo.UpdateSurvey(s.ID, map[string]interface{}{"response_count": s.ResponseCount + 1})
	response.Created(c, resp)
}

// ── #123 访谈录音转写（AI 转写为模拟） ──

func (h *Handler) TranscribeResearchRecord(c *gin.Context) {
	rec := h.repo.GetPresalesResearchRecord(c.Param("rrid"))
	if rec == nil {
		response.Fail(c, http.StatusNotFound, "调研记录不存在")
		return
	}
	if rec.RecordingFile == "" {
		response.Fail(c, http.StatusBadRequest, "该记录未上传录音文件")
		return
	}
	transcript := buildMockTranscript(rec)
	h.repo.UpdatePresalesResearchRecord(rec.ID, map[string]interface{}{
		"transcript":        transcript,
		"transcribe_status": "done",
	})
	log.Printf("[TRANSCRIBE] simulated transcription for record %s (file=%s)", rec.ID, rec.RecordingFile)
	response.OK(c, gin.H{"recordId": rec.ID, "transcript": transcript, "transcribeStatus": "done", "engine": "simulated"})
}

func buildMockTranscript(rec *model.PresalesResearchRecord) string {
	var b strings.Builder
	fmt.Fprintf(&b, "【转写结果（模拟引擎）】录音文件：%s\n", rec.RecordingFile)
	if rec.Interviewee != "" {
		fmt.Fprintf(&b, "受访人：%s（%s）\n", rec.Interviewee, rec.IntervieweeRole)
	}
	fmt.Fprintf(&b, "00:00 主持人：感谢参与本次调研，我们先从整体诉求谈起。\n")
	minute := 2
	for _, kr := range rec.KeyRequirements {
		fmt.Fprintf(&b, "%02d:15 受访人：关于「%s」，这是我们重点关注的方向。\n", minute, kr)
		minute += 3
	}
	for _, iss := range rec.Issues {
		fmt.Fprintf(&b, "%02d:40 受访人：目前存在的问题是：%s。\n", minute, iss)
		minute += 2
	}
	fmt.Fprintf(&b, "%02d:00 主持人：好的，我们会整理进需求清单，感谢配合。\n", minute+1)
	return b.String()
}

// ── #129 需求基线电子签确认（签署渠道为模拟） ──

func (h *Handler) RequestBaselineSign(c *gin.Context) {
	oppID := c.Param("id")
	opp := h.repo.GetOpportunity(oppID)
	if opp == nil {
		response.Fail(c, http.StatusNotFound, "商机不存在")
		return
	}
	reqs := h.repo.GetRequirements(oppID)
	if len(reqs) == 0 {
		response.Fail(c, http.StatusBadRequest, "无需求条目，无法发起基线签署")
		return
	}
	user := c.MustGet("user").(*model.User)
	rec := &model.SignRecord{
		ResourceType: "requirement_baseline",
		ResourceID:   oppID,
		DocTitle:     fmt.Sprintf("需求基线确认书 · %s（%d 项需求）", opp.Name, len(reqs)),
		Status:       "pending",
		SignerSide:   "customer",
		RequestedBy:  user.Name,
	}
	if err := h.repo.CreateSignRecord(rec); err != nil {
		response.Fail(c, http.StatusInternalServerError, "发起签署失败")
		return
	}
	log.Printf("[ESIGN] baseline sign request created %s for opp %s (simulated provider)", rec.ID, oppID)
	response.Created(c, rec)
}

func (h *Handler) GetSignRecords(c *gin.Context) {
	response.OK(c, h.repo.GetSignRecords(c.Query("resourceType"), c.Query("resourceId")))
}

// CompleteSignRecord 模拟客户完成签署；基线签署完成后自动锁定需求基线
func (h *Handler) CompleteSignRecord(c *gin.Context) {
	rec := h.repo.GetSignRecord(c.Param("sid"))
	if rec == nil {
		response.Fail(c, http.StatusNotFound, "签署记录不存在")
		return
	}
	if rec.Status == "signed" {
		response.Fail(c, http.StatusBadRequest, "已签署，请勿重复操作")
		return
	}
	var payload struct {
		SignerName string `json:"signerName"`
	}
	c.ShouldBindJSON(&payload)
	if payload.SignerName == "" {
		payload.SignerName = "客户方代表"
	}
	now := time.Now().Format("2006-01-02 15:04")
	signHash := fmt.Sprintf("SIM-%d", time.Now().UnixNano())
	h.repo.UpdateSignRecord(rec.ID, map[string]interface{}{
		"status":      "signed",
		"signer_name": payload.SignerName,
		"sign_hash":   signHash,
		"signed_at":   now,
	})
	result := gin.H{"signId": rec.ID, "status": "signed", "signHash": signHash, "signedAt": now}
	if rec.ResourceType == "requirement_baseline" {
		confirmed := h.repo.ConfirmRequirementsBaseline(rec.ResourceID, payload.SignerName+"（电子签）")
		result["baselineConfirmed"] = confirmed
		log.Printf("[ESIGN] baseline signed for opp %s, confirmed %d requirements (simulated)", rec.ResourceID, confirmed)
	}
	response.OK(c, result)
}

// ── #146/#156/#163 演示·POC 环境一键部署与自动回收（部署为模拟） ──

const presalesEnvTTL = 7 * 24 * time.Hour

func (h *Handler) DeployDemoEnv(c *gin.Context) {
	d := h.repo.GetDemo(c.Param("did"))
	if d == nil {
		response.Fail(c, http.StatusNotFound, "演示不存在")
		return
	}
	if d.EnvStatus == "running" {
		response.Fail(c, http.StatusBadRequest, "环境已在运行中")
		return
	}
	env := provisionPresalesEnv("demo", d.ID, d.Title)
	h.repo.UpdateDemo(d.ID, env.updates())
	log.Printf("[PRESALES-ENV] deployed demo env %s url=%s expire=%s (simulated)", env.EnvURL, env.EnvURL, env.EnvExpireAt)
	response.OK(c, env)
}

func (h *Handler) RecycleDemoEnv(c *gin.Context) {
	d := h.repo.GetDemo(c.Param("did"))
	if d == nil {
		response.Fail(c, http.StatusNotFound, "演示不存在")
		return
	}
	if d.EnvStatus != "running" && d.EnvStatus != "provisioning" {
		response.Fail(c, http.StatusBadRequest, "无运行中的环境可回收")
		return
	}
	now := time.Now().Format("2006-01-02 15:04")
	h.repo.UpdateDemo(d.ID, map[string]interface{}{
		"env_status":  "recycled",
		"env_url":     "",
		"recycled_at": now,
	})
	log.Printf("[PRESALES-ENV] recycled demo env for demo %s (simulated)", d.ID)
	response.OK(c, gin.H{"envStatus": "recycled", "recycledAt": now})
}

func (h *Handler) DeployPOCEnv(c *gin.Context) {
	p := h.repo.GetPOCProject(c.Param("pid"))
	if p == nil {
		response.Fail(c, http.StatusNotFound, "POC 项目不存在")
		return
	}
	if p.EnvStatus == "running" {
		response.Fail(c, http.StatusBadRequest, "环境已在运行中")
		return
	}
	env := provisionPresalesEnv("poc", p.ID, p.Name)
	h.repo.UpdatePOCProject(p.ID, env.updates())
	log.Printf("[PRESALES-ENV] deployed poc env %s url=%s expire=%s (simulated)", env.EnvURL, env.EnvURL, env.EnvExpireAt)
	response.OK(c, env)
}

func (h *Handler) RecyclePOCEnv(c *gin.Context) {
	p := h.repo.GetPOCProject(c.Param("pid"))
	if p == nil {
		response.Fail(c, http.StatusNotFound, "POC 项目不存在")
		return
	}
	if p.EnvStatus != "running" && p.EnvStatus != "provisioning" {
		response.Fail(c, http.StatusBadRequest, "无运行中的环境可回收")
		return
	}
	now := time.Now().Format("2006-01-02 15:04")
	h.repo.UpdatePOCProject(p.ID, map[string]interface{}{
		"env_status":  "recycled",
		"env_url":     "",
		"recycled_at": now,
	})
	log.Printf("[PRESALES-ENV] recycled poc env for poc %s (simulated)", p.ID)
	response.OK(c, gin.H{"envStatus": "recycled", "recycledAt": now})
}

type presalesEnv struct {
	Kind        string `json:"kind"`
	EnvStatus   string `json:"envStatus"`
	EnvURL      string `json:"envUrl"`
	DeployedAt  string `json:"deployedAt"`
	EnvExpireAt string `json:"envExpireAt"`
}

func (e presalesEnv) updates() map[string]interface{} {
	return map[string]interface{}{
		"env_status":    e.EnvStatus,
		"env_url":       e.EnvURL,
		"deployed_at":   e.DeployedAt,
		"env_expire_at": e.EnvExpireAt,
	}
}

func provisionPresalesEnv(kind, resourceID, title string) presalesEnv {
	now := time.Now()
	slug := strings.ReplaceAll(strings.ToLower(title), " ", "-")
	if slug == "" {
		slug = resourceID
	}
	if len(slug) > 24 {
		slug = slug[:24]
	}
	return presalesEnv{
		Kind:        kind,
		EnvStatus:   "running",
		EnvURL:      fmt.Sprintf("https://%s-%s.ltc-sandbox.local", kind, slug),
		DeployedAt:  now.Format("2006-01-02 15:04"),
		EnvExpireAt: now.Add(presalesEnvTTL).Format("2006-01-02 15:04"),
	}
}

// ── #157 数据脱敏工具（演示数据脱敏预览） ──

func (h *Handler) GetMaskedPreview(c *gin.Context) {
	oppID := c.Param("id")
	opp := h.repo.GetOpportunity(oppID)
	if opp == nil {
		response.Fail(c, http.StatusNotFound, "商机不存在")
		return
	}
	user := c.MustGet("user").(*model.User)
	out := gin.H{
		"opportunity": gin.H{"id": opp.ID, "name": opp.Name, "customerName": opp.CustomerName},
		"rules":       []string{"姓名保留首字", "手机号保留前3后4", "邮箱保留首字符与域名", "微信保留首字符"},
	}
	if opp.CustomerID != "" {
		if cust := h.repo.GetCustomer(opp.CustomerID); cust != nil {
			contacts := make([]gin.H, 0, len(cust.Contacts))
			for _, ct := range cust.Contacts {
				contacts = append(contacts, gin.H{
					"name":  maskNameCN(ct.Name),
					"title": ct.Title,
					"phone": maskPhoneCN(ct.Phone),
					"email": maskEmail(ct.Email),
					"wechat": maskKeepFirst(ct.Wechat),
				})
			}
			out["customer"] = gin.H{
				"name":  cust.Name,
				"phone": maskPhoneCN(cust.Phone),
			}
			out["contacts"] = contacts
		}
	}
	reqs := h.repo.GetRequirements(oppID)
	maskedReqs := make([]gin.H, 0, len(reqs))
	for _, r := range reqs {
		maskedReqs = append(maskedReqs, gin.H{
			"title":    r.Title,
			"priority": r.Priority,
			"source":   maskKeepFirst(r.Source),
		})
	}
	out["requirements"] = maskedReqs
	log.Printf("[MASK] user %s generated masked preview for opp %s (simulated export)", user.Name, oppID)
	response.OK(c, out)
}

func maskNameCN(name string) string {
	runes := []rune(name)
	if len(runes) <= 1 {
		return name
	}
	stars := len(runes) - 1
	if stars > 2 {
		stars = 2
	}
	return string(runes[0]) + strings.Repeat("*", stars)
}

func maskPhoneCN(phone string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)
	if len(digits) < 7 {
		return strings.Repeat("*", len(phone))
	}
	return digits[:3] + "****" + digits[len(digits)-4:]
}

func maskEmail(email string) string {
	at := strings.LastIndex(email, "@")
	if at <= 0 {
		return maskKeepFirst(email)
	}
	return string(email[0]) + "***" + email[at:]
}

func maskKeepFirst(v string) string {
	runes := []rune(v)
	if len(runes) <= 1 {
		return v
	}
	return string(runes[0]) + strings.Repeat("*", 3)
}

// ── #161 方案汇报 PPT 大纲自动生成（结构化大纲，无真实 PPT 引擎） ──

type pptSlide struct {
	Title   string   `json:"title"`
	Bullets []string `json:"bullets"`
}

func (h *Handler) GenerateSolutionPPT(c *gin.Context) {
	sol := h.repo.GetSolution(c.Param("sid"))
	if sol == nil {
		response.Fail(c, http.StatusNotFound, "方案不存在")
		return
	}
	opp := h.repo.GetOpportunity(sol.OpportunityID)
	customerName := ""
	if opp != nil {
		customerName = opp.CustomerName
	}
	reqs := h.repo.GetRequirements(sol.OpportunityID)
	pocs := h.repo.GetPOCProjects(sol.OpportunityID)

	slides := []pptSlide{}
	slides = append(slides, pptSlide{
		Title:   sol.Title,
		Bullets: []string{customerName + " 项目方案汇报", "版本 " + sol.Version, time.Now().Format("2006年1月2日")},
	})

	pains := []string{}
	for i, r := range reqs {
		if i >= 3 {
			break
		}
		pains = append(pains, r.Title)
	}
	if len(pains) == 0 {
		pains = []string{"（暂无需求条目，请补充调研）"}
	}
	slides = append(slides, pptSlide{Title: "项目背景与关键诉求", Bullets: pains})

	overview := []string{}
	if sol.Content != "" {
		for _, line := range strings.Split(sol.Content, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				overview = append(overview, line)
			}
			if len(overview) >= 4 {
				break
			}
		}
	}
	if len(overview) == 0 {
		overview = []string{"方案类型：" + sol.SolutionType}
	}
	if sol.CoverageNote != "" {
		overview = append(overview, "覆盖说明：" + sol.CoverageNote)
	}
	slides = append(slides, pptSlide{Title: "方案概述", Bullets: overview})

	coverage := []string{}
	for i, r := range reqs {
		if i >= 5 {
			break
		}
		coverage = append(coverage, fmt.Sprintf("%s（优先级 %s）", r.Title, r.Priority))
	}
	if len(coverage) > 0 {
		slides = append(slides, pptSlide{Title: "需求覆盖矩阵", Bullets: coverage})
	}

	if len(pocs) > 0 {
		bullets := []string{}
		for _, p := range pocs {
			bullets = append(bullets, fmt.Sprintf("POC：%s（%s ~ %s，状态 %s）", p.Name, p.StartDate, p.EndDate, p.Status))
		}
		slides = append(slides, pptSlide{Title: "POC 验证与实施计划", Bullets: bullets})
	}

	slides = append(slides, pptSlide{Title: "客户价值与下一步", Bullets: []string{"业务价值量化与 ROI 展望", "建议推进：方案评审 → 报价 → 商务谈判", "感谢聆听"}})

	log.Printf("[PPT] generated %d-slide outline for solution %s (simulated engine)", len(slides), sol.ID)
	response.OK(c, gin.H{"solutionId": sol.ID, "slides": slides, "engine": "simulated"})
}

// ── 环境到期自动回收（调度器调用） ──

// runPresalesEnvSweep 扫描运行中的演示/POC 环境，超过到期时间自动回收并通知负责人
func (h *Handler) runPresalesEnvSweep() int {
	count := 0
	now := time.Now()
	for _, d := range h.repo.GetDemos("") {
		if d.EnvStatus != "running" || d.EnvExpireAt == "" {
			continue
		}
		expire, err := time.ParseInLocation("2006-01-02 15:04", d.EnvExpireAt, time.Local)
		if err != nil || now.Before(expire) {
			continue
		}
		h.repo.UpdateDemo(d.ID, map[string]interface{}{
			"env_status":  "recycled",
			"env_url":     "",
			"recycled_at": now.Format("2006-01-02 15:04"),
		})
		log.Printf("[PRESALES-ENV] auto-recycled expired demo env %s (simulated)", d.ID)
		count++
	}
	for _, p := range h.repo.GetPOCProjects("") {
		if p.EnvStatus != "running" || p.EnvExpireAt == "" {
			continue
		}
		expire, err := time.ParseInLocation("2006-01-02 15:04", p.EnvExpireAt, time.Local)
		if err != nil || now.Before(expire) {
			continue
		}
		h.repo.UpdatePOCProject(p.ID, map[string]interface{}{
			"env_status":  "recycled",
			"env_url":     "",
			"recycled_at": now.Format("2006-01-02 15:04"),
		})
		if p.OwnerID != "" {
			h.notifyUser(p.OwnerID, "presales", "normal", "POC 环境已到期自动回收",
				fmt.Sprintf("POC「%s」的演示环境已到期，系统已自动回收。", p.Name),
				"/presales", p.ID, "poc_project")
		}
		log.Printf("[PRESALES-ENV] auto-recycled expired poc env %s (simulated)", p.ID)
		count++
	}
	return count
}
