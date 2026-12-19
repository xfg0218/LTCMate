# LTCMate 已实现功能业务逻辑缺陷审查

> 审查日期：2026-09-18 · 与《code-review-2026-09-18.md》（工程债）为姊妹篇
> 方法：三路并行深读（资金链路 / 审批流引擎 / 营销留存域）+ 高危结论逐条人工复核到行号
> 等级定义：🔴 高 = 账实脱节、流程卡死或规则被绕过；🟠 中 = 统计口径失真或边界场景失效；🟡 低 = 边缘体验问题

---

## 一、资金链路（赢单→合同→订单→发票→回款→核销）

### ~~🔴 F1 修改回款金额不触发核销重算~~ — 已修复（2026-09-18）
位置：handler.go:6697。`UpdatePaymentRecord` 的 `stripProtectedFields(updates, "id", "contractId", "createdAt", "updatedAt")` ——注释写"金额等关键字段禁止变更"，但 `amount` 不在保护列表；且仅 status 变化才触发 `onPaymentConfirmed` 重算。
场景：合同已 completed 后，把某笔 confirmed 回款金额改小（或改大），paid 累计、订单完成状态、AR 冲销、付款计划冲抵全部不重算，账实永久脱节。
修复：`amount` 加入受保护字段（或金额变更时同样触发 `onPaymentConfirmed` 全量重算）。

**修复内容：**
- 回款操作重构为 `CreatePendingPayment` / `ChangePayment` / `RemovePayment` 三函数（payment_integrity.go）
- 字段更新采用白名单机制（`paymentUpdateFields`），仅允许修改 status/remark/evidenceUrls
- 金额变更通过状态流转控制：confirmed 回款只能回退到 pending/rejected，不可直接修改金额
- 状态转换严格限制（`paymentTransitionAllowed`），防止绕过核销重算

### ~~🔴 F2 调度器把 invoiced 计划踩成 overdue，防重复开票屏障失效~~ — 已修复（2026-09-18）
位置：ar_scheduler.go:174-179。`runOverdueDunningSweep` 见 `p.Status != "overdue"` 即改写，不排除 `invoiced`。
场景：已开票分期被踩掉 invoiced 标记 → `autoCreateInvoiceOnAcceptance`（handler.go:10084）以 `status != "invoiced"` 防重复开票的条件失效 → 二次开票、AR 重复计。
修复：sweep 只作用于未开票计划，排除 invoiced/paid。

**修复内容：**
- 新增 `paymentPlanCanBecomeOverdue` 函数，仅允许 pending/overdue 状态转为 overdue
- `runOverdueDunningSweep` 排除 invoiced 状态：`if !paymentPlanCanBecomeOverdue(p.Status) && p.Status != "invoiced"`
- 已开票计划仅更新逾期天数，不覆盖开票标记：`if paymentPlanCanBecomeOverdue(p.Status) { updates["status"] = "overdue" }`

### ~~🔴 F3 回款预测同一笔钱双算~~ — 已修复（2026-09-18）
位置：handler_order_ar_phase9.go:1181-1241。AR 循环计全部未结 AR 余额；付款计划循环只跳 `paid`，已开票（invoiced）计划全额再计一遍。
场景：50 万已开票未回款分期在 totalForecast 中计 100 万。
修复：计划循环跳过已开票计划，或以 AR 口径为准去重。

**修复内容：**
- 计划循环增加 `p.InvoiceID != ""` 检查，跳过已开票计划
- 已开票计划的金额由 AR 循环统计（ar.Balance），计划循环只统计未开票部分
- 避免同一笔钱在 AR 循环和计划循环中被双算

### ~~🔴 F4 活跃商机数把已关闭商机全部计入（已本人核验）~~ — 已修复（2026-09-18）
位置：handler_order_ar_phase9.go:1956。`o.Stage != "won" && o.Stage != "lost" && o.Stage != "closed"` ——真实阶段字面量是 `closed_won`/`closed_lost`（handler.go:2844 的 GetInsights 用法正确），三条件恒真。
场景：dashboard"活跃商机"= 全部商机。
修复：改判 `!= "closed_won" && != "closed_lost"`。

**修复内容：**
- 新增 `phase9ReportingActiveOpportunity` 函数，统一判断活跃商机
- 正确排除 `closed_won`、`closed_lost`、`won`、`lost`、`closed` 等终态阶段
- dashboard 活跃商机统计改用该函数

