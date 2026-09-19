-- ═══════════════════════════════════════════════════════════
-- 23_archive_merge.sql — 历史归档并入权威 schema（2026-08-28）
-- 由 sql/archive/archive_all.sql 去重合并而来：
--   · 新增 schema 缺失的 37 张表（含注释）
--   · 新增缺失的索引
--   · 新增缺失列（ADD COLUMN IF NOT EXISTS）
-- 与 00–22 分片重复的表/索引/种子/历史 UPDATE 补丁均已剔除；
-- 种子数据以 98_seed.sql 为唯一来源。全部语句幂等，可重复执行。
-- ═══════════════════════════════════════════════════════════

-- ── 新增表（原历史分片独有，schema 此前缺失） ──
-- 来源: archive/20_stage3_customer.sql
CREATE TABLE IF NOT EXISTS attachments (
    id VARCHAR(64) PRIMARY KEY,
    resource_type VARCHAR(32) NOT NULL,
    resource_id VARCHAR(64) NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_path VARCHAR(512) NOT NULL,
    file_size BIGINT DEFAULT 0,
    content_type VARCHAR(128) DEFAULT '',
    category VARCHAR(32) DEFAULT 'other',
    uploaded_by VARCHAR(64) DEFAULT '',
    uploaded_by_name VARCHAR(64) DEFAULT '',
    created_at VARCHAR(32) DEFAULT ''
);

-- 来源: archive/20_stage3_customer.sql
CREATE TABLE IF NOT EXISTS automation_rule_logs (
    id VARCHAR(64) PRIMARY KEY,
    rule_id VARCHAR(64) NOT NULL,
    rule_name VARCHAR(128) DEFAULT '',
    target_type VARCHAR(32) DEFAULT '',
    target_id VARCHAR(64) DEFAULT '',
    target_name VARCHAR(128) DEFAULT '',
    action VARCHAR(64) DEFAULT '',
    result VARCHAR(255) DEFAULT '',
    owner_name VARCHAR(64) DEFAULT '',
    created_at VARCHAR(32) DEFAULT ''
);

-- 来源: archive/20_stage3_customer.sql
CREATE TABLE IF NOT EXISTS automation_rules (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    description VARCHAR(255) DEFAULT '',
    trigger_type VARCHAR(64) NOT NULL,
    condition JSONB DEFAULT '{}',
    action JSONB DEFAULT '{}',
    is_active BOOLEAN DEFAULT TRUE,
    priority INT DEFAULT 0,
    fire_count INT DEFAULT 0,
    last_run_at VARCHAR(32) DEFAULT '',
    last_result VARCHAR(255) DEFAULT '',
    created_by VARCHAR(64) DEFAULT '',
    created_at VARCHAR(32) DEFAULT ''
);

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS bid_monitor_results (
    id             VARCHAR(64) PRIMARY KEY,
    source_id      VARCHAR(64),
    project_name   VARCHAR(512) NOT NULL,
    buyer          VARCHAR(256),
    budget         DECIMAL(14,2) DEFAULT 0,
    region         VARCHAR(64),
    publish_date   VARCHAR(32),
    deadline       VARCHAR(32),
    status         VARCHAR(16) DEFAULT 'new',
    converted_type VARCHAR(16),
    converted_id   VARCHAR(64),
    remark         VARCHAR(512),
    created_at     VARCHAR(32)
);
COMMENT ON TABLE bid_monitor_results IS '招投标监控结果：L1 人工录入版，可转线索/商机';

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS bid_sources (
    id         VARCHAR(64) PRIMARY KEY,
    name       VARCHAR(256) NOT NULL,
    url        VARCHAR(512),
    region     VARCHAR(64),
    keywords   VARCHAR(512),
    status     VARCHAR(16) DEFAULT 'active',
    remark     VARCHAR(512),
    created_at VARCHAR(32),
    updated_at VARCHAR(32)
);

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS call_records (
    id             VARCHAR(64) PRIMARY KEY,
    task_id        VARCHAR(64),
    lead_id        VARCHAR(64),
    company_name   VARCHAR(256),
    contact_name   VARCHAR(128),
    phone          VARCHAR(32),
    script_id      VARCHAR(64),
    result         VARCHAR(16),
    duration_sec   INTEGER DEFAULT 0,
    summary        TEXT,
    next_action    VARCHAR(256),
    next_follow_at VARCHAR(32),
    caller_id      VARCHAR(64),
    caller_name    VARCHAR(128),
    called_at      VARCHAR(32),
    created_at     VARCHAR(32)
);
COMMENT ON TABLE call_records IS '外呼通话记录：result=connected/no_answer/busy/rejected/wrong_number';

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS competitor_customers (
    id                VARCHAR(64) PRIMARY KEY,
    competitor_id     VARCHAR(64),
    company_name      VARCHAR(256) NOT NULL,
    contact_name      VARCHAR(128),
    phone             VARCHAR(32),
    region            VARCHAR(64),
    industry          VARCHAR(128),
    using_product     VARCHAR(256),
    pain_point        VARCHAR(512),
    status            VARCHAR(16) DEFAULT 'new',
    reach_count       INTEGER DEFAULT 0,
    last_reach_at     VARCHAR(32),
    converted_lead_id VARCHAR(64),
    created_at        VARCHAR(32),
    updated_at        VARCHAR(32)
);

