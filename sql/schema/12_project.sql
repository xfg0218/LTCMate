-- ============================================================
-- 项目交付（12_project）
-- projects / 成员 / 里程碑 / 任务 / 交付物 / 风险 / 问题 / 变更 / 文档 / 验收 / WBS / 依赖 / 立项
-- 表数量: 13
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- Phase 4: 项目交付 (Project Delivery) — 阶段10, 79项
-- ============================================================

-- 项目
CREATE TABLE IF NOT EXISTS projects (
    id              VARCHAR(64) PRIMARY KEY,
    project_number  VARCHAR(64) UNIQUE NOT NULL,
    name            VARCHAR(256) NOT NULL,
    contract_id     VARCHAR(64),
    customer_id     VARCHAR(64) NOT NULL,
    opportunity_id  VARCHAR(64),
    project_type    VARCHAR(32),          -- software_dev(软件开发)/system_integration(系统集成)/consulting(咨询)/implementation(实施)/maintenance(运维)
    description     TEXT,
    start_date      DATE,
    planned_end_date DATE,
    actual_end_date DATE,
    project_manager VARCHAR(64),          -- 项目经理ID
    status          VARCHAR(32) DEFAULT 'initiated', -- draft/pending_initiation/initiation_rejected/initiated/planning/in_progress/testing/deploying/trial/accepting/completed/closed/on_hold/canceled
    priority        VARCHAR(16) DEFAULT 'medium', -- low/medium/high/critical
    budget_amount   DECIMAL(14,2),
    actual_cost     DECIMAL(14,2) DEFAULT 0,
    health_status   VARCHAR(16) DEFAULT 'green', -- green/yellow/red
    progress_pct    INTEGER DEFAULT 0,    -- 进度百分比
    charter_url     VARCHAR(512),         -- 项目章程URL
    remark          TEXT,
    spi_alerted     BOOLEAN DEFAULT FALSE, -- A10-04 SPI<0.9 预警标记（恢复后复位）
    cpi_alerted     BOOLEAN DEFAULT FALSE, -- A10-05 CPI<0.9 预警标记（恢复后复位）
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_projects_contract ON projects(contract_id);

CREATE INDEX IF NOT EXISTS idx_projects_customer ON projects(customer_id);

CREATE INDEX IF NOT EXISTS idx_projects_status ON projects(status);

CREATE INDEX IF NOT EXISTS idx_projects_pm ON projects(project_manager);

COMMENT ON TABLE projects IS '项目主数据表：立项后的交付项目（projects）';
COMMENT ON COLUMN projects.id IS '主键ID';
COMMENT ON COLUMN projects.project_number IS '项目编号';
COMMENT ON COLUMN projects.name IS '名称';
COMMENT ON COLUMN projects.contract_id IS '合同ID';
COMMENT ON COLUMN projects.customer_id IS '客户ID';
COMMENT ON COLUMN projects.opportunity_id IS '商机ID';
COMMENT ON COLUMN projects.project_type IS 'software_dev(软件开发)/system_integration(系统集成)/consulting(咨询)/implementation(实施)/maintenance(运维)';
COMMENT ON COLUMN projects.description IS '描述';
COMMENT ON COLUMN projects.start_date IS '开始日期';
COMMENT ON COLUMN projects.planned_end_date IS '计划结束日期';
COMMENT ON COLUMN projects.actual_end_date IS '实际结束日期';
COMMENT ON COLUMN projects.project_manager IS '项目经理ID';
COMMENT ON COLUMN projects.status IS 'initiated/planning/in_progress/testing/deploying/trial/accepting/completed/closed/on_hold/canceled';
COMMENT ON COLUMN projects.priority IS 'low/medium/high/critical';
COMMENT ON COLUMN projects.budget_amount IS '预算金额';
COMMENT ON COLUMN projects.actual_cost IS '实际成本';
COMMENT ON COLUMN projects.health_status IS 'green/yellow/red';
COMMENT ON COLUMN projects.progress_pct IS '进度百分比';
COMMENT ON COLUMN projects.charter_url IS '项目章程URL';
COMMENT ON COLUMN projects.remark IS '备注';
COMMENT ON COLUMN projects.created_at IS '创建时间';
COMMENT ON COLUMN projects.updated_at IS '更新时间';



-- 项目成员
CREATE TABLE IF NOT EXISTS project_members (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    user_id         VARCHAR(64) NOT NULL,
    role            VARCHAR(32),          -- pm(项目经理)/architect(架构师)/developer(开发)/tester(测试)/implementer(实施)/ops(运维)/consultant(顾问)
    allocation_pct  INTEGER DEFAULT 100,  -- 投入百分比
    join_date       DATE,
    leave_date      DATE,
    status          VARCHAR(16) DEFAULT 'active', -- active/left
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_project_members_project ON project_members(project_id);

CREATE INDEX IF NOT EXISTS idx_project_members_user ON project_members(user_id);

COMMENT ON TABLE project_members IS '项目成员表（project_members）';
COMMENT ON COLUMN project_members.id IS '主键ID';
COMMENT ON COLUMN project_members.project_id IS '项目ID';
COMMENT ON COLUMN project_members.user_id IS '用户ID';
COMMENT ON COLUMN project_members.role IS 'pm(项目经理)/architect(架构师)/developer(开发)/tester(测试)/implementer(实施)/ops(运维)/consultant(顾问)';
COMMENT ON COLUMN project_members.allocation_pct IS '投入百分比';
COMMENT ON COLUMN project_members.join_date IS '连接日期';
COMMENT ON COLUMN project_members.leave_date IS '请假日期';
COMMENT ON COLUMN project_members.status IS 'active/left';
COMMENT ON COLUMN project_members.remark IS '备注';
COMMENT ON COLUMN project_members.created_at IS '创建时间';



-- 项目里程碑
CREATE TABLE IF NOT EXISTS project_milestones (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    name            VARCHAR(256) NOT NULL,
    description     TEXT,
    planned_date    DATE NOT NULL,
    actual_date     DATE,
    status          VARCHAR(32) DEFAULT 'planned', -- planned/in_progress/achieved/delayed/skipped
    deliverables    JSONB,                -- 关联交付物ID数组
    is_critical     BOOLEAN DEFAULT FALSE, -- 是否关键路径
    review_result   TEXT,                 -- 评审结果
    reviewer_id     VARCHAR(64),
    reviewed_at     TIMESTAMPTZ,
    sort_order      INTEGER DEFAULT 0,
    remind_stage    VARCHAR(8),           -- 已提醒档位 7/3/1/overdue（A10-03 幂等）
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_milestones_project ON project_milestones(project_id);

CREATE INDEX IF NOT EXISTS idx_milestones_status ON project_milestones(status);

COMMENT ON TABLE project_milestones IS '项目里程碑表（project_milestones）';
COMMENT ON COLUMN project_milestones.id IS '主键ID';
COMMENT ON COLUMN project_milestones.project_id IS '项目ID';
COMMENT ON COLUMN project_milestones.name IS '名称';
COMMENT ON COLUMN project_milestones.description IS '描述';
COMMENT ON COLUMN project_milestones.planned_date IS '计划日期';
COMMENT ON COLUMN project_milestones.actual_date IS '实际日期';
COMMENT ON COLUMN project_milestones.status IS 'planned/in_progress/achieved/delayed/skipped';
COMMENT ON COLUMN project_milestones.deliverables IS '关联交付物ID数组';
COMMENT ON COLUMN project_milestones.is_critical IS '是否关键路径';
COMMENT ON COLUMN project_milestones.review_result IS '评审结果';
COMMENT ON COLUMN project_milestones.reviewer_id IS '审核人ID';
COMMENT ON COLUMN project_milestones.reviewed_at IS '审查时间';
COMMENT ON COLUMN project_milestones.sort_order IS '排序排序';
COMMENT ON COLUMN project_milestones.created_at IS '创建时间';
COMMENT ON COLUMN project_milestones.updated_at IS '更新时间';



-- 项目任务（看板）
CREATE TABLE IF NOT EXISTS project_tasks (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    milestone_id    VARCHAR(64),          -- 关联里程碑
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    task_type       VARCHAR(32),          -- development(开发)/testing(测试)/deployment(部署)/document(文档)/meeting(会议)/other
    status          VARCHAR(32) DEFAULT 'todo', -- todo/in_progress/review/done/blocked
    priority        VARCHAR(16) DEFAULT 'medium', -- low/medium/high/urgent
    assignee_id     VARCHAR(64),
    reporter_id     VARCHAR(64),
    planned_hours   DECIMAL(8,2),
    actual_hours    DECIMAL(8,2) DEFAULT 0,
    start_date      DATE,
    due_date        DATE,
    completed_at    TIMESTAMPTZ,
    tags            JSONB,                -- 标签数组
    sort_order      INTEGER DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_tasks_project ON project_tasks(project_id);

CREATE INDEX IF NOT EXISTS idx_tasks_assignee ON project_tasks(assignee_id);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON project_tasks(status);

CREATE INDEX IF NOT EXISTS idx_tasks_milestone ON project_tasks(milestone_id);

COMMENT ON TABLE project_tasks IS '项目任务表（project_tasks）';
COMMENT ON COLUMN project_tasks.id IS '主键ID';
COMMENT ON COLUMN project_tasks.project_id IS '项目ID';
COMMENT ON COLUMN project_tasks.milestone_id IS '关联里程碑';
COMMENT ON COLUMN project_tasks.title IS '标题';
COMMENT ON COLUMN project_tasks.description IS '描述';
COMMENT ON COLUMN project_tasks.task_type IS 'development(开发)/testing(测试)/deployment(部署)/document(文档)/meeting(会议)/other';
COMMENT ON COLUMN project_tasks.status IS 'todo/in_progress/review/done/blocked';
COMMENT ON COLUMN project_tasks.priority IS 'low/medium/high/urgent';
COMMENT ON COLUMN project_tasks.assignee_id IS '处理人ID';
COMMENT ON COLUMN project_tasks.reporter_id IS '报告人ID';
COMMENT ON COLUMN project_tasks.planned_hours IS '计划小时数';
COMMENT ON COLUMN project_tasks.actual_hours IS '实际小时数';
COMMENT ON COLUMN project_tasks.start_date IS '开始日期';
COMMENT ON COLUMN project_tasks.due_date IS '截止日期';
COMMENT ON COLUMN project_tasks.completed_at IS '完成时间';
COMMENT ON COLUMN project_tasks.tags IS '标签数组';
COMMENT ON COLUMN project_tasks.sort_order IS '排序排序';
COMMENT ON COLUMN project_tasks.created_at IS '创建时间';
COMMENT ON COLUMN project_tasks.updated_at IS '更新时间';



-- 项目交付物
CREATE TABLE IF NOT EXISTS project_deliverables (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    milestone_id    VARCHAR(64),
    name            VARCHAR(256) NOT NULL,
    deliverable_type VARCHAR(32),        -- document(文档)/code(代码)/config(配置)/binary(二进制)/design(设计稿)/manual(手册)
    description     TEXT,
    file_url        VARCHAR(512),
    file_size       BIGINT,
    version         VARCHAR(32) DEFAULT 'v1.0',
    status          VARCHAR(32) DEFAULT 'draft', -- draft/submitted/reviewed/accepted/rejected
    submitted_at    TIMESTAMPTZ,
    accepted_at     TIMESTAMPTZ,
    accepted_by     VARCHAR(64),
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_deliverables_project ON project_deliverables(project_id);

CREATE INDEX IF NOT EXISTS idx_deliverables_status ON project_deliverables(status);

COMMENT ON TABLE project_deliverables IS '项目交付物表（project_deliverables）';
COMMENT ON COLUMN project_deliverables.id IS '主键ID';
COMMENT ON COLUMN project_deliverables.project_id IS '项目ID';
COMMENT ON COLUMN project_deliverables.milestone_id IS '里程碑ID';
COMMENT ON COLUMN project_deliverables.name IS '名称';
COMMENT ON COLUMN project_deliverables.deliverable_type IS 'document(文档)/code(代码)/config(配置)/binary(二进制)/design(设计稿)/manual(手册)';
COMMENT ON COLUMN project_deliverables.description IS '描述';
COMMENT ON COLUMN project_deliverables.file_url IS '文件链接';
COMMENT ON COLUMN project_deliverables.file_size IS '文件大小';
COMMENT ON COLUMN project_deliverables.version IS '版本';
COMMENT ON COLUMN project_deliverables.status IS 'draft/submitted/reviewed/accepted/rejected';
COMMENT ON COLUMN project_deliverables.submitted_at IS '提交时间';
COMMENT ON COLUMN project_deliverables.accepted_at IS '接受时间';
COMMENT ON COLUMN project_deliverables.accepted_by IS '接受操作人';
COMMENT ON COLUMN project_deliverables.remark IS '备注';
COMMENT ON COLUMN project_deliverables.created_at IS '创建时间';
COMMENT ON COLUMN project_deliverables.updated_at IS '更新时间';



-- 项目风险登记册
CREATE TABLE IF NOT EXISTS project_risks (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    risk_category   VARCHAR(32),          -- schedule(进度)/cost(成本)/technical(技术)/resource(资源)/external(外部)/quality(质量)
    probability     VARCHAR(16),          -- low/medium/high
    impact          VARCHAR(16),          -- low/medium/high
    risk_level      VARCHAR(16),          -- low/medium/high/critical (自动计算)
    response_strategy VARCHAR(32),        -- avoid(规避)/mitigate(减轻)/transfer(转移)/accept(接受)
    response_plan   TEXT,
    owner_id        VARCHAR(64),
    status          VARCHAR(32) DEFAULT 'identified', -- identified/assessing/responding/monitoring/closed/occurred
    identified_at   TIMESTAMPTZ DEFAULT NOW(),
    closed_at       TIMESTAMPTZ,
    alerted_at      TIMESTAMPTZ,          -- 最近一次高风险预警时间（7 天复提醒周期）
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_risks_project ON project_risks(project_id);

CREATE INDEX IF NOT EXISTS idx_risks_status ON project_risks(status);

CREATE INDEX IF NOT EXISTS idx_risks_level ON project_risks(risk_level);

COMMENT ON TABLE project_risks IS '项目风险表（project_risks）';
COMMENT ON COLUMN project_risks.id IS '主键ID';
COMMENT ON COLUMN project_risks.project_id IS '项目ID';
COMMENT ON COLUMN project_risks.title IS '标题';
COMMENT ON COLUMN project_risks.description IS '描述';
COMMENT ON COLUMN project_risks.risk_category IS 'schedule(进度)/cost(成本)/technical(技术)/resource(资源)/external(外部)/quality(质量)';
COMMENT ON COLUMN project_risks.probability IS 'low/medium/high';
COMMENT ON COLUMN project_risks.impact IS 'low/medium/high';
COMMENT ON COLUMN project_risks.risk_level IS 'low/medium/high/critical (自动计算)';
COMMENT ON COLUMN project_risks.response_strategy IS 'avoid(规避)/mitigate(减轻)/transfer(转移)/accept(接受)';
COMMENT ON COLUMN project_risks.response_plan IS '响应计划';
COMMENT ON COLUMN project_risks.owner_id IS '负责人ID';
COMMENT ON COLUMN project_risks.status IS 'identified/assessing/responding/monitoring/closed/occurred';
COMMENT ON COLUMN project_risks.identified_at IS '已识别时间';
COMMENT ON COLUMN project_risks.closed_at IS '关单时间';
COMMENT ON COLUMN project_risks.created_at IS '创建时间';
COMMENT ON COLUMN project_risks.updated_at IS '更新时间';



-- 项目问题日志
CREATE TABLE IF NOT EXISTS project_issues (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    issue_type      VARCHAR(32),          -- technical(技术)/process(流程)/resource(资源)/communication(沟通)/external(外部)
    severity        VARCHAR(16),          -- low/medium/high/critical
    status          VARCHAR(32) DEFAULT 'open', -- open/in_progress/resolved/closed
    raised_by       VARCHAR(64),
    assigned_to     VARCHAR(64),
    resolution      TEXT,
    raised_at       TIMESTAMPTZ DEFAULT NOW(),
    resolved_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_issues_project ON project_issues(project_id);

CREATE INDEX IF NOT EXISTS idx_issues_status ON project_issues(status);

COMMENT ON TABLE project_issues IS '项目问题表（project_issues）';
COMMENT ON COLUMN project_issues.id IS '主键ID';
COMMENT ON COLUMN project_issues.project_id IS '项目ID';
COMMENT ON COLUMN project_issues.title IS '标题';
COMMENT ON COLUMN project_issues.description IS '描述';
COMMENT ON COLUMN project_issues.issue_type IS 'technical(技术)/process(流程)/resource(资源)/communication(沟通)/external(外部)';
COMMENT ON COLUMN project_issues.severity IS 'low/medium/high/critical';
COMMENT ON COLUMN project_issues.status IS 'open/in_progress/resolved/closed';
COMMENT ON COLUMN project_issues.raised_by IS '提出人';
COMMENT ON COLUMN project_issues.assigned_to IS '分配至';
COMMENT ON COLUMN project_issues.resolution IS '解决方式';
COMMENT ON COLUMN project_issues.raised_at IS '提出时间';
COMMENT ON COLUMN project_issues.resolved_at IS '解决时间';
COMMENT ON COLUMN project_issues.created_at IS '创建时间';
COMMENT ON COLUMN project_issues.updated_at IS '更新时间';



-- 项目变更管理
CREATE TABLE IF NOT EXISTS project_changes (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    change_type     VARCHAR(32),          -- scope(范围)/schedule(进度)/cost(成本)/resource(资源)/technical(技术)
    title           VARCHAR(256) NOT NULL,
    description     TEXT NOT NULL,
    reason          TEXT,
    impact_analysis TEXT,                 -- 影响分析
    impact_cost     DECIMAL(14,2),        -- 变更成本影响
    impact_schedule INTEGER,              -- 进度影响天数
    status          VARCHAR(32) DEFAULT 'submitted', -- submitted/under_review/approved/rejected/implemented/verified
    applicant_id    VARCHAR(64),
    ccb_members     JSONB,                -- CCB成员
    approver_id     VARCHAR(64),
    approved_at     TIMESTAMPTZ,
    implemented_at  TIMESTAMPTZ,
    verified_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_changes_project ON project_changes(project_id);

CREATE INDEX IF NOT EXISTS idx_changes_status ON project_changes(status);

COMMENT ON TABLE project_changes IS '项目变更记录表（project_changes）';
COMMENT ON COLUMN project_changes.id IS '主键ID';
COMMENT ON COLUMN project_changes.project_id IS '项目ID';
COMMENT ON COLUMN project_changes.change_type IS 'scope(范围)/schedule(进度)/cost(成本)/resource(资源)/technical(技术)';
COMMENT ON COLUMN project_changes.title IS '标题';
COMMENT ON COLUMN project_changes.description IS '描述';
COMMENT ON COLUMN project_changes.reason IS '原因';
COMMENT ON COLUMN project_changes.impact_analysis IS '影响分析';
COMMENT ON COLUMN project_changes.impact_cost IS '变更成本影响';
COMMENT ON COLUMN project_changes.impact_schedule IS '进度影响天数';
COMMENT ON COLUMN project_changes.status IS 'submitted/under_review/approved/rejected/implemented/verified';
COMMENT ON COLUMN project_changes.applicant_id IS '申请人ID';
COMMENT ON COLUMN project_changes.ccb_members IS 'CCB成员';
COMMENT ON COLUMN project_changes.approver_id IS '审批人ID';
COMMENT ON COLUMN project_changes.approved_at IS '批准时间';
COMMENT ON COLUMN project_changes.implemented_at IS '已实施时间';
COMMENT ON COLUMN project_changes.verified_at IS '验证时间';
COMMENT ON COLUMN project_changes.created_at IS '创建时间';
COMMENT ON COLUMN project_changes.updated_at IS '更新时间';



-- 项目文档管理
CREATE TABLE IF NOT EXISTS project_documents (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    doc_category    VARCHAR(32),          -- charter(章程)/plan(计划)/srs(需求规格)/design(设计)/test(测试)/deploy(部署)/acceptance(验收)/manual(手册)/other
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    file_url        VARCHAR(512) NOT NULL,
    file_size       BIGINT,
    file_type       VARCHAR(32),          -- pdf/docx/xlsx/pptx/md/html/zip/other
    version         VARCHAR(32) DEFAULT 'v1.0',
    is_baseline     BOOLEAN DEFAULT FALSE, -- 是否基线版本
    author_id       VARCHAR(64),
    tags            JSONB,
    sort_order      INTEGER DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_docs_project ON project_documents(project_id);

CREATE INDEX IF NOT EXISTS idx_docs_category ON project_documents(doc_category);

COMMENT ON TABLE project_documents IS '项目文档表（project_documents）';
COMMENT ON COLUMN project_documents.id IS '主键ID';
COMMENT ON COLUMN project_documents.project_id IS '项目ID';
COMMENT ON COLUMN project_documents.doc_category IS 'charter(章程)/plan(计划)/srs(需求规格)/design(设计)/test(测试)/deploy(部署)/acceptance(验收)/manual(手册)/other';
COMMENT ON COLUMN project_documents.title IS '标题';
COMMENT ON COLUMN project_documents.description IS '描述';
COMMENT ON COLUMN project_documents.file_url IS '文件链接';
COMMENT ON COLUMN project_documents.file_size IS '文件大小';
COMMENT ON COLUMN project_documents.file_type IS 'pdf/docx/xlsx/pptx/md/html/zip/other';
COMMENT ON COLUMN project_documents.version IS '版本';
COMMENT ON COLUMN project_documents.is_baseline IS '是否基线版本';
COMMENT ON COLUMN project_documents.author_id IS '作者ID';
COMMENT ON COLUMN project_documents.tags IS '标签列表(JSON)';
COMMENT ON COLUMN project_documents.sort_order IS '排序排序';
COMMENT ON COLUMN project_documents.created_at IS '创建时间';
COMMENT ON COLUMN project_documents.updated_at IS '更新时间';



-- 项目验收
CREATE TABLE IF NOT EXISTS project_acceptances (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    acceptance_type VARCHAR(32),          -- milestone(里程碑验收)/phase(阶段验收)/final(最终验收)/trial(试运行验收)
    name            VARCHAR(256) NOT NULL,
    description     TEXT,
    acceptance_criteria TEXT,             -- 验收标准
    planned_date    DATE,
    actual_date     DATE,
    status          VARCHAR(32) DEFAULT 'pending', -- pending/internal_check/submitted/customer_review/passed/failed
    deliverable_ids JSONB,               -- 关联交付物
    issues_found    JSONB,               -- 验收发现问题
    customer_signoff_by VARCHAR(64),     -- 客户签收人
    customer_signoff_at TIMESTAMPTZ,
    internal_signoff_by VARCHAR(64),     -- 内部签收人
    internal_signoff_at TIMESTAMPTZ,
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_acceptances_project ON project_acceptances(project_id);

CREATE INDEX IF NOT EXISTS idx_acceptances_status ON project_acceptances(status);

COMMENT ON TABLE project_acceptances IS '项目验收记录表（project_acceptances）';
COMMENT ON COLUMN project_acceptances.id IS '主键ID';
COMMENT ON COLUMN project_acceptances.project_id IS '项目ID';
COMMENT ON COLUMN project_acceptances.acceptance_type IS 'milestone(里程碑验收)/phase(阶段验收)/final(最终验收)/trial(试运行验收)';
COMMENT ON COLUMN project_acceptances.name IS '名称';
COMMENT ON COLUMN project_acceptances.description IS '描述';
COMMENT ON COLUMN project_acceptances.acceptance_criteria IS '验收标准';
COMMENT ON COLUMN project_acceptances.planned_date IS '计划日期';
COMMENT ON COLUMN project_acceptances.actual_date IS '实际日期';
COMMENT ON COLUMN project_acceptances.status IS 'pending/internal_check/submitted/customer_review/passed/failed';
COMMENT ON COLUMN project_acceptances.deliverable_ids IS '关联交付物';
COMMENT ON COLUMN project_acceptances.issues_found IS '验收发现问题';
COMMENT ON COLUMN project_acceptances.customer_signoff_by IS '客户签收人';
COMMENT ON COLUMN project_acceptances.customer_signoff_at IS '客户签收时间';
COMMENT ON COLUMN project_acceptances.internal_signoff_by IS '内部签收人';
COMMENT ON COLUMN project_acceptances.internal_signoff_at IS '内部签收时间';
COMMENT ON COLUMN project_acceptances.remark IS '备注';
COMMENT ON COLUMN project_acceptances.created_at IS '创建时间';
COMMENT ON COLUMN project_acceptances.updated_at IS '更新时间';



-- ============================================================
-- P2: 项目管理核心增强
-- ============================================================

-- project_wbs 工作分解结构表
CREATE TABLE IF NOT EXISTS project_wbs (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    parent_id       VARCHAR(64),
    name            VARCHAR(256) NOT NULL,
    code            VARCHAR(64),
    level           INT DEFAULT 0,
    node_type       VARCHAR(16) DEFAULT 'work_package',
    description     TEXT,
    "owner"         VARCHAR(64),
    planned_start   TIMESTAMPTZ,
    planned_end     TIMESTAMPTZ,
    effort_days     INT DEFAULT 0,
    progress_pct    INT DEFAULT 0,
    status          VARCHAR(32) DEFAULT 'not_started',
    sort_order      INT DEFAULT 0,
    tags            JSONB DEFAULT '[]',
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wbs_project ON project_wbs(project_id);

CREATE INDEX IF NOT EXISTS idx_wbs_parent ON project_wbs(parent_id);

CREATE INDEX IF NOT EXISTS idx_wbs_status ON project_wbs(status);

COMMENT ON TABLE project_wbs IS '项目 WBS 工作分解表（project_wbs）';
COMMENT ON COLUMN project_wbs.id IS '主键ID';
COMMENT ON COLUMN project_wbs.project_id IS '项目ID';
COMMENT ON COLUMN project_wbs.parent_id IS '父节点，根为null';
COMMENT ON COLUMN project_wbs.name IS '名称';
COMMENT ON COLUMN project_wbs.code IS 'WBS编号如 1.2.3';
COMMENT ON COLUMN project_wbs.node_type IS 'phase/deliverable/work_package';
COMMENT ON COLUMN project_wbs.description IS '描述';
COMMENT ON COLUMN project_wbs.planned_start IS '计划开始';
COMMENT ON COLUMN project_wbs.planned_end IS '计划结束';
COMMENT ON COLUMN project_wbs.status IS 'not_started/in_progress/completed/on_hold';
COMMENT ON COLUMN project_wbs.tags IS '标签列表(JSON)';
COMMENT ON COLUMN project_wbs.created_at IS '创建时间';
COMMENT ON COLUMN project_wbs.updated_at IS '更新时间';
COMMENT ON COLUMN project_wbs.level IS '层级深度';
COMMENT ON COLUMN project_wbs."owner" IS '负责人ID';
COMMENT ON COLUMN project_wbs.effort_days IS '预估人天';
COMMENT ON COLUMN project_wbs.progress_pct IS '完成百分比';
COMMENT ON COLUMN project_wbs.sort_order IS '排序号';



-- task_dependencies 任务依赖关系表
CREATE TABLE IF NOT EXISTS task_dependencies (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    predecessor_id  VARCHAR(64) NOT NULL,
    successor_id    VARCHAR(64) NOT NULL,
    dep_type        VARCHAR(16) DEFAULT 'FS',
    lag_days        INT DEFAULT 0,
    is_critical     BOOLEAN DEFAULT FALSE,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_task_dep_project ON task_dependencies(project_id);

CREATE INDEX IF NOT EXISTS idx_task_dep_predecessor ON task_dependencies(predecessor_id);

CREATE INDEX IF NOT EXISTS idx_task_dep_successor ON task_dependencies(successor_id);

COMMENT ON TABLE task_dependencies IS '任务依赖关系表（task_dependencies）';
COMMENT ON COLUMN task_dependencies.id IS '主键ID';
COMMENT ON COLUMN task_dependencies.project_id IS '项目ID';
COMMENT ON COLUMN task_dependencies.predecessor_id IS '前置任务ID';
COMMENT ON COLUMN task_dependencies.successor_id IS '后置任务ID';
COMMENT ON COLUMN task_dependencies.dep_type IS 'FS/FF/SS/SF';
COMMENT ON COLUMN task_dependencies.is_critical IS '是否严重';
COMMENT ON COLUMN task_dependencies.created_at IS '创建时间';
COMMENT ON COLUMN task_dependencies.updated_at IS '更新时间';
COMMENT ON COLUMN task_dependencies.lag_days IS '滞后天数（可为负表示超前）';



-- project_initiations 项目立项/章程表
CREATE TABLE IF NOT EXISTS project_initiations (
    id                  VARCHAR(64) PRIMARY KEY,
    project_id          VARCHAR(64) UNIQUE NOT NULL,
    business_case       TEXT,
    objectives          JSONB DEFAULT '[]',
    scope               TEXT,
    exclusions          TEXT,
    constraints         TEXT,
    assumptions         TEXT,
    budget              NUMERIC(14,2),
    roi                 TEXT,
    risks               JSONB DEFAULT '[]',
    stakeholders        JSONB DEFAULT '[]',
    charter_file        VARCHAR(512),
    status              VARCHAR(32) DEFAULT 'draft',
    submitted_by        VARCHAR(64),
    submitted_at        TIMESTAMPTZ,
    approved_by         VARCHAR(64),
    approved_at         TIMESTAMPTZ,
    approval_comment    TEXT,
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    updated_at          TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_proj_init_project ON project_initiations(project_id);

CREATE INDEX IF NOT EXISTS idx_proj_init_status ON project_initiations(status);

COMMENT ON TABLE project_initiations IS '项目立项申请表（project_initiations）';
COMMENT ON COLUMN project_initiations.id IS '主键ID';
COMMENT ON COLUMN project_initiations.project_id IS '项目ID';
COMMENT ON COLUMN project_initiations.business_case IS '商业论证';
COMMENT ON COLUMN project_initiations.objectives IS '项目目标';
COMMENT ON COLUMN project_initiations.scope IS '项目范围';
COMMENT ON COLUMN project_initiations.exclusions IS '除外范围';
COMMENT ON COLUMN project_initiations.constraints IS '约束条件';
COMMENT ON COLUMN project_initiations.assumptions IS '假设条件';
COMMENT ON COLUMN project_initiations.budget IS '批准预算';
COMMENT ON COLUMN project_initiations.roi IS '投资回报分析';
COMMENT ON COLUMN project_initiations.risks IS '风险';
COMMENT ON COLUMN project_initiations.stakeholders IS '干系人列表(JSON)';
COMMENT ON COLUMN project_initiations.charter_file IS '章程文件URL';
COMMENT ON COLUMN project_initiations.status IS 'draft/submitted/approved/rejected';
COMMENT ON COLUMN project_initiations.submitted_by IS '提交人';
COMMENT ON COLUMN project_initiations.submitted_at IS '提交时间';
COMMENT ON COLUMN project_initiations.approved_by IS '审批人';
COMMENT ON COLUMN project_initiations.approved_at IS '批准时间';
COMMENT ON COLUMN project_initiations.approval_comment IS '审批意见';
COMMENT ON COLUMN project_initiations.created_at IS '创建时间';
COMMENT ON COLUMN project_initiations.updated_at IS '更新时间';


