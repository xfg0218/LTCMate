# LTCMate 全栈代码质量调研与改进方案

> 调研日期：2026-09-18 · 范围：backend（84 个 Go 文件 / 5.15 万行）、frontend（118 个组件 / 5.39 万行）、sql/schema（31 个文件 / 203 张表）、deploy/scripts/e2e
> 方法：三路并行深读 + 关键结论逐条人工核验（高危项均已复核到行号）

---

## 一、总体印象

这是一个**功能密度极高、迭代速度极快**的单体 CRM：12 阶段 LTC 全链路全部落地，安全意识在同类项目中偏上（bcrypt+TOTP+分级锁定+JWT 密钥外置+字段级 AES+审计日志），DDL 幂等设计成熟，CSS 分层架构清晰，定时器/监听器清理成对。**核心短板不在"功能缺失"，而在四类工程债**：①越权防护只覆盖主资源、子资源大面积裸奔；②全线无分页 + N+1，数据量上来必然劣化；③测试/CI/代码规模控制近乎缺失，质量全靠人工回归；④巨型文件 + 复制粘贴式前端，维护成本随每个迭代递增。

**做得好的地方**（应保持）：

- 后端：认证安全链完整；`CheckWriteAccess` + `stripProtectedFields` + 审批旁路封堵三位一体；无 handler 直写 SQL 的分层纪律；统一响应信封 + 审计中间件。
- 前端：axios 实例唯一、token 注入统一；401 静默刷新重放、403 明确提示；全 scoped、`!important` 仅 6 处；定时器与全局监听全部成对清理。
- 数据库：金额字段全库统一 DECIMAL/NUMERIC（仅 2 处例外）；58 处 ALTER 全带 IF NOT EXISTS、种子 ON CONFLICT 双保险；bcrypt cost=12；ltcmate.sh 启停脚本质量高（`set -euo pipefail`、/health 轮询 480s、PID 管理）。

---

## 二、问题清单

严重度：🔴 高（安全/数据正确性/稳定性） · 🟠 中（架构/性能/维护性） · 🟡 低

### ~~🔴 H1 子资源路由普遍缺数据范围校验（水平越权）~~ — 已修复（2026-09-18）

<details>
<summary>原始描述</summary>

主资源 PUT/DELETE 有 `CheckWriteAccess`（repository.go:1346-1377），但嵌套路由大面积遗漏，普通销售角色可操作**不属于自己的客户/合同**下的数据：

| 路由 | 位置 | 问题 |
|---|---|---|
| `POST /contracts/:id/orders` (CreateOrder) | handler.go:6458 | 可为任意合同建订单（已核验：无 CheckWriteAccess 调用） |
| `POST /contracts/:id/payments` (CreatePaymentRecord) | handler.go:6664-6681 | 可为任意合同录回款且 status=confirmed 直接核销 |
| `POST /customers/:id/contacts` (CreateContact) | handler.go:4522 | 无属主校验 |
| `POST /customers/:id/follow-ups` (CreateFollowUp) | handler.go:4655 | 无属主校验 |
| `PUT/DELETE /orders/:id/items` | handler.go:6529+ | 无校验 |
| `GET /orders`、`GET /orders/:id`、`GET /orders/:id/items` | handler.go:6443-6457 | 读侧无 scope 过滤 |
| `GET /activities` | handler.go:2386 | 全公司动态对所有人可见 |
| `PUT /todos/:id/toggle` | handler.go:2381 | 任何人可切换他人 todo |

另注：`CheckWriteAccess` 本身是**默认放行**模式（repository.go:1360-1366：未列入白名单的表、无 owner_id 的记录一律 `return true`），新表忘登记即漏防。

</details>

**修复内容：**

- handler.go 新增 `checkParentAccess` 辅助函数，统一对父资源调用 `CheckWriteAccess`
- CreateOrder / CreatePaymentRecord：添加合同级权限校验
- CreateContact / UpdateContact / DeleteContact：添加客户级权限校验
- CreateFollowUp / UpdateFollowUp / DeleteFollowUp：添加客户级权限校验
- CreateOrderItem / UpdateOrderItem / DeleteOrderItem：通过订单项关联订单进行权限校验
- ToggleTodo：添加所有权校验（支持 Self/Dept/All 三种模式）
- GetActivities：改用 `GetActivitiesByScope` 按数据范围过滤 user_id
- GetOrders / GetOrder / GetOrderItems：改用 `GetOrdersByScope` 按 owner_id 过滤
- repository.go 新增 `DB()`、`GetOrderItemByID`、`GetActivitiesByScope`、`GetOrdersByScope` 方法

