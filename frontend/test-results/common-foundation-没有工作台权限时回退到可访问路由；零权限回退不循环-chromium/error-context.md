# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: common-foundation.spec.cjs >> 没有工作台权限时回退到可访问路由；零权限回退不循环
- Location: e2e/common-foundation.spec.cjs:96:1

# Error details

```
Error: expect(page).toHaveURL(expected) failed

Expected pattern: /\/customers$/
Received string:  "http://127.0.0.1:5177/workbench"
Timeout: 5000ms

Call log:
  - Expect "toHaveURL" with timeout 5000ms
    9 × locator resolved to <html lang="zh-CN">…</html>
      - unexpected value "http://127.0.0.1:5177/workbench"

```

```
Error: 不允许未声明的 HTTP 错误、console.error 或 pageerror

expect(received).toEqual(expected) // deep equality

- Expected  - 1
+ Received  + 3

- Array []
+ Array [
+   "console.error: Failed to load module script: Expected a JavaScript-or-Wasm module script but the server responded with a MIME type of \"application/json\". Strict MIME type checking is enforced for module scripts per HTML spec. (http://127.0.0.1:5177/src/api/client.js)",
+ ]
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
  32 |       await expect.poll(() => pending.size, { timeout: 10000, message: '所有已发起请求应完成' }).toBe(0);
  33 |     } finally {
  34 |       context.off('request', onRequest);
  35 |       context.off('requestfinished', onComplete);
  36 |       context.off('requestfailed', onComplete);
  37 |       context.off('response', onResponse);
  38 |       context.off('console', onConsole);
  39 |       context.off('weberror', onPageError);
> 40 |       expect(errors, '不允许未声明的 HTTP 错误、console.error 或 pageerror').toEqual([]);
     |                                                                   ^ Error: 不允许未声明的 HTTP 错误、console.error 或 pageerror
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
  64 |   await expect(page.locator('.exec-title')).toContainText('系统管理员');
  65 |   await expect(page.locator('.exec-kpis')).toBeVisible();
  66 |   await waitForRequests(page);
  67 | }
  68 | 
  69 | async function navigate(page, path, title) {
  70 |   await page.goto(path);
  71 |   await expect(page).toHaveURL(new RegExp(`${path.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}$`));
  72 |   await expect(page.getByRole('heading', { name: title, exact: true })).toBeVisible();
  73 |   await waitForRequests(page);
  74 | }
  75 | 
  76 | async function openSeededProject(page) {
  77 |   await navigate(page, '/projects', '项目交付');
  78 |   const link = page.locator(`a[href="/projects/${seededProject.id}"]`);
  79 |   await expect(link).toHaveText(seededProject.name);
  80 |   await link.click();
  81 |   await expect(page).toHaveURL(new RegExp(`/projects/${seededProject.id}$`));
  82 |   await expect(page.locator('.page-title')).toHaveText(seededProject.name);
  83 |   await expect(page.locator('.cat-tab')).toHaveText(projectCategories);
  84 | }
  85 | 
  86 | module.exports = { test, expect, login, navigate, waitForRequests, openSeededProject, seededProject, seededContract, projectCategories };
  87 | 
```