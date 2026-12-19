import { test, before, beforeEach, after } from 'node:test'
import assert from 'node:assert/strict'
import { fileURLToPath } from 'node:url'
import { existsSync } from 'node:fs'
import { createServer } from 'vite'
import axios from 'axios'
import { createPinia, setActivePinia } from 'pinia'

const root = fileURLToPath(new URL('../', import.meta.url))
const values = new Map()
globalThis.localStorage = {
  getItem: key => values.get(key) ?? null,
  setItem: (key, value) => values.set(key, String(value)),
  removeItem: key => values.delete(key)
}
let server, api, unwrapResponse, useAppStore, useCommonStore, useDataStore, commonApi
let app, redirects
const deferred = () => {
  let resolve, reject
  const promise = new Promise((yes, no) => { resolve = yes; reject = no })
  return { promise, resolve, reject }
}
const ok = (config, data = [], code = 0) => ({
  config, status: 200, statusText: 'OK', headers: {}, data: { code, message: 'success', data }
})
const unauthorized = config => Promise.reject(new axios.AxiosError('unauthorized', 'ERR_BAD_REQUEST', config, null, {
  ...ok(config), status: 401, data: { code: -1, message: '登录失效' }
}))
function adapter(fn) {
  api.defaults.adapter = fn
  // 旧实现通过全局 axios 刷新；新客户端应复用自己的超时配置。
  axios.defaults.adapter = fn
}
async function login(user = 'one') {
  adapter(config => Promise.resolve(ok(config, {
    token: `${user}-access`, refreshToken: `${user}-refresh`, user: { id: user }, menus: [], perms: []
  })))
  await app.login({ username: user, password: 'test' })
}
before(async () => {
  server = await createServer({ configFile: false, root, appType: 'custom',
    optimizeDeps: { noDiscovery: true, include: [] },
    resolve: { alias: { '@': `${root}src` } }, server: { middlewareMode: true, watch: null } })
  ;({ api, unwrapResponse } = await server.ssrLoadModule('/src/api/index.js'))
  ;({ useAppStore } = await server.ssrLoadModule('/src/stores/app.js'))
  ;({ useDataStore } = await server.ssrLoadModule('/src/stores/data.js'))
  ;({ useCommonStore } = await server.ssrLoadModule('/src/stores/common.js'))
  commonApi = await server.ssrLoadModule('/src/api/common.js')
})
beforeEach(async () => {
  values.clear()
  redirects = []
  globalThis.window = { location: { pathname: '/approvals', set href(value) { redirects.push(value) } } }
  setActivePinia(createPinia())
  app = useAppStore()
  app.logout()
  await login()
})
after(async () => { await server?.close(); delete globalThis.window })