-- 来源: archive/20_stage3_customer.sql
CREATE TABLE IF NOT EXISTS competitor_intels (
    id VARCHAR(64) PRIMARY KEY,
    competitor_id VARCHAR(64) NOT NULL,
    competitor_name VARCHAR(128) DEFAULT '',
    title VARCHAR(255) NOT NULL,
    category VARCHAR(32) DEFAULT 'market',
    content TEXT DEFAULT '',
    source VARCHAR(128) DEFAULT '',
    impact_level VARCHAR(16) DEFAULT 'medium',
    opportunity_id VARCHAR(64) DEFAULT '',
    created_by VARCHAR(64) DEFAULT '',
    created_by_name VARCHAR(64) DEFAULT '',
    created_at VARCHAR(32) DEFAULT ''
);

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS competitor_reaches (
    id          VARCHAR(64) PRIMARY KEY,
    customer_id VARCHAR(64),
    method      VARCHAR(16),
    content     TEXT,
    result      VARCHAR(256),
    next_plan   VARCHAR(256),
    operator    VARCHAR(128),
    reached_at  VARCHAR(32),
    created_at  VARCHAR(32)
);

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS competitors (
    id           VARCHAR(64) PRIMARY KEY,
    name         VARCHAR(256) NOT NULL,
    website      VARCHAR(256),
    strengths    TEXT,
    weaknesses   TEXT,
    threat_level VARCHAR(16) DEFAULT 'medium',
    remark       VARCHAR(512),
    created_at   VARCHAR(32),
    updated_at   VARCHAR(32)
);

-- 来源: archive/20_stage3_customer.sql
CREATE TABLE IF NOT EXISTS contact_change_logs (
    id VARCHAR(64) PRIMARY KEY,
    customer_id VARCHAR(64) NOT NULL,
    customer_name VARCHAR(128) DEFAULT '',
    contact_id VARCHAR(64) DEFAULT '',
    contact_name VARCHAR(64) DEFAULT '',
    change_type VARCHAR(32) NOT NULL,
    field_name VARCHAR(64) DEFAULT '',
    old_value VARCHAR(512) DEFAULT '',
    new_value VARCHAR(512) DEFAULT '',
    operator_id VARCHAR(64) DEFAULT '',
    operator_name VARCHAR(64) DEFAULT '',
    created_at VARCHAR(32) DEFAULT ''
);

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS content_assets (
    id             VARCHAR(64) PRIMARY KEY,
    title          VARCHAR(256) NOT NULL,
    type           VARCHAR(32),
    summary        TEXT,
    file_url       VARCHAR(512),
    gated          BOOLEAN DEFAULT TRUE,
    tags           VARCHAR(256),
    status         VARCHAR(16) DEFAULT 'published',
    download_count INTEGER DEFAULT 0,
    lead_count     INTEGER DEFAULT 0,
    created_by     VARCHAR(128),
    created_at     VARCHAR(32),
    updated_at     VARCHAR(32)
);

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS content_downloads (
    id                VARCHAR(64) PRIMARY KEY,
    content_id        VARCHAR(64),
    company_name      VARCHAR(256),
    contact_name      VARCHAR(128),
    phone             VARCHAR(32),
    email             VARCHAR(256),
    source_channel    VARCHAR(64),
    converted_lead_id VARCHAR(64),
    created_at        VARCHAR(32)
);
COMMENT ON TABLE content_downloads IS '内容下载留资：留资齐全自动转线索';

