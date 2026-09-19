-- ============================================================
-- 21_menu_repair.sql — 菜单体系定向修复（幂等，可重复执行）
--
-- 背景：本地库 menus/roles 数据停留在早期版本 —— 缺招投标/售前/
-- 订单/工单/续约等模块菜单，未升级为「12 阶段分组」结构，角色
-- menu_ids 为旧列表（后端 ensure 逻辑不更新已存在角色的授权）。
--
-- 内容：
--   0) 补齐 98_seed.sql 引用但库中缺失的基础模块菜单
--   1) 应用 98_seed.sql §1（阶段父级/补充菜单/层级重组）
--   2) 知识库修正：前端无 /knowledge 路由，案例库指向实际存在的
--      /case-studies；无路由的知识库/经验教训/绩效评估隐藏
--   3) 全量刷新 14 个角色的 menu_ids（§6 + §5 定义）
--   4) 补齐 ceo/finance 演示用户（98_seed §7 遗漏，审批流需要）
--
-- 用法：
--   PGPASSWORD=*** psql -h 127.0.0.1 -U <user> -d <db> -f sql/21_menu_repair.sql
-- ============================================================

BEGIN;

-- ── 0. 补齐基础模块菜单（ON CONFLICT DO NOTHING：不动已有菜单）──
-- perm_key 与 frontend/src/router/index.js 路由守卫一一对应
INSERT INTO menus (id, name, path, icon, parent_id, sort, type, perm_key, visible) VALUES
('menu-bid',             '招投标管理',   '/bids',              '', '',         8,  'menu', 'bidding:view',     TRUE),
('menu-bid-detail',      '投标详情',     '/bids/:id',          '', 'menu-bid', 1,  'menu', 'bidding:view',     FALSE),
('menu-presales',        '售前支持',     '/presales',          '', '',         5,  'menu', 'opportunity:view', TRUE),
('menu-orders',          '订单管理',     '/orders',            '', '',         9,  'menu', 'contract:view',    TRUE),
('menu-tickets',         '工单管理',     '/tickets',           '', '',         11, 'menu', 'customer:view',    TRUE),
('menu-renewals',        '续约增购',     '/renewals',          '', '',         10, 'menu', 'customer:view',    TRUE),
('menu-directory',       '企业目录',     '/directories',       '', '',         0,  'menu', 'lead:view',        TRUE),
('menu-outbound',        '外呼任务',     '/outbound',          '', '',         0,  'menu', 'lead:view',        TRUE),
('menu-edm',             'EDM营销',      '/edm',               '', '',         0,  'menu', 'lead:view',        TRUE),
('menu-content',         '内容营销',     '/content-marketing', '', '',         0,  'menu', 'lead:view',        TRUE),
('menu-competitors',     '竞品客户库',   '/competitors',       '', '',         0,  'menu', 'lead:view',        TRUE),
('menu-channel',         '渠道台账',     '/channel-ledger',    '', '',         0,  'menu', 'lead:view',        TRUE),
('menu-bid-monitor',     '招标监控',     '/bid-monitor',       '', '',         0,  'menu', 'lead:view',        TRUE),
('menu-message-center',  '消息中心',     '/message-center',    '', '',         0,  'menu', 'lead:view',        TRUE),
('menu-lifecycle',       '客户生命周期', '/lifecycle',         '', '',         0,  'menu', 'customer:view',    TRUE),
('menu-automation-rules','自动化规则',   '/automation-rules',  '', '',         0,  'menu', 'customer:view',    TRUE),
('menu-customer-ops',    '客户运营',     '/customer-ops',      '', '',         0,  'menu', 'customer:view',    TRUE),
('menu-partners',        '合作伙伴',     '/partners',          '', '',         0,  'menu', 'opportunity:view', TRUE),
('menu-qualifications',  '资质证件库',   '/qualifications',    '', '',         0,  'menu', 'bidding:view',     TRUE),
('menu-ar-analysis',     '账龄分析',     '/ar-analysis',       '', '',         0,  'menu', 'contract:view',    TRUE),
('menu-service-reports', '服务报告',     '/service-reports',   '', '',         0,  'menu', 'customer:view',    TRUE)
ON CONFLICT (id) DO NOTHING;

