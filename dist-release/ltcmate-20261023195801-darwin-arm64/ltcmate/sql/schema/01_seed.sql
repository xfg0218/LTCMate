-- ============================================================
-- LTCMate 初始化数据
-- PostgreSQL 17/18.x；在 00_schema.sql 成功执行后运行。
--
-- 包含菜单、角色、权限、用户、组织、系统配置及演示数据。
-- 所有写入均为幂等操作，执行失败会整体回滚。
-- ============================================================

BEGIN;
SET CONSTRAINTS ALL DEFERRED;

-- ============================================================

-- ============================================================
-- 1. 菜单（按 LTC 12 阶段重构）
-- 说明：1a 阶段父级 → 1b 基础模块菜单 → 1c 补充项 → 1d 层级重组 → 1e 知识库对齐
-- ============================================================

-- 1a. 阶段父级菜单 + 工作台 + 贯穿性活动 + 系统管理
INSERT INTO menus (id, name, path, icon, parent_id, sort, type, perm_key, visible) VALUES
('menu-workbench',    '工作台',         '/workbench',      '', NULL,   1,  'menu',  'workbench:view', TRUE),
('menu-stage1',       '线索获取',     '',               '', NULL,   2,  'group', '',               TRUE),
('menu-stage2',       '线索培育',     '',               '', NULL,   3,  'group', '',               TRUE),
('menu-stage3',       '客户开发',     '',               '', NULL,   4,  'group', '',               TRUE),
('menu-stage4',       '商机建立',     '',               '', NULL,   5,  'group', '',               TRUE),
('menu-stage5',       '售前支持',     '',               '', NULL,   6,  'group', '',               TRUE),
('menu-stage6',       '报价方案',     '',               '', NULL,   7,  'group', '',               TRUE),
('menu-stage7',       '招投标',       '',               '', NULL,   8,  'group', '',               TRUE),
('menu-stage8',       '合同签约',     '',               '', NULL,   9,  'group', '',               TRUE),
('menu-stage9',       '订单回款',     '',               '', NULL,   10, 'group', '',               TRUE),
('menu-stage10',      '项目交付',     '',               '', NULL,   11, 'group', '',               TRUE),
('menu-stage11',      '售后客户成功', '',               '', NULL,   12, 'group', '',               TRUE),
('menu-stage12',      '续约增购',     '',               '', NULL,   13, 'group', '',               TRUE),
('menu-cross',        '贯穿性活动',     '',               '', NULL,   14, 'group', '',               TRUE),
('menu-admin',        '系统管理',       '/admin',          '', NULL,   15, 'menu',  'admin:view',     TRUE)
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name, icon = EXCLUDED.icon, parent_id = EXCLUDED.parent_id,
  sort = EXCLUDED.sort, type = EXCLUDED.type;

-- 1b. 基础模块菜单
-- 此前仅由 Go 空库种子（repository.go seed() / ensureMASetup）创建；
-- 在此列出后，纯 SQL 初始化路径（00_schema.sql + 01_seed.sql）可生成完整菜单体系。
-- 隐藏详情/编辑页（visible=FALSE）仅作角色权限引用，不出现在侧边栏。
-- perm_key 与 frontend/src/router/index.js 路由守卫一一对应。
INSERT INTO menus (id, name, path, icon, parent_id, sort, type, perm_key, visible) VALUES
-- 阶段1：线索获取
('menu-leads',             '线索管理',     '/leads',                      '', NULL, 1,  'menu', 'lead:view',        TRUE),
('menu-leads-edit',        '线索编辑',     '/leads/:id/edit',             '', NULL, 2,  'menu', 'lead:view',        FALSE),
('menu-leads-detail',      '线索详情',     '/leads/:id',                  '', NULL, 3,  'menu', 'lead:view',        FALSE),
('menu-directory',         '企业目录',     '/directories',                '', NULL, 4,  'menu', 'lead:view',        TRUE),
('menu-outbound',          '外呼任务',     '/outbound',                   '', NULL, 5,  'menu', 'lead:view',        TRUE),
('menu-edm',               'EDM营销',      '/edm',                        '', NULL, 6,  'menu', 'lead:view',        TRUE),
('menu-content',           '内容营销',     '/content-marketing',          '', NULL, 7,  'menu', 'lead:view',        TRUE),
('menu-competitors',       '竞品客户库',   '/competitors',                '', NULL, 8,  'menu', 'lead:view',        TRUE),
('menu-channel',           '渠道台账',     '/channel-ledger',             '', NULL, 9,  'menu', 'lead:view',        TRUE),
('menu-bid-monitor',       '招标监控',     '/bid-monitor',                '', NULL, 10, 'menu', 'lead:view',        TRUE),
-- 阶段2：线索培育
('menu-campaigns',         '市场活动',     '/campaigns',                  '', NULL, 1,  'menu', 'lead:view',        TRUE),
('menu-nurture',           '线索培育',     '/nurture',                    '', NULL, 2,  'menu', 'lead:view',        TRUE),
('menu-message-center',    '消息中心',     '/message-center',             '', NULL, 3,  'menu', 'lead:view',        TRUE),
('menu-lifecycle',         '客户生命周期', '/lifecycle',                  '', NULL, 4,  'menu', 'customer:view',    TRUE),
-- 阶段3：客户开发
('menu-customer',          '客户管理',     '/customers',                  '', NULL, 1,  'menu', 'customer:view',    TRUE),
('menu-customer-edit',     '客户编辑',     '/customers/:id/edit',         '', NULL, 2,  'menu', 'customer:view',    FALSE),
('menu-customer-detail',   '客户详情',     '/customers/:id',              '', NULL, 3,  'menu', 'customer:view',    FALSE),
('menu-automation-rules',  '自动化规则',   '/automation-rules',           '', NULL, 4,  'menu', 'customer:view',    TRUE),
('menu-customer-ops',      '客户运营',     '/customer-ops',               '', NULL, 5,  'menu', 'customer:view',    TRUE),
-- 阶段4：商机建立
('menu-opportunity',       '商机管理',     '/opportunities',              '', NULL, 1,  'menu', 'opportunity:view', TRUE),
('menu-opportunity-edit',  '商机编辑',     '/opportunities/:id/edit',     '', NULL, 2,  'menu', 'opportunity:view', FALSE),
('menu-partners',          '合作伙伴',     '/partners',                   '', NULL, 3,  'menu', 'opportunity:view', TRUE),
-- 阶段5：售前支持
('menu-presales',          '售前支持',     '/presales',                   '', NULL, 1,  'menu', 'opportunity:view', TRUE),
-- 阶段6：报价方案
('menu-quotation',         '报价管理',     '/quotations',                 '', NULL, 1,  'menu', 'opportunity:view', TRUE),
-- 阶段7：招投标
('menu-bid',               '招投标管理',   '/bids',                       '', NULL, 1,  'menu', 'bidding:view',     TRUE),
('menu-bid-detail',        '投标详情',     '/bids/:id',                   '', NULL, 2,  'menu', 'bidding:view',     FALSE),
('menu-qualifications',    '资质证件库',   '/qualifications',             '', NULL, 3,  'menu', 'bidding:view',     TRUE),
-- 阶段8：合同签约
('menu-contract',          '合同管理',     '/contracts',                  '', NULL, 1,  'menu', 'contract:view',    TRUE),
('menu-contract-edit',     '合同编辑',     '/contracts/:id/edit',         '', NULL, 2,  'menu', 'contract:view',    FALSE),
('menu-contract-detail',   '合同详情',     '/contracts/:id',              '', NULL, 3,  'menu', 'contract:view',    FALSE),
-- 阶段9：订单回款
('menu-orders',            '订单管理',     '/orders',                     '', NULL, 1,  'menu', 'contract:view',    TRUE),
('menu-ar-analysis',       '账龄分析',     '/ar-analysis',                '', NULL, 3,  'menu', 'contract:view',    TRUE),
-- 阶段10：项目交付
('menu-projects',          '项目交付',     '/projects',                   '', NULL, 1,  'menu', 'project:view',     TRUE),
('menu-project-detail',    '项目详情',     '/projects/:id',               '', NULL, 2,  'menu', 'project:view',     TRUE),
('menu-project-reports',   '项目报告',     '/projects/reports',           '', NULL, 3,  'menu', 'project:view',     TRUE),
('menu-project-meetings',  '会议与沟通',   '/projects/meetings',          '', NULL, 4,  'menu', 'project:view',     TRUE),
('menu-project-comm',      '沟通记录',     '/projects/communication',     '', NULL, 5,  'menu', 'project:view',     TRUE),
('menu-project-cost',      '项目成本',     '/projects/cost',              '', NULL, 6,  'menu', 'project:view',     TRUE),
('menu-project-quality',   '质量管理',     '/projects/quality',           '', NULL, 7,  'menu', 'project:view',     TRUE),
('menu-project-resources', '资源管理',     '/projects/resources',         '', NULL, 8,  'menu', 'project:view',     TRUE),
('menu-project-ccb',       '变更请求',     '/projects/ccb',               '', NULL, 9,  'menu', 'project:view',     TRUE),
-- 阶段11：售后客户成功
('menu-tickets',           '工单管理',     '/tickets',                    '', NULL, 1,  'menu', 'customer:view',    TRUE),
('menu-service-reports',   '服务报告',     '/service-reports',            '', NULL, 4,  'menu', 'customer:view',    TRUE),
('menu-knowledge',         '知识库',       '/knowledge',                  '', NULL, 5,  'menu', 'project:view',     TRUE),
('menu-kb-cases',          '案例库',       '/knowledge/cases',            '', NULL, 1,  'menu', 'project:view',     TRUE),
('menu-kb-lessons',        '经验教训',     '/knowledge/lessons',          '', NULL, 2,  'menu', 'project:view',     TRUE),
('menu-kb-perf',           '绩效评估',     '/knowledge/perf',             '', NULL, 3,  'menu', 'project:view',     TRUE),
-- 阶段12：续约增购
('menu-renewals',          '续约增购',     '/renewals',                   '', NULL, 1,  'menu', 'customer:view',    TRUE),
-- 贯穿性活动
('menu-approvals',         '审批管理',     '/approvals',                  '', NULL, 1,  'menu', 'workbench:view',   TRUE),
('menu-sales-target',      '销售目标业绩', '/sales-targets',              '', NULL, 4,  'menu', 'project:view',     TRUE),
('menu-insights',          '数据洞察',     '/insights',                   '', NULL, 5,  'menu', 'insights:view',    TRUE),
('menu-insight-plus',      '洞察+',        '/insights/plus',              '', NULL, 6,  'menu', 'insights:view',    TRUE),
('menu-opp-analytics',     '商机转化分析', '/insights/opportunity-analytics', '', NULL, 7, 'menu', 'insights:view', TRUE),
('menu-template',          '文档模板',     '/templates',                  '', NULL, 10, 'menu', 'project:view',     TRUE),
-- 系统管理
('menu-admin-user',        '用户管理',     '/admin/users',                '', NULL, 1,  'menu', 'admin:view',       TRUE),
('menu-admin-role',        '角色管理',     '/admin/roles',                '', NULL, 2,  'menu', 'admin:view',       TRUE),
('menu-admin-audit',       '审计日志',     '/admin/audit',                '', NULL, 3,  'menu', 'admin:view',       TRUE),
('menu-admin-approval-flow','审批流配置',  '/admin/approval-flows',       '', NULL, 4,  'menu', 'admin:view',       TRUE),
('menu-admin-import',      '数据导入',     '/admin/import',               '', NULL, 5,  'menu', 'admin:view',       TRUE),
('menu-admin-config',      '系统配置',     '/admin/config',               '', NULL, 6,  'menu', 'admin:view',       TRUE),
('menu-admin-ai',          'AI 功能面板',  '/admin/ai',                   '', NULL, 7,  'menu', 'admin:view',       TRUE)
ON CONFLICT (id) DO NOTHING;

