# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: navigation.spec.cjs >> Navigation & Page Access >> should navigate to /orders
- Location: e2e/navigation.spec.cjs:18:5

# Error details

```
Error: expect(page).toHaveURL(expected) failed

Expected pattern: /\/workbench$/
Received string:  "http://127.0.0.1:5175/login"
Timeout: 15000ms

Call log:
  - Expect "toHaveURL" with timeout 15000ms
    12 × locator resolved to <html lang="zh-CN">…</html>
       - unexpected value "http://127.0.0.1:5175/login"

```

```yaml
- main:
  - heading "LTCMate" [level=1]
  - paragraph: 线索到现金 · 一体化经营平台
  - text: 用户名
  - textbox "用户名":
    - /placeholder: 请输入用户名
    - text: admin
  - text: 密码
  - textbox "密码":
    - /placeholder: 请输入密码
    - text: admin123
  - button "显示密码": 👁
  - button "登录中..." [disabled]
  - paragraph: 登录即表示同意平台使用条款与数据安全策略
```

```
Error: 所有已发起请求应完成

所有已发起请求应完成

expect(received).toBe(expected) // Object.is equality

Expected: 0
Received: 6

Call Log:
- Timeout 10000ms exceeded while waiting on the predicate
```

```
Tearing down "context" exceeded the test timeout of 30000ms.
```