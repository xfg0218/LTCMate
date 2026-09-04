-- ============================================================
-- 售后与运维（16_support）
-- support_tickets / sla_configs / change_requests / 满意度 / operation_logs / incident_reports
-- / service_reports / service_improvement_plans
-- 表数量: 8
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- Phase 5: 售后客户成功 (After-sales & Customer Success) — 阶段11, 48项
-- ============================================================

-- 工单管理
CREATE TABLE IF NOT EXISTS support_tickets (
    id              VARCHAR(64) PRIMARY KEY,
    ticket_number   VARCHAR(64) UNIQUE NOT NULL,
    customer_id     VARCHAR(64) NOT NULL,
    contract_id     VARCHAR(64),
    project_id      VARCHAR(64),
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    ticket_type     VARCHAR(32),          -- bug(缺陷)/feature_request(需求)/question(咨询)/complaint(投诉)/incident(故障)/change(变更)
    priority        VARCHAR(16) DEFAULT 'medium', -- low/medium/high/urgent(P0-P3)
    channel         VARCHAR(32),          -- phone(电话)/email(邮件)/portal(门户)/im(即时通讯)/on_site(现场)
    status          VARCHAR(32) DEFAULT 'open', -- open/assigned/in_progress/resolved/verified/closed/reopened/escalated
    assignee_id     VARCHAR(64),
    reporter_id     VARCHAR(64),
    reporter_name   VARCHAR(128),         -- 报告人姓名(外部)
    reporter_contact VARCHAR(128),        -- 报告人联系方式
    sla_due_at      TIMESTAMPTZ,          -- SLA到期时间
    resolved_at     TIMESTAMPTZ,
    closed_at       TIMESTAMPTZ,
    resolution      TEXT,
    satisfaction_score INTEGER,           -- 满意度评分 1-5
    satisfaction_comment TEXT,
    related_kb_id   VARCHAR(64),          -- 关联知识库文章
    escalation_level INTEGER DEFAULT 0,   -- 升级级别 0=L1, 1=L2, 2=L3
    sla_response_due_at VARCHAR(32),      -- SLA响应截止时间
    first_response_at VARCHAR(32),        -- 首次响应时间
    sla_warn_stage  VARCHAR(8) DEFAULT '',-- SLA预警阶段 空/50/80/100
    sla_breached    BOOLEAN DEFAULT FALSE,-- SLA是否违约
    complaint_level VARCHAR(16),          -- 投诉级别 normal/serious/major
    verified_at     VARCHAR(32),          -- 客户验证时间
    tags            JSONB,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_tickets_customer ON support_tickets(customer_id);

CREATE INDEX IF NOT EXISTS idx_tickets_status ON support_tickets(status);

CREATE INDEX IF NOT EXISTS idx_tickets_priority ON support_tickets(priority);

CREATE INDEX IF NOT EXISTS idx_tickets_assignee ON support_tickets(assignee_id);

CREATE INDEX IF NOT EXISTS idx_tickets_sla ON support_tickets(sla_due_at);

CREATE INDEX IF NOT EXISTS idx_tickets_type ON support_tickets(ticket_type);

COMMENT ON TABLE support_tickets IS '售后工单表（support_tickets）';
COMMENT ON COLUMN support_tickets.id IS '主键ID';
COMMENT ON COLUMN support_tickets.ticket_number IS '票编号';
COMMENT ON COLUMN support_tickets.customer_id IS '客户ID';
COMMENT ON COLUMN support_tickets.contract_id IS '合同ID';
COMMENT ON COLUMN support_tickets.project_id IS '项目ID';
COMMENT ON COLUMN support_tickets.title IS '标题';
COMMENT ON COLUMN support_tickets.description IS '描述';
COMMENT ON COLUMN support_tickets.ticket_type IS 'bug(缺陷)/feature_request(需求)/question(咨询)/complaint(投诉)/incident(故障)/change(变更)';
COMMENT ON COLUMN support_tickets.priority IS 'low/medium/high/urgent(P0-P3)';
COMMENT ON COLUMN support_tickets.channel IS 'phone(电话)/email(邮件)/portal(门户)/im(即时通讯)/on_site(现场)';
COMMENT ON COLUMN support_tickets.status IS 'open/assigned/in_progress/resolved/verified/closed/reopened/escalated';
COMMENT ON COLUMN support_tickets.assignee_id IS '处理人ID';
COMMENT ON COLUMN support_tickets.reporter_id IS '报告人ID';
COMMENT ON COLUMN support_tickets.reporter_name IS '报告人姓名(外部)';
COMMENT ON COLUMN support_tickets.reporter_contact IS '报告人联系方式';
COMMENT ON COLUMN support_tickets.sla_due_at IS 'SLA到期时间';
COMMENT ON COLUMN support_tickets.resolved_at IS '解决时间';
COMMENT ON COLUMN support_tickets.closed_at IS '关单时间';
COMMENT ON COLUMN support_tickets.resolution IS '解决方式';
COMMENT ON COLUMN support_tickets.satisfaction_score IS '满意度评分 1-5';
COMMENT ON COLUMN support_tickets.satisfaction_comment IS '满意度意见';
COMMENT ON COLUMN support_tickets.related_kb_id IS '关联知识库文章';
COMMENT ON COLUMN support_tickets.escalation_level IS '升级级别 0=L1, 1=L2, 2=L3';
COMMENT ON COLUMN support_tickets.sla_response_due_at IS 'SLA响应截止时间（创建时按sla_configs计算）';
COMMENT ON COLUMN support_tickets.first_response_at IS '首次响应时间（受理/分配/处理任一动作记录）';
COMMENT ON COLUMN support_tickets.sla_warn_stage IS 'SLA主动预警阶段空/50/80/100（调度器幂等标记）';
COMMENT ON COLUMN support_tickets.sla_breached IS 'SLA是否已违约（到期未解决）';
COMMENT ON COLUMN support_tickets.complaint_level IS '投诉级别：normal一般/serious严重/major重大（投诉专流）';
COMMENT ON COLUMN support_tickets.verified_at IS '客户验证时间（resolved→verified/closed）';
COMMENT ON COLUMN support_tickets.tags IS '标签列表(JSON)';
COMMENT ON COLUMN support_tickets.created_at IS '创建时间';
COMMENT ON COLUMN support_tickets.updated_at IS '更新时间';



-- SLA配置
CREATE TABLE IF NOT EXISTS sla_configs (
    id              VARCHAR(64) PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    contract_id     VARCHAR(64),
    customer_id     VARCHAR(64),
    priority        VARCHAR(16),          -- P0/P1/P2/P3
    response_time_min INTEGER,            -- 响应时间(分钟)
    resolution_time_min INTEGER,          -- 解决时间(分钟)
    availability_pct DECIMAL(5,2),        -- 可用性要求%
    support_hours   VARCHAR(32),          -- 5x8(工作日)/7x24(全天候)/7x8
    description     TEXT,
    status          VARCHAR(32) DEFAULT 'active',
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_sla_contract ON sla_configs(contract_id);

COMMENT ON TABLE sla_configs IS 'SLA 配置表：服务等级协议（sla_configs）';
COMMENT ON COLUMN sla_configs.id IS '主键ID';
COMMENT ON COLUMN sla_configs.name IS '名称';
COMMENT ON COLUMN sla_configs.contract_id IS '合同ID';
COMMENT ON COLUMN sla_configs.customer_id IS '客户ID';
COMMENT ON COLUMN sla_configs.priority IS 'P0/P1/P2/P3';
COMMENT ON COLUMN sla_configs.response_time_min IS '响应时间(分钟)';
COMMENT ON COLUMN sla_configs.resolution_time_min IS '解决时间(分钟)';
COMMENT ON COLUMN sla_configs.availability_pct IS '可用性要求%';
COMMENT ON COLUMN sla_configs.support_hours IS '5x8(工作日)/7x24(全天候)/7x8';
COMMENT ON COLUMN sla_configs.description IS '描述';
COMMENT ON COLUMN sla_configs.status IS '状态';
COMMENT ON COLUMN sla_configs.created_at IS '创建时间';
COMMENT ON COLUMN sla_configs.updated_at IS '更新时间';



-- 变更申请（售后）
CREATE TABLE IF NOT EXISTS change_requests (
    id              VARCHAR(64) PRIMARY KEY,
    customer_id     VARCHAR(64) NOT NULL,
    contract_id     VARCHAR(64),
    project_id      VARCHAR(64),
    ticket_id       VARCHAR(64),          -- 关联工单
    title           VARCHAR(256) NOT NULL,
    description     TEXT NOT NULL,
    change_type     VARCHAR(32),          -- emergency(紧急)/standard(标准)/normal(常规)
    change_category VARCHAR(32),          -- feature(功能)/config(配置)/data(数据)/infrastructure(基础设施)
    impact_analysis TEXT,
    impact_cost     DECIMAL(14,2),
    impact_schedule INTEGER,              -- 影响天数
    risk_assessment TEXT,
    status          VARCHAR(32) DEFAULT 'submitted', -- submitted/under_review/approved/rejected/implemented/verified/closed
    applicant_id    VARCHAR(64),
    ccb_members     JSONB,                -- CCB评审成员
    approver_id     VARCHAR(64),
    approved_at     TIMESTAMPTZ,
    implementer_id  VARCHAR(64),
    implemented_at  TIMESTAMPTZ,
    verified_at     TIMESTAMPTZ,
    implementation_notes TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_changes_req_customer ON change_requests(customer_id);

CREATE INDEX IF NOT EXISTS idx_changes_req_status ON change_requests(status);

COMMENT ON TABLE change_requests IS '变更申请表：售后变更（change_requests）';
COMMENT ON COLUMN change_requests.id IS '主键ID';
COMMENT ON COLUMN change_requests.customer_id IS '客户ID';
COMMENT ON COLUMN change_requests.contract_id IS '合同ID';
COMMENT ON COLUMN change_requests.project_id IS '项目ID';
COMMENT ON COLUMN change_requests.ticket_id IS '关联工单';
COMMENT ON COLUMN change_requests.title IS '标题';
COMMENT ON COLUMN change_requests.description IS '描述';
COMMENT ON COLUMN change_requests.change_type IS 'emergency(紧急)/standard(标准)/normal(常规)';
COMMENT ON COLUMN change_requests.change_category IS 'feature(功能)/config(配置)/data(数据)/infrastructure(基础设施)';
COMMENT ON COLUMN change_requests.impact_analysis IS '影响分析';
COMMENT ON COLUMN change_requests.impact_cost IS '影响成本';
COMMENT ON COLUMN change_requests.impact_schedule IS '影响天数';
COMMENT ON COLUMN change_requests.risk_assessment IS '风险评估';
COMMENT ON COLUMN change_requests.status IS 'submitted/under_review/approved/rejected/implemented/verified/closed';
COMMENT ON COLUMN change_requests.applicant_id IS '申请人ID';
COMMENT ON COLUMN change_requests.ccb_members IS 'CCB评审成员';
COMMENT ON COLUMN change_requests.approver_id IS '审批人ID';
COMMENT ON COLUMN change_requests.approved_at IS '批准时间';
COMMENT ON COLUMN change_requests.implementer_id IS '实施人ID';
COMMENT ON COLUMN change_requests.implemented_at IS '已实施时间';
COMMENT ON COLUMN change_requests.verified_at IS '验证时间';
COMMENT ON COLUMN change_requests.implementation_notes IS '实施备注';
COMMENT ON COLUMN change_requests.created_at IS '创建时间';
COMMENT ON COLUMN change_requests.updated_at IS '更新时间';



-- 客户满意度调研
CREATE TABLE IF NOT EXISTS customer_satisfaction_surveys (
    id              VARCHAR(64) PRIMARY KEY,
    customer_id     VARCHAR(64) NOT NULL,
    contract_id     VARCHAR(64),
    project_id      VARCHAR(64),
    survey_type     VARCHAR(32),          -- nps(净推荐值)/csat(满意度)/ces(费力指数)/qbr(季度回顾)
    survey_period   VARCHAR(16),          -- Q1/Q2/Q3/Q4/2026/等
    nps_score       INTEGER,              -- NPS分数 -100~100
    csat_score      DECIMAL(3,2),         -- CSAT 1-5
    ces_score       DECIMAL(3,2),         -- CES 1-7
    response_rate   DECIMAL(5,2),         -- 回收率%
    responses       JSONB,                -- 回复明细数组
    summary         TEXT,                 -- 调研总结
    action_items    JSONB,                -- 改进行动项
    conducted_by    VARCHAR(64),
    conducted_at    DATE,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_csat_customer ON customer_satisfaction_surveys(customer_id);

CREATE INDEX IF NOT EXISTS idx_csat_type ON customer_satisfaction_surveys(survey_type);

COMMENT ON TABLE customer_satisfaction_surveys IS '客户满意度调查表（customer_satisfaction_surveys）';
COMMENT ON COLUMN customer_satisfaction_surveys.id IS '主键ID';
COMMENT ON COLUMN customer_satisfaction_surveys.customer_id IS '客户ID';
COMMENT ON COLUMN customer_satisfaction_surveys.contract_id IS '合同ID';
COMMENT ON COLUMN customer_satisfaction_surveys.project_id IS '项目ID';
COMMENT ON COLUMN customer_satisfaction_surveys.survey_type IS 'nps(净推荐值)/csat(满意度)/ces(费力指数)/qbr(季度回顾)';
COMMENT ON COLUMN customer_satisfaction_surveys.survey_period IS 'Q1/Q2/Q3/Q4/2026/等';
COMMENT ON COLUMN customer_satisfaction_surveys.nps_score IS 'NPS分数 -100~100';
COMMENT ON COLUMN customer_satisfaction_surveys.csat_score IS 'CSAT满意度评分(1-5)';
COMMENT ON COLUMN customer_satisfaction_surveys.ces_score IS 'CES费力度评分(1-7)';
COMMENT ON COLUMN customer_satisfaction_surveys.response_rate IS '回收率%';
COMMENT ON COLUMN customer_satisfaction_surveys.responses IS '回复明细数组';
COMMENT ON COLUMN customer_satisfaction_surveys.summary IS '调研总结';
COMMENT ON COLUMN customer_satisfaction_surveys.action_items IS '改进行动项';
COMMENT ON COLUMN customer_satisfaction_surveys.conducted_by IS '执行人';
COMMENT ON COLUMN customer_satisfaction_surveys.conducted_at IS '执行时间';
COMMENT ON COLUMN customer_satisfaction_surveys.created_at IS '创建时间';
COMMENT ON COLUMN customer_satisfaction_surveys.updated_at IS '更新时间';



-- 运维日志
CREATE TABLE IF NOT EXISTS operation_logs (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64),
    customer_id     VARCHAR(64),
    log_type        VARCHAR(32),          -- inspection(巡检)/maintenance(维护)/backup(备份)/patch(补丁)/alarm(告警)/drill(演练)
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    log_date        DATE NOT NULL,
    operator_id     VARCHAR(64),
    duration_min    INTEGER,              -- 持续时间(分钟)
    result          VARCHAR(32),          -- success/warning/failed
    issues_found    TEXT,
    actions_taken   TEXT,
    attachments     JSONB,                -- 附件URL数组
    created_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_oplogs_project ON operation_logs(project_id);

CREATE INDEX IF NOT EXISTS idx_oplogs_customer ON operation_logs(customer_id);

CREATE INDEX IF NOT EXISTS idx_oplogs_date ON operation_logs(log_date);

COMMENT ON TABLE operation_logs IS '运维日志表（operation_logs）';
COMMENT ON COLUMN operation_logs.id IS '主键ID';
COMMENT ON COLUMN operation_logs.project_id IS '项目ID';
COMMENT ON COLUMN operation_logs.customer_id IS '客户ID';
COMMENT ON COLUMN operation_logs.log_type IS 'inspection(巡检)/maintenance(维护)/backup(备份)/patch(补丁)/alarm(告警)/drill(演练)';
COMMENT ON COLUMN operation_logs.title IS '标题';
COMMENT ON COLUMN operation_logs.description IS '描述';
COMMENT ON COLUMN operation_logs.log_date IS '日志日期';
COMMENT ON COLUMN operation_logs.operator_id IS '操作人ID';
COMMENT ON COLUMN operation_logs.duration_min IS '持续时间(分钟)';
COMMENT ON COLUMN operation_logs.result IS 'success/warning/failed';
COMMENT ON COLUMN operation_logs.issues_found IS '问题找到';
COMMENT ON COLUMN operation_logs.actions_taken IS '已采取措施';
COMMENT ON COLUMN operation_logs.attachments IS '附件URL数组';
COMMENT ON COLUMN operation_logs.created_at IS '创建时间';



-- 故障报告
CREATE TABLE IF NOT EXISTS incident_reports (
    id              VARCHAR(64) PRIMARY KEY,
    ticket_id       VARCHAR(64),          -- 关联工单
    project_id      VARCHAR(64),
    customer_id     VARCHAR(64),
    title           VARCHAR(256) NOT NULL,
    incident_type   VARCHAR(32),          -- system_down(系统宕机)/data_loss(数据丢失)/security(安全)/performance(性能)/function_error(功能错误)
    severity        VARCHAR(16),          -- P0(严重)/P1(高)/P2(中)/P3(低)
    detected_at     TIMESTAMPTZ NOT NULL,
    resolved_at     TIMESTAMPTZ,
    downtime_duration_min INTEGER,        -- 停机时长(分钟)
    affected_users  INTEGER,              -- 影响用户数
    root_cause      TEXT,                 -- 根因分析
    impact_analysis TEXT,                 -- 影响分析
    resolution      TEXT,                 -- 解决方案
    preventive_actions TEXT,              -- 预防措施
    postmortem      TEXT,                 -- 复盘总结
    status          VARCHAR(32) DEFAULT 'investigating', -- investigating/resolved/postmortem/closed
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_incidents_project ON incident_reports(project_id);

CREATE INDEX IF NOT EXISTS idx_incidents_severity ON incident_reports(severity);

CREATE INDEX IF NOT EXISTS idx_incidents_status ON incident_reports(status);

COMMENT ON TABLE incident_reports IS '故障报告表（incident_reports）';
COMMENT ON COLUMN incident_reports.id IS '主键ID';
COMMENT ON COLUMN incident_reports.ticket_id IS '关联工单';
COMMENT ON COLUMN incident_reports.project_id IS '项目ID';
COMMENT ON COLUMN incident_reports.customer_id IS '客户ID';
COMMENT ON COLUMN incident_reports.title IS '标题';
COMMENT ON COLUMN incident_reports.incident_type IS 'system_down(系统宕机)/data_loss(数据丢失)/security(安全)/performance(性能)/function_error(功能错误)';
COMMENT ON COLUMN incident_reports.severity IS 'P0(严重)/P1(高)/P2(中)/P3(低)';
COMMENT ON COLUMN incident_reports.detected_at IS '发现时间';
COMMENT ON COLUMN incident_reports.resolved_at IS '解决时间';
COMMENT ON COLUMN incident_reports.downtime_duration_min IS '停机时长(分钟)';
COMMENT ON COLUMN incident_reports.affected_users IS '影响用户数';
COMMENT ON COLUMN incident_reports.root_cause IS '根因分析';
COMMENT ON COLUMN incident_reports.impact_analysis IS '影响分析';
COMMENT ON COLUMN incident_reports.resolution IS '解决方案';
COMMENT ON COLUMN incident_reports.preventive_actions IS '预防措施';
COMMENT ON COLUMN incident_reports.postmortem IS '复盘总结';
COMMENT ON COLUMN incident_reports.status IS 'investigating/resolved/postmortem/closed';
COMMENT ON COLUMN incident_reports.created_at IS '创建时间';
COMMENT ON COLUMN incident_reports.updated_at IS '更新时间';



-- ============================================================
-- 增量5: 售后服务报告与改进（留存闭环 CS-03，#461-464）
-- ============================================================

-- 服务报告（运维月报/季度/年度）
CREATE TABLE IF NOT EXISTS service_reports (
    id              VARCHAR(64) PRIMARY KEY,
    report_number   VARCHAR(64) UNIQUE NOT NULL,
    customer_id     VARCHAR(64) NOT NULL,
    customer_name   VARCHAR(256),
    report_type     VARCHAR(16) NOT NULL,   -- monthly(运维月报)/quarterly(季度)/annual(年度)
    period          VARCHAR(16) NOT NULL,   -- 2026-07 / 2026-Q3 / 2026
    ticket_total    INTEGER DEFAULT 0,      -- 周期内工单总数
    ticket_resolved INTEGER DEFAULT 0,      -- 已解决/关闭数
    sla_compliance_pct DECIMAL(5,2),        -- SLA达成率%
    incident_count  INTEGER DEFAULT 0,      -- 故障数
    avg_satisfaction DECIMAL(3,2),          -- 平均满意度(1-5)
    health_score    INTEGER,                -- 期末客户健康度
    ops_summary     TEXT,                   -- 运维工作总结
    improvement     TEXT,                   -- 改进建议
    status          VARCHAR(16) DEFAULT 'draft', -- draft(草稿)/published(已发布)
    is_auto         BOOLEAN DEFAULT FALSE,  -- 是否调度器自动生成
    generated_by    VARCHAR(64),
    published_at    VARCHAR(32),
    remark          TEXT,
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32),
    UNIQUE (customer_id, report_type, period)
);

CREATE INDEX IF NOT EXISTS idx_service_reports_customer ON service_reports(customer_id);

CREATE INDEX IF NOT EXISTS idx_service_reports_type_period ON service_reports(report_type, period);

COMMENT ON TABLE service_reports IS '售后服务报告表：运维月报/季度/年度服务报告（service_reports）';
COMMENT ON COLUMN service_reports.id IS '主键ID';
COMMENT ON COLUMN service_reports.report_number IS '报告编号 SRV-YYYYMM-XXXX';
COMMENT ON COLUMN service_reports.customer_id IS '客户ID';
COMMENT ON COLUMN service_reports.customer_name IS '客户名称';
COMMENT ON COLUMN service_reports.report_type IS 'monthly(运维月报)/quarterly(季度报告)/annual(年度报告)';
COMMENT ON COLUMN service_reports.period IS '报告周期：2026-07月度/2026-Q3季度/2026年度';
COMMENT ON COLUMN service_reports.ticket_total IS '周期内工单总数';
COMMENT ON COLUMN service_reports.ticket_resolved IS '已解决/关闭工单数';
COMMENT ON COLUMN service_reports.sla_compliance_pct IS 'SLA达成率%';
COMMENT ON COLUMN service_reports.incident_count IS '故障数';
COMMENT ON COLUMN service_reports.avg_satisfaction IS '平均满意度(1-5)';
COMMENT ON COLUMN service_reports.health_score IS '期末客户健康度';
COMMENT ON COLUMN service_reports.ops_summary IS '运维工作总结';
COMMENT ON COLUMN service_reports.improvement IS '改进建议';
COMMENT ON COLUMN service_reports.status IS 'draft(草稿)/published(已发布)';
COMMENT ON COLUMN service_reports.is_auto IS '是否调度器自动生成';
COMMENT ON COLUMN service_reports.generated_by IS '生成人ID（自动为system）';
COMMENT ON COLUMN service_reports.published_at IS '发布时间';
COMMENT ON COLUMN service_reports.remark IS '备注';
COMMENT ON COLUMN service_reports.created_at IS '创建时间';
COMMENT ON COLUMN service_reports.updated_at IS '更新时间';

-- 服务改进计划
CREATE TABLE IF NOT EXISTS service_improvement_plans (
    id              VARCHAR(64) PRIMARY KEY,
    customer_id     VARCHAR(64) NOT NULL,
    report_id       VARCHAR(64),            -- 来源服务报告
    title           VARCHAR(256) NOT NULL,
    priority        VARCHAR(16) DEFAULT 'medium', -- low/medium/high
    measures        TEXT,                   -- 改进措施
    owner_id        VARCHAR(64),
    due_date        VARCHAR(32),
    status          VARCHAR(16) DEFAULT 'open', -- open/in_progress/done/cancelled
    result          TEXT,                   -- 改进结果
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_improvement_customer ON service_improvement_plans(customer_id);

CREATE INDEX IF NOT EXISTS idx_improvement_status ON service_improvement_plans(status);

COMMENT ON TABLE service_improvement_plans IS '服务改进计划表：服务报告衍生的改进项跟踪（service_improvement_plans）';
COMMENT ON COLUMN service_improvement_plans.id IS '主键ID';
COMMENT ON COLUMN service_improvement_plans.customer_id IS '客户ID';
COMMENT ON COLUMN service_improvement_plans.report_id IS '来源服务报告ID';
COMMENT ON COLUMN service_improvement_plans.title IS '改进项标题';
COMMENT ON COLUMN service_improvement_plans.priority IS 'low/medium/high';
COMMENT ON COLUMN service_improvement_plans.measures IS '改进措施';
COMMENT ON COLUMN service_improvement_plans.owner_id IS '负责人ID';
COMMENT ON COLUMN service_improvement_plans.due_date IS '截止日期';
COMMENT ON COLUMN service_improvement_plans.status IS 'open/in_progress/done/cancelled';
COMMENT ON COLUMN service_improvement_plans.result IS '改进结果';
COMMENT ON COLUMN service_improvement_plans.created_at IS '创建时间';
COMMENT ON COLUMN service_improvement_plans.updated_at IS '更新时间';


