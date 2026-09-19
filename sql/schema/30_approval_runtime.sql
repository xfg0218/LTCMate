-- 审批运行态增量：存量库直接执行本文件，不重跑全量入口/种子。
BEGIN;
ALTER TABLE approvals ADD COLUMN IF NOT EXISTS flow_id VARCHAR(64);
ALTER TABLE approvals ADD COLUMN IF NOT EXISTS flow_snapshot TEXT;
ALTER TABLE approvals ADD COLUMN IF NOT EXISTS active_node_key VARCHAR(64);
ALTER TABLE approvals ADD COLUMN IF NOT EXISTS active_since TIMESTAMPTZ;
ALTER TABLE approval_steps ADD COLUMN IF NOT EXISTS activated_at TIMESTAMPTZ;
-- 不从 created_at 伪造激活时间。旧 pending 单首次扫描在锁内初始化计时，
-- 清除旧整单预警；无法唯一解析实际流程时仅提醒管理员、不执行自动动作。
COMMIT;
