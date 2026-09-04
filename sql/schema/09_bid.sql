-- ============================================================
-- 招投标（09_bid）
-- bid_projects / bid_documents / bid_reviews / bid_guarantees /
-- bid_competitors / bid_opening_records / bid_tasks /
-- bid_questions / bid_response_items
-- 表数量: 9
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- Phase 1: 招投标管理 (Bidding & Tendering) — 阶段7, 53项
-- ============================================================

-- 投标项目（招标信息登记）
CREATE TABLE IF NOT EXISTS bid_projects (
    id              VARCHAR(64) PRIMARY KEY,
    bid_number      VARCHAR(64) UNIQUE NOT NULL,
    title           VARCHAR(256) NOT NULL,
    customer_id     VARCHAR(64),
    opportunity_id  VARCHAR(64),
    tender_type     VARCHAR(32),          -- public_invite(公开招标)/private_invite(邀请招标)/competitive(竞争性谈判)/inquiry(询价)
    tender_agency   VARCHAR(256),         -- 招标代理机构
    budget_amount   DECIMAL(14,2),
    deposit_amount  DECIMAL(14,2),        -- 投标保证金金额
    bid_deadline    TIMESTAMPTZ,          -- 投标截止时间
    open_bid_time   TIMESTAMPTZ,          -- 开标时间
    bid_location    VARCHAR(256),         -- 开标地点
    status          VARCHAR(32) DEFAULT 'draft', -- draft/decision/preparing/reviewing/submitted/opened/won/lost/canceled
    decision        VARCHAR(16),          -- bid(投标)/skip(弃标)/joint(联合体)
    decision_reason TEXT,
    bid_amount      DECIMAL(14,2),        -- 我方投标报价
    win_amount      DECIMAL(14,2),        -- 中标金额
    win_notice_no   VARCHAR(128),         -- 中标通知书编号
    win_date        DATE,
    contract_id     VARCHAR(64),          -- L1 中标→合同：中标自动生成的合同草稿 ID 回写（2026-08-07）
    lost_reason     TEXT,
    owner_id        VARCHAR(64),
    team_members    JSONB,                -- 团队成员ID数组
    tender_file_url VARCHAR(512),         -- 招标文件URL
    interpretation  JSONB DEFAULT '{}',   -- 招标文件解读+资格自查（#212/#213）
    submit_method   VARCHAR(32),          -- 递交方式（#240）：onsite现场/mail邮寄/electronic电子上传
    submitted_at    VARCHAR(32),          -- 递交时间（#240）
    receipt_no      VARCHAR(128),         -- 投标回执号（#242）
    retrospective   TEXT,                 -- 投标复盘记录（#259）
    archived_at     VARCHAR(32),          -- 归档时间（#257）
    deadline_remind_stage VARCHAR(8),     -- 截止提醒阶段 14/7/3（扫描幂等，A7-03）
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_bid_projects_customer ON bid_projects(customer_id);

CREATE INDEX IF NOT EXISTS idx_bid_projects_opp ON bid_projects(opportunity_id);

CREATE INDEX IF NOT EXISTS idx_bid_projects_status ON bid_projects(status);

CREATE INDEX IF NOT EXISTS idx_bid_projects_deadline ON bid_projects(bid_deadline);

COMMENT ON TABLE bid_projects IS '投标项目表（bid_projects）';
COMMENT ON COLUMN bid_projects.id IS '主键ID';
COMMENT ON COLUMN bid_projects.bid_number IS '投标编号';
COMMENT ON COLUMN bid_projects.title IS '标题';
COMMENT ON COLUMN bid_projects.customer_id IS '客户ID';
COMMENT ON COLUMN bid_projects.opportunity_id IS '商机ID';
COMMENT ON COLUMN bid_projects.tender_type IS 'public_invite(公开招标)/private_invite(邀请招标)/competitive(竞争性谈判)/inquiry(询价)';
COMMENT ON COLUMN bid_projects.tender_agency IS '招标代理机构';
COMMENT ON COLUMN bid_projects.budget_amount IS '预算金额';
COMMENT ON COLUMN bid_projects.deposit_amount IS '投标保证金金额';
COMMENT ON COLUMN bid_projects.bid_deadline IS '投标截止时间';
COMMENT ON COLUMN bid_projects.open_bid_time IS '开标时间';
COMMENT ON COLUMN bid_projects.bid_location IS '开标地点';
COMMENT ON COLUMN bid_projects.status IS 'draft/decision/preparing/reviewing/submitted/opened/won/lost/canceled';
COMMENT ON COLUMN bid_projects.decision IS 'bid(投标)/skip(弃标)/joint(联合体)';
COMMENT ON COLUMN bid_projects.decision_reason IS '决议原因';
COMMENT ON COLUMN bid_projects.bid_amount IS '我方投标报价';
COMMENT ON COLUMN bid_projects.win_amount IS '中标金额';
COMMENT ON COLUMN bid_projects.win_notice_no IS '中标通知书编号';
COMMENT ON COLUMN bid_projects.win_date IS '赢单日期';
COMMENT ON COLUMN bid_projects.lost_reason IS '丢失原因';
COMMENT ON COLUMN bid_projects.owner_id IS '负责人ID';
COMMENT ON COLUMN bid_projects.team_members IS '团队成员ID数组';
COMMENT ON COLUMN bid_projects.tender_file_url IS '招标文件URL';
COMMENT ON COLUMN bid_projects.interpretation IS '招标文件解读+资格自查JSON（事项#212/#213）';
COMMENT ON COLUMN bid_projects.submit_method IS '递交方式（事项#240）：onsite现场/mail邮寄/electronic电子上传';
COMMENT ON COLUMN bid_projects.submitted_at IS '投标文件递交时间（事项#240）';
COMMENT ON COLUMN bid_projects.receipt_no IS '投标回执号（事项#242）';
COMMENT ON COLUMN bid_projects.retrospective IS '投标复盘记录（事项#259）';
COMMENT ON COLUMN bid_projects.archived_at IS '标书归档时间（事项#257）';
COMMENT ON COLUMN bid_projects.deadline_remind_stage IS '截止提醒阶段14/7/3（A7-03扫描幂等标记）';
COMMENT ON COLUMN bid_projects.remark IS '备注';
COMMENT ON COLUMN bid_projects.created_at IS '创建时间';
COMMENT ON COLUMN bid_projects.updated_at IS '更新时间';



-- 标书文档（标书编制管理）
CREATE TABLE IF NOT EXISTS bid_documents (
    id              VARCHAR(64) PRIMARY KEY,
    bid_project_id  VARCHAR(64) NOT NULL,
    doc_type        VARCHAR(32),          -- commercial(商务标)/technical(技术标)/qualification(资质)/proposal(方案)
    title           VARCHAR(256) NOT NULL,
    content_summary TEXT,
    file_url        VARCHAR(512),
    file_size       BIGINT,
    version         INTEGER DEFAULT 1,
    status          VARCHAR(32) DEFAULT 'draft', -- draft/in_review/approved/final
    author_id       VARCHAR(64),
    reviewer_id     VARCHAR(64),
    review_notes    TEXT,
    sort_order      INTEGER DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_bid_docs_project ON bid_documents(bid_project_id);

CREATE INDEX IF NOT EXISTS idx_bid_docs_type ON bid_documents(doc_type);

COMMENT ON TABLE bid_documents IS '标书文档表（bid_documents）';
COMMENT ON COLUMN bid_documents.id IS '主键ID';
COMMENT ON COLUMN bid_documents.bid_project_id IS '投标项目ID';
COMMENT ON COLUMN bid_documents.doc_type IS 'commercial(商务标)/technical(技术标)/qualification(资质)/proposal(方案)';
COMMENT ON COLUMN bid_documents.title IS '标题';
COMMENT ON COLUMN bid_documents.content_summary IS '内容摘要';
COMMENT ON COLUMN bid_documents.file_url IS '文件链接';
COMMENT ON COLUMN bid_documents.file_size IS '文件大小';
COMMENT ON COLUMN bid_documents.version IS '版本';
COMMENT ON COLUMN bid_documents.status IS 'draft/in_review/approved/final';
COMMENT ON COLUMN bid_documents.author_id IS '作者ID';
COMMENT ON COLUMN bid_documents.reviewer_id IS '审核人ID';
COMMENT ON COLUMN bid_documents.review_notes IS '审查备注';
COMMENT ON COLUMN bid_documents.sort_order IS '排序排序';
COMMENT ON COLUMN bid_documents.created_at IS '创建时间';
COMMENT ON COLUMN bid_documents.updated_at IS '更新时间';



-- 标书审核记录
CREATE TABLE IF NOT EXISTS bid_reviews (
    id              VARCHAR(64) PRIMARY KEY,
    bid_project_id  VARCHAR(64) NOT NULL,
    review_type     VARCHAR(32),          -- technical(技术审核)/commercial(商务审核)/qualification(资质审核)/format(格式审核)/compliance(合规审核)/final(终审)
    reviewer_id     VARCHAR(64),
    review_result   VARCHAR(32),          -- pass/conditional/fail
    review_notes    TEXT,
    issues_found    JSONB,                -- 发现的问题数组
    reviewed_at     TIMESTAMPTZ DEFAULT NOW(),
    created_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_bid_reviews_project ON bid_reviews(bid_project_id);

COMMENT ON TABLE bid_reviews IS '投标评审表：投标决策评审（bid_reviews）';
COMMENT ON COLUMN bid_reviews.id IS '主键ID';
COMMENT ON COLUMN bid_reviews.bid_project_id IS '投标项目ID';
COMMENT ON COLUMN bid_reviews.review_type IS 'technical(技术审核)/commercial(商务审核)/qualification(资质审核)/format(格式审核)/compliance(合规审核)/final(终审)';
COMMENT ON COLUMN bid_reviews.reviewer_id IS '审核人ID';
COMMENT ON COLUMN bid_reviews.review_result IS 'pass/conditional/fail';
COMMENT ON COLUMN bid_reviews.review_notes IS '审查备注';
COMMENT ON COLUMN bid_reviews.issues_found IS '发现的问题数组';
COMMENT ON COLUMN bid_reviews.reviewed_at IS '审查时间';
COMMENT ON COLUMN bid_reviews.created_at IS '创建时间';



-- 投标保证金
CREATE TABLE IF NOT EXISTS bid_guarantees (
    id              VARCHAR(64) PRIMARY KEY,
    bid_project_id  VARCHAR(64) NOT NULL,
    amount          DECIMAL(14,2) NOT NULL,
    payment_type    VARCHAR(32),          -- transfer(转账)/bank_guarantee(银行保函)/insurance(保险)
    payment_date    DATE,
    receipt_no      VARCHAR(128),         -- 缴款回执号
    refund_status   VARCHAR(32) DEFAULT 'pending', -- pending/refunded/forfeited
    refund_date     DATE,
    refund_amount   DECIMAL(14,2),
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_bid_guarantees_project ON bid_guarantees(bid_project_id);

COMMENT ON TABLE bid_guarantees IS '投标保证金表（bid_guarantees）';
COMMENT ON COLUMN bid_guarantees.id IS '主键ID';
COMMENT ON COLUMN bid_guarantees.bid_project_id IS '投标项目ID';
COMMENT ON COLUMN bid_guarantees.amount IS '金额';
COMMENT ON COLUMN bid_guarantees.payment_type IS 'transfer(转账)/bank_guarantee(银行保函)/insurance(保险)';
COMMENT ON COLUMN bid_guarantees.payment_date IS '回款日期';
COMMENT ON COLUMN bid_guarantees.receipt_no IS '缴款回执号';
COMMENT ON COLUMN bid_guarantees.refund_status IS 'pending/refunded/forfeited';
COMMENT ON COLUMN bid_guarantees.refund_date IS '退款日期';
COMMENT ON COLUMN bid_guarantees.refund_amount IS '退款金额';
COMMENT ON COLUMN bid_guarantees.remark IS '备注';
COMMENT ON COLUMN bid_guarantees.created_at IS '创建时间';
COMMENT ON COLUMN bid_guarantees.updated_at IS '更新时间';



-- 竞标对手记录
CREATE TABLE IF NOT EXISTS bid_competitors (
    id              VARCHAR(64) PRIMARY KEY,
    bid_project_id  VARCHAR(64) NOT NULL,
    competitor_name VARCHAR(256) NOT NULL,
    bid_amount      DECIMAL(14,2),
    is_winner       BOOLEAN DEFAULT FALSE,
    ranking         INTEGER,              -- 排名
    advantage       TEXT,                 -- 优势分析
    disadvantage    TEXT,                 -- 劣势分析
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_bid_competitors_project ON bid_competitors(bid_project_id);

COMMENT ON TABLE bid_competitors IS '投标竞争对手表（bid_competitors）';
COMMENT ON COLUMN bid_competitors.id IS '主键ID';
COMMENT ON COLUMN bid_competitors.bid_project_id IS '投标项目ID';
COMMENT ON COLUMN bid_competitors.competitor_name IS '竞争对手名称';
COMMENT ON COLUMN bid_competitors.bid_amount IS '投标金额';
COMMENT ON COLUMN bid_competitors.is_winner IS '是否中标方';
COMMENT ON COLUMN bid_competitors.ranking IS '排名';
COMMENT ON COLUMN bid_competitors.advantage IS '优势分析';
COMMENT ON COLUMN bid_competitors.disadvantage IS '劣势分析';
COMMENT ON COLUMN bid_competitors.remark IS '备注';
COMMENT ON COLUMN bid_competitors.created_at IS '创建时间';



-- 开标记录
CREATE TABLE IF NOT EXISTS bid_opening_records (
    id              VARCHAR(64) PRIMARY KEY,
    bid_project_id  VARCHAR(64) NOT NULL,
    opening_time    TIMESTAMPTZ,
    opening_location VARCHAR(256),
    attendees       JSONB,                -- 参会人员
    our_ranking     INTEGER,              -- 我方排名
    our_score       DECIMAL(5,2),         -- 我方得分
    judge_questions JSONB,                -- 评委问题记录
    our_answers     JSONB,                -- 我方答疑记录
    remark          TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_bid_opening_project ON bid_opening_records(bid_project_id);

COMMENT ON TABLE bid_opening_records IS '开标记录表（bid_opening_records）';
COMMENT ON COLUMN bid_opening_records.id IS '主键ID';
COMMENT ON COLUMN bid_opening_records.bid_project_id IS '投标项目ID';
COMMENT ON COLUMN bid_opening_records.opening_time IS '开标时间';
COMMENT ON COLUMN bid_opening_records.opening_location IS '开标地点';
COMMENT ON COLUMN bid_opening_records.attendees IS '参会人员';
COMMENT ON COLUMN bid_opening_records.our_ranking IS '我方排名';
COMMENT ON COLUMN bid_opening_records.our_score IS '我方得分';
COMMENT ON COLUMN bid_opening_records.judge_questions IS '评委问题记录';
COMMENT ON COLUMN bid_opening_records.our_answers IS '我方答疑记录';
COMMENT ON COLUMN bid_opening_records.remark IS '备注';
COMMENT ON COLUMN bid_opening_records.created_at IS '创建时间';



-- ============================================================
-- Table: bid_tasks（事项#217/#218 投标团队分工）
-- ============================================================
CREATE TABLE IF NOT EXISTS bid_tasks (
    id              VARCHAR(64) PRIMARY KEY,
    bid_project_id  VARCHAR(64) NOT NULL,
    title           VARCHAR(256) NOT NULL,
    chapter         VARCHAR(128),
    assignee_id     VARCHAR(64),
    assignee_name   VARCHAR(128),
    due_date        VARCHAR(32),
    status          VARCHAR(16) DEFAULT 'pending',
    note            TEXT,
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_bid_tasks_project ON bid_tasks(bid_project_id);

CREATE INDEX IF NOT EXISTS idx_bid_tasks_status ON bid_tasks(status);

COMMENT ON TABLE bid_tasks IS '投标分工任务表：标书章节分工与进度（事项#217/#218）（bid_tasks）';
COMMENT ON COLUMN bid_tasks.id IS '主键ID';
COMMENT ON COLUMN bid_tasks.bid_project_id IS '投标项目ID';
COMMENT ON COLUMN bid_tasks.title IS '任务标题';
COMMENT ON COLUMN bid_tasks.chapter IS '对应标书章节';
COMMENT ON COLUMN bid_tasks.assignee_id IS '责任人ID';
COMMENT ON COLUMN bid_tasks.assignee_name IS '责任人姓名';
COMMENT ON COLUMN bid_tasks.due_date IS '完成截止时间';
COMMENT ON COLUMN bid_tasks.status IS '状态: pending/in_progress/completed/overdue';
COMMENT ON COLUMN bid_tasks.note IS '备注（参考素材/协助人等）';
COMMENT ON COLUMN bid_tasks.created_at IS '创建时间';
COMMENT ON COLUMN bid_tasks.updated_at IS '更新时间';



-- ============================================================
-- Table: bid_questions（事项#220 答疑/澄清）
-- ============================================================
CREATE TABLE IF NOT EXISTS bid_questions (
    id              VARCHAR(64) PRIMARY KEY,
    bid_project_id  VARCHAR(64) NOT NULL,
    question        TEXT NOT NULL,
    category        VARCHAR(32) DEFAULT 'technical',
    answer          TEXT,
    answer_source   VARCHAR(256),
    due_date        VARCHAR(32),
    status          VARCHAR(16) DEFAULT 'open',
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_bid_questions_project ON bid_questions(bid_project_id);

CREATE INDEX IF NOT EXISTS idx_bid_questions_status ON bid_questions(status);

COMMENT ON TABLE bid_questions IS '投标答疑澄清表：澄清问题与招标方答复（事项#220）（bid_questions）';
COMMENT ON COLUMN bid_questions.id IS '主键ID';
COMMENT ON COLUMN bid_questions.bid_project_id IS '投标项目ID';
COMMENT ON COLUMN bid_questions.question IS '澄清问题';
COMMENT ON COLUMN bid_questions.category IS '问题类别: technical技术/commercial商务/qualification资格/format格式/other其他';
COMMENT ON COLUMN bid_questions.answer IS '招标方答复';
COMMENT ON COLUMN bid_questions.answer_source IS '答复来源（答疑会/补充文件编号等）';
COMMENT ON COLUMN bid_questions.due_date IS '提交截止时间';
COMMENT ON COLUMN bid_questions.status IS '状态: open待答复/answered已答复/closed已关闭';
COMMENT ON COLUMN bid_questions.created_at IS '创建时间';
COMMENT ON COLUMN bid_questions.updated_at IS '更新时间';



-- ============================================================
-- Table: bid_response_items（事项#221/#228 应标矩阵与偏离表）
-- ============================================================
CREATE TABLE IF NOT EXISTS bid_response_items (
    id              VARCHAR(64) PRIMARY KEY,
    bid_project_id  VARCHAR(64) NOT NULL,
    seq_no          INTEGER DEFAULT 0,
    requirement     TEXT NOT NULL,
    req_type        VARCHAR(16) DEFAULT 'normal',
    response_type   VARCHAR(16) DEFAULT 'full',
    response_content TEXT,
    deviation_note  TEXT,
    chapter         VARCHAR(128),
    owner_name      VARCHAR(128),
    status          VARCHAR(16) DEFAULT 'pending',
    created_at      VARCHAR(32),
    updated_at      VARCHAR(32)
);


CREATE INDEX IF NOT EXISTS idx_bid_resp_project ON bid_response_items(bid_project_id);

CREATE INDEX IF NOT EXISTS idx_bid_resp_status ON bid_response_items(status);

COMMENT ON TABLE bid_response_items IS '应标矩阵表：招标要求逐条响应与偏离管理（事项#221/#228）（bid_response_items）';
COMMENT ON COLUMN bid_response_items.id IS '主键ID';
COMMENT ON COLUMN bid_response_items.bid_project_id IS '投标项目ID';
COMMENT ON COLUMN bid_response_items.seq_no IS '序号';
COMMENT ON COLUMN bid_response_items.requirement IS '招标要求原文';
COMMENT ON COLUMN bid_response_items.req_type IS '要求类型: mandatory强制(★)/bonus加分/normal一般';
COMMENT ON COLUMN bid_response_items.response_type IS '响应方式: full完全满足/exceed优于要求/deviate偏离';
COMMENT ON COLUMN bid_response_items.response_content IS '响应内容说明';
COMMENT ON COLUMN bid_response_items.deviation_note IS '偏离说明（原因/替代方案/影响，事项#228）';
COMMENT ON COLUMN bid_response_items.chapter IS '所在标书章节';
COMMENT ON COLUMN bid_response_items.owner_name IS '责任人';
COMMENT ON COLUMN bid_response_items.status IS '状态: pending未响应/responded已响应/confirmed已确认';
COMMENT ON COLUMN bid_response_items.created_at IS '创建时间';
COMMENT ON COLUMN bid_response_items.updated_at IS '更新时间';


