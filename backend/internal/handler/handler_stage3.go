package handler

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 阶段三 Handler：附件 / 合并增强 / 关键人 / 联系人变更日志 /
// 档案完善度 / 竞品情报 / 行业树 / 标签 / 高层互访 / 活动邀请
// ═══════════════════════════════════════════

// ── 附件上传（#35） ──

var allowedAttachExts = map[string]bool{
	".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true,
	".ppt": true, ".pptx": true, ".png": true, ".jpg": true, ".jpeg": true,
	".gif": true, ".zip": true, ".rar": true, ".txt": true, ".csv": true,
}

var allowedAttachResourceTypes = map[string]bool{
	"customer": true, "opportunity": true, "lead": true, "contract": true,
	"bid": true, "quotation": true, "project": true,
}

const maxAttachmentSize = 20 << 20 // 20MB

// UploadAttachment POST /attachments/upload（multipart: file + resourceType + resourceId + category）
func (h *Handler) UploadAttachment(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	resourceType := c.PostForm("resourceType")
	resourceID := c.PostForm("resourceId")
	category := c.PostForm("category")
	if resourceType == "" || resourceID == "" {
		response.Fail(c, http.StatusBadRequest, "resourceType 与 resourceId 必填")
		return
	}
	if !allowedAttachResourceTypes[resourceType] {
		response.Fail(c, http.StatusBadRequest, "非法的 resourceType")
		return
	}
	if category == "" {
		category = "other"
	}
	file, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "缺少文件字段 file")
		return
	}
	if file.Size > maxAttachmentSize {
		response.Fail(c, http.StatusBadRequest, "文件超过 20MB 限制")
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedAttachExts[ext] {
		response.Fail(c, http.StatusBadRequest, "不支持的文件类型: "+ext)
		return
	}
	dir := filepath.Join("uploads", resourceType)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建上传目录失败")
		return
	}
	safeName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), filepath.Base(file.Filename))
	savePath := filepath.Join(dir, safeName)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		response.Fail(c, http.StatusInternalServerError, "保存文件失败")
		return
	}
	att := &model.Attachment{
		ID:             fmt.Sprintf("att-%d", time.Now().UnixNano()),
		ResourceType:   resourceType,
		ResourceID:     resourceID,
		FileName:       filepath.Base(file.Filename),
		FilePath:       savePath,
		FileSize:       file.Size,
		ContentType:    file.Header.Get("Content-Type"),
		Category:       category,
		UploadedBy:     user.ID,
		UploadedByName: user.Name,
		CreatedAt:      time.Now().Format(time.RFC3339),
	}
	h.repo.CreateAttachment(att)
	response.Created(c, att)
}

// ListAttachments GET /attachments?resourceType=&resourceId=
func (h *Handler) ListAttachments(c *gin.Context) {
	response.OK(c, h.repo.GetAttachments(c.Query("resourceType"), c.Query("resourceId")))
}

// DownloadAttachment GET /attachments/:id/download
func (h *Handler) DownloadAttachment(c *gin.Context) {
	att := h.repo.GetAttachment(c.Param("id"))
	if att == nil {
		response.NotFound(c, "附件不存在")
		return
	}
	// 校验用户对父资源的读权限（水平越权防护）
	if !h.checkAttachmentReadAccess(c, att) {
		return
	}
	if _, err := os.Stat(att.FilePath); err != nil {
		response.NotFound(c, "文件不存在（可能已被清理）")
		return
	}
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+att.FileName)
	c.File(att.FilePath)
}

