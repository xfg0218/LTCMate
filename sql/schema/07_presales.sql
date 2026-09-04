-- ============================================================
-- 售前管理（07_presales）
-- presales_tasks / presales_work_hours / presales_research_tasks /
-- presales_research_records / solutions / demos / poc_projects /
-- poc_issues / tech_exchanges / tech_questions
-- 表数量: 10
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- Table: presales_tasks
-- ============================================================
CREATE TABLE IF NOT EXISTS presales_tasks (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    task_type       VARCHAR(32) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    priority        VARCHAR(8) DEFAULT 'normal',
    assignee_id     VARCHAR(64),
    assignee_name   VARCHAR(128),
    status          VARCHAR(16) DEFAULT 'pending',
    due_date        VARCHAR(32),
    completed_at    VARCHAR(32),
    deliverables    JSONB DEFAULT '[]',
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_ps_tasks_opp_id ON presales_tasks(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_ps_tasks_assignee ON presales_tasks(assignee_id);

CREATE INDEX IF NOT EXISTS idx_ps_tasks_status ON presales_tasks(status);

COMMENT ON TABLE presales_tasks IS '售前任务表（presales_tasks）';
COMMENT ON COLUMN presales_tasks.id IS '主键ID';
COMMENT ON COLUMN presales_tasks.opportunity_id IS '商机ID';
COMMENT ON COLUMN presales_tasks.task_type IS '任务类型';
COMMENT ON COLUMN presales_tasks.title IS '标题';
COMMENT ON COLUMN presales_tasks.description IS '描述';
COMMENT ON COLUMN presales_tasks.priority IS '优先级';
COMMENT ON COLUMN presales_tasks.assignee_id IS '处理人ID';
COMMENT ON COLUMN presales_tasks.assignee_name IS '处理人姓名';
COMMENT ON COLUMN presales_tasks.status IS '状态';
COMMENT ON COLUMN presales_tasks.due_date IS '截止日期';
COMMENT ON COLUMN presales_tasks.completed_at IS '完成时间';
COMMENT ON COLUMN presales_tasks.deliverables IS '交付物';
COMMENT ON COLUMN presales_tasks.created_at IS '创建时间';
COMMENT ON COLUMN presales_tasks.updated_at IS '更新时间';



-- ============================================================
-- Table: presales_work_hours
-- ============================================================
CREATE TABLE IF NOT EXISTS presales_work_hours (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    user_id         VARCHAR(64) NOT NULL,
    user_name       VARCHAR(128),
    work_type       VARCHAR(32) NOT NULL,
    hours           DECIMAL(5,1) DEFAULT 0,
    description     TEXT,
    work_date       VARCHAR(32),
    status          VARCHAR(16) DEFAULT 'draft',
    approved_by     VARCHAR(128),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_ps_hours_opp_id ON presales_work_hours(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_ps_hours_user_id ON presales_work_hours(user_id);

CREATE INDEX IF NOT EXISTS idx_ps_hours_work_date ON presales_work_hours(work_date);

COMMENT ON TABLE presales_work_hours IS '售前工时表（presales_work_hours）';
COMMENT ON COLUMN presales_work_hours.id IS '主键ID';
COMMENT ON COLUMN presales_work_hours.opportunity_id IS '商机ID';
COMMENT ON COLUMN presales_work_hours.user_id IS '用户ID';
COMMENT ON COLUMN presales_work_hours.user_name IS '用户名称';
COMMENT ON COLUMN presales_work_hours.work_type IS '工作类型';
COMMENT ON COLUMN presales_work_hours.hours IS '小时数';
COMMENT ON COLUMN presales_work_hours.description IS '描述';
COMMENT ON COLUMN presales_work_hours.work_date IS '工作日期';
COMMENT ON COLUMN presales_work_hours.status IS '状态';
COMMENT ON COLUMN presales_work_hours.approved_by IS '审批人';
COMMENT ON COLUMN presales_work_hours.created_at IS '创建时间';
COMMENT ON COLUMN presales_work_hours.updated_at IS '更新时间';



-- ============================================================
-- Table: presales_research_tasks（事项#122 调研准备）
-- ============================================================
CREATE TABLE IF NOT EXISTS presales_research_tasks (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    customer_id     VARCHAR(64),
    title           VARCHAR(256) NOT NULL,
    research_type   VARCHAR(32) DEFAULT 'interview',
    background      TEXT,
    outline         TEXT,
    planned_at      VARCHAR(32),
    location        VARCHAR(256),
    participants    JSONB DEFAULT '[]',
    status          VARCHAR(16) DEFAULT 'pending',
    assignee_id     VARCHAR(64),
    assignee_name   VARCHAR(128),
    completed_at    VARCHAR(32),
    note            TEXT,
    created_by      VARCHAR(128),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_ps_research_tasks_opp ON presales_research_tasks(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_ps_research_tasks_status ON presales_research_tasks(status);

COMMENT ON TABLE presales_research_tasks IS '售前调研任务表：关联商机的调研任务单（事项#122）（presales_research_tasks）';
COMMENT ON COLUMN presales_research_tasks.id IS '主键ID';
COMMENT ON COLUMN presales_research_tasks.opportunity_id IS '商机ID';
COMMENT ON COLUMN presales_research_tasks.customer_id IS '客户ID';
COMMENT ON COLUMN presales_research_tasks.title IS '调研任务标题';
COMMENT ON COLUMN presales_research_tasks.research_type IS '调研方式: interview访谈/onsite现场/questionnaire问卷/remote远程';
COMMENT ON COLUMN presales_research_tasks.background IS '客户背景汇总';
COMMENT ON COLUMN presales_research_tasks.outline IS '调研提纲';
COMMENT ON COLUMN presales_research_tasks.planned_at IS '计划调研时间';
COMMENT ON COLUMN presales_research_tasks.location IS '调研地点';
COMMENT ON COLUMN presales_research_tasks.participants IS '参与人列表(JSON)';
COMMENT ON COLUMN presales_research_tasks.status IS '状态: pending/in_progress/completed/cancelled';
COMMENT ON COLUMN presales_research_tasks.assignee_id IS '负责售前ID';
COMMENT ON COLUMN presales_research_tasks.assignee_name IS '负责售前姓名';
COMMENT ON COLUMN presales_research_tasks.completed_at IS '完成时间';
COMMENT ON COLUMN presales_research_tasks.note IS '备注';
COMMENT ON COLUMN presales_research_tasks.created_by IS '创建人';
COMMENT ON COLUMN presales_research_tasks.created_at IS '创建时间';
COMMENT ON COLUMN presales_research_tasks.updated_at IS '更新时间';



-- ============================================================
-- Table: presales_research_records（事项#123 客户访谈 / #124 现场调研）
-- ============================================================
CREATE TABLE IF NOT EXISTS presales_research_records (
    id              VARCHAR(64) PRIMARY KEY,
    research_task_id VARCHAR(64),
    opportunity_id  VARCHAR(64) NOT NULL,
    record_type     VARCHAR(32) DEFAULT 'interview',
    title           VARCHAR(256),
    interviewee_role VARCHAR(32),
    interviewee     VARCHAR(256),
    content         TEXT,
    key_requirements JSONB DEFAULT '[]',
    issues          JSONB DEFAULT '[]',
    next_action     TEXT,
    researched_at   VARCHAR(32),
    recorded_by     VARCHAR(128),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_ps_research_rec_opp ON presales_research_records(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_ps_research_rec_task ON presales_research_records(research_task_id);

COMMENT ON TABLE presales_research_records IS '售前调研记录表：访谈/现场调研记录（事项#123/#124）（presales_research_records）';
COMMENT ON COLUMN presales_research_records.id IS '主键ID';
COMMENT ON COLUMN presales_research_records.research_task_id IS '关联调研任务ID';
COMMENT ON COLUMN presales_research_records.opportunity_id IS '商机ID';
COMMENT ON COLUMN presales_research_records.record_type IS '记录类型: interview访谈/onsite现场/questionnaire问卷/remote远程/other其他';
COMMENT ON COLUMN presales_research_records.title IS '标题';
COMMENT ON COLUMN presales_research_records.interviewee_role IS '访谈对象层级: management管理层/business业务层/technical技术层';
COMMENT ON COLUMN presales_research_records.interviewee IS '访谈对象/参与人';
COMMENT ON COLUMN presales_research_records.content IS '调研内容记录';
COMMENT ON COLUMN presales_research_records.key_requirements IS '关键需求点(JSON数组)';
COMMENT ON COLUMN presales_research_records.issues IS '发现的问题与约束(JSON数组)';
COMMENT ON COLUMN presales_research_records.next_action IS '下一步行动';
COMMENT ON COLUMN presales_research_records.researched_at IS '调研时间';
COMMENT ON COLUMN presales_research_records.recorded_by IS '记录人';
COMMENT ON COLUMN presales_research_records.created_at IS '创建时间';
COMMENT ON COLUMN presales_research_records.updated_at IS '更新时间';



-- ============================================================
-- Table: solutions（事项#132-#145 方案设计/文档/评审/版本）
-- ============================================================
CREATE TABLE IF NOT EXISTS solutions (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    solution_type   VARCHAR(32) DEFAULT 'overall',
    content         TEXT,
    version         VARCHAR(16) DEFAULT 'V1.0',
    change_log      JSONB DEFAULT '[]',
    reviews         JSONB DEFAULT '[]',
    status          VARCHAR(16) DEFAULT 'draft',
    coverage_note   TEXT,
    sent_at         VARCHAR(32),
    owner_id        VARCHAR(64),
    owner_name      VARCHAR(128),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_solutions_opp ON solutions(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_solutions_type ON solutions(solution_type);

CREATE INDEX IF NOT EXISTS idx_solutions_status ON solutions(status);

COMMENT ON TABLE solutions IS '方案文档表：售前方案设计与版本管理（事项#132-#145）（solutions）';
COMMENT ON COLUMN solutions.id IS '主键ID';
COMMENT ON COLUMN solutions.opportunity_id IS '商机ID';
COMMENT ON COLUMN solutions.title IS '方案标题';
COMMENT ON COLUMN solutions.solution_type IS '方案类型: overall总体/architecture架构/functional功能/integration集成/data数据/security安全/performance性能/implementation实施/training培训/operations运维';
COMMENT ON COLUMN solutions.content IS '方案内容(Markdown)';
COMMENT ON COLUMN solutions.version IS '版本号(如V1.0/V1.1/V2.0)';
COMMENT ON COLUMN solutions.change_log IS '版本变更记录(JSON数组: version/change/reason/changed_by/changed_at)';
COMMENT ON COLUMN solutions.reviews IS '内部评审记录(JSON数组: reviewer/conclusion/comments/reviewed_at)';
COMMENT ON COLUMN solutions.status IS '状态: draft草稿/reviewing评审中/approved已通过/rejected已退回/sent已发送客户';
COMMENT ON COLUMN solutions.coverage_note IS '需求覆盖率说明';
COMMENT ON COLUMN solutions.sent_at IS '发送客户时间';
COMMENT ON COLUMN solutions.owner_id IS '方案负责人ID';
COMMENT ON COLUMN solutions.owner_name IS '方案负责人姓名';
COMMENT ON COLUMN solutions.created_at IS '创建时间';
COMMENT ON COLUMN solutions.updated_at IS '更新时间';



-- ============================================================
-- Table: demos（事项#146-#152 产品演示）
-- ============================================================
CREATE TABLE IF NOT EXISTS demos (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    demo_type       VARCHAR(32) DEFAULT 'first',
    environment     VARCHAR(256),
    script_outline  TEXT,
    rehearsed       BOOLEAN DEFAULT FALSE,
    rehearsal_note  TEXT,
    scheduled_at    VARCHAR(32),
    participants    JSONB DEFAULT '[]',
    status          VARCHAR(16) DEFAULT 'planned',
    effect_rating   VARCHAR(8),
    feedbacks       JSONB DEFAULT '[]',
    follow_up       TEXT,
    created_by      VARCHAR(128),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_demos_opp ON demos(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_demos_status ON demos(status);

COMMENT ON TABLE demos IS '产品演示表：演示准备/彩排/执行/反馈（事项#146-#152）（demos）';
COMMENT ON COLUMN demos.id IS '主键ID';
COMMENT ON COLUMN demos.opportunity_id IS '商机ID';
COMMENT ON COLUMN demos.title IS '演示标题';
COMMENT ON COLUMN demos.demo_type IS '演示类型: first首次/second二次';
COMMENT ON COLUMN demos.environment IS '演示环境说明';
COMMENT ON COLUMN demos.script_outline IS '演示脚本大纲';
COMMENT ON COLUMN demos.rehearsed IS '是否已彩排';
COMMENT ON COLUMN demos.rehearsal_note IS '彩排记录与问题';
COMMENT ON COLUMN demos.scheduled_at IS '演示时间';
COMMENT ON COLUMN demos.participants IS '参与人列表(JSON)';
COMMENT ON COLUMN demos.status IS '状态: planned已计划/rehearsing彩排中/completed已完成/cancelled已取消';
COMMENT ON COLUMN demos.effect_rating IS '演示效果评估: high/medium/low';
COMMENT ON COLUMN demos.feedbacks IS '客户反馈(JSON数组: dimension/score/comment/collected_at)';
COMMENT ON COLUMN demos.follow_up IS '后续跟进事项';
COMMENT ON COLUMN demos.created_by IS '创建人';
COMMENT ON COLUMN demos.created_at IS '创建时间';
COMMENT ON COLUMN demos.updated_at IS '更新时间';



-- ============================================================
-- Table: poc_projects（事项#153-#164 POC验证）
-- ============================================================
CREATE TABLE IF NOT EXISTS poc_projects (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    name            VARCHAR(256) NOT NULL,
    objective       TEXT,
    scope           TEXT,
    success_criteria JSONB DEFAULT '[]',
    start_date      VARCHAR(32),
    end_date        VARCHAR(32),
    status          VARCHAR(16) DEFAULT 'planned',
    plan_content    TEXT,
    report_content  TEXT,
    customer_confirm VARCHAR(16) DEFAULT 'pending',
    confirm_note    TEXT,
    confirmed_at    VARCHAR(32),
    next_intent     VARCHAR(32),
    labor_cost      DECIMAL(12,2) DEFAULT 0,
    env_cost        DECIMAL(12,2) DEFAULT 0,
    license_cost    DECIMAL(12,2) DEFAULT 0,
    travel_cost     DECIMAL(12,2) DEFAULT 0,
    total_cost      DECIMAL(12,2) DEFAULT 0,
    owner_id        VARCHAR(64),
    owner_name      VARCHAR(128),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_poc_opp ON poc_projects(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_poc_status ON poc_projects(status);

COMMENT ON TABLE poc_projects IS 'POC验证表：POC项目全过程管理（事项#153-#164）（poc_projects）';
COMMENT ON COLUMN poc_projects.id IS '主键ID';
COMMENT ON COLUMN poc_projects.opportunity_id IS '商机ID';
COMMENT ON COLUMN poc_projects.name IS 'POC名称';
COMMENT ON COLUMN poc_projects.objective IS 'POC目标';
COMMENT ON COLUMN poc_projects.scope IS '验证范围';
COMMENT ON COLUMN poc_projects.success_criteria IS '成功标准(JSON数组: name/type/target/actual/passed)';
COMMENT ON COLUMN poc_projects.start_date IS '开始日期';
COMMENT ON COLUMN poc_projects.end_date IS '结束日期';
COMMENT ON COLUMN poc_projects.status IS '状态: planned计划中/in_progress进行中/completed已完成/confirmed客户确认通过/rejected客户确认不通过/closed已关闭';
COMMENT ON COLUMN poc_projects.plan_content IS 'POC方案(技术方案/环境/数据/计划)';
COMMENT ON COLUMN poc_projects.report_content IS 'POC验证报告';
COMMENT ON COLUMN poc_projects.customer_confirm IS '客户确认结果: pending待确认/passed通过/failed不通过';
COMMENT ON COLUMN poc_projects.confirm_note IS '确认说明与下一步意向备注';
COMMENT ON COLUMN poc_projects.confirmed_at IS '客户确认时间';
COMMENT ON COLUMN poc_projects.next_intent IS '下一步意向: sign签约/expand扩大POC/terminate终止';
COMMENT ON COLUMN poc_projects.labor_cost IS '人力成本';
COMMENT ON COLUMN poc_projects.env_cost IS '环境成本(服务器/云资源)';
COMMENT ON COLUMN poc_projects.license_cost IS '许可证成本';
COMMENT ON COLUMN poc_projects.travel_cost IS '差旅成本';
COMMENT ON COLUMN poc_projects.total_cost IS 'POC总成本';
COMMENT ON COLUMN poc_projects.owner_id IS '负责人ID';
COMMENT ON COLUMN poc_projects.owner_name IS '负责人姓名';
COMMENT ON COLUMN poc_projects.created_at IS '创建时间';
COMMENT ON COLUMN poc_projects.updated_at IS '更新时间';



-- ============================================================
-- Table: poc_issues（事项#159 POC问题记录）
-- ============================================================
CREATE TABLE IF NOT EXISTS poc_issues (
    id              VARCHAR(64) PRIMARY KEY,
    poc_id          VARCHAR(64) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    severity        VARCHAR(16) DEFAULT 'normal',
    impact_scope    TEXT,
    workaround      TEXT,
    assignee_id     VARCHAR(64),
    assignee_name   VARCHAR(128),
    status          VARCHAR(16) DEFAULT 'open',
    resolution      TEXT,
    resolved_at     VARCHAR(32),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_poc_issues_poc ON poc_issues(poc_id);

CREATE INDEX IF NOT EXISTS idx_poc_issues_status ON poc_issues(status);

COMMENT ON TABLE poc_issues IS 'POC问题表：POC过程问题跟踪（事项#159）（poc_issues）';
COMMENT ON COLUMN poc_issues.id IS '主键ID';
COMMENT ON COLUMN poc_issues.poc_id IS '关联POC项目ID';
COMMENT ON COLUMN poc_issues.title IS '问题标题';
COMMENT ON COLUMN poc_issues.description IS '问题描述与复现步骤';
COMMENT ON COLUMN poc_issues.severity IS '严重程度: blocking阻断/serious严重/normal一般/suggestion建议';
COMMENT ON COLUMN poc_issues.impact_scope IS '影响范围';
COMMENT ON COLUMN poc_issues.workaround IS '临时解决方案';
COMMENT ON COLUMN poc_issues.assignee_id IS '处理人ID';
COMMENT ON COLUMN poc_issues.assignee_name IS '处理人姓名';
COMMENT ON COLUMN poc_issues.status IS '状态: open待处理/in_progress处理中/resolved已解决/closed已关闭';
COMMENT ON COLUMN poc_issues.resolution IS '解决方案';
COMMENT ON COLUMN poc_issues.resolved_at IS '解决时间';
COMMENT ON COLUMN poc_issues.created_at IS '创建时间';
COMMENT ON COLUMN poc_issues.updated_at IS '更新时间';



-- ============================================================
-- Table: tech_exchanges（事项#165-#170 技术交流）
-- ============================================================
CREATE TABLE IF NOT EXISTS tech_exchanges (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    exchange_type   VARCHAR(32) DEFAULT 'meeting',
    topic           VARCHAR(256) NOT NULL,
    content         TEXT,
    conclusions     TEXT,
    concerns        TEXT,
    action_items    JSONB DEFAULT '[]',
    participants    VARCHAR(512),
    exchanged_at    VARCHAR(32),
    recorded_by     VARCHAR(128),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_tech_exchanges_opp ON tech_exchanges(opportunity_id);

COMMENT ON TABLE tech_exchanges IS '技术交流表：技术交流/纪要记录（事项#165-#170）（tech_exchanges）';
COMMENT ON COLUMN tech_exchanges.id IS '主键ID';
COMMENT ON COLUMN tech_exchanges.opportunity_id IS '商机ID';
COMMENT ON COLUMN tech_exchanges.exchange_type IS '交流类型: preparation准备/meeting交流会/qa答疑/minutes纪要/benchmark对标';
COMMENT ON COLUMN tech_exchanges.topic IS '交流主题';
COMMENT ON COLUMN tech_exchanges.content IS '交流内容';
COMMENT ON COLUMN tech_exchanges.conclusions IS '技术结论';
COMMENT ON COLUMN tech_exchanges.concerns IS '客户技术关注点与顾虑';
COMMENT ON COLUMN tech_exchanges.action_items IS '待办行动项(JSON数组: action/owner/due)';
COMMENT ON COLUMN tech_exchanges.participants IS '参与人';
COMMENT ON COLUMN tech_exchanges.exchanged_at IS '交流时间';
COMMENT ON COLUMN tech_exchanges.recorded_by IS '记录人';
COMMENT ON COLUMN tech_exchanges.created_at IS '创建时间';
COMMENT ON COLUMN tech_exchanges.updated_at IS '更新时间';



-- ============================================================
-- Table: tech_questions（事项#167/#169 技术答疑与问题跟进）
-- ============================================================
CREATE TABLE IF NOT EXISTS tech_questions (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64),
    question_type   VARCHAR(32) DEFAULT 'technical',
    question        TEXT NOT NULL,
    answer          TEXT,
    reference       TEXT,
    source          VARCHAR(32) DEFAULT 'exchange',
    assignee_id     VARCHAR(64),
    assignee_name   VARCHAR(128),
    due_date        VARCHAR(32),
    status          VARCHAR(16) DEFAULT 'open',
    resolved        BOOLEAN DEFAULT FALSE,
    answered_at     VARCHAR(32),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_tech_questions_opp ON tech_questions(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_tech_questions_status ON tech_questions(status);

COMMENT ON TABLE tech_questions IS '技术答疑表：客户疑问记录与跟进（事项#167/#169/#205）（tech_questions）';
COMMENT ON COLUMN tech_questions.id IS '主键ID';
COMMENT ON COLUMN tech_questions.opportunity_id IS '商机ID';
COMMENT ON COLUMN tech_questions.question_type IS '疑虑类型: technical技术/price价格/service服务/company公司实力/other其他';
COMMENT ON COLUMN tech_questions.question IS '问题描述';
COMMENT ON COLUMN tech_questions.answer IS '解答内容';
COMMENT ON COLUMN tech_questions.reference IS '参考材料';
COMMENT ON COLUMN tech_questions.source IS '问题来源: exchange技术交流/demo演示/quotation报价/other其他';
COMMENT ON COLUMN tech_questions.assignee_id IS '负责人ID';
COMMENT ON COLUMN tech_questions.assignee_name IS '负责人姓名';
COMMENT ON COLUMN tech_questions.due_date IS '截止时间';
COMMENT ON COLUMN tech_questions.status IS '状态: open待解答/answered已解答/closed已关闭';
COMMENT ON COLUMN tech_questions.resolved IS '客户确认已解决';
COMMENT ON COLUMN tech_questions.answered_at IS '解答时间';
COMMENT ON COLUMN tech_questions.created_at IS '创建时间';
COMMENT ON COLUMN tech_questions.updated_at IS '更新时间';


