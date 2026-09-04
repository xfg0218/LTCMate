#!/usr/bin/env bash
# 检查角色 menu_ids 配置 —— 从后端代码默认值读取数据库连接参数
set -euo pipefail

DB_HOST="${DB_HOST:-8.130.37.154}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-ltcmate}"
DB_NAME="${DB_NAME:-ltcmate}"
DB_PASSWORD="${DB_PASSWORD:-$(sed -n 's/.*DB_PASSWORD", "\([^"]*\)".*/\1/p' "$(dirname "$0")/../backend/internal/database/database.go")}"

export PGPASSWORD="$DB_PASSWORD"
PSQL="psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -X"

echo "=== 1. 角色及其 menu_ids 数量 ==="
$PSQL -c "SELECT id, name, COALESCE(jsonb_array_length(menu_ids::jsonb), 0) AS menu_count FROM roles ORDER BY name;"

echo ""
echo "=== 2. 管理员角色的 menu_ids 内容 ==="
$PSQL -c "SELECT jsonb_array_elements_text(menu_ids::jsonb) AS menu_id FROM roles WHERE name ILIKE '%管理%';"

echo ""
echo "=== 3. 数据库中全部菜单 ID 数量 ==="
$PSQL -c "SELECT COUNT(*) AS total_menus FROM menus;"

echo ""
echo "=== 4. 缺失的子菜单 ID（在 menus 表但不在管理员 menu_ids 中）==="
$PSQL -c "SELECT m.id, m.name, m.parent_id FROM menus m WHERE m.id NOT IN (SELECT jsonb_array_elements_text(menu_ids::jsonb) FROM roles WHERE name ILIKE '%管理%') ORDER BY m.parent_id, m.sort LIMIT 40;"
