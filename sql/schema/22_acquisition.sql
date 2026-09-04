-- ============================================================
-- 获客闭环（22_acquisition）增量6
-- message_channels / message_deliveries / ab_tests / winback_plans
-- 表数量: 4
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================

-- 消息渠道配置（网关基座）
CREATE TABLE IF NOT EXISTS message_channels (
    id          VARCHAR(64) PRIMARY KEY,
    channel     VARCHAR(16) UNIQUE NOT NULL,  -- sms(短信)/email(邮件)/wechat(微信)
    provider    VARCHAR(32) DEFAULT 'log',    -- log(模拟网关)/aliyun_sms/smtp/wecom …可插拔
    enabled     BOOLEAN DEFAULT TRUE,
    config      JSONB DEFAULT '{}',           -- provider 专属配置
    remark      TEXT,
    created_at  VARCHAR(32),
    updated_at  VARCHAR(32)
);

COMMENT ON TABLE message_channels IS '消息渠道配置表：短信/邮件/微信网关可插拔配置（message_channels）';
COMMENT ON COLUMN message_channels.id IS '主键ID';
COMMENT ON COLUMN message_channels.channel IS '渠道：sms短信/email邮件/wechat微信';
COMMENT ON COLUMN message_channels.provider IS '服务商：log模拟网关（默认）/aliyun_sms/smtp/wecom 等可插拔实现';
COMMENT ON COLUMN message_channels.enabled IS '是否启用（未启用则培育触达降级为站内通知）';
COMMENT ON COLUMN message_channels.config IS '服务商专属配置(JSON)';
COMMENT ON COLUMN message_channels.remark IS '备注';
COMMENT ON COLUMN message_channels.created_at IS '创建时间';
COMMENT ON COLUMN message_channels.updated_at IS '更新时间';

