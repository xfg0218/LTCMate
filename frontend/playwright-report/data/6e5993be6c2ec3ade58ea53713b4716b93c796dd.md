# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: ltc-flow.spec.cjs >> Project Management Deep Dive >> should load project detail with category nav
- Location: e2e/ltc-flow.spec.cjs:42:3

# Error details

```
Test timeout of 30000ms exceeded while running "beforeEach" hook.
```

```
Error: expect(page).toHaveURL(expected) failed

Expected pattern: /\/workbench$/
Received string:  "http://127.0.0.1:5176/login"
Timeout: 15000ms

Call log:
  - Expect "toHaveURL" with timeout 15000ms
    10 × locator resolved to <html lang="zh-CN">…</html>
       - unexpected value "http://127.0.0.1:5176/login"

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
Received: 1

Call Log:
- Timeout 10000ms exceeded while waiting on the predicate
```

# Test source

```ts
  1  | const { test: base, expect } = require('@playwright/test');
  2  | const { createErrorPolicy } = require('./error-policy.cjs');
  3  | const requestsByContext = new WeakMap();
  4  | 
  5  | const test = base.extend({
  6  |   allowInvalidLogin: [false, { option: true }],
  7  |   strictBrowserErrors: [async ({ context, allowInvalidLogin }, use) => {
  8  |     const policy = createErrorPolicy(allowInvalidLogin);
  9  |     const errors = [];
  10 |     const pending = new Set();
  11 |     requestsByContext.set(context, pending);
  12 |     const onRequest = request => pending.add(request);
  13 |     const onComplete = request => pending.delete(request);
  14 |     const onResponse = response => {
  15 |       const failure = policy.response(response.request().method(), response.url(), response.status());
  16 |       if (failure) errors.push(failure);
  17 |     };
  18 |     const onConsole = message => {
  19 |       const failure = policy.console(message.type(), message.text(), message.location().url, message.args().length);
  20 |       if (failure) errors.push(failure);
  21 |     };
  22 |     const onPageError = event => errors.push(`pageerror: ${event.error().stack || event.error().message}`);
  23 |     context.on('request', onRequest);
  24 |     context.on('requestfinished', onComplete);
  25 |     context.on('requestfailed', onComplete);
  26 |     context.on('response', onResponse);
  27 |     context.on('console', onConsole);
  28 |     context.on('weberror', onPageError);
  29 |     try {
  30 |       await use();
  31 |       // Do not finish a test while a late API failure is still in flight.
> 32 |       await expect.poll(() => pending.size, { timeout: 10000, message: '所有已发起请求应完成' }).toBe(0);
     |                                                                                        ^ Error: 所有已发起请求应完成
  33 |     } finally {
  34 |       context.off('request', onRequest);
  35 |       context.off('requestfinished', onComplete);
  36 |       context.off('requestfailed', onComplete);
  37 |       context.off('response', onResponse);
  38 |       context.off('console', onConsole);
  39 |       context.off('weberror', onPageError);
  40 |       expect(errors, '不允许未声明的 HTTP 错误、console.error 或 pageerror').toEqual([]);
  41 |     }
  42 |   }, { auto: true }],
  43 | });
  44 | 
  45 | // Real integration suites use the isolated server started by playwright.config.js.
  46 | // The SQL seed has cont-001/cust-001; e2e-isolated.cjs adds this related project.
  47 | const seededProject = { id: 'e2e-project-001', name: 'E2E 华为云交付项目' };
  48 | const seededContract = { id: 'cont-001', name: '华为云服务年度合同' };
  49 | const projectCategories = ['概览', '计划', '风险与变更', '沟通', '报告', '财务', '质量', '交付与验收', '资源', '结项与工时'];
  50 | 
  51 | async function waitForRequests(page) {
  52 |   await expect.poll(() => requestsByContext.get(page.context()).size, {
  53 |     timeout: 10000, message: '页面请求应完成后再继续导航',
  54 |   }).toBe(0);
  55 |   await expect(page.locator('.toast.toast-error')).toHaveCount(0);
  56 | }
  57 | 
  58 | async function login(page, username = 'admin', password = 'admin123') {
  59 |   await page.goto('/login');
  60 |   await page.locator('#lm-username').fill(username);
  61 |   await page.locator('#lm-password').fill(password);
  62 |   await page.locator('.lm-submit').click();
  63 |   await expect(page).toHaveURL(/\/workbench$/, { timeout: 15000 });
  64 |   await expect(page.getByRole('heading', { name: '工作台', exact: true })).toBeVisible();
  65 |   await waitForRequests(page);
  66 | }
  67 | 
  68 | async function navigate(page, path, title) {
  69 |   await page.goto(path);
  70 |   await expect(page).toHaveURL(new RegExp(`${path.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}$`));
  71 |   await expect(page.getByRole('heading', { name: title, exact: true })).toBeVisible();
  72 |   await waitForRequests(page);
  73 | }
  74 | 
  75 | async function openSeededProject(page) {
  76 |   await navigate(page, '/projects', '项目交付');
  77 |   const link = page.locator(`a[href="/projects/${seededProject.id}"]`);
  78 |   await expect(link).toHaveText(seededProject.name);
  79 |   await link.click();
  80 |   await expect(page).toHaveURL(new RegExp(`/projects/${seededProject.id}$`));
  81 |   await expect(page.locator('.page-title')).toHaveText(seededProject.name);
  82 |   await expect(page.locator('.cat-tab')).toHaveText(projectCategories);
  83 | }
  84 | 
  85 | module.exports = { test, expect, login, navigate, waitForRequests, openSeededProject, seededProject, seededContract, projectCategories };
  86 | 
```