const { test: base, expect } = require('@playwright/test');
const { createErrorPolicy } = require('./error-policy.cjs');
const requestsByContext = new WeakMap();

const test = base.extend({
  allowInvalidLogin: [false, { option: true }],
  strictBrowserErrors: [async ({ context, allowInvalidLogin }, use) => {
    const policy = createErrorPolicy(allowInvalidLogin);
    const errors = [];
    const pending = new Set();
    requestsByContext.set(context, pending);
    const onRequest = request => pending.add(request);
    const onComplete = request => pending.delete(request);
    const onResponse = response => {
      const failure = policy.response(response.request().method(), response.url(), response.status());
      if (failure) errors.push(failure);
    };
    const onConsole = message => {
      const failure = policy.console(message.type(), message.text(), message.location().url, message.args().length);
      if (failure) errors.push(failure);
    };
    const onPageError = event => errors.push(`pageerror: ${event.error().stack || event.error().message}`);
    context.on('request', onRequest);
    context.on('requestfinished', onComplete);
    context.on('requestfailed', onComplete);
    context.on('response', onResponse);
    context.on('console', onConsole);
    context.on('weberror', onPageError);
    try {
      await use();
      // Do not finish a test while a late API failure is still in flight.
      await expect.poll(() => pending.size, { timeout: 10000, message: '所有已发起请求应完成' }).toBe(0);
    } finally {
      context.off('request', onRequest);
      context.off('requestfinished', onComplete);
      context.off('requestfailed', onComplete);
      context.off('response', onResponse);
      context.off('console', onConsole);
      context.off('weberror', onPageError);
      expect(errors, '不允许未声明的 HTTP 错误、console.error 或 pageerror').toEqual([]);
    }
  }, { auto: true }],
});

// Real integration suites use the isolated server started by playwright.config.js.
// The SQL seed has cont-001/cust-001; e2e-isolated.cjs adds this related project.
const seededProject = { id: 'e2e-project-001', name: 'E2E 华为云交付项目' };
const seededContract = { id: 'cont-001', name: '华为云服务年度合同' };
const projectCategories = ['概览', '计划', '风险与变更', '沟通', '报告', '财务', '质量', '交付与验收', '资源', '结项与工时'];

async function waitForRequests(page) {
  await expect.poll(() => requestsByContext.get(page.context()).size, {
    timeout: 10000, message: '页面请求应完成后再继续导航',
  }).toBe(0);
  await expect(page.locator('.toast.toast-error')).toHaveCount(0);
}

async function login(page, username = 'admin', password = 'admin123') {
  await page.goto('/login');
  await page.locator('#lm-username').fill(username);
  await page.locator('#lm-password').fill(password);
  await page.locator('.lm-submit').click();
  await expect(page).toHaveURL(/\/workbench$/, { timeout: 15000 });
  await expect(page.locator('.exec-title')).toContainText('系统管理员');
  await expect(page.locator('.exec-kpis')).toBeVisible();
  await waitForRequests(page);
}

async function navigate(page, path, title) {
  await page.goto(path);
  await expect(page).toHaveURL(new RegExp(`${path.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}$`));
  await expect(page.getByRole('heading', { name: title, exact: true })).toBeVisible();
  await waitForRequests(page);
}

async function openSeededProject(page) {
  await navigate(page, '/projects', '项目交付');
  const link = page.locator(`a[href="/projects/${seededProject.id}"]`);
  await expect(link).toHaveText(seededProject.name);
  await link.click();
  await expect(page).toHaveURL(new RegExp(`/projects/${seededProject.id}$`));
  await expect(page.locator('.page-title')).toHaveText(seededProject.name);
  await expect(page.locator('.cat-tab')).toHaveText(projectCategories);
}

module.exports = { test, expect, login, navigate, waitForRequests, openSeededProject, seededProject, seededContract, projectCategories };
