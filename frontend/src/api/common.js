/**
 * 通用 API
 * 包含审批、活动、待办、通知、附件等通用功能
 */

import { api, unwrapResponse, buildQueryString } from './index'

// ── 审批管理 ──

export const approvalApi = {
  /**
   * 获取审批列表
   * @param {string} status - 状态筛选
   */
  list(status = '') {
    const qs = buildQueryString({ status })
    return api.get(`/approvals${qs}`).then(unwrapResponse)
  },

  /**
   * 创建审批
   * @param {Object} data - 审批数据
   */
  create(data) {
    return api.post('/approvals', data).then(unwrapResponse)
  },

  /**
   * 删除审批
   * @param {string} id - 审批 ID
   */
  delete(id) {
    return api.delete(`/approvals/${id}`).then(unwrapResponse)
  },

  /**
   * 审批通过
   * @param {string} id - 审批 ID
   * @param {Object} data - 审批意见
   */
  approve(id, data) {
    return api.post(`/approvals/${id}/approve`, data).then(unwrapResponse)
  },

  /**
   * 审批拒绝
   * @param {string} id - 审批 ID
   * @param {Object} data - 拒绝原因
   */
  reject(id, data) {
    return api.post(`/approvals/${id}/reject`, data).then(unwrapResponse)
  },

  /**
   * 获取审批步骤
   * @param {string} approvalId - 审批 ID
   */
  getSteps(approvalId) {
    return api.get(`/approvals/${approvalId}/steps`).then(unwrapResponse)
  },

  /**
   * 委派审批
   * @param {string} id - 审批 ID
   * @param {Object} data - 委派信息
   */
  delegate(id, data) {
    return api.post(`/approvals/${id}/delegate`, data).then(unwrapResponse)
  },

  /**
   * 审批步骤操作
   * @param {string} approvalId - 审批 ID
   * @param {string} stepId - 步骤 ID
   * @param {Object} data - 操作数据
   */
  actStep(approvalId, stepId, data) {
    return api.post(`/approvals/${approvalId}/steps/${stepId}/act`, data).then(unwrapResponse)
  },

  /**
   * 获取审批流列表
   * @param {Object} params - 查询参数
   */
  listFlows(params = {}) {
    const qs = buildQueryString(params)
    return api.get(`/approval-flows${qs}`).then(unwrapResponse)
  },

  /**
   * 获取审批流详情
   * @param {string} id - 审批流 ID
   */
  getFlow(id) {
    return api.get(`/approval-flows/${id}`).then(unwrapResponse)
  },

  /**
   * 获取审批委派列表
   * @param {Object} params - 查询参数
   */
  listDelegates(params = {}) {
    const qs = buildQueryString(params)
    return api.get(`/approval-delegates${qs}`).then(unwrapResponse)
  },

  /**
   * 创建审批委派规则
   */
  createDelegate(data) {
    return api.post('/approval-delegates', data).then(unwrapResponse)
  },

  /**
   * 删除审批委派规则
   */
  deleteDelegate(id) {
    return api.delete(`/approval-delegates/${id}`).then(unwrapResponse)
  }
}

// ── 用户 ──

export const userApi = {
  /**
   * 获取用户列表
   */
  list() {
    return api.get('/users').then(unwrapResponse)
  }
}

// ── 活动管理 ──

export const activityApi = {
  /**
   * 获取活动列表
   */
  list() {
    return api.get('/activities').then(unwrapResponse)
  }
}

// ── 待办管理 ──

export const todoApi = {
  /**
   * 获取待办列表
   */
  list() {
    return api.get('/todos').then(unwrapResponse)
  },

  /**
   * 创建待办
   * @param {Object} data - 待办数据
   */
  create(data) {
    return api.post('/todos', data).then(unwrapResponse)
  },

  /**
   * 切换待办完成状态
   * @param {string} id - 待办 ID
   */
  toggle(id) {
    return api.post(`/todos/${id}/toggle`).then(unwrapResponse)
  }
}

// ── 通知管理 ──

