package handler

// ═══════════════════════════════════════════
// 合同上传智能识别（新建合同 → 上传文件 → 自动提取关键信息）
// 支持：.pdf（文本型）/ .docx / .txt；扫描件/图片暂不支持（明确提示）。
// 提取链路：文本抽取 → AI 结构化提取（走现有 AI 网关）→
//           无服务商或失败时降级规则版正则（项目"规则版兜底"约定）。
// ═══════════════════════════════════════════

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/dslipak/pdf"
	"github.com/gin-gonic/gin"

	"ltcmate/internal/model"
	"ltcmate/internal/service"
	"ltcmate/pkg/response"
)

// contractParseFields 合同智能识别结构化结果
type contractParseFields struct {
	Name           string  `json:"name"`           // 合同名称
	CustomerName   string  `json:"customerName"`   // 客户名称
	Amount         float64 `json:"amount"`         // 金额（元，与 Contract.Amount 对齐为 float64，避免 int 截断）
	StartDate      string  `json:"startDate"`      // 开始时间
	EndDate        string  `json:"endDate"`        // 结束时间
	SignDate       string  `json:"signDate"`       // 签约时间
	Signatory      string  `json:"signatory"`      // 签约人
	ServiceContent string  `json:"serviceContent"` // 主要服务内容
}

const contractParseMaxText = 12000 // 送入 LLM 的文本上限（字符）

// ParseContractUpload POST /contracts/parse-upload（multipart: file）
func (h *Handler) ParseContractUpload(c *gin.Context) {
	user := c.MustGet("user").(*model.User)

	fh, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "缺少文件字段 file")
		return
	}
	if fh.Size > maxAttachmentSize {
		response.Fail(c, http.StatusBadRequest, "文件超过 20MB 限制")
		return
	}
	ext := strings.ToLower(filepath.Ext(fh.Filename))
	switch ext {
	case ".pdf", ".docx", ".txt":
	case ".doc", ".png", ".jpg", ".jpeg", ".webp":
		response.Fail(c, http.StatusBadRequest, "暂不支持扫描件/图片与旧版 .doc，请上传文本型 PDF、DOCX 或 TXT")
		return
	default:
		response.Fail(c, http.StatusBadRequest, "不支持的文件类型："+ext)
		return
	}

	// 落盘（临时解析目录，保存成功后由前端转存为合同附件）
	dir := filepath.Join("uploads", "contract-parse")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建上传目录失败")
		return
	}
	safeName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), filepath.Base(fh.Filename))
	savePath := filepath.Join(dir, safeName)
	if err := c.SaveUploadedFile(fh, savePath); err != nil {
		response.Fail(c, http.StatusInternalServerError, "保存文件失败")
		return
	}

	text, err := extractContractText(savePath, ext)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "文本抽取失败："+err.Error())
		return
	}
	text = strings.TrimSpace(text)
	if len([]rune(text)) < 20 {
		response.Fail(c, http.StatusBadRequest, "未能从文件中抽取到有效文本（可能是扫描件，暂不支持图片版合同）")
		return
	}
	if len([]rune(text)) > contractParseMaxText {
		text = string([]rune(text)[:contractParseMaxText])
	}

	fields, method := h.extractContractFieldsByAI(c, user, text)
	if fields == nil {
		fields = extractContractFieldsByRules(text)
		method = "rule"
	}

	excerpt := text
	if len([]rune(excerpt)) > 400 {
		excerpt = string([]rune(excerpt)[:400]) + "…"
	}
	response.OK(c, gin.H{
		"method":   method, // ai / rule
		"fileName": filepath.Base(fh.Filename),
		"filePath": savePath,
		"fileSize": fh.Size,
		"fields":   fields,
		"excerpt":  excerpt,
	})
}

// extractContractText 按文件类型抽取纯文本
func extractContractText(path, ext string) (string, error) {
	switch ext {
	case ".txt":
		b, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		return string(b), nil
	case ".pdf":
		return extractPdfText(path)
	case ".docx":
		return extractDocxText(path)
	}
	return "", fmt.Errorf("未知类型 %s", ext)
}

func extractPdfText(path string) (string, error) {
	r, err := pdf.Open(path)
	if err != nil {
		return "", fmt.Errorf("PDF 打开失败（可能为扫描件或加密文件）: %v", err)
	}
	tr, err := r.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("PDF 文本抽取失败（可能是扫描件）: %v", err)
	}
	b, err := io.ReadAll(tr)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// extractDocxText 解压 docx 读取 word/document.xml 并剥离标签（无第三方依赖）
func extractDocxText(path string) (string, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", fmt.Errorf("DOCX 打开失败: %v", err)
	}
	defer zr.Close()
	for _, zf := range zr.File {
		if zf.Name != "word/document.xml" {
			continue
		}
		rc, err := zf.Open()
		if err != nil {
			return "", err
		}
		raw, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return "", err
		}
		// 段落边界转行，再剥离全部 XML 标签
		s := string(raw)
		s = regexp.MustCompile(`</w:p>`).ReplaceAllString(s, "\n")
		s = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(s, "")
		return s, nil
	}
	return "", fmt.Errorf("DOCX 内未找到 word/document.xml")
}

