package handler

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"
)

// ═══════════════════════════════════════════
// 线索查重深化（#31）：模糊匹配 / 批量查重 / 合并仲裁
// ═══════════════════════════════════════════

// FuzzyCheckLeadDuplicate 模糊查重：精确命中 + 公司名相似度候选（创建前校验用）
func (h *Handler) FuzzyCheckLeadDuplicate(c *gin.Context) {
	companyName := strings.TrimSpace(c.Query("companyName"))
	phone := strings.TrimSpace(c.Query("phone"))
	if companyName == "" && phone == "" {
		response.Fail(c, http.StatusBadRequest, "公司名称或电话至少提供一项")
		return
	}

	type candidate struct {
		ID          string  `json:"id"`
		CompanyName string  `json:"companyName"`
		ContactName string  `json:"contactName"`
		Phone       string  `json:"phone"`
		Status      string  `json:"status"`
		Similarity  float64 `json:"similarity"`
		MatchType   string  `json:"matchType"` // exact_phone/exact_name/fuzzy_name
	}

	var exact []candidate
	var fuzzy []candidate
	for _, l := range h.repo.GetAllLeadsRaw() {
		if l.Status == "closed" {
			continue
		}
		if phone != "" && l.Phone == phone {
			exact = append(exact, candidate{l.ID, l.CompanyName, l.ContactName, l.Phone, l.Status, 1, "exact_phone"})
			continue
		}
		if companyName != "" {
			if l.CompanyName == companyName {
				exact = append(exact, candidate{l.ID, l.CompanyName, l.ContactName, l.Phone, l.Status, 1, "exact_name"})
				continue
			}
			if sim := leadNameSimilarity(companyName, l.CompanyName); sim >= 0.6 {
				fuzzy = append(fuzzy, candidate{l.ID, l.CompanyName, l.ContactName, l.Phone, l.Status, round2(sim), "fuzzy_name"})
			}
		}
	}
	sort.Slice(fuzzy, func(a, b int) bool { return fuzzy[a].Similarity > fuzzy[b].Similarity })
	if len(fuzzy) > 10 {
		fuzzy = fuzzy[:10]
	}
	response.OK(c, gin.H{
		"exactHit":  len(exact) > 0,
		"exact":     exact,
		"suspected": fuzzy,
	})
}

// ScanLeadDuplicates 批量查重扫描：按同电话/公司名相似度聚类，返回疑似重复分组
func (h *Handler) ScanLeadDuplicates(c *gin.Context) {
	threshold := 0.75
	if v := c.Query("threshold"); v != "" {
		if t, err := strconv.ParseFloat(v, 64); err == nil && t > 0 && t <= 1 {
			threshold = t
		}
	}

	leads := []model.Lead{}
	for _, l := range h.repo.GetAllLeadsRaw() {
		if l.Status != "closed" {
			leads = append(leads, l)
		}
	}

	parent := make([]int, len(leads))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	union := func(a, b int) {
		ra, rb := find(a), find(b)
		if ra != rb {
			parent[ra] = rb
		}
	}

	for i := 0; i < len(leads); i++ {
		for j := i + 1; j < len(leads); j++ {
			samePhone := leads[i].Phone != "" && leads[i].Phone == leads[j].Phone
			similar := leadNameSimilarity(leads[i].CompanyName, leads[j].CompanyName) >= threshold
			if samePhone || similar {
				union(i, j)
			}
		}
	}

	type item struct {
		ID          string  `json:"id"`
		CompanyName string  `json:"companyName"`
		ContactName string  `json:"contactName"`
		Phone       string  `json:"phone"`
		Status      string  `json:"status"`
		Owner       string  `json:"owner"`
		CreatedAt   string  `json:"createdAt"`
	}
	type group struct {
		Reason string `json:"reason"`
		Items  []item `json:"items"`
	}
	buckets := map[int][]int{}
	for i := range leads {
		r := find(i)
		buckets[r] = append(buckets[r], i)
	}
	groups := []group{}
	for _, idxs := range buckets {
		if len(idxs) < 2 {
			continue
		}
		g := group{Reason: "电话相同或公司名相似"}
		for _, idx := range idxs {
			l := leads[idx]
			g.Items = append(g.Items, item{l.ID, l.CompanyName, l.ContactName, l.Phone, l.Status, l.Owner, l.CreatedAt})
		}
		sort.Slice(g.Items, func(a, b int) bool { return g.Items[a].CreatedAt < g.Items[b].CreatedAt })
		groups = append(groups, g)
	}
	response.OK(c, gin.H{"groupCount": len(groups), "groups": groups})
}

// MergeLeads 合并重复线索：source（body.sourceId）并入 :id（目标保留），
// 跟进记录并入目标，source 置 closed + cleaningStatus=duplicate
func (h *Handler) MergeLeads(c *gin.Context) {
	targetID := c.Param("id")
	var req struct {
		SourceID string `json:"sourceId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if req.SourceID == targetID {
		response.Fail(c, http.StatusBadRequest, "不能合并自身")
		return
	}
	target := h.repo.GetLeadOwnedBy(targetID, h.dataScope(c))
	source := h.repo.GetLeadOwnedBy(req.SourceID, h.dataScope(c))
	if target == nil || source == nil {
		response.NotFound(c, "线索不存在")
		return
	}
	if source.Status == "converted" {
		response.Fail(c, http.StatusBadRequest, "已转化的线索不能作为合并来源，请选择另一方向合并")
		return
	}
	if !h.repo.MergeLead(req.SourceID, targetID) {
		response.Fail(c, http.StatusInternalServerError, "合并失败")
		return
	}
	user := c.MustGet("user").(*model.User)
	h.repo.CreateActivity(model.Activity{
		ID: newSeqID("act"), UserID: user.ID,
		Type: "merge", Icon: "⊕", Text: fmt.Sprintf("合并重复线索「%s」→「%s」", source.CompanyName, target.CompanyName), Time: "刚刚",
	})
	response.OK(c, h.repo.GetLead(targetID))
}

// ── 相似度工具 ──

// leadNameSimilarity 公司名相似度（0-1）：归一化后按 Levenshtein 距离计算
func leadNameSimilarity(a, b string) float64 {
	na := normalizeCompanyName(a)
	nb := normalizeCompanyName(b)
	if na == "" || nb == "" {
		return 0
	}
	if na == nb {
		return 1
	}
	ra, rb := []rune(na), []rune(nb)
	dist := levenshteinDist(ra, rb)
	maxLen := len(ra)
	if len(rb) > maxLen {
		maxLen = len(rb)
	}
	return 1 - float64(dist)/float64(maxLen)
}

// normalizeCompanyName 归一化：小写 + 去除空白与常见组织后缀
func normalizeCompanyName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "（", "(")
	s = strings.ReplaceAll(s, "）", ")")
	for _, suffix := range []string{"有限公司", "股份有限公司", "有限责任公司", "集团", "(中国)", "(china)"} {
		s = strings.TrimSuffix(s, suffix)
	}
	return s
}

func levenshteinDist(a, b []rune) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	curr := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			curr[j] = min3(curr[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		prev, curr = curr, prev
	}
	return prev[len(b)]
}

func min3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