export const notificationApi = {
  /**
   * 获取通知列表（unread/category 筛选）
   */
  list(params = {}) {
    return api.get(`/notifications${buildQueryString(params)}`).then(unwrapResponse)
  },

  /**
   * 获取未读通知数量
   */
  getUnreadCount() {
    return api.get('/notifications/unread-count').then(unwrapResponse)
  },

  /**
   * 按优先级获取通知
   */
  getByPriority() {
    return api.get('/notifications/by-priority').then(unwrapResponse)
  },

  /**
   * 获取通知统计
   */
  getStats() {
    return api.get('/notifications/stats').then(unwrapResponse)
  },

  /**
   * 获取通知详情
   * @param {string} notifId - 通知 ID
   */
  get(notifId) {
    return api.get(`/notifications/${notifId}`).then(unwrapResponse)
  },

  /**
   * 创建通知
   * @param {Object} data - 通知数据
   */
  create(data) {
    return api.post('/notifications', data).then(unwrapResponse)
  },

  /**
   * 标记通知已读
   * @param {string} notifId - 通知 ID
   */
  markRead(notifId) {
    return api.put(`/notifications/${notifId}/read`).then(unwrapResponse)
  },

  /**
   * 标记所有通知已读
   */
  markAllRead() {
    return api.put('/notifications/read-all').then(unwrapResponse)
  },

  /**
   * 删除通知
   * @param {string} notifId - 通知 ID
   */
  delete(notifId) {
    return api.delete(`/notifications/${notifId}`).then(unwrapResponse)
  }
}

// ── 附件管理 ──

export const attachmentApi = {
  /**
   * 上传附件
   * @param {File} file - 文件
   * @param {Object} options - resourceType/resourceId/category
   * @param {Function} onProgress - 进度回调
   */
  upload(file, options = {}, onProgress) {
    // 兼容旧进度回调位置；资源归属仍由后端校验。
    if (typeof options === 'function') {
      onProgress = options
      options = {}
    }
    const formData = new FormData()
    formData.append('file', file)
    for (const key of ['resourceType', 'resourceId', 'category']) {
      if (options[key] != null) formData.append(key, options[key])
    }
    return api.post('/attachments/upload', formData, {
      onUploadProgress: onProgress
    }).then(unwrapResponse)
  },

  /**
   * 获取附件列表（resourceType/resourceId 筛选）
   */
  list(params = {}) {
    return api.get(`/attachments${buildQueryString(params)}`).then(unwrapResponse)
  },

  /**
   * 下载附件
   * @param {string} id - 附件 ID
   */
  download(id) {
    return api.get(`/attachments/${id}/download`, { responseType: 'blob' })
  },

  /**
   * 删除附件
   * @param {string} id - 附件 ID
   */
  delete(id) {
    return api.delete(`/attachments/${id}`).then(unwrapResponse)
  }
}

// ── 知识库管理 ──

export const knowledgeApi = {
  /**
   * 获取知识库文章列表
   */
  listArticles() {
    return api.get('/knowledge-base').then(unwrapResponse)
  },

  /**
   * 获取知识库文章详情
   * @param {string} id - 文章 ID
   */
  getArticle(id) {
    return api.get(`/knowledge-base/${id}`).then(unwrapResponse)
  },

  /**
   * 创建知识库文章
   * @param {Object} data - 文章数据
   */
  createArticle(data) {
    return api.post('/knowledge-base', data).then(unwrapResponse)
  },

  /**
   * 更新知识库文章
   * @param {string} id - 文章 ID
   * @param {Object} data - 文章数据
   */
  updateArticle(id, data) {
    return api.put(`/knowledge-base/${id}`, data).then(unwrapResponse)
  },

  /**
   * 删除知识库文章
   * @param {string} id - 文章 ID
   */
  deleteArticle(id) {
    return api.delete(`/knowledge-base/${id}`).then(unwrapResponse)
  }
}

// ── 报表与看板 ──

export const reportApi = {
  /**
   * 获取数据看板
   */
  getDashboard() {
    return api.get('/reports/dashboard').then(unwrapResponse)
  },

  /**
   * 获取产品分析报表
   */
  getProductAnalysis() {
    return api.get('/reports/product-analysis').then(unwrapResponse)
  }
}