-- 来源: archive/17_stage1_enhance.sql
CREATE TABLE IF NOT EXISTS directory_entries (
    id                VARCHAR(64) PRIMARY KEY,
    directory_id      VARCHAR(64) NOT NULL,
    company_name      VARCHAR(256) NOT NULL,
    contact_name      VARCHAR(128),
    phone             VARCHAR(32),
    email             VARCHAR(256),
    region            VARCHAR(64),
    industry          VARCHAR(128),
    remark            VARCHAR(512),
    converted_lead_id VARCHAR(64),
    created_at        VARCHAR(32),
    updated_at        VARCHAR(32)
);
COMMENT ON TABLE directory_entries IS '名录条目表：名录内单位清单，可一键转线索（#9/#14）';
COMMENT ON COLUMN directory_entries.converted_lead_id IS '已转线索ID（空表示未转）';

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS edm_campaigns (
    id                 VARCHAR(64) PRIMARY KEY,
    name               VARCHAR(256) NOT NULL,
    template_id        VARCHAR(64),
    subject            VARCHAR(512),
    content            TEXT,
    target_scope       VARCHAR(32) DEFAULT 'all',
    status             VARCHAR(16) DEFAULT 'draft',
    total_count        INTEGER DEFAULT 0,
    delivered_count    INTEGER DEFAULT 0,
    open_count         INTEGER DEFAULT 0,
    unsubscribe_count  INTEGER DEFAULT 0,
    sent_at            VARCHAR(32),
    created_by         VARCHAR(128),
    created_at         VARCHAR(32),
    updated_at         VARCHAR(32)
);

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS edm_open_logs (
    id          VARCHAR(64) PRIMARY KEY,
    campaign_id VARCHAR(64),
    to_addr     VARCHAR(256),
    lead_id     VARCHAR(64),
    opened_at   VARCHAR(32)
);

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS email_templates (
    id         VARCHAR(64) PRIMARY KEY,
    name       VARCHAR(256) NOT NULL,
    subject    VARCHAR(512),
    content    TEXT,
    category   VARCHAR(64),
    created_by VARCHAR(128),
    created_at VARCHAR(32),
    updated_at VARCHAR(32)
);

-- 来源: archive/20_stage3_customer.sql
CREATE TABLE IF NOT EXISTS event_invitations (
    id VARCHAR(64) PRIMARY KEY,
    customer_id VARCHAR(64) NOT NULL,
    customer_name VARCHAR(128) DEFAULT '',
    contact_id VARCHAR(64) DEFAULT '',
    contact_name VARCHAR(64) DEFAULT '',
    event_name VARCHAR(128) NOT NULL,
    event_type VARCHAR(32) DEFAULT 'salon',
    event_date VARCHAR(32) DEFAULT '',
    location VARCHAR(255) DEFAULT '',
    status VARCHAR(16) DEFAULT 'invited',
    invited_by VARCHAR(64) DEFAULT '',
    remark VARCHAR(255) DEFAULT '',
    created_at VARCHAR(32) DEFAULT ''
);

-- 来源: archive/20_stage3_customer.sql
CREATE TABLE IF NOT EXISTS executive_visits (
    id VARCHAR(64) PRIMARY KEY,
    customer_id VARCHAR(64) NOT NULL,
    customer_name VARCHAR(128) DEFAULT '',
    our_executive VARCHAR(64) DEFAULT '',
    our_executive_title VARCHAR(64) DEFAULT '',
    their_executive VARCHAR(64) DEFAULT '',
    their_executive_title VARCHAR(64) DEFAULT '',
    visit_type VARCHAR(32) DEFAULT 'visit',
    purpose VARCHAR(255) DEFAULT '',
    visit_date VARCHAR(32) DEFAULT '',
    outcome TEXT DEFAULT '',
    follow_action VARCHAR(255) DEFAULT '',
    status VARCHAR(16) DEFAULT 'planned',
    notes TEXT DEFAULT '',
    created_by VARCHAR(64) DEFAULT '',
    created_at VARCHAR(32) DEFAULT ''
);