test('客户端独立于 app store 且默认超时为 30000ms', async () => {
  assert.equal(api.defaults.timeout, 30000)
  assert.ok(existsSync(`${root}src/api/client.js`))
  const client = await server.ssrLoadModule('/src/api/client.js')
  assert.equal(client.api, api)
})
test('注入 token 并保留 Axios 响应封装', async () => {
  adapter(async config => {
    assert.equal(config.headers.Authorization, 'Bearer one-access')
    return ok(config, { id: 'a' })
  })
  const response = await api.get('/approvals')
  assert.equal(response.status, 200)
  assert.equal(response.data.data.id, 'a')
})
test('只接受业务码 0，保留错误信封供旧页面提示', async () => {
  adapter(async config => ({ ...ok(config, null, 200), data: { code: 200, message: '业务失败' } }))
  await assert.rejects(api.get('/approvals'), error => error.response.data.code === 200 && error.message === '业务失败')
})
test('信封、裸数组、Axios 数组、分页数据解包不丢失元信息', () => {
  const rows = [{ id: 'a' }]
  const page = { data: rows, total: 40, page: 2, pageSize: 20 }
  assert.deepEqual(unwrapResponse(ok({}, rows)), rows)
  assert.deepEqual(unwrapResponse({ code: 0, data: rows }), rows)
  assert.deepEqual(unwrapResponse(rows), rows)
  assert.deepEqual(unwrapResponse({ ...ok({}), data: rows }), rows)
  assert.deepEqual(unwrapResponse(page), page)
  assert.deepEqual(unwrapResponse(ok({}, page)), page)
  assert.equal(unwrapResponse({ code: 0, message: 'success' }), null)
  assert.equal(unwrapResponse({ code: 0, data: false }), false)
  assert.throws(() => unwrapResponse({ code: -1, message: '失败' }), /失败/)
})
test('data._unwrap 复用业务校验且保留空列表兼容', () => {
  const data = useDataStore()
  assert.throws(() => data._unwrap(ok({}, null, -1)))
  assert.deepEqual(data._unwrap(ok({}, null)), [])
  const page = { data: [], total: 0 }
  assert.deepEqual(data._unwrap(ok({}, page)), page)
})
test('并发 401 共用一次刷新，刷新也有超时，Pinia token 同步', async () => {
  const refresh = deferred(), started = deferred()
  let count = 0
  adapter(async config => {
    if (config.url.includes('/auth/refresh')) {
      count++
      started.resolve(config)
      await refresh.promise
      return ok(config, { token: 'fresh-access', refreshToken: 'fresh-refresh' })
    }
    return config.headers.Authorization === 'Bearer one-access' ? unauthorized(config) : ok(config)
  })
  const requests = [api.get('/a'), api.get('/b'), api.get('/c')]
  const refreshConfig = await started.promise
  refresh.resolve()
  await Promise.all(requests)
  assert.equal(count, 1)
  assert.equal(refreshConfig.timeout, 30000)
  assert.equal(app.token, 'fresh-access')
  assert.equal(app.refreshToken, 'fresh-refresh')
})
test('迟到的旧 token 401 直接用当前 token 重放，不二次刷新', async () => {
  const late = deferred(), started = deferred()
  let count = 0
  adapter(async config => {
    if (config.url.includes('/auth/refresh')) {
      count++
      return ok(config, { token: 'fresh-access', refreshToken: 'fresh-refresh' })
    }
    if (config.headers.Authorization === 'Bearer one-access') {
      if (config.url === '/late') { started.resolve(); await late.promise }
      return unauthorized(config)
    }
    return ok(config)
  })
  const request = api.get('/late')
  await started.promise
  await api.get('/fast')
  late.resolve()
  await request
  assert.equal(count, 1)
})
for (const switchUser of [false, true]) {
  for (const refreshFails of [false, true]) {
    test(`刷新${refreshFails ? '失败' : '成功'}晚于${switchUser ? '切换用户' : '退出'}时不复活或清除会话`, async () => {
      const finish = deferred(), started = deferred()
      adapter(async config => {
        if (config.url.includes('/auth/refresh')) {
          started.resolve(); await finish.promise
          if (refreshFails) return unauthorized(config)
          return ok(config, { token: 'stale-access', refreshToken: 'stale-refresh' })
        }
        return unauthorized(config)
      })
      const request = api.get('/old').then(() => 'resolved', () => 'rejected')
      await started.promise
      app.logout()
      if (switchUser) await login('two')
      finish.resolve()
      assert.equal(await request, 'rejected')
      assert.equal(localStorage.getItem('ltc.token'), switchUser ? 'two-access' : null)
      assert.equal(app.token, switchUser ? 'two-access' : '')
      assert.deepEqual(redirects, [])
    })
  }
}
test('迟到的旧用户 401 不携带新用户身份重放', async () => {
  const finish = deferred(), started = deferred()
  adapter(async config => { started.resolve(); await finish.promise; return unauthorized(config) })
  const request = api.get('/old').then(() => 'resolved', () => 'rejected')
  await started.promise
  await login('two')
  finish.resolve()
  assert.equal(await request, 'rejected')
  assert.equal(app.token, 'two-access')
  assert.deepEqual(redirects, [])
})
test('登录 401 原样拒绝，不刷新、不跳转、不清除当前会话', async () => {
  let calls = 0
  adapter(config => { calls++; return unauthorized(config) })
  await assert.rejects(api.post('/auth/login', {}))
  assert.equal(calls, 1)
  assert.equal(app.token, 'one-access')
  assert.deepEqual(redirects, [])
})
test('刷新失败只清理一次会话并同步 Pinia', async () => {
  adapter(config => unauthorized(config))
  await Promise.allSettled([api.get('/a'), api.get('/b')])
  assert.equal(app.token, '')
  assert.equal(app.user, null)
  assert.deepEqual(redirects, ['/login'])
})
test('重放再 401 有界失败，不刷新循环', async () => {
  let refreshes = 0
  adapter(config => {
    if (config.url.includes('/auth/refresh')) {
      refreshes++
      return Promise.resolve(ok(config, { token: 'fresh-access', refreshToken: 'fresh-refresh' }))
    }
    return unauthorized(config)
  })
  await assert.rejects(api.get('/a'))
  assert.equal(refreshes, 1)
  assert.equal(app.token, '')
})
test('通知过滤发送真实后端 unread/category 参数', async () => {
  let request
  adapter(async config => { request = config; return ok(config, []) })
  await commonApi.notificationApi.list({ unread: true, category: 'approval' })
  const url = new URL(api.getUri(request), 'http://localhost')
  assert.equal(url.searchParams.get('unread'), 'true')
  assert.equal(url.searchParams.get('category'), 'approval')
})
test('common store 返回列表并按 isRead 更新，重复已读不重复扣数', async () => {
  adapter(async config => ok(config, config.url.includes('unread-count') ? { count: 3 } :
    config.method === 'get' ? [{ id: 'n', isRead: false }] : null))
  const store = useCommonStore()
  const rows = await store.fetchNotifications()
  assert.equal(rows?.[0]?.id, 'n')
  await store.fetchUnreadCount()
  await store.markNotificationRead('n')
  await store.markNotificationRead('n')
  assert.equal(store.notifications[0].isRead, true)
  assert.equal(store.unreadCount, 2)
  await store.deleteNotification('n')
  assert.equal(store.unreadCount, 2)
})
test('通知切换筛选时迟到列表不覆盖最新结果', async () => {
  const finish = deferred(), started = deferred()
  adapter(async config => {
    const url = new URL(api.getUri(config), 'http://localhost')
    const category = url.searchParams.get('category')
    if (!started.seen) { started.seen = true; started.resolve(); await finish.promise }
    return ok(config, [{ id: category }])
  })
  const store = useCommonStore()
  const first = store.fetchNotifications({ category: 'approval' })
  await started.promise
  await store.fetchNotifications({ category: 'ticket' })
  finish.resolve()
  await first
  assert.equal(store.notifications[0].id, 'ticket')
  assert.equal(store.loading.notifications, false)
})
test('待办 done 字段和空响应切换契约', async () => {
  let done = false
  adapter(async config => {
    if (config.method === 'post') { done = true; return ok(config, null) }
    return ok(config, [{ id: 'todo', done }])
  })
  const store = useCommonStore()
  await store.fetchTodos()
  await store.toggleTodo('todo')
  assert.equal(store.todos[0].done, true)
  assert.equal(store.pendingTodos.length, 0)
})
test('附件上传携带后端必填资源字段', async () => {
  let request
  adapter(async config => { request = config; return ok(config, { id: 'file' }) })
  await commonApi.attachmentApi.upload(new Blob(['test']), { resourceType: 'customer', resourceId: 'c', category: 'other' })
  assert.equal(request.data.get('resourceType'), 'customer')
  assert.equal(request.data.get('resourceId'), 'c')
})

