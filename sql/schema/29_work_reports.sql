-- ============================================================
-- 24. 工作日报/周报（销售/售前/交付/售后四角色）
-- 关联实体四选多：客户/商机/项目/工单；日报=日期，周报=周次(2026-W36)
-- ============================================================

CREATE TABLE IF NOT EXISTS work_reports (
    id              varchar(64) PRIMARY KEY,
    report_type     varchar(8)  NOT NULL,                 -- daily / weekly
    role_type       varchar(16) NOT NULL,                 -- sales / presales / delivery / support
    author_id       varchar(64),
    author_name     varchar(128),
    report_date     varchar(16) NOT NULL,                 -- 日报=2026-09-04；周报=2026-W36
    customer_id     varchar(64),
    customer_name   varchar(256),
    opportunity_id  varchar(64),
    opportunity_name varchar(256),
    project_id      varchar(64),
    project_name    varchar(256),
    ticket_id       varchar(64),
    ticket_number   varchar(64),
    done            text NOT NULL,                        -- 已完成工作
    plan            text,                                 -- 明日/下周计划
    issues          text,                                 -- 问题与所需支持
    hours           decimal(5,1),                         -- 投入工时
    status          varchar(16) DEFAULT 'draft',          -- draft / submitted
    created_at      varchar(32),
    updated_at      varchar(32)
);

CREATE INDEX IF NOT EXISTS idx_work_reports_type_date ON work_reports(report_type, report_date);
CREATE INDEX IF NOT EXISTS idx_work_reports_role ON work_reports(role_type);
CREATE INDEX IF NOT EXISTS idx_work_reports_author ON work_reports(author_id);
CREATE INDEX IF NOT EXISTS idx_work_reports_customer ON work_reports(customer_id);
CREATE INDEX IF NOT EXISTS idx_work_reports_project ON work_reports(project_id);
CREATE INDEX IF NOT EXISTS idx_work_reports_opp ON work_reports(opportunity_id);
CREATE INDEX IF NOT EXISTS idx_work_reports_ticket ON work_reports(ticket_id);
