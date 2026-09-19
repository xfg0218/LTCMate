-- ============================================================
-- H4 修复：核心主表字段类型纠正（2026-09-18）
-- 
-- 问题：
-- 1. contracts.amount / opportunities.amount 使用 INTEGER，超 21 亿溢出、丢小数
-- 2. 核心表时间列使用 VARCHAR(32)，无法做时间运算/范围索引
--
-- 修复策略：
-- - 金额列：INTEGER → DECIMAL(14,2)
-- - 时间列：保留 VARCHAR 兼容现有数据，新增 TIMESTAMPTZ 列并迁移数据
--   （直接 ALTER TYPE 会锁表且需要复杂的数据转换，分步进行更安全）
-- ============================================================

-- ═══════════════════════════════════════════
-- 1. 金额字段修复（INTEGER → DECIMAL(14,2)）
-- ═══════════════════════════════════════════

-- contracts.amount
ALTER TABLE contracts ALTER COLUMN amount TYPE DECIMAL(14,2) USING amount::DECIMAL(14,2);
ALTER TABLE contracts ALTER COLUMN amount SET DEFAULT 0;
COMMENT ON COLUMN contracts.amount IS '合同金额（DECIMAL(14,2)，修复 H4 溢出问题）';

-- opportunities.amount  
ALTER TABLE opportunities ALTER COLUMN amount TYPE DECIMAL(14,2) USING amount::DECIMAL(14,2);
ALTER TABLE opportunities ALTER COLUMN amount SET DEFAULT 0;
COMMENT ON COLUMN opportunities.amount IS '商机金额（DECIMAL(14,2)，修复 H4 溢出问题）';

-- ═══════════════════════════════════════════
-- 2. 时间字段修复（分步策略）
-- 
-- 由于 VARCHAR → TIMESTAMPTZ 直接转换可能因数据格式不一致失败，
-- 采用新增列 + 数据迁移 + 应用层切换的策略。
-- 
-- 阶段一：新增 _tstz 列，迁移能转换的数据
-- 阶段二：应用层后续迭代切换到新列
-- 阶段三：最终删除旧列（本脚本不执行）
-- ═══════════════════════════════════════════

-- ─── contracts 时间列 ───
ALTER TABLE contracts ADD COLUMN IF NOT EXISTS sign_date_tstz TIMESTAMPTZ;
ALTER TABLE contracts ADD COLUMN IF NOT EXISTS start_date_tstz TIMESTAMPTZ;
ALTER TABLE contracts ADD COLUMN IF NOT EXISTS end_date_tstz TIMESTAMPTZ;
ALTER TABLE contracts ADD COLUMN IF NOT EXISTS created_at_tstz TIMESTAMPTZ DEFAULT NOW();
ALTER TABLE contracts ADD COLUMN IF NOT EXISTS shipped_at_tstz TIMESTAMPTZ;

-- 迁移数据（忽略无法转换的值）
UPDATE contracts SET 
    sign_date_tstz = CASE WHEN sign_date ~ '^\d{4}-\d{2}-\d{2}' THEN sign_date::TIMESTAMPTZ END,
    start_date_tstz = CASE WHEN start_date ~ '^\d{4}-\d{2}-\d{2}' THEN start_date::TIMESTAMPTZ END,
    end_date_tstz = CASE WHEN end_date ~ '^\d{4}-\d{2}-\d{2}' THEN end_date::TIMESTAMPTZ END,
    created_at_tstz = CASE WHEN created_at ~ '^\d{4}-\d{2}-\d{2}' THEN created_at::TIMESTAMPTZ ELSE NOW() END,
    shipped_at_tstz = CASE WHEN shipped_at ~ '^\d{4}-\d{2}-\d{2}' THEN shipped_at::TIMESTAMPTZ END
WHERE sign_date_tstz IS NULL AND sign_date IS NOT NULL;

-- 添加索引（支持时间范围查询）
CREATE INDEX IF NOT EXISTS idx_contracts_sign_date_tstz ON contracts(sign_date_tstz);
CREATE INDEX IF NOT EXISTS idx_contracts_end_date_tstz ON contracts(end_date_tstz);
CREATE INDEX IF NOT EXISTS idx_contracts_created_at_tstz ON contracts(created_at_tstz);

