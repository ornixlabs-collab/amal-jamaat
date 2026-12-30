#!/usr/bin/env sh
# Daily database backup: a compressed pg_dump, keeping the last 14.
# Run from this folder, e.g. from cron: 30 3 * * * cd /opt/amal-jamaat/deploy && ./backup.sh
set -eu
DIR="${BACKUP_DIR:-./backups}"
KEEP="${BACKUP_KEEP:-14}"
mkdir -p "$DIR"
FILE="$DIR/jamaat-$(date -u +%Y%m%dT%H%M%SZ).sql.gz"
docker compose exec -T db pg_dump -U jamaat -d jamaat --no-owner | gzip -9 > "$FILE.part"
mv "$FILE.part" "$FILE"
ls -1t "$DIR"/jamaat-*.sql.gz | tail -n +"$((KEEP + 1))" | xargs -r rm -f
echo "backup: $FILE"