-- ── 1a. 阶段父级菜单 + 工作台 + 贯穿性活动 + 系统管理 ──
-- （同 98_seed.sql §1a；DO UPDATE 不含 icon，保留本地已有图标）
-- 注：本脚本各段与 98_seed.sql §1 定义一致（对应关系见各段注释）；
-- 新库初始化直接走 00_init.sql 即可，无需本脚本。
INSERT INTO menus (id, name, path, icon, parent_id, sort, type, perm_key, visible) VALUES
('menu-workbench',    '工作台',         '/workbench',      '', '',   1,  'menu',  'workbench:view', TRUE),
('menu-stage1',       '线索获取',     '',               '', '',   2,  'group', '',               TRUE),
('menu-stage2',       '线索培育',     '',               '', '',   3,  'group', '',               TRUE),
('menu-stage3',       '客户开发',     '',               '', '',   4,  'group', '',               TRUE),
('menu-stage4',       '商机建立',     '',               '', '',   5,  'group', '',               TRUE),
('menu-stage5',       '售前支持',     '',               '', '',   6,  'group', '',               TRUE),
('menu-stage6',       '报价方案',     '',               '', '',   7,  'group', '',               TRUE),
('menu-stage7',       '招投标',       '',               '', '',   8,  'group', '',               TRUE),
('menu-stage8',       '合同签约',     '',               '', '',   9,  'group', '',               TRUE),
('menu-stage9',       '订单回款',     '',               '', '',   10, 'group', '',               TRUE),
('menu-stage10',      '项目交付',     '',               '', '',   11, 'group', '',               TRUE),
('menu-stage11',      '售后客户成功', '',               '', '',   12, 'group', '',               TRUE),
('menu-stage12',      '续约增购',     '',               '', '',   13, 'group', '',               TRUE),
('menu-cross',        '贯穿性活动',     '',               '', '',   14, 'group', '',               TRUE),
('menu-admin',        '系统管理',       '/admin',          '', '',   15, 'menu',  'admin:view',     TRUE)
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name, parent_id = EXCLUDED.parent_id,
  sort = EXCLUDED.sort, type = EXCLUDED.type;

-- ── 1b. 补充菜单项（同 98_seed.sql §1c）──
INSERT INTO menus (id, name, path, icon, parent_id, sort, type, perm_key, visible) VALUES
('menu-order-board',         '订单看板',       '/orders/board',            '',  NULL, 2, 'menu', 'contract:view',    TRUE),
('menu-order-detail',        '订单详情',       '/orders/:id',              '',  NULL, 3, 'menu', 'contract:view',    FALSE),
('menu-sla-config',          'SLA 规则',       '/sla-config',              '',  NULL, 2, 'menu', 'customer:view',    TRUE),
('menu-sla-dashboard',       'SLA 看板',       '/sla-dashboard',           '',  NULL, 3, 'menu', 'customer:view',    TRUE),
('menu-notifications',       '通知中心',       '/notifications',           '',  NULL, 2, 'menu', 'workbench:view',   TRUE),
('menu-health-score-config', '健康分配置',     '/health-score-config',     '',  NULL, 10,'menu', 'admin:view',       TRUE),
('menu-msg-channels',        '消息渠道',       '/admin/message-channels',  '',  NULL, 8, 'menu', 'admin:view',       TRUE),
('menu-ai-capabilities',     'AI 能力矩阵',   '/admin/ai-capabilities',   '',  NULL, 9, 'menu', 'admin:view',       TRUE),
('menu-contract-templates',  '合同模板管理',   '/contract-templates',      '',  NULL, 4, 'menu', 'contract:view',    TRUE),
('menu-performance-records', '业绩库',         '/performance-records',     '',  NULL, 4, 'menu', 'bidding:view',     TRUE),
('menu-personnel-profiles',  '人员简历库',     '/personnel-profiles',      '',  NULL, 5, 'menu', 'bidding:view',     TRUE),
('menu-opp-reviews',         '商机评审',       '/opportunity-reviews',     '',  NULL, 2, 'menu', 'opportunity:view', TRUE),
('menu-customer-cares',      '客户关怀',       '/customer-cares',          '',  NULL, 6, 'menu', 'customer:view',    TRUE),
('menu-products',            '产品管理',       '/products',                '',  NULL, 1, 'menu', 'project:view',     TRUE),
('menu-sales-dashboard',     '销售驾驶舱',     '/sales',                   '',  NULL, 2, 'menu', 'project:view',     TRUE),
('menu-portfolio',           '项目组合',       '/projects/portfolio',      '',  NULL, 2, 'menu', 'project:view',     TRUE),
('menu-renewal-pipeline',    '续约管线',       '/renewals/pipeline',       '',  NULL, 2, 'menu', 'customer:view',    TRUE)
ON CONFLICT (id) DO NOTHING;