// checkAttachmentReadAccess 校验用户是否有权访问附件对应的父资源
func (h *Handler) checkAttachmentReadAccess(c *gin.Context, att *model.Attachment) bool {
	scope := h.dataScope(c)
	// DataScopeAll 可访问全部
	if scope.Mode == model.DataScopeAll {
		return true
	}
	// 映射 resourceType 到表名
	tableMap := map[string]string{
		"customer":    "customers",
		"opportunity": "opportunities",
		"lead":        "leads",
		"contract":    "contracts",
		"quotation":   "quotations",
	}
	table, ok := tableMap[att.ResourceType]
	if !ok {
		// bid/project 等暂不做行级校验，仅依赖 PermMiddleware
		return true
	}
	// 查询父资源 owner_id
	var ownerID string
	if err := h.repo.DB().Table(table).Where("id = ?", att.ResourceID).Pluck("owner_id", &ownerID).Error; err != nil {
		response.Fail(c, http.StatusForbidden, "无权访问该附件")
		return false
	}
	// 无 owner_id 的父资源，放行
	if ownerID == "" {
		return true
	}
	// Self 模式：仅本人
	if scope.Mode == model.DataScopeSelf {
		if ownerID != scope.UserID {
			response.Fail(c, http.StatusForbidden, "无权访问他人附件")
			return false
		}
		return true
	}
	// Dept 模式：部门内
	if scope.Mode == model.DataScopeDept {
		for _, uid := range scope.UserIDs {
			if uid == ownerID {
				return true
			}
		}
		response.Fail(c, http.StatusForbidden, "无权访问部门外附件")
		return false
	}
	return true
}

// DeleteAttachment DELETE /attachments/:id
func (h *Handler) DeleteAttachment(c *gin.Context) {
	att := h.repo.GetAttachment(c.Param("id"))
	if att == nil {
		response.NotFound(c, "附件不存在")
		return
	}
	_ = os.Remove(att.FilePath)
	h.repo.DeleteAttachment(att.ID)
	response.OK(c, gin.H{"deleted": true})
}

// ── 关键人覆盖（#64 EB/TB/UB） ──

// GetKeyContactCoverage GET /customers/:id/key-contacts
func (h *Handler) GetKeyContactCoverage(c *gin.Context) {
	cust := h.repo.GetCustomer(c.Param("id"))
	if cust == nil {
		response.NotFound(c, "客户不存在")
		return
	}
	roles := []string{"EB", "TB", "UB"}
	coverage := map[string]any{}
	covered := 0
	for _, role := range roles {
		var matched []gin.H
		for _, ct := range cust.Contacts {
			if ct.Status == "left" || ct.Status == "transferred" {
				continue
			}
			for _, r := range ct.EffectiveRoles() {
				if r == role {
					matched = append(matched, gin.H{
						"id": ct.ID, "name": ct.Name, "title": ct.Title,
						"stance": ct.Stance, "relationDepth": ct.RelationDepth,
						"isPrimary": ct.IsPrimary, "status": ct.Status,
					})
					break
				}
			}
		}
		coverage[role] = gin.H{"covered": len(matched) > 0, "contacts": matched}
		if len(matched) > 0 {
			covered++
		}
	}
	var suggestions []string
	if !coverage["EB"].(gin.H)["covered"].(bool) {
		suggestions = append(suggestions, "缺少经济买家（EB）：需发展有预算决策权的高层")
	}
	if !coverage["TB"].(gin.H)["covered"].(bool) {
		suggestions = append(suggestions, "缺少技术买家（TB）：需覆盖技术评审/选型角色")
	}
	if !coverage["UB"].(gin.H)["covered"].(bool) {
		suggestions = append(suggestions, "缺少使用买家（UB）：需发展最终使用部门负责人")
	}
	response.OK(c, gin.H{
		"roles":           coverage,
		"coveredCount":    covered,
		"totalRoles":      len(roles),
		"coveragePercent": covered * 100 / len(roles),
		"fullCoverage":    covered == len(roles),
		"suggestions":     suggestions,
		"keyContactCount": countKeyContacts(cust),
	})
}

func countKeyContacts(cust *model.Customer) int {
	n := 0
	for _, ct := range cust.Contacts {
		if ct.IsKeyContact && ct.Status != "left" && ct.Status != "transferred" {
			n++
		}
	}
	return n
}

