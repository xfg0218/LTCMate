-- ═══════════════════════════════════════════════════════════
-- 27_perf_indexes.sql — 列表查询性能优化（created_at 排序索引缺口）
-- 日期: 2026-09-03（原 sql/20_perf_indexes.sql，2026-09-04 并入 schema/）
-- 背景:
--   各模块列表页几乎都按 `ORDER BY created_at DESC` 拉取（后端 ~149 处），
--   但 199 张业务表中仅 7 张对 created_at 建了索引，导致每次列表查询
--   都做全表扫描 + 内存排序，数据量稍大即变慢。
--   本脚本为高频列表表补齐：
--     1) created_at 单列索引（覆盖 ORDER BY created_at DESC）
--     2) (customer_id, created_at) 复合索引（覆盖"按客户过滤 + 按时间排序"详情列表）
--     3) 工单 (assignee_id/reporter_id, created_at)（覆盖"我的工单"默认列表）
-- 幂等：全部 IF NOT EXISTS，可重复执行。
-- 用法（也可经 00_init.sql 一体执行）：
--   PGPASSWORD=*** psql -h <host> -U ltcmate -d ltcmate -f sql/schema/27_perf_indexes.sql
-- ═══════════════════════════════════════════════════════════

-- ── 1. 线索获取 / 线索培育 / 获客（05_lead.sql / 21_marketing.sql / 22_acquisition.sql）──
CREATE INDEX IF NOT EXISTS idx_leads_created_at ON leads(created_at);
CREATE INDEX IF NOT EXISTS idx_campaigns_created_at ON campaigns(created_at);
CREATE INDEX IF NOT EXISTS idx_nurture_flows_created_at ON nurture_flows(created_at);
CREATE INDEX IF NOT EXISTS idx_nurture_executions_created_at ON nurture_executions(created_at);
CREATE INDEX IF NOT EXISTS idx_lead_behaviors_created_at ON lead_behaviors(created_at);
CREATE INDEX IF NOT EXISTS idx_lead_handoffs_created_at ON lead_handoffs(created_at);
CREATE INDEX IF NOT EXISTS idx_lead_score_history_created_at ON lead_score_history(created_at);
CREATE INDEX IF NOT EXISTS idx_nurture_executions_lead_created ON nurture_executions(lead_id, created_at);
CREATE INDEX IF NOT EXISTS idx_lead_behaviors_lead_created ON lead_behaviors(lead_id, created_at);
CREATE INDEX IF NOT EXISTS idx_lead_handoffs_lead_created ON lead_handoffs(lead_id, created_at);

-- ── 2. 客户开发（04_customer.sql）──
CREATE INDEX IF NOT EXISTS idx_customers_created_at ON customers(created_at);
CREATE INDEX IF NOT EXISTS idx_visit_records_created_at ON visit_records(created_at);
CREATE INDEX IF NOT EXISTS idx_visit_plans_created_at ON visit_plans(created_at);
CREATE INDEX IF NOT EXISTS idx_customer_cares_created_at ON customer_cares(created_at);
CREATE INDEX IF NOT EXISTS idx_customers_owner_created ON customers(owner_id, created_at);
CREATE INDEX IF NOT EXISTS idx_visit_records_customer_created ON visit_records(customer_id, created_at);
CREATE INDEX IF NOT EXISTS idx_visit_plans_customer_created ON visit_plans(customer_id, created_at);
CREATE INDEX IF NOT EXISTS idx_customer_cares_customer_created ON customer_cares(customer_id, created_at);

-- ── 3. 商机建立（06_opportunity.sql）──
CREATE INDEX IF NOT EXISTS idx_opportunities_created_at ON opportunities(created_at);
CREATE INDEX IF NOT EXISTS idx_opportunity_close_records_created_at ON opportunity_close_records(created_at);
CREATE INDEX IF NOT EXISTS idx_opportunity_reviews_created_at ON opportunity_reviews(created_at);
CREATE INDEX IF NOT EXISTS idx_opportunity_predictions_created_at ON opportunity_predictions(created_at);
CREATE INDEX IF NOT EXISTS idx_opportunities_customer_created ON opportunities(customer_id, created_at);
CREATE INDEX IF NOT EXISTS idx_opportunities_owner_created ON opportunities(owner_id, created_at);

-- ── 4. 售前支持（07_presales.sql）──
CREATE INDEX IF NOT EXISTS idx_presales_tasks_created_at ON presales_tasks(created_at);
CREATE INDEX IF NOT EXISTS idx_presales_work_hours_created_at ON presales_work_hours(created_at);
CREATE INDEX IF NOT EXISTS idx_surveys_created_at ON surveys(created_at);
CREATE INDEX IF NOT EXISTS idx_solutions_created_at ON solutions(created_at);
CREATE INDEX IF NOT EXISTS idx_poc_projects_created_at ON poc_projects(created_at);

-- ── 5. 报价方案（08_quotation.sql）──
CREATE INDEX IF NOT EXISTS idx_quotations_created_at ON quotations(created_at);
CREATE INDEX IF NOT EXISTS idx_quotation_versions_created_at ON quotation_versions(created_at);
CREATE INDEX IF NOT EXISTS idx_negotiation_records_created_at ON negotiation_records(created_at);
CREATE INDEX IF NOT EXISTS idx_quotations_customer_created ON quotations(customer_id, created_at);

