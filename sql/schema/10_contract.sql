-- ============================================================
-- 合同管理（10_contract）
-- contracts / 模板库 / 条款库 / 审核 / 变更 / 履约义务 / 付款计划 /
-- 规则版审查 / 合同谈判 / 用印管理
-- 表数量: 10
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- Table: contracts
-- ============================================================
CREATE TABLE IF NOT EXISTS contracts (
    id            VARCHAR(64) PRIMARY KEY,
    code          VARCHAR(64),
    name          VARCHAR(256) NOT NULL,
    customer_id   VARCHAR(64),
    customer_name VARCHAR(256),
    amount        INTEGER DEFAULT 0,
    status        VARCHAR(32),
    owner         VARCHAR(128),
    owner_id      VARCHAR(64),
    opportunity_id VARCHAR(64),
    terms         TEXT,
    payment_progress INTEGER DEFAULT 0,
    sign_date     VARCHAR(32),
    start_date    VARCHAR(32),
    end_date      VARCHAR(32),
    created_at    VARCHAR(32),
    milestones    JSONB DEFAULT '[]',
    documents     JSONB DEFAULT '[]',
    shipping_method VARCHAR(32),
    tracking_no   VARCHAR(128),
    shipped_at    VARCHAR(32),
    scan_file_url VARCHAR(512),
    sign_method   VARCHAR(32),           -- Sprint3 L3：offline_seal 线下用印 / electronic 电子签
    esign_flow_id VARCHAR(64),           -- 电子签流程号
    esign_status  VARCHAR(16),           -- signing/completed
    signed_file_url VARCHAR(512),        -- 电子签完成后的签署文件URL
    renewal_from_contract_id VARCHAR(64), -- Sprint4 L9：续约合同关联的原合同ID
    archive_location VARCHAR(256),
    expiry_remind_stage VARCHAR(8),
    renewal_opp_created BOOLEAN DEFAULT FALSE,
    renewal_task_created BOOLEAN DEFAULT FALSE
);


CREATE INDEX IF NOT EXISTS idx_contracts_code ON contracts(code);

CREATE INDEX IF NOT EXISTS idx_contracts_customer_id ON contracts(customer_id);

CREATE INDEX IF NOT EXISTS idx_contracts_status ON contracts(status);

CREATE INDEX IF NOT EXISTS idx_contracts_owner_id ON contracts(owner_id);

CREATE INDEX IF NOT EXISTS idx_contracts_opportunity_id ON contracts(opportunity_id);

COMMENT ON TABLE contracts IS '合同主数据表：合同信息与状态（contracts）';
COMMENT ON COLUMN contracts.id IS '主键ID';
COMMENT ON COLUMN contracts.code IS '编码';
COMMENT ON COLUMN contracts.name IS '名称';
COMMENT ON COLUMN contracts.customer_id IS '客户ID';
COMMENT ON COLUMN contracts.customer_name IS '客户名称';
COMMENT ON COLUMN contracts.amount IS '金额';
COMMENT ON COLUMN contracts.status IS '状态';
COMMENT ON COLUMN contracts.owner IS '负责人姓名';
COMMENT ON COLUMN contracts.owner_id IS '负责人ID';
COMMENT ON COLUMN contracts.opportunity_id IS '来源商机ID（赢单自动生成时回填）';
COMMENT ON COLUMN contracts.terms IS '合同条款文本（供规则版审查）';
COMMENT ON COLUMN contracts.payment_progress IS '回款进度0-100（回款核销自动更新）';
COMMENT ON COLUMN contracts.sign_date IS '签署日期';
COMMENT ON COLUMN contracts.start_date IS '开始日期';
COMMENT ON COLUMN contracts.end_date IS '结束日期';
COMMENT ON COLUMN contracts.created_at IS '创建时间';
COMMENT ON COLUMN contracts.milestones IS '里程碑列表(JSON)';
COMMENT ON COLUMN contracts.documents IS '文档列表(JSON)';
COMMENT ON COLUMN contracts.shipping_method IS '寄送方式（事项#288）：express快递/courier专人送达/electronic电子签章';
COMMENT ON COLUMN contracts.tracking_no IS '快递单号（事项#288）';
COMMENT ON COLUMN contracts.shipped_at IS '寄送时间（事项#288）';
COMMENT ON COLUMN contracts.scan_file_url IS '签署合同扫描件URL（事项#292）';
COMMENT ON COLUMN contracts.sign_method IS '签署方式（Sprint3 L3）：offline_seal线下用印/electronic电子签';
COMMENT ON COLUMN contracts.esign_flow_id IS '电子签流程号（esign.Provider）';
COMMENT ON COLUMN contracts.esign_status IS '电子签状态：signing签署中/completed已完成';
COMMENT ON COLUMN contracts.signed_file_url IS '电子签完成后的签署文件URL';
COMMENT ON COLUMN contracts.archive_location IS '纸质归档位置（事项#296，档案柜编号）';
COMMENT ON COLUMN contracts.expiry_remind_stage IS '到期提醒阶段90/60/30（A8-06扫描幂等标记）';
COMMENT ON COLUMN contracts.renewal_opp_created IS '已自动创建续约商机（到期≤90天，A12-01幂等标记）';
COMMENT ON COLUMN contracts.renewal_task_created IS '已自动创建续约跟进任务（到期≤60天，A12-02幂等标记）';



