#!/usr/bin/env bash
set -euo pipefail
DB_PASSWORD="$(sed -n 's/.*DB_PASSWORD", "\([^"]*\)".*/\1/p' "$(dirname "$0")/../backend/internal/database/database.go")"
export PGPASSWORD="$DB_PASSWORD"
PSQL="psql -h 8.130.37.154 -p 5432 -U ltcmate -d ltcmate -X"
echo "=== 顶级菜单的 icon 字段 ==="
$PSQL -c "SELECT id, name, icon FROM menus WHERE parent_id IS NULL OR parent_id = '' ORDER BY sort;"
