-- ============================================================
-- 周报月报与会议（14_report_meeting）
-- weekly_reports / monthly_reports / meetings / action_items / communication_plans / communication_records
-- 表数量: 6
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- 贯穿性管理实践：周报/月报 (PRAC-01, PRAC-02)
-- ============================================================

-- 项目周报
CREATE TABLE IF NOT EXISTS weekly_reports (
    id                      VARCHAR(64) PRIMARY KEY,
    project_id              VARCHAR(64) NOT NULL,
    project_name            VARCHAR(256),
    report_period           VARCHAR(16) NOT NULL,         -- "2026-W30"
    week_start              VARCHAR(16),                   -- "2026-07-27"
    week_end                VARCHAR(16),                   -- "2026-08-02"
    status                  VARCHAR(16) DEFAULT 'draft',  -- draft/submitted/reviewed/archived
    summary                 TEXT,                          -- PM填写的总体摘要

    -- 自动聚合数据
    tasks_completed         INT DEFAULT 0,
    tasks_in_progress       INT DEFAULT 0,
    tasks_delayed           INT DEFAULT 0,
    new_tasks               JSONB DEFAULT '[]',           -- ["新增任务标题", ...]
    risks_new               JSONB DEFAULT '[]',
    risks_changed           JSONB DEFAULT '[]',
    issues_new              JSONB DEFAULT '[]',
    issues_unresolved       JSONB DEFAULT '[]',
    milestones_reached      JSONB DEFAULT '[]',
    deliverables_completed  JSONB DEFAULT '[]',
    changes_this_week       JSONB DEFAULT '[]',
    work_hours              DECIMAL(10,1) DEFAULT 0,
    cost_this_week          DECIMAL(14,2) DEFAULT 0,
    budget_consumption_rate DECIMAL(5,2) DEFAULT 0,       -- %

    -- PM手动补充
    plan_for_next_week      TEXT,
    deviation_analysis      TEXT,
    risk_overview           TEXT,
    coordination_needed     TEXT,
    customer_feedback       TEXT,

    -- 审批与元数据
    submitted_by            VARCHAR(64),
    submitted_at            TIMESTAMPTZ,
    reviewed_by             VARCHAR(64),
    reviewed_at             TIMESTAMPTZ,
    review_comment          TEXT,
    is_auto_generated       BOOLEAN DEFAULT FALSE,
    created_at              TIMESTAMPTZ DEFAULT NOW(),
    updated_at              TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_weekly_reports_project ON weekly_reports(project_id);

CREATE INDEX IF NOT EXISTS idx_weekly_reports_period ON weekly_reports(report_period);

CREATE INDEX IF NOT EXISTS idx_weekly_reports_status ON weekly_reports(status);

COMMENT ON TABLE weekly_reports IS '周报表（weekly_reports）';
COMMENT ON COLUMN weekly_reports.id IS '主键ID';
COMMENT ON COLUMN weekly_reports.project_id IS '项目ID';
COMMENT ON COLUMN weekly_reports.project_name IS '项目名称';
COMMENT ON COLUMN weekly_reports.report_period IS '"2026-W30"';
COMMENT ON COLUMN weekly_reports.week_start IS '"2026-07-27"';
COMMENT ON COLUMN weekly_reports.week_end IS '"2026-08-02"';
COMMENT ON COLUMN weekly_reports.status IS 'draft/submitted/reviewed/archived';
COMMENT ON COLUMN weekly_reports.summary IS 'PM填写的总体摘要';
COMMENT ON COLUMN weekly_reports.new_tasks IS '["新增任务标题", ...]';
COMMENT ON COLUMN weekly_reports.risks_new IS '风险新';
COMMENT ON COLUMN weekly_reports.risks_changed IS '风险变更';
COMMENT ON COLUMN weekly_reports.issues_new IS '问题新';
COMMENT ON COLUMN weekly_reports.issues_unresolved IS '问题未解决';
COMMENT ON COLUMN weekly_reports.milestones_reached IS '里程碑达成';
COMMENT ON COLUMN weekly_reports.deliverables_completed IS '交付物完成';
COMMENT ON COLUMN weekly_reports.changes_this_week IS '变更本周';
COMMENT ON COLUMN weekly_reports.work_hours IS '本周工时';
COMMENT ON COLUMN weekly_reports.cost_this_week IS '本周成本';
COMMENT ON COLUMN weekly_reports.budget_consumption_rate IS '百分比(%)';
COMMENT ON COLUMN weekly_reports.plan_for_next_week IS '下周计划';
COMMENT ON COLUMN weekly_reports.deviation_analysis IS '进度偏差分析';
COMMENT ON COLUMN weekly_reports.risk_overview IS '风险概述';
COMMENT ON COLUMN weekly_reports.coordination_needed IS '需上级协调事项';
COMMENT ON COLUMN weekly_reports.customer_feedback IS '客户反馈';
COMMENT ON COLUMN weekly_reports.submitted_by IS '提交人';
COMMENT ON COLUMN weekly_reports.submitted_at IS '提交时间';
COMMENT ON COLUMN weekly_reports.reviewed_by IS '审核人';
COMMENT ON COLUMN weekly_reports.reviewed_at IS '审查时间';
COMMENT ON COLUMN weekly_reports.review_comment IS '审查意见';
COMMENT ON COLUMN weekly_reports.is_auto_generated IS '是否自动生成';
COMMENT ON COLUMN weekly_reports.created_at IS '创建时间';
COMMENT ON COLUMN weekly_reports.updated_at IS '更新时间';
COMMENT ON COLUMN weekly_reports.tasks_completed IS '已完成任务数';
COMMENT ON COLUMN weekly_reports.tasks_in_progress IS '进行中任务数';
COMMENT ON COLUMN weekly_reports.tasks_delayed IS '延期任务数';



-- 项目月报
CREATE TABLE IF NOT EXISTS monthly_reports (
    id                      VARCHAR(64) PRIMARY KEY,
    project_id              VARCHAR(64) NOT NULL,
    project_name            VARCHAR(256),
    report_period           VARCHAR(16) NOT NULL,         -- "2026-07"
    month_start             VARCHAR(16),
    month_end               VARCHAR(16),
    status                  VARCHAR(16) DEFAULT 'draft',  -- draft/submitted/reviewed/archived
    summary                 TEXT,

    -- EVM 挣值分析
    pv                      DECIMAL(14,2) DEFAULT 0,     -- 计划价值
    ev                      DECIMAL(14,2) DEFAULT 0,     -- 挣值
    ac                      DECIMAL(14,2) DEFAULT 0,     -- 实际成本
    cpi                     DECIMAL(6,3) DEFAULT 1,      -- 成本绩效指数
    spi                     DECIMAL(6,3) DEFAULT 1,      -- 进度绩效指数
    eac                     DECIMAL(14,2) DEFAULT 0,     -- 完工估算
    budget_total            DECIMAL(14,2) DEFAULT 0,
    cost_to_date            DECIMAL(14,2) DEFAULT 0,
    budget_consumption_rate DECIMAL(5,2) DEFAULT 0,       -- %

    -- 质量数据
    quality_defects_new     INT DEFAULT 0,
    quality_defects_closed  INT DEFAULT 0,
    quality_defects_open    INT DEFAULT 0,
    quality_defect_density  DECIMAL(5,2),
    quality_test_pass_rate  DECIMAL(5,2),
    quality_rework_rate     DECIMAL(5,2),

    -- 范围变更
    scope_changes_new       INT DEFAULT 0,
    scope_changes_modified  INT DEFAULT 0,
    scope_changes_deleted   INT DEFAULT 0,
    scope_creep_warning     BOOLEAN DEFAULT FALSE,

    -- 自动聚合数据
    tasks_completed         INT DEFAULT 0,
    tasks_in_progress       INT DEFAULT 0,
    tasks_delayed           INT DEFAULT 0,
    milestones_reached      JSONB DEFAULT '[]',
    risks_new               JSONB DEFAULT '[]',
    risks_closed            INT DEFAULT 0,
    top5_risks              JSONB DEFAULT '[]',
    issues_new              INT DEFAULT 0,
    issues_resolved         INT DEFAULT 0,
    issues_unresolved       INT DEFAULT 0,
    work_hours_total        DECIMAL(12,1) DEFAULT 0,
    utilization_rate        DECIMAL(5,2) DEFAULT 0,       -- %

    -- PM手动补充
    schedule_analysis        TEXT,
    cost_analysis            TEXT,
    quality_analysis         TEXT,
    scope_analysis           TEXT,
    risk_analysis            TEXT,
    resource_analysis        TEXT,
    customer_communication   TEXT,
    next_month_plan          TEXT,
    management_recommendations TEXT,

    -- 聚合周报
    weekly_report_ids       JSONB DEFAULT '[]',

    -- 审批与元数据
    submitted_by            VARCHAR(64),
    submitted_at            TIMESTAMPTZ,
    reviewed_by             VARCHAR(64),
    reviewed_at             TIMESTAMPTZ,
    review_comment          TEXT,
    is_auto_generated       BOOLEAN DEFAULT FALSE,
    created_at              TIMESTAMPTZ DEFAULT NOW(),
    updated_at              TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_monthly_reports_project ON monthly_reports(project_id);

CREATE INDEX IF NOT EXISTS idx_monthly_reports_period ON monthly_reports(report_period);

CREATE INDEX IF NOT EXISTS idx_monthly_reports_status ON monthly_reports(status);

COMMENT ON TABLE monthly_reports IS '月报表（monthly_reports）';
COMMENT ON COLUMN monthly_reports.id IS '主键ID';
COMMENT ON COLUMN monthly_reports.project_id IS '项目ID';
COMMENT ON COLUMN monthly_reports.project_name IS '项目名称';
COMMENT ON COLUMN monthly_reports.report_period IS '"2026-07"';
COMMENT ON COLUMN monthly_reports.month_start IS '月开始';
COMMENT ON COLUMN monthly_reports.month_end IS '月结束';
COMMENT ON COLUMN monthly_reports.status IS 'draft/submitted/reviewed/archived';
COMMENT ON COLUMN monthly_reports.summary IS 'PM总体概述';
COMMENT ON COLUMN monthly_reports.pv IS '计划价值';
COMMENT ON COLUMN monthly_reports.ev IS '挣值';
COMMENT ON COLUMN monthly_reports.ac IS '实际成本';
COMMENT ON COLUMN monthly_reports.cpi IS '成本绩效指数';
COMMENT ON COLUMN monthly_reports.spi IS '进度绩效指数';
COMMENT ON COLUMN monthly_reports.eac IS '完工估算';
COMMENT ON COLUMN monthly_reports.budget_total IS '预算总计';
COMMENT ON COLUMN monthly_reports.cost_to_date IS '累计至今成本';
COMMENT ON COLUMN monthly_reports.budget_consumption_rate IS '百分比(%)';
COMMENT ON COLUMN monthly_reports.quality_defect_density IS '质量缺陷密度';
COMMENT ON COLUMN monthly_reports.quality_test_pass_rate IS '质量测试通过率';
COMMENT ON COLUMN monthly_reports.quality_rework_rate IS '质量返工率';
COMMENT ON COLUMN monthly_reports.scope_creep_warning IS '范围蔓延警告';
COMMENT ON COLUMN monthly_reports.milestones_reached IS '里程碑达成';
COMMENT ON COLUMN monthly_reports.risks_new IS '风险新';
COMMENT ON COLUMN monthly_reports.top5_risks IS 'Top5风险';
COMMENT ON COLUMN monthly_reports.work_hours_total IS '工作小时数总计';
COMMENT ON COLUMN monthly_reports.utilization_rate IS '百分比(%)';
COMMENT ON COLUMN monthly_reports.schedule_analysis IS '日程分析';
COMMENT ON COLUMN monthly_reports.cost_analysis IS '成本分析';
COMMENT ON COLUMN monthly_reports.quality_analysis IS '质量分析';
COMMENT ON COLUMN monthly_reports.scope_analysis IS '范围分析';
COMMENT ON COLUMN monthly_reports.risk_analysis IS '风险分析';
COMMENT ON COLUMN monthly_reports.resource_analysis IS '资源分析';
COMMENT ON COLUMN monthly_reports.customer_communication IS '客户沟通';
COMMENT ON COLUMN monthly_reports.next_month_plan IS '下一个月计划';
COMMENT ON COLUMN monthly_reports.management_recommendations IS '管理建议';
COMMENT ON COLUMN monthly_reports.weekly_report_ids IS '周举报ID列表(JSON)';
COMMENT ON COLUMN monthly_reports.submitted_by IS '提交人';
COMMENT ON COLUMN monthly_reports.submitted_at IS '提交时间';
COMMENT ON COLUMN monthly_reports.reviewed_by IS '审核人';
COMMENT ON COLUMN monthly_reports.reviewed_at IS '审查时间';
COMMENT ON COLUMN monthly_reports.review_comment IS '审查意见';
COMMENT ON COLUMN monthly_reports.is_auto_generated IS '是否自动生成';
COMMENT ON COLUMN monthly_reports.created_at IS '创建时间';
COMMENT ON COLUMN monthly_reports.updated_at IS '更新时间';
COMMENT ON COLUMN monthly_reports.quality_defects_new IS '新增缺陷数';
COMMENT ON COLUMN monthly_reports.quality_defects_closed IS '已关闭缺陷数';
COMMENT ON COLUMN monthly_reports.quality_defects_open IS '未关闭缺陷数';
COMMENT ON COLUMN monthly_reports.scope_changes_new IS '新增范围变更数';
COMMENT ON COLUMN monthly_reports.scope_changes_modified IS '修改范围变更数';
COMMENT ON COLUMN monthly_reports.scope_changes_deleted IS '删除范围变更数';
COMMENT ON COLUMN monthly_reports.tasks_completed IS '已完成任务数';
COMMENT ON COLUMN monthly_reports.tasks_in_progress IS '进行中任务数';
COMMENT ON COLUMN monthly_reports.tasks_delayed IS '延期任务数';
COMMENT ON COLUMN monthly_reports.risks_closed IS '已关闭风险数';
COMMENT ON COLUMN monthly_reports.issues_new IS '新增问题数';
COMMENT ON COLUMN monthly_reports.issues_resolved IS '已解决问题数';
COMMENT ON COLUMN monthly_reports.issues_unresolved IS '未解决问题数';



-- ============================================================
-- 贯穿性管理实践：会议管理 (PRAC-04) - meetings
-- ============================================================
CREATE TABLE IF NOT EXISTS meetings (
    id                      VARCHAR(64) PRIMARY KEY,
    project_id              VARCHAR(64) NOT NULL,
    project_name            VARCHAR(256),
    type                    VARCHAR(32) DEFAULT 'weekly',
    title                   VARCHAR(512) NOT NULL,
    schedule_date           DATE,
    start_time              VARCHAR(8),
    end_time                VARCHAR(8),
    location                VARCHAR(256),
    online_link             VARCHAR(512),

    agenda                  JSONB DEFAULT '[]',
    participants            JSONB DEFAULT '[]',

    host_id                 VARCHAR(64),
    host_name               VARCHAR(128),
    recorded_by_id          VARCHAR(64),
    recorded_by_name        VARCHAR(128),

    discussion_summary      TEXT,
    key_conclusions         TEXT,

    decisions               JSONB DEFAULT '[]',

    related_tasks           JSONB DEFAULT '[]',
    related_risks           JSONB DEFAULT '[]',
    related_issues          JSONB DEFAULT '[]',

    status                  VARCHAR(16) DEFAULT 'scheduled',
    is_repeating            BOOLEAN DEFAULT FALSE,
    recurrence_rule         VARCHAR(64),

    reminder15_min          BOOLEAN DEFAULT TRUE,
    reminder1_day           BOOLEAN DEFAULT TRUE,

    created_at              TIMESTAMPTZ DEFAULT NOW(),
    updated_at              TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_meetings_project ON meetings(project_id);

CREATE INDEX IF NOT EXISTS idx_meetings_type ON meetings(type);

CREATE INDEX IF NOT EXISTS idx_meetings_schedule ON meetings(schedule_date);

CREATE INDEX IF NOT EXISTS idx_meetings_status ON meetings(status);

COMMENT ON TABLE meetings IS '会议表（meetings）';
COMMENT ON COLUMN meetings.id IS '主键ID';
COMMENT ON COLUMN meetings.project_id IS '项目ID';
COMMENT ON COLUMN meetings.project_name IS '项目名称';
COMMENT ON COLUMN meetings.type IS 'daily_standup/weekly/monthly_review/milestone_review/requirement_review/design_review/ccb/risk_review/retrospective/customer_comm/other';
COMMENT ON COLUMN meetings.title IS '标题';
COMMENT ON COLUMN meetings.schedule_date IS '"2026-08-05"';
COMMENT ON COLUMN meetings.start_time IS '"09:00"';
COMMENT ON COLUMN meetings.end_time IS '"10:00"';
COMMENT ON COLUMN meetings.location IS '线下地点';
COMMENT ON COLUMN meetings.online_link IS '线上链接';
COMMENT ON COLUMN meetings.agenda IS '议程列表(JSON)';
COMMENT ON COLUMN meetings.participants IS '参与人列表(JSON)';
COMMENT ON COLUMN meetings.host_id IS '主持人';
COMMENT ON COLUMN meetings.host_name IS '主持人名称';
COMMENT ON COLUMN meetings.recorded_by_id IS '记录人';
COMMENT ON COLUMN meetings.recorded_by_name IS '记录人名称';
COMMENT ON COLUMN meetings.discussion_summary IS '讨论摘要';
COMMENT ON COLUMN meetings.key_conclusions IS '主要结论';
COMMENT ON COLUMN meetings.decisions IS '决议列表(JSON)';
COMMENT ON COLUMN meetings.related_tasks IS '相关任务';
COMMENT ON COLUMN meetings.related_risks IS '相关风险';
COMMENT ON COLUMN meetings.related_issues IS '相关问题';
COMMENT ON COLUMN meetings.status IS 'scheduled/in_progress/completed/canceled';
COMMENT ON COLUMN meetings.is_repeating IS '是否重复会议';
COMMENT ON COLUMN meetings.recurrence_rule IS '重复规则(RRULE格式)';
COMMENT ON COLUMN meetings.reminder15_min IS '会前15分钟提醒';
COMMENT ON COLUMN meetings.reminder1_day IS '会前1天提醒';
COMMENT ON COLUMN meetings.created_at IS '创建时间';
COMMENT ON COLUMN meetings.updated_at IS '更新时间';



-- ============================================================
-- 贯穿性管理实践：行动项 (PRAC-04) - action_items
-- ============================================================
CREATE TABLE IF NOT EXISTS action_items (
    id              VARCHAR(64) PRIMARY KEY,
    meeting_id      VARCHAR(64) NOT NULL,
    project_id      VARCHAR(64) NOT NULL,
    meeting_type    VARCHAR(32),
    meeting_title   VARCHAR(512),

    title           VARCHAR(512) NOT NULL,
    description     TEXT,

    assigned_to     VARCHAR(64),
    assigned_name   VARCHAR(128),
    due_date        DATE,
    priority        VARCHAR(8) DEFAULT 'medium',

    status          VARCHAR(16) DEFAULT 'pending',
    completed_at    TIMESTAMPTZ,
    verified_by     VARCHAR(64),
    verified_at     TIMESTAMPTZ,
    result_note     TEXT,

    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_action_items_meeting ON action_items(meeting_id);

CREATE INDEX IF NOT EXISTS idx_action_items_project ON action_items(project_id);

CREATE INDEX IF NOT EXISTS idx_action_items_assignee ON action_items(assigned_to);

CREATE INDEX IF NOT EXISTS idx_action_items_due ON action_items(due_date);

CREATE INDEX IF NOT EXISTS idx_action_items_status ON action_items(status);

COMMENT ON TABLE action_items IS '会议行动项表（action_items）';
COMMENT ON COLUMN action_items.id IS '主键ID';
COMMENT ON COLUMN action_items.meeting_id IS '会议ID';
COMMENT ON COLUMN action_items.project_id IS '项目ID';
COMMENT ON COLUMN action_items.meeting_type IS '会议类型';
COMMENT ON COLUMN action_items.meeting_title IS '会议标题';
COMMENT ON COLUMN action_items.title IS '标题';
COMMENT ON COLUMN action_items.description IS '描述';
COMMENT ON COLUMN action_items.assigned_to IS '负责人ID';
COMMENT ON COLUMN action_items.assigned_name IS '分配名称';
COMMENT ON COLUMN action_items.due_date IS '"2026-08-10"';
COMMENT ON COLUMN action_items.priority IS 'high/medium/low';
COMMENT ON COLUMN action_items.status IS 'pending/in_progress/completed/deferred';
COMMENT ON COLUMN action_items.completed_at IS '完成时间';
COMMENT ON COLUMN action_items.verified_by IS '验证人';
COMMENT ON COLUMN action_items.verified_at IS '验证时间';
COMMENT ON COLUMN action_items.result_note IS '完成说明';
COMMENT ON COLUMN action_items.created_at IS '创建时间';
COMMENT ON COLUMN action_items.updated_at IS '更新时间';



-- ============================================================
-- 贯穿性管理实践：沟通管理计划 (PRAC-11) - communication_plans
-- ============================================================
CREATE TABLE IF NOT EXISTS communication_plans (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    project_name    VARCHAR(256),

    subject         VARCHAR(256) NOT NULL,
    frequency       VARCHAR(32) NOT NULL,
    method          VARCHAR(64) NOT NULL,
    participants    VARCHAR(512),
    owner           VARCHAR(64),
    owner_name      VARCHAR(128),
    deliverable     VARCHAR(256),
    distribution    VARCHAR(512),

    is_active       BOOLEAN DEFAULT TRUE,
    notes           TEXT,
    sort_order      INT DEFAULT 0,

    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_comm_plans_project ON communication_plans(project_id);

CREATE INDEX IF NOT EXISTS idx_comm_plans_frequency ON communication_plans(frequency);

CREATE INDEX IF NOT EXISTS idx_comm_plans_active ON communication_plans(is_active);

COMMENT ON TABLE communication_plans IS '沟通计划表（communication_plans）';
COMMENT ON COLUMN communication_plans.id IS '主键ID';
COMMENT ON COLUMN communication_plans.project_id IS '项目ID';
COMMENT ON COLUMN communication_plans.project_name IS '项目名称';
COMMENT ON COLUMN communication_plans.subject IS '沟通事项';
COMMENT ON COLUMN communication_plans.frequency IS '频率: daily/weekly/biweekly/monthly/milestone/on_demand';
COMMENT ON COLUMN communication_plans.method IS '方式: meeting/email/im/phone/document/system_notice';
COMMENT ON COLUMN communication_plans.participants IS '参与人描述';
COMMENT ON COLUMN communication_plans.owner IS '负责人ID';
COMMENT ON COLUMN communication_plans.owner_name IS '负责人名称';
COMMENT ON COLUMN communication_plans.deliverable IS '产出物';
COMMENT ON COLUMN communication_plans.distribution IS '分发对象';
COMMENT ON COLUMN communication_plans.is_active IS '是否有效';
COMMENT ON COLUMN communication_plans.notes IS '备注';
COMMENT ON COLUMN communication_plans.created_at IS '创建时间';
COMMENT ON COLUMN communication_plans.updated_at IS '更新时间';
COMMENT ON COLUMN communication_plans.sort_order IS '排序号';



-- ============================================================
-- 贯穿性管理实践：沟通记录 (PRAC-11) - communication_records
-- ============================================================
CREATE TABLE IF NOT EXISTS communication_records (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    project_name    VARCHAR(256),
    comm_plan_id    VARCHAR(64),

    subject         VARCHAR(512) NOT NULL,
    event_date      TIMESTAMPTZ,
    method          VARCHAR(32),

    participants    JSONB DEFAULT '[]',

    content         TEXT,
    conclusion      TEXT,
    customer_feedback TEXT,

    inline_actions  JSONB DEFAULT '[]',

    recorded_by     VARCHAR(64),
    recorded_name   VARCHAR(128),
    next_steps      TEXT,

    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_comm_records_project ON communication_records(project_id);

CREATE INDEX IF NOT EXISTS idx_comm_records_plan ON communication_records(comm_plan_id);

CREATE INDEX IF NOT EXISTS idx_comm_records_date ON communication_records(event_date);

COMMENT ON TABLE communication_records IS '沟通记录表（communication_records）';
COMMENT ON COLUMN communication_records.id IS '主键ID';
COMMENT ON COLUMN communication_records.project_id IS '项目ID';
COMMENT ON COLUMN communication_records.project_name IS '项目名称';
COMMENT ON COLUMN communication_records.comm_plan_id IS '关联沟通计划';
COMMENT ON COLUMN communication_records.subject IS '主题';
COMMENT ON COLUMN communication_records.event_date IS '"2026-08-05T14:00"';
COMMENT ON COLUMN communication_records.method IS 'meeting/call/email/im/onsite/other';
COMMENT ON COLUMN communication_records.participants IS '参与人列表(JSON)';
COMMENT ON COLUMN communication_records.content IS '沟通内容';
COMMENT ON COLUMN communication_records.conclusion IS '沟通结论';
COMMENT ON COLUMN communication_records.customer_feedback IS '客户反馈';
COMMENT ON COLUMN communication_records.inline_actions IS '行内行动';
COMMENT ON COLUMN communication_records.recorded_by IS '记录人';
COMMENT ON COLUMN communication_records.recorded_name IS '记录名称';
COMMENT ON COLUMN communication_records.next_steps IS '下一步计划';
COMMENT ON COLUMN communication_records.created_at IS '创建时间';
COMMENT ON COLUMN communication_records.updated_at IS '更新时间';


