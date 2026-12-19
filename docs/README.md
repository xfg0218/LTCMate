# docs/ 文档索引

本目录汇总 LTCMate 的审计报告、重构方案与实现计划。三份 `*-2026-09-18.md` 为同源审计的三篇，其余为对应的重构进展与执行计划。

## 审计报告（2026-09-18）

| 文档 | 范围 | 当前状态 |
|---|---|---|
| [code-review-2026-09-18.md](./code-review-2026-09-18.md) | 全栈工程债：越权（H1/H2）、分页与 N+1（H3）、字段类型（H4）、调度器（H5）、AI 超时（H6）、测试/CI（H7）、架构与卫生（M1–M6） | H1–H7 已修复；M1/M2/M3/M4/M6 已修复；M5 i18n 核心范围已修复，长尾列 Phase 4 backlog |
| [logic-bugs-2026-09-18.md](./logic-bugs-2026-09-18.md) | 已实现功能的业务逻辑缺陷：资金链路（F1–F13）、审批流引擎（A1–A10）、营销/获客/留存（M1–M11） | 全部已修复或已核验无问题 |
| [project-lifecycle-design-2026-09-18.md](./project-lifecycle-design-2026-09-18.md) | 团队实用型项目全周期治理设计：阶段门 G0–G4、薄层对象、三视图工作台 | 设计已按 PL1–PL5 落地（见该文档「§0 落地状态」）；2026-09-28 补充高填报能力删除执行更新 |

## 全链路价值评估（2026-09-27）

| 文档 | 范围 | 当前状态 |
|---|---|---|
| [lifecycle-feature-value-audit-2026-09-27.md](./lifecycle-feature-value-audit-2026-09-27.md) | 商机→客户→售前→交付→售后全链路功能价值盘点：膨胀裁剪候选（A–D 类）与补缺开发优先级 | D 类裁剪已执行完毕（Group A 物理删除、Group B 删端点保 EVM、Group C 报表保留），见该文档「§7 执行记录」；补缺 #1 项目模板体系已完成，#2–#5 待开发 |

## 重构方案与进展

| 文档 | 内容 |
|---|---|
| [refactor-backend-split.md](./refactor-backend-split.md) | 后端按业务域拆包重构指南（handler.go / repository.go 拆分原则） |
| [M1_REFACTORING_STATUS.md](./M1_REFACTORING_STATUS.md) | M1 后端拆包进展报告（router_*.go 按域拆分状态） |
| [M2_REFACTORING_PLAN.md](./M2_REFACTORING_PLAN.md) | M2 前端组件抽象与 Store 拆分计划（PageList/AppModal/ConfirmDialog/StatusBadge、api 层、按域 store） |
| [AUDIT_SUMMARY.md](./AUDIT_SUMMARY.md) | 审计修复工作总结（分页、时间列迁移、拆包、工程化加固等已完成项汇总） |

## 实现计划

| 文档 | 内容 |
|---|---|
| [superpowers/plans/2026-09-18-full-audit-remediation.md](./superpowers/plans/2026-09-18-full-audit-remediation.md) | 全量审计修复的分任务实现计划 |

## 约定

- 状态标记以各文档内联的 `已修复 / 待后续 / Phase 4 backlog` 为准；本索引仅提供导航，不重复维护逐项状态。
- 数据库初始化位于 `sql/schema/`：`00_schema.sql` 为唯一最终态 DDL，`01_seed.sql` 为幂等初始化数据；`INIT_SQL=1` 时应用按此顺序执行。
