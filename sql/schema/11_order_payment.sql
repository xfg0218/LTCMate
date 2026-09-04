-- ============================================================
-- 订单与回款（11_order_payment）
-- orders / order_items / invoices / payment_records / accounts_receivable
-- 表数量: 5
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- Phase 3: 订单与回款 (Order & Collection) — 阶段9, 32项
-- ============================================================

-- 销售订单
CREATE TABLE IF NOT EXISTS orders (
    id              VARCHAR(64) PRIMARY KEY,
    order_number    VARCHAR(64) UNIQUE NOT NULL,
    contract_id     VARCHAR(64) NOT NULL,
    customer_id     VARCHAR(64) NOT NULL,
    order_type      VARCHAR(32),          -- new(新购)/renewal(续约)/upsell(增购)/cross_sell(交叉销售)
    total_amount    DECIMAL(14,2) NOT NULL,
    discount_amount DECIMAL(14,2) DEFAULT 0,
    final_amount    DECIMAL(14,2) NOT NULL,
    status          VARCHAR(32) DEFAULT 'draft', -- draft/approved/shipping/delivered/completed/canceled
    shipping_address VARCHAR(512),
    shipping_date   DATE,
    delivery_date   DATE,
    signoff_date    DATE,                 -- 签收日期
    signoff_by      VARCHAR(64),          -- 签收人
    owner_id        VARCHAR(64),
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_orders_contract ON orders(contract_id);

CREATE INDEX IF NOT EXISTS idx_orders_customer ON orders(customer_id);

CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);

COMMENT ON TABLE orders IS '订单表：合同签署后自动生成（orders）';
COMMENT ON COLUMN orders.id IS '主键ID';
COMMENT ON COLUMN orders.order_number IS '排序编号';
COMMENT ON COLUMN orders.contract_id IS '合同ID';
COMMENT ON COLUMN orders.customer_id IS '客户ID';
COMMENT ON COLUMN orders.order_type IS 'new(新购)/renewal(续约)/upsell(增购)/cross_sell(交叉销售)';
COMMENT ON COLUMN orders.total_amount IS '总金额';
COMMENT ON COLUMN orders.discount_amount IS '折扣金额';
COMMENT ON COLUMN orders.final_amount IS '最终金额';
COMMENT ON COLUMN orders.status IS 'draft/approved/shipping/delivered/completed/canceled';
COMMENT ON COLUMN orders.shipping_address IS '发货地址';
COMMENT ON COLUMN orders.shipping_date IS '发货日期';
COMMENT ON COLUMN orders.delivery_date IS '交付日期';
COMMENT ON COLUMN orders.signoff_date IS '签收日期';
COMMENT ON COLUMN orders.signoff_by IS '签收人';
COMMENT ON COLUMN orders.owner_id IS '负责人ID';
COMMENT ON COLUMN orders.remark IS '备注';
COMMENT ON COLUMN orders.created_at IS '创建时间';
COMMENT ON COLUMN orders.updated_at IS '更新时间';



