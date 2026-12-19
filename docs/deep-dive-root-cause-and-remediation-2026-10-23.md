# LTCMate 根因深挖与整改方案（第二轮）

**日期**: 2026-10-23 · 在第一轮 `design-implementation-security-review-2026-10-23.md` 基础上做根因追溯与可执行方案
**本轮方法**: 定点取证（dataScope/权限字典/事务与事件/编号并发/模型层 × Git/CI/依赖/迁移/测试/配置）

---

## 〇、本轮新增的硬发现（第一轮未覆盖）

| # | 发现 | 证据 | 严重度 |
|---|------|------|--------|
| N1 | **`NextBizNumber` 吞掉事务错误必然产生重复单号**：`_ = r.db.Transaction(...)`，失败时 `next` 保持默认值 1 返回，调用方无感知。且 15 个调用点中有 4 处并行实现 CON 编号 | `repository.go:2244-2270`；`handler.go:1512/2616`、`handler_sprint4.go:79`、`handler_bid_contract_phase78.go:291` | **P0** |
| N2 | **客户/合同编号无唯一索引兜底**：9 个编号字段有 `uniqueIndex`，唯独 `Customer.CustNumber`（`model.go:371`）与 `Contract.Code`（`model.go:1228`，仅普通 index）没有 | 同上 | **P0** |
| N3 | **126 处调用绕过行级权限**：repository 提供 4 个"无 Scope 旁路"函数（`GetCustomer/GetOpportunity/GetContract/GetLead`，内部硬编码 `AllScope()`），业务 handler 直接调用 126 处。带 Scope 的方法仅 32 个 / 1,202 个（**2.7%**） | `repository.go:2012/2033/2056/3189`；`grep -rnE '\.(GetCustomer\|GetOpportunity\|GetContract\|GetLead)\(' internal/` = 126 | **P0** |
| N4 | **权限字典双写 + 28 个死权限点**：Go `permissionDefinitions()` 46 项 与 `01_seed.sql` 46 项 两套；实际被后端校验的只有 18 个 key，28 个（订单/回款/报表/任务/审批/用印等）定义了但路由层未使用——这些模块用 `customer:edit` 等通用 key 兜底 | `repository.go:1672-1830`、`sql/schema/01_seed.sql:397-556` | P1 |
| N5 | **菜单 PermKey 借用造成隐式越权面**：报价管理/售前支持挂 `opportunity:view`，审批管理挂 `workbench:view` | `model.go:370-390` | P1 |
| N6 | **模型层零审计追溯能力**：267 个 struct，**0 个 `gorm.DeletedAt`、0 个 `BaseModel`、0 个 `created_by`/`updated_by`**。与"审计日志"卖点直接矛盾 | `grep -rn "DeletedAt\|BaseModel\|CreatedBy" internal/` = 0 | P1 |
| N7 | **无 outbox / 事件总线**：54 处 `CreateActivity` 同步直写且吞错，`CreateNotification` 仅 2 处（一处 `_ =` 忽略）；调度器只有 panic recover，**无失败队列、无退避重试、无状态持久化**；9 个调度器中仅审批域有 reconcile 补偿 | `repository.go:2994`、`scheduler_utils.go:55-89`、`crm_scheduler.go:47` | P1 |
| N8 | **CI 无安全/质量门禁**：2 个 job 覆盖 vet/test/build/E2E，但 lint、secret 扫描、govulncheck、覆盖率、构建产物、发布**全缺**；`go.mod` 直接依赖仅 7 个（无 testify/redis/prometheus/migrate） | `.github/workflows/ci.yml`、`go.mod:5-13` | P1 |
| N9 | **配置语义冲突**：`INIT_SQL` 默认关闭（`sqlload.go:16`）→ 默认走 AutoMigrate 路径；而 `sql/schema` 正被重写为"最终态 DDL" `00_schema.sql`，两者语义已经不一致 | `sqlload.go:13-51`、`repository.go:172-189` | P1 |
| N10 | **版本基线缺失**：仅 5 个 commit、0 个 tag，当前 **234 个文件未提交**且 `sql/schema` 正在被实时重写——无可回滚基线 | `git log --oneline \| wc -l` = 5；`git status` | **P0（流程）** |

