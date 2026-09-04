#!/bin/bash
# LTC 平台数据库备份脚本
# 用法: bash scripts/backup_db.sh [backup_dir]

set -euo pipefail

BACKUP_DIR="${1:-/var/backups/ltcmate}"
DB_HOST="${DB_HOST:-127.0.0.1}"
DB_PORT="${DB_PORT:-5432}"
DB_NAME="${DB_NAME:-ltcmate}"
DB_USER="${DB_USER:-ltcmate}"
DB_PASSWORD="${DB_PASSWORD:-}"
RETENTION_DAYS="${BACKUP_RETENTION_DAYS:-30}"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)

mkdir -p "$BACKUP_DIR"

export PGPASSWORD="$DB_PASSWORD"
echo "[$(date)] 开始备份 $DB_NAME @ $DB_HOST:$DB_PORT ..."

pg_dump -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" \
  --format=custom --verbose --file="$BACKUP_DIR/db_${TIMESTAMP}.dump" 2>&1 | tail -3

gzip "$BACKUP_DIR/db_${TIMESTAMP}.dump"

# 清理过期备份
find "$BACKUP_DIR" -name "db_*.dump.gz" -mtime +${RETENTION_DAYS} -delete 2>/dev/null || true

SIZE=$(du -h "$BACKUP_DIR/db_${TIMESTAMP}.dump.gz" | cut -f1)
echo "[$(date)] 备份完成: db_${TIMESTAMP}.dump.gz ($SIZE)"
echo "[$(date)] 保留策略: ${RETENTION_DAYS} 天"