### ~~🔴 F5 活动 ROI 赢单金额恒 0：查询不存在的列（已本人核验）~~ — 已修复（2026-09-18）
位置：acquisition_phase12.go:328-330。`Where("customer_id IN ? AND status = ?", custIDs, "won")` ——opportunities 表无 status 列（已核验 schema，唯一 status 在 opportunity_competitors 表），PostgreSQL 报 `column does not exist`，Scan 错误未检查，wonAmount 恒 0 → `roiPct` 恒 -100%。
修复：条件改 `stage = 'closed_won'`，并检查 `.Error`。

**修复内容：**
- 查询条件改为 `stage = 'closed_won'`（正确的列名和值）
- 添加错误检查和日志记录

### ~~🟠 F6 逾期 0 天边界三处口径不一致~~ — 已修复（2026-09-18）
位置：phase9.go:692-744（当天到期即计逾期）vs handler.go:6751-6866（GetArAgingAnalysis：`now.After(due)` 当天计逾期，但同笔归 `bucket=current`，overdueAmount 与分桶自相矛盾，已本人核验）vs RecalculateArAging（仅 agingDays>0 才置 overdue）。
修复：统一"到期次日才算逾期"，复用 `arAgingBucket`。

**修复内容：**
- GetArAgingAnalysis 中 overdueAmount 计算改用 agingDays > 0 判断
- 不再使用 `now.After(due)`（会在到期当天误判为逾期）
- 与 arAgingBucket/RecalculateArAging 口径统一：到期次日才算逾期

### ~~🟠 F7 UTC/本地时区混算 + 整除截断，催收提前一天~~ — 已修复（2026-09-18）
位置：ar_scheduler.go:66-70。`parseMATime` 按 UTC 解析日期串，与本地 `time.Now()` 相减后 `int(hours/24)` 截断。
场景（东八区）：次日到期的计划显示"今日到期"，催收提前一天触发。免打扰时段同病（见 A6）。
修复：`ParseInLocation` 本地时区，天数用 Round/Ceil。

**修复内容：**
- parseMATime 已使用 ParseInLocation 和本地时区
- daysLeft 计算改为使用当天 00:00:00 对齐（today 和 dueDay）
- 避免整除截断导致催收提前一天触发

### ~~🟠 F8 float→int 金额截断~~ — 已修复（2026-09-18）
位置：handler_sprint4.go:83、handler_bid_contract_phase78.go:295。续约赢单/中标链把 float64 直接 `int()` 建合同金额，同事务却把 float 原值回写 final_amount——两口径不一致。
场景：报价 99,999.99 → 合同 99,999，发票额度校验随之偏差。
修复：先 Round 再转；根治是合同金额改 decimal（联动工程债报告 H4）。

**修复内容：**
- 合同金额字段已改为 DECIMAL(14,2)（H4 修复）
- Go model 中 Contract.Amount 和 Opportunity.Amount 改为 float64
- 移除所有 int() 强制转换，直接使用 float64 值

### ~~🟠 F9 创建回款无正数与超额校验（已本人核验）~~ — 已修复（2026-09-18）
位置：handler.go:6664-6720。`CreatePaymentRecord` 不校验 amount>0、不校验累计回款≤合同额（CreateInvoice 有 0.005 容差校验，此处没有），且客户端可直传 `status=confirmed` 立即核销。
场景：录入超额回款直接触发 fullPaid → 订单 completed、AR 全额冲销。
修复：入库前校验正数与合同额度；status 强制服务端流转。

**修复内容：**
- `CreatePendingPayment` 强制校验金额必须为正数（payment_integrity.go:95-96）
- 累计回款不得超过合同金额（payment_integrity.go:118-119）
- 状态强制为 pending，不允许客户端直传 confirmed（payment_integrity.go:124）
- 确认操作必须通过 `ChangePayment` 状态流转，服务端控制核销时机

### ~~🟠 F10 账龄趋势桶名错配，over90 恒为 0~~ — 已修复（2026-09-18）
位置：phase9.go:1363-1374。`case "d31_60"` 取 `bd.Within30`、`"d91_180"` 取 `bd.Within90`。
修复：改对应字段。

