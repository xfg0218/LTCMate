package handler

// ═══════════════════════════════════════════
// PL2 项目模板体系 — Handler（#115）
// 覆盖：模板 CRUD、模板子项（里程碑/任务/风险检查项）CRUD、
//       从模板实例化项目对象。
//
// 设计依据 docs/project-lifecycle-design-2026-09-18.md §3.2 / §5.2 #2：
//   G1 通过后根据项目模板生成任务、里程碑和风险检查项；项目经理只调整例外。
//   实例化只做"新增"，绝不覆盖项目已有对象；不触碰项目主状态。
// ═══════════════════════════════════════════

import (
	"net/http"

	"ltcmate/internal/model"
	"ltcmate/pkg/response"

	"github.com/gin-gonic/gin"
)

// ── 模板 CRUD ───────────────────────────────────────────

// GetProjectTemplates 模板列表（可按 ?projectType= 过滤）
func (h *Handler) GetProjectTemplates(c *gin.Context) {
	projectType := c.Query("projectType")
	response.OK(c, h.repo.GetProjectTemplates(projectType))
}

// GetProjectTemplate 模板详情（含里程碑/任务/风险检查项子项）
func (h *Handler) GetProjectTemplate(c *gin.Context) {
	id := c.Param("id")
	tpl, ok := h.repo.GetProjectTemplate(id)
	if !ok {
		response.NotFound(c, "模板不存在")
		return
	}
	response.OK(c, gin.H{
		"template":    tpl,
		"milestones":  h.repo.GetTemplateMilestones(id),
		"tasks":       h.repo.GetTemplateTasks(id),
		"riskChecks":  h.repo.GetTemplateRiskChecks(id),
	})
}

// CreateProjectTemplate 新建模板
func (h *Handler) CreateProjectTemplate(c *gin.Context) {
	var tpl model.ProjectTemplate
	if err := c.ShouldBindJSON(&tpl); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if tpl.Name == "" {
		response.Fail(c, http.StatusBadRequest, "模板名称不能为空")
		return
	}
	tpl.ID = ""
	if err := h.repo.CreateProjectTemplate(&tpl); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建模板失败："+err.Error())
		return
	}
	response.Created(c, tpl)
}

// UpdateProjectTemplate 更新模板
func (h *Handler) UpdateProjectTemplate(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	stripProtectedFields(updates, "id", "createdAt", "updatedAt",
		"milestoneCount", "taskCount", "riskCheckCount")
	if !h.repo.UpdateProjectTemplate(id, updates) {
		response.NotFound(c, "模板不存在")
		return
	}
	response.OK(c, nil)
}

// DeleteProjectTemplate 删除模板（级联删除子项）
func (h *Handler) DeleteProjectTemplate(c *gin.Context) {
	id := c.Param("id")
	if !h.repo.DeleteProjectTemplate(id) {
		response.NotFound(c, "模板不存在")
		return
	}
	response.OK(c, nil)
}

// ── 模板子项：里程碑 ─────────────────────────────────────

// CreateTemplateMilestone 为模板新增里程碑
func (h *Handler) CreateTemplateMilestone(c *gin.Context) {
	templateID := c.Param("id")
	if _, ok := h.repo.GetProjectTemplate(templateID); !ok {
		response.NotFound(c, "模板不存在")
		return
	}
	var m model.TemplateMilestone
	if err := c.ShouldBindJSON(&m); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if m.Name == "" {
		response.Fail(c, http.StatusBadRequest, "里程碑名称不能为空")
		return
	}
	m.ID = ""
	m.TemplateID = templateID
	if err := h.repo.CreateTemplateMilestone(&m); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建模板里程碑失败："+err.Error())
		return
	}
	response.Created(c, m)
}

