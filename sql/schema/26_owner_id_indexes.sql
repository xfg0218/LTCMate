-- ═══════════════════════════════════════════════════════════
-- 26_owner_id_indexes.sql — 模块设计审查报告 P1 修复（owner_id 索引缺口）
-- 日期: 2026-09-02（原 sql/19_owner_id_indexes.sql，2026-09-04 并入 schema/；
--       已吸收原 17_review_fixes.sql 中的 16 个同批索引，本文件为全集）
-- 背景:
--   "我的负责数据"是 CRM 最高频查询（列表页默认按当前用户过滤），
--   但 19 张含 owner_id 的表仅 6 张有索引，导致全表扫描。
--   本脚本补齐剩余 18 张表的 owner_id 索引。
-- 幂等：全部 IF NOT EXISTS，可重复执行。
-- 用法（也可经 00_init.sql 一体执行）：
--   PGPASSWORD=*** psql -h <host> -U ltcmate -d ltcmate -f sql/schema/26_owner_id_indexes.sql
-- ═══════════════════════════════════════════════════════════

-- 客户域（04_customer.sql）
CREATE INDEX IF NOT EXISTS idx_visit_plans_owner_id ON visit_plans(owner_id);
CREATE INDEX IF NOT EXISTS idx_customer_cares_owner_id ON customer_cares(owner_id);
CREATE INDEX IF NOT EXISTS idx_retention_plans_owner_id ON retention_plans(owner_id);

-- 售前（07_presales.sql）
CREATE INDEX IF NOT EXISTS idx_solutions_owner_id ON solutions(owner_id);
CREATE INDEX IF NOT EXISTS idx_poc_projects_owner_id ON poc_projects(owner_id);

-- 报价（08_quotation.sql）
CREATE INDEX IF NOT EXISTS idx_quotations_owner_id ON quotations(owner_id);

-- 招投标（09_bid.sql）
CREATE INDEX IF NOT EXISTS idx_bid_projects_owner_id ON bid_projects(owner_id);

-- 订单（11_order_payment.sql）
CREATE INDEX IF NOT EXISTS idx_orders_owner_id ON orders(owner_id);

-- 项目（12_project.sql）
CREATE INDEX IF NOT EXISTS idx_project_risks_owner_id ON project_risks(owner_id);

-- 售后（16_support.sql）
CREATE INDEX IF NOT EXISTS idx_service_improvement_plans_owner_id ON service_improvement_plans(owner_id);

-- 续约增购（17_renewal.sql）
CREATE INDEX IF NOT EXISTS idx_renewal_opportunities_owner_id ON renewal_opportunities(owner_id);
CREATE INDEX IF NOT EXISTS idx_upsell_opportunities_owner_id ON upsell_opportunities(owner_id);
CREATE INDEX IF NOT EXISTS idx_cross_sell_opportunities_owner_id ON cross_sell_opportunities(owner_id);
CREATE INDEX IF NOT EXISTS idx_customer_expansion_records_owner_id ON customer_expansion_records(owner_id);

-- 营销（21_marketing.sql）
CREATE INDEX IF NOT EXISTS idx_campaigns_owner_id ON campaigns(owner_id);

-- 获客（22_acquisition.sql）
CREATE INDEX IF NOT EXISTS idx_winback_plans_owner_id ON winback_plans(owner_id);

-- 归档合并（23_archive_merge.sql）
CREATE INDEX IF NOT EXISTS idx_outbound_tasks_owner_id ON outbound_tasks(owner_id);
CREATE INDEX IF NOT EXISTS idx_qualifications_owner_id ON qualifications(owner_id);

\echo 'owner_id 索引补齐完成（18 张表）。'
