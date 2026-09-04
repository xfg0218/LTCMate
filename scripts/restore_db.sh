#!/bin/bash
# LTC 平台数据库恢复脚本
# 用法: bash scripts/restore_db.sh <backup_file>

set -euo pipefail

if [ $# -lt 1 ]; then
  echo "用法: bash scripts/restore_db.sh <backup_file.dump.gz>"
  echo "可用备份:"
  ls -lh /var/backups/ltcmate/db_*.dump.gz 2>/dev/null | tail -10 || echo "  无备份文件"
  exit 1
fi

BACKUP_FILE="$1"
DB_HOST="${DB_HOST:-127.0.0.1}"
DB_PORT="${DB_PORT:-5432}"
DB_NAME="${DB_NAME:-ltcmate}"
DB_USER="${DB_USER:-ltcmate}"
DB_PASSWORD="${DB_PASSWORD:-}"

if [ ! -f "$BACKUP_FILE" ]; then
  echo "错误: 备份文件不存在: $BACKUP_FILE"
  exit 1
fi

export PGPASSWORD="$DB_PASSWORD"
echo "[$(date)] 开始恢复 $DB_NAME @ $DB_HOST:$DB_PORT ..."
echo "备份文件: $BACKUP_FILE ($(du -h "$BACKUP_FILE" | cut -f1))"

read -p "确认恢复? 当前数据库将被覆盖 (y/N): " confirm
if [ "$confirm" != "y" ] && [ "$confirm" != "Y" ]; then
  echo "已取消"
  exit 0
fi

gunzip -c "$BACKUP_FILE" | pg_restore -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" \
  -d "$DB_NAME" --clean --if-exists --verbose 2>&1 | tail -5

echo "[$(date)] 恢复完成"
