-- ============================================================
-- 通知与消息（02_notification）
-- notifications / notification_templates / notification_rules / notification_preferences
-- 表数量: 4
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- P3: 通知与消息系统
-- ============================================================

-- notifications 通知表
CREATE TABLE IF NOT EXISTS notifications (
    id              VARCHAR(64) PRIMARY KEY,
    user_id         VARCHAR(64) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    content         TEXT,
    category        VARCHAR(32),
    priority        VARCHAR(16) DEFAULT 'P2',
    channel         VARCHAR(32) DEFAULT 'in_app',
    is_read         BOOLEAN DEFAULT FALSE,
    read_at         TIMESTAMPTZ,
    action_url      VARCHAR(512),
    action_label    VARCHAR(64),
    resource_id     VARCHAR(64),
    resource_type   VARCHAR(32),
    template_id     VARCHAR(64),
    expire_at       TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notif_user ON notifications(user_id);

CREATE INDEX IF NOT EXISTS idx_notif_category ON notifications(category);

CREATE INDEX IF NOT EXISTS idx_notif_read ON notifications(user_id, is_read);

CREATE INDEX IF NOT EXISTS idx_notif_created ON notifications(created_at);

COMMENT ON TABLE notifications IS '站内通知消息表：待办提醒/审批/系统通知（notifications）';
COMMENT ON COLUMN notifications.id IS '主键ID';
COMMENT ON COLUMN notifications.user_id IS '用户ID';
COMMENT ON COLUMN notifications.title IS '标题';
COMMENT ON COLUMN notifications.content IS '内容';
COMMENT ON COLUMN notifications.category IS 'task/approval/risk/meeting/system/alert';
COMMENT ON COLUMN notifications.priority IS 'P0紧急/P1重要/P2常规/P3资讯';
COMMENT ON COLUMN notifications.channel IS 'in_app/email/sms/im';
COMMENT ON COLUMN notifications.is_read IS '是否已读';
COMMENT ON COLUMN notifications.read_at IS '已读时间';
COMMENT ON COLUMN notifications.action_url IS '点击跳转链接';
COMMENT ON COLUMN notifications.action_label IS '按钮文字："去审批""查看详情"';
COMMENT ON COLUMN notifications.resource_id IS '资源ID';
COMMENT ON COLUMN notifications.resource_type IS '资源类型';
COMMENT ON COLUMN notifications.template_id IS '使用的消息模板ID';
COMMENT ON COLUMN notifications.expire_at IS '过期时间';
COMMENT ON COLUMN notifications.created_at IS '创建时间';



-- notification_templates 消息模板表
CREATE TABLE IF NOT EXISTS notification_templates (
    id              VARCHAR(64) PRIMARY KEY,
    name            VARCHAR(128) NOT NULL,
    code            VARCHAR(64) UNIQUE NOT NULL,
    category        VARCHAR(32),
    title           VARCHAR(256),
    content         TEXT,
    channels        JSONB DEFAULT '["in_app"]',
    priority        VARCHAR(16) DEFAULT 'P2',
    is_system       BOOLEAN DEFAULT FALSE,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notif_tpl_code ON notification_templates(code);

CREATE INDEX IF NOT EXISTS idx_notif_tpl_category ON notification_templates(category);

COMMENT ON TABLE notification_templates IS '通知模板表：消息文案模板（notification_templates）';
COMMENT ON COLUMN notification_templates.id IS '主键ID';
COMMENT ON COLUMN notification_templates.name IS '名称';
COMMENT ON COLUMN notification_templates.code IS 'task_remind/approval_notify/risk_alert';
COMMENT ON COLUMN notification_templates.category IS '分类';
COMMENT ON COLUMN notification_templates.title IS '支持 {{.projectName}} 变量';
COMMENT ON COLUMN notification_templates.content IS '支持模板变量';
COMMENT ON COLUMN notification_templates.channels IS '渠道列表(JSON)';
COMMENT ON COLUMN notification_templates.priority IS '优先级';
COMMENT ON COLUMN notification_templates.is_system IS '是否系统';
COMMENT ON COLUMN notification_templates.created_at IS '创建时间';
COMMENT ON COLUMN notification_templates.updated_at IS '更新时间';



-- notification_rules 通知规则表
CREATE TABLE IF NOT EXISTS notification_rules (
    id              VARCHAR(64) PRIMARY KEY,
    name            VARCHAR(128) NOT NULL,
    event_type      VARCHAR(32) NOT NULL,
    description     TEXT,
    template_id     VARCHAR(64),
    target_roles    JSONB DEFAULT '[]',
    channels        JSONB DEFAULT '["in_app"]',
    delay_minutes   INT DEFAULT 0,
    is_active       BOOLEAN DEFAULT TRUE,
    priority        VARCHAR(16) DEFAULT 'P2',
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notif_rule_event ON notification_rules(event_type);

CREATE INDEX IF NOT EXISTS idx_notif_rule_active ON notification_rules(is_active);

COMMENT ON TABLE notification_rules IS '通知规则表：事件到通知的路由规则（notification_rules）';
COMMENT ON COLUMN notification_rules.id IS '主键ID';
COMMENT ON COLUMN notification_rules.name IS '名称';
COMMENT ON COLUMN notification_rules.event_type IS 'task_overdue/stage_change/approval_request/risk_new/meeting_today';
COMMENT ON COLUMN notification_rules.description IS '描述';
COMMENT ON COLUMN notification_rules.template_id IS '关联模板';
COMMENT ON COLUMN notification_rules.target_roles IS '目标角色';
COMMENT ON COLUMN notification_rules.channels IS '渠道列表(JSON)';
COMMENT ON COLUMN notification_rules.is_active IS '是否有效';
COMMENT ON COLUMN notification_rules.priority IS '优先级';
COMMENT ON COLUMN notification_rules.created_at IS '创建时间';
COMMENT ON COLUMN notification_rules.updated_at IS '更新时间';
COMMENT ON COLUMN notification_rules.delay_minutes IS '延迟发送（分钟），0=立即';



-- notification_preferences 用户通知偏好表
CREATE TABLE IF NOT EXISTS notification_preferences (
    id               VARCHAR(64) PRIMARY KEY,
    user_id          VARCHAR(64) UNIQUE NOT NULL,
    enable_p0        BOOLEAN DEFAULT TRUE,
    enable_p1        BOOLEAN DEFAULT TRUE,
    enable_p2        BOOLEAN DEFAULT TRUE,
    enable_p3        BOOLEAN DEFAULT FALSE,
    dnd_enabled      BOOLEAN DEFAULT FALSE,
    dnd_start_hour   INTEGER DEFAULT 22,
    dnd_end_hour     INTEGER DEFAULT 8,
    dnd_allow_p0     BOOLEAN DEFAULT TRUE,
    digest_enabled   BOOLEAN DEFAULT TRUE,
    digest_hour      INTEGER DEFAULT 9,
    muted_categories JSONB DEFAULT '[]',
    created_at       VARCHAR(32),
    updated_at       VARCHAR(32)
);

CREATE INDEX IF NOT EXISTS idx_notif_pref_user ON notification_preferences(user_id);

COMMENT ON TABLE notification_preferences IS '用户通知偏好表：开关/静音分类/免打扰（notification_preferences）';
COMMENT ON COLUMN notification_preferences.id IS '主键ID';
COMMENT ON COLUMN notification_preferences.user_id IS '每个用户一条';
COMMENT ON COLUMN notification_preferences.enable_p0 IS '接收 P0 紧急';
COMMENT ON COLUMN notification_preferences.enable_p1 IS '接收 P1 重要';
COMMENT ON COLUMN notification_preferences.enable_p2 IS '接收 P2 常规';
COMMENT ON COLUMN notification_preferences.enable_p3 IS '接收 P3 资讯';
COMMENT ON COLUMN notification_preferences.dnd_enabled IS '免打扰开关';
COMMENT ON COLUMN notification_preferences.dnd_start_hour IS '免打扰开始（小时）';
COMMENT ON COLUMN notification_preferences.dnd_end_hour IS '免打扰结束（小时）';
COMMENT ON COLUMN notification_preferences.dnd_allow_p0 IS '免打扰时仍接收 P0';
COMMENT ON COLUMN notification_preferences.digest_enabled IS '每日摘要';
COMMENT ON COLUMN notification_preferences.digest_hour IS '摘要发送时间（小时）';
COMMENT ON COLUMN notification_preferences.muted_categories IS '静音分类列表(JSON)';
COMMENT ON COLUMN notification_preferences.created_at IS '创建时间';
COMMENT ON COLUMN notification_preferences.updated_at IS '更新时间';


