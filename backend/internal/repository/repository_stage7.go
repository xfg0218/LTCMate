package repository

import (
	"encoding/json"
	"fmt"
	"time"

	"ltcmate/internal/model"
)

// ── 阶段 7 补强仓储：资质证件库（#224） ──

func (r *Repository) CreateQualification(q *model.Qualification) error {
	if q.ID == "" {
		q.ID = fmt.Sprintf("qual-%d", time.Now().UnixNano())
	}
	if q.Status == "" {
		q.Status = "valid"
	}
	now := time.Now().Format(time.RFC3339)
	if q.CreatedAt == "" {
		q.CreatedAt = now
	}
	q.UpdatedAt = now
	return r.db.Create(q).Error
}

func (r *Repository) GetQualifications() []model.Qualification {
	var list []model.Qualification
	r.db.Order("expire_date ASC NULLS LAST").Find(&list)
	return list
}

func (r *Repository) GetQualification(id string) *model.Qualification {
	var q model.Qualification
	if err := r.db.First(&q, "id = ?", id).Error; err != nil {
		return nil
	}
	return &q
}

func (r *Repository) UpdateQualification(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	res := r.db.Model(&model.Qualification{}).Where("id = ?", id).Updates(updates)
	return res.Error == nil && res.RowsAffected > 0
}

func (r *Repository) DeleteQualification(id string) bool {
	res := r.db.Delete(&model.Qualification{}, "id = ?", id)
	return res.Error == nil && res.RowsAffected > 0
}

// ═══════════════════════════════════════════
// 业绩库检索
// ═══════════════════════════════════════════

