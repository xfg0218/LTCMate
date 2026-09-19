# LTCMate SQL 文件夹

本文件夹包含项目管理平台的数据库 SQL 文件。

## 数据库信息

| 项目 | 值 |
|------|-----|
| 类型 | PostgreSQL 17/18.x |
| 主机 | 127.0.0.1（默认；可用 `DB_HOST` 等环境变量覆盖） |
| 端口 | 5432 |
| 用户名 | ltcmate |
| 数据库 | ltcmate |
| 密码 | Abcd123456 |

> 如需改用本地库（超级用户执行）：
> `CREATE ROLE ltcmate WITH LOGIN PASSWORD 'Abcd123456' CREATEDB;`
> `CREATE DATABASE ltcmate OWNER ltcmate;`
> 然后初始化数据并以 `DB_HOST=127.0.0.1` 启动服务。

## 目录结构

```
sql/
└── schema/                       # 按业务域拆分的完整 DDL + 审查修复补丁 + 种子数据
    ├── 00_init.sql               # 主入口（DDL + 补丁 + 种子一体）
    ├── 01_platform.sql           # 平台基础（users/menus/roles/...）
    ├── 02_notification.sql       # 通知与消息
    ├── ...                       # 共 23 个业务域分片（01~23）
    ├── 23_archive_merge.sql      # 历史归档并入（37 张表）
    ├── 24_review_fixes.sql       # 审查修复：DDL 漂移补列 + 健康分配置表
    ├── 25_review_fixes_p2p3.sql  # 审查修复 P2/P3：拼写修正/里程碑关联/联系人跟进关系表
    ├── 26_owner_id_indexes.sql   # owner_id 索引补齐（18 张表）
    ├── 27_perf_indexes.sql       # 列表性能索引补齐（created_at / 复合排序）
    ├── 28_menu_repair.sql        # 扩展角色菜单授权全量刷新（存量库对齐种子）
    ├── 98_seed.sql               # 合并种子数据（菜单/角色/权限/演示数据）
    └── 99_drop.sql               # 清理（DROP ALL TABLES）
```

## schema/ 业务域分片

| 分片 | 业务域 | 表 |
|------|--------|-----|
| `01_platform.sql` | 平台基础 | users / menus / roles / user_roles / todos / activities / audit_logs / approvals（8） |
| `02_notification.sql` | 通知与消息 | notifications / templates / rules / preferences（4） |
| `03_approval_flow.sql` | 审批工作流引擎 | approval_flows / steps / delegates（3） |
| `04_customer.sql` | 客户管理 | customers / visit_records / visit_plans / customer_cares（4） |
| `05_lead.sql` | 线索管理 | leads（1） |
| `06_opportunity.sql` | 商机管理 | opportunities + BANT/评分/竞争/协同/阶段历史/关单/跟进/资源/需求/预测/评审会/收入预测（13） |
| `07_presales.sql` | 售前管理 | presales_tasks / presales_work_hours（2） |
| `08_quotation.sql` | CPQ 报价 | quotations / items / versions / cost_estimations / negotiation_records（5） |
| `09_bid.sql` | 招投标 | bid_projects / documents / reviews / guarantees / competitors / opening_records（6） |
| `10_contract.sql` | 合同管理 | contracts / 模板库 / 条款库 / 审核 / 变更 / 义务 / 付款计划 / 规则版审查（8） |
| `11_order_payment.sql` | 订单与回款 | orders / order_items / invoices / payment_records / accounts_receivable（5） |
| `12_project.sql` | 项目交付 | projects / 成员 / 里程碑 / 任务 / 交付物 / 风险 / 问题 / 变更 / 文档 / 验收 / WBS / 依赖 / 立项（13） |
| `13_project_quality.sql` | 项目质量与成本 | 测试 / 缺陷 / 部署 / 培训 / 成本EVM / 质量 / 阶段门 / CCB / 资源（15） |
| `14_report_meeting.sql` | 周报月报与会议 | weekly / monthly / meetings / action_items / 沟通计划与记录（6） |
| `15_knowledge.sql` | 知识库与经验 | KB 文章 / 文档模板 / 案例库 / 经验教训 / 绩效评估（5） |
| `16_support.sql` | 售后与运维 | 工单 / SLA / 变更申请 / 满意度 / 运维日志 / 故障报告（6） |
| `17_renewal.sql` | 续约与增购 | 续约 / 增购 / 交叉销售 / 客户扩展 / 钱包份额（5） |
| `18_product.sql` | 产品服务目录 | products（1） |
| `19_sales_target.sql` | 销售目标与绩效 | sales_targets / sales_performances（2） |
| `20_ai.sql` | AI 能力基础层 | ai_providers / ai_tasks（2） |
| `21_marketing.sql` | 营销自动化 | campaigns / campaign_registrations / lead_score_rules / lead_assign_rules / ma_config / lead_behaviors / lead_score_history / nurture_flows / nurture_executions / lead_handoffs（10） |
| `22_acquisition.sql` | 获客闭环 | message_channels / delivery_logs / ab_tests / win_back_plans（4） |
| `23_archive_merge.sql` | 历史归档并入 | attachments / automation_rules / competitors / edm / outbound / qualifications 等（37） |
| `24_review_fixes.sql` | 审查修复（P1） | health_score_configs（1）+ DDL 漂移补列 |
| `25_review_fixes_p2p3.sql` | 审查修复（P2/P3） | customer_contacts / customer_follow_ups（2）+ leads 拼写修正 / 里程碑关联 / 存量 JSONB 迁移 |
| `26_owner_id_indexes.sql` | owner_id 索引补齐 | 无建表，18 个索引 |
| `27_perf_indexes.sql` | 列表性能索引补齐 | 无建表，76 个索引（created_at / 复合排序） |
| `28_menu_repair.sql` | 扩展角色授权刷新 | 无建表，9 个扩展角色 menu_ids 对齐种子（98_seed §5 冲突更新不含 menu_ids） |

> 所有语句均为 `IF NOT EXISTS`，可重复执行；应用启动时的 GORM AutoMigrate
> 会在此基础上补齐新增列，两者兼容。修改表结构请同步更新对应分片与后端模型。

## 默认账号

| 用户名 | 密码 | 角色 |
|--------|------|------|
| admin | admin123 | 系统管理员 |
| director | 123456 | 销售总监 |
| zhangwei | 123456 | 销售人员 |
| lina | 123456 | 销售人员 |
| wanglei | 123456 | 项目经理 |
| zhaomin | 123456 | 售前顾问 |
| ceo | 123456 | CEO/总经理 |
| finance | 123456 | 财务人员 |

## 数据表结构

全量 199 张表的域划分见上方 [schema/ 业务域分片](#schema-业务域分片)；
各表字段定义见 `schema/*.sql`（与后端 `backend/internal/model/` 保持一致，
运行时以 GORM AutoMigrate 为准）。
