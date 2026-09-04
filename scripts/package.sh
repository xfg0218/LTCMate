#!/usr/bin/env bash
# LTCMate 发布包构建脚本（二进制部署，不依赖 Docker）
#
# 产物：dist-release/ltcmate-<时间戳>-<os>-<arch>.tar.gz
# 包内结构：
#   ltcmate/
#   ├── ltcmate-server             # 后端二进制（静态编译，CGO_ENABLED=0）
#   ├── frontend/dist/             # 前端静态资源（后端自动探测托管）
#   ├── sql/                       # 建表+种子脚本（INIT_SQL=1 时启动加载）
#   ├── ltcmate.env.example        # 环境配置样例
#   └── ltcmate.service            # systemd 服务单元
#
# 用法：
#   bash scripts/package.sh                  # 构建当前平台发布包
#   GOOS=linux GOARCH=amd64 bash scripts/package.sh   # 交叉编译 Linux 发布包

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="$ROOT/dist-release"
GOOS="${GOOS:-$(go env GOOS)}"
GOARCH="${GOARCH:-$(go env GOARCH)}"
STAGE="$OUT_DIR/ltcmate"
TS="$(date +%Y%m%d-%H%M)"
PKG_NAME="ltcmate-${TS}-${GOOS}-${GOARCH}"

echo "==> 构建前端 (npm run build)..."
(cd "$ROOT/frontend" && npm run build)

echo "==> 编译后端 (GOOS=$GOOS GOARCH=$GOARCH, CGO_ENABLED=0)..."
rm -rf "$STAGE"
mkdir -p "$STAGE/frontend"
(cd "$ROOT/backend" && CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
  go build -ldflags="-s -w" -o "$STAGE/ltcmate-server" ./cmd/server)

echo "==> 组装发布目录..."
cp -R "$ROOT/frontend/dist" "$STAGE/frontend/dist"
cp -R "$ROOT/sql" "$STAGE/sql"
cp "$ROOT/deploy/ltcmate.env.example" "$STAGE/ltcmate.env.example"
cp "$ROOT/deploy/ltcmate.service" "$STAGE/ltcmate.service"
printf '%s\n' "$TS ($GOOS/$GOARCH)" > "$STAGE/VERSION"

echo "==> 打包 $PKG_NAME.tar.gz ..."
(cd "$OUT_DIR" && tar czf "$PKG_NAME.tar.gz" ltcmate)
rm -rf "$STAGE"

echo ""
echo "✅ 发布包: $OUT_DIR/$PKG_NAME.tar.gz"
echo "   部署步骤见 deploy/README.md"
