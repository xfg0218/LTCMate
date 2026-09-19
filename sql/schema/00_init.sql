-- ============================================================
-- Project Platform - Database Schema（主入口文件）
-- PostgreSQL 17.x
--
-- 全量 199 张表已按业务域拆分至各分片文件，
-- 本文件为 psql 加载入口，按依赖/域顺序引入。
--
-- 用法（需 psql；\ir 为相对本文件路径，任意工作目录均可执行）：
--   PGPASSWORD=*** psql -h <host> -U ltcmate -d ltcmate -f sql/schema/00_init.sql
--
-- 目录结构：
--   01_platform.sql         平台基础（users/menus/roles/todos/activities/audit_logs/approvals）
--   02_notification.sql     通知与消息（notifications/templates/rules/preferences）
--   03_approval_flow.sql    审批工作流引擎（flows/steps/delegates）
--   04_customer.sql         客户管理（customers/visit_plans/customer_cares）
--   05_lead.sql             线索管理（leads）
--   06_opportunity.sql      商机管理（opportunities 及 BANT/评分/跟进/评审等 13 表）
--   07_presales.sql         售前管理（任务/工时）
--   08_quotation.sql        CPQ 报价（报价单/明细/版本/成本/谈判）
--   09_bid.sql              招投标（投标项目/标书/审核/保证金/对手/开标）
--   10_contract.sql         合同管理（合同/模板/条款/审核/变更/义务/付款计划）
--   11_order_payment.sql    订单与回款（orders/invoices/payment_records/应收）
--   12_project.sql          项目交付（项目/成员/里程碑/任务/风险/验收/WBS/立项等 13 表）
--   13_project_quality.sql  项目质量与成本（测试/缺陷/部署/成本EVM/质量/CCB/资源）
--   14_report_meeting.sql   周报月报与会议（周报/月报/会议/行动项/沟通）
--   15_knowledge.sql        知识库与经验（KB/文档模板/案例/经验教训/绩效评估）
--   16_support.sql          售后与运维（工单/SLA/变更申请/满意度/运维日志/故障）
--   17_renewal.sql          续约与增购（续约/增购/交叉销售/扩展/钱包份额）
--   18_product.sql          产品服务目录（products）
--   19_sales_target.sql     销售目标与绩效（targets/performances）
--   20_ai.sql               AI 能力基础层（providers/tasks）
--   21_marketing.sql        营销自动化（活动/报名/评分规则/分配规则/行为/培育/交接）
--   22_acquisition.sql      获客闭环（消息网关/送达/A-B测试/赢回计划）
--   23_archive_merge.sql    历史归档并入（37 张表：获客/营销/竞品/资质等，纯 DDL 幂等）
--   24_review_fixes.sql     审查修复（DDL 漂移补列 + 健康分配置表）
--   25_review_fixes_p2p3.sql 审查修复 P2/P3（拼写修正/里程碑关联/联系人跟进关系表+JSONB 迁移）
--   26_owner_id_indexes.sql owner_id 索引补齐（18 张表）
--   27_perf_indexes.sql     列表性能索引补齐（created_at / 复合排序）
--   28_menu_repair.sql      扩展角色菜单授权全量刷新（存量库对齐种子）
--   29_work_reports.sql     工作日报/周报（销售/售前/交付/售后四角色）
--   98_seed.sql             种子数据（菜单/角色/权限/用户/演示数据）
--   99_drop.sql             清理（DROP ALL TABLES）
--
-- 注：所有 DDL 均为 IF NOT EXISTS，可重复执行；应用启动时的 GORM
-- AutoMigrate 会在此基础上补齐新增列，两者兼容。
-- ============================================================

\echo '=========================================='
\echo '  Project Platform - Database Init'
\echo '=========================================='

\echo '>> Creating schema...'
\ir 01_platform.sql
\ir 02_notification.sql
\ir 03_approval_flow.sql
\ir 04_customer.sql
\ir 05_lead.sql
\ir 06_opportunity.sql
\ir 07_presales.sql
\ir 08_quotation.sql
\ir 09_bid.sql
\ir 10_contract.sql
\ir 11_order_payment.sql
\ir 12_project.sql
\ir 13_project_quality.sql
\ir 14_report_meeting.sql
\ir 15_knowledge.sql
\ir 16_support.sql
\ir 17_renewal.sql
\ir 18_product.sql
\ir 19_sales_target.sql
\ir 20_ai.sql
\ir 21_marketing.sql
\ir 22_acquisition.sql
\ir 23_archive_merge.sql
\ir 24_review_fixes.sql
\ir 25_review_fixes_p2p3.sql
\ir 26_owner_id_indexes.sql
\ir 27_perf_indexes.sql
\ir 28_menu_repair.sql
\ir 29_work_reports.sql
\ir 30_approval_runtime.sql
\ir 31_ticket_sla_runtime.sql

\echo '>> Inserting seed data...'
\ir 98_seed.sql

\echo '=========================================='
\echo '  Database initialization complete!'
\echo '=========================================='

-- Verify
\echo '>> Table row counts:'
SELECT 'users' AS tbl, COUNT(*) FROM users
UNION ALL SELECT 'menus', COUNT(*) FROM menus
UNION ALL SELECT 'roles', COUNT(*) FROM roles
UNION ALL SELECT 'permissions', COUNT(*) FROM permissions
UNION ALL SELECT 'departments', COUNT(*) FROM departments
UNION ALL SELECT 'customers', COUNT(*) FROM customers
UNION ALL SELECT 'opportunities', COUNT(*) FROM opportunities
UNION ALL SELECT 'contracts', COUNT(*) FROM contracts
UNION ALL SELECT 'todos', COUNT(*) FROM todos
UNION ALL SELECT 'activities', COUNT(*) FROM activities
UNION ALL SELECT 'approvals', COUNT(*) FROM approvals
UNION ALL SELECT 'audit_logs', COUNT(*) FROM audit_logs
ORDER BY tbl;
