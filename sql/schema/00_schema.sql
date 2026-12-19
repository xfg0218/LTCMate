-- ============================================================
-- LTCMate PostgreSQL 最终态 DDL
-- PostgreSQL 17/18.x；共 201 张表。
--
-- 本文件是唯一结构来源，包含表、序列、字段最终类型、默认值、
-- 主键、唯一/检查/外键约束、索引及 COMMENT；不含迁移过程 DML。
-- 仅用于空数据库初始化，执行失败会整体回滚。
-- ============================================================

BEGIN;

CREATE TABLE public.ab_tests (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    channel character varying(16),
    subject_a character varying(256),
    content_a text,
    subject_b character varying(256),
    content_b text,
    split_pct integer DEFAULT 50,
    status character varying(16) DEFAULT 'running'::character varying,
    created_by character varying(64),
    created_at character varying(32),
    updated_at character varying(32)
);

COMMENT ON TABLE public.ab_tests IS 'A/B测试表：培育触达文案分组实验（ab_tests）';

COMMENT ON COLUMN public.ab_tests.id IS '主键ID';

COMMENT ON COLUMN public.ab_tests.name IS '实验名称';

COMMENT ON COLUMN public.ab_tests.channel IS '实验渠道：sms/email/wechat';

COMMENT ON COLUMN public.ab_tests.subject_a IS 'A组主题';

COMMENT ON COLUMN public.ab_tests.content_a IS 'A组文案';

COMMENT ON COLUMN public.ab_tests.subject_b IS 'B组主题';

COMMENT ON COLUMN public.ab_tests.content_b IS 'B组文案';

COMMENT ON COLUMN public.ab_tests.split_pct IS 'A组流量百分比(0-100)';

COMMENT ON COLUMN public.ab_tests.status IS 'running/stopped';

COMMENT ON COLUMN public.ab_tests.created_by IS '创建人ID';

COMMENT ON COLUMN public.ab_tests.created_at IS '创建时间';

COMMENT ON COLUMN public.ab_tests.updated_at IS '更新时间';

CREATE TABLE public.accounts_receivable (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    contract_id character varying(64),
    invoice_id character varying(64),
    original_amount numeric(14,2) NOT NULL,
    received_amount numeric(14,2) DEFAULT 0,
    balance numeric(14,2) NOT NULL,
    due_date date,
    aging_days integer DEFAULT 0,
    aging_bucket character varying(16),
    status character varying(32) DEFAULT 'open'::character varying,
    collection_actions jsonb,
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_ar_contract_not_empty CHECK (((contract_id IS NULL) OR ((contract_id)::text <> ''::text))),
    CONSTRAINT chk_ar_invoice_not_empty CHECK (((invoice_id IS NULL) OR ((invoice_id)::text <> ''::text)))
);

COMMENT ON TABLE public.accounts_receivable IS '应收账款表（accounts_receivable）';

COMMENT ON COLUMN public.accounts_receivable.id IS '主键ID';

COMMENT ON COLUMN public.accounts_receivable.customer_id IS '客户ID';

COMMENT ON COLUMN public.accounts_receivable.contract_id IS '合同ID';

COMMENT ON COLUMN public.accounts_receivable.invoice_id IS '发票ID';

COMMENT ON COLUMN public.accounts_receivable.original_amount IS '原始应收金额';

COMMENT ON COLUMN public.accounts_receivable.received_amount IS '已收金额';

COMMENT ON COLUMN public.accounts_receivable.balance IS '余额';

COMMENT ON COLUMN public.accounts_receivable.due_date IS '到期日';

COMMENT ON COLUMN public.accounts_receivable.aging_days IS '账龄天数';

COMMENT ON COLUMN public.accounts_receivable.aging_bucket IS 'current(0-30)/31-60/61-90/90+';

COMMENT ON COLUMN public.accounts_receivable.status IS 'open/partially_paid/paid/overdue/bad_debt';

COMMENT ON COLUMN public.accounts_receivable.collection_actions IS '催收记录数组';

COMMENT ON COLUMN public.accounts_receivable.remark IS '备注';

COMMENT ON COLUMN public.accounts_receivable.created_at IS '创建时间';

COMMENT ON COLUMN public.accounts_receivable.updated_at IS '更新时间';

CREATE TABLE public.action_items (
    id character varying(64) NOT NULL,
    meeting_id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    meeting_type character varying(32),
    meeting_title character varying(512),
    title character varying(512) NOT NULL,
    description text,
    assigned_to character varying(64),
    assigned_name character varying(128),
    due_date date,
    priority character varying(8) DEFAULT 'medium'::character varying,
    status character varying(16) DEFAULT 'pending'::character varying,
    completed_at timestamp with time zone,
    verified_by character varying(64),
    verified_at timestamp with time zone,
    result_note text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_action_items_meeting_id_not_empty CHECK (((meeting_id)::text <> ''::text)),
    CONSTRAINT chk_action_items_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.action_items IS '会议行动项表（action_items）';

COMMENT ON COLUMN public.action_items.id IS '主键ID';

COMMENT ON COLUMN public.action_items.meeting_id IS '会议ID';

COMMENT ON COLUMN public.action_items.project_id IS '项目ID';

COMMENT ON COLUMN public.action_items.meeting_type IS '会议类型';

COMMENT ON COLUMN public.action_items.meeting_title IS '会议标题';

COMMENT ON COLUMN public.action_items.title IS '标题';

COMMENT ON COLUMN public.action_items.description IS '描述';

COMMENT ON COLUMN public.action_items.assigned_to IS '负责人ID';

COMMENT ON COLUMN public.action_items.assigned_name IS '分配名称';

COMMENT ON COLUMN public.action_items.due_date IS '"2026-08-10"';

COMMENT ON COLUMN public.action_items.priority IS 'high/medium/low';

COMMENT ON COLUMN public.action_items.status IS 'pending/in_progress/completed/deferred';

COMMENT ON COLUMN public.action_items.completed_at IS '完成时间';

COMMENT ON COLUMN public.action_items.verified_by IS '验证人';

COMMENT ON COLUMN public.action_items.verified_at IS '验证时间';

COMMENT ON COLUMN public.action_items.result_note IS '完成说明';

COMMENT ON COLUMN public.action_items.created_at IS '创建时间';

COMMENT ON COLUMN public.action_items.updated_at IS '更新时间';

CREATE TABLE public.action_tasks (
    id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    description text,
    source character varying(32) DEFAULT 'manual'::character varying,
    opportunity_id character varying(64),
    customer_id character varying(64),
    assignee_id character varying(64),
    assignee_name character varying(128),
    due_date character varying(32),
    status character varying(16) DEFAULT 'open'::character varying,
    result text,
    created_by character varying(64),
    created_by_name character varying(128),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_action_tasks_assignee_id_not_empty CHECK (((assignee_id IS NULL) OR ((assignee_id)::text <> ''::text))),
    CONSTRAINT chk_action_tasks_customer_id_not_empty CHECK (((customer_id IS NULL) OR ((customer_id)::text <> ''::text))),
    CONSTRAINT chk_action_tasks_opportunity_id_not_empty CHECK (((opportunity_id IS NULL) OR ((opportunity_id)::text <> ''::text)))
);

COMMENT ON TABLE public.action_tasks IS '行动任务表：跟进/预警/评审产生的可指派任务（action_tasks）';

COMMENT ON COLUMN public.action_tasks.id IS '主键ID';

COMMENT ON COLUMN public.action_tasks.title IS '任务标题';

COMMENT ON COLUMN public.action_tasks.description IS '任务描述';

COMMENT ON COLUMN public.action_tasks.source IS '来源: manual/follow_up/churn/review/lost_analysis';

COMMENT ON COLUMN public.action_tasks.opportunity_id IS '关联商机ID';

COMMENT ON COLUMN public.action_tasks.customer_id IS '关联客户ID';

COMMENT ON COLUMN public.action_tasks.assignee_id IS '负责人ID';

COMMENT ON COLUMN public.action_tasks.assignee_name IS '负责人姓名';

COMMENT ON COLUMN public.action_tasks.due_date IS '截止日期';

COMMENT ON COLUMN public.action_tasks.status IS 'open/in_progress/done/cancelled';

COMMENT ON COLUMN public.action_tasks.result IS '完成结果';

COMMENT ON COLUMN public.action_tasks.created_by IS '创建人ID';

COMMENT ON COLUMN public.action_tasks.created_by_name IS '创建人姓名';

COMMENT ON COLUMN public.action_tasks.created_at IS '创建时间';

COMMENT ON COLUMN public.action_tasks.updated_at IS '更新时间';

CREATE TABLE public.activities (
    id character varying(64) NOT NULL,
    user_id character varying(64),
    type character varying(32),
    icon character varying(16),
    text character varying(1024),
    "time" character varying(64),
    CONSTRAINT chk_activities_user_not_empty CHECK (((user_id IS NULL) OR ((user_id)::text <> ''::text)))
);

COMMENT ON TABLE public.activities IS '动态记录表：用户操作动态与活动流（activities）';

COMMENT ON COLUMN public.activities.id IS '主键ID';

COMMENT ON COLUMN public.activities.user_id IS '用户ID';

COMMENT ON COLUMN public.activities.type IS '类型';

COMMENT ON COLUMN public.activities.icon IS '图标';

COMMENT ON COLUMN public.activities.text IS '文本内容';

COMMENT ON COLUMN public.activities."time" IS '时间';

CREATE TABLE public.ai_providers (
    id character varying(64) NOT NULL,
    name character varying(128) NOT NULL,
    provider character varying(32) NOT NULL,
    api_key character varying(512) NOT NULL,
    base_url character varying(256),
    model character varying(64),
    max_tokens integer DEFAULT 4096,
    priority integer DEFAULT 0,
    is_default boolean DEFAULT false,
    status character varying(16) DEFAULT 'active'::character varying,
    quota_limit integer DEFAULT 1000,
    quota_used integer DEFAULT 0,
    quota_reset_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);

COMMENT ON TABLE public.ai_providers IS 'AI 能力提供方配置表（ai_providers）';

COMMENT ON COLUMN public.ai_providers.id IS '主键ID';

COMMENT ON COLUMN public.ai_providers.name IS '显示名: DeepSeek / 通义千问 / Kimi';

COMMENT ON COLUMN public.ai_providers.provider IS 'deepseek / qwen / kimi / hunyuan';

COMMENT ON COLUMN public.ai_providers.api_key IS 'API密钥';

COMMENT ON COLUMN public.ai_providers.base_url IS '自定义端点';

COMMENT ON COLUMN public.ai_providers.model IS '默认模型: deepseek-chat / qwen-plus / moonshot-v1';

COMMENT ON COLUMN public.ai_providers.max_tokens IS '最大输出 token';

COMMENT ON COLUMN public.ai_providers.priority IS '优先级，数值越大越优先';

COMMENT ON COLUMN public.ai_providers.is_default IS '是否默认';

COMMENT ON COLUMN public.ai_providers.status IS 'active/disabled';

COMMENT ON COLUMN public.ai_providers.quota_limit IS '每日配额上限';

COMMENT ON COLUMN public.ai_providers.quota_used IS '当日已用配额';

COMMENT ON COLUMN public.ai_providers.quota_reset_at IS '配额重置时间';

COMMENT ON COLUMN public.ai_providers.created_at IS '创建时间';

COMMENT ON COLUMN public.ai_providers.updated_at IS '更新时间';

CREATE TABLE public.ai_tasks (
    id character varying(64) NOT NULL,
    task_type character varying(32) NOT NULL,
    title character varying(256),
    provider_id character varying(64),
    provider character varying(32),
    model character varying(64),
    prompt text,
    system_prompt text,
    input_data jsonb DEFAULT '{}'::jsonb,
    output_data jsonb DEFAULT '{}'::jsonb,
    status character varying(16) DEFAULT 'pending'::character varying,
    tokens_used integer DEFAULT 0,
    duration_ms integer DEFAULT 0,
    error_message character varying(1024),
    resource_id character varying(64),
    resource_type character varying(32),
    created_by character varying(64),
    created_at timestamp with time zone DEFAULT now(),
    completed_at timestamp with time zone,
    CONSTRAINT chk_ai_tasks_provider_id_not_empty CHECK (((provider_id IS NULL) OR ((provider_id)::text <> ''::text)))
);

COMMENT ON TABLE public.ai_tasks IS 'AI 任务记录表（ai_tasks）';

COMMENT ON COLUMN public.ai_tasks.id IS '主键ID';

COMMENT ON COLUMN public.ai_tasks.task_type IS 'bid_gen/report_gen/contract_review/risk_predict/knowledge_qa';

COMMENT ON COLUMN public.ai_tasks.title IS '标题';

COMMENT ON COLUMN public.ai_tasks.provider_id IS '提供方ID';

COMMENT ON COLUMN public.ai_tasks.provider IS '提供方';

COMMENT ON COLUMN public.ai_tasks.model IS '模型';

COMMENT ON COLUMN public.ai_tasks.prompt IS '提示词';

COMMENT ON COLUMN public.ai_tasks.system_prompt IS '系统提示词';

COMMENT ON COLUMN public.ai_tasks.input_data IS '输入数据JSON';

COMMENT ON COLUMN public.ai_tasks.output_data IS '输出结果JSON';

COMMENT ON COLUMN public.ai_tasks.status IS 'pending/processing/completed/failed';

COMMENT ON COLUMN public.ai_tasks.tokens_used IS '消耗token数';

COMMENT ON COLUMN public.ai_tasks.duration_ms IS '执行耗时(ms)';

COMMENT ON COLUMN public.ai_tasks.error_message IS '错误信息';

COMMENT ON COLUMN public.ai_tasks.resource_id IS '关联业务对象';

COMMENT ON COLUMN public.ai_tasks.resource_type IS 'project/contract/opportunity';

COMMENT ON COLUMN public.ai_tasks.created_by IS '创建人';

COMMENT ON COLUMN public.ai_tasks.created_at IS '创建时间';

COMMENT ON COLUMN public.ai_tasks.completed_at IS '完成时间';

CREATE TABLE public.approval_delegates (
    id character varying(64) NOT NULL,
    delegator_id character varying(64) NOT NULL,
    delegator_name character varying(128),
    delegate_to_id character varying(64) NOT NULL,
    delegate_to_name character varying(128),
    start_time character varying(32) NOT NULL,
    end_time character varying(32) NOT NULL,
    scope character varying(32) DEFAULT 'all'::character varying,
    flow_code character varying(64),
    reason character varying(256),
    is_active boolean DEFAULT true,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_approval_delegates_delegate_to_id_not_empty CHECK (((delegate_to_id)::text <> ''::text)),
    CONSTRAINT chk_approval_delegates_delegator_id_not_empty CHECK (((delegator_id)::text <> ''::text))
);

COMMENT ON TABLE public.approval_delegates IS '审批委托规则表：委托代审规则（approval_delegates）';

COMMENT ON COLUMN public.approval_delegates.id IS '主键ID';

COMMENT ON COLUMN public.approval_delegates.delegator_id IS '委托人';

COMMENT ON COLUMN public.approval_delegates.delegator_name IS '委托人名称';

COMMENT ON COLUMN public.approval_delegates.delegate_to_id IS '被委托人';

COMMENT ON COLUMN public.approval_delegates.delegate_to_name IS '受托人至名称';

COMMENT ON COLUMN public.approval_delegates.start_time IS '开始时间';

COMMENT ON COLUMN public.approval_delegates.end_time IS '结束时间';

COMMENT ON COLUMN public.approval_delegates.scope IS 'all / flow_code';

COMMENT ON COLUMN public.approval_delegates.flow_code IS '限定特定流程';

COMMENT ON COLUMN public.approval_delegates.reason IS '原因';

COMMENT ON COLUMN public.approval_delegates.is_active IS '是否有效';

COMMENT ON COLUMN public.approval_delegates.created_at IS '创建时间';

COMMENT ON COLUMN public.approval_delegates.updated_at IS '更新时间';

CREATE TABLE public.approval_flows (
    id character varying(64) NOT NULL,
    name character varying(128) NOT NULL,
    code character varying(64),
    resource_type character varying(32),
    description text,
    nodes jsonb DEFAULT '[]'::jsonb,
    is_active boolean DEFAULT true,
    priority integer DEFAULT 100,
    condition character varying(512),
    created_by character varying(64),
    created_at character varying(32),
    updated_at character varying(32)
);

COMMENT ON TABLE public.approval_flows IS '审批流定义表：审批流程模板与条件分支（approval_flows）';

COMMENT ON COLUMN public.approval_flows.id IS '主键ID';

COMMENT ON COLUMN public.approval_flows.name IS '名称';

COMMENT ON COLUMN public.approval_flows.code IS 'contract_sign/discount/opp_stage/custom';

COMMENT ON COLUMN public.approval_flows.resource_type IS 'contract/opportunity/quotation/order';

COMMENT ON COLUMN public.approval_flows.description IS '描述';

COMMENT ON COLUMN public.approval_flows.nodes IS '节点定义(JSON)';

COMMENT ON COLUMN public.approval_flows.is_active IS '是否有效';

COMMENT ON COLUMN public.approval_flows.priority IS '数字越小优先级越高';

COMMENT ON COLUMN public.approval_flows.condition IS '触发条件（如 "amount > 1000000"）';

COMMENT ON COLUMN public.approval_flows.created_by IS '创建人';

COMMENT ON COLUMN public.approval_flows.created_at IS '创建时间';

COMMENT ON COLUMN public.approval_flows.updated_at IS '更新时间';

CREATE TABLE public.approval_steps (
    id character varying(64) NOT NULL,
    approval_id character varying(64) NOT NULL,
    node_key character varying(64),
    node_name character varying(128),
    approver_id character varying(64),
    approver_name character varying(128),
    status character varying(32) DEFAULT 'pending'::character varying,
    action character varying(32),
    comment text,
    delegated_to character varying(64),
    delegated_to_name character varying(128),
    sort integer DEFAULT 0,
    acted_at character varying(32),
    created_at character varying(32),
    activated_at timestamp with time zone,
    CONSTRAINT chk_approval_steps_approval_id_not_empty CHECK (((approval_id)::text <> ''::text)),
    CONSTRAINT chk_approval_steps_approver_id_not_empty CHECK (((approver_id IS NULL) OR ((approver_id)::text <> ''::text)))
);

COMMENT ON TABLE public.approval_steps IS '审批步骤定义表：审批流节点与审批人（approval_steps）';

COMMENT ON COLUMN public.approval_steps.id IS '主键ID';

COMMENT ON COLUMN public.approval_steps.approval_id IS '关联 approvals.id';

COMMENT ON COLUMN public.approval_steps.node_key IS '节点键';

COMMENT ON COLUMN public.approval_steps.node_name IS '节点名称';

COMMENT ON COLUMN public.approval_steps.approver_id IS '审批人ID';

COMMENT ON COLUMN public.approval_steps.approver_name IS '审批人姓名';

COMMENT ON COLUMN public.approval_steps.status IS 'pending/approved/rejected/skipped/delegated';

COMMENT ON COLUMN public.approval_steps.action IS 'approve/reject/delegate/add_sign';

COMMENT ON COLUMN public.approval_steps.comment IS '意见';

COMMENT ON COLUMN public.approval_steps.delegated_to IS '被委托人 ID';

COMMENT ON COLUMN public.approval_steps.delegated_to_name IS '委托至名称';

COMMENT ON COLUMN public.approval_steps.sort IS '排序号';

COMMENT ON COLUMN public.approval_steps.acted_at IS '处理时间';

COMMENT ON COLUMN public.approval_steps.created_at IS '创建时间';

CREATE TABLE public.approvals (
    id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    "desc" character varying(1024),
    status character varying(32) DEFAULT 'pending'::character varying,
    type character varying(32),
    resource_id character varying(64),
    resource_type character varying(32),
    applicant_id character varying(64),
    applicant_name character varying(128),
    approver_id character varying(64),
    approver_name character varying(128),
    comment character varying(1024),
    payload text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    timeout_notified boolean DEFAULT false NOT NULL,
    timeout_stage character varying(8) DEFAULT ''::character varying,
    flow_id character varying(64),
    flow_snapshot text,
    active_node_key character varying(64),
    active_since timestamp with time zone,
    CONSTRAINT chk_approvals_applicant_id_not_empty CHECK (((applicant_id IS NULL) OR ((applicant_id)::text <> ''::text))),
    CONSTRAINT chk_approvals_approver_id_not_empty CHECK (((approver_id IS NULL) OR ((approver_id)::text <> ''::text))),
    CONSTRAINT chk_approvals_flow_id_not_empty CHECK (((flow_id IS NULL) OR ((flow_id)::text <> ''::text)))
);

COMMENT ON TABLE public.approvals IS '审批记录表：审批申请与审批结果（approvals）';

COMMENT ON COLUMN public.approvals.id IS '主键ID';

COMMENT ON COLUMN public.approvals.title IS '标题';

COMMENT ON COLUMN public.approvals."desc" IS '描述';

COMMENT ON COLUMN public.approvals.status IS 'pending / approved / rejected';

COMMENT ON COLUMN public.approvals.type IS 'opportunity_stage / contract_sign / discount / custom';

COMMENT ON COLUMN public.approvals.resource_id IS '关联业务对象ID';

COMMENT ON COLUMN public.approvals.resource_type IS 'opportunity / contract';

COMMENT ON COLUMN public.approvals.applicant_id IS '申请人ID';

COMMENT ON COLUMN public.approvals.applicant_name IS '申请人姓名';

COMMENT ON COLUMN public.approvals.approver_id IS '审批人ID';

COMMENT ON COLUMN public.approvals.approver_name IS '审批人姓名';

COMMENT ON COLUMN public.approvals.comment IS '审批/驳回意见';

COMMENT ON COLUMN public.approvals.payload IS 'JSON payload for business action (e.g. target stage)';

COMMENT ON COLUMN public.approvals.created_at IS '创建时间';

COMMENT ON COLUMN public.approvals.updated_at IS '更新时间';

CREATE TABLE public.attachments (
    id character varying(64) NOT NULL,
    resource_type character varying(32) NOT NULL,
    resource_id character varying(64) NOT NULL,
    file_name character varying(255) NOT NULL,
    file_path character varying(512) NOT NULL,
    file_size bigint DEFAULT 0,
    content_type character varying(128) DEFAULT ''::character varying,
    category character varying(32) DEFAULT 'other'::character varying,
    uploaded_by character varying(64) DEFAULT ''::character varying,
    uploaded_by_name character varying(64) DEFAULT ''::character varying,
    created_at character varying(32) DEFAULT ''::character varying
);

CREATE TABLE public.audit_logs (
    id integer NOT NULL,
    user_id character varying(64),
    username character varying(64),
    action character varying(16),
    method character varying(8),
    path character varying(256),
    resource character varying(64),
    resource_id character varying(64),
    ip character varying(64),
    status integer DEFAULT 200,
    detail character varying(512),
    created_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_audit_logs_user_id_not_empty CHECK (((user_id IS NULL) OR ((user_id)::text <> ''::text)))
);

COMMENT ON TABLE public.audit_logs IS '审计日志表：关键操作审计追踪（audit_logs）';

COMMENT ON COLUMN public.audit_logs.id IS '主键ID';

COMMENT ON COLUMN public.audit_logs.user_id IS '用户ID';

COMMENT ON COLUMN public.audit_logs.username IS '用户名';

COMMENT ON COLUMN public.audit_logs.action IS '行动';

COMMENT ON COLUMN public.audit_logs.method IS '方式';

COMMENT ON COLUMN public.audit_logs.path IS '路径';

COMMENT ON COLUMN public.audit_logs.resource IS '资源';

COMMENT ON COLUMN public.audit_logs.resource_id IS '资源ID';

COMMENT ON COLUMN public.audit_logs.ip IS 'IP地址';

COMMENT ON COLUMN public.audit_logs.status IS '状态';

COMMENT ON COLUMN public.audit_logs.detail IS '详情';

COMMENT ON COLUMN public.audit_logs.created_at IS '创建时间';

CREATE SEQUENCE public.audit_logs_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.audit_logs_id_seq OWNED BY public.audit_logs.id;

CREATE TABLE public.automation_rule_logs (
    id character varying(64) NOT NULL,
    rule_id character varying(64) NOT NULL,
    rule_name character varying(128) DEFAULT ''::character varying,
    target_type character varying(32) DEFAULT ''::character varying,
    target_id character varying(64) DEFAULT ''::character varying,
    target_name character varying(128) DEFAULT ''::character varying,
    action character varying(64) DEFAULT ''::character varying,
    result character varying(255) DEFAULT ''::character varying,
    owner_name character varying(64) DEFAULT ''::character varying,
    created_at character varying(32) DEFAULT ''::character varying,
    CONSTRAINT chk_automation_rule_logs_rule_id_not_empty CHECK (((rule_id)::text <> ''::text))
);

CREATE TABLE public.automation_rules (
    id character varying(64) NOT NULL,
    name character varying(128) NOT NULL,
    description character varying(255) DEFAULT ''::character varying,
    trigger_type character varying(64) NOT NULL,
    condition jsonb DEFAULT '{}'::jsonb,
    action jsonb DEFAULT '{}'::jsonb,
    is_active boolean DEFAULT true,
    priority integer DEFAULT 0,
    fire_count integer DEFAULT 0,
    last_run_at character varying(32) DEFAULT ''::character varying,
    last_result character varying(255) DEFAULT ''::character varying,
    created_by character varying(64) DEFAULT ''::character varying,
    created_at character varying(32) DEFAULT ''::character varying
);

CREATE TABLE public.bad_debt_provisions (
    id character varying(64) NOT NULL,
    period character varying(16) NOT NULL,
    customer_id character varying(64) NOT NULL,
    customer_name character varying(256),
    aging_bucket character varying(32),
    provision_ratio numeric(5,2),
    provision_amount numeric(14,2),
    total_ar_amount numeric(14,2),
    status character varying(32) DEFAULT 'draft'::character varying,
    approved_by character varying(64),
    approved_at character varying(32),
    remark text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_bad_debt_provisions_customer_id_not_empty CHECK (((customer_id)::text <> ''::text))
);

COMMENT ON TABLE public.bad_debt_provisions IS '坏账准备计提台账：账龄比例法批量计提+审批（事项#328）';

COMMENT ON COLUMN public.bad_debt_provisions.id IS '主键ID';

COMMENT ON COLUMN public.bad_debt_provisions.period IS '计提期间 YYYY-MM';

COMMENT ON COLUMN public.bad_debt_provisions.customer_id IS '客户ID';

COMMENT ON COLUMN public.bad_debt_provisions.aging_bucket IS '账龄桶';

COMMENT ON COLUMN public.bad_debt_provisions.provision_ratio IS '计提比例%';

COMMENT ON COLUMN public.bad_debt_provisions.provision_amount IS '计提金额';

COMMENT ON COLUMN public.bad_debt_provisions.status IS 'draft/submitted/approved';

COMMENT ON COLUMN public.bad_debt_provisions.approved_by IS '审批人ID';

COMMENT ON COLUMN public.bad_debt_provisions.approved_at IS '审批时间';

CREATE TABLE public.bad_debts (
    id character varying(64) NOT NULL,
    ar_id character varying(64),
    contract_id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    amount numeric(14,2) NOT NULL,
    reason text,
    evidence jsonb,
    provision_ratio numeric(5,2) DEFAULT 0,
    provision_amount numeric(14,2) DEFAULT 0,
    status character varying(32) DEFAULT 'draft'::character varying,
    applicant_id character varying(64),
    approver_id character varying(64),
    approved_at timestamp with time zone,
    recovery_records jsonb,
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_bad_debts_applicant_id_not_empty CHECK (((applicant_id IS NULL) OR ((applicant_id)::text <> ''::text))),
    CONSTRAINT chk_bad_debts_approver_id_not_empty CHECK (((approver_id IS NULL) OR ((approver_id)::text <> ''::text))),
    CONSTRAINT chk_bad_debts_ar_id_not_empty CHECK (((ar_id IS NULL) OR ((ar_id)::text <> ''::text))),
    CONSTRAINT chk_bad_debts_contract_id_not_empty CHECK (((contract_id)::text <> ''::text)),
    CONSTRAINT chk_bad_debts_customer_id_not_empty CHECK (((customer_id)::text <> ''::text))
);

COMMENT ON TABLE public.bad_debts IS '坏账台账表：评估/审批/计提/追索（事项#328/#334）（bad_debts）';

COMMENT ON COLUMN public.bad_debts.id IS '主键ID';

COMMENT ON COLUMN public.bad_debts.ar_id IS '关联应收记录ID';

COMMENT ON COLUMN public.bad_debts.contract_id IS '合同ID';

COMMENT ON COLUMN public.bad_debts.customer_id IS '客户ID';

COMMENT ON COLUMN public.bad_debts.amount IS '坏账金额';

COMMENT ON COLUMN public.bad_debts.reason IS '坏账原因';

COMMENT ON COLUMN public.bad_debts.evidence IS '证据材料JSONB';

COMMENT ON COLUMN public.bad_debts.provision_ratio IS '计提比例%（账龄比例法）';

COMMENT ON COLUMN public.bad_debts.provision_amount IS '计提金额';

COMMENT ON COLUMN public.bad_debts.status IS 'draft/submitted/approved/rejected/written_off';

COMMENT ON COLUMN public.bad_debts.applicant_id IS '申请人ID';

COMMENT ON COLUMN public.bad_debts.approver_id IS '审批人ID';

COMMENT ON COLUMN public.bad_debts.approved_at IS '审批时间';

COMMENT ON COLUMN public.bad_debts.recovery_records IS '追索记录数组';

COMMENT ON COLUMN public.bad_debts.remark IS '备注';

COMMENT ON COLUMN public.bad_debts.created_at IS '创建时间';

COMMENT ON COLUMN public.bad_debts.updated_at IS '更新时间';

CREATE TABLE public.bant_assessments (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    budget_score integer DEFAULT 1,
    authority_score integer DEFAULT 1,
    need_score integer DEFAULT 1,
    timeline_score integer DEFAULT 1,
    total_score integer DEFAULT 4,
    budget_note text,
    authority_note text,
    need_note text,
    timeline_note text,
    assessed_by character varying(128),
    assessed_at character varying(32),
    created_at character varying(32),
    CONSTRAINT chk_bant_assessments_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

COMMENT ON TABLE public.bant_assessments IS '商机 BANT 资质评估表（bant_assessments）';

COMMENT ON COLUMN public.bant_assessments.id IS '主键ID';

COMMENT ON COLUMN public.bant_assessments.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.bant_assessments.budget_score IS '预算评分';

COMMENT ON COLUMN public.bant_assessments.authority_score IS '权限评分';

COMMENT ON COLUMN public.bant_assessments.need_score IS '需要评分';

COMMENT ON COLUMN public.bant_assessments.timeline_score IS '时间线评分';

COMMENT ON COLUMN public.bant_assessments.total_score IS '总计评分';

COMMENT ON COLUMN public.bant_assessments.budget_note IS '预算备注';

COMMENT ON COLUMN public.bant_assessments.authority_note IS '权限备注';

COMMENT ON COLUMN public.bant_assessments.need_note IS '需要备注';

COMMENT ON COLUMN public.bant_assessments.timeline_note IS '时间线备注';

COMMENT ON COLUMN public.bant_assessments.assessed_by IS '评估操作人';

COMMENT ON COLUMN public.bant_assessments.assessed_at IS '评估时间';

COMMENT ON COLUMN public.bant_assessments.created_at IS '创建时间';

CREATE TABLE public.bid_competitors (
    id character varying(64) NOT NULL,
    bid_project_id character varying(64) NOT NULL,
    competitor_name character varying(256) NOT NULL,
    bid_amount numeric(14,2),
    is_winner boolean DEFAULT false,
    ranking integer,
    advantage text,
    disadvantage text,
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_bid_competitors_bid_project_id_not_empty CHECK (((bid_project_id)::text <> ''::text))
);

COMMENT ON TABLE public.bid_competitors IS '投标竞争对手表（bid_competitors）';

COMMENT ON COLUMN public.bid_competitors.id IS '主键ID';

COMMENT ON COLUMN public.bid_competitors.bid_project_id IS '投标项目ID';

COMMENT ON COLUMN public.bid_competitors.competitor_name IS '竞争对手名称';

COMMENT ON COLUMN public.bid_competitors.bid_amount IS '投标金额';

COMMENT ON COLUMN public.bid_competitors.is_winner IS '是否中标方';

COMMENT ON COLUMN public.bid_competitors.ranking IS '排名';

COMMENT ON COLUMN public.bid_competitors.advantage IS '优势分析';

COMMENT ON COLUMN public.bid_competitors.disadvantage IS '劣势分析';

COMMENT ON COLUMN public.bid_competitors.remark IS '备注';

COMMENT ON COLUMN public.bid_competitors.created_at IS '创建时间';

CREATE TABLE public.bid_documents (
    id character varying(64) NOT NULL,
    bid_project_id character varying(64) NOT NULL,
    doc_type character varying(32),
    title character varying(256) NOT NULL,
    content_summary text,
    file_url character varying(512),
    file_size bigint,
    version integer DEFAULT 1,
    status character varying(32) DEFAULT 'draft'::character varying,
    author_id character varying(64),
    reviewer_id character varying(64),
    review_notes text,
    sort_order integer DEFAULT 0,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_bid_documents_bid_project_id_not_empty CHECK (((bid_project_id)::text <> ''::text)),
    CONSTRAINT chk_bid_documents_reviewer_id_not_empty CHECK (((reviewer_id IS NULL) OR ((reviewer_id)::text <> ''::text)))
);

COMMENT ON TABLE public.bid_documents IS '标书文档表（bid_documents）';

COMMENT ON COLUMN public.bid_documents.id IS '主键ID';

COMMENT ON COLUMN public.bid_documents.bid_project_id IS '投标项目ID';

COMMENT ON COLUMN public.bid_documents.doc_type IS 'commercial(商务标)/technical(技术标)/qualification(资质)/proposal(方案)';

COMMENT ON COLUMN public.bid_documents.title IS '标题';

COMMENT ON COLUMN public.bid_documents.content_summary IS '内容摘要';

COMMENT ON COLUMN public.bid_documents.file_url IS '文件链接';

COMMENT ON COLUMN public.bid_documents.file_size IS '文件大小';

COMMENT ON COLUMN public.bid_documents.version IS '版本';

COMMENT ON COLUMN public.bid_documents.status IS 'draft/in_review/approved/final';

COMMENT ON COLUMN public.bid_documents.author_id IS '作者ID';

COMMENT ON COLUMN public.bid_documents.reviewer_id IS '审核人ID';

COMMENT ON COLUMN public.bid_documents.review_notes IS '审查备注';

COMMENT ON COLUMN public.bid_documents.sort_order IS '排序排序';

COMMENT ON COLUMN public.bid_documents.created_at IS '创建时间';

COMMENT ON COLUMN public.bid_documents.updated_at IS '更新时间';

CREATE TABLE public.bid_guarantees (
    id character varying(64) NOT NULL,
    bid_project_id character varying(64) NOT NULL,
    amount numeric(14,2) NOT NULL,
    payment_type character varying(32),
    payment_date date,
    receipt_no character varying(128),
    refund_status character varying(32) DEFAULT 'pending'::character varying,
    refund_date date,
    refund_amount numeric(14,2),
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_bid_guarantees_bid_project_id_not_empty CHECK (((bid_project_id)::text <> ''::text))
);

COMMENT ON TABLE public.bid_guarantees IS '投标保证金表（bid_guarantees）';

COMMENT ON COLUMN public.bid_guarantees.id IS '主键ID';

COMMENT ON COLUMN public.bid_guarantees.bid_project_id IS '投标项目ID';

COMMENT ON COLUMN public.bid_guarantees.amount IS '金额';

COMMENT ON COLUMN public.bid_guarantees.payment_type IS 'transfer(转账)/bank_guarantee(银行保函)/insurance(保险)';

COMMENT ON COLUMN public.bid_guarantees.payment_date IS '回款日期';

COMMENT ON COLUMN public.bid_guarantees.receipt_no IS '缴款回执号';

COMMENT ON COLUMN public.bid_guarantees.refund_status IS 'pending/refunded/forfeited';

COMMENT ON COLUMN public.bid_guarantees.refund_date IS '退款日期';

COMMENT ON COLUMN public.bid_guarantees.refund_amount IS '退款金额';

COMMENT ON COLUMN public.bid_guarantees.remark IS '备注';

COMMENT ON COLUMN public.bid_guarantees.created_at IS '创建时间';

COMMENT ON COLUMN public.bid_guarantees.updated_at IS '更新时间';

CREATE TABLE public.bid_monitor_results (
    id character varying(64) NOT NULL,
    source_id character varying(64),
    project_name character varying(512) NOT NULL,
    buyer character varying(256),
    budget numeric(14,2) DEFAULT 0,
    region character varying(64),
    publish_date character varying(32),
    deadline character varying(32),
    status character varying(16) DEFAULT 'new'::character varying,
    converted_type character varying(16),
    converted_id character varying(64),
    remark character varying(512),
    created_at character varying(32)
);

COMMENT ON TABLE public.bid_monitor_results IS '招投标监控结果：L1 人工录入版，可转线索/商机';

CREATE TABLE public.bid_opening_records (
    id character varying(64) NOT NULL,
    bid_project_id character varying(64) NOT NULL,
    opening_time timestamp with time zone,
    opening_location character varying(256),
    attendees jsonb,
    our_ranking integer,
    our_score numeric(5,2),
    judge_questions jsonb,
    our_answers jsonb,
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_bid_opening_records_bid_project_id_not_empty CHECK (((bid_project_id)::text <> ''::text))
);

COMMENT ON TABLE public.bid_opening_records IS '开标记录表（bid_opening_records）';

COMMENT ON COLUMN public.bid_opening_records.id IS '主键ID';

COMMENT ON COLUMN public.bid_opening_records.bid_project_id IS '投标项目ID';

COMMENT ON COLUMN public.bid_opening_records.opening_time IS '开标时间';

COMMENT ON COLUMN public.bid_opening_records.opening_location IS '开标地点';

COMMENT ON COLUMN public.bid_opening_records.attendees IS '参会人员';

COMMENT ON COLUMN public.bid_opening_records.our_ranking IS '我方排名';

COMMENT ON COLUMN public.bid_opening_records.our_score IS '我方得分';

COMMENT ON COLUMN public.bid_opening_records.judge_questions IS '评委问题记录';

COMMENT ON COLUMN public.bid_opening_records.our_answers IS '我方答疑记录';

COMMENT ON COLUMN public.bid_opening_records.remark IS '备注';

COMMENT ON COLUMN public.bid_opening_records.created_at IS '创建时间';

CREATE TABLE public.bid_projects (
    id character varying(64) NOT NULL,
    bid_number character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    customer_id character varying(64),
    opportunity_id character varying(64),
    tender_type character varying(32),
    tender_agency character varying(256),
    budget_amount numeric(14,2),
    deposit_amount numeric(14,2),
    bid_deadline timestamp with time zone,
    open_bid_time timestamp with time zone,
    bid_location character varying(256),
    status character varying(32) DEFAULT 'draft'::character varying,
    decision character varying(16),
    decision_reason text,
    bid_amount numeric(14,2),
    win_amount numeric(14,2),
    win_notice_no character varying(128),
    win_date date,
    contract_id character varying(64),
    lost_reason text,
    owner_id character varying(64),
    team_members jsonb,
    tender_file_url character varying(512),
    interpretation jsonb DEFAULT '{}'::jsonb,
    submit_method character varying(32),
    submitted_at character varying(32),
    receipt_no character varying(128),
    retrospective text,
    archived_at character varying(32),
    deadline_remind_stage character varying(8),
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    guarantee_remind_at character varying(32),
    guarantee_remind_count integer DEFAULT 0,
    CONSTRAINT chk_bid_projects_contract_id_not_empty CHECK (((contract_id IS NULL) OR ((contract_id)::text <> ''::text))),
    CONSTRAINT chk_bid_projects_customer_id_not_empty CHECK (((customer_id IS NULL) OR ((customer_id)::text <> ''::text))),
    CONSTRAINT chk_bid_projects_opportunity_id_not_empty CHECK (((opportunity_id IS NULL) OR ((opportunity_id)::text <> ''::text))),
    CONSTRAINT chk_bid_projects_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.bid_projects IS '投标项目表（bid_projects）';

COMMENT ON COLUMN public.bid_projects.id IS '主键ID';

COMMENT ON COLUMN public.bid_projects.bid_number IS '投标编号';

COMMENT ON COLUMN public.bid_projects.title IS '标题';

COMMENT ON COLUMN public.bid_projects.customer_id IS '客户ID';

COMMENT ON COLUMN public.bid_projects.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.bid_projects.tender_type IS 'public_invite(公开招标)/private_invite(邀请招标)/competitive(竞争性谈判)/inquiry(询价)';

COMMENT ON COLUMN public.bid_projects.tender_agency IS '招标代理机构';

COMMENT ON COLUMN public.bid_projects.budget_amount IS '预算金额';

COMMENT ON COLUMN public.bid_projects.deposit_amount IS '投标保证金金额';

COMMENT ON COLUMN public.bid_projects.bid_deadline IS '投标截止时间';

COMMENT ON COLUMN public.bid_projects.open_bid_time IS '开标时间';

COMMENT ON COLUMN public.bid_projects.bid_location IS '开标地点';

COMMENT ON COLUMN public.bid_projects.status IS 'draft/decision/preparing/reviewing/submitted/opened/won/lost/canceled';

COMMENT ON COLUMN public.bid_projects.decision IS 'bid(投标)/skip(弃标)/joint(联合体)';

COMMENT ON COLUMN public.bid_projects.decision_reason IS '决议原因';

COMMENT ON COLUMN public.bid_projects.bid_amount IS '我方投标报价';

COMMENT ON COLUMN public.bid_projects.win_amount IS '中标金额';

COMMENT ON COLUMN public.bid_projects.win_notice_no IS '中标通知书编号';

COMMENT ON COLUMN public.bid_projects.win_date IS '赢单日期';

COMMENT ON COLUMN public.bid_projects.lost_reason IS '丢失原因';

COMMENT ON COLUMN public.bid_projects.owner_id IS '负责人ID';

COMMENT ON COLUMN public.bid_projects.team_members IS '团队成员ID数组';

COMMENT ON COLUMN public.bid_projects.tender_file_url IS '招标文件URL';

COMMENT ON COLUMN public.bid_projects.interpretation IS '招标文件解读+资格自查JSON（事项#212/#213）';

COMMENT ON COLUMN public.bid_projects.submit_method IS '递交方式（事项#240）：onsite现场/mail邮寄/electronic电子上传';

COMMENT ON COLUMN public.bid_projects.submitted_at IS '投标文件递交时间（事项#240）';

COMMENT ON COLUMN public.bid_projects.receipt_no IS '投标回执号（事项#242）';

COMMENT ON COLUMN public.bid_projects.retrospective IS '投标复盘记录（事项#259）';

COMMENT ON COLUMN public.bid_projects.archived_at IS '标书归档时间（事项#257）';

COMMENT ON COLUMN public.bid_projects.deadline_remind_stage IS '截止提醒阶段14/7/3（A7-03扫描幂等标记）';

COMMENT ON COLUMN public.bid_projects.remark IS '备注';

COMMENT ON COLUMN public.bid_projects.created_at IS '创建时间';

COMMENT ON COLUMN public.bid_projects.updated_at IS '更新时间';

CREATE TABLE public.bid_questions (
    id character varying(64) NOT NULL,
    bid_project_id character varying(64) NOT NULL,
    question text NOT NULL,
    category character varying(32) DEFAULT 'technical'::character varying,
    answer text,
    answer_source character varying(256),
    due_date character varying(32),
    status character varying(16) DEFAULT 'open'::character varying,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_bid_questions_bid_project_id_not_empty CHECK (((bid_project_id)::text <> ''::text))
);

COMMENT ON TABLE public.bid_questions IS '投标答疑澄清表：澄清问题与招标方答复（事项#220）（bid_questions）';

COMMENT ON COLUMN public.bid_questions.id IS '主键ID';

COMMENT ON COLUMN public.bid_questions.bid_project_id IS '投标项目ID';

COMMENT ON COLUMN public.bid_questions.question IS '澄清问题';

COMMENT ON COLUMN public.bid_questions.category IS '问题类别: technical技术/commercial商务/qualification资格/format格式/other其他';

COMMENT ON COLUMN public.bid_questions.answer IS '招标方答复';

COMMENT ON COLUMN public.bid_questions.answer_source IS '答复来源（答疑会/补充文件编号等）';

COMMENT ON COLUMN public.bid_questions.due_date IS '提交截止时间';

COMMENT ON COLUMN public.bid_questions.status IS '状态: open待答复/answered已答复/closed已关闭';

COMMENT ON COLUMN public.bid_questions.created_at IS '创建时间';

COMMENT ON COLUMN public.bid_questions.updated_at IS '更新时间';

CREATE TABLE public.bid_response_items (
    id character varying(64) NOT NULL,
    bid_project_id character varying(64) NOT NULL,
    seq_no integer DEFAULT 0,
    requirement text NOT NULL,
    req_type character varying(16) DEFAULT 'normal'::character varying,
    response_type character varying(16) DEFAULT 'full'::character varying,
    response_content text,
    deviation_note text,
    chapter character varying(128),
    owner_name character varying(128),
    status character varying(16) DEFAULT 'pending'::character varying,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_bid_response_items_bid_project_id_not_empty CHECK (((bid_project_id)::text <> ''::text))
);

COMMENT ON TABLE public.bid_response_items IS '应标矩阵表：招标要求逐条响应与偏离管理（事项#221/#228）（bid_response_items）';

COMMENT ON COLUMN public.bid_response_items.id IS '主键ID';

COMMENT ON COLUMN public.bid_response_items.bid_project_id IS '投标项目ID';

COMMENT ON COLUMN public.bid_response_items.seq_no IS '序号';

COMMENT ON COLUMN public.bid_response_items.requirement IS '招标要求原文';

COMMENT ON COLUMN public.bid_response_items.req_type IS '要求类型: mandatory强制(★)/bonus加分/normal一般';

COMMENT ON COLUMN public.bid_response_items.response_type IS '响应方式: full完全满足/exceed优于要求/deviate偏离';

COMMENT ON COLUMN public.bid_response_items.response_content IS '响应内容说明';

COMMENT ON COLUMN public.bid_response_items.deviation_note IS '偏离说明（原因/替代方案/影响，事项#228）';

COMMENT ON COLUMN public.bid_response_items.chapter IS '所在标书章节';

COMMENT ON COLUMN public.bid_response_items.owner_name IS '责任人';

COMMENT ON COLUMN public.bid_response_items.status IS '状态: pending未响应/responded已响应/confirmed已确认';

COMMENT ON COLUMN public.bid_response_items.created_at IS '创建时间';

COMMENT ON COLUMN public.bid_response_items.updated_at IS '更新时间';

CREATE TABLE public.bid_reviews (
    id character varying(64) NOT NULL,
    bid_project_id character varying(64) NOT NULL,
    review_type character varying(32),
    reviewer_id character varying(64),
    review_result character varying(32),
    review_notes text,
    issues_found jsonb,
    reviewed_at timestamp with time zone DEFAULT now(),
    created_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_bid_reviews_bid_project_id_not_empty CHECK (((bid_project_id)::text <> ''::text)),
    CONSTRAINT chk_bid_reviews_reviewer_id_not_empty CHECK (((reviewer_id IS NULL) OR ((reviewer_id)::text <> ''::text)))
);

COMMENT ON TABLE public.bid_reviews IS '投标评审表：投标决策评审（bid_reviews）';

COMMENT ON COLUMN public.bid_reviews.id IS '主键ID';

COMMENT ON COLUMN public.bid_reviews.bid_project_id IS '投标项目ID';

COMMENT ON COLUMN public.bid_reviews.review_type IS 'technical(技术审核)/commercial(商务审核)/qualification(资质审核)/format(格式审核)/compliance(合规审核)/final(终审)';

COMMENT ON COLUMN public.bid_reviews.reviewer_id IS '审核人ID';

COMMENT ON COLUMN public.bid_reviews.review_result IS 'pass/conditional/fail';

COMMENT ON COLUMN public.bid_reviews.review_notes IS '审查备注';

COMMENT ON COLUMN public.bid_reviews.issues_found IS '发现的问题数组';

COMMENT ON COLUMN public.bid_reviews.reviewed_at IS '审查时间';

COMMENT ON COLUMN public.bid_reviews.created_at IS '创建时间';

CREATE TABLE public.bid_sources (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    url character varying(512),
    region character varying(64),
    keywords character varying(512),
    status character varying(16) DEFAULT 'active'::character varying,
    remark character varying(512),
    created_at character varying(32),
    updated_at character varying(32)
);

CREATE TABLE public.bid_tasks (
    id character varying(64) NOT NULL,
    bid_project_id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    chapter character varying(128),
    assignee_id character varying(64),
    assignee_name character varying(128),
    due_date character varying(32),
    status character varying(16) DEFAULT 'pending'::character varying,
    note text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_bid_tasks_assignee_id_not_empty CHECK (((assignee_id IS NULL) OR ((assignee_id)::text <> ''::text))),
    CONSTRAINT chk_bid_tasks_bid_project_id_not_empty CHECK (((bid_project_id)::text <> ''::text))
);

COMMENT ON TABLE public.bid_tasks IS '投标分工任务表：标书章节分工与进度（事项#217/#218）（bid_tasks）';

COMMENT ON COLUMN public.bid_tasks.id IS '主键ID';

COMMENT ON COLUMN public.bid_tasks.bid_project_id IS '投标项目ID';

COMMENT ON COLUMN public.bid_tasks.title IS '任务标题';

COMMENT ON COLUMN public.bid_tasks.chapter IS '对应标书章节';

COMMENT ON COLUMN public.bid_tasks.assignee_id IS '责任人ID';

COMMENT ON COLUMN public.bid_tasks.assignee_name IS '责任人姓名';

COMMENT ON COLUMN public.bid_tasks.due_date IS '完成截止时间';

COMMENT ON COLUMN public.bid_tasks.status IS '状态: pending/in_progress/completed/overdue';

COMMENT ON COLUMN public.bid_tasks.note IS '备注（参考素材/协助人等）';

COMMENT ON COLUMN public.bid_tasks.created_at IS '创建时间';

COMMENT ON COLUMN public.bid_tasks.updated_at IS '更新时间';

CREATE TABLE public.bugs (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    test_case_id character varying(64),
    title character varying(256) NOT NULL,
    description text,
    bug_type character varying(32),
    severity character varying(16),
    priority character varying(16) DEFAULT 'medium'::character varying,
    status character varying(32) DEFAULT 'new'::character varying,
    environment character varying(128),
    steps_to_reproduce text,
    reporter_id character varying(64),
    assignee_id character varying(64),
    fixer_id character varying(64),
    fix_description text,
    reported_at timestamp with time zone DEFAULT now(),
    assigned_at timestamp with time zone,
    fixed_at timestamp with time zone,
    verified_at timestamp with time zone,
    closed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_bugs_assignee_id_not_empty CHECK (((assignee_id IS NULL) OR ((assignee_id)::text <> ''::text))),
    CONSTRAINT chk_bugs_fixer_id_not_empty CHECK (((fixer_id IS NULL) OR ((fixer_id)::text <> ''::text))),
    CONSTRAINT chk_bugs_project_id_not_empty CHECK (((project_id)::text <> ''::text)),
    CONSTRAINT chk_bugs_reporter_id_not_empty CHECK (((reporter_id IS NULL) OR ((reporter_id)::text <> ''::text))),
    CONSTRAINT chk_bugs_test_case_id_not_empty CHECK (((test_case_id IS NULL) OR ((test_case_id)::text <> ''::text)))
);

COMMENT ON TABLE public.bugs IS '缺陷记录表（bugs）';

COMMENT ON COLUMN public.bugs.id IS '主键ID';

COMMENT ON COLUMN public.bugs.project_id IS '项目ID';

COMMENT ON COLUMN public.bugs.test_case_id IS '测试案例ID';

COMMENT ON COLUMN public.bugs.title IS '标题';

COMMENT ON COLUMN public.bugs.description IS '描述';

COMMENT ON COLUMN public.bugs.bug_type IS 'functional(功能)/performance(性能)/ui(界面)/security(安全)/data(数据)/other';

COMMENT ON COLUMN public.bugs.severity IS 'blocker(阻塞)/critical(严重)/major(主要)/minor(次要)/trivial(轻微)';

COMMENT ON COLUMN public.bugs.priority IS '优先级';

COMMENT ON COLUMN public.bugs.status IS 'new/assigned/fixed/verified/closed/reopened/deferred';

COMMENT ON COLUMN public.bugs.environment IS '发现环境';

COMMENT ON COLUMN public.bugs.steps_to_reproduce IS '步骤至复现';

COMMENT ON COLUMN public.bugs.reporter_id IS '报告人ID';

COMMENT ON COLUMN public.bugs.assignee_id IS '处理人ID';

COMMENT ON COLUMN public.bugs.fixer_id IS '修复人ID';

COMMENT ON COLUMN public.bugs.fix_description IS '修复描述';

COMMENT ON COLUMN public.bugs.reported_at IS '已上报时间';

COMMENT ON COLUMN public.bugs.assigned_at IS '分配时间';

COMMENT ON COLUMN public.bugs.fixed_at IS '固定时间';

COMMENT ON COLUMN public.bugs.verified_at IS '验证时间';

COMMENT ON COLUMN public.bugs.closed_at IS '关单时间';

COMMENT ON COLUMN public.bugs.created_at IS '创建时间';

COMMENT ON COLUMN public.bugs.updated_at IS '更新时间';

CREATE TABLE public.call_records (
    id character varying(64) NOT NULL,
    task_id character varying(64),
    lead_id character varying(64),
    company_name character varying(256),
    contact_name character varying(128),
    phone character varying(32),
    script_id character varying(64),
    result character varying(16),
    duration_sec integer DEFAULT 0,
    summary text,
    next_action character varying(256),
    next_follow_at character varying(32),
    caller_id character varying(64),
    caller_name character varying(128),
    called_at character varying(32),
    created_at character varying(32),
    CONSTRAINT chk_call_records_caller_id_not_empty CHECK (((caller_id IS NULL) OR ((caller_id)::text <> ''::text))),
    CONSTRAINT chk_call_records_lead_id_not_empty CHECK (((lead_id IS NULL) OR ((lead_id)::text <> ''::text))),
    CONSTRAINT chk_call_records_script_id_not_empty CHECK (((script_id IS NULL) OR ((script_id)::text <> ''::text)))
);

COMMENT ON TABLE public.call_records IS '外呼通话记录：result=connected/no_answer/busy/rejected/wrong_number';

CREATE TABLE public.campaign_registrations (
    id character varying(64) NOT NULL,
    campaign_id character varying(64) NOT NULL,
    company character varying(256),
    contact_name character varying(128) NOT NULL,
    phone character varying(32) NOT NULL,
    email character varying(256),
    attended boolean DEFAULT false,
    checked_in_at character varying(32),
    imported_lead_id character varying(64),
    notes character varying(512),
    created_at character varying(32),
    CONSTRAINT chk_campaign_registrations_campaign_id_not_empty CHECK (((campaign_id)::text <> ''::text)),
    CONSTRAINT chk_campaign_registrations_imported_lead_id_not_empty CHECK (((imported_lead_id IS NULL) OR ((imported_lead_id)::text <> ''::text)))
);

COMMENT ON TABLE public.campaign_registrations IS '活动报名/签到表（线索获取 #4-6：报名→签到→导入线索）';

COMMENT ON COLUMN public.campaign_registrations.id IS '主键ID';

COMMENT ON COLUMN public.campaign_registrations.campaign_id IS '所属活动ID';

COMMENT ON COLUMN public.campaign_registrations.company IS '公司名称';

COMMENT ON COLUMN public.campaign_registrations.contact_name IS '联系人姓名';

COMMENT ON COLUMN public.campaign_registrations.phone IS '联系电话';

COMMENT ON COLUMN public.campaign_registrations.email IS '电子邮箱';

COMMENT ON COLUMN public.campaign_registrations.attended IS '是否参会/签到';

COMMENT ON COLUMN public.campaign_registrations.checked_in_at IS '签到时间';

COMMENT ON COLUMN public.campaign_registrations.imported_lead_id IS '已导入的线索ID（幂等标记）';

COMMENT ON COLUMN public.campaign_registrations.notes IS '备注';

COMMENT ON COLUMN public.campaign_registrations.created_at IS '创建时间';

CREATE TABLE public.campaigns (
    id character varying(64) NOT NULL,
    name character varying(128) NOT NULL,
    type character varying(32) DEFAULT 'webinar'::character varying,
    start_date character varying(32),
    end_date character varying(32),
    budget numeric(14,2) DEFAULT 0,
    cost numeric(14,2) DEFAULT 0,
    target_leads integer DEFAULT 0,
    status character varying(32) DEFAULT 'planning'::character varying,
    description text,
    owner_id character varying(64),
    owner_name character varying(128),
    created_by character varying(64),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_campaigns_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.campaigns IS '营销活动表：展会/沙龙/Webinar/内容/广告活动（线索获取 #4-6）';

COMMENT ON COLUMN public.campaigns.id IS '主键ID';

COMMENT ON COLUMN public.campaigns.name IS '活动名称';

COMMENT ON COLUMN public.campaigns.type IS '活动类型: webinar/exhibition/salon/content/ad/outbound';

COMMENT ON COLUMN public.campaigns.start_date IS '开始日期';

COMMENT ON COLUMN public.campaigns.end_date IS '结束日期';

COMMENT ON COLUMN public.campaigns.budget IS '预算';

COMMENT ON COLUMN public.campaigns.cost IS '实际成本（渠道ROI/CAC 归集，#29）';

COMMENT ON COLUMN public.campaigns.target_leads IS '目标线索数（活动 ROI 目标，增量6）';

COMMENT ON COLUMN public.campaigns.status IS 'planning/ongoing/finished/cancelled';

COMMENT ON COLUMN public.campaigns.description IS '活动描述';

COMMENT ON COLUMN public.campaigns.owner_id IS '负责人ID';

COMMENT ON COLUMN public.campaigns.owner_name IS '负责人姓名';

COMMENT ON COLUMN public.campaigns.created_by IS '创建人';

COMMENT ON COLUMN public.campaigns.created_at IS '创建时间';

COMMENT ON COLUMN public.campaigns.updated_at IS '更新时间';

CREATE TABLE public.case_studies (
    id character varying(64) NOT NULL,
    project_id character varying(64),
    title character varying(256) NOT NULL,
    category character varying(64) NOT NULL,
    industry character varying(64),
    tags jsonb DEFAULT '[]'::jsonb,
    background text,
    challenge text,
    solution text,
    result text,
    key_learnings text,
    applicable_scopes text,
    rating integer DEFAULT 0,
    author_id character varying(64),
    status character varying(32) DEFAULT 'draft'::character varying,
    authorization_status character varying(16) DEFAULT 'none'::character varying,
    authorized_at character varying(32),
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_case_studies_project_id_not_empty CHECK (((project_id IS NULL) OR ((project_id)::text <> ''::text)))
);

COMMENT ON TABLE public.case_studies IS '案例库表：项目案例复盘（case_studies）';

COMMENT ON COLUMN public.case_studies.id IS '主键ID';

COMMENT ON COLUMN public.case_studies.project_id IS '项目ID';

COMMENT ON COLUMN public.case_studies.title IS '标题';

COMMENT ON COLUMN public.case_studies.category IS 'success/failure/lesson/innovation';

COMMENT ON COLUMN public.case_studies.industry IS '行业';

COMMENT ON COLUMN public.case_studies.tags IS '标签列表(JSON)';

COMMENT ON COLUMN public.case_studies.background IS '项目背景';

COMMENT ON COLUMN public.case_studies.challenge IS '挑战与问题';

COMMENT ON COLUMN public.case_studies.solution IS '解决方案';

COMMENT ON COLUMN public.case_studies.result IS '结果与成效';

COMMENT ON COLUMN public.case_studies.key_learnings IS '关键经验教训';

COMMENT ON COLUMN public.case_studies.applicable_scopes IS '适用场景';

COMMENT ON COLUMN public.case_studies.rating IS '评分';

COMMENT ON COLUMN public.case_studies.author_id IS '作者ID';

COMMENT ON COLUMN public.case_studies.status IS 'draft/published/archived';

COMMENT ON COLUMN public.case_studies.authorization_status IS '客户授权状态：none未申请/pending申请中/authorized已授权/rejected被拒绝（增量5 #456/#484）';

COMMENT ON COLUMN public.case_studies.authorized_at IS '客户授权时间';

COMMENT ON COLUMN public.case_studies.created_at IS '创建时间';

COMMENT ON COLUMN public.case_studies.updated_at IS '更新时间';

CREATE TABLE public.ccb_approval_records (
    id character varying(64) NOT NULL,
    change_id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    change_class character varying(32) DEFAULT 'normal'::character varying NOT NULL,
    approval_stage character varying(32) NOT NULL,
    ccb_member_id character varying(64),
    ccb_member_name character varying(128),
    decision character varying(32) NOT NULL,
    opinion text,
    conditions text,
    vote character varying(16),
    decided_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_ccb_approval_records_change_id_not_empty CHECK (((change_id)::text <> ''::text)),
    CONSTRAINT chk_ccb_approval_records_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.ccb_approval_records IS 'CCB 变更审批记录表（ccb_approval_records）';

COMMENT ON COLUMN public.ccb_approval_records.id IS '主键ID';

COMMENT ON COLUMN public.ccb_approval_records.change_id IS '变更ID';

COMMENT ON COLUMN public.ccb_approval_records.project_id IS '项目ID';

COMMENT ON COLUMN public.ccb_approval_records.change_class IS 'standard/normal/emergency';

COMMENT ON COLUMN public.ccb_approval_records.approval_stage IS 'pm_approval/ccb_review/final_decision/post_facto';

COMMENT ON COLUMN public.ccb_approval_records.ccb_member_id IS 'CCB成员ID';

COMMENT ON COLUMN public.ccb_approval_records.ccb_member_name IS 'CCB成员名称';

COMMENT ON COLUMN public.ccb_approval_records.decision IS 'approve/reject/defer/conditional_approve';

COMMENT ON COLUMN public.ccb_approval_records.opinion IS '意见';

COMMENT ON COLUMN public.ccb_approval_records.conditions IS '附条件通过的条件';

COMMENT ON COLUMN public.ccb_approval_records.vote IS 'agree/disagree/abstain';

COMMENT ON COLUMN public.ccb_approval_records.decided_at IS '已决策时间';

COMMENT ON COLUMN public.ccb_approval_records.created_at IS '创建时间';

CREATE TABLE public.change_impact_analyses (
    id character varying(64) NOT NULL,
    change_id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    scope_impact text,
    schedule_impact integer DEFAULT 0,
    cost_impact numeric(14,2) DEFAULT 0,
    quality_impact text,
    risk_impact text,
    resource_impact text,
    affected_tasks jsonb DEFAULT '[]'::jsonb,
    affected_deliverables jsonb DEFAULT '[]'::jsonb,
    affected_milestones jsonb DEFAULT '[]'::jsonb,
    total_score numeric(5,1),
    recommendation character varying(32),
    analyzed_by character varying(64),
    analyzed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_change_impact_analyses_change_id_not_empty CHECK (((change_id)::text <> ''::text)),
    CONSTRAINT chk_change_impact_analyses_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.change_impact_analyses IS '变更影响分析表（change_impact_analyses）';

COMMENT ON COLUMN public.change_impact_analyses.id IS '主键ID';

COMMENT ON COLUMN public.change_impact_analyses.change_id IS '变更ID';

COMMENT ON COLUMN public.change_impact_analyses.project_id IS '项目ID';

COMMENT ON COLUMN public.change_impact_analyses.scope_impact IS '范围影响描述';

COMMENT ON COLUMN public.change_impact_analyses.schedule_impact IS '进度影响天数';

COMMENT ON COLUMN public.change_impact_analyses.cost_impact IS '成本影响金额';

COMMENT ON COLUMN public.change_impact_analyses.quality_impact IS '质量影响描述';

COMMENT ON COLUMN public.change_impact_analyses.risk_impact IS '风险影响描述+新增风险';

COMMENT ON COLUMN public.change_impact_analyses.resource_impact IS '资源影响描述';

COMMENT ON COLUMN public.change_impact_analyses.affected_tasks IS '受影响任务';

COMMENT ON COLUMN public.change_impact_analyses.affected_deliverables IS '受影响交付物';

COMMENT ON COLUMN public.change_impact_analyses.affected_milestones IS '受影响里程碑';

COMMENT ON COLUMN public.change_impact_analyses.total_score IS '综合影响评分';

COMMENT ON COLUMN public.change_impact_analyses.recommendation IS '建议: approve/reject/delay';

COMMENT ON COLUMN public.change_impact_analyses.analyzed_by IS '分析操作人';

COMMENT ON COLUMN public.change_impact_analyses.analyzed_at IS '分析时间';

COMMENT ON COLUMN public.change_impact_analyses.created_at IS '创建时间';

COMMENT ON COLUMN public.change_impact_analyses.updated_at IS '更新时间';

CREATE TABLE public.change_implementation_tasks (
    id character varying(64) NOT NULL,
    change_id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    description text,
    assignee_id character varying(64),
    status character varying(32) DEFAULT 'pending'::character varying,
    planned_start timestamp with time zone,
    planned_end timestamp with time zone,
    actual_start timestamp with time zone,
    actual_end timestamp with time zone,
    verification_criteria text,
    verified_by character varying(64),
    verified_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_change_implementation_tasks_assignee_id_not_empty CHECK (((assignee_id IS NULL) OR ((assignee_id)::text <> ''::text))),
    CONSTRAINT chk_change_implementation_tasks_change_id_not_empty CHECK (((change_id)::text <> ''::text)),
    CONSTRAINT chk_change_implementation_tasks_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.change_implementation_tasks IS '变更实施任务表（change_implementation_tasks）';

COMMENT ON COLUMN public.change_implementation_tasks.id IS '主键ID';

COMMENT ON COLUMN public.change_implementation_tasks.change_id IS '变更ID';

COMMENT ON COLUMN public.change_implementation_tasks.project_id IS '项目ID';

COMMENT ON COLUMN public.change_implementation_tasks.title IS '标题';

COMMENT ON COLUMN public.change_implementation_tasks.description IS '描述';

COMMENT ON COLUMN public.change_implementation_tasks.assignee_id IS '处理人ID';

COMMENT ON COLUMN public.change_implementation_tasks.status IS 'pending/in_progress/completed/verified';

COMMENT ON COLUMN public.change_implementation_tasks.planned_start IS '计划开始';

COMMENT ON COLUMN public.change_implementation_tasks.planned_end IS '计划结束';

COMMENT ON COLUMN public.change_implementation_tasks.actual_start IS '实际开始';

COMMENT ON COLUMN public.change_implementation_tasks.actual_end IS '实际结束';

COMMENT ON COLUMN public.change_implementation_tasks.verification_criteria IS '验证标准';

COMMENT ON COLUMN public.change_implementation_tasks.verified_by IS '验证操作人';

COMMENT ON COLUMN public.change_implementation_tasks.verified_at IS '验证时间';

COMMENT ON COLUMN public.change_implementation_tasks.created_at IS '创建时间';

COMMENT ON COLUMN public.change_implementation_tasks.updated_at IS '更新时间';

CREATE TABLE public.change_requests (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    contract_id character varying(64),
    project_id character varying(64),
    ticket_id character varying(64),
    title character varying(256) NOT NULL,
    description text NOT NULL,
    change_type character varying(32),
    change_category character varying(32),
    impact_analysis text,
    impact_cost numeric(14,2),
    impact_schedule integer,
    risk_assessment text,
    status character varying(32) DEFAULT 'submitted'::character varying,
    applicant_id character varying(64),
    ccb_members jsonb,
    approver_id character varying(64),
    approved_at timestamp with time zone,
    implementer_id character varying(64),
    implemented_at timestamp with time zone,
    verified_at timestamp with time zone,
    implementation_notes text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_change_requests_applicant_id_not_empty CHECK (((applicant_id IS NULL) OR ((applicant_id)::text <> ''::text))),
    CONSTRAINT chk_change_requests_approver_id_not_empty CHECK (((approver_id IS NULL) OR ((approver_id)::text <> ''::text))),
    CONSTRAINT chk_change_requests_contract_id_not_empty CHECK (((contract_id IS NULL) OR ((contract_id)::text <> ''::text))),
    CONSTRAINT chk_change_requests_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_change_requests_project_id_not_empty CHECK (((project_id IS NULL) OR ((project_id)::text <> ''::text))),
    CONSTRAINT chk_change_requests_ticket_id_not_empty CHECK (((ticket_id IS NULL) OR ((ticket_id)::text <> ''::text)))
);

COMMENT ON TABLE public.change_requests IS '变更申请表：售后变更（change_requests）';

COMMENT ON COLUMN public.change_requests.id IS '主键ID';

COMMENT ON COLUMN public.change_requests.customer_id IS '客户ID';

COMMENT ON COLUMN public.change_requests.contract_id IS '合同ID';

COMMENT ON COLUMN public.change_requests.project_id IS '项目ID';

COMMENT ON COLUMN public.change_requests.ticket_id IS '关联工单';

COMMENT ON COLUMN public.change_requests.title IS '标题';

COMMENT ON COLUMN public.change_requests.description IS '描述';

COMMENT ON COLUMN public.change_requests.change_type IS 'emergency(紧急)/standard(标准)/normal(常规)';

COMMENT ON COLUMN public.change_requests.change_category IS 'feature(功能)/config(配置)/data(数据)/infrastructure(基础设施)';

COMMENT ON COLUMN public.change_requests.impact_analysis IS '影响分析';

COMMENT ON COLUMN public.change_requests.impact_cost IS '影响成本';

COMMENT ON COLUMN public.change_requests.impact_schedule IS '影响天数';

COMMENT ON COLUMN public.change_requests.risk_assessment IS '风险评估';

COMMENT ON COLUMN public.change_requests.status IS 'submitted/under_review/approved/rejected/implemented/verified/closed';

COMMENT ON COLUMN public.change_requests.applicant_id IS '申请人ID';

COMMENT ON COLUMN public.change_requests.ccb_members IS 'CCB评审成员';

COMMENT ON COLUMN public.change_requests.approver_id IS '审批人ID';

COMMENT ON COLUMN public.change_requests.approved_at IS '批准时间';

COMMENT ON COLUMN public.change_requests.implementer_id IS '实施人ID';

COMMENT ON COLUMN public.change_requests.implemented_at IS '已实施时间';

COMMENT ON COLUMN public.change_requests.verified_at IS '验证时间';

COMMENT ON COLUMN public.change_requests.implementation_notes IS '实施备注';

COMMENT ON COLUMN public.change_requests.created_at IS '创建时间';

COMMENT ON COLUMN public.change_requests.updated_at IS '更新时间';

CREATE TABLE public.communication_plans (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    project_name character varying(256),
    subject character varying(256) NOT NULL,
    frequency character varying(32) NOT NULL,
    method character varying(64) NOT NULL,
    participants character varying(512),
    owner character varying(64),
    owner_name character varying(128),
    deliverable character varying(256),
    distribution character varying(512),
    is_active boolean DEFAULT true,
    notes text,
    sort_order integer DEFAULT 0,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_communication_plans_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.communication_plans IS '沟通计划表（communication_plans）';

COMMENT ON COLUMN public.communication_plans.id IS '主键ID';

COMMENT ON COLUMN public.communication_plans.project_id IS '项目ID';

COMMENT ON COLUMN public.communication_plans.project_name IS '项目名称';

COMMENT ON COLUMN public.communication_plans.subject IS '沟通事项';

COMMENT ON COLUMN public.communication_plans.frequency IS '频率: daily/weekly/biweekly/monthly/milestone/on_demand';

COMMENT ON COLUMN public.communication_plans.method IS '方式: meeting/email/im/phone/document/system_notice';

COMMENT ON COLUMN public.communication_plans.participants IS '参与人描述';

COMMENT ON COLUMN public.communication_plans.owner IS '负责人ID';

COMMENT ON COLUMN public.communication_plans.owner_name IS '负责人名称';

COMMENT ON COLUMN public.communication_plans.deliverable IS '产出物';

COMMENT ON COLUMN public.communication_plans.distribution IS '分发对象';

COMMENT ON COLUMN public.communication_plans.is_active IS '是否有效';

COMMENT ON COLUMN public.communication_plans.notes IS '备注';

COMMENT ON COLUMN public.communication_plans.sort_order IS '排序号';

COMMENT ON COLUMN public.communication_plans.created_at IS '创建时间';

COMMENT ON COLUMN public.communication_plans.updated_at IS '更新时间';

CREATE TABLE public.communication_records (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    project_name character varying(256),
    comm_plan_id character varying(64),
    subject character varying(512) NOT NULL,
    event_date timestamp with time zone,
    method character varying(32),
    participants jsonb DEFAULT '[]'::jsonb,
    content text,
    conclusion text,
    customer_feedback text,
    inline_actions jsonb DEFAULT '[]'::jsonb,
    recorded_by character varying(64),
    recorded_name character varying(128),
    next_steps text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_communication_records_comm_plan_id_not_empty CHECK (((comm_plan_id IS NULL) OR ((comm_plan_id)::text <> ''::text))),
    CONSTRAINT chk_communication_records_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.communication_records IS '沟通记录表（communication_records）';

COMMENT ON COLUMN public.communication_records.id IS '主键ID';

COMMENT ON COLUMN public.communication_records.project_id IS '项目ID';

COMMENT ON COLUMN public.communication_records.project_name IS '项目名称';

COMMENT ON COLUMN public.communication_records.comm_plan_id IS '关联沟通计划';

COMMENT ON COLUMN public.communication_records.subject IS '主题';

COMMENT ON COLUMN public.communication_records.event_date IS '"2026-08-05T14:00"';

COMMENT ON COLUMN public.communication_records.method IS 'meeting/call/email/im/onsite/other';

COMMENT ON COLUMN public.communication_records.participants IS '参与人列表(JSON)';

COMMENT ON COLUMN public.communication_records.content IS '沟通内容';

COMMENT ON COLUMN public.communication_records.conclusion IS '沟通结论';

COMMENT ON COLUMN public.communication_records.customer_feedback IS '客户反馈';

COMMENT ON COLUMN public.communication_records.inline_actions IS '行内行动';

COMMENT ON COLUMN public.communication_records.recorded_by IS '记录人';

COMMENT ON COLUMN public.communication_records.recorded_name IS '记录名称';

COMMENT ON COLUMN public.communication_records.next_steps IS '下一步计划';

COMMENT ON COLUMN public.communication_records.created_at IS '创建时间';

COMMENT ON COLUMN public.communication_records.updated_at IS '更新时间';

CREATE TABLE public.competitor_customers (
    id character varying(64) NOT NULL,
    competitor_id character varying(64),
    company_name character varying(256) NOT NULL,
    contact_name character varying(128),
    phone character varying(32),
    region character varying(64),
    industry character varying(128),
    using_product character varying(256),
    pain_point character varying(512),
    status character varying(16) DEFAULT 'new'::character varying,
    reach_count integer DEFAULT 0,
    last_reach_at character varying(32),
    converted_lead_id character varying(64),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_competitor_customers_competitor_id_not_empty CHECK (((competitor_id IS NULL) OR ((competitor_id)::text <> ''::text))),
    CONSTRAINT chk_competitor_customers_converted_lead_id_not_empty CHECK (((converted_lead_id IS NULL) OR ((converted_lead_id)::text <> ''::text)))
);

CREATE TABLE public.competitor_intels (
    id character varying(64) NOT NULL,
    competitor_id character varying(64) NOT NULL,
    competitor_name character varying(128) DEFAULT ''::character varying,
    title character varying(255) NOT NULL,
    category character varying(32) DEFAULT 'market'::character varying,
    content text DEFAULT ''::text,
    source character varying(128) DEFAULT ''::character varying,
    impact_level character varying(16) DEFAULT 'medium'::character varying,
    opportunity_id character varying(64),
    created_by character varying(64) DEFAULT ''::character varying,
    created_by_name character varying(64) DEFAULT ''::character varying,
    created_at character varying(32) DEFAULT ''::character varying,
    CONSTRAINT chk_competitor_intels_competitor_id_not_empty CHECK (((competitor_id)::text <> ''::text)),
    CONSTRAINT chk_competitor_intels_opportunity_id_not_empty CHECK (((opportunity_id IS NULL) OR ((opportunity_id)::text <> ''::text)))
);

CREATE TABLE public.competitor_reaches (
    id character varying(64) NOT NULL,
    customer_id character varying(64),
    method character varying(16),
    content text,
    result character varying(256),
    next_plan character varying(256),
    operator character varying(128),
    reached_at character varying(32),
    created_at character varying(32),
    CONSTRAINT chk_competitor_reaches_customer_id_not_empty CHECK (((customer_id IS NULL) OR ((customer_id)::text <> ''::text)))
);

CREATE TABLE public.competitors (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    website character varying(256),
    strengths text,
    weaknesses text,
    threat_level character varying(16) DEFAULT 'medium'::character varying,
    remark character varying(512),
    created_at character varying(32),
    updated_at character varying(32)
);

CREATE TABLE public.contact_change_logs (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    customer_name character varying(128) DEFAULT ''::character varying,
    contact_id character varying(64),
    contact_name character varying(64) DEFAULT ''::character varying,
    change_type character varying(32) NOT NULL,
    field_name character varying(64) DEFAULT ''::character varying,
    old_value character varying(512) DEFAULT ''::character varying,
    new_value character varying(512) DEFAULT ''::character varying,
    operator_id character varying(64),
    operator_name character varying(64) DEFAULT ''::character varying,
    created_at character varying(32) DEFAULT ''::character varying,
    CONSTRAINT chk_contact_change_logs_contact_id_not_empty CHECK (((contact_id IS NULL) OR ((contact_id)::text <> ''::text))),
    CONSTRAINT chk_contact_change_logs_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_contact_change_logs_operator_id_not_empty CHECK (((operator_id IS NULL) OR ((operator_id)::text <> ''::text)))
);

CREATE TABLE public.content_assets (
    id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    type character varying(32),
    summary text,
    file_url character varying(512),
    gated boolean DEFAULT true,
    tags character varying(256),
    status character varying(16) DEFAULT 'published'::character varying,
    download_count integer DEFAULT 0,
    lead_count integer DEFAULT 0,
    created_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32)
);

CREATE TABLE public.content_downloads (
    id character varying(64) NOT NULL,
    content_id character varying(64),
    company_name character varying(256),
    contact_name character varying(128),
    phone character varying(32),
    email character varying(256),
    source_channel character varying(64),
    converted_lead_id character varying(64),
    created_at character varying(32),
    CONSTRAINT chk_content_downloads_content_id_not_empty CHECK (((content_id IS NULL) OR ((content_id)::text <> ''::text))),
    CONSTRAINT chk_content_downloads_converted_lead_id_not_empty CHECK (((converted_lead_id IS NULL) OR ((converted_lead_id)::text <> ''::text)))
);

COMMENT ON TABLE public.content_downloads IS '内容下载留资：留资齐全自动转线索';

CREATE TABLE public.contract_changes (
    id character varying(64) NOT NULL,
    contract_id character varying(64) NOT NULL,
    change_type character varying(32),
    change_reason text NOT NULL,
    change_content text,
    original_terms jsonb,
    new_terms jsonb,
    status character varying(32) DEFAULT 'draft'::character varying,
    applicant_id character varying(64),
    approver_id character varying(64),
    approved_at timestamp with time zone,
    file_url character varying(512),
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_contract_changes_applicant_not_empty CHECK (((applicant_id IS NULL) OR ((applicant_id)::text <> ''::text))),
    CONSTRAINT chk_contract_changes_approver_not_empty CHECK (((approver_id IS NULL) OR ((approver_id)::text <> ''::text)))
);

COMMENT ON TABLE public.contract_changes IS '合同变更记录表（contract_changes）';

COMMENT ON COLUMN public.contract_changes.id IS '主键ID';

COMMENT ON COLUMN public.contract_changes.contract_id IS '合同ID';

COMMENT ON COLUMN public.contract_changes.change_type IS 'supplement(补充协议)/modification(修改)/termination(终止)/extension(延期)';

COMMENT ON COLUMN public.contract_changes.change_reason IS '变更原因';

COMMENT ON COLUMN public.contract_changes.change_content IS '变更内容描述';

COMMENT ON COLUMN public.contract_changes.original_terms IS '原条款快照';

COMMENT ON COLUMN public.contract_changes.new_terms IS '新条款';

COMMENT ON COLUMN public.contract_changes.status IS 'draft/reviewing/approved/active/rejected';

COMMENT ON COLUMN public.contract_changes.applicant_id IS '申请人ID';

COMMENT ON COLUMN public.contract_changes.approver_id IS '审批人ID';

COMMENT ON COLUMN public.contract_changes.approved_at IS '批准时间';

COMMENT ON COLUMN public.contract_changes.file_url IS '补充协议文件';

COMMENT ON COLUMN public.contract_changes.created_at IS '创建时间';

COMMENT ON COLUMN public.contract_changes.updated_at IS '更新时间';

CREATE TABLE public.contract_clauses (
    id character varying(64) NOT NULL,
    clause_name character varying(256) NOT NULL,
    clause_category character varying(64),
    clause_content text NOT NULL,
    risk_level character varying(16),
    risk_notes text,
    is_standard boolean DEFAULT true,
    alternatives jsonb,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);

COMMENT ON TABLE public.contract_clauses IS '合同条款库表（contract_clauses）';

COMMENT ON COLUMN public.contract_clauses.id IS '主键ID';

COMMENT ON COLUMN public.contract_clauses.clause_name IS '条款名称';

COMMENT ON COLUMN public.contract_clauses.clause_category IS 'payment(付款)/delivery(交付)/warranty(质保)/liability(违约)/ip(知识产权)/confidentiality(保密)/termination(终止)';

COMMENT ON COLUMN public.contract_clauses.clause_content IS '条款内容';

COMMENT ON COLUMN public.contract_clauses.risk_level IS 'low/medium/high';

COMMENT ON COLUMN public.contract_clauses.risk_notes IS '风险备注';

COMMENT ON COLUMN public.contract_clauses.is_standard IS '是否标准条款';

COMMENT ON COLUMN public.contract_clauses.alternatives IS '备选条款内容数组';

COMMENT ON COLUMN public.contract_clauses.created_at IS '创建时间';

COMMENT ON COLUMN public.contract_clauses.updated_at IS '更新时间';

CREATE TABLE public.contract_negotiations (
    id character varying(64) NOT NULL,
    contract_id character varying(64) NOT NULL,
    round integer DEFAULT 1,
    topic character varying(256),
    content text,
    consensus text,
    disagreement text,
    concession numeric(12,2) DEFAULT 0,
    exchange_terms text,
    participants character varying(512),
    status character varying(16) DEFAULT 'ongoing'::character varying,
    recorded_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32)
);

COMMENT ON TABLE public.contract_negotiations IS '合同谈判记录表：条款谈判轮次与共识分歧（事项#260-#265）（contract_negotiations）';

COMMENT ON COLUMN public.contract_negotiations.id IS '主键ID';

COMMENT ON COLUMN public.contract_negotiations.contract_id IS '合同ID';

COMMENT ON COLUMN public.contract_negotiations.round IS '谈判轮次';

COMMENT ON COLUMN public.contract_negotiations.topic IS '谈判主题（条款范围）';

COMMENT ON COLUMN public.contract_negotiations.content IS '谈判内容记录';

COMMENT ON COLUMN public.contract_negotiations.consensus IS '达成共识';

COMMENT ON COLUMN public.contract_negotiations.disagreement IS '分歧点（争议条款）';

COMMENT ON COLUMN public.contract_negotiations.concession IS '让步金额';

COMMENT ON COLUMN public.contract_negotiations.exchange_terms IS '交换条件';

COMMENT ON COLUMN public.contract_negotiations.participants IS '参与人';

COMMENT ON COLUMN public.contract_negotiations.status IS '状态: ongoing进行中/confirmed条款已确认/closed已关闭';

COMMENT ON COLUMN public.contract_negotiations.recorded_by IS '记录人';

COMMENT ON COLUMN public.contract_negotiations.created_at IS '创建时间';

COMMENT ON COLUMN public.contract_negotiations.updated_at IS '更新时间';

CREATE TABLE public.contract_obligations (
    id character varying(64) NOT NULL,
    contract_id character varying(64) NOT NULL,
    obligation_type character varying(32),
    description text NOT NULL,
    due_date date,
    responsible_id character varying(64),
    status character varying(32) DEFAULT 'pending'::character varying,
    completed_at timestamp with time zone,
    remark text,
    remind_sent boolean DEFAULT false,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_contract_obligations_responsible_not_empty CHECK (((responsible_id IS NULL) OR ((responsible_id)::text <> ''::text)))
);

COMMENT ON TABLE public.contract_obligations IS '合同履约义务表（contract_obligations）';

COMMENT ON COLUMN public.contract_obligations.id IS '主键ID';

COMMENT ON COLUMN public.contract_obligations.contract_id IS '合同ID';

COMMENT ON COLUMN public.contract_obligations.obligation_type IS 'delivery(交付物)/milestone(里程碑)/payment(付款)/service(服务)/document(文档)';

COMMENT ON COLUMN public.contract_obligations.description IS '描述';

COMMENT ON COLUMN public.contract_obligations.due_date IS '截止日期';

COMMENT ON COLUMN public.contract_obligations.responsible_id IS '责任人ID';

COMMENT ON COLUMN public.contract_obligations.status IS 'pending/in_progress/completed/overdue';

COMMENT ON COLUMN public.contract_obligations.completed_at IS '完成时间';

COMMENT ON COLUMN public.contract_obligations.remark IS '备注';

COMMENT ON COLUMN public.contract_obligations.remind_sent IS '到期提醒已发送标记（A8-05扫描幂等）';

COMMENT ON COLUMN public.contract_obligations.created_at IS '创建时间';

COMMENT ON COLUMN public.contract_obligations.updated_at IS '更新时间';

CREATE TABLE public.contract_payment_plans (
    id character varying(64) NOT NULL,
    contract_id character varying(64) NOT NULL,
    installment_no integer NOT NULL,
    payment_type character varying(32),
    description character varying(256),
    amount numeric(14,2) NOT NULL,
    percentage numeric(5,2),
    trigger_condition text,
    planned_date date,
    actual_date date,
    status character varying(32) DEFAULT 'pending'::character varying,
    invoice_id character varying(64),
    remark text,
    remind_sent boolean DEFAULT false,
    order_id character varying(64),
    remind_stage character varying(8),
    dunning_stage character varying(16),
    overdue_days integer DEFAULT 0,
    expected_date date,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    overdue_remind_stage character varying(8),
    milestone_id character varying(64),
    CONSTRAINT chk_payment_plans_invoice_not_empty CHECK (((invoice_id IS NULL) OR ((invoice_id)::text <> ''::text))),
    CONSTRAINT chk_payment_plans_order_not_empty CHECK (((order_id IS NULL) OR ((order_id)::text <> ''::text)))
);

COMMENT ON TABLE public.contract_payment_plans IS '合同付款计划表（contract_payment_plans）';

COMMENT ON COLUMN public.contract_payment_plans.id IS '主键ID';

COMMENT ON COLUMN public.contract_payment_plans.contract_id IS '合同ID';

COMMENT ON COLUMN public.contract_payment_plans.installment_no IS '期次';

COMMENT ON COLUMN public.contract_payment_plans.payment_type IS 'advance(预付款)/milestone(里程碑款)/acceptance(验收款)/warranty(质保金)';

COMMENT ON COLUMN public.contract_payment_plans.description IS '描述';

COMMENT ON COLUMN public.contract_payment_plans.amount IS '金额';

COMMENT ON COLUMN public.contract_payment_plans.percentage IS '占合同总额百分比';

COMMENT ON COLUMN public.contract_payment_plans.trigger_condition IS '触发条件';

COMMENT ON COLUMN public.contract_payment_plans.planned_date IS '计划回款日期';

COMMENT ON COLUMN public.contract_payment_plans.actual_date IS '实际回款日期';

COMMENT ON COLUMN public.contract_payment_plans.status IS 'pending/invoiced/paid/overdue';

COMMENT ON COLUMN public.contract_payment_plans.invoice_id IS '关联发票';

COMMENT ON COLUMN public.contract_payment_plans.remark IS '备注';

COMMENT ON COLUMN public.contract_payment_plans.remind_sent IS '回款提醒已发送标记（A8-04扫描幂等）';

COMMENT ON COLUMN public.contract_payment_plans.created_at IS '创建时间';

COMMENT ON COLUMN public.contract_payment_plans.updated_at IS '更新时间';

COMMENT ON COLUMN public.contract_payment_plans.milestone_id IS '关联项目里程碑 ID（验收开票优先按里程碑匹配期次）';

CREATE TABLE public.contract_reviews (
    id character varying(64) NOT NULL,
    contract_id character varying(64) NOT NULL,
    review_type character varying(32),
    reviewer_id character varying(64),
    review_result character varying(32),
    review_notes text,
    risk_items jsonb,
    reviewed_at timestamp with time zone DEFAULT now(),
    created_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_contract_reviews_reviewer_not_empty CHECK (((reviewer_id IS NULL) OR ((reviewer_id)::text <> ''::text)))
);

COMMENT ON TABLE public.contract_reviews IS '合同审核记录表（contract_reviews）';

COMMENT ON COLUMN public.contract_reviews.id IS '主键ID';

COMMENT ON COLUMN public.contract_reviews.contract_id IS '合同ID';

COMMENT ON COLUMN public.contract_reviews.review_type IS 'legal(法务)/finance(财务)/business(业务)/technical(技术)/management(管理层)';

COMMENT ON COLUMN public.contract_reviews.reviewer_id IS '审核人ID';

COMMENT ON COLUMN public.contract_reviews.review_result IS 'pass/conditional/reject';

COMMENT ON COLUMN public.contract_reviews.review_notes IS '审查备注';

COMMENT ON COLUMN public.contract_reviews.risk_items IS '风险条款清单';

COMMENT ON COLUMN public.contract_reviews.reviewed_at IS '审查时间';

COMMENT ON COLUMN public.contract_reviews.created_at IS '创建时间';

CREATE TABLE public.contract_rule_reviews (
    id character varying(64) NOT NULL,
    contract_id character varying(64),
    risk_level character varying(16),
    risk_count integer DEFAULT 0,
    warning_count integer DEFAULT 0,
    items jsonb DEFAULT '[]'::jsonb,
    reviewer_id character varying(64),
    reviewer_name character varying(128),
    reviewed_at character varying(32),
    created_at character varying(32),
    CONSTRAINT chk_rule_reviews_contract_not_empty CHECK (((contract_id IS NULL) OR ((contract_id)::text <> ''::text))),
    CONSTRAINT chk_rule_reviews_reviewer_not_empty CHECK (((reviewer_id IS NULL) OR ((reviewer_id)::text <> ''::text)))
);

COMMENT ON TABLE public.contract_rule_reviews IS '合同规则版审查记录表：规则引擎自动审查结果（contract_rule_reviews）';

COMMENT ON COLUMN public.contract_rule_reviews.id IS '主键ID';

COMMENT ON COLUMN public.contract_rule_reviews.contract_id IS '合同ID';

COMMENT ON COLUMN public.contract_rule_reviews.risk_level IS 'high/medium/low/none';

COMMENT ON COLUMN public.contract_rule_reviews.risk_count IS '风险项数量';

COMMENT ON COLUMN public.contract_rule_reviews.warning_count IS '警告项数量';

COMMENT ON COLUMN public.contract_rule_reviews.items IS 'ContractRuleItem 列表';

COMMENT ON COLUMN public.contract_rule_reviews.reviewer_id IS '审核人ID';

COMMENT ON COLUMN public.contract_rule_reviews.reviewer_name IS '审核人姓名';

COMMENT ON COLUMN public.contract_rule_reviews.reviewed_at IS '审查时间';

COMMENT ON COLUMN public.contract_rule_reviews.created_at IS '创建时间';

CREATE TABLE public.contract_seals (
    id character varying(64) NOT NULL,
    contract_id character varying(64) NOT NULL,
    seal_type character varying(32) DEFAULT 'contract_seal'::character varying,
    copies integer DEFAULT 2,
    status character varying(16) DEFAULT 'draft'::character varying,
    applicant_id character varying(64),
    applicant_name character varying(128),
    approver_name character varying(128),
    applied_at character varying(32),
    stamped_at character varying(32),
    remark text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_contract_seals_applicant_not_empty CHECK (((applicant_id IS NULL) OR ((applicant_id)::text <> ''::text)))
);

COMMENT ON TABLE public.contract_seals IS '合同用印管理表：用印申请/审批/盖章记录（事项#285-#287）（contract_seals）';

COMMENT ON COLUMN public.contract_seals.id IS '主键ID';

COMMENT ON COLUMN public.contract_seals.contract_id IS '合同ID';

COMMENT ON COLUMN public.contract_seals.seal_type IS '用印类型: contract_seal合同章/official_seal公章/legal_seal法人章';

COMMENT ON COLUMN public.contract_seals.copies IS '用印份数';

COMMENT ON COLUMN public.contract_seals.status IS '状态: draft待提交/approved已审批/stamped已盖章/rejected已驳回';

COMMENT ON COLUMN public.contract_seals.applicant_id IS '申请人ID';

COMMENT ON COLUMN public.contract_seals.applicant_name IS '申请人姓名';

COMMENT ON COLUMN public.contract_seals.approver_name IS '审批人姓名';

COMMENT ON COLUMN public.contract_seals.applied_at IS '申请时间';

COMMENT ON COLUMN public.contract_seals.stamped_at IS '盖章完成时间';

COMMENT ON COLUMN public.contract_seals.remark IS '备注（用印位置等）';

COMMENT ON COLUMN public.contract_seals.created_at IS '创建时间';

COMMENT ON COLUMN public.contract_seals.updated_at IS '更新时间';

CREATE TABLE public.contract_templates (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    category character varying(64),
    template_content text,
    clauses jsonb,
    applicable_scenarios text,
    status character varying(32) DEFAULT 'active'::character varying,
    creator_id character varying(64),
    version integer DEFAULT 1,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_contract_templates_creator_not_empty CHECK (((creator_id IS NULL) OR ((creator_id)::text <> ''::text)))
);

COMMENT ON TABLE public.contract_templates IS '合同模板库表（contract_templates）';

COMMENT ON COLUMN public.contract_templates.id IS '主键ID';

COMMENT ON COLUMN public.contract_templates.name IS '名称';

COMMENT ON COLUMN public.contract_templates.category IS 'sales(销售合同)/framework(框架协议)/supplement(补充协议)/nda(保密协议)/sla(服务协议)';

COMMENT ON COLUMN public.contract_templates.template_content IS '模板内容(HTML/Markdown)';

COMMENT ON COLUMN public.contract_templates.clauses IS '可变条款列表';

COMMENT ON COLUMN public.contract_templates.applicable_scenarios IS '适用场景';

COMMENT ON COLUMN public.contract_templates.status IS 'active/archived';

COMMENT ON COLUMN public.contract_templates.creator_id IS '创建人ID';

COMMENT ON COLUMN public.contract_templates.version IS '版本';

COMMENT ON COLUMN public.contract_templates.created_at IS '创建时间';

COMMENT ON COLUMN public.contract_templates.updated_at IS '更新时间';

CREATE TABLE public.contracts (
    id character varying(64) NOT NULL,
    code character varying(64),
    name character varying(256) NOT NULL,
    customer_id character varying(64),
    customer_name character varying(256),
    amount numeric(14,2) DEFAULT 0,
    status character varying(32),
    owner character varying(128),
    owner_id character varying(64),
    opportunity_id character varying(64),
    terms text,
    payment_progress integer DEFAULT 0,
    sign_date timestamp with time zone,
    start_date character varying(32),
    end_date character varying(32),
    created_at timestamp with time zone,
    milestones jsonb DEFAULT '[]'::jsonb,
    documents jsonb DEFAULT '[]'::jsonb,
    shipping_method character varying(32),
    tracking_no character varying(128),
    shipped_at character varying(32),
    scan_file_url character varying(512),
    sign_method character varying(32),
    esign_flow_id character varying(64),
    esign_status character varying(16),
    signed_file_url character varying(512),
    renewal_from_contract_id character varying(64),
    archive_location character varying(256),
    expiry_remind_stage character varying(8),
    renewal_opp_created boolean DEFAULT false,
    renewal_task_created boolean DEFAULT false,
    e_sign_expire_at character varying(32),
    e_sign_url character varying(512),
    sent_back_remind_stage character varying(8),
    sign_date_tstz timestamp with time zone,
    start_date_tstz timestamp with time zone,
    end_date_tstz timestamp with time zone,
    created_at_tstz timestamp with time zone DEFAULT now(),
    shipped_at_tstz timestamp with time zone,
    CONSTRAINT chk_contracts_customer_not_empty CHECK (((customer_id IS NULL) OR ((customer_id)::text <> ''::text))),
    CONSTRAINT chk_contracts_opportunity_not_empty CHECK (((opportunity_id IS NULL) OR ((opportunity_id)::text <> ''::text))),
    CONSTRAINT chk_contracts_owner_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text))),
    CONSTRAINT chk_contracts_renewal_not_empty CHECK (((renewal_from_contract_id IS NULL) OR ((renewal_from_contract_id)::text <> ''::text)))
);

COMMENT ON TABLE public.contracts IS '合同主数据表：合同信息与状态（contracts）';

COMMENT ON COLUMN public.contracts.id IS '主键ID';

COMMENT ON COLUMN public.contracts.code IS '编码';

COMMENT ON COLUMN public.contracts.name IS '名称';

COMMENT ON COLUMN public.contracts.customer_id IS '客户ID';

COMMENT ON COLUMN public.contracts.customer_name IS '客户名称';

COMMENT ON COLUMN public.contracts.amount IS '合同金额（DECIMAL(14,2)，修复 H4 溢出问题）';

COMMENT ON COLUMN public.contracts.status IS '状态';

COMMENT ON COLUMN public.contracts.owner IS '负责人姓名';

COMMENT ON COLUMN public.contracts.owner_id IS '负责人ID';

COMMENT ON COLUMN public.contracts.opportunity_id IS '来源商机ID（赢单自动生成时回填）';

COMMENT ON COLUMN public.contracts.terms IS '合同条款文本（供规则版审查）';

COMMENT ON COLUMN public.contracts.payment_progress IS '回款进度0-100（回款核销自动更新）';

COMMENT ON COLUMN public.contracts.sign_date IS '签署日期';

COMMENT ON COLUMN public.contracts.start_date IS '开始日期';

COMMENT ON COLUMN public.contracts.end_date IS '结束日期';

COMMENT ON COLUMN public.contracts.created_at IS '创建时间';

COMMENT ON COLUMN public.contracts.milestones IS '里程碑列表(JSON)';

COMMENT ON COLUMN public.contracts.documents IS '文档列表(JSON)';

COMMENT ON COLUMN public.contracts.shipping_method IS '寄送方式（事项#288）：express快递/courier专人送达/electronic电子签章';

COMMENT ON COLUMN public.contracts.tracking_no IS '快递单号（事项#288）';

COMMENT ON COLUMN public.contracts.shipped_at IS '寄送时间（事项#288）';

COMMENT ON COLUMN public.contracts.scan_file_url IS '签署合同扫描件URL（事项#292）';

COMMENT ON COLUMN public.contracts.sign_method IS '签署方式（Sprint3 L3）：offline_seal线下用印/electronic电子签';

COMMENT ON COLUMN public.contracts.esign_flow_id IS '电子签流程号（esign.Provider）';

COMMENT ON COLUMN public.contracts.esign_status IS '电子签状态：signing签署中/completed已完成';

COMMENT ON COLUMN public.contracts.signed_file_url IS '电子签完成后的签署文件URL';

COMMENT ON COLUMN public.contracts.archive_location IS '纸质归档位置（事项#296，档案柜编号）';

COMMENT ON COLUMN public.contracts.expiry_remind_stage IS '到期提醒阶段90/60/30（A8-06扫描幂等标记）';

COMMENT ON COLUMN public.contracts.renewal_opp_created IS '已自动创建续约商机（到期≤90天，A12-01幂等标记）';

COMMENT ON COLUMN public.contracts.renewal_task_created IS '已自动创建续约跟进任务（到期≤60天，A12-02幂等标记）';

CREATE TABLE public.cost_entries (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    budget_id character varying(64),
    entry_type character varying(32) DEFAULT 'planned'::character varying NOT NULL,
    cost_category character varying(32) DEFAULT 'labor'::character varying NOT NULL,
    description character varying(512) NOT NULL,
    amount numeric(14,2) DEFAULT 0 NOT NULL,
    period character varying(7),
    wbs_item_id character varying(64),
    work_hours numeric(10,2),
    hour_rate numeric(10,2),
    paid_to character varying(128),
    payment_date timestamp with time zone,
    receipt_url character varying(512),
    approved_by character varying(64),
    status character varying(32) DEFAULT 'pending'::character varying,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_cost_entries_budget_id_not_empty CHECK (((budget_id IS NULL) OR ((budget_id)::text <> ''::text))),
    CONSTRAINT chk_cost_entries_project_id_not_empty CHECK (((project_id)::text <> ''::text)),
    CONSTRAINT chk_cost_entries_wbs_item_id_not_empty CHECK (((wbs_item_id IS NULL) OR ((wbs_item_id)::text <> ''::text)))
);

COMMENT ON TABLE public.cost_entries IS '项目成本条目表：实际成本登记（cost_entries）';

COMMENT ON COLUMN public.cost_entries.id IS '主键ID';

COMMENT ON COLUMN public.cost_entries.project_id IS '项目ID';

COMMENT ON COLUMN public.cost_entries.budget_id IS '预算ID';

COMMENT ON COLUMN public.cost_entries.entry_type IS 'planned/actual';

COMMENT ON COLUMN public.cost_entries.cost_category IS 'labor/travel/procurement/other';

COMMENT ON COLUMN public.cost_entries.description IS '描述';

COMMENT ON COLUMN public.cost_entries.amount IS '金额';

COMMENT ON COLUMN public.cost_entries.period IS '期间(格式:YYYY-MM)';

COMMENT ON COLUMN public.cost_entries.wbs_item_id IS 'WBS条目ID';

COMMENT ON COLUMN public.cost_entries.work_hours IS '关联工时';

COMMENT ON COLUMN public.cost_entries.hour_rate IS '人力单价';

COMMENT ON COLUMN public.cost_entries.paid_to IS '收款方';

COMMENT ON COLUMN public.cost_entries.payment_date IS '回款日期';

COMMENT ON COLUMN public.cost_entries.receipt_url IS '回执链接';

COMMENT ON COLUMN public.cost_entries.approved_by IS '审批人';

COMMENT ON COLUMN public.cost_entries.status IS '状态';

COMMENT ON COLUMN public.cost_entries.created_at IS '创建时间';

COMMENT ON COLUMN public.cost_entries.updated_at IS '更新时间';

CREATE TABLE public.cost_estimations (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    quotation_id character varying(64),
    labor_cost numeric(12,2) DEFAULT 0,
    hardware_cost numeric(12,2) DEFAULT 0,
    software_cost numeric(12,2) DEFAULT 0,
    outsourcing numeric(12,2) DEFAULT 0,
    travel_cost numeric(12,2) DEFAULT 0,
    management_cost numeric(12,2) DEFAULT 0,
    risk_reserve numeric(12,2) DEFAULT 0,
    total_cost numeric(12,2) DEFAULT 0,
    profit_rate numeric(5,2),
    note text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_cost_estimations_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text)),
    CONSTRAINT chk_cost_estimations_quotation_id_not_empty CHECK (((quotation_id IS NULL) OR ((quotation_id)::text <> ''::text)))
);

COMMENT ON TABLE public.cost_estimations IS '成本测算表（cost_estimations）';

COMMENT ON COLUMN public.cost_estimations.id IS '主键ID';

COMMENT ON COLUMN public.cost_estimations.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.cost_estimations.quotation_id IS '报价单ID';

COMMENT ON COLUMN public.cost_estimations.labor_cost IS '人工成本';

COMMENT ON COLUMN public.cost_estimations.hardware_cost IS '硬件成本';

COMMENT ON COLUMN public.cost_estimations.software_cost IS '软件成本';

COMMENT ON COLUMN public.cost_estimations.outsourcing IS '外包';

COMMENT ON COLUMN public.cost_estimations.travel_cost IS '差旅成本';

COMMENT ON COLUMN public.cost_estimations.management_cost IS '管理成本';

COMMENT ON COLUMN public.cost_estimations.risk_reserve IS '风险预留金';

COMMENT ON COLUMN public.cost_estimations.total_cost IS '总计成本';

COMMENT ON COLUMN public.cost_estimations.profit_rate IS '利润率';

COMMENT ON COLUMN public.cost_estimations.note IS '备注';

COMMENT ON COLUMN public.cost_estimations.created_at IS '创建时间';

COMMENT ON COLUMN public.cost_estimations.updated_at IS '更新时间';

CREATE TABLE public.cross_sell_opportunities (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    product_line character varying(128),
    description text,
    estimated_amount numeric(14,2),
    status character varying(32) DEFAULT 'identified'::character varying,
    probability integer DEFAULT 30,
    owner_id character varying(64),
    source character varying(32),
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_cross_sell_opportunities_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_cross_sell_opportunities_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.cross_sell_opportunities IS '交叉销售商机表（cross_sell_opportunities）';

COMMENT ON COLUMN public.cross_sell_opportunities.id IS '主键ID';

COMMENT ON COLUMN public.cross_sell_opportunities.customer_id IS '客户ID';

COMMENT ON COLUMN public.cross_sell_opportunities.title IS '标题';

COMMENT ON COLUMN public.cross_sell_opportunities.product_line IS '推荐产品线';

COMMENT ON COLUMN public.cross_sell_opportunities.description IS '描述';

COMMENT ON COLUMN public.cross_sell_opportunities.estimated_amount IS '预计金额';

COMMENT ON COLUMN public.cross_sell_opportunities.status IS 'identified/contacted/qualified/quoted/won/lost';

COMMENT ON COLUMN public.cross_sell_opportunities.probability IS '赢率(百分比)';

COMMENT ON COLUMN public.cross_sell_opportunities.owner_id IS '负责人ID';

COMMENT ON COLUMN public.cross_sell_opportunities.source IS 'customer_request(客户主动)/proactive(主动推荐)/referral(转介绍)';

COMMENT ON COLUMN public.cross_sell_opportunities.remark IS '备注';

COMMENT ON COLUMN public.cross_sell_opportunities.created_at IS '创建时间';

COMMENT ON COLUMN public.cross_sell_opportunities.updated_at IS '更新时间';

CREATE TABLE public.customer_cares (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    customer_name character varying(256),
    contact_id character varying(64),
    contact_name character varying(128),
    care_type character varying(32) NOT NULL,
    title character varying(256) NOT NULL,
    description text,
    planned_date character varying(32) NOT NULL,
    completed_date character varying(32),
    status character varying(32) DEFAULT 'pending'::character varying,
    priority character varying(16) DEFAULT 'normal'::character varying,
    owner_id character varying(64),
    owner character varying(128),
    result text,
    feedback text,
    recurring_type character varying(16),
    recurring_rule character varying(128),
    remark text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_customer_cares_contact_id_not_empty CHECK (((contact_id IS NULL) OR ((contact_id)::text <> ''::text))),
    CONSTRAINT chk_customer_cares_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_customer_cares_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.customer_cares IS '客户关怀任务表：关怀活动计划与执行（customer_cares）';

COMMENT ON COLUMN public.customer_cares.id IS '主键ID';

COMMENT ON COLUMN public.customer_cares.customer_id IS '客户ID';

COMMENT ON COLUMN public.customer_cares.customer_name IS '客户名称';

COMMENT ON COLUMN public.customer_cares.contact_id IS '关联联系人';

COMMENT ON COLUMN public.customer_cares.contact_name IS '联系人姓名';

COMMENT ON COLUMN public.customer_cares.care_type IS 'festival/birthday/visit/event/anniversary/custom';

COMMENT ON COLUMN public.customer_cares.title IS '标题';

COMMENT ON COLUMN public.customer_cares.description IS '描述';

COMMENT ON COLUMN public.customer_cares.planned_date IS '计划日期';

COMMENT ON COLUMN public.customer_cares.completed_date IS '完成日期';

COMMENT ON COLUMN public.customer_cares.status IS 'pending/in_progress/completed/cancelled';

COMMENT ON COLUMN public.customer_cares.priority IS 'low/normal/high';

COMMENT ON COLUMN public.customer_cares.owner_id IS '负责人ID';

COMMENT ON COLUMN public.customer_cares.owner IS '负责人姓名';

COMMENT ON COLUMN public.customer_cares.result IS '执行结果';

COMMENT ON COLUMN public.customer_cares.feedback IS '客户反馈';

COMMENT ON COLUMN public.customer_cares.recurring_type IS 'none/yearly/monthly/weekly';

COMMENT ON COLUMN public.customer_cares.recurring_rule IS '例如 "每年春节前7天"';

COMMENT ON COLUMN public.customer_cares.remark IS '备注';

COMMENT ON COLUMN public.customer_cares.created_at IS '创建时间';

COMMENT ON COLUMN public.customer_cares.updated_at IS '更新时间';

CREATE TABLE public.customer_contacts (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    name character varying(128) DEFAULT ''::character varying NOT NULL,
    title character varying(128) DEFAULT ''::character varying,
    department character varying(128) DEFAULT ''::character varying,
    phone character varying(64) DEFAULT ''::character varying,
    email character varying(256) DEFAULT ''::character varying,
    wechat character varying(128) DEFAULT ''::character varying,
    birthday character varying(32) DEFAULT ''::character varying,
    role character varying(32) DEFAULT ''::character varying,
    roles_json jsonb DEFAULT '[]'::jsonb,
    stance character varying(16) DEFAULT ''::character varying,
    relation_depth character varying(16) DEFAULT ''::character varying,
    is_primary boolean DEFAULT false,
    reports_to character varying(128) DEFAULT ''::character varying,
    successor character varying(128) DEFAULT ''::character varying,
    is_key_contact boolean DEFAULT false,
    preferences text DEFAULT ''::text,
    interactions_json jsonb DEFAULT '[]'::jsonb,
    notes text DEFAULT ''::text,
    status character varying(16) DEFAULT 'active'::character varying,
    created_at character varying(32) DEFAULT ''::character varying,
    CONSTRAINT chk_customer_contacts_customer_id_not_empty CHECK (((customer_id)::text <> ''::text))
);

COMMENT ON TABLE public.customer_contacts IS '客户联系人（关系化，替代 customers.contacts JSONB 内嵌）';

CREATE TABLE public.customer_expansion_records (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    expansion_type character varying(32),
    target_entity character varying(256),
    description text,
    status character varying(32) DEFAULT 'identified'::character varying,
    contact_person character varying(128),
    estimated_value numeric(14,2),
    actual_value numeric(14,2),
    owner_id character varying(64),
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_customer_expansion_records_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_customer_expansion_records_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.customer_expansion_records IS '客户扩展记录表（customer_expansion_records）';

COMMENT ON COLUMN public.customer_expansion_records.id IS '主键ID';

COMMENT ON COLUMN public.customer_expansion_records.customer_id IS '客户ID';

COMMENT ON COLUMN public.customer_expansion_records.expansion_type IS 'department(部门扩展)/group(集团扩展)/subsidiary(子公司)/referral(转介绍)/reference(参考客户)';

COMMENT ON COLUMN public.customer_expansion_records.target_entity IS '扩展目标实体名称';

COMMENT ON COLUMN public.customer_expansion_records.description IS '描述';

COMMENT ON COLUMN public.customer_expansion_records.status IS 'identified/in_progress/completed/failed';

COMMENT ON COLUMN public.customer_expansion_records.contact_person IS '对接人';

COMMENT ON COLUMN public.customer_expansion_records.estimated_value IS '预计值';

COMMENT ON COLUMN public.customer_expansion_records.actual_value IS '实际值';

COMMENT ON COLUMN public.customer_expansion_records.owner_id IS '负责人ID';

COMMENT ON COLUMN public.customer_expansion_records.remark IS '备注';

COMMENT ON COLUMN public.customer_expansion_records.created_at IS '创建时间';

COMMENT ON COLUMN public.customer_expansion_records.updated_at IS '更新时间';

CREATE TABLE public.customer_follow_ups (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    date character varying(32) DEFAULT ''::character varying,
    type character varying(32) DEFAULT ''::character varying,
    content text DEFAULT ''::text,
    created_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_customer_follow_ups_customer_id_not_empty CHECK (((customer_id)::text <> ''::text))
);

COMMENT ON TABLE public.customer_follow_ups IS '客户跟进记录（关系化，替代 customers.follow_ups JSONB 内嵌）';

CREATE TABLE public.customer_invoice_profiles (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    tax_no character varying(64),
    bank character varying(256),
    account character varying(64),
    address character varying(512),
    phone character varying(64),
    is_default boolean DEFAULT false,
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_customer_invoice_profiles_customer_id_not_empty CHECK (((customer_id)::text <> ''::text))
);

COMMENT ON TABLE public.customer_invoice_profiles IS '客户开票信息库（事项#313）（customer_invoice_profiles）';

COMMENT ON COLUMN public.customer_invoice_profiles.id IS '主键ID';

COMMENT ON COLUMN public.customer_invoice_profiles.customer_id IS '客户ID';

COMMENT ON COLUMN public.customer_invoice_profiles.title IS '发票抬头';

COMMENT ON COLUMN public.customer_invoice_profiles.tax_no IS '税号';

COMMENT ON COLUMN public.customer_invoice_profiles.bank IS '开户银行';

COMMENT ON COLUMN public.customer_invoice_profiles.account IS '银行账号';

COMMENT ON COLUMN public.customer_invoice_profiles.address IS '注册地址';

COMMENT ON COLUMN public.customer_invoice_profiles.phone IS '注册电话';

COMMENT ON COLUMN public.customer_invoice_profiles.is_default IS '是否默认开票信息';

COMMENT ON COLUMN public.customer_invoice_profiles.remark IS '备注';

COMMENT ON COLUMN public.customer_invoice_profiles.created_at IS '创建时间';

COMMENT ON COLUMN public.customer_invoice_profiles.updated_at IS '更新时间';

CREATE TABLE public.customer_satisfaction_surveys (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    contract_id character varying(64),
    project_id character varying(64),
    survey_type character varying(32),
    survey_period character varying(16),
    nps_score integer,
    csat_score numeric(3,2),
    ces_score numeric(3,2),
    response_rate numeric(5,2),
    responses jsonb,
    summary text,
    action_items jsonb,
    conducted_by character varying(64),
    conducted_at date,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_customer_satisfaction_surveys_contract_id_not_empty CHECK (((contract_id IS NULL) OR ((contract_id)::text <> ''::text))),
    CONSTRAINT chk_customer_satisfaction_surveys_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_customer_satisfaction_surveys_project_id_not_empty CHECK (((project_id IS NULL) OR ((project_id)::text <> ''::text)))
);

COMMENT ON TABLE public.customer_satisfaction_surveys IS '客户满意度调查表（customer_satisfaction_surveys）';

COMMENT ON COLUMN public.customer_satisfaction_surveys.id IS '主键ID';

COMMENT ON COLUMN public.customer_satisfaction_surveys.customer_id IS '客户ID';

COMMENT ON COLUMN public.customer_satisfaction_surveys.contract_id IS '合同ID';

COMMENT ON COLUMN public.customer_satisfaction_surveys.project_id IS '项目ID';

COMMENT ON COLUMN public.customer_satisfaction_surveys.survey_type IS 'nps(净推荐值)/csat(满意度)/ces(费力指数)/qbr(季度回顾)';

COMMENT ON COLUMN public.customer_satisfaction_surveys.survey_period IS 'Q1/Q2/Q3/Q4/2026/等';

COMMENT ON COLUMN public.customer_satisfaction_surveys.nps_score IS 'NPS分数 -100~100';

COMMENT ON COLUMN public.customer_satisfaction_surveys.csat_score IS 'CSAT满意度评分(1-5)';

COMMENT ON COLUMN public.customer_satisfaction_surveys.ces_score IS 'CES费力度评分(1-7)';

COMMENT ON COLUMN public.customer_satisfaction_surveys.response_rate IS '回收率%';

COMMENT ON COLUMN public.customer_satisfaction_surveys.responses IS '回复明细数组';

COMMENT ON COLUMN public.customer_satisfaction_surveys.summary IS '调研总结';

COMMENT ON COLUMN public.customer_satisfaction_surveys.action_items IS '改进行动项';

COMMENT ON COLUMN public.customer_satisfaction_surveys.conducted_by IS '执行人';

COMMENT ON COLUMN public.customer_satisfaction_surveys.conducted_at IS '执行时间';

COMMENT ON COLUMN public.customer_satisfaction_surveys.created_at IS '创建时间';

COMMENT ON COLUMN public.customer_satisfaction_surveys.updated_at IS '更新时间';

CREATE TABLE public.customer_segments (
    id character varying(64) NOT NULL,
    name character varying(128) NOT NULL,
    description text,
    rules jsonb DEFAULT '[]'::jsonb,
    member_count integer DEFAULT 0,
    strategy text,
    created_by character varying(64),
    created_by_name character varying(128),
    created_at character varying(32),
    updated_at character varying(32)
);

COMMENT ON TABLE public.customer_segments IS '客户分群表：分群规则定义与成员统计（customer_segments）';

COMMENT ON COLUMN public.customer_segments.id IS '主键ID';

COMMENT ON COLUMN public.customer_segments.name IS '分群名称';

COMMENT ON COLUMN public.customer_segments.description IS '分群描述';

COMMENT ON COLUMN public.customer_segments.rules IS '分群规则(JSON): [{field,op,value}]，field=industry/tier/lifecycle_stage/health_score/tags/level';

COMMENT ON COLUMN public.customer_segments.member_count IS '最近求值的成员数';

COMMENT ON COLUMN public.customer_segments.strategy IS '分群策略（差异化服务/营销）';

COMMENT ON COLUMN public.customer_segments.created_by IS '创建人ID';

COMMENT ON COLUMN public.customer_segments.created_by_name IS '创建人姓名';

COMMENT ON COLUMN public.customer_segments.created_at IS '创建时间';

COMMENT ON COLUMN public.customer_segments.updated_at IS '更新时间';

CREATE TABLE public.customer_team_members (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    user_id character varying(64) NOT NULL,
    user_name character varying(128),
    role character varying(32) NOT NULL,
    joined_at character varying(32),
    created_at character varying(32),
    CONSTRAINT chk_customer_team_members_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_customer_team_members_user_id_not_empty CHECK (((user_id)::text <> ''::text))
);

COMMENT ON TABLE public.customer_team_members IS '客户团队成员表：战略/重点客户跨职能团队（customer_team_members）';

COMMENT ON COLUMN public.customer_team_members.id IS '主键ID';

COMMENT ON COLUMN public.customer_team_members.customer_id IS '客户ID';

COMMENT ON COLUMN public.customer_team_members.user_id IS '成员用户ID';

COMMENT ON COLUMN public.customer_team_members.user_name IS '成员姓名';

COMMENT ON COLUMN public.customer_team_members.role IS '团队角色: sales/presales/delivery/customer_success';

COMMENT ON COLUMN public.customer_team_members.joined_at IS '加入时间';

COMMENT ON COLUMN public.customer_team_members.created_at IS '创建时间';

CREATE TABLE public.customers (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    type character varying(32),
    industry character varying(128),
    industry_sub character varying(128),
    region character varying(64),
    owner character varying(128),
    owner_id character varying(64),
    level character varying(16),
    tier character varying(16),
    website character varying(512),
    phone character varying(32),
    source character varying(128),
    credit_code character varying(32),
    legal_person character varying(64),
    registered_capital character varying(64),
    establish_date character varying(32),
    reg_status character varying(16),
    reg_source character varying(16),
    health_score integer DEFAULT 0,
    completeness integer DEFAULT 0,
    lifecycle_stage character varying(16),
    tags jsonb DEFAULT '[]'::jsonb,
    completed_fields jsonb DEFAULT '[]'::jsonb,
    merge_source_id character varying(64),
    merged_at character varying(32),
    contacts jsonb DEFAULT '[]'::jsonb,
    follow_ups jsonb DEFAULT '[]'::jsonb,
    cust_number character varying(32),
    departments jsonb DEFAULT '[]'::jsonb,
    business_insight jsonb DEFAULT '{}'::jsonb,
    contact_relations jsonb DEFAULT '[]'::jsonb,
    clv_value numeric(14,2) DEFAULT 0,
    clv_level character varying(8),
    churn_risk character varying(8) DEFAULT 'none'::character varying,
    churn_signals jsonb DEFAULT '[]'::jsonb,
    health_alerted_at character varying(32),
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    merged_into_id character varying(64),
    status character varying(16) DEFAULT 'active'::character varying,
    created_at_tstz timestamp with time zone DEFAULT now(),
    updated_at_tstz timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_customers_merged_not_empty CHECK (((merged_into_id IS NULL) OR ((merged_into_id)::text <> ''::text))),
    CONSTRAINT chk_customers_owner_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.customers IS '客户主数据表：客户档案与工商信息（customers）';

COMMENT ON COLUMN public.customers.id IS '主键ID';

COMMENT ON COLUMN public.customers.name IS '名称';

COMMENT ON COLUMN public.customers.type IS '类型';

COMMENT ON COLUMN public.customers.industry IS '行业';

COMMENT ON COLUMN public.customers.industry_sub IS '二级行业';

COMMENT ON COLUMN public.customers.region IS '区域';

COMMENT ON COLUMN public.customers.owner IS '负责人姓名';

COMMENT ON COLUMN public.customers.owner_id IS '负责人ID';

COMMENT ON COLUMN public.customers.level IS 'A/B/C/D strategic/key/normal/small';

COMMENT ON COLUMN public.customers.tier IS '客户层级：strategic/key/normal/small';

COMMENT ON COLUMN public.customers.website IS '官网';

COMMENT ON COLUMN public.customers.phone IS '联系电话';

COMMENT ON COLUMN public.customers.source IS '客户来源（从线索转化时记录）';

COMMENT ON COLUMN public.customers.credit_code IS '统一社会信用代码（工商补全）';

COMMENT ON COLUMN public.customers.legal_person IS '法定代表人';

COMMENT ON COLUMN public.customers.registered_capital IS '注册资本';

COMMENT ON COLUMN public.customers.establish_date IS '成立日期';

COMMENT ON COLUMN public.customers.reg_status IS '经营状态：存续/注销等';

COMMENT ON COLUMN public.customers.reg_source IS '补全来源：dictionary/rule/manual';

COMMENT ON COLUMN public.customers.health_score IS '健康度评分';

COMMENT ON COLUMN public.customers.completeness IS '档案完善度0-100';

COMMENT ON COLUMN public.customers.lifecycle_stage IS '生命周期：potential/new/growth/mature/decline/lost';

COMMENT ON COLUMN public.customers.tags IS '标签列表(JSON)';

COMMENT ON COLUMN public.customers.completed_fields IS '已补全字段列表(JSON)';

COMMENT ON COLUMN public.customers.merge_source_id IS '合并来源客户ID';

COMMENT ON COLUMN public.customers.merged_at IS '合并时间';

COMMENT ON COLUMN public.customers.contacts IS '联系人列表(JSON)';

COMMENT ON COLUMN public.customers.follow_ups IS '跟进记录(JSON)';

COMMENT ON COLUMN public.customers.cust_number IS '客户编号 CUS-YYYYMMDD-XXX';

COMMENT ON COLUMN public.customers.departments IS '组织架构部门树(JSON): [{id,name,parent_id,key_contacts}]';

COMMENT ON COLUMN public.customers.business_insight IS '业务理解(JSON): 业务模式/痛点/目标/匹配度';

COMMENT ON COLUMN public.customers.contact_relations IS '联系人关系边(JSON): [{from,to,type,note}]';

COMMENT ON COLUMN public.customers.clv_value IS '客户终身价值CLV';

COMMENT ON COLUMN public.customers.clv_level IS '价值分层: high/mid/low';

COMMENT ON COLUMN public.customers.churn_risk IS '流失风险: none/yellow/red';

COMMENT ON COLUMN public.customers.churn_signals IS '已触发流失信号列表(JSON)';

COMMENT ON COLUMN public.customers.health_alerted_at IS '最近健康度预警时间（7天窗口幂等，A11-05）';

COMMENT ON COLUMN public.customers.created_at IS '创建时间';

COMMENT ON COLUMN public.customers.updated_at IS '更新时间';

CREATE TABLE public.demos (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    demo_type character varying(32) DEFAULT 'first'::character varying,
    environment character varying(256),
    script_outline text,
    rehearsed boolean DEFAULT false,
    rehearsal_note text,
    scheduled_at character varying(32),
    participants jsonb DEFAULT '[]'::jsonb,
    status character varying(16) DEFAULT 'planned'::character varying,
    effect_rating character varying(8),
    feedbacks jsonb DEFAULT '[]'::jsonb,
    follow_up text,
    created_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32),
    deployed_at character varying(32),
    env_expire_at character varying(32),
    env_status character varying(16),
    env_url character varying(256),
    recycled_at character varying(32),
    CONSTRAINT chk_demos_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

COMMENT ON TABLE public.demos IS '产品演示表：演示准备/彩排/执行/反馈（事项#146-#152）（demos）';

COMMENT ON COLUMN public.demos.id IS '主键ID';

COMMENT ON COLUMN public.demos.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.demos.title IS '演示标题';

COMMENT ON COLUMN public.demos.demo_type IS '演示类型: first首次/second二次';

COMMENT ON COLUMN public.demos.environment IS '演示环境说明';

COMMENT ON COLUMN public.demos.script_outline IS '演示脚本大纲';

COMMENT ON COLUMN public.demos.rehearsed IS '是否已彩排';

COMMENT ON COLUMN public.demos.rehearsal_note IS '彩排记录与问题';

COMMENT ON COLUMN public.demos.scheduled_at IS '演示时间';

COMMENT ON COLUMN public.demos.participants IS '参与人列表(JSON)';

COMMENT ON COLUMN public.demos.status IS '状态: planned已计划/rehearsing彩排中/completed已完成/cancelled已取消';

COMMENT ON COLUMN public.demos.effect_rating IS '演示效果评估: high/medium/low';

COMMENT ON COLUMN public.demos.feedbacks IS '客户反馈(JSON数组: dimension/score/comment/collected_at)';

COMMENT ON COLUMN public.demos.follow_up IS '后续跟进事项';

COMMENT ON COLUMN public.demos.created_by IS '创建人';

COMMENT ON COLUMN public.demos.created_at IS '创建时间';

COMMENT ON COLUMN public.demos.updated_at IS '更新时间';

CREATE TABLE public.departments (
    id character varying(64) NOT NULL,
    name character varying(100) NOT NULL,
    parent_id character varying(64),
    manager_id character varying(64),
    created_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_departments_manager_id_not_empty CHECK (((manager_id IS NULL) OR ((manager_id)::text <> ''::text))),
    CONSTRAINT chk_departments_parent_id_not_empty CHECK (((parent_id IS NULL) OR ((parent_id)::text <> ''::text)))
);

COMMENT ON TABLE public.departments IS '部门表：组织架构，DEPT 数据范围的过滤依据（departments）';

COMMENT ON COLUMN public.departments.id IS '主键ID';

COMMENT ON COLUMN public.departments.name IS '部门名称';

COMMENT ON COLUMN public.departments.parent_id IS '上级部门ID';

COMMENT ON COLUMN public.departments.manager_id IS '部门负责人用户ID';

COMMENT ON COLUMN public.departments.created_at IS '创建时间';

CREATE TABLE public.deployment_records (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    version character varying(64) NOT NULL,
    environment character varying(32),
    deploy_type character varying(32),
    description text,
    deploy_plan text,
    rollback_plan text,
    checklist jsonb,
    status character varying(32) DEFAULT 'planned'::character varying,
    deployed_by character varying(64),
    deployed_at timestamp with time zone,
    verified_by character varying(64),
    verified_at timestamp with time zone,
    issues_encountered text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_deployment_records_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.deployment_records IS '部署记录表（deployment_records）';

COMMENT ON COLUMN public.deployment_records.id IS '主键ID';

COMMENT ON COLUMN public.deployment_records.project_id IS '项目ID';

COMMENT ON COLUMN public.deployment_records.version IS '部署版本号';

COMMENT ON COLUMN public.deployment_records.environment IS 'dev(开发)/staging(预发布)/production(生产)';

COMMENT ON COLUMN public.deployment_records.deploy_type IS 'initial(首次部署)/update(更新)/rollback(回滚)/hotfix(热修复)';

COMMENT ON COLUMN public.deployment_records.description IS '描述';

COMMENT ON COLUMN public.deployment_records.deploy_plan IS '部署方案';

COMMENT ON COLUMN public.deployment_records.rollback_plan IS '回滚方案';

COMMENT ON COLUMN public.deployment_records.checklist IS '部署检查清单';

COMMENT ON COLUMN public.deployment_records.status IS 'planned/in_progress/completed/failed/rolled_back';

COMMENT ON COLUMN public.deployment_records.deployed_by IS '部署操作人';

COMMENT ON COLUMN public.deployment_records.deployed_at IS '部署时间';

COMMENT ON COLUMN public.deployment_records.verified_by IS '验证操作人';

COMMENT ON COLUMN public.deployment_records.verified_at IS '验证时间';

COMMENT ON COLUMN public.deployment_records.issues_encountered IS '问题遇到';

COMMENT ON COLUMN public.deployment_records.created_at IS '创建时间';

COMMENT ON COLUMN public.deployment_records.updated_at IS '更新时间';

CREATE TABLE public.directory_entries (
    id character varying(64) NOT NULL,
    directory_id character varying(64) NOT NULL,
    company_name character varying(256) NOT NULL,
    contact_name character varying(128),
    phone character varying(32),
    email character varying(256),
    region character varying(64),
    industry character varying(128),
    remark character varying(512),
    converted_lead_id character varying(64),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_directory_entries_converted_lead_id_not_empty CHECK (((converted_lead_id IS NULL) OR ((converted_lead_id)::text <> ''::text)))
);

COMMENT ON TABLE public.directory_entries IS '名录条目表：名录内单位清单，可一键转线索（#9/#14）';

COMMENT ON COLUMN public.directory_entries.converted_lead_id IS '已转线索ID（空表示未转）';

CREATE TABLE public.document_templates (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    doc_category character varying(64) NOT NULL,
    description text,
    content_template text,
    file_template_url character varying(512),
    tags jsonb DEFAULT '[]'::jsonb,
    usage_count integer DEFAULT 0,
    is_builtin boolean DEFAULT false,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);

COMMENT ON TABLE public.document_templates IS '文档模板表（document_templates）';

COMMENT ON COLUMN public.document_templates.id IS '主键ID';

COMMENT ON COLUMN public.document_templates.name IS '名称';

COMMENT ON COLUMN public.document_templates.doc_category IS '文档分类';

COMMENT ON COLUMN public.document_templates.description IS '描述';

COMMENT ON COLUMN public.document_templates.content_template IS '内容模板(Markdown)';

COMMENT ON COLUMN public.document_templates.file_template_url IS '文件模板下载URL';

COMMENT ON COLUMN public.document_templates.tags IS '标签列表(JSON)';

COMMENT ON COLUMN public.document_templates.usage_count IS '使用次数';

COMMENT ON COLUMN public.document_templates.is_builtin IS '系统内置模板';

COMMENT ON COLUMN public.document_templates.created_at IS '创建时间';

COMMENT ON COLUMN public.document_templates.updated_at IS '更新时间';

CREATE TABLE public.dunning_records (
    id character varying(64) NOT NULL,
    contract_id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    payment_plan_id character varying(64),
    ar_id character varying(64),
    stage character varying(16) NOT NULL,
    method character varying(32),
    overdue_amount numeric(14,2),
    overdue_days integer,
    contact_person character varying(128),
    content text,
    result character varying(32),
    promised_date date,
    next_step text,
    operator_id character varying(64),
    operator_name character varying(128),
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_dunning_records_ar_id_not_empty CHECK (((ar_id IS NULL) OR ((ar_id)::text <> ''::text))),
    CONSTRAINT chk_dunning_records_contract_id_not_empty CHECK (((contract_id)::text <> ''::text)),
    CONSTRAINT chk_dunning_records_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_dunning_records_operator_id_not_empty CHECK (((operator_id IS NULL) OR ((operator_id)::text <> ''::text))),
    CONSTRAINT chk_dunning_records_payment_plan_id_not_empty CHECK (((payment_plan_id IS NULL) OR ((payment_plan_id)::text <> ''::text)))
);

COMMENT ON TABLE public.dunning_records IS '催收记录表：催收分级/效果跟踪（事项#326-327）（dunning_records）';

COMMENT ON COLUMN public.dunning_records.id IS '主键ID';

COMMENT ON COLUMN public.dunning_records.contract_id IS '合同ID';

COMMENT ON COLUMN public.dunning_records.customer_id IS '客户ID';

COMMENT ON COLUMN public.dunning_records.payment_plan_id IS '关联回款计划期次ID';

COMMENT ON COLUMN public.dunning_records.ar_id IS '关联应收记录ID';

COMMENT ON COLUMN public.dunning_records.stage IS '催收级别 L1启动/L2加急/L3升级管理层/L4疑似坏账';

COMMENT ON COLUMN public.dunning_records.method IS 'phone(电话)/email(邮件)/letter(函件)/visit(上门)/system(系统自动)';

COMMENT ON COLUMN public.dunning_records.overdue_amount IS '催收时逾期金额';

COMMENT ON COLUMN public.dunning_records.overdue_days IS '催收时逾期天数';

COMMENT ON COLUMN public.dunning_records.contact_person IS '催收联系人';

COMMENT ON COLUMN public.dunning_records.content IS '催收内容/函件摘要';

COMMENT ON COLUMN public.dunning_records.result IS 'promised(承诺回款)/disputed(争议)/unreachable(失联)/paid(已回款)/other';

COMMENT ON COLUMN public.dunning_records.promised_date IS '承诺回款日期';

COMMENT ON COLUMN public.dunning_records.next_step IS '下一步计划';

COMMENT ON COLUMN public.dunning_records.operator_id IS '操作人ID';

COMMENT ON COLUMN public.dunning_records.operator_name IS '操作人姓名';

COMMENT ON COLUMN public.dunning_records.created_at IS '创建时间';

COMMENT ON COLUMN public.dunning_records.updated_at IS '更新时间';

CREATE TABLE public.edm_campaigns (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    template_id character varying(64),
    subject character varying(512),
    content text,
    target_scope character varying(32) DEFAULT 'all'::character varying,
    status character varying(16) DEFAULT 'draft'::character varying,
    total_count integer DEFAULT 0,
    delivered_count integer DEFAULT 0,
    open_count integer DEFAULT 0,
    unsubscribe_count integer DEFAULT 0,
    sent_at character varying(32),
    created_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32)
);

CREATE TABLE public.edm_open_logs (
    id character varying(64) NOT NULL,
    campaign_id character varying(64),
    to_addr character varying(256),
    lead_id character varying(64),
    opened_at character varying(32),
    CONSTRAINT chk_edm_open_logs_campaign_id_not_empty CHECK (((campaign_id IS NULL) OR ((campaign_id)::text <> ''::text))),
    CONSTRAINT chk_edm_open_logs_lead_id_not_empty CHECK (((lead_id IS NULL) OR ((lead_id)::text <> ''::text)))
);

CREATE TABLE public.email_templates (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    subject character varying(512),
    content text,
    category character varying(64),
    created_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32)
);

CREATE TABLE public.event_invitations (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    customer_name character varying(128) DEFAULT ''::character varying,
    contact_id character varying(64),
    contact_name character varying(64) DEFAULT ''::character varying,
    event_name character varying(128) NOT NULL,
    event_type character varying(32) DEFAULT 'salon'::character varying,
    event_date character varying(32) DEFAULT ''::character varying,
    location character varying(255) DEFAULT ''::character varying,
    status character varying(16) DEFAULT 'invited'::character varying,
    invited_by character varying(64) DEFAULT ''::character varying,
    remark character varying(255) DEFAULT ''::character varying,
    created_at character varying(32) DEFAULT ''::character varying,
    CONSTRAINT chk_event_invitations_contact_id_not_empty CHECK (((contact_id IS NULL) OR ((contact_id)::text <> ''::text))),
    CONSTRAINT chk_event_invitations_customer_id_not_empty CHECK (((customer_id)::text <> ''::text))
);

CREATE TABLE public.executive_visits (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    customer_name character varying(128) DEFAULT ''::character varying,
    our_executive character varying(64) DEFAULT ''::character varying,
    our_executive_title character varying(64) DEFAULT ''::character varying,
    their_executive character varying(64) DEFAULT ''::character varying,
    their_executive_title character varying(64) DEFAULT ''::character varying,
    visit_type character varying(32) DEFAULT 'visit'::character varying,
    purpose character varying(255) DEFAULT ''::character varying,
    visit_date character varying(32) DEFAULT ''::character varying,
    outcome text DEFAULT ''::text,
    follow_action character varying(255) DEFAULT ''::character varying,
    status character varying(16) DEFAULT 'planned'::character varying,
    notes text DEFAULT ''::text,
    created_by character varying(64) DEFAULT ''::character varying,
    created_at character varying(32) DEFAULT ''::character varying,
    CONSTRAINT chk_executive_visits_customer_id_not_empty CHECK (((customer_id)::text <> ''::text))
);

CREATE TABLE public.field_policies (
    id character varying(64) NOT NULL,
    module character varying(50) NOT NULL,
    field_name character varying(100) NOT NULL,
    role_id character varying(64) NOT NULL,
    policy character varying(20) NOT NULL,
    mask_rule character varying(50),
    created_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_field_policies_role_id_not_empty CHECK (((role_id)::text <> ''::text))
);

COMMENT ON TABLE public.field_policies IS '字段权限策略表：模块+字段×角色的可见性与脱敏规则（field_policies）';

COMMENT ON COLUMN public.field_policies.id IS '主键（fp-<module>-<field>-<role>）';

COMMENT ON COLUMN public.field_policies.module IS '模块：customer/quotation/contract/payment';

COMMENT ON COLUMN public.field_policies.field_name IS '字段名：phone/email/cost/margin/penalty_terms/bank_account';

COMMENT ON COLUMN public.field_policies.role_id IS '角色ID（roles.id）';

COMMENT ON COLUMN public.field_policies.policy IS '策略：VISIBLE 明文 / MASKED 脱敏 / HIDDEN 隐藏';

COMMENT ON COLUMN public.field_policies.mask_rule IS '脱敏规则：phone/email/amount/bank_card/text';

COMMENT ON COLUMN public.field_policies.created_at IS '创建时间';

CREATE TABLE public.gate_conditions (
    id character varying(64) NOT NULL,
    gate_id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    description text NOT NULL,
    owner_id character varying(64) NOT NULL,
    due_date date NOT NULL,
    status character varying(16) DEFAULT 'open'::character varying,
    evidence_attachment_id character varying(64),
    resolved_at timestamp with time zone,
    resolved_by character varying(64),
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_gate_conditions_status CHECK (((status)::text = ANY ((ARRAY['open'::character varying, 'in_progress'::character varying, 'done'::character varying, 'overdue'::character varying, 'waived'::character varying])::text[])))
);

COMMENT ON TABLE public.gate_conditions IS '阶段门有条件通过的整改行动项（PL1）';

COMMENT ON COLUMN public.gate_conditions.status IS 'open待处理/in_progress处理中/done已完成/overdue已逾期/waived已豁免';

CREATE TABLE public.health_score_configs (
    id character varying(64) NOT NULL,
    completeness_weight integer DEFAULT 20,
    follow_up_weight integer DEFAULT 30,
    activity_weight integer DEFAULT 30,
    opportunity_weight integer DEFAULT 20,
    follow_up_thresholds character varying(128) DEFAULT '7,14,30,60'::character varying,
    activity_thresholds character varying(128) DEFAULT '10,5,2'::character varying,
    updated_at character varying(32)
);

COMMENT ON TABLE public.health_score_configs IS '客户健康度评分权重配置';

CREATE TABLE public.incident_reports (
    id character varying(64) NOT NULL,
    ticket_id character varying(64),
    project_id character varying(64),
    customer_id character varying(64),
    title character varying(256) NOT NULL,
    incident_type character varying(32),
    severity character varying(16),
    detected_at timestamp with time zone NOT NULL,
    resolved_at timestamp with time zone,
    downtime_duration_min integer,
    affected_users integer,
    root_cause text,
    impact_analysis text,
    resolution text,
    preventive_actions text,
    postmortem text,
    status character varying(32) DEFAULT 'investigating'::character varying,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_incident_reports_customer_id_not_empty CHECK (((customer_id IS NULL) OR ((customer_id)::text <> ''::text))),
    CONSTRAINT chk_incident_reports_project_id_not_empty CHECK (((project_id IS NULL) OR ((project_id)::text <> ''::text))),
    CONSTRAINT chk_incident_reports_ticket_id_not_empty CHECK (((ticket_id IS NULL) OR ((ticket_id)::text <> ''::text)))
);

COMMENT ON TABLE public.incident_reports IS '故障报告表（incident_reports）';

COMMENT ON COLUMN public.incident_reports.id IS '主键ID';

COMMENT ON COLUMN public.incident_reports.ticket_id IS '关联工单';

COMMENT ON COLUMN public.incident_reports.project_id IS '项目ID';

COMMENT ON COLUMN public.incident_reports.customer_id IS '客户ID';

COMMENT ON COLUMN public.incident_reports.title IS '标题';

COMMENT ON COLUMN public.incident_reports.incident_type IS 'system_down(系统宕机)/data_loss(数据丢失)/security(安全)/performance(性能)/function_error(功能错误)';

COMMENT ON COLUMN public.incident_reports.severity IS 'P0(严重)/P1(高)/P2(中)/P3(低)';

COMMENT ON COLUMN public.incident_reports.detected_at IS '发现时间';

COMMENT ON COLUMN public.incident_reports.resolved_at IS '解决时间';

COMMENT ON COLUMN public.incident_reports.downtime_duration_min IS '停机时长(分钟)';

COMMENT ON COLUMN public.incident_reports.affected_users IS '影响用户数';

COMMENT ON COLUMN public.incident_reports.root_cause IS '根因分析';

COMMENT ON COLUMN public.incident_reports.impact_analysis IS '影响分析';

COMMENT ON COLUMN public.incident_reports.resolution IS '解决方案';

COMMENT ON COLUMN public.incident_reports.preventive_actions IS '预防措施';

COMMENT ON COLUMN public.incident_reports.postmortem IS '复盘总结';

COMMENT ON COLUMN public.incident_reports.status IS 'investigating/resolved/postmortem/closed';

COMMENT ON COLUMN public.incident_reports.created_at IS '创建时间';

COMMENT ON COLUMN public.incident_reports.updated_at IS '更新时间';

CREATE TABLE public.industry_tree (
    id character varying(64) NOT NULL,
    name character varying(64) NOT NULL,
    parent_id character varying(64),
    level integer DEFAULT 1,
    code character varying(32) DEFAULT ''::character varying,
    sort integer DEFAULT 0,
    customer_count integer DEFAULT 0,
    created_at character varying(32) DEFAULT ''::character varying,
    CONSTRAINT chk_industry_tree_parent_id_not_empty CHECK (((parent_id IS NULL) OR ((parent_id)::text <> ''::text)))
);

CREATE TABLE public.invoices (
    id character varying(64) NOT NULL,
    invoice_number character varying(64) NOT NULL,
    contract_id character varying(64),
    customer_id character varying(64) NOT NULL,
    order_id character varying(64),
    payment_plan_id character varying(64),
    invoice_type character varying(32),
    amount numeric(14,2) NOT NULL,
    tax_rate numeric(5,2) DEFAULT 13.00,
    tax_amount numeric(14,2),
    total_with_tax numeric(14,2),
    buyer_name character varying(256),
    buyer_tax_no character varying(64),
    buyer_address character varying(512),
    buyer_bank character varying(256),
    buyer_account character varying(64),
    issue_date date,
    status character varying(32) DEFAULT 'draft'::character varying,
    applicant_id character varying(64),
    approver_id character varying(64),
    mailing_address character varying(512),
    tracking_no character varying(128),
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_invoices_applicant_not_empty CHECK (((applicant_id IS NULL) OR ((applicant_id)::text <> ''::text))),
    CONSTRAINT chk_invoices_approver_not_empty CHECK (((approver_id IS NULL) OR ((approver_id)::text <> ''::text))),
    CONSTRAINT chk_invoices_contract_not_empty CHECK (((contract_id IS NULL) OR ((contract_id)::text <> ''::text))),
    CONSTRAINT chk_invoices_order_not_empty CHECK (((order_id IS NULL) OR ((order_id)::text <> ''::text))),
    CONSTRAINT chk_invoices_payment_plan_not_empty CHECK (((payment_plan_id IS NULL) OR ((payment_plan_id)::text <> ''::text)))
);

COMMENT ON TABLE public.invoices IS '发票表：开票申请与发票信息（invoices）';

COMMENT ON COLUMN public.invoices.id IS '主键ID';

COMMENT ON COLUMN public.invoices.invoice_number IS '发票编号';

COMMENT ON COLUMN public.invoices.contract_id IS '合同ID';

COMMENT ON COLUMN public.invoices.customer_id IS '客户ID';

COMMENT ON COLUMN public.invoices.order_id IS '订单ID';

COMMENT ON COLUMN public.invoices.payment_plan_id IS '关联回款计划';

COMMENT ON COLUMN public.invoices.invoice_type IS 'special(增值税专票)/common(增值税普票)/electronic(电子发票)';

COMMENT ON COLUMN public.invoices.amount IS '金额';

COMMENT ON COLUMN public.invoices.tax_rate IS '税率%';

COMMENT ON COLUMN public.invoices.tax_amount IS '税金额';

COMMENT ON COLUMN public.invoices.total_with_tax IS '总计带税';

COMMENT ON COLUMN public.invoices.buyer_name IS '购方名称';

COMMENT ON COLUMN public.invoices.buyer_tax_no IS '购方税号';

COMMENT ON COLUMN public.invoices.buyer_address IS '采购方地址';

COMMENT ON COLUMN public.invoices.buyer_bank IS '采购方银行';

COMMENT ON COLUMN public.invoices.buyer_account IS '采购方账户';

COMMENT ON COLUMN public.invoices.issue_date IS '问题日期';

COMMENT ON COLUMN public.invoices.status IS 'draft/approved/issued/sent/received/voided/red_flushed';

COMMENT ON COLUMN public.invoices.applicant_id IS '申请人ID';

COMMENT ON COLUMN public.invoices.approver_id IS '审批人ID';

COMMENT ON COLUMN public.invoices.mailing_address IS '邮寄地址';

COMMENT ON COLUMN public.invoices.tracking_no IS '快递单号';

COMMENT ON COLUMN public.invoices.remark IS '备注';

COMMENT ON COLUMN public.invoices.created_at IS '创建时间';

COMMENT ON COLUMN public.invoices.updated_at IS '更新时间';

CREATE TABLE public.knowledge_base_articles (
    id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    category character varying(64),
    content text NOT NULL,
    tags jsonb,
    related_product character varying(256),
    related_ticket_ids jsonb,
    author_id character varying(64),
    view_count integer DEFAULT 0,
    helpful_count integer DEFAULT 0,
    unhelpful_count integer DEFAULT 0,
    status character varying(32) DEFAULT 'draft'::character varying,
    published_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);

COMMENT ON TABLE public.knowledge_base_articles IS '知识库文章表（knowledge_base_articles）';

COMMENT ON COLUMN public.knowledge_base_articles.id IS '主键ID';

COMMENT ON COLUMN public.knowledge_base_articles.title IS '标题';

COMMENT ON COLUMN public.knowledge_base_articles.category IS 'faq(常见问题)/troubleshooting(故障排查)/guide(操作指南)/best_practice(最佳实践)/case_study(案例)';

COMMENT ON COLUMN public.knowledge_base_articles.content IS '内容';

COMMENT ON COLUMN public.knowledge_base_articles.tags IS '标签数组';

COMMENT ON COLUMN public.knowledge_base_articles.related_product IS '关联产品';

COMMENT ON COLUMN public.knowledge_base_articles.related_ticket_ids IS '关联工单';

COMMENT ON COLUMN public.knowledge_base_articles.author_id IS '作者ID';

COMMENT ON COLUMN public.knowledge_base_articles.view_count IS '视图计数';

COMMENT ON COLUMN public.knowledge_base_articles.helpful_count IS '有帮助计数';

COMMENT ON COLUMN public.knowledge_base_articles.unhelpful_count IS '无帮助计数';

COMMENT ON COLUMN public.knowledge_base_articles.status IS 'draft/published/archived';

COMMENT ON COLUMN public.knowledge_base_articles.published_at IS '已发布时间';

COMMENT ON COLUMN public.knowledge_base_articles.created_at IS '创建时间';

COMMENT ON COLUMN public.knowledge_base_articles.updated_at IS '更新时间';

CREATE TABLE public.landing_pages (
    id character varying(64) NOT NULL,
    campaign_id character varying(64),
    name character varying(256) NOT NULL,
    url character varying(512),
    form_fields character varying(512),
    status character varying(16) DEFAULT 'active'::character varying,
    visit_count integer DEFAULT 0,
    submit_count integer DEFAULT 0,
    lead_count integer DEFAULT 0,
    created_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_landing_pages_campaign_id_not_empty CHECK (((campaign_id IS NULL) OR ((campaign_id)::text <> ''::text)))
);

CREATE TABLE public.landing_submissions (
    id character varying(64) NOT NULL,
    page_id character varying(64),
    company_name character varying(256),
    contact_name character varying(128),
    phone character varying(32),
    email character varying(256),
    utm_source character varying(128),
    converted_lead_id character varying(64),
    created_at character varying(32),
    CONSTRAINT chk_landing_submissions_converted_lead_id_not_empty CHECK (((converted_lead_id IS NULL) OR ((converted_lead_id)::text <> ''::text))),
    CONSTRAINT chk_landing_submissions_page_id_not_empty CHECK (((page_id IS NULL) OR ((page_id)::text <> ''::text)))
);

CREATE TABLE public.lead_assign_rules (
    id character varying(64) NOT NULL,
    name character varying(128) NOT NULL,
    type character varying(32) NOT NULL,
    match_config text DEFAULT '{}'::text,
    user_ids text DEFAULT '[]'::text,
    priority integer DEFAULT 100,
    is_active boolean DEFAULT true,
    last_user_index integer DEFAULT 0,
    created_at character varying(32)
);

COMMENT ON TABLE public.lead_assign_rules IS '线索分配规则表：区域/行业/轮询/负载（线索分配 #23）';

COMMENT ON COLUMN public.lead_assign_rules.id IS '主键ID';

COMMENT ON COLUMN public.lead_assign_rules.name IS '规则名称';

COMMENT ON COLUMN public.lead_assign_rules.type IS '分配方式: round_robin/load/region/industry';

COMMENT ON COLUMN public.lead_assign_rules.match_config IS '匹配配置JSON，如 {"field":"region","value":"华东"}';

COMMENT ON COLUMN public.lead_assign_rules.user_ids IS '候选销售用户ID列表(JSON)';

COMMENT ON COLUMN public.lead_assign_rules.priority IS '优先级（数字越小越先匹配）';

COMMENT ON COLUMN public.lead_assign_rules.is_active IS '是否启用';

COMMENT ON COLUMN public.lead_assign_rules.last_user_index IS '轮询指针（round_robin 用）';

COMMENT ON COLUMN public.lead_assign_rules.created_at IS '创建时间';

CREATE TABLE public.lead_behaviors (
    id character varying(64) NOT NULL,
    lead_id character varying(64) NOT NULL,
    type character varying(32) NOT NULL,
    detail character varying(512),
    points integer DEFAULT 0,
    created_at character varying(32),
    CONSTRAINT chk_lead_behaviors_lead_id_not_empty CHECK (((lead_id)::text <> ''::text))
);

COMMENT ON TABLE public.lead_behaviors IS '线索行为事件表：浏览/下载/参会/咨询等（行为追踪 #38、触发规则 #39）';

COMMENT ON COLUMN public.lead_behaviors.id IS '主键ID';

COMMENT ON COLUMN public.lead_behaviors.lead_id IS '线索ID';

COMMENT ON COLUMN public.lead_behaviors.type IS '行为类型: page_view/pricing_view/download/event_attend/inquiry/email_open/email_click';

COMMENT ON COLUMN public.lead_behaviors.detail IS '行为详情';

COMMENT ON COLUMN public.lead_behaviors.points IS '该行为应用的加分';

COMMENT ON COLUMN public.lead_behaviors.created_at IS '行为发生时间';

CREATE TABLE public.lead_handoffs (
    id character varying(64) NOT NULL,
    lead_id character varying(64) NOT NULL,
    from_user_id character varying(64),
    from_user_name character varying(128),
    to_user_id character varying(64),
    to_user_name character varying(128),
    status character varying(32) DEFAULT 'pending'::character varying,
    snapshot text DEFAULT '{}'::text,
    reason character varying(512),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_lead_handoffs_from_user_id_not_empty CHECK (((from_user_id IS NULL) OR ((from_user_id)::text <> ''::text))),
    CONSTRAINT chk_lead_handoffs_lead_id_not_empty CHECK (((lead_id)::text <> ''::text)),
    CONSTRAINT chk_lead_handoffs_to_user_id_not_empty CHECK (((to_user_id IS NULL) OR ((to_user_id)::text <> ''::text)))
);

COMMENT ON TABLE public.lead_handoffs IS '线索交接单表：MQL→SQL 交接/确认/退回（交接 #42、确认反馈 #43、退回 #44）';

COMMENT ON COLUMN public.lead_handoffs.id IS '主键ID';

COMMENT ON COLUMN public.lead_handoffs.lead_id IS '线索ID';

COMMENT ON COLUMN public.lead_handoffs.from_user_id IS '交接发起方（SDR/市场）ID';

COMMENT ON COLUMN public.lead_handoffs.from_user_name IS '交接发起方姓名';

COMMENT ON COLUMN public.lead_handoffs.to_user_id IS '接收销售ID';

COMMENT ON COLUMN public.lead_handoffs.to_user_name IS '接收销售姓名';

COMMENT ON COLUMN public.lead_handoffs.status IS 'pending/accepted/returned/renurtured/closed';

COMMENT ON COLUMN public.lead_handoffs.snapshot IS '培育历史快照JSON（评分变化/行为/跟进）';

COMMENT ON COLUMN public.lead_handoffs.reason IS '退回原因（退回必填）';

COMMENT ON COLUMN public.lead_handoffs.created_at IS '创建时间';

COMMENT ON COLUMN public.lead_handoffs.updated_at IS '更新时间';

CREATE TABLE public.lead_score_history (
    id character varying(64) NOT NULL,
    lead_id character varying(64) NOT NULL,
    old_score integer DEFAULT 0,
    new_score integer DEFAULT 0,
    reason character varying(256),
    created_at character varying(32),
    CONSTRAINT chk_lead_score_history_lead_id_not_empty CHECK (((lead_id)::text <> ''::text))
);

COMMENT ON TABLE public.lead_score_history IS '线索评分历史表（评分历史可查 #47）';

COMMENT ON COLUMN public.lead_score_history.id IS '主键ID';

COMMENT ON COLUMN public.lead_score_history.lead_id IS '线索ID';

COMMENT ON COLUMN public.lead_score_history.old_score IS '变更前评分';

COMMENT ON COLUMN public.lead_score_history.new_score IS '变更后评分';

COMMENT ON COLUMN public.lead_score_history.reason IS '变更原因';

COMMENT ON COLUMN public.lead_score_history.created_at IS '变更时间';

CREATE TABLE public.lead_score_rules (
    id character varying(64) NOT NULL,
    kind character varying(16) NOT NULL,
    name character varying(128) NOT NULL,
    field character varying(64),
    op character varying(16),
    value character varying(256),
    score integer NOT NULL,
    is_active boolean DEFAULT true,
    sort integer DEFAULT 0,
    created_at character varying(32)
);

COMMENT ON TABLE public.lead_score_rules IS '线索评分规则表：属性规则+行为规则（线索评分 #22、动态评分 #47）';

COMMENT ON COLUMN public.lead_score_rules.id IS '主键ID';

COMMENT ON COLUMN public.lead_score_rules.kind IS '规则类型: attribute(属性)/behavior(行为)';

COMMENT ON COLUMN public.lead_score_rules.name IS '规则名称';

COMMENT ON COLUMN public.lead_score_rules.field IS 'attribute: 线索字段名; behavior: 行为类型';

COMMENT ON COLUMN public.lead_score_rules.op IS '匹配操作: eq/contains/not_empty';

COMMENT ON COLUMN public.lead_score_rules.value IS '匹配值（attribute 用）';

COMMENT ON COLUMN public.lead_score_rules.score IS '分值（可负，用于惩罚规则）';

COMMENT ON COLUMN public.lead_score_rules.is_active IS '是否启用';

COMMENT ON COLUMN public.lead_score_rules.sort IS '排序';

COMMENT ON COLUMN public.lead_score_rules.created_at IS '创建时间';

CREATE TABLE public.leads (
    id character varying(64) NOT NULL,
    company_name character varying(256) NOT NULL,
    contact_name character varying(128) NOT NULL,
    phone character varying(32) NOT NULL,
    email character varying(256),
    source_primary character varying(32),
    source_secondary character varying(32),
    source_activity character varying(256),
    utm_source character varying(128),
    utm_medium character varying(128),
    utm_campaign character varying(128),
    industry character varying(128),
    scale character varying(32),
    region character varying(64),
    demand character varying(1024),
    status character varying(32) DEFAULT 'new'::character varying,
    score integer DEFAULT 0,
    grade character varying(16),
    owner character varying(128),
    owner_id character varying(64),
    next_follow_up character varying(32),
    close_reason character varying(256),
    converted_cust_id character varying(64),
    converted_opp_id character varying(64),
    converted_at character varying(32),
    pooled_at character varying(32),
    claimed_at character varying(32),
    claims_count integer DEFAULT 0,
    validated boolean DEFAULT false,
    verify_method character varying(16),
    verified_at character varying(32),
    cleaning_status character varying(32) DEFAULT 'clean'::character varying,
    cleaning_notes character varying(512),
    auto_completed boolean DEFAULT false,
    completed_fields jsonb DEFAULT '[]'::jsonb,
    assigned_at character varying(32),
    first_response_at character varying(32),
    response_minutes integer DEFAULT 0,
    mql_status character varying(16) DEFAULT ''::character varying,
    mql_at character varying(32),
    sql_status character varying(16) DEFAULT ''::character varying,
    sql_at character varying(32),
    bant jsonb DEFAULT '{}'::jsonb,
    last_interaction_at character varying(32),
    ai_score integer,
    ai_score_reason text,
    ai_scored_at character varying(32),
    tags jsonb DEFAULT '[]'::jsonb,
    follow_ups jsonb DEFAULT '[]'::jsonb,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    assigned_at_time character varying(32),
    cold_at character varying(32),
    decay_level integer DEFAULT 0,
    is_cold boolean DEFAULT false,
    referrer_id character varying(64),
    referrer_name character varying(128),
    referrer_type character varying(16),
    response_reminded_level integer DEFAULT 0,
    created_at_tstz timestamp with time zone DEFAULT now(),
    updated_at_tstz timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_leads_converted_cust_not_empty CHECK (((converted_cust_id IS NULL) OR ((converted_cust_id)::text <> ''::text))),
    CONSTRAINT chk_leads_converted_opp_not_empty CHECK (((converted_opp_id IS NULL) OR ((converted_opp_id)::text <> ''::text))),
    CONSTRAINT chk_leads_owner_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.leads IS '销售线索表：线索录入、跟进与转化（leads）';

COMMENT ON COLUMN public.leads.id IS '主键ID';

COMMENT ON COLUMN public.leads.company_name IS '公司名称';

COMMENT ON COLUMN public.leads.contact_name IS '联系人姓名';

COMMENT ON COLUMN public.leads.phone IS '联系电话';

COMMENT ON COLUMN public.leads.email IS '电子邮箱';

COMMENT ON COLUMN public.leads.source_primary IS '一级来源: market/sales/partner/customer';

COMMENT ON COLUMN public.leads.source_secondary IS '二级来源: ad/exhibition/outbound/referral';

COMMENT ON COLUMN public.leads.source_activity IS '具体活动/渠道';

COMMENT ON COLUMN public.leads.utm_source IS 'UTM来源';

COMMENT ON COLUMN public.leads.utm_medium IS 'UTM媒介';

COMMENT ON COLUMN public.leads.utm_campaign IS 'UTM活动';

COMMENT ON COLUMN public.leads.industry IS '行业';

COMMENT ON COLUMN public.leads.scale IS '企业规模';

COMMENT ON COLUMN public.leads.region IS '区域';

COMMENT ON COLUMN public.leads.demand IS '需求描述';

COMMENT ON COLUMN public.leads.status IS 'new/assigned/following/converted/closed';

COMMENT ON COLUMN public.leads.score IS '评分';

COMMENT ON COLUMN public.leads.grade IS 'hot/warm/cold (热/温/冷)';

COMMENT ON COLUMN public.leads.owner IS '负责人姓名';

COMMENT ON COLUMN public.leads.owner_id IS '负责人ID';

COMMENT ON COLUMN public.leads.next_follow_up IS '下次跟进日期';

COMMENT ON COLUMN public.leads.close_reason IS '关单原因';

COMMENT ON COLUMN public.leads.converted_cust_id IS '转化后的客户ID';

COMMENT ON COLUMN public.leads.converted_opp_id IS '转化后的商机ID';

COMMENT ON COLUMN public.leads.converted_at IS '转化时间';

COMMENT ON COLUMN public.leads.pooled_at IS '进入公海时间';

COMMENT ON COLUMN public.leads.claimed_at IS '领取时间';

COMMENT ON COLUMN public.leads.claims_count IS '领取次数（原拼写 claimes_count 已修正）';

COMMENT ON COLUMN public.leads.validated IS '已验证';

COMMENT ON COLUMN public.leads.verify_method IS '验证方式: phone/sms/email';

COMMENT ON COLUMN public.leads.verified_at IS '验证时间';

COMMENT ON COLUMN public.leads.cleaning_status IS '清洗状态: clean/needs_cleaning/invalid_phone/wrong_industry/no_demand/duplicate';

COMMENT ON COLUMN public.leads.cleaning_notes IS '清洗备注';

COMMENT ON COLUMN public.leads.auto_completed IS '是否自动补全';

COMMENT ON COLUMN public.leads.completed_fields IS '已补全字段列表(JSON)';

COMMENT ON COLUMN public.leads.assigned_at IS '分配时间';

COMMENT ON COLUMN public.leads.first_response_at IS '首次响应时间';

COMMENT ON COLUMN public.leads.response_minutes IS '响应时长(分钟)';

COMMENT ON COLUMN public.leads.mql_status IS 'MQL状态: 空/mql（MQL判定 #40）';

COMMENT ON COLUMN public.leads.mql_at IS 'MQL判定时间';

COMMENT ON COLUMN public.leads.sql_status IS 'SQL状态: 空/sql（BANT判定 #41）';

COMMENT ON COLUMN public.leads.sql_at IS 'SQL判定时间';

COMMENT ON COLUMN public.leads.bant IS 'BANT四项确认JSON: budget/authority/need/timeline（#41）';

COMMENT ON COLUMN public.leads.last_interaction_at IS '最近互动时间（回收/衰减判定基准）';

COMMENT ON COLUMN public.leads.ai_score IS 'AI 评分（0-100，AI-L3 接线，无服务商时规则版降级）';

COMMENT ON COLUMN public.leads.ai_score_reason IS 'AI 评分理由';

COMMENT ON COLUMN public.leads.ai_scored_at IS 'AI 评分时间';

COMMENT ON COLUMN public.leads.tags IS '标签列表(JSON)';

COMMENT ON COLUMN public.leads.follow_ups IS '跟进记录(JSON)';

COMMENT ON COLUMN public.leads.created_at IS '创建时间';

COMMENT ON COLUMN public.leads.updated_at IS '更新时间';

CREATE TABLE public.lessons_learned (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    category character varying(64) NOT NULL,
    type character varying(16) NOT NULL,
    title character varying(256) NOT NULL,
    description text,
    root_cause text,
    impact text,
    recommendation text,
    action_taken text,
    related_risks jsonb DEFAULT '[]'::jsonb,
    related_issues jsonb DEFAULT '[]'::jsonb,
    phase character varying(32),
    recorded_by character varying(64),
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_lessons_learned_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.lessons_learned IS '经验教训表（lessons_learned）';

COMMENT ON COLUMN public.lessons_learned.id IS '主键ID';

COMMENT ON COLUMN public.lessons_learned.project_id IS '项目ID';

COMMENT ON COLUMN public.lessons_learned.category IS 'technical/management/process/communication/quality';

COMMENT ON COLUMN public.lessons_learned.type IS 'positive/negative';

COMMENT ON COLUMN public.lessons_learned.title IS '标题';

COMMENT ON COLUMN public.lessons_learned.description IS '具体情况';

COMMENT ON COLUMN public.lessons_learned.root_cause IS '根本原因';

COMMENT ON COLUMN public.lessons_learned.impact IS '影响';

COMMENT ON COLUMN public.lessons_learned.recommendation IS '改进建议';

COMMENT ON COLUMN public.lessons_learned.action_taken IS '已采取行动';

COMMENT ON COLUMN public.lessons_learned.related_risks IS '相关风险';

COMMENT ON COLUMN public.lessons_learned.related_issues IS '相关问题';

COMMENT ON COLUMN public.lessons_learned.phase IS '发生阶段';

COMMENT ON COLUMN public.lessons_learned.recorded_by IS '记录人';

COMMENT ON COLUMN public.lessons_learned.created_at IS '创建时间';

COMMENT ON COLUMN public.lessons_learned.updated_at IS '更新时间';

CREATE TABLE public.ma_config (
    id character varying(64) NOT NULL,
    claim_daily_limit integer DEFAULT 5,
    reclaim_days integer DEFAULT 7,
    reclaim_enabled boolean DEFAULT true,
    decay_days integer DEFAULT 30,
    decay_percent integer DEFAULT 20,
    decay_enabled boolean DEFAULT true,
    graduate_score integer DEFAULT 80,
    mql_score integer DEFAULT 60,
    hot_score integer DEFAULT 80,
    warm_score integer DEFAULT 50,
    updated_at character varying(32),
    cold_pool_enabled boolean DEFAULT true,
    decay_l2_days integer DEFAULT 60,
    decay_l2_percent integer DEFAULT 30,
    decay_l3_days integer DEFAULT 90,
    decay_l3_percent integer DEFAULT 40,
    referral_convert_reward numeric(14,2) DEFAULT 100,
    referral_reward_enabled boolean DEFAULT true
);

COMMENT ON TABLE public.ma_config IS '营销自动化配置表（单行）：公海领取上限/回收天数/评分衰减/毕业分/MQL阈值/分级阈值';

COMMENT ON COLUMN public.ma_config.id IS '主键ID（固定 ma-config）';

COMMENT ON COLUMN public.ma_config.claim_daily_limit IS '每人每日公海领取上限（#24）';

COMMENT ON COLUMN public.ma_config.reclaim_days IS 'N天未跟进自动回收天数（#31）';

COMMENT ON COLUMN public.ma_config.reclaim_enabled IS '是否启用自动回收';

COMMENT ON COLUMN public.ma_config.decay_days IS 'N天无互动触发评分衰减（#48）';

COMMENT ON COLUMN public.ma_config.decay_percent IS '衰减百分比（#48）';

COMMENT ON COLUMN public.ma_config.decay_enabled IS '是否启用评分衰减';

COMMENT ON COLUMN public.ma_config.graduate_score IS '培育毕业分数线（#49）';

COMMENT ON COLUMN public.ma_config.mql_score IS 'MQL 判定分数线（#40）';

COMMENT ON COLUMN public.ma_config.hot_score IS '热线索分数线（#33）';

COMMENT ON COLUMN public.ma_config.warm_score IS '温线索分数线（#33）';

COMMENT ON COLUMN public.ma_config.updated_at IS '更新时间';

CREATE TABLE public.meetings (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    project_name character varying(256),
    type character varying(32) DEFAULT 'weekly'::character varying,
    title character varying(512) NOT NULL,
    schedule_date date,
    start_time character varying(8),
    end_time character varying(8),
    location character varying(256),
    online_link character varying(512),
    agenda jsonb DEFAULT '[]'::jsonb,
    participants jsonb DEFAULT '[]'::jsonb,
    host_id character varying(64),
    host_name character varying(128),
    recorded_by_id character varying(64),
    recorded_by_name character varying(128),
    discussion_summary text,
    key_conclusions text,
    decisions jsonb DEFAULT '[]'::jsonb,
    related_tasks jsonb DEFAULT '[]'::jsonb,
    related_risks jsonb DEFAULT '[]'::jsonb,
    related_issues jsonb DEFAULT '[]'::jsonb,
    status character varying(16) DEFAULT 'scheduled'::character varying,
    is_repeating boolean DEFAULT false,
    recurrence_rule character varying(64),
    reminder15_min boolean DEFAULT true,
    reminder1_day boolean DEFAULT true,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_meetings_host_id_not_empty CHECK (((host_id IS NULL) OR ((host_id)::text <> ''::text))),
    CONSTRAINT chk_meetings_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.meetings IS '会议表（meetings）';

COMMENT ON COLUMN public.meetings.id IS '主键ID';

COMMENT ON COLUMN public.meetings.project_id IS '项目ID';

COMMENT ON COLUMN public.meetings.project_name IS '项目名称';

COMMENT ON COLUMN public.meetings.type IS 'daily_standup/weekly/monthly_review/milestone_review/requirement_review/design_review/ccb/risk_review/retrospective/customer_comm/other';

COMMENT ON COLUMN public.meetings.title IS '标题';

COMMENT ON COLUMN public.meetings.schedule_date IS '"2026-08-05"';

COMMENT ON COLUMN public.meetings.start_time IS '"09:00"';

COMMENT ON COLUMN public.meetings.end_time IS '"10:00"';

COMMENT ON COLUMN public.meetings.location IS '线下地点';

COMMENT ON COLUMN public.meetings.online_link IS '线上链接';

COMMENT ON COLUMN public.meetings.agenda IS '议程列表(JSON)';

COMMENT ON COLUMN public.meetings.participants IS '参与人列表(JSON)';

COMMENT ON COLUMN public.meetings.host_id IS '主持人';

COMMENT ON COLUMN public.meetings.host_name IS '主持人名称';

COMMENT ON COLUMN public.meetings.recorded_by_id IS '记录人';

COMMENT ON COLUMN public.meetings.recorded_by_name IS '记录人名称';

COMMENT ON COLUMN public.meetings.discussion_summary IS '讨论摘要';

COMMENT ON COLUMN public.meetings.key_conclusions IS '主要结论';

COMMENT ON COLUMN public.meetings.decisions IS '决议列表(JSON)';

COMMENT ON COLUMN public.meetings.related_tasks IS '相关任务';

COMMENT ON COLUMN public.meetings.related_risks IS '相关风险';

COMMENT ON COLUMN public.meetings.related_issues IS '相关问题';

COMMENT ON COLUMN public.meetings.status IS 'scheduled/in_progress/completed/canceled';

COMMENT ON COLUMN public.meetings.is_repeating IS '是否重复会议';

COMMENT ON COLUMN public.meetings.recurrence_rule IS '重复规则(RRULE格式)';

COMMENT ON COLUMN public.meetings.reminder15_min IS '会前15分钟提醒';

COMMENT ON COLUMN public.meetings.reminder1_day IS '会前1天提醒';

COMMENT ON COLUMN public.meetings.created_at IS '创建时间';

COMMENT ON COLUMN public.meetings.updated_at IS '更新时间';

CREATE TABLE public.menus (
    id character varying(64) NOT NULL,
    name character varying(128) NOT NULL,
    path character varying(256),
    icon character varying(16),
    parent_id character varying(64),
    sort integer DEFAULT 0,
    type character varying(32) DEFAULT 'menu'::character varying,
    perm_key character varying(64),
    visible boolean DEFAULT true,
    CONSTRAINT chk_menus_parent_id_not_empty CHECK (((parent_id IS NULL) OR ((parent_id)::text <> ''::text)))
);

COMMENT ON TABLE public.menus IS '菜单权限表：前端路由菜单与权限点（menus）';

COMMENT ON COLUMN public.menus.id IS '主键ID';

COMMENT ON COLUMN public.menus.name IS '名称';

COMMENT ON COLUMN public.menus.path IS '路径';

COMMENT ON COLUMN public.menus.icon IS '图标';

COMMENT ON COLUMN public.menus.parent_id IS '父级ID';

COMMENT ON COLUMN public.menus.sort IS '排序号';

COMMENT ON COLUMN public.menus.type IS '类型';

COMMENT ON COLUMN public.menus.perm_key IS '权限标识';

COMMENT ON COLUMN public.menus.visible IS '是否可见';

CREATE TABLE public.message_channels (
    id character varying(64) NOT NULL,
    channel character varying(16) NOT NULL,
    provider character varying(32) DEFAULT 'log'::character varying,
    enabled boolean DEFAULT true,
    config jsonb DEFAULT '{}'::jsonb,
    remark text,
    created_at character varying(32),
    updated_at character varying(32)
);

COMMENT ON TABLE public.message_channels IS '消息渠道配置表：短信/邮件/微信网关可插拔配置（message_channels）';

COMMENT ON COLUMN public.message_channels.id IS '主键ID';

COMMENT ON COLUMN public.message_channels.channel IS '渠道：sms短信/email邮件/wechat微信';

COMMENT ON COLUMN public.message_channels.provider IS '服务商：log模拟网关（默认）/aliyun_sms/smtp/wecom 等可插拔实现';

COMMENT ON COLUMN public.message_channels.enabled IS '是否启用（未启用则培育触达降级为站内通知）';

COMMENT ON COLUMN public.message_channels.config IS '服务商专属配置(JSON)';

COMMENT ON COLUMN public.message_channels.remark IS '备注';

COMMENT ON COLUMN public.message_channels.created_at IS '创建时间';

COMMENT ON COLUMN public.message_channels.updated_at IS '更新时间';

CREATE TABLE public.message_deliveries (
    id character varying(64) NOT NULL,
    channel character varying(16) NOT NULL,
    provider character varying(32),
    to_addr character varying(256) NOT NULL,
    subject character varying(256),
    content text,
    status character varying(16) DEFAULT 'pending'::character varying,
    error text,
    resource_type character varying(32),
    resource_id character varying(64),
    lead_id character varying(64),
    ab_test_id character varying(64),
    ab_variant character varying(1),
    sent_at character varying(32),
    created_at character varying(32),
    content_id character varying(64),
    opened_at character varying(32),
    CONSTRAINT chk_message_deliveries_ab_test_id_not_empty CHECK (((ab_test_id IS NULL) OR ((ab_test_id)::text <> ''::text))),
    CONSTRAINT chk_message_deliveries_lead_id_not_empty CHECK (((lead_id IS NULL) OR ((lead_id)::text <> ''::text)))
);

COMMENT ON TABLE public.message_deliveries IS '消息送达记录表：短信/邮件/微信触达与送达状态追踪（message_deliveries）';

COMMENT ON COLUMN public.message_deliveries.id IS '主键ID';

COMMENT ON COLUMN public.message_deliveries.channel IS '渠道：sms/email/wechat';

COMMENT ON COLUMN public.message_deliveries.provider IS '发送服务商';

COMMENT ON COLUMN public.message_deliveries.to_addr IS '接收地址：手机号/邮箱/openid';

COMMENT ON COLUMN public.message_deliveries.subject IS '主题（邮件）';

COMMENT ON COLUMN public.message_deliveries.content IS '消息内容';

COMMENT ON COLUMN public.message_deliveries.status IS 'pending/sent/delivered/failed';

COMMENT ON COLUMN public.message_deliveries.error IS '失败原因';

COMMENT ON COLUMN public.message_deliveries.resource_type IS '关联资源类型：lead/nurture_execution/campaign/ab_test';

COMMENT ON COLUMN public.message_deliveries.resource_id IS '关联资源ID';

COMMENT ON COLUMN public.message_deliveries.lead_id IS '关联线索ID';

COMMENT ON COLUMN public.message_deliveries.ab_test_id IS '关联A/B测试ID';

COMMENT ON COLUMN public.message_deliveries.ab_variant IS 'A/B分组：a/b';

COMMENT ON COLUMN public.message_deliveries.sent_at IS '发送时间';

COMMENT ON COLUMN public.message_deliveries.created_at IS '创建时间';

CREATE TABLE public.monthly_reports (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    project_name character varying(256),
    report_period character varying(16) NOT NULL,
    month_start character varying(16),
    month_end character varying(16),
    status character varying(16) DEFAULT 'draft'::character varying,
    summary text,
    pv numeric(14,2) DEFAULT 0,
    ev numeric(14,2) DEFAULT 0,
    ac numeric(14,2) DEFAULT 0,
    cpi numeric(6,3) DEFAULT 0,
    spi numeric(6,3) DEFAULT 0,
    eac numeric(14,2) DEFAULT 0,
    budget_total numeric(14,2) DEFAULT 0,
    cost_to_date numeric(14,2) DEFAULT 0,
    budget_consumption_rate numeric(5,2) DEFAULT 0,
    quality_defects_new integer DEFAULT 0,
    quality_defects_closed integer DEFAULT 0,
    quality_defects_open integer DEFAULT 0,
    quality_defect_density numeric(5,2),
    quality_test_pass_rate numeric(5,2),
    quality_rework_rate numeric(5,2),
    scope_changes_new integer DEFAULT 0,
    scope_changes_modified integer DEFAULT 0,
    scope_changes_deleted integer DEFAULT 0,
    scope_creep_warning boolean DEFAULT false,
    tasks_completed integer DEFAULT 0,
    tasks_in_progress integer DEFAULT 0,
    tasks_delayed integer DEFAULT 0,
    milestones_reached jsonb DEFAULT '[]'::jsonb,
    risks_new jsonb DEFAULT '[]'::jsonb,
    risks_closed integer DEFAULT 0,
    top5_risks jsonb DEFAULT '[]'::jsonb,
    issues_new integer DEFAULT 0,
    issues_resolved integer DEFAULT 0,
    issues_unresolved integer DEFAULT 0,
    schedule_analysis text,
    cost_analysis text,
    quality_analysis text,
    scope_analysis text,
    risk_analysis text,
    resource_analysis text,
    customer_communication text,
    next_month_plan text,
    management_recommendations text,
    weekly_report_ids jsonb DEFAULT '[]'::jsonb,
    submitted_by character varying(64),
    submitted_at timestamp with time zone,
    reviewed_by character varying(64),
    reviewed_at timestamp with time zone,
    review_comment text,
    is_auto_generated boolean DEFAULT false,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_monthly_reports_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.monthly_reports IS '月报表（monthly_reports）';

COMMENT ON COLUMN public.monthly_reports.id IS '主键ID';

COMMENT ON COLUMN public.monthly_reports.project_id IS '项目ID';

COMMENT ON COLUMN public.monthly_reports.project_name IS '项目名称';

COMMENT ON COLUMN public.monthly_reports.report_period IS '"2026-07"';

COMMENT ON COLUMN public.monthly_reports.month_start IS '月开始';

COMMENT ON COLUMN public.monthly_reports.month_end IS '月结束';

COMMENT ON COLUMN public.monthly_reports.status IS 'draft/submitted/reviewed/archived';

COMMENT ON COLUMN public.monthly_reports.summary IS 'PM总体概述';

COMMENT ON COLUMN public.monthly_reports.pv IS '计划价值';

COMMENT ON COLUMN public.monthly_reports.ev IS '挣值';

COMMENT ON COLUMN public.monthly_reports.ac IS '实际成本';

COMMENT ON COLUMN public.monthly_reports.cpi IS '成本绩效指数';

COMMENT ON COLUMN public.monthly_reports.spi IS '进度绩效指数';

COMMENT ON COLUMN public.monthly_reports.eac IS '完工估算';

COMMENT ON COLUMN public.monthly_reports.budget_total IS '预算总计';

COMMENT ON COLUMN public.monthly_reports.cost_to_date IS '累计至今成本';

COMMENT ON COLUMN public.monthly_reports.budget_consumption_rate IS '百分比(%)';

COMMENT ON COLUMN public.monthly_reports.quality_defects_new IS '新增缺陷数';

COMMENT ON COLUMN public.monthly_reports.quality_defects_closed IS '已关闭缺陷数';

COMMENT ON COLUMN public.monthly_reports.quality_defects_open IS '未关闭缺陷数';

COMMENT ON COLUMN public.monthly_reports.quality_defect_density IS '质量缺陷密度';

COMMENT ON COLUMN public.monthly_reports.quality_test_pass_rate IS '质量测试通过率';

COMMENT ON COLUMN public.monthly_reports.quality_rework_rate IS '质量返工率';

COMMENT ON COLUMN public.monthly_reports.scope_changes_new IS '新增范围变更数';

COMMENT ON COLUMN public.monthly_reports.scope_changes_modified IS '修改范围变更数';

COMMENT ON COLUMN public.monthly_reports.scope_changes_deleted IS '删除范围变更数';

COMMENT ON COLUMN public.monthly_reports.scope_creep_warning IS '范围蔓延警告';

COMMENT ON COLUMN public.monthly_reports.tasks_completed IS '已完成任务数';

COMMENT ON COLUMN public.monthly_reports.tasks_in_progress IS '进行中任务数';

COMMENT ON COLUMN public.monthly_reports.tasks_delayed IS '延期任务数';

COMMENT ON COLUMN public.monthly_reports.milestones_reached IS '里程碑达成';

COMMENT ON COLUMN public.monthly_reports.risks_new IS '风险新';

COMMENT ON COLUMN public.monthly_reports.risks_closed IS '已关闭风险数';

COMMENT ON COLUMN public.monthly_reports.top5_risks IS 'Top5风险';

COMMENT ON COLUMN public.monthly_reports.issues_new IS '新增问题数';

COMMENT ON COLUMN public.monthly_reports.issues_resolved IS '已解决问题数';

COMMENT ON COLUMN public.monthly_reports.issues_unresolved IS '未解决问题数';

COMMENT ON COLUMN public.monthly_reports.schedule_analysis IS '日程分析';

COMMENT ON COLUMN public.monthly_reports.cost_analysis IS '成本分析';

COMMENT ON COLUMN public.monthly_reports.quality_analysis IS '质量分析';

COMMENT ON COLUMN public.monthly_reports.scope_analysis IS '范围分析';

COMMENT ON COLUMN public.monthly_reports.risk_analysis IS '风险分析';

COMMENT ON COLUMN public.monthly_reports.resource_analysis IS '资源分析';

COMMENT ON COLUMN public.monthly_reports.customer_communication IS '客户沟通';

COMMENT ON COLUMN public.monthly_reports.next_month_plan IS '下一个月计划';

COMMENT ON COLUMN public.monthly_reports.management_recommendations IS '管理建议';

COMMENT ON COLUMN public.monthly_reports.weekly_report_ids IS '周举报ID列表(JSON)';

COMMENT ON COLUMN public.monthly_reports.submitted_by IS '提交人';

COMMENT ON COLUMN public.monthly_reports.submitted_at IS '提交时间';

COMMENT ON COLUMN public.monthly_reports.reviewed_by IS '审核人';

COMMENT ON COLUMN public.monthly_reports.reviewed_at IS '审查时间';

COMMENT ON COLUMN public.monthly_reports.review_comment IS '审查意见';

COMMENT ON COLUMN public.monthly_reports.is_auto_generated IS '是否自动生成';

COMMENT ON COLUMN public.monthly_reports.created_at IS '创建时间';

COMMENT ON COLUMN public.monthly_reports.updated_at IS '更新时间';

CREATE TABLE public.negotiation_records (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    quotation_id character varying(64),
    round integer DEFAULT 1,
    topic character varying(256),
    content text,
    consensus text,
    disagreement text,
    concession numeric(12,2) DEFAULT 0,
    concession_type character varying(16),
    exchange_terms text,
    participants character varying(512),
    next_round_time character varying(32),
    status character varying(16) DEFAULT 'ongoing'::character varying,
    recorded_by character varying(128),
    created_at character varying(32),
    CONSTRAINT chk_negotiation_records_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text)),
    CONSTRAINT chk_negotiation_records_quotation_id_not_empty CHECK (((quotation_id IS NULL) OR ((quotation_id)::text <> ''::text)))
);

COMMENT ON TABLE public.negotiation_records IS '谈判记录表（negotiation_records）';

COMMENT ON COLUMN public.negotiation_records.id IS '主键ID';

COMMENT ON COLUMN public.negotiation_records.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.negotiation_records.quotation_id IS '报价单ID';

COMMENT ON COLUMN public.negotiation_records.round IS '轮次';

COMMENT ON COLUMN public.negotiation_records.topic IS '主题';

COMMENT ON COLUMN public.negotiation_records.content IS '内容';

COMMENT ON COLUMN public.negotiation_records.consensus IS '共识点';

COMMENT ON COLUMN public.negotiation_records.disagreement IS '分歧点';

COMMENT ON COLUMN public.negotiation_records.concession IS '让步';

COMMENT ON COLUMN public.negotiation_records.concession_type IS '让步类型';

COMMENT ON COLUMN public.negotiation_records.exchange_terms IS '汇率条款';

COMMENT ON COLUMN public.negotiation_records.participants IS '参与人列表(JSON)';

COMMENT ON COLUMN public.negotiation_records.next_round_time IS '下一个轮次时间';

COMMENT ON COLUMN public.negotiation_records.status IS '状态';

COMMENT ON COLUMN public.negotiation_records.recorded_by IS '记录人';

COMMENT ON COLUMN public.negotiation_records.created_at IS '创建时间';

CREATE TABLE public.notification_preferences (
    id character varying(64) NOT NULL,
    user_id character varying(64) NOT NULL,
    enable_p0 boolean DEFAULT true,
    enable_p1 boolean DEFAULT true,
    enable_p2 boolean DEFAULT true,
    enable_p3 boolean DEFAULT false,
    dnd_enabled boolean DEFAULT false,
    dnd_start_hour integer DEFAULT 22,
    dnd_end_hour integer DEFAULT 8,
    dnd_allow_p0 boolean DEFAULT true,
    digest_enabled boolean DEFAULT true,
    digest_hour integer DEFAULT 9,
    muted_categories jsonb DEFAULT '[]'::jsonb,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_notification_preferences_user_id_not_empty CHECK (((user_id)::text <> ''::text))
);

COMMENT ON TABLE public.notification_preferences IS '用户通知偏好表：开关/静音分类/免打扰（notification_preferences）';

COMMENT ON COLUMN public.notification_preferences.id IS '主键ID';

COMMENT ON COLUMN public.notification_preferences.user_id IS '每个用户一条';

COMMENT ON COLUMN public.notification_preferences.enable_p0 IS '接收 P0 紧急';

COMMENT ON COLUMN public.notification_preferences.enable_p1 IS '接收 P1 重要';

COMMENT ON COLUMN public.notification_preferences.enable_p2 IS '接收 P2 常规';

COMMENT ON COLUMN public.notification_preferences.enable_p3 IS '接收 P3 资讯';

COMMENT ON COLUMN public.notification_preferences.dnd_enabled IS '免打扰开关';

COMMENT ON COLUMN public.notification_preferences.dnd_start_hour IS '免打扰开始（小时）';

COMMENT ON COLUMN public.notification_preferences.dnd_end_hour IS '免打扰结束（小时）';

COMMENT ON COLUMN public.notification_preferences.dnd_allow_p0 IS '免打扰时仍接收 P0';

COMMENT ON COLUMN public.notification_preferences.digest_enabled IS '每日摘要';

COMMENT ON COLUMN public.notification_preferences.digest_hour IS '摘要发送时间（小时）';

COMMENT ON COLUMN public.notification_preferences.muted_categories IS '静音分类列表(JSON)';

COMMENT ON COLUMN public.notification_preferences.created_at IS '创建时间';

COMMENT ON COLUMN public.notification_preferences.updated_at IS '更新时间';

CREATE TABLE public.notification_rules (
    id character varying(64) NOT NULL,
    name character varying(128) NOT NULL,
    event_type character varying(32) NOT NULL,
    description text,
    template_id character varying(64),
    target_roles jsonb DEFAULT '[]'::jsonb,
    channels jsonb DEFAULT '["in_app"]'::jsonb,
    delay_minutes integer DEFAULT 0,
    is_active boolean DEFAULT true,
    priority character varying(16) DEFAULT 'P2'::character varying,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_notification_rules_template_id_not_empty CHECK (((template_id IS NULL) OR ((template_id)::text <> ''::text)))
);

COMMENT ON TABLE public.notification_rules IS '通知规则表：事件到通知的路由规则（notification_rules）';

COMMENT ON COLUMN public.notification_rules.id IS '主键ID';

COMMENT ON COLUMN public.notification_rules.name IS '名称';

COMMENT ON COLUMN public.notification_rules.event_type IS 'task_overdue/stage_change/approval_request/risk_new/meeting_today';

COMMENT ON COLUMN public.notification_rules.description IS '描述';

COMMENT ON COLUMN public.notification_rules.template_id IS '关联模板';

COMMENT ON COLUMN public.notification_rules.target_roles IS '目标角色';

COMMENT ON COLUMN public.notification_rules.channels IS '渠道列表(JSON)';

COMMENT ON COLUMN public.notification_rules.delay_minutes IS '延迟发送（分钟），0=立即';

COMMENT ON COLUMN public.notification_rules.is_active IS '是否有效';

COMMENT ON COLUMN public.notification_rules.priority IS '优先级';

COMMENT ON COLUMN public.notification_rules.created_at IS '创建时间';

COMMENT ON COLUMN public.notification_rules.updated_at IS '更新时间';

CREATE TABLE public.notification_templates (
    id character varying(64) NOT NULL,
    name character varying(128) NOT NULL,
    code character varying(64) NOT NULL,
    category character varying(32),
    title character varying(256),
    content text,
    channels jsonb DEFAULT '["in_app"]'::jsonb,
    priority character varying(16) DEFAULT 'P2'::character varying,
    is_system boolean DEFAULT false,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);

COMMENT ON TABLE public.notification_templates IS '通知模板表：消息文案模板（notification_templates）';

COMMENT ON COLUMN public.notification_templates.id IS '主键ID';

COMMENT ON COLUMN public.notification_templates.name IS '名称';

COMMENT ON COLUMN public.notification_templates.code IS 'task_remind/approval_notify/risk_alert';

COMMENT ON COLUMN public.notification_templates.category IS '分类';

COMMENT ON COLUMN public.notification_templates.title IS '支持 {{.projectName}} 变量';

COMMENT ON COLUMN public.notification_templates.content IS '支持模板变量';

COMMENT ON COLUMN public.notification_templates.channels IS '渠道列表(JSON)';

COMMENT ON COLUMN public.notification_templates.priority IS '优先级';

COMMENT ON COLUMN public.notification_templates.is_system IS '是否系统';

COMMENT ON COLUMN public.notification_templates.created_at IS '创建时间';

COMMENT ON COLUMN public.notification_templates.updated_at IS '更新时间';

CREATE TABLE public.notifications (
    id character varying(64) NOT NULL,
    user_id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    content text,
    category character varying(32),
    priority character varying(16) DEFAULT 'P2'::character varying,
    channel character varying(32) DEFAULT 'in_app'::character varying,
    is_read boolean DEFAULT false,
    read_at timestamp with time zone,
    action_url character varying(512),
    action_label character varying(64),
    resource_id character varying(64),
    resource_type character varying(32),
    template_id character varying(64),
    expire_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_notifications_template_id_not_empty CHECK (((template_id IS NULL) OR ((template_id)::text <> ''::text))),
    CONSTRAINT chk_notifications_user_id_not_empty CHECK (((user_id)::text <> ''::text))
);

COMMENT ON TABLE public.notifications IS '站内通知消息表：待办提醒/审批/系统通知（notifications）';

COMMENT ON COLUMN public.notifications.id IS '主键ID';

COMMENT ON COLUMN public.notifications.user_id IS '用户ID';

COMMENT ON COLUMN public.notifications.title IS '标题';

COMMENT ON COLUMN public.notifications.content IS '内容';

COMMENT ON COLUMN public.notifications.category IS 'task/approval/risk/meeting/system/alert';

COMMENT ON COLUMN public.notifications.priority IS 'P0紧急/P1重要/P2常规/P3资讯';

COMMENT ON COLUMN public.notifications.channel IS 'in_app/email/sms/im';

COMMENT ON COLUMN public.notifications.is_read IS '是否已读';

COMMENT ON COLUMN public.notifications.read_at IS '已读时间';

COMMENT ON COLUMN public.notifications.action_url IS '点击跳转链接';

COMMENT ON COLUMN public.notifications.action_label IS '按钮文字："去审批""查看详情"';

COMMENT ON COLUMN public.notifications.resource_id IS '资源ID';

COMMENT ON COLUMN public.notifications.resource_type IS '资源类型';

COMMENT ON COLUMN public.notifications.template_id IS '使用的消息模板ID';

COMMENT ON COLUMN public.notifications.expire_at IS '过期时间';

COMMENT ON COLUMN public.notifications.created_at IS '创建时间';

CREATE TABLE public.number_sequences (
    biz_type character varying(32) NOT NULL,
    period character varying(16) NOT NULL,
    last_value integer DEFAULT 0
);

COMMENT ON TABLE public.number_sequences IS '业务编号序列表：按业务类型+周期的原子递增流水号（number_sequences）';

COMMENT ON COLUMN public.number_sequences.biz_type IS '业务类型：customer/opportunity 等';

COMMENT ON COLUMN public.number_sequences.period IS '周期键：如 20260804（日）或 202608（月）';

COMMENT ON COLUMN public.number_sequences.last_value IS '当前周期已用最大流水号';

CREATE TABLE public.nurture_contents (
    id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    stage character varying(16) DEFAULT 'awareness'::character varying,
    channel character varying(16) DEFAULT 'all'::character varying,
    content text,
    url character varying(512),
    content_asset_id character varying(64),
    is_active boolean DEFAULT true,
    send_count integer DEFAULT 0,
    open_count integer DEFAULT 0,
    lead_count integer DEFAULT 0,
    notes character varying(512),
    created_by character varying(64),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_nurture_contents_content_asset_id_not_empty CHECK (((content_asset_id IS NULL) OR ((content_asset_id)::text <> ''::text)))
);

COMMENT ON TABLE public.nurture_contents IS '培育内容库（#34 认知/考虑/决策分阶段内容与效果追踪）';

COMMENT ON COLUMN public.nurture_contents.stage IS '培育阶段 awareness=认知 consideration=考虑 decision=决策';

COMMENT ON COLUMN public.nurture_contents.send_count IS '累计发送次数（培育 send 动作回写）';

COMMENT ON COLUMN public.nurture_contents.open_count IS '累计打开次数（打开模拟归因）';

CREATE TABLE public.nurture_executions (
    id character varying(64) NOT NULL,
    flow_id character varying(64) NOT NULL,
    lead_id character varying(64) NOT NULL,
    step_index integer DEFAULT 0,
    status character varying(32) DEFAULT 'scheduled'::character varying,
    next_action_at character varying(32),
    log text DEFAULT '[]'::text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_nurture_executions_flow_id_not_empty CHECK (((flow_id)::text <> ''::text)),
    CONSTRAINT chk_nurture_executions_lead_id_not_empty CHECK (((lead_id)::text <> ''::text))
);

COMMENT ON TABLE public.nurture_executions IS '培育执行记录表：每条线索的流程执行进度（执行日志 #46）';

COMMENT ON COLUMN public.nurture_executions.id IS '主键ID';

COMMENT ON COLUMN public.nurture_executions.flow_id IS '培育流程ID';

COMMENT ON COLUMN public.nurture_executions.lead_id IS '线索ID';

COMMENT ON COLUMN public.nurture_executions.step_index IS '当前步骤序号';

COMMENT ON COLUMN public.nurture_executions.status IS 'scheduled/completed/graduated/cancelled';

COMMENT ON COLUMN public.nurture_executions.next_action_at IS '下一动作执行时间';

COMMENT ON COLUMN public.nurture_executions.log IS '执行日志JSON';

COMMENT ON COLUMN public.nurture_executions.created_at IS '纳入培育时间';

COMMENT ON COLUMN public.nurture_executions.updated_at IS '更新时间';

CREATE TABLE public.nurture_flows (
    id character varying(64) NOT NULL,
    name character varying(128) NOT NULL,
    trigger_type character varying(32) NOT NULL,
    trigger_config text DEFAULT '{}'::text,
    steps text DEFAULT '[]'::text,
    is_active boolean DEFAULT true,
    description text,
    created_by character varying(64),
    created_at character varying(32),
    updated_at character varying(32)
);

COMMENT ON TABLE public.nurture_flows IS '培育流程定义表：触发条件+动作步骤序列（培育自动化 #32/#46）';

COMMENT ON COLUMN public.nurture_flows.id IS '主键ID';

COMMENT ON COLUMN public.nurture_flows.name IS '流程名称';

COMMENT ON COLUMN public.nurture_flows.trigger_type IS '触发类型: grade_warm/grade_cold/score/behavior/manual';

COMMENT ON COLUMN public.nurture_flows.trigger_config IS '触发配置JSON，如 {"min_score":50,"max_score":79}';

COMMENT ON COLUMN public.nurture_flows.steps IS '步骤序列JSON: [{delay_days,action,config}]，action: notify/todo/score/assign/status/graduate';

COMMENT ON COLUMN public.nurture_flows.is_active IS '是否启用';

COMMENT ON COLUMN public.nurture_flows.description IS '流程描述';

COMMENT ON COLUMN public.nurture_flows.created_by IS '创建人';

COMMENT ON COLUMN public.nurture_flows.created_at IS '创建时间';

COMMENT ON COLUMN public.nurture_flows.updated_at IS '更新时间';

CREATE TABLE public.operation_logs (
    id character varying(64) NOT NULL,
    project_id character varying(64),
    customer_id character varying(64),
    log_type character varying(32),
    title character varying(256) NOT NULL,
    description text,
    log_date date NOT NULL,
    operator_id character varying(64),
    duration_min integer,
    result character varying(32),
    issues_found text,
    actions_taken text,
    attachments jsonb,
    created_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_operation_logs_customer_id_not_empty CHECK (((customer_id IS NULL) OR ((customer_id)::text <> ''::text))),
    CONSTRAINT chk_operation_logs_operator_id_not_empty CHECK (((operator_id IS NULL) OR ((operator_id)::text <> ''::text))),
    CONSTRAINT chk_operation_logs_project_id_not_empty CHECK (((project_id IS NULL) OR ((project_id)::text <> ''::text)))
);

COMMENT ON TABLE public.operation_logs IS '运维日志表（operation_logs）';

COMMENT ON COLUMN public.operation_logs.id IS '主键ID';

COMMENT ON COLUMN public.operation_logs.project_id IS '项目ID';

COMMENT ON COLUMN public.operation_logs.customer_id IS '客户ID';

COMMENT ON COLUMN public.operation_logs.log_type IS 'inspection(巡检)/maintenance(维护)/backup(备份)/patch(补丁)/alarm(告警)/drill(演练)';

COMMENT ON COLUMN public.operation_logs.title IS '标题';

COMMENT ON COLUMN public.operation_logs.description IS '描述';

COMMENT ON COLUMN public.operation_logs.log_date IS '日志日期';

COMMENT ON COLUMN public.operation_logs.operator_id IS '操作人ID';

COMMENT ON COLUMN public.operation_logs.duration_min IS '持续时间(分钟)';

COMMENT ON COLUMN public.operation_logs.result IS 'success/warning/failed';

COMMENT ON COLUMN public.operation_logs.issues_found IS '问题找到';

COMMENT ON COLUMN public.operation_logs.actions_taken IS '已采取措施';

COMMENT ON COLUMN public.operation_logs.attachments IS '附件URL数组';

COMMENT ON COLUMN public.operation_logs.created_at IS '创建时间';

CREATE TABLE public.opportunities (
    id character varying(64) NOT NULL,
    opp_number character varying(20),
    name character varying(256) NOT NULL,
    customer_id character varying(64),
    customer_name character varying(256),
    amount numeric(14,2) DEFAULT 0,
    stage character varying(32),
    probability integer DEFAULT 0,
    owner character varying(128),
    owner_id character varying(64),
    opp_type character varying(16) DEFAULT 'new'::character varying,
    source_channel character varying(32) DEFAULT 'direct'::character varying,
    source_partner character varying(256),
    source_bid_ref character varying(64),
    source_lead_id character varying(64),
    product_lines jsonb DEFAULT '[]'::jsonb,
    need_overview text,
    opp_grade character varying(4) DEFAULT 'C'::character varying,
    win_rate_sys numeric(5,2) DEFAULT 10.00,
    win_rate_manual numeric(5,2),
    weighted_amount numeric(12,2) DEFAULT 0,
    tech_feasibility character varying(16) DEFAULT 'pending'::character varying,
    delivery_feasibility character varying(16) DEFAULT 'pending'::character varying,
    resource_feasibility character varying(16) DEFAULT 'pending'::character varying,
    feasibility_conclusion character varying(16),
    value_rating character varying(4),
    is_key_opp boolean DEFAULT false,
    is_select_opp boolean DEFAULT false,
    contact_ids jsonb DEFAULT '[]'::jsonb,
    collaborator_ids jsonb DEFAULT '[]'::jsonb,
    estimated_close_date character varying(32),
    closed_at character varying(32),
    close_type character varying(16),
    close_reason text,
    won_competitor_id character varying(64),
    stage_entered_at character varying(32),
    stage_days integer DEFAULT 0,
    last_activity_at character varying(32),
    notes text,
    partner_id character varying(64),
    dup_confirmed boolean DEFAULT false,
    stall_alert_level character varying(8) DEFAULT 'none'::character varying,
    est_gross_margin numeric(5,2),
    strategic_value character varying(8),
    derivative_value text,
    battle_strategy text,
    customer_budget numeric(14,2),
    budget_source character varying(32),
    price_sensitivity character varying(8),
    created_at character varying(32),
    updated_at character varying(32),
    close_approval_id character varying(64),
    close_approval_status character varying(16) DEFAULT 'none'::character varying,
    transfer_approval_id character varying(64),
    transfer_approval_status character varying(16) DEFAULT 'none'::character varying,
    win_factors jsonb DEFAULT '{}'::jsonb,
    estimated_close_date_tstz timestamp with time zone,
    closed_at_tstz timestamp with time zone,
    stage_entered_at_tstz timestamp with time zone,
    last_activity_at_tstz timestamp with time zone,
    created_at_tstz timestamp with time zone DEFAULT now(),
    updated_at_tstz timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_opps_customer_not_empty CHECK (((customer_id IS NULL) OR ((customer_id)::text <> ''::text))),
    CONSTRAINT chk_opps_owner_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text))),
    CONSTRAINT chk_opps_partner_not_empty CHECK (((partner_id IS NULL) OR ((partner_id)::text <> ''::text))),
    CONSTRAINT chk_opps_source_lead_not_empty CHECK (((source_lead_id IS NULL) OR ((source_lead_id)::text <> ''::text))),
    CONSTRAINT chk_opps_won_competitor_not_empty CHECK (((won_competitor_id IS NULL) OR ((won_competitor_id)::text <> ''::text)))
);

COMMENT ON TABLE public.opportunities IS '商机主数据表：阶段、概率、赢率与关单（opportunities）';

COMMENT ON COLUMN public.opportunities.id IS '主键ID';

COMMENT ON COLUMN public.opportunities.opp_number IS '商机编号';

COMMENT ON COLUMN public.opportunities.name IS '名称';

COMMENT ON COLUMN public.opportunities.customer_id IS '客户ID';

COMMENT ON COLUMN public.opportunities.customer_name IS '客户名称';

COMMENT ON COLUMN public.opportunities.amount IS '商机金额（DECIMAL(14,2)，修复 H4 溢出问题）';

COMMENT ON COLUMN public.opportunities.stage IS '阶段';

COMMENT ON COLUMN public.opportunities.probability IS '赢率(百分比)';

COMMENT ON COLUMN public.opportunities.owner IS '负责人姓名';

COMMENT ON COLUMN public.opportunities.owner_id IS '负责人ID';

COMMENT ON COLUMN public.opportunities.opp_type IS '商机类型';

COMMENT ON COLUMN public.opportunities.source_channel IS '来源渠道';

COMMENT ON COLUMN public.opportunities.source_partner IS '来源合作伙伴';

COMMENT ON COLUMN public.opportunities.source_bid_ref IS '来源投标项目引用';

COMMENT ON COLUMN public.opportunities.source_lead_id IS '来源线索ID';

COMMENT ON COLUMN public.opportunities.product_lines IS '产品线列表(JSON)';

COMMENT ON COLUMN public.opportunities.need_overview IS '需求概述';

COMMENT ON COLUMN public.opportunities.opp_grade IS '商机等级';

COMMENT ON COLUMN public.opportunities.win_rate_sys IS '系统赢率(百分比)';

COMMENT ON COLUMN public.opportunities.win_rate_manual IS '人工赢率(百分比)';

COMMENT ON COLUMN public.opportunities.weighted_amount IS '加权金额';

COMMENT ON COLUMN public.opportunities.tech_feasibility IS '技术可行性';

COMMENT ON COLUMN public.opportunities.delivery_feasibility IS '交付可行性';

COMMENT ON COLUMN public.opportunities.resource_feasibility IS '资源可行性';

COMMENT ON COLUMN public.opportunities.feasibility_conclusion IS '可行性结论';

COMMENT ON COLUMN public.opportunities.value_rating IS '价值评级';

COMMENT ON COLUMN public.opportunities.is_key_opp IS '是否重点商机';

COMMENT ON COLUMN public.opportunities.is_select_opp IS '是否精选商机';

COMMENT ON COLUMN public.opportunities.contact_ids IS '联系人ID列表(JSON)';

COMMENT ON COLUMN public.opportunities.collaborator_ids IS '协作人ID列表(JSON)';

COMMENT ON COLUMN public.opportunities.estimated_close_date IS '预计关单日期';

COMMENT ON COLUMN public.opportunities.closed_at IS '关单时间';

COMMENT ON COLUMN public.opportunities.close_type IS '关单类型';

COMMENT ON COLUMN public.opportunities.close_reason IS '关单原因';

COMMENT ON COLUMN public.opportunities.won_competitor_id IS '赢单竞争对手ID';

COMMENT ON COLUMN public.opportunities.stage_entered_at IS '进入当前阶段时间';

COMMENT ON COLUMN public.opportunities.stage_days IS '阶段停留天数';

COMMENT ON COLUMN public.opportunities.last_activity_at IS '最近动态时间';

COMMENT ON COLUMN public.opportunities.notes IS '备注';

COMMENT ON COLUMN public.opportunities.partner_id IS '关联合作伙伴ID（事项#119）';

COMMENT ON COLUMN public.opportunities.dup_confirmed IS '查重后用户确认非重复（事项#94）';

COMMENT ON COLUMN public.opportunities.stall_alert_level IS '阶段停留预警级别: none/yellow/orange/red（事项#108）';

COMMENT ON COLUMN public.opportunities.est_gross_margin IS '预估毛利率%（事项#103）';

COMMENT ON COLUMN public.opportunities.strategic_value IS '战略价值: high/mid/low（事项#103）';

COMMENT ON COLUMN public.opportunities.derivative_value IS '衍生价值说明（事项#103）';

COMMENT ON COLUMN public.opportunities.battle_strategy IS '作战地图赢单策略（事项#121）';

COMMENT ON COLUMN public.opportunities.customer_budget IS '客户预算金额（事项#180 客户预算摸底）';

COMMENT ON COLUMN public.opportunities.budget_source IS '预算来源: direct客户直说/bid_file招标文件/history历史参考/industry行业基准/indirect间接了解（事项#180）';

COMMENT ON COLUMN public.opportunities.price_sensitivity IS '价格敏感度: high/mid/low（事项#180）';

COMMENT ON COLUMN public.opportunities.created_at IS '创建时间';

COMMENT ON COLUMN public.opportunities.updated_at IS '更新时间';

CREATE TABLE public.opportunity_close_records (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    close_type character varying(16) NOT NULL,
    close_reason text,
    final_amount numeric(12,2),
    won_competitor_id character varying(64),
    won_competitor_name character varying(256),
    competitor_price numeric(12,2),
    gap_analysis text,
    lessons_learned text,
    improvement text,
    closed_by character varying(128),
    closed_at character varying(32),
    created_at character varying(32),
    CONSTRAINT chk_opportunity_close_records_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

COMMENT ON TABLE public.opportunity_close_records IS '商机关单记录表（opportunity_close_records）';

COMMENT ON COLUMN public.opportunity_close_records.id IS '主键ID';

COMMENT ON COLUMN public.opportunity_close_records.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.opportunity_close_records.close_type IS '关单类型';

COMMENT ON COLUMN public.opportunity_close_records.close_reason IS '关单原因';

COMMENT ON COLUMN public.opportunity_close_records.final_amount IS '最终金额';

COMMENT ON COLUMN public.opportunity_close_records.won_competitor_id IS '赢单竞争对手ID';

COMMENT ON COLUMN public.opportunity_close_records.won_competitor_name IS '赢单竞争对手名称';

COMMENT ON COLUMN public.opportunity_close_records.competitor_price IS '竞争对手报价';

COMMENT ON COLUMN public.opportunity_close_records.gap_analysis IS '差距分析';

COMMENT ON COLUMN public.opportunity_close_records.lessons_learned IS '经验教训';

COMMENT ON COLUMN public.opportunity_close_records.improvement IS '改进';

COMMENT ON COLUMN public.opportunity_close_records.closed_by IS '关闭人';

COMMENT ON COLUMN public.opportunity_close_records.closed_at IS '关单时间';

COMMENT ON COLUMN public.opportunity_close_records.created_at IS '创建时间';

CREATE TABLE public.opportunity_collaboration (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    user_id character varying(64) NOT NULL,
    user_name character varying(128),
    role character varying(32) NOT NULL,
    joined_at character varying(32),
    created_at character varying(32),
    CONSTRAINT chk_opportunity_collaboration_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text)),
    CONSTRAINT chk_opportunity_collaboration_user_id_not_empty CHECK (((user_id)::text <> ''::text))
);

COMMENT ON TABLE public.opportunity_collaboration IS '商机协同表：跨部门协作人（opportunity_collaboration）';

COMMENT ON COLUMN public.opportunity_collaboration.id IS '主键ID';

COMMENT ON COLUMN public.opportunity_collaboration.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.opportunity_collaboration.user_id IS '用户ID';

COMMENT ON COLUMN public.opportunity_collaboration.user_name IS '用户名称';

COMMENT ON COLUMN public.opportunity_collaboration.role IS '角色';

COMMENT ON COLUMN public.opportunity_collaboration.joined_at IS '加入时间';

COMMENT ON COLUMN public.opportunity_collaboration.created_at IS '创建时间';

CREATE TABLE public.opportunity_competitors (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    competitor_name character varying(256) NOT NULL,
    competitor_product character varying(256),
    estimated_price numeric(12,2),
    price_level character varying(8) DEFAULT 'mid'::character varying,
    our_standing character varying(16) DEFAULT 'unknown'::character varying,
    our_advantage text,
    our_disadvantage text,
    strategy text,
    win_rate integer DEFAULT 0,
    status character varying(16) DEFAULT 'active'::character varying,
    is_winner boolean DEFAULT false,
    covered_contacts jsonb DEFAULT '[]'::jsonb,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_opportunity_competitors_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

COMMENT ON TABLE public.opportunity_competitors IS '商机竞争对手表（opportunity_competitors）';

COMMENT ON COLUMN public.opportunity_competitors.id IS '主键ID';

COMMENT ON COLUMN public.opportunity_competitors.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.opportunity_competitors.competitor_name IS '竞争对手名称';

COMMENT ON COLUMN public.opportunity_competitors.competitor_product IS '竞争对手产品';

COMMENT ON COLUMN public.opportunity_competitors.estimated_price IS '预计单价';

COMMENT ON COLUMN public.opportunity_competitors.price_level IS '价格水平: high/mid/low';

COMMENT ON COLUMN public.opportunity_competitors.our_standing IS '我方竞争地位';

COMMENT ON COLUMN public.opportunity_competitors.our_advantage IS '我方优势';

COMMENT ON COLUMN public.opportunity_competitors.our_disadvantage IS '我方劣势';

COMMENT ON COLUMN public.opportunity_competitors.strategy IS '策略';

COMMENT ON COLUMN public.opportunity_competitors.win_rate IS '历史赢率(百分比)';

COMMENT ON COLUMN public.opportunity_competitors.status IS '竞争对手状态: active/inactive';

COMMENT ON COLUMN public.opportunity_competitors.is_winner IS '是否中标方';

COMMENT ON COLUMN public.opportunity_competitors.covered_contacts IS '该竞品覆盖的联系人姓名列表(JSON)（事项#121 作战地图）';

COMMENT ON COLUMN public.opportunity_competitors.created_at IS '创建时间';

COMMENT ON COLUMN public.opportunity_competitors.updated_at IS '更新时间';

CREATE TABLE public.opportunity_follow_ups (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    follow_type character varying(16) NOT NULL,
    participants character varying(512),
    content text,
    customer_feedback text,
    next_action text,
    next_follow_time character varying(32),
    attachments jsonb DEFAULT '[]'::jsonb,
    contact_ids jsonb DEFAULT '[]'::jsonb,
    sentiment character varying(16),
    created_by character varying(128),
    created_at character varying(32),
    CONSTRAINT chk_opportunity_follow_ups_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

COMMENT ON TABLE public.opportunity_follow_ups IS '商机跟进记录表（opportunity_follow_ups）';

COMMENT ON COLUMN public.opportunity_follow_ups.id IS '主键ID';

COMMENT ON COLUMN public.opportunity_follow_ups.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.opportunity_follow_ups.follow_type IS '关注类型';

COMMENT ON COLUMN public.opportunity_follow_ups.participants IS '参与人列表(JSON)';

COMMENT ON COLUMN public.opportunity_follow_ups.content IS '内容';

COMMENT ON COLUMN public.opportunity_follow_ups.customer_feedback IS '客户反馈';

COMMENT ON COLUMN public.opportunity_follow_ups.next_action IS '下一个行动';

COMMENT ON COLUMN public.opportunity_follow_ups.next_follow_time IS '下一个关注时间';

COMMENT ON COLUMN public.opportunity_follow_ups.attachments IS '附件';

COMMENT ON COLUMN public.opportunity_follow_ups.contact_ids IS '联系人ID列表(JSON)';

COMMENT ON COLUMN public.opportunity_follow_ups.sentiment IS '客户情绪倾向';

COMMENT ON COLUMN public.opportunity_follow_ups.created_by IS '创建人';

COMMENT ON COLUMN public.opportunity_follow_ups.created_at IS '创建时间';

CREATE TABLE public.opportunity_predictions (
    id character varying(64) NOT NULL,
    period character varying(16) NOT NULL,
    opportunity_id character varying(64),
    weighted_amount numeric(12,2),
    target_amount numeric(12,2),
    achieved_rate numeric(5,2),
    accuracy_rate numeric(5,2),
    note text,
    created_at character varying(32),
    CONSTRAINT chk_opportunity_predictions_opportunity_id_not_empty CHECK (((opportunity_id IS NULL) OR ((opportunity_id)::text <> ''::text)))
);

COMMENT ON TABLE public.opportunity_predictions IS '商机业绩预测表（opportunity_predictions）';

COMMENT ON COLUMN public.opportunity_predictions.id IS '主键ID';

COMMENT ON COLUMN public.opportunity_predictions.period IS '期间';

COMMENT ON COLUMN public.opportunity_predictions.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.opportunity_predictions.weighted_amount IS '加权金额';

COMMENT ON COLUMN public.opportunity_predictions.target_amount IS '目标金额';

COMMENT ON COLUMN public.opportunity_predictions.achieved_rate IS '达成率';

COMMENT ON COLUMN public.opportunity_predictions.accuracy_rate IS '准确率';

COMMENT ON COLUMN public.opportunity_predictions.note IS '备注';

COMMENT ON COLUMN public.opportunity_predictions.created_at IS '创建时间';

CREATE TABLE public.opportunity_resources (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    resource_type character varying(32) NOT NULL,
    resource_desc text,
    assignee_id character varying(64),
    assignee_name character varying(128),
    status character varying(16) DEFAULT 'requested'::character varying,
    start_date character varying(32),
    end_date character varying(32),
    hours numeric(8,1) DEFAULT 0,
    note text,
    briefing text,
    outcome text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_opportunity_resources_assignee_id_not_empty CHECK (((assignee_id IS NULL) OR ((assignee_id)::text <> ''::text))),
    CONSTRAINT chk_opportunity_resources_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

COMMENT ON TABLE public.opportunity_resources IS '商机资源需求表：售前/交付资源申请（opportunity_resources）';

COMMENT ON COLUMN public.opportunity_resources.id IS '主键ID';

COMMENT ON COLUMN public.opportunity_resources.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.opportunity_resources.resource_type IS '资源类型';

COMMENT ON COLUMN public.opportunity_resources.resource_desc IS '资源描述';

COMMENT ON COLUMN public.opportunity_resources.assignee_id IS '处理人ID';

COMMENT ON COLUMN public.opportunity_resources.assignee_name IS '处理人姓名';

COMMENT ON COLUMN public.opportunity_resources.status IS '状态';

COMMENT ON COLUMN public.opportunity_resources.start_date IS '开始日期';

COMMENT ON COLUMN public.opportunity_resources.end_date IS '结束日期';

COMMENT ON COLUMN public.opportunity_resources.hours IS '小时数';

COMMENT ON COLUMN public.opportunity_resources.note IS '备注';

COMMENT ON COLUMN public.opportunity_resources.briefing IS '管理层支持简报/专家背景材料（事项#117/#118）';

COMMENT ON COLUMN public.opportunity_resources.outcome IS '参与结果记录（事项#117/#118）';

COMMENT ON COLUMN public.opportunity_resources.created_at IS '创建时间';

COMMENT ON COLUMN public.opportunity_resources.updated_at IS '更新时间';

CREATE TABLE public.opportunity_reviews (
    id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    period character varying(16),
    review_date character varying(32),
    organizer character varying(128),
    organizer_id character varying(64),
    attendee_ids jsonb DEFAULT '[]'::jsonb,
    opportunity_ids jsonb DEFAULT '[]'::jsonb,
    status character varying(32) DEFAULT 'draft'::character varying,
    summary text,
    decisions jsonb DEFAULT '[]'::jsonb,
    remark text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_opportunity_reviews_organizer_id_not_empty CHECK (((organizer_id IS NULL) OR ((organizer_id)::text <> ''::text)))
);

COMMENT ON TABLE public.opportunity_reviews IS '商机评审会表：评审决策记录（opportunity_reviews）';

COMMENT ON COLUMN public.opportunity_reviews.id IS '主键ID';

COMMENT ON COLUMN public.opportunity_reviews.title IS '评审会主题';

COMMENT ON COLUMN public.opportunity_reviews.period IS '周期 (2026-08 / 2026-W32)';

COMMENT ON COLUMN public.opportunity_reviews.review_date IS '评审日期';

COMMENT ON COLUMN public.opportunity_reviews.organizer IS '组织者';

COMMENT ON COLUMN public.opportunity_reviews.organizer_id IS '组织者ID';

COMMENT ON COLUMN public.opportunity_reviews.attendee_ids IS '参会人ID列表(JSON)';

COMMENT ON COLUMN public.opportunity_reviews.opportunity_ids IS '商机ID列表(JSON)';

COMMENT ON COLUMN public.opportunity_reviews.status IS 'draft/scheduled/in_progress/completed/cancelled';

COMMENT ON COLUMN public.opportunity_reviews.summary IS '评审总结';

COMMENT ON COLUMN public.opportunity_reviews.decisions IS '决议列表(JSON)';

COMMENT ON COLUMN public.opportunity_reviews.remark IS '备注';

COMMENT ON COLUMN public.opportunity_reviews.created_at IS '创建时间';

COMMENT ON COLUMN public.opportunity_reviews.updated_at IS '更新时间';

CREATE TABLE public.opportunity_scores (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    total_score numeric(5,2) DEFAULT 0,
    customer_value numeric(5,2) DEFAULT 0,
    amount_score numeric(5,2) DEFAULT 0,
    competition numeric(5,2) DEFAULT 0,
    solution_match numeric(5,2) DEFAULT 0,
    feasibility numeric(5,2) DEFAULT 0,
    payment_risk numeric(5,2) DEFAULT 0,
    calc_time character varying(32),
    note text,
    created_at character varying(32),
    CONSTRAINT chk_opportunity_scores_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

COMMENT ON TABLE public.opportunity_scores IS '商机评分表（opportunity_scores）';

COMMENT ON COLUMN public.opportunity_scores.id IS '主键ID';

COMMENT ON COLUMN public.opportunity_scores.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.opportunity_scores.total_score IS '总计评分';

COMMENT ON COLUMN public.opportunity_scores.customer_value IS '客户价值';

COMMENT ON COLUMN public.opportunity_scores.amount_score IS '金额评分';

COMMENT ON COLUMN public.opportunity_scores.competition IS '竞争情况';

COMMENT ON COLUMN public.opportunity_scores.solution_match IS '方案匹配';

COMMENT ON COLUMN public.opportunity_scores.feasibility IS '可行性';

COMMENT ON COLUMN public.opportunity_scores.payment_risk IS '回款风险';

COMMENT ON COLUMN public.opportunity_scores.calc_time IS '计算时间';

COMMENT ON COLUMN public.opportunity_scores.note IS '备注';

COMMENT ON COLUMN public.opportunity_scores.created_at IS '创建时间';

CREATE TABLE public.opportunity_stage_history (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    from_stage character varying(32),
    to_stage character varying(32) NOT NULL,
    reason text,
    evidence jsonb DEFAULT '[]'::jsonb,
    next_plan text,
    operator_id character varying(64),
    operator_name character varying(128),
    operated_at character varying(32),
    created_at character varying(32),
    CONSTRAINT chk_opportunity_stage_history_operator_id_not_empty CHECK (((operator_id IS NULL) OR ((operator_id)::text <> ''::text))),
    CONSTRAINT chk_opportunity_stage_history_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

COMMENT ON TABLE public.opportunity_stage_history IS '商机阶段变更历史表（opportunity_stage_history）';

COMMENT ON COLUMN public.opportunity_stage_history.id IS '主键ID';

COMMENT ON COLUMN public.opportunity_stage_history.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.opportunity_stage_history.from_stage IS '从阶段';

COMMENT ON COLUMN public.opportunity_stage_history.to_stage IS '至阶段';

COMMENT ON COLUMN public.opportunity_stage_history.reason IS '原因';

COMMENT ON COLUMN public.opportunity_stage_history.evidence IS '阶段佐证材料';

COMMENT ON COLUMN public.opportunity_stage_history.next_plan IS '下一个计划';

COMMENT ON COLUMN public.opportunity_stage_history.operator_id IS '操作人ID';

COMMENT ON COLUMN public.opportunity_stage_history.operator_name IS '操作人姓名';

COMMENT ON COLUMN public.opportunity_stage_history.operated_at IS '操作时间';

COMMENT ON COLUMN public.opportunity_stage_history.created_at IS '创建时间';

CREATE TABLE public.order_items (
    id character varying(64) NOT NULL,
    order_id character varying(64) NOT NULL,
    product_name character varying(256) NOT NULL,
    spec character varying(256),
    quantity numeric(10,2) NOT NULL,
    unit character varying(32),
    unit_price numeric(14,2) NOT NULL,
    discount numeric(5,2) DEFAULT 0,
    subtotal numeric(14,2) NOT NULL,
    remark text,
    sort_order integer DEFAULT 0,
    created_at timestamp with time zone DEFAULT now()
);

COMMENT ON TABLE public.order_items IS '订单明细表（order_items）';

COMMENT ON COLUMN public.order_items.id IS '主键ID';

COMMENT ON COLUMN public.order_items.order_id IS '订单ID';

COMMENT ON COLUMN public.order_items.product_name IS '产品名称';

COMMENT ON COLUMN public.order_items.spec IS '规格';

COMMENT ON COLUMN public.order_items.quantity IS '数量';

COMMENT ON COLUMN public.order_items.unit IS '单位';

COMMENT ON COLUMN public.order_items.unit_price IS '单位单价';

COMMENT ON COLUMN public.order_items.discount IS '折扣%';

COMMENT ON COLUMN public.order_items.subtotal IS '小计金额';

COMMENT ON COLUMN public.order_items.remark IS '备注';

COMMENT ON COLUMN public.order_items.sort_order IS '排序排序';

COMMENT ON COLUMN public.order_items.created_at IS '创建时间';

CREATE TABLE public.orders (
    id character varying(64) NOT NULL,
    order_number character varying(64) NOT NULL,
    contract_id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    order_type character varying(32),
    total_amount numeric(14,2) NOT NULL,
    discount_amount numeric(14,2) DEFAULT 0,
    final_amount numeric(14,2) NOT NULL,
    status character varying(32) DEFAULT 'draft'::character varying,
    shipping_address character varying(512),
    shipping_date date,
    delivery_date date,
    signoff_date date,
    signoff_by character varying(64),
    owner_id character varying(64),
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    shipping_carrier character varying(128),
    tracking_number character varying(128),
    close_reason text,
    closed_at character varying(32),
    closed_by character varying(64),
    CONSTRAINT chk_orders_owner_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.orders IS '订单表：合同签署后自动生成（orders）';

COMMENT ON COLUMN public.orders.id IS '主键ID';

COMMENT ON COLUMN public.orders.order_number IS '排序编号';

COMMENT ON COLUMN public.orders.contract_id IS '合同ID';

COMMENT ON COLUMN public.orders.customer_id IS '客户ID';

COMMENT ON COLUMN public.orders.order_type IS 'new(新购)/renewal(续约)/upsell(增购)/cross_sell(交叉销售)';

COMMENT ON COLUMN public.orders.total_amount IS '总金额';

COMMENT ON COLUMN public.orders.discount_amount IS '折扣金额';

COMMENT ON COLUMN public.orders.final_amount IS '最终金额';

COMMENT ON COLUMN public.orders.status IS 'draft/approved/shipping/delivered/completed/canceled';

COMMENT ON COLUMN public.orders.shipping_address IS '发货地址';

COMMENT ON COLUMN public.orders.shipping_date IS '发货日期';

COMMENT ON COLUMN public.orders.delivery_date IS '交付日期';

COMMENT ON COLUMN public.orders.signoff_date IS '签收日期';

COMMENT ON COLUMN public.orders.signoff_by IS '签收人';

COMMENT ON COLUMN public.orders.owner_id IS '负责人ID';

COMMENT ON COLUMN public.orders.remark IS '备注';

COMMENT ON COLUMN public.orders.created_at IS '创建时间';

COMMENT ON COLUMN public.orders.updated_at IS '更新时间';

CREATE TABLE public.outbound_scripts (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    scene character varying(64),
    content text,
    created_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32)
);

CREATE TABLE public.outbound_tasks (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    target_desc character varying(512),
    script_id character varying(64),
    owner_id character varying(64),
    owner_name character varying(128),
    status character varying(16) DEFAULT 'pending'::character varying,
    total_count integer DEFAULT 0,
    called_count integer DEFAULT 0,
    connected_count integer DEFAULT 0,
    deadline character varying(32),
    created_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_outbound_tasks_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text))),
    CONSTRAINT chk_outbound_tasks_script_id_not_empty CHECK (((script_id IS NULL) OR ((script_id)::text <> ''::text)))
);

CREATE TABLE public.partner_commissions (
    id character varying(64) NOT NULL,
    partner_id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    opportunity_name character varying(256),
    amount numeric(14,2) DEFAULT 0,
    rate numeric(5,2) DEFAULT 0,
    status character varying(16) DEFAULT 'pending'::character varying,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_partner_commissions_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text)),
    CONSTRAINT chk_partner_commissions_partner_id_not_empty CHECK (((partner_id)::text <> ''::text))
);

COMMENT ON TABLE public.partner_commissions IS '伙伴分成表：赢单自动生成的分成记录（partner_commissions）';

COMMENT ON COLUMN public.partner_commissions.id IS '主键ID';

COMMENT ON COLUMN public.partner_commissions.partner_id IS '伙伴ID';

COMMENT ON COLUMN public.partner_commissions.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.partner_commissions.opportunity_name IS '商机名称';

COMMENT ON COLUMN public.partner_commissions.amount IS '分成金额';

COMMENT ON COLUMN public.partner_commissions.rate IS '分成比例%';

COMMENT ON COLUMN public.partner_commissions.status IS 'pending/paid';

COMMENT ON COLUMN public.partner_commissions.created_at IS '创建时间';

COMMENT ON COLUMN public.partner_commissions.updated_at IS '更新时间';

CREATE TABLE public.partners (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    type character varying(32) DEFAULT 'integrator'::character varying,
    contact_name character varying(128),
    phone character varying(32),
    email character varying(128),
    commission_rate numeric(5,2) DEFAULT 0,
    note text,
    status character varying(16) DEFAULT 'active'::character varying,
    created_at character varying(32),
    updated_at character varying(32)
);

COMMENT ON TABLE public.partners IS '合作伙伴表：集成商/ISV/渠道伙伴档案（partners）';

COMMENT ON COLUMN public.partners.id IS '主键ID';

COMMENT ON COLUMN public.partners.name IS '伙伴名称';

COMMENT ON COLUMN public.partners.type IS '类型: integrator/isv/channel';

COMMENT ON COLUMN public.partners.contact_name IS '联系人';

COMMENT ON COLUMN public.partners.phone IS '电话';

COMMENT ON COLUMN public.partners.email IS '邮箱';

COMMENT ON COLUMN public.partners.commission_rate IS '默认分成比例%';

COMMENT ON COLUMN public.partners.note IS '备注';

COMMENT ON COLUMN public.partners.status IS 'active/inactive';

COMMENT ON COLUMN public.partners.created_at IS '创建时间';

COMMENT ON COLUMN public.partners.updated_at IS '更新时间';

CREATE TABLE public.payment_records (
    id character varying(64) NOT NULL,
    contract_id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    payment_plan_id character varying(64),
    invoice_id character varying(64),
    amount numeric(14,2) NOT NULL,
    payment_date date NOT NULL,
    payment_method character varying(32),
    bank_account character varying(128),
    reference_no character varying(128),
    confirmer_id character varying(64),
    confirmed_at timestamp with time zone,
    status character varying(32) DEFAULT 'pending'::character varying,
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    evidence_urls jsonb DEFAULT '[]'::jsonb,
    CONSTRAINT chk_payment_records_confirmer_not_empty CHECK (((confirmer_id IS NULL) OR ((confirmer_id)::text <> ''::text))),
    CONSTRAINT chk_payment_records_invoice_not_empty CHECK (((invoice_id IS NULL) OR ((invoice_id)::text <> ''::text))),
    CONSTRAINT chk_payment_records_payment_plan_not_empty CHECK (((payment_plan_id IS NULL) OR ((payment_plan_id)::text <> ''::text)))
);

COMMENT ON TABLE public.payment_records IS '回款记录表（payment_records）';

COMMENT ON COLUMN public.payment_records.id IS '主键ID';

COMMENT ON COLUMN public.payment_records.contract_id IS '合同ID';

COMMENT ON COLUMN public.payment_records.customer_id IS '客户ID';

COMMENT ON COLUMN public.payment_records.payment_plan_id IS '关联付款计划';

COMMENT ON COLUMN public.payment_records.invoice_id IS '关联发票';

COMMENT ON COLUMN public.payment_records.amount IS '金额';

COMMENT ON COLUMN public.payment_records.payment_date IS '回款日期';

COMMENT ON COLUMN public.payment_records.payment_method IS 'bank_transfer(银行转账)/check(支票)/cash(现金)/other';

COMMENT ON COLUMN public.payment_records.bank_account IS '收款账号';

COMMENT ON COLUMN public.payment_records.reference_no IS '银行流水号';

COMMENT ON COLUMN public.payment_records.confirmer_id IS '确认人';

COMMENT ON COLUMN public.payment_records.confirmed_at IS '确认时间';

COMMENT ON COLUMN public.payment_records.status IS 'pending/confirmed/rejected';

COMMENT ON COLUMN public.payment_records.remark IS '备注';

COMMENT ON COLUMN public.payment_records.created_at IS '创建时间';

COMMENT ON COLUMN public.payment_records.updated_at IS '更新时间';

CREATE TABLE public.permissions (
    id character varying(64) NOT NULL,
    code character varying(100) NOT NULL,
    name character varying(100) NOT NULL,
    module character varying(50) NOT NULL,
    action character varying(20) NOT NULL,
    description character varying(512),
    created_at timestamp with time zone DEFAULT now()
);

COMMENT ON TABLE public.permissions IS '权限点表：独立于菜单的 资源:操作 权限点（permissions）';

COMMENT ON COLUMN public.permissions.id IS '主键ID';

COMMENT ON COLUMN public.permissions.code IS '权限编码（如 customer:view）';

COMMENT ON COLUMN public.permissions.name IS '权限名称';

COMMENT ON COLUMN public.permissions.module IS '所属模块（customer/opportunity/project 等）';

COMMENT ON COLUMN public.permissions.action IS '操作类型（view/edit/approve/export 等）';

COMMENT ON COLUMN public.permissions.description IS '描述';

COMMENT ON COLUMN public.permissions.created_at IS '创建时间';

CREATE TABLE public.poc_issues (
    id character varying(64) NOT NULL,
    poc_id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    description text,
    severity character varying(16) DEFAULT 'normal'::character varying,
    impact_scope text,
    workaround text,
    assignee_id character varying(64),
    assignee_name character varying(128),
    status character varying(16) DEFAULT 'open'::character varying,
    resolution text,
    resolved_at character varying(32),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_poc_issues_assignee_id_not_empty CHECK (((assignee_id IS NULL) OR ((assignee_id)::text <> ''::text))),
    CONSTRAINT chk_poc_issues_poc_id_not_empty CHECK (((poc_id)::text <> ''::text))
);

COMMENT ON TABLE public.poc_issues IS 'POC问题表：POC过程问题跟踪（事项#159）（poc_issues）';

COMMENT ON COLUMN public.poc_issues.id IS '主键ID';

COMMENT ON COLUMN public.poc_issues.poc_id IS '关联POC项目ID';

COMMENT ON COLUMN public.poc_issues.title IS '问题标题';

COMMENT ON COLUMN public.poc_issues.description IS '问题描述与复现步骤';

COMMENT ON COLUMN public.poc_issues.severity IS '严重程度: blocking阻断/serious严重/normal一般/suggestion建议';

COMMENT ON COLUMN public.poc_issues.impact_scope IS '影响范围';

COMMENT ON COLUMN public.poc_issues.workaround IS '临时解决方案';

COMMENT ON COLUMN public.poc_issues.assignee_id IS '处理人ID';

COMMENT ON COLUMN public.poc_issues.assignee_name IS '处理人姓名';

COMMENT ON COLUMN public.poc_issues.status IS '状态: open待处理/in_progress处理中/resolved已解决/closed已关闭';

COMMENT ON COLUMN public.poc_issues.resolution IS '解决方案';

COMMENT ON COLUMN public.poc_issues.resolved_at IS '解决时间';

COMMENT ON COLUMN public.poc_issues.created_at IS '创建时间';

COMMENT ON COLUMN public.poc_issues.updated_at IS '更新时间';

CREATE TABLE public.poc_projects (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    objective text,
    scope text,
    success_criteria jsonb DEFAULT '[]'::jsonb,
    start_date character varying(32),
    end_date character varying(32),
    status character varying(16) DEFAULT 'planned'::character varying,
    plan_content text,
    report_content text,
    customer_confirm character varying(16) DEFAULT 'pending'::character varying,
    confirm_note text,
    confirmed_at character varying(32),
    next_intent character varying(32),
    labor_cost numeric(12,2) DEFAULT 0,
    env_cost numeric(12,2) DEFAULT 0,
    license_cost numeric(12,2) DEFAULT 0,
    travel_cost numeric(12,2) DEFAULT 0,
    total_cost numeric(12,2) DEFAULT 0,
    owner_id character varying(64),
    owner_name character varying(128),
    created_at character varying(32),
    updated_at character varying(32),
    deployed_at character varying(32),
    env_expire_at character varying(32),
    env_status character varying(16),
    env_url character varying(256),
    recycled_at character varying(32),
    CONSTRAINT chk_poc_projects_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text)),
    CONSTRAINT chk_poc_projects_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.poc_projects IS 'POC验证表：POC项目全过程管理（事项#153-#164）（poc_projects）';

COMMENT ON COLUMN public.poc_projects.id IS '主键ID';

COMMENT ON COLUMN public.poc_projects.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.poc_projects.name IS 'POC名称';

COMMENT ON COLUMN public.poc_projects.objective IS 'POC目标';

COMMENT ON COLUMN public.poc_projects.scope IS '验证范围';

COMMENT ON COLUMN public.poc_projects.success_criteria IS '成功标准(JSON数组: name/type/target/actual/passed)';

COMMENT ON COLUMN public.poc_projects.start_date IS '开始日期';

COMMENT ON COLUMN public.poc_projects.end_date IS '结束日期';

COMMENT ON COLUMN public.poc_projects.status IS '状态: planned计划中/in_progress进行中/completed已完成/confirmed客户确认通过/rejected客户确认不通过/closed已关闭';

COMMENT ON COLUMN public.poc_projects.plan_content IS 'POC方案(技术方案/环境/数据/计划)';

COMMENT ON COLUMN public.poc_projects.report_content IS 'POC验证报告';

COMMENT ON COLUMN public.poc_projects.customer_confirm IS '客户确认结果: pending待确认/passed通过/failed不通过';

COMMENT ON COLUMN public.poc_projects.confirm_note IS '确认说明与下一步意向备注';

COMMENT ON COLUMN public.poc_projects.confirmed_at IS '客户确认时间';

COMMENT ON COLUMN public.poc_projects.next_intent IS '下一步意向: sign签约/expand扩大POC/terminate终止';

COMMENT ON COLUMN public.poc_projects.labor_cost IS '人力成本';

COMMENT ON COLUMN public.poc_projects.env_cost IS '环境成本(服务器/云资源)';

COMMENT ON COLUMN public.poc_projects.license_cost IS '许可证成本';

COMMENT ON COLUMN public.poc_projects.travel_cost IS '差旅成本';

COMMENT ON COLUMN public.poc_projects.total_cost IS 'POC总成本';

COMMENT ON COLUMN public.poc_projects.owner_id IS '负责人ID';

COMMENT ON COLUMN public.poc_projects.owner_name IS '负责人姓名';

COMMENT ON COLUMN public.poc_projects.created_at IS '创建时间';

COMMENT ON COLUMN public.poc_projects.updated_at IS '更新时间';

CREATE TABLE public.presales_research_records (
    id character varying(64) NOT NULL,
    research_task_id character varying(64),
    opportunity_id character varying(64) NOT NULL,
    record_type character varying(32) DEFAULT 'interview'::character varying,
    title character varying(256),
    interviewee_role character varying(32),
    interviewee character varying(256),
    content text,
    key_requirements jsonb DEFAULT '[]'::jsonb,
    issues jsonb DEFAULT '[]'::jsonb,
    next_action text,
    researched_at character varying(32),
    recorded_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32),
    recording_file character varying(256),
    transcribe_status character varying(16),
    transcript text,
    CONSTRAINT chk_presales_research_records_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

COMMENT ON TABLE public.presales_research_records IS '售前调研记录表：访谈/现场调研记录（事项#123/#124）（presales_research_records）';

COMMENT ON COLUMN public.presales_research_records.id IS '主键ID';

COMMENT ON COLUMN public.presales_research_records.research_task_id IS '关联调研任务ID';

COMMENT ON COLUMN public.presales_research_records.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.presales_research_records.record_type IS '记录类型: interview访谈/onsite现场/questionnaire问卷/remote远程/other其他';

COMMENT ON COLUMN public.presales_research_records.title IS '标题';

COMMENT ON COLUMN public.presales_research_records.interviewee_role IS '访谈对象层级: management管理层/business业务层/technical技术层';

COMMENT ON COLUMN public.presales_research_records.interviewee IS '访谈对象/参与人';

COMMENT ON COLUMN public.presales_research_records.content IS '调研内容记录';

COMMENT ON COLUMN public.presales_research_records.key_requirements IS '关键需求点(JSON数组)';

COMMENT ON COLUMN public.presales_research_records.issues IS '发现的问题与约束(JSON数组)';

COMMENT ON COLUMN public.presales_research_records.next_action IS '下一步行动';

COMMENT ON COLUMN public.presales_research_records.researched_at IS '调研时间';

COMMENT ON COLUMN public.presales_research_records.recorded_by IS '记录人';

COMMENT ON COLUMN public.presales_research_records.created_at IS '创建时间';

COMMENT ON COLUMN public.presales_research_records.updated_at IS '更新时间';

CREATE TABLE public.presales_research_tasks (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    customer_id character varying(64),
    title character varying(256) NOT NULL,
    research_type character varying(32) DEFAULT 'interview'::character varying,
    background text,
    outline text,
    planned_at character varying(32),
    location character varying(256),
    participants jsonb DEFAULT '[]'::jsonb,
    status character varying(16) DEFAULT 'pending'::character varying,
    assignee_id character varying(64),
    assignee_name character varying(128),
    completed_at character varying(32),
    note text,
    created_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_presales_research_tasks_assignee_id_not_empty CHECK (((assignee_id IS NULL) OR ((assignee_id)::text <> ''::text))),
    CONSTRAINT chk_presales_research_tasks_customer_id_not_empty CHECK (((customer_id IS NULL) OR ((customer_id)::text <> ''::text))),
    CONSTRAINT chk_presales_research_tasks_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

COMMENT ON TABLE public.presales_research_tasks IS '售前调研任务表：关联商机的调研任务单（事项#122）（presales_research_tasks）';

COMMENT ON COLUMN public.presales_research_tasks.id IS '主键ID';

COMMENT ON COLUMN public.presales_research_tasks.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.presales_research_tasks.customer_id IS '客户ID';

COMMENT ON COLUMN public.presales_research_tasks.title IS '调研任务标题';

COMMENT ON COLUMN public.presales_research_tasks.research_type IS '调研方式: interview访谈/onsite现场/questionnaire问卷/remote远程';

COMMENT ON COLUMN public.presales_research_tasks.background IS '客户背景汇总';

COMMENT ON COLUMN public.presales_research_tasks.outline IS '调研提纲';

COMMENT ON COLUMN public.presales_research_tasks.planned_at IS '计划调研时间';

COMMENT ON COLUMN public.presales_research_tasks.location IS '调研地点';

COMMENT ON COLUMN public.presales_research_tasks.participants IS '参与人列表(JSON)';

COMMENT ON COLUMN public.presales_research_tasks.status IS '状态: pending/in_progress/completed/cancelled';

COMMENT ON COLUMN public.presales_research_tasks.assignee_id IS '负责售前ID';

COMMENT ON COLUMN public.presales_research_tasks.assignee_name IS '负责售前姓名';

COMMENT ON COLUMN public.presales_research_tasks.completed_at IS '完成时间';

COMMENT ON COLUMN public.presales_research_tasks.note IS '备注';

COMMENT ON COLUMN public.presales_research_tasks.created_by IS '创建人';

COMMENT ON COLUMN public.presales_research_tasks.created_at IS '创建时间';

COMMENT ON COLUMN public.presales_research_tasks.updated_at IS '更新时间';

CREATE TABLE public.presales_tasks (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    task_type character varying(32) NOT NULL,
    title character varying(256) NOT NULL,
    description text,
    priority character varying(8) DEFAULT 'normal'::character varying,
    assignee_id character varying(64),
    assignee_name character varying(128),
    status character varying(16) DEFAULT 'pending'::character varying,
    due_date character varying(32),
    completed_at character varying(32),
    deliverables jsonb DEFAULT '[]'::jsonb,
    created_at character varying(32),
    updated_at character varying(32),
    start_date character varying(32),
    CONSTRAINT chk_presales_tasks_assignee_id_not_empty CHECK (((assignee_id IS NULL) OR ((assignee_id)::text <> ''::text))),
    CONSTRAINT chk_presales_tasks_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

COMMENT ON TABLE public.presales_tasks IS '售前任务表（presales_tasks）';

COMMENT ON COLUMN public.presales_tasks.id IS '主键ID';

COMMENT ON COLUMN public.presales_tasks.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.presales_tasks.task_type IS '任务类型';

COMMENT ON COLUMN public.presales_tasks.title IS '标题';

COMMENT ON COLUMN public.presales_tasks.description IS '描述';

COMMENT ON COLUMN public.presales_tasks.priority IS '优先级';

COMMENT ON COLUMN public.presales_tasks.assignee_id IS '处理人ID';

COMMENT ON COLUMN public.presales_tasks.assignee_name IS '处理人姓名';

COMMENT ON COLUMN public.presales_tasks.status IS '状态';

COMMENT ON COLUMN public.presales_tasks.due_date IS '截止日期';

COMMENT ON COLUMN public.presales_tasks.completed_at IS '完成时间';

COMMENT ON COLUMN public.presales_tasks.deliverables IS '交付物';

COMMENT ON COLUMN public.presales_tasks.created_at IS '创建时间';

COMMENT ON COLUMN public.presales_tasks.updated_at IS '更新时间';

CREATE TABLE public.presales_work_hours (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    user_id character varying(64) NOT NULL,
    user_name character varying(128),
    work_type character varying(32) NOT NULL,
    hours numeric(5,1) DEFAULT 0,
    description text,
    work_date character varying(32),
    status character varying(16) DEFAULT 'draft'::character varying,
    approved_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_presales_work_hours_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text)),
    CONSTRAINT chk_presales_work_hours_user_id_not_empty CHECK (((user_id)::text <> ''::text))
);

COMMENT ON TABLE public.presales_work_hours IS '售前工时表（presales_work_hours）';

COMMENT ON COLUMN public.presales_work_hours.id IS '主键ID';

COMMENT ON COLUMN public.presales_work_hours.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.presales_work_hours.user_id IS '用户ID';

COMMENT ON COLUMN public.presales_work_hours.user_name IS '用户名称';

COMMENT ON COLUMN public.presales_work_hours.work_type IS '工作类型';

COMMENT ON COLUMN public.presales_work_hours.hours IS '小时数';

COMMENT ON COLUMN public.presales_work_hours.description IS '描述';

COMMENT ON COLUMN public.presales_work_hours.work_date IS '工作日期';

COMMENT ON COLUMN public.presales_work_hours.status IS '状态';

COMMENT ON COLUMN public.presales_work_hours.approved_by IS '审批人';

COMMENT ON COLUMN public.presales_work_hours.created_at IS '创建时间';

COMMENT ON COLUMN public.presales_work_hours.updated_at IS '更新时间';

CREATE TABLE public.products (
    id character varying(64) NOT NULL,
    product_code character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    description text,
    category character varying(32) DEFAULT 'product'::character varying NOT NULL,
    sub_category character varying(64),
    unit character varying(32) DEFAULT '套'::character varying,
    unit_price numeric(15,2) DEFAULT 0,
    cost_price numeric(15,2) DEFAULT 0,
    currency character varying(8) DEFAULT 'CNY'::character varying,
    specifications jsonb DEFAULT '[]'::jsonb,
    tags jsonb DEFAULT '[]'::jsonb,
    image_url character varying(512),
    status character varying(32) DEFAULT 'active'::character varying,
    min_order_qty integer DEFAULT 1,
    lead_time integer DEFAULT 0,
    related_products jsonb DEFAULT '[]'::jsonb,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);

COMMENT ON TABLE public.products IS '产品/服务目录表（products）';

COMMENT ON COLUMN public.products.id IS '主键ID';

COMMENT ON COLUMN public.products.product_code IS '产品编码';

COMMENT ON COLUMN public.products.name IS '名称';

COMMENT ON COLUMN public.products.description IS '描述';

COMMENT ON COLUMN public.products.category IS 'product/service/solution';

COMMENT ON COLUMN public.products.sub_category IS '子分类';

COMMENT ON COLUMN public.products.unit IS '单位';

COMMENT ON COLUMN public.products.unit_price IS '单位单价';

COMMENT ON COLUMN public.products.cost_price IS '成本单价';

COMMENT ON COLUMN public.products.currency IS '币种';

COMMENT ON COLUMN public.products.specifications IS '规格参数(JSON)';

COMMENT ON COLUMN public.products.tags IS '标签列表(JSON)';

COMMENT ON COLUMN public.products.image_url IS '图片链接';

COMMENT ON COLUMN public.products.status IS 'active/inactive/archived';

COMMENT ON COLUMN public.products.min_order_qty IS '最小起订量';

COMMENT ON COLUMN public.products.lead_time IS '交付周期（天）';

COMMENT ON COLUMN public.products.related_products IS '相关产品';

COMMENT ON COLUMN public.products.created_at IS '创建时间';

COMMENT ON COLUMN public.products.updated_at IS '更新时间';

CREATE TABLE public.project_acceptances (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    acceptance_type character varying(32),
    name character varying(256) NOT NULL,
    description text,
    acceptance_criteria text,
    planned_date date,
    actual_date date,
    status character varying(32) DEFAULT 'pending'::character varying,
    deliverable_ids jsonb,
    issues_found jsonb,
    customer_signoff_by character varying(64),
    customer_signoff_at timestamp with time zone,
    internal_signoff_by character varying(64),
    internal_signoff_at timestamp with time zone,
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    milestone_id character varying(64),
    CONSTRAINT chk_project_acceptances_milestone_id_not_empty CHECK (((milestone_id IS NULL) OR ((milestone_id)::text <> ''::text))),
    CONSTRAINT chk_project_acceptances_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.project_acceptances IS '项目验收记录表（project_acceptances）';

COMMENT ON COLUMN public.project_acceptances.id IS '主键ID';

COMMENT ON COLUMN public.project_acceptances.project_id IS '项目ID';

COMMENT ON COLUMN public.project_acceptances.acceptance_type IS 'milestone(里程碑验收)/phase(阶段验收)/final(最终验收)/trial(试运行验收)';

COMMENT ON COLUMN public.project_acceptances.name IS '名称';

COMMENT ON COLUMN public.project_acceptances.description IS '描述';

COMMENT ON COLUMN public.project_acceptances.acceptance_criteria IS '验收标准';

COMMENT ON COLUMN public.project_acceptances.planned_date IS '计划日期';

COMMENT ON COLUMN public.project_acceptances.actual_date IS '实际日期';

COMMENT ON COLUMN public.project_acceptances.status IS 'pending/internal_check/submitted/customer_review/passed/failed';

COMMENT ON COLUMN public.project_acceptances.deliverable_ids IS '关联交付物';

COMMENT ON COLUMN public.project_acceptances.issues_found IS '验收发现问题';

COMMENT ON COLUMN public.project_acceptances.customer_signoff_by IS '客户签收人';

COMMENT ON COLUMN public.project_acceptances.customer_signoff_at IS '客户签收时间';

COMMENT ON COLUMN public.project_acceptances.internal_signoff_by IS '内部签收人';

COMMENT ON COLUMN public.project_acceptances.internal_signoff_at IS '内部签收时间';

COMMENT ON COLUMN public.project_acceptances.remark IS '备注';

COMMENT ON COLUMN public.project_acceptances.created_at IS '创建时间';

COMMENT ON COLUMN public.project_acceptances.updated_at IS '更新时间';

COMMENT ON COLUMN public.project_acceptances.milestone_id IS '关联项目里程碑 ID（验收开票按里程碑匹配付款期次）';

CREATE TABLE public.project_baselines (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    version integer NOT NULL,
    scope_summary text,
    schedule_snapshot jsonb DEFAULT '{}'::jsonb,
    cost_snapshot jsonb DEFAULT '{}'::jsonb,
    approved_at timestamp with time zone,
    approved_by character varying(64),
    change_request_id character varying(64),
    remark text,
    created_at timestamp with time zone DEFAULT now()
);

COMMENT ON TABLE public.project_baselines IS '项目范围/计划基线版本（PL1，变更对比基准）';

CREATE TABLE public.project_changes (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    change_type character varying(32),
    title character varying(256) NOT NULL,
    description text NOT NULL,
    reason text,
    impact_analysis text,
    impact_cost numeric(14,2),
    impact_schedule integer,
    status character varying(32) DEFAULT 'submitted'::character varying,
    applicant_id character varying(64),
    ccb_members jsonb,
    approver_id character varying(64),
    approved_at timestamp with time zone,
    implemented_at timestamp with time zone,
    verified_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_project_changes_applicant_id_not_empty CHECK (((applicant_id IS NULL) OR ((applicant_id)::text <> ''::text))),
    CONSTRAINT chk_project_changes_approver_id_not_empty CHECK (((approver_id IS NULL) OR ((approver_id)::text <> ''::text))),
    CONSTRAINT chk_project_changes_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.project_changes IS '项目变更记录表（project_changes）';

COMMENT ON COLUMN public.project_changes.id IS '主键ID';

COMMENT ON COLUMN public.project_changes.project_id IS '项目ID';

COMMENT ON COLUMN public.project_changes.change_type IS 'scope(范围)/schedule(进度)/cost(成本)/resource(资源)/technical(技术)';

COMMENT ON COLUMN public.project_changes.title IS '标题';

COMMENT ON COLUMN public.project_changes.description IS '描述';

COMMENT ON COLUMN public.project_changes.reason IS '原因';

COMMENT ON COLUMN public.project_changes.impact_analysis IS '影响分析';

COMMENT ON COLUMN public.project_changes.impact_cost IS '变更成本影响';

COMMENT ON COLUMN public.project_changes.impact_schedule IS '进度影响天数';

COMMENT ON COLUMN public.project_changes.status IS 'submitted/under_review/approved/rejected/implemented/verified';

COMMENT ON COLUMN public.project_changes.applicant_id IS '申请人ID';

COMMENT ON COLUMN public.project_changes.ccb_members IS 'CCB成员';

COMMENT ON COLUMN public.project_changes.approver_id IS '审批人ID';

COMMENT ON COLUMN public.project_changes.approved_at IS '批准时间';

COMMENT ON COLUMN public.project_changes.implemented_at IS '已实施时间';

COMMENT ON COLUMN public.project_changes.verified_at IS '验证时间';

COMMENT ON COLUMN public.project_changes.created_at IS '创建时间';

COMMENT ON COLUMN public.project_changes.updated_at IS '更新时间';

CREATE TABLE public.project_deliverables (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    milestone_id character varying(64),
    name character varying(256) NOT NULL,
    deliverable_type character varying(32),
    description text,
    file_url character varying(512),
    file_size bigint,
    version character varying(32) DEFAULT 'v1.0'::character varying,
    status character varying(32) DEFAULT 'draft'::character varying,
    submitted_at timestamp with time zone,
    accepted_at timestamp with time zone,
    accepted_by character varying(64),
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_project_deliverables_milestone_id_not_empty CHECK (((milestone_id IS NULL) OR ((milestone_id)::text <> ''::text))),
    CONSTRAINT chk_project_deliverables_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.project_deliverables IS '项目交付物表（project_deliverables）';

COMMENT ON COLUMN public.project_deliverables.id IS '主键ID';

COMMENT ON COLUMN public.project_deliverables.project_id IS '项目ID';

COMMENT ON COLUMN public.project_deliverables.milestone_id IS '里程碑ID';

COMMENT ON COLUMN public.project_deliverables.name IS '名称';

COMMENT ON COLUMN public.project_deliverables.deliverable_type IS 'document(文档)/code(代码)/config(配置)/binary(二进制)/design(设计稿)/manual(手册)';

COMMENT ON COLUMN public.project_deliverables.description IS '描述';

COMMENT ON COLUMN public.project_deliverables.file_url IS '文件链接';

COMMENT ON COLUMN public.project_deliverables.file_size IS '文件大小';

COMMENT ON COLUMN public.project_deliverables.version IS '版本';

COMMENT ON COLUMN public.project_deliverables.status IS 'draft/submitted/reviewed/accepted/rejected';

COMMENT ON COLUMN public.project_deliverables.submitted_at IS '提交时间';

COMMENT ON COLUMN public.project_deliverables.accepted_at IS '接受时间';

COMMENT ON COLUMN public.project_deliverables.accepted_by IS '接受操作人';

COMMENT ON COLUMN public.project_deliverables.remark IS '备注';

COMMENT ON COLUMN public.project_deliverables.created_at IS '创建时间';

COMMENT ON COLUMN public.project_deliverables.updated_at IS '更新时间';

CREATE TABLE public.project_documents (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    doc_category character varying(32),
    title character varying(256) NOT NULL,
    description text,
    file_url character varying(512) NOT NULL,
    file_size bigint,
    file_type character varying(32),
    version character varying(32) DEFAULT 'v1.0'::character varying,
    is_baseline boolean DEFAULT false,
    author_id character varying(64),
    tags jsonb,
    sort_order integer DEFAULT 0,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_project_documents_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.project_documents IS '项目文档表（project_documents）';

COMMENT ON COLUMN public.project_documents.id IS '主键ID';

COMMENT ON COLUMN public.project_documents.project_id IS '项目ID';

COMMENT ON COLUMN public.project_documents.doc_category IS 'charter(章程)/plan(计划)/srs(需求规格)/design(设计)/test(测试)/deploy(部署)/acceptance(验收)/manual(手册)/other';

COMMENT ON COLUMN public.project_documents.title IS '标题';

COMMENT ON COLUMN public.project_documents.description IS '描述';

COMMENT ON COLUMN public.project_documents.file_url IS '文件链接';

COMMENT ON COLUMN public.project_documents.file_size IS '文件大小';

COMMENT ON COLUMN public.project_documents.file_type IS 'pdf/docx/xlsx/pptx/md/html/zip/other';

COMMENT ON COLUMN public.project_documents.version IS '版本';

COMMENT ON COLUMN public.project_documents.is_baseline IS '是否基线版本';

COMMENT ON COLUMN public.project_documents.author_id IS '作者ID';

COMMENT ON COLUMN public.project_documents.tags IS '标签列表(JSON)';

COMMENT ON COLUMN public.project_documents.sort_order IS '排序排序';

COMMENT ON COLUMN public.project_documents.created_at IS '创建时间';

COMMENT ON COLUMN public.project_documents.updated_at IS '更新时间';

CREATE TABLE public.project_health_snapshots (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    status character varying(16) NOT NULL,
    score integer,
    dimensions jsonb DEFAULT '{}'::jsonb,
    reasons jsonb DEFAULT '[]'::jsonb,
    next_actions jsonb DEFAULT '[]'::jsonb,
    source character varying(16) DEFAULT 'system'::character varying,
    override_by character varying(64),
    override_reason text,
    created_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_health_source CHECK (((source)::text = ANY ((ARRAY['system'::character varying, 'manual'::character varying])::text[]))),
    CONSTRAINT chk_health_status CHECK (((status)::text = ANY ((ARRAY['green'::character varying, 'yellow'::character varying, 'red'::character varying])::text[])))
);

COMMENT ON TABLE public.project_health_snapshots IS '项目健康度趋势快照（PL1，区分系统计算与人工覆盖）';

COMMENT ON COLUMN public.project_health_snapshots.source IS 'system系统计算/manual人工覆盖（覆盖须填 override_reason）';

CREATE TABLE public.project_initiations (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    business_case text,
    objectives jsonb DEFAULT '[]'::jsonb,
    scope text,
    exclusions text,
    constraints text,
    assumptions text,
    budget numeric(14,2),
    roi text,
    risks jsonb DEFAULT '[]'::jsonb,
    stakeholders jsonb DEFAULT '[]'::jsonb,
    charter_file character varying(512),
    status character varying(32) DEFAULT 'draft'::character varying,
    submitted_by character varying(64),
    submitted_at timestamp with time zone,
    approved_by character varying(64),
    approved_at timestamp with time zone,
    approval_comment text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_project_initiations_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.project_initiations IS '项目立项申请表（project_initiations）';

COMMENT ON COLUMN public.project_initiations.id IS '主键ID';

COMMENT ON COLUMN public.project_initiations.project_id IS '项目ID';

COMMENT ON COLUMN public.project_initiations.business_case IS '商业论证';

COMMENT ON COLUMN public.project_initiations.objectives IS '项目目标';

COMMENT ON COLUMN public.project_initiations.scope IS '项目范围';

COMMENT ON COLUMN public.project_initiations.exclusions IS '除外范围';

COMMENT ON COLUMN public.project_initiations.constraints IS '约束条件';

COMMENT ON COLUMN public.project_initiations.assumptions IS '假设条件';

COMMENT ON COLUMN public.project_initiations.budget IS '批准预算';

COMMENT ON COLUMN public.project_initiations.roi IS '投资回报分析';

COMMENT ON COLUMN public.project_initiations.risks IS '风险';

COMMENT ON COLUMN public.project_initiations.stakeholders IS '干系人列表(JSON)';

COMMENT ON COLUMN public.project_initiations.charter_file IS '章程文件URL';

COMMENT ON COLUMN public.project_initiations.status IS 'draft/submitted/approved/rejected';

COMMENT ON COLUMN public.project_initiations.submitted_by IS '提交人';

COMMENT ON COLUMN public.project_initiations.submitted_at IS '提交时间';

COMMENT ON COLUMN public.project_initiations.approved_by IS '审批人';

COMMENT ON COLUMN public.project_initiations.approved_at IS '批准时间';

COMMENT ON COLUMN public.project_initiations.approval_comment IS '审批意见';

COMMENT ON COLUMN public.project_initiations.created_at IS '创建时间';

COMMENT ON COLUMN public.project_initiations.updated_at IS '更新时间';

CREATE TABLE public.project_issues (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    description text,
    issue_type character varying(32),
    severity character varying(16),
    status character varying(32) DEFAULT 'open'::character varying,
    raised_by character varying(64),
    assigned_to character varying(64),
    resolution text,
    raised_at timestamp with time zone DEFAULT now(),
    resolved_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_project_issues_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.project_issues IS '项目问题表（project_issues）';

COMMENT ON COLUMN public.project_issues.id IS '主键ID';

COMMENT ON COLUMN public.project_issues.project_id IS '项目ID';

COMMENT ON COLUMN public.project_issues.title IS '标题';

COMMENT ON COLUMN public.project_issues.description IS '描述';

COMMENT ON COLUMN public.project_issues.issue_type IS 'technical(技术)/process(流程)/resource(资源)/communication(沟通)/external(外部)';

COMMENT ON COLUMN public.project_issues.severity IS 'low/medium/high/critical';

COMMENT ON COLUMN public.project_issues.status IS 'open/in_progress/resolved/closed';

COMMENT ON COLUMN public.project_issues.raised_by IS '提出人';

COMMENT ON COLUMN public.project_issues.assigned_to IS '分配至';

COMMENT ON COLUMN public.project_issues.resolution IS '解决方式';

COMMENT ON COLUMN public.project_issues.raised_at IS '提出时间';

COMMENT ON COLUMN public.project_issues.resolved_at IS '解决时间';

COMMENT ON COLUMN public.project_issues.created_at IS '创建时间';

COMMENT ON COLUMN public.project_issues.updated_at IS '更新时间';

CREATE TABLE public.project_members (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    user_id character varying(64) NOT NULL,
    role character varying(32),
    allocation_pct integer DEFAULT 100,
    join_date date,
    leave_date date,
    status character varying(16) DEFAULT 'active'::character varying,
    remark text,
    created_at timestamp with time zone DEFAULT now()
);

COMMENT ON TABLE public.project_members IS '项目成员表（project_members）';

COMMENT ON COLUMN public.project_members.id IS '主键ID';

COMMENT ON COLUMN public.project_members.project_id IS '项目ID';

COMMENT ON COLUMN public.project_members.user_id IS '用户ID';

COMMENT ON COLUMN public.project_members.role IS 'pm(项目经理)/architect(架构师)/developer(开发)/tester(测试)/implementer(实施)/ops(运维)/consultant(顾问)';

COMMENT ON COLUMN public.project_members.allocation_pct IS '投入百分比';

COMMENT ON COLUMN public.project_members.join_date IS '连接日期';

COMMENT ON COLUMN public.project_members.leave_date IS '请假日期';

COMMENT ON COLUMN public.project_members.status IS 'active/left';

COMMENT ON COLUMN public.project_members.remark IS '备注';

COMMENT ON COLUMN public.project_members.created_at IS '创建时间';

CREATE TABLE public.project_milestones (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    description text,
    planned_date date NOT NULL,
    baseline_date date,
    actual_date date,
    status character varying(32) DEFAULT 'planned'::character varying,
    deliverables jsonb,
    is_critical boolean DEFAULT false,
    review_result text,
    reviewer_id character varying(64),
    reviewed_at timestamp with time zone,
    sort_order integer DEFAULT 0,
    remind_stage character varying(8),
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);

COMMENT ON TABLE public.project_milestones IS '项目里程碑表（project_milestones）';
COMMENT ON COLUMN public.project_milestones.baseline_date IS '首次改期锁定的原计划日期（基线，供偏差比对）';

COMMENT ON COLUMN public.project_milestones.id IS '主键ID';

COMMENT ON COLUMN public.project_milestones.project_id IS '项目ID';

COMMENT ON COLUMN public.project_milestones.name IS '名称';

COMMENT ON COLUMN public.project_milestones.description IS '描述';

COMMENT ON COLUMN public.project_milestones.planned_date IS '计划日期';

COMMENT ON COLUMN public.project_milestones.actual_date IS '实际日期';

COMMENT ON COLUMN public.project_milestones.status IS 'planned/in_progress/achieved/delayed/skipped';

COMMENT ON COLUMN public.project_milestones.deliverables IS '关联交付物ID数组';

COMMENT ON COLUMN public.project_milestones.is_critical IS '是否关键路径';

COMMENT ON COLUMN public.project_milestones.review_result IS '评审结果';

COMMENT ON COLUMN public.project_milestones.reviewer_id IS '审核人ID';

COMMENT ON COLUMN public.project_milestones.reviewed_at IS '审查时间';

COMMENT ON COLUMN public.project_milestones.sort_order IS '排序排序';

COMMENT ON COLUMN public.project_milestones.created_at IS '创建时间';

COMMENT ON COLUMN public.project_milestones.updated_at IS '更新时间';

CREATE TABLE public.project_risks (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    description text,
    risk_category character varying(32),
    probability character varying(16),
    impact character varying(16),
    risk_level character varying(16),
    response_strategy character varying(32),
    response_plan text,
    owner_id character varying(64),
    status character varying(32) DEFAULT 'identified'::character varying,
    identified_at timestamp with time zone DEFAULT now(),
    closed_at timestamp with time zone,
    alerted_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_project_risks_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text))),
    CONSTRAINT chk_project_risks_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.project_risks IS '项目风险表（project_risks）';

COMMENT ON COLUMN public.project_risks.id IS '主键ID';

COMMENT ON COLUMN public.project_risks.project_id IS '项目ID';

COMMENT ON COLUMN public.project_risks.title IS '标题';

COMMENT ON COLUMN public.project_risks.description IS '描述';

COMMENT ON COLUMN public.project_risks.risk_category IS 'schedule(进度)/cost(成本)/technical(技术)/resource(资源)/external(外部)/quality(质量)';

COMMENT ON COLUMN public.project_risks.probability IS 'low/medium/high';

COMMENT ON COLUMN public.project_risks.impact IS 'low/medium/high';

COMMENT ON COLUMN public.project_risks.risk_level IS 'low/medium/high/critical (自动计算)';

COMMENT ON COLUMN public.project_risks.response_strategy IS 'avoid(规避)/mitigate(减轻)/transfer(转移)/accept(接受)';

COMMENT ON COLUMN public.project_risks.response_plan IS '响应计划';

COMMENT ON COLUMN public.project_risks.owner_id IS '负责人ID';

COMMENT ON COLUMN public.project_risks.status IS 'identified/assessing/responding/monitoring/closed/occurred';

COMMENT ON COLUMN public.project_risks.identified_at IS '已识别时间';

COMMENT ON COLUMN public.project_risks.closed_at IS '关单时间';

COMMENT ON COLUMN public.project_risks.created_at IS '创建时间';

COMMENT ON COLUMN public.project_risks.updated_at IS '更新时间';

CREATE TABLE public.project_stage_gates (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    gate_code character varying(8) NOT NULL,
    status character varying(16) DEFAULT 'pending'::character varying,
    owner_id character varying(64),
    decider_id character varying(64),
    decided_at timestamp with time zone,
    comment text,
    evidence jsonb DEFAULT '[]'::jsonb,
    artifacts jsonb DEFAULT '{}'::jsonb,
    next_review_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_stage_gates_code CHECK (((gate_code)::text = ANY ((ARRAY['G0'::character varying, 'G1'::character varying, 'G2'::character varying, 'G3'::character varying, 'G4'::character varying])::text[]))),
    CONSTRAINT chk_stage_gates_status CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'passed'::character varying, 'conditional_pass'::character varying, 'failed'::character varying])::text[])))
);

COMMENT ON TABLE public.project_stage_gates IS '项目阶段门决定记录（PL1，G0-G4）';

COMMENT ON COLUMN public.project_stage_gates.gate_code IS 'G0立项/G1计划基线/G2交付就绪/G3客户验收/G4结项复盘';

COMMENT ON COLUMN public.project_stage_gates.status IS 'pending待决/passed通过/conditional_pass有条件通过/failed不通过';

COMMENT ON COLUMN public.project_stage_gates.artifacts IS '提交时的必填产物快照（JSON），用于审计追溯';

CREATE TABLE public.project_tasks (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    milestone_id character varying(64),
    title character varying(256) NOT NULL,
    description text,
    task_type character varying(32),
    status character varying(32) DEFAULT 'todo'::character varying,
    priority character varying(16) DEFAULT 'medium'::character varying,
    assignee_id character varying(64),
    reporter_id character varying(64),
    planned_hours numeric(8,2),
    actual_hours numeric(8,2) DEFAULT 0,
    start_date date,
    due_date date,
    completed_at timestamp with time zone,
    tags jsonb,
    sort_order integer DEFAULT 0,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_project_tasks_assignee_not_empty CHECK (((assignee_id IS NULL) OR ((assignee_id)::text <> ''::text))),
    CONSTRAINT chk_project_tasks_milestone_not_empty CHECK (((milestone_id IS NULL) OR ((milestone_id)::text <> ''::text))),
    CONSTRAINT chk_project_tasks_reporter_not_empty CHECK (((reporter_id IS NULL) OR ((reporter_id)::text <> ''::text)))
);

COMMENT ON TABLE public.project_tasks IS '项目任务表（project_tasks）';

COMMENT ON COLUMN public.project_tasks.id IS '主键ID';

COMMENT ON COLUMN public.project_tasks.project_id IS '项目ID';

COMMENT ON COLUMN public.project_tasks.milestone_id IS '关联里程碑';

COMMENT ON COLUMN public.project_tasks.title IS '标题';

COMMENT ON COLUMN public.project_tasks.description IS '描述';

COMMENT ON COLUMN public.project_tasks.task_type IS 'development(开发)/testing(测试)/deployment(部署)/document(文档)/meeting(会议)/other';

COMMENT ON COLUMN public.project_tasks.status IS 'todo/in_progress/review/done/blocked';

COMMENT ON COLUMN public.project_tasks.priority IS 'low/medium/high/urgent';

COMMENT ON COLUMN public.project_tasks.assignee_id IS '处理人ID';

COMMENT ON COLUMN public.project_tasks.reporter_id IS '报告人ID';

COMMENT ON COLUMN public.project_tasks.planned_hours IS '计划小时数';

COMMENT ON COLUMN public.project_tasks.actual_hours IS '实际小时数';

COMMENT ON COLUMN public.project_tasks.start_date IS '开始日期';

COMMENT ON COLUMN public.project_tasks.due_date IS '截止日期';

COMMENT ON COLUMN public.project_tasks.completed_at IS '完成时间';

COMMENT ON COLUMN public.project_tasks.tags IS '标签数组';

COMMENT ON COLUMN public.project_tasks.sort_order IS '排序排序';

COMMENT ON COLUMN public.project_tasks.created_at IS '创建时间';

COMMENT ON COLUMN public.project_tasks.updated_at IS '更新时间';

CREATE TABLE public.project_wbs (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    parent_id character varying(64),
    name character varying(256) NOT NULL,
    code character varying(64),
    level integer DEFAULT 0,
    node_type character varying(16) DEFAULT 'work_package'::character varying,
    description text,
    owner character varying(64),
    planned_start timestamp with time zone,
    planned_end timestamp with time zone,
    effort_days integer DEFAULT 0,
    progress_pct integer DEFAULT 0,
    status character varying(32) DEFAULT 'not_started'::character varying,
    sort_order integer DEFAULT 0,
    tags jsonb DEFAULT '[]'::jsonb,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_project_wbs_parent_id_not_empty CHECK (((parent_id IS NULL) OR ((parent_id)::text <> ''::text))),
    CONSTRAINT chk_project_wbs_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.project_wbs IS '项目 WBS 工作分解表（project_wbs）';

COMMENT ON COLUMN public.project_wbs.id IS '主键ID';

COMMENT ON COLUMN public.project_wbs.project_id IS '项目ID';

COMMENT ON COLUMN public.project_wbs.parent_id IS '父节点，根为null';

COMMENT ON COLUMN public.project_wbs.name IS '名称';

COMMENT ON COLUMN public.project_wbs.code IS 'WBS编号如 1.2.3';

COMMENT ON COLUMN public.project_wbs.level IS '层级深度';

COMMENT ON COLUMN public.project_wbs.node_type IS 'phase/deliverable/work_package';

COMMENT ON COLUMN public.project_wbs.description IS '描述';

COMMENT ON COLUMN public.project_wbs.owner IS '负责人ID';

COMMENT ON COLUMN public.project_wbs.planned_start IS '计划开始';

COMMENT ON COLUMN public.project_wbs.planned_end IS '计划结束';

COMMENT ON COLUMN public.project_wbs.effort_days IS '预估人天';

COMMENT ON COLUMN public.project_wbs.progress_pct IS '完成百分比';

COMMENT ON COLUMN public.project_wbs.status IS 'not_started/in_progress/completed/on_hold';

COMMENT ON COLUMN public.project_wbs.sort_order IS '排序号';

COMMENT ON COLUMN public.project_wbs.tags IS '标签列表(JSON)';

COMMENT ON COLUMN public.project_wbs.created_at IS '创建时间';

COMMENT ON COLUMN public.project_wbs.updated_at IS '更新时间';

CREATE TABLE public.projects (
    id character varying(64) NOT NULL,
    project_number character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    contract_id character varying(64),
    order_id character varying(64),
    delivery_scope text,
    customer_id character varying(64) NOT NULL,
    opportunity_id character varying(64),
    project_type character varying(32),
    description text,
    start_date date,
    planned_end_date date,
    actual_end_date date,
    project_manager character varying(64),
    status character varying(32) DEFAULT 'draft'::character varying,
    priority character varying(16) DEFAULT 'medium'::character varying,
    budget_amount numeric(14,2),
    actual_cost numeric(14,2) DEFAULT 0,
    health_status character varying(16) DEFAULT 'green'::character varying,
    progress_pct integer DEFAULT 0,
    charter_url character varying(512),
    remark text,
    spi_alerted boolean DEFAULT false,
    cpi_alerted boolean DEFAULT false,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    current_gate character varying(8),
    health_override character varying(16),
    health_override_reason text,
    health_override_expires_at timestamp with time zone,
    health_override_by character varying(64),
    last_weekly_update_at timestamp with time zone,
    template_id character varying(64),
    CONSTRAINT chk_projects_contract_not_empty CHECK (((contract_id IS NULL) OR ((contract_id)::text <> ''::text))),
    CONSTRAINT chk_projects_current_gate CHECK (((current_gate IS NULL) OR ((current_gate)::text = ANY ((ARRAY['G0'::character varying, 'G1'::character varying, 'G2'::character varying, 'G3'::character varying, 'G4'::character varying])::text[])))),
    CONSTRAINT chk_projects_health_override CHECK (((health_override IS NULL) OR ((health_override)::text = ANY ((ARRAY['green'::character varying, 'yellow'::character varying, 'red'::character varying])::text[])))),
    CONSTRAINT chk_projects_opportunity_not_empty CHECK (((opportunity_id IS NULL) OR ((opportunity_id)::text <> ''::text)))
);

COMMENT ON TABLE public.projects IS '项目主数据表：立项后的交付项目（projects）';

COMMENT ON COLUMN public.projects.id IS '主键ID';

COMMENT ON COLUMN public.projects.project_number IS '项目编号';

COMMENT ON COLUMN public.projects.name IS '名称';

COMMENT ON COLUMN public.projects.contract_id IS '合同ID';

COMMENT ON COLUMN public.projects.order_id IS '关联订单ID（立项时从合同带出）';

COMMENT ON COLUMN public.projects.delivery_scope IS '交付范围摘要（订单明细汇总）';

COMMENT ON COLUMN public.projects.customer_id IS '客户ID';

COMMENT ON COLUMN public.projects.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.projects.project_type IS 'software_dev(软件开发)/system_integration(系统集成)/consulting(咨询)/implementation(实施)/maintenance(运维)';

COMMENT ON COLUMN public.projects.description IS '描述';

COMMENT ON COLUMN public.projects.start_date IS '开始日期';

COMMENT ON COLUMN public.projects.planned_end_date IS '计划结束日期';

COMMENT ON COLUMN public.projects.actual_end_date IS '实际结束日期';

COMMENT ON COLUMN public.projects.project_manager IS '项目经理ID';

COMMENT ON COLUMN public.projects.status IS 'initiated/planning/in_progress/testing/deploying/trial/accepting/completed/closed/on_hold/canceled';

COMMENT ON COLUMN public.projects.priority IS 'low/medium/high/critical';

COMMENT ON COLUMN public.projects.budget_amount IS '预算金额';

COMMENT ON COLUMN public.projects.actual_cost IS '实际成本';

COMMENT ON COLUMN public.projects.health_status IS 'green/yellow/red';

COMMENT ON COLUMN public.projects.progress_pct IS '进度百分比';

COMMENT ON COLUMN public.projects.charter_url IS '项目章程URL';

COMMENT ON COLUMN public.projects.remark IS '备注';

COMMENT ON COLUMN public.projects.created_at IS '创建时间';

COMMENT ON COLUMN public.projects.updated_at IS '更新时间';

COMMENT ON COLUMN public.projects.current_gate IS '当前阶段门 G0/G1/G2/G3/G4（PL1）';

COMMENT ON COLUMN public.projects.health_override IS '人工覆盖健康度 green/yellow/red（PL1，空表示用系统计算值）';

COMMENT ON COLUMN public.projects.health_override_reason IS '人工覆盖原因（PL1，覆盖时必填）';

COMMENT ON COLUMN public.projects.health_override_expires_at IS '人工覆盖失效时间（PL1，到期自动恢复系统计算）';

COMMENT ON COLUMN public.projects.health_override_by IS '覆盖人用户ID（PL1）';

COMMENT ON COLUMN public.projects.last_weekly_update_at IS '最近一次周更新时间（PL1，驱动"5 分钟周更新"节奏）';

CREATE TABLE public.qualifications (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    category character varying(32) DEFAULT 'qualification'::character varying,
    cert_no character varying(128),
    issuer character varying(256),
    issue_date character varying(32),
    expire_date character varying(32),
    owner_id character varying(64),
    owner_name character varying(128),
    file_url character varying(512),
    status character varying(16) DEFAULT 'valid'::character varying,
    remind_stage character varying(8) DEFAULT ''::character varying,
    remark text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_qualifications_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

CREATE TABLE public.quality_metrics (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    metric_type character varying(32) NOT NULL,
    metric_name character varying(128) NOT NULL,
    current_value numeric(10,2),
    target_value numeric(10,2),
    warning_threshold numeric(10,2),
    unit character varying(32),
    measure_period character varying(7),
    trend character varying(16),
    status character varying(32) DEFAULT 'normal'::character varying,
    dimension character varying(32),
    dimension_value character varying(128),
    note text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_quality_metrics_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.quality_metrics IS '质量度量指标表（quality_metrics）';

COMMENT ON COLUMN public.quality_metrics.id IS '主键ID';

COMMENT ON COLUMN public.quality_metrics.project_id IS '项目ID';

COMMENT ON COLUMN public.quality_metrics.metric_type IS 'defect_density/case_pass_rate/fix_duration/rework_rate/review_defect_rate/coverage/vuln_count';

COMMENT ON COLUMN public.quality_metrics.metric_name IS '指标名称';

COMMENT ON COLUMN public.quality_metrics.current_value IS '当前值';

COMMENT ON COLUMN public.quality_metrics.target_value IS '目标值';

COMMENT ON COLUMN public.quality_metrics.warning_threshold IS '警告阈值';

COMMENT ON COLUMN public.quality_metrics.unit IS '单位';

COMMENT ON COLUMN public.quality_metrics.measure_period IS '期间(格式:YYYY-MM)';

COMMENT ON COLUMN public.quality_metrics.trend IS 'improving/stable/degrading';

COMMENT ON COLUMN public.quality_metrics.status IS 'normal/warning/critical';

COMMENT ON COLUMN public.quality_metrics.dimension IS 'module/severity/introPhase/discoveryPhase';

COMMENT ON COLUMN public.quality_metrics.dimension_value IS '维度值';

COMMENT ON COLUMN public.quality_metrics.note IS '备注';

COMMENT ON COLUMN public.quality_metrics.created_at IS '创建时间';

COMMENT ON COLUMN public.quality_metrics.updated_at IS '更新时间';

CREATE TABLE public.quotation_items (
    id character varying(64) NOT NULL,
    quotation_id character varying(64) NOT NULL,
    item_category character varying(32) NOT NULL,
    item_name character varying(256) NOT NULL,
    specification character varying(512),
    quantity numeric(8,1) DEFAULT 1,
    unit character varying(16) DEFAULT '套'::character varying,
    unit_price numeric(12,2) DEFAULT 0,
    subtotal numeric(12,2) DEFAULT 0,
    is_custom boolean DEFAULT false,
    note text,
    sort_order integer DEFAULT 0,
    created_at character varying(32),
    CONSTRAINT chk_quotation_items_quotation_id_not_empty CHECK (((quotation_id)::text <> ''::text))
);

COMMENT ON TABLE public.quotation_items IS '报价单明细表（quotation_items）';

COMMENT ON COLUMN public.quotation_items.id IS '主键ID';

COMMENT ON COLUMN public.quotation_items.quotation_id IS '报价单ID';

COMMENT ON COLUMN public.quotation_items.item_category IS '条目分类';

COMMENT ON COLUMN public.quotation_items.item_name IS '条目名称';

COMMENT ON COLUMN public.quotation_items.specification IS '规范';

COMMENT ON COLUMN public.quotation_items.quantity IS '数量';

COMMENT ON COLUMN public.quotation_items.unit IS '单位';

COMMENT ON COLUMN public.quotation_items.unit_price IS '单位单价';

COMMENT ON COLUMN public.quotation_items.subtotal IS '小计金额';

COMMENT ON COLUMN public.quotation_items.is_custom IS '是否自定义';

COMMENT ON COLUMN public.quotation_items.note IS '备注';

COMMENT ON COLUMN public.quotation_items.sort_order IS '排序排序';

COMMENT ON COLUMN public.quotation_items.created_at IS '创建时间';

CREATE TABLE public.quotation_read_events (
    id character varying(64) NOT NULL,
    quotation_id character varying(64) NOT NULL,
    event_type character varying(16) DEFAULT 'opened'::character varying NOT NULL,
    customer_name character varying(256),
    channel character varying(32),
    detail text,
    ip character varying(64),
    device character varying(256),
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    CONSTRAINT chk_quotation_read_events_quotation_id_not_empty CHECK (((quotation_id)::text <> ''::text))
);

CREATE TABLE public.quotation_roi_calcs (
    id character varying(64) NOT NULL,
    quotation_id character varying(64) NOT NULL,
    inputs jsonb DEFAULT '{}'::jsonb NOT NULL,
    outputs jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_by character varying(128),
    created_at timestamp without time zone DEFAULT now() NOT NULL,
    updated_at timestamp without time zone DEFAULT now() NOT NULL,
    CONSTRAINT chk_quotation_roi_calcs_quotation_id_not_empty CHECK (((quotation_id)::text <> ''::text))
);

CREATE TABLE public.quotation_versions (
    id character varying(64) NOT NULL,
    quotation_id character varying(64) NOT NULL,
    version integer DEFAULT 1,
    change_content text,
    change_reason text,
    snapshot jsonb,
    status character varying(16),
    changed_by character varying(128),
    created_at character varying(32),
    CONSTRAINT chk_quotation_versions_quotation_id_not_empty CHECK (((quotation_id)::text <> ''::text))
);

COMMENT ON TABLE public.quotation_versions IS '报价版本表：报价历史版本（quotation_versions）';

COMMENT ON COLUMN public.quotation_versions.id IS '主键ID';

COMMENT ON COLUMN public.quotation_versions.quotation_id IS '报价单ID';

COMMENT ON COLUMN public.quotation_versions.version IS '版本';

COMMENT ON COLUMN public.quotation_versions.change_content IS '变更内容';

COMMENT ON COLUMN public.quotation_versions.change_reason IS '变更原因';

COMMENT ON COLUMN public.quotation_versions.snapshot IS '快照';

COMMENT ON COLUMN public.quotation_versions.status IS '状态';

COMMENT ON COLUMN public.quotation_versions.changed_by IS '变更操作人';

COMMENT ON COLUMN public.quotation_versions.created_at IS '创建时间';

CREATE TABLE public.quotations (
    id character varying(64) NOT NULL,
    quot_number character varying(20),
    opportunity_id character varying(64) NOT NULL,
    customer_id character varying(64),
    customer_name character varying(256),
    title character varying(256),
    total_amount numeric(12,2) DEFAULT 0,
    discount_rate numeric(5,2) DEFAULT 100.00,
    final_amount numeric(12,2) DEFAULT 0,
    tax_rate numeric(5,2) DEFAULT 0,
    tax_amount numeric(12,2) DEFAULT 0,
    status character varying(16) DEFAULT 'draft'::character varying,
    pricing_strategy character varying(16),
    payment_terms text,
    scope_included text,
    scope_excluded text,
    assumptions text,
    valid_until character varying(32),
    sent_at character varying(32),
    approved_at character varying(32),
    confirmed_at character varying(32),
    created_by character varying(128),
    owner_id character varying(64),
    owner_name character varying(128),
    version integer DEFAULT 1,
    notes text,
    floor_amount numeric(12,2),
    target_amount numeric(12,2),
    nego_strategy text,
    expiry_notified boolean DEFAULT false,
    followup_notified boolean DEFAULT false,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_quotations_customer_id_not_empty CHECK (((customer_id IS NULL) OR ((customer_id)::text <> ''::text))),
    CONSTRAINT chk_quotations_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text)),
    CONSTRAINT chk_quotations_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.quotations IS '报价单表（quotations）';

COMMENT ON COLUMN public.quotations.id IS '主键ID';

COMMENT ON COLUMN public.quotations.quot_number IS '报价编号';

COMMENT ON COLUMN public.quotations.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.quotations.customer_id IS '客户ID';

COMMENT ON COLUMN public.quotations.customer_name IS '客户名称';

COMMENT ON COLUMN public.quotations.title IS '标题';

COMMENT ON COLUMN public.quotations.total_amount IS '总金额';

COMMENT ON COLUMN public.quotations.discount_rate IS '折扣率';

COMMENT ON COLUMN public.quotations.final_amount IS '最终金额';

COMMENT ON COLUMN public.quotations.tax_rate IS '税率';

COMMENT ON COLUMN public.quotations.tax_amount IS '税金额';

COMMENT ON COLUMN public.quotations.status IS '状态';

COMMENT ON COLUMN public.quotations.pricing_strategy IS '定价策略';

COMMENT ON COLUMN public.quotations.payment_terms IS '回款条款';

COMMENT ON COLUMN public.quotations.scope_included IS '范围包含';

COMMENT ON COLUMN public.quotations.scope_excluded IS '范围排除';

COMMENT ON COLUMN public.quotations.assumptions IS '假设条件';

COMMENT ON COLUMN public.quotations.valid_until IS '有效直至';

COMMENT ON COLUMN public.quotations.sent_at IS '寄出时间';

COMMENT ON COLUMN public.quotations.approved_at IS '批准时间';

COMMENT ON COLUMN public.quotations.confirmed_at IS '确认时间';

COMMENT ON COLUMN public.quotations.created_by IS '创建人';

COMMENT ON COLUMN public.quotations.owner_id IS '负责人ID';

COMMENT ON COLUMN public.quotations.owner_name IS '负责人名称';

COMMENT ON COLUMN public.quotations.version IS '版本';

COMMENT ON COLUMN public.quotations.notes IS '备注';

COMMENT ON COLUMN public.quotations.floor_amount IS '谈判底线价格（事项#194，内部保密）';

COMMENT ON COLUMN public.quotations.target_amount IS '谈判目标价格（事项#194）';

COMMENT ON COLUMN public.quotations.nego_strategy IS '谈判策略与让步节奏（事项#194）';

COMMENT ON COLUMN public.quotations.expiry_notified IS '到期前7天已提醒标记（事项#184，扫描幂等）';

COMMENT ON COLUMN public.quotations.followup_notified IS '发送后7天未跟进已提醒标记（事项#193，扫描幂等）';

COMMENT ON COLUMN public.quotations.created_at IS '创建时间';

COMMENT ON COLUMN public.quotations.updated_at IS '更新时间';

CREATE TABLE public.reconciliation_statements (
    id character varying(64) NOT NULL,
    statement_no character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    contract_id character varying(64),
    period_start date NOT NULL,
    period_end date NOT NULL,
    system_amount numeric(14,2) NOT NULL,
    customer_amount numeric(14,2),
    difference numeric(14,2) DEFAULT 0,
    discrepancies jsonb,
    status character varying(32) DEFAULT 'draft'::character varying,
    created_by character varying(64),
    confirmed_by character varying(64),
    confirmed_at timestamp with time zone,
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_reconciliation_statements_contract_id_not_empty CHECK (((contract_id IS NULL) OR ((contract_id)::text <> ''::text))),
    CONSTRAINT chk_reconciliation_statements_customer_id_not_empty CHECK (((customer_id)::text <> ''::text))
);

COMMENT ON TABLE public.reconciliation_statements IS '对账单表（事项#333）（reconciliation_statements）';

COMMENT ON COLUMN public.reconciliation_statements.id IS '主键ID';

COMMENT ON COLUMN public.reconciliation_statements.statement_no IS '对账单编号';

COMMENT ON COLUMN public.reconciliation_statements.customer_id IS '客户ID';

COMMENT ON COLUMN public.reconciliation_statements.contract_id IS '合同ID（可选，按合同对账）';

COMMENT ON COLUMN public.reconciliation_statements.period_start IS '对账期间开始';

COMMENT ON COLUMN public.reconciliation_statements.period_end IS '对账期间结束';

COMMENT ON COLUMN public.reconciliation_statements.system_amount IS '系统应收余额';

COMMENT ON COLUMN public.reconciliation_statements.customer_amount IS '客户确认金额';

COMMENT ON COLUMN public.reconciliation_statements.difference IS '差异金额';

COMMENT ON COLUMN public.reconciliation_statements.discrepancies IS '差异明细数组';

COMMENT ON COLUMN public.reconciliation_statements.status IS 'draft/sent/confirmed/disputed';

COMMENT ON COLUMN public.reconciliation_statements.created_by IS '创建人ID';

COMMENT ON COLUMN public.reconciliation_statements.confirmed_by IS '确认人ID';

COMMENT ON COLUMN public.reconciliation_statements.confirmed_at IS '确认时间';

COMMENT ON COLUMN public.reconciliation_statements.remark IS '备注';

COMMENT ON COLUMN public.reconciliation_statements.created_at IS '创建时间';

COMMENT ON COLUMN public.reconciliation_statements.updated_at IS '更新时间';

CREATE TABLE public.referral_rewards (
    id character varying(64) NOT NULL,
    referrer_type character varying(16),
    referrer_id character varying(64),
    referrer_name character varying(128),
    lead_id character varying(64),
    lead_name character varying(256),
    amount numeric(14,2) DEFAULT 0,
    status character varying(16) DEFAULT 'pending'::character varying,
    rule_name character varying(128),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_referral_rewards_lead_id_not_empty CHECK (((lead_id IS NULL) OR ((lead_id)::text <> ''::text)))
);

COMMENT ON TABLE public.referral_rewards IS '转介绍/伙伴推荐奖励表：线索转化时按规则生成（#8/#7）';

COMMENT ON COLUMN public.referral_rewards.referrer_type IS '介绍人类型：customer老客户/partner伙伴/user员工';

COMMENT ON COLUMN public.referral_rewards.amount IS '奖励金额';

COMMENT ON COLUMN public.referral_rewards.status IS 'pending待审核/approved已批准/paid已发放';

COMMENT ON COLUMN public.referral_rewards.rule_name IS '触发的奖励规则名称';

CREATE TABLE public.renewal_opportunities (
    id character varying(64) NOT NULL,
    renewal_number character varying(64) NOT NULL,
    original_contract_id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    renewal_type character varying(32),
    current_amount numeric(14,2),
    proposed_amount numeric(14,2),
    final_amount numeric(14,2),
    expiry_date date,
    renewal_start_date date,
    renewal_end_date date,
    renewal_period_months integer,
    status character varying(32) DEFAULT 'identified'::character varying,
    win_probability integer DEFAULT 50,
    owner_id character varying(64),
    competitor_info text,
    customer_feedback text,
    risk_factors jsonb,
    action_plan text,
    contract_id character varying(64),
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_renewal_opportunities_contract_id_not_empty CHECK (((contract_id IS NULL) OR ((contract_id)::text <> ''::text))),
    CONSTRAINT chk_renewal_opportunities_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_renewal_opportunities_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.renewal_opportunities IS '续约商机表（renewal_opportunities）';

COMMENT ON COLUMN public.renewal_opportunities.id IS '主键ID';

COMMENT ON COLUMN public.renewal_opportunities.renewal_number IS '续约编号';

COMMENT ON COLUMN public.renewal_opportunities.original_contract_id IS '原始合同ID';

COMMENT ON COLUMN public.renewal_opportunities.customer_id IS '客户ID';

COMMENT ON COLUMN public.renewal_opportunities.title IS '标题';

COMMENT ON COLUMN public.renewal_opportunities.renewal_type IS 'renewal(续约)/extension(延期)/re_sign(重签)';

COMMENT ON COLUMN public.renewal_opportunities.current_amount IS '原合同金额';

COMMENT ON COLUMN public.renewal_opportunities.proposed_amount IS '续约报价';

COMMENT ON COLUMN public.renewal_opportunities.final_amount IS '最终金额';

COMMENT ON COLUMN public.renewal_opportunities.expiry_date IS '原合同到期日';

COMMENT ON COLUMN public.renewal_opportunities.renewal_start_date IS '续约开始日期';

COMMENT ON COLUMN public.renewal_opportunities.renewal_end_date IS '续约结束日期';

COMMENT ON COLUMN public.renewal_opportunities.renewal_period_months IS '续约期限(月)';

COMMENT ON COLUMN public.renewal_opportunities.status IS 'identified/contacted/quoted/negotiating/won/lost/canceled';

COMMENT ON COLUMN public.renewal_opportunities.win_probability IS '赢单概率%';

COMMENT ON COLUMN public.renewal_opportunities.owner_id IS '负责人ID';

COMMENT ON COLUMN public.renewal_opportunities.competitor_info IS '竞争对手信息';

COMMENT ON COLUMN public.renewal_opportunities.customer_feedback IS '客户反馈';

COMMENT ON COLUMN public.renewal_opportunities.risk_factors IS '续约风险因素';

COMMENT ON COLUMN public.renewal_opportunities.action_plan IS '行动计划';

COMMENT ON COLUMN public.renewal_opportunities.remark IS '备注';

COMMENT ON COLUMN public.renewal_opportunities.created_at IS '创建时间';

COMMENT ON COLUMN public.renewal_opportunities.updated_at IS '更新时间';

CREATE TABLE public.renewal_records (
    id character varying(64) NOT NULL,
    renewal_id character varying(64) NOT NULL,
    record_type character varying(16) NOT NULL,
    content text NOT NULL,
    operator_id character varying(64),
    operator_name character varying(128),
    created_at character varying(32),
    CONSTRAINT chk_renewal_records_operator_id_not_empty CHECK (((operator_id IS NULL) OR ((operator_id)::text <> ''::text))),
    CONSTRAINT chk_renewal_records_renewal_id_not_empty CHECK (((renewal_id)::text <> ''::text))
);

COMMENT ON TABLE public.renewal_records IS '续约沟通谈判记录表：续约意向沟通/谈判/让步台账（renewal_records）';

COMMENT ON COLUMN public.renewal_records.id IS '主键ID';

COMMENT ON COLUMN public.renewal_records.renewal_id IS '续约商机ID';

COMMENT ON COLUMN public.renewal_records.record_type IS 'contact(意向沟通)/negotiation(谈判)/concession(让步)';

COMMENT ON COLUMN public.renewal_records.content IS '记录内容';

COMMENT ON COLUMN public.renewal_records.operator_id IS '操作人ID';

COMMENT ON COLUMN public.renewal_records.operator_name IS '操作人姓名';

COMMENT ON COLUMN public.renewal_records.created_at IS '创建时间';

CREATE TABLE public.requirements (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    req_number character varying(20),
    title character varying(256) NOT NULL,
    description text,
    req_type character varying(32) DEFAULT 'functional'::character varying,
    module character varying(128),
    priority character varying(8) DEFAULT 'could'::character varying,
    complexity character varying(8) DEFAULT 'medium'::character varying,
    risk_level character varying(8) DEFAULT 'low'::character varying,
    feasibility character varying(8) DEFAULT 'pending'::character varying,
    source character varying(256),
    status character varying(16) DEFAULT 'draft'::character varying,
    sort_order integer DEFAULT 0,
    note text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_requirements_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

COMMENT ON TABLE public.requirements IS '商机需求表：客户需求条目（requirements）';

COMMENT ON COLUMN public.requirements.id IS '主键ID';

COMMENT ON COLUMN public.requirements.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.requirements.req_number IS '需求编号';

COMMENT ON COLUMN public.requirements.title IS '标题';

COMMENT ON COLUMN public.requirements.description IS '描述';

COMMENT ON COLUMN public.requirements.req_type IS '需求类型';

COMMENT ON COLUMN public.requirements.module IS '模块';

COMMENT ON COLUMN public.requirements.priority IS '优先级';

COMMENT ON COLUMN public.requirements.complexity IS '复杂度';

COMMENT ON COLUMN public.requirements.risk_level IS '风险等级';

COMMENT ON COLUMN public.requirements.feasibility IS '可行性';

COMMENT ON COLUMN public.requirements.source IS '来源';

COMMENT ON COLUMN public.requirements.status IS '状态';

COMMENT ON COLUMN public.requirements.sort_order IS '排序排序';

COMMENT ON COLUMN public.requirements.note IS '备注';

COMMENT ON COLUMN public.requirements.created_at IS '创建时间';

COMMENT ON COLUMN public.requirements.updated_at IS '更新时间';

CREATE TABLE public.resource_directories (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    category character varying(32),
    source character varying(256),
    description text,
    created_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32)
);

COMMENT ON TABLE public.resource_directories IS '名录表：行业协会/政府资源/行业报告名录（#9/#14）';

COMMENT ON COLUMN public.resource_directories.category IS 'association行业协会/government政府资源/report行业报告/other其他';

COMMENT ON COLUMN public.resource_directories.source IS '名录来源（网站/文件/购买渠道）';

CREATE TABLE public.retention_plans (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    plan_name character varying(256) NOT NULL,
    churn_signal character varying(64),
    measures jsonb DEFAULT '[]'::jsonb,
    status character varying(16) DEFAULT 'open'::character varying,
    owner_id character varying(64),
    start_date character varying(32),
    end_date character varying(32),
    effect text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_retention_plans_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_retention_plans_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.retention_plans IS '客户挽留计划表：流失预警触发的挽留措施与效果跟踪（retention_plans）';

COMMENT ON COLUMN public.retention_plans.id IS '主键ID';

COMMENT ON COLUMN public.retention_plans.customer_id IS '客户ID';

COMMENT ON COLUMN public.retention_plans.plan_name IS '挽留计划名称';

COMMENT ON COLUMN public.retention_plans.churn_signal IS '触发流失信号（如low_health/no_followup_90d）';

COMMENT ON COLUMN public.retention_plans.measures IS '挽留措施列表(JSON): [{measure, owner, dueDate, done}]';

COMMENT ON COLUMN public.retention_plans.status IS 'open/in_progress/won_back(挽留成功)/cancelled';

COMMENT ON COLUMN public.retention_plans.owner_id IS '负责人ID';

COMMENT ON COLUMN public.retention_plans.start_date IS '开始日期';

COMMENT ON COLUMN public.retention_plans.end_date IS '结束日期';

COMMENT ON COLUMN public.retention_plans.effect IS '效果评估';

COMMENT ON COLUMN public.retention_plans.created_at IS '创建时间';

COMMENT ON COLUMN public.retention_plans.updated_at IS '更新时间';

CREATE TABLE public.revenue_forecasts (
    id character varying(64) NOT NULL,
    period character varying(16) NOT NULL,
    forecast_type character varying(32) DEFAULT 'monthly'::character varying,
    commit_amount numeric(14,2) DEFAULT 0,
    best_case_amount numeric(14,2) DEFAULT 0,
    pipeline_amount numeric(14,2) DEFAULT 0,
    weighted_amount numeric(14,2) DEFAULT 0,
    target_amount numeric(14,2) DEFAULT 0,
    closed_amount numeric(14,2) DEFAULT 0,
    owner_id character varying(64),
    owner_name character varying(128),
    note text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_revenue_forecasts_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.revenue_forecasts IS '收入预测表：按月度/季度的收入预测（revenue_forecasts）';

COMMENT ON COLUMN public.revenue_forecasts.id IS '主键ID';

COMMENT ON COLUMN public.revenue_forecasts.period IS '2026-08 / 2026-Q3';

COMMENT ON COLUMN public.revenue_forecasts.forecast_type IS 'monthly/quarterly';

COMMENT ON COLUMN public.revenue_forecasts.commit_amount IS '承诺金额（高概率）';

COMMENT ON COLUMN public.revenue_forecasts.best_case_amount IS '最佳情况';

COMMENT ON COLUMN public.revenue_forecasts.pipeline_amount IS '管道总额';

COMMENT ON COLUMN public.revenue_forecasts.weighted_amount IS '加权金额';

COMMENT ON COLUMN public.revenue_forecasts.target_amount IS '目标金额';

COMMENT ON COLUMN public.revenue_forecasts.closed_amount IS '已关闭金额';

COMMENT ON COLUMN public.revenue_forecasts.owner_id IS '为空表示全公司';

COMMENT ON COLUMN public.revenue_forecasts.owner_name IS '负责人名称';

COMMENT ON COLUMN public.revenue_forecasts.note IS '备注';

COMMENT ON COLUMN public.revenue_forecasts.created_at IS '创建时间';

COMMENT ON COLUMN public.revenue_forecasts.updated_at IS '更新时间';

CREATE TABLE public.role_data_domains (
    role_id character varying(64) NOT NULL,
    domain character varying(50) NOT NULL,
    CONSTRAINT chk_role_data_domains_role_id_not_empty CHECK (((role_id)::text <> ''::text))
);

COMMENT ON TABLE public.role_data_domains IS '角色业务域表：data_scope=DOMAIN 时角色可访问的业务域（role_data_domains）';

COMMENT ON COLUMN public.role_data_domains.role_id IS '角色ID';

COMMENT ON COLUMN public.role_data_domains.domain IS '业务域：finance/project 等';

CREATE TABLE public.role_permissions (
    role_id character varying(64) NOT NULL,
    permission_id character varying(64) NOT NULL,
    CONSTRAINT chk_role_permissions_permission_id_not_empty CHECK (((permission_id)::text <> ''::text)),
    CONSTRAINT chk_role_permissions_role_id_not_empty CHECK (((role_id)::text <> ''::text))
);

COMMENT ON TABLE public.role_permissions IS '角色权限关联表：角色与权限点多对多（role_permissions）';

COMMENT ON COLUMN public.role_permissions.role_id IS '角色ID';

COMMENT ON COLUMN public.role_permissions.permission_id IS '权限点ID';

CREATE TABLE public.roles (
    id character varying(64) NOT NULL,
    name character varying(128) NOT NULL,
    code character varying(64) NOT NULL,
    description character varying(512),
    status integer DEFAULT 1 NOT NULL,
    level integer DEFAULT 0,
    data_scope character varying(20) DEFAULT 'SELF'::character varying,
    menu_ids text,
    created_at timestamp with time zone DEFAULT now()
);

COMMENT ON TABLE public.roles IS '角色表：角色定义、层级与数据范围（roles）';

COMMENT ON COLUMN public.roles.id IS '主键ID';

COMMENT ON COLUMN public.roles.name IS '名称';

COMMENT ON COLUMN public.roles.code IS '编码';

COMMENT ON COLUMN public.roles.description IS '描述';

COMMENT ON COLUMN public.roles.status IS '状态';

COMMENT ON COLUMN public.roles.level IS '层级 L1-L5（1 最高），0=未设置';

COMMENT ON COLUMN public.roles.data_scope IS 'SELF/DEPT/ALL_READ/ALL/DOMAIN';

COMMENT ON COLUMN public.roles.menu_ids IS '菜单ID列表(JSON)';

COMMENT ON COLUMN public.roles.created_at IS '创建时间';

CREATE TABLE public.sales_performances (
    id character varying(64) NOT NULL,
    user_id character varying(64) NOT NULL,
    target_id character varying(64),
    period_type character varying(16) NOT NULL,
    period character varying(32) NOT NULL,
    revenue_actual numeric(14,2),
    order_actual numeric(14,2),
    new_customers integer DEFAULT 0,
    renewal_actual numeric(14,2),
    won_deals_count integer DEFAULT 0,
    avg_deal_size numeric(14,2),
    win_rate numeric(5,2),
    pipeline_coverage numeric(5,2),
    pending_deal_amount numeric(14,2),
    notes text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_sales_performances_target_id_not_empty CHECK (((target_id IS NULL) OR ((target_id)::text <> ''::text))),
    CONSTRAINT chk_sales_performances_user_id_not_empty CHECK (((user_id)::text <> ''::text))
);

COMMENT ON TABLE public.sales_performances IS '销售业绩表（sales_performances）';

COMMENT ON COLUMN public.sales_performances.id IS '主键ID';

COMMENT ON COLUMN public.sales_performances.user_id IS '用户ID';

COMMENT ON COLUMN public.sales_performances.target_id IS '目标ID';

COMMENT ON COLUMN public.sales_performances.period_type IS '期间类型';

COMMENT ON COLUMN public.sales_performances.period IS '期间';

COMMENT ON COLUMN public.sales_performances.revenue_actual IS '实际收入';

COMMENT ON COLUMN public.sales_performances.order_actual IS '实际签约额';

COMMENT ON COLUMN public.sales_performances.new_customers IS '实际新客户';

COMMENT ON COLUMN public.sales_performances.renewal_actual IS '实际续约';

COMMENT ON COLUMN public.sales_performances.won_deals_count IS '赢单数';

COMMENT ON COLUMN public.sales_performances.avg_deal_size IS '平均单额';

COMMENT ON COLUMN public.sales_performances.win_rate IS '赢率%';

COMMENT ON COLUMN public.sales_performances.pipeline_coverage IS '管道覆盖率';

COMMENT ON COLUMN public.sales_performances.pending_deal_amount IS '待签金额';

COMMENT ON COLUMN public.sales_performances.notes IS '备注';

COMMENT ON COLUMN public.sales_performances.created_at IS '创建时间';

COMMENT ON COLUMN public.sales_performances.updated_at IS '更新时间';

CREATE TABLE public.sales_targets (
    id character varying(64) NOT NULL,
    user_id character varying(64) NOT NULL,
    period_type character varying(16) NOT NULL,
    period character varying(32) NOT NULL,
    revenue_target numeric(14,2),
    order_target numeric(14,2),
    new_customer_target integer DEFAULT 0,
    renewal_target numeric(14,2),
    product_mix jsonb DEFAULT '[]'::jsonb,
    weight integer DEFAULT 100,
    status character varying(16) DEFAULT 'active'::character varying,
    created_by character varying(64),
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_sales_targets_user_id_not_empty CHECK (((user_id)::text <> ''::text))
);

COMMENT ON TABLE public.sales_targets IS '销售目标表（sales_targets）';

COMMENT ON COLUMN public.sales_targets.id IS '主键ID';

COMMENT ON COLUMN public.sales_targets.user_id IS '用户ID';

COMMENT ON COLUMN public.sales_targets.period_type IS 'quarter/year/half_year';

COMMENT ON COLUMN public.sales_targets.period IS '2026-Q3 / 2026-H1 / 2026';

COMMENT ON COLUMN public.sales_targets.revenue_target IS '收入目标';

COMMENT ON COLUMN public.sales_targets.order_target IS '签约额目标';

COMMENT ON COLUMN public.sales_targets.new_customer_target IS '新客户数目标';

COMMENT ON COLUMN public.sales_targets.renewal_target IS '续约目标';

COMMENT ON COLUMN public.sales_targets.product_mix IS '产品组合目标';

COMMENT ON COLUMN public.sales_targets.weight IS '权重';

COMMENT ON COLUMN public.sales_targets.status IS 'active/adjusted/closed';

COMMENT ON COLUMN public.sales_targets.created_by IS '创建人';

COMMENT ON COLUMN public.sales_targets.created_at IS '创建时间';

COMMENT ON COLUMN public.sales_targets.updated_at IS '更新时间';

CREATE TABLE public.seo_keywords (
    id character varying(64) NOT NULL,
    keyword character varying(256) NOT NULL,
    channel character varying(16) DEFAULT 'sem'::character varying,
    url character varying(512),
    "position" integer DEFAULT 0,
    monthly_search integer DEFAULT 0,
    cost numeric(12,2) DEFAULT 0,
    clicks integer DEFAULT 0,
    form_leads integer DEFAULT 0,
    status character varying(16) DEFAULT 'tracking'::character varying,
    created_at character varying(32),
    updated_at character varying(32)
);

CREATE TABLE public.service_improvement_plans (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    report_id character varying(64),
    title character varying(256) NOT NULL,
    priority character varying(16) DEFAULT 'medium'::character varying,
    measures text,
    owner_id character varying(64),
    due_date character varying(32),
    status character varying(16) DEFAULT 'open'::character varying,
    result text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_service_improvement_plans_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_service_improvement_plans_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text))),
    CONSTRAINT chk_service_improvement_plans_report_id_not_empty CHECK (((report_id IS NULL) OR ((report_id)::text <> ''::text)))
);

COMMENT ON TABLE public.service_improvement_plans IS '服务改进计划表：服务报告衍生的改进项跟踪（service_improvement_plans）';

COMMENT ON COLUMN public.service_improvement_plans.id IS '主键ID';

COMMENT ON COLUMN public.service_improvement_plans.customer_id IS '客户ID';

COMMENT ON COLUMN public.service_improvement_plans.report_id IS '来源服务报告ID';

COMMENT ON COLUMN public.service_improvement_plans.title IS '改进项标题';

COMMENT ON COLUMN public.service_improvement_plans.priority IS 'low/medium/high';

COMMENT ON COLUMN public.service_improvement_plans.measures IS '改进措施';

COMMENT ON COLUMN public.service_improvement_plans.owner_id IS '负责人ID';

COMMENT ON COLUMN public.service_improvement_plans.due_date IS '截止日期';

COMMENT ON COLUMN public.service_improvement_plans.status IS 'open/in_progress/done/cancelled';

COMMENT ON COLUMN public.service_improvement_plans.result IS '改进结果';

COMMENT ON COLUMN public.service_improvement_plans.created_at IS '创建时间';

COMMENT ON COLUMN public.service_improvement_plans.updated_at IS '更新时间';

CREATE TABLE public.service_reports (
    id character varying(64) NOT NULL,
    report_number character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    customer_name character varying(256),
    report_type character varying(16) NOT NULL,
    period character varying(16) NOT NULL,
    ticket_total integer DEFAULT 0,
    ticket_resolved integer DEFAULT 0,
    sla_compliance_pct numeric(5,2),
    incident_count integer DEFAULT 0,
    avg_satisfaction numeric(3,2),
    health_score integer,
    ops_summary text,
    improvement text,
    status character varying(16) DEFAULT 'draft'::character varying,
    is_auto boolean DEFAULT false,
    generated_by character varying(64),
    published_at character varying(32),
    remark text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_service_reports_customer_id_not_empty CHECK (((customer_id)::text <> ''::text))
);

COMMENT ON TABLE public.service_reports IS '售后服务报告表：运维月报/季度/年度服务报告（service_reports）';

COMMENT ON COLUMN public.service_reports.id IS '主键ID';

COMMENT ON COLUMN public.service_reports.report_number IS '报告编号 SRV-YYYYMM-XXXX';

COMMENT ON COLUMN public.service_reports.customer_id IS '客户ID';

COMMENT ON COLUMN public.service_reports.customer_name IS '客户名称';

COMMENT ON COLUMN public.service_reports.report_type IS 'monthly(运维月报)/quarterly(季度报告)/annual(年度报告)';

COMMENT ON COLUMN public.service_reports.period IS '报告周期：2026-07月度/2026-Q3季度/2026年度';

COMMENT ON COLUMN public.service_reports.ticket_total IS '周期内工单总数';

COMMENT ON COLUMN public.service_reports.ticket_resolved IS '已解决/关闭工单数';

COMMENT ON COLUMN public.service_reports.sla_compliance_pct IS 'SLA达成率%';

COMMENT ON COLUMN public.service_reports.incident_count IS '故障数';

COMMENT ON COLUMN public.service_reports.avg_satisfaction IS '平均满意度(1-5)';

COMMENT ON COLUMN public.service_reports.health_score IS '期末客户健康度';

COMMENT ON COLUMN public.service_reports.ops_summary IS '运维工作总结';

COMMENT ON COLUMN public.service_reports.improvement IS '改进建议';

COMMENT ON COLUMN public.service_reports.status IS 'draft(草稿)/published(已发布)';

COMMENT ON COLUMN public.service_reports.is_auto IS '是否调度器自动生成';

COMMENT ON COLUMN public.service_reports.generated_by IS '生成人ID（自动为system）';

COMMENT ON COLUMN public.service_reports.published_at IS '发布时间';

COMMENT ON COLUMN public.service_reports.remark IS '备注';

COMMENT ON COLUMN public.service_reports.created_at IS '创建时间';

COMMENT ON COLUMN public.service_reports.updated_at IS '更新时间';

CREATE TABLE public.shipping_items (
    id character varying(64) NOT NULL,
    order_id character varying(64) NOT NULL,
    product_name character varying(256) NOT NULL,
    quantity numeric(10,2) NOT NULL,
    shipped_at character varying(32),
    delivered_at character varying(32),
    status character varying(16) DEFAULT 'pending'::character varying,
    created_at character varying(32),
    CONSTRAINT chk_shipping_items_order_id_not_empty CHECK (((order_id)::text <> ''::text))
);

COMMENT ON TABLE public.shipping_items IS '订单发货清单：签收/发货子项（shipping_items）';

COMMENT ON COLUMN public.shipping_items.order_id IS '订单ID';

COMMENT ON COLUMN public.shipping_items.product_name IS '产品名称';

COMMENT ON COLUMN public.shipping_items.quantity IS '数量';

COMMENT ON COLUMN public.shipping_items.status IS 'pending/shipped/delivered';

CREATE TABLE public.sign_records (
    id character varying(64) NOT NULL,
    resource_type character varying(32) NOT NULL,
    resource_id character varying(64) NOT NULL,
    doc_title character varying(256),
    signer_name character varying(128),
    signer_side character varying(32),
    status character varying(16) DEFAULT 'pending'::character varying,
    sign_hash character varying(64),
    signed_at character varying(32),
    requested_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32)
);

CREATE TABLE public.sla_configs (
    id character varying(64) NOT NULL,
    name character varying(256) NOT NULL,
    contract_id character varying(64),
    customer_id character varying(64),
    priority character varying(16),
    response_time_min integer,
    resolution_time_min integer,
    availability_pct numeric(5,2),
    support_hours character varying(32),
    description text,
    status character varying(32) DEFAULT 'active'::character varying,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_sla_configs_contract_id_not_empty CHECK (((contract_id IS NULL) OR ((contract_id)::text <> ''::text))),
    CONSTRAINT chk_sla_configs_customer_id_not_empty CHECK (((customer_id IS NULL) OR ((customer_id)::text <> ''::text)))
);

COMMENT ON TABLE public.sla_configs IS 'SLA 配置表：服务等级协议（sla_configs）';

COMMENT ON COLUMN public.sla_configs.id IS '主键ID';

COMMENT ON COLUMN public.sla_configs.name IS '名称';

COMMENT ON COLUMN public.sla_configs.contract_id IS '合同ID';

COMMENT ON COLUMN public.sla_configs.customer_id IS '客户ID';

COMMENT ON COLUMN public.sla_configs.priority IS 'P0/P1/P2/P3';

COMMENT ON COLUMN public.sla_configs.response_time_min IS '响应时间(分钟)';

COMMENT ON COLUMN public.sla_configs.resolution_time_min IS '解决时间(分钟)';

COMMENT ON COLUMN public.sla_configs.availability_pct IS '可用性要求%';

COMMENT ON COLUMN public.sla_configs.support_hours IS '5x8(工作日)/7x24(全天候)/7x8';

COMMENT ON COLUMN public.sla_configs.description IS '描述';

COMMENT ON COLUMN public.sla_configs.status IS '状态';

COMMENT ON COLUMN public.sla_configs.created_at IS '创建时间';

COMMENT ON COLUMN public.sla_configs.updated_at IS '更新时间';

CREATE TABLE public.social_posts (
    id character varying(64) NOT NULL,
    platform character varying(32),
    title character varying(256) NOT NULL,
    content text,
    publish_url character varying(512),
    publish_at character varying(32),
    views integer DEFAULT 0,
    likes integer DEFAULT 0,
    comments integer DEFAULT 0,
    lead_count integer DEFAULT 0,
    status character varying(16) DEFAULT 'published'::character varying,
    created_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32)
);

CREATE TABLE public.solutions (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    title character varying(256) NOT NULL,
    solution_type character varying(32) DEFAULT 'overall'::character varying,
    content text,
    version character varying(16) DEFAULT 'V1.0'::character varying,
    change_log jsonb DEFAULT '[]'::jsonb,
    reviews jsonb DEFAULT '[]'::jsonb,
    status character varying(16) DEFAULT 'draft'::character varying,
    coverage_note text,
    sent_at character varying(32),
    owner_id character varying(64),
    owner_name character varying(128),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_solutions_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text)),
    CONSTRAINT chk_solutions_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.solutions IS '方案文档表：售前方案设计与版本管理（事项#132-#145）（solutions）';

COMMENT ON COLUMN public.solutions.id IS '主键ID';

COMMENT ON COLUMN public.solutions.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.solutions.title IS '方案标题';

COMMENT ON COLUMN public.solutions.solution_type IS '方案类型: overall总体/architecture架构/functional功能/integration集成/data数据/security安全/performance性能/implementation实施/training培训/operations运维';

COMMENT ON COLUMN public.solutions.content IS '方案内容(Markdown)';

COMMENT ON COLUMN public.solutions.version IS '版本号(如V1.0/V1.1/V2.0)';

COMMENT ON COLUMN public.solutions.change_log IS '版本变更记录(JSON数组: version/change/reason/changed_by/changed_at)';

COMMENT ON COLUMN public.solutions.reviews IS '内部评审记录(JSON数组: reviewer/conclusion/comments/reviewed_at)';

COMMENT ON COLUMN public.solutions.status IS '状态: draft草稿/reviewing评审中/approved已通过/rejected已退回/sent已发送客户';

COMMENT ON COLUMN public.solutions.coverage_note IS '需求覆盖率说明';

COMMENT ON COLUMN public.solutions.sent_at IS '发送客户时间';

COMMENT ON COLUMN public.solutions.owner_id IS '方案负责人ID';

COMMENT ON COLUMN public.solutions.owner_name IS '方案负责人姓名';

COMMENT ON COLUMN public.solutions.created_at IS '创建时间';

COMMENT ON COLUMN public.solutions.updated_at IS '更新时间';

CREATE TABLE public.stage_gate_checks (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    milestone_id character varying(64),
    stage_gate character varying(32) NOT NULL,
    checklist_id character varying(64),
    overall_result character varying(32) DEFAULT 'pending'::character varying,
    qa_reviewer_id character varying(64),
    pm_approver_id character varying(64),
    qa_comment text,
    pm_comment text,
    defect_count integer DEFAULT 0,
    test_coverage numeric(5,2),
    review_coverage numeric(5,2),
    rework_rate numeric(5,2),
    qa_approved_at timestamp with time zone,
    pm_approved_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_stage_gate_checks_checklist_id_not_empty CHECK (((checklist_id IS NULL) OR ((checklist_id)::text <> ''::text))),
    CONSTRAINT chk_stage_gate_checks_milestone_id_not_empty CHECK (((milestone_id IS NULL) OR ((milestone_id)::text <> ''::text))),
    CONSTRAINT chk_stage_gate_checks_pm_approver_id_not_empty CHECK (((pm_approver_id IS NULL) OR ((pm_approver_id)::text <> ''::text))),
    CONSTRAINT chk_stage_gate_checks_project_id_not_empty CHECK (((project_id)::text <> ''::text)),
    CONSTRAINT chk_stage_gate_checks_qa_reviewer_id_not_empty CHECK (((qa_reviewer_id IS NULL) OR ((qa_reviewer_id)::text <> ''::text)))
);

COMMENT ON TABLE public.stage_gate_checks IS '阶段门检查表：阶段放行评审（stage_gate_checks）';

COMMENT ON COLUMN public.stage_gate_checks.id IS '主键ID';

COMMENT ON COLUMN public.stage_gate_checks.project_id IS '项目ID';

COMMENT ON COLUMN public.stage_gate_checks.milestone_id IS '里程碑ID';

COMMENT ON COLUMN public.stage_gate_checks.stage_gate IS 'requirement/design/development/testing/deployment/acceptance';

COMMENT ON COLUMN public.stage_gate_checks.checklist_id IS '检查清单ID';

COMMENT ON COLUMN public.stage_gate_checks.overall_result IS 'pending/pass/conditional_pass/fail';

COMMENT ON COLUMN public.stage_gate_checks.qa_reviewer_id IS 'QA评审人ID';

COMMENT ON COLUMN public.stage_gate_checks.pm_approver_id IS 'PM审批人ID';

COMMENT ON COLUMN public.stage_gate_checks.qa_comment IS 'QA意见';

COMMENT ON COLUMN public.stage_gate_checks.pm_comment IS 'PM意见';

COMMENT ON COLUMN public.stage_gate_checks.defect_count IS '缺陷数';

COMMENT ON COLUMN public.stage_gate_checks.test_coverage IS '测试覆盖率%';

COMMENT ON COLUMN public.stage_gate_checks.review_coverage IS '评审覆盖率%';

COMMENT ON COLUMN public.stage_gate_checks.rework_rate IS '返工率%';

COMMENT ON COLUMN public.stage_gate_checks.qa_approved_at IS 'QA批准时间';

COMMENT ON COLUMN public.stage_gate_checks.pm_approved_at IS 'PM批准时间';

COMMENT ON COLUMN public.stage_gate_checks.created_at IS '创建时间';

COMMENT ON COLUMN public.stage_gate_checks.updated_at IS '更新时间';

CREATE TABLE public.support_tickets (
    id character varying(64) NOT NULL,
    ticket_number character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    contract_id character varying(64),
    project_id character varying(64),
    title character varying(256) NOT NULL,
    description text,
    ticket_type character varying(32),
    priority character varying(16) DEFAULT 'medium'::character varying,
    channel character varying(32),
    status character varying(32) DEFAULT 'open'::character varying,
    assignee_id character varying(64),
    reporter_id character varying(64),
    reporter_name character varying(128),
    reporter_contact character varying(128),
    sla_due_at timestamp with time zone,
    resolved_at timestamp with time zone,
    closed_at timestamp with time zone,
    resolution text,
    satisfaction_score integer,
    satisfaction_comment text,
    related_kb_id character varying(64),
    escalation_level integer DEFAULT 0,
    sla_response_due_at character varying(32),
    first_response_at character varying(32),
    sla_warn_stage character varying(8) DEFAULT ''::character varying,
    sla_breached boolean DEFAULT false,
    complaint_level character varying(16),
    reopen_count integer DEFAULT 0 NOT NULL,
    verified_at character varying(32),
    tags jsonb,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    response_warn_stage character varying(8),
    sla_paused_at timestamp with time zone,
    sla_paused_seconds bigint DEFAULT 0 NOT NULL,
    response_paused_seconds bigint DEFAULT 0 NOT NULL,
    CONSTRAINT chk_support_tickets_assignee_id_not_empty CHECK (((assignee_id IS NULL) OR ((assignee_id)::text <> ''::text))),
    CONSTRAINT chk_support_tickets_contract_id_not_empty CHECK (((contract_id IS NULL) OR ((contract_id)::text <> ''::text))),
    CONSTRAINT chk_support_tickets_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_support_tickets_project_id_not_empty CHECK (((project_id IS NULL) OR ((project_id)::text <> ''::text))),
    CONSTRAINT chk_support_tickets_reporter_id_not_empty CHECK (((reporter_id IS NULL) OR ((reporter_id)::text <> ''::text)))
);

COMMENT ON TABLE public.support_tickets IS '售后工单表（support_tickets）';

COMMENT ON COLUMN public.support_tickets.id IS '主键ID';

COMMENT ON COLUMN public.support_tickets.ticket_number IS '票编号';

COMMENT ON COLUMN public.support_tickets.customer_id IS '客户ID';

COMMENT ON COLUMN public.support_tickets.contract_id IS '合同ID';

COMMENT ON COLUMN public.support_tickets.project_id IS '项目ID';

COMMENT ON COLUMN public.support_tickets.title IS '标题';

COMMENT ON COLUMN public.support_tickets.description IS '描述';

COMMENT ON COLUMN public.support_tickets.ticket_type IS 'bug(缺陷)/feature_request(需求)/question(咨询)/complaint(投诉)/incident(故障)/change(变更)';

COMMENT ON COLUMN public.support_tickets.priority IS 'low/medium/high/urgent(P0-P3)';

COMMENT ON COLUMN public.support_tickets.channel IS 'phone(电话)/email(邮件)/portal(门户)/im(即时通讯)/on_site(现场)';

COMMENT ON COLUMN public.support_tickets.status IS 'open/assigned/in_progress/waiting/resolved/verified/closed/reopened/escalated';

COMMENT ON COLUMN public.support_tickets.assignee_id IS '处理人ID';

COMMENT ON COLUMN public.support_tickets.reporter_id IS '报告人ID';

COMMENT ON COLUMN public.support_tickets.reporter_name IS '报告人姓名(外部)';

COMMENT ON COLUMN public.support_tickets.reporter_contact IS '报告人联系方式';

COMMENT ON COLUMN public.support_tickets.sla_due_at IS 'SLA到期时间';

COMMENT ON COLUMN public.support_tickets.resolved_at IS '解决时间';

COMMENT ON COLUMN public.support_tickets.closed_at IS '关单时间';

COMMENT ON COLUMN public.support_tickets.resolution IS '解决方式';

COMMENT ON COLUMN public.support_tickets.satisfaction_score IS '满意度评分 1-5';

COMMENT ON COLUMN public.support_tickets.satisfaction_comment IS '满意度意见';

COMMENT ON COLUMN public.support_tickets.related_kb_id IS '关联知识库文章';

COMMENT ON COLUMN public.support_tickets.escalation_level IS '升级级别 0=L1, 1=L2, 2=L3';

COMMENT ON COLUMN public.support_tickets.sla_response_due_at IS 'SLA响应截止时间（创建时按sla_configs计算）';

COMMENT ON COLUMN public.support_tickets.first_response_at IS '首次响应时间（受理/分配/处理任一动作记录）';

COMMENT ON COLUMN public.support_tickets.sla_warn_stage IS 'SLA主动预警阶段空/50/80/100（调度器幂等标记）';

COMMENT ON COLUMN public.support_tickets.sla_breached IS 'SLA是否已违约（到期未解决）';

COMMENT ON COLUMN public.support_tickets.complaint_level IS '投诉级别：normal一般/serious严重/major重大（投诉专流，超时/重开自动升级）';

COMMENT ON COLUMN public.support_tickets.reopen_count IS '工单重开次数（验证未通过累计，投诉升级依据）';

COMMENT ON COLUMN public.support_tickets.verified_at IS '客户验证时间（resolved→verified/closed）';

COMMENT ON COLUMN public.support_tickets.tags IS '标签列表(JSON)';

COMMENT ON COLUMN public.support_tickets.created_at IS '创建时间';

COMMENT ON COLUMN public.support_tickets.updated_at IS '更新时间';

COMMENT ON COLUMN public.support_tickets.sla_paused_at IS '当前等待暂停起点；旧waiting首次处理时初始化';

COMMENT ON COLUMN public.support_tickets.sla_paused_seconds IS '已结束的解决SLA暂停秒数，已顺延到期时间';

COMMENT ON COLUMN public.support_tickets.response_paused_seconds IS '已结束且首响前的暂停秒数，已顺延首响截止';

CREATE TABLE public.survey_responses (
    id character varying(64) NOT NULL,
    survey_id character varying(64) NOT NULL,
    respondent character varying(128),
    channel character varying(16),
    answers jsonb DEFAULT '{}'::jsonb,
    submitted_at character varying(32),
    CONSTRAINT chk_survey_responses_survey_id_not_empty CHECK (((survey_id)::text <> ''::text))
);

CREATE TABLE public.surveys (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    customer_id character varying(64),
    title character varying(256) NOT NULL,
    description text,
    questions jsonb DEFAULT '[]'::jsonb,
    channels jsonb DEFAULT '[]'::jsonb,
    status character varying(16) DEFAULT 'draft'::character varying,
    published_at character varying(32),
    deadline character varying(32),
    response_count integer DEFAULT 0,
    created_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_surveys_customer_id_not_empty CHECK (((customer_id IS NULL) OR ((customer_id)::text <> ''::text))),
    CONSTRAINT chk_surveys_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

CREATE TABLE public.tags (
    id character varying(64) NOT NULL,
    name character varying(64) NOT NULL,
    color character varying(16) DEFAULT '#6366f1'::character varying,
    category character varying(32) DEFAULT 'customer'::character varying,
    description character varying(255) DEFAULT ''::character varying,
    use_count integer DEFAULT 0,
    created_by character varying(64) DEFAULT ''::character varying,
    created_at character varying(32) DEFAULT ''::character varying
);

CREATE TABLE public.task_dependencies (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    predecessor_id character varying(64) NOT NULL,
    successor_id character varying(64) NOT NULL,
    dep_type character varying(16) DEFAULT 'FS'::character varying,
    lag_days integer DEFAULT 0,
    is_critical boolean DEFAULT false,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_task_dependencies_predecessor_id_not_empty CHECK (((predecessor_id)::text <> ''::text)),
    CONSTRAINT chk_task_dependencies_project_id_not_empty CHECK (((project_id)::text <> ''::text)),
    CONSTRAINT chk_task_dependencies_successor_id_not_empty CHECK (((successor_id)::text <> ''::text))
);

COMMENT ON TABLE public.task_dependencies IS '任务依赖关系表（task_dependencies）';

COMMENT ON COLUMN public.task_dependencies.id IS '主键ID';

COMMENT ON COLUMN public.task_dependencies.project_id IS '项目ID';

COMMENT ON COLUMN public.task_dependencies.predecessor_id IS '前置任务ID';

COMMENT ON COLUMN public.task_dependencies.successor_id IS '后置任务ID';

COMMENT ON COLUMN public.task_dependencies.dep_type IS 'FS/FF/SS/SF';

COMMENT ON COLUMN public.task_dependencies.lag_days IS '滞后天数（可为负表示超前）';

COMMENT ON COLUMN public.task_dependencies.is_critical IS '是否严重';

COMMENT ON COLUMN public.task_dependencies.created_at IS '创建时间';

COMMENT ON COLUMN public.task_dependencies.updated_at IS '更新时间';

CREATE TABLE public.tech_exchanges (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64) NOT NULL,
    exchange_type character varying(32) DEFAULT 'meeting'::character varying,
    topic character varying(256) NOT NULL,
    content text,
    conclusions text,
    concerns text,
    action_items jsonb DEFAULT '[]'::jsonb,
    participants character varying(512),
    exchanged_at character varying(32),
    recorded_by character varying(128),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_tech_exchanges_opportunity_id_not_empty CHECK (((opportunity_id)::text <> ''::text))
);

COMMENT ON TABLE public.tech_exchanges IS '技术交流表：技术交流/纪要记录（事项#165-#170）（tech_exchanges）';

COMMENT ON COLUMN public.tech_exchanges.id IS '主键ID';

COMMENT ON COLUMN public.tech_exchanges.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.tech_exchanges.exchange_type IS '交流类型: preparation准备/meeting交流会/qa答疑/minutes纪要/benchmark对标';

COMMENT ON COLUMN public.tech_exchanges.topic IS '交流主题';

COMMENT ON COLUMN public.tech_exchanges.content IS '交流内容';

COMMENT ON COLUMN public.tech_exchanges.conclusions IS '技术结论';

COMMENT ON COLUMN public.tech_exchanges.concerns IS '客户技术关注点与顾虑';

COMMENT ON COLUMN public.tech_exchanges.action_items IS '待办行动项(JSON数组: action/owner/due)';

COMMENT ON COLUMN public.tech_exchanges.participants IS '参与人';

COMMENT ON COLUMN public.tech_exchanges.exchanged_at IS '交流时间';

COMMENT ON COLUMN public.tech_exchanges.recorded_by IS '记录人';

COMMENT ON COLUMN public.tech_exchanges.created_at IS '创建时间';

COMMENT ON COLUMN public.tech_exchanges.updated_at IS '更新时间';

CREATE TABLE public.tech_questions (
    id character varying(64) NOT NULL,
    opportunity_id character varying(64),
    question_type character varying(32) DEFAULT 'technical'::character varying,
    question text NOT NULL,
    answer text,
    reference text,
    source character varying(32) DEFAULT 'exchange'::character varying,
    assignee_id character varying(64),
    assignee_name character varying(128),
    due_date character varying(32),
    status character varying(16) DEFAULT 'open'::character varying,
    resolved boolean DEFAULT false,
    answered_at character varying(32),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_tech_questions_assignee_id_not_empty CHECK (((assignee_id IS NULL) OR ((assignee_id)::text <> ''::text))),
    CONSTRAINT chk_tech_questions_opportunity_id_not_empty CHECK (((opportunity_id IS NULL) OR ((opportunity_id)::text <> ''::text)))
);

COMMENT ON TABLE public.tech_questions IS '技术答疑表：客户疑问记录与跟进（事项#167/#169/#205）（tech_questions）';

COMMENT ON COLUMN public.tech_questions.id IS '主键ID';

COMMENT ON COLUMN public.tech_questions.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.tech_questions.question_type IS '疑虑类型: technical技术/price价格/service服务/company公司实力/other其他';

COMMENT ON COLUMN public.tech_questions.question IS '问题描述';

COMMENT ON COLUMN public.tech_questions.answer IS '解答内容';

COMMENT ON COLUMN public.tech_questions.reference IS '参考材料';

COMMENT ON COLUMN public.tech_questions.source IS '问题来源: exchange技术交流/demo演示/quotation报价/other其他';

COMMENT ON COLUMN public.tech_questions.assignee_id IS '负责人ID';

COMMENT ON COLUMN public.tech_questions.assignee_name IS '负责人姓名';

COMMENT ON COLUMN public.tech_questions.due_date IS '截止时间';

COMMENT ON COLUMN public.tech_questions.status IS '状态: open待解答/answered已解答/closed已关闭';

COMMENT ON COLUMN public.tech_questions.resolved IS '客户确认已解决';

COMMENT ON COLUMN public.tech_questions.answered_at IS '解答时间';

COMMENT ON COLUMN public.tech_questions.created_at IS '创建时间';

COMMENT ON COLUMN public.tech_questions.updated_at IS '更新时间';

CREATE TABLE public.test_cases (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    requirement_id character varying(64),
    title character varying(256) NOT NULL,
    test_type character varying(32),
    priority character varying(16) DEFAULT 'medium'::character varying,
    preconditions text,
    test_steps jsonb,
    expected_result text,
    status character varying(32) DEFAULT 'draft'::character varying,
    executor_id character varying(64),
    executed_at timestamp with time zone,
    actual_result text,
    bug_id character varying(64),
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_test_cases_bug_id_not_empty CHECK (((bug_id IS NULL) OR ((bug_id)::text <> ''::text))),
    CONSTRAINT chk_test_cases_executor_id_not_empty CHECK (((executor_id IS NULL) OR ((executor_id)::text <> ''::text))),
    CONSTRAINT chk_test_cases_project_id_not_empty CHECK (((project_id)::text <> ''::text)),
    CONSTRAINT chk_test_cases_requirement_id_not_empty CHECK (((requirement_id IS NULL) OR ((requirement_id)::text <> ''::text)))
);

COMMENT ON TABLE public.test_cases IS '测试用例表（test_cases）';

COMMENT ON COLUMN public.test_cases.id IS '主键ID';

COMMENT ON COLUMN public.test_cases.project_id IS '项目ID';

COMMENT ON COLUMN public.test_cases.requirement_id IS '关联需求';

COMMENT ON COLUMN public.test_cases.title IS '标题';

COMMENT ON COLUMN public.test_cases.test_type IS 'functional(功能)/interface(接口)/performance(性能)/security(安全)/compatibility(兼容性)';

COMMENT ON COLUMN public.test_cases.priority IS 'low/medium/high/critical';

COMMENT ON COLUMN public.test_cases.preconditions IS '前置条件';

COMMENT ON COLUMN public.test_cases.test_steps IS '测试步骤数组';

COMMENT ON COLUMN public.test_cases.expected_result IS '期望结果';

COMMENT ON COLUMN public.test_cases.status IS 'draft/reviewed/executing/passed/failed/blocked';

COMMENT ON COLUMN public.test_cases.executor_id IS '执行人ID';

COMMENT ON COLUMN public.test_cases.executed_at IS '已执行时间';

COMMENT ON COLUMN public.test_cases.actual_result IS '实际结果';

COMMENT ON COLUMN public.test_cases.bug_id IS '关联缺陷';

COMMENT ON COLUMN public.test_cases.created_at IS '创建时间';

COMMENT ON COLUMN public.test_cases.updated_at IS '更新时间';

CREATE TABLE public.todos (
    id character varying(64) NOT NULL,
    user_id character varying(64),
    text character varying(1024) NOT NULL,
    due character varying(64),
    overdue boolean DEFAULT false,
    done boolean DEFAULT false,
    type character varying(32),
    resource_type character varying(32),
    resource_id character varying(64),
    CONSTRAINT chk_todos_user_not_empty CHECK (((user_id IS NULL) OR ((user_id)::text <> ''::text)))
);

COMMENT ON TABLE public.todos IS '待办事项表：个人待办任务（todos）';

COMMENT ON COLUMN public.todos.id IS '主键ID';

COMMENT ON COLUMN public.todos.user_id IS '用户ID';

COMMENT ON COLUMN public.todos.text IS '文本内容';

COMMENT ON COLUMN public.todos.due IS '截止';

COMMENT ON COLUMN public.todos.overdue IS '逾期';

COMMENT ON COLUMN public.todos.done IS '完成';

COMMENT ON COLUMN public.todos.type IS '待办类型：billing_check(开票条件核对) 等；空为历史个人待办';

COMMENT ON COLUMN public.todos.resource_type IS '关联资源类型：project_acceptance / project / contract 等';

COMMENT ON COLUMN public.todos.resource_id IS '关联资源ID';

CREATE TABLE public.training_records (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    training_type character varying(32),
    title character varying(256) NOT NULL,
    description text,
    trainer_id character varying(64),
    trainee_count integer DEFAULT 0,
    trainees jsonb,
    training_date date,
    duration_hours numeric(5,2),
    location character varying(256),
    material_url character varying(512),
    video_url character varying(512),
    assessment_score numeric(5,2),
    feedback_summary text,
    status character varying(32) DEFAULT 'planned'::character varying,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_training_records_project_id_not_empty CHECK (((project_id)::text <> ''::text)),
    CONSTRAINT chk_training_records_trainer_id_not_empty CHECK (((trainer_id IS NULL) OR ((trainer_id)::text <> ''::text)))
);

COMMENT ON TABLE public.training_records IS '培训记录表（training_records）';

COMMENT ON COLUMN public.training_records.id IS '主键ID';

COMMENT ON COLUMN public.training_records.project_id IS '项目ID';

COMMENT ON COLUMN public.training_records.training_type IS 'admin(管理员培训)/business(业务用户培训)/technical(技术培训)';

COMMENT ON COLUMN public.training_records.title IS '标题';

COMMENT ON COLUMN public.training_records.description IS '描述';

COMMENT ON COLUMN public.training_records.trainer_id IS '培训师ID';

COMMENT ON COLUMN public.training_records.trainee_count IS '学员计数';

COMMENT ON COLUMN public.training_records.trainees IS '参训人员列表';

COMMENT ON COLUMN public.training_records.training_date IS '培训日期';

COMMENT ON COLUMN public.training_records.duration_hours IS '时长(小时)';

COMMENT ON COLUMN public.training_records.location IS '线上/线下地点';

COMMENT ON COLUMN public.training_records.material_url IS '培训材料URL';

COMMENT ON COLUMN public.training_records.video_url IS '培训视频URL';

COMMENT ON COLUMN public.training_records.assessment_score IS '考核平均分';

COMMENT ON COLUMN public.training_records.feedback_summary IS '反馈总结';

COMMENT ON COLUMN public.training_records.status IS 'planned/completed/canceled';

COMMENT ON COLUMN public.training_records.created_at IS '创建时间';

COMMENT ON COLUMN public.training_records.updated_at IS '更新时间';

CREATE TABLE public.unsubscribes (
    id character varying(64) NOT NULL,
    email character varying(256) NOT NULL,
    name character varying(128),
    campaign_id character varying(64),
    reason character varying(256),
    channel character varying(16) DEFAULT 'email'::character varying,
    created_at character varying(32)
);

COMMENT ON TABLE public.unsubscribes IS '退订台账：EDM/短信退订记录，发送时自动排除';

CREATE TABLE public.upsell_opportunities (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    contract_id character varying(64),
    opportunity_id character varying(64),
    title character varying(256) NOT NULL,
    upsell_type character varying(32),
    description text,
    estimated_amount numeric(14,2),
    quoted_amount numeric(14,2),
    final_amount numeric(14,2),
    status character varying(32) DEFAULT 'identified'::character varying,
    probability integer DEFAULT 50,
    owner_id character varying(64),
    need_description text,
    timeline character varying(64),
    remark text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_upsell_opportunities_contract_id_not_empty CHECK (((contract_id IS NULL) OR ((contract_id)::text <> ''::text))),
    CONSTRAINT chk_upsell_opportunities_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_upsell_opportunities_opportunity_id_not_empty CHECK (((opportunity_id IS NULL) OR ((opportunity_id)::text <> ''::text))),
    CONSTRAINT chk_upsell_opportunities_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.upsell_opportunities IS '增购商机表（upsell_opportunities）';

COMMENT ON COLUMN public.upsell_opportunities.id IS '主键ID';

COMMENT ON COLUMN public.upsell_opportunities.customer_id IS '客户ID';

COMMENT ON COLUMN public.upsell_opportunities.contract_id IS '合同ID';

COMMENT ON COLUMN public.upsell_opportunities.opportunity_id IS '关联商机(如有)';

COMMENT ON COLUMN public.upsell_opportunities.title IS '标题';

COMMENT ON COLUMN public.upsell_opportunities.upsell_type IS 'module(新模块)/capacity(扩容)/upgrade(升级)/addon(附加组件)/license(授权)';

COMMENT ON COLUMN public.upsell_opportunities.description IS '描述';

COMMENT ON COLUMN public.upsell_opportunities.estimated_amount IS '预计金额';

COMMENT ON COLUMN public.upsell_opportunities.quoted_amount IS '已报价金额';

COMMENT ON COLUMN public.upsell_opportunities.final_amount IS '最终金额';

COMMENT ON COLUMN public.upsell_opportunities.status IS 'identified/qualified/quoted/negotiating/won/lost';

COMMENT ON COLUMN public.upsell_opportunities.probability IS '赢率(百分比)';

COMMENT ON COLUMN public.upsell_opportunities.owner_id IS '负责人ID';

COMMENT ON COLUMN public.upsell_opportunities.need_description IS '需要描述';

COMMENT ON COLUMN public.upsell_opportunities.timeline IS '客户期望时间';

COMMENT ON COLUMN public.upsell_opportunities.remark IS '备注';

COMMENT ON COLUMN public.upsell_opportunities.created_at IS '创建时间';

COMMENT ON COLUMN public.upsell_opportunities.updated_at IS '更新时间';

CREATE TABLE public.user_roles (
    user_id character varying(64) NOT NULL,
    role_id character varying(64) NOT NULL,
    is_primary boolean DEFAULT false,
    granted_by character varying(64),
    granted_at timestamp with time zone DEFAULT now(),
    expires_at timestamp with time zone,
    CONSTRAINT chk_user_roles_user_id_not_empty CHECK (((user_id)::text <> ''::text))
);

COMMENT ON TABLE public.user_roles IS '用户角色关联表：1 主角色 + N 附加角色的多对多关系（user_roles）';

COMMENT ON COLUMN public.user_roles.user_id IS '用户ID';

COMMENT ON COLUMN public.user_roles.role_id IS '角色ID';

COMMENT ON COLUMN public.user_roles.is_primary IS '是否主角色';

COMMENT ON COLUMN public.user_roles.granted_by IS '授权人';

COMMENT ON COLUMN public.user_roles.granted_at IS '授权时间';

COMMENT ON COLUMN public.user_roles.expires_at IS '临时授权到期时间，nil=永久';

CREATE TABLE public.users (
    id character varying(64) NOT NULL,
    username character varying(64) NOT NULL,
    password character varying(256) NOT NULL,
    name character varying(128) NOT NULL,
    email character varying(256),
    phone character varying(32),
    role_id character varying(64),
    role_name character varying(128),
    dept_id character varying(64),
    status integer DEFAULT 1 NOT NULL,
    is_admin boolean DEFAULT false,
    totp_secret character varying(200),
    totp_enabled boolean DEFAULT false,
    must_change_password boolean DEFAULT false,
    login_fail_count integer DEFAULT 0,
    locked_until timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_users_dept_id_not_empty CHECK (((dept_id IS NULL) OR ((dept_id)::text <> ''::text))),
    CONSTRAINT chk_users_role_id_not_empty CHECK (((role_id IS NULL) OR ((role_id)::text <> ''::text)))
);

COMMENT ON TABLE public.users IS '用户账号表：系统用户、登录凭证与角色绑定（users）';

COMMENT ON COLUMN public.users.id IS '主键ID';

COMMENT ON COLUMN public.users.username IS '用户名';

COMMENT ON COLUMN public.users.password IS '密码';

COMMENT ON COLUMN public.users.name IS '名称';

COMMENT ON COLUMN public.users.email IS '电子邮箱';

COMMENT ON COLUMN public.users.phone IS '联系电话';

COMMENT ON COLUMN public.users.role_id IS '角色ID';

COMMENT ON COLUMN public.users.role_name IS '角色名称';

COMMENT ON COLUMN public.users.dept_id IS '所属部门ID';

COMMENT ON COLUMN public.users.status IS '状态';

COMMENT ON COLUMN public.users.is_admin IS '是否管理员';

COMMENT ON COLUMN public.users.totp_secret IS 'TOTP 密钥（Base32，双因子认证）';

COMMENT ON COLUMN public.users.totp_enabled IS 'TOTP 双因子是否已启用';

COMMENT ON COLUMN public.users.must_change_password IS '下次登录是否强制改密';

COMMENT ON COLUMN public.users.login_fail_count IS '连续登录失败次数';

COMMENT ON COLUMN public.users.locked_until IS '登录锁定截止时间';

COMMENT ON COLUMN public.users.created_at IS '创建时间';

COMMENT ON COLUMN public.users.updated_at IS '更新时间';

CREATE TABLE public.visit_plans (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    customer_name character varying(256),
    title character varying(256) NOT NULL,
    planned_date character varying(32) NOT NULL,
    planned_time character varying(16),
    type character varying(32) DEFAULT 'visit'::character varying,
    purpose character varying(512),
    attendee_ids jsonb DEFAULT '[]'::jsonb,
    customer_contacts jsonb DEFAULT '[]'::jsonb,
    location character varying(256),
    agenda text,
    status character varying(32) DEFAULT 'planned'::character varying,
    approval_status character varying(32),
    approver_id character varying(64),
    approver_name character varying(128),
    approved_at character varying(32),
    visit_record_id character varying(64),
    opportunity_id character varying(64),
    owner_id character varying(64),
    owner character varying(128),
    remark text,
    visit_remind_sent boolean DEFAULT false,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_visit_plans_approver_id_not_empty CHECK (((approver_id IS NULL) OR ((approver_id)::text <> ''::text))),
    CONSTRAINT chk_visit_plans_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_visit_plans_opportunity_id_not_empty CHECK (((opportunity_id IS NULL) OR ((opportunity_id)::text <> ''::text))),
    CONSTRAINT chk_visit_plans_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.visit_plans IS '客户拜访计划表：拜访计划与审批（visit_plans）';

COMMENT ON COLUMN public.visit_plans.id IS '主键ID';

COMMENT ON COLUMN public.visit_plans.customer_id IS '客户ID';

COMMENT ON COLUMN public.visit_plans.customer_name IS '客户名称';

COMMENT ON COLUMN public.visit_plans.title IS '拜访主题';

COMMENT ON COLUMN public.visit_plans.planned_date IS '计划日期';

COMMENT ON COLUMN public.visit_plans.planned_time IS '计划时间段';

COMMENT ON COLUMN public.visit_plans.type IS 'visit/meeting/demo/inspection';

COMMENT ON COLUMN public.visit_plans.purpose IS '拜访目的';

COMMENT ON COLUMN public.visit_plans.attendee_ids IS '参会人ID列表(JSON)';

COMMENT ON COLUMN public.visit_plans.customer_contacts IS '客户联系人';

COMMENT ON COLUMN public.visit_plans.location IS '地点';

COMMENT ON COLUMN public.visit_plans.agenda IS '议程';

COMMENT ON COLUMN public.visit_plans.status IS 'planned/approved/ongoing/completed/cancelled';

COMMENT ON COLUMN public.visit_plans.approval_status IS 'pending/approved/rejected';

COMMENT ON COLUMN public.visit_plans.approver_id IS '审批人ID';

COMMENT ON COLUMN public.visit_plans.approver_name IS '审批人姓名';

COMMENT ON COLUMN public.visit_plans.approved_at IS '批准时间';

COMMENT ON COLUMN public.visit_plans.visit_record_id IS '关联的实际拜访记录';

COMMENT ON COLUMN public.visit_plans.opportunity_id IS '商机ID';

COMMENT ON COLUMN public.visit_plans.owner_id IS '负责人ID';

COMMENT ON COLUMN public.visit_plans.owner IS '负责人姓名';

COMMENT ON COLUMN public.visit_plans.remark IS '备注';

COMMENT ON COLUMN public.visit_plans.visit_remind_sent IS '已发送到期前提醒（留存调度器幂等标记，#452）';

COMMENT ON COLUMN public.visit_plans.created_at IS '创建时间';

COMMENT ON COLUMN public.visit_plans.updated_at IS '更新时间';

CREATE TABLE public.visit_records (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    customer_name character varying(256),
    date character varying(32) NOT NULL,
    type character varying(32) DEFAULT 'visit'::character varying,
    purpose character varying(512),
    participants character varying(512),
    content text,
    feedback character varying(1024),
    next_step character varying(512),
    next_date character varying(32),
    location character varying(256),
    gps_lat character varying(32),
    gps_lng character varying(32),
    photos jsonb DEFAULT '[]'::jsonb,
    opportunity_id character varying(64),
    owner_id character varying(64),
    owner character varying(128),
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_visit_records_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_visit_records_opportunity_id_not_empty CHECK (((opportunity_id IS NULL) OR ((opportunity_id)::text <> ''::text))),
    CONSTRAINT chk_visit_records_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.visit_records IS '客户拜访记录表：拜访签到、内容与反馈（visit_records）';

COMMENT ON COLUMN public.visit_records.id IS '主键ID';

COMMENT ON COLUMN public.visit_records.customer_id IS '客户ID';

COMMENT ON COLUMN public.visit_records.customer_name IS '客户名称';

COMMENT ON COLUMN public.visit_records.date IS '日期';

COMMENT ON COLUMN public.visit_records.type IS 'visit/meeting/call/demo';

COMMENT ON COLUMN public.visit_records.purpose IS '目的';

COMMENT ON COLUMN public.visit_records.participants IS '逗号分隔的参与人';

COMMENT ON COLUMN public.visit_records.content IS '内容';

COMMENT ON COLUMN public.visit_records.feedback IS '反馈';

COMMENT ON COLUMN public.visit_records.next_step IS '下一个步骤';

COMMENT ON COLUMN public.visit_records.next_date IS '下次日期';

COMMENT ON COLUMN public.visit_records.location IS '地点';

COMMENT ON COLUMN public.visit_records.gps_lat IS '签到纬度';

COMMENT ON COLUMN public.visit_records.gps_lng IS '签到经度';

COMMENT ON COLUMN public.visit_records.photos IS '照片列表(JSON)';

COMMENT ON COLUMN public.visit_records.opportunity_id IS '关联商机';

COMMENT ON COLUMN public.visit_records.owner_id IS '负责人ID';

COMMENT ON COLUMN public.visit_records.owner IS '负责人姓名';

COMMENT ON COLUMN public.visit_records.created_at IS '创建时间';

COMMENT ON COLUMN public.visit_records.updated_at IS '更新时间';

CREATE TABLE public.wallet_share_analyses (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    analysis_period character varying(16),
    customer_total_budget numeric(14,2),
    our_share numeric(14,2),
    competitor_shares jsonb,
    our_percentage numeric(5,2),
    growth_potential numeric(14,2),
    analysis_summary text,
    recommendations text,
    analyzed_by character varying(64),
    analyzed_at date,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_wallet_share_analyses_customer_id_not_empty CHECK (((customer_id)::text <> ''::text))
);

COMMENT ON TABLE public.wallet_share_analyses IS '客户钱包份额分析表（wallet_share_analyses）';

COMMENT ON COLUMN public.wallet_share_analyses.id IS '主键ID';

COMMENT ON COLUMN public.wallet_share_analyses.customer_id IS '客户ID';

COMMENT ON COLUMN public.wallet_share_analyses.analysis_period IS '2026/2026-Q1/等';

COMMENT ON COLUMN public.wallet_share_analyses.customer_total_budget IS '客户总预算';

COMMENT ON COLUMN public.wallet_share_analyses.our_share IS '我方份额';

COMMENT ON COLUMN public.wallet_share_analyses.competitor_shares IS '竞品份额 [{name, amount, percentage}]';

COMMENT ON COLUMN public.wallet_share_analyses.our_percentage IS '我方占比%';

COMMENT ON COLUMN public.wallet_share_analyses.growth_potential IS '增长空间';

COMMENT ON COLUMN public.wallet_share_analyses.analysis_summary IS '分析摘要';

COMMENT ON COLUMN public.wallet_share_analyses.recommendations IS '建议';

COMMENT ON COLUMN public.wallet_share_analyses.analyzed_by IS '分析操作人';

COMMENT ON COLUMN public.wallet_share_analyses.analyzed_at IS '分析时间';

COMMENT ON COLUMN public.wallet_share_analyses.created_at IS '创建时间';

COMMENT ON COLUMN public.wallet_share_analyses.updated_at IS '更新时间';

CREATE TABLE public.weekly_reports (
    id character varying(64) NOT NULL,
    project_id character varying(64) NOT NULL,
    project_name character varying(256),
    report_period character varying(16) NOT NULL,
    week_start character varying(16),
    week_end character varying(16),
    status character varying(16) DEFAULT 'draft'::character varying,
    summary text,
    tasks_completed integer DEFAULT 0,
    tasks_in_progress integer DEFAULT 0,
    tasks_delayed integer DEFAULT 0,
    new_tasks jsonb DEFAULT '[]'::jsonb,
    risks_new jsonb DEFAULT '[]'::jsonb,
    risks_changed jsonb DEFAULT '[]'::jsonb,
    issues_new jsonb DEFAULT '[]'::jsonb,
    issues_unresolved jsonb DEFAULT '[]'::jsonb,
    milestones_reached jsonb DEFAULT '[]'::jsonb,
    deliverables_completed jsonb DEFAULT '[]'::jsonb,
    changes_this_week jsonb DEFAULT '[]'::jsonb,
    cost_this_week numeric(14,2) DEFAULT 0,
    cost_to_date numeric(14,2) DEFAULT 0,
    budget_consumption_rate numeric(5,2) DEFAULT 0,
    last_week_plan text,
    plan_for_next_week text,
    deviation_analysis text,
    risk_overview text,
    coordination_needed text,
    customer_feedback text,
    submitted_by character varying(64),
    submitted_at timestamp with time zone,
    reviewed_by character varying(64),
    reviewed_at timestamp with time zone,
    review_comment text,
    is_auto_generated boolean DEFAULT false,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT chk_weekly_reports_project_id_not_empty CHECK (((project_id)::text <> ''::text))
);

COMMENT ON TABLE public.weekly_reports IS '周报表（weekly_reports）';

COMMENT ON COLUMN public.weekly_reports.id IS '主键ID';

COMMENT ON COLUMN public.weekly_reports.project_id IS '项目ID';

COMMENT ON COLUMN public.weekly_reports.project_name IS '项目名称';

COMMENT ON COLUMN public.weekly_reports.report_period IS '"2026-W30"';

COMMENT ON COLUMN public.weekly_reports.week_start IS '"2026-07-27"';

COMMENT ON COLUMN public.weekly_reports.week_end IS '"2026-08-02"';

COMMENT ON COLUMN public.weekly_reports.status IS 'draft/submitted/reviewed/archived';

COMMENT ON COLUMN public.weekly_reports.summary IS 'PM填写的总体摘要';

COMMENT ON COLUMN public.weekly_reports.tasks_completed IS '已完成任务数';

COMMENT ON COLUMN public.weekly_reports.tasks_in_progress IS '进行中任务数';

COMMENT ON COLUMN public.weekly_reports.tasks_delayed IS '延期任务数';

COMMENT ON COLUMN public.weekly_reports.new_tasks IS '["新增任务标题", ...]';

COMMENT ON COLUMN public.weekly_reports.risks_new IS '风险新';

COMMENT ON COLUMN public.weekly_reports.risks_changed IS '风险变更';

COMMENT ON COLUMN public.weekly_reports.issues_new IS '问题新';

COMMENT ON COLUMN public.weekly_reports.issues_unresolved IS '问题未解决';

COMMENT ON COLUMN public.weekly_reports.milestones_reached IS '里程碑达成';

COMMENT ON COLUMN public.weekly_reports.deliverables_completed IS '交付物完成';

COMMENT ON COLUMN public.weekly_reports.changes_this_week IS '变更本周';

COMMENT ON COLUMN public.weekly_reports.cost_this_week IS '本周成本增量（本期累计-上期累计快照）';
COMMENT ON COLUMN public.weekly_reports.cost_to_date IS '生成时累计成本快照（供下期算周增量）';

COMMENT ON COLUMN public.weekly_reports.budget_consumption_rate IS '百分比(%)';

COMMENT ON COLUMN public.weekly_reports.last_week_plan IS '上期提交的下周计划（供本期承诺核对）';
COMMENT ON COLUMN public.weekly_reports.plan_for_next_week IS '下周计划';

COMMENT ON COLUMN public.weekly_reports.deviation_analysis IS '进度偏差分析';

COMMENT ON COLUMN public.weekly_reports.risk_overview IS '风险概述';

COMMENT ON COLUMN public.weekly_reports.coordination_needed IS '需上级协调事项';

COMMENT ON COLUMN public.weekly_reports.customer_feedback IS '客户反馈';

COMMENT ON COLUMN public.weekly_reports.submitted_by IS '提交人';

COMMENT ON COLUMN public.weekly_reports.submitted_at IS '提交时间';

COMMENT ON COLUMN public.weekly_reports.reviewed_by IS '审核人';

COMMENT ON COLUMN public.weekly_reports.reviewed_at IS '审查时间';

COMMENT ON COLUMN public.weekly_reports.review_comment IS '审查意见';

COMMENT ON COLUMN public.weekly_reports.is_auto_generated IS '是否自动生成';

COMMENT ON COLUMN public.weekly_reports.created_at IS '创建时间';

COMMENT ON COLUMN public.weekly_reports.updated_at IS '更新时间';

CREATE TABLE public.winback_plans (
    id character varying(64) NOT NULL,
    customer_id character varying(64) NOT NULL,
    plan_name character varying(256) NOT NULL,
    strategy text,
    status character varying(16) DEFAULT 'open'::character varying,
    owner_id character varying(64),
    start_date character varying(32),
    won_date character varying(32),
    notes text,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_winback_plans_customer_id_not_empty CHECK (((customer_id)::text <> ''::text)),
    CONSTRAINT chk_winback_plans_owner_id_not_empty CHECK (((owner_id IS NULL) OR ((owner_id)::text <> ''::text)))
);

COMMENT ON TABLE public.winback_plans IS '客户赢回计划表：流失/衰退客户赢回策略与执行跟踪（winback_plans）';

COMMENT ON COLUMN public.winback_plans.id IS '主键ID';

COMMENT ON COLUMN public.winback_plans.customer_id IS '客户ID';

COMMENT ON COLUMN public.winback_plans.plan_name IS '赢回计划名称';

COMMENT ON COLUMN public.winback_plans.strategy IS '赢回策略';

COMMENT ON COLUMN public.winback_plans.status IS 'open/in_progress/won(赢回成功)/lost/cancelled';

COMMENT ON COLUMN public.winback_plans.owner_id IS '负责人ID';

COMMENT ON COLUMN public.winback_plans.start_date IS '开始日期';

COMMENT ON COLUMN public.winback_plans.won_date IS '赢回成功日期';

COMMENT ON COLUMN public.winback_plans.notes IS '备注';

COMMENT ON COLUMN public.winback_plans.created_at IS '创建时间';

COMMENT ON COLUMN public.winback_plans.updated_at IS '更新时间';

CREATE TABLE public.work_reports (
    id character varying(64) NOT NULL,
    report_type character varying(8) NOT NULL,
    role_type character varying(16) NOT NULL,
    author_id character varying(64),
    author_name character varying(128),
    report_date character varying(16) NOT NULL,
    customer_id character varying(64),
    customer_name character varying(256),
    opportunity_id character varying(64),
    opportunity_name character varying(256),
    project_id character varying(64),
    project_name character varying(256),
    ticket_id character varying(64),
    ticket_number character varying(64),
    done text NOT NULL,
    plan text,
    issues text,
    hours numeric(5,1),
    status character varying(16) DEFAULT 'draft'::character varying,
    created_at character varying(32),
    updated_at character varying(32),
    CONSTRAINT chk_work_reports_author_id_not_empty CHECK (((author_id IS NULL) OR ((author_id)::text <> ''::text))),
    CONSTRAINT chk_work_reports_customer_id_not_empty CHECK (((customer_id IS NULL) OR ((customer_id)::text <> ''::text))),
    CONSTRAINT chk_work_reports_opportunity_id_not_empty CHECK (((opportunity_id IS NULL) OR ((opportunity_id)::text <> ''::text))),
    CONSTRAINT chk_work_reports_project_id_not_empty CHECK (((project_id IS NULL) OR ((project_id)::text <> ''::text))),
    CONSTRAINT chk_work_reports_ticket_id_not_empty CHECK (((ticket_id IS NULL) OR ((ticket_id)::text <> ''::text)))
);

ALTER TABLE ONLY public.audit_logs ALTER COLUMN id SET DEFAULT nextval('public.audit_logs_id_seq'::regclass);

ALTER TABLE ONLY public.ab_tests
    ADD CONSTRAINT ab_tests_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.accounts_receivable
    ADD CONSTRAINT accounts_receivable_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.action_items
    ADD CONSTRAINT action_items_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.action_tasks
    ADD CONSTRAINT action_tasks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.activities
    ADD CONSTRAINT activities_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.ai_providers
    ADD CONSTRAINT ai_providers_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.ai_tasks
    ADD CONSTRAINT ai_tasks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.approval_delegates
    ADD CONSTRAINT approval_delegates_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.approval_flows
    ADD CONSTRAINT approval_flows_code_key UNIQUE (code);

ALTER TABLE ONLY public.approval_flows
    ADD CONSTRAINT approval_flows_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.approval_steps
    ADD CONSTRAINT approval_steps_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.approvals
    ADD CONSTRAINT approvals_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.automation_rule_logs
    ADD CONSTRAINT automation_rule_logs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.automation_rules
    ADD CONSTRAINT automation_rules_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bad_debt_provisions
    ADD CONSTRAINT bad_debt_provisions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bad_debts
    ADD CONSTRAINT bad_debts_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bant_assessments
    ADD CONSTRAINT bant_assessments_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bid_competitors
    ADD CONSTRAINT bid_competitors_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bid_documents
    ADD CONSTRAINT bid_documents_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bid_guarantees
    ADD CONSTRAINT bid_guarantees_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bid_monitor_results
    ADD CONSTRAINT bid_monitor_results_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bid_opening_records
    ADD CONSTRAINT bid_opening_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bid_projects
    ADD CONSTRAINT bid_projects_bid_number_key UNIQUE (bid_number);

ALTER TABLE ONLY public.bid_projects
    ADD CONSTRAINT bid_projects_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bid_questions
    ADD CONSTRAINT bid_questions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bid_response_items
    ADD CONSTRAINT bid_response_items_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bid_reviews
    ADD CONSTRAINT bid_reviews_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bid_sources
    ADD CONSTRAINT bid_sources_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bid_tasks
    ADD CONSTRAINT bid_tasks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.bugs
    ADD CONSTRAINT bugs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.call_records
    ADD CONSTRAINT call_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.campaign_registrations
    ADD CONSTRAINT campaign_registrations_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.campaigns
    ADD CONSTRAINT campaigns_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.case_studies
    ADD CONSTRAINT case_studies_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.ccb_approval_records
    ADD CONSTRAINT ccb_approval_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.change_impact_analyses
    ADD CONSTRAINT change_impact_analyses_change_id_key UNIQUE (change_id);

ALTER TABLE ONLY public.change_impact_analyses
    ADD CONSTRAINT change_impact_analyses_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.change_implementation_tasks
    ADD CONSTRAINT change_implementation_tasks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.change_requests
    ADD CONSTRAINT change_requests_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.communication_plans
    ADD CONSTRAINT communication_plans_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.communication_records
    ADD CONSTRAINT communication_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.competitor_customers
    ADD CONSTRAINT competitor_customers_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.competitor_intels
    ADD CONSTRAINT competitor_intels_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.competitor_reaches
    ADD CONSTRAINT competitor_reaches_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.competitors
    ADD CONSTRAINT competitors_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contact_change_logs
    ADD CONSTRAINT contact_change_logs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.content_assets
    ADD CONSTRAINT content_assets_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.content_downloads
    ADD CONSTRAINT content_downloads_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contract_changes
    ADD CONSTRAINT contract_changes_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contract_clauses
    ADD CONSTRAINT contract_clauses_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contract_negotiations
    ADD CONSTRAINT contract_negotiations_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contract_obligations
    ADD CONSTRAINT contract_obligations_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contract_payment_plans
    ADD CONSTRAINT contract_payment_plans_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contract_reviews
    ADD CONSTRAINT contract_reviews_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contract_rule_reviews
    ADD CONSTRAINT contract_rule_reviews_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contract_seals
    ADD CONSTRAINT contract_seals_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contract_templates
    ADD CONSTRAINT contract_templates_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contracts
    ADD CONSTRAINT contracts_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.cost_entries
    ADD CONSTRAINT cost_entries_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.cost_estimations
    ADD CONSTRAINT cost_estimations_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.cross_sell_opportunities
    ADD CONSTRAINT cross_sell_opportunities_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.customer_cares
    ADD CONSTRAINT customer_cares_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.customer_contacts
    ADD CONSTRAINT customer_contacts_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.customer_expansion_records
    ADD CONSTRAINT customer_expansion_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.customer_follow_ups
    ADD CONSTRAINT customer_follow_ups_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.customer_invoice_profiles
    ADD CONSTRAINT customer_invoice_profiles_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.customer_satisfaction_surveys
    ADD CONSTRAINT customer_satisfaction_surveys_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.customer_segments
    ADD CONSTRAINT customer_segments_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.customer_team_members
    ADD CONSTRAINT customer_team_members_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.customers
    ADD CONSTRAINT customers_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.demos
    ADD CONSTRAINT demos_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.departments
    ADD CONSTRAINT departments_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.deployment_records
    ADD CONSTRAINT deployment_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.directory_entries
    ADD CONSTRAINT directory_entries_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.document_templates
    ADD CONSTRAINT document_templates_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.dunning_records
    ADD CONSTRAINT dunning_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.edm_campaigns
    ADD CONSTRAINT edm_campaigns_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.edm_open_logs
    ADD CONSTRAINT edm_open_logs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.email_templates
    ADD CONSTRAINT email_templates_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.event_invitations
    ADD CONSTRAINT event_invitations_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.executive_visits
    ADD CONSTRAINT executive_visits_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.field_policies
    ADD CONSTRAINT field_policies_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.gate_conditions
    ADD CONSTRAINT gate_conditions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.health_score_configs
    ADD CONSTRAINT health_score_configs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.incident_reports
    ADD CONSTRAINT incident_reports_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.industry_tree
    ADD CONSTRAINT industry_tree_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.invoices
    ADD CONSTRAINT invoices_invoice_number_key UNIQUE (invoice_number);

ALTER TABLE ONLY public.invoices
    ADD CONSTRAINT invoices_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.knowledge_base_articles
    ADD CONSTRAINT knowledge_base_articles_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.landing_pages
    ADD CONSTRAINT landing_pages_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.landing_submissions
    ADD CONSTRAINT landing_submissions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lead_assign_rules
    ADD CONSTRAINT lead_assign_rules_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lead_behaviors
    ADD CONSTRAINT lead_behaviors_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lead_handoffs
    ADD CONSTRAINT lead_handoffs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lead_score_history
    ADD CONSTRAINT lead_score_history_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lead_score_rules
    ADD CONSTRAINT lead_score_rules_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.leads
    ADD CONSTRAINT leads_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.lessons_learned
    ADD CONSTRAINT lessons_learned_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.ma_config
    ADD CONSTRAINT ma_config_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.meetings
    ADD CONSTRAINT meetings_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.menus
    ADD CONSTRAINT menus_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.message_channels
    ADD CONSTRAINT message_channels_channel_key UNIQUE (channel);

ALTER TABLE ONLY public.message_channels
    ADD CONSTRAINT message_channels_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.message_deliveries
    ADD CONSTRAINT message_deliveries_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.monthly_reports
    ADD CONSTRAINT monthly_reports_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.negotiation_records
    ADD CONSTRAINT negotiation_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.notification_preferences
    ADD CONSTRAINT notification_preferences_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.notification_preferences
    ADD CONSTRAINT notification_preferences_user_id_key UNIQUE (user_id);

ALTER TABLE ONLY public.notification_rules
    ADD CONSTRAINT notification_rules_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.notification_templates
    ADD CONSTRAINT notification_templates_code_key UNIQUE (code);

ALTER TABLE ONLY public.notification_templates
    ADD CONSTRAINT notification_templates_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.number_sequences
    ADD CONSTRAINT number_sequences_pkey PRIMARY KEY (biz_type, period);

ALTER TABLE ONLY public.nurture_contents
    ADD CONSTRAINT nurture_contents_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.nurture_executions
    ADD CONSTRAINT nurture_executions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.nurture_flows
    ADD CONSTRAINT nurture_flows_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.operation_logs
    ADD CONSTRAINT operation_logs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.opportunities
    ADD CONSTRAINT opportunities_opp_number_key UNIQUE (opp_number);

ALTER TABLE ONLY public.opportunities
    ADD CONSTRAINT opportunities_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.opportunity_close_records
    ADD CONSTRAINT opportunity_close_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.opportunity_collaboration
    ADD CONSTRAINT opportunity_collaboration_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.opportunity_competitors
    ADD CONSTRAINT opportunity_competitors_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.opportunity_follow_ups
    ADD CONSTRAINT opportunity_follow_ups_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.opportunity_predictions
    ADD CONSTRAINT opportunity_predictions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.opportunity_resources
    ADD CONSTRAINT opportunity_resources_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.opportunity_reviews
    ADD CONSTRAINT opportunity_reviews_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.opportunity_scores
    ADD CONSTRAINT opportunity_scores_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.opportunity_stage_history
    ADD CONSTRAINT opportunity_stage_history_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.order_items
    ADD CONSTRAINT order_items_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.orders
    ADD CONSTRAINT orders_order_number_key UNIQUE (order_number);

ALTER TABLE ONLY public.orders
    ADD CONSTRAINT orders_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.outbound_scripts
    ADD CONSTRAINT outbound_scripts_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.outbound_tasks
    ADD CONSTRAINT outbound_tasks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.partner_commissions
    ADD CONSTRAINT partner_commissions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.partners
    ADD CONSTRAINT partners_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.payment_records
    ADD CONSTRAINT payment_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.permissions
    ADD CONSTRAINT permissions_code_key UNIQUE (code);

ALTER TABLE ONLY public.permissions
    ADD CONSTRAINT permissions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.poc_issues
    ADD CONSTRAINT poc_issues_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.poc_projects
    ADD CONSTRAINT poc_projects_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.presales_research_records
    ADD CONSTRAINT presales_research_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.presales_research_tasks
    ADD CONSTRAINT presales_research_tasks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.presales_tasks
    ADD CONSTRAINT presales_tasks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.presales_work_hours
    ADD CONSTRAINT presales_work_hours_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.products
    ADD CONSTRAINT products_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.products
    ADD CONSTRAINT products_product_code_key UNIQUE (product_code);

ALTER TABLE ONLY public.project_acceptances
    ADD CONSTRAINT project_acceptances_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.project_baselines
    ADD CONSTRAINT project_baselines_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.project_changes
    ADD CONSTRAINT project_changes_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.project_deliverables
    ADD CONSTRAINT project_deliverables_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.project_documents
    ADD CONSTRAINT project_documents_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.project_health_snapshots
    ADD CONSTRAINT project_health_snapshots_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.project_initiations
    ADD CONSTRAINT project_initiations_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.project_initiations
    ADD CONSTRAINT project_initiations_project_id_key UNIQUE (project_id);

ALTER TABLE ONLY public.project_issues
    ADD CONSTRAINT project_issues_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.project_milestones
    ADD CONSTRAINT project_milestones_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.project_risks
    ADD CONSTRAINT project_risks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.project_stage_gates
    ADD CONSTRAINT project_stage_gates_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.project_tasks
    ADD CONSTRAINT project_tasks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.project_wbs
    ADD CONSTRAINT project_wbs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_project_number_key UNIQUE (project_number);

ALTER TABLE ONLY public.qualifications
    ADD CONSTRAINT qualifications_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.quality_metrics
    ADD CONSTRAINT quality_metrics_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.quotation_items
    ADD CONSTRAINT quotation_items_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.quotation_read_events
    ADD CONSTRAINT quotation_read_events_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.quotation_roi_calcs
    ADD CONSTRAINT quotation_roi_calcs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.quotation_roi_calcs
    ADD CONSTRAINT quotation_roi_calcs_quotation_id_key UNIQUE (quotation_id);

ALTER TABLE ONLY public.quotation_versions
    ADD CONSTRAINT quotation_versions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.quotations
    ADD CONSTRAINT quotations_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.quotations
    ADD CONSTRAINT quotations_quot_number_key UNIQUE (quot_number);

ALTER TABLE ONLY public.reconciliation_statements
    ADD CONSTRAINT reconciliation_statements_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.reconciliation_statements
    ADD CONSTRAINT reconciliation_statements_statement_no_key UNIQUE (statement_no);

ALTER TABLE ONLY public.referral_rewards
    ADD CONSTRAINT referral_rewards_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.renewal_opportunities
    ADD CONSTRAINT renewal_opportunities_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.renewal_opportunities
    ADD CONSTRAINT renewal_opportunities_renewal_number_key UNIQUE (renewal_number);

ALTER TABLE ONLY public.renewal_records
    ADD CONSTRAINT renewal_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.requirements
    ADD CONSTRAINT requirements_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.resource_directories
    ADD CONSTRAINT resource_directories_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.retention_plans
    ADD CONSTRAINT retention_plans_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.revenue_forecasts
    ADD CONSTRAINT revenue_forecasts_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.role_data_domains
    ADD CONSTRAINT role_data_domains_pkey PRIMARY KEY (role_id, domain);

ALTER TABLE ONLY public.role_permissions
    ADD CONSTRAINT role_permissions_pkey PRIMARY KEY (role_id, permission_id);

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT roles_code_key UNIQUE (code);

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.sales_performances
    ADD CONSTRAINT sales_performances_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.sales_targets
    ADD CONSTRAINT sales_targets_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.seo_keywords
    ADD CONSTRAINT seo_keywords_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.service_improvement_plans
    ADD CONSTRAINT service_improvement_plans_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.service_reports
    ADD CONSTRAINT service_reports_customer_id_report_type_period_key UNIQUE (customer_id, report_type, period);

ALTER TABLE ONLY public.service_reports
    ADD CONSTRAINT service_reports_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.service_reports
    ADD CONSTRAINT service_reports_report_number_key UNIQUE (report_number);

ALTER TABLE ONLY public.shipping_items
    ADD CONSTRAINT shipping_items_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.sign_records
    ADD CONSTRAINT sign_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.sla_configs
    ADD CONSTRAINT sla_configs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.social_posts
    ADD CONSTRAINT social_posts_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.solutions
    ADD CONSTRAINT solutions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.stage_gate_checks
    ADD CONSTRAINT stage_gate_checks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.support_tickets
    ADD CONSTRAINT support_tickets_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.support_tickets
    ADD CONSTRAINT support_tickets_ticket_number_key UNIQUE (ticket_number);

ALTER TABLE ONLY public.survey_responses
    ADD CONSTRAINT survey_responses_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.surveys
    ADD CONSTRAINT surveys_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.tags
    ADD CONSTRAINT tags_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.task_dependencies
    ADD CONSTRAINT task_dependencies_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.tech_exchanges
    ADD CONSTRAINT tech_exchanges_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.tech_questions
    ADD CONSTRAINT tech_questions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.test_cases
    ADD CONSTRAINT test_cases_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.todos
    ADD CONSTRAINT todos_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.training_records
    ADD CONSTRAINT training_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.field_policies
    ADD CONSTRAINT uni_field_policies_target UNIQUE (module, field_name, role_id);

ALTER TABLE ONLY public.unsubscribes
    ADD CONSTRAINT unsubscribes_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.upsell_opportunities
    ADD CONSTRAINT upsell_opportunities_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT user_roles_pkey PRIMARY KEY (user_id, role_id);

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_username_key UNIQUE (username);

ALTER TABLE ONLY public.visit_plans
    ADD CONSTRAINT visit_plans_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.visit_records
    ADD CONSTRAINT visit_records_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.wallet_share_analyses
    ADD CONSTRAINT wallet_share_analyses_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.weekly_reports
    ADD CONSTRAINT weekly_reports_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.winback_plans
    ADD CONSTRAINT winback_plans_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.work_reports
    ADD CONSTRAINT work_reports_pkey PRIMARY KEY (id);

CREATE INDEX idx_acceptances_milestone_id ON public.project_acceptances USING btree (milestone_id);

CREATE INDEX idx_acceptances_project ON public.project_acceptances USING btree (project_id);

CREATE INDEX idx_acceptances_status ON public.project_acceptances USING btree (status);

CREATE INDEX idx_accounts_receivable_created_at ON public.accounts_receivable USING btree (created_at);

CREATE INDEX idx_action_items_assignee ON public.action_items USING btree (assigned_to);

CREATE INDEX idx_action_items_due ON public.action_items USING btree (due_date);

CREATE INDEX idx_action_items_meeting ON public.action_items USING btree (meeting_id);

CREATE INDEX idx_action_items_project ON public.action_items USING btree (project_id);

CREATE INDEX idx_action_items_status ON public.action_items USING btree (status);

CREATE INDEX idx_action_tasks_assignee ON public.action_tasks USING btree (assignee_id);

CREATE INDEX idx_action_tasks_customer ON public.action_tasks USING btree (customer_id);

CREATE INDEX idx_action_tasks_opp ON public.action_tasks USING btree (opportunity_id);

CREATE INDEX idx_action_tasks_status ON public.action_tasks USING btree (status);

CREATE INDEX idx_activities_user_id ON public.activities USING btree (user_id);

CREATE INDEX idx_ai_providers_provider ON public.ai_providers USING btree (provider);

CREATE INDEX idx_ai_providers_status ON public.ai_providers USING btree (status);

CREATE INDEX idx_ai_tasks_resource ON public.ai_tasks USING btree (resource_id);

CREATE INDEX idx_ai_tasks_status ON public.ai_tasks USING btree (status);

CREATE INDEX idx_ai_tasks_type ON public.ai_tasks USING btree (task_type);

CREATE INDEX idx_approvals_resource_id ON public.approvals USING btree (resource_id);

CREATE INDEX idx_approvals_status ON public.approvals USING btree (status);

CREATE INDEX idx_ar_aging ON public.accounts_receivable USING btree (aging_bucket);

CREATE INDEX idx_ar_customer ON public.accounts_receivable USING btree (customer_id);

CREATE INDEX idx_ar_status ON public.accounts_receivable USING btree (status);

CREATE INDEX idx_attachments_resource ON public.attachments USING btree (resource_type, resource_id);

CREATE INDEX idx_audit_logs_created_at ON public.audit_logs USING btree (created_at);

CREATE INDEX idx_audit_logs_user_id ON public.audit_logs USING btree (user_id);

CREATE INDEX idx_automation_logs_created ON public.automation_rule_logs USING btree (created_at);

CREATE INDEX idx_automation_logs_rule_target ON public.automation_rule_logs USING btree (rule_id, target_id);

CREATE INDEX idx_automation_rules_trigger ON public.automation_rules USING btree (trigger_type);

CREATE INDEX idx_bad_debt_provisions_customer ON public.bad_debt_provisions USING btree (customer_id);

CREATE INDEX idx_bad_debt_provisions_period ON public.bad_debt_provisions USING btree (period);

CREATE INDEX idx_bad_debt_provisions_status ON public.bad_debt_provisions USING btree (status);

CREATE INDEX idx_bad_debts_customer ON public.bad_debts USING btree (customer_id);

CREATE INDEX idx_bad_debts_status ON public.bad_debts USING btree (status);

CREATE INDEX idx_bant_assessed_at ON public.bant_assessments USING btree (assessed_at);

CREATE INDEX idx_bant_opp_id ON public.bant_assessments USING btree (opportunity_id);

CREATE INDEX idx_baselines_project ON public.project_baselines USING btree (project_id);

CREATE INDEX idx_bid_competitors_project ON public.bid_competitors USING btree (bid_project_id);

CREATE INDEX idx_bid_docs_project ON public.bid_documents USING btree (bid_project_id);

CREATE INDEX idx_bid_docs_type ON public.bid_documents USING btree (doc_type);

CREATE INDEX idx_bid_documents_created_at ON public.bid_documents USING btree (created_at);

CREATE INDEX idx_bid_guarantees_project ON public.bid_guarantees USING btree (bid_project_id);

CREATE INDEX idx_bid_monitor_source ON public.bid_monitor_results USING btree (source_id);

CREATE INDEX idx_bid_monitor_status ON public.bid_monitor_results USING btree (status);

CREATE INDEX idx_bid_opening_project ON public.bid_opening_records USING btree (bid_project_id);

CREATE INDEX idx_bid_projects_created_at ON public.bid_projects USING btree (created_at);

CREATE INDEX idx_bid_projects_customer ON public.bid_projects USING btree (customer_id);

CREATE INDEX idx_bid_projects_customer_created ON public.bid_projects USING btree (customer_id, created_at);

CREATE INDEX idx_bid_projects_deadline ON public.bid_projects USING btree (bid_deadline);

CREATE INDEX idx_bid_projects_opp ON public.bid_projects USING btree (opportunity_id);

CREATE INDEX idx_bid_projects_owner_id ON public.bid_projects USING btree (owner_id);

CREATE INDEX idx_bid_projects_status ON public.bid_projects USING btree (status);

CREATE INDEX idx_bid_questions_project ON public.bid_questions USING btree (bid_project_id);

CREATE INDEX idx_bid_questions_status ON public.bid_questions USING btree (status);

CREATE INDEX idx_bid_resp_project ON public.bid_response_items USING btree (bid_project_id);

CREATE INDEX idx_bid_resp_status ON public.bid_response_items USING btree (status);

CREATE INDEX idx_bid_reviews_created_at ON public.bid_reviews USING btree (created_at);

CREATE INDEX idx_bid_reviews_project ON public.bid_reviews USING btree (bid_project_id);

CREATE INDEX idx_bid_tasks_project ON public.bid_tasks USING btree (bid_project_id);

CREATE INDEX idx_bid_tasks_status ON public.bid_tasks USING btree (status);

CREATE INDEX idx_bugs_assignee ON public.bugs USING btree (assignee_id);

CREATE INDEX idx_bugs_project ON public.bugs USING btree (project_id);

CREATE INDEX idx_bugs_severity ON public.bugs USING btree (severity);

CREATE INDEX idx_bugs_status ON public.bugs USING btree (status);

CREATE INDEX idx_call_records_lead ON public.call_records USING btree (lead_id);

CREATE INDEX idx_call_records_task ON public.call_records USING btree (task_id);

CREATE INDEX idx_campaign_registrations_campaign ON public.campaign_registrations USING btree (campaign_id);

CREATE INDEX idx_campaigns_created_at ON public.campaigns USING btree (created_at);

CREATE INDEX idx_campaigns_owner_id ON public.campaigns USING btree (owner_id);

CREATE INDEX idx_campaigns_status ON public.campaigns USING btree (status);

CREATE INDEX idx_campaigns_type ON public.campaigns USING btree (type);

CREATE INDEX idx_care_customer ON public.customer_cares USING btree (customer_id);

CREATE INDEX idx_care_date ON public.customer_cares USING btree (planned_date);

CREATE INDEX idx_care_status ON public.customer_cares USING btree (status);

CREATE INDEX idx_care_type ON public.customer_cares USING btree (care_type);

CREATE INDEX idx_case_study_category ON public.case_studies USING btree (category);

CREATE INDEX idx_case_study_industry ON public.case_studies USING btree (industry);

CREATE INDEX idx_case_study_project ON public.case_studies USING btree (project_id);

CREATE INDEX idx_case_study_status ON public.case_studies USING btree (status);

CREATE INDEX idx_ccb_approval_change ON public.ccb_approval_records USING btree (change_id);

CREATE INDEX idx_ccb_approval_class ON public.ccb_approval_records USING btree (change_class);

CREATE INDEX idx_ccb_approval_project ON public.ccb_approval_records USING btree (project_id);


CREATE INDEX idx_change_impact_project ON public.change_impact_analyses USING btree (project_id);

CREATE INDEX idx_change_impl_change ON public.change_implementation_tasks USING btree (change_id);

CREATE INDEX idx_change_impl_project ON public.change_implementation_tasks USING btree (project_id);

CREATE INDEX idx_change_impl_status ON public.change_implementation_tasks USING btree (status);

CREATE INDEX idx_change_requests_created_at ON public.change_requests USING btree (created_at);

CREATE INDEX idx_changes_project ON public.project_changes USING btree (project_id);

CREATE INDEX idx_changes_req_customer ON public.change_requests USING btree (customer_id);

CREATE INDEX idx_changes_req_status ON public.change_requests USING btree (status);

CREATE INDEX idx_changes_status ON public.project_changes USING btree (status);

CREATE INDEX idx_comm_plans_active ON public.communication_plans USING btree (is_active);

CREATE INDEX idx_comm_plans_frequency ON public.communication_plans USING btree (frequency);

CREATE INDEX idx_comm_plans_project ON public.communication_plans USING btree (project_id);

CREATE INDEX idx_comm_records_date ON public.communication_records USING btree (event_date);

CREATE INDEX idx_comm_records_plan ON public.communication_records USING btree (comm_plan_id);

CREATE INDEX idx_comm_records_project ON public.communication_records USING btree (project_id);

CREATE INDEX idx_comp_customers_competitor ON public.competitor_customers USING btree (competitor_id);

CREATE INDEX idx_comp_customers_status ON public.competitor_customers USING btree (status);

CREATE INDEX idx_comp_reaches_customer ON public.competitor_reaches USING btree (customer_id);

CREATE INDEX idx_contact_logs_created ON public.contact_change_logs USING btree (created_at);

CREATE INDEX idx_contact_logs_customer ON public.contact_change_logs USING btree (customer_id);

CREATE INDEX idx_content_assets_type ON public.content_assets USING btree (type);

CREATE INDEX idx_content_downloads_content ON public.content_downloads USING btree (content_id);

CREATE INDEX idx_contract_changes_contract ON public.contract_changes USING btree (contract_id);

CREATE INDEX idx_contract_changes_created_at ON public.contract_changes USING btree (created_at);

CREATE INDEX idx_contract_changes_status ON public.contract_changes USING btree (status);

CREATE INDEX idx_contract_clauses_category ON public.contract_clauses USING btree (clause_category);

CREATE INDEX idx_contract_negos_contract ON public.contract_negotiations USING btree (contract_id);

CREATE INDEX idx_contract_obligations_contract ON public.contract_obligations USING btree (contract_id);

CREATE INDEX idx_contract_obligations_due ON public.contract_obligations USING btree (due_date);

CREATE INDEX idx_contract_obligations_status ON public.contract_obligations USING btree (status);

CREATE INDEX idx_contract_reviews_contract ON public.contract_reviews USING btree (contract_id);

CREATE INDEX idx_contract_reviews_created_at ON public.contract_reviews USING btree (created_at);

CREATE INDEX idx_contract_rule_reviews_created_at ON public.contract_rule_reviews USING btree (created_at);

CREATE INDEX idx_contract_seals_contract ON public.contract_seals USING btree (contract_id);

CREATE INDEX idx_contract_seals_status ON public.contract_seals USING btree (status);

CREATE INDEX idx_contract_templates_category ON public.contract_templates USING btree (category);

CREATE INDEX idx_contracts_code ON public.contracts USING btree (code);

CREATE INDEX idx_contracts_created_at ON public.contracts USING btree (created_at);

CREATE INDEX idx_contracts_created_at_tstz ON public.contracts USING btree (created_at_tstz);

CREATE INDEX idx_contracts_customer_created ON public.contracts USING btree (customer_id, created_at);

CREATE INDEX idx_contracts_customer_id ON public.contracts USING btree (customer_id);

CREATE INDEX idx_contracts_end_date_tstz ON public.contracts USING btree (end_date_tstz);

CREATE INDEX idx_contracts_opportunity_id ON public.contracts USING btree (opportunity_id);

CREATE INDEX idx_contracts_owner_id ON public.contracts USING btree (owner_id);

CREATE INDEX idx_contracts_sign_date_tstz ON public.contracts USING btree (sign_date_tstz);

CREATE INDEX idx_contracts_status ON public.contracts USING btree (status);

CREATE INDEX idx_cost_entries_budget ON public.cost_entries USING btree (budget_id);

CREATE INDEX idx_cost_entries_period ON public.cost_entries USING btree (period);

CREATE INDEX idx_cost_entries_project ON public.cost_entries USING btree (project_id);

CREATE INDEX idx_cost_entries_type ON public.cost_entries USING btree (entry_type);

CREATE INDEX idx_cost_opp_id ON public.cost_estimations USING btree (opportunity_id);

CREATE INDEX idx_cost_quot_id ON public.cost_estimations USING btree (quotation_id);

CREATE INDEX idx_cross_sell_opportunities_created_at ON public.cross_sell_opportunities USING btree (created_at);

CREATE INDEX idx_cross_sell_opportunities_customer_created ON public.cross_sell_opportunities USING btree (customer_id, created_at);

CREATE INDEX idx_cross_sell_opportunities_owner_id ON public.cross_sell_opportunities USING btree (owner_id);

CREATE INDEX idx_crosssell_customer ON public.cross_sell_opportunities USING btree (customer_id);

CREATE INDEX idx_crosssell_status ON public.cross_sell_opportunities USING btree (status);

CREATE INDEX idx_csat_customer ON public.customer_satisfaction_surveys USING btree (customer_id);

CREATE INDEX idx_csat_type ON public.customer_satisfaction_surveys USING btree (survey_type);

CREATE INDEX idx_cust_team_customer ON public.customer_team_members USING btree (customer_id);

CREATE INDEX idx_cust_team_user ON public.customer_team_members USING btree (user_id);

CREATE INDEX idx_customer_cares_created_at ON public.customer_cares USING btree (created_at);

CREATE INDEX idx_customer_cares_customer_created ON public.customer_cares USING btree (customer_id, created_at);

CREATE INDEX idx_customer_cares_owner_id ON public.customer_cares USING btree (owner_id);

CREATE INDEX idx_customer_contacts_customer_id ON public.customer_contacts USING btree (customer_id);

CREATE INDEX idx_customer_expansion_records_created_at ON public.customer_expansion_records USING btree (created_at);

CREATE INDEX idx_customer_expansion_records_customer_created ON public.customer_expansion_records USING btree (customer_id, created_at);

CREATE INDEX idx_customer_expansion_records_owner_id ON public.customer_expansion_records USING btree (owner_id);

CREATE INDEX idx_customer_follow_ups_customer_id ON public.customer_follow_ups USING btree (customer_id);

CREATE INDEX idx_customers_created_at ON public.customers USING btree (created_at);

CREATE INDEX idx_customers_created_at_tstz ON public.customers USING btree (created_at_tstz);

CREATE INDEX idx_customers_cust_number ON public.customers USING btree (cust_number);

CREATE INDEX idx_customers_owner_created ON public.customers USING btree (owner_id, created_at);

CREATE INDEX idx_customers_owner_id ON public.customers USING btree (owner_id);

CREATE INDEX idx_delegate_active ON public.approval_delegates USING btree (is_active);

CREATE INDEX idx_delegate_delegator ON public.approval_delegates USING btree (delegator_id);

CREATE INDEX idx_deliverables_project ON public.project_deliverables USING btree (project_id);

CREATE INDEX idx_deliverables_status ON public.project_deliverables USING btree (status);

CREATE INDEX idx_demos_opp ON public.demos USING btree (opportunity_id);

CREATE INDEX idx_demos_status ON public.demos USING btree (status);

CREATE INDEX idx_departments_parent_id ON public.departments USING btree (parent_id);

CREATE INDEX idx_deploy_project ON public.deployment_records USING btree (project_id);

CREATE INDEX idx_deploy_status ON public.deployment_records USING btree (status);

CREATE INDEX idx_directory_entries_dir ON public.directory_entries USING btree (directory_id);

CREATE INDEX idx_doc_template_category ON public.document_templates USING btree (doc_category);

CREATE INDEX idx_docs_category ON public.project_documents USING btree (doc_category);

CREATE INDEX idx_docs_project ON public.project_documents USING btree (project_id);

CREATE INDEX idx_dunning_contract ON public.dunning_records USING btree (contract_id);

CREATE INDEX idx_dunning_customer ON public.dunning_records USING btree (customer_id);

CREATE INDEX idx_dunning_records_created_at ON public.dunning_records USING btree (created_at);

CREATE INDEX idx_dunning_stage ON public.dunning_records USING btree (stage);

CREATE INDEX idx_edm_campaigns_status ON public.edm_campaigns USING btree (status);

CREATE INDEX idx_edm_open_logs_campaign ON public.edm_open_logs USING btree (campaign_id);

CREATE INDEX idx_event_inv_customer ON public.event_invitations USING btree (customer_id);

CREATE INDEX idx_exec_visits_customer ON public.executive_visits USING btree (customer_id);

CREATE INDEX idx_expansion_customer ON public.customer_expansion_records USING btree (customer_id);

CREATE INDEX idx_field_policies_module ON public.field_policies USING btree (module);

CREATE INDEX idx_flow_active ON public.approval_flows USING btree (is_active);

CREATE INDEX idx_flow_resource ON public.approval_flows USING btree (resource_type);

CREATE INDEX idx_gate_conditions_due ON public.gate_conditions USING btree (due_date);

CREATE INDEX idx_gate_conditions_gate ON public.gate_conditions USING btree (gate_id);

CREATE INDEX idx_gate_conditions_owner ON public.gate_conditions USING btree (owner_id);

CREATE INDEX idx_gate_conditions_project ON public.gate_conditions USING btree (project_id);

CREATE INDEX idx_gate_conditions_status ON public.gate_conditions USING btree (status);

CREATE INDEX idx_health_snapshots_created ON public.project_health_snapshots USING btree (created_at DESC);

CREATE INDEX idx_health_snapshots_project ON public.project_health_snapshots USING btree (project_id);

CREATE INDEX idx_health_snapshots_status ON public.project_health_snapshots USING btree (status);

CREATE INDEX idx_improvement_customer ON public.service_improvement_plans USING btree (customer_id);

CREATE INDEX idx_improvement_status ON public.service_improvement_plans USING btree (status);

CREATE INDEX idx_incident_reports_created_at ON public.incident_reports USING btree (created_at);

CREATE INDEX idx_incidents_project ON public.incident_reports USING btree (project_id);

CREATE INDEX idx_incidents_severity ON public.incident_reports USING btree (severity);

CREATE INDEX idx_incidents_status ON public.incident_reports USING btree (status);

CREATE INDEX idx_industry_parent ON public.industry_tree USING btree (parent_id);

CREATE INDEX idx_intels_competitor ON public.competitor_intels USING btree (competitor_id);

CREATE INDEX idx_intels_created ON public.competitor_intels USING btree (created_at);

CREATE INDEX idx_invoice_profiles_customer ON public.customer_invoice_profiles USING btree (customer_id);

CREATE INDEX idx_invoices_contract ON public.invoices USING btree (contract_id);

CREATE INDEX idx_invoices_created_at ON public.invoices USING btree (created_at);

CREATE INDEX idx_invoices_customer ON public.invoices USING btree (customer_id);

CREATE INDEX idx_invoices_customer_created ON public.invoices USING btree (customer_id, created_at);

CREATE INDEX idx_invoices_status ON public.invoices USING btree (status);

CREATE INDEX idx_issues_project ON public.project_issues USING btree (project_id);

CREATE INDEX idx_issues_status ON public.project_issues USING btree (status);

CREATE INDEX idx_kb_category ON public.knowledge_base_articles USING btree (category);

CREATE INDEX idx_kb_status ON public.knowledge_base_articles USING btree (status);

CREATE INDEX idx_landing_pages_campaign ON public.landing_pages USING btree (campaign_id);

CREATE INDEX idx_landing_submissions_page ON public.landing_submissions USING btree (page_id);

CREATE INDEX idx_lead_behaviors_created_at ON public.lead_behaviors USING btree (created_at);

CREATE INDEX idx_lead_behaviors_lead ON public.lead_behaviors USING btree (lead_id);

CREATE INDEX idx_lead_behaviors_lead_created ON public.lead_behaviors USING btree (lead_id, created_at);

CREATE INDEX idx_lead_behaviors_type ON public.lead_behaviors USING btree (type);

CREATE INDEX idx_lead_handoffs_created_at ON public.lead_handoffs USING btree (created_at);

CREATE INDEX idx_lead_handoffs_lead ON public.lead_handoffs USING btree (lead_id);

CREATE INDEX idx_lead_handoffs_lead_created ON public.lead_handoffs USING btree (lead_id, created_at);

CREATE INDEX idx_lead_handoffs_status ON public.lead_handoffs USING btree (status);

CREATE INDEX idx_lead_score_history_created_at ON public.lead_score_history USING btree (created_at);

CREATE INDEX idx_lead_score_history_lead ON public.lead_score_history USING btree (lead_id);

CREATE INDEX idx_lead_score_rules_kind ON public.lead_score_rules USING btree (kind);

CREATE INDEX idx_leads_company_name ON public.leads USING btree (company_name);

CREATE INDEX idx_leads_created_at ON public.leads USING btree (created_at);

CREATE INDEX idx_leads_created_at_tstz ON public.leads USING btree (created_at_tstz);

CREATE INDEX idx_leads_owner_id ON public.leads USING btree (owner_id);

CREATE INDEX idx_leads_phone ON public.leads USING btree (phone);

CREATE INDEX idx_leads_referrer_id ON public.leads USING btree (referrer_id);

CREATE INDEX idx_leads_source_primary ON public.leads USING btree (source_primary);

CREATE INDEX idx_leads_status ON public.leads USING btree (status);

CREATE INDEX idx_lessons_category ON public.lessons_learned USING btree (category);

CREATE INDEX idx_lessons_project ON public.lessons_learned USING btree (project_id);

CREATE INDEX idx_lessons_type ON public.lessons_learned USING btree (type);

CREATE INDEX idx_meetings_project ON public.meetings USING btree (project_id);

CREATE INDEX idx_meetings_schedule ON public.meetings USING btree (schedule_date);

CREATE INDEX idx_meetings_status ON public.meetings USING btree (status);

CREATE INDEX idx_meetings_type ON public.meetings USING btree (type);

CREATE INDEX idx_menus_parent_id ON public.menus USING btree (parent_id);

CREATE INDEX idx_menus_perm_key ON public.menus USING btree (perm_key);

CREATE INDEX idx_message_deliveries_content ON public.message_deliveries USING btree (content_id);

CREATE INDEX idx_milestones_project ON public.project_milestones USING btree (project_id);

CREATE INDEX idx_milestones_status ON public.project_milestones USING btree (status);

CREATE INDEX idx_monthly_reports_period ON public.monthly_reports USING btree (report_period);

CREATE INDEX idx_monthly_reports_project ON public.monthly_reports USING btree (project_id);

CREATE INDEX idx_monthly_reports_status ON public.monthly_reports USING btree (status);

CREATE INDEX idx_msg_del_ab ON public.message_deliveries USING btree (ab_test_id);

CREATE INDEX idx_msg_del_channel ON public.message_deliveries USING btree (channel);

CREATE INDEX idx_msg_del_lead ON public.message_deliveries USING btree (lead_id);

CREATE INDEX idx_msg_del_status ON public.message_deliveries USING btree (status);

CREATE INDEX idx_nego_opp_id ON public.negotiation_records USING btree (opportunity_id);

CREATE INDEX idx_nego_quot_id ON public.negotiation_records USING btree (quotation_id);

CREATE INDEX idx_negotiation_records_created_at ON public.negotiation_records USING btree (created_at);

CREATE INDEX idx_notif_category ON public.notifications USING btree (category);

CREATE INDEX idx_notif_created ON public.notifications USING btree (created_at);


CREATE INDEX idx_notif_read ON public.notifications USING btree (user_id, is_read);

CREATE INDEX idx_notif_rule_active ON public.notification_rules USING btree (is_active);

CREATE INDEX idx_notif_rule_event ON public.notification_rules USING btree (event_type);

CREATE INDEX idx_notif_tpl_category ON public.notification_templates USING btree (category);


CREATE INDEX idx_notif_user ON public.notifications USING btree (user_id);

CREATE INDEX idx_nurture_contents_asset ON public.nurture_contents USING btree (content_asset_id);

CREATE INDEX idx_nurture_contents_stage ON public.nurture_contents USING btree (stage);

CREATE INDEX idx_nurture_executions_created_at ON public.nurture_executions USING btree (created_at);

CREATE INDEX idx_nurture_executions_flow ON public.nurture_executions USING btree (flow_id);

CREATE INDEX idx_nurture_executions_lead ON public.nurture_executions USING btree (lead_id);

CREATE INDEX idx_nurture_executions_lead_created ON public.nurture_executions USING btree (lead_id, created_at);

CREATE INDEX idx_nurture_executions_status ON public.nurture_executions USING btree (status);

CREATE INDEX idx_nurture_flows_created_at ON public.nurture_flows USING btree (created_at);

CREATE INDEX idx_operation_logs_created_at ON public.operation_logs USING btree (created_at);

CREATE INDEX idx_oplogs_customer ON public.operation_logs USING btree (customer_id);

CREATE INDEX idx_oplogs_date ON public.operation_logs USING btree (log_date);

CREATE INDEX idx_oplogs_project ON public.operation_logs USING btree (project_id);

CREATE INDEX idx_opp_close_opp_id ON public.opportunity_close_records USING btree (opportunity_id);

CREATE INDEX idx_opp_close_type ON public.opportunity_close_records USING btree (close_type);

CREATE INDEX idx_opp_collab_opp_id ON public.opportunity_collaboration USING btree (opportunity_id);

CREATE INDEX idx_opp_collab_user_id ON public.opportunity_collaboration USING btree (user_id);

CREATE INDEX idx_opp_comp_opp_id ON public.opportunity_competitors USING btree (opportunity_id);

CREATE INDEX idx_opp_fu_created_at ON public.opportunity_follow_ups USING btree (created_at);

CREATE INDEX idx_opp_fu_opp_id ON public.opportunity_follow_ups USING btree (opportunity_id);

CREATE INDEX idx_opp_pred_period ON public.opportunity_predictions USING btree (period);

CREATE INDEX idx_opp_res_assignee ON public.opportunity_resources USING btree (assignee_id);

CREATE INDEX idx_opp_res_opp_id ON public.opportunity_resources USING btree (opportunity_id);

CREATE INDEX idx_opp_review_period ON public.opportunity_reviews USING btree (period);

CREATE INDEX idx_opp_review_status ON public.opportunity_reviews USING btree (status);

CREATE INDEX idx_opp_scores_calc_time ON public.opportunity_scores USING btree (calc_time);

CREATE INDEX idx_opp_scores_opp_id ON public.opportunity_scores USING btree (opportunity_id);

CREATE INDEX idx_opp_stage_hist_operated_at ON public.opportunity_stage_history USING btree (operated_at);

CREATE INDEX idx_opp_stage_hist_opp_id ON public.opportunity_stage_history USING btree (opportunity_id);

CREATE INDEX idx_opportunities_closed_at_tstz ON public.opportunities USING btree (closed_at_tstz);

CREATE INDEX idx_opportunities_created_at ON public.opportunities USING btree (created_at);

CREATE INDEX idx_opportunities_created_at_tstz ON public.opportunities USING btree (created_at_tstz);

CREATE INDEX idx_opportunities_customer_created ON public.opportunities USING btree (customer_id, created_at);

CREATE INDEX idx_opportunities_customer_id ON public.opportunities USING btree (customer_id);

CREATE INDEX idx_opportunities_opp_grade ON public.opportunities USING btree (opp_grade);


CREATE INDEX idx_opportunities_opp_type ON public.opportunities USING btree (opp_type);

CREATE INDEX idx_opportunities_owner_created ON public.opportunities USING btree (owner_id, created_at);

CREATE INDEX idx_opportunities_owner_id ON public.opportunities USING btree (owner_id);

CREATE INDEX idx_opportunities_stage ON public.opportunities USING btree (stage);

CREATE INDEX idx_opportunity_close_records_created_at ON public.opportunity_close_records USING btree (created_at);

CREATE INDEX idx_opportunity_predictions_created_at ON public.opportunity_predictions USING btree (created_at);

CREATE INDEX idx_opportunity_reviews_created_at ON public.opportunity_reviews USING btree (created_at);

CREATE INDEX idx_order_items_order ON public.order_items USING btree (order_id);

CREATE INDEX idx_orders_contract ON public.orders USING btree (contract_id);

CREATE INDEX idx_orders_created_at ON public.orders USING btree (created_at);

CREATE INDEX idx_orders_customer ON public.orders USING btree (customer_id);

CREATE INDEX idx_orders_customer_created ON public.orders USING btree (customer_id, created_at);

CREATE INDEX idx_orders_owner_id ON public.orders USING btree (owner_id);

CREATE INDEX idx_orders_status ON public.orders USING btree (status);

CREATE INDEX idx_outbound_tasks_owner_id ON public.outbound_tasks USING btree (owner_id);

CREATE INDEX idx_outbound_tasks_status ON public.outbound_tasks USING btree (status);

CREATE INDEX idx_partner_comm_opp ON public.partner_commissions USING btree (opportunity_id);

CREATE INDEX idx_partner_comm_partner ON public.partner_commissions USING btree (partner_id);

CREATE INDEX idx_payment_plans_contract ON public.contract_payment_plans USING btree (contract_id);

CREATE INDEX idx_payment_plans_milestone_id ON public.contract_payment_plans USING btree (milestone_id);

CREATE INDEX idx_payment_plans_order ON public.contract_payment_plans USING btree (order_id);

CREATE INDEX idx_payment_plans_status ON public.contract_payment_plans USING btree (status);

CREATE INDEX idx_payment_records_contract ON public.payment_records USING btree (contract_id);

CREATE INDEX idx_payment_records_created_at ON public.payment_records USING btree (created_at);

CREATE INDEX idx_payment_records_customer ON public.payment_records USING btree (customer_id);

CREATE INDEX idx_payment_records_customer_created ON public.payment_records USING btree (customer_id, created_at);

CREATE INDEX idx_payment_records_status ON public.payment_records USING btree (status);

CREATE INDEX idx_permissions_module ON public.permissions USING btree (module);

CREATE INDEX idx_poc_issues_poc ON public.poc_issues USING btree (poc_id);

CREATE INDEX idx_poc_issues_status ON public.poc_issues USING btree (status);

CREATE INDEX idx_poc_opp ON public.poc_projects USING btree (opportunity_id);

CREATE INDEX idx_poc_projects_created_at ON public.poc_projects USING btree (created_at);

CREATE INDEX idx_poc_projects_owner_id ON public.poc_projects USING btree (owner_id);

CREATE INDEX idx_poc_status ON public.poc_projects USING btree (status);

CREATE INDEX idx_presales_tasks_created_at ON public.presales_tasks USING btree (created_at);

CREATE INDEX idx_presales_work_hours_created_at ON public.presales_work_hours USING btree (created_at);

CREATE INDEX idx_products_category ON public.products USING btree (category);


CREATE INDEX idx_products_name ON public.products USING btree (name);

CREATE INDEX idx_products_status ON public.products USING btree (status);

CREATE INDEX idx_products_sub_category ON public.products USING btree (sub_category);


CREATE INDEX idx_proj_init_status ON public.project_initiations USING btree (status);

CREATE INDEX idx_project_issues_created_at ON public.project_issues USING btree (created_at);

CREATE INDEX idx_project_members_project ON public.project_members USING btree (project_id);

CREATE INDEX idx_project_members_user ON public.project_members USING btree (user_id);

CREATE INDEX idx_project_milestones_created_at ON public.project_milestones USING btree (created_at);

CREATE INDEX idx_project_risks_created_at ON public.project_risks USING btree (created_at);

CREATE INDEX idx_project_risks_owner_id ON public.project_risks USING btree (owner_id);

CREATE INDEX idx_project_tasks_created_at ON public.project_tasks USING btree (created_at);

CREATE INDEX idx_projects_contract ON public.projects USING btree (contract_id);
CREATE INDEX idx_projects_order ON public.projects USING btree (order_id);

CREATE UNIQUE INDEX uniq_projects_contract ON public.projects USING btree (contract_id) WHERE ((contract_id IS NOT NULL) AND ((contract_id)::text <> ''::text));

CREATE INDEX idx_projects_created_at ON public.projects USING btree (created_at);

CREATE INDEX idx_projects_current_gate ON public.projects USING btree (current_gate);

CREATE INDEX idx_projects_customer ON public.projects USING btree (customer_id);

CREATE INDEX idx_projects_customer_created ON public.projects USING btree (customer_id, created_at);

CREATE INDEX idx_projects_pm ON public.projects USING btree (project_manager);

CREATE INDEX idx_projects_status ON public.projects USING btree (status);

CREATE INDEX idx_ps_hours_opp_id ON public.presales_work_hours USING btree (opportunity_id);

CREATE INDEX idx_ps_hours_user_id ON public.presales_work_hours USING btree (user_id);

CREATE INDEX idx_ps_hours_work_date ON public.presales_work_hours USING btree (work_date);

CREATE INDEX idx_ps_research_rec_opp ON public.presales_research_records USING btree (opportunity_id);

CREATE INDEX idx_ps_research_rec_task ON public.presales_research_records USING btree (research_task_id);

CREATE INDEX idx_ps_research_tasks_opp ON public.presales_research_tasks USING btree (opportunity_id);

CREATE INDEX idx_ps_research_tasks_status ON public.presales_research_tasks USING btree (status);

CREATE INDEX idx_ps_tasks_assignee ON public.presales_tasks USING btree (assignee_id);

CREATE INDEX idx_ps_tasks_opp_id ON public.presales_tasks USING btree (opportunity_id);

CREATE INDEX idx_ps_tasks_status ON public.presales_tasks USING btree (status);


CREATE INDEX idx_qre_created ON public.quotation_read_events USING btree (created_at);

CREATE INDEX idx_qre_quotation ON public.quotation_read_events USING btree (quotation_id);

CREATE INDEX idx_qualifications_expire ON public.qualifications USING btree (expire_date);

CREATE INDEX idx_qualifications_owner_id ON public.qualifications USING btree (owner_id);

CREATE INDEX idx_quality_metrics_period ON public.quality_metrics USING btree (measure_period);

CREATE INDEX idx_quality_metrics_project ON public.quality_metrics USING btree (project_id);

CREATE INDEX idx_quality_metrics_type ON public.quality_metrics USING btree (metric_type);

CREATE INDEX idx_quot_items_category ON public.quotation_items USING btree (item_category);

CREATE INDEX idx_quot_items_quot_id ON public.quotation_items USING btree (quotation_id);

CREATE INDEX idx_quot_ver_quot_id ON public.quotation_versions USING btree (quotation_id);

CREATE INDEX idx_quotation_versions_created_at ON public.quotation_versions USING btree (created_at);

CREATE INDEX idx_quotations_created_at ON public.quotations USING btree (created_at);

CREATE INDEX idx_quotations_customer_created ON public.quotations USING btree (customer_id, created_at);

CREATE INDEX idx_quotations_customer_id ON public.quotations USING btree (customer_id);

CREATE INDEX idx_quotations_owner_id ON public.quotations USING btree (owner_id);

CREATE INDEX idx_quots_opp_id ON public.quotations USING btree (opportunity_id);


CREATE INDEX idx_quots_status ON public.quotations USING btree (status);

CREATE INDEX idx_recon_customer ON public.reconciliation_statements USING btree (customer_id);

CREATE INDEX idx_recon_status ON public.reconciliation_statements USING btree (status);

CREATE INDEX idx_referral_rewards_lead ON public.referral_rewards USING btree (lead_id);

CREATE INDEX idx_referral_rewards_referrer ON public.referral_rewards USING btree (referrer_id);

CREATE INDEX idx_renewal_contract ON public.renewal_opportunities USING btree (original_contract_id);

CREATE INDEX idx_renewal_customer ON public.renewal_opportunities USING btree (customer_id);

CREATE INDEX idx_renewal_expiry ON public.renewal_opportunities USING btree (expiry_date);

CREATE INDEX idx_renewal_opportunities_created_at ON public.renewal_opportunities USING btree (created_at);

CREATE INDEX idx_renewal_opportunities_customer_created ON public.renewal_opportunities USING btree (customer_id, created_at);

CREATE INDEX idx_renewal_opportunities_owner_id ON public.renewal_opportunities USING btree (owner_id);

CREATE INDEX idx_renewal_records_created_at ON public.renewal_records USING btree (created_at);

CREATE INDEX idx_renewal_records_renewal ON public.renewal_records USING btree (renewal_id);

CREATE INDEX idx_renewal_status ON public.renewal_opportunities USING btree (status);

CREATE INDEX idx_reqs_opp_id ON public.requirements USING btree (opportunity_id);

CREATE INDEX idx_reqs_priority ON public.requirements USING btree (priority);

CREATE INDEX idx_reqs_type ON public.requirements USING btree (req_type);

CREATE INDEX idx_resource_dir_category ON public.resource_directories USING btree (category);

CREATE INDEX idx_retention_plans_customer ON public.retention_plans USING btree (customer_id);

CREATE INDEX idx_retention_plans_owner_id ON public.retention_plans USING btree (owner_id);

CREATE INDEX idx_retention_plans_status ON public.retention_plans USING btree (status);

CREATE INDEX idx_rev_forecast_owner ON public.revenue_forecasts USING btree (owner_id);

CREATE INDEX idx_rev_forecast_period ON public.revenue_forecasts USING btree (period);

CREATE INDEX idx_risks_level ON public.project_risks USING btree (risk_level);

CREATE INDEX idx_risks_project ON public.project_risks USING btree (project_id);

CREATE INDEX idx_risks_status ON public.project_risks USING btree (status);

CREATE INDEX idx_role_permissions_perm_id ON public.role_permissions USING btree (permission_id);

CREATE INDEX idx_rule_reviews_contract ON public.contract_rule_reviews USING btree (contract_id);

CREATE INDEX idx_sales_perf_period ON public.sales_performances USING btree (period_type, period);

CREATE INDEX idx_sales_perf_target ON public.sales_performances USING btree (target_id);

CREATE INDEX idx_sales_perf_user ON public.sales_performances USING btree (user_id);

CREATE INDEX idx_sales_target_period ON public.sales_targets USING btree (period_type, period);

CREATE INDEX idx_sales_target_status ON public.sales_targets USING btree (status);

CREATE INDEX idx_sales_target_user ON public.sales_targets USING btree (user_id);

CREATE INDEX idx_satisfaction_surveys_created_at ON public.customer_satisfaction_surveys USING btree (created_at);

CREATE INDEX idx_seo_keywords_channel ON public.seo_keywords USING btree (channel);

CREATE INDEX idx_service_improvement_plans_created_at ON public.service_improvement_plans USING btree (created_at);

CREATE INDEX idx_service_improvement_plans_owner_id ON public.service_improvement_plans USING btree (owner_id);

CREATE INDEX idx_service_reports_created_at ON public.service_reports USING btree (created_at);

CREATE INDEX idx_service_reports_customer ON public.service_reports USING btree (customer_id);

CREATE INDEX idx_service_reports_type_period ON public.service_reports USING btree (report_type, period);

CREATE INDEX idx_shipping_items_order ON public.shipping_items USING btree (order_id);

CREATE INDEX idx_sign_records_res ON public.sign_records USING btree (resource_type, resource_id);

CREATE INDEX idx_sla_contract ON public.sla_configs USING btree (contract_id);

CREATE INDEX idx_social_posts_platform ON public.social_posts USING btree (platform);

CREATE INDEX idx_solutions_created_at ON public.solutions USING btree (created_at);

CREATE INDEX idx_solutions_opp ON public.solutions USING btree (opportunity_id);

CREATE INDEX idx_solutions_owner_id ON public.solutions USING btree (owner_id);

CREATE INDEX idx_solutions_status ON public.solutions USING btree (status);

CREATE INDEX idx_solutions_type ON public.solutions USING btree (solution_type);

CREATE INDEX idx_stage_gate_milestone ON public.stage_gate_checks USING btree (milestone_id);

CREATE INDEX idx_stage_gate_project ON public.stage_gate_checks USING btree (project_id);

CREATE INDEX idx_stage_gate_stage ON public.stage_gate_checks USING btree (stage_gate);

CREATE INDEX idx_stage_gates_project ON public.project_stage_gates USING btree (project_id);

CREATE INDEX idx_stage_gates_status ON public.project_stage_gates USING btree (status);

CREATE INDEX idx_step_approval ON public.approval_steps USING btree (approval_id);

CREATE INDEX idx_step_approver ON public.approval_steps USING btree (approver_id);

CREATE INDEX idx_step_status ON public.approval_steps USING btree (status);

CREATE INDEX idx_support_tickets_assignee_created ON public.support_tickets USING btree (assignee_id, created_at);

CREATE INDEX idx_support_tickets_created_at ON public.support_tickets USING btree (created_at);

CREATE INDEX idx_support_tickets_customer_created ON public.support_tickets USING btree (customer_id, created_at);

CREATE INDEX idx_support_tickets_reporter_created ON public.support_tickets USING btree (reporter_id, created_at);

CREATE INDEX idx_survey_responses_survey ON public.survey_responses USING btree (survey_id);

CREATE INDEX idx_surveys_created_at ON public.surveys USING btree (created_at);

CREATE INDEX idx_surveys_opp ON public.surveys USING btree (opportunity_id);

CREATE INDEX idx_task_dep_predecessor ON public.task_dependencies USING btree (predecessor_id);

CREATE INDEX idx_task_dep_project ON public.task_dependencies USING btree (project_id);

CREATE INDEX idx_task_dep_successor ON public.task_dependencies USING btree (successor_id);

CREATE INDEX idx_tasks_assignee ON public.project_tasks USING btree (assignee_id);

CREATE INDEX idx_tasks_milestone ON public.project_tasks USING btree (milestone_id);

CREATE INDEX idx_tasks_project ON public.project_tasks USING btree (project_id);

CREATE INDEX idx_tasks_status ON public.project_tasks USING btree (status);

CREATE INDEX idx_tech_exchanges_opp ON public.tech_exchanges USING btree (opportunity_id);

CREATE INDEX idx_tech_questions_opp ON public.tech_questions USING btree (opportunity_id);

CREATE INDEX idx_tech_questions_status ON public.tech_questions USING btree (status);

CREATE INDEX idx_test_cases_project ON public.test_cases USING btree (project_id);

CREATE INDEX idx_test_cases_status ON public.test_cases USING btree (status);

CREATE INDEX idx_tickets_assignee ON public.support_tickets USING btree (assignee_id);

CREATE INDEX idx_tickets_customer ON public.support_tickets USING btree (customer_id);

CREATE INDEX idx_tickets_priority ON public.support_tickets USING btree (priority);

CREATE INDEX idx_tickets_sla ON public.support_tickets USING btree (sla_due_at);

CREATE INDEX idx_tickets_status ON public.support_tickets USING btree (status);

CREATE INDEX idx_tickets_type ON public.support_tickets USING btree (ticket_type);

CREATE INDEX idx_todos_resource ON public.todos USING btree (resource_type, resource_id);

CREATE INDEX idx_todos_type ON public.todos USING btree (type);

CREATE INDEX idx_todos_user_id ON public.todos USING btree (user_id);

CREATE INDEX idx_training_project ON public.training_records USING btree (project_id);

CREATE INDEX idx_unsubscribes_email ON public.unsubscribes USING btree (email);

CREATE INDEX idx_upsell_customer ON public.upsell_opportunities USING btree (customer_id);

CREATE INDEX idx_upsell_opportunities_created_at ON public.upsell_opportunities USING btree (created_at);

CREATE INDEX idx_upsell_opportunities_customer_created ON public.upsell_opportunities USING btree (customer_id, created_at);

CREATE INDEX idx_upsell_opportunities_owner_id ON public.upsell_opportunities USING btree (owner_id);

CREATE INDEX idx_upsell_status ON public.upsell_opportunities USING btree (status);

CREATE INDEX idx_user_roles_role_id ON public.user_roles USING btree (role_id);

CREATE INDEX idx_users_dept_id ON public.users USING btree (dept_id);

CREATE INDEX idx_users_role_id ON public.users USING btree (role_id);

CREATE INDEX idx_visit_plan_customer ON public.visit_plans USING btree (customer_id);

CREATE INDEX idx_visit_plan_date ON public.visit_plans USING btree (planned_date);

CREATE INDEX idx_visit_plan_status ON public.visit_plans USING btree (status);

CREATE INDEX idx_visit_plans_created_at ON public.visit_plans USING btree (created_at);

CREATE INDEX idx_visit_plans_customer_created ON public.visit_plans USING btree (customer_id, created_at);

CREATE INDEX idx_visit_plans_owner_id ON public.visit_plans USING btree (owner_id);

CREATE INDEX idx_visit_records_created_at ON public.visit_records USING btree (created_at);

CREATE INDEX idx_visit_records_customer ON public.visit_records USING btree (customer_id);

CREATE INDEX idx_visit_records_customer_created ON public.visit_records USING btree (customer_id, created_at);

CREATE INDEX idx_visit_records_owner ON public.visit_records USING btree (owner_id);

CREATE INDEX idx_wallet_customer ON public.wallet_share_analyses USING btree (customer_id);

CREATE INDEX idx_wallet_share_analyses_created_at ON public.wallet_share_analyses USING btree (created_at);

CREATE INDEX idx_wbs_parent ON public.project_wbs USING btree (parent_id);

CREATE INDEX idx_wbs_project ON public.project_wbs USING btree (project_id);

CREATE INDEX idx_wbs_status ON public.project_wbs USING btree (status);

CREATE INDEX idx_weekly_reports_period ON public.weekly_reports USING btree (report_period);

CREATE INDEX idx_weekly_reports_project ON public.weekly_reports USING btree (project_id);

CREATE INDEX idx_weekly_reports_status ON public.weekly_reports USING btree (status);

CREATE INDEX idx_winback_customer ON public.winback_plans USING btree (customer_id);

CREATE INDEX idx_winback_plans_owner_id ON public.winback_plans USING btree (owner_id);

CREATE INDEX idx_winback_status ON public.winback_plans USING btree (status);

CREATE INDEX idx_work_reports_author ON public.work_reports USING btree (author_id);

CREATE INDEX idx_work_reports_customer ON public.work_reports USING btree (customer_id);

CREATE INDEX idx_work_reports_opp ON public.work_reports USING btree (opportunity_id);

CREATE INDEX idx_work_reports_project ON public.work_reports USING btree (project_id);

CREATE INDEX idx_work_reports_role ON public.work_reports USING btree (role_type);

CREATE INDEX idx_work_reports_ticket ON public.work_reports USING btree (ticket_id);

CREATE INDEX idx_work_reports_type_date ON public.work_reports USING btree (report_type, report_date);

CREATE UNIQUE INDEX uq_baselines_project_version ON public.project_baselines USING btree (project_id, version);

CREATE UNIQUE INDEX uq_stage_gates_project_gate ON public.project_stage_gates USING btree (project_id, gate_code);

ALTER TABLE ONLY public.action_items
    ADD CONSTRAINT fk_action_items_meeting_id FOREIGN KEY (meeting_id) REFERENCES public.meetings(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.action_items
    ADD CONSTRAINT fk_action_items_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.action_tasks
    ADD CONSTRAINT fk_action_tasks_assignee_id FOREIGN KEY (assignee_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.action_tasks
    ADD CONSTRAINT fk_action_tasks_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.action_tasks
    ADD CONSTRAINT fk_action_tasks_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.activities
    ADD CONSTRAINT fk_activities_user FOREIGN KEY (user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.ai_tasks
    ADD CONSTRAINT fk_ai_tasks_provider_id FOREIGN KEY (provider_id) REFERENCES public.ai_providers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.approval_delegates
    ADD CONSTRAINT fk_approval_delegates_delegate_to_id FOREIGN KEY (delegate_to_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.approval_delegates
    ADD CONSTRAINT fk_approval_delegates_delegator_id FOREIGN KEY (delegator_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.approval_steps
    ADD CONSTRAINT fk_approval_steps_approval_id FOREIGN KEY (approval_id) REFERENCES public.approvals(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.approval_steps
    ADD CONSTRAINT fk_approval_steps_approver_id FOREIGN KEY (approver_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.approvals
    ADD CONSTRAINT fk_approvals_applicant_id FOREIGN KEY (applicant_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.approvals
    ADD CONSTRAINT fk_approvals_approver_id FOREIGN KEY (approver_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.approvals
    ADD CONSTRAINT fk_approvals_flow_id FOREIGN KEY (flow_id) REFERENCES public.approval_flows(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.accounts_receivable
    ADD CONSTRAINT fk_ar_contract FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.accounts_receivable
    ADD CONSTRAINT fk_ar_customer FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.accounts_receivable
    ADD CONSTRAINT fk_ar_invoice FOREIGN KEY (invoice_id) REFERENCES public.invoices(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT fk_audit_logs_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.automation_rule_logs
    ADD CONSTRAINT fk_automation_rule_logs_rule_id FOREIGN KEY (rule_id) REFERENCES public.automation_rules(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bad_debt_provisions
    ADD CONSTRAINT fk_bad_debt_provisions_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bad_debts
    ADD CONSTRAINT fk_bad_debts_applicant_id FOREIGN KEY (applicant_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bad_debts
    ADD CONSTRAINT fk_bad_debts_approver_id FOREIGN KEY (approver_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bad_debts
    ADD CONSTRAINT fk_bad_debts_ar_id FOREIGN KEY (ar_id) REFERENCES public.accounts_receivable(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bad_debts
    ADD CONSTRAINT fk_bad_debts_contract_id FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bad_debts
    ADD CONSTRAINT fk_bad_debts_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bant_assessments
    ADD CONSTRAINT fk_bant_assessments_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_baselines
    ADD CONSTRAINT fk_baselines_approved_by FOREIGN KEY (approved_by) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_baselines
    ADD CONSTRAINT fk_baselines_project FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_competitors
    ADD CONSTRAINT fk_bid_competitors_bid_project_id FOREIGN KEY (bid_project_id) REFERENCES public.bid_projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_documents
    ADD CONSTRAINT fk_bid_documents_bid_project_id FOREIGN KEY (bid_project_id) REFERENCES public.bid_projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_documents
    ADD CONSTRAINT fk_bid_documents_reviewer_id FOREIGN KEY (reviewer_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_guarantees
    ADD CONSTRAINT fk_bid_guarantees_bid_project_id FOREIGN KEY (bid_project_id) REFERENCES public.bid_projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_opening_records
    ADD CONSTRAINT fk_bid_opening_records_bid_project_id FOREIGN KEY (bid_project_id) REFERENCES public.bid_projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_projects
    ADD CONSTRAINT fk_bid_projects_contract_id FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_projects
    ADD CONSTRAINT fk_bid_projects_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_projects
    ADD CONSTRAINT fk_bid_projects_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_projects
    ADD CONSTRAINT fk_bid_projects_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_questions
    ADD CONSTRAINT fk_bid_questions_bid_project_id FOREIGN KEY (bid_project_id) REFERENCES public.bid_projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_response_items
    ADD CONSTRAINT fk_bid_response_items_bid_project_id FOREIGN KEY (bid_project_id) REFERENCES public.bid_projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_reviews
    ADD CONSTRAINT fk_bid_reviews_bid_project_id FOREIGN KEY (bid_project_id) REFERENCES public.bid_projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_reviews
    ADD CONSTRAINT fk_bid_reviews_reviewer_id FOREIGN KEY (reviewer_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_tasks
    ADD CONSTRAINT fk_bid_tasks_assignee_id FOREIGN KEY (assignee_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bid_tasks
    ADD CONSTRAINT fk_bid_tasks_bid_project_id FOREIGN KEY (bid_project_id) REFERENCES public.bid_projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bugs
    ADD CONSTRAINT fk_bugs_assignee_id FOREIGN KEY (assignee_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bugs
    ADD CONSTRAINT fk_bugs_fixer_id FOREIGN KEY (fixer_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bugs
    ADD CONSTRAINT fk_bugs_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bugs
    ADD CONSTRAINT fk_bugs_reporter_id FOREIGN KEY (reporter_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.bugs
    ADD CONSTRAINT fk_bugs_test_case_id FOREIGN KEY (test_case_id) REFERENCES public.test_cases(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.call_records
    ADD CONSTRAINT fk_call_records_caller_id FOREIGN KEY (caller_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.call_records
    ADD CONSTRAINT fk_call_records_lead_id FOREIGN KEY (lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.call_records
    ADD CONSTRAINT fk_call_records_script_id FOREIGN KEY (script_id) REFERENCES public.outbound_scripts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.campaign_registrations
    ADD CONSTRAINT fk_campaign_registrations_campaign_id FOREIGN KEY (campaign_id) REFERENCES public.campaigns(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.campaign_registrations
    ADD CONSTRAINT fk_campaign_registrations_imported_lead_id FOREIGN KEY (imported_lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.campaigns
    ADD CONSTRAINT fk_campaigns_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.case_studies
    ADD CONSTRAINT fk_case_studies_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.ccb_approval_records
    ADD CONSTRAINT fk_ccb_approval_records_change_id FOREIGN KEY (change_id) REFERENCES public.change_requests(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.ccb_approval_records
    ADD CONSTRAINT fk_ccb_approval_records_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.change_impact_analyses
    ADD CONSTRAINT fk_change_impact_analyses_change_id FOREIGN KEY (change_id) REFERENCES public.change_requests(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.change_impact_analyses
    ADD CONSTRAINT fk_change_impact_analyses_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.change_implementation_tasks
    ADD CONSTRAINT fk_change_implementation_tasks_assignee_id FOREIGN KEY (assignee_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.change_implementation_tasks
    ADD CONSTRAINT fk_change_implementation_tasks_change_id FOREIGN KEY (change_id) REFERENCES public.change_requests(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.change_implementation_tasks
    ADD CONSTRAINT fk_change_implementation_tasks_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.change_requests
    ADD CONSTRAINT fk_change_requests_applicant_id FOREIGN KEY (applicant_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.change_requests
    ADD CONSTRAINT fk_change_requests_approver_id FOREIGN KEY (approver_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.change_requests
    ADD CONSTRAINT fk_change_requests_contract_id FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.change_requests
    ADD CONSTRAINT fk_change_requests_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.change_requests
    ADD CONSTRAINT fk_change_requests_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.change_requests
    ADD CONSTRAINT fk_change_requests_ticket_id FOREIGN KEY (ticket_id) REFERENCES public.support_tickets(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.communication_plans
    ADD CONSTRAINT fk_communication_plans_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.communication_records
    ADD CONSTRAINT fk_communication_records_comm_plan_id FOREIGN KEY (comm_plan_id) REFERENCES public.communication_plans(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.communication_records
    ADD CONSTRAINT fk_communication_records_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.competitor_customers
    ADD CONSTRAINT fk_competitor_customers_competitor_id FOREIGN KEY (competitor_id) REFERENCES public.competitors(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.competitor_customers
    ADD CONSTRAINT fk_competitor_customers_converted_lead_id FOREIGN KEY (converted_lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.competitor_intels
    ADD CONSTRAINT fk_competitor_intels_competitor_id FOREIGN KEY (competitor_id) REFERENCES public.competitors(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.competitor_intels
    ADD CONSTRAINT fk_competitor_intels_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.competitor_reaches
    ADD CONSTRAINT fk_competitor_reaches_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contact_change_logs
    ADD CONSTRAINT fk_contact_change_logs_contact_id FOREIGN KEY (contact_id) REFERENCES public.customer_contacts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contact_change_logs
    ADD CONSTRAINT fk_contact_change_logs_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contact_change_logs
    ADD CONSTRAINT fk_contact_change_logs_operator_id FOREIGN KEY (operator_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.content_downloads
    ADD CONSTRAINT fk_content_downloads_content_id FOREIGN KEY (content_id) REFERENCES public.content_assets(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.content_downloads
    ADD CONSTRAINT fk_content_downloads_converted_lead_id FOREIGN KEY (converted_lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_changes
    ADD CONSTRAINT fk_contract_changes_applicant FOREIGN KEY (applicant_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_changes
    ADD CONSTRAINT fk_contract_changes_approver FOREIGN KEY (approver_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_changes
    ADD CONSTRAINT fk_contract_changes_contract FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_negotiations
    ADD CONSTRAINT fk_contract_negotiations_contract FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_obligations
    ADD CONSTRAINT fk_contract_obligations_contract FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_obligations
    ADD CONSTRAINT fk_contract_obligations_responsible FOREIGN KEY (responsible_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_reviews
    ADD CONSTRAINT fk_contract_reviews_contract FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_reviews
    ADD CONSTRAINT fk_contract_reviews_reviewer FOREIGN KEY (reviewer_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_seals
    ADD CONSTRAINT fk_contract_seals_applicant FOREIGN KEY (applicant_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_seals
    ADD CONSTRAINT fk_contract_seals_contract FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_templates
    ADD CONSTRAINT fk_contract_templates_creator FOREIGN KEY (creator_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contracts
    ADD CONSTRAINT fk_contracts_customer FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contracts
    ADD CONSTRAINT fk_contracts_opportunity FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contracts
    ADD CONSTRAINT fk_contracts_owner FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contracts
    ADD CONSTRAINT fk_contracts_renewal_from FOREIGN KEY (renewal_from_contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.cost_entries
    ADD CONSTRAINT fk_cost_entries_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.cost_entries
    ADD CONSTRAINT fk_cost_entries_wbs_item_id FOREIGN KEY (wbs_item_id) REFERENCES public.project_wbs(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.cost_estimations
    ADD CONSTRAINT fk_cost_estimations_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.cost_estimations
    ADD CONSTRAINT fk_cost_estimations_quotation_id FOREIGN KEY (quotation_id) REFERENCES public.quotations(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.cross_sell_opportunities
    ADD CONSTRAINT fk_cross_sell_opportunities_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.cross_sell_opportunities
    ADD CONSTRAINT fk_cross_sell_opportunities_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customer_cares
    ADD CONSTRAINT fk_customer_cares_contact_id FOREIGN KEY (contact_id) REFERENCES public.customer_contacts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customer_cares
    ADD CONSTRAINT fk_customer_cares_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customer_cares
    ADD CONSTRAINT fk_customer_cares_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customer_contacts
    ADD CONSTRAINT fk_customer_contacts_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customer_expansion_records
    ADD CONSTRAINT fk_customer_expansion_records_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customer_expansion_records
    ADD CONSTRAINT fk_customer_expansion_records_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customer_follow_ups
    ADD CONSTRAINT fk_customer_follow_ups_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customer_invoice_profiles
    ADD CONSTRAINT fk_customer_invoice_profiles_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customer_satisfaction_surveys
    ADD CONSTRAINT fk_customer_satisfaction_surveys_contract_id FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customer_satisfaction_surveys
    ADD CONSTRAINT fk_customer_satisfaction_surveys_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customer_satisfaction_surveys
    ADD CONSTRAINT fk_customer_satisfaction_surveys_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customer_team_members
    ADD CONSTRAINT fk_customer_team_members_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customer_team_members
    ADD CONSTRAINT fk_customer_team_members_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customers
    ADD CONSTRAINT fk_customers_merged_into FOREIGN KEY (merged_into_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.customers
    ADD CONSTRAINT fk_customers_owner FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.demos
    ADD CONSTRAINT fk_demos_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.departments
    ADD CONSTRAINT fk_departments_manager_id FOREIGN KEY (manager_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.departments
    ADD CONSTRAINT fk_departments_parent_id FOREIGN KEY (parent_id) REFERENCES public.departments(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.deployment_records
    ADD CONSTRAINT fk_deployment_records_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.directory_entries
    ADD CONSTRAINT fk_directory_entries_converted_lead_id FOREIGN KEY (converted_lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.dunning_records
    ADD CONSTRAINT fk_dunning_records_ar_id FOREIGN KEY (ar_id) REFERENCES public.accounts_receivable(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.dunning_records
    ADD CONSTRAINT fk_dunning_records_contract_id FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.dunning_records
    ADD CONSTRAINT fk_dunning_records_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.dunning_records
    ADD CONSTRAINT fk_dunning_records_operator_id FOREIGN KEY (operator_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.dunning_records
    ADD CONSTRAINT fk_dunning_records_payment_plan_id FOREIGN KEY (payment_plan_id) REFERENCES public.contract_payment_plans(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.edm_open_logs
    ADD CONSTRAINT fk_edm_open_logs_campaign_id FOREIGN KEY (campaign_id) REFERENCES public.edm_campaigns(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.edm_open_logs
    ADD CONSTRAINT fk_edm_open_logs_lead_id FOREIGN KEY (lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.event_invitations
    ADD CONSTRAINT fk_event_invitations_contact_id FOREIGN KEY (contact_id) REFERENCES public.customer_contacts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.event_invitations
    ADD CONSTRAINT fk_event_invitations_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.executive_visits
    ADD CONSTRAINT fk_executive_visits_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.field_policies
    ADD CONSTRAINT fk_field_policies_role_id FOREIGN KEY (role_id) REFERENCES public.roles(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.gate_conditions
    ADD CONSTRAINT fk_gate_conditions_gate FOREIGN KEY (gate_id) REFERENCES public.project_stage_gates(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.gate_conditions
    ADD CONSTRAINT fk_gate_conditions_owner FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.gate_conditions
    ADD CONSTRAINT fk_gate_conditions_project FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_health_snapshots
    ADD CONSTRAINT fk_health_snapshots_override_by FOREIGN KEY (override_by) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_health_snapshots
    ADD CONSTRAINT fk_health_snapshots_project FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.incident_reports
    ADD CONSTRAINT fk_incident_reports_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.incident_reports
    ADD CONSTRAINT fk_incident_reports_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.incident_reports
    ADD CONSTRAINT fk_incident_reports_ticket_id FOREIGN KEY (ticket_id) REFERENCES public.support_tickets(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.industry_tree
    ADD CONSTRAINT fk_industry_tree_parent_id FOREIGN KEY (parent_id) REFERENCES public.industry_tree(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.invoices
    ADD CONSTRAINT fk_invoices_applicant FOREIGN KEY (applicant_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.invoices
    ADD CONSTRAINT fk_invoices_approver FOREIGN KEY (approver_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.invoices
    ADD CONSTRAINT fk_invoices_contract FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.invoices
    ADD CONSTRAINT fk_invoices_customer FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.invoices
    ADD CONSTRAINT fk_invoices_order FOREIGN KEY (order_id) REFERENCES public.orders(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.invoices
    ADD CONSTRAINT fk_invoices_payment_plan FOREIGN KEY (payment_plan_id) REFERENCES public.contract_payment_plans(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.landing_pages
    ADD CONSTRAINT fk_landing_pages_campaign_id FOREIGN KEY (campaign_id) REFERENCES public.campaigns(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.landing_submissions
    ADD CONSTRAINT fk_landing_submissions_converted_lead_id FOREIGN KEY (converted_lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.landing_submissions
    ADD CONSTRAINT fk_landing_submissions_page_id FOREIGN KEY (page_id) REFERENCES public.landing_pages(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.lead_behaviors
    ADD CONSTRAINT fk_lead_behaviors_lead_id FOREIGN KEY (lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.lead_handoffs
    ADD CONSTRAINT fk_lead_handoffs_from_user_id FOREIGN KEY (from_user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.lead_handoffs
    ADD CONSTRAINT fk_lead_handoffs_lead_id FOREIGN KEY (lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.lead_handoffs
    ADD CONSTRAINT fk_lead_handoffs_to_user_id FOREIGN KEY (to_user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.lead_score_history
    ADD CONSTRAINT fk_lead_score_history_lead_id FOREIGN KEY (lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.leads
    ADD CONSTRAINT fk_leads_converted_cust FOREIGN KEY (converted_cust_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.leads
    ADD CONSTRAINT fk_leads_converted_opp FOREIGN KEY (converted_opp_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.leads
    ADD CONSTRAINT fk_leads_owner FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.lessons_learned
    ADD CONSTRAINT fk_lessons_learned_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.meetings
    ADD CONSTRAINT fk_meetings_host_id FOREIGN KEY (host_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.meetings
    ADD CONSTRAINT fk_meetings_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.menus
    ADD CONSTRAINT fk_menus_parent_id FOREIGN KEY (parent_id) REFERENCES public.menus(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.message_deliveries
    ADD CONSTRAINT fk_message_deliveries_ab_test_id FOREIGN KEY (ab_test_id) REFERENCES public.ab_tests(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.message_deliveries
    ADD CONSTRAINT fk_message_deliveries_lead_id FOREIGN KEY (lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.monthly_reports
    ADD CONSTRAINT fk_monthly_reports_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.negotiation_records
    ADD CONSTRAINT fk_negotiation_records_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.negotiation_records
    ADD CONSTRAINT fk_negotiation_records_quotation_id FOREIGN KEY (quotation_id) REFERENCES public.quotations(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.notification_preferences
    ADD CONSTRAINT fk_notification_preferences_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.notification_rules
    ADD CONSTRAINT fk_notification_rules_template_id FOREIGN KEY (template_id) REFERENCES public.notification_templates(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT fk_notifications_template_id FOREIGN KEY (template_id) REFERENCES public.notification_templates(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT fk_notifications_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.nurture_contents
    ADD CONSTRAINT fk_nurture_contents_content_asset_id FOREIGN KEY (content_asset_id) REFERENCES public.content_assets(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.nurture_executions
    ADD CONSTRAINT fk_nurture_executions_flow_id FOREIGN KEY (flow_id) REFERENCES public.nurture_flows(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.nurture_executions
    ADD CONSTRAINT fk_nurture_executions_lead_id FOREIGN KEY (lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.operation_logs
    ADD CONSTRAINT fk_operation_logs_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.operation_logs
    ADD CONSTRAINT fk_operation_logs_operator_id FOREIGN KEY (operator_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.operation_logs
    ADD CONSTRAINT fk_operation_logs_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunities
    ADD CONSTRAINT fk_opportunities_customer FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunities
    ADD CONSTRAINT fk_opportunities_owner FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunities
    ADD CONSTRAINT fk_opportunities_partner FOREIGN KEY (partner_id) REFERENCES public.partners(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunities
    ADD CONSTRAINT fk_opportunities_source_lead FOREIGN KEY (source_lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunities
    ADD CONSTRAINT fk_opportunities_won_competitor FOREIGN KEY (won_competitor_id) REFERENCES public.competitors(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunity_close_records
    ADD CONSTRAINT fk_opportunity_close_records_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunity_collaboration
    ADD CONSTRAINT fk_opportunity_collaboration_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunity_collaboration
    ADD CONSTRAINT fk_opportunity_collaboration_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunity_competitors
    ADD CONSTRAINT fk_opportunity_competitors_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunity_follow_ups
    ADD CONSTRAINT fk_opportunity_follow_ups_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunity_predictions
    ADD CONSTRAINT fk_opportunity_predictions_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunity_resources
    ADD CONSTRAINT fk_opportunity_resources_assignee_id FOREIGN KEY (assignee_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunity_resources
    ADD CONSTRAINT fk_opportunity_resources_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunity_reviews
    ADD CONSTRAINT fk_opportunity_reviews_organizer_id FOREIGN KEY (organizer_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunity_scores
    ADD CONSTRAINT fk_opportunity_scores_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunity_stage_history
    ADD CONSTRAINT fk_opportunity_stage_history_operator_id FOREIGN KEY (operator_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.opportunity_stage_history
    ADD CONSTRAINT fk_opportunity_stage_history_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.order_items
    ADD CONSTRAINT fk_order_items_order FOREIGN KEY (order_id) REFERENCES public.orders(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.orders
    ADD CONSTRAINT fk_orders_contract FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.orders
    ADD CONSTRAINT fk_orders_customer FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.orders
    ADD CONSTRAINT fk_orders_owner FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.outbound_tasks
    ADD CONSTRAINT fk_outbound_tasks_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.outbound_tasks
    ADD CONSTRAINT fk_outbound_tasks_script_id FOREIGN KEY (script_id) REFERENCES public.outbound_scripts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.partner_commissions
    ADD CONSTRAINT fk_partner_commissions_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.partner_commissions
    ADD CONSTRAINT fk_partner_commissions_partner_id FOREIGN KEY (partner_id) REFERENCES public.partners(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_payment_plans
    ADD CONSTRAINT fk_payment_plans_contract FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_payment_plans
    ADD CONSTRAINT fk_payment_plans_invoice FOREIGN KEY (invoice_id) REFERENCES public.invoices(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_payment_plans
    ADD CONSTRAINT fk_payment_plans_order FOREIGN KEY (order_id) REFERENCES public.orders(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.payment_records
    ADD CONSTRAINT fk_payment_records_confirmer FOREIGN KEY (confirmer_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.payment_records
    ADD CONSTRAINT fk_payment_records_contract FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.payment_records
    ADD CONSTRAINT fk_payment_records_customer FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.payment_records
    ADD CONSTRAINT fk_payment_records_invoice FOREIGN KEY (invoice_id) REFERENCES public.invoices(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.payment_records
    ADD CONSTRAINT fk_payment_records_payment_plan FOREIGN KEY (payment_plan_id) REFERENCES public.contract_payment_plans(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.poc_issues
    ADD CONSTRAINT fk_poc_issues_assignee_id FOREIGN KEY (assignee_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.poc_issues
    ADD CONSTRAINT fk_poc_issues_poc_id FOREIGN KEY (poc_id) REFERENCES public.poc_projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.poc_projects
    ADD CONSTRAINT fk_poc_projects_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.poc_projects
    ADD CONSTRAINT fk_poc_projects_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.presales_research_records
    ADD CONSTRAINT fk_presales_research_records_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.presales_research_tasks
    ADD CONSTRAINT fk_presales_research_tasks_assignee_id FOREIGN KEY (assignee_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.presales_research_tasks
    ADD CONSTRAINT fk_presales_research_tasks_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.presales_research_tasks
    ADD CONSTRAINT fk_presales_research_tasks_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.presales_tasks
    ADD CONSTRAINT fk_presales_tasks_assignee_id FOREIGN KEY (assignee_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.presales_tasks
    ADD CONSTRAINT fk_presales_tasks_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.presales_work_hours
    ADD CONSTRAINT fk_presales_work_hours_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.presales_work_hours
    ADD CONSTRAINT fk_presales_work_hours_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_acceptances
    ADD CONSTRAINT fk_project_acceptances_milestone_id FOREIGN KEY (milestone_id) REFERENCES public.project_milestones(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_acceptances
    ADD CONSTRAINT fk_project_acceptances_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_changes
    ADD CONSTRAINT fk_project_changes_applicant_id FOREIGN KEY (applicant_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_changes
    ADD CONSTRAINT fk_project_changes_approver_id FOREIGN KEY (approver_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_changes
    ADD CONSTRAINT fk_project_changes_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_deliverables
    ADD CONSTRAINT fk_project_deliverables_milestone_id FOREIGN KEY (milestone_id) REFERENCES public.project_milestones(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_deliverables
    ADD CONSTRAINT fk_project_deliverables_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_documents
    ADD CONSTRAINT fk_project_documents_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_initiations
    ADD CONSTRAINT fk_project_initiations_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_issues
    ADD CONSTRAINT fk_project_issues_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT fk_project_members_project FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT fk_project_members_user FOREIGN KEY (user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_milestones
    ADD CONSTRAINT fk_project_milestones_project FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_risks
    ADD CONSTRAINT fk_project_risks_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_risks
    ADD CONSTRAINT fk_project_risks_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_tasks
    ADD CONSTRAINT fk_project_tasks_assignee FOREIGN KEY (assignee_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_tasks
    ADD CONSTRAINT fk_project_tasks_milestone FOREIGN KEY (milestone_id) REFERENCES public.project_milestones(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_tasks
    ADD CONSTRAINT fk_project_tasks_project FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_tasks
    ADD CONSTRAINT fk_project_tasks_reporter FOREIGN KEY (reporter_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_wbs
    ADD CONSTRAINT fk_project_wbs_parent_id FOREIGN KEY (parent_id) REFERENCES public.project_wbs(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_wbs
    ADD CONSTRAINT fk_project_wbs_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT fk_projects_contract FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT fk_projects_customer FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT fk_projects_opportunity FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.qualifications
    ADD CONSTRAINT fk_qualifications_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.quality_metrics
    ADD CONSTRAINT fk_quality_metrics_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.quotation_items
    ADD CONSTRAINT fk_quotation_items_quotation_id FOREIGN KEY (quotation_id) REFERENCES public.quotations(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.quotation_read_events
    ADD CONSTRAINT fk_quotation_read_events_quotation_id FOREIGN KEY (quotation_id) REFERENCES public.quotations(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.quotation_roi_calcs
    ADD CONSTRAINT fk_quotation_roi_calcs_quotation_id FOREIGN KEY (quotation_id) REFERENCES public.quotations(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.quotation_versions
    ADD CONSTRAINT fk_quotation_versions_quotation_id FOREIGN KEY (quotation_id) REFERENCES public.quotations(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.quotations
    ADD CONSTRAINT fk_quotations_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.quotations
    ADD CONSTRAINT fk_quotations_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.quotations
    ADD CONSTRAINT fk_quotations_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.reconciliation_statements
    ADD CONSTRAINT fk_reconciliation_statements_contract_id FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.reconciliation_statements
    ADD CONSTRAINT fk_reconciliation_statements_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.referral_rewards
    ADD CONSTRAINT fk_referral_rewards_lead_id FOREIGN KEY (lead_id) REFERENCES public.leads(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.renewal_opportunities
    ADD CONSTRAINT fk_renewal_opportunities_contract_id FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.renewal_opportunities
    ADD CONSTRAINT fk_renewal_opportunities_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.renewal_opportunities
    ADD CONSTRAINT fk_renewal_opportunities_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.renewal_records
    ADD CONSTRAINT fk_renewal_records_operator_id FOREIGN KEY (operator_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.renewal_records
    ADD CONSTRAINT fk_renewal_records_renewal_id FOREIGN KEY (renewal_id) REFERENCES public.renewal_opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.requirements
    ADD CONSTRAINT fk_requirements_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.retention_plans
    ADD CONSTRAINT fk_retention_plans_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.retention_plans
    ADD CONSTRAINT fk_retention_plans_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.revenue_forecasts
    ADD CONSTRAINT fk_revenue_forecasts_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.role_data_domains
    ADD CONSTRAINT fk_role_data_domains_role_id FOREIGN KEY (role_id) REFERENCES public.roles(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.role_permissions
    ADD CONSTRAINT fk_role_permissions_permission_id FOREIGN KEY (permission_id) REFERENCES public.permissions(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.role_permissions
    ADD CONSTRAINT fk_role_permissions_role_id FOREIGN KEY (role_id) REFERENCES public.roles(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_rule_reviews
    ADD CONSTRAINT fk_rule_reviews_contract FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.contract_rule_reviews
    ADD CONSTRAINT fk_rule_reviews_reviewer FOREIGN KEY (reviewer_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.sales_performances
    ADD CONSTRAINT fk_sales_performances_target_id FOREIGN KEY (target_id) REFERENCES public.sales_targets(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.sales_performances
    ADD CONSTRAINT fk_sales_performances_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.sales_targets
    ADD CONSTRAINT fk_sales_targets_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.service_improvement_plans
    ADD CONSTRAINT fk_service_improvement_plans_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.service_improvement_plans
    ADD CONSTRAINT fk_service_improvement_plans_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.service_improvement_plans
    ADD CONSTRAINT fk_service_improvement_plans_report_id FOREIGN KEY (report_id) REFERENCES public.service_reports(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.service_reports
    ADD CONSTRAINT fk_service_reports_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.shipping_items
    ADD CONSTRAINT fk_shipping_items_order_id FOREIGN KEY (order_id) REFERENCES public.orders(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.sla_configs
    ADD CONSTRAINT fk_sla_configs_contract_id FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.sla_configs
    ADD CONSTRAINT fk_sla_configs_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.solutions
    ADD CONSTRAINT fk_solutions_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.solutions
    ADD CONSTRAINT fk_solutions_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.stage_gate_checks
    ADD CONSTRAINT fk_stage_gate_checks_milestone_id FOREIGN KEY (milestone_id) REFERENCES public.project_milestones(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.stage_gate_checks
    ADD CONSTRAINT fk_stage_gate_checks_pm_approver_id FOREIGN KEY (pm_approver_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.stage_gate_checks
    ADD CONSTRAINT fk_stage_gate_checks_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.stage_gate_checks
    ADD CONSTRAINT fk_stage_gate_checks_qa_reviewer_id FOREIGN KEY (qa_reviewer_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_stage_gates
    ADD CONSTRAINT fk_stage_gates_decider FOREIGN KEY (decider_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_stage_gates
    ADD CONSTRAINT fk_stage_gates_owner FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.project_stage_gates
    ADD CONSTRAINT fk_stage_gates_project FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.support_tickets
    ADD CONSTRAINT fk_support_tickets_assignee_id FOREIGN KEY (assignee_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.support_tickets
    ADD CONSTRAINT fk_support_tickets_contract_id FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.support_tickets
    ADD CONSTRAINT fk_support_tickets_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.support_tickets
    ADD CONSTRAINT fk_support_tickets_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.support_tickets
    ADD CONSTRAINT fk_support_tickets_reporter_id FOREIGN KEY (reporter_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.survey_responses
    ADD CONSTRAINT fk_survey_responses_survey_id FOREIGN KEY (survey_id) REFERENCES public.surveys(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.surveys
    ADD CONSTRAINT fk_surveys_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.surveys
    ADD CONSTRAINT fk_surveys_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.task_dependencies
    ADD CONSTRAINT fk_task_dependencies_predecessor_id FOREIGN KEY (predecessor_id) REFERENCES public.project_tasks(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.task_dependencies
    ADD CONSTRAINT fk_task_dependencies_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.task_dependencies
    ADD CONSTRAINT fk_task_dependencies_successor_id FOREIGN KEY (successor_id) REFERENCES public.project_tasks(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.tech_exchanges
    ADD CONSTRAINT fk_tech_exchanges_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.tech_questions
    ADD CONSTRAINT fk_tech_questions_assignee_id FOREIGN KEY (assignee_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.tech_questions
    ADD CONSTRAINT fk_tech_questions_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.test_cases
    ADD CONSTRAINT fk_test_cases_bug_id FOREIGN KEY (bug_id) REFERENCES public.bugs(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.test_cases
    ADD CONSTRAINT fk_test_cases_executor_id FOREIGN KEY (executor_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.test_cases
    ADD CONSTRAINT fk_test_cases_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.test_cases
    ADD CONSTRAINT fk_test_cases_requirement_id FOREIGN KEY (requirement_id) REFERENCES public.requirements(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.todos
    ADD CONSTRAINT fk_todos_user FOREIGN KEY (user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.training_records
    ADD CONSTRAINT fk_training_records_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.training_records
    ADD CONSTRAINT fk_training_records_trainer_id FOREIGN KEY (trainer_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.upsell_opportunities
    ADD CONSTRAINT fk_upsell_opportunities_contract_id FOREIGN KEY (contract_id) REFERENCES public.contracts(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.upsell_opportunities
    ADD CONSTRAINT fk_upsell_opportunities_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.upsell_opportunities
    ADD CONSTRAINT fk_upsell_opportunities_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.upsell_opportunities
    ADD CONSTRAINT fk_upsell_opportunities_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT fk_user_roles_user_id FOREIGN KEY (user_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.users
    ADD CONSTRAINT fk_users_dept_id FOREIGN KEY (dept_id) REFERENCES public.departments(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.users
    ADD CONSTRAINT fk_users_role_id FOREIGN KEY (role_id) REFERENCES public.roles(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.visit_plans
    ADD CONSTRAINT fk_visit_plans_approver_id FOREIGN KEY (approver_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.visit_plans
    ADD CONSTRAINT fk_visit_plans_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.visit_plans
    ADD CONSTRAINT fk_visit_plans_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.visit_plans
    ADD CONSTRAINT fk_visit_plans_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.visit_records
    ADD CONSTRAINT fk_visit_records_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.visit_records
    ADD CONSTRAINT fk_visit_records_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.visit_records
    ADD CONSTRAINT fk_visit_records_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.wallet_share_analyses
    ADD CONSTRAINT fk_wallet_share_analyses_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.weekly_reports
    ADD CONSTRAINT fk_weekly_reports_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.winback_plans
    ADD CONSTRAINT fk_winback_plans_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.winback_plans
    ADD CONSTRAINT fk_winback_plans_owner_id FOREIGN KEY (owner_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.work_reports
    ADD CONSTRAINT fk_work_reports_author_id FOREIGN KEY (author_id) REFERENCES public.users(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.work_reports
    ADD CONSTRAINT fk_work_reports_customer_id FOREIGN KEY (customer_id) REFERENCES public.customers(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.work_reports
    ADD CONSTRAINT fk_work_reports_opportunity_id FOREIGN KEY (opportunity_id) REFERENCES public.opportunities(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.work_reports
    ADD CONSTRAINT fk_work_reports_project_id FOREIGN KEY (project_id) REFERENCES public.projects(id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE ONLY public.work_reports
    ADD CONSTRAINT fk_work_reports_ticket_id FOREIGN KEY (ticket_id) REFERENCES public.support_tickets(id) DEFERRABLE INITIALLY DEFERRED;

COMMIT;
