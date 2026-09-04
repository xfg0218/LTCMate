-- ============================================================
-- 续约与增购（17_renewal）
-- renewal / upsell / cross_sell / 客户扩展 / 钱包份额 / 续约沟通记录
-- 表数量: 6
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- Phase 6: 续约增购 (Renewal & Expansion) — 阶段12, 28项
-- ============================================================

-- 续约机会
CREATE TABLE IF NOT EXISTS renewal_opportunities (
    id              VARCHAR(64) PRIMARY KEY,
    renewal_number  VARCHAR(64) UNIQUE NOT NULL,
    original_contract_id VARCHAR(64) NOT NULL,
    customer_id     VARCHAR(64) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    renewal_type    VARCHAR(32),          -- renewal(续约)/extension(延期)/re_sign(重签)
    current_amount  DECIMAL(14,2),        -- 原合同金额
    proposed_amount DECIMAL(14,2),        -- 续约报价
    final_amount    DECIMAL(14,2),        -- 最终金额
    expiry_date     DATE,                 -- 原合同到期日
    renewal_start_date DATE,              -- 续约开始日期
    renewal_end_date DATE,                -- 续约结束日期
    renewal_period_months INTEGER,        -- 续约期限(月)
    status          VARCHAR(32) DEFAULT 'identified', -- identified/contacted/quoted/negotiating/won/lost/canceled/completed（completed=续约合同已签署）
    win_probability INTEGER DEFAULT 50,   -- 赢单概率%
    owner_id        VARCHAR(64),
    competitor_info TEXT,
    customer_feedback TEXT,
    risk_factors    JSONB,                -- 续约风险因素
    action_plan     TEXT,
    contract_id     VARCHAR(64),          -- Sprint4 L9：赢单生成的续约合同ID回写
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_renewal_customer ON renewal_opportunities(customer_id);

CREATE INDEX IF NOT EXISTS idx_renewal_contract ON renewal_opportunities(original_contract_id);

CREATE INDEX IF NOT EXISTS idx_renewal_status ON renewal_opportunities(status);

CREATE INDEX IF NOT EXISTS idx_renewal_expiry ON renewal_opportunities(expiry_date);

COMMENT ON TABLE renewal_opportunities IS '续约商机表（renewal_opportunities）';
COMMENT ON COLUMN renewal_opportunities.id IS '主键ID';
COMMENT ON COLUMN renewal_opportunities.renewal_number IS '续约编号';
COMMENT ON COLUMN renewal_opportunities.original_contract_id IS '原始合同ID';
COMMENT ON COLUMN renewal_opportunities.customer_id IS '客户ID';
COMMENT ON COLUMN renewal_opportunities.title IS '标题';
COMMENT ON COLUMN renewal_opportunities.renewal_type IS 'renewal(续约)/extension(延期)/re_sign(重签)';
COMMENT ON COLUMN renewal_opportunities.current_amount IS '原合同金额';
COMMENT ON COLUMN renewal_opportunities.proposed_amount IS '续约报价';
COMMENT ON COLUMN renewal_opportunities.final_amount IS '最终金额';
COMMENT ON COLUMN renewal_opportunities.expiry_date IS '原合同到期日';
COMMENT ON COLUMN renewal_opportunities.renewal_start_date IS '续约开始日期';
COMMENT ON COLUMN renewal_opportunities.renewal_end_date IS '续约结束日期';
COMMENT ON COLUMN renewal_opportunities.renewal_period_months IS '续约期限(月)';
COMMENT ON COLUMN renewal_opportunities.status IS 'identified/contacted/quoted/negotiating/won/lost/canceled';
COMMENT ON COLUMN renewal_opportunities.win_probability IS '赢单概率%';
COMMENT ON COLUMN renewal_opportunities.owner_id IS '负责人ID';
COMMENT ON COLUMN renewal_opportunities.competitor_info IS '竞争对手信息';
COMMENT ON COLUMN renewal_opportunities.customer_feedback IS '客户反馈';
COMMENT ON COLUMN renewal_opportunities.risk_factors IS '续约风险因素';
COMMENT ON COLUMN renewal_opportunities.action_plan IS '行动计划';
COMMENT ON COLUMN renewal_opportunities.remark IS '备注';
COMMENT ON COLUMN renewal_opportunities.created_at IS '创建时间';
COMMENT ON COLUMN renewal_opportunities.updated_at IS '更新时间';



-- 增购机会
CREATE TABLE IF NOT EXISTS upsell_opportunities (
    id              VARCHAR(64) PRIMARY KEY,
    customer_id     VARCHAR(64) NOT NULL,
    contract_id     VARCHAR(64),
    opportunity_id  VARCHAR(64),          -- 关联商机(如有)
    title           VARCHAR(256) NOT NULL,
    upsell_type     VARCHAR(32),          -- module(新模块)/capacity(扩容)/upgrade(升级)/addon(附加组件)/license(授权)
    description     TEXT,
    estimated_amount DECIMAL(14,2),
    quoted_amount   DECIMAL(14,2),
    final_amount    DECIMAL(14,2),
    status          VARCHAR(32) DEFAULT 'identified', -- identified/qualified/quoted/negotiating/won/lost
    probability     INTEGER DEFAULT 50,
    owner_id        VARCHAR(64),
    need_description TEXT,
    timeline        VARCHAR(64),          -- 客户期望时间
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_upsell_customer ON upsell_opportunities(customer_id);

CREATE INDEX IF NOT EXISTS idx_upsell_status ON upsell_opportunities(status);

COMMENT ON TABLE upsell_opportunities IS '增购商机表（upsell_opportunities）';
COMMENT ON COLUMN upsell_opportunities.id IS '主键ID';
COMMENT ON COLUMN upsell_opportunities.customer_id IS '客户ID';
COMMENT ON COLUMN upsell_opportunities.contract_id IS '合同ID';
COMMENT ON COLUMN upsell_opportunities.opportunity_id IS '关联商机(如有)';
COMMENT ON COLUMN upsell_opportunities.title IS '标题';
COMMENT ON COLUMN upsell_opportunities.upsell_type IS 'module(新模块)/capacity(扩容)/upgrade(升级)/addon(附加组件)/license(授权)';
COMMENT ON COLUMN upsell_opportunities.description IS '描述';
COMMENT ON COLUMN upsell_opportunities.estimated_amount IS '预计金额';
COMMENT ON COLUMN upsell_opportunities.quoted_amount IS '已报价金额';
COMMENT ON COLUMN upsell_opportunities.final_amount IS '最终金额';
COMMENT ON COLUMN upsell_opportunities.status IS 'identified/qualified/quoted/negotiating/won/lost';
COMMENT ON COLUMN upsell_opportunities.probability IS '赢率(百分比)';
COMMENT ON COLUMN upsell_opportunities.owner_id IS '负责人ID';
COMMENT ON COLUMN upsell_opportunities.need_description IS '需要描述';
COMMENT ON COLUMN upsell_opportunities.timeline IS '客户期望时间';
COMMENT ON COLUMN upsell_opportunities.remark IS '备注';
COMMENT ON COLUMN upsell_opportunities.created_at IS '创建时间';
COMMENT ON COLUMN upsell_opportunities.updated_at IS '更新时间';



-- 交叉销售机会
CREATE TABLE IF NOT EXISTS cross_sell_opportunities (
    id              VARCHAR(64) PRIMARY KEY,
    customer_id     VARCHAR(64) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    product_line    VARCHAR(128),         -- 推荐产品线
    description     TEXT,
    estimated_amount DECIMAL(14,2),
    status          VARCHAR(32) DEFAULT 'identified', -- identified/contacted/qualified/quoted/won/lost
    probability     INTEGER DEFAULT 30,
    owner_id        VARCHAR(64),
    source          VARCHAR(32),          -- customer_request(客户主动)/proactive(主动推荐)/referral(转介绍)
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_crosssell_customer ON cross_sell_opportunities(customer_id);

CREATE INDEX IF NOT EXISTS idx_crosssell_status ON cross_sell_opportunities(status);

COMMENT ON TABLE cross_sell_opportunities IS '交叉销售商机表（cross_sell_opportunities）';
COMMENT ON COLUMN cross_sell_opportunities.id IS '主键ID';
COMMENT ON COLUMN cross_sell_opportunities.customer_id IS '客户ID';
COMMENT ON COLUMN cross_sell_opportunities.title IS '标题';
COMMENT ON COLUMN cross_sell_opportunities.product_line IS '推荐产品线';
COMMENT ON COLUMN cross_sell_opportunities.description IS '描述';
COMMENT ON COLUMN cross_sell_opportunities.estimated_amount IS '预计金额';
COMMENT ON COLUMN cross_sell_opportunities.status IS 'identified/contacted/qualified/quoted/won/lost';
COMMENT ON COLUMN cross_sell_opportunities.probability IS '赢率(百分比)';
COMMENT ON COLUMN cross_sell_opportunities.owner_id IS '负责人ID';
COMMENT ON COLUMN cross_sell_opportunities.source IS 'customer_request(客户主动)/proactive(主动推荐)/referral(转介绍)';
COMMENT ON COLUMN cross_sell_opportunities.remark IS '备注';
COMMENT ON COLUMN cross_sell_opportunities.created_at IS '创建时间';
COMMENT ON COLUMN cross_sell_opportunities.updated_at IS '更新时间';



-- 客户扩展记录
CREATE TABLE IF NOT EXISTS customer_expansion_records (
    id              VARCHAR(64) PRIMARY KEY,
    customer_id     VARCHAR(64) NOT NULL,
    expansion_type  VARCHAR(32),          -- department(部门扩展)/group(集团扩展)/subsidiary(子公司)/referral(转介绍)/reference(参考客户)
    target_entity   VARCHAR(256),         -- 扩展目标实体名称
    description     TEXT,
    status          VARCHAR(32) DEFAULT 'identified', -- identified/in_progress/completed/failed
    contact_person  VARCHAR(128),         -- 对接人
    estimated_value DECIMAL(14,2),
    actual_value    DECIMAL(14,2),
    owner_id        VARCHAR(64),
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_expansion_customer ON customer_expansion_records(customer_id);

COMMENT ON TABLE customer_expansion_records IS '客户扩展记录表（customer_expansion_records）';
COMMENT ON COLUMN customer_expansion_records.id IS '主键ID';
COMMENT ON COLUMN customer_expansion_records.customer_id IS '客户ID';
COMMENT ON COLUMN customer_expansion_records.expansion_type IS 'department(部门扩展)/group(集团扩展)/subsidiary(子公司)/referral(转介绍)/reference(参考客户)';
COMMENT ON COLUMN customer_expansion_records.target_entity IS '扩展目标实体名称';
COMMENT ON COLUMN customer_expansion_records.description IS '描述';
COMMENT ON COLUMN customer_expansion_records.status IS 'identified/in_progress/completed/failed';
COMMENT ON COLUMN customer_expansion_records.contact_person IS '对接人';
COMMENT ON COLUMN customer_expansion_records.estimated_value IS '预计值';
COMMENT ON COLUMN customer_expansion_records.actual_value IS '实际值';
COMMENT ON COLUMN customer_expansion_records.owner_id IS '负责人ID';
COMMENT ON COLUMN customer_expansion_records.remark IS '备注';
COMMENT ON COLUMN customer_expansion_records.created_at IS '创建时间';
COMMENT ON COLUMN customer_expansion_records.updated_at IS '更新时间';



-- 钱包份额分析
CREATE TABLE IF NOT EXISTS wallet_share_analyses (
    id              VARCHAR(64) PRIMARY KEY,
    customer_id     VARCHAR(64) NOT NULL,
    analysis_period VARCHAR(16),          -- 2026/2026-Q1/等
    customer_total_budget DECIMAL(14,2),  -- 客户总预算
    our_share       DECIMAL(14,2),        -- 我方份额
    competitor_shares JSONB,              -- 竞品份额 [{name, amount, percentage}]
    our_percentage  DECIMAL(5,2),         -- 我方占比%
    growth_potential DECIMAL(14,2),       -- 增长空间
    analysis_summary TEXT,
    recommendations TEXT,
    analyzed_by     VARCHAR(64),
    analyzed_at     DATE,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_wallet_customer ON wallet_share_analyses(customer_id);

COMMENT ON TABLE wallet_share_analyses IS '客户钱包份额分析表（wallet_share_analyses）';
COMMENT ON COLUMN wallet_share_analyses.id IS '主键ID';
COMMENT ON COLUMN wallet_share_analyses.customer_id IS '客户ID';
COMMENT ON COLUMN wallet_share_analyses.analysis_period IS '2026/2026-Q1/等';
COMMENT ON COLUMN wallet_share_analyses.customer_total_budget IS '客户总预算';
COMMENT ON COLUMN wallet_share_analyses.our_share IS '我方份额';
COMMENT ON COLUMN wallet_share_analyses.competitor_shares IS '竞品份额 [{name, amount, percentage}]';
COMMENT ON COLUMN wallet_share_analyses.our_percentage IS '我方占比%';
COMMENT ON COLUMN wallet_share_analyses.growth_potential IS '增长空间';
COMMENT ON COLUMN wallet_share_analyses.analysis_summary IS '分析摘要';
COMMENT ON COLUMN wallet_share_analyses.recommendations IS '建议';
COMMENT ON COLUMN wallet_share_analyses.analyzed_by IS '分析操作人';
COMMENT ON COLUMN wallet_share_analyses.analyzed_at IS '分析时间';
COMMENT ON COLUMN wallet_share_analyses.created_at IS '创建时间';
COMMENT ON COLUMN wallet_share_analyses.updated_at IS '更新时间';



-- ============================================================
-- 增量5: 续约沟通/谈判记录（RENEW-01，#466/#468）
-- ============================================================
CREATE TABLE IF NOT EXISTS renewal_records (
    id              VARCHAR(64) PRIMARY KEY,
    renewal_id      VARCHAR(64) NOT NULL,
    record_type     VARCHAR(16) NOT NULL,   -- contact(意向沟通)/negotiation(谈判)/concession(让步)
    content         TEXT NOT NULL,
    operator_id     VARCHAR(64),
    operator_name   VARCHAR(128),
    created_at      VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_renewal_records_renewal ON renewal_records(renewal_id);

COMMENT ON TABLE renewal_records IS '续约沟通谈判记录表：续约意向沟通/谈判/让步台账（renewal_records）';
COMMENT ON COLUMN renewal_records.id IS '主键ID';
COMMENT ON COLUMN renewal_records.renewal_id IS '续约商机ID';
COMMENT ON COLUMN renewal_records.record_type IS 'contact(意向沟通)/negotiation(谈判)/concession(让步)';
COMMENT ON COLUMN renewal_records.content IS '记录内容';
COMMENT ON COLUMN renewal_records.operator_id IS '操作人ID';
COMMENT ON COLUMN renewal_records.operator_name IS '操作人姓名';
COMMENT ON COLUMN renewal_records.created_at IS '创建时间';


