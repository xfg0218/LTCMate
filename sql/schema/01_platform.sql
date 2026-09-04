-- ============================================================
-- 平台基础（01_platform）
-- users / menus / roles / todos / activities / audit_logs / approvals
-- 表数量: 7
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================

CREATE TABLE IF NOT EXISTS users (
    id          VARCHAR(64) PRIMARY KEY,
    username    VARCHAR(64) UNIQUE NOT NULL,
    password    VARCHAR(256) NOT NULL,
    name        VARCHAR(128) NOT NULL,
    email       VARCHAR(256),
    phone       VARCHAR(32),
    role_id     VARCHAR(64),
    role_name   VARCHAR(128),
    dept_id     VARCHAR(64),
    status      INTEGER DEFAULT 1 NOT NULL,
    is_admin    BOOLEAN DEFAULT FALSE,
    totp_secret         VARCHAR(200),
    totp_enabled        BOOLEAN DEFAULT FALSE,
    must_change_password BOOLEAN DEFAULT FALSE,
    login_fail_count    INTEGER DEFAULT 0,
    locked_until        TIMESTAMPTZ,
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    updated_at  TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_users_role_id ON users(role_id);

-- 存量表补齐列（GORM 建表无此列；新建表已含）
ALTER TABLE users ADD COLUMN IF NOT EXISTS dept_id VARCHAR(64);

COMMENT ON TABLE users IS '用户账号表：系统用户、登录凭证与角色绑定（users）';
COMMENT ON COLUMN users.id IS '主键ID';
COMMENT ON COLUMN users.username IS '用户名';
COMMENT ON COLUMN users.password IS '密码';
COMMENT ON COLUMN users.name IS '名称';
COMMENT ON COLUMN users.email IS '电子邮箱';
COMMENT ON COLUMN users.phone IS '联系电话';
COMMENT ON COLUMN users.role_id IS '角色ID';
COMMENT ON COLUMN users.role_name IS '角色名称';
COMMENT ON COLUMN users.dept_id IS '所属部门ID';
COMMENT ON COLUMN users.status IS '状态';
COMMENT ON COLUMN users.is_admin IS '是否管理员';
COMMENT ON COLUMN users.totp_secret IS 'TOTP 密钥（Base32，双因子认证）';
COMMENT ON COLUMN users.totp_enabled IS 'TOTP 双因子是否已启用';
COMMENT ON COLUMN users.must_change_password IS '下次登录是否强制改密';
COMMENT ON COLUMN users.login_fail_count IS '连续登录失败次数';
COMMENT ON COLUMN users.locked_until IS '登录锁定截止时间';
COMMENT ON COLUMN users.created_at IS '创建时间';
COMMENT ON COLUMN users.updated_at IS '更新时间';



-- ============================================================
-- Table: menus
-- ============================================================
CREATE TABLE IF NOT EXISTS menus (
    id         VARCHAR(64) PRIMARY KEY,
    name       VARCHAR(128) NOT NULL,
    path       VARCHAR(256),
    icon       VARCHAR(16),
    parent_id  VARCHAR(64),
    sort       INTEGER DEFAULT 0,
    type       VARCHAR(32) DEFAULT 'menu',
    perm_key   VARCHAR(64),
    visible    BOOLEAN DEFAULT TRUE
);


CREATE INDEX IF NOT EXISTS idx_menus_parent_id ON menus(parent_id);

CREATE INDEX IF NOT EXISTS idx_menus_perm_key ON menus(perm_key);

COMMENT ON TABLE menus IS '菜单权限表：前端路由菜单与权限点（menus）';
COMMENT ON COLUMN menus.id IS '主键ID';
COMMENT ON COLUMN menus.name IS '名称';
COMMENT ON COLUMN menus.path IS '路径';
COMMENT ON COLUMN menus.icon IS '图标';
COMMENT ON COLUMN menus.parent_id IS '父级ID';
COMMENT ON COLUMN menus.sort IS '排序号';
COMMENT ON COLUMN menus.type IS '类型';
COMMENT ON COLUMN menus.perm_key IS '权限标识';
COMMENT ON COLUMN menus.visible IS '是否可见';



-- ============================================================
-- Table: roles
-- ============================================================
CREATE TABLE IF NOT EXISTS roles (
    id          VARCHAR(64) PRIMARY KEY,
    name        VARCHAR(128) NOT NULL,
    code        VARCHAR(64) UNIQUE NOT NULL,
    description VARCHAR(512),
    status      INTEGER DEFAULT 1 NOT NULL,
    level       INTEGER DEFAULT 0,
    data_scope  VARCHAR(20) DEFAULT 'SELF',
    menu_ids    TEXT,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

COMMENT ON TABLE roles IS '角色表：角色定义、层级与数据范围（roles）';
COMMENT ON COLUMN roles.id IS '主键ID';
COMMENT ON COLUMN roles.name IS '名称';
COMMENT ON COLUMN roles.code IS '编码';
COMMENT ON COLUMN roles.description IS '描述';
COMMENT ON COLUMN roles.status IS '状态';
COMMENT ON COLUMN roles.level IS '层级 L1-L5（1 最高），0=未设置';
COMMENT ON COLUMN roles.data_scope IS 'SELF/DEPT/ALL_READ/ALL/DOMAIN';
COMMENT ON COLUMN roles.menu_ids IS '菜单ID列表(JSON)';
COMMENT ON COLUMN roles.created_at IS '创建时间';



-- ============================================================
-- Table: user_roles（用户-角色多对多，1 主角色 + N 附加角色）
-- ============================================================
CREATE TABLE IF NOT EXISTS user_roles (
    user_id    VARCHAR(64) NOT NULL,
    role_id    VARCHAR(64) NOT NULL,
    is_primary BOOLEAN DEFAULT FALSE,
    granted_by VARCHAR(64),
    granted_at TIMESTAMPTZ DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    PRIMARY KEY (user_id, role_id)
);


CREATE INDEX IF NOT EXISTS idx_user_roles_role_id ON user_roles(role_id);

COMMENT ON TABLE user_roles IS '用户角色关联表：1 主角色 + N 附加角色的多对多关系（user_roles）';
COMMENT ON COLUMN user_roles.user_id IS '用户ID';
COMMENT ON COLUMN user_roles.role_id IS '角色ID';
COMMENT ON COLUMN user_roles.is_primary IS '是否主角色';
COMMENT ON COLUMN user_roles.granted_by IS '授权人';
COMMENT ON COLUMN user_roles.granted_at IS '授权时间';
COMMENT ON COLUMN user_roles.expires_at IS '临时授权到期时间，nil=永久';


-- ============================================================
-- Table: departments（组织架构，数据权限 DEPT 范围依赖）
-- ============================================================
CREATE TABLE IF NOT EXISTS departments (
    id         VARCHAR(64) PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    parent_id  VARCHAR(64),
    manager_id VARCHAR(64),
    created_at TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_departments_parent_id ON departments(parent_id);

COMMENT ON TABLE departments IS '部门表：组织架构，DEPT 数据范围的过滤依据（departments）';
COMMENT ON COLUMN departments.id IS '主键ID';
COMMENT ON COLUMN departments.name IS '部门名称';
COMMENT ON COLUMN departments.parent_id IS '上级部门ID';
COMMENT ON COLUMN departments.manager_id IS '部门负责人用户ID';
COMMENT ON COLUMN departments.created_at IS '创建时间';


-- ============================================================
-- Table: role_data_domains（data_scope=DOMAIN 时的业务域配置）
-- ============================================================
CREATE TABLE IF NOT EXISTS role_data_domains (
    role_id VARCHAR(64) NOT NULL,
    domain  VARCHAR(50) NOT NULL,
    PRIMARY KEY (role_id, domain)
);

COMMENT ON TABLE role_data_domains IS '角色业务域表：data_scope=DOMAIN 时角色可访问的业务域（role_data_domains）';
COMMENT ON COLUMN role_data_domains.role_id IS '角色ID';
COMMENT ON COLUMN role_data_domains.domain IS '业务域：finance/project 等';


-- ============================================================
-- Table: permissions（独立权限点，设计文档 §4.2）
-- ============================================================
CREATE TABLE IF NOT EXISTS permissions (
    id          VARCHAR(64) PRIMARY KEY,
    code        VARCHAR(100) UNIQUE NOT NULL,
    name        VARCHAR(100) NOT NULL,
    module      VARCHAR(50) NOT NULL,
    action      VARCHAR(20) NOT NULL,
    description VARCHAR(512),
    created_at  TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_permissions_module ON permissions(module);

COMMENT ON TABLE permissions IS '权限点表：独立于菜单的 资源:操作 权限点（permissions）';
COMMENT ON COLUMN permissions.id IS '主键ID';
COMMENT ON COLUMN permissions.code IS '权限编码（如 customer:view）';
COMMENT ON COLUMN permissions.name IS '权限名称';
COMMENT ON COLUMN permissions.module IS '所属模块（customer/opportunity/project 等）';
COMMENT ON COLUMN permissions.action IS '操作类型（view/edit/approve/export 等）';
COMMENT ON COLUMN permissions.description IS '描述';
COMMENT ON COLUMN permissions.created_at IS '创建时间';


-- ============================================================
-- Table: role_permissions（角色-权限点多对多）
-- ============================================================
CREATE TABLE IF NOT EXISTS role_permissions (
    role_id       VARCHAR(64) NOT NULL,
    permission_id VARCHAR(64) NOT NULL,
    PRIMARY KEY (role_id, permission_id)
);


CREATE INDEX IF NOT EXISTS idx_role_permissions_perm_id ON role_permissions(permission_id);

COMMENT ON TABLE role_permissions IS '角色权限关联表：角色与权限点多对多（role_permissions）';
COMMENT ON COLUMN role_permissions.role_id IS '角色ID';
COMMENT ON COLUMN role_permissions.permission_id IS '权限点ID';


-- ============================================================
-- Table: field_policies（字段权限策略：模块+字段×角色 可见性/脱敏）
-- ============================================================
CREATE TABLE IF NOT EXISTS field_policies (
    id         VARCHAR(64) PRIMARY KEY,
    module     VARCHAR(50)  NOT NULL,
    field_name VARCHAR(100) NOT NULL,
    role_id    VARCHAR(64)  NOT NULL,
    policy     VARCHAR(20)  NOT NULL,
    mask_rule  VARCHAR(50),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT uni_field_policies_target UNIQUE (module, field_name, role_id)
);

CREATE INDEX IF NOT EXISTS idx_field_policies_module ON field_policies(module);

COMMENT ON TABLE field_policies IS '字段权限策略表：模块+字段×角色的可见性与脱敏规则（field_policies）';
COMMENT ON COLUMN field_policies.id IS '主键（fp-<module>-<field>-<role>）';
COMMENT ON COLUMN field_policies.module IS '模块：customer/quotation/contract/payment';
COMMENT ON COLUMN field_policies.field_name IS '字段名：phone/email/cost/margin/penalty_terms/bank_account';
COMMENT ON COLUMN field_policies.role_id IS '角色ID（roles.id）';
COMMENT ON COLUMN field_policies.policy IS '策略：VISIBLE 明文 / MASKED 脱敏 / HIDDEN 隐藏';
COMMENT ON COLUMN field_policies.mask_rule IS '脱敏规则：phone/email/amount/bank_card/text';
COMMENT ON COLUMN field_policies.created_at IS '创建时间';



-- ============================================================
-- Table: todos
-- ============================================================
CREATE TABLE IF NOT EXISTS todos (
    id       VARCHAR(64) PRIMARY KEY,
    user_id  VARCHAR(64),
    text     VARCHAR(1024) NOT NULL,
    due      VARCHAR(64),
    overdue  BOOLEAN DEFAULT FALSE,
    done     BOOLEAN DEFAULT FALSE
);


CREATE INDEX IF NOT EXISTS idx_todos_user_id ON todos(user_id);

COMMENT ON TABLE todos IS '待办事项表：个人待办任务（todos）';
COMMENT ON COLUMN todos.id IS '主键ID';
COMMENT ON COLUMN todos.user_id IS '用户ID';
COMMENT ON COLUMN todos.text IS '文本内容';
COMMENT ON COLUMN todos.due IS '截止';
COMMENT ON COLUMN todos.overdue IS '逾期';
COMMENT ON COLUMN todos.done IS '完成';



-- ============================================================
-- Table: activities
-- ============================================================
CREATE TABLE IF NOT EXISTS activities (
    id       VARCHAR(64) PRIMARY KEY,
    user_id  VARCHAR(64),
    type     VARCHAR(32),
    icon     VARCHAR(16),
    text     VARCHAR(1024),
    time     VARCHAR(64)
);


CREATE INDEX IF NOT EXISTS idx_activities_user_id ON activities(user_id);

COMMENT ON TABLE activities IS '动态记录表：用户操作动态与活动流（activities）';
COMMENT ON COLUMN activities.id IS '主键ID';
COMMENT ON COLUMN activities.user_id IS '用户ID';
COMMENT ON COLUMN activities.type IS '类型';
COMMENT ON COLUMN activities.icon IS '图标';
COMMENT ON COLUMN activities.text IS '文本内容';
COMMENT ON COLUMN activities.time IS '时间';



-- ============================================================
-- Table: approvals
-- ============================================================
CREATE TABLE IF NOT EXISTS approvals (
    id              VARCHAR(64) PRIMARY KEY,
    title           VARCHAR(256) NOT NULL,
    "desc"          VARCHAR(1024),
    status          VARCHAR(32) DEFAULT 'pending',
    type            VARCHAR(32),
    resource_id     VARCHAR(64),
    resource_type   VARCHAR(32),
    applicant_id    VARCHAR(64),
    applicant_name  VARCHAR(128),
    approver_id     VARCHAR(64),
    approver_name   VARCHAR(128),
    comment         VARCHAR(1024),
    payload         TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_approvals_status ON approvals(status);

CREATE INDEX IF NOT EXISTS idx_approvals_resource_id ON approvals(resource_id);

COMMENT ON TABLE approvals IS '审批记录表：审批申请与审批结果（approvals）';
COMMENT ON COLUMN approvals.id IS '主键ID';
COMMENT ON COLUMN approvals.title IS '标题';
COMMENT ON COLUMN approvals.status IS 'pending / approved / rejected';
COMMENT ON COLUMN approvals.type IS 'opportunity_stage / contract_sign / discount / custom';
COMMENT ON COLUMN approvals.resource_id IS '关联业务对象ID';
COMMENT ON COLUMN approvals.resource_type IS 'opportunity / contract';
COMMENT ON COLUMN approvals.applicant_id IS '申请人ID';
COMMENT ON COLUMN approvals.applicant_name IS '申请人姓名';
COMMENT ON COLUMN approvals.approver_id IS '审批人ID';
COMMENT ON COLUMN approvals.approver_name IS '审批人姓名';
COMMENT ON COLUMN approvals.comment IS '审批/驳回意见';
COMMENT ON COLUMN approvals.payload IS 'JSON payload for business action (e.g. target stage)';
COMMENT ON COLUMN approvals.created_at IS '创建时间';
COMMENT ON COLUMN approvals.updated_at IS '更新时间';
COMMENT ON COLUMN approvals."desc" IS '描述';



-- ============================================================
-- Table: audit_logs
-- ============================================================
CREATE TABLE IF NOT EXISTS audit_logs (
    id           SERIAL PRIMARY KEY,
    user_id      VARCHAR(64),
    username     VARCHAR(64),
    action       VARCHAR(16),
    method       VARCHAR(8),
    path         VARCHAR(256),
    resource     VARCHAR(64),
    resource_id  VARCHAR(64),
    ip           VARCHAR(64),
    status       INTEGER DEFAULT 200,
    detail       VARCHAR(512),
    created_at   TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id ON audit_logs(user_id);

CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at);

COMMENT ON TABLE audit_logs IS '审计日志表：关键操作审计追踪（audit_logs）';
COMMENT ON COLUMN audit_logs.user_id IS '用户ID';
COMMENT ON COLUMN audit_logs.username IS '用户名';
COMMENT ON COLUMN audit_logs.action IS '行动';
COMMENT ON COLUMN audit_logs.method IS '方式';
COMMENT ON COLUMN audit_logs.path IS '路径';
COMMENT ON COLUMN audit_logs.resource IS '资源';
COMMENT ON COLUMN audit_logs.resource_id IS '资源ID';
COMMENT ON COLUMN audit_logs.ip IS 'IP地址';
COMMENT ON COLUMN audit_logs.status IS '状态';
COMMENT ON COLUMN audit_logs.detail IS '详情';
COMMENT ON COLUMN audit_logs.created_at IS '创建时间';
COMMENT ON COLUMN audit_logs.id IS '主键ID';



-- ============================================================
-- Table: number_sequences（2026-08-04 新增）
-- 业务编号序列：并发安全的按月流水号（CUS-YYYYMMDD-XXX / OPP-YYYYMM-XXXX）
-- ============================================================
CREATE TABLE IF NOT EXISTS number_sequences (
    biz_type   VARCHAR(32) NOT NULL,
    period     VARCHAR(16) NOT NULL,
    last_value INTEGER DEFAULT 0,
    PRIMARY KEY (biz_type, period)
);

COMMENT ON TABLE number_sequences IS '业务编号序列表：按业务类型+周期的原子递增流水号（number_sequences）';
COMMENT ON COLUMN number_sequences.biz_type IS '业务类型：customer/opportunity 等';
COMMENT ON COLUMN number_sequences.period IS '周期键：如 20260804（日）或 202608（月）';
COMMENT ON COLUMN number_sequences.last_value IS '当前周期已用最大流水号';


