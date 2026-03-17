#!/usr/bin/env bash
# Run from repo root on your LOCAL machine.
# Required env vars:
#   VPS_HOST  — IP or hostname of your VPS
# Optional:
#   VPS_USER       (default: root)
#   VPS_DEPLOY_DIR (default: /opt/discipline)
set -euo pipefail

: "${VPS_HOST:?Set VPS_HOST before running (e.g. export VPS_HOST=your.vps.host)}"
VPS_USER="${VPS_USER:-root}"
VPS_DEPLOY_DIR="${VPS_DEPLOY_DIR:-/opt/discipline}"

IMAGES=("discipline-bot" "discipline-auth" "discipline-api" )
TARGETS=("bot" "auth" "api")
ARCHIVE="/tmp/discipline-all.tar.gz"

echo "==> Building images..."
for i in "${!IMAGES[@]}"; do
    echo "    → ${IMAGES[$i]}:latest (target: ${TARGETS[$i]})"
    docker build --target "${TARGETS[$i]}" -t "${IMAGES[$i]}:latest" .
done

echo "==> Saving images to ${ARCHIVE}..."
docker save "${IMAGES[@]/%/:latest}" | gzip > "${ARCHIVE}"

echo "==> Sending files to ${VPS_USER}@${VPS_HOST}:${VPS_DEPLOY_DIR}..."
ssh "${VPS_USER}@${VPS_HOST}" "mkdir -p ${VPS_DEPLOY_DIR}/scripts"
scp "${ARCHIVE}" \
    docker-compose.yml docker-compose.prod.yml \
    nginx.conf cloudflared-config.yml \
    "${VPS_USER}@${VPS_HOST}:${VPS_DEPLOY_DIR}/"
scp scripts/deploy.sh "${VPS_USER}@${VPS_HOST}:${VPS_DEPLOY_DIR}/scripts/deploy.sh"

echo "==> Triggering deploy on VPS..."
ssh "${VPS_USER}@${VPS_HOST}" "DEPLOY_DIR=${VPS_DEPLOY_DIR} bash ${VPS_DEPLOY_DIR}/scripts/deploy.sh"

echo "==> Cleaning up local archive..."
rm -f "${ARCHIVE}"

echo "==> Deploy complete."
