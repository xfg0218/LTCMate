# LTCMate 设计流程 / 实现 / 安全综合审查报告

**日期**: 2026-10-23
**范围**: backend (124 Go 文件, ~59,000 行, 1,053 条路由) / frontend (44,800+ 行视图, 63 个视图) / sql/schema (207 张表) / deploy / scripts
**方法**: 三路并行代码审查（架构实现 / 安全专项 / 前端+DB+工程化），全部结论带 文件:行号 证据

---

## 〇、总体判断

项目整体安全意识**高于同类平均水平**（JWT 密钥强制外置、CORS 白名单、bcrypt、TOTP、审计日志、赢单/审批链路的事务+行锁+CAS+对账设计、SQL 注入面近乎为零）。但存在三类系统性短板：

1. **设计流程缺位**：规范（外键、时间类型、行级权限、分层）没有在建表/编码前确立，历史上依赖多批审查修复分片追认；这些补丁现已收敛进唯一的 `sql/schema/00_schema.sql`。
2. **实现纪律不均**：高质量的链路（审批运行时、赢单级联）与低质量的链路（发票→应收、阶段推进）并存；错误处理纪律是最大的债。
3. **文档承诺 > 实现**：备份、监控、TOTP 2FA、字段加密在文档/README 中声明为已有，实际未实现或不可用。

---

## 一、安全问题（按严重程度）

### 高危

| # | 问题 | 证据 | 影响与方向 |
|---|------|------|-----------|
| S1 | **真实凭证曾提交进 Git 历史**：`deploy/ltcmate.env`（31 行、0 个 CHANGE_ME，含 DB 密码/JWT secret/AES key）存在于 commit `b89c2ad/15c854b/42d1fe0`，`fe00cf9` 仅从工作树删除未清史 | `git log --all`；`.gitignore` 的 `*.env` 是事后加的 | JWT secret 泄露 = 可伪造任意管理员 token。**方向**：立即轮换 DB 口令 / `LTC_JWT_SECRET` / `LTC_AES_KEY`；`git filter-repo` 清史；CI 加 gitleaks + push protection |
| S2 | **登录零限流 + 账号级锁定可被武器化**：失败锁定只按账号计数，且锁定判定在密码校验**之前**（`handler.go:246-250`）；README 公开全部演示账号名 | `handler.go:234-373`；全仓无 rate limit 依赖 | 撞库无成本；连发 5 次错密码即可锁死 CEO/财务 15-30 分钟，可无限重复。**方向**：IP+账号+全局三层限流；锁定判定后置；401/423 统一文案防枚举 |
| S3 | **水平越权普遍**：660 个写接口仅 23 处 `CheckWriteAccess`，且该函数 fail-open（表不在白名单或 owner 为空直接放行，`repository.go:1453-1467`）。实锤点：`DELETE /attachments/:id` 无任何归属校验且物理删文件（`handler_stage3.go:175-184`）；合同变更审批不校验审批人身份、提交人可自批（`handler.go:5112-5150`）；`GET /api/users` 任意登录用户可拉全员名单 | 抽查多接口无 `OwnedBy`/`checkParentAccess` | CRM 核心资产（客户/合同/附件）可跨销售互相读写。**方向**：行级校验下沉为强制机制——`CheckWriteAccess` 改 fail-closed；子资源路由统一挂 `checkParentAccess`；写越权回归测试（sales2 访问 sales1 必须 403） |
| S4 | **自助改密不校验原密码 + 无找回流程**：`PUT /auth/me` 直接改 `password`（`handler.go:515-555`） | 无 `oldPassword` 字段；全仓无 forgot-password | 被窃 token（2h 有效）可一步固化账号接管。**方向**：改密必验旧密码并限流；补一次性短时效重置 token 流程 |
| S5 | **弱口令演示种子需显式管控**：`INIT_SQL=1` 会在 `00_schema.sql` 后执行 `01_seed.sql`（admin/admin123），基础演示用户仍未统一设置 `must_change_password`；README 明文列出初始口令 | `01_seed.sql:348-365` vs Go 路径 `repository.go:401-411`（有门禁+强制改密） | 生产环境不得启用演示 seed；后续应增加 `DEMO_MODE` 门禁并从 README 移除口令表 |

### 中危