### ~~🔴 H2 附件下载无鉴权~~ — 已修复（2026-09-18）

<details>
<summary>原始描述</summary>

`GET /attachments/:id/download`（路由 handler.go:488）**无 PermMiddleware 也无属主校验**，实现（handler_stage3.go:107-119）直接 `c.File(att.FilePath)`。任何登录用户可下载任意合同/客户的附件。上传/列表/删除都有权限，唯独下载裸奔。

</details>

**修复内容：**

- 路由添加 `PermMiddleware("customer:view")` 角色权限门控
- Handler 新增 `checkAttachmentReadAccess` 辅助函数，校验用户对父资源（customer/opportunity/lead/contract/quotation）的行级读权限
- 支持 Self/Dept/All 三种数据范围模式

### 🟠 H3 全线无分页 + N+1 查询 — N+1 已修复（2026-09-18），分页待后续

<details>
<summary>原始描述</summary>

- 1029 条路由无一支持 page/pageSize；GetCustomers/GetOpportunities/GetContracts/GetLeads 全表 `Find()`（repository.go:1900-1952、3005-3010）。
- 前端 `fetchAll()`（stores/data.js:63-74）一次拉 10 类实体全量进内存，写后全量 refetch（70 处），一次保存触发 10 个端点请求。
- N+1：GetCustomers 每客户 2 次额外查询（repository.go:849-855、1903-1906）；`RefreshAllCustomerChurn` 全量客户 × 每客户 NPS/工单查询（repository.go:9443-9445），**每小时执行一次**。
- 索引已靠 26/27 号补丁追赶（自述"19 张含 owner_id 的表仅 6 张有索引"），但排序索引建在 VARCHAR 时间列上仅因 ISO 字符串序巧合可用。

</details>

**已修复（N+1 查询）：**

- `GetCustomers` 改用 `loadCustomerJSONBatch` 批量加载联系人和跟进记录（2N → 2 查询）
- `RefreshAllCustomerChurn` 改用批量加载：联系人/跟进 + NPS 评分 + 工单计数（4N → 4 查询）
- 新增 `batchGetContactsRel`、`batchGetFollowUpsRel`、`batchGetLatestNPS`、`batchGetOpenTicketCounts` 批量查询函数

**待后续（分页）：**

- 全线分页需要前后端联动改造，影响面较大，建议作为独立迭代

### ~~🔴 H4 核心主表字段类型错误~~ — 已修复（2026-09-18）

<details>
<summary>原始描述</summary>

- `contracts.amount INTEGER`（10_contract.sql:19）、`opportunities.amount INTEGER`（06_opportunity.sql:8）：超 21 亿溢出、丢小数；同文件 `contract_payment_plans.amount` 却是 `DECIMAL(14,2)`——同域两套语义。
- `customers/leads/contracts/opportunities` 等核心表的 created_at/updated_at/sign_date 等大量用 `VARCHAR(32)`（04_customer.sql:50-51、05_lead.sql 19 处、10_contract.sql:26-29），无法做时间运算/范围索引；`orders` 却用 TIMESTAMPTZ（11_order_payment.sql:28-29）。

</details>

**修复内容（金额字段）：**

- 新增迁移脚本 `sql/schema/32_h4_field_types.sql`：`contracts.amount` 和 `opportunities.amount` 从 INTEGER 改为 DECIMAL(14,2)
- Go model 更新：`Contract.Amount` 和 `Opportunity.Amount` 从 `int` 改为 `float64`
- 全链路类型修复：handler/repository 层所有涉及金额计算的变量和结构体字段统一为 `float64`
- 格式化字符串修复：所有 `fmt.Sprintf` 中的 `%d` 改为 `%.0f` 以适配 float64 类型
- 所有测试通过验证

**待后续（时间列迁移）：**

- 时间列从 VARCHAR(32) 迁移到 TIMESTAMPTZ 需要分步进行，建议作为独立迭代

### ~~🔴 H5 调度器稳定性缺陷~~ — 已修复（2026-09-18）

<details>
<summary>原始描述</summary>

- 7 个调度器 goroutine **全部无 recover()**（已核验：grep 无匹配）——任一 job panic 直接击穿整个进程（main.go 无 signal 处理，进程死了靠 systemd Restart=always 拉起，但正在处理的请求全部中断）。
- 并发写无互斥：runChurnSweep 直改客户流失字段（crm_scheduler.go:731-757）与 UpdateCustomer 请求并发可能互相覆盖。
- 无优雅退出：main.go 无 `signal.Notify`/`Shutdown`，ticker 不 Stop。