test('业务码严格为数值 0，false/0/分页元信息与下载不被误解包', async () => {
  for (const code of ['0', 'ok', 'success', -1]) {
    assert.throws(() => useDataStore()._unwrap(ok({}, null, code)))
  }
  assert.equal(unwrapResponse(ok({}, 0)), 0)
  assert.equal(unwrapResponse(false), false)
  const page = { items: [], total: 40, page: 2 }
  assert.deepEqual(unwrapResponse(page), page)
  const blob = new Blob(['file'])
  adapter(async config => ({ ...ok(config), data: blob }))
  const response = await commonApi.attachmentApi.download('file')
  assert.equal(response.data, blob)
})

for (const switchUser of [false, true]) {
  test(`旧会话成功回包晚于${switchUser ? '切换用户' : '退出'}时拒绝回填`, async () => {
    const finish = deferred(), started = deferred()
    adapter(async config => {
      if (config.url === '/auth/logout') return ok(config)
      started.resolve(); await finish.promise
      return ok(config, [{ id: 'old' }])
    })
    const store = useCommonStore()
    const request = store.fetchTodos().then(() => 'resolved', () => 'rejected')
    await started.promise
    if (switchUser) await login('two')
    else await app.logout()
    finish.resolve()
    assert.equal(await request, 'rejected')
    assert.deepEqual(store.todos, [])
  })
}

test('注销立即清空本地，后端请求保留旧 token，迟到注销不清新会话', async () => {
  const finish = deferred(), started = deferred()
  adapter(async config => { started.resolve(config); await finish.promise; return ok(config) })
  const logout = app.logout()
  assert.equal(app.token, '')
  assert.equal(localStorage.getItem('ltc.token'), null)
  const config = await started.promise
  await login('two')
  finish.resolve()
  await logout
  assert.equal(config.headers.Authorization, 'Bearer one-access')
  assert.equal(app.token, 'two-access')
  assert.deepEqual(redirects, [])
})

