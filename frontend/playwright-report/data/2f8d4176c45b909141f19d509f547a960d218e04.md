# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: ltc-flow.spec.cjs >> Full LTC Flow >> should navigate to the seeded contract detail
- Location: e2e/ltc-flow.spec.cjs:30:3

# Error details

```
Error: expect(locator).toBeVisible() failed

Locator: getByRole('heading', { name: '工作台', exact: true })
Expected: visible
Timeout: 5000ms
Error: element(s) not found

Call log:
  - Expect "toBeVisible" with timeout 5000ms
  - waiting for getByRole('heading', { name: '工作台', exact: true })

```

```yaml
- complementary:
  - text: LTCMate 线索到现金全链路
  - navigation:
    - button "系统管理":
      - text: 系统管理
      - img
    - link "AI 功能面板":
      - /url: /admin/ai
    - link "审批流配置":
      - /url: /admin/approval-flows
    - link "审计日志":
      - /url: /admin/audit
    - link "系统配置":
      - /url: /admin/config
    - link "数据导入":
      - /url: /admin/import
    - link "角色管理":
      - /url: /admin/roles
    - link "用户管理":
      - /url: /admin/users
    - link "AI 能力矩阵":
      - /url: /admin/ai-capabilities
    - link "消息渠道":
      - /url: /admin/message-channels
    - button "贯穿性活动":
      - text: 贯穿性活动
      - img
    - link "审批管理":
      - /url: /approvals
    - link "洞察+":
      - /url: /insights/plus
    - link "数据洞察":
      - /url: /insights
    - link "通知中心":
      - /url: /notifications
    - link "商机转化分析":
      - /url: /insights/opportunity-analytics
    - link "合作伙伴":
      - /url: /partners
    - link "产品管理":
      - /url: /products
    - link "销售驾驶舱":
      - /url: /sales
    - link "销售目标业绩":
      - /url: /sales-targets
    - link "文档模板":
      - /url: /templates
    - link "我的工作":
      - /url: /my-work
    - button "线索获取":
      - text: 线索获取
      - img
    - link "招标监控":
      - /url: /bid-monitor
    - link "渠道台账":
      - /url: /channel-ledger
    - link "竞品客户库":
      - /url: /competitors
    - link "内容营销":
      - /url: /content-marketing
    - link "企业目录":
      - /url: /directories
    - link "EDM营销":
      - /url: /edm
    - link "线索管理":
      - /url: /leads
    - link "外呼任务":
      - /url: /outbound
    - button "项目交付":
      - text: 项目交付
      - img
    - link "项目组合":
      - /url: /projects/portfolio
    - link "项目组合看板":
      - /url: /projects/kanban
    - link "项目交付":
      - /url: /projects
    - button "售后客户成功":
      - text: 售后客户成功
      - img
    - link "自动化规则":
      - /url: /automation-rules
    - link "健康分配置":
      - /url: /health-score-config
    - link "案例库":
      - /url: /case-studies
    - link "服务报告":
      - /url: /service-reports
    - link "SLA 规则":
      - /url: /sla-config
    - link "SLA 看板":
      - /url: /sla-dashboard
    - link "工单管理":
      - /url: /tickets
    - button "续约增购":
      - text: 续约增购
      - img
    - link "续约管线":
      - /url: /renewals/pipeline
    - link "续约增购":
      - /url: /renewals
    - button "线索培育":
      - text: 线索培育
      - img
    - link "市场活动":
      - /url: /campaigns
    - link "客户生命周期":
      - /url: /lifecycle
    - link "消息中心":
      - /url: /message-center
    - link "线索培育":
      - /url: /nurture
    - button "客户开发":
      - text: 客户开发
      - img
    - link "客户管理":
      - /url: /customers
    - link "客户关怀":
      - /url: /customer-cares
    - link "客户运营":
      - /url: /customer-ops
    - button "商机建立":
      - text: 商机建立
      - img
    - link "商机评审":
      - /url: /opportunity-reviews
    - link "商机管理":
      - /url: /opportunities
    - button "售前支持":
      - text: 售前支持
      - img
    - link "售前支持":
      - /url: /presales
    - button "报价方案":
      - text: 报价方案
      - img
    - link "报价管理":
      - /url: /quotations
    - button "招投标":
      - text: 招投标
      - img
    - link "招投标管理":
      - /url: /bids
    - link "业绩库":
      - /url: /performance-records
    - link "人员简历库":
      - /url: /personnel-profiles
    - link "资质证件库":
      - /url: /qualifications
    - button "合同签约":
      - text: 合同签约
      - img
    - link "合同管理":
      - /url: /contracts
    - link "合同模板管理":
      - /url: /contract-templates
    - button "订单回款":
      - text: 订单回款
      - img
    - link "账龄分析":
      - /url: /ar-analysis
    - link "订单看板":
      - /url: /orders/board
    - link "订单管理":
      - /url: /orders
    - link "工作台":
      - /url: /workbench
  - text: 系 系统管理员 系统管理员 ▾
- banner:
  - button "☰ Toggle"
  - button "通知": 🔔
- main:
  - heading "下午好,系统管理员" [level=1]
  - paragraph: 2026 年 9 月 · 第 4 周 · 经营驾驶舱 · 数据截至 12:30
  - button "↻ 刷新数据"
  - text: 本月回款 ¥0 ▲ 同比 0% 季度 ¥0 在手商机 1180 万 5 个活跃商机 赢率 50% 累计回款 ¥0 客单 212.5 万 周期 0 天 逾期应收 ¥0 0 笔逾期 临期 0 笔 经营大盘 4 客户 · 1 在途项目 本年赢单 1 / 丢单 1
  - heading "销售漏斗 · 阶段分布" [level=2]
  - text: 商机数 / 金额 线索发现 2 · 370 万 资格确认 1 · 180 万 方案报价 1 · 280 万 商务谈判 1 · 350 万 赢单 1 · 95 万 丢单 1 · 120 万
  - heading "回款趋势 · 近 6 个月" [level=2]
  - heading "待审批决策" [level=2]
  - text: 2 项待处理
  - list:
    - listitem:
      - link "比亚迪数字化转型咨询合同 李娜 · 合同签署 →":
        - /url: /approvals
        - strong: 比亚迪数字化转型咨询合同
        - text: 李娜 · 合同签署 →
    - listitem:
      - link "华为云平台折扣申请 张伟 · discount →":
        - /url: /approvals
        - strong: 华为云平台折扣申请
        - text: 张伟 · discount →
  - heading "风险雷达" [level=2]
  - text: 0 条预警
  - list:
    - listitem: ✓ 无应收预警
  - heading "本月签约合同" [level=2]
  - text: 0 单
  - table:
    - rowgroup:
      - row "合同 客户 金额 签约日":
        - columnheader "合同"
        - columnheader "客户"
        - columnheader "金额"
        - columnheader "签约日"
    - rowgroup:
      - row "本月暂无签约":
        - cell "本月暂无签约"
  - heading "团队业绩排行" [level=2]
  - list:
    - listitem: 1 张伟 0 万
    - listitem: 2 李娜 0 万
    - listitem: 3 王磊 0 万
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
> 64 |   await expect(page.getByRole('heading', { name: '工作台', exact: true })).toBeVisible();
     |                                                                         ^ Error: expect(locator).toBeVisible() failed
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