---

## 一、五个根因（因果链）

```
R1 速度优先、规范后置 ──▶ 外键/CHECK/时间类型/行级权限 全部变成事后补丁分片（24~37 号）
R2 缺领域层（HTTP 即业务层）──▶ service 空壳、handler 11k 行、repo 单结构体 1,202 方法
R3 安全模型只有"功能点"一层，且每层靠调用方自觉 ──▶ 2.7% 带 Scope、fail-open、126 处旁路
R4 错误不是一等公民 ──▶ 109 个无返回值写方法、NextBizNumber 吞错返回 1、60 处 _ =
R5 交付物止于文档 ──▶ 备份脚本/监控/2FA/字段加密 声明已有但代码缺失；CI 无门禁
```

### R1 · 速度优先、规范后置
**证据**：`34_fk_constraints.sql`（102 条 FK）、`37_fk_constraints_batch2.sql`（561 条 FK + 282 条 CHECK）、`32_h4_field_types.sql` 全是"补"；`37` 号还列出排除清单承认 `*_by` 列混存 ID/Name/字面量。
**深层问题**：不是"忘了加约束"，而是**没有 DDL 规范这个环节**——建表时无人评审列类型、约束、审计字段，等问题暴露再补，补丁分片本身又引入新的多源定义问题（见 R5）。

### R2 · 缺领域层
**证据**：`internal/service/` 1 个文件；`handler.go` 11,178 行 567 方法；`Repository` 单结构体 1,202 方法。
**深层问题**：repository 提供的是**通用数据访问**而非**领域仓储**，业务规则无处安放，只能堆在 HTTP 层。反证：唯一做对的 `payment_integrity.go`（`mutatePayment` 事务+行锁+归属+对账一体）证明了团队有能力写好，只是没有把这种模式"制度化"。

### R3 · 安全模型只有一层且靠自觉
**证据**：`Scope` 机制设计本身是**正确且完整**的（4 档：SELF/DEPT/ALL_READ/ALL + 部门用户集 + `applyOwnerScope` 统一收窄）。问题在于：
- 只有 32/1,202 个方法接收 Scope；
- 提供 `AllScope()` 旁路函数作为"默认版本"，业务自然选省事的那个（126 处）；
- `CheckWriteAccess` 两处 fail-open（表不在白名单 return true、owner 为空 return true）；
- perm 字典双写、28 个死 key、菜单借用他人 key。
**深层问题**：**安全机制做成了"可选参数"而不是"强制路径"**。可选 = 默认被绕过。这是架构问题，靠"提醒开发者记得加"永远修不完。

### R4 · 错误不是一等公民
**证据**：109 个 repo 写方法无返回值；`NextBizNumber` 吞掉事务错误返回 1；`_ = ShouldBindJSON` 后继续用零值写库；bool 替代 error。
**深层问题**：早期为省事设计的"无返回值写方法"成了事实标准，之后所有新代码照抄。这也是 lint（errcheck）缺失的直接后果——没有机器把关，风格债会自我复制。

### R5 · 交付物止于文档
**证据**：README 引用不存在的 `scripts/backup_db.sh`；承诺 Prometheus 但无 `/metrics` 与 prometheus 依赖；声明 TOTP 2FA 但前端无输入入口、失败不计次；声明 AES 字段加密但 `EncryptField` 零调用。
**深层问题**：存在"文档先行、实现滞后"的模式。需要一条硬性规则：**README/deploy 文档里写到的能力，必须在 CI 或发布检查单中有对应断言**。

---

## 二、逐根因的整改方案

### 方案 A · 安全模型：从"一层可选"到"四层强制"（对应 R3）

**目标态**

| 层 | 机制 | 强制方式 |
|---|---|---|
| L1 认证 | session 表 + access(jti) + refresh 轮换重用检测 + 单端下线 | 中间件 |
| L2 功能点 | perm key 常量化 + 字典单一来源（DB）+ 路由全覆盖 | 中间件 + CI 断言 |
| L3 行级 | `ScopedRepository`，Scope 由中间件注入，**无 Scope 的方法不存在** | 类型系统（删掉旁路签名） |
| L4 字段 | `field_policy.go` 接入真加密（key-version 前缀） | 仓储层 |

