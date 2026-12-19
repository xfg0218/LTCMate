// @ts-check
const { test, expect, login, navigate, openSeededProject, seededProject, projectCategories } = require('./fixtures.cjs');

test.describe('Navigation & Page Access', () => {
  test.beforeEach(async ({ page }) => { await login(page); });

  const pages = [
    ['/workbench', /^(早上好|上午好|中午好|下午好|晚上好),系统管理员$/], ['/leads', '线索管理'], ['/customers', '客户管理'],
    ['/opportunities', '商机看板'], ['/presales', '售前支持'], ['/quotations', '报价管理'],
    ['/contracts', '合同管理'], ['/approvals', '审批管理'], ['/projects', '项目交付'],
    ['/bids', '招投标管理'], ['/orders', '订单管理'], ['/tickets', '售后工单'],
    ['/renewals', '续约增购'], ['/templates', '文档模板'], ['/case-studies', '案例库'],
    ['/products', '产品/服务目录'], ['/insights', '数据洞察'], ['/profile', '个人设置'],
    ['/admin/users', '用户管理'], ['/admin/roles', '角色管理'],
    ['/admin/audit', '审计日志'], ['/admin/config', '系统配置'],
  ];
  for (const [path, title] of pages) {
    test(`should navigate to ${path}`, async ({ page }) => {
      await navigate(page, path, title);
    });
  }
});

test.describe('Project Detail Tabs', () => {
  test.beforeEach(async ({ page }) => { await login(page); });

  test('should load project list', async ({ page }) => {
    await navigate(page, '/projects', '项目交付');
    await expect(page.locator(`a[href="/projects/${seededProject.id}"]`)).toHaveText(seededProject.name);
  });

  test('should navigate to the isolated seeded project detail', async ({ page }) => {
    await openSeededProject(page);
    await expect(page.locator('.cat-tab.active')).toHaveText('概览');
  });

  test('should render category tabs in project detail', async ({ page }) => {
    await openSeededProject(page);
    await expect(page.locator('.cat-tab')).toHaveText(projectCategories);
  });
});
