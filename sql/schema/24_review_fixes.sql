-- ═══════════════════════════════════════════════════════════
-- 24_review_fixes.sql — 模块设计审查报告修复（P1 数据库部分）
-- 日期: 2026-08-28（原 sql/17_review_fixes.sql，2026-09-04 并入 schema/）
-- 内容:
--   1) 共享库 DDL 漂移补列（模型已有字段，schema 表定义缺失，
--      ALTER ADD COLUMN IF NOT EXISTS 兼容存量库）
--   2) health_score_configs 表（客户健康度权重配置）
-- 已去重（并入 schema/ 时移除，勿恢复）:
--   · approvals.timeout_notified 补列 → 23_archive_merge.sql 已含
--   · owner_id 索引补齐（16 张表） → 26_owner_id_indexes.sql 为超集
--   · 财务种子用户 → 98_seed.sql §7/§9 已含（含 user_roles 回填）
-- 幂等：全部 IF NOT EXISTS，可重复执行。
-- ═══════════════════════════════════════════════════════════

-- ── 1. 共享库 DDL 漂移补列（模型已有字段，实测 information_schema 缺列）────
-- approvals：A6-03 审批超时分级提醒（timeout_notified 见 23_archive_merge.sql）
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

-- ── 2. 客户健康度权重配置（模型已有，共享库缺表导致 42P01）────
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