-- 1c. 新增缺失菜单项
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
('menu-renewal-pipeline',    '续约管线',       '/renewals/pipeline',       '',  NULL, 2, 'menu', 'customer:view',    TRUE),
-- PL3：项目全周期治理三视图
('menu-my-work',             '我的工作',       '/my-work',                 '',  NULL,    1, 'menu', 'workbench:view',   TRUE),
('menu-portfolio-kanban',    '项目组合看板',   '/projects/kanban',         '',  NULL, 10,'menu', 'project:view',     TRUE),
('menu-project-cockpit',     '项目驾驶舱',     '/projects/:id/cockpit',    '',  NULL, 11,'menu', 'project:view',     FALSE)
ON CONFLICT (id) DO NOTHING;

-- 1d. 层级重组（把已有菜单挂到阶段父级下，设置排序）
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
-- 项目上下文子页（路径含 :id 参数）不具备独立入口，侧边栏隐藏：
-- 周报月报/会议/沟通/成本/质量/资源/变更 均从「项目详情」进入，
-- 原顶级菜单点击只会落到 /projects/:id/xxx 字面路径 → 404（用户感知为"点击无响应"）
UPDATE menus SET visible = FALSE WHERE id IN (
  'menu-project-reports', 'menu-project-meetings', 'menu-project-comm',
  'menu-project-cost', 'menu-project-quality', 'menu-project-resources',
  'menu-project-ccb', 'menu-project-detail'
);

-- PL3：项目组合看板挂到「项目交付」下；驾驶舱为项目上下文页（含 :id），隐藏；
-- 「我的工作」为顶级个人入口，置于「工作台」之后（workbench sort=0, my-work sort=1）。
UPDATE menus SET parent_id = 'menu-stage10', sort = 10 WHERE id = 'menu-portfolio-kanban';
UPDATE menus SET parent_id = 'menu-stage10', sort = 11, visible = FALSE WHERE id = 'menu-project-cockpit';
UPDATE menus SET sort = 0 WHERE id = 'menu-workbench';
UPDATE menus SET parent_id = NULL, sort = 1 WHERE id = 'menu-my-work';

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

-- 1e. 知识库对齐前端现状
-- 前端当前没有 /knowledge 路由：案例库实际位于 /case-studies，直接挂到
-- 「售后客户成功」下；知识库/经验教训/绩效评估暂无路由，隐藏但保留行
-- （维持角色引用完整）。将来前端恢复知识库模块后删除本段并还原 1d 挂载。
UPDATE menus SET name = '案例库', path = '/case-studies', parent_id = 'menu-stage11', sort = 6 WHERE id = 'menu-kb-cases';
UPDATE menus SET visible = FALSE WHERE id IN ('menu-knowledge', 'menu-kb-lessons', 'menu-kb-perf');

