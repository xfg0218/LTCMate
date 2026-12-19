#!/usr/bin/env bash
# LTCMate 出包脚本
# 用法：
#   bash scripts/package.sh                    # 本机平台
#   GOOS=linux GOARCH=amd64 bash scripts/package.sh  # 交叉编译 Linux
set -euo pipefail

# ── 配置 ──
APP_NAME="ltcmate"
BUILD_DIR="backend"
FRONTEND_DIR="frontend"
DIST_DIR="dist-release"
TIMESTAMP=$(date +%Y%m%d%H%M%S)
OS="${GOOS:-$(go env GOOS)}"
ARCH="${GOARCH:-$(go env GOARCH)}"
PACKAGE_NAME="ltcmate-${TIMESTAMP}-${OS}-${ARCH}"
STAGING_DIR="${DIST_DIR}/${PACKAGE_NAME}"

echo "==> Building LTCMate package for ${OS}/${ARCH}..."

# ── 清理 ──
rm -rf "${STAGING_DIR}"
mkdir -p "${STAGING_DIR}/ltcmate"

# ── 构建后端 ──
echo "==> Compiling Go binary..."
cd "${BUILD_DIR}"
CGO_ENABLED=0 GOOS="${OS}" GOARCH="${ARCH}" go build -o "${APP_NAME}" -ldflags="-s -w" ./cmd/server
cd ..
cp "${BUILD_DIR}/${APP_NAME}" "${STAGING_DIR}/ltcmate/"

# ── 构建前端 ──
echo "==> Building frontend..."
cd "${FRONTEND_DIR}"
npm ci --ignore-scripts 2>/dev/null || npm install
npm run build
cd ..
mkdir -p "${STAGING_DIR}/ltcmate/frontend"
cp -R "${FRONTEND_DIR}/dist" "${STAGING_DIR}/ltcmate/frontend/"

# ── 复制 SQL schema ──
echo "==> Copying SQL schema..."
mkdir -p "${STAGING_DIR}/ltcmate/sql"
cp -R sql/schema "${STAGING_DIR}/ltcmate/sql/"

# ── 复制部署配置 ──
echo "==> Copying deploy configs..."
cp deploy/ltcmate.env.example "${STAGING_DIR}/ltcmate/" 2>/dev/null || echo "# LTCMate env" > "${STAGING_DIR}/ltcmate/ltcmate.env.example"
cp deploy/ltcmate.service "${STAGING_DIR}/ltcmate/" 2>/dev/null || true

# ── 写入 VERSION ──
VERSION=$(cat VERSION 2>/dev/null || echo "0.0.0-dev")
echo "${VERSION}" > "${STAGING_DIR}/ltcmate/VERSION"

echo "==> Done: ${STAGING_DIR}/ltcmate/"
echo "    Size: $(du -sh "${STAGING_DIR}" | cut -f1)"