-- 来源: archive/20_stage3_customer.sql
CREATE TABLE IF NOT EXISTS industry_tree (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    parent_id VARCHAR(64) DEFAULT '',
    level INT DEFAULT 1,
    code VARCHAR(32) DEFAULT '',
    sort INT DEFAULT 0,
    customer_count INT DEFAULT 0,
    created_at VARCHAR(32) DEFAULT ''
);

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS landing_pages (
    id           VARCHAR(64) PRIMARY KEY,
    campaign_id  VARCHAR(64),
    name         VARCHAR(256) NOT NULL,
    url          VARCHAR(512),
    form_fields  VARCHAR(512),
    status       VARCHAR(16) DEFAULT 'active',
    visit_count  INTEGER DEFAULT 0,
    submit_count INTEGER DEFAULT 0,
    lead_count   INTEGER DEFAULT 0,
    created_by   VARCHAR(128),
    created_at   VARCHAR(32),
    updated_at   VARCHAR(32)
);

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS landing_submissions (
    id                VARCHAR(64) PRIMARY KEY,
    page_id           VARCHAR(64),
    company_name      VARCHAR(256),
    contact_name      VARCHAR(128),
    phone             VARCHAR(32),
    email             VARCHAR(256),
    utm_source        VARCHAR(128),
    converted_lead_id VARCHAR(64),
    created_at        VARCHAR(32)
);

-- 来源: archive/19_stage2_nurture.sql
CREATE TABLE IF NOT EXISTS nurture_contents (
  id               VARCHAR(64) PRIMARY KEY,
  title            VARCHAR(256) NOT NULL,
  stage            VARCHAR(16) DEFAULT 'awareness',          -- awareness/consideration/decision
  channel          VARCHAR(16) DEFAULT 'all',                -- sms/email/wechat/all
  content          TEXT,
  url              VARCHAR(512),
  content_asset_id VARCHAR(64),                              -- 关联内容营销资产（#2）
  is_active        BOOLEAN DEFAULT TRUE,
  send_count       INTEGER DEFAULT 0,
  open_count       INTEGER DEFAULT 0,
  lead_count       INTEGER DEFAULT 0,
  notes            VARCHAR(512),
  created_by       VARCHAR(64),
  created_at       VARCHAR(32),
  updated_at       VARCHAR(32)
);
COMMENT ON TABLE nurture_contents IS '培育内容库（#34 认知/考虑/决策分阶段内容与效果追踪）';
COMMENT ON COLUMN nurture_contents.stage IS '培育阶段 awareness=认知 consideration=考虑 decision=决策';
COMMENT ON COLUMN nurture_contents.send_count IS '累计发送次数（培育 send 动作回写）';
COMMENT ON COLUMN nurture_contents.open_count IS '累计打开次数（打开模拟归因）';

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS outbound_scripts (
    id         VARCHAR(64) PRIMARY KEY,
    name       VARCHAR(256) NOT NULL,
    scene      VARCHAR(64),
    content    TEXT,
    created_by VARCHAR(128),
    created_at VARCHAR(32),
    updated_at VARCHAR(32)
);

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS outbound_tasks (
    id              VARCHAR(64) PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    target_desc     VARCHAR(512),
    script_id       VARCHAR(64),
    owner_id        VARCHAR(64),
    owner_name      VARCHAR(128),
    status          VARCHAR(16) DEFAULT 'pending',
    total_count     INTEGER DEFAULT 0,
    called_count    INTEGER DEFAULT 0,
    connected_count INTEGER DEFAULT 0,
    deadline        VARCHAR(32),
    created_by      VARCHAR(128),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);

-- 来源: archive/24_stage7_bid.sql
CREATE TABLE IF NOT EXISTS qualifications (
    id           VARCHAR(64)  PRIMARY KEY,
    name         VARCHAR(256) NOT NULL,
    category     VARCHAR(32)  DEFAULT 'qualification',   -- license/qualification/certification/iso/other
    cert_no      VARCHAR(128),
    issuer       VARCHAR(256),
    issue_date   VARCHAR(32),
    expire_date  VARCHAR(32),
    owner_id     VARCHAR(64),
    owner_name   VARCHAR(128),
    file_url     VARCHAR(512),
    status       VARCHAR(16)  DEFAULT 'valid',           -- valid/expiring/expired（调度器维护）
    remind_stage VARCHAR(8)   DEFAULT '',                -- 90/60/30/X 提醒幂等标记（只升级不降级）
    remark       TEXT,
    created_at   VARCHAR(32),
    updated_at   VARCHAR(32)
);

-- 来源: archive/23_stage6_quotation.sql
CREATE TABLE IF NOT EXISTS quotation_read_events (
    id            varchar(64) PRIMARY KEY,
    quotation_id  varchar(64) NOT NULL,
    event_type    varchar(16) NOT NULL DEFAULT 'opened', -- sent / opened / viewed
    customer_name varchar(256),
    channel       varchar(32),   -- email / link / wechat / print
    detail        text,
    ip            varchar(64),
    device        varchar(256),
    created_at    timestamp NOT NULL DEFAULT now()
);

