#!/usr/bin/env bash
set -euo pipefail
DB_PASSWORD="$(sed -n 's/.*DB_PASSWORD", "\([^"]*\)".*/\1/p' "$(dirname "$0")/../backend/internal/database/database.go")"
export PGPASSWORD="$DB_PASSWORD"
PSQL="psql -h 8.130.37.154 -p 5432 -U ltcmate -d ltcmate -X"

echo "=== 用角色全部 menu_ids 查询,实际匹配行数 ==="
$PSQL -c "
WITH role_menus AS (
  SELECT jsonb_array_elements_text(menu_ids::jsonb) AS mid
  FROM roles WHERE id = 'role-admin'
)
SELECT COUNT(*) AS matched FROM menus WHERE id IN (SELECT mid FROM role_menus);"

echo ""
echo "=== role-admin 的 menu_ids 中不存在于 menus 表的 ID ==="
$PSQL -c "
WITH role_menus AS (
  SELECT jsonb_array_elements_text(menu_ids::jsonb) AS mid
  FROM roles WHERE id = 'role-admin'
)
SELECT mid FROM role_menus WHERE mid NOT IN (SELECT id FROM menus);"