-- ── 6. 招投标（09_bid.sql）──
CREATE INDEX IF NOT EXISTS idx_bid_projects_created_at ON bid_projects(created_at);
CREATE INDEX IF NOT EXISTS idx_bid_documents_created_at ON bid_documents(created_at);
CREATE INDEX IF NOT EXISTS idx_bid_reviews_created_at ON bid_reviews(created_at);
CREATE INDEX IF NOT EXISTS idx_bid_projects_customer_created ON bid_projects(customer_id, created_at);

-- ── 7. 合同签约（10_contract.sql）──
CREATE INDEX IF NOT EXISTS idx_contracts_created_at ON contracts(created_at);
CREATE INDEX IF NOT EXISTS idx_contract_changes_created_at ON contract_changes(created_at);
CREATE INDEX IF NOT EXISTS idx_contract_reviews_created_at ON contract_reviews(created_at);
CREATE INDEX IF NOT EXISTS idx_contract_rule_reviews_created_at ON contract_rule_reviews(created_at);
CREATE INDEX IF NOT EXISTS idx_contracts_customer_created ON contracts(customer_id, created_at);

-- ── 8. 订单回款（11_order_payment.sql）──
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at);
CREATE INDEX IF NOT EXISTS idx_invoices_created_at ON invoices(created_at);
CREATE INDEX IF NOT EXISTS idx_payment_records_created_at ON payment_records(created_at);
CREATE INDEX IF NOT EXISTS idx_accounts_receivable_created_at ON accounts_receivable(created_at);
CREATE INDEX IF NOT EXISTS idx_dunning_records_created_at ON dunning_records(created_at);
CREATE INDEX IF NOT EXISTS idx_orders_customer_created ON orders(customer_id, created_at);
CREATE INDEX IF NOT EXISTS idx_invoices_customer_created ON invoices(customer_id, created_at);
CREATE INDEX IF NOT EXISTS idx_payment_records_customer_created ON payment_records(customer_id, created_at);

-- ── 9. 项目交付（12_project.sql）──
CREATE INDEX IF NOT EXISTS idx_projects_created_at ON projects(created_at);
CREATE INDEX IF NOT EXISTS idx_project_tasks_created_at ON project_tasks(created_at);
CREATE INDEX IF NOT EXISTS idx_project_milestones_created_at ON project_milestones(created_at);
CREATE INDEX IF NOT EXISTS idx_project_risks_created_at ON project_risks(created_at);
CREATE INDEX IF NOT EXISTS idx_project_issues_created_at ON project_issues(created_at);
CREATE INDEX IF NOT EXISTS idx_projects_customer_created ON projects(customer_id, created_at);

-- ── 10. 售后客户成功（16_support.sql）──
CREATE INDEX IF NOT EXISTS idx_support_tickets_created_at ON support_tickets(created_at);
CREATE INDEX IF NOT EXISTS idx_service_reports_created_at ON service_reports(created_at);
CREATE INDEX IF NOT EXISTS idx_change_requests_created_at ON change_requests(created_at);
CREATE INDEX IF NOT EXISTS idx_incident_reports_created_at ON incident_reports(created_at);
CREATE INDEX IF NOT EXISTS idx_operation_logs_created_at ON operation_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_satisfaction_surveys_created_at ON customer_satisfaction_surveys(created_at);
CREATE INDEX IF NOT EXISTS idx_service_improvement_plans_created_at ON service_improvement_plans(created_at);
CREATE INDEX IF NOT EXISTS idx_support_tickets_customer_created ON support_tickets(customer_id, created_at);
CREATE INDEX IF NOT EXISTS idx_support_tickets_assignee_created ON support_tickets(assignee_id, created_at);
CREATE INDEX IF NOT EXISTS idx_support_tickets_reporter_created ON support_tickets(reporter_id, created_at);

-- ── 11. 续约增购（17_renewal.sql）──
CREATE INDEX IF NOT EXISTS idx_renewal_opportunities_created_at ON renewal_opportunities(created_at);
CREATE INDEX IF NOT EXISTS idx_upsell_opportunities_created_at ON upsell_opportunities(created_at);
CREATE INDEX IF NOT EXISTS idx_cross_sell_opportunities_created_at ON cross_sell_opportunities(created_at);
CREATE INDEX IF NOT EXISTS idx_customer_expansion_records_created_at ON customer_expansion_records(created_at);
CREATE INDEX IF NOT EXISTS idx_renewal_records_created_at ON renewal_records(created_at);
CREATE INDEX IF NOT EXISTS idx_wallet_share_analyses_created_at ON wallet_share_analyses(created_at);
CREATE INDEX IF NOT EXISTS idx_renewal_opportunities_customer_created ON renewal_opportunities(customer_id, created_at);
CREATE INDEX IF NOT EXISTS idx_upsell_opportunities_customer_created ON upsell_opportunities(customer_id, created_at);
CREATE INDEX IF NOT EXISTS idx_cross_sell_opportunities_customer_created ON cross_sell_opportunities(customer_id, created_at);
CREATE INDEX IF NOT EXISTS idx_customer_expansion_records_customer_created ON customer_expansion_records(customer_id, created_at);

\echo 'created_at / 复合排序索引补齐完成。'