-- ============================================================
-- 4. 角色（基础 5 个）
-- ============================================================
INSERT INTO roles (id, name, code, description, status, level, data_scope, menu_ids, created_at) VALUES
('role-admin',     '系统管理员', 'admin',     '拥有全部权限',           1, 1, 'ALL', '["menu-workbench","menu-stage1","menu-stage2","menu-stage3","menu-stage4","menu-stage5","menu-stage6","menu-stage7","menu-stage8","menu-stage9","menu-stage10","menu-stage11","menu-stage12","menu-cross","menu-admin","menu-leads","menu-leads-edit","menu-leads-detail","menu-directory","menu-outbound","menu-edm","menu-content","menu-competitors","menu-channel","menu-bid-monitor","menu-campaigns","menu-nurture","menu-message-center","menu-lifecycle","menu-customer","menu-customer-edit","menu-customer-detail","menu-automation-rules","menu-customer-ops","menu-customer-cares","menu-opportunity","menu-opportunity-edit","menu-opp-reviews","menu-partners","menu-presales","menu-quotation","menu-bid","menu-bid-detail","menu-qualifications","menu-performance-records","menu-personnel-profiles","menu-contract","menu-contract-edit","menu-contract-detail","menu-contract-templates","menu-orders","menu-order-board","menu-order-detail","menu-ar-analysis","menu-projects","menu-project-detail","menu-portfolio","menu-project-reports","menu-project-meetings","menu-project-comm","menu-project-cost","menu-project-quality","menu-project-resources","menu-project-ccb","menu-tickets","menu-sla-config","menu-sla-dashboard","menu-service-reports","menu-knowledge","menu-kb-cases","menu-kb-lessons","menu-kb-perf","menu-health-score-config","menu-renewals","menu-renewal-pipeline","menu-approvals","menu-notifications","menu-sales-target","menu-insights","menu-insight-plus","menu-opp-analytics","menu-products","menu-sales-dashboard","menu-template","menu-admin-user","menu-admin-role","menu-admin-audit","menu-admin-approval-flow","menu-admin-import","menu-admin-config","menu-admin-ai","menu-msg-channels","menu-ai-capabilities"]', NOW()),
('role-director',  '销售总监',   'director',  '查看所有业务数据，数据洞察', 1, 3, 'DEPT', '["menu-workbench","menu-stage1","menu-stage2","menu-stage3","menu-stage4","menu-stage5","menu-stage6","menu-stage7","menu-stage8","menu-stage9","menu-stage11","menu-stage12","menu-cross","menu-leads","menu-leads-detail","menu-customer","menu-customer-edit","menu-customer-detail","menu-opportunity","menu-opportunity-edit","menu-approvals","menu-quotation","menu-contract","menu-contract-edit","menu-contract-detail","menu-insights","menu-insight-plus","menu-opp-analytics","menu-sales-target","menu-partners","menu-presales","menu-bid","menu-bid-detail","menu-orders","menu-tickets","menu-renewals","menu-renewal-pipeline","menu-service-reports","menu-notifications"]', NOW()),
('role-sales',     '销售人员',   'sales',     '管理客户、商机和合同',     1, 4, 'SELF', '["menu-workbench","menu-stage1","menu-stage2","menu-stage3","menu-stage4","menu-stage5","menu-stage6","menu-stage7","menu-stage8","menu-stage9","menu-cross","menu-leads","menu-leads-edit","menu-leads-detail","menu-customer","menu-customer-edit","menu-customer-detail","menu-opportunity","menu-opportunity-edit","menu-approvals","menu-quotation","menu-contract","menu-contract-edit","menu-contract-detail","menu-presales","menu-bid","menu-bid-detail","menu-orders","menu-partners","menu-notifications"]', NOW()),
('role-pm',        '项目经理',   'pm',        '管理合同和项目交付',       1, 4, 'DOMAIN', '["menu-workbench","menu-stage6","menu-stage8","menu-stage9","menu-stage10","menu-stage11","menu-cross","menu-quotation","menu-contract","menu-contract-edit","menu-contract-detail","menu-customer","menu-customer-edit","menu-customer-detail","menu-sales-target","menu-projects","menu-project-detail","menu-portfolio","menu-project-reports","menu-project-meetings","menu-project-comm","menu-project-cost","menu-project-quality","menu-project-resources","menu-project-ccb","menu-tickets","menu-sla-config","menu-sla-dashboard","menu-service-reports","menu-notifications"]', NOW()),
('role-presales',  '售前顾问',   'presales',  '查看客户和商机',           1, 4, 'SELF', '["menu-workbench","menu-stage3","menu-stage4","menu-stage6","menu-stage7","menu-cross","menu-customer","menu-customer-detail","menu-opportunity","menu-quotation","menu-leads","menu-leads-detail","menu-presales","menu-bid","menu-bid-detail","menu-partners","menu-notifications"]', NOW())
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 5. 角色（扩展 9 个）
-- ============================================================
INSERT INTO roles (id, name, code, description, status, level, data_scope, menu_ids, created_at) VALUES
('role-ceo',       'CEO/总经理',   'ceo',       '经营驾驶舱/全局审批/战略决策',                 1, 2, 'ALL_READ', '["menu-workbench","menu-stage1","menu-stage2","menu-stage3","menu-stage4","menu-stage5","menu-stage6","menu-stage7","menu-stage8","menu-stage9","menu-stage10","menu-stage11","menu-stage12","menu-cross","menu-admin","menu-leads","menu-leads-detail","menu-customer","menu-customer-detail","menu-opportunity","menu-approvals","menu-contract","menu-contract-detail","menu-insights","menu-insight-plus","menu-opp-analytics","menu-projects","menu-project-detail","menu-admin-audit","menu-notifications"]', NOW()),
('role-finance',   '财务人员',     'finance',   '订单/开票/回款/应收/成本核算',                 1, 3, 'DOMAIN', '["menu-workbench","menu-stage8","menu-stage9","menu-cross","menu-approvals","menu-contract","menu-contract-detail","menu-quotation","menu-insights","menu-notifications"]', NOW()),
('role-marketing', '市场专员',     'marketing', '渠道投放/线索导入/清洗/培育流程/ROI分析',      1, 4, 'SELF', '["menu-workbench","menu-stage1","menu-stage2","menu-cross","menu-leads","menu-leads-edit","menu-leads-detail","menu-customer","menu-customer-detail","menu-insights","menu-insight-plus","menu-opp-analytics","menu-notifications"]', NOW()),
('role-bidding',   '投标专员',     'bidding',   '招标监控/标书编制/资质管理/投标提交/开标',     1, 4, 'SELF', '["menu-workbench","menu-stage4","menu-stage7","menu-stage8","menu-cross","menu-opportunity","menu-opportunity-edit","menu-contract","menu-contract-detail","menu-approvals","menu-bid","menu-bid-detail","menu-qualifications","menu-notifications"]', NOW()),
('role-legal',     '法务专员',     'legal',     '合同审查/条款修改/合规审核/用印管理',          1, 4, 'SELF', '["menu-workbench","menu-stage7","menu-stage8","menu-cross","menu-customer","menu-contract","menu-contract-edit","menu-contract-detail","menu-approvals","menu-notifications"]', NOW()),
('role-ops',       '运维工程师',   'ops',       '工单处理/日常巡检/监控告警/应急响应',          1, 4, 'SELF', '["menu-workbench","menu-stage10","menu-stage11","menu-projects","menu-project-detail","menu-tickets","menu-notifications"]', NOW()),
('role-csm',       '客户成功经理', 'csm',       '健康度监控/NPS/续约/增购/流失预警/挽留',       1, 4, 'SELF', '["menu-workbench","menu-stage3","menu-stage4","menu-stage11","menu-stage12","menu-cross","menu-customer","menu-customer-edit","menu-customer-detail","menu-opportunity","menu-insights","menu-projects","menu-project-detail","menu-tickets","menu-renewals","menu-renewal-pipeline","menu-notifications"]', NOW()),
('role-member',    '项目成员',     'member',    '任务领取/工时填报/文档上传/缺陷提交/站会',     1, 5, 'SELF', '["menu-workbench","menu-stage10","menu-projects","menu-project-detail","menu-project-reports","menu-project-meetings","menu-project-comm","menu-knowledge","menu-kb-lessons","menu-template","menu-notifications"]', NOW()),
('role-customer',  '外部客户',     'customer',  '查看项目进度/提交工单/确认验收/查看报告（独立门户）', 1, 5, 'SELF', '["menu-workbench","menu-stage10","menu-stage11","menu-projects","menu-project-detail","menu-tickets","menu-notifications"]', NOW())
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    level = EXCLUDED.level,
    data_scope = EXCLUDED.data_scope;

-- ============================================================
-- 6. 角色菜单授权（增量菜单补齐）
-- ============================================================
-- 管理员全量菜单
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage1","menu-stage2","menu-stage3","menu-stage4","menu-stage5","menu-stage6","menu-stage7","menu-stage8","menu-stage9","menu-stage10","menu-stage11","menu-stage12","menu-cross","menu-admin","menu-leads","menu-leads-edit","menu-leads-detail","menu-directory","menu-outbound","menu-edm","menu-content","menu-competitors","menu-channel","menu-bid-monitor","menu-campaigns","menu-nurture","menu-message-center","menu-lifecycle","menu-customer","menu-customer-edit","menu-customer-detail","menu-automation-rules","menu-customer-ops","menu-customer-cares","menu-opportunity","menu-opportunity-edit","menu-opp-reviews","menu-partners","menu-presales","menu-quotation","menu-bid","menu-bid-detail","menu-qualifications","menu-performance-records","menu-personnel-profiles","menu-contract","menu-contract-edit","menu-contract-detail","menu-contract-templates","menu-orders","menu-order-board","menu-order-detail","menu-ar-analysis","menu-projects","menu-project-detail","menu-portfolio","menu-project-reports","menu-project-meetings","menu-project-comm","menu-project-cost","menu-project-quality","menu-project-resources","menu-project-ccb","menu-tickets","menu-sla-config","menu-sla-dashboard","menu-service-reports","menu-knowledge","menu-kb-cases","menu-kb-lessons","menu-kb-perf","menu-health-score-config","menu-renewals","menu-renewal-pipeline","menu-approvals","menu-notifications","menu-sales-target","menu-insights","menu-insight-plus","menu-opp-analytics","menu-products","menu-sales-dashboard","menu-template","menu-admin-user","menu-admin-role","menu-admin-audit","menu-admin-approval-flow","menu-admin-import","menu-admin-config","menu-admin-ai","menu-msg-channels","menu-ai-capabilities"]' WHERE id = 'role-admin';
-- 销售总监
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage1","menu-stage2","menu-stage3","menu-stage4","menu-stage5","menu-stage6","menu-stage7","menu-stage8","menu-stage9","menu-stage11","menu-stage12","menu-cross","menu-leads","menu-leads-detail","menu-customer","menu-customer-edit","menu-customer-detail","menu-opportunity","menu-opportunity-edit","menu-approvals","menu-quotation","menu-contract","menu-contract-edit","menu-contract-detail","menu-insights","menu-insight-plus","menu-opp-analytics","menu-sales-target","menu-partners","menu-presales","menu-bid","menu-bid-detail","menu-orders","menu-tickets","menu-renewals","menu-renewal-pipeline","menu-service-reports","menu-notifications"]' WHERE id = 'role-director';
-- 销售人员
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage1","menu-stage2","menu-stage3","menu-stage4","menu-stage5","menu-stage6","menu-stage7","menu-stage8","menu-stage9","menu-cross","menu-leads","menu-leads-edit","menu-leads-detail","menu-customer","menu-customer-edit","menu-customer-detail","menu-opportunity","menu-opportunity-edit","menu-approvals","menu-quotation","menu-contract","menu-contract-edit","menu-contract-detail","menu-presales","menu-bid","menu-bid-detail","menu-orders","menu-partners","menu-notifications"]' WHERE id = 'role-sales';
-- 项目经理
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage6","menu-stage8","menu-stage9","menu-stage10","menu-stage11","menu-cross","menu-quotation","menu-contract","menu-contract-edit","menu-contract-detail","menu-customer","menu-customer-edit","menu-customer-detail","menu-sales-target","menu-projects","menu-project-detail","menu-portfolio","menu-project-reports","menu-project-meetings","menu-project-comm","menu-project-cost","menu-project-quality","menu-project-resources","menu-project-ccb","menu-tickets","menu-sla-config","menu-sla-dashboard","menu-service-reports","menu-notifications"]' WHERE id = 'role-pm';
-- 售前顾问
UPDATE roles SET menu_ids = '["menu-workbench","menu-stage3","menu-stage4","menu-stage6","menu-stage7","menu-cross","menu-customer","menu-customer-detail","menu-opportunity","menu-quotation","menu-leads","menu-leads-detail","menu-presales","menu-bid","menu-bid-detail","menu-partners","menu-notifications"]' WHERE id = 'role-presales';

