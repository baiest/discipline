#!/usr/bin/env bash
# Run on the VPS. Called automatically by build.sh, or manually.
# Optional:
#   DEPLOY_DIR (default: /opt/discipline)
set -euo pipefail

DEPLOY_DIR="${DEPLOY_DIR:-/opt/discipline}"
IMAGE_NAME="discipline"

mkdir -p "${DEPLOY_DIR}"
cd "${DEPLOY_DIR}"

echo "==> Loading image..."
docker load < "${DEPLOY_DIR}/${IMAGE_NAME}.tar.gz"

echo "==> Restarting bot..."
docker compose -f docker-compose.prod.yml up -d --remove-orphans

echo "==> Cleaning up archive..."
rm -f "${DEPLOY_DIR}/${IMAGE_NAME}.tar.gz"

echo "==> Done. Container status:"
docker compose ps