-- 订单明细
CREATE TABLE IF NOT EXISTS order_items (
    id              VARCHAR(64) PRIMARY KEY,
    order_id        VARCHAR(64) NOT NULL,
    product_name    VARCHAR(256) NOT NULL,
    spec            VARCHAR(256),         -- 规格
    quantity        DECIMAL(10,2) NOT NULL,
    unit            VARCHAR(32),          -- 单位
    unit_price      DECIMAL(14,2) NOT NULL,
    discount        DECIMAL(5,2) DEFAULT 0, -- 折扣%
    subtotal        DECIMAL(14,2) NOT NULL,
    remark          TEXT,
    sort_order      INTEGER DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_order_items_order ON order_items(order_id);

COMMENT ON TABLE order_items IS '订单明细表（order_items）';
COMMENT ON COLUMN order_items.id IS '主键ID';
COMMENT ON COLUMN order_items.order_id IS '订单ID';
COMMENT ON COLUMN order_items.product_name IS '产品名称';
COMMENT ON COLUMN order_items.spec IS '规格';
COMMENT ON COLUMN order_items.quantity IS '数量';
COMMENT ON COLUMN order_items.unit IS '单位';
COMMENT ON COLUMN order_items.unit_price IS '单位单价';
COMMENT ON COLUMN order_items.discount IS '折扣%';
COMMENT ON COLUMN order_items.subtotal IS '小计金额';
COMMENT ON COLUMN order_items.remark IS '备注';
COMMENT ON COLUMN order_items.sort_order IS '排序排序';
COMMENT ON COLUMN order_items.created_at IS '创建时间';



-- 发票管理
CREATE TABLE IF NOT EXISTS invoices (
    id              VARCHAR(64) PRIMARY KEY,
    invoice_number  VARCHAR(64) UNIQUE NOT NULL,
    contract_id     VARCHAR(64),
    customer_id     VARCHAR(64) NOT NULL,
    order_id        VARCHAR(64),
    payment_plan_id VARCHAR(64),          -- 关联回款计划
    invoice_type    VARCHAR(32),          -- special(增值税专票)/common(增值税普票)/electronic(电子发票)
    amount          DECIMAL(14,2) NOT NULL,
    tax_rate        DECIMAL(5,2) DEFAULT 13.00, -- 税率%
    tax_amount      DECIMAL(14,2),
    total_with_tax  DECIMAL(14,2),
    buyer_name      VARCHAR(256),         -- 购方名称
    buyer_tax_no    VARCHAR(64),          -- 购方税号
    buyer_address   VARCHAR(512),
    buyer_bank      VARCHAR(256),
    buyer_account   VARCHAR(64),
    issue_date      DATE,
    status          VARCHAR(32) DEFAULT 'draft', -- draft/approved/issued/sent/received/voided/red_flushed
    applicant_id    VARCHAR(64),
    approver_id     VARCHAR(64),
    mailing_address VARCHAR(512),
    tracking_no     VARCHAR(128),         -- 快递单号
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_invoices_customer ON invoices(customer_id);

CREATE INDEX IF NOT EXISTS idx_invoices_contract ON invoices(contract_id);

CREATE INDEX IF NOT EXISTS idx_invoices_status ON invoices(status);

COMMENT ON TABLE invoices IS '发票表：开票申请与发票信息（invoices）';
COMMENT ON COLUMN invoices.id IS '主键ID';
COMMENT ON COLUMN invoices.invoice_number IS '发票编号';
COMMENT ON COLUMN invoices.contract_id IS '合同ID';
COMMENT ON COLUMN invoices.customer_id IS '客户ID';
COMMENT ON COLUMN invoices.order_id IS '订单ID';
COMMENT ON COLUMN invoices.payment_plan_id IS '关联回款计划';
COMMENT ON COLUMN invoices.invoice_type IS 'special(增值税专票)/common(增值税普票)/electronic(电子发票)';
COMMENT ON COLUMN invoices.amount IS '金额';
COMMENT ON COLUMN invoices.tax_rate IS '税率%';
COMMENT ON COLUMN invoices.tax_amount IS '税金额';
COMMENT ON COLUMN invoices.total_with_tax IS '总计带税';
COMMENT ON COLUMN invoices.buyer_name IS '购方名称';
COMMENT ON COLUMN invoices.buyer_tax_no IS '购方税号';
COMMENT ON COLUMN invoices.buyer_address IS '采购方地址';
COMMENT ON COLUMN invoices.buyer_bank IS '采购方银行';
COMMENT ON COLUMN invoices.buyer_account IS '采购方账户';
COMMENT ON COLUMN invoices.issue_date IS '问题日期';
COMMENT ON COLUMN invoices.status IS 'draft/approved/issued/sent/received/voided/red_flushed';
COMMENT ON COLUMN invoices.applicant_id IS '申请人ID';
COMMENT ON COLUMN invoices.approver_id IS '审批人ID';
COMMENT ON COLUMN invoices.mailing_address IS '邮寄地址';
COMMENT ON COLUMN invoices.tracking_no IS '快递单号';
COMMENT ON COLUMN invoices.remark IS '备注';
COMMENT ON COLUMN invoices.created_at IS '创建时间';
COMMENT ON COLUMN invoices.updated_at IS '更新时间';



-- 回款记录
CREATE TABLE IF NOT EXISTS payment_records (
    id              VARCHAR(64) PRIMARY KEY,
    contract_id     VARCHAR(64) NOT NULL,
    customer_id     VARCHAR(64) NOT NULL,
    payment_plan_id VARCHAR(64),          -- 关联付款计划
    invoice_id      VARCHAR(64),          -- 关联发票
    amount          DECIMAL(14,2) NOT NULL,
    payment_date    DATE NOT NULL,
    payment_method  VARCHAR(32),          -- bank_transfer(银行转账)/check(支票)/cash(现金)/other
    bank_account    VARCHAR(128),         -- 收款账号
    reference_no    VARCHAR(128),         -- 银行流水号
    confirmer_id    VARCHAR(64),          -- 确认人
    confirmed_at    TIMESTAMPTZ,
    status          VARCHAR(32) DEFAULT 'pending', -- pending/confirmed/rejected
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_payment_records_contract ON payment_records(contract_id);

CREATE INDEX IF NOT EXISTS idx_payment_records_customer ON payment_records(customer_id);

CREATE INDEX IF NOT EXISTS idx_payment_records_status ON payment_records(status);

COMMENT ON TABLE payment_records IS '回款记录表（payment_records）';
COMMENT ON COLUMN payment_records.id IS '主键ID';
COMMENT ON COLUMN payment_records.contract_id IS '合同ID';
COMMENT ON COLUMN payment_records.customer_id IS '客户ID';
COMMENT ON COLUMN payment_records.payment_plan_id IS '关联付款计划';
COMMENT ON COLUMN payment_records.invoice_id IS '关联发票';
COMMENT ON COLUMN payment_records.amount IS '金额';
COMMENT ON COLUMN payment_records.payment_date IS '回款日期';
COMMENT ON COLUMN payment_records.payment_method IS 'bank_transfer(银行转账)/check(支票)/cash(现金)/other';
COMMENT ON COLUMN payment_records.bank_account IS '收款账号';
COMMENT ON COLUMN payment_records.reference_no IS '银行流水号';
COMMENT ON COLUMN payment_records.confirmer_id IS '确认人';
COMMENT ON COLUMN payment_records.confirmed_at IS '确认时间';
COMMENT ON COLUMN payment_records.status IS 'pending/confirmed/rejected';
COMMENT ON COLUMN payment_records.remark IS '备注';
COMMENT ON COLUMN payment_records.created_at IS '创建时间';
COMMENT ON COLUMN payment_records.updated_at IS '更新时间';



-- 应收账款
CREATE TABLE IF NOT EXISTS accounts_receivable (
    id              VARCHAR(64) PRIMARY KEY,
    customer_id     VARCHAR(64) NOT NULL,
    contract_id     VARCHAR(64),
    invoice_id      VARCHAR(64),
    original_amount DECIMAL(14,2) NOT NULL, -- 原始应收金额
    received_amount DECIMAL(14,2) DEFAULT 0, -- 已收金额
    balance         DECIMAL(14,2) NOT NULL, -- 余额
    due_date        DATE,                  -- 到期日
    aging_days      INTEGER DEFAULT 0,     -- 账龄天数
    aging_bucket    VARCHAR(16),           -- current(0-30)/31-60/61-90/90+
    status          VARCHAR(32) DEFAULT 'open', -- open/partially_paid/paid/overdue/bad_debt
    collection_actions JSONB,              -- 催收记录数组
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_ar_customer ON accounts_receivable(customer_id);

CREATE INDEX IF NOT EXISTS idx_ar_status ON accounts_receivable(status);

CREATE INDEX IF NOT EXISTS idx_ar_aging ON accounts_receivable(aging_bucket);

COMMENT ON TABLE accounts_receivable IS '应收账款表（accounts_receivable）';
COMMENT ON COLUMN accounts_receivable.id IS '主键ID';
COMMENT ON COLUMN accounts_receivable.customer_id IS '客户ID';
COMMENT ON COLUMN accounts_receivable.contract_id IS '合同ID';
COMMENT ON COLUMN accounts_receivable.invoice_id IS '发票ID';
COMMENT ON COLUMN accounts_receivable.original_amount IS '原始应收金额';
COMMENT ON COLUMN accounts_receivable.received_amount IS '已收金额';
COMMENT ON COLUMN accounts_receivable.balance IS '余额';
COMMENT ON COLUMN accounts_receivable.due_date IS '到期日';
COMMENT ON COLUMN accounts_receivable.aging_days IS '账龄天数';
COMMENT ON COLUMN accounts_receivable.aging_bucket IS 'current(0-30)/31-60/61-90/90+';
COMMENT ON COLUMN accounts_receivable.status IS 'open/partially_paid/paid/overdue/bad_debt';
COMMENT ON COLUMN accounts_receivable.collection_actions IS '催收记录数组';
COMMENT ON COLUMN accounts_receivable.remark IS '备注';
COMMENT ON COLUMN accounts_receivable.created_at IS '创建时间';
COMMENT ON COLUMN accounts_receivable.updated_at IS '更新时间';


-- ============================================================
-- 增量3 新增（sql/13_order_ar_phase9.sql 同步）
-- ============================================================

-- 催收记录
CREATE TABLE IF NOT EXISTS dunning_records (
    id              VARCHAR(64) PRIMARY KEY,
    contract_id     VARCHAR(64) NOT NULL,
    customer_id     VARCHAR(64) NOT NULL,
    payment_plan_id VARCHAR(64),
    ar_id           VARCHAR(64),
    stage           VARCHAR(16) NOT NULL,  -- L1/L2/L3/L4
    method          VARCHAR(32),           -- phone/email/letter/visit/system
    overdue_amount  DECIMAL(14,2),
    overdue_days    INTEGER,
    contact_person  VARCHAR(128),
    content         TEXT,
    result          VARCHAR(32),           -- promised/disputed/unreachable/paid/other
    promised_date   DATE,
    next_step       TEXT,
    operator_id     VARCHAR(64),
    operator_name   VARCHAR(128),
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_dunning_contract ON dunning_records(contract_id);
CREATE INDEX IF NOT EXISTS idx_dunning_customer ON dunning_records(customer_id);
CREATE INDEX IF NOT EXISTS idx_dunning_stage ON dunning_records(stage);

COMMENT ON TABLE dunning_records IS '催收记录表：催收分级/效果跟踪（事项#326-327）（dunning_records）';
COMMENT ON COLUMN dunning_records.id IS '主键ID';
COMMENT ON COLUMN dunning_records.contract_id IS '合同ID';
COMMENT ON COLUMN dunning_records.customer_id IS '客户ID';
COMMENT ON COLUMN dunning_records.payment_plan_id IS '关联回款计划期次ID';
COMMENT ON COLUMN dunning_records.ar_id IS '关联应收记录ID';
COMMENT ON COLUMN dunning_records.stage IS '催收级别 L1启动/L2加急/L3升级管理层/L4疑似坏账';
COMMENT ON COLUMN dunning_records.method IS 'phone(电话)/email(邮件)/letter(函件)/visit(上门)/system(系统自动)';
COMMENT ON COLUMN dunning_records.overdue_amount IS '催收时逾期金额';
COMMENT ON COLUMN dunning_records.overdue_days IS '催收时逾期天数';
COMMENT ON COLUMN dunning_records.contact_person IS '催收联系人';
COMMENT ON COLUMN dunning_records.content IS '催收内容/函件摘要';
COMMENT ON COLUMN dunning_records.result IS 'promised(承诺回款)/disputed(争议)/unreachable(失联)/paid(已回款)/other';
COMMENT ON COLUMN dunning_records.promised_date IS '承诺回款日期';
COMMENT ON COLUMN dunning_records.next_step IS '下一步计划';
COMMENT ON COLUMN dunning_records.operator_id IS '操作人ID';
COMMENT ON COLUMN dunning_records.operator_name IS '操作人姓名';
COMMENT ON COLUMN dunning_records.created_at IS '创建时间';
COMMENT ON COLUMN dunning_records.updated_at IS '更新时间';


-- 对账单
CREATE TABLE IF NOT EXISTS reconciliation_statements (
    id              VARCHAR(64) PRIMARY KEY,
    statement_no    VARCHAR(64) UNIQUE NOT NULL,
    customer_id     VARCHAR(64) NOT NULL,
    contract_id     VARCHAR(64),
    period_start    DATE NOT NULL,
    period_end      DATE NOT NULL,
    system_amount   DECIMAL(14,2) NOT NULL,
    customer_amount DECIMAL(14,2),
    difference      DECIMAL(14,2) DEFAULT 0,
    discrepancies   JSONB,
    status          VARCHAR(32) DEFAULT 'draft', -- draft/sent/confirmed/disputed
    created_by      VARCHAR(64),
    confirmed_by    VARCHAR(64),
    confirmed_at    TIMESTAMPTZ,
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_recon_customer ON reconciliation_statements(customer_id);
CREATE INDEX IF NOT EXISTS idx_recon_status ON reconciliation_statements(status);

COMMENT ON TABLE reconciliation_statements IS '对账单表（事项#333）（reconciliation_statements）';
COMMENT ON COLUMN reconciliation_statements.id IS '主键ID';
COMMENT ON COLUMN reconciliation_statements.statement_no IS '对账单编号';
COMMENT ON COLUMN reconciliation_statements.customer_id IS '客户ID';
COMMENT ON COLUMN reconciliation_statements.contract_id IS '合同ID（可选，按合同对账）';
COMMENT ON COLUMN reconciliation_statements.period_start IS '对账期间开始';
COMMENT ON COLUMN reconciliation_statements.period_end IS '对账期间结束';
COMMENT ON COLUMN reconciliation_statements.system_amount IS '系统应收余额';
COMMENT ON COLUMN reconciliation_statements.customer_amount IS '客户确认金额';
COMMENT ON COLUMN reconciliation_statements.difference IS '差异金额';
COMMENT ON COLUMN reconciliation_statements.discrepancies IS '差异明细数组';
COMMENT ON COLUMN reconciliation_statements.status IS 'draft/sent/confirmed/disputed';
COMMENT ON COLUMN reconciliation_statements.created_by IS '创建人ID';
COMMENT ON COLUMN reconciliation_statements.confirmed_by IS '确认人ID';
COMMENT ON COLUMN reconciliation_statements.confirmed_at IS '确认时间';
COMMENT ON COLUMN reconciliation_statements.remark IS '备注';
COMMENT ON COLUMN reconciliation_statements.created_at IS '创建时间';
COMMENT ON COLUMN reconciliation_statements.updated_at IS '更新时间';


-- 坏账台账与计提
CREATE TABLE IF NOT EXISTS bad_debts (
    id              VARCHAR(64) PRIMARY KEY,
    ar_id           VARCHAR(64),
    contract_id     VARCHAR(64) NOT NULL,
    customer_id     VARCHAR(64) NOT NULL,
    amount          DECIMAL(14,2) NOT NULL,
    reason          TEXT,
    evidence        JSONB,
    provision_ratio DECIMAL(5,2) DEFAULT 0,
    provision_amount DECIMAL(14,2) DEFAULT 0,
    status          VARCHAR(32) DEFAULT 'draft', -- draft/submitted/approved/rejected/written_off
    applicant_id    VARCHAR(64),
    approver_id     VARCHAR(64),
    approved_at     TIMESTAMPTZ,
    recovery_records JSONB,
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bad_debts_customer ON bad_debts(customer_id);
CREATE INDEX IF NOT EXISTS idx_bad_debts_status ON bad_debts(status);

COMMENT ON TABLE bad_debts IS '坏账台账表：评估/审批/计提/追索（事项#328/#334）（bad_debts）';
COMMENT ON COLUMN bad_debts.id IS '主键ID';
COMMENT ON COLUMN bad_debts.ar_id IS '关联应收记录ID';
COMMENT ON COLUMN bad_debts.contract_id IS '合同ID';
COMMENT ON COLUMN bad_debts.customer_id IS '客户ID';
COMMENT ON COLUMN bad_debts.amount IS '坏账金额';
COMMENT ON COLUMN bad_debts.reason IS '坏账原因';
COMMENT ON COLUMN bad_debts.evidence IS '证据材料JSONB';
COMMENT ON COLUMN bad_debts.provision_ratio IS '计提比例%（账龄比例法）';
COMMENT ON COLUMN bad_debts.provision_amount IS '计提金额';
COMMENT ON COLUMN bad_debts.status IS 'draft/submitted/approved/rejected/written_off';
COMMENT ON COLUMN bad_debts.applicant_id IS '申请人ID';
COMMENT ON COLUMN bad_debts.approver_id IS '审批人ID';
COMMENT ON COLUMN bad_debts.approved_at IS '审批时间';
COMMENT ON COLUMN bad_debts.recovery_records IS '追索记录数组';
COMMENT ON COLUMN bad_debts.remark IS '备注';
COMMENT ON COLUMN bad_debts.created_at IS '创建时间';
COMMENT ON COLUMN bad_debts.updated_at IS '更新时间';


-- 客户开票信息库
CREATE TABLE IF NOT EXISTS customer_invoice_profiles (
    id              VARCHAR(64) PRIMARY KEY,
    customer_id     VARCHAR(64) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    tax_no          VARCHAR(64),
    bank            VARCHAR(256),
    account         VARCHAR(64),
    address         VARCHAR(512),
    phone           VARCHAR(64),
    is_default      BOOLEAN DEFAULT FALSE,
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_invoice_profiles_customer ON customer_invoice_profiles(customer_id);

COMMENT ON TABLE customer_invoice_profiles IS '客户开票信息库（事项#313）（customer_invoice_profiles）';
COMMENT ON COLUMN customer_invoice_profiles.id IS '主键ID';
COMMENT ON COLUMN customer_invoice_profiles.customer_id IS '客户ID';
COMMENT ON COLUMN customer_invoice_profiles.title IS '发票抬头';
COMMENT ON COLUMN customer_invoice_profiles.tax_no IS '税号';
COMMENT ON COLUMN customer_invoice_profiles.bank IS '开户银行';
COMMENT ON COLUMN customer_invoice_profiles.account IS '银行账号';
COMMENT ON COLUMN customer_invoice_profiles.address IS '注册地址';
COMMENT ON COLUMN customer_invoice_profiles.phone IS '注册电话';
COMMENT ON COLUMN customer_invoice_profiles.is_default IS '是否默认开票信息';
COMMENT ON COLUMN customer_invoice_profiles.remark IS '备注';
COMMENT ON COLUMN customer_invoice_profiles.created_at IS '创建时间';
COMMENT ON COLUMN customer_invoice_profiles.updated_at IS '更新时间';


-- 坏账准备计提台账（事项#328）
CREATE TABLE IF NOT EXISTS bad_debt_provisions (
    id               VARCHAR(64) PRIMARY KEY,
    period           VARCHAR(16) NOT NULL,            -- YYYY-MM
    customer_id      VARCHAR(64) NOT NULL,
    customer_name    VARCHAR(256),
    aging_bucket     VARCHAR(32),                     -- current/d31_60/d61_90/d91_180/d180_plus
    provision_ratio  DECIMAL(5,2),
    provision_amount DECIMAL(14,2),
    total_ar_amount  DECIMAL(14,2),
    status           VARCHAR(32) DEFAULT 'draft',     -- draft/submitted/approved
    approved_by      VARCHAR(64),
    approved_at      VARCHAR(32),
    remark           TEXT,
    created_at       VARCHAR(32),
    updated_at       VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_bad_debt_provisions_period ON bad_debt_provisions(period);
CREATE INDEX IF NOT EXISTS idx_bad_debt_provisions_customer ON bad_debt_provisions(customer_id);
CREATE INDEX IF NOT EXISTS idx_bad_debt_provisions_status ON bad_debt_provisions(status);

COMMENT ON TABLE bad_debt_provisions IS '坏账准备计提台账：账龄比例法批量计提+审批（事项#328）';
COMMENT ON COLUMN bad_debt_provisions.id IS '主键ID';
COMMENT ON COLUMN bad_debt_provisions.period IS '计提期间 YYYY-MM';
COMMENT ON COLUMN bad_debt_provisions.customer_id IS '客户ID';
COMMENT ON COLUMN bad_debt_provisions.aging_bucket IS '账龄桶';
COMMENT ON COLUMN bad_debt_provisions.provision_ratio IS '计提比例%';
COMMENT ON COLUMN bad_debt_provisions.provision_amount IS '计提金额';
COMMENT ON COLUMN bad_debt_provisions.status IS 'draft/submitted/approved';
COMMENT ON COLUMN bad_debt_provisions.approved_by IS '审批人ID';
COMMENT ON COLUMN bad_debt_provisions.approved_at IS '审批时间';

-- 订单发货清单（订单签收/发货子项）
CREATE TABLE IF NOT EXISTS shipping_items (
    id           VARCHAR(64) PRIMARY KEY,
    order_id     VARCHAR(64) NOT NULL,
    product_name VARCHAR(256) NOT NULL,
    quantity     DECIMAL(10,2) NOT NULL,
    shipped_at   VARCHAR(32),
    delivered_at VARCHAR(32),
    status       VARCHAR(16) DEFAULT 'pending',      -- pending/shipped/delivered
    created_at   VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_shipping_items_order ON shipping_items(order_id);

COMMENT ON TABLE shipping_items IS '订单发货清单：签收/发货子项（shipping_items）';
COMMENT ON COLUMN shipping_items.order_id IS '订单ID';
COMMENT ON COLUMN shipping_items.product_name IS '产品名称';
COMMENT ON COLUMN shipping_items.quantity IS '数量';
COMMENT ON COLUMN shipping_items.status IS 'pending/shipped/delivered';