// UpdateTemplateMilestone 更新模板里程碑
func (h *Handler) UpdateTemplateMilestone(c *gin.Context) {
	mid := c.Param("mid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	stripProtectedFields(updates, "id", "templateId", "createdAt")
	if !h.repo.UpdateTemplateMilestone(mid, updates) {
		response.NotFound(c, "模板里程碑不存在")
		return
	}
	response.OK(c, nil)
}

// DeleteTemplateMilestone 删除模板里程碑
func (h *Handler) DeleteTemplateMilestone(c *gin.Context) {
	mid := c.Param("mid")
	if !h.repo.DeleteTemplateMilestone(mid) {
		response.NotFound(c, "模板里程碑不存在")
		return
	}
	response.OK(c, nil)
}

// ── 模板子项：任务 ───────────────────────────────────────

// CreateTemplateTask 为模板新增任务
func (h *Handler) CreateTemplateTask(c *gin.Context) {
	templateID := c.Param("id")
	if _, ok := h.repo.GetProjectTemplate(templateID); !ok {
		response.NotFound(c, "模板不存在")
		return
	}
	var t model.TemplateTask
	if err := c.ShouldBindJSON(&t); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if t.Title == "" {
		response.Fail(c, http.StatusBadRequest, "任务标题不能为空")
		return
	}
	t.ID = ""
	t.TemplateID = templateID
	if err := h.repo.CreateTemplateTask(&t); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建模板任务失败："+err.Error())
		return
	}
	response.Created(c, t)
}

// UpdateTemplateTask 更新模板任务
func (h *Handler) UpdateTemplateTask(c *gin.Context) {
	tid := c.Param("tid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	stripProtectedFields(updates, "id", "templateId", "createdAt")
	if !h.repo.UpdateTemplateTask(tid, updates) {
		response.NotFound(c, "模板任务不存在")
		return
	}
	response.OK(c, nil)
}

// DeleteTemplateTask 删除模板任务
func (h *Handler) DeleteTemplateTask(c *gin.Context) {
	tid := c.Param("tid")
	if !h.repo.DeleteTemplateTask(tid) {
		response.NotFound(c, "模板任务不存在")
		return
	}
	response.OK(c, nil)
}

// ── 模板子项：风险检查项 ─────────────────────────────────

// CreateTemplateRiskCheck 为模板新增风险检查项
func (h *Handler) CreateTemplateRiskCheck(c *gin.Context) {
	templateID := c.Param("id")
	if _, ok := h.repo.GetProjectTemplate(templateID); !ok {
		response.NotFound(c, "模板不存在")
		return
	}
	var rc model.TemplateRiskCheck
	if err := c.ShouldBindJSON(&rc); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if rc.Title == "" {
		response.Fail(c, http.StatusBadRequest, "风险检查项标题不能为空")
		return
	}
	rc.ID = ""
	rc.TemplateID = templateID
	if err := h.repo.CreateTemplateRiskCheck(&rc); err != nil {
		response.Fail(c, http.StatusInternalServerError, "创建模板风险检查项失败："+err.Error())
		return
	}
	response.Created(c, rc)
}

// UpdateTemplateRiskCheck 更新模板风险检查项
func (h *Handler) UpdateTemplateRiskCheck(c *gin.Context) {
	rid := c.Param("rid")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	stripProtectedFields(updates, "id", "templateId", "createdAt")
	if !h.repo.UpdateTemplateRiskCheck(rid, updates) {
		response.NotFound(c, "模板风险检查项不存在")
		return
	}
	response.OK(c, nil)
}

// DeleteTemplateRiskCheck 删除模板风险检查项
func (h *Handler) DeleteTemplateRiskCheck(c *gin.Context) {
	rid := c.Param("rid")
	if !h.repo.DeleteTemplateRiskCheck(rid) {
		response.NotFound(c, "模板风险检查项不存在")
		return
	}
	response.OK(c, nil)
}

// ── 实例化：模板 → 项目对象 ─────────────────────────────

// InstantiateProjectTemplate 从模板为指定项目生成里程碑/任务/风险检查项。
// POST /projects/:id/instantiate-template  body: {templateId, startDate}
// 语义：仅新增，不覆盖项目已有对象，不改动项目主状态。
func (h *Handler) InstantiateProjectTemplate(c *gin.Context) {
	projectID := c.Param("id")
	if _, ok := h.repo.GetProject(projectID); !ok {
		response.NotFound(c, "项目不存在")
		return
	}
	var req model.InstantiateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "参数错误")
		return
	}
	if req.TemplateID == "" {
		response.Fail(c, http.StatusBadRequest, "templateId 不能为空")
		return
	}
	if _, ok := h.repo.GetProjectTemplate(req.TemplateID); !ok {
		response.NotFound(c, "模板不存在")
		return
	}
	// 允许 body 覆盖 path 的 projectId 缺省；以 path 为准
	startDate := req.StartDate
	result, err := h.repo.InstantiateFromTemplate(projectID, req.TemplateID, startDate)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "模板实例化失败："+err.Error())
		return
	}
	response.Created(c, gin.H{
		"projectId": projectID,
		"generated": result,
	})
}
