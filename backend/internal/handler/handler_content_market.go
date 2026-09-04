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
// 内容营销（#2）：内容资产 + 下载留资转线索
// ═══════════════════════════════════════════

func (h *Handler) GetContentAssets(c *gin.Context) {
	items := h.repo.GetContentAssets(c.Query("type"))
	if items == nil {
		items = []model.ContentAsset{}
	}
	response.OK(c, items)
}

func (h *Handler) CreateContentAsset(c *gin.Context) {
	var a model.ContentAsset
	if err := c.ShouldBindJSON(&a); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if a.Title == "" {
		response.Fail(c, http.StatusBadRequest, "标题不能为空")
		return
	}
	if a.Type == "" {
		a.Type = "article"
	}
	user := c.MustGet("user").(*model.User)
	a.CreatedBy = user.Name
	if err := h.repo.CreateContentAsset(&a); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建内容失败")
		return
	}
	response.Created(c, a)
}

func (h *Handler) UpdateContentAsset(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if !h.repo.UpdateContentAsset(c.Param("id"), updates) {
		response.NotFound(c, "内容不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteContentAsset(c *gin.Context) {
	if !h.repo.DeleteContentAsset(c.Param("id")) {
		response.NotFound(c, "内容不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetContentDownloads(c *gin.Context) {
	items := h.repo.GetContentDownloads(c.Param("id"))
	if items == nil {
		items = []model.ContentDownload{}
	}
	response.OK(c, items)
}

// CreateContentDownload 下载留资：记录下载 + 自动转线索（查重拦截）
func (h *Handler) CreateContentDownload(c *gin.Context) {
	asset := h.repo.GetContentAsset(c.Param("id"))
	if asset == nil {
		response.NotFound(c, "内容不存在")
		return
	}
	var d model.ContentDownload
	if err := c.ShouldBindJSON(&d); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if asset.Gated && (d.CompanyName == "" || (d.Phone == "" && d.Email == "")) {
		response.Fail(c, http.StatusBadRequest, "该内容需留资：公司名+电话/邮箱必填")
		return
	}
	d.ContentID = asset.ID
	if err := h.repo.CreateContentDownload(&d); err != nil {
		response.Fail(c, http.StatusInternalServerError, "记录下载失败")
		return
	}
	h.repo.UpdateContentAsset(asset.ID, map[string]interface{}{"download_count": asset.DownloadCount + 1})

	result := gin.H{"downloadId": d.ID, "converted": false}
	// 留资齐全则转线索
	if d.CompanyName != "" && (d.Phone != "" || d.Email != "") {
		phone := d.Phone
		if phone == "" {
			phone = "-"
		}
		if _, dup := h.repo.CheckLeadDuplicate(phone, d.CompanyName); dup {
			result["message"] = "线索已存在，仅记录下载"
		} else {
			contact := d.ContactName
			if contact == "" {
				contact = "-"
			}
			lead := model.Lead{
				ID:             fmt.Sprintf("lead-%d", time.Now().UnixNano()),
				CompanyName:    d.CompanyName,
				ContactName:    contact,
				Phone:          phone,
				Email:          d.Email,
				SourcePrimary:  "content",
				SourceActivity: asset.Title,
				Demand:         fmt.Sprintf("下载内容《%s》", asset.Title),
				Status:         "new",
				CreatedAt:      time.Now().Format("2006-01-02"),
			}
			if err := h.repo.CreateLead(lead); err == nil {
				h.repo.UpdateContentDownload(d.ID, map[string]interface{}{"converted_lead_id": lead.ID})
				h.repo.UpdateContentAsset(asset.ID, map[string]interface{}{"lead_count": asset.LeadCount + 1})
				if created := h.repo.GetLead(lead.ID); created != nil {
					h.rescoreLead(created, "内容留资评分")
					if created.OwnerID == "" {
						h.autoAssignLead(created)
					}
				}
				result["converted"] = true
				result["leadId"] = lead.ID
			}
		}
	}
	response.Created(c, result)
}

// GetContentStats 内容营销效果看板
func (h *Handler) GetContentStats(c *gin.Context) {
	assets := h.repo.GetContentAssets("")
	downloads := h.repo.GetContentDownloads("")
	totalDownloads, converted := 0, 0
	for _, d := range downloads {
		totalDownloads++
		if d.ConvertedLeadID != "" {
			converted++
		}
	}
	type assetRow struct {
		ID        string `json:"id"`
		Title     string `json:"title"`
		Type      string `json:"type"`
		Downloads int    `json:"downloads"`
		Leads     int    `json:"leads"`
	}
	rank := []assetRow{}
	for _, a := range assets {
		dl, ld := 0, 0
		for _, d := range downloads {
			if d.ContentID == a.ID {
				dl++
				if d.ConvertedLeadID != "" {
					ld++
				}
			}
		}
		rank = append(rank, assetRow{a.ID, a.Title, a.Type, dl, ld})
	}
	rate := 0.0
	if totalDownloads > 0 {
		rate = round2(float64(converted) / float64(totalDownloads) * 100)
	}
	response.OK(c, gin.H{
		"assetCount":    len(assets),
		"downloadCount": totalDownloads,
		"converted":     converted,
		"convertRate":   rate,
		"rank":          rank,
	})
}