func (r *Repository) CreatePerformanceRecord(p *model.PerformanceRecord) error {
	if p.ID == "" {
		p.ID = fmt.Sprintf("perf-%d", time.Now().UnixNano())
	}
	if p.Status == "" {
		p.Status = "draft"
	}
	now := time.Now().Format(time.RFC3339)
	if p.CreatedAt == "" {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	p.TagsJSON = marshalJSON(p.Tags)
	p.AttachmentURLsJS = marshalJSON(p.AttachmentURLs)
	return r.db.Create(p).Error
}

func (r *Repository) GetPerformanceRecords(industry, region, keyword string, minAmount float64) []model.PerformanceRecord {
	var list []model.PerformanceRecord
	q := r.db.Model(&model.PerformanceRecord{})
	if industry != "" {
		q = q.Where("industry = ?", industry)
	}
	if region != "" {
		q = q.Where("region = ?", region)
	}
	if minAmount > 0 {
		q = q.Where("contract_amount >= ?", minAmount)
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("project_name ILIKE ? OR customer_name ILIKE ? OR tech_stack ILIKE ? OR project_scope ILIKE ?", like, like, like, like)
	}
	q.Order("sign_date DESC NULLS LAST").Find(&list)
	for i := range list {
		list[i].Tags = unmarshalJSON(list[i].TagsJSON)
		list[i].AttachmentURLs = unmarshalJSON(list[i].AttachmentURLsJS)
	}
	return list
}

func (r *Repository) GetPerformanceRecord(id string) *model.PerformanceRecord {
	var p model.PerformanceRecord
	if err := r.db.First(&p, "id = ?", id).Error; err != nil {
		return nil
	}
	p.Tags = unmarshalJSON(p.TagsJSON)
	p.AttachmentURLs = unmarshalJSON(p.AttachmentURLsJS)
	return &p
}

func (r *Repository) UpdatePerformanceRecord(id string, updates map[string]interface{}) bool {
	if tags, ok := updates["tags"]; ok {
		updates["tags"] = marshalJSON(tags)
	}
	if urls, ok := updates["attachmentUrls"]; ok {
		updates["attachment_urls"] = marshalJSON(urls)
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	res := r.db.Model(&model.PerformanceRecord{}).Where("id = ?", id).Updates(updates)
	return res.Error == nil && res.RowsAffected > 0
}

func (r *Repository) DeletePerformanceRecord(id string) bool {
	res := r.db.Delete(&model.PerformanceRecord{}, "id = ?", id)
	return res.Error == nil && res.RowsAffected > 0
}

func (r *Repository) GetBidPerformanceRefs(bidProjectID string) []model.BidPerformanceRef {
	var refs []model.BidPerformanceRef
	r.db.Where("bid_project_id = ?", bidProjectID).Order("sort_order ASC").Find(&refs)
	return refs
}

func (r *Repository) SetBidPerformanceRefs(bidProjectID string, perfIDs []string) {
	r.db.Delete(&model.BidPerformanceRef{}, "bid_project_id = ?", bidProjectID)
	now := time.Now().Format(time.RFC3339)
	for i, pid := range perfIDs {
		ref := model.BidPerformanceRef{
			ID:            fmt.Sprintf("bpr-%d", time.Now().UnixNano()+int64(i)),
			BidProjectID:  bidProjectID,
			PerformanceID: pid,
			SortOrder:     i,
			CreatedAt:     now,
		}
		r.db.Create(&ref)
	}
}

// ═══════════════════════════════════════════
// 人员简历库
// ═══════════════════════════════════════════

func (r *Repository) CreatePersonnelProfile(p *model.PersonnelProfile) error {
	if p.ID == "" {
		p.ID = fmt.Sprintf("person-%d", time.Now().UnixNano())
	}
	if p.AvailableStatus == "" {
		p.AvailableStatus = "available"
	}
	now := time.Now().Format(time.RFC3339)
	if p.CreatedAt == "" {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	p.ExpertiseJSON = marshalJSON(p.Expertise)
	p.SkillsJSON = marshalJSON(p.Skills)
	p.CertificationsJS = marshalJSON(p.Certifications)
	return r.db.Create(p).Error
}

func (r *Repository) GetPersonnelProfiles(availability string) []model.PersonnelProfile {
	var list []model.PersonnelProfile
	q := r.db.Model(&model.PersonnelProfile{})
	if availability != "" {
		q = q.Where("available_status = ?", availability)
	}
	q.Order("name ASC").Find(&list)
	for i := range list {
		list[i].Expertise = unmarshalJSON(list[i].ExpertiseJSON)
		list[i].Skills = unmarshalJSON(list[i].SkillsJSON)
		list[i].Certifications = unmarshalJSON(list[i].CertificationsJS)
	}
	return list
}

func (r *Repository) GetPersonnelProfile(id string) *model.PersonnelProfile {
	var p model.PersonnelProfile
	if err := r.db.First(&p, "id = ?", id).Error; err != nil {
		return nil
	}
	p.Expertise = unmarshalJSON(p.ExpertiseJSON)
	p.Skills = unmarshalJSON(p.SkillsJSON)
	p.Certifications = unmarshalJSON(p.CertificationsJS)
	return &p
}

func (r *Repository) UpdatePersonnelProfile(id string, updates map[string]interface{}) bool {
	if v, ok := updates["expertise"]; ok {
		updates["expertise"] = marshalJSON(v)
	}
	if v, ok := updates["skills"]; ok {
		updates["skills"] = marshalJSON(v)
	}
	if v, ok := updates["certifications"]; ok {
		updates["certifications"] = marshalJSON(v)
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	res := r.db.Model(&model.PersonnelProfile{}).Where("id = ?", id).Updates(updates)
	return res.Error == nil && res.RowsAffected > 0
}

func (r *Repository) DeletePersonnelProfile(id string) bool {
	res := r.db.Delete(&model.PersonnelProfile{}, "id = ?", id)
	return res.Error == nil && res.RowsAffected > 0
}

func (r *Repository) GetBidPersonnel(bidProjectID string) []model.BidPersonnelAssignment {
	var list []model.BidPersonnelAssignment
	r.db.Where("bid_project_id = ?", bidProjectID).Order("sort_order ASC").Find(&list)
	return list
}

func (r *Repository) SetBidPersonnel(bidProjectID string, assignments []model.BidPersonnelAssignment) {
	r.db.Delete(&model.BidPersonnelAssignment{}, "bid_project_id = ?", bidProjectID)
	now := time.Now().Format(time.RFC3339)
	for i := range assignments {
		assignments[i].ID = fmt.Sprintf("bpa-%d", time.Now().UnixNano()+int64(i))
		assignments[i].BidProjectID = bidProjectID
		assignments[i].SortOrder = i
		assignments[i].CreatedAt = now
		r.db.Create(&assignments[i])
	}
}

// ═══════════════════════════════════════════
// 联合体管理
// ═══════════════════════════════════════════

func (r *Repository) CreateBidConsortium(c *model.BidConsortium) error {
	if c.ID == "" {
		c.ID = fmt.Sprintf("cons-%d", time.Now().UnixNano())
	}
	if c.Status == "" {
		c.Status = "active"
	}
	now := time.Now().Format(time.RFC3339)
	if c.CreatedAt == "" {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	c.QualificationsJS = marshalJSON(c.Qualifications)
	return r.db.Create(c).Error
}

func (r *Repository) GetBidConsortia(bidProjectID string) []model.BidConsortium {
	var list []model.BidConsortium
	r.db.Where("bid_project_id = ?", bidProjectID).Order("created_at ASC").Find(&list)
	for i := range list {
		list[i].Qualifications = unmarshalJSON(list[i].QualificationsJS)
	}
	return list
}

func (r *Repository) UpdateBidConsortium(id string, updates map[string]interface{}) bool {
	if v, ok := updates["qualifications"]; ok {
		updates["qualifications"] = marshalJSON(v)
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	res := r.db.Model(&model.BidConsortium{}).Where("id = ?", id).Updates(updates)
	return res.Error == nil && res.RowsAffected > 0
}

func (r *Repository) DeleteBidConsortium(id string) bool {
	res := r.db.Delete(&model.BidConsortium{}, "id = ?", id)
	return res.Error == nil && res.RowsAffected > 0
}

// ═══════════════════════════════════════════
// 投标纪律管理
// ═══════════════════════════════════════════

func (r *Repository) CreateBidDisciplineRecord(d *model.BidDisciplineRecord) error {
	if d.ID == "" {
		d.ID = fmt.Sprintf("disc-%d", time.Now().UnixNano())
	}
	if d.Status == "" {
		d.Status = "reported"
	}
	now := time.Now().Format(time.RFC3339)
	if d.CreatedAt == "" {
		d.CreatedAt = now
	}
	d.UpdatedAt = now
	d.InvolvedPersonsJS = marshalJSON(d.InvolvedPersons)
	return r.db.Create(d).Error
}

func (r *Repository) GetBidDisciplineRecords(bidProjectID string) []model.BidDisciplineRecord {
	var list []model.BidDisciplineRecord
	q := r.db.Model(&model.BidDisciplineRecord{})
	if bidProjectID != "" {
		q = q.Where("bid_project_id = ?", bidProjectID)
	}
	q.Order("created_at DESC").Find(&list)
	for i := range list {
		list[i].InvolvedPersons = unmarshalJSON(list[i].InvolvedPersonsJS)
	}
	return list
}

func (r *Repository) UpdateBidDisciplineRecord(id string, updates map[string]interface{}) bool {
	if v, ok := updates["involvedPersons"]; ok {
		updates["involved_persons"] = marshalJSON(v)
	}
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	res := r.db.Model(&model.BidDisciplineRecord{}).Where("id = ?", id).Updates(updates)
	return res.Error == nil && res.RowsAffected > 0
}

func (r *Repository) DeleteBidDisciplineRecord(id string) bool {
	res := r.db.Delete(&model.BidDisciplineRecord{}, "id = ?", id)
	return res.Error == nil && res.RowsAffected > 0
}

// ═══════════════════════════════════════════
// 合规检查清单
// ═══════════════════════════════════════════

var defaultComplianceItems = []struct {
	Item     string
	Category string
}{
	{"投标保证金已按时缴纳", "financial"},
	{"投标文件已按要求密封", "format"},
	{"资质证件均在有效期内", "qualification"},
	{"无围标串标行为", "legal"},
	{"投标报价已内部审批", "financial"},
	{"授权委托书已签署", "legal"},
	{"联合体协议已签署（如适用）", "legal"},
	{"利益冲突声明已签署", "legal"},
}

func (r *Repository) InitBidComplianceChecklist(bidProjectID string) []model.BidComplianceChecklist {
	r.db.Delete(&model.BidComplianceChecklist{}, "bid_project_id = ?", bidProjectID)
	now := time.Now().Format(time.RFC3339)
	var items []model.BidComplianceChecklist
	for i, di := range defaultComplianceItems {
		item := model.BidComplianceChecklist{
			ID:            fmt.Sprintf("chk-%d", time.Now().UnixNano()+int64(i)),
			BidProjectID:  bidProjectID,
			CheckItem:     di.Item,
			CheckCategory: di.Category,
			CreatedAt:     now,
		}
		r.db.Create(&item)
		items = append(items, item)
	}
	return items
}

func (r *Repository) GetBidComplianceChecklist(bidProjectID string) []model.BidComplianceChecklist {
	var list []model.BidComplianceChecklist
	r.db.Where("bid_project_id = ?", bidProjectID).Order("id ASC").Find(&list)
	return list
}

func (r *Repository) UpdateBidComplianceItem(id string, updates map[string]interface{}) bool {
	res := r.db.Model(&model.BidComplianceChecklist{}).Where("id = ?", id).Updates(updates)
	return res.Error == nil && res.RowsAffected > 0
}

// ── JSON 工具函数 ──

func marshalJSON(v interface{}) string {
	if v == nil {
		return "[]"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func unmarshalJSON(s string) []string {
	if s == "" {
		return nil
	}
	var result []string
	if err := json.Unmarshal([]byte(s), &result); err != nil {
		return nil
	}
	return result
}
