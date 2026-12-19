# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: i18n.spec.cjs >> 已打开的伙伴弹窗跟随语言切换且不改变表单枚举值
- Location: e2e/i18n.spec.cjs:45:1

# Error details

```
Test timeout of 30000ms exceeded.
```

```
Error: 不允许未声明的 HTTP 错误、console.error 或 pageerror

expect(received).toEqual(expected) // deep equality

- Expected  - 1
+ Received  + 3

- Array []
+ Array [
+   "console.error: Failed to load module script: Expected a JavaScript-or-Wasm module script but the server responded with a MIME type of \"application/json\". Strict MIME type checking is enforced for module scripts per HTML spec. (http://127.0.0.1:5176/src/api/client.js)",
+ ]
```

```
Error: locator.click: Test timeout of 30000ms exceeded.
Call log:
  - waiting for getByRole('button', { name: '+ 新建伙伴', exact: true })

```

# Test source

```ts
  1  | const { test, expect } = require('./fixtures.cjs')
  2  | 
  3  | // UI contract fixtures only: no production API or database writes.
  4  | async function seedLocalePage(page) {
  5  |   await page.addInitScript(() => {
  6  |     localStorage.setItem('ltc.token', 'i18n-test-access')
  7  |     localStorage.setItem('ltc.user', JSON.stringify({ id: 'i18n-user', name: 'Test User', isAdmin: true }))
  8  |     localStorage.setItem('ltc.perms', '[]')
  9  |     localStorage.setItem('ltc.menus', '[]')
  10 |     if (!localStorage.getItem('ltc.locale')) localStorage.setItem('ltc.locale', 'zh-CN')
  11 |   })
  12 |   await page.route('**/api/**', route => {
  13 |     const path = new URL(route.request().url()).pathname
  14 |     const data = path === '/api/lifecycle/stats'
  15 |       ? { byStage: [{ k: 'growth', v: 2 }], byChurnRisk: [{ k: 'none', v: 2 }] }
  16 |       : path.endsWith('/unread-count') ? { count: 0 } : []
  17 |     return route.fulfill({ json: { code: 0, message: 'success', data } })
  18 |   })
  19 | }
  20 | 
  21 | async function toggleLanguage(page, label) {
  22 |   await page.locator('.user-chip').click()
  23 |   await page.locator('.user-dropdown .dropdown-label').filter({ hasText: new RegExp(`^${label}$`) }).click()
  24 | }
  25 | 
  26 | test('语言切换即时更新页面和状态标签，刷新保留偏好并能切回中文', async ({ page }) => {
  27 |   await seedLocalePage(page)
  28 |   const errors = []
  29 |   page.on('pageerror', error => errors.push(error.message))
  30 |   await page.goto('/lifecycle')
  31 |   await expect(page.locator('.page-title')).toHaveText('客户生命周期')
  32 |   await expect(page.locator('.lifecycle-grid')).toContainText('成长期')
  33 |   await toggleLanguage(page, 'English')
  34 |   await expect(page.locator('.page-title')).toHaveText('Customer Lifecycle')
  35 |   await expect(page.locator('.lifecycle-grid')).not.toContainText('成长期')
  36 |   expect(await page.evaluate(() => localStorage.getItem('ltc.locale'))).toBe('en-US')
  37 |   await page.reload()
  38 |   await expect(page.locator('.page-title')).toHaveText('Customer Lifecycle')
  39 |   await toggleLanguage(page, '中文')
  40 |   await expect(page.locator('.page-title')).toHaveText('客户生命周期')
  41 |   await expect(page.locator('.lifecycle-grid')).toContainText('成长期')
  42 |   expect(errors).toEqual([])
  43 | })
  44 | 
  45 | test('已打开的伙伴弹窗跟随语言切换且不改变表单枚举值', async ({ page }) => {
  46 |   await seedLocalePage(page)
  47 |   await page.goto('/partners')
> 48 |   await page.getByRole('button', { name: '+ 新建伙伴', exact: true }).click()
     |                                                                   ^ Error: locator.click: Test timeout of 30000ms exceeded.
  49 |   const modal = page.locator('.modal')
  50 |   await expect(modal.locator('h3')).toHaveText('新建伙伴')
  51 |   // The modal covers the sidebar. Exercise the same store action without closing it.
  52 |   await page.evaluate(async () => {
  53 |     const { useAppStore } = await import('/src/stores/app.js')
  54 |     useAppStore().setLocale('en-US')
  55 |   })
  56 |   await expect(modal.locator('h3')).toHaveText('New Partner')
  57 |   await expect(modal.locator('select')).toHaveValue('integrator')
  58 |   await expect(modal.locator('option[value="integrator"]')).toHaveText('Integrator')
  59 |   await expect(modal.getByRole('button', { name: 'Save', exact: true })).toBeVisible()
  60 | })
  61 | 
```