</details>

**修复内容：**

- 新增 `scheduler_utils.go`：`schedulerManager` 统一管理所有 ticker 生命周期
- `safeRun` / `runSchedulerWithRecovery` 包装所有调度任务，`defer recover()` 捕获 panic
- 7 个调度器全部改用 `runSchedulerWithRecovery`（Marketing/CRM/AR/Delivery/Task/Retention/Acquisition）
- main.go 添加 `signal.Notify` 监听 SIGINT/SIGTERM
- 优雅退出：停止所有调度器 ticker → HTTP server Shutdown（10s 超时）
- 新增 `StopAllSchedulers()` 导出函数供 main.go 调用

**待后续（并发写互斥）：**

- runChurnSweep 等写操作与 API 请求的并发冲突需要更细粒度的锁设计，建议独立迭代

### ~~🔴 H6 AI 超时失效~~ — 已修复（2026-09-18）

<details>
<summary>原始描述</summary>

各 provider 构造的 60s Timeout client 是死代码，`doPost` 实际用 `http.DefaultClient.Do`（ai/provider.go:107，已核验）——LLM 调用可无限挂起，进而拖住请求 goroutine。降级链本身设计是好的（无 provider→规则版兜底）。

</details>

**修复内容：**

- `doPost` 改用包级 `httpClient`（60s 超时），替代 `http.DefaultClient.Do`
- 清理 4 个 provider（DeepSeek/Qwen/Kimi/Hunyuan）中冗余的 `client *http.Client` 字段
- `NewProvider` 不再初始化无用的 client 实例
- 新增测试 `TestDoPostUsesConfiguredTimeoutClient` 验证超时生效

### 🔴 H7 质量保障体系近乎缺失

- 后端：全仓仅 2 个测试文件、6 个测试函数、154 行，覆盖 5.15 万行的极小角落。
- E2E：断言多为 `expect(text.length).toBeGreaterThan(20)` 这类弱断言；大量 `test.skip(true, ...)` 页面不渲染即跳过而非失败（ltc-flow.spec.cjs:34/57/83/90/107）；404 API 错误被显式过滤不计为错误（:43），**掩盖后端故障**。
- 无 CI（.github/workflows 不存在，deploy/README 里的流水线纯为纸面）；前端无 ESLint/Prettier/TS 任何配置。

### 🟠 M1 巨型文件与"按阶段"组织

handler.go 12597 行、repository.go 9863 行、model.go 4545 行；`RegisterRoutes` 单函数 1290 行注册 1029 条路由；44 个 handler 文件以 stage3~7/phase9~12 命名而非业务域。Handler 直接承担业务编排（AdvanceContract 内含状态机+回款校验+事件触发，handler.go:2308-2364），service/ 仅 1 个文件。空目录：internal/config/、internal/middleware/（中间件实际在 handler 包内）。

### 🟠 M2 前端巨型 Store + 组件抽象率 3.4%

- stores/data.js 2277 行、565 个 action 堆在单一 store；`api/` 目录为空（axios 实例藏在 stores/app.js:28，README 声称有接口封装层）；`utils/` 目录也为空。
- >800 行组件 13 个（CustomerDetailView 2273、OpportunityDetailView 2271、ProjectDetailView 1876、QuotationDetailView 1873、PresalesView 1507、NurtureView 1409…）；views 共 43291 行 vs components/ 仅 1492 行。
- 复制粘贴：`.modal-overlay{` 样式在 22 个视图重复定义；`statusLabel` 18 份、`statusBadge` 13 份；原生 `confirm()` 128 处 vs ConfirmDialog 组件仅 2 处使用；57 个视图直接 import api 绕过 store。

### 🟠 M3 API 层健壮性

- axios 无 timeout（全项目 grep "timeout" 零结果），请求可无限挂起。
- `_unwrap`（data.js:2265-2276）不校验业务码，HTTP 200 但 code 为失败时静默当成功。
- refresh token 竞态：app.js:60-72，首个 401 刷新完成后 `refreshPromise = null`，迟到的并发 401 用已轮换的旧 refreshToken 再次刷新，可能误登出。
- v-perm 指令仅 `mounted` 钩子（main.js:25-32），权限变更不响应。

### 🟠 M4 数据完整性：零外键

203 张表无一条 FOREIGN KEY 约束（orders.contract_id、contracts.customer_id 均为裸 VARCHAR(64)），孤儿数据无数据库层防护；schema 与 GORM 模型双源，漂移靠 24~28 号补丁追赶（24 号自述"模型已有字段 schema 缺列致 42703 错误"）。事务稀缺：9863 行 repository 仅 5 处 Transaction。

