# LTCMate 全量审计问题修复 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 关闭 `code-review-2026-09-18.md`、`logic-bugs-2026-09-18.md` 与 `project-lifecycle-design-2026-09-18.md` 中全部已确认问题，并为关键业务闭环建立可重复的验证。

**Architecture:** 保持 Go/Gin/GORM 单体和 Vue 3 结构不变，以领域边界收口状态机、权限和数据校验。先合并当前工作区已存在的修复，再以共享校验函数、受控状态变更和增量 SQL 迁移消除重复逻辑；前端只消费受权限保护、分页和状态一致的接口。

**Tech Stack:** Go 1.25+、Gin、GORM、PostgreSQL、Vue 3、Pinia、Vite、Playwright。

## Global Constraints

- 不执行 `git reset`、`git restore`、`git clean`，不覆盖当前工作区既有未提交修改。
- 不修改 `backend/ltcmate-server` 和历史上传文件，除非用户明确要求重新构建或清理产物。
- 所有新业务状态必须在模型、迁移、后端校验、调度器、前端标签和测试中使用同一字典。
- 金额运算必须使用 DECIMAL/NUMERIC 语义与统一容差；财务事件不可由项目或验收页面直接伪造。
- 所有子资源读写必须继承父资源的数据范围校验；附件下载必须验证资源访问权。
- 每批修改先写或补充失败测试，再实现、运行受影响包测试，最后运行全量回归。

---

## 修复覆盖与依赖

当前工作区已有 50 余处未提交修改，且与 `handler.go`、`repository.go`、`model.go`、调度器、获客模块及 SQL 迁移重叠。实施只能做函数级增量合并，禁止重置、恢复或整文件替换。`backend/ltcmate-server` 和上传文件不是源码修复目标，不纳入提交。

| 批次 | 覆盖项 | 前置依赖 | 完成标准 |
|---|---|---|---|
| B0 | H7、H1/H2/H6、F1/F2/F4/F5/F9、A1-A3 | 无 | 建好可信测试基架；权限、财务输入、审批和核心统计的止血项可验证 |
| B1 | H5、A4-A10、F3/F6/F7/F10-F13、M1-M4/M7-M9 | B0 的状态语义与测试 | 调度、审批、账龄、预测、留存规则在边界场景正确 |
| B2 | H4/H3/M3、F8/A6/M5/M6/M10/M11 | 先统一金额、时区及分页接口契约 | 迁移可回填；前端不依赖全量拉取；口径一致 |
| B3 | 生命周期 PL1-PL5 | H1、H4 及资金链路稳定 | 阶段门、工作项关联和验收商业协同端到端可追踪 |
| B4 | 工程债 M1/M2/M4-M6 和其余低危项 | B3 的接口稳定 | 结构、文档和部署说明与实现一致 |
| B5 | 全量回归与迁移演练 | 所有批次 | 后端测试、前端构建、关键 E2E、schema 重复执行及审计矩阵全部通过 |

### 已确认的冲突与处理顺序

1. H4 与 F8 必须使用同一金额/时间迁移，不能分别修改模型与 SQL。
2. 项目验收自动开票调整（PL4）必须在 F2/F3/F9 资金规则稳定后实施，避免同一付款计划被多个流程改写。
3. H1 的默认拒绝式子资源授权前，需要先登记项目工作项等新增子资源，避免阶段门上线后被权限误拦截。
4. 先修审批和调度语义（A1-A5），再抽取 H5 的 panic/生命周期包装，保证故障语义可测试。
5. 分页上线会破坏 `fetchAll()` 契约，因此 H3 与前端 store 改造必须同批发布。

### 测试策略

- 使用表驱动 Go 单测覆盖账龄桶、金额额度、阶段转移、审批条件与超时；使用 `httptest` 验证 AI 客户端超时。
- 使用隔离 PostgreSQL 覆盖双用户 403、附件下载、回款重算、防重复开票、三节点审批、生命周期和线索回收。
- CI 依次执行 schema 两次初始化与 catalog 断言、`go vet ./...`、`go test ./...`、前端 `npm run build`，再以固定夹具运行主链 Playwright E2E。
- 现有 Playwright 的 `skip`、弱文本断言和 404 过滤不得作为放行依据，必须替换为可失败的业务断言。

### Task 1: 建立修复基线与验收矩阵

