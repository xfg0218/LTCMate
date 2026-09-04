-- ============================================================
-- 销售目标与绩效（19_sales_target）
-- sales_targets / sales_performances
-- 表数量: 2
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- P4: 销售目标与绩效
-- ============================================================

-- sales_targets 销售目标表
CREATE TABLE IF NOT EXISTS sales_targets (
    id                  VARCHAR(64) PRIMARY KEY,
    user_id             VARCHAR(64) NOT NULL,
    period_type         VARCHAR(16) NOT NULL,
    period              VARCHAR(32) NOT NULL,
    revenue_target      NUMERIC(14,2),
    order_target        NUMERIC(14,2),
    new_customer_target INT DEFAULT 0,
    renewal_target      NUMERIC(14,2),
    product_mix         JSONB DEFAULT '[]',
    weight              INT DEFAULT 100,
    status              VARCHAR(16) DEFAULT 'active',
    created_by          VARCHAR(64),
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    updated_at          TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sales_target_user ON sales_targets(user_id);

CREATE INDEX IF NOT EXISTS idx_sales_target_period ON sales_targets(period_type, period);

CREATE INDEX IF NOT EXISTS idx_sales_target_status ON sales_targets(status);

COMMENT ON TABLE sales_targets IS '销售目标表（sales_targets）';
COMMENT ON COLUMN sales_targets.id IS '主键ID';
COMMENT ON COLUMN sales_targets.user_id IS '用户ID';
COMMENT ON COLUMN sales_targets.period_type IS 'quarter/year/half_year';
COMMENT ON COLUMN sales_targets.period IS '2026-Q3 / 2026-H1 / 2026';
COMMENT ON COLUMN sales_targets.revenue_target IS '收入目标';
COMMENT ON COLUMN sales_targets.order_target IS '签约额目标';
COMMENT ON COLUMN sales_targets.renewal_target IS '续约目标';
COMMENT ON COLUMN sales_targets.product_mix IS '产品组合目标';
COMMENT ON COLUMN sales_targets.status IS 'active/adjusted/closed';
COMMENT ON COLUMN sales_targets.created_by IS '创建人';
COMMENT ON COLUMN sales_targets.created_at IS '创建时间';
COMMENT ON COLUMN sales_targets.updated_at IS '更新时间';
COMMENT ON COLUMN sales_targets.new_customer_target IS '新客户数目标';
COMMENT ON COLUMN sales_targets.weight IS '权重';



-- sales_performances 销售业绩表
CREATE TABLE IF NOT EXISTS sales_performances (
    id                  VARCHAR(64) PRIMARY KEY,
    user_id             VARCHAR(64) NOT NULL,
    target_id           VARCHAR(64),
    period_type         VARCHAR(16) NOT NULL,
    period              VARCHAR(32) NOT NULL,
    revenue_actual      NUMERIC(14,2),
    order_actual        NUMERIC(14,2),
    new_customers       INT DEFAULT 0,
    renewal_actual      NUMERIC(14,2),
    won_deals_count     INT DEFAULT 0,
    avg_deal_size       NUMERIC(14,2),
    win_rate            NUMERIC(5,2),
    pipeline_coverage   NUMERIC(5,2),
    pending_deal_amount NUMERIC(14,2),
    notes               TEXT,
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    updated_at          TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sales_perf_user ON sales_performances(user_id);

CREATE INDEX IF NOT EXISTS idx_sales_perf_target ON sales_performances(target_id);

CREATE INDEX IF NOT EXISTS idx_sales_perf_period ON sales_performances(period_type, period);

COMMENT ON TABLE sales_performances IS '销售业绩表（sales_performances）';
COMMENT ON COLUMN sales_performances.id IS '主键ID';
COMMENT ON COLUMN sales_performances.user_id IS '用户ID';
COMMENT ON COLUMN sales_performances.target_id IS '目标ID';
COMMENT ON COLUMN sales_performances.period_type IS '期间类型';
COMMENT ON COLUMN sales_performances.period IS '期间';
COMMENT ON COLUMN sales_performances.revenue_actual IS '实际收入';
COMMENT ON COLUMN sales_performances.order_actual IS '实际签约额';
COMMENT ON COLUMN sales_performances.renewal_actual IS '实际续约';
COMMENT ON COLUMN sales_performances.avg_deal_size IS '平均单额';
COMMENT ON COLUMN sales_performances.win_rate IS '赢率%';
COMMENT ON COLUMN sales_performances.pipeline_coverage IS '管道覆盖率';
COMMENT ON COLUMN sales_performances.pending_deal_amount IS '待签金额';
COMMENT ON COLUMN sales_performances.notes IS '备注';
COMMENT ON COLUMN sales_performances.created_at IS '创建时间';
COMMENT ON COLUMN sales_performances.updated_at IS '更新时间';
COMMENT ON COLUMN sales_performances.new_customers IS '实际新客户';
COMMENT ON COLUMN sales_performances.won_deals_count IS '赢单数';


