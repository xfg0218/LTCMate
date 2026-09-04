-- ============================================================
-- 商机管理（06_opportunity）
-- opportunities / bant / 评分 / 竞争 / 协同 / 阶段历史 / 关单 / 跟进 / 资源 / 需求 / 预测 / 评审会 / 收入预测
-- 表数量: 13
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- Table: opportunities
-- ============================================================
CREATE TABLE IF NOT EXISTS opportunities (
    id              VARCHAR(64) PRIMARY KEY,
    opp_number      VARCHAR(20) UNIQUE,
    name            VARCHAR(256) NOT NULL,
    customer_id     VARCHAR(64),
    customer_name   VARCHAR(256),
    amount          INTEGER DEFAULT 0,
    stage           VARCHAR(32),
    probability     INTEGER DEFAULT 0,
    owner           VARCHAR(128),
    owner_id        VARCHAR(64),
    opp_type        VARCHAR(16) DEFAULT 'new',
    source_channel  VARCHAR(32) DEFAULT 'direct',
    source_partner  VARCHAR(256),
    source_bid_ref  VARCHAR(64),
    source_lead_id  VARCHAR(64),
    product_lines   JSONB DEFAULT '[]',
    need_overview   TEXT,
    opp_grade       VARCHAR(4) DEFAULT 'C',
    win_rate_sys    DECIMAL(5,2) DEFAULT 10.00,
    win_rate_manual DECIMAL(5,2),
    weighted_amount DECIMAL(12,2) DEFAULT 0,
    tech_feasibility VARCHAR(16) DEFAULT 'pending',
    delivery_feasibility VARCHAR(16) DEFAULT 'pending',
    resource_feasibility VARCHAR(16) DEFAULT 'pending',
    feasibility_conclusion VARCHAR(16),
    value_rating    VARCHAR(4),
    is_key_opp      BOOLEAN DEFAULT FALSE,
    is_select_opp   BOOLEAN DEFAULT FALSE,
    contact_ids     JSONB DEFAULT '[]',
    collaborator_ids JSONB DEFAULT '[]',
    estimated_close_date VARCHAR(32),
    closed_at       VARCHAR(32),
    close_type      VARCHAR(16),
    close_reason    TEXT,
    won_competitor_id VARCHAR(64),
    stage_entered_at VARCHAR(32),
    stage_days      INTEGER DEFAULT 0,
    last_activity_at VARCHAR(32),
    notes           TEXT,
    partner_id      VARCHAR(64),
    dup_confirmed   BOOLEAN DEFAULT FALSE,
    stall_alert_level VARCHAR(8) DEFAULT 'none',
    est_gross_margin DECIMAL(5,2),
    strategic_value VARCHAR(8),
    derivative_value TEXT,
    battle_strategy TEXT,
    customer_budget DECIMAL(14,2),
    budget_source   VARCHAR(32),
    price_sensitivity VARCHAR(8),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_opportunities_opp_number ON opportunities(opp_number);

CREATE INDEX IF NOT EXISTS idx_opportunities_customer_id ON opportunities(customer_id);

CREATE INDEX IF NOT EXISTS idx_opportunities_stage ON opportunities(stage);

CREATE INDEX IF NOT EXISTS idx_opportunities_owner_id ON opportunities(owner_id);

CREATE INDEX IF NOT EXISTS idx_opportunities_opp_type ON opportunities(opp_type);

CREATE INDEX IF NOT EXISTS idx_opportunities_opp_grade ON opportunities(opp_grade);

COMMENT ON TABLE opportunities IS '商机主数据表：阶段、概率、赢率与关单（opportunities）';
COMMENT ON COLUMN opportunities.id IS '主键ID';
COMMENT ON COLUMN opportunities.opp_number IS '商机编号';
COMMENT ON COLUMN opportunities.name IS '名称';
COMMENT ON COLUMN opportunities.customer_id IS '客户ID';
COMMENT ON COLUMN opportunities.customer_name IS '客户名称';
COMMENT ON COLUMN opportunities.amount IS '金额';
COMMENT ON COLUMN opportunities.stage IS '阶段';
COMMENT ON COLUMN opportunities.probability IS '赢率(百分比)';
COMMENT ON COLUMN opportunities.owner IS '负责人姓名';
COMMENT ON COLUMN opportunities.owner_id IS '负责人ID';
COMMENT ON COLUMN opportunities.opp_type IS '商机类型';
COMMENT ON COLUMN opportunities.source_channel IS '来源渠道';
COMMENT ON COLUMN opportunities.source_partner IS '来源合作伙伴';
COMMENT ON COLUMN opportunities.source_bid_ref IS '来源投标项目引用';
COMMENT ON COLUMN opportunities.source_lead_id IS '来源线索ID';
COMMENT ON COLUMN opportunities.product_lines IS '产品线列表(JSON)';
COMMENT ON COLUMN opportunities.need_overview IS '需求概述';
COMMENT ON COLUMN opportunities.opp_grade IS '商机等级';
COMMENT ON COLUMN opportunities.win_rate_sys IS '系统赢率(百分比)';
COMMENT ON COLUMN opportunities.win_rate_manual IS '人工赢率(百分比)';
COMMENT ON COLUMN opportunities.weighted_amount IS '加权金额';
COMMENT ON COLUMN opportunities.tech_feasibility IS '技术可行性';
COMMENT ON COLUMN opportunities.delivery_feasibility IS '交付可行性';
COMMENT ON COLUMN opportunities.resource_feasibility IS '资源可行性';
COMMENT ON COLUMN opportunities.feasibility_conclusion IS '可行性结论';
COMMENT ON COLUMN opportunities.value_rating IS '价值评级';
COMMENT ON COLUMN opportunities.is_key_opp IS '是否重点商机';
COMMENT ON COLUMN opportunities.is_select_opp IS '是否精选商机';
COMMENT ON COLUMN opportunities.contact_ids IS '联系人ID列表(JSON)';
COMMENT ON COLUMN opportunities.collaborator_ids IS '协作人ID列表(JSON)';
COMMENT ON COLUMN opportunities.estimated_close_date IS '预计关单日期';
COMMENT ON COLUMN opportunities.closed_at IS '关单时间';
COMMENT ON COLUMN opportunities.close_type IS '关单类型';
COMMENT ON COLUMN opportunities.close_reason IS '关单原因';
COMMENT ON COLUMN opportunities.won_competitor_id IS '赢单竞争对手ID';
COMMENT ON COLUMN opportunities.stage_entered_at IS '进入当前阶段时间';
COMMENT ON COLUMN opportunities.stage_days IS '阶段停留天数';
COMMENT ON COLUMN opportunities.last_activity_at IS '最近动态时间';
COMMENT ON COLUMN opportunities.notes IS '备注';
COMMENT ON COLUMN opportunities.partner_id IS '关联合作伙伴ID（事项#119）';
COMMENT ON COLUMN opportunities.dup_confirmed IS '查重后用户确认非重复（事项#94）';
COMMENT ON COLUMN opportunities.stall_alert_level IS '阶段停留预警级别: none/yellow/orange/red（事项#108）';
COMMENT ON COLUMN opportunities.est_gross_margin IS '预估毛利率%（事项#103）';
COMMENT ON COLUMN opportunities.strategic_value IS '战略价值: high/mid/low（事项#103）';
COMMENT ON COLUMN opportunities.derivative_value IS '衍生价值说明（事项#103）';
COMMENT ON COLUMN opportunities.battle_strategy IS '作战地图赢单策略（事项#121）';
COMMENT ON COLUMN opportunities.customer_budget IS '客户预算金额（事项#180 客户预算摸底）';
COMMENT ON COLUMN opportunities.budget_source IS '预算来源: direct客户直说/bid_file招标文件/history历史参考/industry行业基准/indirect间接了解（事项#180）';
COMMENT ON COLUMN opportunities.price_sensitivity IS '价格敏感度: high/mid/low（事项#180）';
COMMENT ON COLUMN opportunities.created_at IS '创建时间';
COMMENT ON COLUMN opportunities.updated_at IS '更新时间';



-- ============================================================
-- Table: bant_assessments
-- ============================================================
CREATE TABLE IF NOT EXISTS bant_assessments (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    budget_score    INTEGER DEFAULT 1,
    authority_score INTEGER DEFAULT 1,
    need_score      INTEGER DEFAULT 1,
    timeline_score  INTEGER DEFAULT 1,
    total_score     INTEGER DEFAULT 4,
    budget_note     TEXT,
    authority_note  TEXT,
    need_note       TEXT,
    timeline_note   TEXT,
    assessed_by     VARCHAR(128),
    assessed_at     VARCHAR(32),
    created_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_bant_opp_id ON bant_assessments(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_bant_assessed_at ON bant_assessments(assessed_at);

COMMENT ON TABLE bant_assessments IS '商机 BANT 资质评估表（bant_assessments）';
COMMENT ON COLUMN bant_assessments.id IS '主键ID';
COMMENT ON COLUMN bant_assessments.opportunity_id IS '商机ID';
COMMENT ON COLUMN bant_assessments.budget_score IS '预算评分';
COMMENT ON COLUMN bant_assessments.authority_score IS '权限评分';
COMMENT ON COLUMN bant_assessments.need_score IS '需要评分';
COMMENT ON COLUMN bant_assessments.timeline_score IS '时间线评分';
COMMENT ON COLUMN bant_assessments.total_score IS '总计评分';
COMMENT ON COLUMN bant_assessments.budget_note IS '预算备注';
COMMENT ON COLUMN bant_assessments.authority_note IS '权限备注';
COMMENT ON COLUMN bant_assessments.need_note IS '需要备注';
COMMENT ON COLUMN bant_assessments.timeline_note IS '时间线备注';
COMMENT ON COLUMN bant_assessments.assessed_by IS '评估操作人';
COMMENT ON COLUMN bant_assessments.assessed_at IS '评估时间';
COMMENT ON COLUMN bant_assessments.created_at IS '创建时间';



-- ============================================================
-- Table: opportunity_scores
-- ============================================================
CREATE TABLE IF NOT EXISTS opportunity_scores (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    total_score     DECIMAL(5,2) DEFAULT 0,
    customer_value  DECIMAL(5,2) DEFAULT 0,
    amount_score    DECIMAL(5,2) DEFAULT 0,
    competition     DECIMAL(5,2) DEFAULT 0,
    solution_match  DECIMAL(5,2) DEFAULT 0,
    feasibility     DECIMAL(5,2) DEFAULT 0,
    payment_risk    DECIMAL(5,2) DEFAULT 0,
    calc_time       VARCHAR(32),
    note            TEXT,
    created_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_opp_scores_opp_id ON opportunity_scores(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_opp_scores_calc_time ON opportunity_scores(calc_time);

COMMENT ON TABLE opportunity_scores IS '商机评分表（opportunity_scores）';
COMMENT ON COLUMN opportunity_scores.id IS '主键ID';
COMMENT ON COLUMN opportunity_scores.opportunity_id IS '商机ID';
COMMENT ON COLUMN opportunity_scores.total_score IS '总计评分';
COMMENT ON COLUMN opportunity_scores.customer_value IS '客户价值';
COMMENT ON COLUMN opportunity_scores.amount_score IS '金额评分';
COMMENT ON COLUMN opportunity_scores.competition IS '竞争情况';
COMMENT ON COLUMN opportunity_scores.solution_match IS '方案匹配';
COMMENT ON COLUMN opportunity_scores.feasibility IS '可行性';
COMMENT ON COLUMN opportunity_scores.payment_risk IS '回款风险';
COMMENT ON COLUMN opportunity_scores.calc_time IS '计算时间';
COMMENT ON COLUMN opportunity_scores.note IS '备注';
COMMENT ON COLUMN opportunity_scores.created_at IS '创建时间';



-- ============================================================
-- Table: opportunity_competitors
-- ============================================================
CREATE TABLE IF NOT EXISTS opportunity_competitors (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    competitor_name VARCHAR(256) NOT NULL,
    competitor_product VARCHAR(256),
    estimated_price DECIMAL(12,2),
    price_level     VARCHAR(8) DEFAULT 'mid',
    our_standing    VARCHAR(16) DEFAULT 'unknown',
    our_advantage   TEXT,
    our_disadvantage TEXT,
    strategy        TEXT,
    win_rate        INTEGER DEFAULT 0,
    status          VARCHAR(16) DEFAULT 'active',
    is_winner       BOOLEAN DEFAULT FALSE,
    covered_contacts JSONB DEFAULT '[]',
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_opp_comp_opp_id ON opportunity_competitors(opportunity_id);

COMMENT ON TABLE opportunity_competitors IS '商机竞争对手表（opportunity_competitors）';
COMMENT ON COLUMN opportunity_competitors.id IS '主键ID';
COMMENT ON COLUMN opportunity_competitors.opportunity_id IS '商机ID';
COMMENT ON COLUMN opportunity_competitors.competitor_name IS '竞争对手名称';
COMMENT ON COLUMN opportunity_competitors.competitor_product IS '竞争对手产品';
COMMENT ON COLUMN opportunity_competitors.estimated_price IS '预计单价';
COMMENT ON COLUMN opportunity_competitors.price_level IS '价格水平: high/mid/low';
COMMENT ON COLUMN opportunity_competitors.our_standing IS '我方竞争地位';
COMMENT ON COLUMN opportunity_competitors.our_advantage IS '我方优势';
COMMENT ON COLUMN opportunity_competitors.our_disadvantage IS '我方劣势';
COMMENT ON COLUMN opportunity_competitors.strategy IS '策略';
COMMENT ON COLUMN opportunity_competitors.win_rate IS '历史赢率(百分比)';
COMMENT ON COLUMN opportunity_competitors.status IS '竞争对手状态: active/inactive';
COMMENT ON COLUMN opportunity_competitors.is_winner IS '是否中标方';
COMMENT ON COLUMN opportunity_competitors.covered_contacts IS '该竞品覆盖的联系人姓名列表(JSON)（事项#121 作战地图）';
COMMENT ON COLUMN opportunity_competitors.created_at IS '创建时间';
COMMENT ON COLUMN opportunity_competitors.updated_at IS '更新时间';



-- ============================================================
-- Table: opportunity_collaboration
-- ============================================================
CREATE TABLE IF NOT EXISTS opportunity_collaboration (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    user_id         VARCHAR(64) NOT NULL,
    user_name       VARCHAR(128),
    role            VARCHAR(32) NOT NULL,
    joined_at       VARCHAR(32),
    created_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_opp_collab_opp_id ON opportunity_collaboration(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_opp_collab_user_id ON opportunity_collaboration(user_id);

COMMENT ON TABLE opportunity_collaboration IS '商机协同表：跨部门协作人（opportunity_collaboration）';
COMMENT ON COLUMN opportunity_collaboration.id IS '主键ID';
COMMENT ON COLUMN opportunity_collaboration.opportunity_id IS '商机ID';
COMMENT ON COLUMN opportunity_collaboration.user_id IS '用户ID';
COMMENT ON COLUMN opportunity_collaboration.user_name IS '用户名称';
COMMENT ON COLUMN opportunity_collaboration.role IS '角色';
COMMENT ON COLUMN opportunity_collaboration.joined_at IS '加入时间';
COMMENT ON COLUMN opportunity_collaboration.created_at IS '创建时间';



-- ============================================================
-- Table: opportunity_stage_history
-- ============================================================
CREATE TABLE IF NOT EXISTS opportunity_stage_history (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    from_stage      VARCHAR(32),
    to_stage        VARCHAR(32) NOT NULL,
    reason          TEXT,
    evidence        JSONB DEFAULT '[]',
    next_plan       TEXT,
    operator_id     VARCHAR(64),
    operator_name   VARCHAR(128),
    operated_at     VARCHAR(32),
    created_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_opp_stage_hist_opp_id ON opportunity_stage_history(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_opp_stage_hist_operated_at ON opportunity_stage_history(operated_at);

COMMENT ON TABLE opportunity_stage_history IS '商机阶段变更历史表（opportunity_stage_history）';
COMMENT ON COLUMN opportunity_stage_history.id IS '主键ID';
COMMENT ON COLUMN opportunity_stage_history.opportunity_id IS '商机ID';
COMMENT ON COLUMN opportunity_stage_history.from_stage IS '从阶段';
COMMENT ON COLUMN opportunity_stage_history.to_stage IS '至阶段';
COMMENT ON COLUMN opportunity_stage_history.reason IS '原因';
COMMENT ON COLUMN opportunity_stage_history.evidence IS '阶段佐证材料';
COMMENT ON COLUMN opportunity_stage_history.next_plan IS '下一个计划';
COMMENT ON COLUMN opportunity_stage_history.operator_id IS '操作人ID';
COMMENT ON COLUMN opportunity_stage_history.operator_name IS '操作人姓名';
COMMENT ON COLUMN opportunity_stage_history.operated_at IS '操作时间';
COMMENT ON COLUMN opportunity_stage_history.created_at IS '创建时间';



-- ============================================================
-- Table: opportunity_close_records
-- ============================================================
CREATE TABLE IF NOT EXISTS opportunity_close_records (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    close_type      VARCHAR(16) NOT NULL,
    close_reason    TEXT,
    final_amount    DECIMAL(12,2),
    won_competitor_id VARCHAR(64),
    won_competitor_name VARCHAR(256),
    competitor_price  DECIMAL(12,2),
    gap_analysis    TEXT,
    lessons_learned TEXT,
    improvement     TEXT,
    closed_by       VARCHAR(128),
    closed_at       VARCHAR(32),
    created_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_opp_close_opp_id ON opportunity_close_records(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_opp_close_type ON opportunity_close_records(close_type);

COMMENT ON TABLE opportunity_close_records IS '商机关单记录表（opportunity_close_records）';
COMMENT ON COLUMN opportunity_close_records.id IS '主键ID';
COMMENT ON COLUMN opportunity_close_records.opportunity_id IS '商机ID';
COMMENT ON COLUMN opportunity_close_records.close_type IS '关单类型';
COMMENT ON COLUMN opportunity_close_records.close_reason IS '关单原因';
COMMENT ON COLUMN opportunity_close_records.final_amount IS '最终金额';
COMMENT ON COLUMN opportunity_close_records.won_competitor_id IS '赢单竞争对手ID';
COMMENT ON COLUMN opportunity_close_records.won_competitor_name IS '赢单竞争对手名称';
COMMENT ON COLUMN opportunity_close_records.competitor_price IS '竞争对手报价';
COMMENT ON COLUMN opportunity_close_records.gap_analysis IS '差距分析';
COMMENT ON COLUMN opportunity_close_records.lessons_learned IS '经验教训';
COMMENT ON COLUMN opportunity_close_records.improvement IS '改进';
COMMENT ON COLUMN opportunity_close_records.closed_by IS '关闭人';
COMMENT ON COLUMN opportunity_close_records.closed_at IS '关单时间';
COMMENT ON COLUMN opportunity_close_records.created_at IS '创建时间';



-- ============================================================
-- Table: opportunity_follow_ups
-- ============================================================
CREATE TABLE IF NOT EXISTS opportunity_follow_ups (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    follow_type     VARCHAR(16) NOT NULL,
    participants    VARCHAR(512),
    content         TEXT,
    customer_feedback TEXT,
    next_action     TEXT,
    next_follow_time VARCHAR(32),
    attachments     JSONB DEFAULT '[]',
    contact_ids     JSONB DEFAULT '[]',
    sentiment       VARCHAR(16),
    created_by      VARCHAR(128),
    created_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_opp_fu_opp_id ON opportunity_follow_ups(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_opp_fu_created_at ON opportunity_follow_ups(created_at);

COMMENT ON TABLE opportunity_follow_ups IS '商机跟进记录表（opportunity_follow_ups）';
COMMENT ON COLUMN opportunity_follow_ups.id IS '主键ID';
COMMENT ON COLUMN opportunity_follow_ups.opportunity_id IS '商机ID';
COMMENT ON COLUMN opportunity_follow_ups.follow_type IS '关注类型';
COMMENT ON COLUMN opportunity_follow_ups.participants IS '参与人列表(JSON)';
COMMENT ON COLUMN opportunity_follow_ups.content IS '内容';
COMMENT ON COLUMN opportunity_follow_ups.customer_feedback IS '客户反馈';
COMMENT ON COLUMN opportunity_follow_ups.next_action IS '下一个行动';
COMMENT ON COLUMN opportunity_follow_ups.next_follow_time IS '下一个关注时间';
COMMENT ON COLUMN opportunity_follow_ups.attachments IS '附件';
COMMENT ON COLUMN opportunity_follow_ups.contact_ids IS '联系人ID列表(JSON)';
COMMENT ON COLUMN opportunity_follow_ups.sentiment IS '客户情绪倾向';
COMMENT ON COLUMN opportunity_follow_ups.created_by IS '创建人';
COMMENT ON COLUMN opportunity_follow_ups.created_at IS '创建时间';



-- ============================================================
-- Table: opportunity_resources
-- ============================================================
CREATE TABLE IF NOT EXISTS opportunity_resources (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    resource_type   VARCHAR(32) NOT NULL,
    resource_desc   TEXT,
    assignee_id     VARCHAR(64),
    assignee_name   VARCHAR(128),
    status          VARCHAR(16) DEFAULT 'requested',
    start_date      VARCHAR(32),
    end_date        VARCHAR(32),
    hours           DECIMAL(8,1) DEFAULT 0,
    note            TEXT,
    briefing        TEXT,
    outcome         TEXT,
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_opp_res_opp_id ON opportunity_resources(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_opp_res_assignee ON opportunity_resources(assignee_id);

COMMENT ON TABLE opportunity_resources IS '商机资源需求表：售前/交付资源申请（opportunity_resources）';
COMMENT ON COLUMN opportunity_resources.id IS '主键ID';
COMMENT ON COLUMN opportunity_resources.opportunity_id IS '商机ID';
COMMENT ON COLUMN opportunity_resources.resource_type IS '资源类型';
COMMENT ON COLUMN opportunity_resources.resource_desc IS '资源描述';
COMMENT ON COLUMN opportunity_resources.assignee_id IS '处理人ID';
COMMENT ON COLUMN opportunity_resources.assignee_name IS '处理人姓名';
COMMENT ON COLUMN opportunity_resources.status IS '状态';
COMMENT ON COLUMN opportunity_resources.start_date IS '开始日期';
COMMENT ON COLUMN opportunity_resources.end_date IS '结束日期';
COMMENT ON COLUMN opportunity_resources.hours IS '小时数';
COMMENT ON COLUMN opportunity_resources.note IS '备注';
COMMENT ON COLUMN opportunity_resources.briefing IS '管理层支持简报/专家背景材料（事项#117/#118）';
COMMENT ON COLUMN opportunity_resources.outcome IS '参与结果记录（事项#117/#118）';
COMMENT ON COLUMN opportunity_resources.created_at IS '创建时间';
COMMENT ON COLUMN opportunity_resources.updated_at IS '更新时间';



-- ============================================================
-- Table: requirements
-- ============================================================
CREATE TABLE IF NOT EXISTS requirements (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    req_number      VARCHAR(20),
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    req_type        VARCHAR(32) DEFAULT 'functional',
    module          VARCHAR(128),
    priority        VARCHAR(8) DEFAULT 'could',
    complexity      VARCHAR(8) DEFAULT 'medium',
    risk_level      VARCHAR(8) DEFAULT 'low',
    feasibility     VARCHAR(8) DEFAULT 'pending',
    source          VARCHAR(256),
    status          VARCHAR(16) DEFAULT 'draft',
    sort_order      INTEGER DEFAULT 0,
    note            TEXT,
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_reqs_opp_id ON requirements(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_reqs_priority ON requirements(priority);

CREATE INDEX IF NOT EXISTS idx_reqs_type ON requirements(req_type);

COMMENT ON TABLE requirements IS '商机需求表：客户需求条目（requirements）';
COMMENT ON COLUMN requirements.id IS '主键ID';
COMMENT ON COLUMN requirements.opportunity_id IS '商机ID';
COMMENT ON COLUMN requirements.req_number IS '需求编号';
COMMENT ON COLUMN requirements.title IS '标题';
COMMENT ON COLUMN requirements.description IS '描述';
COMMENT ON COLUMN requirements.req_type IS '需求类型';
COMMENT ON COLUMN requirements.module IS '模块';
COMMENT ON COLUMN requirements.priority IS '优先级';
COMMENT ON COLUMN requirements.complexity IS '复杂度';
COMMENT ON COLUMN requirements.risk_level IS '风险等级';
COMMENT ON COLUMN requirements.feasibility IS '可行性';
COMMENT ON COLUMN requirements.source IS '来源';
COMMENT ON COLUMN requirements.status IS '状态';
COMMENT ON COLUMN requirements.sort_order IS '排序排序';
COMMENT ON COLUMN requirements.note IS '备注';
COMMENT ON COLUMN requirements.created_at IS '创建时间';
COMMENT ON COLUMN requirements.updated_at IS '更新时间';



-- ============================================================
-- Table: opportunity_predictions
-- ============================================================
CREATE TABLE IF NOT EXISTS opportunity_predictions (
    id              VARCHAR(64) PRIMARY KEY,
    period          VARCHAR(16) NOT NULL,
    opportunity_id  VARCHAR(64),
    weighted_amount DECIMAL(12,2),
    target_amount   DECIMAL(12,2),
    achieved_rate   DECIMAL(5,2),
    accuracy_rate   DECIMAL(5,2),
    note            TEXT,
    created_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_opp_pred_period ON opportunity_predictions(period);

COMMENT ON TABLE opportunity_predictions IS '商机业绩预测表（opportunity_predictions）';
COMMENT ON COLUMN opportunity_predictions.id IS '主键ID';
COMMENT ON COLUMN opportunity_predictions.period IS '期间';
COMMENT ON COLUMN opportunity_predictions.opportunity_id IS '商机ID';
COMMENT ON COLUMN opportunity_predictions.weighted_amount IS '加权金额';
COMMENT ON COLUMN opportunity_predictions.target_amount IS '目标金额';
COMMENT ON COLUMN opportunity_predictions.achieved_rate IS '达成率';
COMMENT ON COLUMN opportunity_predictions.accuracy_rate IS '准确率';
COMMENT ON COLUMN opportunity_predictions.note IS '备注';
COMMENT ON COLUMN opportunity_predictions.created_at IS '创建时间';



-- ============================================================
-- Done
-- ============================================================

-- ============================================================
-- 商机评审会与收入预测（2026-08-03 新增）
-- ============================================================

-- opportunity_reviews 商机评审会表
CREATE TABLE IF NOT EXISTS opportunity_reviews (
    id              VARCHAR(64) PRIMARY KEY,
    title           VARCHAR(256) NOT NULL,
    period          VARCHAR(16),
    review_date     VARCHAR(32),
    organizer       VARCHAR(128),
    organizer_id    VARCHAR(64),
    attendee_ids    JSONB DEFAULT '[]',
    opportunity_ids JSONB DEFAULT '[]',
    status          VARCHAR(32) DEFAULT 'draft',
    summary         TEXT,
    decisions       JSONB DEFAULT '[]',
    remark          TEXT,
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_opp_review_status ON opportunity_reviews(status);

CREATE INDEX IF NOT EXISTS idx_opp_review_period ON opportunity_reviews(period);

COMMENT ON TABLE opportunity_reviews IS '商机评审会表：评审决策记录（opportunity_reviews）';
COMMENT ON COLUMN opportunity_reviews.id IS '主键ID';
COMMENT ON COLUMN opportunity_reviews.title IS '评审会主题';
COMMENT ON COLUMN opportunity_reviews.period IS '周期 (2026-08 / 2026-W32)';
COMMENT ON COLUMN opportunity_reviews.review_date IS '评审日期';
COMMENT ON COLUMN opportunity_reviews.organizer IS '组织者';
COMMENT ON COLUMN opportunity_reviews.organizer_id IS '组织者ID';
COMMENT ON COLUMN opportunity_reviews.attendee_ids IS '参会人ID列表(JSON)';
COMMENT ON COLUMN opportunity_reviews.opportunity_ids IS '商机ID列表(JSON)';
COMMENT ON COLUMN opportunity_reviews.status IS 'draft/scheduled/in_progress/completed/cancelled';
COMMENT ON COLUMN opportunity_reviews.summary IS '评审总结';
COMMENT ON COLUMN opportunity_reviews.decisions IS '决议列表(JSON)';
COMMENT ON COLUMN opportunity_reviews.remark IS '备注';
COMMENT ON COLUMN opportunity_reviews.created_at IS '创建时间';
COMMENT ON COLUMN opportunity_reviews.updated_at IS '更新时间';



-- revenue_forecasts 收入预测表
CREATE TABLE IF NOT EXISTS revenue_forecasts (
    id               VARCHAR(64) PRIMARY KEY,
    period           VARCHAR(16) NOT NULL,
    forecast_type    VARCHAR(32) DEFAULT 'monthly',
    commit_amount    DECIMAL(14,2) DEFAULT 0,
    best_case_amount DECIMAL(14,2) DEFAULT 0,
    pipeline_amount  DECIMAL(14,2) DEFAULT 0,
    weighted_amount  DECIMAL(14,2) DEFAULT 0,
    target_amount    DECIMAL(14,2) DEFAULT 0,
    closed_amount    DECIMAL(14,2) DEFAULT 0,
    owner_id         VARCHAR(64),
    owner_name       VARCHAR(128),
    note             TEXT,
    created_at       VARCHAR(32),
    updated_at       VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_rev_forecast_period ON revenue_forecasts(period);

CREATE INDEX IF NOT EXISTS idx_rev_forecast_owner ON revenue_forecasts(owner_id);

COMMENT ON TABLE revenue_forecasts IS '收入预测表：按月度/季度的收入预测（revenue_forecasts）';
COMMENT ON COLUMN revenue_forecasts.id IS '主键ID';
COMMENT ON COLUMN revenue_forecasts.period IS '2026-08 / 2026-Q3';
COMMENT ON COLUMN revenue_forecasts.forecast_type IS 'monthly/quarterly';
COMMENT ON COLUMN revenue_forecasts.commit_amount IS '承诺金额（高概率）';
COMMENT ON COLUMN revenue_forecasts.best_case_amount IS '最佳情况';
COMMENT ON COLUMN revenue_forecasts.pipeline_amount IS '管道总额';
COMMENT ON COLUMN revenue_forecasts.weighted_amount IS '加权金额';
COMMENT ON COLUMN revenue_forecasts.target_amount IS '目标金额';
COMMENT ON COLUMN revenue_forecasts.closed_amount IS '已关闭金额';
COMMENT ON COLUMN revenue_forecasts.owner_id IS '为空表示全公司';
COMMENT ON COLUMN revenue_forecasts.owner_name IS '负责人名称';
COMMENT ON COLUMN revenue_forecasts.note IS '备注';
COMMENT ON COLUMN revenue_forecasts.created_at IS '创建时间';
COMMENT ON COLUMN revenue_forecasts.updated_at IS '更新时间';



-- ============================================================
-- 行动任务（2026-08-04 新增，事项#111 下一步行动；#84 挽留任务共用）
-- ============================================================
CREATE TABLE IF NOT EXISTS action_tasks (
    id              VARCHAR(64) PRIMARY KEY,
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    source          VARCHAR(32) DEFAULT 'manual',
    opportunity_id  VARCHAR(64),
    customer_id     VARCHAR(64),
    assignee_id     VARCHAR(64),
    assignee_name   VARCHAR(128),
    due_date        VARCHAR(32),
    status          VARCHAR(16) DEFAULT 'open',
    result          TEXT,
    created_by      VARCHAR(64),
    created_by_name VARCHAR(128),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_action_tasks_opp ON action_tasks(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_action_tasks_customer ON action_tasks(customer_id);

CREATE INDEX IF NOT EXISTS idx_action_tasks_assignee ON action_tasks(assignee_id);

CREATE INDEX IF NOT EXISTS idx_action_tasks_status ON action_tasks(status);

COMMENT ON TABLE action_tasks IS '行动任务表：跟进/预警/评审产生的可指派任务（action_tasks）';
COMMENT ON COLUMN action_tasks.id IS '主键ID';
COMMENT ON COLUMN action_tasks.title IS '任务标题';
COMMENT ON COLUMN action_tasks.description IS '任务描述';
COMMENT ON COLUMN action_tasks.source IS '来源: manual/follow_up/churn/review/lost_analysis';
COMMENT ON COLUMN action_tasks.opportunity_id IS '关联商机ID';
COMMENT ON COLUMN action_tasks.customer_id IS '关联客户ID';
COMMENT ON COLUMN action_tasks.assignee_id IS '负责人ID';
COMMENT ON COLUMN action_tasks.assignee_name IS '负责人姓名';
COMMENT ON COLUMN action_tasks.due_date IS '截止日期';
COMMENT ON COLUMN action_tasks.status IS 'open/in_progress/done/cancelled';
COMMENT ON COLUMN action_tasks.result IS '完成结果';
COMMENT ON COLUMN action_tasks.created_by IS '创建人ID';
COMMENT ON COLUMN action_tasks.created_by_name IS '创建人姓名';
COMMENT ON COLUMN action_tasks.created_at IS '创建时间';
COMMENT ON COLUMN action_tasks.updated_at IS '更新时间';



-- ============================================================
-- 合作伙伴（2026-08-04 新增，事项#119 合作伙伴协同）
-- ============================================================
CREATE TABLE IF NOT EXISTS partners (
    id              VARCHAR(64) PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    type            VARCHAR(32) DEFAULT 'integrator',
    contact_name    VARCHAR(128),
    phone           VARCHAR(32),
    email           VARCHAR(128),
    commission_rate DECIMAL(5,2) DEFAULT 0,
    note            TEXT,
    status          VARCHAR(16) DEFAULT 'active',
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);

COMMENT ON TABLE partners IS '合作伙伴表：集成商/ISV/渠道伙伴档案（partners）';
COMMENT ON COLUMN partners.id IS '主键ID';
COMMENT ON COLUMN partners.name IS '伙伴名称';
COMMENT ON COLUMN partners.type IS '类型: integrator/isv/channel';
COMMENT ON COLUMN partners.contact_name IS '联系人';
COMMENT ON COLUMN partners.phone IS '电话';
COMMENT ON COLUMN partners.email IS '邮箱';
COMMENT ON COLUMN partners.commission_rate IS '默认分成比例%';
COMMENT ON COLUMN partners.note IS '备注';
COMMENT ON COLUMN partners.status IS 'active/inactive';
COMMENT ON COLUMN partners.created_at IS '创建时间';
COMMENT ON COLUMN partners.updated_at IS '更新时间';



-- ============================================================
-- 伙伴分成记录（2026-08-04 新增，事项#119 赢单分成级联）
-- ============================================================
CREATE TABLE IF NOT EXISTS partner_commissions (
    id              VARCHAR(64) PRIMARY KEY,
    partner_id      VARCHAR(64) NOT NULL,
    opportunity_id  VARCHAR(64) NOT NULL,
    opportunity_name VARCHAR(256),
    amount          DECIMAL(14,2) DEFAULT 0,
    rate            DECIMAL(5,2) DEFAULT 0,
    status          VARCHAR(16) DEFAULT 'pending',
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_partner_comm_partner ON partner_commissions(partner_id);

CREATE INDEX IF NOT EXISTS idx_partner_comm_opp ON partner_commissions(opportunity_id);

COMMENT ON TABLE partner_commissions IS '伙伴分成表：赢单自动生成的分成记录（partner_commissions）';
COMMENT ON COLUMN partner_commissions.id IS '主键ID';
COMMENT ON COLUMN partner_commissions.partner_id IS '伙伴ID';
COMMENT ON COLUMN partner_commissions.opportunity_id IS '商机ID';
COMMENT ON COLUMN partner_commissions.opportunity_name IS '商机名称';
COMMENT ON COLUMN partner_commissions.amount IS '分成金额';
COMMENT ON COLUMN partner_commissions.rate IS '分成比例%';
COMMENT ON COLUMN partner_commissions.status IS 'pending/paid';
COMMENT ON COLUMN partner_commissions.created_at IS '创建时间';
COMMENT ON COLUMN partner_commissions.updated_at IS '更新时间';