-- 消息送达记录
CREATE TABLE IF NOT EXISTS message_deliveries (
    id            VARCHAR(64) PRIMARY KEY,
    channel       VARCHAR(16) NOT NULL,
    provider      VARCHAR(32),
    to_addr       VARCHAR(256) NOT NULL,
    subject       VARCHAR(256),
    content       TEXT,
    status        VARCHAR(16) DEFAULT 'pending', -- pending/sent/delivered/failed
    error         TEXT,
    resource_type VARCHAR(32),
    resource_id   VARCHAR(64),
    lead_id       VARCHAR(64),
    ab_test_id    VARCHAR(64),
    ab_variant    VARCHAR(1),
    sent_at       VARCHAR(32),
    created_at    VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_msg_del_channel ON message_deliveries(channel);
CREATE INDEX IF NOT EXISTS idx_msg_del_status ON message_deliveries(status);
CREATE INDEX IF NOT EXISTS idx_msg_del_lead ON message_deliveries(lead_id);
CREATE INDEX IF NOT EXISTS idx_msg_del_ab ON message_deliveries(ab_test_id);

COMMENT ON TABLE message_deliveries IS '消息送达记录表：短信/邮件/微信触达与送达状态追踪（message_deliveries）';
COMMENT ON COLUMN message_deliveries.id IS '主键ID';
COMMENT ON COLUMN message_deliveries.channel IS '渠道：sms/email/wechat';
COMMENT ON COLUMN message_deliveries.provider IS '发送服务商';
COMMENT ON COLUMN message_deliveries.to_addr IS '接收地址：手机号/邮箱/openid';
COMMENT ON COLUMN message_deliveries.subject IS '主题（邮件）';
COMMENT ON COLUMN message_deliveries.content IS '消息内容';
COMMENT ON COLUMN message_deliveries.status IS 'pending/sent/delivered/failed';
COMMENT ON COLUMN message_deliveries.error IS '失败原因';
COMMENT ON COLUMN message_deliveries.resource_type IS '关联资源类型：lead/nurture_execution/campaign/ab_test';
COMMENT ON COLUMN message_deliveries.resource_id IS '关联资源ID';
COMMENT ON COLUMN message_deliveries.lead_id IS '关联线索ID';
COMMENT ON COLUMN message_deliveries.ab_test_id IS '关联A/B测试ID';
COMMENT ON COLUMN message_deliveries.ab_variant IS 'A/B分组：a/b';
COMMENT ON COLUMN message_deliveries.sent_at IS '发送时间';
COMMENT ON COLUMN message_deliveries.created_at IS '创建时间';

-- A/B 测试
CREATE TABLE IF NOT EXISTS ab_tests (
    id          VARCHAR(64) PRIMARY KEY,
    name        VARCHAR(256) NOT NULL,
    channel     VARCHAR(16),
    subject_a   VARCHAR(256),
    content_a   TEXT,
    subject_b   VARCHAR(256),
    content_b   TEXT,
    split_pct   INTEGER DEFAULT 50,
    status      VARCHAR(16) DEFAULT 'running', -- running/stopped
    created_by  VARCHAR(64),
    created_at  VARCHAR(32),
    updated_at  VARCHAR(32)
);

COMMENT ON TABLE ab_tests IS 'A/B测试表：培育触达文案分组实验（ab_tests）';
COMMENT ON COLUMN ab_tests.id IS '主键ID';
COMMENT ON COLUMN ab_tests.name IS '实验名称';
COMMENT ON COLUMN ab_tests.channel IS '实验渠道：sms/email/wechat';
COMMENT ON COLUMN ab_tests.subject_a IS 'A组主题';
COMMENT ON COLUMN ab_tests.content_a IS 'A组文案';
COMMENT ON COLUMN ab_tests.subject_b IS 'B组主题';
COMMENT ON COLUMN ab_tests.content_b IS 'B组文案';
COMMENT ON COLUMN ab_tests.split_pct IS 'A组流量百分比(0-100)';
COMMENT ON COLUMN ab_tests.status IS 'running/stopped';
COMMENT ON COLUMN ab_tests.created_by IS '创建人ID';
COMMENT ON COLUMN ab_tests.created_at IS '创建时间';
COMMENT ON COLUMN ab_tests.updated_at IS '更新时间';

-- 客户赢回计划
CREATE TABLE IF NOT EXISTS winback_plans (
    id          VARCHAR(64) PRIMARY KEY,
    customer_id VARCHAR(64) NOT NULL,
    plan_name   VARCHAR(256) NOT NULL,
    strategy    TEXT,
    status      VARCHAR(16) DEFAULT 'open', -- open/in_progress/won/lost/cancelled
    owner_id    VARCHAR(64),
    start_date  VARCHAR(32),
    won_date    VARCHAR(32),
    notes       TEXT,
    created_at  VARCHAR(32),
    updated_at  VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_winback_customer ON winback_plans(customer_id);
CREATE INDEX IF NOT EXISTS idx_winback_status ON winback_plans(status);

COMMENT ON TABLE winback_plans IS '客户赢回计划表：流失/衰退客户赢回策略与执行跟踪（winback_plans）';
COMMENT ON COLUMN winback_plans.id IS '主键ID';
COMMENT ON COLUMN winback_plans.customer_id IS '客户ID';
COMMENT ON COLUMN winback_plans.plan_name IS '赢回计划名称';
COMMENT ON COLUMN winback_plans.strategy IS '赢回策略';
COMMENT ON COLUMN winback_plans.status IS 'open/in_progress/won(赢回成功)/lost/cancelled';
COMMENT ON COLUMN winback_plans.owner_id IS '负责人ID';
COMMENT ON COLUMN winback_plans.start_date IS '开始日期';
COMMENT ON COLUMN winback_plans.won_date IS '赢回成功日期';
COMMENT ON COLUMN winback_plans.notes IS '备注';
COMMENT ON COLUMN winback_plans.created_at IS '创建时间';
COMMENT ON COLUMN winback_plans.updated_at IS '更新时间';
