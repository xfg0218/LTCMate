#!/usr/bin/env bash
set -euo pipefail
DB_PASSWORD="$(sed -n 's/.*DB_PASSWORD", "\([^"]*\)".*/\1/p' "$(dirname "$0")/../backend/internal/database/database.go")"
export PGPASSWORD="$DB_PASSWORD"
PSQL="psql -h 8.130.37.154 -p 5432 -U ltcmate -d ltcmate -X"

echo "=== 关键菜单是否存在 ==="
$PSQL -c "SELECT id, name, parent_id FROM menus WHERE id IN ('menu-leads','menu-stage1','menu-nurture','menu-admin-user','menu-workbench') ORDER BY id;"

echo ""
echo "=== id 含不可见字符检查(长度与显示不符即异常) ==="
$PSQL -c "SELECT id, length(id) AS len, octet_length(id) AS bytes FROM menus WHERE id LIKE 'menu-stage%' OR id LIKE 'menu-leads%' ORDER BY id LIMIT 15;"
