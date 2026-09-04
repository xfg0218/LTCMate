package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 名录管理（#9 行业协会/政府资源、#14 行业报告名录）
// 名录 CRUD + 条目 CRUD/批量导入 + 条目一键转线索
// ═══════════════════════════════════════════

func (h *Handler) GetDirectories(c *gin.Context) {
	items := h.repo.GetDirectories(c.Query("category"))
	if items == nil {
		items = []model.ResourceDirectory{}
	}
	type item struct {
		model.ResourceDirectory
		EntryCount int64  `json:"entryCount"`
		Converted  int64  `json:"convertedCount"`
	}
	out := []item{}
	for _, d := range items {
		var total, converted int64
		h.repo.CountDirectoryEntries(d.ID, &total, &converted)
		out = append(out, item{d, total, converted})
	}
	response.OK(c, out)
}

func (h *Handler) CreateDirectory(c *gin.Context) {
	var d model.ResourceDirectory
	if err := c.ShouldBindJSON(&d); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if d.Name == "" {
		response.Fail(c, http.StatusBadRequest, "名录名称不能为空")
		return
	}
	if d.Category == "" {
		d.Category = "other"
	}
	user := c.MustGet("user").(*model.User)
	d.CreatedBy = user.Name
	if err := h.repo.CreateDirectory(&d); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建名录失败")
		return
	}
	response.Created(c, d)
}

func (h *Handler) UpdateDirectory(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateDirectory(c.Param("id"), updates) {
		response.NotFound(c, "名录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteDirectory(c *gin.Context) {
	if !h.repo.DeleteDirectory(c.Param("id")) {
		response.NotFound(c, "名录不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetDirectoryEntries(c *gin.Context) {
	items := h.repo.GetDirectoryEntries(c.Param("id"))
	if items == nil {
		items = []model.DirectoryEntry{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateDirectoryEntry(c *gin.Context) {
	var e model.DirectoryEntry
	if err := c.ShouldBindJSON(&e); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if e.CompanyName == "" {
		response.Fail(c, http.StatusBadRequest, "单位名称不能为空")
		return
	}
	e.DirectoryID = c.Param("id")
	if h.repo.GetDirectory(e.DirectoryID) == nil {
		response.NotFound(c, "名录不存在")
		return
	}
	if err := h.repo.CreateDirectoryEntry(&e); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建条目失败")
		return
	}
	response.Created(c, e)
}

// BatchImportDirectoryEntries 批量导入条目（CSV 解析后的行：单位名称/联系人/电话/邮箱/区域/行业/备注）
func (h *Handler) BatchImportDirectoryEntries(c *gin.Context) {
	dirID := c.Param("id")
	if h.repo.GetDirectory(dirID) == nil {
		response.NotFound(c, "名录不存在")
		return
	}
	var req struct {
		Rows [][]string `json:"rows" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	imported, failed := 0, 0
	for i, row := range req.Rows {
		name := getColSafe(row, 0)
		if name == "" {
			failed++
			continue
		}
		e := model.DirectoryEntry{
			ID:          fmt.Sprintf("dire-%d-%d", time.Now().UnixNano(), i),
			DirectoryID: dirID,
			CompanyName: name,
			ContactName: getColSafe(row, 1),
			Phone:       getColSafe(row, 2),
			Email:       getColSafe(row, 3),
			Region:      getColSafe(row, 4),
			Industry:    getColSafe(row, 5),
			Remark:      getColSafe(row, 6),
		}
		if err := h.repo.CreateDirectoryEntry(&e); err != nil {
			failed++
		} else {
			imported++
		}
	}
	response.OK(c, gin.H{"imported": imported, "failed": failed})
}

func (h *Handler) UpdateDirectoryEntry(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateDirectoryEntry(c.Param("id"), updates) {
		response.NotFound(c, "条目不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteDirectoryEntry(c *gin.Context) {
	if !h.repo.DeleteDirectoryEntry(c.Param("id")) {
		response.NotFound(c, "条目不存在")
		return
	}
	response.OK(c, nil)
}

// ConvertDirectoryEntryToLead 名录条目一键转线索（来源标记 directory + 名录名）
func (h *Handler) ConvertDirectoryEntryToLead(c *gin.Context) {
	entry := h.repo.GetDirectoryEntry(c.Param("id"))
	if entry == nil {
		response.NotFound(c, "条目不存在")
		return
	}
	if entry.ConvertedLeadID != "" {
		response.Fail(c, http.StatusBadRequest, "该条目已转过线索")
		return
	}
	if entry.Phone == "" && entry.ContactName == "" {
		response.Fail(c, http.StatusBadRequest, "条目缺少联系人/电话，无法转线索")
		return
	}
	dirName := ""
	if d := h.repo.GetDirectory(entry.DirectoryID); d != nil {
		dirName = d.Name
	}
	lead := model.Lead{
		ID:              fmt.Sprintf("lead-%d", time.Now().UnixNano()),
		CompanyName:     entry.CompanyName,
		ContactName:     entry.ContactName,
		Phone:           entry.Phone,
		Email:           entry.Email,
		Region:          entry.Region,
		Industry:        entry.Industry,
		SourcePrimary:   "market",
		SourceSecondary: "directory",
		SourceActivity:  dirName,
		Status:          "new",
		CreatedAt:       time.Now().Format("2006-01-02"),
	}
	if lead.ContactName == "" {
		lead.ContactName = "-"
	}
	if lead.Phone == "" {
		lead.Phone = "-"
	}
	// 精确查重：已存在则拒绝重复转入
	if hits, dup := h.repo.CheckLeadDuplicate(lead.Phone, lead.CompanyName); dup {
		response.Fail(c, http.StatusConflict, "已存在相同线索："+hits[0].CompanyName)
		return
	}
	if err := h.repo.CreateLead(lead); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建线索失败")
		return
	}
	h.repo.UpdateDirectoryEntry(entry.ID, map[string]interface{}{"converted_lead_id": lead.ID})
	if created := h.repo.GetLead(lead.ID); created != nil {
		h.rescoreLead(created, "录入属性评分")
		if created.OwnerID == "" {
			h.autoAssignLead(created)
		}
	}
	user := c.MustGet("user").(*model.User)
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "convert", Icon: "→", Text: fmt.Sprintf("名录条目「%s」转为线索", entry.CompanyName), Time: "刚刚",
	})
	response.Created(c, h.repo.GetLead(lead.ID))
}