// ToggleContactRole POST /customers/:id/contacts/:contactId/toggle-role {role}
func (h *Handler) ToggleContactRole(c *gin.Context) {
	customerID := c.Param("id")
	contactID := c.Param("contactId")
	var req struct {
		Role string `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Role == "" {
		response.Fail(c, http.StatusBadRequest, "role 必填")
		return
	}
	cust := h.repo.GetCustomer(customerID)
	if cust == nil {
		response.NotFound(c, "客户不存在")
		return
	}
	var contact *model.Contact
	for i := range cust.Contacts {
		if cust.Contacts[i].ID == contactID {
			contact = &cust.Contacts[i]
			break
		}
	}
	if contact == nil {
		response.NotFound(c, "联系人不存在")
		return
	}
	roles := contact.Roles
	found := false
	for i, r := range roles {
		if r == req.Role {
			roles = append(roles[:i], roles[i+1:]...)
			found = true
			break
		}
	}
	if !found {
		roles = append(roles, req.Role)
	}
	contact.Roles = roles
	h.repo.UpdateContact(customerID, contactID, map[string]interface{}{"roles": roles})
	user := c.MustGet("user").(*model.User)
	h.logContactChange(cust, contact, "role_changed", "roles", "", strings.Join(roles, ","), user)
	response.OK(c, contact)
}

// ── 联系人变更日志（#67-69） ──

func (h *Handler) logContactChange(cust *model.Customer, contact *model.Contact, changeType, field, oldV, newV string, user *model.User) {
	h.repo.CreateContactChangeLog(&model.ContactChangeLog{
		ID:           fmt.Sprintf("ccl-%d", time.Now().UnixNano()),
		CustomerID:   cust.ID,
		CustomerName: cust.Name,
		ContactID:    contact.ID,
		ContactName:  contact.Name,
		ChangeType:   changeType,
		FieldName:    field,
		OldValue:     oldV,
		NewValue:     newV,
		OperatorID:   user.ID,
		OperatorName: user.Name,
		CreatedAt:    time.Now().Format(time.RFC3339),
	})
}

// GetContactChangeLogs GET /customers/:id/contact-change-logs
func (h *Handler) GetContactChangeLogs(c *gin.Context) {
	response.OK(c, h.repo.GetContactChangeLogs(c.Param("id"), 200))
}

// ── 客户合并增强（#60） ──

// MergeCustomersEnhanced 在既有 /customers/merge 之上由路由直接复用 h.MergeCustomers；
// 这里提供按路径风格的合并入口 POST /customers/:id/merge {targetId}
func (h *Handler) MergeCustomerInto(c *gin.Context) {
	sourceID := c.Param("id")
	var req struct {
		TargetID string `json:"targetId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.TargetID == "" {
		response.Fail(c, http.StatusBadRequest, "targetId 必填")
		return
	}
	if sourceID == req.TargetID {
		response.Fail(c, http.StatusBadRequest, "不能合并到自身")
		return
	}
	result, err := h.repo.MergeCustomers(sourceID, req.TargetID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "合并失败: "+err.Error())
		return
	}
	if result.OwnerID != "" {
		h.notifyUser(result.OwnerID, "customer", "info", "客户合并完成",
			fmt.Sprintf("客户已合并至「%s」，联系人/跟进/商机/附件已迁移", result.Name),
			"/customers/"+result.ID, result.ID, "customer")
	}
	response.OK(c, result)
}

// ── 档案完善度（#59） ──

