-- ═══════════════════════════════════════════════════════════
-- 17_review_fixes.sql — 模块设计审查报告修复（P1 数据库部分）
-- 日期: 2026-08-28
-- 内容:
--   1) owner_id 索引补齐：报告指出 19 张含 owner_id 的表仅 6 个索引，
--      "我的负责数据"这一 CRM 最高频查询（数据范围 SELF/DEPT 过滤）缺索引。
--      以下 16 张表经 information_schema 实测含 owner_id 且无任何覆盖索引。
--   2) 财务种子用户补齐：审批流 flow-project-closure（PM→总监→财务）与
--      flow-expense-claim（PM→财务）含财务节点；审查修复后审批流解析不到
--      审批人将显式失败（禁止静默降级），故必须保证财务角色有可用账号。
--      CEO 账号共享库已存在（user-1785836395408184000），无需补。
--   3) approvals 表补列：model.Approval 的 TimeoutNotified/TimeoutStage
--      （A6-03 审批超时分级提醒）在共享库缺列，导致审批创建/查询报 42703。
-- 幂等：全部 IF NOT EXISTS / WHERE NOT EXISTS，可重复执行。
-- ═══════════════════════════════════════════════════════════

-- ── 0. 共享库 DDL 漂移补列（模型已有字段，实测 information_schema 缺列）────
-- approvals：A6-03 审批超时分级提醒
ALTER TABLE approvals ADD COLUMN IF NOT EXISTS timeout_notified BOOLEAN DEFAULT FALSE;
ALTER TABLE approvals ADD COLUMN IF NOT EXISTS timeout_stage VARCHAR(8) DEFAULT '';
-- contracts：Sprint3 电子签（esign_flow_id/esign_status 已在库，过期时间与签署链接缺列）
-- 及纸质签署回收提醒阶段（crm_scheduler 回收提醒幂等标记）
ALTER TABLE contracts ADD COLUMN IF NOT EXISTS e_sign_expire_at VARCHAR(32);
ALTER TABLE contracts ADD COLUMN IF NOT EXISTS e_sign_url VARCHAR(512);
ALTER TABLE contracts ADD COLUMN IF NOT EXISTS sent_back_remind_stage VARCHAR(8);
-- contract_payment_plans：增量3 AR 逾期提醒档位
ALTER TABLE contract_payment_plans ADD COLUMN IF NOT EXISTS overdue_remind_stage VARCHAR(8);
-- payment_records：回款凭证附件（jsonb 数组）
ALTER TABLE payment_records ADD COLUMN IF NOT EXISTS evidence_urls JSONB DEFAULT '[]';
-- orders：物流承运/运单号/关闭信息（模型已有字段，共享库缺列导致自动建单 42703）
ALTER TABLE orders ADD COLUMN IF NOT EXISTS shipping_carrier VARCHAR(128);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS tracking_number VARCHAR(128);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS close_reason TEXT;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS closed_at VARCHAR(32);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS closed_by VARCHAR(64);

-- support_tickets：响应 SLA 预警阶段（增量5 模型字段，共享库缺列导致建单 rows:0）
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS response_warn_stage VARCHAR(8);

-- health_score_configs：客户健康度权重配置（模型已有，共享库缺表导致 42P01）
CREATE TABLE IF NOT EXISTS health_score_configs (
    id                    VARCHAR(64) PRIMARY KEY,
    completeness_weight   INTEGER DEFAULT 20,
    follow_up_weight      INTEGER DEFAULT 30,
    activity_weight       INTEGER DEFAULT 30,
    opportunity_weight    INTEGER DEFAULT 20,
    follow_up_thresholds  VARCHAR(128) DEFAULT '7,14,30,60',
    activity_thresholds   VARCHAR(128) DEFAULT '10,5,2',
    updated_at            VARCHAR(32)
);
COMMENT ON TABLE health_score_configs IS '客户健康度评分权重配置';

-- ── 1. owner_id 索引补齐（高频数据范围过滤列）──────────────
CREATE INDEX IF NOT EXISTS idx_bid_projects_owner_id              ON bid_projects(owner_id);
CREATE INDEX IF NOT EXISTS idx_campaigns_owner_id                 ON campaigns(owner_id);
CREATE INDEX IF NOT EXISTS idx_cross_sell_opportunities_owner_id ON cross_sell_opportunities(owner_id);
CREATE INDEX IF NOT EXISTS idx_customer_expansion_records_owner_id ON customer_expansion_records(owner_id);
CREATE INDEX IF NOT EXISTS idx_orders_owner_id                    ON orders(owner_id);
CREATE INDEX IF NOT EXISTS idx_outbound_tasks_owner_id            ON outbound_tasks(owner_id);
CREATE INDEX IF NOT EXISTS idx_poc_projects_owner_id              ON poc_projects(owner_id);
CREATE INDEX IF NOT EXISTS idx_project_risks_owner_id             ON project_risks(owner_id);
CREATE INDEX IF NOT EXISTS idx_qualifications_owner_id            ON qualifications(owner_id);
CREATE INDEX IF NOT EXISTS idx_quotations_owner_id                ON quotations(owner_id);
CREATE INDEX IF NOT EXISTS idx_renewal_opportunities_owner_id     ON renewal_opportunities(owner_id);
CREATE INDEX IF NOT EXISTS idx_retention_plans_owner_id           ON retention_plans(owner_id);
CREATE INDEX IF NOT EXISTS idx_service_improvement_plans_owner_id ON service_improvement_plans(owner_id);
CREATE INDEX IF NOT EXISTS idx_solutions_owner_id                 ON solutions(owner_id);
CREATE INDEX IF NOT EXISTS idx_upsell_opportunities_owner_id      ON upsell_opportunities(owner_id);
CREATE INDEX IF NOT EXISTS idx_winback_plans_owner_id             ON winback_plans(owner_id);

-- ── 2. 财务种子用户（密码 123456 的 bcrypt(cost12) 哈希，首登强制改密）──
INSERT INTO users (id, username, password, name, email, phone, role_id, role_name,
                   status, is_admin, must_change_password, created_at, updated_at)
SELECT 'user-finance', 'finance',
       '$2a$12$Q4l26uH1W2J4v5PCwHu6yu08czq8Hw2SJosKdz81wGpaLtdg1E5gC',
       '财务赵经理', 'financez@ltc.com', '138-0005-0001',
       'role-finance', '财务',
       1, FALSE, TRUE, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM users WHERE id = 'user-finance' OR username = 'finance');

INSERT INTO user_roles (user_id, role_id, is_primary, granted_by, granted_at)
SELECT 'user-finance', 'role-finance', TRUE, 'system', now()
WHERE EXISTS (SELECT 1 FROM users WHERE id = 'user-finance')
  AND NOT EXISTS (SELECT 1 FROM user_roles WHERE user_id = 'user-finance' AND role_id = 'role-finance');
