/**
 * API 层入口
 * 提供统一的 API 实例和通用工具
 */

// 独立客户端保持底层单向依赖，旧调用仍获得完整 Axios 响应。
export { api, unwrapResponse } from './client'

/**
 * 构建查询参数
 * @param {Object} params - 参数对象
 * @returns {string} 查询字符串
 */
export function buildQueryString(params) {
  if (!params || Object.keys(params).length === 0) return ''
  const searchParams = new URLSearchParams()
  Object.entries(params).forEach(([key, value]) => {
    if (value !== null && value !== undefined && value !== '') {
      searchParams.append(key, value)
    }
  })
  const qs = searchParams.toString()
  return qs ? `?${qs}` : ''
}

/**
 * 分页参数
 */
export function buildPaginationParams(page, pageSize, filters = {}) {
  return {
    page: page || 1,
    pageSize: pageSize || 20,
    ...filters
  }
}
