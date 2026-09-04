#!/usr/bin/env bash
set -euo pipefail
DB_PASSWORD="$(sed -n 's/.*DB_PASSWORD", "\([^"]*\)".*/\1/p' "$(dirname "$0")/../backend/internal/database/database.go")"
export PGPASSWORD="$DB_PASSWORD"
PSQL="psql -h 8.130.37.154 -p 5432 -U ltcmate -d ltcmate -X"

echo "=== menus 表结构 ==="
$PSQL -c "\d menus"

echo ""
echo "=== 是否有 deleted_at 且被软删除的行 ==="
$PSQL -c "SELECT COUNT(*) FROM menus WHERE deleted_at IS NOT NULL;" 2>&1 | head -3

echo ""
echo "=== 是否存在同名视图 ==="
$PSQL -c "SELECT schemaname, tablename, tableowner FROM pg_tables WHERE tablename='menus'; SELECT schemaname, viewname FROM pg_views WHERE viewname='menus';"