### 🟠 M5 i18n 两极分化

6 个视图零 `$t` 调用（LeadListView 209 处硬编码中文、NurtureView 460 处）；zh-CN 2721 个 key vs en-US 2398——**英文包缺 323 个 key**；路由标题硬编码中文与 i18n key 混用。

### 🟠 M6 版本管理卫生

- backend/ltcmate-server 33MB 二进制被 git 跟踪且当前 M 状态（仓库对象已达 38MB），每次构建新增全量 blob。
- backend/uploads/ 用户上传文件入库。
- scripts/ 下 12 个脚本已删（package.sh/backup_db.sh/restore_db.sh…），deploy/README.md:9 仍引用 `bash scripts/package.sh`——**出包流程不可复现**。
- 口径漂移：README"199 张表"实际 203；99_drop.sql 声称 202 张但漏 DROP work_reports；docs/ 目录为空。

### 🟡 低危摘录

- AES 回退密钥：crypto.go:16-18 未设 LTC_AES_KEY 时用源码内置密钥，与 JWT"缺密钥拒启"策略不一致（中偏高，见方案 P0-4）。
- refresh token 无吊销机制（登出/改密后旧 7 天 token 仍有效，靠每请求查库兜底）。
- msggw LogSender 直接返回 Delivered:true（短信/邮件均为模拟——若是设计内 L1 可接受，但需在 UI 明示）。
- uploads/contract-parse 临时文件无清理机制。
- 路由守卫无权限时 next('/workbench')，恰无 workbench:view 的用户会循环重定向。
- vite 无 rollupOptions 分包；Playwright 仅 Chromium。
- GetActivities/GetOrders 等读侧接口无 scope——同 H1 归并处理。

---

## 三、改进方案（分四阶段，按投入产出排序）

### Phase 0 · 安全止血（约 1 周，改动小、收益最大）

1. **子资源越权（H1）**：给上表 8 组路由统一补 `h.repo.CheckWriteAccess("contracts"/"customers"/"orders", parentID, scope)`；读侧列表接口套 `applyOwnerScope`。中期做法：把"父资源 + 权限键"做成路由注册的声明式字段，由一个 `ScopeMiddleware(resource, parentParam)` 统一执行，新路由不再靠手工记得。同时把 `CheckWriteAccess` 的默认放行改为**默认拒绝 + 显式白名单豁免**（只读配置表等无 owner 概念的表登记进豁免表）。
2. **附件下载（H2）**：`/attachments/:id/download` 加 `PermMiddleware("customer:view")` + 属主校验（按 attachment 关联的实体走 CheckWriteAccess）；更彻底的方案是换签名 URL（HMAC + 过期时间戳）。
3. **AI 超时（H6）**：provider.go doPost 改用各 provider 自带的 client（一行修复）；顺手给 msggw 真实发送路径预留 ctx 超时。
4. **AES 回退密钥**：与 JWT 对齐——未设 LTC_AES_KEY 时拒绝启动或明确警告降级（若已有存量密文需先写迁移再切换）。

### Phase 1 · 稳定性与数据正确性（约 1~2 周）

5. **调度器框架（H5）**：抽 `runJob(name, fn)` 包装器（defer recover + 耗时/错误日志）；main.go 加 `signal.NotifyContext` + `http.Server.Shutdown` + ticker.Stop；churn 等批量更新改 `UPDATE ... WHERE` 单语句或带 `updated_at > 扫描起点` 的乐观条件，避免与用户写互相覆盖。
6. **金额字段（H4）**：新增 30_typing_fix.sql：`contracts.amount`、`opportunities.amount` `INTEGER → NUMERIC(14,2)`（`USING amount::numeric(14,2)`）；同步 model.go 字段类型（int64→float64/decimal 库）与前端展示格式。先行导出现值做溢出排查。
7. **时间字段（H4）**：VARCHAR→timestamptz 迁移风险大（Go 模型 string→time.Time 波及数百处），建议**新表一律 timestamptz、存量按域分批迁**（先 orders 已是 timestamptz 的域，再 contracts→customers→leads），每批一个 `USING` 转换脚本 + 回填校验。在迁移完成前，禁止再新增 VARCHAR 时间列（写一条 review checklist）。

### Phase 2 · 性能（约 2~4 周，与 Phase 1 并行）

