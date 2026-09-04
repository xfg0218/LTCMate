#!/usr/bin/env bash
# LTC Menu Fix Script
# 自动检测并修复菜单折叠问题

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BACKEND_DIR="$ROOT_DIR/backend"
BINARY="$BACKEND_DIR/ltcmate-server"

echo "=========================================="
echo " LTC 菜单折叠功能自动修复脚本"
echo "=========================================="
echo ""

# Check if Go is installed
check_go() {
  if command -v go >/dev/null 2>&1; then
    echo "✅ Go 已安装: $(go version)"
    return 0
  else
    echo "❌ Go 未安装"
    return 1
  fi
}

# Install Go on macOS
install_go_macos() {
  echo ""
  echo "正在安装 Go..."
  
  if command -v brew >/dev/null 2>&1; then
    echo "使用 Homebrew 安装 Go..."
    brew install go
  else
    echo "⚠️ 未检测到 Homebrew,请手动安装 Go:"
    echo "  1. 访问 https://go.dev/dl/"
    echo "  2. 下载 Apple Silicon (ARM64) 版本"
    echo "  3. 双击安装包完成安装"
    echo ""
    read -p "按回车键继续(如果已手动安装 Go)..." 
  fi
  
  if check_go; then
    echo "✅ Go 安装成功!"
    return 0
  else
    echo "❌ Go 安装失败,请手动安装后重试"
    return 1
  fi
}

# Check backend binary age
check_binary_age() {
  if [ ! -f "$BINARY" ]; then
    echo "❌ 后端二进制文件不存在: $BINARY"
    return 1
  fi
  
  local binary_mtime
  binary_mtime=$(stat -f %m "$BINARY" 2>/dev/null || stat -c %Y "$BINARY" 2>/dev/null)
  local model_mtime
  model_mtime=$(stat -f %m "$BACKEND_DIR/internal/model/model.go" 2>/dev/null || stat -c %Y "$BACKEND_DIR/internal/model/model.go" 2>/dev/null)
  
  if [ "$binary_mtime" -lt "$model_mtime" ]; then
    echo "⚠️ 后端二进制文件比源代码旧,需要重新编译"
    echo "   二进制: $(date -r "$binary_mtime" '+%Y-%m-%d %H:%M:%S' 2>/dev/null || date -d "@$binary_mtime" '+%Y-%m-%d %H:%M:%S')"
    echo "   源代码: $(date -r "$model_mtime" '+%Y-%m-%d %H:%M:%S' 2>/dev/null || date -d "@$model_mtime" '+%Y-%m-%d %H:%M:%S')"
    return 1
  else
    echo "✅ 后端二进制文件是最新的"
    return 0
  fi
}

# Recompile backend
recompile_backend() {
  echo ""
  echo "=========================================="
  echo " 重新编译后端..."
  echo "=========================================="
  
  cd "$BACKEND_DIR"
  
  # Check if model.go has the fix
  if grep -q 'gorm:"column:parent_id"' internal/model/model.go; then
    echo "✅ 确认 model.go 包含 gorm:\"column:parent_id\" 修复"
  else
    echo "❌ model.go 缺少 gorm:\"column:parent_id\" 修复"
    echo "   请先添加修复后再重新编译"
    return 1
  fi
  
  # Build
  echo "正在编译..."
  if go build -o ltcmate-server ./cmd/server; then
    echo "✅ 编译成功!"
    ls -lh ltcmate-server | awk '{print "   文件大小: " $5 ", 修改时间: " $6 " " $7 " " $8}'
    return 0
  else
    echo "❌ 编译失败"
    return 1
  fi
}

