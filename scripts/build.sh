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
IMAGE_NAME="discipline"
IMAGE_TAG="latest"
ARCHIVE="/tmp/${IMAGE_NAME}.tar.gz"

echo "==> Building image ${IMAGE_NAME}:${IMAGE_TAG}..."
docker build -t "${IMAGE_NAME}:${IMAGE_TAG}" .

echo "==> Saving image to ${ARCHIVE}..."
docker save "${IMAGE_NAME}:${IMAGE_TAG}" | gzip > "${ARCHIVE}"

echo "==> Sending files to ${VPS_USER}@${VPS_HOST}:${VPS_DEPLOY_DIR}..."
ssh "${VPS_USER}@${VPS_HOST}" "mkdir -p ${VPS_DEPLOY_DIR}"
scp "${ARCHIVE}" "${VPS_USER}@${VPS_HOST}:${VPS_DEPLOY_DIR}/${IMAGE_NAME}.tar.gz"
scp docker-compose.prod.yml "${VPS_USER}@${VPS_HOST}:${VPS_DEPLOY_DIR}/docker-compose.yml"
scp scripts/deploy.sh "${VPS_USER}@${VPS_HOST}:${VPS_DEPLOY_DIR}/deploy.sh"

echo "==> Triggering deploy on VPS..."
ssh "${VPS_USER}@${VPS_HOST}" "bash ${VPS_DEPLOY_DIR}/deploy.sh"

echo "==> Cleaning up local archive..."
rm -f "${ARCHIVE}"

echo "==> Deploy complete."