// GetCustomerCompleteness GET /customers/:id/completeness
func (h *Handler) GetCustomerCompleteness(c *gin.Context) {
	cust := h.repo.GetCustomer(c.Param("id"))
	if cust == nil {
		response.NotFound(c, "客户不存在")
		return
	}
	items := []gin.H{
		{"field": "name", "label": "客户名称", "filled": cust.Name != ""},
		{"field": "industry", "label": "一级行业", "filled": cust.Industry != ""},
		{"field": "industrySub", "label": "二级行业", "filled": cust.IndustrySub != ""},
		{"field": "region", "label": "区域", "filled": cust.Region != ""},
		{"field": "type", "label": "客户类型", "filled": cust.Type != ""},
		{"field": "tier", "label": "客户分层", "filled": cust.Tier != "" || cust.Level != ""},
		{"field": "website", "label": "官网", "filled": cust.Website != ""},
		{"field": "phone", "label": "电话", "filled": cust.Phone != ""},
		{"field": "owner", "label": "负责人", "filled": cust.Owner != ""},
		{"field": "contacts", "label": "联系人", "filled": len(cust.Contacts) > 0},
		{"field": "tags", "label": "标签", "filled": len(cust.Tags) > 0},
		{"field": "lifecycleStage", "label": "生命周期阶段", "filled": cust.LifecycleStage != ""},
		{"field": "source", "label": "客户来源", "filled": cust.Source != ""},
		{"field": "creditCode", "label": "统一社会信用代码", "filled": cust.CreditCode != ""},
	}
	missing := []string{}
	for _, it := range items {
		if !it["filled"].(bool) {
			missing = append(missing, it["label"].(string))
		}
	}
	response.OK(c, gin.H{
		"score":    h.repo.CalcCustomerCompleteness(cust.ID),
		"items":    items,
		"missing":  missing,
		"recalcAt": time.Now().Format("2006-01-02 15:04"),
	})
}

// ── 竞品情报（#77） ──

// GetCompetitorIntels GET /competitor-intels?competitorId=
func (h *Handler) GetCompetitorIntels(c *gin.Context) {
	response.OK(c, h.repo.GetCompetitorIntels(c.Query("competitorId")))
}

// CreateCompetitorIntel POST /competitor-intels
func (h *Handler) CreateCompetitorIntel(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var in model.CompetitorIntel
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if in.CompetitorID == "" || in.Title == "" {
		response.Fail(c, http.StatusBadRequest, "competitorId 与 title 必填")
		return
	}
	in.ID = fmt.Sprintf("intel-%d", time.Now().UnixNano())
	in.CreatedBy = user.ID
	in.CreatedByName = user.Name
	in.CreatedAt = time.Now().Format(time.RFC3339)
	h.repo.CreateCompetitorIntel(&in)
	response.Created(c, in)
}

// UpdateCompetitorIntel PUT /competitor-intels/:id
func (h *Handler) UpdateCompetitorIntel(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	delete(updates, "id")
	h.repo.UpdateCompetitorIntel(c.Param("id"), updates)
	response.OK(c, gin.H{"updated": true})
}

// DeleteCompetitorIntel DELETE /competitor-intels/:id
func (h *Handler) DeleteCompetitorIntel(c *gin.Context) {
	h.repo.DeleteCompetitorIntel(c.Param("id"))
	response.OK(c, gin.H{"deleted": true})
}

// GetCompetitorWinLoss GET /competitor-win-loss
func (h *Handler) GetCompetitorWinLoss(c *gin.Context) {
	response.OK(c, h.repo.GetCompetitorWinLossStats())
}

// ── 行业分类树（#53） ──

// GetIndustryTree GET /industry-tree
func (h *Handler) GetIndustryTree(c *gin.Context) {
	h.repo.RefreshIndustryCounts()
	response.OK(c, h.repo.GetIndustryTree())
}

// CreateIndustryNode POST /industry-tree
func (h *Handler) CreateIndustryNode(c *gin.Context) {
	var n model.IndustryNode
	if err := c.ShouldBindJSON(&n); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if n.Name == "" {
		response.Fail(c, http.StatusBadRequest, "name 必填")
		return
	}
	n.ID = fmt.Sprintf("ind-%d", time.Now().UnixNano())
	if n.ParentID == "" {
		n.Level = 1
	} else {
		n.Level = 2
	}
	n.CreatedAt = time.Now().Format(time.RFC3339)
	h.repo.CreateIndustryNode(&n)
	response.Created(c, n)
}

// UpdateIndustryNode PUT /industry-tree/:id
func (h *Handler) UpdateIndustryNode(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	delete(updates, "id")
	h.repo.UpdateIndustryNode(c.Param("id"), updates)
	response.OK(c, gin.H{"updated": true})
}