-- ── 1c. 层级重组（同 98_seed.sql §1d）──
-- 阶段1：线索获取
UPDATE menus SET parent_id = 'menu-stage1', sort = 1  WHERE id = 'menu-leads';
UPDATE menus SET parent_id = 'menu-stage1', sort = 2  WHERE id = 'menu-directory';
UPDATE menus SET parent_id = 'menu-stage1', sort = 3  WHERE id = 'menu-outbound';
UPDATE menus SET parent_id = 'menu-stage1', sort = 4  WHERE id = 'menu-edm';
UPDATE menus SET parent_id = 'menu-stage1', sort = 5  WHERE id = 'menu-content';
UPDATE menus SET parent_id = 'menu-stage1', sort = 6  WHERE id = 'menu-competitors';
UPDATE menus SET parent_id = 'menu-stage1', sort = 7  WHERE id = 'menu-channel';
UPDATE menus SET parent_id = 'menu-stage1', sort = 8  WHERE id = 'menu-bid-monitor';
UPDATE menus SET parent_id = 'menu-stage1' WHERE id IN ('menu-leads-edit','menu-leads-detail');

-- 阶段2：线索培育
UPDATE menus SET parent_id = 'menu-stage2', sort = 1 WHERE id = 'menu-campaigns';
UPDATE menus SET parent_id = 'menu-stage2', sort = 2 WHERE id = 'menu-nurture';
UPDATE menus SET parent_id = 'menu-stage2', sort = 3 WHERE id = 'menu-message-center';
UPDATE menus SET parent_id = 'menu-stage2', sort = 4 WHERE id = 'menu-lifecycle';

-- 阶段3：客户开发
UPDATE menus SET parent_id = 'menu-stage3', sort = 1 WHERE id = 'menu-customer';
UPDATE menus SET parent_id = 'menu-stage3', sort = 2 WHERE id = 'menu-automation-rules';
UPDATE menus SET parent_id = 'menu-stage3', sort = 3 WHERE id = 'menu-customer-ops';
UPDATE menus SET parent_id = 'menu-stage3', sort = 4 WHERE id = 'menu-customer-cares';
UPDATE menus SET parent_id = 'menu-stage3' WHERE id IN ('menu-customer-edit','menu-customer-detail');

-- 阶段4：商机建立
UPDATE menus SET parent_id = 'menu-stage4', sort = 1 WHERE id = 'menu-opportunity';
UPDATE menus SET parent_id = 'menu-stage4', sort = 2 WHERE id = 'menu-opp-reviews';
UPDATE menus SET parent_id = 'menu-stage4', sort = 3 WHERE id = 'menu-partners';
UPDATE menus SET parent_id = 'menu-stage4' WHERE id = 'menu-opportunity-edit';

-- 阶段5：售前支持
UPDATE menus SET parent_id = 'menu-stage5', sort = 1 WHERE id = 'menu-presales';

