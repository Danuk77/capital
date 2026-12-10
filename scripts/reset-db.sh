#!/usr/bin/env bash
# Wipes the local database (containers + volumes), starts a fresh one,
# and runs the GORM migrations against it.
#
# DEVELOPMENT ONLY: never run this against production. Back up any data first.
#
# Usage: scripts/reset-db.sh [-y|--yes]
#   -y, --yes   skip the confirmation prompt

set -euo pipefail

# Resolve paths relative to the repo root, so the script works from any directory.
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
COMPOSE_FILE="$ROOT_DIR/db.compose.yaml"
API_DIR="$ROOT_DIR/api"

compose() {
	docker compose -f "$COMPOSE_FILE" --env-file "$ROOT_DIR/.env" "$@"
}

cat >&2 <<'EOF'
================================================================
  WARNING: DEVELOPMENT USE ONLY
  This script permanently deletes the database and its volumes.
  Never run it against a production environment.
  Back up any data you want to keep first: scripts/backup-db.sh
================================================================
EOF

if [[ "${1:-}" != "-y" && "${1:-}" != "--yes" ]]; then
	read -r -p "This deletes ALL local database data. Continue? [y/N] " answer
	if [[ ! "$answer" =~ ^[Yy]$ ]]; then
		echo "Aborted."
		exit 1
	fi
fi

echo "==> Stopping containers and removing volumes..."
compose down --volumes --remove-orphans

echo "==> Starting fresh database (waiting until healthy)..."
compose up -d --wait

echo "==> Running migrations..."
(cd "$API_DIR" && go run ./cmd/migrate)

echo "==> Done. Database has been reset and migrated."