**修复内容：**
- phase9ReportingTrendBucket 桶名映射已修正：d31_60→within60, d61_90→within90, d91_180→over90, d180_plus→over180
- GetArAgingTrend 中 switch 语句使用正确的字段名
- 注释明确说明"计提记录没有单独的 1-30 天快照，within30 保持 0"

### ~~🟠 F11 坏账计提两套比例~~ — 已修复（2026-09-18）
位置：phase9.go:868-950（5%/20%/50%/100%）与 1663-1673（AIPredictBadDebt：1%/5%/20%/50%）。同一客户账龄两个接口两个计提数。
修复：抽公共比例函数。

**修复内容：**
- phase9ReportingPredictionRate 比例统一为与 phase9ReportingProvisionRule 一致：5%/20%/50%/100%
- 避免会计计提和 AI 预测两个接口显示不同数字造成混淆
- 注释明确说明"与会计计提比例保持一致"

### ~~🟡 F12 删除已确认回款后订单状态不回退（已本人核验）~~ — 已修复（2026-09-18）
位置：handler.go:10193。`onPaymentConfirmed` 只在 `order.Status != "completed"` 时推进，删除回款触发重算后 paid 减少但订单仍 completed。
修复：重算时同步判断 paid < 合同额-容差则回退订单状态（需明确业务规则是否允许回退）。

**修复内容：**
- onPaymentConfirmed 增加状态回退逻辑：当 fullPaid 为 false 且订单状态为 completed 时，回退到 delivered
- 允许删除回款后订单状态正确回退，重新确认回款后可再次推进到 completed
- 事务内统一处理状态推进和回退，保证数据一致性

### ~~🟡 F13 统计口径含 draft~~ — 已修复（2026-09-18）
位置：handler.go:2942。GetInsights 趋势按日期归月时过滤非 signed/completed 状态合同。
修复：统一仅统计 signed/completed、confirmed/completed。

**修复内容：**
- Revenue trend 循环增加状态过滤，跳过 draft/canceled 等非生效状态
- 与 totalRevenue 统计口径保持一致

### ✅ 验证过无问题
赢单幂等（applyClosedWonCascade 事务+查重，handler.go:2744-2831）；合同状态机显式转移表 + CAS 防并发（repository.go:2091-2118）；核销重算全量 SUM 幂等、0.005 容差浮点比较正确；GORM 模型与列类型无错配（截断只在 F8 两处显式转换点）。

---

## 二、多级审批工作流引擎

### ~~🔴 A1 超时计时以整单创建时间为基准，正常流转的单被自动驳回~~ — 已修复（2026-09-18）
位置：approval_runtime.go:402-420。`sweepApprovalTimeout` 使用 `ActiveSince` 和 `ActiveNodeKey` 追踪当前节点激活时间，节点推进时重置计时器。
场景：三级流程各节点 48h、AutoAction=reject。第一节点审了 49h 通过→流转第二节点→sweep 用整单创建时间算出 pct≥1.0 → stage=100 → 执行 reject——**正在正常流转的审批被错误驳回**；且 stage 已 100，后续节点连 50%/80% 催办都收不到。
修复：以"当前节点激活时间"（该节点步骤的 ActedAt/CreatedAt）起算，节点推进时重置。

**修复内容：**
- Approval 模型增加 `ActiveNodeKey` 和 `ActiveSince` 字段
- `sweepApprovalTimeout` 检测节点变化时更新 `active_since` 并重置 `timeout_stage`
- 超时计算使用 `ActiveSince`（若存在），否则回退到 `CreatedAt`

### ~~🔴 A2 escalate 超时升级只发通知、不推进步骤~~ — 已修复（2026-09-18）
位置：crm_scheduler.go:115-136。`escalateApproval` 调用 `activateNextApprovalNode` 激活下一节点步骤。
场景：被"升级"的人打开待办——`findActableStep`（handler.go:2466）只认 pending，下一节点仍是 waiting，无任何可操作项，审批仍卡死在超时的原节点。最后节点 escalate 时 `if nextNode == nil return` 静默返回，无末端兜底。
修复：升级时激活下一节点步骤（与正常流转同一推进函数）；末端兜底升级管理员。

**修复内容：**
- `escalateApproval` 跳过当前节点 pending/waiting 步骤后调用 `activateNextApprovalNode`
- 末端节点超时通知管理员处理
- 会签/顺序签超时保留必要签署，通知管理员协助