-- 阶段6：报价方案
UPDATE menus SET parent_id = 'menu-stage6', sort = 1 WHERE id = 'menu-quotation';

-- 阶段7：招投标
UPDATE menus SET parent_id = 'menu-stage7', sort = 1 WHERE id = 'menu-bid';
UPDATE menus SET parent_id = 'menu-stage7', sort = 2 WHERE id = 'menu-qualifications';
UPDATE menus SET parent_id = 'menu-stage7', sort = 3 WHERE id = 'menu-performance-records';
UPDATE menus SET parent_id = 'menu-stage7', sort = 4 WHERE id = 'menu-personnel-profiles';
UPDATE menus SET parent_id = 'menu-stage7' WHERE id = 'menu-bid-detail';

-- 阶段8：合同签约
UPDATE menus SET parent_id = 'menu-stage8', sort = 1 WHERE id = 'menu-contract';
UPDATE menus SET parent_id = 'menu-stage8', sort = 2 WHERE id = 'menu-contract-templates';
UPDATE menus SET parent_id = 'menu-stage8' WHERE id IN ('menu-contract-edit','menu-contract-detail');

-- 阶段9：订单回款
UPDATE menus SET parent_id = 'menu-stage9', sort = 1 WHERE id = 'menu-orders';
UPDATE menus SET parent_id = 'menu-stage9', sort = 2 WHERE id = 'menu-order-board';
UPDATE menus SET parent_id = 'menu-stage9', sort = 3 WHERE id = 'menu-ar-analysis';
UPDATE menus SET parent_id = 'menu-stage9' WHERE id = 'menu-order-detail';

-- 阶段10：项目交付
UPDATE menus SET parent_id = 'menu-stage10', sort = 1  WHERE id = 'menu-projects';
UPDATE menus SET parent_id = 'menu-stage10', sort = 2  WHERE id = 'menu-portfolio';
UPDATE menus SET parent_id = 'menu-stage10', sort = 3  WHERE id = 'menu-project-reports';
UPDATE menus SET parent_id = 'menu-stage10', sort = 4  WHERE id = 'menu-project-meetings';
UPDATE menus SET parent_id = 'menu-stage10', sort = 5  WHERE id = 'menu-project-comm';
UPDATE menus SET parent_id = 'menu-stage10', sort = 6  WHERE id = 'menu-project-cost';
UPDATE menus SET parent_id = 'menu-stage10', sort = 7  WHERE id = 'menu-project-quality';
UPDATE menus SET parent_id = 'menu-stage10', sort = 8  WHERE id = 'menu-project-resources';
UPDATE menus SET parent_id = 'menu-stage10', sort = 9  WHERE id = 'menu-project-ccb';
UPDATE menus SET parent_id = 'menu-stage10' WHERE id = 'menu-project-detail';
-- 项目上下文子页（路径含 :id 参数）不具备独立入口，侧边栏隐藏
UPDATE menus SET visible = FALSE WHERE id IN (
  'menu-project-reports', 'menu-project-meetings', 'menu-project-comm',
  'menu-project-cost', 'menu-project-quality', 'menu-project-resources',
  'menu-project-ccb', 'menu-project-detail'
);

-- 阶段11：售后客户成功
UPDATE menus SET parent_id = 'menu-stage11', sort = 1  WHERE id = 'menu-tickets';
UPDATE menus SET parent_id = 'menu-stage11', sort = 2  WHERE id = 'menu-sla-config';
UPDATE menus SET parent_id = 'menu-stage11', sort = 3  WHERE id = 'menu-sla-dashboard';
UPDATE menus SET parent_id = 'menu-stage11', sort = 4  WHERE id = 'menu-service-reports';
UPDATE menus SET parent_id = 'menu-stage11', sort = 5  WHERE id = 'menu-knowledge';
UPDATE menus SET parent_id = 'menu-knowledge', sort = 1 WHERE id = 'menu-kb-cases';
UPDATE menus SET parent_id = 'menu-knowledge', sort = 2 WHERE id = 'menu-kb-lessons';
UPDATE menus SET parent_id = 'menu-knowledge', sort = 3 WHERE id = 'menu-kb-perf';
UPDATE menus SET parent_id = 'menu-stage11', sort = 9  WHERE id = 'menu-health-score-config';
UPDATE menus SET parent_id = 'menu-stage11', sort = 10 WHERE id = 'menu-automation-rules';