-- ============================================================
-- Phase 2: 合同签约增强 (Contract Enhancement) — 阶段8, 44项
-- ============================================================

-- 合同模板库
CREATE TABLE IF NOT EXISTS contract_templates (
    id              VARCHAR(64) PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    category        VARCHAR(64),          -- sales(销售合同)/framework(框架协议)/supplement(补充协议)/nda(保密协议)/sla(服务协议)
    template_content TEXT,                -- 模板内容(HTML/Markdown)
    clauses         JSONB,                -- 可变条款列表
    applicable_scenarios TEXT,
    status          VARCHAR(32) DEFAULT 'active', -- active/archived
    creator_id      VARCHAR(64),
    version         INTEGER DEFAULT 1,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_contract_templates_category ON contract_templates(category);

COMMENT ON TABLE contract_templates IS '合同模板库表（contract_templates）';
COMMENT ON COLUMN contract_templates.id IS '主键ID';
COMMENT ON COLUMN contract_templates.name IS '名称';
COMMENT ON COLUMN contract_templates.category IS 'sales(销售合同)/framework(框架协议)/supplement(补充协议)/nda(保密协议)/sla(服务协议)';
COMMENT ON COLUMN contract_templates.template_content IS '模板内容(HTML/Markdown)';
COMMENT ON COLUMN contract_templates.clauses IS '可变条款列表';
COMMENT ON COLUMN contract_templates.applicable_scenarios IS '适用场景';
COMMENT ON COLUMN contract_templates.status IS 'active/archived';
COMMENT ON COLUMN contract_templates.creator_id IS '创建人ID';
COMMENT ON COLUMN contract_templates.version IS '版本';
COMMENT ON COLUMN contract_templates.created_at IS '创建时间';
COMMENT ON COLUMN contract_templates.updated_at IS '更新时间';



-- 合同条款库
CREATE TABLE IF NOT EXISTS contract_clauses (
    id              VARCHAR(64) PRIMARY KEY,
    clause_name     VARCHAR(256) NOT NULL,
    clause_category VARCHAR(64),          -- payment(付款)/delivery(交付)/warranty(质保)/liability(违约)/ip(知识产权)/confidentiality(保密)/termination(终止)
    clause_content  TEXT NOT NULL,
    risk_level      VARCHAR(16),          -- low/medium/high
    risk_notes      TEXT,
    is_standard     BOOLEAN DEFAULT TRUE, -- 是否标准条款
    alternatives    JSONB,                -- 备选条款内容数组
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_contract_clauses_category ON contract_clauses(clause_category);

COMMENT ON TABLE contract_clauses IS '合同条款库表（contract_clauses）';
COMMENT ON COLUMN contract_clauses.id IS '主键ID';
COMMENT ON COLUMN contract_clauses.clause_name IS '条款名称';
COMMENT ON COLUMN contract_clauses.clause_category IS 'payment(付款)/delivery(交付)/warranty(质保)/liability(违约)/ip(知识产权)/confidentiality(保密)/termination(终止)';
COMMENT ON COLUMN contract_clauses.clause_content IS '条款内容';
COMMENT ON COLUMN contract_clauses.risk_level IS 'low/medium/high';
COMMENT ON COLUMN contract_clauses.risk_notes IS '风险备注';
COMMENT ON COLUMN contract_clauses.is_standard IS '是否标准条款';
COMMENT ON COLUMN contract_clauses.alternatives IS '备选条款内容数组';
COMMENT ON COLUMN contract_clauses.created_at IS '创建时间';
COMMENT ON COLUMN contract_clauses.updated_at IS '更新时间';



-- 合同审核记录
CREATE TABLE IF NOT EXISTS contract_reviews (
    id              VARCHAR(64) PRIMARY KEY,
    contract_id     VARCHAR(64) NOT NULL,
    review_type     VARCHAR(32),          -- legal(法务)/finance(财务)/business(业务)/technical(技术)/management(管理层)
    reviewer_id     VARCHAR(64),
    review_result   VARCHAR(32),          -- pass/conditional/reject
    review_notes    TEXT,
    risk_items      JSONB,                -- 风险条款清单
    reviewed_at     TIMESTAMPTZ DEFAULT NOW(),
    created_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_contract_reviews_contract ON contract_reviews(contract_id);

COMMENT ON TABLE contract_reviews IS '合同审核记录表（contract_reviews）';
COMMENT ON COLUMN contract_reviews.id IS '主键ID';
COMMENT ON COLUMN contract_reviews.contract_id IS '合同ID';
COMMENT ON COLUMN contract_reviews.review_type IS 'legal(法务)/finance(财务)/business(业务)/technical(技术)/management(管理层)';
COMMENT ON COLUMN contract_reviews.reviewer_id IS '审核人ID';
COMMENT ON COLUMN contract_reviews.review_result IS 'pass/conditional/reject';
COMMENT ON COLUMN contract_reviews.review_notes IS '审查备注';
COMMENT ON COLUMN contract_reviews.risk_items IS '风险条款清单';
COMMENT ON COLUMN contract_reviews.reviewed_at IS '审查时间';
COMMENT ON COLUMN contract_reviews.created_at IS '创建时间';



-- 合同变更/补充协议
CREATE TABLE IF NOT EXISTS contract_changes (
    id              VARCHAR(64) PRIMARY KEY,
    contract_id     VARCHAR(64) NOT NULL,
    change_type     VARCHAR(32),          -- supplement(补充协议)/modification(修改)/termination(终止)/extension(延期)
    change_reason   TEXT NOT NULL,
    change_content  TEXT,                 -- 变更内容描述
    original_terms  JSONB,                -- 原条款快照
    new_terms       JSONB,                -- 新条款
    status          VARCHAR(32) DEFAULT 'draft', -- draft/reviewing/approved/active/rejected
    applicant_id    VARCHAR(64),
    approver_id     VARCHAR(64),
    approved_at     TIMESTAMPTZ,
    file_url        VARCHAR(512),         -- 补充协议文件
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_contract_changes_contract ON contract_changes(contract_id);

CREATE INDEX IF NOT EXISTS idx_contract_changes_status ON contract_changes(status);

COMMENT ON TABLE contract_changes IS '合同变更记录表（contract_changes）';
COMMENT ON COLUMN contract_changes.id IS '主键ID';
COMMENT ON COLUMN contract_changes.contract_id IS '合同ID';
COMMENT ON COLUMN contract_changes.change_type IS 'supplement(补充协议)/modification(修改)/termination(终止)/extension(延期)';
COMMENT ON COLUMN contract_changes.change_reason IS '变更原因';
COMMENT ON COLUMN contract_changes.change_content IS '变更内容描述';
COMMENT ON COLUMN contract_changes.original_terms IS '原条款快照';
COMMENT ON COLUMN contract_changes.new_terms IS '新条款';
COMMENT ON COLUMN contract_changes.status IS 'draft/reviewing/approved/active/rejected';
COMMENT ON COLUMN contract_changes.applicant_id IS '申请人ID';
COMMENT ON COLUMN contract_changes.approver_id IS '审批人ID';
COMMENT ON COLUMN contract_changes.approved_at IS '批准时间';
COMMENT ON COLUMN contract_changes.file_url IS '补充协议文件';
COMMENT ON COLUMN contract_changes.created_at IS '创建时间';
COMMENT ON COLUMN contract_changes.updated_at IS '更新时间';



-- 合同履约义务
CREATE TABLE IF NOT EXISTS contract_obligations (
    id              VARCHAR(64) PRIMARY KEY,
    contract_id     VARCHAR(64) NOT NULL,
    obligation_type VARCHAR(32),          -- delivery(交付物)/milestone(里程碑)/payment(付款)/service(服务)/document(文档)
    description     TEXT NOT NULL,
    due_date        DATE,
    responsible_id  VARCHAR(64),
    status          VARCHAR(32) DEFAULT 'pending', -- pending/in_progress/completed/overdue
    completed_at    TIMESTAMPTZ,
    remark          TEXT,
    remind_sent     BOOLEAN DEFAULT FALSE, -- A8-05 到期提醒幂等标记
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_contract_obligations_contract ON contract_obligations(contract_id);

CREATE INDEX IF NOT EXISTS idx_contract_obligations_status ON contract_obligations(status);

CREATE INDEX IF NOT EXISTS idx_contract_obligations_due ON contract_obligations(due_date);

COMMENT ON TABLE contract_obligations IS '合同履约义务表（contract_obligations）';
COMMENT ON COLUMN contract_obligations.id IS '主键ID';
COMMENT ON COLUMN contract_obligations.contract_id IS '合同ID';
COMMENT ON COLUMN contract_obligations.obligation_type IS 'delivery(交付物)/milestone(里程碑)/payment(付款)/service(服务)/document(文档)';
COMMENT ON COLUMN contract_obligations.description IS '描述';
COMMENT ON COLUMN contract_obligations.due_date IS '截止日期';
COMMENT ON COLUMN contract_obligations.responsible_id IS '责任人ID';
COMMENT ON COLUMN contract_obligations.status IS 'pending/in_progress/completed/overdue';
COMMENT ON COLUMN contract_obligations.completed_at IS '完成时间';
COMMENT ON COLUMN contract_obligations.remark IS '备注';
COMMENT ON COLUMN contract_obligations.remind_sent IS '到期提醒已发送标记（A8-05扫描幂等）';
COMMENT ON COLUMN contract_obligations.created_at IS '创建时间';
COMMENT ON COLUMN contract_obligations.updated_at IS '更新时间';



-- 合同付款计划
CREATE TABLE IF NOT EXISTS contract_payment_plans (
    id              VARCHAR(64) PRIMARY KEY,
    contract_id     VARCHAR(64) NOT NULL,
    installment_no  INTEGER NOT NULL,     -- 期次
    payment_type    VARCHAR(32),          -- advance(预付款)/milestone(里程碑款)/acceptance(验收款)/warranty(质保金)
    description     VARCHAR(256),
    amount          DECIMAL(14,2) NOT NULL,
    percentage      DECIMAL(5,2),         -- 占合同总额百分比
    trigger_condition TEXT,               -- 触发条件
    planned_date    DATE,                 -- 计划回款日期
    actual_date     DATE,                 -- 实际回款日期
    status          VARCHAR(32) DEFAULT 'pending', -- pending/invoiced/paid/overdue
    invoice_id      VARCHAR(64),          -- 关联发票
    remark          TEXT,
    remind_sent     BOOLEAN DEFAULT FALSE, -- A8-04 回款提醒幂等标记
    order_id        VARCHAR(64),          -- 关联订单ID（A9-01）
    remind_stage    VARCHAR(8),           -- 已提醒档位 14/7/0（A9-03 幂等）
    dunning_stage   VARCHAR(16),          -- 催收阶段 started/escalated/bad_debt_flagged（A9-04~06 幂等）
    overdue_days    INTEGER DEFAULT 0,
    expected_date   DATE,                 -- 预计回款日期（#323）
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_payment_plans_contract ON contract_payment_plans(contract_id);

CREATE INDEX IF NOT EXISTS idx_payment_plans_status ON contract_payment_plans(status);

CREATE INDEX IF NOT EXISTS idx_payment_plans_order ON contract_payment_plans(order_id);

COMMENT ON TABLE contract_payment_plans IS '合同付款计划表（contract_payment_plans）';
COMMENT ON COLUMN contract_payment_plans.id IS '主键ID';
COMMENT ON COLUMN contract_payment_plans.contract_id IS '合同ID';
COMMENT ON COLUMN contract_payment_plans.installment_no IS '期次';
COMMENT ON COLUMN contract_payment_plans.payment_type IS 'advance(预付款)/milestone(里程碑款)/acceptance(验收款)/warranty(质保金)';
COMMENT ON COLUMN contract_payment_plans.description IS '描述';
COMMENT ON COLUMN contract_payment_plans.amount IS '金额';
COMMENT ON COLUMN contract_payment_plans.percentage IS '占合同总额百分比';
COMMENT ON COLUMN contract_payment_plans.trigger_condition IS '触发条件';
COMMENT ON COLUMN contract_payment_plans.planned_date IS '计划回款日期';
COMMENT ON COLUMN contract_payment_plans.actual_date IS '实际回款日期';
COMMENT ON COLUMN contract_payment_plans.status IS 'pending/invoiced/paid/overdue';
COMMENT ON COLUMN contract_payment_plans.invoice_id IS '关联发票';
COMMENT ON COLUMN contract_payment_plans.remark IS '备注';
COMMENT ON COLUMN contract_payment_plans.remind_sent IS '回款提醒已发送标记（A8-04扫描幂等）';
COMMENT ON COLUMN contract_payment_plans.created_at IS '创建时间';
COMMENT ON COLUMN contract_payment_plans.updated_at IS '更新时间';



-- ============================================================
-- 合同规则版审查记录（MVP v2 合同规则审查 L1，2026-08-03 补充 DDL）
-- ============================================================

CREATE TABLE IF NOT EXISTS contract_rule_reviews (
    id              VARCHAR(64) PRIMARY KEY,
    contract_id     VARCHAR(64),
    risk_level      VARCHAR(16),           -- high/medium/low/none
    risk_count      INTEGER DEFAULT 0,
    warning_count   INTEGER DEFAULT 0,
    items           JSONB DEFAULT '[]',    -- ContractRuleItem 列表
    reviewer_id     VARCHAR(64),
    reviewer_name   VARCHAR(128),
    reviewed_at     VARCHAR(32),
    created_at      VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_rule_reviews_contract ON contract_rule_reviews(contract_id);

COMMENT ON TABLE contract_rule_reviews IS '合同规则版审查记录表：规则引擎自动审查结果（contract_rule_reviews）';
COMMENT ON COLUMN contract_rule_reviews.id IS '主键ID';
COMMENT ON COLUMN contract_rule_reviews.contract_id IS '合同ID';
COMMENT ON COLUMN contract_rule_reviews.risk_level IS 'high/medium/low/none';
COMMENT ON COLUMN contract_rule_reviews.risk_count IS '风险项数量';
COMMENT ON COLUMN contract_rule_reviews.warning_count IS '警告项数量';
COMMENT ON COLUMN contract_rule_reviews.items IS 'ContractRuleItem 列表';
COMMENT ON COLUMN contract_rule_reviews.reviewer_id IS '审核人ID';
COMMENT ON COLUMN contract_rule_reviews.reviewer_name IS '审核人姓名';
COMMENT ON COLUMN contract_rule_reviews.reviewed_at IS '审查时间';
COMMENT ON COLUMN contract_rule_reviews.created_at IS '创建时间';



-- ============================================================
-- Table: contract_negotiations（事项#260-#265 合同谈判）
-- ============================================================
CREATE TABLE IF NOT EXISTS contract_negotiations (
    id              VARCHAR(64) PRIMARY KEY,
    contract_id     VARCHAR(64) NOT NULL,
    round           INTEGER DEFAULT 1,
    topic           VARCHAR(256),
    content         TEXT,
    consensus       TEXT,
    disagreement    TEXT,
    concession      DECIMAL(12,2) DEFAULT 0,
    exchange_terms  TEXT,
    participants    VARCHAR(512),
    status          VARCHAR(16) DEFAULT 'ongoing',
    recorded_by     VARCHAR(128),
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_contract_negos_contract ON contract_negotiations(contract_id);

COMMENT ON TABLE contract_negotiations IS '合同谈判记录表：条款谈判轮次与共识分歧（事项#260-#265）（contract_negotiations）';
COMMENT ON COLUMN contract_negotiations.id IS '主键ID';
COMMENT ON COLUMN contract_negotiations.contract_id IS '合同ID';
COMMENT ON COLUMN contract_negotiations.round IS '谈判轮次';
COMMENT ON COLUMN contract_negotiations.topic IS '谈判主题（条款范围）';
COMMENT ON COLUMN contract_negotiations.content IS '谈判内容记录';
COMMENT ON COLUMN contract_negotiations.consensus IS '达成共识';
COMMENT ON COLUMN contract_negotiations.disagreement IS '分歧点（争议条款）';
COMMENT ON COLUMN contract_negotiations.concession IS '让步金额';
COMMENT ON COLUMN contract_negotiations.exchange_terms IS '交换条件';
COMMENT ON COLUMN contract_negotiations.participants IS '参与人';
COMMENT ON COLUMN contract_negotiations.status IS '状态: ongoing进行中/confirmed条款已确认/closed已关闭';
COMMENT ON COLUMN contract_negotiations.recorded_by IS '记录人';
COMMENT ON COLUMN contract_negotiations.created_at IS '创建时间';
COMMENT ON COLUMN contract_negotiations.updated_at IS '更新时间';



-- ============================================================
-- Table: contract_seals（事项#285-#287 用印管理）
-- ============================================================
CREATE TABLE IF NOT EXISTS contract_seals (
    id              VARCHAR(64) PRIMARY KEY,
    contract_id     VARCHAR(64) NOT NULL,
    seal_type       VARCHAR(32) DEFAULT 'contract_seal',
    copies          INTEGER DEFAULT 2,
    status          VARCHAR(16) DEFAULT 'draft',
    applicant_id    VARCHAR(64),
    applicant_name  VARCHAR(128),
    approver_name   VARCHAR(128),
    applied_at      VARCHAR(32),
    stamped_at      VARCHAR(32),
    remark          TEXT,
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_contract_seals_contract ON contract_seals(contract_id);

CREATE INDEX IF NOT EXISTS idx_contract_seals_status ON contract_seals(status);

COMMENT ON TABLE contract_seals IS '合同用印管理表：用印申请/审批/盖章记录（事项#285-#287）（contract_seals）';
COMMENT ON COLUMN contract_seals.id IS '主键ID';
COMMENT ON COLUMN contract_seals.contract_id IS '合同ID';
COMMENT ON COLUMN contract_seals.seal_type IS '用印类型: contract_seal合同章/official_seal公章/legal_seal法人章';
COMMENT ON COLUMN contract_seals.copies IS '用印份数';
COMMENT ON COLUMN contract_seals.status IS '状态: draft待提交/approved已审批/stamped已盖章/rejected已驳回';
COMMENT ON COLUMN contract_seals.applicant_id IS '申请人ID';
COMMENT ON COLUMN contract_seals.applicant_name IS '申请人姓名';
COMMENT ON COLUMN contract_seals.approver_name IS '审批人姓名';
COMMENT ON COLUMN contract_seals.applied_at IS '申请时间';
COMMENT ON COLUMN contract_seals.stamped_at IS '盖章完成时间';
COMMENT ON COLUMN contract_seals.remark IS '备注（用印位置等）';
COMMENT ON COLUMN contract_seals.created_at IS '创建时间';
COMMENT ON COLUMN contract_seals.updated_at IS '更新时间';