-- 来源: archive/23_stage6_quotation.sql
CREATE TABLE IF NOT EXISTS quotation_roi_calcs (
    id           varchar(64) PRIMARY KEY,
    quotation_id varchar(64) NOT NULL UNIQUE,
    inputs       jsonb NOT NULL DEFAULT '{}',
    outputs      jsonb NOT NULL DEFAULT '{}',
    created_by   varchar(128),
    created_at   timestamp NOT NULL DEFAULT now(),
    updated_at   timestamp NOT NULL DEFAULT now()
);

-- 来源: archive/17_stage1_enhance.sql
CREATE TABLE IF NOT EXISTS referral_rewards (
    id            VARCHAR(64) PRIMARY KEY,
    referrer_type VARCHAR(16),                -- customer/partner/user
    referrer_id   VARCHAR(64),
    referrer_name VARCHAR(128),
    lead_id       VARCHAR(64),
    lead_name     VARCHAR(256),
    amount        NUMERIC(14,2) DEFAULT 0,
    status        VARCHAR(16) DEFAULT 'pending', -- pending/approved/paid
    rule_name     VARCHAR(128),
    created_at    VARCHAR(32),
    updated_at    VARCHAR(32)
);
COMMENT ON TABLE referral_rewards IS '转介绍/伙伴推荐奖励表：线索转化时按规则生成（#8/#7）';
COMMENT ON COLUMN referral_rewards.referrer_type IS '介绍人类型：customer老客户/partner伙伴/user员工';
COMMENT ON COLUMN referral_rewards.amount IS '奖励金额';
COMMENT ON COLUMN referral_rewards.status IS 'pending待审核/approved已批准/paid已发放';
COMMENT ON COLUMN referral_rewards.rule_name IS '触发的奖励规则名称';

-- 来源: archive/17_stage1_enhance.sql
CREATE TABLE IF NOT EXISTS resource_directories (
    id          VARCHAR(64) PRIMARY KEY,
    name        VARCHAR(256) NOT NULL,
    category    VARCHAR(32),                  -- association/government/report/other
    source      VARCHAR(256),
    description TEXT,
    created_by  VARCHAR(128),
    created_at  VARCHAR(32),
    updated_at  VARCHAR(32)
);
COMMENT ON TABLE resource_directories IS '名录表：行业协会/政府资源/行业报告名录（#9/#14）';
COMMENT ON COLUMN resource_directories.category IS 'association行业协会/government政府资源/report行业报告/other其他';
COMMENT ON COLUMN resource_directories.source IS '名录来源（网站/文件/购买渠道）';

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS seo_keywords (
    id             VARCHAR(64) PRIMARY KEY,
    keyword        VARCHAR(256) NOT NULL,
    channel        VARCHAR(16) DEFAULT 'sem',
    url            VARCHAR(512),
    position       INTEGER DEFAULT 0,
    monthly_search INTEGER DEFAULT 0,
    cost           DECIMAL(12,2) DEFAULT 0,
    clicks         INTEGER DEFAULT 0,
    form_leads     INTEGER DEFAULT 0,
    status         VARCHAR(16) DEFAULT 'tracking',
    created_at     VARCHAR(32),
    updated_at     VARCHAR(32)
);

-- 来源: archive/22_stage5_presales.sql
CREATE TABLE IF NOT EXISTS sign_records (
    id            VARCHAR(64) PRIMARY KEY,
    resource_type VARCHAR(32) NOT NULL,
    resource_id   VARCHAR(64) NOT NULL,
    doc_title     VARCHAR(256),
    signer_name   VARCHAR(128),
    signer_side   VARCHAR(32),
    status        VARCHAR(16) DEFAULT 'pending',
    sign_hash     VARCHAR(64),
    signed_at     VARCHAR(32),
    requested_by  VARCHAR(128),
    created_at    VARCHAR(32),
    updated_at    VARCHAR(32)
);

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS social_posts (
    id          VARCHAR(64) PRIMARY KEY,
    platform    VARCHAR(32),
    title       VARCHAR(256) NOT NULL,
    content     TEXT,
    publish_url VARCHAR(512),
    publish_at  VARCHAR(32),
    views       INTEGER DEFAULT 0,
    likes       INTEGER DEFAULT 0,
    comments    INTEGER DEFAULT 0,
    lead_count  INTEGER DEFAULT 0,
    status      VARCHAR(16) DEFAULT 'published',
    created_by  VARCHAR(128),
    created_at  VARCHAR(32),
    updated_at  VARCHAR(32)
);

