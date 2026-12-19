const { test, expect } = require('./fixtures.cjs')

async function seed(page, perms = ['workbench:view']) {
  await page.addInitScript(perms => {
    localStorage.setItem('ltc.token', 'access')
    localStorage.setItem('ltc.refresh', 'refresh')
    localStorage.setItem('ltc.user', JSON.stringify({ id: 'reviewer', name: '审核人', isAdmin: false }))
    localStorage.setItem('ltc.perms', JSON.stringify(perms))
    localStorage.setItem('ltc.menus', '[]')
    localStorage.setItem('ltc.locale', 'zh-CN')
  }, perms)
}
const approval = { id: 'a', title: '测试审批', type: 'discount', status: 'pending', applicantId: 'applicant', approverId: 'reviewer' }

test('审批接入公共列表与弹窗，单级/步骤操作及委托规则保持可用', async ({ page }) => {
  await seed(page)
  const calls = []
  let steps = []
  await page.route(url => url.pathname.startsWith('/api/'), async route => {
    const request = route.request(), path = new URL(request.url()).pathname
    calls.push({ path, method: request.method(), body: request.postDataJSON() })
    let data = []
    if (path === '/api/approvals') data = [approval]
    if (path === '/api/approvals/a/steps') data = steps
    if (path === '/api/users') data = [{ id: 'delegate', name: '受托人', roleName: '销售' }]
    if (path === '/api/approval-delegates' && request.method() === 'GET') data = [{ id: 'rule', delegateToName: '受托人', isActive: true }]
    await route.fulfill({ json: { code: 0, message: 'success', data } })
  })
  await page.goto('/approvals')
  await expect(page.locator('.page-list')).toBeVisible()
  await expect(page.locator('.approval-item')).toHaveCount(1)
  const stored = await page.evaluate(async () => {
    const { useCommonStore } = await import('/src/stores/common.js')
    return useCommonStore().approvals.length
  })
  expect(stored).toBe(1)
  await page.locator('.approval-item-actions .btn-primary').click()
  const dialog = page.getByRole('dialog')
  await expect(dialog).toBeVisible()
  await dialog.locator('textarea').fill('同意')
  await dialog.getByRole('button', { name: '确认通过' }).click()
  await expect(dialog).not.toBeVisible()
  expect(calls.find(c => c.path === '/api/approvals/a/approve').body).toEqual({ comment: '同意' })

  steps = [{ id: 's', approverId: 'reviewer', status: 'pending', nodeName: '复核' }]
  await page.reload()
  await expect(page.locator('.step-node-name')).toHaveText('复核')
  await page.locator('.approval-item-actions .btn-outline').click()
  await page.getByRole('dialog').locator('textarea').fill('退回')
  await page.getByRole('dialog').getByRole('button', { name: '确认驳回' }).click()
  await expect(page.getByRole('dialog')).not.toBeVisible()
  expect(calls.find(c => c.path === '/api/approvals/a/steps/s/act').body).toEqual({ action: 'reject', comment: '退回' })

  await page.locator('.approval-item-actions .btn-ghost').click()
  await page.locator('.modal-overlay select').selectOption('delegate')
  await page.locator('.modal-overlay .btn-primary').click()
  await expect(page.locator('.modal-overlay')).toHaveCount(0)
  expect(calls.find(c => c.path === '/api/approvals/a/delegate').body.delegateToId).toBe('delegate')
  await page.getByRole('button', { name: '我的委托' }).click()
  await expect(page.locator('.modal-overlay table')).toContainText('受托人')
  await page.locator('.modal-overlay table button').click()
  await expect.poll(() => calls.some(c => c.path === '/api/approval-delegates/rule' && c.method === 'DELETE')).toBe(true)
})

test('通知使用 common store、真实未读查询和全局未读数，操作可用', async ({ page }) => {
  await seed(page)
  let rows = [{ id: 'n', title: '通知测试', isRead: false, category: 'approval' }]
  const queries = []
  await page.route(url => url.pathname.startsWith('/api/'), async route => {
    const url = new URL(route.request().url()), method = route.request().method()
    let data = []
    if (url.pathname === '/api/notifications') { queries.push(url.search); data = rows }
    if (url.pathname.endsWith('/unread-count')) data = { count: 7 }
    if (method === 'PUT') rows = rows.map(n => ({ ...n, isRead: true }))
    if (method === 'DELETE') rows = []
    await route.fulfill({ json: { code: 0, message: 'success', data } })
  })
  await page.goto('/notifications')
  await expect(page.locator('.notif-row')).toHaveCount(1)
  await expect(page.getByRole('button', { name: '全部已读 (7)' })).toBeVisible()
  await page.getByText('未读', { exact: true }).click()
  await expect.poll(() => queries.some(q => q.includes('unread=true'))).toBe(true)
  await page.getByText('全部', { exact: true }).click()
  await page.getByTitle('标记已读').click()
  await expect(page.locator('.notif-row')).not.toHaveClass(/unread/)
  await expect(page.getByRole('button', { name: '全部已读 (6)' })).toBeVisible()
  const isRead = await page.evaluate(async () => {
    const { useCommonStore } = await import('/src/stores/common.js')
    return useCommonStore().notifications[0].isRead
  })
  expect(isRead).toBe(true)
  await page.getByTitle('删除', { exact: true }).click()
  await expect(page.locator('.notif-row')).toHaveCount(0)
})

