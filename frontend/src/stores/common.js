/**
 * 通用 Store
 * 包含审批、活动、待办、通知等通用功能
 */

import { defineStore } from 'pinia'
import {
  approvalApi,
  activityApi,
  todoApi,
  notificationApi,
  userApi
} from '@/api/common'

export const useCommonStore = defineStore('common', {
  state: () => ({
    // 审批
    approvals: [],
    approvalFlows: [],
    approvalDelegates: [],
    users: [],
    
    // 活动
    activities: [],
    
    // 待办
    todos: [],
    
    // 通知
    notifications: [],
    unreadCount: 0,
    notificationRequestId: 0,
    
    // 加载状态
    loading: {
      approvals: false,
      activities: false,
      todos: false,
      notifications: false
    }
  }),
  
  getters: {
    /**
     * 待处理审批
     */
    pendingApprovals: (state) => {
      return state.approvals.filter(a => a.status === 'pending')
    },
    
    /**
     * 未完成待办
     */
    pendingTodos: (state) => {
      return state.todos.filter(t => !t.done)
    },
    
    /**
     * 按状态分组审批
     */
    approvalsByStatus: (state) => {
      const grouped = {
        pending: [],
        approved: [],
        rejected: [],
        cancelled: []
      }
      state.approvals.forEach(a => {
        if (grouped[a.status]) {
          grouped[a.status].push(a)
        }
      })
      return grouped
    }
  },
  
  actions: {
    // ── 审批管理 ──
    
    /**
     * 获取审批列表
     * @param {string} status - 状态筛选
     */
    async fetchApprovals(status = '') {
      this.loading.approvals = true
      try {
        const data = await approvalApi.list(status)
        this.approvals = data ?? []
        return this.approvals
      } finally {
        this.loading.approvals = false
      }
    },
    
    /**
     * 创建审批
     * @param {Object} data - 审批数据
     */
    async createApproval(data) {
      const result = await approvalApi.create(data)
      this.approvals.unshift(result)
      return result
    },
    
    /**
     * 审批通过
     * @param {string} id - 审批 ID
     * @param {Object} data - 审批意见
     */
    async approveApproval(id, data) {
      const result = await approvalApi.approve(id, data)
      const index = this.approvals.findIndex(a => a.id === id)
      if (index > -1) {
        this.approvals[index] = { ...this.approvals[index], ...result }
      }
      return result
    },
    
    /**
     * 审批拒绝
     * @param {string} id - 审批 ID
     * @param {Object} data - 拒绝原因
     */
    async rejectApproval(id, data) {
      const result = await approvalApi.reject(id, data)
      const index = this.approvals.findIndex(a => a.id === id)
      if (index > -1) {
        this.approvals[index] = { ...this.approvals[index], ...result }
      }
      return result
    },
    
    /**
     * 获取审批步骤
     * @param {string} approvalId - 审批 ID
     */
    async fetchApprovalSteps(approvalId) {
      return await approvalApi.getSteps(approvalId)
    },
    
    /**
     * 获取审批流列表
     * @param {Object} params - 查询参数
     */
    async fetchApprovalFlows(params = {}) {
      const data = await approvalApi.listFlows(params)
      this.approvalFlows = data ?? []
      return this.approvalFlows
    },
    
    /**
     * 获取审批委派列表
     * @param {Object} params - 查询参数
     */
    async fetchApprovalDelegates(params = {}) {
      const data = await approvalApi.listDelegates(params)
      this.approvalDelegates = data ?? []
      return this.approvalDelegates
    },

    /**
     * 审批步骤操作（多级审批）
     */
    async actApprovalStep(approvalId, stepId, action, comment = '') {
      return await approvalApi.actStep(approvalId, stepId, { action, comment })
    },

    /**
     * 委派审批
     */
    async delegateApproval(approvalId, delegateToId, delegateToName = '', comment = '') {
      return await approvalApi.delegate(approvalId, { delegateToId, delegateToName, comment })
    },

    /**
     * 创建审批委派规则
     */
    async createApprovalDelegate(payload) {
      return await approvalApi.createDelegate(payload)
    },

    /**
     * 删除审批委派规则
     */
    async deleteApprovalDelegate(id) {
      return await approvalApi.deleteDelegate(id)
    },

    /**
     * 获取用户列表
     */
    async fetchUsers() {
      const data = await userApi.list()
      this.users = data ?? []
      return this.users
    },
    
    // ── 活动管理 ──
    
    /**
     * 获取活动列表
     */
    async fetchActivities() {
      this.loading.activities = true
      try {
        const data = await activityApi.list()
        this.activities = data ?? []
        return this.activities
      } finally {
        this.loading.activities = false
      }
    },
    
    // ── 待办管理 ──
    
    /**
     * 获取待办列表
     */
    async fetchTodos() {
      this.loading.todos = true
      try {
        const data = await todoApi.list()
        this.todos = data ?? []
        return this.todos
      } finally {
        this.loading.todos = false
      }
    },
    
    /**
     * 创建待办
     * @param {Object} data - 待办数据
     */
    async createTodo(data) {
      const result = await todoApi.create(data)
      this.todos.unshift(result)
      return result
    },
    
    /**
     * 切换待办完成状态
     * @param {string} id - 待办 ID
     */
    async toggleTodo(id) {
      await todoApi.toggle(id)
      // 后端成功响应不含 todo；重取服务端状态，不猜测 done 的切换结果。
      await this.fetchTodos()
      return this.todos.find(t => t.id === id) ?? null
    },
    
    // ── 通知管理 ──
    
    /**
     * 获取通知列表
     */
    async fetchNotifications(params = {}) {
      const requestId = ++this.notificationRequestId
      this.loading.notifications = true
      try {
        const data = await notificationApi.list(params) ?? []
        if (requestId === this.notificationRequestId) this.notifications = data
        return data
      } finally {
        if (requestId === this.notificationRequestId) this.loading.notifications = false
      }
    },
    
    /**
     * 获取未读通知数量
     */
    async fetchUnreadCount() {
      const data = await notificationApi.getUnreadCount()
      this.unreadCount = data?.count ?? 0
      return this.unreadCount
    },
    
    /**
     * 标记通知已读
     * @param {string} notifId - 通知 ID
     */
    async markNotificationRead(notifId) {
      await notificationApi.markRead(notifId)
      const index = this.notifications.findIndex(n => n.id === notifId)
      if (index > -1 && !this.notifications[index].isRead) {
        this.notifications[index].isRead = true
        this.unreadCount = Math.max(0, this.unreadCount - 1)
      }
    },
    
    /**
     * 标记所有通知已读
     */
    async markAllNotificationsRead() {
      await notificationApi.markAllRead()
      this.notifications.forEach(n => n.isRead = true)
      this.unreadCount = 0
    },
    
    /**
     * 删除通知
     * @param {string} notifId - 通知 ID
     */
    async deleteNotification(notifId) {
      await notificationApi.delete(notifId)
      const index = this.notifications.findIndex(n => n.id === notifId)
      if (index > -1) {
        if (!this.notifications[index].isRead) {
          this.unreadCount = Math.max(0, this.unreadCount - 1)
        }
        this.notifications.splice(index, 1)
      }
    },
    
    // ── 批量操作 ──
    
    /**
     * 加载所有通用数据
     */
    async fetchAll() {
      await Promise.all([
        this.fetchApprovals(),
        this.fetchActivities(),
        this.fetchTodos(),
        this.fetchNotifications(),
        this.fetchUnreadCount()
      ])
    }
  }
})