-- 来源: archive/22_stage5_presales.sql
CREATE TABLE IF NOT EXISTS survey_responses (
    id           VARCHAR(64) PRIMARY KEY,
    survey_id    VARCHAR(64) NOT NULL,
    respondent   VARCHAR(128),
    channel      VARCHAR(16),
    answers      JSONB DEFAULT '{}',
    submitted_at VARCHAR(32)
);

-- 来源: archive/22_stage5_presales.sql
CREATE TABLE IF NOT EXISTS surveys (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    customer_id     VARCHAR(64),
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    questions       JSONB DEFAULT '[]',
    channels        JSONB DEFAULT '[]',
    status          VARCHAR(16) DEFAULT 'draft',
    published_at    VARCHAR(32),
    deadline        VARCHAR(32),
    response_count  INT DEFAULT 0,
    created_by      VARCHAR(128),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);

-- 来源: archive/20_stage3_customer.sql
CREATE TABLE IF NOT EXISTS tags (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    color VARCHAR(16) DEFAULT '#6366f1',
    category VARCHAR(32) DEFAULT 'customer',
    description VARCHAR(255) DEFAULT '',
    use_count INT DEFAULT 0,
    created_by VARCHAR(64) DEFAULT '',
    created_at VARCHAR(32) DEFAULT ''
);

-- 来源: archive/18_stage1_channels.sql
CREATE TABLE IF NOT EXISTS unsubscribes (
    id          VARCHAR(64) PRIMARY KEY,
    email       VARCHAR(256) NOT NULL,
    name        VARCHAR(128),
    campaign_id VARCHAR(64),
    reason      VARCHAR(256),
    channel     VARCHAR(16) DEFAULT 'email',
    created_at  VARCHAR(32)
);
COMMENT ON TABLE unsubscribes IS '退订台账：EDM/短信退订记录，发送时自动排除';

-- ── 新增索引 ──
-- 注：依赖本文件下方 ALTER 新增列的索引（leads.referrer_id、
-- message_deliveries.content_id）移至文件末尾，避免列未创建时建索引失败
CREATE INDEX IF NOT EXISTS idx_users_dept_id ON users(dept_id);
CREATE INDEX IF NOT EXISTS idx_referral_rewards_referrer ON referral_rewards(referrer_id);
CREATE INDEX IF NOT EXISTS idx_referral_rewards_lead ON referral_rewards(lead_id);
CREATE INDEX IF NOT EXISTS idx_resource_dir_category ON resource_directories(category);
CREATE INDEX IF NOT EXISTS idx_directory_entries_dir ON directory_entries(directory_id);
CREATE INDEX IF NOT EXISTS idx_outbound_tasks_status ON outbound_tasks(status);
CREATE INDEX IF NOT EXISTS idx_call_records_task ON call_records(task_id);
CREATE INDEX IF NOT EXISTS idx_call_records_lead ON call_records(lead_id);
CREATE INDEX IF NOT EXISTS idx_edm_campaigns_status ON edm_campaigns(status);
CREATE INDEX IF NOT EXISTS idx_edm_open_logs_campaign ON edm_open_logs(campaign_id);
CREATE INDEX IF NOT EXISTS idx_unsubscribes_email ON unsubscribes(email);
CREATE INDEX IF NOT EXISTS idx_content_assets_type ON content_assets(type);
CREATE INDEX IF NOT EXISTS idx_content_downloads_content ON content_downloads(content_id);
CREATE INDEX IF NOT EXISTS idx_comp_customers_competitor ON competitor_customers(competitor_id);
CREATE INDEX IF NOT EXISTS idx_comp_customers_status ON competitor_customers(status);
CREATE INDEX IF NOT EXISTS idx_comp_reaches_customer ON competitor_reaches(customer_id);
CREATE INDEX IF NOT EXISTS idx_seo_keywords_channel ON seo_keywords(channel);
CREATE INDEX IF NOT EXISTS idx_landing_pages_campaign ON landing_pages(campaign_id);
CREATE INDEX IF NOT EXISTS idx_landing_submissions_page ON landing_submissions(page_id);
CREATE INDEX IF NOT EXISTS idx_social_posts_platform ON social_posts(platform);
CREATE INDEX IF NOT EXISTS idx_bid_monitor_source ON bid_monitor_results(source_id);
CREATE INDEX IF NOT EXISTS idx_bid_monitor_status ON bid_monitor_results(status);
CREATE INDEX IF NOT EXISTS idx_nurture_contents_stage ON nurture_contents(stage);
CREATE INDEX IF NOT EXISTS idx_nurture_contents_asset ON nurture_contents(content_asset_id);
CREATE INDEX IF NOT EXISTS idx_attachments_resource ON attachments(resource_type, resource_id);
CREATE INDEX IF NOT EXISTS idx_automation_rules_trigger ON automation_rules(trigger_type);
CREATE INDEX IF NOT EXISTS idx_automation_logs_rule_target ON automation_rule_logs(rule_id, target_id);
CREATE INDEX IF NOT EXISTS idx_automation_logs_created ON automation_rule_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_contact_logs_customer ON contact_change_logs(customer_id);
CREATE INDEX IF NOT EXISTS idx_contact_logs_created ON contact_change_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_intels_competitor ON competitor_intels(competitor_id);
CREATE INDEX IF NOT EXISTS idx_intels_created ON competitor_intels(created_at);
CREATE INDEX IF NOT EXISTS idx_industry_parent ON industry_tree(parent_id);
CREATE INDEX IF NOT EXISTS idx_exec_visits_customer ON executive_visits(customer_id);
CREATE INDEX IF NOT EXISTS idx_event_inv_customer ON event_invitations(customer_id);
CREATE INDEX IF NOT EXISTS idx_surveys_opp ON surveys(opportunity_id);
CREATE INDEX IF NOT EXISTS idx_survey_responses_survey ON survey_responses(survey_id);
CREATE INDEX IF NOT EXISTS idx_sign_records_res ON sign_records(resource_type, resource_id);
CREATE INDEX IF NOT EXISTS idx_qre_quotation ON quotation_read_events (quotation_id);
CREATE INDEX IF NOT EXISTS idx_qre_created ON quotation_read_events (created_at);
CREATE INDEX IF NOT EXISTS idx_qrc_quotation ON quotation_roi_calcs (quotation_id);
CREATE INDEX IF NOT EXISTS idx_qualifications_expire ON qualifications(expire_date);

