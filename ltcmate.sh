#!/usr/bin/env bash
# LTCMate control script.
#
# Usage:
#   bash ltcmate.sh start      # 启动（后台 nohup），端口被占用则先停掉占用者
#   bash ltcmate.sh stop       # 停止运行中的进程
#   bash ltcmate.sh restart    # 重启
#   bash ltcmate.sh status     # 查看运行状态
#   bash ltcmate.sh logs       # 查看最近日志（frontend/backend）
#   bash ltcmate.sh help       # 显示帮助

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="$ROOT_DIR/backend"
FRONTEND_DIR="$ROOT_DIR/frontend"
RUN_DIR="$ROOT_DIR/.run"
LOG_DIR="$RUN_DIR/logs"

# 加载数据库等环境配置(P0 凭证修复:源码不再内置凭证,统一走 env 文件)
ENV_FILE="$ROOT_DIR/deploy/ltcmate.env"
if [[ -f "$ENV_FILE" ]]; then
  set -a
  # shellcheck disable=SC1090
  source "$ENV_FILE"
  set +a
fi

BACKEND_PORT="${PORT:-8080}"
FRONTEND_PORT=5173

BACKEND_PID_FILE="$RUN_DIR/backend.pid"
FRONTEND_PID_FILE="$RUN_DIR/frontend.pid"
BACKEND_LOG="$LOG_DIR/backend.log"
FRONTEND_LOG="$LOG_DIR/frontend.log"

mkdir -p "$RUN_DIR" "$LOG_DIR"

# ---------- helpers ----------
# Print PIDs listening on a port (empty if none).
port_pids() {
  lsof -nP -iTCP:"$1" -sTCP:LISTEN -t 2>/dev/null | sort -u || true
}

# Kill any process holding a port. No-op if the port is free.
free_port() {
  local port="$1" pid
  for pid in $(port_pids "$port"); do
    echo "  端口 $port 被 PID $pid ($(ps -o comm= -p "$pid" 2>/dev/null || echo '?')) 占用，正在停止..."
    kill "$pid" 2>/dev/null || true
  done
}

# Free both service ports and wait until released.
free_ports() {
  free_port "$BACKEND_PORT"
  free_port "$FRONTEND_PORT"
  local i=0
  while [ "$i" -lt 6 ]; do
    if [ -z "$(port_pids "$BACKEND_PORT")" ] && [ -z "$(port_pids "$FRONTEND_PORT")" ]; then
      break
    fi
    i=$((i + 1)); sleep 1
  done
}

is_alive() { [ -n "${1:-}" ] && kill -0 "$1" 2>/dev/null; }

# Launch a nohup background job in a subshell and record its PID to a file.
# `exec` makes the subshell become the server process, so $! is the real PID.
# Args: work_dir log_file pid_file -- <command...>
launch_bg() {
  local work_dir="$1" log_file="$2" pid_file="$3"; shift 3
  ( cd "$work_dir" && exec nohup "$@" >"$log_file" 2>&1 & echo $! ) >"$pid_file"
}

# ---------- start (background, nohup) ----------
start_backend() {
  if [ -x "$BACKEND_DIR/ltcmate-server" ]; then
    launch_bg "$BACKEND_DIR" "$BACKEND_LOG" "$BACKEND_PID_FILE" ./ltcmate-server
  elif command -v go >/dev/null 2>&1; then
    launch_bg "$BACKEND_DIR" "$BACKEND_LOG" "$BACKEND_PID_FILE" go run ./cmd/server
  else
    echo "错误: 未找到 go，且没有预编译的 ltcmate-server 二进制。" >&2
    exit 1
  fi
}

start_frontend() {
  if [ ! -x "$FRONTEND_DIR/node_modules/.bin/vite" ]; then
    echo "安装前端依赖..."
    ( cd "$FRONTEND_DIR" && npm install >"$FRONTEND_LOG" 2>&1 )
  fi
  if [ ! -x "$FRONTEND_DIR/node_modules/.bin/vite" ]; then
    echo "错误: 前端依赖安装失败，缺少 vite。" >&2
    exit 1
  fi
  # Node 会把 SIGHUP 复位为默认处理（nohup 对其无效），启动方会话结束时
  # vite 会被 SIGHUP 杀掉；预载 ignore-sighup.cjs 屏蔽该信号。
  NODE_OPTIONS="--require $ROOT_DIR/scripts/ignore-sighup.cjs" \
    launch_bg "$FRONTEND_DIR" "$FRONTEND_LOG" "$FRONTEND_PID_FILE" ./node_modules/.bin/vite --host
}

