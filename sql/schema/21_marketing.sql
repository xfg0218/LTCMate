-- ============================================================
-- 营销自动化（21_marketing）
-- campaigns / campaign_registrations / lead_score_rules /
-- lead_assign_rules / ma_config / lead_behaviors /
-- lead_score_history / nurture_flows / nurture_executions / lead_handoffs
-- 表数量: 10
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- Table: campaigns 营销活动（展会/沙龙/Webinar/内容/广告）
-- ============================================================
CREATE TABLE IF NOT EXISTS campaigns (
    id          VARCHAR(64) PRIMARY KEY,
    name        VARCHAR(128) NOT NULL,
    type        VARCHAR(32) DEFAULT 'webinar',
    start_date  VARCHAR(32),
    end_date    VARCHAR(32),
    budget      NUMERIC(14,2) DEFAULT 0,
    cost        NUMERIC(14,2) DEFAULT 0,
    target_leads INTEGER DEFAULT 0,
    status      VARCHAR(32) DEFAULT 'planning',
    description TEXT,
    owner_id    VARCHAR(64),
    owner_name  VARCHAR(128),
    created_by  VARCHAR(64),
    created_at  VARCHAR(32),
    updated_at  VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_campaigns_status ON campaigns(status);
CREATE INDEX IF NOT EXISTS idx_campaigns_type ON campaigns(type);

COMMENT ON TABLE campaigns IS '营销活动表：展会/沙龙/Webinar/内容/广告活动（线索获取 #4-6）';
COMMENT ON COLUMN campaigns.id IS '主键ID';
COMMENT ON COLUMN campaigns.name IS '活动名称';
COMMENT ON COLUMN campaigns.type IS '活动类型: webinar/exhibition/salon/content/ad/outbound';
COMMENT ON COLUMN campaigns.start_date IS '开始日期';
COMMENT ON COLUMN campaigns.end_date IS '结束日期';
COMMENT ON COLUMN campaigns.budget IS '预算';
COMMENT ON COLUMN campaigns.cost IS '实际成本（渠道ROI/CAC 归集，#29）';
COMMENT ON COLUMN campaigns.target_leads IS '目标线索数（活动 ROI 目标，增量6）';
COMMENT ON COLUMN campaigns.status IS 'planning/ongoing/finished/cancelled';
COMMENT ON COLUMN campaigns.description IS '活动描述';
COMMENT ON COLUMN campaigns.owner_id IS '负责人ID';
COMMENT ON COLUMN campaigns.owner_name IS '负责人姓名';
COMMENT ON COLUMN campaigns.created_by IS '创建人';
COMMENT ON COLUMN campaigns.created_at IS '创建时间';
COMMENT ON COLUMN campaigns.updated_at IS '更新时间';


-- ============================================================
-- Table: campaign_registrations 活动报名与签到
-- ============================================================
CREATE TABLE IF NOT EXISTS campaign_registrations (
    id                 VARCHAR(64) PRIMARY KEY,
    campaign_id        VARCHAR(64) NOT NULL,
    company            VARCHAR(256),
    contact_name       VARCHAR(128) NOT NULL,
    phone              VARCHAR(32) NOT NULL,
    email              VARCHAR(256),
    attended           BOOLEAN DEFAULT FALSE,
    checked_in_at      VARCHAR(32),
    imported_lead_id   VARCHAR(64),
    notes              VARCHAR(512),
    created_at         VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_campaign_registrations_campaign ON campaign_registrations(campaign_id);

COMMENT ON TABLE campaign_registrations IS '活动报名/签到表（线索获取 #4-6：报名→签到→导入线索）';
COMMENT ON COLUMN campaign_registrations.id IS '主键ID';
COMMENT ON COLUMN campaign_registrations.campaign_id IS '所属活动ID';
COMMENT ON COLUMN campaign_registrations.company IS '公司名称';
COMMENT ON COLUMN campaign_registrations.contact_name IS '联系人姓名';
COMMENT ON COLUMN campaign_registrations.phone IS '联系电话';
COMMENT ON COLUMN campaign_registrations.email IS '电子邮箱';
COMMENT ON COLUMN campaign_registrations.attended IS '是否参会/签到';
COMMENT ON COLUMN campaign_registrations.checked_in_at IS '签到时间';
COMMENT ON COLUMN campaign_registrations.imported_lead_id IS '已导入的线索ID（幂等标记）';
COMMENT ON COLUMN campaign_registrations.notes IS '备注';
COMMENT ON COLUMN campaign_registrations.created_at IS '创建时间';


-- ============================================================
-- Table: lead_score_rules 线索评分规则（属性+行为）
-- ============================================================
CREATE TABLE IF NOT EXISTS lead_score_rules (
    id         VARCHAR(64) PRIMARY KEY,
    kind       VARCHAR(16) NOT NULL,
    name       VARCHAR(128) NOT NULL,
    field      VARCHAR(64),
    op         VARCHAR(16),
    value      VARCHAR(256),
    score      INTEGER NOT NULL,
    is_active  BOOLEAN DEFAULT TRUE,
    sort       INTEGER DEFAULT 0,
    created_at VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_lead_score_rules_kind ON lead_score_rules(kind);

COMMENT ON TABLE lead_score_rules IS '线索评分规则表：属性规则+行为规则（线索评分 #22、动态评分 #47）';
COMMENT ON COLUMN lead_score_rules.id IS '主键ID';
COMMENT ON COLUMN lead_score_rules.kind IS '规则类型: attribute(属性)/behavior(行为)';
COMMENT ON COLUMN lead_score_rules.name IS '规则名称';
COMMENT ON COLUMN lead_score_rules.field IS 'attribute: 线索字段名; behavior: 行为类型';
COMMENT ON COLUMN lead_score_rules.op IS '匹配操作: eq/contains/not_empty';
COMMENT ON COLUMN lead_score_rules.value IS '匹配值（attribute 用）';
COMMENT ON COLUMN lead_score_rules.score IS '分值（可负，用于惩罚规则）';
COMMENT ON COLUMN lead_score_rules.is_active IS '是否启用';
COMMENT ON COLUMN lead_score_rules.sort IS '排序';
COMMENT ON COLUMN lead_score_rules.created_at IS '创建时间';


-- ============================================================
-- Table: lead_assign_rules 线索分配规则
-- ============================================================
CREATE TABLE IF NOT EXISTS lead_assign_rules (
    id              VARCHAR(64) PRIMARY KEY,
    name            VARCHAR(128) NOT NULL,
    type            VARCHAR(32) NOT NULL,
    match_config    TEXT DEFAULT '{}',
    user_ids        TEXT DEFAULT '[]',
    priority        INTEGER DEFAULT 100,
    is_active       BOOLEAN DEFAULT TRUE,
    last_user_index INTEGER DEFAULT 0,
    created_at      VARCHAR(32)
);

COMMENT ON TABLE lead_assign_rules IS '线索分配规则表：区域/行业/轮询/负载（线索分配 #23）';
COMMENT ON COLUMN lead_assign_rules.id IS '主键ID';
COMMENT ON COLUMN lead_assign_rules.name IS '规则名称';
COMMENT ON COLUMN lead_assign_rules.type IS '分配方式: round_robin/load/region/industry';
COMMENT ON COLUMN lead_assign_rules.match_config IS '匹配配置JSON，如 {"field":"region","value":"华东"}';
COMMENT ON COLUMN lead_assign_rules.user_ids IS '候选销售用户ID列表(JSON)';
COMMENT ON COLUMN lead_assign_rules.priority IS '优先级（数字越小越先匹配）';
COMMENT ON COLUMN lead_assign_rules.is_active IS '是否启用';
COMMENT ON COLUMN lead_assign_rules.last_user_index IS '轮询指针（round_robin 用）';
COMMENT ON COLUMN lead_assign_rules.created_at IS '创建时间';


-- ============================================================
-- Table: ma_config 营销自动化全局配置（单行）
-- ============================================================
CREATE TABLE IF NOT EXISTS ma_config (
    id                VARCHAR(64) PRIMARY KEY,
    claim_daily_limit INTEGER DEFAULT 5,
    reclaim_days      INTEGER DEFAULT 7,
    reclaim_enabled   BOOLEAN DEFAULT TRUE,
    decay_days        INTEGER DEFAULT 30,
    decay_percent     INTEGER DEFAULT 20,
    decay_enabled     BOOLEAN DEFAULT TRUE,
    graduate_score    INTEGER DEFAULT 80,
    mql_score         INTEGER DEFAULT 60,
    hot_score         INTEGER DEFAULT 80,
    warm_score        INTEGER DEFAULT 50,
    updated_at        VARCHAR(32)
);

COMMENT ON TABLE ma_config IS '营销自动化配置表（单行）：公海领取上限/回收天数/评分衰减/毕业分/MQL阈值/分级阈值';
COMMENT ON COLUMN ma_config.id IS '主键ID（固定 ma-config）';
COMMENT ON COLUMN ma_config.claim_daily_limit IS '每人每日公海领取上限（#24）';
COMMENT ON COLUMN ma_config.reclaim_days IS 'N天未跟进自动回收天数（#31）';
COMMENT ON COLUMN ma_config.reclaim_enabled IS '是否启用自动回收';
COMMENT ON COLUMN ma_config.decay_days IS 'N天无互动触发评分衰减（#48）';
COMMENT ON COLUMN ma_config.decay_percent IS '衰减百分比（#48）';
COMMENT ON COLUMN ma_config.decay_enabled IS '是否启用评分衰减';
COMMENT ON COLUMN ma_config.graduate_score IS '培育毕业分数线（#49）';
COMMENT ON COLUMN ma_config.mql_score IS 'MQL 判定分数线（#40）';
COMMENT ON COLUMN ma_config.hot_score IS '热线索分数线（#33）';
COMMENT ON COLUMN ma_config.warm_score IS '温线索分数线（#33）';
COMMENT ON COLUMN ma_config.updated_at IS '更新时间';


-- ============================================================
-- Table: lead_behaviors 线索行为事件
-- ============================================================
CREATE TABLE IF NOT EXISTS lead_behaviors (
    id         VARCHAR(64) PRIMARY KEY,
    lead_id    VARCHAR(64) NOT NULL,
    type       VARCHAR(32) NOT NULL,
    detail     VARCHAR(512),
    points     INTEGER DEFAULT 0,
    created_at VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_lead_behaviors_lead ON lead_behaviors(lead_id);
CREATE INDEX IF NOT EXISTS idx_lead_behaviors_type ON lead_behaviors(type);

COMMENT ON TABLE lead_behaviors IS '线索行为事件表：浏览/下载/参会/咨询等（行为追踪 #38、触发规则 #39）';
COMMENT ON COLUMN lead_behaviors.id IS '主键ID';
COMMENT ON COLUMN lead_behaviors.lead_id IS '线索ID';
COMMENT ON COLUMN lead_behaviors.type IS '行为类型: page_view/pricing_view/download/event_attend/inquiry/email_open/email_click';
COMMENT ON COLUMN lead_behaviors.detail IS '行为详情';
COMMENT ON COLUMN lead_behaviors.points IS '该行为应用的加分';
COMMENT ON COLUMN lead_behaviors.created_at IS '行为发生时间';


-- ============================================================
-- Table: lead_score_history 线索评分历史
-- ============================================================
CREATE TABLE IF NOT EXISTS lead_score_history (
    id         VARCHAR(64) PRIMARY KEY,
    lead_id    VARCHAR(64) NOT NULL,
    old_score  INTEGER DEFAULT 0,
    new_score  INTEGER DEFAULT 0,
    reason     VARCHAR(256),
    created_at VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_lead_score_history_lead ON lead_score_history(lead_id);

COMMENT ON TABLE lead_score_history IS '线索评分历史表（评分历史可查 #47）';
COMMENT ON COLUMN lead_score_history.id IS '主键ID';
COMMENT ON COLUMN lead_score_history.lead_id IS '线索ID';
COMMENT ON COLUMN lead_score_history.old_score IS '变更前评分';
COMMENT ON COLUMN lead_score_history.new_score IS '变更后评分';
COMMENT ON COLUMN lead_score_history.reason IS '变更原因';
COMMENT ON COLUMN lead_score_history.created_at IS '变更时间';


-- ============================================================
-- Table: nurture_flows 培育流程定义
-- ============================================================
CREATE TABLE IF NOT EXISTS nurture_flows (
    id             VARCHAR(64) PRIMARY KEY,
    name           VARCHAR(128) NOT NULL,
    trigger_type   VARCHAR(32) NOT NULL,
    trigger_config TEXT DEFAULT '{}',
    steps          TEXT DEFAULT '[]',
    is_active      BOOLEAN DEFAULT TRUE,
    description    TEXT,
    created_by     VARCHAR(64),
    created_at     VARCHAR(32),
    updated_at     VARCHAR(32)
);

COMMENT ON TABLE nurture_flows IS '培育流程定义表：触发条件+动作步骤序列（培育自动化 #32/#46）';
COMMENT ON COLUMN nurture_flows.id IS '主键ID';
COMMENT ON COLUMN nurture_flows.name IS '流程名称';
COMMENT ON COLUMN nurture_flows.trigger_type IS '触发类型: grade_warm/grade_cold/score/behavior/manual';
COMMENT ON COLUMN nurture_flows.trigger_config IS '触发配置JSON，如 {"min_score":50,"max_score":79}';
COMMENT ON COLUMN nurture_flows.steps IS '步骤序列JSON: [{delay_days,action,config}]，action: notify/todo/score/assign/status/graduate';
COMMENT ON COLUMN nurture_flows.is_active IS '是否启用';
COMMENT ON COLUMN nurture_flows.description IS '流程描述';
COMMENT ON COLUMN nurture_flows.created_by IS '创建人';
COMMENT ON COLUMN nurture_flows.created_at IS '创建时间';
COMMENT ON COLUMN nurture_flows.updated_at IS '更新时间';


-- ============================================================
-- Table: nurture_executions 培育执行记录
-- ============================================================
CREATE TABLE IF NOT EXISTS nurture_executions (
    id             VARCHAR(64) PRIMARY KEY,
    flow_id        VARCHAR(64) NOT NULL,
    lead_id        VARCHAR(64) NOT NULL,
    step_index     INTEGER DEFAULT 0,
    status         VARCHAR(32) DEFAULT 'scheduled',
    next_action_at VARCHAR(32),
    log            TEXT DEFAULT '[]',
    created_at     VARCHAR(32),
    updated_at     VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_nurture_executions_flow ON nurture_executions(flow_id);
CREATE INDEX IF NOT EXISTS idx_nurture_executions_lead ON nurture_executions(lead_id);
CREATE INDEX IF NOT EXISTS idx_nurture_executions_status ON nurture_executions(status);

COMMENT ON TABLE nurture_executions IS '培育执行记录表：每条线索的流程执行进度（执行日志 #46）';
COMMENT ON COLUMN nurture_executions.id IS '主键ID';
COMMENT ON COLUMN nurture_executions.flow_id IS '培育流程ID';
COMMENT ON COLUMN nurture_executions.lead_id IS '线索ID';
COMMENT ON COLUMN nurture_executions.step_index IS '当前步骤序号';
COMMENT ON COLUMN nurture_executions.status IS 'scheduled/completed/graduated/cancelled';
COMMENT ON COLUMN nurture_executions.next_action_at IS '下一动作执行时间';
COMMENT ON COLUMN nurture_executions.log IS '执行日志JSON';
COMMENT ON COLUMN nurture_executions.created_at IS '纳入培育时间';
COMMENT ON COLUMN nurture_executions.updated_at IS '更新时间';


-- ============================================================
-- Table: lead_handoffs MQL→SQL 交接单
-- ============================================================
CREATE TABLE IF NOT EXISTS lead_handoffs (
    id             VARCHAR(64) PRIMARY KEY,
    lead_id        VARCHAR(64) NOT NULL,
    from_user_id   VARCHAR(64),
    from_user_name VARCHAR(128),
    to_user_id     VARCHAR(64),
    to_user_name   VARCHAR(128),
    status         VARCHAR(32) DEFAULT 'pending',
    snapshot       TEXT DEFAULT '{}',
    reason         VARCHAR(512),
    created_at     VARCHAR(32),
    updated_at     VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_lead_handoffs_lead ON lead_handoffs(lead_id);
CREATE INDEX IF NOT EXISTS idx_lead_handoffs_status ON lead_handoffs(status);

COMMENT ON TABLE lead_handoffs IS '线索交接单表：MQL→SQL 交接/确认/退回（交接 #42、确认反馈 #43、退回 #44）';
COMMENT ON COLUMN lead_handoffs.id IS '主键ID';
COMMENT ON COLUMN lead_handoffs.lead_id IS '线索ID';
COMMENT ON COLUMN lead_handoffs.from_user_id IS '交接发起方（SDR/市场）ID';
COMMENT ON COLUMN lead_handoffs.from_user_name IS '交接发起方姓名';
COMMENT ON COLUMN lead_handoffs.to_user_id IS '接收销售ID';
COMMENT ON COLUMN lead_handoffs.to_user_name IS '接收销售姓名';
COMMENT ON COLUMN lead_handoffs.status IS 'pending/accepted/returned/renurtured/closed';
COMMENT ON COLUMN lead_handoffs.snapshot IS '培育历史快照JSON（评分变化/行为/跟进）';
COMMENT ON COLUMN lead_handoffs.reason IS '退回原因（退回必填）';
COMMENT ON COLUMN lead_handoffs.created_at IS '创建时间';
COMMENT ON COLUMN lead_handoffs.updated_at IS '更新时间';
