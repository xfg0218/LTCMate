-- ============================================================
-- 项目质量与成本（13_project_quality）
-- test_cases / bugs / 部署 / 培训 / 成本(EVM) / 质量 / 阶段门 / CCB / 资源
-- 表数量: 15
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- 测试用例
CREATE TABLE IF NOT EXISTS test_cases (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    requirement_id  VARCHAR(64),          -- 关联需求
    title           VARCHAR(256) NOT NULL,
    test_type       VARCHAR(32),          -- functional(功能)/interface(接口)/performance(性能)/security(安全)/compatibility(兼容性)
    priority        VARCHAR(16) DEFAULT 'medium', -- low/medium/high/critical
    preconditions   TEXT,
    test_steps      JSONB,                -- 测试步骤数组
    expected_result TEXT,
    status          VARCHAR(32) DEFAULT 'draft', -- draft/reviewed/executing/passed/failed/blocked
    executor_id     VARCHAR(64),
    executed_at     TIMESTAMPTZ,
    actual_result   TEXT,
    bug_id          VARCHAR(64),          -- 关联缺陷
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_test_cases_project ON test_cases(project_id);

CREATE INDEX IF NOT EXISTS idx_test_cases_status ON test_cases(status);

COMMENT ON TABLE test_cases IS '测试用例表（test_cases）';
COMMENT ON COLUMN test_cases.id IS '主键ID';
COMMENT ON COLUMN test_cases.project_id IS '项目ID';
COMMENT ON COLUMN test_cases.requirement_id IS '关联需求';
COMMENT ON COLUMN test_cases.title IS '标题';
COMMENT ON COLUMN test_cases.test_type IS 'functional(功能)/interface(接口)/performance(性能)/security(安全)/compatibility(兼容性)';
COMMENT ON COLUMN test_cases.priority IS 'low/medium/high/critical';
COMMENT ON COLUMN test_cases.preconditions IS '前置条件';
COMMENT ON COLUMN test_cases.test_steps IS '测试步骤数组';
COMMENT ON COLUMN test_cases.expected_result IS '期望结果';
COMMENT ON COLUMN test_cases.status IS 'draft/reviewed/executing/passed/failed/blocked';
COMMENT ON COLUMN test_cases.executor_id IS '执行人ID';
COMMENT ON COLUMN test_cases.executed_at IS '已执行时间';
COMMENT ON COLUMN test_cases.actual_result IS '实际结果';
COMMENT ON COLUMN test_cases.bug_id IS '关联缺陷';
COMMENT ON COLUMN test_cases.created_at IS '创建时间';
COMMENT ON COLUMN test_cases.updated_at IS '更新时间';



-- 缺陷管理
CREATE TABLE IF NOT EXISTS bugs (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    test_case_id    VARCHAR(64),
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    bug_type        VARCHAR(32),          -- functional(功能)/performance(性能)/ui(界面)/security(安全)/data(数据)/other
    severity        VARCHAR(16),          -- blocker(阻塞)/critical(严重)/major(主要)/minor(次要)/trivial(轻微)
    priority        VARCHAR(16) DEFAULT 'medium',
    status          VARCHAR(32) DEFAULT 'new', -- new/assigned/fixed/verified/closed/reopened/deferred
    environment     VARCHAR(128),         -- 发现环境
    steps_to_reproduce TEXT,
    reporter_id     VARCHAR(64),
    assignee_id     VARCHAR(64),
    fixer_id        VARCHAR(64),
    fix_description TEXT,
    reported_at     TIMESTAMPTZ DEFAULT NOW(),
    assigned_at     TIMESTAMPTZ,
    fixed_at        TIMESTAMPTZ,
    verified_at     TIMESTAMPTZ,
    closed_at       TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_bugs_project ON bugs(project_id);

CREATE INDEX IF NOT EXISTS idx_bugs_status ON bugs(status);

CREATE INDEX IF NOT EXISTS idx_bugs_severity ON bugs(severity);

CREATE INDEX IF NOT EXISTS idx_bugs_assignee ON bugs(assignee_id);

COMMENT ON TABLE bugs IS '缺陷记录表（bugs）';
COMMENT ON COLUMN bugs.id IS '主键ID';
COMMENT ON COLUMN bugs.project_id IS '项目ID';
COMMENT ON COLUMN bugs.test_case_id IS '测试案例ID';
COMMENT ON COLUMN bugs.title IS '标题';
COMMENT ON COLUMN bugs.description IS '描述';
COMMENT ON COLUMN bugs.bug_type IS 'functional(功能)/performance(性能)/ui(界面)/security(安全)/data(数据)/other';
COMMENT ON COLUMN bugs.severity IS 'blocker(阻塞)/critical(严重)/major(主要)/minor(次要)/trivial(轻微)';
COMMENT ON COLUMN bugs.priority IS '优先级';
COMMENT ON COLUMN bugs.status IS 'new/assigned/fixed/verified/closed/reopened/deferred';
COMMENT ON COLUMN bugs.environment IS '发现环境';
COMMENT ON COLUMN bugs.steps_to_reproduce IS '步骤至复现';
COMMENT ON COLUMN bugs.reporter_id IS '报告人ID';
COMMENT ON COLUMN bugs.assignee_id IS '处理人ID';
COMMENT ON COLUMN bugs.fixer_id IS '修复人ID';
COMMENT ON COLUMN bugs.fix_description IS '修复描述';
COMMENT ON COLUMN bugs.reported_at IS '已上报时间';
COMMENT ON COLUMN bugs.assigned_at IS '分配时间';
COMMENT ON COLUMN bugs.fixed_at IS '固定时间';
COMMENT ON COLUMN bugs.verified_at IS '验证时间';
COMMENT ON COLUMN bugs.closed_at IS '关单时间';
COMMENT ON COLUMN bugs.created_at IS '创建时间';
COMMENT ON COLUMN bugs.updated_at IS '更新时间';



-- 部署记录
CREATE TABLE IF NOT EXISTS deployment_records (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    version         VARCHAR(64) NOT NULL,  -- 部署版本号
    environment     VARCHAR(32),          -- dev(开发)/staging(预发布)/production(生产)
    deploy_type     VARCHAR(32),          -- initial(首次部署)/update(更新)/rollback(回滚)/hotfix(热修复)
    description     TEXT,
    deploy_plan     TEXT,                 -- 部署方案
    rollback_plan   TEXT,                 -- 回滚方案
    checklist       JSONB,                -- 部署检查清单
    status          VARCHAR(32) DEFAULT 'planned', -- planned/in_progress/completed/failed/rolled_back
    deployed_by     VARCHAR(64),
    deployed_at     TIMESTAMPTZ,
    verified_by     VARCHAR(64),
    verified_at     TIMESTAMPTZ,
    issues_encountered TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_deploy_project ON deployment_records(project_id);

CREATE INDEX IF NOT EXISTS idx_deploy_status ON deployment_records(status);

COMMENT ON TABLE deployment_records IS '部署记录表（deployment_records）';
COMMENT ON COLUMN deployment_records.id IS '主键ID';
COMMENT ON COLUMN deployment_records.project_id IS '项目ID';
COMMENT ON COLUMN deployment_records.version IS '部署版本号';
COMMENT ON COLUMN deployment_records.environment IS 'dev(开发)/staging(预发布)/production(生产)';
COMMENT ON COLUMN deployment_records.deploy_type IS 'initial(首次部署)/update(更新)/rollback(回滚)/hotfix(热修复)';
COMMENT ON COLUMN deployment_records.description IS '描述';
COMMENT ON COLUMN deployment_records.deploy_plan IS '部署方案';
COMMENT ON COLUMN deployment_records.rollback_plan IS '回滚方案';
COMMENT ON COLUMN deployment_records.checklist IS '部署检查清单';
COMMENT ON COLUMN deployment_records.status IS 'planned/in_progress/completed/failed/rolled_back';
COMMENT ON COLUMN deployment_records.deployed_by IS '部署操作人';
COMMENT ON COLUMN deployment_records.deployed_at IS '部署时间';
COMMENT ON COLUMN deployment_records.verified_by IS '验证操作人';
COMMENT ON COLUMN deployment_records.verified_at IS '验证时间';
COMMENT ON COLUMN deployment_records.issues_encountered IS '问题遇到';
COMMENT ON COLUMN deployment_records.created_at IS '创建时间';
COMMENT ON COLUMN deployment_records.updated_at IS '更新时间';



-- 培训记录
CREATE TABLE IF NOT EXISTS training_records (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    training_type   VARCHAR(32),          -- admin(管理员培训)/business(业务用户培训)/technical(技术培训)
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    trainer_id      VARCHAR(64),
    trainee_count   INTEGER DEFAULT 0,
    trainees        JSONB,                -- 参训人员列表
    training_date   DATE,
    duration_hours  DECIMAL(5,2),
    location        VARCHAR(256),         -- 线上/线下地点
    material_url    VARCHAR(512),         -- 培训材料URL
    video_url       VARCHAR(512),         -- 培训视频URL
    assessment_score DECIMAL(5,2),        -- 考核平均分
    feedback_summary TEXT,                -- 反馈总结
    status          VARCHAR(32) DEFAULT 'planned', -- planned/completed/canceled
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_training_project ON training_records(project_id);

COMMENT ON TABLE training_records IS '培训记录表（training_records）';
COMMENT ON COLUMN training_records.id IS '主键ID';
COMMENT ON COLUMN training_records.project_id IS '项目ID';
COMMENT ON COLUMN training_records.training_type IS 'admin(管理员培训)/business(业务用户培训)/technical(技术培训)';
COMMENT ON COLUMN training_records.title IS '标题';
COMMENT ON COLUMN training_records.description IS '描述';
COMMENT ON COLUMN training_records.trainer_id IS '培训师ID';
COMMENT ON COLUMN training_records.trainee_count IS '学员计数';
COMMENT ON COLUMN training_records.trainees IS '参训人员列表';
COMMENT ON COLUMN training_records.training_date IS '培训日期';
COMMENT ON COLUMN training_records.duration_hours IS '时长(小时)';
COMMENT ON COLUMN training_records.location IS '线上/线下地点';
COMMENT ON COLUMN training_records.material_url IS '培训材料URL';
COMMENT ON COLUMN training_records.video_url IS '培训视频URL';
COMMENT ON COLUMN training_records.assessment_score IS '考核平均分';
COMMENT ON COLUMN training_records.feedback_summary IS '反馈总结';
COMMENT ON COLUMN training_records.status IS 'planned/completed/canceled';
COMMENT ON COLUMN training_records.created_at IS '创建时间';
COMMENT ON COLUMN training_records.updated_at IS '更新时间';



-- ============================================================
-- 批C：成本管理(EVM) + 质量管理
-- ============================================================

-- cost_budgets 成本预算表
CREATE TABLE IF NOT EXISTS cost_budgets (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    name            VARCHAR(256) NOT NULL,
    budget_item_type VARCHAR(32) NOT NULL DEFAULT 'labor',
    wbs_item_id     VARCHAR(64),
    planned_amount  NUMERIC(14,2) NOT NULL DEFAULT 0,
    approved_amount NUMERIC(14,2) DEFAULT NULL,
    period_start    VARCHAR(7),
    period_end      VARCHAR(7),
    monthly_breakdown JSONB DEFAULT '[]',
    status          VARCHAR(32) DEFAULT 'draft',
    note            TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_cost_budgets_project ON cost_budgets(project_id);

CREATE INDEX IF NOT EXISTS idx_cost_budgets_type ON cost_budgets(budget_item_type);

CREATE INDEX IF NOT EXISTS idx_cost_budgets_status ON cost_budgets(status);

COMMENT ON TABLE cost_budgets IS '项目成本预算表：含月度预算分解（cost_budgets）';
COMMENT ON COLUMN cost_budgets.id IS '主键ID';
COMMENT ON COLUMN cost_budgets.project_id IS '项目ID';
COMMENT ON COLUMN cost_budgets.name IS '名称';
COMMENT ON COLUMN cost_budgets.budget_item_type IS 'labor/travel/procurement/other';
COMMENT ON COLUMN cost_budgets.wbs_item_id IS '关联WBS分解项';
COMMENT ON COLUMN cost_budgets.planned_amount IS '计划金额';
COMMENT ON COLUMN cost_budgets.approved_amount IS '批准金额';
COMMENT ON COLUMN cost_budgets.period_start IS '期间(格式:YYYY-MM)';
COMMENT ON COLUMN cost_budgets.period_end IS '期间(格式:YYYY-MM)';
COMMENT ON COLUMN cost_budgets.monthly_breakdown IS '月分解';
COMMENT ON COLUMN cost_budgets.status IS 'draft/approved/active/closed';
COMMENT ON COLUMN cost_budgets.note IS '备注';
COMMENT ON COLUMN cost_budgets.created_at IS '创建时间';
COMMENT ON COLUMN cost_budgets.updated_at IS '更新时间';



-- cost_entries 成本条目表
CREATE TABLE IF NOT EXISTS cost_entries (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    budget_id       VARCHAR(64),
    entry_type      VARCHAR(32) NOT NULL DEFAULT 'planned',
    cost_category   VARCHAR(32) NOT NULL DEFAULT 'labor',
    description     VARCHAR(512) NOT NULL,
    amount          NUMERIC(14,2) NOT NULL DEFAULT 0,
    period          VARCHAR(7),
    wbs_item_id     VARCHAR(64),
    work_hours      NUMERIC(10,2),
    hour_rate       NUMERIC(10,2),
    paid_to         VARCHAR(128),
    payment_date    TIMESTAMPTZ,
    receipt_url     VARCHAR(512),
    approved_by     VARCHAR(64),
    status          VARCHAR(32) DEFAULT 'pending',
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_cost_entries_project ON cost_entries(project_id);

CREATE INDEX IF NOT EXISTS idx_cost_entries_budget ON cost_entries(budget_id);

CREATE INDEX IF NOT EXISTS idx_cost_entries_period ON cost_entries(period);

CREATE INDEX IF NOT EXISTS idx_cost_entries_type ON cost_entries(entry_type);

COMMENT ON TABLE cost_entries IS '项目成本条目表：实际成本登记（cost_entries）';
COMMENT ON COLUMN cost_entries.id IS '主键ID';
COMMENT ON COLUMN cost_entries.project_id IS '项目ID';
COMMENT ON COLUMN cost_entries.budget_id IS '预算ID';
COMMENT ON COLUMN cost_entries.entry_type IS 'planned/actual';
COMMENT ON COLUMN cost_entries.cost_category IS 'labor/travel/procurement/other';
COMMENT ON COLUMN cost_entries.description IS '描述';
COMMENT ON COLUMN cost_entries.amount IS '金额';
COMMENT ON COLUMN cost_entries.period IS '期间(格式:YYYY-MM)';
COMMENT ON COLUMN cost_entries.wbs_item_id IS 'WBS条目ID';
COMMENT ON COLUMN cost_entries.work_hours IS '关联工时';
COMMENT ON COLUMN cost_entries.hour_rate IS '人力单价';
COMMENT ON COLUMN cost_entries.paid_to IS '收款方';
COMMENT ON COLUMN cost_entries.payment_date IS '回款日期';
COMMENT ON COLUMN cost_entries.receipt_url IS '回执链接';
COMMENT ON COLUMN cost_entries.approved_by IS '审批人';
COMMENT ON COLUMN cost_entries.status IS '状态';
COMMENT ON COLUMN cost_entries.created_at IS '创建时间';
COMMENT ON COLUMN cost_entries.updated_at IS '更新时间';



-- quality_checklists 质量检查清单表
CREATE TABLE IF NOT EXISTS quality_checklists (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    stage_gate      VARCHAR(32) NOT NULL,
    name            VARCHAR(256) NOT NULL,
    description     TEXT,
    items           JSONB DEFAULT '[]',
    reviewer_id     VARCHAR(64),
    status          VARCHAR(32) DEFAULT 'draft',
    reviewed_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_quality_ckl_project ON quality_checklists(project_id);

CREATE INDEX IF NOT EXISTS idx_quality_ckl_stage ON quality_checklists(stage_gate);

CREATE INDEX IF NOT EXISTS idx_quality_ckl_status ON quality_checklists(status);

COMMENT ON TABLE quality_checklists IS '质量检查清单表（quality_checklists）';
COMMENT ON COLUMN quality_checklists.id IS '主键ID';
COMMENT ON COLUMN quality_checklists.project_id IS '项目ID';
COMMENT ON COLUMN quality_checklists.stage_gate IS 'requirement/design/development/testing/deployment/acceptance';
COMMENT ON COLUMN quality_checklists.name IS '名称';
COMMENT ON COLUMN quality_checklists.description IS '描述';
COMMENT ON COLUMN quality_checklists.items IS '明细列表(JSON)';
COMMENT ON COLUMN quality_checklists.reviewer_id IS 'QA负责人';
COMMENT ON COLUMN quality_checklists.status IS 'draft/in_progress/passed/failed';
COMMENT ON COLUMN quality_checklists.reviewed_at IS '审查时间';
COMMENT ON COLUMN quality_checklists.created_at IS '创建时间';
COMMENT ON COLUMN quality_checklists.updated_at IS '更新时间';



-- stage_gate_checks 阶段门检查记录表
CREATE TABLE IF NOT EXISTS stage_gate_checks (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    milestone_id    VARCHAR(64),
    stage_gate      VARCHAR(32) NOT NULL,
    checklist_id    VARCHAR(64),
    overall_result  VARCHAR(32) DEFAULT 'pending',
    qa_reviewer_id  VARCHAR(64),
    pm_approver_id  VARCHAR(64),
    qa_comment      TEXT,
    pm_comment      TEXT,
    defect_count    INT DEFAULT 0,
    test_coverage   NUMERIC(5,2),
    review_coverage NUMERIC(5,2),
    rework_rate     NUMERIC(5,2),
    qa_approved_at  TIMESTAMPTZ,
    pm_approved_at  TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_stage_gate_project ON stage_gate_checks(project_id);

CREATE INDEX IF NOT EXISTS idx_stage_gate_milestone ON stage_gate_checks(milestone_id);

CREATE INDEX IF NOT EXISTS idx_stage_gate_stage ON stage_gate_checks(stage_gate);

COMMENT ON TABLE stage_gate_checks IS '阶段门检查表：阶段放行评审（stage_gate_checks）';
COMMENT ON COLUMN stage_gate_checks.id IS '主键ID';
COMMENT ON COLUMN stage_gate_checks.project_id IS '项目ID';
COMMENT ON COLUMN stage_gate_checks.milestone_id IS '里程碑ID';
COMMENT ON COLUMN stage_gate_checks.stage_gate IS 'requirement/design/development/testing/deployment/acceptance';
COMMENT ON COLUMN stage_gate_checks.checklist_id IS '检查清单ID';
COMMENT ON COLUMN stage_gate_checks.overall_result IS 'pending/pass/conditional_pass/fail';
COMMENT ON COLUMN stage_gate_checks.qa_reviewer_id IS 'QA评审人ID';
COMMENT ON COLUMN stage_gate_checks.pm_approver_id IS 'PM审批人ID';
COMMENT ON COLUMN stage_gate_checks.qa_comment IS 'QA意见';
COMMENT ON COLUMN stage_gate_checks.pm_comment IS 'PM意见';
COMMENT ON COLUMN stage_gate_checks.test_coverage IS '测试覆盖率%';
COMMENT ON COLUMN stage_gate_checks.review_coverage IS '评审覆盖率%';
COMMENT ON COLUMN stage_gate_checks.rework_rate IS '返工率%';
COMMENT ON COLUMN stage_gate_checks.qa_approved_at IS 'QA批准时间';
COMMENT ON COLUMN stage_gate_checks.pm_approved_at IS 'PM批准时间';
COMMENT ON COLUMN stage_gate_checks.created_at IS '创建时间';
COMMENT ON COLUMN stage_gate_checks.updated_at IS '更新时间';
COMMENT ON COLUMN stage_gate_checks.defect_count IS '缺陷数';



-- quality_metrics 质量度量指标表
CREATE TABLE IF NOT EXISTS quality_metrics (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    metric_type     VARCHAR(32) NOT NULL,
    metric_name     VARCHAR(128) NOT NULL,
    current_value   NUMERIC(10,2),
    target_value    NUMERIC(10,2),
    warning_threshold NUMERIC(10,2),
    unit            VARCHAR(32),
    measure_period  VARCHAR(7),
    trend           VARCHAR(16),
    status          VARCHAR(32) DEFAULT 'normal',
    dimension       VARCHAR(32),
    dimension_value VARCHAR(128),
    note            TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_quality_metrics_project ON quality_metrics(project_id);

CREATE INDEX IF NOT EXISTS idx_quality_metrics_type ON quality_metrics(metric_type);

CREATE INDEX IF NOT EXISTS idx_quality_metrics_period ON quality_metrics(measure_period);

COMMENT ON TABLE quality_metrics IS '质量度量指标表（quality_metrics）';
COMMENT ON COLUMN quality_metrics.id IS '主键ID';
COMMENT ON COLUMN quality_metrics.project_id IS '项目ID';
COMMENT ON COLUMN quality_metrics.metric_type IS 'defect_density/case_pass_rate/fix_duration/rework_rate/review_defect_rate/coverage/vuln_count';
COMMENT ON COLUMN quality_metrics.metric_name IS '指标名称';
COMMENT ON COLUMN quality_metrics.current_value IS '当前值';
COMMENT ON COLUMN quality_metrics.target_value IS '目标值';
COMMENT ON COLUMN quality_metrics.warning_threshold IS '警告阈值';
COMMENT ON COLUMN quality_metrics.unit IS '单位';
COMMENT ON COLUMN quality_metrics.measure_period IS '期间(格式:YYYY-MM)';
COMMENT ON COLUMN quality_metrics.trend IS 'improving/stable/degrading';
COMMENT ON COLUMN quality_metrics.status IS 'normal/warning/critical';
COMMENT ON COLUMN quality_metrics.dimension IS 'module/severity/introPhase/discoveryPhase';
COMMENT ON COLUMN quality_metrics.dimension_value IS '维度值';
COMMENT ON COLUMN quality_metrics.note IS '备注';
COMMENT ON COLUMN quality_metrics.created_at IS '创建时间';
COMMENT ON COLUMN quality_metrics.updated_at IS '更新时间';



-- ============================================================
-- 批D：变更管理增强(CCB工作流)
-- ============================================================

-- change_impact_analyses 变更影响分析表
CREATE TABLE IF NOT EXISTS change_impact_analyses (
    id                  VARCHAR(64) PRIMARY KEY,
    change_id           VARCHAR(64) NOT NULL UNIQUE,
    project_id          VARCHAR(64) NOT NULL,
    scope_impact        TEXT,
    schedule_impact     INT DEFAULT 0,
    cost_impact         NUMERIC(14,2) DEFAULT 0,
    quality_impact      TEXT,
    risk_impact         TEXT,
    resource_impact     TEXT,
    affected_tasks      JSONB DEFAULT '[]',
    affected_deliverables JSONB DEFAULT '[]',
    affected_milestones JSONB DEFAULT '[]',
    total_score         NUMERIC(5,1),
    recommendation      VARCHAR(32),
    analyzed_by         VARCHAR(64),
    analyzed_at         TIMESTAMPTZ,
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    updated_at          TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_change_impact_change ON change_impact_analyses(change_id);

CREATE INDEX IF NOT EXISTS idx_change_impact_project ON change_impact_analyses(project_id);

COMMENT ON TABLE change_impact_analyses IS '变更影响分析表（change_impact_analyses）';
COMMENT ON COLUMN change_impact_analyses.id IS '主键ID';
COMMENT ON COLUMN change_impact_analyses.change_id IS '变更ID';
COMMENT ON COLUMN change_impact_analyses.project_id IS '项目ID';
COMMENT ON COLUMN change_impact_analyses.scope_impact IS '范围影响描述';
COMMENT ON COLUMN change_impact_analyses.cost_impact IS '成本影响金额';
COMMENT ON COLUMN change_impact_analyses.quality_impact IS '质量影响描述';
COMMENT ON COLUMN change_impact_analyses.risk_impact IS '风险影响描述+新增风险';
COMMENT ON COLUMN change_impact_analyses.resource_impact IS '资源影响描述';
COMMENT ON COLUMN change_impact_analyses.affected_tasks IS '受影响任务';
COMMENT ON COLUMN change_impact_analyses.affected_deliverables IS '受影响交付物';
COMMENT ON COLUMN change_impact_analyses.affected_milestones IS '受影响里程碑';
COMMENT ON COLUMN change_impact_analyses.total_score IS '综合影响评分';
COMMENT ON COLUMN change_impact_analyses.recommendation IS '建议: approve/reject/delay';
COMMENT ON COLUMN change_impact_analyses.analyzed_by IS '分析操作人';
COMMENT ON COLUMN change_impact_analyses.analyzed_at IS '分析时间';
COMMENT ON COLUMN change_impact_analyses.created_at IS '创建时间';
COMMENT ON COLUMN change_impact_analyses.updated_at IS '更新时间';
COMMENT ON COLUMN change_impact_analyses.schedule_impact IS '进度影响天数';



-- ccb_approval_records CCB审批记录表
CREATE TABLE IF NOT EXISTS ccb_approval_records (
    id              VARCHAR(64) PRIMARY KEY,
    change_id       VARCHAR(64) NOT NULL,
    project_id      VARCHAR(64) NOT NULL,
    change_class    VARCHAR(32) NOT NULL DEFAULT 'normal',
    approval_stage  VARCHAR(32) NOT NULL,
    ccb_member_id   VARCHAR(64),
    ccb_member_name VARCHAR(128),
    decision        VARCHAR(32) NOT NULL,
    opinion         TEXT,
    conditions      TEXT,
    vote            VARCHAR(16),
    decided_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ccb_approval_change ON ccb_approval_records(change_id);

CREATE INDEX IF NOT EXISTS idx_ccb_approval_project ON ccb_approval_records(project_id);

CREATE INDEX IF NOT EXISTS idx_ccb_approval_class ON ccb_approval_records(change_class);

COMMENT ON TABLE ccb_approval_records IS 'CCB 变更审批记录表（ccb_approval_records）';
COMMENT ON COLUMN ccb_approval_records.id IS '主键ID';
COMMENT ON COLUMN ccb_approval_records.change_id IS '变更ID';
COMMENT ON COLUMN ccb_approval_records.project_id IS '项目ID';
COMMENT ON COLUMN ccb_approval_records.change_class IS 'standard/normal/emergency';
COMMENT ON COLUMN ccb_approval_records.approval_stage IS 'pm_approval/ccb_review/final_decision/post_facto';
COMMENT ON COLUMN ccb_approval_records.ccb_member_id IS 'CCB成员ID';
COMMENT ON COLUMN ccb_approval_records.ccb_member_name IS 'CCB成员名称';
COMMENT ON COLUMN ccb_approval_records.decision IS 'approve/reject/defer/conditional_approve';
COMMENT ON COLUMN ccb_approval_records.opinion IS '意见';
COMMENT ON COLUMN ccb_approval_records.conditions IS '附条件通过的条件';
COMMENT ON COLUMN ccb_approval_records.vote IS 'agree/disagree/abstain';
COMMENT ON COLUMN ccb_approval_records.decided_at IS '已决策时间';
COMMENT ON COLUMN ccb_approval_records.created_at IS '创建时间';



-- change_implementation_tasks 变更实施任务表
CREATE TABLE IF NOT EXISTS change_implementation_tasks (
    id              VARCHAR(64) PRIMARY KEY,
    change_id       VARCHAR(64) NOT NULL,
    project_id      VARCHAR(64) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    assignee_id     VARCHAR(64),
    status          VARCHAR(32) DEFAULT 'pending',
    planned_start   TIMESTAMPTZ,
    planned_end     TIMESTAMPTZ,
    actual_start    TIMESTAMPTZ,
    actual_end      TIMESTAMPTZ,
    verification_criteria TEXT,
    verified_by     VARCHAR(64),
    verified_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_change_impl_change ON change_implementation_tasks(change_id);

CREATE INDEX IF NOT EXISTS idx_change_impl_project ON change_implementation_tasks(project_id);

CREATE INDEX IF NOT EXISTS idx_change_impl_status ON change_implementation_tasks(status);

COMMENT ON TABLE change_implementation_tasks IS '变更实施任务表（change_implementation_tasks）';
COMMENT ON COLUMN change_implementation_tasks.id IS '主键ID';
COMMENT ON COLUMN change_implementation_tasks.change_id IS '变更ID';
COMMENT ON COLUMN change_implementation_tasks.project_id IS '项目ID';
COMMENT ON COLUMN change_implementation_tasks.title IS '标题';
COMMENT ON COLUMN change_implementation_tasks.description IS '描述';
COMMENT ON COLUMN change_implementation_tasks.assignee_id IS '处理人ID';
COMMENT ON COLUMN change_implementation_tasks.status IS 'pending/in_progress/completed/verified';
COMMENT ON COLUMN change_implementation_tasks.planned_start IS '计划开始';
COMMENT ON COLUMN change_implementation_tasks.planned_end IS '计划结束';
COMMENT ON COLUMN change_implementation_tasks.actual_start IS '实际开始';
COMMENT ON COLUMN change_implementation_tasks.actual_end IS '实际结束';
COMMENT ON COLUMN change_implementation_tasks.verification_criteria IS '验证标准';
COMMENT ON COLUMN change_implementation_tasks.verified_by IS '验证操作人';
COMMENT ON COLUMN change_implementation_tasks.verified_at IS '验证时间';
COMMENT ON COLUMN change_implementation_tasks.created_at IS '创建时间';
COMMENT ON COLUMN change_implementation_tasks.updated_at IS '更新时间';



-- ============================================================
-- 批E：资源管理 + 模板管理
-- ============================================================

-- resource_allocations 资源分配表
CREATE TABLE IF NOT EXISTS resource_allocations (
    id                  VARCHAR(64) PRIMARY KEY,
    project_id          VARCHAR(64) NOT NULL,
    user_id             VARCHAR(64) NOT NULL,
    role                VARCHAR(64) NOT NULL,
    allocation_percent  NUMERIC(5,2) DEFAULT 100,
    planned_start       TIMESTAMPTZ,
    planned_end         TIMESTAMPTZ,
    actual_start        TIMESTAMPTZ,
    actual_end          TIMESTAMPTZ,
    billed_hours        NUMERIC(10,2),
    hour_rate           NUMERIC(10,2),
    status              VARCHAR(32) DEFAULT 'planned',
    note                TEXT,
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    updated_at          TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_resource_alloc_project ON resource_allocations(project_id);

CREATE INDEX IF NOT EXISTS idx_resource_alloc_user ON resource_allocations(user_id);

CREATE INDEX IF NOT EXISTS idx_resource_alloc_status ON resource_allocations(status);

COMMENT ON TABLE resource_allocations IS '资源分配表：人员占用与排期（resource_allocations）';
COMMENT ON COLUMN resource_allocations.id IS '主键ID';
COMMENT ON COLUMN resource_allocations.project_id IS '项目ID';
COMMENT ON COLUMN resource_allocations.user_id IS '用户ID';
COMMENT ON COLUMN resource_allocations.role IS 'PM/Architect/Developer/QA/BA/Designer';
COMMENT ON COLUMN resource_allocations.allocation_percent IS '分配比例0-100%';
COMMENT ON COLUMN resource_allocations.planned_start IS '计划开始';
COMMENT ON COLUMN resource_allocations.planned_end IS '计划结束';
COMMENT ON COLUMN resource_allocations.actual_start IS '实际开始';
COMMENT ON COLUMN resource_allocations.actual_end IS '实际结束';
COMMENT ON COLUMN resource_allocations.billed_hours IS '已开票小时数';
COMMENT ON COLUMN resource_allocations.hour_rate IS '小时率';
COMMENT ON COLUMN resource_allocations.status IS 'planned/active/completed';
COMMENT ON COLUMN resource_allocations.note IS '备注';
COMMENT ON COLUMN resource_allocations.created_at IS '创建时间';
COMMENT ON COLUMN resource_allocations.updated_at IS '更新时间';



-- resource_calendars 资源日历表
CREATE TABLE IF NOT EXISTS resource_calendars (
    id              VARCHAR(64) PRIMARY KEY,
    user_id         VARCHAR(64) NOT NULL,
    "date"           DATE NOT NULL,
    day_type        VARCHAR(16) DEFAULT 'working',
    available_hours NUMERIC(4,1) DEFAULT 8,
    project_id      VARCHAR(64),
    note            TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(user_id, "date")
);

CREATE INDEX IF NOT EXISTS idx_resource_cal_user ON resource_calendars(user_id);

CREATE INDEX IF NOT EXISTS idx_resource_cal_date ON resource_calendars("date");

CREATE INDEX IF NOT EXISTS idx_resource_cal_project ON resource_calendars(project_id);

COMMENT ON TABLE resource_calendars IS '资源日历表：可用性与请假（resource_calendars）';
COMMENT ON COLUMN resource_calendars.id IS '主键ID';
COMMENT ON COLUMN resource_calendars.user_id IS '用户ID';
COMMENT ON COLUMN resource_calendars.day_type IS 'working/holiday/leave/overtime';
COMMENT ON COLUMN resource_calendars.available_hours IS '可用小时数';
COMMENT ON COLUMN resource_calendars.project_id IS '项目ID';
COMMENT ON COLUMN resource_calendars.note IS '备注';
COMMENT ON COLUMN resource_calendars.created_at IS '创建时间';
COMMENT ON COLUMN resource_calendars."date" IS 'YYYY-MM-DD';



-- skill_matrices 技能矩阵表
CREATE TABLE IF NOT EXISTS skill_matrices (
    id                  VARCHAR(64) PRIMARY KEY,
    user_id             VARCHAR(64) NOT NULL,
    skill_name          VARCHAR(128) NOT NULL,
    skill_category      VARCHAR(64),
    proficiency_level   VARCHAR(16),
    years_experience    NUMERIC(4,1),
    certifications      JSONB DEFAULT '[]',
    last_used_date      TIMESTAMPTZ,
    verified            BOOLEAN DEFAULT FALSE,
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    updated_at          TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_skill_user ON skill_matrices(user_id);

CREATE INDEX IF NOT EXISTS idx_skill_name ON skill_matrices(skill_name);

CREATE INDEX IF NOT EXISTS idx_skill_category ON skill_matrices(skill_category);

COMMENT ON TABLE skill_matrices IS '技能矩阵表（skill_matrices）';
COMMENT ON COLUMN skill_matrices.id IS '主键ID';
COMMENT ON COLUMN skill_matrices.user_id IS '用户ID';
COMMENT ON COLUMN skill_matrices.skill_name IS '技能名称';
COMMENT ON COLUMN skill_matrices.skill_category IS 'language/framework/tool/domain/soft';
COMMENT ON COLUMN skill_matrices.proficiency_level IS 'beginner/intermediate/advanced/expert';
COMMENT ON COLUMN skill_matrices.years_experience IS '从业年限';
COMMENT ON COLUMN skill_matrices.certifications IS '持有认证(JSON)';
COMMENT ON COLUMN skill_matrices.last_used_date IS '最后已使用日期';
COMMENT ON COLUMN skill_matrices.verified IS '验证';
COMMENT ON COLUMN skill_matrices.created_at IS '创建时间';
COMMENT ON COLUMN skill_matrices.updated_at IS '更新时间';