start() {
  echo "释放端口（如有占用）..."
  free_ports
  echo "启动 backend..."
  start_backend
  echo "启动 frontend..."
  start_frontend
  echo "等待服务就绪..."
  local i=0
  while [ "$i" -lt 20 ]; do
    if [ -n "$(port_pids "$BACKEND_PORT")" ] && [ -n "$(port_pids "$FRONTEND_PORT")" ]; then
      break
    fi
    i=$((i + 1)); sleep 1
  done
  # Backend 先监听端口再后台初始化数据库：/health 从 starting 变为 ok 才算就绪。
  # 已有表结构时通常秒级；空库首次建表或 AUTOMIGRATE=1 强制迁移可能需要数分钟。
  local waited=0
  while [ "$waited" -lt 480 ]; do
    if curl -s -m 3 "http://127.0.0.1:$BACKEND_PORT/health" 2>/dev/null | grep -q '"status":"ok"'; then
      echo "Backend 已就绪（等待 ${waited}s）"
      break
    fi
    if [ $((waited % 15)) -eq 0 ]; then
      echo "  Backend 数据库初始化中（已等待 ${waited}s，期间页面可访问、登录暂不可用）..."
    fi
    sleep 3
    waited=$((waited + 3))
  done
  if [ "$waited" -ge 480 ]; then
    echo "警告: 等待 Backend 就绪超时（480s），可稍后查看 http://localhost:$BACKEND_PORT/health"
  fi
  echo ""
  status
  echo ""
  echo "Frontend: http://localhost:$FRONTEND_PORT"
  echo "Backend : http://localhost:$BACKEND_PORT  (health: http://localhost:$BACKEND_PORT/health)"
  echo "日志: $BACKEND_LOG / $FRONTEND_LOG"
}

# ---------- stop ----------
stop() {
  echo "停止 LTCMate..."
  local f pid
  for f in "$BACKEND_PID_FILE" "$FRONTEND_PID_FILE"; do
    if [ -f "$f" ]; then
      pid="$(cat "$f" 2>/dev/null || true)"
      if is_alive "$pid"; then
        kill "$pid" 2>/dev/null || true
        echo "  已停止 PID $pid"
      fi
      rm -f "$f"
    fi
  done
  # 清理端口上残留的监听进程（确保彻底释放）
  free_port "$BACKEND_PORT"
  free_port "$FRONTEND_PORT"
  sleep 1
  echo "已停止。"
}

# ---------- status ----------
print_status() {
  local port="$1" pidfile="$2" name="$3" pid listeners
  pid="$(cat "$pidfile" 2>/dev/null || true)"
  listeners="$(port_pids "$port" | tr '\n' ' ' | sed 's/ *$//')"
  if is_alive "$pid"; then
    echo "$name: 运行中 (PID $pid)  端口 :$port"
  elif [ -n "$listeners" ]; then
    echo "$name: pidfile 无效，但端口 $port 被其他进程占用 (PID $listeners)"
  else
    echo "$name: 已停止  端口 :$port 空闲"
  fi
}

status() {
  print_status "$BACKEND_PORT" "$BACKEND_PID_FILE" "Backend "
  print_status "$FRONTEND_PORT" "$FRONTEND_PID_FILE" "Frontend"
}

# ---------- logs ----------
logs() {
  local f
  for f in "$FRONTEND_LOG" "$BACKEND_LOG"; do
    echo "===== $f (tail) ====="
    [ -f "$f" ] && tail -n 30 "$f" || echo "(无日志)"
  done
}

usage() {
  sed -n '3,12p' "$0"
}

# ---------- dispatch ----------
cmd="${1:-help}"
case "$cmd" in
  start)   start ;;
  stop)    stop ;;
  restart) stop; start ;;
  status)  status ;;
  logs)    logs ;;
  help|-h|--help) usage ;;
  *) echo "未知命令: $cmd" >&2; usage; exit 1 ;;
esac
