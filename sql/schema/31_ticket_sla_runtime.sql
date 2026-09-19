-- 工单等待暂停：只记可验证的暂停窗口，不从旧 updated_at 推测等待起点。
BEGIN;
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS sla_paused_at TIMESTAMPTZ;
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS sla_paused_seconds BIGINT NOT NULL DEFAULT 0;
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS response_paused_seconds BIGINT NOT NULL DEFAULT 0;
COMMENT ON COLUMN support_tickets.sla_paused_at IS '当前等待暂停起点；旧waiting首次处理时初始化';
COMMENT ON COLUMN support_tickets.sla_paused_seconds IS '已结束的解决SLA暂停秒数，已顺延到期时间';
COMMENT ON COLUMN support_tickets.response_paused_seconds IS '已结束且首响前的暂停秒数，已顺延首响截止';
COMMENT ON COLUMN support_tickets.status IS 'open/assigned/in_progress/waiting/resolved/verified/closed/reopened/escalated';
COMMIT;
