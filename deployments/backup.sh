#!/usr/bin/env bash
# 服务器上执行：每日备份 MySQL，保留 7 天。
# 由 cron 调用：0 3 * * * /opt/knowledgeos/backup.sh >> /var/log/knowledgeos/backup.log 2>&1
set -euo pipefail

BACKUP_DIR="/var/backups/knowledgeos"
KEEP_DAYS=7
STAMP="$(date +%F_%H%M)"
OUT="$BACKUP_DIR/knowledgeos_$STAMP.sql.gz"

mkdir -p "$BACKUP_DIR"

# 密码从容器自身环境取，不出现在宿主机命令行（ps 里看不到）。
docker exec knowledgeos-mysql sh -c \
  'mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" --single-transaction --routines --triggers --databases knowledgeos' \
  2>/dev/null | gzip > "$OUT"

# 只有落到磁盘上非空才算成功，避免磁盘满时静默产生空备份。
if [ ! -s "$OUT" ]; then
  echo "$(date '+%F %T') backup failed: empty file" >&2
  rm -f "$OUT"
  exit 1
fi

find "$BACKUP_DIR" -name 'knowledgeos_*.sql.gz' -type f -mtime +"$KEEP_DAYS" -delete
echo "$(date '+%F %T') backup ok: $OUT ($(du -h "$OUT" | cut -f1))"
