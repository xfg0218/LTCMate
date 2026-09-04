-- ============================================================
-- CPQ 报价（08_quotation）
-- quotations / quotation_items / quotation_versions / cost_estimations / negotiation_records
-- 表数量: 5
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- Table: quotations
-- ============================================================
CREATE TABLE IF NOT EXISTS quotations (
    id              VARCHAR(64) PRIMARY KEY,
    quot_number     VARCHAR(20) UNIQUE,
    opportunity_id  VARCHAR(64) NOT NULL,
    customer_id     VARCHAR(64),
    customer_name   VARCHAR(256),
    title           VARCHAR(256),
    total_amount    DECIMAL(12,2) DEFAULT 0,
    discount_rate   DECIMAL(5,2) DEFAULT 100.00,
    final_amount    DECIMAL(12,2) DEFAULT 0,
    tax_rate        DECIMAL(5,2) DEFAULT 0,
    tax_amount      DECIMAL(12,2) DEFAULT 0,
    status          VARCHAR(16) DEFAULT 'draft',
    pricing_strategy VARCHAR(16),
    payment_terms   TEXT,
    scope_included  TEXT,
    scope_excluded  TEXT,
    assumptions     TEXT,
    valid_until     VARCHAR(32),
    sent_at         VARCHAR(32),
    approved_at     VARCHAR(32),
    confirmed_at    VARCHAR(32),
    created_by      VARCHAR(128),
    owner_id        VARCHAR(64),
    owner_name      VARCHAR(128),
    version         INTEGER DEFAULT 1,
    notes           TEXT,
    floor_amount    DECIMAL(12,2),
    target_amount   DECIMAL(12,2),
    nego_strategy   TEXT,
    expiry_notified BOOLEAN DEFAULT FALSE,
    followup_notified BOOLEAN DEFAULT FALSE,
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_quots_opp_id ON quotations(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_quots_status ON quotations(status);

CREATE INDEX IF NOT EXISTS idx_quots_quot_number ON quotations(quot_number);

COMMENT ON TABLE quotations IS '报价单表（quotations）';
COMMENT ON COLUMN quotations.id IS '主键ID';
COMMENT ON COLUMN quotations.quot_number IS '报价编号';
COMMENT ON COLUMN quotations.opportunity_id IS '商机ID';
COMMENT ON COLUMN quotations.customer_id IS '客户ID';
COMMENT ON COLUMN quotations.customer_name IS '客户名称';
COMMENT ON COLUMN quotations.title IS '标题';
COMMENT ON COLUMN quotations.total_amount IS '总金额';
COMMENT ON COLUMN quotations.discount_rate IS '折扣率';
COMMENT ON COLUMN quotations.final_amount IS '最终金额';
COMMENT ON COLUMN quotations.tax_rate IS '税率';
COMMENT ON COLUMN quotations.tax_amount IS '税金额';
COMMENT ON COLUMN quotations.status IS '状态';
COMMENT ON COLUMN quotations.pricing_strategy IS '定价策略';
COMMENT ON COLUMN quotations.payment_terms IS '回款条款';
COMMENT ON COLUMN quotations.scope_included IS '范围包含';
COMMENT ON COLUMN quotations.scope_excluded IS '范围排除';
COMMENT ON COLUMN quotations.assumptions IS '假设条件';
COMMENT ON COLUMN quotations.valid_until IS '有效直至';
COMMENT ON COLUMN quotations.sent_at IS '寄出时间';
COMMENT ON COLUMN quotations.approved_at IS '批准时间';
COMMENT ON COLUMN quotations.confirmed_at IS '确认时间';
COMMENT ON COLUMN quotations.created_by IS '创建人';
COMMENT ON COLUMN quotations.owner_id IS '负责人ID';
COMMENT ON COLUMN quotations.owner_name IS '负责人名称';
COMMENT ON COLUMN quotations.version IS '版本';
COMMENT ON COLUMN quotations.notes IS '备注';
COMMENT ON COLUMN quotations.floor_amount IS '谈判底线价格（事项#194，内部保密）';
COMMENT ON COLUMN quotations.target_amount IS '谈判目标价格（事项#194）';
COMMENT ON COLUMN quotations.nego_strategy IS '谈判策略与让步节奏（事项#194）';
COMMENT ON COLUMN quotations.expiry_notified IS '到期前7天已提醒标记（事项#184，扫描幂等）';
COMMENT ON COLUMN quotations.followup_notified IS '发送后7天未跟进已提醒标记（事项#193，扫描幂等）';
COMMENT ON COLUMN quotations.created_at IS '创建时间';
COMMENT ON COLUMN quotations.updated_at IS '更新时间';



-- ============================================================
-- Table: quotation_items
-- ============================================================
CREATE TABLE IF NOT EXISTS quotation_items (
    id              VARCHAR(64) PRIMARY KEY,
    quotation_id    VARCHAR(64) NOT NULL,
    item_category   VARCHAR(32) NOT NULL,
    item_name       VARCHAR(256) NOT NULL,
    specification   VARCHAR(512),
    quantity        DECIMAL(8,1) DEFAULT 1,
    unit            VARCHAR(16) DEFAULT '套',
    unit_price      DECIMAL(12,2) DEFAULT 0,
    subtotal        DECIMAL(12,2) DEFAULT 0,
    is_custom       BOOLEAN DEFAULT FALSE,
    note            TEXT,
    sort_order      INTEGER DEFAULT 0,
    created_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_quot_items_quot_id ON quotation_items(quotation_id);

CREATE INDEX IF NOT EXISTS idx_quot_items_category ON quotation_items(item_category);

COMMENT ON TABLE quotation_items IS '报价单明细表（quotation_items）';
COMMENT ON COLUMN quotation_items.id IS '主键ID';
COMMENT ON COLUMN quotation_items.quotation_id IS '报价单ID';
COMMENT ON COLUMN quotation_items.item_category IS '条目分类';
COMMENT ON COLUMN quotation_items.item_name IS '条目名称';
COMMENT ON COLUMN quotation_items.specification IS '规范';
COMMENT ON COLUMN quotation_items.quantity IS '数量';
COMMENT ON COLUMN quotation_items.unit IS '单位';
COMMENT ON COLUMN quotation_items.unit_price IS '单位单价';
COMMENT ON COLUMN quotation_items.subtotal IS '小计金额';
COMMENT ON COLUMN quotation_items.is_custom IS '是否自定义';
COMMENT ON COLUMN quotation_items.note IS '备注';
COMMENT ON COLUMN quotation_items.sort_order IS '排序排序';
COMMENT ON COLUMN quotation_items.created_at IS '创建时间';



-- ============================================================
-- Table: quotation_versions
-- ============================================================
CREATE TABLE IF NOT EXISTS quotation_versions (
    id              VARCHAR(64) PRIMARY KEY,
    quotation_id    VARCHAR(64) NOT NULL,
    version         INTEGER DEFAULT 1,
    change_content  TEXT,
    change_reason   TEXT,
    snapshot        JSONB,
    status          VARCHAR(16),
    changed_by      VARCHAR(128),
    created_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_quot_ver_quot_id ON quotation_versions(quotation_id);

COMMENT ON TABLE quotation_versions IS '报价版本表：报价历史版本（quotation_versions）';
COMMENT ON COLUMN quotation_versions.id IS '主键ID';
COMMENT ON COLUMN quotation_versions.quotation_id IS '报价单ID';
COMMENT ON COLUMN quotation_versions.version IS '版本';
COMMENT ON COLUMN quotation_versions.change_content IS '变更内容';
COMMENT ON COLUMN quotation_versions.change_reason IS '变更原因';
COMMENT ON COLUMN quotation_versions.snapshot IS '快照';
COMMENT ON COLUMN quotation_versions.status IS '状态';
COMMENT ON COLUMN quotation_versions.changed_by IS '变更操作人';
COMMENT ON COLUMN quotation_versions.created_at IS '创建时间';



-- ============================================================
-- Table: cost_estimations
-- ============================================================
CREATE TABLE IF NOT EXISTS cost_estimations (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    quotation_id    VARCHAR(64),
    labor_cost      DECIMAL(12,2) DEFAULT 0,
    hardware_cost   DECIMAL(12,2) DEFAULT 0,
    software_cost   DECIMAL(12,2) DEFAULT 0,
    outsourcing     DECIMAL(12,2) DEFAULT 0,
    travel_cost     DECIMAL(12,2) DEFAULT 0,
    management_cost DECIMAL(12,2) DEFAULT 0,
    risk_reserve    DECIMAL(12,2) DEFAULT 0,
    total_cost      DECIMAL(12,2) DEFAULT 0,
    profit_rate     DECIMAL(5,2),
    note            TEXT,
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_cost_opp_id ON cost_estimations(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_cost_quot_id ON cost_estimations(quotation_id);

COMMENT ON TABLE cost_estimations IS '成本测算表（cost_estimations）';
COMMENT ON COLUMN cost_estimations.id IS '主键ID';
COMMENT ON COLUMN cost_estimations.opportunity_id IS '商机ID';
COMMENT ON COLUMN cost_estimations.quotation_id IS '报价单ID';
COMMENT ON COLUMN cost_estimations.labor_cost IS '人工成本';
COMMENT ON COLUMN cost_estimations.hardware_cost IS '硬件成本';
COMMENT ON COLUMN cost_estimations.software_cost IS '软件成本';
COMMENT ON COLUMN cost_estimations.outsourcing IS '外包';
COMMENT ON COLUMN cost_estimations.travel_cost IS '差旅成本';
COMMENT ON COLUMN cost_estimations.management_cost IS '管理成本';
COMMENT ON COLUMN cost_estimations.risk_reserve IS '风险预留金';
COMMENT ON COLUMN cost_estimations.total_cost IS '总计成本';
COMMENT ON COLUMN cost_estimations.profit_rate IS '利润率';
COMMENT ON COLUMN cost_estimations.note IS '备注';
COMMENT ON COLUMN cost_estimations.created_at IS '创建时间';
COMMENT ON COLUMN cost_estimations.updated_at IS '更新时间';



-- ============================================================
-- Table: negotiation_records
-- ============================================================
CREATE TABLE IF NOT EXISTS negotiation_records (
    id              VARCHAR(64) PRIMARY KEY,
    opportunity_id  VARCHAR(64) NOT NULL,
    quotation_id    VARCHAR(64),
    round           INTEGER DEFAULT 1,
    topic           VARCHAR(256),
    content         TEXT,
    consensus       TEXT,
    disagreement    TEXT,
    concession      DECIMAL(12,2) DEFAULT 0,
    concession_type VARCHAR(16),
    exchange_terms  TEXT,
    participants    VARCHAR(512),
    next_round_time VARCHAR(32),
    status          VARCHAR(16) DEFAULT 'ongoing',
    recorded_by     VARCHAR(128),
    created_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_nego_opp_id ON negotiation_records(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_nego_quot_id ON negotiation_records(quotation_id);

COMMENT ON TABLE negotiation_records IS '谈判记录表（negotiation_records）';
COMMENT ON COLUMN negotiation_records.id IS '主键ID';
COMMENT ON COLUMN negotiation_records.opportunity_id IS '商机ID';
COMMENT ON COLUMN negotiation_records.quotation_id IS '报价单ID';
COMMENT ON COLUMN negotiation_records.round IS '轮次';
COMMENT ON COLUMN negotiation_records.topic IS '主题';
COMMENT ON COLUMN negotiation_records.content IS '内容';
COMMENT ON COLUMN negotiation_records.consensus IS '共识点';
COMMENT ON COLUMN negotiation_records.disagreement IS '分歧点';
COMMENT ON COLUMN negotiation_records.concession IS '让步';
COMMENT ON COLUMN negotiation_records.concession_type IS '让步类型';
COMMENT ON COLUMN negotiation_records.exchange_terms IS '汇率条款';
COMMENT ON COLUMN negotiation_records.participants IS '参与人列表(JSON)';
COMMENT ON COLUMN negotiation_records.next_round_time IS '下一个轮次时间';
COMMENT ON COLUMN negotiation_records.status IS '状态';
COMMENT ON COLUMN negotiation_records.recorded_by IS '记录人';
COMMENT ON COLUMN negotiation_records.created_at IS '创建时间';