8. **服务端分页（H3）**：repository 层统一 `ListQuery{Page, PageSize, Sort, Filters}`，handler 统一解析；首批给 customers/leads/opportunities/contracts/orders/tickets 六大列表接前端分页（前端列表页已有 1 处分页样板可推广）。列表默认 20 条 + total 计数。
9. **N+1（H3）**：GetCustomers 改 `Preload` 或聚合子查询；`RefreshAllCustomerChurn` 改为 SQL 聚合（一条 GROUP BY 拿全部客户的 NPS/工单数），每小时 → 每天凌晨一次 + 增量。
10. **前端按需加载**：fetchAll 拆成按视图拉取；写后 refetch 改为局部更新（乐观更新或仅重拉受影响实体）。
11. **axios 健壮性（M3）**：timeout 30s；`_unwrap` 校验 envelope code 非成功时 throw；修复 refreshPromise 竞态（刷新期间共享同一 promise，失败后统一登出）。

### Phase 3 · 工程化基建（并行推进，一次性投入）

12. **CI（H7）**：GitHub Actions 三条流水线——`go vet + go test`、`npm build`、Playwright（先单 Chromium）；PR 必须绿。
13. **补关键单测（H7）**：优先覆盖纯函数与安全边界：`CheckWriteAccess`、`applyOwnerScope`、`ValidatePasswordPolicy`、`stripProtectedFields`、审批流节点解析、金额重算。这批不需要 mock DB，性价比最高。
14. **E2E 加固（H7）**：删掉 `test.skip(true)` 的容错跳过改为真实断言；取消 404 过滤（至少 fail-on-404 for core APIs）；加一条"销售角色访问他人合同订单被 403"的越权回归用例（直接验证 H1 修复）。
15. **仓库卫生（M6）**：`git rm --cached backend/ltcmate-server backend/uploads/*`；.gitignore 补 `backend/ltcmate-server`、`backend/uploads/`；从 git 历史恢复 scripts/package.sh（备份/恢复脚本同法）；README 表数改 203、补 docs/ 或删空目录；99_drop.sql 补 work_reports。
16. **代码规范**：引入 ESLint(vue3 flat config) + Prettier + `vue/multi-word-component-names` 等最小规则集；gofmt/goimports 已默认，加 `go vet` 进 CI。

### Phase 4 · 架构偿还（长期渐进，随迭代摊销）

17. **后端拆包（M1）**：按业务域拆 handler（lead/customer/opportunity/contract/order/...），`RegisterRoutes` 拆成每域一个 `RegisterXxxRoutes(api *gin.RouterGroup)`；新代码先落位新结构（增量冻结旧文件），禁止 handler.go 继续膨胀。业务编排下沉 service 层（现有 AdvanceContract 类逻辑逐步搬移）。
18. **前端重构样板先行（M2）**：以 AdminUserView.vue（公共组件+i18n+ConfirmDialog 齐备）为样板，抽 4 个高复用组件：`PageList`（搜索+表格+分页）、`AppModal`（统一替代 22 份 modal-overlay）、`ConfirmDialog`（替代 128 处原生 confirm）、`StatusBadge`（统一 18 份 statusLabel）；data.js 按域拆 store（stores/leads.js 等），api/ 目录真正建立（api/client.js + 按域模块），让"README 描述的架构"成真。每迭代重构 1~2 个视图，不做大爆炸重写。
19. **i18n 补齐（M5）**：写脚本 diff zh/en key 集合，机器翻译初稿 + 人工校对补 323 个缺失 key；6 个零 $t 视图优先补（或明确声明"中文优先模块"从 i18n 清单剔除，避免半吊子状态）。
20. **数据完整性（M4）**：外键暂不建议一步加全（存量脏数据未知），先跑孤儿数据巡检 SQL（LEFT JOIN ... IS NULL）出报告，再按域补 FK（`NOT VALID` + 验证后 `VALIDATE CONSTRAINT`，不锁表）；事务先补多步写操作（DeleteApproval 三步写、CreateOrder+订单项等）。

---

## 四、优先级矩阵

| 问题 | 修复成本 | 风险 | 建议 |
|---|---|---|---|
| H1/H2 越权 | 低（每处数行） | 高（数据泄露/篡改） | 立即修 |
| H6 AI 超时 | 极低（一行） | 高（可用性） | 立即修 |
| H5 调度器 panic | 低 | 高（整进程崩溃） | 立即修 |
| H4 金额类型 | 中 | 高（数据正确性） | 本迭代修 |
| H3 分页/N+1 | 中 | 中（随数据量恶化） | 1 个月内 |
| H7 测试/CI | 中 | 高（长期质量） | 并行启动 |
| M1/M2 架构 | 高 | 中（维护成本） | 渐进摊销 |
| M4 外键 | 中 | 中 | 先巡检后补 |
