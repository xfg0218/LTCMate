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
Received string:  "http://127.0.0.1:5177/not-found"
Timeout: 5000ms

Call log:
  - Expect "toHaveURL" with timeout 5000ms
    13 × locator resolved to <html lang="zh-CN">…</html>
       - unexpected value "http://127.0.0.1:5177/not-found"

```

```yaml
- text: "404"
- heading "页面不存在" [level=1]
- paragraph: 您访问的页面不存在或已被移动，请检查地址或返回工作台。
- button "返回工作台"
- button "返回上一页"
```

# Test source

```ts
  1   | const { test, expect } = require('./fixtures.cjs')
  2   | 
  3   | async function seed(page, perms = ['workbench:view']) {
  4   |   await page.addInitScript(perms => {
  5   |     localStorage.setItem('ltc.token', 'access')
  6   |     localStorage.setItem('ltc.refresh', 'refresh')
  7   |     localStorage.setItem('ltc.user', JSON.stringify({ id: 'reviewer', name: '审核人', isAdmin: false }))
  8   |     localStorage.setItem('ltc.perms', JSON.stringify(perms))
  9   |     localStorage.setItem('ltc.menus', '[]')
  10  |     localStorage.setItem('ltc.locale', 'zh-CN')
  11  |   }, perms)
  12  | }
  13  | const approval = { id: 'a', title: '测试审批', type: 'discount', status: 'pending', applicantId: 'applicant', approverId: 'reviewer' }
  14  | 
  15  | test('审批接入公共列表与弹窗，单级/步骤操作及委托规则保持可用', async ({ page }) => {
  16  |   await seed(page)
  17  |   const calls = []
  18  |   let steps = []
  19  |   await page.route(url => url.pathname.startsWith('/api/'), async route => {
  20  |     const request = route.request(), path = new URL(request.url()).pathname
  21  |     calls.push({ path, method: request.method(), body: request.postDataJSON() })
  22  |     let data = []
  23  |     if (path === '/api/approvals') data = [approval]
  24  |     if (path === '/api/approvals/a/steps') data = steps
  25  |     if (path === '/api/users') data = [{ id: 'delegate', name: '受托人', roleName: '销售' }]
  26  |     if (path === '/api/approval-delegates' && request.method() === 'GET') data = [{ id: 'rule', delegateToName: '受托人', isActive: true }]
  27  |     await route.fulfill({ json: { code: 0, message: 'success', data } })
  28  |   })
  29  |   await page.goto('/approvals')
  30  |   await expect(page.locator('.page-list')).toBeVisible()
  31  |   await expect(page.locator('.approval-item')).toHaveCount(1)
  32  |   const stored = await page.evaluate(async () => {
  33  |     const { useCommonStore } = await import('/src/stores/common.js')
  34  |     return useCommonStore().approvals.length
  35  |   })
  36  |   expect(stored).toBe(1)
  37  |   await page.locator('.approval-item-actions .btn-primary').click()
  38  |   const dialog = page.getByRole('dialog')
  39  |   await expect(dialog).toBeVisible()
  40  |   await dialog.locator('textarea').fill('同意')
  41  |   await dialog.getByRole('button', { name: '确认通过' }).click()
  42  |   await expect(dialog).not.toBeVisible()
  43  |   expect(calls.find(c => c.path === '/api/approvals/a/approve').body).toEqual({ comment: '同意' })
  44  | 
  45  |   steps = [{ id: 's', approverId: 'reviewer', status: 'pending', nodeName: '复核' }]
  46  |   await page.reload()
  47  |   await expect(page.locator('.step-node-name')).toHaveText('复核')
  48  |   await page.locator('.approval-item-actions .btn-outline').click()
  49  |   await page.getByRole('dialog').locator('textarea').fill('退回')
  50  |   await page.getByRole('dialog').getByRole('button', { name: '确认驳回' }).click()
  51  |   await expect(page.getByRole('dialog')).not.toBeVisible()
  52  |   expect(calls.find(c => c.path === '/api/approvals/a/steps/s/act').body).toEqual({ action: 'reject', comment: '退回' })
  53  | 
  54  |   await page.locator('.approval-item-actions .btn-ghost').click()
  55  |   await page.locator('.modal-overlay select').selectOption('delegate')
  56  |   await page.locator('.modal-overlay .btn-primary').click()
  57  |   await expect(page.locator('.modal-overlay')).toHaveCount(0)
  58  |   expect(calls.find(c => c.path === '/api/approvals/a/delegate').body.delegateToId).toBe('delegate')
  59  |   await page.getByRole('button', { name: '我的委托' }).click()
  60  |   await expect(page.locator('.modal-overlay table')).toContainText('受托人')
  61  |   await page.locator('.modal-overlay table button').click()
  62  |   await expect.poll(() => calls.some(c => c.path === '/api/approval-delegates/rule' && c.method === 'DELETE')).toBe(true)
  63  | })
  64  | 
  65  | test('通知使用 common store、真实未读查询和全局未读数，操作可用', async ({ page }) => {
  66  |   await seed(page)
  67  |   let rows = [{ id: 'n', title: '通知测试', isRead: false, category: 'approval' }]
  68  |   const queries = []
  69  |   await page.route(url => url.pathname.startsWith('/api/'), async route => {
  70  |     const url = new URL(route.request().url()), method = route.request().method()
  71  |     let data = []
  72  |     if (url.pathname === '/api/notifications') { queries.push(url.search); data = rows }
  73  |     if (url.pathname.endsWith('/unread-count')) data = { count: 7 }
  74  |     if (method === 'PUT') rows = rows.map(n => ({ ...n, isRead: true }))
  75  |     if (method === 'DELETE') rows = []
  76  |     await route.fulfill({ json: { code: 0, message: 'success', data } })
  77  |   })
  78  |   await page.goto('/notifications')
  79  |   await expect(page.locator('.notif-row')).toHaveCount(1)
  80  |   await expect(page.getByRole('button', { name: '全部已读 (7)' })).toBeVisible()
  81  |   await page.getByText('未读', { exact: true }).click()
  82  |   await expect.poll(() => queries.some(q => q.includes('unread=true'))).toBe(true)
  83  |   await page.getByText('全部', { exact: true }).click()
  84  |   await page.getByTitle('标记已读').click()
  85  |   await expect(page.locator('.notif-row')).not.toHaveClass(/unread/)
  86  |   await expect(page.getByRole('button', { name: '全部已读 (6)' })).toBeVisible()
  87  |   const isRead = await page.evaluate(async () => {
  88  |     const { useCommonStore } = await import('/src/stores/common.js')
  89  |     return useCommonStore().notifications[0].isRead
  90  |   })
  91  |   expect(isRead).toBe(true)
  92  |   await page.getByTitle('删除', { exact: true }).click()
  93  |   await expect(page.locator('.notif-row')).toHaveCount(0)
  94  | })
  95  | 
  96  | test('没有工作台权限时回退到可访问路由；零权限回退不循环', async ({ page }) => {
  97  |   await seed(page, ['customer:view'])
  98  |   await page.route(url => url.pathname.startsWith('/api/'), route => route.fulfill({ json: { code: 0, data: [] } }))
  99  |   await page.goto('/workbench')
> 100 |   await expect(page).toHaveURL(/\/customers$/)
      |                      ^ Error: expect(page).toHaveURL(expected) failed
  101 |   await page.evaluate(async () => {
  102 |     const { useAppStore } = await import('/src/stores/app.js')
  103 |     const { default: router } = await import('/src/router/index.js')
  104 |     useAppStore().perms = []
  105 |     await router.push('/workbench')
  106 |   })
  107 |   await expect(page).toHaveURL(/\/not-found$/)
  108 | })
  109 | 
  110 | test('v-perm 支持绑定更新与权限撤销/恢复，不删除节点', async ({ page }) => {
  111 |   await seed(page)
  112 |   await page.route(url => url.pathname.startsWith('/api/'), route => route.fulfill({ json: { code: 0, data: [] } }))
  113 |   await page.goto('/notifications')
  114 |   await expect(page.locator('.page-title')).toBeVisible()
  115 |   await page.evaluate(async () => {
  116 |     const { createApp, h, ref, withDirectives } = await import('/node_modules/.vite/deps/vue.js')
  117 |     const directive = document.querySelector('#app').__vue_app__._context.directives.perm
  118 |     const permission = ref('customer:edit')
  119 |     const host = document.createElement('div')
  120 |     document.body.append(host)
  121 |     const app = createApp({ setup: () => () => withDirectives(h('button', { id: 'permission-probe' }, '权限按钮'), [[directive, permission.value]]) })
  122 |     app.mount(host)
  123 |     window.changePermission = value => { permission.value = value }
  124 |   })
  125 |   await expect(page.locator('#permission-probe')).toHaveCount(1)
  126 |   await expect(page.locator('#permission-probe')).toBeHidden()
  127 |   await page.evaluate(() => window.changePermission('workbench:view'))
  128 |   await expect(page.locator('#permission-probe')).toBeVisible()
  129 |   await page.evaluate(async () => { const { useAppStore } = await import('/src/stores/app.js'); useAppStore().perms = [] })
  130 |   await expect(page.locator('#permission-probe')).toBeHidden()
  131 |   await page.evaluate(async () => { const { useAppStore } = await import('/src/stores/app.js'); useAppStore().perms = ['workbench:view'] })
  132 |   await expect(page.locator('#permission-probe')).toBeVisible()
  133 | })
  134 | 
  135 | test('AppModal 初始开启时支持 Escape，恢复滚动并在加载中禁止关闭', async ({ page }) => {
  136 |   await seed(page)
  137 |   await page.route(url => url.pathname.startsWith('/api/'), route => route.fulfill({ json: { code: 0, data: [] } }))
  138 |   await page.goto('/notifications')
  139 |   await expect(page.locator('.page-title')).toBeVisible()
  140 |   await page.evaluate(async () => {
  141 |     const { createApp, h, ref } = await import('/node_modules/.vite/deps/vue.js')
  142 |     const { default: AppModal } = await import('/src/components/common/AppModal.vue')
  143 |     const open = ref(true), loading = ref(true)
  144 |     const host = document.createElement('div')
  145 |     document.body.append(host)
  146 |     document.body.style.overflow = 'scroll'
  147 |     createApp({ setup: () => () => h(AppModal, { title: '测试弹窗', modelValue: open.value, loading: loading.value, 'onUpdate:modelValue': value => { open.value = value } }) }).mount(host)
  148 |     window.finishModal = () => { loading.value = false }
  149 |   })
  150 |   await expect(page.getByRole('dialog')).toBeVisible()
  151 |   await page.keyboard.press('Escape')
  152 |   await expect(page.getByRole('dialog')).toBeVisible()
  153 |   await page.evaluate(() => window.finishModal())
  154 |   await page.keyboard.press('Escape')
  155 |   await expect(page.getByRole('dialog')).not.toBeVisible()
  156 |   expect(await page.evaluate(() => document.body.style.overflow)).toBe('scroll')
  157 | })
  158 | 
  159 | test('移动通知使用 isRead 和 PUT 已读端点，不跳转协议相对外链', async ({ page }) => {
  160 |   await seed(page)
  161 |   let rows = [
  162 |     { id: 'read', title: '已读消息', isRead: true },
  163 |     { id: 'unread', title: '未读消息', isRead: false, actionUrl: '//example.invalid/outside' },
  164 |     { id: 'other', title: '另一条消息', isRead: false },
  165 |   ]
  166 |   const writes = []
  167 |   await page.route(url => url.pathname.startsWith('/api/'), async route => {
  168 |     const url = new URL(route.request().url()), method = route.request().method()
  169 |     if (method !== 'GET') writes.push({ path: url.pathname, method })
  170 |     if (url.pathname === '/api/notifications/unread/read' && method === 'PUT') {
  171 |       rows = rows.map(n => n.id === 'unread' ? { ...n, isRead: true } : n)
  172 |     }
  173 |     if (url.pathname === '/api/notifications/read-all' && method === 'PUT') {
  174 |       rows = rows.map(n => ({ ...n, isRead: true }))
  175 |     }
  176 |     const data = url.pathname === '/api/notifications' ? rows
  177 |       : url.pathname.endsWith('/unread-count') ? { count: rows.filter(n => !n.isRead).length } : null
  178 |     await route.fulfill({ json: { code: 0, message: 'success', data } })
  179 |   })
  180 |   await page.goto('/m/notifications')
  181 |   await expect(page.locator('.m-notif')).toHaveCount(3)
  182 |   await expect(page.locator('.m-notif').filter({ hasText: '已读消息' })).not.toHaveClass(/unread/)
  183 |   await expect(page.locator('.m-notif.unread')).toHaveCount(2)
  184 |   await page.locator('.m-notif').filter({ hasText: '未读消息' }).click()
  185 |   await expect.poll(() => writes).toContainEqual({ path: '/api/notifications/unread/read', method: 'PUT' })
  186 |   await expect(page.locator('.m-notif.unread')).toHaveCount(1)
  187 |   await expect(page).toHaveURL(/\/m\/notifications$/)
  188 |   await page.getByRole('button', { name: '全部已读', exact: true }).click()
  189 |   await expect.poll(() => writes).toContainEqual({ path: '/api/notifications/read-all', method: 'PUT' })
  190 |   await expect(page.locator('.m-notif.unread')).toHaveCount(0)
  191 | })
  192 | 
```