**迁移路径**
1. **删掉 4 个 `AllScope()` 旁路函数**，把 `GetCustomer/GetOpportunity/GetContract/GetLead` 改为必须传 `Scope`——编译器会一次性暴露全部 126 个 call site，逐处补 `h.dataScope(c)`（机械改写，风险可控）。调度器等无权限上下文处显式写 `AllScope()`（保持可读性）。
2. **写侧统一走 `payment_integrity.go` 样板**：`mutateXxx(id, scope, fn)` = 事务 + `FOR UPDATE` + 归属判定 + 对账。先覆盖合同/订单/回款/客户/商机/附件六域。
3. **`CheckWriteAccess` 改 fail-closed**：未知表/owner 为空 → 拒绝；owner 为空时回退到 `created_by`/部门判定。引入 `resourceOwnerColumn` 注册表（表 → owner 列名），消除字符串散落（当前 `applyOwnerScope` 的 column 参数散在 16 处）。
4. **perm 字典单一来源**：以 DB `permissions` 表为准，Go 侧改为启动时加载 + 代码生成常量（`go:generate`）；加 CI 断言：① 每个路由 perm key ∈ 字典；② 每个字典 key 至少被 1 条路由使用（消除 28 个死 key）；③ 菜单 `perm_key` 的 module 必须与路由 module 一致（消除借用）。
5. **认证加固**：refresh token 加 `jti` + 服务端台账（hash 存储、单次使用、重用即吊销整族）；session 表支持单端下线；登录加 IP+账号+全局三层限流；锁定判定移到密码校验之后。

**验收标准**
- 越权回归测试矩阵：sales2 对 sales1 的 客户/商机/合同/订单/附件/线索 各执行 GET/PUT/DELETE，断言 403 或 404；CI 门禁。
- `grep -c "AllScope()" internal/handler/` 收敛到仅调度器/内部任务处。
- perm 字典 46 个 key 全部被使用，0 个死 key。

---

### 方案 B · 数据正确性：事务 + 幂等 + 事件（对应 R4）

**1. 立即修**
```go
// repository.go:2244 —— 现状：_ = r.db.Transaction(...) 吞错，失败返回 1
func (r *Repository) NextBizNumber(bizType, period string) (int, error) {
    var next int
    err := r.db.Transaction(func(tx *gorm.DB) error { /* 原逻辑，错误逐层返回 */ })
    if err != nil { return 0, err }
    return next, nil
}
```
- 给 `Customer.CustNumber`、`Contract.Code` 补唯一索引（`CREATE UNIQUE INDEX ... WHERE code IS NOT NULL`）。
- 4 处 CON 编号生成收敛到 1 个 `nextContractCode()`。

**2. 单元工作模式（Unit of Work）**
以 `mutatePayment` 为模板推广，把"主记录写 + 活动 + 通知"包进同一事务。短期目标：覆盖 P0 资金链路（发票→应收、订单签收→立项、回款核销）与商机阶段推进。

**3. Outbox 事件表（解耦副作用）**
```
outbox_events(id, aggregate_type, aggregate_id, event_type, payload jsonb,
              status enum(new/pending/sent/failed), attempts, next_try_at, created_at)
```
- 业务事务内同写 outbox；调度器异步投递（通知/活动/消息网关），带退避重试 + 死信 + 执行记录表。
- 顺带解决 N7（调度器无重试/无持久化/无补偿）与"54 处 CreateActivity 同步直写吞错"。

**4. 状态机统一 CAS**
所有状态迁移加 `expected_status` 条件更新（`UPDATE ... WHERE id=? AND status=?`），`RowsAffected==0` 即冲突 → 409。审批域已有此模式。

---

### 方案 C · 架构分层：绞杀式（Strangler Fig）渐进迁移（对应 R2）

**不要一次性大爆炸重构**。分三步，每步都可独立发布：

