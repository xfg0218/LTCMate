#!/usr/bin/env bash
# Verify menu fix by checking API response

echo "=========================================="
echo " 验证菜单折叠功能修复"
echo "=========================================="
echo ""

# Login and get menus
echo "1. 登录并获取菜单数据..."
RESPONSE=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"Admin@123456"}')

# Extract token
TOKEN=$(echo "$RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

if [ -z "$TOKEN" ]; then
  echo "❌ 登录失败,无法获取 token"
  echo "响应: $RESPONSE"
  exit 1
fi

echo "✅ 登录成功"
echo ""

# Get menus
echo "2. 检查菜单数据结构..."
MENUS_RESPONSE=$(curl -s http://localhost:8080/api/auth/menus \
  -H "Authorization: Bearer $TOKEN")

# Count menus
MENU_COUNT=$(echo "$MENUS_RESPONSE" | grep -o '"id":"menu-[^"]*"' | wc -l | tr -d ' ')
echo "   总菜单数: $MENU_COUNT"

# Check for parentId field
PARENT_ID_COUNT=$(echo "$MENUS_RESPONSE" | grep -o '"parentId":"[^"]*"' | wc -l | tr -d ' ')
echo "   有 parentId 的菜单数: $PARENT_ID_COUNT"

# Check specific menus
echo ""
echo "3. 检查关键菜单的 parentId:"

# Extract stage1 menu info
STAGE1_INFO=$(echo "$MENUS_RESPONSE" | grep -A 5 '"id":"menu-stage1"' | head -10)
echo "   - 线索获取 (menu-stage1):"
if echo "$STAGE1_INFO" | grep -q '"parentId"'; then
  PARENT=$(echo "$STAGE1_INFO" | grep -o '"parentId":"[^"]*"' | cut -d'"' -f4)
  echo "     parentId: $PARENT"
else
  echo "     parentId: (空)"
fi

# Check if stage1 has children in the tree
LEADS_PARENT=$(echo "$MENUS_RESPONSE" | grep -B 2 '"id":"menu-leads"' | grep -o '"parentId":"[^"]*"' | cut -d'"' -f4)
echo "   - 线索管理 (menu-leads):"
echo "     parentId: ${LEADS_PARENT:-'(空)'}"

CULTIVATION_PARENT=$(echo "$MENUS_RESPONSE" | grep -B 2 '"id":"menu-cultivation"' | grep -o '"parentId":"[^"]*"' | cut -d'"' -f4)
echo "   - 线索培育 (menu-cultivation):"
echo "     parentId: ${CULTIVATION_PARENT:-'(空)'}"

CUSTOMERS_PARENT=$(echo "$MENUS_RESPONSE" | grep -B 2 '"id":"menu-customers"' | grep -o '"parentId":"[^"]*"' | cut -d'"' -f4)
echo "   - 客户开发 (menu-customers):"
echo "     parentId: ${CUSTOMERS_PARENT:-'(空)'}"

echo ""
echo "=========================================="
if [ "$PARENT_ID_COUNT" -gt 0 ] && [ "$LEADS_PARENT" = "menu-stage1" ]; then
  echo " ✅ 修复成功!"
  echo ""
  echo "后端已正确返回 parentId 字段,前端应该能构建菜单树了。"
  echo ""
  echo "下一步:"
  echo "  1. 访问 http://localhost:5173"
  echo "  2. 清除浏览器缓存 (Cmd+Shift+R)"
  echo "  3. 重新登录"
  echo "  4. 点击'线索获取',应该能看到展开箭头和子菜单"
else
  echo " ⚠️ 可能仍有问题"
  echo ""
  echo "如果 parentId 仍为空,请检查:"
  echo "  - 数据库中 parent_id 是否正确设置"
  echo "  - 后端日志是否有错误"
fi
echo "=========================================="
