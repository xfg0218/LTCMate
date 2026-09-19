-- ═══════════════════════════════════════════════════════════
-- 25_review_fixes_p2p3.sql — 模块设计审查报告 P2/P3 修复（DDL 部分）
-- 日期: 2026-08-28（原 sql/18_review_fixes_p2p3.sql，2026-09-04 并入 schema/）
-- 内容:
--   1) leads.claimes_count → claims_count 拼写修正（P3 字段拼写错误入表，
--      并衍生 ClaimLead 写错列名、前端 claimedCount 断链两处断链）
--   2) quotations.customer_id 索引（P2：3.9 缺索引）
--   3) contract_payment_plans.milestone_id：里程碑-付款关联（P2：3.6 里程碑
--      完成与付款计划无强关联，验收开票只认 payment_type=acceptance 字符串）
--   4) customer_contacts / customer_follow_ups 关系表（P2：3.8 contacts/follow_ups
--      嵌入 JSONB 放弃关系建模，无法 JOIN/索引/引用完整性）+ 存量 JSONB 迁移
-- 幂等：全部可重复执行（DO 块守卫 / IF NOT EXISTS / ON CONFLICT DO NOTHING）。
-- 说明：customers.contacts / follow_ups 旧 JSONB 列保留不删，代码切换读写源后
--      由后续版本另行清理，避免回滚困难。
-- ═══════════════════════════════════════════════════════════

-- ── 1. leads.claimes_count → claims_count ─────────────────────
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM information_schema.columns
             WHERE table_schema = 'public' AND table_name = 'leads' AND column_name = 'claimes_count') THEN
    ALTER TABLE leads RENAME COLUMN claimes_count TO claims_count;
  END IF;
END $$;
COMMENT ON COLUMN leads.claims_count IS '领取次数（原拼写 claimes_count 已修正）';

-- ── 2. quotations.customer_id 索引 ────────────────────────────
CREATE INDEX IF NOT EXISTS idx_quotations_customer_id ON quotations(customer_id);

-- ── 3. 付款计划/验收关联里程碑 ────────────────────────────────
ALTER TABLE contract_payment_plans ADD COLUMN IF NOT EXISTS milestone_id VARCHAR(64);
COMMENT ON COLUMN contract_payment_plans.milestone_id IS '关联项目里程碑 ID（验收开票优先按里程碑匹配期次）';
CREATE INDEX IF NOT EXISTS idx_payment_plans_milestone_id ON contract_payment_plans(milestone_id);
ALTER TABLE project_acceptances ADD COLUMN IF NOT EXISTS milestone_id VARCHAR(64);
COMMENT ON COLUMN project_acceptances.milestone_id IS '关联项目里程碑 ID（验收开票按里程碑匹配付款期次）';
CREATE INDEX IF NOT EXISTS idx_acceptances_milestone_id ON project_acceptances(milestone_id);

-- ── 4. 客户联系人/跟进 关系表 ─────────────────────────────────
CREATE TABLE IF NOT EXISTS customer_contacts (
    id               VARCHAR(64) PRIMARY KEY,
    customer_id      VARCHAR(64) NOT NULL,
    name             VARCHAR(128) NOT NULL DEFAULT '',
    title            VARCHAR(128) DEFAULT '',
    department       VARCHAR(128) DEFAULT '',
    phone            VARCHAR(64)  DEFAULT '',
    email            VARCHAR(256) DEFAULT '',
    wechat           VARCHAR(128) DEFAULT '',
    birthday         VARCHAR(32)  DEFAULT '',
    role             VARCHAR(32)  DEFAULT '',
    roles_json       JSONB DEFAULT '[]',
    stance           VARCHAR(16)  DEFAULT '',
    relation_depth   VARCHAR(16)  DEFAULT '',
    is_primary       BOOLEAN DEFAULT FALSE,
    reports_to       VARCHAR(128) DEFAULT '',
    successor        VARCHAR(128) DEFAULT '',
    is_key_contact   BOOLEAN DEFAULT FALSE,
    preferences      TEXT DEFAULT '',
    interactions_json JSONB DEFAULT '[]',
    notes            TEXT DEFAULT '',
    status           VARCHAR(16) DEFAULT 'active',
    created_at       VARCHAR(32) DEFAULT ''
);
COMMENT ON TABLE customer_contacts IS '客户联系人（关系化，替代 customers.contacts JSONB 内嵌）';
CREATE INDEX IF NOT EXISTS idx_customer_contacts_customer_id ON customer_contacts(customer_id);