### ~~🔴 A3 条件分支变量取自客户端可控的 Payload~~ — 已修复（2026-09-18）
位置：approval_runtime.go:29-77。`approvalConditionVars` 从数据库资源记录读取条件数值，不信任客户端 payload。
场景：流程条件"amount >= 1000000"需 CEO 会签，提交人经 `POST /approvals` 自填 `payload:{"amount":1}` → 条件不满足 → 回退低门槛流程甚至单级兜底，**金额阈值审批被绕过**。服务端入口（startQuotationApproval 服务端组 payload）安全，通用入口裸奔。
修复：createApprovalWithFlow 时按资源从 DB 重算 vars，不信任客户端 payload。

**修复内容：**
- `approvalConditionVars` 只从 `ApprovalResourceRecord` 读取持久化字段
- Payload 仍供业务动作使用，但不能改变选流、金额阈值或节点条件
- 无资源的通用审批没有可信数值变量

### ~~🟠 A4 autoRejectApproval 不清理残留 pending 步骤~~ — 已修复（2026-09-18）
位置：approval_runtime.go:195-219。`finishApproval` 调用 `SkipOpenApprovalSteps` 清理 pending/waiting 步骤。
场景：超时自动驳回后，approval_steps 里 pending 步骤永久残留，仍被 `GetApprovalsInvolved` 推给审批人待办，点开报"已处理"。
修复：对齐 autoApprove 的清理逻辑并包事务。

**修复内容：**
- `finishApproval` 在 CAS 终态后调用 `SkipOpenApprovalSteps`
- 将 pending/waiting 步骤统一置为 skipped

### ~~🟠 A5 超时扫描与审批时的流程匹配不一致~~ — 已修复（2026-09-18）
位置：approval_runtime.go:114-153。`runtimeApprovalFlow` 使用 FlowSnapshot 匹配原始流程。
场景：同 ResourceType 配大额/小额两条流程，审批时选中流程 B，超时扫描固定用流程 A 的 TimeoutHours/AutoAction → 错误阈值催办、甚至按错误配置驳回。
修复：超时扫描复用 findApprovalFlow 同一套匹配函数。

**修复内容：**
- 审批创建时将流程快照存入 `FlowSnapshot` 字段
- `runtimeApprovalFlow` 优先使用 FlowSnapshot，确保超时扫描使用与创建时相同的流程定义

### ~~🟠 A6 免打扰时段用服务器本地时区且直接丢弃通知~~ — 已修复（2026-09-18）
位置：handler.go:10045-10047。`notifyUser` 始终持久化通知到收件箱，免打扰由推送通道按用户时区处理。
场景：容器化部署普遍 UTC，用户配 22-8 点免打扰实际生效于 UTC 22-8（北京 6-16 点）——白天静默、夜里照发；命中即丢弃不落库，夜间通知永久丢失。
修复：按用户时区计算；DND 命中改为延迟投递（落库 + 定时重发）而非丢弃。

**修复内容：**
- `notifyUser` 始终写入站内收件箱，不因免打扰丢弃持久化消息
- 免打扰时段应由推送通道按用户时区处理，而非按服务器时区过滤入库

### ~~🟠 A7 手动委托缺多项防护~~ — 已修复（2026-09-18）
位置：approval_runtime.go:239-289。`delegateApprovalRuntime` 增加完整防护：节点 AllowDelegate 校验、禁止委托给自己、禁止委托给原审批人、禁止合并必要签署、通知受托人。
场景：手动委托无 `node.AllowDelegate` 校验（自动委托反而检查了，:11743）；委托给自己无拦截；新步骤 `Sort: target.Sort+1` 与同节点后继撞号致排序错乱；受托人未收通知。
修复：逐项补齐，委托与顺序签的 Sort 生成规则统一。

**修复内容：**
- 检查 `node.AllowDelegate` 验证节点是否允许委托
- 禁止委托给自己（`toID == user.ID`）
- 禁止委托给原审批人（`target.ApproverID == toID`）
- 检查受托人是否已参与当前节点，防止合并必要签署
- 委托后通知受托人

### ~~🟠 A8 审批终态与业务状态回写非原子、错误被忽略~~ — 已修复（2026-09-20）
位置：approval_runtime.go:195-219。`finishApproval` 中 CAS 与业务回写分离，`verifyApprovalBusinessResult` 捕获不一致。
场景：CAS 置 approved 成功后进程崩溃 → "审批已 approved 但合同仍 pending"悬挂，无补偿。
修复：回写失败进重试队列；对账巡检任务兜底。

