-- ============================================================
-- 客户管理（04_customer）
-- customers / visit_records / visit_plans / customer_cares
-- 表数量: 4
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- Table: customers
-- ============================================================
CREATE TABLE IF NOT EXISTS customers (
    id            VARCHAR(64) PRIMARY KEY,
    name          VARCHAR(256) NOT NULL,
    type          VARCHAR(32),
    industry      VARCHAR(128),
    industry_sub  VARCHAR(128),
    region        VARCHAR(64),
    owner         VARCHAR(128),
    owner_id      VARCHAR(64),
    level         VARCHAR(16),
    tier          VARCHAR(16),
    website       VARCHAR(512),
    phone         VARCHAR(32),
    source        VARCHAR(128),
    credit_code        VARCHAR(32),
    legal_person       VARCHAR(64),
    registered_capital VARCHAR(64),
    establish_date     VARCHAR(32),
    reg_status         VARCHAR(16),
    reg_source         VARCHAR(16),
    health_score  INTEGER DEFAULT 0,
    completeness  INTEGER DEFAULT 0,
    lifecycle_stage VARCHAR(16),
    tags          JSONB DEFAULT '[]',
    completed_fields JSONB DEFAULT '[]',
    merge_source_id  VARCHAR(64),
    merged_at        VARCHAR(32),
    contacts      JSONB DEFAULT '[]',
    follow_ups    JSONB DEFAULT '[]',
    cust_number        VARCHAR(32),
    departments        JSONB DEFAULT '[]',
    business_insight   JSONB DEFAULT '{}',
    contact_relations  JSONB DEFAULT '[]',
    clv_value          DECIMAL(14,2) DEFAULT 0,
    clv_level          VARCHAR(8),
    churn_risk         VARCHAR(8) DEFAULT 'none',
    churn_signals      JSONB DEFAULT '[]',
    health_alerted_at  VARCHAR(32),
    created_at    VARCHAR(32),
    updated_at    VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_customers_owner_id ON customers(owner_id);

CREATE INDEX IF NOT EXISTS idx_customers_cust_number ON customers(cust_number);

COMMENT ON TABLE customers IS '客户主数据表：客户档案与工商信息（customers）';
COMMENT ON COLUMN customers.id IS '主键ID';
COMMENT ON COLUMN customers.name IS '名称';
COMMENT ON COLUMN customers.type IS '类型';
COMMENT ON COLUMN customers.industry IS '行业';
COMMENT ON COLUMN customers.industry_sub IS '二级行业';
COMMENT ON COLUMN customers.region IS '区域';
COMMENT ON COLUMN customers.owner IS '负责人姓名';
COMMENT ON COLUMN customers.owner_id IS '负责人ID';
COMMENT ON COLUMN customers.level IS 'A/B/C/D strategic/key/normal/small';
COMMENT ON COLUMN customers.tier IS '客户层级：strategic/key/normal/small';
COMMENT ON COLUMN customers.website IS '官网';
COMMENT ON COLUMN customers.phone IS '联系电话';
COMMENT ON COLUMN customers.source IS '客户来源（从线索转化时记录）';
COMMENT ON COLUMN customers.credit_code IS '统一社会信用代码（工商补全）';
COMMENT ON COLUMN customers.legal_person IS '法定代表人';
COMMENT ON COLUMN customers.registered_capital IS '注册资本';
COMMENT ON COLUMN customers.establish_date IS '成立日期';
COMMENT ON COLUMN customers.reg_status IS '经营状态：存续/注销等';
COMMENT ON COLUMN customers.reg_source IS '补全来源：dictionary/rule/manual';
COMMENT ON COLUMN customers.health_score IS '健康度评分';
COMMENT ON COLUMN customers.completeness IS '档案完善度0-100';
COMMENT ON COLUMN customers.lifecycle_stage IS '生命周期：potential/new/growth/mature/decline/lost';
COMMENT ON COLUMN customers.tags IS '标签列表(JSON)';
COMMENT ON COLUMN customers.completed_fields IS '已补全字段列表(JSON)';
COMMENT ON COLUMN customers.merge_source_id IS '合并来源客户ID';
COMMENT ON COLUMN customers.merged_at IS '合并时间';
COMMENT ON COLUMN customers.contacts IS '联系人列表(JSON)';
COMMENT ON COLUMN customers.follow_ups IS '跟进记录(JSON)';
COMMENT ON COLUMN customers.cust_number IS '客户编号 CUS-YYYYMMDD-XXX';
COMMENT ON COLUMN customers.departments IS '组织架构部门树(JSON): [{id,name,parent_id,key_contacts}]';
COMMENT ON COLUMN customers.business_insight IS '业务理解(JSON): 业务模式/痛点/目标/匹配度';
COMMENT ON COLUMN customers.contact_relations IS '联系人关系边(JSON): [{from,to,type,note}]';
COMMENT ON COLUMN customers.clv_value IS '客户终身价值CLV';
COMMENT ON COLUMN customers.clv_level IS '价值分层: high/mid/low';
COMMENT ON COLUMN customers.churn_risk IS '流失风险: none/yellow/red';
COMMENT ON COLUMN customers.churn_signals IS '已触发流失信号列表(JSON)';
COMMENT ON COLUMN customers.health_alerted_at IS '最近健康度预警时间（7天窗口幂等，A11-05）';
COMMENT ON COLUMN customers.created_at IS '创建时间';
COMMENT ON COLUMN customers.updated_at IS '更新时间';



-- ============================================================
-- 客户拜访记录
-- ============================================================

CREATE TABLE IF NOT EXISTS visit_records (
    id              VARCHAR(64) PRIMARY KEY,
    customer_id     VARCHAR(64) NOT NULL,
    customer_name   VARCHAR(256),
    date            VARCHAR(32) NOT NULL,
    type            VARCHAR(32) DEFAULT 'visit',   -- visit/meeting/call/demo
    purpose         VARCHAR(512),
    participants    VARCHAR(512),                  -- 逗号分隔的参与人
    content         TEXT,
    feedback        VARCHAR(1024),
    next_step       VARCHAR(512),
    next_date       VARCHAR(32),
    location        VARCHAR(256),
    gps_lat         VARCHAR(32),                   -- 签到纬度
    gps_lng         VARCHAR(32),                   -- 签到经度
    photos          JSONB DEFAULT '[]',
    opportunity_id  VARCHAR(64),                   -- 关联商机
    owner_id        VARCHAR(64),
    owner           VARCHAR(128),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_visit_records_customer ON visit_records(customer_id);

CREATE INDEX IF NOT EXISTS idx_visit_records_owner ON visit_records(owner_id);

COMMENT ON TABLE visit_records IS '客户拜访记录表：拜访签到、内容与反馈（visit_records）';
COMMENT ON COLUMN visit_records.id IS '主键ID';
COMMENT ON COLUMN visit_records.customer_id IS '客户ID';
COMMENT ON COLUMN visit_records.customer_name IS '客户名称';
COMMENT ON COLUMN visit_records.date IS '日期';
COMMENT ON COLUMN visit_records.type IS 'visit/meeting/call/demo';
COMMENT ON COLUMN visit_records.purpose IS '目的';
COMMENT ON COLUMN visit_records.participants IS '逗号分隔的参与人';
COMMENT ON COLUMN visit_records.content IS '内容';
COMMENT ON COLUMN visit_records.feedback IS '反馈';
COMMENT ON COLUMN visit_records.next_step IS '下一个步骤';
COMMENT ON COLUMN visit_records.next_date IS '下次日期';
COMMENT ON COLUMN visit_records.location IS '地点';
COMMENT ON COLUMN visit_records.gps_lat IS '签到纬度';
COMMENT ON COLUMN visit_records.gps_lng IS '签到经度';
COMMENT ON COLUMN visit_records.photos IS '照片列表(JSON)';
COMMENT ON COLUMN visit_records.opportunity_id IS '关联商机';
COMMENT ON COLUMN visit_records.owner_id IS '负责人ID';
COMMENT ON COLUMN visit_records.owner IS '负责人姓名';
COMMENT ON COLUMN visit_records.created_at IS '创建时间';
COMMENT ON COLUMN visit_records.updated_at IS '更新时间';



-- ============================================================
-- 客户拜访计划（2026-08-03 新增）
-- ============================================================

CREATE TABLE IF NOT EXISTS visit_plans (
    id                 VARCHAR(64) PRIMARY KEY,
    customer_id        VARCHAR(64) NOT NULL,
    customer_name      VARCHAR(256),
    title              VARCHAR(256) NOT NULL,
    planned_date       VARCHAR(32) NOT NULL,
    planned_time       VARCHAR(16),
    type               VARCHAR(32) DEFAULT 'visit',
    purpose            VARCHAR(512),
    attendee_ids       JSONB DEFAULT '[]',
    customer_contacts  JSONB DEFAULT '[]',
    location           VARCHAR(256),
    agenda             TEXT,
    status             VARCHAR(32) DEFAULT 'planned',
    approval_status    VARCHAR(32),
    approver_id        VARCHAR(64),
    approver_name      VARCHAR(128),
    approved_at        VARCHAR(32),
    visit_record_id    VARCHAR(64),
    opportunity_id     VARCHAR(64),
    owner_id           VARCHAR(64),
    owner              VARCHAR(128),
    remark             TEXT,
    visit_remind_sent  BOOLEAN DEFAULT FALSE,
    created_at         VARCHAR(32),
    updated_at         VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_visit_plan_customer ON visit_plans(customer_id);

CREATE INDEX IF NOT EXISTS idx_visit_plan_date ON visit_plans(planned_date);

CREATE INDEX IF NOT EXISTS idx_visit_plan_status ON visit_plans(status);

COMMENT ON TABLE visit_plans IS '客户拜访计划表：拜访计划与审批（visit_plans）';
COMMENT ON COLUMN visit_plans.id IS '主键ID';
COMMENT ON COLUMN visit_plans.customer_id IS '客户ID';
COMMENT ON COLUMN visit_plans.customer_name IS '客户名称';
COMMENT ON COLUMN visit_plans.title IS '拜访主题';
COMMENT ON COLUMN visit_plans.planned_date IS '计划日期';
COMMENT ON COLUMN visit_plans.planned_time IS '计划时间段';
COMMENT ON COLUMN visit_plans.type IS 'visit/meeting/demo/inspection';
COMMENT ON COLUMN visit_plans.purpose IS '拜访目的';
COMMENT ON COLUMN visit_plans.attendee_ids IS '参会人ID列表(JSON)';
COMMENT ON COLUMN visit_plans.customer_contacts IS '客户联系人';
COMMENT ON COLUMN visit_plans.location IS '地点';
COMMENT ON COLUMN visit_plans.agenda IS '议程';
COMMENT ON COLUMN visit_plans.status IS 'planned/approved/ongoing/completed/cancelled';
COMMENT ON COLUMN visit_plans.approval_status IS 'pending/approved/rejected';
COMMENT ON COLUMN visit_plans.approver_id IS '审批人ID';
COMMENT ON COLUMN visit_plans.approver_name IS '审批人姓名';
COMMENT ON COLUMN visit_plans.approved_at IS '批准时间';
COMMENT ON COLUMN visit_plans.visit_record_id IS '关联的实际拜访记录';
COMMENT ON COLUMN visit_plans.opportunity_id IS '商机ID';
COMMENT ON COLUMN visit_plans.owner_id IS '负责人ID';
COMMENT ON COLUMN visit_plans.owner IS '负责人姓名';
COMMENT ON COLUMN visit_plans.remark IS '备注';
COMMENT ON COLUMN visit_plans.visit_remind_sent IS '已发送到期前提醒（留存调度器幂等标记，#452）';
COMMENT ON COLUMN visit_plans.created_at IS '创建时间';
COMMENT ON COLUMN visit_plans.updated_at IS '更新时间';



-- ============================================================
-- 客户关怀（2026-08-03 新增）
-- ============================================================

CREATE TABLE IF NOT EXISTS customer_cares (
    id              VARCHAR(64) PRIMARY KEY,
    customer_id     VARCHAR(64) NOT NULL,
    customer_name   VARCHAR(256),
    contact_id      VARCHAR(64),
    contact_name    VARCHAR(128),
    care_type       VARCHAR(32) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    planned_date    VARCHAR(32) NOT NULL,
    completed_date  VARCHAR(32),
    status          VARCHAR(32) DEFAULT 'pending',
    priority        VARCHAR(16) DEFAULT 'normal',
    owner_id        VARCHAR(64),
    owner           VARCHAR(128),
    result          TEXT,
    feedback        TEXT,
    recurring_type  VARCHAR(16),
    recurring_rule  VARCHAR(128),
    remark          TEXT,
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_care_customer ON customer_cares(customer_id);

CREATE INDEX IF NOT EXISTS idx_care_date ON customer_cares(planned_date);

CREATE INDEX IF NOT EXISTS idx_care_status ON customer_cares(status);

CREATE INDEX IF NOT EXISTS idx_care_type ON customer_cares(care_type);

COMMENT ON TABLE customer_cares IS '客户关怀任务表：关怀活动计划与执行（customer_cares）';
COMMENT ON COLUMN customer_cares.id IS '主键ID';
COMMENT ON COLUMN customer_cares.customer_id IS '客户ID';
COMMENT ON COLUMN customer_cares.customer_name IS '客户名称';
COMMENT ON COLUMN customer_cares.contact_id IS '关联联系人';
COMMENT ON COLUMN customer_cares.contact_name IS '联系人姓名';
COMMENT ON COLUMN customer_cares.care_type IS 'festival/birthday/visit/event/anniversary/custom';
COMMENT ON COLUMN customer_cares.title IS '标题';
COMMENT ON COLUMN customer_cares.description IS '描述';
COMMENT ON COLUMN customer_cares.planned_date IS '计划日期';
COMMENT ON COLUMN customer_cares.completed_date IS '完成日期';
COMMENT ON COLUMN customer_cares.status IS 'pending/in_progress/completed/cancelled';
COMMENT ON COLUMN customer_cares.priority IS 'low/normal/high';
COMMENT ON COLUMN customer_cares.owner_id IS '负责人ID';
COMMENT ON COLUMN customer_cares.owner IS '负责人姓名';
COMMENT ON COLUMN customer_cares.result IS '执行结果';
COMMENT ON COLUMN customer_cares.feedback IS '客户反馈';
COMMENT ON COLUMN customer_cares.recurring_type IS 'none/yearly/monthly/weekly';
COMMENT ON COLUMN customer_cares.recurring_rule IS '例如 "每年春节前7天"';
COMMENT ON COLUMN customer_cares.remark IS '备注';
COMMENT ON COLUMN customer_cares.created_at IS '创建时间';
COMMENT ON COLUMN customer_cares.updated_at IS '更新时间';



-- ============================================================
-- 客户团队成员（2026-08-04 新增，事项#58 客户团队组建）
-- ============================================================
CREATE TABLE IF NOT EXISTS customer_team_members (
    id           VARCHAR(64) PRIMARY KEY,
    customer_id  VARCHAR(64) NOT NULL,
    user_id      VARCHAR(64) NOT NULL,
    user_name    VARCHAR(128),
    role         VARCHAR(32) NOT NULL,
    joined_at    VARCHAR(32),
    created_at   VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_cust_team_customer ON customer_team_members(customer_id);

CREATE INDEX IF NOT EXISTS idx_cust_team_user ON customer_team_members(user_id);

COMMENT ON TABLE customer_team_members IS '客户团队成员表：战略/重点客户跨职能团队（customer_team_members）';
COMMENT ON COLUMN customer_team_members.id IS '主键ID';
COMMENT ON COLUMN customer_team_members.customer_id IS '客户ID';
COMMENT ON COLUMN customer_team_members.user_id IS '成员用户ID';
COMMENT ON COLUMN customer_team_members.user_name IS '成员姓名';
COMMENT ON COLUMN customer_team_members.role IS '团队角色: sales/presales/delivery/customer_success';
COMMENT ON COLUMN customer_team_members.joined_at IS '加入时间';
COMMENT ON COLUMN customer_team_members.created_at IS '创建时间';



-- ============================================================
-- 客户分群规则（2026-08-04 新增，事项#82 客户分群）
-- ============================================================
CREATE TABLE IF NOT EXISTS customer_segments (
    id              VARCHAR(64) PRIMARY KEY,
    name            VARCHAR(128) NOT NULL,
    description     TEXT,
    rules           JSONB DEFAULT '[]',
    member_count    INTEGER DEFAULT 0,
    strategy        TEXT,
    created_by      VARCHAR(64),
    created_by_name VARCHAR(128),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);

COMMENT ON TABLE customer_segments IS '客户分群表：分群规则定义与成员统计（customer_segments）';
COMMENT ON COLUMN customer_segments.id IS '主键ID';
COMMENT ON COLUMN customer_segments.name IS '分群名称';
COMMENT ON COLUMN customer_segments.description IS '分群描述';
COMMENT ON COLUMN customer_segments.rules IS '分群规则(JSON): [{field,op,value}]，field=industry/tier/lifecycle_stage/health_score/tags/level';
COMMENT ON COLUMN customer_segments.member_count IS '最近求值的成员数';
COMMENT ON COLUMN customer_segments.strategy IS '分群策略（差异化服务/营销）';
COMMENT ON COLUMN customer_segments.created_by IS '创建人ID';
COMMENT ON COLUMN customer_segments.created_by_name IS '创建人姓名';
COMMENT ON COLUMN customer_segments.created_at IS '创建时间';
COMMENT ON COLUMN customer_segments.updated_at IS '更新时间';



-- ============================================================
-- 客户挽留计划（增量5 留存闭环 CS-01，#458）
-- ============================================================
CREATE TABLE IF NOT EXISTS retention_plans (
    id              VARCHAR(64) PRIMARY KEY,
    customer_id     VARCHAR(64) NOT NULL,
    plan_name       VARCHAR(256) NOT NULL,
    churn_signal    VARCHAR(64),            -- 触发信号（来自churn_signals）
    measures        JSONB DEFAULT '[]',     -- [{measure, owner, dueDate, done}]
    status          VARCHAR(16) DEFAULT 'open', -- open/in_progress/won_back/cancelled
    owner_id        VARCHAR(64),
    start_date      VARCHAR(32),
    end_date        VARCHAR(32),
    effect          TEXT,                   -- 效果评估
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_retention_plans_customer ON retention_plans(customer_id);

CREATE INDEX IF NOT EXISTS idx_retention_plans_status ON retention_plans(status);

COMMENT ON TABLE retention_plans IS '客户挽留计划表：流失预警触发的挽留措施与效果跟踪（retention_plans）';
COMMENT ON COLUMN retention_plans.id IS '主键ID';
COMMENT ON COLUMN retention_plans.customer_id IS '客户ID';
COMMENT ON COLUMN retention_plans.plan_name IS '挽留计划名称';
COMMENT ON COLUMN retention_plans.churn_signal IS '触发流失信号（如low_health/no_followup_90d）';
COMMENT ON COLUMN retention_plans.measures IS '挽留措施列表(JSON): [{measure, owner, dueDate, done}]';
COMMENT ON COLUMN retention_plans.status IS 'open/in_progress/won_back(挽留成功)/cancelled';
COMMENT ON COLUMN retention_plans.owner_id IS '负责人ID';
COMMENT ON COLUMN retention_plans.start_date IS '开始日期';
COMMENT ON COLUMN retention_plans.end_date IS '结束日期';
COMMENT ON COLUMN retention_plans.effect IS '效果评估';
COMMENT ON COLUMN retention_plans.created_at IS '创建时间';
COMMENT ON COLUMN retention_plans.updated_at IS '更新时间';