**Step 1（零风险，纯移动）**：把 `repository.go`（10k 行）按现有文件分组机械拆成 `repository/<domain>/*.go`，`Repository` 结构体暂保持不变——编译产物零变化，先消灭合并冲突与编译慢的问题。`model.go` 同理按域拆文件。

**Step 2（按域引入 service）**：优先级 合同/订单回款 → 审批（已有运行时） → 客户/商机 → 其余。规则：**新代码必须走 service；存量按优先级搬迁**。每个域目标形态：
```
handler/<domain>_handler.go   // 只做 bind / respond
service/<domain>.go           // 状态机、级联、编排、事务边界
repository/<domain>.go        // SQL、Scope、行锁
```

**Step 3（拆结构体）**：`Repository` 按域拆接口 `CustomerRepo/OpportunityRepo/...`，handler 依赖接口而非巨结构体。

**验收标准**：`handler.go` 行数按季度下降；`go build` 时间与合并冲突率可度量；每拆完一个域有对应 service 层单测。

---

### 方案 D · Schema 治理：抓住当前重写窗口（对应 R1）

**当前窗口极佳**：`sql/schema/` 正被重写为 `00_schema.sql`（最终态 DDL，201 表，`BEGIN;` 事务包裹）+ `01_seed.sql`。这正是引入版本化的最佳时机。

**目标态**：单一事实源 = 版本化迁移目录 + `schema_migrations` 版本表。
```
sql/migrations/
  0001_baseline.sql          ← 00_schema.sql 直接作为 baseline（v1）
  0002_auth_security.sql     ← ensureAuthSchema 的 7 条 DDL
  0003_late_columns.sql      ← ensureLateSchema 的 20 条 DDL
  0004_...                   ← 此后所有变更走增量迁移
```
**改动的 8 处核心代码 + 4 处配套**（已定位）：
`repository.go:54-77`（引导链）、`:79-97`（ensureAuthSchema）、`:102-148`（ensureLateSchema）、`:172-189`（shouldAutoMigrate）、`:191+`（autoMigrate）、`sqlload.go:13-51`、`testdb/postgres.go:68-72`、`go.mod`、`sql/README.md`、`deploy` 的 `INIT_SQL`/`AUTOMIGRATE` 语义。

**配套规范（CI 静态检查新 DDL）**
- 时间列一律 `TIMESTAMPTZ`，禁止 `*_at VARCHAR`
- 新表必须有 `created_at/updated_at/created_by`（引入 `BaseModel`）
- 枚举列必须 CHECK 或走字典表
- 新表内联 FK

**审计可追溯（N6）**：新增 `BaseModel{ID, CreatedAt, UpdatedAt, CreatedBy, UpdatedBy, DeletedAt}`；新表强制，存量按优先级补（合同/订单/回款/客户/商机先补 `created_by`）。软删除按需引入（建议先只加列不改语义）。

---

### 方案 E · 工程门禁与可观测性（对应 R5）

**CI 补齐（按性价比排序）**
1. **gitleaks / secret scanning**（当前已泄露，必须能拦截复发）
2. **golangci-lint**：`errcheck`, `nilerr`, `staticcheck`, `gosec`, `revive` —— 直接命中 109 个吞错方法
3. **`go test -covermode=atomic -coverprofile` + 阈值门禁**（当前 77 个测试函数无覆盖率统计）
4. **govulncheck** + 前端 `npm audit`
5. **构建产物上传**（当前后端二进制与前端 dist 均未留档，无法交付）+ tag 触发 release
6. 前端：ESLint + vitest（当前 devDependencies 仅 3 个，无 lint/单测）

**可观测性**
- `/metrics`：prometheus client + GORM `DBStats` + HTTP 延迟直方图 + 调度器执行次数/耗时/失败数（新增 `scheduler_runs` 表记录每次执行，可重放）。
- 结构化日志 + traceID，替换 63 处 `err.Error()` 直接返回前端。
- `backup_db.sh` + systemd timer + **恢复演练脚本**（只有演练过，RPO/RTO 才成立）。