| # | 问题 | 证据 |
|---|------|------|
| S6 | Refresh token 轮换无重用检测、无 jti；注销靠 `token_version` 全量踢线（无法单端下线） | `token.go:44-57`、`handler.go:376-430` |
| S7 | AES 字段加密**实际未生效**：`EncryptField` 全仓零调用；未设 `LTC_AES_KEY` 时回退硬编码密钥且只警告不拒启（与 JWT 策略不对齐）；短密钥补零 | `crypto.go:16-30`、`repository.go:43-51` |
| S8 | `mustChangePassword` 仅前端路由守卫，服务端不拦截——curl 带 token 可绕过 | `AuthMiddleware` 无检查 |
| S9 | TOTP 形同虚设：失败不计次不限流（可穷举 10^6）；**前端无 TOTP 输入入口**，admin/finance 强制 2FA 后实际无法登录 | `handler.go:264-273`；前端 grep totp 0 命中 |
| S10 | AI Provider APIKey / TOTP secret 明文入库；`UpdateAIProvider` 接收任意 map 直接写库（mass assignment） | `handler.go:8385-8423`、`model.go:3910` |
| S11 | 63 处 500 响应回传 `err.Error()`，泄漏表名/约束/路径指纹 | 全 handler 分布 |
| S12 | DB 默认 `sslmode=disable`（远程库场景链路明文） | `database.go:44` |
| S13 | 无安全响应头（CSP/XFO/nosniff/HSTS 全缺），叠加 token 存 localStorage 放大 XSS 后果 | 全仓 0 命中 |
| S14 | 附件域：列表无范围、删除无归属、bid/project 不校验（`tableMap` 缺项 return true） | `handler_stage3.go:100-184` |

### 低危（摘要）
匿名接口（报价阅读上报/匿名问卷）可刷数据；审计快照只脱敏顶层字段；上传仅扩展名校验无魔数；`Unpaged` 省略分页参数即全量拉取；权限缓存 60s 撤销窗口；密码策略无弱口令字典/长度上限。

---

## 二、设计流程问题

### D1. Schema 缺单一事实源（三轨制漂移）— 最优先的流程问题
同一 schema 有**三处定义**：`sql/schema/*` 分片、GORM `autoMigrate()`、Go 代码里的 `ensureLateSchema`/`ensureAuthSchema` 硬编码 DDL（`repository.go:80-148`，甚至 `work_reports` 表双份维护）。已发生实际漂移：AutoMigrate 把 TIMESTAMPTZ 悄悄替成 VARCHAR（`ticket_sla_runtime_test.go:18` 注释自证）。
**方向**：SQL 脚本为唯一 DDL 来源，AutoMigrate 仅限空库引导；`ensure*Schema` 下沉为带版本号的迁移分片；CI 用 schema diff 工具比对两轨建库结果。

### D2. 建表期规范缺失，全部靠事后补丁
207 张表初始**零外键**（34/37 号分片补 663 条）；时间列 `customers.created_at` 是 `VARCHAR(32)` 而 `orders` 是 TIMESTAMPTZ（类型不一致，无法做时间索引）；枚举零 CHECK（仅 FK 批次附带 326 条）；`created_by` 仅 13/40 分片存在。
**方向**：制定 DDL 规范（时间一律 TIMESTAMPTZ、审计三件套强制、枚举必须 CHECK 或字典表、新表内联 FK），CI 静态扫描新 DDL 违例。

### D3. 分层设计未落地：service 层形同虚设
`internal/service/` 只有 1 个文件（`ai_service.go`）；全部业务规则（商机/发票/里程碑状态机、审批运行时、赢单级联）写在 handler。God Object：`handler.go` 11,178 行 567 方法 / `repository.go` 9,990 行 711 方法挂单结构体 / `model.go` 4,938 行 221 struct。历史 M1 拆分（9 个 router 文件）做到一半搁置为 `.bak`（见 `docs/AUDIT_SUMMARY.md`）。
**方向**：把"状态机 + 级联 + 审批运行时"抽入 service 包；repo 按域拆接口；完成搁置的 M1/M2 重构（有现成计划文档）。

### D4. 权限模型只设计到"功能点"层，缺"数据归属"层
`resource:action` 覆盖 963/1021 条路由，但 660 个写接口的行级校验只有 23 处且 fail-open。这是**模型设计缺口**而非编码疏漏——需要在设计上补一层"行级/范围（dataScope）强制策略"，而不是逐 handler 自觉。
**方向**：仓储层强制 `WHERE id=? AND (owner_id=? OR scope)` 的 CAS 式更新；fail-closed + 显式 AllScope 放行。

### D5. 前端架构：双轨 API + 巨型 store + 巨型组件
- `stores/data.js` 2,178 行、16+ 实体数组、约 538 个方法，全量加载 + 前端过滤；`api/` 层只有 3 个文件，30+ 视图绕过 api 层直接走 store（`stores/app.js:29` 还有历史兼容出口）。
- 巨型组件：`OpportunityDetailView.vue` 2,311 行（18 Tab）、`CustomerDetailView.vue` 2,277 行；1,000 行以上 10 个。
- 数据层中文污染：option `value="电话"` 硬编码中文，多语言环境统计失真。
**方向**：按域拆 store/api；DetailView 按 Tab 拆子组件 + 懒加载（已有 `GanttPanel`/`SurveyPanel` 先例）；列表收敛到 `PageList`；i18n 扫描加"value 不得含 CJK"规则。

### D6. 交付流程：文档承诺与实现脱节
- 备份：`deploy/README.md` 承诺 pg_dump+WAL+异地同步，**`scripts/backup_db.sh` 不存在**（README 却引用它）。
- 监控：承诺 Prometheus 阈值基线，无 `/metrics` 端点、无 pprof。
- TOTP 2FA、AES 字段加密：README 声明"已落地"，实际前端无入口/写入路径未接入。
- 版本管理：零 git tag、根 `VERSION` 不存在，`package.sh` 版本恒为 `0.0.0-dev`。
**方向**："README 写到的 = 必须存在"纳入发布检查单；先落 `/metrics`（成本极低）和备份脚本 + systemd timer。