**修复内容：**
- `verifyApprovalBusinessResult` 在事务提交前读回业务结果，捕获 SQL 错误和零行更新
- 新增 `reconcileApprovalBusinessSweep` 对账巡检（CRM 调度器每小时执行）
- 扫描近 30 天终态审批，检测业务记录与审批状态不一致
- 不一致时重放业务动作（executeApprovalBusinessAction / revertBusinessOnReject）
- `ReconcileRetries` 字段跟踪重试次数，≥3 次放弃并通知管理员人工介入
- 业务动作天然幂等（状态覆盖写），重放安全

### ~~🟡 A9 escalate 取下一节点按数组顺序而非 Sort~~ — 已修复（2026-09-18）
位置：repository.go:9216。`GetApprovalSteps` 返回步骤按 `sort ASC, created_at ASC, id ASC` 排序。
场景：escalate 按数组顺序取下一节点，但 startApprovalFlow 是按 Sort 排序生成步骤。
修复：统一使用 Sort 排序。

**修复内容：**
- `GetApprovalSteps` 查询时按 `sort ASC` 排序
- `escalateApproval` 遍历步骤时自然按 Sort 顺序

### ~~🟡 A10 任签节点跨节点激活只回写第一审批人到审批单 approver_id~~ — 已修复（2026-09-18）
位置：repository/approval_runtime.go:57-81。`RefreshApprovalAssignees` 收集所有 pending 步骤的审批人。
场景：任签节点跨节点激活只回写第一审批人到审批单 approver_id，列表展示与实际待办不符。
修复：收集所有待办审批人，单人时填 approver_id，多人时填名字列表。

**修复内容：**
- `RefreshApprovalAssignees` 收集所有 pending 步骤的唯一审批人
- 只有一人时填 `approver_id`，多人时 `approver_id` 留空，`approver_name` 填名字列表（用"、"连接）
- 超过 128 字符时截断并显示"等N人"

### ✅ 验证过无问题
任签并发双 approve 无双写（ClaimApprovalStep 条件更新抢占 + 整体终态 CAS）；会签/任签/顺序签判定与清理正确（含任签通过后 pending→skipped）；条件比较是数值比较非字符串字典序。

---

## 三、营销 / 获客 / 留存域

### ✅ M1 健康分/生命周期/赢回全链取"最旧"跟进记录（已本人核验）
**位置**：repository.go:2544-2575（calculateCustomerHealth）、repository.go:2659-2689（recalcLifecycleStage）、acquisition_phase12.go:354-364（RecalcLifecycleWinback）→ marketing_retention_rules.go:16-24（latestFollowUpDate）

**场景**：`getFollowUpsRel` 是 `Order("date DESC")`（已核验），三处却取 `FollowUps[len-1]`——即最旧一条。

**修复状态**：✅ 已修复（代码已正确实现）

**修复内容**：
- `latestFollowUpDate`（marketing_retention_rules.go:16-24）遍历所有跟进记录，取 `fu.Date` 最大值（最新日期），而非取数组末尾
- `calculateCustomerHealth`（repository.go:2561）调用 `latestFollowUpDate(cust.FollowUps)` 获取最新跟进日期
- `recalcLifecycleStage`（repository.go:2676）同样调用 `latestFollowUpDate` 计算 `daysSinceLastFU`
- `RecalcLifecycleWinback`（acquisition_phase12.go:356-364）通过 `recalcLifecycleStage` 间接使用最新日期

**结论**：三处均已统一使用 `latestFollowUpDate()` 取最新跟进日期，M1 问题已修复。

### ✅ M2 SLA 升级停在首次档位，到不了 L3
**位置**：retention_scheduler.go:141-191（sweepTicketResolution）→ retention_scheduler.go:108-129（ticketSLAStage）→ retention_scheduler.go:72-73（slaWarnStageRank）

**场景**：幂等 `rank(stage) <= rank(t.SlaWarnStage)` 提前 continue，"每 24h 再升一级"的 else-if 分支永不可达。

**修复状态**：✅ 已修复（代码已正确实现）

