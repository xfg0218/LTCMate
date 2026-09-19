-- ============================================================
-- 线索管理（05_lead）
-- leads
-- 表数量: 1
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- Table: leads
-- ============================================================
CREATE TABLE IF NOT EXISTS leads (
    id               VARCHAR(64) PRIMARY KEY,
    company_name     VARCHAR(256) NOT NULL,
    contact_name     VARCHAR(128) NOT NULL,
    phone            VARCHAR(32) NOT NULL,
    email            VARCHAR(256),
    source_primary   VARCHAR(32),
    source_secondary VARCHAR(32),
    source_activity  VARCHAR(256),
    utm_source       VARCHAR(128),
    utm_medium       VARCHAR(128),
    utm_campaign     VARCHAR(128),
    industry         VARCHAR(128),
    scale            VARCHAR(32),
    region           VARCHAR(64),
    demand           VARCHAR(1024),
    status           VARCHAR(32) DEFAULT 'new',
    score            INTEGER DEFAULT 0,
    grade            VARCHAR(16),
    owner            VARCHAR(128),
    owner_id         VARCHAR(64),
    next_follow_up   VARCHAR(32),
    close_reason     VARCHAR(256),
    converted_cust_id VARCHAR(64),
    converted_opp_id VARCHAR(64),
    converted_at     VARCHAR(32),
    pooled_at        VARCHAR(32),
    claimed_at       VARCHAR(32),
    claims_count     INTEGER DEFAULT 0,
    validated        BOOLEAN DEFAULT FALSE,
    verify_method    VARCHAR(16),
    verified_at      VARCHAR(32),
    cleaning_status  VARCHAR(32) DEFAULT 'clean',
    cleaning_notes   VARCHAR(512),
    auto_completed   BOOLEAN DEFAULT FALSE,
    completed_fields JSONB DEFAULT '[]',
    assigned_at      VARCHAR(32),
    first_response_at VARCHAR(32),
    response_minutes INTEGER DEFAULT 0,
    mql_status       VARCHAR(16) DEFAULT '',
    mql_at           VARCHAR(32),
    sql_status       VARCHAR(16) DEFAULT '',
    sql_at           VARCHAR(32),
    bant             JSONB DEFAULT '{}',
    last_interaction_at VARCHAR(32),
    ai_score         INTEGER,
    ai_score_reason  TEXT,
    ai_scored_at     VARCHAR(32),
    tags             JSONB DEFAULT '[]',
    follow_ups       JSONB DEFAULT '[]',
    created_at       VARCHAR(32),
    updated_at       VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_leads_company_name ON leads(company_name);

CREATE INDEX IF NOT EXISTS idx_leads_phone ON leads(phone);

CREATE INDEX IF NOT EXISTS idx_leads_status ON leads(status);

CREATE INDEX IF NOT EXISTS idx_leads_source_primary ON leads(source_primary);

CREATE INDEX IF NOT EXISTS idx_leads_owner_id ON leads(owner_id);

COMMENT ON TABLE leads IS '销售线索表：线索录入、跟进与转化（leads）';
COMMENT ON COLUMN leads.id IS '主键ID';
COMMENT ON COLUMN leads.company_name IS '公司名称';
COMMENT ON COLUMN leads.contact_name IS '联系人姓名';
COMMENT ON COLUMN leads.phone IS '联系电话';
COMMENT ON COLUMN leads.email IS '电子邮箱';
COMMENT ON COLUMN leads.source_primary IS '一级来源: market/sales/partner/customer';
COMMENT ON COLUMN leads.source_secondary IS '二级来源: ad/exhibition/outbound/referral';
COMMENT ON COLUMN leads.source_activity IS '具体活动/渠道';
COMMENT ON COLUMN leads.utm_source IS 'UTM来源';
COMMENT ON COLUMN leads.utm_medium IS 'UTM媒介';
COMMENT ON COLUMN leads.utm_campaign IS 'UTM活动';
COMMENT ON COLUMN leads.industry IS '行业';
COMMENT ON COLUMN leads.scale IS '企业规模';
COMMENT ON COLUMN leads.region IS '区域';
COMMENT ON COLUMN leads.demand IS '需求描述';
COMMENT ON COLUMN leads.status IS 'new/assigned/following/converted/closed';
COMMENT ON COLUMN leads.score IS '评分';
COMMENT ON COLUMN leads.grade IS 'hot/warm/cold (热/温/冷)';
COMMENT ON COLUMN leads.owner IS '负责人姓名';
COMMENT ON COLUMN leads.owner_id IS '负责人ID';
COMMENT ON COLUMN leads.next_follow_up IS '下次跟进日期';
COMMENT ON COLUMN leads.close_reason IS '关单原因';
COMMENT ON COLUMN leads.converted_cust_id IS '转化后的客户ID';
COMMENT ON COLUMN leads.converted_opp_id IS '转化后的商机ID';
COMMENT ON COLUMN leads.converted_at IS '转化时间';
COMMENT ON COLUMN leads.pooled_at IS '进入公海时间';
COMMENT ON COLUMN leads.claimed_at IS '领取时间';
COMMENT ON COLUMN leads.claims_count IS '被领取次数（原拼写 claimes_count，已由 25_review_fixes_p2p3.sql 修正）';
COMMENT ON COLUMN leads.validated IS '已验证';
COMMENT ON COLUMN leads.verify_method IS '验证方式: phone/sms/email';
COMMENT ON COLUMN leads.verified_at IS '验证时间';
COMMENT ON COLUMN leads.cleaning_status IS '清洗状态: clean/needs_cleaning/invalid_phone/wrong_industry/no_demand/duplicate';
COMMENT ON COLUMN leads.cleaning_notes IS '清洗备注';
COMMENT ON COLUMN leads.auto_completed IS '是否自动补全';
COMMENT ON COLUMN leads.completed_fields IS '已补全字段列表(JSON)';
COMMENT ON COLUMN leads.assigned_at IS '分配时间';
COMMENT ON COLUMN leads.first_response_at IS '首次响应时间';
COMMENT ON COLUMN leads.response_minutes IS '响应时长(分钟)';
COMMENT ON COLUMN leads.mql_status IS 'MQL状态: 空/mql（MQL判定 #40）';
COMMENT ON COLUMN leads.mql_at IS 'MQL判定时间';
COMMENT ON COLUMN leads.sql_status IS 'SQL状态: 空/sql（BANT判定 #41）';
COMMENT ON COLUMN leads.sql_at IS 'SQL判定时间';
COMMENT ON COLUMN leads.bant IS 'BANT四项确认JSON: budget/authority/need/timeline（#41）';
COMMENT ON COLUMN leads.last_interaction_at IS '最近互动时间（回收/衰减判定基准）';
COMMENT ON COLUMN leads.ai_score IS 'AI 评分（0-100，AI-L3 接线，无服务商时规则版降级）';
COMMENT ON COLUMN leads.ai_score_reason IS 'AI 评分理由';
COMMENT ON COLUMN leads.ai_scored_at IS 'AI 评分时间';
COMMENT ON COLUMN leads.tags IS '标签列表(JSON)';
COMMENT ON COLUMN leads.follow_ups IS '跟进记录(JSON)';
COMMENT ON COLUMN leads.created_at IS '创建时间';
COMMENT ON COLUMN leads.updated_at IS '更新时间';