### D7. 测试与质量门禁结构失衡
后端仅 16 个 `*_test.go`（相对 207 表、11 调度器），核心状态机（合同/订单/报价）无专门测试；前端**零单元测试**（无 vitest），唯一防线是 5 个 E2E spec；前后端**均无 lint**（无 ESLint/Prettier、无 golangci-lint，CI 仅 `go vet`）。
**方向**：优先补 `client.js` 401 刷新状态机与 `data.js` 的单测；CI 加 golangci-lint（errcheck/staticcheck 直接命中本文大量吞错问题）。

---

## 三、实现质量问题

### I1. 事务使用密度极低：24 处 Transaction vs ~500 处裸写多表操作
典型资金链路：`UpdateInvoice` → `ensureArForInvoice` → `CreateActivity` 三步裸写（`handler_order_ar_phase9.go:249-262`），发票置 issued 成功但 AR 创建失败 = **漏应收**；商机阶段推进四步无事务且 `CreateStageHistory` 返回值整个被丢弃（`handler.go:1462-1488`）。
**方向**：比照 `applyClosedWonCascade`（`handler.go:1504`，正确示范）与 `WithTx` 机制全面推广；P0 先覆盖发票/订单/阶段链路。

### I2. 错误处理纪律：109 个 repo 写方法无返回值吞错 + 60 处 `_ =` 忽略
`CreateAuditLog`（审计写失败无感知）、`CreateActivity`、`CreateTodo`、全部 Bid 系列；`_ = c.ShouldBindJSON(&body)` 失败后继续用零值结构体写库；bool 替代 error 无法区分"不存在"与"DB 宕机"。
**方向**：新方法一律返回 error；存量至少 log；golangci-lint errcheck 进 CI 防回潮。

### I3. 调度器与并发
9+ 个调度器基建良好（统一 panic 恢复 + 优雅停机），但无 per-name 重复启动防护；`main.go:142-194` 数据库初始化 goroutine 内 `log.Fatalf` 直接 `os.Exit` 跳过优雅停机；`notifyDirectors`/`runFollowUpReminderSweep` 循环内全量拉用户表（N+1）；赢单幂等检查在事务内全表扫描 `GetPartnerCommissions("")`。
**方向**：`sync.Once` 去重；goroutine 错误走 errChan；调度周期内缓存用户/偏好；幂等检查改 `WHERE opportunity_id=?` Count。

### I4. 数据访问细节
分页列表逐行 `json.Unmarshal`/`loadLeadJSON` N+1（批量版 `loadCustomerJSONBatch` 已存在但未推广）；`permCacheMap` 条目只按 TTL 判过期从不删除。

---

## 四、修复路线图（按投入产出排序）

### 立即（本周）
1. **轮换三把密钥**（DB/JWT/AES）+ `git filter-repo` 清史 + CI 加 gitleaks
2. 登录三层限流 + 锁定判定后置 + 统一 401/423 文案
3. 改密校验旧密码；`mustChangePassword` 服务端中间件拦截
4. 落地 `backup_db.sh` + systemd timer（README 已承诺）

### 短期（2-4 周）
5. `CheckWriteAccess` 改 fail-closed；附件删除/列表补归属；按实锤清单补 `checkParentAccess`；写越权回归测试
6. 发票→应收等资金链路包事务；repo 吞错方法补 error 返回（先 P0 子集）
7. TOTP：失败计次 + 前端补输入入口（否则 2FA 无法启用）；AES 密钥缺省拒启
8. 后端 golangci-lint + 前端 ESLint 进 CI

### 中期（1-2 月）
9. schema 单一事实源改造（ensure* 下沉为版本化迁移；CI schema diff）；DDL 规范 + 时间列类型收敛
10. service 层落地：状态机/级联/审批运行时迁移出 handler；重启搁置的 M1/M2 重构
11. `/metrics` + 连接池指标；refresh token jti 台账 + 重用检测；sslmode 默认 require；安全响应头
12. 前端 store/api 按域拆分；巨型 DetailView 按 Tab 拆分；vitest 覆盖 client.js

---

## 五、值得保留的正面设计

- 审批运行时：事务 + `FOR UPDATE` 行锁 + 状态 CAS + 对账兜底（`WithApprovalLock` / `reconcileApprovalBusinessSweep`）
- 赢单级联幂等事务（`applyClosedWonCascade`）
- SQL 注入面近乎为零：排序硬编码白名单 + LIKE 转义，全仓无用户输入拼接
- 上传下载：uploads 不被静态托管、下载走鉴权 + `filepath.Base` 防穿越
- CORS 显式白名单 + credentials，无反射 Origin
- i18n 有 CI 强制门禁 + 扫描脚本自测；CI 含真库真后端 E2E
