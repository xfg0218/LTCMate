# LTCMate SQL

`schema/` 仅保留两个 PostgreSQL 17/18.x 初始化文件：

```text
sql/schema/
├── 00_schema.sql  # 最终态 DDL：201 张表、约束、索引与 COMMENT
└── 01_seed.sql    # 幂等初始化数据：菜单、角色、权限、用户、组织、配置与演示数据
```

## 空库初始化

```bash
# 推荐：按参数顺序执行，仅允许 sql/schema 下的 .sql 文件名
./ltcmate init --env ./ltcmate.env 00_schema.sql 01_seed.sql

# 或直接使用 psql
psql -v ON_ERROR_STOP=1 -h 127.0.0.1 -U ltcmate -d ltcmate -f sql/schema/00_schema.sql
psql -v ON_ERROR_STOP=1 -h 127.0.0.1 -U ltcmate -d ltcmate -f sql/schema/01_seed.sql
```

- `00_schema.sql` 是唯一结构来源，仅用于空数据库；DDL 在事务中执行，失败整体回滚。
- `01_seed.sql` 在 DDL 成功后执行，可安全重复运行；外键空值统一使用 `NULL`。
- 应用设置 `INIT_SQL=1` 时，会按相同顺序自动执行这两个文件。
- 数据库连接信息统一通过 `DB_HOST`、`DB_PORT`、`DB_USER`、`DB_PASSWORD`、`DB_NAME` 和 `DB_SSLMODE` 注入。

## 结构口径

最终 schema 已吸收原业务域分片、审查修复、时间字段迁移、项目治理、索引及两批外键约束，不再保留增量迁移 SQL。

按反膨胀决策，DDL 不再创建 `cost_budgets`、`resource_allocations`、`resource_calendars`、`skill_matrices`、`performance_reviews`、`quality_checklists`；`cost_entries` 继续保留用于 EVM 只读计算。
