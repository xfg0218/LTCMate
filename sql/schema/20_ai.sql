-- ============================================================
-- AI 能力基础层（20_ai）
-- ai_providers / ai_tasks
-- 表数量: 2
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- P1: AI 能力集成基础层
-- ============================================================

-- ai_providers AI服务配置表
CREATE TABLE IF NOT EXISTS ai_providers (
    id              VARCHAR(64) PRIMARY KEY,
    name            VARCHAR(128) NOT NULL,
    provider        VARCHAR(32) NOT NULL,
    api_key         VARCHAR(512) NOT NULL,
    base_url        VARCHAR(256),
    model           VARCHAR(64),
    max_tokens      INT DEFAULT 4096,
    priority        INT DEFAULT 0,
    is_default      BOOLEAN DEFAULT FALSE,
    status          VARCHAR(16) DEFAULT 'active',
    quota_limit     INT DEFAULT 1000,
    quota_used      INT DEFAULT 0,
    quota_reset_at  TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ai_providers_provider ON ai_providers(provider);

CREATE INDEX IF NOT EXISTS idx_ai_providers_status ON ai_providers(status);

COMMENT ON TABLE ai_providers IS 'AI 能力提供方配置表（ai_providers）';
COMMENT ON COLUMN ai_providers.id IS '主键ID';
COMMENT ON COLUMN ai_providers.name IS '显示名: DeepSeek / 通义千问 / Kimi';
COMMENT ON COLUMN ai_providers.provider IS 'deepseek / qwen / kimi / hunyuan';
COMMENT ON COLUMN ai_providers.api_key IS 'API密钥';
COMMENT ON COLUMN ai_providers.base_url IS '自定义端点';
COMMENT ON COLUMN ai_providers.model IS '默认模型: deepseek-chat / qwen-plus / moonshot-v1';
COMMENT ON COLUMN ai_providers.is_default IS '是否默认';
COMMENT ON COLUMN ai_providers.status IS 'active/disabled';
COMMENT ON COLUMN ai_providers.quota_reset_at IS '配额重置时间';
COMMENT ON COLUMN ai_providers.created_at IS '创建时间';
COMMENT ON COLUMN ai_providers.updated_at IS '更新时间';
COMMENT ON COLUMN ai_providers.max_tokens IS '最大输出 token';
COMMENT ON COLUMN ai_providers.priority IS '优先级，数值越大越优先';
COMMENT ON COLUMN ai_providers.quota_limit IS '每日配额上限';
COMMENT ON COLUMN ai_providers.quota_used IS '当日已用配额';



-- ai_tasks AI异步任务表
CREATE TABLE IF NOT EXISTS ai_tasks (
    id              VARCHAR(64) PRIMARY KEY,
    task_type       VARCHAR(32) NOT NULL,
    title           VARCHAR(256),
    provider_id     VARCHAR(64),
    provider        VARCHAR(32),
    model           VARCHAR(64),
    prompt          TEXT,
    system_prompt   TEXT,
    input_data      JSONB DEFAULT '{}',
    output_data     JSONB DEFAULT '{}',
    status          VARCHAR(16) DEFAULT 'pending',
    tokens_used     INT DEFAULT 0,
    duration_ms     INT DEFAULT 0,
    error_message   VARCHAR(1024),
    resource_id     VARCHAR(64),
    resource_type   VARCHAR(32),
    created_by      VARCHAR(64),
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    completed_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_ai_tasks_type ON ai_tasks(task_type);

CREATE INDEX IF NOT EXISTS idx_ai_tasks_status ON ai_tasks(status);

CREATE INDEX IF NOT EXISTS idx_ai_tasks_resource ON ai_tasks(resource_id);

COMMENT ON TABLE ai_tasks IS 'AI 任务记录表（ai_tasks）';
COMMENT ON COLUMN ai_tasks.id IS '主键ID';
COMMENT ON COLUMN ai_tasks.task_type IS 'bid_gen/report_gen/contract_review/risk_predict/knowledge_qa';
COMMENT ON COLUMN ai_tasks.title IS '标题';
COMMENT ON COLUMN ai_tasks.provider_id IS '提供方ID';
COMMENT ON COLUMN ai_tasks.provider IS '提供方';
COMMENT ON COLUMN ai_tasks.model IS '模型';
COMMENT ON COLUMN ai_tasks.prompt IS '提示词';
COMMENT ON COLUMN ai_tasks.system_prompt IS '系统提示词';
COMMENT ON COLUMN ai_tasks.input_data IS '输入数据JSON';
COMMENT ON COLUMN ai_tasks.output_data IS '输出结果JSON';
COMMENT ON COLUMN ai_tasks.status IS 'pending/processing/completed/failed';
COMMENT ON COLUMN ai_tasks.error_message IS '错误信息';
COMMENT ON COLUMN ai_tasks.resource_id IS '关联业务对象';
COMMENT ON COLUMN ai_tasks.resource_type IS 'project/contract/opportunity';
COMMENT ON COLUMN ai_tasks.created_by IS '创建人';
COMMENT ON COLUMN ai_tasks.created_at IS '创建时间';
COMMENT ON COLUMN ai_tasks.completed_at IS '完成时间';
COMMENT ON COLUMN ai_tasks.tokens_used IS '消耗token数';
COMMENT ON COLUMN ai_tasks.duration_ms IS '执行耗时(ms)';