test('迟到登录不能覆盖新登录或注销', async () => {
  for (const switchUser of [false, true]) {
    const finish = deferred(), started = deferred()
    adapter(async config => {
      if (config.url === '/auth/logout') return ok(config)
      started.resolve(); await finish.promise
      return ok(config, { token: 'late', refreshToken: 'late-r', user: { id: 'late' } })
    })
    const pending = app.login({ username: 'late', password: 'test' }).then(() => 'resolved', () => 'rejected')
    await started.promise
    if (switchUser) await login('two')
    else await app.logout()
    finish.resolve()
    assert.equal(await pending, 'rejected')
    assert.equal(app.token, switchUser ? 'two-access' : '')
  }
})

test('业务失败的刷新不重放、不写入 token', async () => {
  let calls = 0
  adapter(async config => {
    calls++
    return config.url.includes('/auth/refresh') ? ok(config, { token: 'bad' }, -1) : unauthorized(config)
  })
  await assert.rejects(api.get('/a'))
  assert.equal(calls, 2)
  assert.equal(app.token, '')
  assert.deepEqual(redirects, ['/login'])
})

test('common 各列表 fetch 返回解包数据，空响应返回空列表', async () => {
  const store = useCommonStore()
  const data = useDataStore()
  for (const body of [[{ id: 'item', done: false }], null]) {
    adapter(async config => ok(config, body))
    for (const fetch of ['fetchApprovals', 'fetchActivities', 'fetchTodos']) {
      assert.deepEqual(await store[fetch](), body ?? [])
      assert.deepEqual(await data[fetch](), body ?? [])
    }
    assert.deepEqual(await store.fetchApprovalFlows(), body ?? [])
    assert.deepEqual(await store.fetchApprovalDelegates(), body ?? [])
  }
})

test('通知并发已读只扣一次，全部已读使用 isRead', async () => {
  adapter(async config => ok(config, null))
  const store = useCommonStore()
  store.notifications = [{ id: 'a', isRead: false }, { id: 'b', isRead: false }]
  store.unreadCount = 2
  await Promise.all([store.markNotificationRead('a'), store.markNotificationRead('a')])
  assert.equal(store.unreadCount, 1)
  await store.markAllNotificationsRead()
  assert.ok(store.notifications.every(item => item.isRead))
  assert.equal(store.unreadCount, 0)
})

test('旧筛选先返回不会提前关闭新筛选的 loading', async () => {
  const first = deferred(), second = deferred(), started = deferred()
  let calls = 0
  adapter(async config => {
    const index = ++calls
    if (index === 2) started.resolve()
    await (index === 1 ? first : second).promise
    return ok(config, [{ id: String(index) }])
  })
  const store = useCommonStore()
  const old = store.fetchNotifications({ category: 'approval' })
  const latest = store.fetchNotifications({ category: 'system' })
  await started.promise
  first.resolve()
  await old
  assert.equal(store.loading.notifications, true)
  assert.deepEqual(store.notifications, [])
  second.resolve()
  await latest
  assert.equal(store.loading.notifications, false)
  assert.equal(store.notifications[0].id, '2')
})

test('附件分类、上传进度及列表资源过滤透传', async () => {
  const requests = []
  const progress = () => {}
  adapter(async config => { requests.push(config); return ok(config, []) })
  await commonApi.attachmentApi.upload(new Blob(['test']), {
    resourceType: 'contract', resourceId: 'c', category: 'contract'
  }, progress)
  assert.equal(requests[0].data.get('category'), 'contract')
  assert.equal(requests[0].onUploadProgress, progress)
  await commonApi.attachmentApi.list({ resourceType: 'contract', resourceId: 'c' })
  const url = new URL(api.getUri(requests[1]), 'http://localhost')
  assert.equal(url.searchParams.get('resourceType'), 'contract')
  assert.equal(url.searchParams.get('resourceId'), 'c')
})

test('无 refreshToken 的并发 401 只清理和跳转一次', async () => {
  localStorage.removeItem('ltc.refresh')
  let calls = 0
  adapter(async config => { calls++; return unauthorized(config) })
  const results = await Promise.allSettled([api.get('/a'), api.get('/b')])
  assert.ok(results.every(result => result.status === 'rejected'))
  assert.equal(calls, 2)
  assert.equal(app.token, '')
  assert.equal(app.refreshToken, '')
  assert.equal(app.user, null)
  for (const key of ['ltc.token', 'ltc.refresh', 'ltc.user', 'ltc.menus', 'ltc.perms']) {
    assert.equal(localStorage.getItem(key), null)
  }
  assert.deepEqual(redirects, ['/login'])
})

