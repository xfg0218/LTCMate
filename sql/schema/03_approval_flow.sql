-- ============================================================
-- 审批工作流引擎（03_approval_flow）
-- approval_flows / approval_steps / approval_delegates
-- 表数量: 3
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- 审批工作流引擎（2026-08-03 新增）
-- ============================================================

CREATE TABLE IF NOT EXISTS approval_flows (
    id           VARCHAR(64) PRIMARY KEY,
    name         VARCHAR(128) NOT NULL,
    code         VARCHAR(64) UNIQUE,
    resource_type VARCHAR(32),
    description  TEXT,
    nodes        JSONB DEFAULT '[]',
    is_active    BOOLEAN DEFAULT TRUE,
    priority     INTEGER DEFAULT 100,
    condition    VARCHAR(512),
    created_by   VARCHAR(64),
    created_at   VARCHAR(32),
    updated_at   VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_flow_resource ON approval_flows(resource_type);

CREATE INDEX IF NOT EXISTS idx_flow_active ON approval_flows(is_active);

COMMENT ON TABLE approval_flows IS '审批流定义表：审批流程模板与条件分支（approval_flows）';
COMMENT ON COLUMN approval_flows.id IS '主键ID';
COMMENT ON COLUMN approval_flows.name IS '名称';
COMMENT ON COLUMN approval_flows.code IS 'contract_sign/discount/opp_stage/custom';
COMMENT ON COLUMN approval_flows.resource_type IS 'contract/opportunity/quotation/order';
COMMENT ON COLUMN approval_flows.description IS '描述';
COMMENT ON COLUMN approval_flows.nodes IS '节点定义(JSON)';
COMMENT ON COLUMN approval_flows.is_active IS '是否有效';
COMMENT ON COLUMN approval_flows.priority IS '数字越小优先级越高';
COMMENT ON COLUMN approval_flows.condition IS '触发条件（如 "amount > 1000000"）';
COMMENT ON COLUMN approval_flows.created_by IS '创建人';
COMMENT ON COLUMN approval_flows.created_at IS '创建时间';
COMMENT ON COLUMN approval_flows.updated_at IS '更新时间';



CREATE TABLE IF NOT EXISTS approval_steps (
    id               VARCHAR(64) PRIMARY KEY,
    approval_id      VARCHAR(64) NOT NULL,
    node_key         VARCHAR(64),
    node_name        VARCHAR(128),
    approver_id      VARCHAR(64),
    approver_name    VARCHAR(128),
    status           VARCHAR(32) DEFAULT 'pending',
    action           VARCHAR(32),
    comment          TEXT,
    delegated_to     VARCHAR(64),
    delegated_to_name VARCHAR(128),
    sort             INTEGER DEFAULT 0,
    acted_at         VARCHAR(32),
    created_at       VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_step_approval ON approval_steps(approval_id);

CREATE INDEX IF NOT EXISTS idx_step_approver ON approval_steps(approver_id);

CREATE INDEX IF NOT EXISTS idx_step_status ON approval_steps(status);

COMMENT ON TABLE approval_steps IS '审批步骤定义表：审批流节点与审批人（approval_steps）';
COMMENT ON COLUMN approval_steps.id IS '主键ID';
COMMENT ON COLUMN approval_steps.approval_id IS '关联 approvals.id';
COMMENT ON COLUMN approval_steps.node_key IS '节点键';
COMMENT ON COLUMN approval_steps.node_name IS '节点名称';
COMMENT ON COLUMN approval_steps.approver_id IS '审批人ID';
COMMENT ON COLUMN approval_steps.approver_name IS '审批人姓名';
COMMENT ON COLUMN approval_steps.status IS 'pending/approved/rejected/skipped/delegated';
COMMENT ON COLUMN approval_steps.action IS 'approve/reject/delegate/add_sign';
COMMENT ON COLUMN approval_steps.comment IS '意见';
COMMENT ON COLUMN approval_steps.delegated_to IS '被委托人 ID';
COMMENT ON COLUMN approval_steps.delegated_to_name IS '委托至名称';
COMMENT ON COLUMN approval_steps.sort IS '排序号';
COMMENT ON COLUMN approval_steps.acted_at IS '处理时间';
COMMENT ON COLUMN approval_steps.created_at IS '创建时间';



CREATE TABLE IF NOT EXISTS approval_delegates (
    id               VARCHAR(64) PRIMARY KEY,
    delegator_id     VARCHAR(64) NOT NULL,
    delegator_name   VARCHAR(128),
    delegate_to_id   VARCHAR(64) NOT NULL,
    delegate_to_name VARCHAR(128),
    start_time       VARCHAR(32) NOT NULL,
    end_time         VARCHAR(32) NOT NULL,
    scope            VARCHAR(32) DEFAULT 'all',
    flow_code        VARCHAR(64),
    reason           VARCHAR(256),
    is_active        BOOLEAN DEFAULT TRUE,
    created_at       VARCHAR(32),
    updated_at       VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_delegate_delegator ON approval_delegates(delegator_id);

CREATE INDEX IF NOT EXISTS idx_delegate_active ON approval_delegates(is_active);

COMMENT ON TABLE approval_delegates IS '审批委托规则表：委托代审规则（approval_delegates）';
COMMENT ON COLUMN approval_delegates.id IS '主键ID';
COMMENT ON COLUMN approval_delegates.delegator_id IS '委托人';
COMMENT ON COLUMN approval_delegates.delegator_name IS '委托人名称';
COMMENT ON COLUMN approval_delegates.delegate_to_id IS '被委托人';
COMMENT ON COLUMN approval_delegates.delegate_to_name IS '受托人至名称';
COMMENT ON COLUMN approval_delegates.start_time IS '开始时间';
COMMENT ON COLUMN approval_delegates.end_time IS '结束时间';
COMMENT ON COLUMN approval_delegates.scope IS 'all / flow_code';
COMMENT ON COLUMN approval_delegates.flow_code IS '限定特定流程';
COMMENT ON COLUMN approval_delegates.reason IS '原因';
COMMENT ON COLUMN approval_delegates.is_active IS '是否有效';
COMMENT ON COLUMN approval_delegates.created_at IS '创建时间';
COMMENT ON COLUMN approval_delegates.updated_at IS '更新时间';