-- 阶段12：续约增购
UPDATE menus SET parent_id = 'menu-stage12', sort = 1 WHERE id = 'menu-renewals';
UPDATE menus SET parent_id = 'menu-stage12', sort = 2 WHERE id = 'menu-renewal-pipeline';

-- 贯穿性活动
UPDATE menus SET parent_id = 'menu-cross', sort = 1  WHERE id = 'menu-approvals';
UPDATE menus SET parent_id = 'menu-cross', sort = 2  WHERE id = 'menu-notifications';
UPDATE menus SET parent_id = 'menu-cross', sort = 3  WHERE id = 'menu-partners';
UPDATE menus SET parent_id = 'menu-cross', sort = 4  WHERE id = 'menu-sales-target';
UPDATE menus SET parent_id = 'menu-cross', sort = 5  WHERE id = 'menu-insights';
UPDATE menus SET parent_id = 'menu-cross', sort = 6  WHERE id = 'menu-insight-plus';
UPDATE menus SET parent_id = 'menu-cross', sort = 7  WHERE id = 'menu-opp-analytics';
UPDATE menus SET parent_id = 'menu-cross', sort = 8  WHERE id = 'menu-products';
UPDATE menus SET parent_id = 'menu-cross', sort = 9  WHERE id = 'menu-sales-dashboard';
UPDATE menus SET parent_id = 'menu-cross', sort = 10 WHERE id = 'menu-template';

-- 系统管理
UPDATE menus SET parent_id = 'menu-admin', sort = 1 WHERE id = 'menu-admin-user';
UPDATE menus SET parent_id = 'menu-admin', sort = 2 WHERE id = 'menu-admin-role';
UPDATE menus SET parent_id = 'menu-admin', sort = 3 WHERE id = 'menu-admin-audit';
UPDATE menus SET parent_id = 'menu-admin', sort = 4 WHERE id = 'menu-admin-approval-flow';
UPDATE menus SET parent_id = 'menu-admin', sort = 5 WHERE id = 'menu-admin-import';
UPDATE menus SET parent_id = 'menu-admin', sort = 6 WHERE id = 'menu-admin-config';
UPDATE menus SET parent_id = 'menu-admin', sort = 7 WHERE id = 'menu-admin-ai';
UPDATE menus SET parent_id = 'menu-admin', sort = 8 WHERE id = 'menu-msg-channels';
UPDATE menus SET parent_id = 'menu-admin', sort = 9 WHERE id = 'menu-ai-capabilities';

-- ── 2. 知识库修正 ──
-- 前端无 /knowledge 路由（代码现状）：案例库指向实际存在的
-- /case-studies 并直接挂到「售后客户成功」；其余知识库菜单隐藏
-- （保留行以维持角色引用完整）。
UPDATE menus SET name = '案例库', path = '/case-studies',
                 parent_id = 'menu-stage11', sort = 6
 WHERE id = 'menu-kb-cases';
UPDATE menus SET visible = FALSE
 WHERE id IN ('menu-knowledge', 'menu-kb-lessons', 'menu-kb-perf');