-- ── 新增列（历史 ALTER，schema 表定义缺失） ──
-- 来源: archive/23_stage6_quotation.sql
ALTER TABLE approvals ADD COLUMN IF NOT EXISTS timeout_notified boolean NOT NULL DEFAULT false;
-- 来源: archive/24_stage7_bid.sql
ALTER TABLE bid_projects ADD COLUMN IF NOT EXISTS guarantee_remind_at VARCHAR(32);
-- 来源: archive/24_stage7_bid.sql
ALTER TABLE bid_projects ADD COLUMN IF NOT EXISTS guarantee_remind_count INT DEFAULT 0;
-- 来源: archive/20_stage3_customer.sql
ALTER TABLE customers ADD COLUMN IF NOT EXISTS merged_into_id VARCHAR(64) DEFAULT '';
-- 来源: archive/20_stage3_customer.sql
ALTER TABLE customers ADD COLUMN IF NOT EXISTS status VARCHAR(16) DEFAULT 'active';
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE demos ADD COLUMN IF NOT EXISTS deployed_at VARCHAR(32);
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE demos ADD COLUMN IF NOT EXISTS env_expire_at VARCHAR(32);
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE demos ADD COLUMN IF NOT EXISTS env_status VARCHAR(16);
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE demos ADD COLUMN IF NOT EXISTS env_url VARCHAR(256);
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE demos ADD COLUMN IF NOT EXISTS recycled_at VARCHAR(32);
-- 来源: archive/17_stage1_enhance.sql
ALTER TABLE leads ADD COLUMN IF NOT EXISTS assigned_at_time VARCHAR(32);
-- 来源: archive/19_stage2_nurture.sql
ALTER TABLE leads ADD COLUMN IF NOT EXISTS cold_at VARCHAR(32);
-- 来源: archive/19_stage2_nurture.sql
ALTER TABLE leads ADD COLUMN IF NOT EXISTS decay_level INTEGER DEFAULT 0;
-- 来源: archive/19_stage2_nurture.sql
ALTER TABLE leads ADD COLUMN IF NOT EXISTS is_cold BOOLEAN DEFAULT FALSE;
-- 来源: archive/17_stage1_enhance.sql
ALTER TABLE leads ADD COLUMN IF NOT EXISTS referrer_id VARCHAR(64);
-- 来源: archive/17_stage1_enhance.sql
ALTER TABLE leads ADD COLUMN IF NOT EXISTS referrer_name VARCHAR(128);
-- 来源: archive/17_stage1_enhance.sql
ALTER TABLE leads ADD COLUMN IF NOT EXISTS referrer_type VARCHAR(16);
-- 来源: archive/17_stage1_enhance.sql
ALTER TABLE leads ADD COLUMN IF NOT EXISTS response_reminded_level INTEGER DEFAULT 0;
-- 来源: archive/19_stage2_nurture.sql
ALTER TABLE ma_config ADD COLUMN IF NOT EXISTS cold_pool_enabled BOOLEAN DEFAULT TRUE;
-- 来源: archive/19_stage2_nurture.sql
ALTER TABLE ma_config ADD COLUMN IF NOT EXISTS decay_l2_days INTEGER DEFAULT 60;
-- 来源: archive/19_stage2_nurture.sql
ALTER TABLE ma_config ADD COLUMN IF NOT EXISTS decay_l2_percent INTEGER DEFAULT 30;
-- 来源: archive/19_stage2_nurture.sql
ALTER TABLE ma_config ADD COLUMN IF NOT EXISTS decay_l3_days INTEGER DEFAULT 90;
-- 来源: archive/19_stage2_nurture.sql
ALTER TABLE ma_config ADD COLUMN IF NOT EXISTS decay_l3_percent INTEGER DEFAULT 40;
-- 来源: archive/17_stage1_enhance.sql
ALTER TABLE ma_config ADD COLUMN IF NOT EXISTS referral_convert_reward NUMERIC(14,2) DEFAULT 100;
-- 来源: archive/17_stage1_enhance.sql
ALTER TABLE ma_config ADD COLUMN IF NOT EXISTS referral_reward_enabled BOOLEAN DEFAULT TRUE;
-- 来源: archive/19_stage2_nurture.sql
ALTER TABLE message_deliveries ADD COLUMN IF NOT EXISTS content_id VARCHAR(64);
-- 来源: archive/19_stage2_nurture.sql
ALTER TABLE message_deliveries ADD COLUMN IF NOT EXISTS opened_at VARCHAR(32);
-- 来源: archive/21_stage4_opportunity.sql
ALTER TABLE opportunities ADD COLUMN IF NOT EXISTS close_approval_id varchar(64);
-- 来源: archive/21_stage4_opportunity.sql
ALTER TABLE opportunities ADD COLUMN IF NOT EXISTS close_approval_status varchar(16) DEFAULT 'none';
-- 来源: archive/21_stage4_opportunity.sql
ALTER TABLE opportunities ADD COLUMN IF NOT EXISTS transfer_approval_id varchar(64);
-- 来源: archive/21_stage4_opportunity.sql
ALTER TABLE opportunities ADD COLUMN IF NOT EXISTS transfer_approval_status varchar(16) DEFAULT 'none';
-- 来源: archive/21_stage4_opportunity.sql
ALTER TABLE opportunities ADD COLUMN IF NOT EXISTS win_factors jsonb DEFAULT '{}';
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE poc_projects ADD COLUMN IF NOT EXISTS deployed_at VARCHAR(32);
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE poc_projects ADD COLUMN IF NOT EXISTS env_expire_at VARCHAR(32);
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE poc_projects ADD COLUMN IF NOT EXISTS env_status VARCHAR(16);
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE poc_projects ADD COLUMN IF NOT EXISTS env_url VARCHAR(256);
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE poc_projects ADD COLUMN IF NOT EXISTS recycled_at VARCHAR(32);
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE presales_research_records ADD COLUMN IF NOT EXISTS recording_file VARCHAR(256);
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE presales_research_records ADD COLUMN IF NOT EXISTS transcribe_status VARCHAR(16);
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE presales_research_records ADD COLUMN IF NOT EXISTS transcript TEXT;
-- 来源: archive/22_stage5_presales.sql
ALTER TABLE presales_tasks ADD COLUMN IF NOT EXISTS start_date VARCHAR(32);

-- ── 补充索引（依赖上方 ALTER 新增列，必须在其后执行）──
CREATE INDEX IF NOT EXISTS idx_leads_referrer_id ON leads(referrer_id);
CREATE INDEX IF NOT EXISTS idx_message_deliveries_content ON message_deliveries(content_id);