-- ============================================================
-- 6b. PL3 新菜单授权（幂等追加，避免重写全量字面量）
-- menu_ids 是权限集合，顺序无关；用 jsonb 去重追加。
-- 「我的工作」面向全员（workbench:view）；组合看板/驾驶舱仅授予
-- 已拥有「项目交付」菜单（menu-projects）的角色。
-- ============================================================
UPDATE roles
SET menu_ids = (
  SELECT COALESCE(jsonb_agg(DISTINCT v)::text, '[]')
  FROM (
    SELECT jsonb_array_elements_text(NULLIF(menu_ids, '')::jsonb) AS v
    UNION ALL SELECT 'menu-my-work'
  ) s
)
WHERE id <> 'role-customer';

UPDATE roles
SET menu_ids = (
  SELECT COALESCE(jsonb_agg(DISTINCT v)::text, '[]')
  FROM (
    SELECT jsonb_array_elements_text(NULLIF(menu_ids, '')::jsonb) AS v
    UNION ALL SELECT unnest(ARRAY['menu-portfolio-kanban', 'menu-project-cockpit'])
  ) s
)
WHERE NULLIF(menu_ids, '')::jsonb @> '["menu-projects"]'::jsonb
  AND id <> 'role-customer';

-- ============================================================
-- 7. 用户（bcrypt cost=12）
-- admin123 / 123456
-- ============================================================
INSERT INTO users (id, username, password, name, email, phone, role_id, role_name, status, is_admin, created_at, updated_at) VALUES
('user-admin',     'admin',    '$2b$12$73qZRiZXzRzfWm1.MmMjJOcDZ23IeKu.T5Dt5FrX5ZJHrl7/opLua', '系统管理员', 'admin@ltc.com',  '',            'role-admin',    '系统管理员', 1, TRUE,  NOW(), NOW()),
('user-director',  'director', '$2b$12$RmGTHVB51qDpM3IVS5LsXusi81YJAIPHR1myqTXDK8JZxdqtthjvm', '王总',       'wangz@ltc.com', '138-0001-0001','role-director', '销售总监',   1, FALSE, NOW(), NOW()),
('user-sales1',    'zhangwei', '$2b$12$RmGTHVB51qDpM3IVS5LsXusi81YJAIPHR1myqTXDK8JZxdqtthjvm', '张伟',       'zhangw@ltc.com','138-0002-0001','role-sales',    '销售人员',   1, FALSE, NOW(), NOW()),
('user-sales2',    'lina',     '$2b$12$RmGTHVB51qDpM3IVS5LsXusi81YJAIPHR1myqTXDK8JZxdqtthjvm', '李娜',       'lin@ltc.com',   '138-0002-0002','role-sales',    '销售人员',   1, FALSE, NOW(), NOW()),
('user-pm',        'wanglei',  '$2b$12$RmGTHVB51qDpM3IVS5LsXusi81YJAIPHR1myqTXDK8JZxdqtthjvm', '王磊',       'wangl@ltc.com', '138-0003-0001','role-pm',       '项目经理',   1, FALSE, NOW(), NOW()),
('user-presales',  'zhaomin',  '$2b$12$RmGTHVB51qDpM3IVS5LsXusi81YJAIPHR1myqTXDK8JZxdqtthjvm', '赵敏',       'zhaom@ltc.com', '138-0004-0001','role-presales', '售前顾问',   1, FALSE, NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- ceo / finance 演示账号（审批流高额节点审批人；与 Go 种子保持一致）
-- 密码 123456，首次登录强制改密
INSERT INTO users (id, username, password, name, email, phone, role_id, role_name, status, is_admin, must_change_password, created_at, updated_at) VALUES
('user-ceo',     'ceo',     '$2b$12$RmGTHVB51qDpM3IVS5LsXusi81YJAIPHR1myqTXDK8JZxdqtthjvm', '陈CEO',     'ceoc@ltc.com',     '138-0001-0000', 'role-ceo',     'CEO',  1, FALSE, TRUE, NOW(), NOW()),
('user-finance', 'finance', '$2b$12$RmGTHVB51qDpM3IVS5LsXusi81YJAIPHR1myqTXDK8JZxdqtthjvm', '财务赵经理', 'financez@ltc.com', '138-0005-0001', 'role-finance', '财务', 1, FALSE, TRUE, NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 8. 部门 + 用户部门归属
-- ============================================================
INSERT INTO departments (id, name, parent_id, manager_id) VALUES
('dept-exec',     '总经办',     NULL, 'user-admin'),
('dept-sales',    '销售管理部', NULL, 'user-director'),
('dept-presales', '售前部',     NULL, 'user-presales'),
('dept-delivery', '交付部',     NULL, 'user-pm'),
('dept-finance',  '财务部',     NULL, NULL)
ON CONFLICT (id) DO NOTHING;

UPDATE users SET dept_id = 'dept-exec'     WHERE id = 'user-admin'     AND (dept_id IS NULL OR dept_id = NULL);
UPDATE users SET dept_id = 'dept-sales'    WHERE id = 'user-director'  AND (dept_id IS NULL OR dept_id = NULL);
UPDATE users SET dept_id = 'dept-sales'    WHERE id = 'user-sales1'    AND (dept_id IS NULL OR dept_id = NULL);
UPDATE users SET dept_id = 'dept-sales'    WHERE id = 'user-sales2'    AND (dept_id IS NULL OR dept_id = NULL);
UPDATE users SET dept_id = 'dept-delivery' WHERE id = 'user-pm'        AND (dept_id IS NULL OR dept_id = NULL);
UPDATE users SET dept_id = 'dept-presales' WHERE id = 'user-presales'  AND (dept_id IS NULL OR dept_id = NULL);

-- ============================================================
-- 9. user_roles 回填（users.role_id → 主角色）
-- ============================================================
INSERT INTO user_roles (user_id, role_id, is_primary, granted_by)
SELECT id, role_id, TRUE, 'system'
FROM users
WHERE role_id IS NOT NULL AND role_id != ''
ON CONFLICT (user_id, role_id) DO NOTHING;

-- ============================================================
-- 10. 权限点定义（36 + 3 项）
-- ============================================================
INSERT INTO permissions (id, code, name, module, action) VALUES
('perm-lead-view',        'lead:view',        '查看线索',   'lead',        'view'),
('perm-lead-edit',        'lead:edit',        '编辑线索',   'lead',        'edit'),
('perm-lead-assign',      'lead:assign',      '分配线索',   'lead',        'assign'),
('perm-lead-export',      'lead:export',      '导出线索',   'lead',        'export'),
('perm-customer-view',    'customer:view',    '查看客户',   'customer',    'view'),
('perm-customer-edit',    'customer:edit',    '编辑客户',   'customer',    'edit'),
('perm-customer-transfer','customer:transfer','转移客户',   'customer',    'transfer'),
('perm-customer-export',  'customer:export',  '导出客户',   'customer',    'export'),
('perm-opportunity-view', 'opportunity:view', '查看商机',   'opportunity', 'view'),
('perm-opportunity-edit', 'opportunity:edit', '编辑商机',   'opportunity', 'edit'),
('perm-opportunity-approve','opportunity:approve','审批商机','opportunity', 'approve'),
('perm-presales-view',    'presales:view',    '查看售前',   'presales',    'view'),
('perm-presales-edit',    'presales:edit',    '编辑售前',   'presales',    'edit'),
('perm-quotation-view',   'quotation:view',   '查看报价',   'quotation',   'view'),
('perm-quotation-edit',   'quotation:edit',   '编辑报价',   'quotation',   'edit'),
('perm-quotation-approve','quotation:approve','审批报价',   'quotation',   'approve'),
('perm-bidding-view',     'bidding:view',     '查看招投标', 'bidding',     'view'),
('perm-bidding-edit',     'bidding:edit',     '编辑招投标', 'bidding',     'edit'),
('perm-bidding-submit',   'bidding:submit',   '提交投标',   'bidding',     'submit'),
('perm-contract-view',    'contract:view',    '查看合同',   'contract',    'view'),
('perm-contract-edit',    'contract:edit',    '编辑合同',   'contract',    'edit'),
('perm-contract-approve', 'contract:approve', '审批合同',   'contract',    'approve'),
('perm-contract-sign',    'contract:sign',    '合同用印',   'contract',    'sign'),
('perm-order-view',       'order:view',       '查看订单',   'order',       'view'),
('perm-order-edit',       'order:edit',       '编辑订单',   'order',       'edit'),
('perm-payment-view',     'payment:view',     '查看回款',   'payment',     'view'),
('perm-payment-edit',     'payment:edit',     '编辑回款',   'payment',     'edit'),
('perm-payment-remind',   'payment:remind',   '回款提醒',   'payment',     'remind'),
('perm-project-view',     'project:view',     '查看项目',   'project',     'view'),
('perm-project-edit',     'project:edit',     '编辑项目',   'project',     'edit'),
('perm-project-approve',  'project:approve',  '项目验收审批','project',    'approve'),
('perm-task-view',        'task:view',        '查看任务',   'task',        'view'),
('perm-task-edit',        'task:edit',        '编辑任务',   'task',        'edit'),
('perm-ticket-view',      'ticket:view',      '查看工单',   'ticket',      'view'),
('perm-ticket-edit',      'ticket:edit',      '编辑工单',   'ticket',      'edit'),
('perm-ticket-assign',    'ticket:assign',    '分配工单',   'ticket',      'assign'),
('perm-report-view',      'report:view',      '查看报表',   'report',      'view'),
('perm-report-export',    'report:export',    '导出报表',   'report',      'export'),
('perm-approval-process', 'approval:process', '审批处理',   'approval',    'process'),
('perm-admin-user',       'admin:user',       '用户管理',   'admin',       'user'),
('perm-admin-role',       'admin:role',       '角色管理',   'admin',       'role'),
('perm-admin-audit',      'admin:audit',      '审计日志',   'admin',       'audit'),
('perm-admin-config',     'admin:config',     '系统配置',   'admin',       'config')
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 11. 角色权限矩阵（14 角色）
-- ============================================================
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'admin' AND p.code IN (
  'lead:view','lead:edit','lead:assign','lead:export',
  'customer:view','customer:edit','customer:transfer','customer:export',
  'opportunity:view','opportunity:edit','opportunity:approve',
  'presales:view','presales:edit',
  'quotation:view','quotation:edit','quotation:approve',
  'bidding:view','bidding:edit','bidding:submit',
  'contract:view','contract:edit','contract:approve','contract:sign',
  'order:view','order:edit',
  'payment:view','payment:edit','payment:remind',
  'project:view','project:edit','project:approve',
  'task:view','task:edit',
  'ticket:view','ticket:edit','ticket:assign',
  'report:view','report:export',
  'approval:process',
  'admin:user','admin:role','admin:audit','admin:config')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'ceo' AND p.code IN (
  'lead:view','lead:export',
  'customer:view','customer:export',
  'opportunity:view','opportunity:approve',
  'presales:view',
  'quotation:view','quotation:approve',
  'bidding:view',
  'contract:view','contract:approve',
  'order:view',
  'payment:view','payment:remind',
  'project:view','project:approve',
  'ticket:view',
  'report:view','report:export',
  'approval:process',
  'admin:audit')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'director' AND p.code IN (
  'lead:view','lead:edit','lead:assign','lead:export',
  'customer:view','customer:edit','customer:transfer','customer:export',
  'opportunity:view','opportunity:edit','opportunity:approve',
  'presales:view','presales:edit',
  'quotation:view','quotation:edit','quotation:approve',
  'bidding:view','bidding:submit',
  'contract:view','contract:edit','contract:approve',
  'payment:view','payment:remind',
  'report:view','report:export',
  'approval:process')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'sales' AND p.code IN (
  'lead:view','lead:edit',
  'customer:view','customer:edit',
  'opportunity:view','opportunity:edit',
  'quotation:view','quotation:edit',
  'contract:view','contract:edit',
  'payment:remind')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'pm' AND p.code IN (
  'customer:view',
  'contract:view',
  'project:view','project:edit',
  'task:view','task:edit',
  'ticket:view','ticket:assign',
  'report:view')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'finance' AND p.code IN (
  'quotation:view',
  'contract:view',
  'order:view','order:edit',
  'payment:view','payment:edit','payment:remind',
  'report:view','report:export')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'presales' AND p.code IN (
  'customer:view',
  'opportunity:view','opportunity:edit',
  'presales:view','presales:edit',
  'quotation:view','quotation:edit',
  'bidding:view')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'marketing' AND p.code IN (
  'lead:view','lead:edit','lead:assign','lead:export',
  'report:view')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'bidding' AND p.code IN (
  'bidding:view','bidding:edit','bidding:submit',
  'contract:view')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'legal' AND p.code IN (
  'customer:view',
  'bidding:view',
  'contract:view','contract:edit','contract:approve',
  'approval:process')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'ops' AND p.code IN (
  'ticket:view','ticket:edit','ticket:assign')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'csm' AND p.code IN (
  'customer:view','customer:edit',
  'opportunity:view',
  'payment:remind',
  'ticket:view','ticket:edit',
  'report:view')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'member' AND p.code IN (
  'project:view',
  'task:view','task:edit')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'customer' AND p.code IN (
  'project:view',
  'ticket:view')
ON CONFLICT DO NOTHING;

-- ============================================================
-- 12. 字段权限策略（6 字段 × 6 角色）
-- ============================================================
INSERT INTO field_policies (id, module, field_name, role_id, policy, mask_rule) VALUES
('fp-customer-phone-admin',    'customer', 'phone', 'role-admin',    'VISIBLE', 'phone'),
('fp-customer-phone-ceo',      'customer', 'phone', 'role-ceo',      'MASKED',  'phone'),
('fp-customer-phone-director', 'customer', 'phone', 'role-director', 'VISIBLE', 'phone'),
('fp-customer-phone-sales',    'customer', 'phone', 'role-sales',    'VISIBLE', 'phone'),
('fp-customer-phone-pm',       'customer', 'phone', 'role-pm',       'MASKED',  'phone'),
('fp-customer-phone-finance',  'customer', 'phone', 'role-finance',  'HIDDEN',  'phone'),
('fp-customer-email-admin',    'customer', 'email', 'role-admin',    'VISIBLE', 'email'),
('fp-customer-email-ceo',      'customer', 'email', 'role-ceo',      'MASKED',  'email'),
('fp-customer-email-director', 'customer', 'email', 'role-director', 'VISIBLE', 'email'),
('fp-customer-email-sales',    'customer', 'email', 'role-sales',    'VISIBLE', 'email'),
('fp-customer-email-pm',       'customer', 'email', 'role-pm',       'MASKED',  'email'),
('fp-customer-email-finance',  'customer', 'email', 'role-finance',  'HIDDEN',  'email'),
('fp-quotation-cost-admin',    'quotation', 'cost', 'role-admin',    'VISIBLE', 'amount'),
('fp-quotation-cost-ceo',      'quotation', 'cost', 'role-ceo',      'VISIBLE', 'amount'),
('fp-quotation-cost-director', 'quotation', 'cost', 'role-director', 'VISIBLE', 'amount'),
('fp-quotation-cost-sales',    'quotation', 'cost', 'role-sales',    'HIDDEN',  'amount'),
('fp-quotation-cost-pm',       'quotation', 'cost', 'role-pm',       'HIDDEN',  'amount'),
('fp-quotation-cost-finance',  'quotation', 'cost', 'role-finance',  'VISIBLE', 'amount'),
('fp-quotation-margin-admin',    'quotation', 'margin', 'role-admin',    'VISIBLE', 'amount'),
('fp-quotation-margin-ceo',      'quotation', 'margin', 'role-ceo',      'VISIBLE', 'amount'),
('fp-quotation-margin-director', 'quotation', 'margin', 'role-director', 'VISIBLE', 'amount'),
('fp-quotation-margin-sales',    'quotation', 'margin', 'role-sales',    'HIDDEN',  'amount'),
('fp-quotation-margin-pm',       'quotation', 'margin', 'role-pm',       'HIDDEN',  'amount'),
('fp-quotation-margin-finance',  'quotation', 'margin', 'role-finance',  'VISIBLE', 'amount'),
('fp-contract-penalty-terms-admin',    'contract', 'penalty_terms', 'role-admin',    'VISIBLE', 'text'),
('fp-contract-penalty-terms-ceo',      'contract', 'penalty_terms', 'role-ceo',      'VISIBLE', 'text'),
('fp-contract-penalty-terms-director', 'contract', 'penalty_terms', 'role-director', 'MASKED',  'text'),
('fp-contract-penalty-terms-sales',    'contract', 'penalty_terms', 'role-sales',    'HIDDEN',  'text'),
('fp-contract-penalty-terms-pm',       'contract', 'penalty_terms', 'role-pm',       'HIDDEN',  'text'),
('fp-contract-penalty-terms-finance',  'contract', 'penalty_terms', 'role-finance',  'HIDDEN',  'text'),
('fp-payment-bank-account-admin',    'payment', 'bank_account', 'role-admin',    'VISIBLE', 'bank_card'),
('fp-payment-bank-account-ceo',      'payment', 'bank_account', 'role-ceo',      'MASKED',  'bank_card'),
('fp-payment-bank-account-director', 'payment', 'bank_account', 'role-director', 'HIDDEN',  'bank_card'),
('fp-payment-bank-account-sales',    'payment', 'bank_account', 'role-sales',    'HIDDEN',  'bank_card'),
('fp-payment-bank-account-pm',       'payment', 'bank_account', 'role-pm',       'HIDDEN',  'bank_card'),
('fp-payment-bank-account-finance',  'payment', 'bank_account', 'role-finance',  'VISIBLE', 'bank_card')
ON CONFLICT ON CONSTRAINT uni_field_policies_target DO NOTHING;

-- ============================================================
-- 13. 客户演示数据
-- ============================================================
INSERT INTO customers (id, name, type, industry, region, owner, owner_id, level, website, phone, health_score, contacts, follow_ups, created_at) VALUES
('cust-001', '华为技术有限公司', 'enterprise', '通信/ICT', '深圳', '张伟', 'user-sales1', 'S', 'huawei.com', '0755-28780808', 92,
  '[{"id":"ct-1","name":"李明","title":"CTO","phone":"138-0000-1111","email":"liming@huawei.com"},{"id":"ct-2","name":"王芳","title":"采购总监","phone":"139-0000-2222","email":"wangfang@huawei.com"}]',
  '[{"id":"fu-1","date":"2024-12-20","type":"meeting","content":"讨论2025年数字化转型合作框架"},{"id":"fu-2","date":"2024-12-15","type":"call","content":"确认技术方案需求"}]',
  '2024-03-15'),
('cust-002', '招商银行', 'enterprise', '金融', '深圳', '张伟', 'user-sales1', 'S', 'cmbchina.com', '0755-83198888', 88,
  '[{"id":"ct-3","name":"陈刚","title":"IT总监","phone":"136-0000-3333","email":"chengang@cmbchina.com"}]',
  '[{"id":"fu-3","date":"2024-12-18","type":"demo","content":"演示风控系统模块"}]',
  '2024-04-20'),
('cust-003', '比亚迪股份有限公司', 'enterprise', '新能源汽车', '深圳', '李娜', 'user-sales2', 'A', 'byd.com', '0755-89888888', 78,
  '[{"id":"ct-4","name":"刘强","title":"数字化负责人","phone":"137-0000-4444","email":"liuqiang@byd.com"}]',
  '[{"id":"fu-4","date":"2024-12-22","type":"meeting","content":"初步需求调研"}]',
  '2024-06-10'),
('cust-004', '智慧城市科技集团', 'partner', '智慧城市', '北京', '王磊', 'user-pm', 'B', 'smartcity-tech.com', '', 65,
  '[{"id":"ct-5","name":"赵敏","title":"项目经理","phone":"135-0000-5555","email":"zhaomin@smartcity.com"}]',
  '[]',
  '2024-08-05')
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 14. 商机演示数据
-- ============================================================
INSERT INTO opportunities (id, name, customer_id, customer_name, amount, stage, probability, owner, owner_id, created_at) VALUES
('opp-001', '华为云平台升级项目',   'cust-001', '华为技术有限公司',     3500000, 'negotiation',  70, '张伟', 'user-sales1', '2024-10-01'),
('opp-002', '华为5G核心网优化',     'cust-001', '华为技术有限公司',     2800000, 'proposal',     50, '张伟', 'user-sales1', '2024-11-15'),
('opp-003', '招行风控系统升级',     'cust-002', '招商银行',             1800000, 'qualification', 30, '张伟', 'user-sales1', '2024-11-20'),
('opp-004', '比亚迪MES系统',        'cust-003', '比亚迪股份有限公司',   2200000, 'discovery',    20, '李娜', 'user-sales2', '2024-12-01'),
('opp-005', '招行移动银行优化',     'cust-002', '招商银行',              950000, 'closed_won',  100, '张伟', 'user-sales1', '2024-08-10'),
('opp-006', '智慧城市数据中台',     'cust-004', '智慧城市科技集团',    1500000, 'discovery',    15, '王磊', 'user-pm',     '2024-12-10'),
('opp-007', '比亚迪供应链管理',     'cust-003', '比亚迪股份有限公司',   1200000, 'closed_lost',   0, '李娜', 'user-sales2', '2024-09-01')
ON CONFLICT (id) DO NOTHING;

-- 商机来源渠道
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='opportunities' AND column_name='source_channel') THEN
        UPDATE opportunities SET source_channel = 'market'   WHERE id IN ('opp-001','opp-002');
        UPDATE opportunities SET source_channel = 'partner'  WHERE id IN ('opp-003','opp-005');
        UPDATE opportunities SET source_channel = 'sales'    WHERE id IN ('opp-004');
        UPDATE opportunities SET source_channel = 'customer' WHERE id IN ('opp-006','opp-007');
    END IF;
END $$;

-- ============================================================
-- 15. 合同演示数据
-- ============================================================
INSERT INTO contracts (id, code, name, customer_id, customer_name, amount, status, owner, owner_id, sign_date, start_date, end_date, created_at, milestones, documents) VALUES
('cont-001', 'CT-2024-001', '华为云服务年度合同',     'cust-001', '华为技术有限公司',   3200000, 'signed',    '张伟', 'user-sales1', '2024-11-01', '2024-11-01', '2025-10-31', '2024-10-15',
  '[{"id":"ms-1","name":"首付款 30%","amount":960000,"date":"2024-11-15","status":"done"},{"id":"ms-2","name":"验收款 50%","amount":1600000,"date":"2025-03-01","status":"pending"},{"id":"ms-3","name":"尾款 20%","amount":640000,"date":"2025-10-31","status":"upcoming"}]',
  '[{"id":"doc-1","name":"华为云服务合同.pdf","size":"2.3MB"},{"id":"doc-2","name":"技术附件.docx","size":"856KB"}]'),
('cont-002', 'CT-2024-002', '招行移动银行优化项目',   'cust-002', '招商银行',            950000, 'completed', '张伟', 'user-sales1', '2024-09-15', '2024-10-01', '2024-12-31', '2024-09-01',
  '[{"id":"ms-4","name":"首付款 50%","amount":475000,"date":"2024-10-01","status":"done"},{"id":"ms-5","name":"验收款 50%","amount":475000,"date":"2024-12-31","status":"done"}]',
  '[{"id":"doc-3","name":"招行项目合同.pdf","size":"1.8MB"}]'),
('cont-003', 'CT-2025-001', '比亚迪数字化转型咨询',   'cust-003', '比亚迪股份有限公司',  580000, 'pending',   '李娜', 'user-sales2', NULL,         '2025-02-01', '2025-07-31', '2025-01-10',
  '[{"id":"ms-6","name":"首付款 40%","amount":232000,"date":"2025-02-01","status":"upcoming"},{"id":"ms-7","name":"中期款 30%","amount":174000,"date":"2025-04-15","status":"upcoming"},{"id":"ms-8","name":"尾款 30%","amount":174000,"date":"2025-07-31","status":"upcoming"}]',
  '[]')
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 16. 待办 / 动态 / 审批
-- ============================================================
INSERT INTO todos (id, user_id, text, due, overdue, done) VALUES
('todo-1', 'user-sales1', '准备华为云平台项目投标材料',   '今天',     FALSE, FALSE),
('todo-2', 'user-sales1', '跟进招行风控系统需求确认',     '明天',     FALSE, FALSE),
('todo-3', 'user-sales2', '比亚迪MES方案评审',           '12月25日', FALSE, FALSE),
('todo-4', 'user-sales1', '提交Q4销售报告',              '12月20日', TRUE,  FALSE),
('todo-5', 'user-sales1', '客户回访-华为李明',           '12月28日', FALSE, TRUE),
('todo-6', 'user-pm',     '智慧城市项目立项申请',         '1月5日',   FALSE, FALSE)
ON CONFLICT (id) DO NOTHING;

INSERT INTO activities (id, user_id, type, icon, text, time) VALUES
('act-1', 'user-pm',     'create',  '+', '新建商机「智慧城市数据中台」',             '2小时前'),
('act-2', 'user-sales1', 'update',  '↻', '更新「华为云平台升级」阶段至谈判中',        '3小时前'),
('act-3', 'user-sales2', 'approve', '✓', '合同 CT-2025-001 提交审批',               '5小时前'),
('act-4', 'user-sales2', 'alert',   '!', '商机「比亚迪MES」7天未跟进',              '1天前'),
('act-5', 'user-pm',     'create',  '+', '新客户「智慧城市科技集团」录入',           '2天前')
ON CONFLICT (id) DO NOTHING;

INSERT INTO approvals (id, title, "desc", status, type, resource_id, resource_type, applicant_id, applicant_name, created_at, updated_at) VALUES
('appr-1', '比亚迪数字化转型咨询合同', '金额 ¥580,000 · 客户: 比亚迪 · 待审批', 'pending', 'contract_sign', 'cont-003', 'contract', 'user-sales2', '李娜', NOW() - INTERVAL '5 hours', NOW() - INTERVAL '5 hours'),
('appr-2', '华为云平台折扣申请',       '申请15%折扣 · 年度框架客户',            'pending', 'discount',      'cust-001', 'customer', 'user-sales1', '张伟', NOW() - INTERVAL '24 hours', NOW() - INTERVAL '24 hours')
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 17. 审批流程定义
-- ============================================================
INSERT INTO approval_flows (id, name, code, resource_type, description, nodes, is_active, priority, condition, created_by, created_at, updated_at) VALUES
('flow-contract-sign', '合同签署审批流程', 'contract_sign', 'contract',
 '所有合同签署必经流程；金额≥100万追加总经理审批',
 '[{"key":"node_director","name":"销售总监审批","approverType":"user","approverIds":["user-director"],"mode":"all","allowDelegate":true,"allowAddSign":false,"sort":1},{"key":"node_gm","name":"总经理审批","approverType":"user","approverIds":["user-admin"],"mode":"all","allowDelegate":true,"allowAddSign":false,"condition":"amount >= 1000000","sort":2}]',
 TRUE, 10, '', 'user-admin', '2026-08-01T09:00:00+08:00', '2026-08-01T09:00:00+08:00'),
('flow-discount', '折扣审批流程', 'discount', 'customer',
 '折扣申请由销售总监审批；折扣率>=30%追加总经理审批',
 '[{"key":"node_director","name":"销售总监审批","approverType":"user","approverIds":["user-director"],"mode":"all","allowDelegate":true,"allowAddSign":false,"sort":1},{"key":"node_gm","name":"总经理审批","approverType":"user","approverIds":["user-admin"],"mode":"all","allowDelegate":true,"allowAddSign":false,"condition":"discount >= 0.3","sort":2}]',
 TRUE, 10, '', 'user-admin', '2026-08-01T09:00:00+08:00', '2026-08-01T09:00:00+08:00'),
('flow-order-confirm', '订单审批流程', 'order_confirm', 'order',
 '订单创建/变更审批；金额≥50万追加总经理审批',
 '[{"key":"node_director","name":"销售总监审批","approverType":"user","approverIds":["user-director"],"mode":"all","allowDelegate":true,"allowAddSign":false,"sort":1},{"key":"node_gm","name":"总经理审批","approverType":"user","approverIds":["user-admin"],"mode":"all","allowDelegate":true,"allowAddSign":false,"condition":"amount >= 500000","sort":2}]',
 TRUE, 10, '', 'user-admin', NOW(), NOW()),
('flow-invoice-issue', '开票审批流程', 'invoice_issue', 'invoice',
 '开票申请审批；金额≥50万追加总经理审批',
 '[{"key":"node_director","name":"销售总监审批","approverType":"user","approverIds":["user-director"],"mode":"all","allowDelegate":true,"allowAddSign":false,"sort":1},{"key":"node_gm","name":"总经理审批","approverType":"user","approverIds":["user-admin"],"mode":"all","allowDelegate":true,"allowAddSign":false,"condition":"amount >= 500000","sort":2}]',
 TRUE, 10, '', 'user-admin', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- 审批委托
INSERT INTO approval_delegates (id, delegator_id, delegator_name, delegate_to_id, delegate_to_name, start_time, end_time, scope, flow_code, reason, is_active, created_at, updated_at) VALUES
('del-demo-1', 'user-sales2', '李娜', 'user-director', '王总',
 '2026-01-01T00:00:00+08:00', '2027-12-31T23:59:59+08:00', 'flow_code', 'discount',
 '休假期间折扣审批委托', TRUE, '2026-01-01T00:00:00+08:00', '2026-01-01T00:00:00+08:00')
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 18. 营销自动化配置 + 评分规则
-- ============================================================
INSERT INTO ma_config (id, claim_daily_limit, reclaim_days, reclaim_enabled,
                       decay_days, decay_percent, decay_enabled,
                       graduate_score, mql_score, hot_score, warm_score, updated_at)
VALUES ('ma-config', 5, 7, TRUE, 30, 20, TRUE, 80, 60, 80, 50, '2026-08-03')
ON CONFLICT (id) DO NOTHING;

INSERT INTO lead_score_rules (id, kind, name, field, op, value, score, is_active, sort, created_at) VALUES
('lsr-attr-industry',  'attribute', '行业信息完整',   'industry',  'not_empty', '', 5,  TRUE, 1, '2026-08-03'),
('lsr-attr-scale',     'attribute', '规模信息完整',   'scale',     'not_empty', '', 5,  TRUE, 2, '2026-08-03'),
('lsr-attr-region',    'attribute', '地域信息完整',   'region',    'not_empty', '', 5,  TRUE, 3, '2026-08-03'),
('lsr-attr-demand',    'attribute', '有需求描述',     'demand',    'not_empty', '', 10, TRUE, 4, '2026-08-03'),
('lsr-attr-validated', 'attribute', '已通过有效性验证', 'validated', 'eq',       'true', 10, TRUE, 5, '2026-08-03'),
('lsr-beh-page-view',    'behavior', '浏览官网页面', 'page_view',    '', '', 5,  TRUE, 11, '2026-08-03'),
('lsr-beh-email-open',   'behavior', '打开邮件',     'email_open',   '', '', 5,  TRUE, 12, '2026-08-03'),
('lsr-beh-email-click',  'behavior', '点击邮件链接', 'email_click',  '', '', 10, TRUE, 13, '2026-08-03'),
('lsr-beh-download',     'behavior', '下载资料',     'download',     '', '', 10, TRUE, 14, '2026-08-03'),
('lsr-beh-event-attend', 'behavior', '参加活动',     'event_attend', '', '', 15, TRUE, 15, '2026-08-03'),
('lsr-beh-pricing-view', 'behavior', '浏览定价页',   'pricing_view', '', '', 15, TRUE, 16, '2026-08-03'),
('lsr-beh-inquiry',      'behavior', '主动咨询',     'inquiry',      '', '', 20, TRUE, 17, '2026-08-03')
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 19. 销售目标与业绩
-- ============================================================
INSERT INTO sales_targets (id, user_id, period_type, period, revenue_target, order_target, new_customer_target, renewal_target, status, created_by) VALUES
('st-001', 'user-sales1', 'quarter', '2026-Q3', 5000000, 6000000, 3, 1000000, 'active', 'user-admin'),
('st-002', 'user-sales2', 'quarter', '2026-Q3', 3000000, 3500000, 2, 500000,  'active', 'user-admin'),
('st-003', 'user-sales1', 'year',    '2026',   20000000, 24000000, 12, 4000000, 'active', 'user-admin')
ON CONFLICT (id) DO NOTHING;

INSERT INTO sales_performances (id, user_id, target_id, period_type, period, revenue_actual, order_actual, new_customers, won_deals_count, win_rate, notes) VALUES
('sp-001', 'user-sales1', 'st-001', 'quarter', '2026-Q3', 2850000, 3500000, 1, 3, 60.0, '华为云平台项目已签约'),
('sp-002', 'user-sales2', 'st-002', 'quarter', '2026-Q3', 1160000, 1200000, 1, 1, 33.3, '比亚迪MES推进中')
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 20. 线索演示数据
-- ============================================================
INSERT INTO leads (id, company_name, contact_name, phone, source_primary, source_secondary, industry, region, status, score, grade, owner, owner_id, created_at) VALUES
('lead-001', '美的集团',       '王建国', '139-1001-0001', 'market',  'exhibition', '智能制造',   '佛山', 'converted', 85, 'hot',  '张伟', 'user-sales1', NOW() - INTERVAL '90 days'),
('lead-002', '格力电器',       '刘敏',   '139-1001-0002', 'market',  'ad',         '智能制造',   '珠海', 'following', 70, 'warm', '张伟', 'user-sales1', NOW() - INTERVAL '60 days'),
('lead-003', '平安科技',       '陈志远', '139-1001-0003', 'partner', 'referral',   '金融',       '深圳', 'converted', 90, 'hot',  '李娜', 'user-sales2', NOW() - INTERVAL '80 days'),
('lead-004', '微众银行',       '赵倩',   '139-1001-0004', 'partner', 'referral',   '金融',       '深圳', 'following', 65, 'warm', '李娜', 'user-sales2', NOW() - INTERVAL '45 days'),
('lead-005', '大疆创新',       '孙浩',   '139-1001-0005', 'sales',   'outbound',   '高科技',     '深圳', 'converted', 80, 'hot',  '张伟', 'user-sales1', NOW() - INTERVAL '70 days'),
('lead-006', '顺丰科技',       '周婷',   '139-1001-0006', 'sales',   'outbound',   '物流',       '深圳', 'new',       40, 'cold', '',    NULL,            NOW() - INTERVAL '10 days'),
('lead-007', '万科集团',       '吴刚',   '139-1001-0007', 'customer','referral',   '地产',       '深圳', 'following', 75, 'warm', '李娜', 'user-sales2', NOW() - INTERVAL '30 days'),
('lead-008', '比亚迪电子',     '郑丽',   '139-1001-0008', 'customer','referral',   '新能源汽车', '深圳', 'converted', 88, 'hot',  '李娜', 'user-sales2', NOW() - INTERVAL '55 days'),
('lead-009', 'TCL科技',        '冯军',   '139-1001-0009', 'market',  'exhibition', '消费电子',   '惠州', 'closed',    20, 'cold', '张伟', 'user-sales1', NOW() - INTERVAL '40 days'),
('lead-010', '中兴通讯',       '褚燕',   '139-1001-0010', 'market',  'ad',         '通信/ICT',   '深圳', 'new',       55, 'warm', '',    NULL,            NOW() - INTERVAL '5 days')
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 21. 售前任务与工时
-- ============================================================
INSERT INTO presales_tasks (id, opportunity_id, task_type, title, priority, assignee_id, assignee_name, status, due_date, created_at) VALUES
('pt-001', 'opp-001', 'solution', '华为云平台技术方案设计',   'high',   'user-presales', '赵敏', 'completed', '2024-11-01', '2024-10-10'),
('pt-002', 'opp-001', 'demo',     '华为云平台产品演示',       'high',   'user-presales', '赵敏', 'completed', '2024-11-10', '2024-10-15'),
('pt-003', 'opp-002', 'poc',      '5G核心网POC验证',          'high',   'user-presales', '赵敏', 'in_progress','2025-01-15', '2024-12-01'),
('pt-004', 'opp-003', 'tech',     '招行风控系统技术交流',     'normal', 'user-presales', '赵敏', 'completed', '2024-12-10', '2024-11-25'),
('pt-005', 'opp-004', 'solution', '比亚迪MES整体方案',        'high',   'user-presales', '赵敏', 'in_progress','2025-01-20', '2024-12-10'),
('pt-006', 'opp-004', 'bid',      '比亚迪MES投标支持',        'normal', 'user-presales', '赵敏', 'pending',   '2025-02-01', '2024-12-15')
ON CONFLICT (id) DO NOTHING;

INSERT INTO presales_work_hours (id, opportunity_id, user_id, user_name, work_type, hours, description, work_date, status) VALUES
('pwh-001', 'opp-001', 'user-presales', '赵敏', 'solution', 16.0, '方案编写',     '2024-10-20', 'approved'),
('pwh-002', 'opp-001', 'user-presales', '赵敏', 'demo',      8.0, '演示准备与执行', '2024-11-08', 'approved'),
('pwh-003', 'opp-002', 'user-presales', '赵敏', 'poc',      24.0, 'POC环境搭建',  '2024-12-15', 'approved'),
('pwh-004', 'opp-003', 'user-presales', '赵敏', 'tech',      6.0, '技术交流',     '2024-12-05', 'approved'),
('pwh-005', 'opp-004', 'user-presales', '赵敏', 'solution', 20.0, '方案编写',     '2024-12-20', 'draft')
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 22. 消息渠道（默认 log 模拟网关）
-- ============================================================
INSERT INTO message_channels (id, channel, provider, enabled, config, remark, created_at, updated_at) VALUES
('msgch-sms',    'sms',    'log', TRUE, '{}', '短信网关（默认 log 模拟，可切换 aliyun_sms）', '2026-08-06T00:00:00+08:00', '2026-08-06T00:00:00+08:00'),
('msgch-email',  'email',  'log', TRUE, '{}', '邮件网关（默认 log 模拟，可切换 smtp）', '2026-08-06T00:00:00+08:00', '2026-08-06T00:00:00+08:00'),
('msgch-wechat', 'wechat', 'log', TRUE, '{}', '微信网关（默认 log 模拟，可切换 wecom）', '2026-08-06T00:00:00+08:00', '2026-08-06T00:00:00+08:00')
ON CONFLICT (channel) DO NOTHING;

-- ============================================================
-- 23. 自动化规则（客户域 6 条）
-- ============================================================
INSERT INTO automation_rules (id, name, description, trigger_type, condition, action, is_active, priority, created_by, created_at) VALUES
('auto-rule-key-amount',   '大额商机标重点',     '商机金额≥100万且未标重点 → 自动标为重点商机并通知负责人', 'opportunity_key_amount',
 '{"min_amount": 1000000}'::jsonb, '{"set_level": "key", "notify_owner": true}'::jsonb, TRUE, 10, 'system', now()::text),
('auto-rule-bant-downgrade','BANT低分降级',      'BANT评分<12 → 商机阶段降回培育/降级处理', 'opportunity_bant_low',
 '{"max_score": 12}'::jsonb, '{"downgrade": true, "notify_owner": true}'::jsonb, TRUE, 20, 'system', now()::text),
('auto-rule-no-follow',    '未跟进提醒',         '客户/商机 7 天未跟进提醒负责人，14 天升级提醒管理者', 'no_follow_remind',
 '{"warn_days": 7, "escalate_days": 14}'::jsonb, '{"notify_owner": true, "escalate_to_manager": true}'::jsonb, TRUE, 30, 'system', now()::text),
('auto-rule-care',         '重点客户关怀提醒',   '战略/重点客户超 30 天无拜访或关怀 → 提醒负责人安排', 'care_remind',
 '{"max_gap_days": 30, "tiers": ["strategic", "key"]}'::jsonb, '{"notify_owner": true}'::jsonb, TRUE, 40, 'system', now()::text),
('auto-rule-owner-change', '负责人变更审批',     '客户负责人变更 → 生成审批待办，避免私放客户', 'owner_change_approval',
 '{}'::jsonb, '{"create_approval": true}'::jsonb, TRUE, 50, 'system', now()::text),
('auto-rule-resign',       '离职客户转移',       '用户离职 → 其名下客户自动转移给上级或指定接管人', 'resign_transfer',
 '{}'::jsonb, '{"transfer_to_manager": true}'::jsonb, TRUE, 60, 'system', now()::text)
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 24. 行业分类树
-- ============================================================
INSERT INTO industry_tree (id, name, parent_id, level, code, sort, created_at) VALUES
('ind-mfg',        '制造业',   NULL,           1, 'MFG',  1, now()::text),
('ind-fin',        '金融',     NULL,           1, 'FIN',  2, now()::text),
('ind-med',        '医疗健康', NULL,           1, 'MED',  3, now()::text),
('ind-edu',        '教育',     NULL,           1, 'EDU',  4, now()::text),
('ind-retail',     '零售消费', NULL,           1, 'RTL',  5, now()::text),
('ind-internet',   '互联网',   NULL,           1, 'NET',  6, now()::text),
('ind-energy',     '能源',     NULL,           1, 'ENG',  7, now()::text),
('ind-gov',        '政府公共', NULL,           1, 'GOV',  8, now()::text),
('ind-logistics',  '物流运输', NULL,           1, 'LOG',  9, now()::text),
('ind-realestate', '房地产',   NULL,           1, 'RES', 10, now()::text),
('ind-mfg-auto',   '汽车整车',   'ind-mfg',      2, 'MFG-AUTO', 1, now()::text),
('ind-mfg-elec',   '电子制造',   'ind-mfg',      2, 'MFG-ELEC', 2, now()::text),
('ind-mfg-equip',  '装备制造',   'ind-mfg',      2, 'MFG-EQPT', 3, now()::text),
('ind-fin-bank',   '银行',       'ind-fin',      2, 'FIN-BANK', 1, now()::text),
('ind-fin-ins',    '保险',       'ind-fin',      2, 'FIN-INS',  2, now()::text),
('ind-net-saas',   '企业服务SaaS','ind-internet', 2, 'NET-SAAS', 1, now()::text),
('ind-net-ec',     '电商',       'ind-internet', 2, 'NET-EC',   2, now()::text)
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 25. 标签实体
-- ============================================================
INSERT INTO tags (id, name, color, category, description, created_by, created_at) VALUES
('tag-strategic', '战略客户', '#ef4444', 'customer', '公司级战略合作目标', 'system', now()::text),
('tag-high-potential', '高潜力', '#f59e0b', 'customer', '增长潜力大，值得重点投入', 'system', now()::text),
('tag-churn-risk', '流失风险', '#8b5cf6', 'customer', '存在流失风险需重点挽留', 'system', now()::text),
('tag-key-decision', '关键决策链', '#10b981', 'customer', '已覆盖高层决策人', 'system', now()::text),
('tag-fast-response', '快速响应', '#3b82f6', 'customer', '响应敏捷型客户', 'system', now()::text)
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- 26. 资质证件（投标资质样例）
-- ============================================================
INSERT INTO qualifications (id, name, category, cert_no, issuer, issue_date, expire_date, owner_name, status, created_at, updated_at)
SELECT 'qual-seed-001', '营业执照（三证合一）', 'license', '91110000MA00SEED01', '市场监督管理局', '2020-01-15', '2040-01-14', '管理员', 'valid', to_char(now(),'YYYY-MM-DD"T"HH24:MI:SS"Z"'), to_char(now(),'YYYY-MM-DD"T"HH24:MI:SS"Z"')
WHERE NOT EXISTS (SELECT 1 FROM qualifications);
INSERT INTO qualifications (id, name, category, cert_no, issuer, issue_date, expire_date, owner_name, status, created_at, updated_at)
SELECT 'qual-seed-002', 'ISO9001 质量管理体系认证', 'iso', 'ISO9001-SEED-002', '认证中心', '2024-03-01', '2026-09-15', '管理员', 'valid', to_char(now(),'YYYY-MM-DD"T"HH24:MI:SS"Z"'), to_char(now(),'YYYY-MM-DD"T"HH24:MI:SS"Z"')
WHERE NOT EXISTS (SELECT 1 FROM qualifications WHERE id = 'qual-seed-002');
INSERT INTO qualifications (id, name, category, cert_no, issuer, issue_date, expire_date, owner_name, status, created_at, updated_at)
SELECT 'qual-seed-003', '信息系统建设和服务能力等级证书（CS）', 'qualification', 'CS3-SEED-003', '行业协会', '2023-06-01', '2026-08-25', '管理员', 'valid', to_char(now(),'YYYY-MM-DD"T"HH24:MI:SS"Z"'), to_char(now(),'YYYY-MM-DD"T"HH24:MI:SS"Z"')
WHERE NOT EXISTS (SELECT 1 FROM qualifications WHERE id = 'qual-seed-003');

-- ============================================================
-- Done
-- ============================================================

COMMIT;
