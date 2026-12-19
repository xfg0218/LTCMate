<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.title') }}</h1>
        <p class="page-subtitle">{{ $t('workbench.subtitle', { name: appStore.userName }) }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="$router.push('/admin/users')">{{ $t('admin.userManagement') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>{{ $t('common.loading') }}</div>
    </div>

    <template v-else>
      <!-- Stats Row -->
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('admin.totalUsers') }}</div>
          <div class="stat-value">{{ totalUsers }}</div>
          <div class="stat-change up">{{ $t('workbench.admin.activeCount', { n: activeUsers }) }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.admin.systemRoles') }}</div>
          <div class="stat-value">{{ totalRoles }}</div>
          <div class="stat-change up">{{ $t('workbench.admin.customCount', { n: customRoles }) }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.admin.todayLogins') }}</div>
          <div class="stat-value">{{ todayLogins }}</div>
          <div class="stat-change up">{{ $t('workbench.admin.vsYesterday') }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('workbench.admin.systemAlerts') }}</div>
          <div class="stat-value">{{ systemAlerts }}</div>
          <div class="stat-change down">{{ $t('workbench.needsAction') }}</div>
        </div>
      </div>

      <!-- Main Content -->
      <div class="workbench-main">
        <div>
          <!-- Recent Users -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              {{ $t('workbench.admin.recentActiveUsers') }}
              <button class="btn-ghost btn-sm" @click="$router.push('/admin/users')">{{ $t('common.viewAll') }} →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead>
                    <tr>
                      <th>{{ $t('admin.username') }}</th>
                      <th>{{ $t('admin.name') }}</th>
                      <th>{{ $t('admin.role') }}</th>
                      <th>{{ $t('workbench.admin.colLastLogin') }}</th>
                      <th>{{ $t('common.status') }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="user in recentUsers" :key="user.id">
                      <td class="table-link" @click="$router.push(`/admin/users/${user.id}`)">{{ user.username }}</td>
                      <td>{{ user.name }}</td>
                      <td><span class="badge badge-info">{{ user.roleName }}</span></td>
                      <td>{{ user.lastLogin }}</td>
                      <td><span class="badge" :class="user.status === 1 ? 'badge-success' : 'badge-danger'">{{ user.status === 1 ? $t('workbench.admin.statusNormal') : $t('admin.disabled') }}</span></td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <!-- System Overview -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              {{ $t('workbench.admin.systemOverview') }}
              <button class="btn-ghost btn-sm" @click="$router.push('/admin/config')">{{ $t('workbench.admin.systemConfig') }} →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <div class="system-grid">
                  <div class="system-item">
                    <div class="system-label">{{ $t('workbench.admin.dbStatus') }}</div>
                    <div class="system-value success">{{ $t('workbench.admin.statusNormal') }}</div>
                  </div>
                  <div class="system-item">
                    <div class="system-label">{{ $t('workbench.admin.apiResponseTime') }}</div>
                    <div class="system-value">128ms</div>
                  </div>
                  <div class="system-item">
                    <div class="system-label">{{ $t('workbench.admin.storageUsage') }}</div>
                    <div class="system-value">45%</div>
                  </div>
                  <div class="system-item">
                    <div class="system-label">{{ $t('workbench.admin.backupStatus') }}</div>
                    <div class="system-value success">{{ $t('workbench.admin.backedUp') }}</div>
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
              <h3>{{ $t('workbench.admin.quickActions') }}</h3>
            </div>
            <div class="card-body">
              <div class="quick-actions">
                <button class="quick-action-btn" @click="$router.push('/admin/users')">
                  <span>👥</span>
                  <span>{{ $t('admin.userManagement') }}</span>
                </button>
                <button class="quick-action-btn" @click="$router.push('/admin/roles')">
                  <span>🔐</span>
                  <span>{{ $t('admin.roleManagement') }}</span>
                </button>
                <button class="quick-action-btn" @click="$router.push('/admin/audit-logs')">
                  <span>📋</span>
                  <span>{{ $t('admin.auditLog') }}</span>
                </button>
                <button class="quick-action-btn" @click="$router.push('/admin/config')">
                  <span>⚙️</span>
                  <span>{{ $t('workbench.admin.systemConfig') }}</span>
                </button>
              </div>
            </div>
          </div>

          <!-- Recent Audit Logs -->
          <div class="card" style="margin-top: var(--sp-4)">
            <div class="card-header">
              <h3>{{ $t('workbench.admin.recentLogs') }}</h3>
              <button class="btn-ghost btn-sm" @click="$router.push('/admin/audit-logs')">{{ $t('common.viewAll') }} →</button>
            </div>
            <div class="card-body">
              <div class="log-list">
                <div v-for="log in recentLogs" :key="log.id" class="log-item">
                  <div class="log-action">{{ log.action }}</div>
                  <div class="log-meta">{{ log.username }} · {{ log.time }}</div>
                </div>
                <div v-if="!recentLogs.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">
                  {{ $t('workbench.admin.noLogs') }}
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
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const appStore = useAppStore()
const loading = ref(true)

const totalUsers = computed(() => 25)
const activeUsers = computed(() => 18)
const totalRoles = computed(() => 5)
const customRoles = computed(() => 2)
const todayLogins = computed(() => 42)
const systemAlerts = computed(() => 3)

const recentUsers = computed(() => [
  { id: 1, username: 'zhangwei', name: t('workbench.admin.demoName1'), roleName: t('workbench.admin.demoRoleSales'), lastLogin: t('workbench.admin.minsAgo', { n: 10 }), status: 1 },
  { id: 2, username: 'lina', name: t('workbench.admin.demoName2'), roleName: t('workbench.admin.demoRoleSales'), lastLogin: t('workbench.admin.minsAgo', { n: 30 }), status: 1 },
  { id: 3, username: 'wanglei', name: t('workbench.admin.demoName3'), roleName: t('workbench.admin.demoRolePM'), lastLogin: t('workbench.admin.hoursAgo', { n: 1 }), status: 1 },
  { id: 4, username: 'zhaomin', name: t('workbench.admin.demoName4'), roleName: t('workbench.admin.demoRolePresales'), lastLogin: t('workbench.admin.hoursAgo', { n: 2 }), status: 1 },
  { id: 5, username: 'director', name: t('workbench.admin.demoName5'), roleName: t('workbench.admin.demoRoleDirector'), lastLogin: t('workbench.admin.hoursAgo', { n: 3 }), status: 1 },
])

const recentLogs = computed(() => [
  { id: 1, action: t('workbench.admin.logCreateUser'), username: 'admin', time: t('workbench.admin.minsAgo', { n: 10 }) },
  { id: 2, action: t('workbench.admin.logUpdateRolePerms'), username: 'admin', time: t('workbench.admin.minsAgo', { n: 30 }) },
  { id: 3, action: t('workbench.admin.logExportData'), username: 'director', time: t('workbench.admin.hoursAgo', { n: 1 }) },
  { id: 4, action: t('workbench.admin.logLogin'), username: 'zhangwei', time: t('workbench.admin.hoursAgo', { n: 2 }) },
])

onMounted(() => {
  // 本视图仅渲染静态概览数据，无需拉取业务实体。
  loading.value = false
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