-- ─── opportunities 时间列 ───
ALTER TABLE opportunities ADD COLUMN IF NOT EXISTS estimated_close_date_tstz TIMESTAMPTZ;
ALTER TABLE opportunities ADD COLUMN IF NOT EXISTS closed_at_tstz TIMESTAMPTZ;
ALTER TABLE opportunities ADD COLUMN IF NOT EXISTS stage_entered_at_tstz TIMESTAMPTZ;
ALTER TABLE opportunities ADD COLUMN IF NOT EXISTS last_activity_at_tstz TIMESTAMPTZ;
ALTER TABLE opportunities ADD COLUMN IF NOT EXISTS created_at_tstz TIMESTAMPTZ DEFAULT NOW();
ALTER TABLE opportunities ADD COLUMN IF NOT EXISTS updated_at_tstz TIMESTAMPTZ DEFAULT NOW();

UPDATE opportunities SET 
    estimated_close_date_tstz = CASE WHEN estimated_close_date ~ '^\d{4}-\d{2}-\d{2}' THEN estimated_close_date::TIMESTAMPTZ END,
    closed_at_tstz = CASE WHEN closed_at ~ '^\d{4}-\d{2}-\d{2}' THEN closed_at::TIMESTAMPTZ END,
    stage_entered_at_tstz = CASE WHEN stage_entered_at ~ '^\d{4}-\d{2}-\d{2}' THEN stage_entered_at::TIMESTAMPTZ END,
    last_activity_at_tstz = CASE WHEN last_activity_at ~ '^\d{4}-\d{2}-\d{2}' THEN last_activity_at::TIMESTAMPTZ END,
    created_at_tstz = CASE WHEN created_at ~ '^\d{4}-\d{2}-\d{2}' THEN created_at::TIMESTAMPTZ ELSE NOW() END,
    updated_at_tstz = CASE WHEN updated_at ~ '^\d{4}-\d{2}-\d{2}' THEN updated_at::TIMESTAMPTZ ELSE NOW() END
WHERE created_at_tstz IS NULL AND created_at IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_opportunities_closed_at_tstz ON opportunities(closed_at_tstz);
CREATE INDEX IF NOT EXISTS idx_opportunities_created_at_tstz ON opportunities(created_at_tstz);

-- ─── customers 时间列 ───
ALTER TABLE customers ADD COLUMN IF NOT EXISTS created_at_tstz TIMESTAMPTZ DEFAULT NOW();
ALTER TABLE customers ADD COLUMN IF NOT EXISTS updated_at_tstz TIMESTAMPTZ DEFAULT NOW();

UPDATE customers SET 
    created_at_tstz = CASE WHEN created_at ~ '^\d{4}-\d{2}-\d{2}' THEN created_at::TIMESTAMPTZ ELSE NOW() END,
    updated_at_tstz = CASE WHEN updated_at ~ '^\d{4}-\d{2}-\d{2}' THEN updated_at::TIMESTAMPTZ ELSE NOW() END
WHERE created_at_tstz IS NULL AND created_at IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_customers_created_at_tstz ON customers(created_at_tstz);

-- ─── leads 时间列（lead 表时间列特别多，只处理核心的） ───
ALTER TABLE leads ADD COLUMN IF NOT EXISTS created_at_tstz TIMESTAMPTZ DEFAULT NOW();
ALTER TABLE leads ADD COLUMN IF NOT EXISTS updated_at_tstz TIMESTAMPTZ DEFAULT NOW();

UPDATE leads SET 
    created_at_tstz = CASE WHEN created_at ~ '^\d{4}-\d{2}-\d{2}' THEN created_at::TIMESTAMPTZ ELSE NOW() END,
    updated_at_tstz = CASE WHEN updated_at ~ '^\d{4}-\d{2}-\d{2}' THEN updated_at::TIMESTAMPTZ ELSE NOW() END
WHERE created_at_tstz IS NULL AND created_at IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_leads_created_at_tstz ON leads(created_at_tstz);

-- ═══════════════════════════════════════════
-- 3. 验证查询（执行后检查结果）
-- ═══════════════════════════════════════════

-- 验证金额列类型
-- SELECT column_name, data_type 
-- FROM information_schema.columns 
-- WHERE table_name IN ('contracts', 'opportunities') 
--   AND column_name = 'amount';

-- 验证新时间列
-- SELECT column_name, data_type 
-- FROM information_schema.columns 
-- WHERE table_name = 'contracts' 
--   AND column_name LIKE '%_tstz';
