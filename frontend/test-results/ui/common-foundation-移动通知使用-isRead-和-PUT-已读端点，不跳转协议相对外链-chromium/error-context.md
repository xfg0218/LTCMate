# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: common-foundation.spec.cjs >> 移动通知使用 isRead 和 PUT 已读端点，不跳转协议相对外链
- Location: e2e/common-foundation.spec.cjs:159:1

# Error details

```
Error: expect(locator).not.toHaveClass(expected) failed

Locator: locator('.m-notif').filter({ hasText: '已读消息' })
Expected pattern: not /unread/
Received string: "m-notif unread"
Timeout: 5000ms

Call log:
  - Expect "not toHaveClass" with timeout 5000ms
  - waiting for locator('.m-notif').filter({ hasText: '已读消息' })
    11 × locator resolved to <div data-v-fa252251="" class="m-notif unread">…</div>
       - unexpected value "m-notif unread"

```

```yaml
- text: 已读消息
```

# Test source

```ts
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
  100 |   await expect(page).toHaveURL(/\/customers$/)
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
> 182 |   await expect(page.locator('.m-notif').filter({ hasText: '已读消息' })).not.toHaveClass(/unread/)
      |                                                                          ^ Error: expect(locator).not.toHaveClass(expected) failed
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