// DeleteIndustryNode DELETE /industry-tree/:id
func (h *Handler) DeleteIndustryNode(c *gin.Context) {
	id := c.Param("id")
	for _, n := range h.repo.GetIndustryTree() {
		if n.ParentID == id {
			response.Fail(c, http.StatusBadRequest, "存在子节点，无法删除")
			return
		}
	}
	h.repo.DeleteIndustryNode(id)
	response.OK(c, gin.H{"deleted": true})
}

// ── 标签实体（#55） ──

// GetTags GET /tags?category=
func (h *Handler) GetTags(c *gin.Context) {
	response.OK(c, h.repo.GetTags(c.Query("category")))
}

// CreateTag POST /tags
func (h *Handler) CreateTag(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var t model.Tag
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if t.Name == "" {
		response.Fail(c, http.StatusBadRequest, "name 必填")
		return
	}
	for _, exist := range h.repo.GetTags(t.Category) {
		if exist.Name == t.Name {
			response.Fail(c, http.StatusBadRequest, "标签已存在")
			return
		}
	}
	t.ID = fmt.Sprintf("tag-%d", time.Now().UnixNano())
	t.CreatedBy = user.ID
	t.CreatedAt = time.Now().Format(time.RFC3339)
	h.repo.CreateTag(&t)
	response.Created(c, t)
}

// UpdateTag PUT /tags/:id
func (h *Handler) UpdateTag(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	delete(updates, "id")
	delete(updates, "useCount")
	h.repo.UpdateTag(c.Param("id"), updates)
	response.OK(c, gin.H{"updated": true})
}

// DeleteTag DELETE /tags/:id
func (h *Handler) DeleteTag(c *gin.Context) {
	h.repo.DeleteTag(c.Param("id"))
	response.OK(c, gin.H{"deleted": true})
}