test('登录 action 失败仍保留已有会话', async () => {
  adapter(config => unauthorized(config))
  await assert.rejects(app.login({ username: 'bad', password: 'test' }))
  assert.equal(app.token, 'one-access')
  assert.equal(app.user.id, 'one')
  assert.equal(localStorage.getItem('ltc.refresh'), 'one-refresh')
  assert.deepEqual(redirects, [])
})

test('相同用户重新登录也隔离旧请求，不能只比较 userId', async () => {
  const finish = deferred(), started = deferred()
  adapter(async config => { started.resolve(); await finish.promise; return unauthorized(config) })
  const request = api.get('/old').then(() => 'resolved', () => 'rejected')
  await started.promise
  await login('one')
  finish.resolve()
  assert.equal(await request, 'rejected')
  assert.equal(app.token, 'one-access')
  assert.deepEqual(redirects, [])
})

test('旧刷新 finally 不清除新会话的刷新锁', async () => {
  const oldFinish = deferred(), oldStarted = deferred()
  adapter(async config => {
    if (config.url.includes('/auth/refresh')) {
      oldStarted.resolve(); await oldFinish.promise
      return ok(config, { token: 'old', refreshToken: 'old-r' })
    }
    return unauthorized(config)
  })
  const oldRequest = api.get('/old').then(() => 'resolved', () => 'rejected')
  await oldStarted.promise
  await login('two')
  const finish = deferred(), started = deferred(), thirdStarted = deferred()
  let refreshes = 0
  adapter(async config => {
    if (config.url.includes('/auth/refresh')) {
      refreshes++; started.resolve(); await finish.promise
      return ok(config, { token: 'two-new', refreshToken: 'two-new-r' })
    }
    if (config.url === '/third') thirdStarted.resolve()
    return config.headers.Authorization === 'Bearer two-access' ? unauthorized(config) : ok(config)
  })
  const newRequest = api.get('/new')
  await started.promise
  oldFinish.resolve()
  assert.equal(await oldRequest, 'rejected')
  const third = api.get('/third')
  await thirdStarted.promise
  finish.resolve()
  await Promise.all([newRequest, third])
  assert.equal(refreshes, 1)
  assert.equal(app.token, 'two-new')
  assert.equal(app.refreshToken, 'two-new-r')
  assert.deepEqual(redirects, [])
})

for (const failure of ['missing-token', 'timeout']) {
  test(`刷新 ${failure} 时不重放、不留下半更新会话`, async () => {
    let calls = 0
    adapter(async config => {
      calls++
      if (config.url.includes('/auth/refresh')) {
        assert.equal(config.timeout, 30000)
        if (failure === 'timeout') throw new axios.AxiosError('timeout', 'ECONNABORTED', config)
        return ok(config, { refreshToken: 'new-r' })
      }
      return unauthorized(config)
    })
    await assert.rejects(api.get('/a'))
    assert.equal(calls, 2)
    assert.equal(app.token, '')
    assert.equal(localStorage.getItem('ltc.refresh'), null)
    assert.deepEqual(redirects, ['/login'])
  })
}

test('业务及网络失败不污染列表并复原 loading，普通超时不驱逐会话', async () => {
  const store = useCommonStore()
  store.todos = [{ id: 'existing', done: false }]
  adapter(async config => ok(config, null, -1))
  await assert.rejects(store.fetchTodos())
  assert.equal(store.todos[0].id, 'existing')
  assert.equal(store.loading.todos, false)
  adapter(async config => { throw new axios.AxiosError('timeout', 'ECONNABORTED', config) })
  await assert.rejects(store.fetchNotifications(), error => error.code === 'ECONNABORTED')
  assert.equal(store.loading.notifications, false)
  assert.equal(app.token, 'one-access')
  assert.deepEqual(redirects, [])
})

test('通知数量返回值和删除未读通知的计数一致', async () => {
  adapter(async config => ok(config, config.method === 'get' ? { count: 1 } : null))
  const store = useCommonStore()
  store.notifications = [{ id: 'n', isRead: false }]
  assert.equal(await store.fetchUnreadCount(), 1)
  await store.deleteNotification('n')
  await store.deleteNotification('n')
  assert.deepEqual(store.notifications, [])
  assert.equal(store.unreadCount, 0)
})

test('setLocale 同步全局 i18n 的已有修复仍保留', async () => {
  const { default: i18n } = await server.ssrLoadModule('/src/i18n/index.js')
  app.setLocale('en-US')
  assert.equal(app.locale, 'en-US')
  assert.equal(i18n.global.locale.value, 'en-US')
  app.setLocale('zh-CN')
})