// extractContractFieldsByAI 走 AI 网关做结构化提取；不可用/失败返回 (nil, "")
func (h *Handler) extractContractFieldsByAI(c *gin.Context, user *model.User, text string) (*contractParseFields, string) {
	aiSvc := service.NewAIService(h.repo)
	if _, err := aiSvc.ActiveProvider(); err != nil {
		return nil, "" // 无服务商 → 规则版兜底
	}
	system := `你是合同信息抽取助手。从用户提供的合同文本中抽取以下字段，严格输出一个 JSON 对象（不要 markdown 代码块、不要解释）：
{"name":"合同名称","customerName":"客户/甲方单位名称","amount":金额数字(单位:元,万元请换算成元),"startDate":"YYYY-MM-DD","endDate":"YYYY-MM-DD","signDate":"YYYY-MM-DD","signatory":"签约人/授权代表姓名","serviceContent":"主要服务内容(100字内概括)"}
无法确定的字段输出空字符串（amount 无法确定输出 0）。日期一律换算为 YYYY-MM-DD。`
	out, err := aiSvc.Chat("contract_parse", "合同上传智能识别", system,
		"请抽取以下合同文本的关键信息：\n"+text, "", "contract", user.ID)
	if err != nil || strings.TrimSpace(out) == "" {
		return nil, ""
	}
	var fields contractParseFields
	if err := json.Unmarshal(extractJSONObject(out), &fields); err != nil {
		log.Printf("[contract-parse] AI 输出解析失败: %v", err)
		return nil, ""
	}
	fields.Name = strings.TrimSpace(fields.Name)
	fields.CustomerName = strings.TrimSpace(fields.CustomerName)
	fields.Signatory = strings.TrimSpace(fields.Signatory)
	if fields.Amount < 0 {
		fields.Amount = 0
	}
	return &fields, "ai"
}

// extractJSONObject 从 LLM 输出中截取第一个 {...} 片段（容忍代码块/前后杂讯）
func extractJSONObject(s string) []byte {
	s = strings.TrimSpace(s)
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end <= start {
		return []byte(s)
	}
	return []byte(s[start : end+1])
}

// ── 规则版兜底（无 AI 服务商时使用） ──

var (
	reContractName  = regexp.MustCompile(`(?:合同名称|合同标题|协议名称)[：:]\s*([^\n\r]{2,80})`)
	reTitleLine     = regexp.MustCompile(`^([^\n\r]{2,60}(?:合同|协议))[^\n\r]*$`)
	reCustomer      = regexp.MustCompile(`(?:甲方|采购方|委托方|发包方)[：:（(]?\s*[:：]?\s*([\p{Han}A-Za-z0-9（）()·]{2,40})`)
	reAmount        = regexp.MustCompile(`(?:合同金额|合同总价|总金额|合同价款|服务费总额|金额)[^0-9]{0,24}([0-9][0-9,，]{0,15}(?:\.[0-9]+)?)\s*(万元|万|元)?`)
	reDateRange     = regexp.MustCompile(`(\d{4})[年./-](\d{1,2})[月./-](\d{1,2})[日号]?\s*(?:起至|起到|至|起|到|—|－|-|~|～)\s*(\d{4})[年./-](\d{1,2})[月./-](\d{1,2})[日号]?`)
	reSignDate      = regexp.MustCompile(`(?:签订日期|签署日期|签约日期|签订时间|签署时间)[：:]*\s*(\d{4})[年./-](\d{1,2})[月./-](\d{1,2})`)
	reSignatory     = regexp.MustCompile(`(?:授权代表|签约人|签署人|委托代理人|签字)[：:]*\s*([\p{Han}·]{2,10})`)
	reServiceBlock  = regexp.MustCompile(`(?:服务内容|项目内容|合作内容|服务范围|服务内容如下)[：:：]?\s*([^\n\r]{10,300})`)
)

func normalizeDate(y, m, d string) string {
	mi, _ := strconv.Atoi(m)
	di, _ := strconv.Atoi(d)
	if mi < 1 || mi > 12 || di < 1 || di > 31 {
		return ""
	}
	return fmt.Sprintf("%s-%02d-%02d", y, mi, di)
}

func extractContractFieldsByRules(text string) *contractParseFields {
	f := &contractParseFields{}
	if m := reContractName.FindStringSubmatch(text); m != nil {
		f.Name = strings.TrimSpace(m[1])
	} else if m := reTitleLine.FindStringSubmatch(text); m != nil {
		f.Name = strings.TrimSpace(m[1])
	}
	if m := reCustomer.FindStringSubmatch(text); m != nil {
		f.CustomerName = strings.TrimSpace(m[1])
	}
	if m := reAmount.FindStringSubmatch(text); m != nil {
		num := strings.NewReplacer(",", "", "，", "").Replace(m[1])
		if v, err := strconv.ParseFloat(num, 64); err == nil {
			if m[2] == "万元" || m[2] == "万" {
				v *= 10000
			}
			// 保留小数（与 Contract.Amount float64 对齐），避免 int() 截断丢失分位
			f.Amount = math.Round(v*100) / 100
		}
	}
	if m := reDateRange.FindStringSubmatch(text); m != nil {
		f.StartDate = normalizeDate(m[1], m[2], m[3])
		f.EndDate = normalizeDate(m[4], m[5], m[6])
	}
	if m := reSignDate.FindStringSubmatch(text); m != nil {
		f.SignDate = normalizeDate(m[1], m[2], m[3])
	}
	if m := reSignatory.FindStringSubmatch(text); m != nil {
		f.Signatory = strings.TrimSpace(m[1])
	}
	if m := reServiceBlock.FindStringSubmatch(text); m != nil {
		f.ServiceContent = strings.TrimSpace(m[1])
	} else {
		// 兜底：首段非空内容摘要
		for _, line := range strings.Split(text, "\n") {
			line = strings.TrimSpace(line)
			if len([]rune(line)) >= 20 {
				r := []rune(line)
				if len(r) > 200 {
					r = r[:200]
				}
				f.ServiceContent = string(r)
				break
			}
		}
	}
	return f
}