-- ── 3. 角色菜单授权全量刷新（14 角色；来源：98_seed.sql §5/§6）──
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage1","menu-stage2","menu-stage3","menu-stage4","menu-stage5","menu-stage6","menu-stage7","menu-stage8","menu-stage9","menu-stage10","menu-stage11","menu-stage12","menu-cross","menu-admin","menu-leads","menu-leads-edit","menu-leads-detail","menu-directory","menu-outbound","menu-edm","menu-content","menu-competitors","menu-channel","menu-bid-monitor","menu-campaigns","menu-nurture","menu-message-center","menu-lifecycle","menu-customer","menu-customer-edit","menu-customer-detail","menu-automation-rules","menu-customer-ops","menu-customer-cares","menu-opportunity","menu-opportunity-edit","menu-opp-reviews","menu-partners","menu-presales","menu-quotation","menu-bid","menu-bid-detail","menu-qualifications","menu-performance-records","menu-personnel-profiles","menu-contract","menu-contract-edit","menu-contract-detail","menu-contract-templates","menu-orders","menu-order-board","menu-order-detail","menu-ar-analysis","menu-projects","menu-project-detail","menu-portfolio","menu-project-reports","menu-project-meetings","menu-project-comm","menu-project-cost","menu-project-quality","menu-project-resources","menu-project-ccb","menu-tickets","menu-sla-config","menu-sla-dashboard","menu-service-reports","menu-knowledge","menu-kb-cases","menu-kb-lessons","menu-kb-perf","menu-health-score-config","menu-renewals","menu-renewal-pipeline","menu-approvals","menu-notifications","menu-sales-target","menu-insights","menu-insight-plus","menu-opp-analytics","menu-products","menu-sales-dashboard","menu-template","menu-admin-user","menu-admin-role","menu-admin-audit","menu-admin-approval-flow","menu-admin-import","menu-admin-config","menu-admin-ai","menu-msg-channels","menu-ai-capabilities"]' WHERE id = 'role-admin';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage1","menu-stage2","menu-stage3","menu-stage4","menu-stage5","menu-stage6","menu-stage7","menu-stage8","menu-stage9","menu-stage11","menu-stage12","menu-cross","menu-leads","menu-leads-detail","menu-customer","menu-customer-edit","menu-customer-detail","menu-opportunity","menu-opportunity-edit","menu-approvals","menu-quotation","menu-contract","menu-contract-edit","menu-contract-detail","menu-insights","menu-insight-plus","menu-opp-analytics","menu-sales-target","menu-partners","menu-presales","menu-bid","menu-bid-detail","menu-orders","menu-tickets","menu-renewals","menu-renewal-pipeline","menu-service-reports","menu-notifications"]' WHERE id = 'role-director';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage1","menu-stage2","menu-stage3","menu-stage4","menu-stage5","menu-stage6","menu-stage7","menu-stage8","menu-stage9","menu-cross","menu-leads","menu-leads-edit","menu-leads-detail","menu-customer","menu-customer-edit","menu-customer-detail","menu-opportunity","menu-opportunity-edit","menu-approvals","menu-quotation","menu-contract","menu-contract-edit","menu-contract-detail","menu-presales","menu-bid","menu-bid-detail","menu-orders","menu-partners","menu-notifications"]' WHERE id = 'role-sales';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage6","menu-stage8","menu-stage9","menu-stage10","menu-stage11","menu-cross","menu-quotation","menu-contract","menu-contract-edit","menu-contract-detail","menu-customer","menu-customer-edit","menu-customer-detail","menu-sales-target","menu-projects","menu-project-detail","menu-portfolio","menu-project-reports","menu-project-meetings","menu-project-comm","menu-project-cost","menu-project-quality","menu-project-resources","menu-project-ccb","menu-tickets","menu-sla-config","menu-sla-dashboard","menu-service-reports","menu-notifications"]' WHERE id = 'role-pm';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage3","menu-stage4","menu-stage6","menu-stage7","menu-cross","menu-customer","menu-customer-detail","menu-opportunity","menu-quotation","menu-leads","menu-leads-detail","menu-presales","menu-bid","menu-bid-detail","menu-partners","menu-notifications"]' WHERE id = 'role-presales';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage1","menu-stage2","menu-stage3","menu-stage4","menu-stage5","menu-stage6","menu-stage7","menu-stage8","menu-stage9","menu-stage10","menu-stage11","menu-stage12","menu-cross","menu-admin","menu-leads","menu-leads-detail","menu-customer","menu-customer-detail","menu-opportunity","menu-approvals","menu-contract","menu-contract-detail","menu-insights","menu-insight-plus","menu-opp-analytics","menu-projects","menu-project-detail","menu-admin-audit","menu-notifications"]' WHERE id = 'role-ceo';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage8","menu-stage9","menu-cross","menu-approvals","menu-contract","menu-contract-detail","menu-quotation","menu-insights","menu-notifications"]' WHERE id = 'role-finance';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage1","menu-stage2","menu-cross","menu-leads","menu-leads-edit","menu-leads-detail","menu-customer","menu-customer-detail","menu-insights","menu-insight-plus","menu-opp-analytics","menu-notifications"]' WHERE id = 'role-marketing';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage4","menu-stage7","menu-stage8","menu-cross","menu-opportunity","menu-opportunity-edit","menu-contract","menu-contract-detail","menu-approvals","menu-bid","menu-bid-detail","menu-qualifications","menu-notifications"]' WHERE id = 'role-bidding';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage7","menu-stage8","menu-cross","menu-customer","menu-contract","menu-contract-edit","menu-contract-detail","menu-approvals","menu-notifications"]' WHERE id = 'role-legal';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage10","menu-stage11","menu-projects","menu-project-detail","menu-tickets","menu-notifications"]' WHERE id = 'role-ops';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage3","menu-stage4","menu-stage11","menu-stage12","menu-cross","menu-customer","menu-customer-edit","menu-customer-detail","menu-opportunity","menu-insights","menu-projects","menu-project-detail","menu-tickets","menu-renewals","menu-renewal-pipeline","menu-notifications"]' WHERE id = 'role-csm';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage10","menu-projects","menu-project-detail","menu-project-reports","menu-project-meetings","menu-project-comm","menu-knowledge","menu-kb-lessons","menu-template","menu-notifications"]' WHERE id = 'role-member';
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage10","menu-stage11","menu-projects","menu-project-detail","menu-tickets","menu-notifications"]' WHERE id = 'role-customer';

