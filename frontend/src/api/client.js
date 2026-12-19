import axios from 'axios'

const TOKEN_KEY = 'ltc.token'
const REFRESH_KEY = 'ltc.refresh'
const SESSION_KEYS = [TOKEN_KEY, REFRESH_KEY, 'ltc.user', 'ltc.menus', 'ltc.perms']

export const api = axios.create({ baseURL: '/api', timeout: 30000 })

// 客户端不依赖 store；由应用层注入响应式状态同步与提示回调。
let sessionHandlers = {}
let sessionEpoch = 0
let refreshState = null

export function setSessionHandlers(handlers) {
  sessionHandlers = handlers
}

export function beginSession() {
  sessionEpoch++
  refreshState = null
  return sessionEpoch
}

export function assertSessionEpoch(epoch) {
  if (epoch !== sessionEpoch) throw new axios.CanceledError('会话已变更')
}

export function clearSession() {
  beginSession()
  SESSION_KEYS.forEach(key => localStorage.removeItem(key))
  sessionHandlers.onClear?.()
}

function userId() {
  try {
    return JSON.parse(localStorage.getItem('ltc.user') || 'null')?.id ?? null
  } catch {
    return null
  }
}

function isCurrentSession(session) {
  return session?.epoch === sessionEpoch && session.userId === userId()
}

function assertCurrentSession(config) {
  if (!isCurrentSession(config?._session)) {
    throw new axios.CanceledError('会话已变更', config)
  }
}

function isAuthCall(config) {
  return /\/auth\/(login|refresh|logout)\/?$/.test((config?.url || '').split('?')[0])
}

// 只剥离 Axios 外壳和标准业务信封，分页对象的 data/items/total 原样保留。
export function unwrapResponse(response) {
  const isAxiosResponse = response && typeof response.status === 'number' &&
    ('config' in response || 'headers' in response)
  const body = isAxiosResponse ? response.data : response
  if (body && typeof body === 'object' && !Array.isArray(body) && 'code' in body) {
    if (body.code !== 0) {
      throw new axios.AxiosError(body.message || `业务错误 (code=${body.code})`,
        'ERR_BUSINESS', response?.config, response?.request,
        isAxiosResponse ? response : { data: body })
    }
    return body.data ?? null
  }
  return body ?? null
}

// 同步捕获发起时的身份，避免请求排队期间切换用户后误用新用户 token。
api.interceptors.request.use(config => {
  config._session ??= { epoch: sessionEpoch, userId: userId() }
  assertCurrentSession(config)
  const token = localStorage.getItem(TOKEN_KEY) || ''
  config._accessToken = token
  if (token) config.headers.set('Authorization', `Bearer ${token}`)
  else config.headers.delete('Authorization')
  return config
}, error => { throw error }, { synchronous: true })

function expireSession(session) {
  if (!isCurrentSession(session)) return
  clearSession()
  if (typeof window !== 'undefined' && window.location.pathname !== '/login') {
    window.location.href = '/login'
  }
}

function refreshSession(session) {
  if (refreshState && refreshState.session.epoch === session.epoch) return refreshState.promise
  const state = { session }
  state.promise = (async () => {
    const response = await api.post('/auth/refresh', {
      refreshToken: localStorage.getItem(REFRESH_KEY)
    }, { _session: session })
    assertCurrentSession(response.config)
    const result = unwrapResponse(response)
    if (!result?.token || !result?.refreshToken) {
      throw new axios.AxiosError('刷新响应缺少 token', 'ERR_BAD_RESPONSE', response.config, response.request, response)
    }
    localStorage.setItem(TOKEN_KEY, result.token)
    localStorage.setItem(REFRESH_KEY, result.refreshToken)
    sessionHandlers.onTokens?.(result)
  })().finally(() => {
    // 旧会话刷新结束不能清除新会话的并发刷新锁。
    if (refreshState === state) refreshState = null
  })
  refreshState = state
  return state.promise
}

api.interceptors.response.use(response => {
  assertCurrentSession(response.config)
  unwrapResponse(response)
  return response
}, async error => {
  const original = error.config
  // 登录失败不驱逐当前会话，旧身份的任何失败都不得影响新身份。
  if (!original || !isCurrentSession(original._session) || isAuthCall(original)) throw error
  if (error.response?.status === 401) {
    if (original._retried) {
      expireSession(original._session)
      throw error
    }
    original._retried = true
    const token = localStorage.getItem(TOKEN_KEY)
    // 同一会话中刷新已结束但旧请求才返回 401：只重放，不再次刷新。
    if (token && token !== original._accessToken) return api.request(original)
    if (!localStorage.getItem(REFRESH_KEY)) {
      expireSession(original._session)
      throw error
    }
    try {
      await refreshSession(original._session)
    } catch (refreshError) {
      expireSession(original._session)
      throw refreshError
    }
    assertCurrentSession(original)
    return api.request(original)
  }
  if (error.response?.status === 403) {
    sessionHandlers.onForbidden?.(error.response?.data?.message || '无权限访问')
  }
  throw error
})
