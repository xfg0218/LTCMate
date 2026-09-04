#!/usr/bin/env bash
set -euo pipefail
DB_PASSWORD="$(sed -n 's/.*DB_PASSWORD", "\([^"]*\)".*/\1/p' "$(dirname "$0")/../backend/internal/database/database.go")"
export PGPASSWORD="$DB_PASSWORD"
PSQL="psql -h 8.130.37.154 -p 5432 -U ltcmate -d ltcmate -X"

echo "=== type / visible 分布 ==="
$PSQL -c "SELECT type, visible, COUNT(*) FROM menus GROUP BY type, visible ORDER BY type;"

echo ""
echo "=== 非 menu 类型的条目 ==="
$PSQL -c "SELECT id, name, type, parent_id, visible FROM menus WHERE type <> 'menu' ORDER BY parent_id;"

echo ""
echo "=== visible=false 的条目 ==="
$PSQL -c "SELECT id, name, type, parent_id FROM menus WHERE visible = false;"