-- ── 4. 补齐 ceo/finance 演示用户（密码 123456，首登强制改密）──
INSERT INTO users (id, username, password, name, email, phone, role_id, role_name, status, is_admin, must_change_password, created_at, updated_at) VALUES
('user-ceo',     'ceo',     '$2b$12$RmGTHVB51qDpM3IVS5LsXusi81YJAIPHR1myqTXDK8JZxdqtthjvm', '陈CEO',     'ceoc@ltc.com',     '138-0001-0000', 'role-ceo',     'CEO/总经理', 1, FALSE, TRUE, NOW(), NOW()),
('user-finance', 'finance', '$2b$12$RmGTHVB51qDpM3IVS5LsXusi81YJAIPHR1myqTXDK8JZxdqtthjvm', '财务赵经理', 'financez@ltc.com', '138-0005-0001', 'role-finance', '财务人员',   1, FALSE, TRUE, NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

INSERT INTO user_roles (user_id, role_id, is_primary, granted_by)
SELECT id, role_id, TRUE, 'system'
FROM users
WHERE id IN ('user-ceo', 'user-finance') AND role_id IS NOT NULL AND role_id != ''
ON CONFLICT (user_id, role_id) DO NOTHING;

COMMIT;

-- ── 验证 ──
SELECT 'menus total' AS item, count(*)::text AS value FROM menus
UNION ALL SELECT 'top-level (parent empty)', count(*)::text FROM menus WHERE parent_id IS NULL OR parent_id = ''
UNION ALL SELECT 'stage groups', count(*)::text FROM menus WHERE id LIKE 'menu-stage%'
UNION ALL SELECT 'roles with menu_ids', count(*)::text FROM roles WHERE menu_ids IS NOT NULL AND menu_ids != ''
UNION ALL SELECT 'orphan refs (should be 0)', count(*)::text
  FROM (SELECT DISTINCT m.ref FROM roles r, jsonb_array_elements_text(r.menu_ids::jsonb) m(ref)) x
  WHERE ref NOT IN (SELECT id FROM menus);
