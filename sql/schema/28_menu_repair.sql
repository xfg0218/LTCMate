-- ============================================================
-- 28_menu_repair.sql — 扩展角色菜单授权全量刷新
-- （原 sql/21_menu_repair.sql，2026-09-04 并入 schema/ 并去重）
--
-- 背景：本地/存量库 roles 数据停留在早期版本，角色 menu_ids 为
-- 旧列表。98_seed.sql §5 对扩展 9 角色的 ON CONFLICT DO UPDATE
-- 不刷新 menu_ids（仅 name/description/level/data_scope），
-- 已存在角色的菜单授权只能由本脚本 UPDATE 对齐种子值。
--
-- 并入 schema/ 时已去重（与 98_seed.sql 重复部分，勿恢复）：
--   · 菜单补齐/阶段父级/层级重组/知识库修正 → 98_seed §1a~1e
--   · ceo/finance 演示用户补齐              → 98_seed §7
--   · 基础 5 角色（admin/director/sales/pm/presales）授权
--     → 98_seed §6 已有同值 UPDATE
--
-- 幂等：UPDATE 无条件覆盖为种子值，可重复执行。
-- 执行顺序：00_init.sql 中位于 98_seed 之前；新库角色尚未创建时
-- 本脚本 UPDATE 无命中，授权由 98_seed §5 INSERT 落位。
-- ============================================================

BEGIN;

UPDATE roles SET menu_ids = '["menu-workbench","menu-stage1","menu-stage2","menu-stage3","menu-stage4","menu-stage5","menu-stage6","menu-stage7","menu-stage8","menu-stage9","menu-stage10","menu-stage11","menu-stage12","menu-cross","menu-admin","menu-leads","menu-leads-detail","menu-customer","menu-customer-detail","menu-opportunity","menu-approvals","menu-contract","menu-contract-detail","menu-insights","menu-insight-plus","menu-opp-analytics","menu-projects","menu-project-detail","menu-admin-audit","menu-notifications"]' WHERE id = 'role-ceo';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage8","menu-stage9","menu-cross","menu-approvals","menu-contract","menu-contract-detail","menu-quotation","menu-insights","menu-notifications"]' WHERE id = 'role-finance';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage1","menu-stage2","menu-cross","menu-leads","menu-leads-edit","menu-leads-detail","menu-customer","menu-customer-detail","menu-insights","menu-insight-plus","menu-opp-analytics","menu-notifications"]' WHERE id = 'role-marketing';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage4","menu-stage7","menu-stage8","menu-cross","menu-opportunity","menu-opportunity-edit","menu-contract","menu-contract-detail","menu-approvals","menu-bid","menu-bid-detail","menu-qualifications","menu-notifications"]' WHERE id = 'role-bidding';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage7","menu-stage8","menu-cross","menu-customer","menu-contract","menu-contract-edit","menu-contract-detail","menu-approvals","menu-notifications"]' WHERE id = 'role-legal';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage10","menu-stage11","menu-projects","menu-project-detail","menu-tickets","menu-notifications"]' WHERE id = 'role-ops';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage3","menu-stage4","menu-stage11","menu-stage12","menu-cross","menu-customer","menu-customer-edit","menu-customer-detail","menu-opportunity","menu-insights","menu-projects","menu-project-detail","menu-tickets","menu-renewals","menu-renewal-pipeline","menu-notifications"]' WHERE id = 'role-csm';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage10","menu-projects","menu-project-detail","menu-project-reports","menu-project-meetings","menu-project-comm","menu-knowledge","menu-kb-lessons","menu-template","menu-notifications"]' WHERE id = 'role-member';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage10","menu-stage11","menu-projects","menu-project-detail","menu-tickets","menu-notifications"]' WHERE id = 'role-customer';

COMMIT;

-- ── 验证 ──
SELECT 'menus total' AS item, count(*)::text AS value FROM menus
UNION ALL SELECT 'top-level (parent empty)', count(*)::text FROM menus WHERE parent_id IS NULL OR parent_id = ''
UNION ALL SELECT 'stage groups', count(*)::text FROM menus WHERE id LIKE 'menu-stage%'
UNION ALL SELECT 'roles with menu_ids', count(*)::text FROM roles WHERE menu_ids IS NOT NULL AND menu_ids != ''
UNION ALL SELECT 'orphan refs (should be 0)', count(*)::text
  FROM (SELECT DISTINCT m.ref FROM roles r, jsonb_array_elements_text(r.menu_ids::jsonb) m(ref)) x
  WHERE ref NOT IN (SELECT id FROM menus);