test('没有工作台权限时回退到可访问路由；零权限回退不循环', async ({ page }) => {
  await seed(page, ['customer:view'])
  await page.route(url => url.pathname.startsWith('/api/'), route => route.fulfill({ json: { code: 0, data: [] } }))
  await page.goto('/workbench')
  await expect(page).toHaveURL(/\/customers$/)
  await page.evaluate(async () => {
    const { useAppStore } = await import('/src/stores/app.js')
    const { default: router } = await import('/src/router/index.js')
    useAppStore().perms = []
    await router.push('/workbench')
  })
  await expect(page).toHaveURL(/\/not-found$/)
})

test('v-perm 支持绑定更新与权限撤销/恢复，不删除节点', async ({ page }) => {
  await seed(page)
  await page.route(url => url.pathname.startsWith('/api/'), route => route.fulfill({ json: { code: 0, data: [] } }))
  await page.goto('/notifications')
  await expect(page.locator('.page-title')).toBeVisible()
  await page.evaluate(async () => {
    const { createApp, h, ref, withDirectives } = await import('/node_modules/.vite/deps/vue.js')
    const directive = document.querySelector('#app').__vue_app__._context.directives.perm
    const permission = ref('customer:edit')
    const host = document.createElement('div')
    document.body.append(host)
    const app = createApp({ setup: () => () => withDirectives(h('button', { id: 'permission-probe' }, '权限按钮'), [[directive, permission.value]]) })
    app.mount(host)
    window.changePermission = value => { permission.value = value }
  })
  await expect(page.locator('#permission-probe')).toHaveCount(1)
  await expect(page.locator('#permission-probe')).toBeHidden()
  await page.evaluate(() => window.changePermission('workbench:view'))
  await expect(page.locator('#permission-probe')).toBeVisible()
  await page.evaluate(async () => { const { useAppStore } = await import('/src/stores/app.js'); useAppStore().perms = [] })
  await expect(page.locator('#permission-probe')).toBeHidden()
  await page.evaluate(async () => { const { useAppStore } = await import('/src/stores/app.js'); useAppStore().perms = ['workbench:view'] })
  await expect(page.locator('#permission-probe')).toBeVisible()
})

test('AppModal 初始开启时支持 Escape，恢复滚动并在加载中禁止关闭', async ({ page }) => {
  await seed(page)
  await page.route(url => url.pathname.startsWith('/api/'), route => route.fulfill({ json: { code: 0, data: [] } }))
  await page.goto('/notifications')
  await expect(page.locator('.page-title')).toBeVisible()
  await page.evaluate(async () => {
    const { createApp, h, ref } = await import('/node_modules/.vite/deps/vue.js')
    const { default: AppModal } = await import('/src/components/common/AppModal.vue')
    const open = ref(true), loading = ref(true)
    const host = document.createElement('div')
    document.body.append(host)
    document.body.style.overflow = 'scroll'
    createApp({ setup: () => () => h(AppModal, { title: '测试弹窗', modelValue: open.value, loading: loading.value, 'onUpdate:modelValue': value => { open.value = value } }) }).mount(host)
    window.finishModal = () => { loading.value = false }
  })
  await expect(page.getByRole('dialog')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toBeVisible()
  await page.evaluate(() => window.finishModal())
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).not.toBeVisible()
  expect(await page.evaluate(() => document.body.style.overflow)).toBe('scroll')
})

test('移动通知使用 isRead 和 PUT 已读端点，不跳转协议相对外链', async ({ page }) => {
  await seed(page)
  let rows = [
    { id: 'read', title: '已读消息', isRead: true },
    { id: 'unread', title: '未读消息', isRead: false, actionUrl: '//example.invalid/outside' },
    { id: 'other', title: '另一条消息', isRead: false },
  ]
  const writes = []
  await page.route(url => url.pathname.startsWith('/api/'), async route => {
    const url = new URL(route.request().url()), method = route.request().method()
    if (method !== 'GET') writes.push({ path: url.pathname, method })
    if (url.pathname === '/api/notifications/unread/read' && method === 'PUT') {
      rows = rows.map(n => n.id === 'unread' ? { ...n, isRead: true } : n)
    }
    if (url.pathname === '/api/notifications/read-all' && method === 'PUT') {
      rows = rows.map(n => ({ ...n, isRead: true }))
    }
    const data = url.pathname === '/api/notifications' ? rows
      : url.pathname.endsWith('/unread-count') ? { count: rows.filter(n => !n.isRead).length } : null
    await route.fulfill({ json: { code: 0, message: 'success', data } })
  })
  await page.goto('/m/notifications')
  await expect(page.locator('.m-notif')).toHaveCount(3)
  await expect(page.locator('.m-notif').filter({ hasText: '已读消息' })).not.toHaveClass(/unread/)
  await expect(page.locator('.m-notif.unread')).toHaveCount(2)
  await page.locator('.m-notif').filter({ hasText: '未读消息' }).click()
  await expect.poll(() => writes).toContainEqual({ path: '/api/notifications/unread/read', method: 'PUT' })
  await expect(page.locator('.m-notif.unread')).toHaveCount(1)
  await expect(page).toHaveURL(/\/m\/notifications$/)
  await page.getByRole('button', { name: '全部已读', exact: true }).click()
  await expect.poll(() => writes).toContainEqual({ path: '/api/notifications/read-all', method: 'PUT' })
  await expect(page.locator('.m-notif.unread')).toHaveCount(0)
})
