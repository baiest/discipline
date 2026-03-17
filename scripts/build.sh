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

APP_IMAGES=("discipline-bot" "discipline-auth" "discipline-api")
TARGETS=("bot" "auth" "api")
INFRA_IMAGES=("nginx:alpine" "cloudflare/cloudflared:latest")
ARCHIVE="discipline-all.tar.gz"

echo "==> Building app images..."
for i in "${!APP_IMAGES[@]}"; do
    echo "    → ${APP_IMAGES[$i]}:latest (target: ${TARGETS[$i]})"
    docker build --target "${TARGETS[$i]}" -t "${APP_IMAGES[$i]}:latest" .
done

echo "==> Pulling infra images..."
for image in "${INFRA_IMAGES[@]}"; do
    echo "    → ${image}"
    docker pull "${image}"
done

echo "==> Saving all images to ${ARCHIVE}..."
docker save "${APP_IMAGES[@]/%/:latest}" "${INFRA_IMAGES[@]}" | gzip > "${ARCHIVE}"

echo "==> Sending images to ${VPS_USER}@${VPS_HOST}:${VPS_DEPLOY_DIR}..."
ssh "${VPS_USER}@${VPS_HOST}" "mkdir -p ${VPS_DEPLOY_DIR}"
scp "${ARCHIVE}" "${VPS_USER}@${VPS_HOST}:${VPS_DEPLOY_DIR}/${ARCHIVE}"

echo "==> Triggering deploy on VPS..."
ssh "${VPS_USER}@${VPS_HOST}" "DEPLOY_DIR=${VPS_DEPLOY_DIR} bash ${VPS_DEPLOY_DIR}/scripts/deploy.sh"

echo "==> Cleaning up local archive..."
rm -f "${ARCHIVE}"

echo "==> Deploy complete."