**Files:**
- Modify: `docs/superpowers/plans/2026-09-18-full-audit-remediation.md`
- Modify: `docs/code-review-2026-09-18.md`
- Modify: `docs/logic-bugs-2026-09-18.md`
- Modify: `docs/project-lifecycle-design-2026-09-18.md`

- [ ] 对每条 H、F、A、M 和项目协同断点记录当前代码位置、现有工作区修复状态、目标提交批次和测试用例。
- [ ] 仅在确认代码和测试均存在后把条目标记为“已修复”；代码已变更但未验证时标记“待验证”。
- [ ] 记录所有迁移的前后兼容性、数据回填 SQL 和回滚方案。

### Task 2: 权限、财务输入和数据类型基础

**Files:**
- Modify: `backend/internal/handler/handler.go` 及各资源 handler
- Modify: `backend/internal/repository/repository.go`
- Modify: `backend/internal/model/model.go`
- Modify: `sql/schema/*.sql`
- Create: 对应 Go 权限、状态机和金额测试文件

- [ ] 将父资源数据范围校验收口为可复用 helper，并应用到订单、回款、联系人、跟进、订单项、附件和待办子资源。
- [ ] 将附件下载迁移到权限与属主验证后的处理器。
- [ ] 拒绝负数、零额、超合同额度及客户端伪造的确认回款；金额字段不可在确认后绕过核销重算。
- [ ] 将合同、商机的金额和关键时间迁移为 `NUMERIC`、`TIMESTAMPTZ`，并提供旧字符串数据的解析和异常记录。

### Task 3: 资金链路、审批和调度器状态机

**Files:**
- Modify: `backend/internal/handler/handler.go`
- Modify: `backend/internal/handler/handler_order_ar_phase9.go`
- Modify: `backend/internal/handler/crm_scheduler.go`
- Modify: `backend/internal/handler/ar_scheduler.go`
- Modify: `backend/internal/repository/*.go`
- Create: 资金、审批和调度器集成测试

- [ ] 修复开票计划状态、预测去重、活跃商机、ROI、账龄、浮点截断、坏账口径和删除回款后的反向状态。
- [ ] 用当前节点激活时间而非审批单创建时间计算超时；升级必须激活下一审批步骤，自动拒绝必须清理待办。
- [ ] 从业务实体重算审批条件变量，禁止使用客户端 payload 决定金额阈值或审批路径。
- [ ] 所有后台 job 使用 panic 隔离、超时和可停止的生命周期；AI 请求使用显式超时 HTTP client。

### Task 4: 营销、留存和项目全周期闭环

**Files:**
- Modify: `backend/internal/repository/repository.go`
- Modify: `backend/internal/repository/acquisition_phase12.go`
- Modify: `backend/internal/handler/marketing.go`
- Modify: `backend/internal/handler/*scheduler*.go`
- Modify: 项目模型、项目 handler、项目详情与工作台页面
- Create: 营销规则、项目阶段门与验收协同测试

- [ ] 修复最新跟进、SLA 升级、公海回收、评分衰减、行为频控、线索合并、空公司查重、工单 SLA、商机终态与 EDM/续约边界。
- [ ] 将项目状态推进收口至阶段门，补齐项目角色、里程碑、工作项关联、变更、验收和商业协同的最小数据结构。
- [ ] 把验收后的自动开票改为受控的开票条件核对待办，不直接改写财务状态。

### Task 5: 性能、前端访问与质量门禁

**Files:**
- Modify: `backend/internal/repository/*.go`
- Modify: `frontend/src/stores/data.js`、相关列表和详情视图
- Create: `.github/workflows/*.yml`
- Create: 后端单元/集成测试与 Playwright 测试

- [ ] 为主列表和关联查询实现统一 `page/pageSize`、总数和稳定排序，消除写后全量拉取与已识别 N+1。
- [ ] 前端替换全量 `fetchAll()` 依赖为按页读取、局部失效刷新和错误可见提示。
- [ ] CI 至少执行 Go 测试、前端构建、迁移校验和关键 Playwright 流程；404 或弱断言不得被静默跳过。

### Task 6: 迁移演练与审计关闭

**Files:**
- Modify: `docs/superpowers/plans/2026-09-18-full-audit-remediation.md`
- Modify: 三份审计/设计文档的修复状态

- [ ] 在空库和含历史数据的副本上执行迁移，确认金额、时间、状态和外键回填无损。
- [ ] 运行后端测试、前端构建、E2E 和静态检查；记录命令、版本和结果。
- [ ] 按问题编号逐条复核，未达到验收标准的条目不得标记完成。
