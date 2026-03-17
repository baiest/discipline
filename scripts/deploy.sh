#!/usr/bin/env bash
# Run on the VPS. Called automatically by build.sh, or manually.
# Optional:
#   DEPLOY_DIR (default: /opt/discipline)
set -euo pipefail

DEPLOY_DIR="${DEPLOY_DIR:-/opt/discipline}"

mkdir -p "${DEPLOY_DIR}"
cd "${DEPLOY_DIR}"

echo "==> Pulling latest code..."
git pull

ARCHIVE="discipline-all.tar.gz"

echo "==> Loading images..."
docker load < "${DEPLOY_DIR}/${ARCHIVE}"

echo "==> Restarting services..."
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --remove-orphans

echo "==> Cleaning up archive..."
rm -f "${DEPLOY_DIR}/${ARCHIVE}"

echo "==> Done. Container status:"
docker compose -f docker-compose.yml -f docker-compose.prod.yml ps