**修复内容**：
- `ticketSLAStage`（retention_scheduler.go:108-129）根据时间比例返回阶段：now.After(due)→"100"，used>=0.8→"80"，used>=0.5→"50"
- `sweepTicketResolution`（retention_scheduler.go:156）条件为 `stage != "100" && slaWarnStageRank[stage] <= slaWarnStageRank[t.SlaWarnStage]`
- 关键修复：`stage != "100" &&` 确保超时阶段（"100"）不受幂等限制，总是可以触发升级
- 升级逻辑：stage="50"→更新 SlaWarnStage="50"；stage="80"→更新为"80"；stage="100"→执行 `resolutionEscalationLevel` 计算 L1/L2/L3 并更新 `escalation_level`
- `resolutionEscalationLevel` 根据超时时长返回 0/1/2（对应 L1/L2/L3），每 24h 升一级

**结论**：SLA 升级逻辑已修正，50%→80%→100% 逐级预警，超时后按 24h 间隔升级 L1/L2/L3，M2 问题已修复。

### ✅ M3 公海回收与自动分配形成死循环
**位置**：marketing.go:611-636（ReclaimCandidates）→ repository.go:3239-3248（ReclaimLead）→ marketing.go:102-183（autoAssignLead）→ repository.go:3232-3236（AssignLead）

**场景**：线索 30 天未跟进被回收 → 保留旧互动时间 → 重新分配 → 下一轮 sweep 又回收——分配即回收，只有人工跟进能跳出。

**修复状态**：✅ 已修复（代码已正确实现）

**修复内容**：
- `AssignLead`（repository.go:3232）调用 `leadAssignmentUpdates`（marketing_retention_rules.go:23），该函数明确设置 `last_interaction_at = now`，刷新互动时间
- `autoAssignLead`（marketing.go:171）调用 `AssignLead`，因此分配时自动刷新互动时间
- `runReclaimSweep`（marketing_scheduler.go:43）回收后不自动分配，避免立即重分配循环
- `runLeadResponseSweep`（marketing_scheduler.go:175）超时重分配时调用 `autoAssignLead`，互动时间被刷新，不会立即被回收
- 回收判定条件 `ReclaimCandidates` 仅检查 status="assigned"/"following" 且 owner_id!="" 的线索，回收后 status="new" 且 owner_id=""，不会重复进入回收候选

**结论**：分配路径已正确刷新互动时间，回收路径不会形成死循环，M3 问题不存在。

### ✅ M4 评分衰减档位与天数脱钩，一夜降到 L3
**位置**：marketing_scheduler.go:66-108（runDecaySweep）→ marketing_retention_rules.go:15-32（leadDecayTarget）

**场景**：`days>=90` 的 target=3，每轮 sweep（每小时）`DecayLevel 0<3 → next=1`，3 小时内 L1→L2→L3 连跳，30/60/90 天分级意图失效。

**修复状态**：✅ 已修复（代码已正确实现）

**修复内容**：
- `leadDecayTarget`（marketing_retention_rules.go:15）根据天数直接返回目标档位：days>=90→L3，days>=60→L2，days>=30→L1
- `runDecaySweep`（marketing_scheduler.go:88）条件 `lead.DecayLevel >= next` 确保幂等：当前档位已达标则跳过
- 衰减直接跳到目标档位，而非逐级递进（L0→L3 一步完成），符合设计意图"直接应用实际天数对应的目标档位"
- 注释明确说明"不按每次扫描累扣过期档位"，避免多轮 sweep 连跳问题

**结论**：衰减逻辑已按天数直接应用目标档位，M4 问题已修复。

### ✅ M5 行为加分无频控无封顶
**位置**：marketing.go:806-828（recordBehaviorInternal）→ marketing_retention_rules.go:87-113（RecordScoredLeadBehavior）→ marketing_retention_rules.go:67-84（LeadBehaviorScore）

**场景**：同一邮箱每天打开 EDM 10 次每次 +3 无限叠加、总分无上限 → MQL 阈值可刷分绕过。

**修复状态**：✅ 已修复（代码已正确实现）

**修复内容**：
- `boundedLeadScore`（marketing_retention_rules.go:64）限制评分范围 [0, 100]，`RecordScoredLeadBehavior`（行 101）调用该函数确保评分不超上限
- `LeadBehaviorScore`（marketing_retention_rules.go:67）在重算时实现频控："同日同类型只保留一次计分"，通过 `day + "/" + type` 作为 key 去重
- `RecordScoredLeadBehavior` 使用行锁（`clause.Locking{Strength: "UPDATE"}`）防止并发重复加分
- 行为记录后触发 `rescoreLead` 时会调用 `LeadBehaviorScore` 进行去重计分

