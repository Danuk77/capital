#!/usr/bin/env bash
# Dumps the local Postgres database to a timestamped SQL file.
#
# Usage: scripts/backup-db.sh [output-dir]
#   output-dir   where to write the backup (default: <repo>/backups)
#
# Restore with:
#   docker compose -f db.compose.yaml exec -T db \
#     sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < backups/<file>.sql

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
COMPOSE_FILE="$ROOT_DIR/db.compose.yaml"
BACKUP_DIR="${1:-$ROOT_DIR/backups}"

compose() {
	docker compose -f "$COMPOSE_FILE" --env-file "$ROOT_DIR/.env" "$@"
}

if [[ -z "$(compose ps --status running --quiet db)" ]]; then
	echo "Error: the db container is not running. Start it with:" >&2
	echo "  docker compose -f db.compose.yaml up -d" >&2
	exit 1
fi

mkdir -p "$BACKUP_DIR"
BACKUP_FILE="$BACKUP_DIR/capital-$(date +%Y%m%d-%H%M%S).sql"
TMP_FILE="$BACKUP_FILE.partial"

# Remove the partial file if the dump fails, so a broken backup is never left behind.
trap 'rm -f "$TMP_FILE"' EXIT

echo "==> Backing up database..."
# Credentials come from the container's own environment, so nothing is passed on the command line.
compose exec -T db sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --clean --if-exists' >"$TMP_FILE"

mv "$TMP_FILE" "$BACKUP_FILE"
echo "==> Backup written to $BACKUP_FILE ($(du -h "$BACKUP_FILE" | cut -f1))"