CREATE TABLE IF NOT EXISTS customer_follow_ups (
    id          VARCHAR(64) PRIMARY KEY,
    customer_id VARCHAR(64) NOT NULL,
    date        VARCHAR(32) DEFAULT '',
    type        VARCHAR(32) DEFAULT '',
    content     TEXT DEFAULT '',
    created_at  TIMESTAMPTZ DEFAULT now()
);
COMMENT ON TABLE customer_follow_ups IS '客户跟进记录（关系化，替代 customers.follow_ups JSONB 内嵌）';
CREATE INDEX IF NOT EXISTS idx_customer_follow_ups_customer_id ON customer_follow_ups(customer_id);

-- ── 5. 存量 JSONB 数据迁移（确定性 ID，可重复执行） ────────────
INSERT INTO customer_contacts (id, customer_id, name, title, department, phone, email, wechat,
                               birthday, role, roles_json, stance, relation_depth, is_primary,
                               reports_to, successor, is_key_contact, preferences, interactions_json,
                               notes, status, created_at)
SELECT 'cc-' || c.id || '-' || arr.idx::text,
       c.id,
       COALESCE(arr.item->>'name', ''),
       COALESCE(arr.item->>'title', ''),
       COALESCE(arr.item->>'department', ''),
       COALESCE(arr.item->>'phone', ''),
       COALESCE(arr.item->>'email', ''),
       COALESCE(arr.item->>'wechat', ''),
       COALESCE(arr.item->>'birthday', ''),
       COALESCE(arr.item->>'role', ''),
       COALESCE(arr.item->'roles', '[]'::jsonb),
       COALESCE(arr.item->>'stance', ''),
       COALESCE(arr.item->>'relationDepth', ''),
       COALESCE((arr.item->>'isPrimary')::boolean, FALSE),
       COALESCE(arr.item->>'reportsTo', ''),
       COALESCE(arr.item->>'successor', ''),
       COALESCE((arr.item->>'isKeyContact')::boolean, FALSE),
       COALESCE(arr.item->>'preferences', ''),
       COALESCE(arr.item->'interactions', '[]'::jsonb),
       COALESCE(arr.item->>'notes', ''),
       COALESCE(arr.item->>'status', 'active'),
       COALESCE(arr.item->>'createdAt', to_char(now(), 'YYYY-MM-DD"T"HH24:MI:SS"Z"'))
FROM (SELECT id, contacts FROM customers
      WHERE contacts IS NOT NULL AND jsonb_typeof(contacts) = 'array') c,
     jsonb_array_elements(c.contacts) WITH ORDINALITY AS arr(item, idx)
ON CONFLICT (id) DO NOTHING;

INSERT INTO customer_follow_ups (id, customer_id, date, type, content)
SELECT 'cf-' || c.id || '-' || arr.idx::text,
       c.id,
       COALESCE(arr.item->>'date', ''),
       COALESCE(arr.item->>'type', ''),
       COALESCE(arr.item->>'content', '')
FROM (SELECT id, follow_ups FROM customers
      WHERE follow_ups IS NOT NULL AND jsonb_typeof(follow_ups) = 'array') c,
     jsonb_array_elements(c.follow_ups) WITH ORDINALITY AS arr(item, idx)
ON CONFLICT (id) DO NOTHING;
