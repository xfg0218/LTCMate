#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BINARY="$ROOT_DIR/ltcmate"

build() {
  command -v npm >/dev/null 2>&1 || { echo "错误: 未找到 npm" >&2; exit 1; }
  command -v go >/dev/null 2>&1 || { echo "错误: 未找到 go" >&2; exit 1; }

  echo "==> 构建前端"
  if [[ ! -d "$ROOT_DIR/frontend/node_modules" ]]; then
    (cd "$ROOT_DIR/frontend" && npm ci --ignore-scripts)
  fi
  (cd "$ROOT_DIR/frontend" && npm run build)

  echo "==> 编译 ltcmate"
  (cd "$ROOT_DIR/backend" && CGO_ENABLED=0 go build -ldflags="-s -w" -o "$BINARY" ./cmd/server)
  echo "==> 构建完成: $BINARY"
}

ensure_binary() {
  if [[ ! -x "$BINARY" ]]; then
    build
  fi
}

usage() {
  cat <<'EOF'
用法:
  bash ltcmate.sh build
  bash ltcmate.sh start [--env FILE]
  bash ltcmate.sh stop
  bash ltcmate.sh restart [--env FILE]
  bash ltcmate.sh status
  bash ltcmate.sh logs
  bash ltcmate.sh init [--env FILE] FILE...
  bash ltcmate.sh serve [--env FILE]
  bash ltcmate.sh help
EOF
}

command="${1:-help}"
case "$command" in
  build)
    shift
    [[ $# -eq 0 ]] || { echo "错误: build 不接受参数" >&2; exit 2; }
    build
    ;;
  start|restart)
    build
    exec "$BINARY" "$@"
    ;;
  stop|status|logs|init|serve)
    ensure_binary
    exec "$BINARY" "$@"
    ;;
  help|-h|--help)
    usage
    ;;
  *)
    echo "错误: 未知命令 $command" >&2
    usage >&2
    exit 2
    ;;
esac
