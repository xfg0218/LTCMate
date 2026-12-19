// @ts-check
const { test, expect, login, navigate, waitForRequests, openSeededProject, seededContract, projectCategories } = require('./fixtures.cjs');

test.describe('Full LTC Flow', () => {
  test.beforeEach(async ({ page }) => { await login(page); });

  test('should navigate LTC pipeline pages without errors', async ({ page }) => {
    for (const [path, title] of [
      ['/leads', '线索管理'], ['/customers', '客户管理'], ['/opportunities', '商机看板'],
      ['/quotations', '报价管理'], ['/contracts', '合同管理'], ['/projects', '项目交付'], ['/orders', '订单管理'],
    ]) await navigate(page, path, title);
  });

  test('should load opportunity board', async ({ page }) => {
    await navigate(page, '/opportunities', '商机看板');
    await expect(page.locator('.kanban')).toBeVisible();
    await expect(page.locator('.kanban')).toContainText('华为云平台升级项目');
  });

  test('should load customer management', async ({ page }) => {
    await navigate(page, '/customers', '客户管理');
    await expect(page.locator('a[href="/customers/cust-001"]')).toHaveText('华为技术有限公司');
  });

  test('should load contract list', async ({ page }) => {
    await navigate(page, '/contracts', '合同管理');
    await expect(page.locator(`a[href="/contracts/${seededContract.id}"]`)).toHaveText(seededContract.name);
  });

  test('should navigate to the seeded contract detail', async ({ page }) => {
    await navigate(page, '/contracts', '合同管理');
    await page.locator(`a[href="/contracts/${seededContract.id}"]`).click();
    await expect(page).toHaveURL(new RegExp(`/contracts/${seededContract.id}$`));
    await expect(page.locator('.detail-title')).toHaveText(seededContract.name);
    await waitForRequests(page);
  });
});

test.describe('Project Management Deep Dive', () => {
  test.beforeEach(async ({ page }) => { await login(page); });

  test('should load project detail with category nav', async ({ page }) => {
    await openSeededProject(page);
    const firstTabs = ['项目概览', '里程碑', '风险管理', '会议管理', '项目周报', '成本预算', '质量清单', '项目团队', '资源分配', '项目工时'];
    for (const [index, label] of projectCategories.entries()) {
      const tab = page.locator('.cat-tab').filter({ hasText: new RegExp(`^${label}$`) });
      await tab.click();
      await expect(tab).toHaveClass(/active/);
      await expect(page.locator('.tab-item.active')).toHaveText(firstTabs[index]);
      await waitForRequests(page);
    }
  });
});

test.describe('Phase 3/4 Enhancements (客户开发+商机建立补强)', () => {
  test.beforeEach(async ({ page }) => { await login(page); });

  test('should load partners page', async ({ page }) => {
    await navigate(page, '/partners', '合作伙伴');
    await expect(page.getByRole('button', { name: '+ 新建伙伴', exact: true })).toBeVisible();
  });

  test('should load approvals and quotations pages without errors', async ({ page }) => {
    await navigate(page, '/approvals', '审批管理');
    await expect(page.locator('.page-list')).toBeVisible();
    await navigate(page, '/quotations', '报价管理');
    await expect(page.locator('.toast.toast-error')).toHaveCount(0);
  });

  test('should load presales page and switch tabs without errors', async ({ page }) => {
    await navigate(page, '/presales', '售前支持');
    for (const label of ['需求调研', '方案库', '产品演示', 'POC验证', '技术交流', '技术答疑', '工作量与成本']) {
      await expect(page.locator('.presales-tab').filter({ hasText: label })).toBeVisible();
    }
    for (const [label, apiPath] of [
      ['方案库', '/api/solutions'], ['POC验证', '/api/poc-projects'],
      ['技术答疑', '/api/tech-questions'], ['工作量与成本', '/api/insights/presales-cost'],
    ]) {
      const responsePromise = page.waitForResponse(response => new URL(response.url()).pathname === apiPath);
      const tab = page.locator('.presales-tab').filter({ hasText: label });
      await tab.click();
      expect((await responsePromise).status()).toBe(200);
      await expect(tab).toHaveClass(/active/);
      await waitForRequests(page);
    }
  });

  test('should show customer list phase-3 tabs', async ({ page }) => {
    await navigate(page, '/customers', '客户管理');
    await expect(page.locator('.ctab-item')).toHaveText(['客户列表', '客户分群', '流失预警', '价值排名']);
    for (const [label, apiPath] of [
      ['客户分群', '/api/customer-segments'], ['流失预警', '/api/customer-churn-alerts'], ['价值排名', '/api/customer-value-ranking'],
    ]) {
      const responsePromise = page.waitForResponse(response => new URL(response.url()).pathname === apiPath);
      const tab = page.locator('.ctab-item').filter({ hasText: label });
      await tab.click();
      expect((await responsePromise).status()).toBe(200);
      await expect(tab).toHaveClass(/active/);
      await waitForRequests(page);
    }
  });
});

test.describe('Admin & Template Pages', () => {
  test.beforeEach(async ({ page }) => { await login(page); });
  for (const [path, title] of [
    ['/admin/users', '用户管理'], ['/admin/roles', '角色管理'], ['/templates', '文档模板'],
    ['/case-studies', '案例库'], ['/admin/config', '系统配置'],
  ]) {
    test(`should load ${path}`, async ({ page }) => { await navigate(page, path, title); });
  }
});