# Restart backend service
restart_backend() {
  echo ""
  echo "=========================================="
  echo " 重启后端服务..."
  echo "=========================================="
  
  # Stop old process
  if pgrep -f "ltcmate-server" >/dev/null 2>&1; then
    echo "停止旧的后端进程..."
    pkill -f "ltcmate-server" || true
    sleep 2
  fi
  
  # Start new process
  echo "启动新的后端进程..."
  cd "$BACKEND_DIR"
  nohup ./ltcmate-server > logs/backend.log 2>&1 &
  local pid=$!
  echo "后端进程 PID: $pid"
  
  # Wait for startup
  echo "等待后端启动..."
  local i=0
  while [ $i -lt 30 ]; do
    if curl -s http://localhost:8080/health 2>/dev/null | grep -q '"status":"ok"'; then
      echo "✅ 后端已成功启动并就绪"
      return 0
    fi
    sleep 1
    i=$((i + 1))
    echo -n "."
  done
  
  echo ""
  echo "⚠️ 后端可能仍在初始化,请稍后检查日志: tail -f $BACKEND_DIR/logs/backend.log"
  return 0
}

# Verify fix
verify_fix() {
  echo ""
  echo "=========================================="
  echo " 验证修复效果..."
  echo "=========================================="
  
  echo "请访问以下页面进行验证:"
  echo ""
  echo "  📋 完整诊断页面: http://localhost:5173/menu-debug-complete.html"
  echo "   主应用页面:   http://localhost:5173"
  echo ""
  echo "验证步骤:"
  echo "  1. 打开诊断页面"
  echo "  2. 点击'清除缓存并自动登录'"
  echo "  3. 点击'分析 localStorage'"
  echo "  4. 确认看到: '有 parentId 字段: ✅ 是'"
  echo "  5. 返回主应用,点击'线索获取'等父菜单"
  echo "  6. 确认能看到展开箭头和子菜单列表"
  echo ""
  
  open "http://localhost:5173/menu-debug-complete.html" 2>/dev/null || true
}

# Main execution
main() {
  echo "步骤 1: 检查 Go 环境"
  echo "------------------------------------------"
  if ! check_go; then
    if [[ "$OSTYPE" == "darwin"* ]]; then
      if ! install_go_macos; then
        echo ""
        echo "=========================================="
        echo " ⚠️ 无法自动安装 Go,请使用临时前端修复方案"
        echo "=========================================="
        echo ""
        echo "请查看修复指南: $ROOT_DIR/MENU_FIX_INSTRUCTIONS.md"
        echo "找到'方案 B: 临时前端修复'部分并按照说明操作"
        exit 1
      fi
    else
      echo "❌ 请手动安装 Go 后重试: https://go.dev/dl/"
      exit 1
    fi
  fi
  
  echo ""
  echo "步骤 2: 检查后端二进制文件"
  echo "------------------------------------------"
  if ! check_binary_age; then
    echo ""
    read -p "是否立即重新编译后端? (y/n): " choice
    case "$choice" in
      y|Y)
        if ! recompile_backend; then
          echo "❌ 编译失败,请查看错误信息"
          exit 1
        fi
        ;;
      n|N)
        echo "跳过编译,使用现有二进制文件"
        ;;
      *)
        echo "无效输入,跳过编译"
        ;;
    esac
  fi
  
  echo ""
  echo "步骤 3: 重启后端服务"
  echo "------------------------------------------"
  read -p "是否重启后端服务以应用更改? (y/n): " choice
  case "$choice" in
    y|Y)
      if ! restart_backend; then
        echo "❌ 重启失败,请手动重启"
        exit 1
      fi
      ;;
    n|N)
      echo "请手动重启后端服务: pkill ltcmate-server && cd backend && ./ltcmate-server"
      ;;
    *)
      echo "无效输入,跳过重启"
      ;;
  esac
  
  echo ""
  echo "步骤 4: 验证修复"
  echo "------------------------------------------"
  verify_fix
  
  echo ""
  echo "=========================================="
  echo " ✅ 修复流程完成!"
  echo "=========================================="
  echo ""
  echo "📖 详细文档: $ROOT_DIR/MENU_FIX_INSTRUCTIONS.md"
  echo " 诊断工具: http://localhost:5173/menu-debug-complete.html"
  echo ""
}

# Run main
main "$@"
