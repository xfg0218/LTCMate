-- ============================================================
-- 知识库与经验（15_knowledge）
-- knowledge_base_articles / document_templates / case_studies / lessons_learned / performance_reviews
-- 表数量: 5
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- 知识库
CREATE TABLE IF NOT EXISTS knowledge_base_articles (
    id              VARCHAR(64) PRIMARY KEY,
    title           VARCHAR(256) NOT NULL,
    category        VARCHAR(64),          -- faq(常见问题)/troubleshooting(故障排查)/guide(操作指南)/best_practice(最佳实践)/case_study(案例)
    content         TEXT NOT NULL,
    tags            JSONB,                -- 标签数组
    related_product VARCHAR(256),         -- 关联产品
    related_ticket_ids JSONB,             -- 关联工单
    author_id       VARCHAR(64),
    view_count      INTEGER DEFAULT 0,
    helpful_count   INTEGER DEFAULT 0,
    unhelpful_count INTEGER DEFAULT 0,
    status          VARCHAR(32) DEFAULT 'draft', -- draft/published/archived
    published_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_kb_category ON knowledge_base_articles(category);

CREATE INDEX IF NOT EXISTS idx_kb_status ON knowledge_base_articles(status);

COMMENT ON TABLE knowledge_base_articles IS '知识库文章表（knowledge_base_articles）';
COMMENT ON COLUMN knowledge_base_articles.id IS '主键ID';
COMMENT ON COLUMN knowledge_base_articles.title IS '标题';
COMMENT ON COLUMN knowledge_base_articles.category IS 'faq(常见问题)/troubleshooting(故障排查)/guide(操作指南)/best_practice(最佳实践)/case_study(案例)';
COMMENT ON COLUMN knowledge_base_articles.content IS '内容';
COMMENT ON COLUMN knowledge_base_articles.tags IS '标签数组';
COMMENT ON COLUMN knowledge_base_articles.related_product IS '关联产品';
COMMENT ON COLUMN knowledge_base_articles.related_ticket_ids IS '关联工单';
COMMENT ON COLUMN knowledge_base_articles.author_id IS '作者ID';
COMMENT ON COLUMN knowledge_base_articles.view_count IS '视图计数';
COMMENT ON COLUMN knowledge_base_articles.helpful_count IS '有帮助计数';
COMMENT ON COLUMN knowledge_base_articles.unhelpful_count IS '无帮助计数';
COMMENT ON COLUMN knowledge_base_articles.status IS 'draft/published/archived';
COMMENT ON COLUMN knowledge_base_articles.published_at IS '已发布时间';
COMMENT ON COLUMN knowledge_base_articles.created_at IS '创建时间';
COMMENT ON COLUMN knowledge_base_articles.updated_at IS '更新时间';



-- document_templates 文档模板表
CREATE TABLE IF NOT EXISTS document_templates (
    id                  VARCHAR(64) PRIMARY KEY,
    name                VARCHAR(256) NOT NULL,
    doc_category        VARCHAR(64) NOT NULL,
    description         TEXT,
    content_template    TEXT,
    file_template_url   VARCHAR(512),
    tags                JSONB DEFAULT '[]',
    usage_count         INT DEFAULT 0,
    is_builtin          BOOLEAN DEFAULT FALSE,
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    updated_at          TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_doc_template_category ON document_templates(doc_category);

COMMENT ON TABLE document_templates IS '文档模板表（document_templates）';
COMMENT ON COLUMN document_templates.id IS '主键ID';
COMMENT ON COLUMN document_templates.name IS '名称';
COMMENT ON COLUMN document_templates.doc_category IS '文档分类';
COMMENT ON COLUMN document_templates.description IS '描述';
COMMENT ON COLUMN document_templates.content_template IS '内容模板(Markdown)';
COMMENT ON COLUMN document_templates.file_template_url IS '文件模板下载URL';
COMMENT ON COLUMN document_templates.tags IS '标签列表(JSON)';
COMMENT ON COLUMN document_templates.is_builtin IS '系统内置模板';
COMMENT ON COLUMN document_templates.created_at IS '创建时间';
COMMENT ON COLUMN document_templates.updated_at IS '更新时间';
COMMENT ON COLUMN document_templates.usage_count IS '使用次数';



-- ============================================================
-- 批F：知识库增强
-- ============================================================

-- case_studies 案例库表
CREATE TABLE IF NOT EXISTS case_studies (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64),
    title           VARCHAR(256) NOT NULL,
    category        VARCHAR(64) NOT NULL,
    industry        VARCHAR(64),
    tags            JSONB DEFAULT '[]',
    background      TEXT,
    challenge       TEXT,
    solution        TEXT,
    result          TEXT,
    key_learnings   TEXT,
    applicable_scopes TEXT,
    rating          INT DEFAULT 0,
    author_id       VARCHAR(64),
    status          VARCHAR(32) DEFAULT 'draft',
    authorization_status VARCHAR(16) DEFAULT 'none',
    authorized_at   VARCHAR(32),
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_case_study_project ON case_studies(project_id);

CREATE INDEX IF NOT EXISTS idx_case_study_category ON case_studies(category);

CREATE INDEX IF NOT EXISTS idx_case_study_industry ON case_studies(industry);

CREATE INDEX IF NOT EXISTS idx_case_study_status ON case_studies(status);

COMMENT ON TABLE case_studies IS '案例库表：项目案例复盘（case_studies）';
COMMENT ON COLUMN case_studies.id IS '主键ID';
COMMENT ON COLUMN case_studies.project_id IS '项目ID';
COMMENT ON COLUMN case_studies.title IS '标题';
COMMENT ON COLUMN case_studies.category IS 'success/failure/lesson/innovation';
COMMENT ON COLUMN case_studies.industry IS '行业';
COMMENT ON COLUMN case_studies.tags IS '标签列表(JSON)';
COMMENT ON COLUMN case_studies.background IS '项目背景';
COMMENT ON COLUMN case_studies.challenge IS '挑战与问题';
COMMENT ON COLUMN case_studies.solution IS '解决方案';
COMMENT ON COLUMN case_studies.result IS '结果与成效';
COMMENT ON COLUMN case_studies.key_learnings IS '关键经验教训';
COMMENT ON COLUMN case_studies.applicable_scopes IS '适用场景';
COMMENT ON COLUMN case_studies.author_id IS '作者ID';
COMMENT ON COLUMN case_studies.status IS 'draft/published/archived';
COMMENT ON COLUMN case_studies.authorization_status IS '客户授权状态：none未申请/pending申请中/authorized已授权/rejected被拒绝（增量5 #456/#484）';
COMMENT ON COLUMN case_studies.authorized_at IS '客户授权时间';
COMMENT ON COLUMN case_studies.created_at IS '创建时间';
COMMENT ON COLUMN case_studies.updated_at IS '更新时间';
COMMENT ON COLUMN case_studies.rating IS '评分';



-- lessons_learned 经验教训表
CREATE TABLE IF NOT EXISTS lessons_learned (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL,
    category        VARCHAR(64) NOT NULL,
    type            VARCHAR(16) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    description     TEXT,
    root_cause      TEXT,
    impact          TEXT,
    recommendation  TEXT,
    action_taken    TEXT,
    related_risks   JSONB DEFAULT '[]',
    related_issues  JSONB DEFAULT '[]',
    phase           VARCHAR(32),
    recorded_by     VARCHAR(64),
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_lessons_project ON lessons_learned(project_id);

CREATE INDEX IF NOT EXISTS idx_lessons_category ON lessons_learned(category);

CREATE INDEX IF NOT EXISTS idx_lessons_type ON lessons_learned(type);

COMMENT ON TABLE lessons_learned IS '经验教训表（lessons_learned）';
COMMENT ON COLUMN lessons_learned.id IS '主键ID';
COMMENT ON COLUMN lessons_learned.project_id IS '项目ID';
COMMENT ON COLUMN lessons_learned.category IS 'technical/management/process/communication/quality';
COMMENT ON COLUMN lessons_learned.type IS 'positive/negative';
COMMENT ON COLUMN lessons_learned.title IS '标题';
COMMENT ON COLUMN lessons_learned.description IS '具体情况';
COMMENT ON COLUMN lessons_learned.root_cause IS '根本原因';
COMMENT ON COLUMN lessons_learned.impact IS '影响';
COMMENT ON COLUMN lessons_learned.recommendation IS '改进建议';
COMMENT ON COLUMN lessons_learned.action_taken IS '已采取行动';
COMMENT ON COLUMN lessons_learned.related_risks IS '相关风险';
COMMENT ON COLUMN lessons_learned.related_issues IS '相关问题';
COMMENT ON COLUMN lessons_learned.phase IS '发生阶段';
COMMENT ON COLUMN lessons_learned.recorded_by IS '记录人';
COMMENT ON COLUMN lessons_learned.created_at IS '创建时间';
COMMENT ON COLUMN lessons_learned.updated_at IS '更新时间';



-- performance_reviews 绩效评估表
CREATE TABLE IF NOT EXISTS performance_reviews (
    id                  VARCHAR(64) PRIMARY KEY,
    project_id          VARCHAR(64) NOT NULL,
    review_period       VARCHAR(7) NOT NULL,
    review_type         VARCHAR(32) DEFAULT 'quarterly',
    overall_score       NUMERIC(4,1),
    overall_rating      VARCHAR(16),
    dimension_scores    JSONB DEFAULT '[]',
    strengths           TEXT,
    weaknesses          TEXT,
    improvement_plan    TEXT,
    reviewer_id         VARCHAR(64),
    reviewee_id         VARCHAR(64),
    acknowledged_by     VARCHAR(64),
    acknowledged_at     TIMESTAMPTZ,
    status              VARCHAR(32) DEFAULT 'draft',
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    updated_at          TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_perf_review_project ON performance_reviews(project_id);

CREATE INDEX IF NOT EXISTS idx_perf_review_period ON performance_reviews(review_period);

CREATE INDEX IF NOT EXISTS idx_perf_review_reviewee ON performance_reviews(reviewee_id);

CREATE INDEX IF NOT EXISTS idx_perf_review_status ON performance_reviews(status);

COMMENT ON TABLE performance_reviews IS '绩效评估表：项目成员绩效（performance_reviews）';
COMMENT ON COLUMN performance_reviews.id IS '主键ID';
COMMENT ON COLUMN performance_reviews.project_id IS '项目ID';
COMMENT ON COLUMN performance_reviews.review_period IS '期间(格式:YYYY-MM)';
COMMENT ON COLUMN performance_reviews.review_type IS 'monthly/quarterly/semi_annual/annual';
COMMENT ON COLUMN performance_reviews.overall_score IS '总体评分';
COMMENT ON COLUMN performance_reviews.overall_rating IS 'excellent/good/satisfactory/needs_improvement/poor';
COMMENT ON COLUMN performance_reviews.dimension_scores IS '维度评分';
COMMENT ON COLUMN performance_reviews.strengths IS '优势项';
COMMENT ON COLUMN performance_reviews.weaknesses IS '待改进项';
COMMENT ON COLUMN performance_reviews.improvement_plan IS '改进计划';
COMMENT ON COLUMN performance_reviews.reviewer_id IS '审核人ID';
COMMENT ON COLUMN performance_reviews.reviewee_id IS '被评估人ID';
COMMENT ON COLUMN performance_reviews.acknowledged_by IS '确认知悉人';
COMMENT ON COLUMN performance_reviews.acknowledged_at IS '确认知悉时间';
COMMENT ON COLUMN performance_reviews.status IS 'draft/reviewed/acknowledged';
COMMENT ON COLUMN performance_reviews.created_at IS '创建时间';
COMMENT ON COLUMN performance_reviews.updated_at IS '更新时间';