// ApplyCustomerTags POST /customers/:id/tags {tags: ["战略客户"]}
func (h *Handler) ApplyCustomerTags(c *gin.Context) {
	cust := h.repo.GetCustomer(c.Param("id"))
	if cust == nil {
		response.NotFound(c, "客户不存在")
		return
	}
	var req struct {
		Tags []string `json:"tags"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	old := strings.Join(cust.Tags, ",")
	cust.Tags = req.Tags
	if !h.repo.UpdateCustomer(cust.ID, map[string]interface{}{"tags": req.Tags}) {
		response.Fail(c, http.StatusInternalServerError, "更新失败")
		return
	}
	for _, name := range req.Tags {
		h.repo.IncrTagUse(name)
	}
	user := c.MustGet("user").(*model.User)
	h.repo.CreateContactChangeLog(&model.ContactChangeLog{
		ID:           fmt.Sprintf("ccl-%d", time.Now().UnixNano()),
		CustomerID:   cust.ID,
		CustomerName: cust.Name,
		ChangeType:   "updated",
		FieldName:    "tags",
		OldValue:     old,
		NewValue:     strings.Join(req.Tags, ","),
		OperatorID:   user.ID,
		OperatorName: user.Name,
		CreatedAt:    time.Now().Format(time.RFC3339),
	})
	response.OK(c, gin.H{"tags": req.Tags})
}

// ── 高层互访（#74） ──

// GetExecutiveVisits GET /executive-visits?customerId=
func (h *Handler) GetExecutiveVisits(c *gin.Context) {
	response.OK(c, h.repo.GetExecutiveVisits(c.Query("customerId")))
}

// CreateExecutiveVisit POST /executive-visits
func (h *Handler) CreateExecutiveVisit(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var v model.ExecutiveVisit
	if err := c.ShouldBindJSON(&v); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if v.CustomerID == "" {
		response.Fail(c, http.StatusBadRequest, "customerId 必填")
		return
	}
	if cust := h.repo.GetCustomer(v.CustomerID); cust != nil && v.CustomerName == "" {
		v.CustomerName = cust.Name
	}
	v.ID = fmt.Sprintf("exv-%d", time.Now().UnixNano())
	if v.Status == "" {
		v.Status = "planned"
	}
	v.CreatedBy = user.ID
	v.CreatedAt = time.Now().Format(time.RFC3339)
	h.repo.CreateExecutiveVisit(&v)
	response.Created(c, v)
}

// UpdateExecutiveVisit PUT /executive-visits/:id
func (h *Handler) UpdateExecutiveVisit(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	delete(updates, "id")
	h.repo.UpdateExecutiveVisit(c.Param("id"), updates)
	response.OK(c, gin.H{"updated": true})
}

// DeleteExecutiveVisit DELETE /executive-visits/:id
func (h *Handler) DeleteExecutiveVisit(c *gin.Context) {
	h.repo.DeleteExecutiveVisit(c.Param("id"))
	response.OK(c, gin.H{"deleted": true})
}

// ── 活动邀请（#75） ──

// GetEventInvitations GET /event-invitations?customerId=
func (h *Handler) GetEventInvitations(c *gin.Context) {
	response.OK(c, h.repo.GetEventInvitations(c.Query("customerId")))
}

// CreateEventInvitation POST /event-invitations
func (h *Handler) CreateEventInvitation(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var inv model.EventInvitation
	if err := c.ShouldBindJSON(&inv); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if inv.CustomerID == "" || inv.EventName == "" {
		response.Fail(c, http.StatusBadRequest, "customerId 与 eventName 必填")
		return
	}
	if cust := h.repo.GetCustomer(inv.CustomerID); cust != nil && inv.CustomerName == "" {
		inv.CustomerName = cust.Name
	}
	inv.ID = fmt.Sprintf("einv-%d", time.Now().UnixNano())
	if inv.Status == "" {
		inv.Status = "invited"
	}
	inv.InvitedBy = user.Name
	inv.CreatedAt = time.Now().Format(time.RFC3339)
	h.repo.CreateEventInvitation(&inv)
	response.Created(c, inv)
}

// UpdateEventInvitation PUT /event-invitations/:id（含状态流转 invited→confirmed→attended/declined）
func (h *Handler) UpdateEventInvitation(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	delete(updates, "id")
	h.repo.UpdateEventInvitation(c.Param("id"), updates)
	response.OK(c, gin.H{"updated": true})
}

// DeleteEventInvitation DELETE /event-invitations/:id
func (h *Handler) DeleteEventInvitation(c *gin.Context) {
	h.repo.DeleteEventInvitation(c.Param("id"))
	response.OK(c, gin.H{"deleted": true})
}

// ═══════════════════════════════════════════
// 客户导入导出（#56）
// ═══════════════════════════════════════════

// ExportCustomers GET /customers/export?format=csv&search=&type=&tier=&industry=
func (h *Handler) ExportCustomers(c *gin.Context) {
	searchQ := strings.ToLower(c.Query("search"))
	typeQ := c.Query("type")
	tierQ := c.Query("tier")
	industryQ := c.Query("industry")

	customers := h.repo.GetCustomers(repository.AllScope())

	// 筛选
	var filtered []model.Customer
	for _, cu := range customers {
		if typeQ != "" && cu.Type != typeQ {
			continue
		}
		if tierQ != "" && cu.Tier != tierQ {
			continue
		}
		if industryQ != "" && !strings.Contains(cu.Industry, industryQ) {
			continue
		}
		if searchQ != "" {
			haystack := strings.ToLower(cu.Name + cu.Industry + cu.Region + cu.Owner + cu.Source)
			if !strings.Contains(haystack, searchQ) {
				continue
			}
		}
		filtered = append(filtered, cu)
	}

	filename := fmt.Sprintf("customers_%s.csv", time.Now().Format("20060102"))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))

	w := csv.NewWriter(c.Writer)
	// UTF-8 BOM
	w.Write([]string{"\uFEFF客户名称", "客户类型", "层级", "行业", "区域", "负责人", "电话", "官网", "来源", "标签", "完善度"})
	for _, cu := range filtered {
		w.Write([]string{
			cu.Name,
			cu.Type,
			cu.Tier,
			cu.Industry,
			cu.Region,
			cu.Owner,
			cu.Phone,
			cu.Website,
			cu.Source,
			strings.Join(cu.Tags, ","),
			fmt.Sprintf("%d", cu.Completeness),
		})
	}
	w.Flush()
}

// ImportCustomers POST /customers/import（multipart file: CSV）
func (h *Handler) ImportCustomers(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "请上传 CSV 文件")
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// 读取表头
	header, err := reader.Read()
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "CSV 文件为空或格式错误")
		return
	}

	// 构建列索引映射
	colIndex := map[string]int{}
	for i, h := range header {
		colIndex[strings.TrimSpace(strings.TrimLeft(h, "\uFEFF"))] = i
	}

	nameIdx, hasName := colIndex["客户名称"]
	if !hasName {
		// 兼容英文表头
		nameIdx, hasName = colIndex["name"]
	}
	if !hasName || nameIdx < 0 {
		response.Fail(c, http.StatusBadRequest, "CSV 必须包含「客户名称」列")
		return
	}

	typeIdx := colIndex["客户类型"]
	if typeIdx < 0 {
		typeIdx = colIndex["type"]
	}
	tierIdx := colIndex["层级"]
	if tierIdx < 0 {
		tierIdx = colIndex["tier"]
	}
	industryIdx := colIndex["行业"]
	if industryIdx < 0 {
		industryIdx = colIndex["industry"]
	}
	regionIdx := colIndex["区域"]
	if regionIdx < 0 {
		regionIdx = colIndex["region"]
	}
	ownerIdx := colIndex["负责人"]
	if ownerIdx < 0 {
		ownerIdx = colIndex["owner"]
	}
	phoneIdx := colIndex["电话"]
	if phoneIdx < 0 {
		phoneIdx = colIndex["phone"]
	}
	websiteIdx := colIndex["官网"]
	if websiteIdx < 0 {
		websiteIdx = colIndex["website"]
	}
	sourceIdx := colIndex["来源"]
	if sourceIdx < 0 {
		sourceIdx = colIndex["source"]
	}
	tagsIdx := colIndex["标签"]
	if tagsIdx < 0 {
		tagsIdx = colIndex["tags"]
	}

	user := c.MustGet("user").(*model.User)
	imported := 0
	type rowError struct {
		Row     int    `json:"row"`
		Message string `json:"message"`
	}
	var errors []rowError

	for i := 1; ; i++ {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			errors = append(errors, rowError{Row: i + 1, Message: "CSV 解析错误: " + err.Error()})
			continue
		}

		safeGet := func(idx int) string {
			if idx >= 0 && idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
			return ""
		}

		name := safeGet(nameIdx)
		if name == "" {
			errors = append(errors, rowError{Row: i + 1, Message: "客户名称不能为空"})
			continue
		}

		cust := model.Customer{
			ID:        fmt.Sprintf("cust-%d", time.Now().UnixNano()+int64(i)),
			Name:      name,
			Type:      safeGet(typeIdx),
			Tier:      safeGet(tierIdx),
			Industry:  safeGet(industryIdx),
			Region:    safeGet(regionIdx),
			Owner:     safeGet(ownerIdx),
			Phone:     safeGet(phoneIdx),
			Website:   safeGet(websiteIdx),
			Source:    safeGet(sourceIdx),
			CreatedAt: time.Now().Format("2006-01-02"),
		}
		if cust.Owner == "" {
			cust.Owner = user.Name
		}
		if cust.Type == "" {
			cust.Type = "enterprise"
		}

		// 解析标签
		tagsStr := safeGet(tagsIdx)
		if tagsStr != "" {
			cust.Tags = strings.FieldsFunc(tagsStr, func(r rune) bool {
				return r == ',' || r == '，' || r == ';' || r == '；'
			})
			for j := range cust.Tags {
				cust.Tags[j] = strings.TrimSpace(cust.Tags[j])
			}
		}

		if err := h.repo.CreateCustomer(&cust); err != nil {
			errors = append(errors, rowError{Row: i + 1, Message: fmt.Sprintf("客户「%s」创建失败：%v", cust.Name, err)})
			continue
		}
		imported++
	}

	response.OK(c, gin.H{
		"imported": imported,
		"errors":   errors,
	})
}