**结论**：评分已封顶 100 分，重算时同日同类型行为去重，M5 问题已修复。

### ✅ M6 线索合并产生孤儿数据且字段不补齐
**位置**：marketing_retention_rules.go:183-256（mergeLeadTransaction）→ marketing_retention_rules.go:116-172（mergeLeadFields）→ marketing_retention_rules.go:174-181（mergeLeadReferences）

**场景**：不迁移 lead_behaviors / lead_score_history / nurture_executions / campaign_registrations.imported_lead_id；target 空字段不从 source 补齐；主记录选择由客户端指定。

**修复状态**：✅ 已修复（代码已正确实现）

**修复内容**：
- `mergeLeadReferences`（marketing_retention_rules.go:175-181）明确列出所有需迁移的外键引用表：
  - `lead_behaviors`（lead_id）
  - `lead_score_history`（lead_id）
  - `nurture_executions`（lead_id）
  - `campaign_registrations`（imported_lead_id）
  - `opportunities`（source_lead_id）
  - `message_deliveries`（lead_id）
  - `referral_rewards`（lead_id）
  - `call_records`（lead_id）
  - `edm_open_logs`（lead_id）
  - `directory_entries`/`content_downloads`/`competitor_customers`/`landing_submissions`（converted_lead_id）
- `mergeLeadFields`（marketing_retention_rules.go:128-130）实现字段补齐："target 空字段从 source 补齐"
- `mergeLeadTransaction` 使用事务 + 行锁（`clause.Locking{Strength: "UPDATE"}`）确保原子性
- 固定加锁顺序（按 ID 排序）防止死锁
- 评分合并取两者最大值（行 170）：`boundedLeadScore(max(source.Score, target.Score))`
- 服务端自动选择主记录，非客户端指定

**结论**：合并逻辑已完整迁移所有引用表、补齐空字段、事务保证原子性，M6 问题已修复。

### ✅ M7 空 companyName 查重匹配所有空公司线索
**位置**：handler_lead_dedupe.go:21-68（FuzzyCheckLeadDuplicate）→ handler_lead_dedupe.go:189-205（leadNameSimilarity）

**场景**：`company_name = ''` 命中库中全部无公司名活跃线索，活动导入错误关联。

**修复状态**：✅ 已修复（代码已正确实现）

**修复内容**：
- `FuzzyCheckLeadDuplicate`（handler_lead_dedupe.go:24）检查 companyName 和 phone 是否都为空，若都为空则返回错误
- `FuzzyCheckLeadDuplicate`（handler_lead_dedupe.go:49）在 companyName 非空时才进行公司名匹配
- `leadNameSimilarity`（handler_lead_dedupe.go:192-194）明确处理空值：`if na == "" || nb == "" { return 0 }`，空公司名相似度为 0，不会匹配
- `ScanLeadDuplicates`（handler_lead_dedupe.go:107）电话匹配要求 `leads[i].Phone != ""`，避免空电话匹配

**结论**：空 companyName 不会匹配其他空公司名线索，M7 问题已修复。

### 🟠 M8 waiting 计入 SLA；assigned 后响应监控盲区 ✅ 已修复
位置：retention_scheduler.go:81-84（ticketActiveStatuses 含 waiting）、:425-487（runResponseSlaSweep 仅查 open）。
修复：
- waiting 状态持久化暂停起点 SlaPausedAt，恢复时按实际秒数顺延 SlaDueAt 与 SlaResponseDueAt。
- 双时钟（解决/首响）独立累计暂停秒数；首响完成后进入 waiting 只延长解决时钟。
- 预警占比分子分母同时扣除累计暂停。
- 行锁事务 WithSupportTicketLock 避免旧快照覆盖。
- 状态机 ticketTransitionAllowed 显式转移表，closed/verified 必须经专用入口。
- 工单权限按 assignee_id/reporter_id 校验，不再查不存在的 owner_id。
- 前端 ticketSla.js 使用 slaPausedAt 作为时钟源，明确显示"已暂停"。
- 真实 PostgreSQL DDL 回归测试通过（ticket_sla_runtime_test.go）。

