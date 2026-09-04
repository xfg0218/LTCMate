package handler

import (
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 阶段 2 线索培育补强
//   - #34 培育内容库（认知/考虑/决策分阶段 + 效果追踪）
//   - #48 冷池管理（三级衰减由调度器写入，此处提供列表/激活）
//   - #35/#50 送达打开模拟追踪（培育触达 + A/B 实验）
// ═══════════════════════════════════════════

// ── 培育内容库（#34）──

func (h *Handler) GetNurtureContents(c *gin.Context) {
	response.OK(c, h.repo.GetNurtureContents(c.Query("stage")))
}

func (h *Handler) CreateNurtureContent(c *gin.Context) {
	var item model.NurtureContent
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if item.Title == "" {
		response.Fail(c, http.StatusBadRequest, "title 必填")
		return
	}
	if item.Stage != "awareness" && item.Stage != "consideration" && item.Stage != "decision" {
		response.Fail(c, http.StatusBadRequest, "stage 仅支持 awareness/consideration/decision")
		return
	}
	user := c.MustGet("user").(*model.User)
	item.CreatedBy = user.ID
	h.repo.CreateNurtureContent(&item)
	response.Created(c, item)
}

func (h *Handler) UpdateNurtureContent(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if stage, ok := updates["stage"].(string); ok {
		if stage != "awareness" && stage != "consideration" && stage != "decision" {
			response.Fail(c, http.StatusBadRequest, "stage 仅支持 awareness/consideration/decision")
			return
		}
	}
	if !h.repo.UpdateNurtureContent(c.Param("id"), updates) {
		response.NotFound(c, "培育内容不存在")
		return
	}
	response.OK(c, nil)
}

func (h *Handler) DeleteNurtureContent(c *gin.Context) {
	if !h.repo.DeleteNurtureContent(c.Param("id")) {
		response.NotFound(c, "培育内容不存在")
		return
	}
	response.OK(c, nil)
}

// GetNurtureContentStats 内容库效果汇总（分阶段发送/打开/留资与打开率）
func (h *Handler) GetNurtureContentStats(c *gin.Context) {
	items := h.repo.GetNurtureContents("")
	byStage := map[string]map[string]int{}
	totalSend, totalOpen, totalLead := 0, 0, 0
	for _, it := range items {
		s := byStage[it.Stage]
		if s == nil {
			s = map[string]int{}
		}
		s["count"]++
		s["send"] += it.SendCount
		s["open"] += it.OpenCount
		s["lead"] += it.LeadCount
		byStage[it.Stage] = s
		totalSend += it.SendCount
		totalOpen += it.OpenCount
		totalLead += it.LeadCount
	}
	openRate := 0.0
	if totalSend > 0 {
		openRate = float64(totalOpen) / float64(totalSend) * 100
	}
	response.OK(c, gin.H{
		"contentCount": len(items),
		"totalSend":    totalSend,
		"totalOpen":    totalOpen,
		"totalLead":    totalLead,
		"openRate":     math.Round(openRate*10) / 10,
		"byStage":      byStage,
	})
}

// ── 冷池管理（#48）──

func (h *Handler) GetColdPoolLeads(c *gin.Context) {
	response.OK(c, h.repo.GetColdLeads())
}

// ReviveColdLead 冷池激活：解除冷池+重置衰减+通知负责人
func (h *Handler) ReviveColdLead(c *gin.Context) {
	id := c.Param("id")
	lead := h.repo.GetLead(id)
	if lead == nil {
		response.NotFound(c, "线索不存在")
		return
	}
	if !lead.IsCold {
		response.Fail(c, http.StatusBadRequest, "线索不在冷池中")
		return
	}
	if !h.repo.ReviveColdLead(id) {
		response.Fail(c, http.StatusBadRequest, "激活失败")
		return
	}
	user := c.MustGet("user").(*model.User)
	if lead.OwnerID != "" {
		h.notifyUser(lead.OwnerID, "nurture", "P2",
			"冷池线索已激活",
			"线索「"+lead.CompanyName+"」已被 "+user.Name+" 从冷池激活，请重新制定跟进计划",
			"/leads/"+lead.ID, lead.ID, "lead")
	}
	response.OK(c, gin.H{"id": id, "revived": true})
}

// ── 送达打开模拟追踪（#35 邮件培育打开 / #50 A/B 打开率）──

// SimulateDeliveryOpens 模拟收件人打开（默认 3 条，幂等：仅标记 delivered 记录）
func (h *Handler) SimulateDeliveryOpens(c *gin.Context) {
	var body struct {
		ResourceType string `json:"resourceType"` // 默认 nurture_execution
		AbTestID     string `json:"abTestId"`
		Count        int    `json:"count"`
	}
	_ = c.ShouldBindJSON(&body)
	if body.ResourceType == "" && body.AbTestID == "" {
		body.ResourceType = "nurture_execution"
	}
	if body.Count <= 0 {
		body.Count = 3
	}
	opened := 0
	for _, d := range h.repo.GetUnopenedDeliveries(body.ResourceType, body.AbTestID, body.Count) {
		if h.repo.MarkDeliveryOpened(d.ID) {
			opened++
		}
	}
	response.OK(c, gin.H{"opened": opened})
}

// SimulateABTestOpens A/B 实验打开模拟（#50）
func (h *Handler) SimulateABTestOpens(c *gin.Context) {
	id := c.Param("id")
	if _, ok := h.repo.GetABTest(id); !ok {
		response.NotFound(c, "A/B测试不存在")
		return
	}
	count, _ := strconv.Atoi(c.DefaultQuery("count", "6"))
	if count <= 0 {
		count = 6
	}
	opened := 0
	for _, d := range h.repo.GetUnopenedDeliveries("", id, count) {
		if h.repo.MarkDeliveryOpened(d.ID) {
			opened++
		}
	}
	response.OK(c, gin.H{"opened": opened})
}

// abTestSignificanceStats A/B 统计增强：分组送达/打开率 + 双比例 z 检验（#50）
func (h *Handler) abTestSignificanceStats(id string) map[string]interface{} {
	stats := h.repo.ABTestStats(id)
	openA := h.repo.CountABTestOpens(id, "a")
	openB := h.repo.CountABTestOpens(id, "b")
	deliveredA, _ := stats["deliveredA"].(int64)
	deliveredB, _ := stats["deliveredB"].(int64)
	rateA, rateB := 0.0, 0.0
	if deliveredA > 0 {
		rateA = float64(openA) / float64(deliveredA)
	}
	if deliveredB > 0 {
		rateB = float64(openB) / float64(deliveredB)
	}
	z, significant := 0.0, false
	nA, nB := float64(deliveredA), float64(deliveredB)
	if nA > 0 && nB > 0 {
		pPool := (float64(openA) + float64(openB)) / (nA + nB)
		if pPool > 0 && pPool < 1 {
			se := math.Sqrt(pPool * (1 - pPool) * (1/nA + 1/nB))
			if se > 0 {
				z = (rateA - rateB) / se
				significant = math.Abs(z) >= 1.96
			}
		}
	}
	stats["openedA"], stats["openedB"] = openA, openB
	stats["openRateA"] = math.Round(rateA*1000) / 10
	stats["openRateB"] = math.Round(rateB*1000) / 10
	stats["zScore"] = math.Round(z*100) / 100
	stats["significant"] = significant
	if significant {
		if rateA >= rateB {
			stats["winner"] = "A"
		} else {
			stats["winner"] = "B"
		}
	}
	return stats
}
