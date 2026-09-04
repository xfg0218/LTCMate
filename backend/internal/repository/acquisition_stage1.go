package repository

import (
	"fmt"
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 阶段 1 剩余缺口数据层：外呼/EDM/内容营销/竞品客户库/
// 关键词台账/落地页/社媒台账/招投标监控 L1
// ═══════════════════════════════════════════

func nowTS() string { return time.Now().Format("2006-01-02 15:04") }

// ── 外呼（#11）──

func (r *Repository) CreateOutboundTask(t *model.OutboundTask) error {
	if t.ID == "" {
		t.ID = fmt.Sprintf("obtask-%d", time.Now().UnixNano())
	}
	if t.CreatedAt == "" {
		t.CreatedAt = nowTS()
	}
	t.UpdatedAt = nowTS()
	return r.db.Create(t).Error
}

func (r *Repository) GetOutboundTasks(status string) []model.OutboundTask {
	var out []model.OutboundTask
	q := r.db.Model(&model.OutboundTask{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) GetOutboundTask(id string) *model.OutboundTask {
	var t model.OutboundTask
	if err := r.db.Where("id = ?", id).First(&t).Error; err != nil {
		return nil
	}
	return &t
}

func (r *Repository) UpdateOutboundTask(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = nowTS()
	return r.db.Model(&model.OutboundTask{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteOutboundTask(id string) bool {
	return r.db.Delete(&model.OutboundTask{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) CreateOutboundScript(s *model.OutboundScript) error {
	if s.ID == "" {
		s.ID = fmt.Sprintf("obscript-%d", time.Now().UnixNano())
	}
	if s.CreatedAt == "" {
		s.CreatedAt = nowTS()
	}
	s.UpdatedAt = nowTS()
	return r.db.Create(s).Error
}

func (r *Repository) GetOutboundScripts() []model.OutboundScript {
	var out []model.OutboundScript
	r.db.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) GetOutboundScript(id string) *model.OutboundScript {
	var s model.OutboundScript
	if err := r.db.Where("id = ?", id).First(&s).Error; err != nil {
		return nil
	}
	return &s
}

func (r *Repository) UpdateOutboundScript(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = nowTS()
	return r.db.Model(&model.OutboundScript{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteOutboundScript(id string) bool {
	return r.db.Delete(&model.OutboundScript{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) CreateCallRecord(c *model.CallRecord) error {
	if c.ID == "" {
		c.ID = fmt.Sprintf("call-%d", time.Now().UnixNano())
	}
	if c.CreatedAt == "" {
		c.CreatedAt = nowTS()
	}
	return r.db.Create(c).Error
}

func (r *Repository) GetCallRecords(taskID, leadID string) []model.CallRecord {
	var out []model.CallRecord
	q := r.db.Model(&model.CallRecord{})
	if taskID != "" {
		q = q.Where("task_id = ?", taskID)
	}
	if leadID != "" {
		q = q.Where("lead_id = ?", leadID)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) GetCallRecord(id string) *model.CallRecord {
	var c model.CallRecord
	if err := r.db.Where("id = ?", id).First(&c).Error; err != nil {
		return nil
	}
	return &c
}

func (r *Repository) DeleteCallRecord(id string) bool {
	return r.db.Delete(&model.CallRecord{}, "id = ?", id).RowsAffected > 0
}

// ── EDM（#12）──

func (r *Repository) CreateEmailTemplate(t *model.EmailTemplate) error {
	if t.ID == "" {
		t.ID = fmt.Sprintf("emailtpl-%d", time.Now().UnixNano())
	}
	if t.CreatedAt == "" {
		t.CreatedAt = nowTS()
	}
	t.UpdatedAt = nowTS()
	return r.db.Create(t).Error
}

func (r *Repository) GetEmailTemplates() []model.EmailTemplate {
	var out []model.EmailTemplate
	r.db.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) GetEmailTemplate(id string) *model.EmailTemplate {
	var t model.EmailTemplate
	if err := r.db.Where("id = ?", id).First(&t).Error; err != nil {
		return nil
	}
	return &t
}

func (r *Repository) UpdateEmailTemplate(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = nowTS()
	return r.db.Model(&model.EmailTemplate{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteEmailTemplate(id string) bool {
	return r.db.Delete(&model.EmailTemplate{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) CreateEdmCampaign(c *model.EdmCampaign) error {
	if c.ID == "" {
		c.ID = fmt.Sprintf("edm-%d", time.Now().UnixNano())
	}
	if c.CreatedAt == "" {
		c.CreatedAt = nowTS()
	}
	c.UpdatedAt = nowTS()
	return r.db.Create(c).Error
}

func (r *Repository) GetEdmCampaigns() []model.EdmCampaign {
	var out []model.EdmCampaign
	r.db.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) GetEdmCampaign(id string) *model.EdmCampaign {
	var c model.EdmCampaign
	if err := r.db.Where("id = ?", id).First(&c).Error; err != nil {
		return nil
	}
	return &c
}

func (r *Repository) UpdateEdmCampaign(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = nowTS()
	return r.db.Model(&model.EdmCampaign{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteEdmCampaign(id string) bool {
	return r.db.Delete(&model.EdmCampaign{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) CreateEdmOpenLog(l *model.EdmOpenLog) error {
	if l.ID == "" {
		l.ID = fmt.Sprintf("edmopen-%d", time.Now().UnixNano())
	}
	return r.db.Create(l).Error
}

func (r *Repository) GetEdmOpenLogs(campaignID string) []model.EdmOpenLog {
	var out []model.EdmOpenLog
	q := r.db.Model(&model.EdmOpenLog{})
	if campaignID != "" {
		q = q.Where("campaign_id = ?", campaignID)
	}
	q.Order("opened_at DESC").Find(&out)
	return out
}

func (r *Repository) CountEdmOpens(campaignID string) int64 {
	var n int64
	r.db.Model(&model.EdmOpenLog{}).Where("campaign_id = ?", campaignID).Count(&n)
	return n
}

func (r *Repository) CreateUnsubscribe(u *model.Unsubscribe) error {
	if u.ID == "" {
		u.ID = fmt.Sprintf("unsub-%d", time.Now().UnixNano())
	}
	if u.CreatedAt == "" {
		u.CreatedAt = nowTS()
	}
	return r.db.Create(u).Error
}

func (r *Repository) GetUnsubscribes(campaignID string) []model.Unsubscribe {
	var out []model.Unsubscribe
	q := r.db.Model(&model.Unsubscribe{})
	if campaignID != "" {
		q = q.Where("campaign_id = ?", campaignID)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) IsUnsubscribed(email string) bool {
	var n int64
	r.db.Model(&model.Unsubscribe{}).Where("email = ?", email).Count(&n)
	return n > 0
}

func (r *Repository) DeleteUnsubscribe(id string) bool {
	return r.db.Delete(&model.Unsubscribe{}, "id = ?", id).RowsAffected > 0
}

// ── 内容营销（#2）──

func (r *Repository) CreateContentAsset(a *model.ContentAsset) error {
	if a.ID == "" {
		a.ID = fmt.Sprintf("content-%d", time.Now().UnixNano())
	}
	if a.CreatedAt == "" {
		a.CreatedAt = nowTS()
	}
	a.UpdatedAt = nowTS()
	return r.db.Create(a).Error
}

func (r *Repository) GetContentAssets(ctype string) []model.ContentAsset {
	var out []model.ContentAsset
	q := r.db.Model(&model.ContentAsset{})
	if ctype != "" {
		q = q.Where("type = ?", ctype)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) GetContentAsset(id string) *model.ContentAsset {
	var a model.ContentAsset
	if err := r.db.Where("id = ?", id).First(&a).Error; err != nil {
		return nil
	}
	return &a
}

func (r *Repository) UpdateContentAsset(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = nowTS()
	return r.db.Model(&model.ContentAsset{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteContentAsset(id string) bool {
	return r.db.Delete(&model.ContentAsset{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) CreateContentDownload(d *model.ContentDownload) error {
	if d.ID == "" {
		d.ID = fmt.Sprintf("dl-%d", time.Now().UnixNano())
	}
	if d.CreatedAt == "" {
		d.CreatedAt = nowTS()
	}
	return r.db.Create(d).Error
}

func (r *Repository) GetContentDownloads(contentID string) []model.ContentDownload {
	var out []model.ContentDownload
	q := r.db.Model(&model.ContentDownload{})
	if contentID != "" {
		q = q.Where("content_id = ?", contentID)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

// ── 竞品客户库（#13）──

func (r *Repository) CreateCompetitorProfile(c *model.Competitor) error {
	if c.ID == "" {
		c.ID = fmt.Sprintf("comp-%d", time.Now().UnixNano())
	}
	if c.CreatedAt == "" {
		c.CreatedAt = nowTS()
	}
	c.UpdatedAt = nowTS()
	return r.db.Create(c).Error
}

func (r *Repository) GetCompetitorProfiles() []model.Competitor {
	var out []model.Competitor
	r.db.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) GetCompetitorProfile(id string) *model.Competitor {
	var c model.Competitor
	if err := r.db.Where("id = ?", id).First(&c).Error; err != nil {
		return nil
	}
	return &c
}

func (r *Repository) UpdateCompetitorProfile(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = nowTS()
	return r.db.Model(&model.Competitor{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteCompetitorProfile(id string) bool {
	return r.db.Delete(&model.Competitor{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) CreateCompetitorCustomer(c *model.CompetitorCustomer) error {
	if c.ID == "" {
		c.ID = fmt.Sprintf("comp-cust-%d", time.Now().UnixNano())
	}
	if c.CreatedAt == "" {
		c.CreatedAt = nowTS()
	}
	c.UpdatedAt = nowTS()
	return r.db.Create(c).Error
}

func (r *Repository) GetCompetitorCustomers(competitorID, status string) []model.CompetitorCustomer {
	var out []model.CompetitorCustomer
	q := r.db.Model(&model.CompetitorCustomer{})
	if competitorID != "" {
		q = q.Where("competitor_id = ?", competitorID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) GetCompetitorCustomer(id string) *model.CompetitorCustomer {
	var c model.CompetitorCustomer
	if err := r.db.Where("id = ?", id).First(&c).Error; err != nil {
		return nil
	}
	return &c
}

func (r *Repository) UpdateCompetitorCustomer(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = nowTS()
	return r.db.Model(&model.CompetitorCustomer{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteCompetitorCustomer(id string) bool {
	return r.db.Delete(&model.CompetitorCustomer{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) CreateCompetitorReach(rc *model.CompetitorReach) error {
	if rc.ID == "" {
		rc.ID = fmt.Sprintf("comp-reach-%d", time.Now().UnixNano())
	}
	if rc.CreatedAt == "" {
		rc.CreatedAt = nowTS()
	}
	return r.db.Create(rc).Error
}

func (r *Repository) GetCompetitorReaches(customerID string) []model.CompetitorReach {
	var out []model.CompetitorReach
	q := r.db.Model(&model.CompetitorReach{})
	if customerID != "" {
		q = q.Where("customer_id = ?", customerID)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

// ── SEO/SEM 关键词台账（#3）──

func (r *Repository) CreateSeoKeyword(k *model.SeoKeyword) error {
	if k.ID == "" {
		k.ID = fmt.Sprintf("kw-%d", time.Now().UnixNano())
	}
	if k.CreatedAt == "" {
		k.CreatedAt = nowTS()
	}
	k.UpdatedAt = nowTS()
	return r.db.Create(k).Error
}

func (r *Repository) GetSeoKeywords(channel string) []model.SeoKeyword {
	var out []model.SeoKeyword
	q := r.db.Model(&model.SeoKeyword{})
	if channel != "" {
		q = q.Where("channel = ?", channel)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) UpdateSeoKeyword(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = nowTS()
	return r.db.Model(&model.SeoKeyword{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteSeoKeyword(id string) bool {
	return r.db.Delete(&model.SeoKeyword{}, "id = ?", id).RowsAffected > 0
}

// ── 落地页（#1）──

func (r *Repository) CreateLandingPage(p *model.LandingPage) error {
	if p.ID == "" {
		p.ID = fmt.Sprintf("lp-%d", time.Now().UnixNano())
	}
	if p.CreatedAt == "" {
		p.CreatedAt = nowTS()
	}
	p.UpdatedAt = nowTS()
	return r.db.Create(p).Error
}

func (r *Repository) GetLandingPages() []model.LandingPage {
	var out []model.LandingPage
	r.db.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) GetLandingPage(id string) *model.LandingPage {
	var p model.LandingPage
	if err := r.db.Where("id = ?", id).First(&p).Error; err != nil {
		return nil
	}
	return &p
}

func (r *Repository) UpdateLandingPage(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = nowTS()
	return r.db.Model(&model.LandingPage{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteLandingPage(id string) bool {
	return r.db.Delete(&model.LandingPage{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) CreateLandingSubmission(s *model.LandingSubmission) error {
	if s.ID == "" {
		s.ID = fmt.Sprintf("lpsub-%d", time.Now().UnixNano())
	}
	if s.CreatedAt == "" {
		s.CreatedAt = nowTS()
	}
	return r.db.Create(s).Error
}

func (r *Repository) GetLandingSubmissions(pageID string) []model.LandingSubmission {
	var out []model.LandingSubmission
	q := r.db.Model(&model.LandingSubmission{})
	if pageID != "" {
		q = q.Where("page_id = ?", pageID)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) GetLandingSubmission(id string) *model.LandingSubmission {
	var s model.LandingSubmission
	if err := r.db.Where("id = ?", id).First(&s).Error; err != nil {
		return nil
	}
	return &s
}

// ── 社媒台账（#10）──

func (r *Repository) CreateSocialPost(p *model.SocialPost) error {
	if p.ID == "" {
		p.ID = fmt.Sprintf("spost-%d", time.Now().UnixNano())
	}
	if p.CreatedAt == "" {
		p.CreatedAt = nowTS()
	}
	p.UpdatedAt = nowTS()
	return r.db.Create(p).Error
}

func (r *Repository) GetSocialPosts(platform string) []model.SocialPost {
	var out []model.SocialPost
	q := r.db.Model(&model.SocialPost{})
	if platform != "" {
		q = q.Where("platform = ?", platform)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) UpdateSocialPost(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = nowTS()
	return r.db.Model(&model.SocialPost{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteSocialPost(id string) bool {
	return r.db.Delete(&model.SocialPost{}, "id = ?", id).RowsAffected > 0
}

// ── 招投标监控 L1（#15）──

func (r *Repository) CreateBidSource(s *model.BidSource) error {
	if s.ID == "" {
		s.ID = fmt.Sprintf("bidsrc-%d", time.Now().UnixNano())
	}
	if s.CreatedAt == "" {
		s.CreatedAt = nowTS()
	}
	s.UpdatedAt = nowTS()
	return r.db.Create(s).Error
}

func (r *Repository) GetBidSources() []model.BidSource {
	var out []model.BidSource
	r.db.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) GetBidSource(id string) *model.BidSource {
	var s model.BidSource
	if err := r.db.Where("id = ?", id).First(&s).Error; err != nil {
		return nil
	}
	return &s
}

func (r *Repository) UpdateBidSource(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = nowTS()
	return r.db.Model(&model.BidSource{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteBidSource(id string) bool {
	return r.db.Delete(&model.BidSource{}, "id = ?", id).RowsAffected > 0
}

func (r *Repository) CreateBidMonitorResult(m *model.BidMonitorResult) error {
	if m.ID == "" {
		m.ID = fmt.Sprintf("bidmon-%d", time.Now().UnixNano())
	}
	if m.CreatedAt == "" {
		m.CreatedAt = nowTS()
	}
	return r.db.Create(m).Error
}

func (r *Repository) GetBidMonitorResults(sourceID, status string) []model.BidMonitorResult {
	var out []model.BidMonitorResult
	q := r.db.Model(&model.BidMonitorResult{})
	if sourceID != "" {
		q = q.Where("source_id = ?", sourceID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) GetBidMonitorResult(id string) *model.BidMonitorResult {
	var m model.BidMonitorResult
	if err := r.db.Where("id = ?", id).First(&m).Error; err != nil {
		return nil
	}
	return &m
}

func (r *Repository) UpdateBidMonitorResult(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.BidMonitorResult{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteBidMonitorResult(id string) bool {
	return r.db.Delete(&model.BidMonitorResult{}, "id = ?", id).RowsAffected > 0
}

// GetDeliveriesByResource 按业务资源查询送达记录（EDM 活动明细用）
func (r *Repository) GetDeliveriesByResource(resourceType, resourceID string) []model.MessageDelivery {
	var out []model.MessageDelivery
	r.db.Where("resource_type = ? AND resource_id = ?", resourceType, resourceID).
		Order("created_at DESC").Find(&out)
	return out
}

// HasEdmOpenLog 打开记录幂等判断
func (r *Repository) HasEdmOpenLog(campaignID, toAddr string) bool {
	var n int64
	r.db.Model(&model.EdmOpenLog{}).Where("campaign_id = ? AND to_addr = ?", campaignID, toAddr).Count(&n)
	return n > 0
}

func (r *Repository) UpdateContentDownload(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.ContentDownload{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) UpdateLandingSubmission(id string, updates map[string]interface{}) bool {
	return r.db.Model(&model.LandingSubmission{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}