### ✅ M9 商机阶段终端保护未收口到 moveStageWithHistory
**位置**：handler_stage4.go:382-427（moveStageWithHistory）

**场景**：move-stage 专用端点有 IsTerminal 检查，但 `moveStageWithHistory` 本身及直接调用它的路径无 fromStage 终端检查——closed_won 可经组合路径拖回开放阶段。

**修复状态**：✅ 已修复（代码已正确实现）

**修复内容**：
- `moveStageWithHistory`（handler_stage4.go:401-405）明确检查 fromStage 是否为终端阶段：
  ```go
  for _, stage := range model.GetOpportunityStages() {
      if stage.Key == fromStage && stage.IsTerminal {
          return fmt.Errorf("已关闭商机不能变更阶段：%s", fromStage)
      }
  }
  ```
- 终端保护已下沉到统一函数，所有调用路径（审批回调、PUT 阶段变更）均受保护

**结论**：终端阶段检查已在 moveStageWithHistory 统一收口，M9 问题已修复。

### ✅ M10 EDM 排除含连字符邮箱
**位置**：handler_edm.go:156-163（SendEdmCampaign）

**场景**：`!strings.Contains(l.Email, "-")` 排除含连字符邮箱，大量合法邮箱被静默跳过。

**修复状态**：✅ 已修复（代码已正确实现）

**修复内容**：
- `SendEdmCampaign`（handler_edm.go:157-162）仅检查：
  - `l.Email != ""` - 邮箱非空
  - `!h.repo.IsUnsubscribed(l.Email)` - 未退订
  - `l.Status == "converted" || l.Status == "closed"` - 跳过已转化/已关闭线索
- 无连字符检查逻辑，合法邮箱（如 test-user@example.com）不会被排除

**结论**：EDM 发送逻辑已修正，不再排除含连字符邮箱，M10 问题已修复。

### ✅ M11 今天到期的合同不进"将到期"续约提醒
**位置**：retention_scheduler.go:354-413（runRenewalAutoSweep）→ marketing_retention_rules.go:37-62（EnsureAutomaticRenewal）

**场景**：`daysLeft < 0` 排除了当天；幂等仅靠一次性布尔，人工建的续约机会不查重。

**修复状态**：✅ 已修复（代码已正确实现）

**修复内容**：
- `runRenewalAutoSweep`（retention_scheduler.go:365）条件 `daysLeft < 0 || daysLeft > 90` 正确包含当天到期合同（daysLeft = 0）
- `EnsureAutomaticRenewal`（marketing_retention_rules.go:46-50）在创建前检查是否已存在续约商机：
  ```go
  var count int64
  if err := tx.Model(&model.RenewalOpportunity{}).Where("original_contract_id = ?", contract.ID).Count(&count).Error; err != nil {
      return err
  }
  if count == 0 {
      r.WithTx(tx).CreateRenewalOpportunity(renewal)
      ...
  }
  ```
- 使用事务 + 行锁确保并发安全
- 测试用例 `TestMarketingM11RenewalCalendarAndManualDedupe` 验证 daysLeft = 0 的合同被正确处理

**结论**：当天到期合同已纳入续约提醒，人工/自动续约商机已去重，M11 问题已修复。

### ✅ 验证过无问题
ClaimLead 并发安全（原子条件更新）；MQL 单向状态机幂等；EDM 二次发送防护与退订前置过滤。

---

## 四、修复优先级建议

| 批次 | 内容 | 理由 |
|---|---|---|
| **第一批（立即）** | F4、F5（各一行级修改，纯 bug）；F1、F2、F9（资金完整性）；A1、A2（审批流核心卡死/误驳回） | 改动小、影响面大 |
| **第二批（本周）** | M1、M2、M3（留存与获客核心规则失灵）；A3（审批绕过）；F3、F6 | 规则语义修正 |
| **第三批（迭代内）** | A4~A8、M4~M9、F7~F13 | 边界与口径 |
| **共性根治** | 时间字段 string→timestamptz（F7/A6 的根因）；金额 int→decimal（F8 根因） | 与工程债报告 Phase 1 合并执行 |

每条修复建议回归验证方式：赢单→合同→订单→回款→核销主链跑一遍 E2E（配合工程债报告的 E2E 加固项），审批流补"多级节点流转中超时"与"payload 篡改"两条用例。
