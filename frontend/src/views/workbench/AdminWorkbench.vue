<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.title') }}</h1>
        <p class="page-subtitle">{{ $t('workbench.subtitle', { name: appStore.userName }) }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="$router.push('/admin/users')">用户管理</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>加载中...</div>
    </div>

    <template v-else>
      <!-- Stats Row -->
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">总用户数</div>
          <div class="stat-value">{{ totalUsers }}</div>
          <div class="stat-change up">{{ activeUsers }} 活跃</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">系统角色</div>
          <div class="stat-value">{{ totalRoles }}</div>
          <div class="stat-change up">{{ customRoles }} 自定义</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">今日登录</div>
          <div class="stat-value">{{ todayLogins }}</div>
          <div class="stat-change up">较昨日 +12%</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">系统告警</div>
          <div class="stat-value">{{ systemAlerts }}</div>
          <div class="stat-change down">需要处理</div>
        </div>
      </div>

      <!-- Main Content -->
      <div class="workbench-main">
        <div>
          <!-- Recent Users -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              最近活跃用户
              <button class="btn-ghost btn-sm" @click="$router.push('/admin/users')">查看全部 →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead>
                    <tr>
                      <th>用户名</th>
                      <th>姓名</th>
                      <th>角色</th>
                      <th>最后登录</th>
                      <th>状态</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="user in recentUsers" :key="user.id">
                      <td class="table-link" @click="$router.push(`/admin/users/${user.id}`)">{{ user.username }}</td>
                      <td>{{ user.name }}</td>
                      <td><span class="badge badge-info">{{ user.roleName }}</span></td>
                      <td>{{ user.lastLogin }}</td>
                      <td><span class="badge" :class="user.status === 1 ? 'badge-success' : 'badge-danger'">{{ user.status === 1 ? '正常' : '禁用' }}</span></td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <!-- System Overview -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              系统概览
              <button class="btn-ghost btn-sm" @click="$router.push('/admin/config')">系统配置 →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <div class="system-grid">
                  <div class="system-item">
                    <div class="system-label">数据库状态</div>
                    <div class="system-value success">正常</div>
                  </div>
                  <div class="system-item">
                    <div class="system-label">API 响应时间</div>
                    <div class="system-value">128ms</div>
                  </div>
                  <div class="system-item">
                    <div class="system-label">存储使用</div>
                    <div class="system-value">45%</div>
                  </div>
                  <div class="system-item">
                    <div class="system-label">备份状态</div>
                    <div class="system-value success">已备份</div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Right Sidebar -->
        <div>
          <!-- Quick Actions -->
          <div class="card">
            <div class="card-header">
              <h3>快捷操作</h3>
            </div>
            <div class="card-body">
              <div class="quick-actions">
                <button class="quick-action-btn" @click="$router.push('/admin/users')">
                  <span>👥</span>
                  <span>用户管理</span>
                </button>
                <button class="quick-action-btn" @click="$router.push('/admin/roles')">
                  <span>🔐</span>
                  <span>角色管理</span>
                </button>
                <button class="quick-action-btn" @click="$router.push('/admin/audit-logs')">
                  <span>📋</span>
                  <span>审计日志</span>
                </button>
                <button class="quick-action-btn" @click="$router.push('/admin/config')">
                  <span>⚙️</span>
                  <span>系统配置</span>
                </button>
              </div>
            </div>
          </div>

          <!-- Recent Audit Logs -->
          <div class="card" style="margin-top: var(--sp-4)">
            <div class="card-header">
              <h3>最近操作日志</h3>
              <button class="btn-ghost btn-sm" @click="$router.push('/admin/audit-logs')">查看全部 →</button>
            </div>
            <div class="card-body">
              <div class="log-list">
                <div v-for="log in recentLogs" :key="log.id" class="log-item">
                  <div class="log-action">{{ log.action }}</div>
                  <div class="log-meta">{{ log.username }} · {{ log.time }}</div>
                </div>
                <div v-if="!recentLogs.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">
                  暂无日志
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useAppStore } from '@/stores/app'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const appStore = useAppStore()
const dataStore = useDataStore()
const toast = useToast()
const loading = ref(true)

const totalUsers = computed(() => 25)
const activeUsers = computed(() => 18)
const totalRoles = computed(() => 5)
const customRoles = computed(() => 2)
const todayLogins = computed(() => 42)
const systemAlerts = computed(() => 3)

const recentUsers = computed(() => [
  { id: 1, username: 'zhangwei', name: '张伟', roleName: '销售人员', lastLogin: '10分钟前', status: 1 },
  { id: 2, username: 'lina', name: '李娜', roleName: '销售人员', lastLogin: '30分钟前', status: 1 },
  { id: 3, username: 'wanglei', name: '王磊', roleName: '项目经理', lastLogin: '1小时前', status: 1 },
  { id: 4, username: 'zhaomin', name: '赵敏', roleName: '售前顾问', lastLogin: '2小时前', status: 1 },
  { id: 5, username: 'director', name: '陈总', roleName: '销售总监', lastLogin: '3小时前', status: 1 },
])

const recentLogs = computed(() => [
  { id: 1, action: '创建用户', username: 'admin', time: '10分钟前' },
  { id: 2, action: '修改角色权限', username: 'admin', time: '30分钟前' },
  { id: 3, action: '导出数据', username: 'director', time: '1小时前' },
  { id: 4, action: '登录系统', username: 'zhangwei', time: '2小时前' },
])

onMounted(async () => {
  try {
    await dataStore.fetchAll()
  } catch (e) {
    toast.error('加载数据失败')
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.system-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: var(--sp-3);
}
.system-item {
  padding: var(--sp-3);
  background: var(--bg-secondary);
  border-radius: var(--radius-md);
}
.system-label {
  font-size: var(--text-xs);
  color: var(--text-tertiary);
  margin-bottom: 4px;
}
.system-value {
  font-size: var(--text-lg);
  font-weight: 600;
}
.system-value.success {
  color: var(--success-color);
}
.quick-actions {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: var(--sp-2);
}
.quick-action-btn {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--sp-1);
  padding: var(--sp-3);
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: all 0.2s;
}
.quick-action-btn:hover {
  background: var(--primary-color);
  color: white;
}
.quick-action-btn span:first-child {
  font-size: 20px;
}
.quick-action-btn span:last-child {
  font-size: var(--text-xs);
}
.log-list {
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}
.log-item {
  padding: var(--sp-2);
  background: var(--bg-secondary);
  border-radius: var(--radius-sm);
}
.log-action {
  font-weight: 500;
  font-size: var(--text-sm);
}
.log-meta {
  font-size: var(--text-xs);
  color: var(--text-tertiary);
  margin-top: 2px;
}
</style>