**版本与基线（N10，最高优先级流程项）**
- 立即提交一个可回滚基线（当前 234 个未提交文件 + 正在重写的 sql/schema 是最大风险）。
- `VERSION` 或 `git describe` 派生版本；`scripts/package.sh` 不再恒为 `0.0.0-dev`。

---

## 三、执行序列（按依赖关系排序，非时间承诺）

| 阶段 | 内容 | 依赖 |
|---|---|---|
| **阶段 0 · 止血** | ① 提交可回滚基线（N10）② 轮换 DB/JWT/AES 三密钥 + `git filter-repo` 清史 + CI 加 gitleaks ③ 修 `NextBizNumber` 吞错 + 补 2 个唯一索引 ④ 备份脚本落地 | 无 |
| **阶段 1 · 安全强制化** | 删 4 个 AllScope 旁路（126 处改写）、`CheckWriteAccess` 改 fail-closed、perm 字典单一来源 + CI 断言、登录限流与锁定后置、改密验旧密码、`mustChangePassword` 服务端拦截 | 阶段 0 ①② |
| **阶段 2 · 门禁** | golangci-lint + 覆盖率 + govulncheck 进 CI；越权回归测试矩阵；vitest 起步 | 阶段 1（否则 lint 会淹没在存量告警里） |
| **阶段 3 · 数据与架构** | 资金链路事务 + outbox；service 层按域切分（先合同/订单）；Step 1 机械拆文件 | 阶段 2（有测试兜底才敢动） |
| **阶段 4 · 治理** | schema 版本化迁移（借当前重写窗口）、BaseModel/审计列、/metrics + 调度器记录表、CD 与发布流水线 | 阶段 3、窗口期 |

> 顺序的关键约束：**先有基线和扫描门禁，再动大规模改写**；否则 126 处 call site 改写和事务重构没有安全网。

---

## 四、风险提示

1. **当前工作区处于不稳定态**：`sql/schema` 正在被重写（42 个分片 → `00_schema.sql` + `01_seed.sql`），234 个文件未提交，全仓仅 5 个 commit。任何大规模重构前必须先落地一个可回滚基线，否则"重构 + 重写"双变量叠加将无法定位回归来源。
2. **126 处 call site 改写会牵动大量 handler**：建议按域分批（客户 → 商机 → 合同 → 线索），每批一次 PR 并跑越权矩阵。
3. **schema 版本化会改变启动语义**（`INIT_SQL`/`AUTOMIGRATE` 失效）：需同步更新 `deploy/ltcmate.env`、`ltcmate.service`、`deploy/README.md`，否则生产启动路径与文档不符。
4. **密钥轮换顺序**：先轮换 `LTC_AES_KEY`（需解密-重加密存量密文，当前无存量密文则最简单）→ 再 `LTC_JWT_SECRET`（全部 token 失效）→ 最后 DB 口令。

---

## 五、立即可执行的 Top 10 清单

- [ ] 1. `git add -A && git commit` 落地可回滚基线（在 sql/schema 重写完成后立即执行）
- [ ] 2. 轮换三密钥 + `git filter-repo --path deploy/ltcmate.env --invert-paths` + 强推
- [ ] 3. `NextBizNumber` 改返回 `(int, error)`，15 个调用点补错误处理；4 处 CON 编号收敛为 1 个
- [ ] 4. `Customer.CustNumber` / `Contract.Code` 补唯一索引
- [ ] 5. `CheckWriteAccess` 两处 fail-open 改为 fail-closed
- [ ] 6. 登录三层限流 + 锁定判定后置 + 401/423 文案统一
- [ ] 7. `PUT /auth/me` 加 `oldPassword` 校验；`AuthMiddleware` 拦截 `mustChangePassword`
- [ ] 8. CI 加 gitleaks + golangci-lint(errcheck) + `go test -coverprofile`
- [ ] 9. 落地 `scripts/backup_db.sh` + systemd timer + 恢复演练
- [ ] 10. `sql/README.md` 重写为版本化迁移约定；`ensureAuthSchema`/`ensureLateSchema` 转 0002/0003 迁移
