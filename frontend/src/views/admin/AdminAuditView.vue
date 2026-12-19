<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('admin.auditLog') }}</h1>
        <p class="page-subtitle">{{ $t('admin.auditSubtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="fetchLogs">{{ $t('common.refresh') }}</button>
        <button class="btn btn-outline" @click="exportCSV">{{ $t('admin.auditExportCSV') }}</button>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="audit-filter-bar">
      <div class="search-box audit-search">
        <span class="search-icon">🔍</span>
        <input
          class="form-input search-input"
          v-model="filterPath"
          :placeholder="$t('admin.auditSearch')"
          @input="debouncedFetch"
        />
        <button v-if="filterPath" class="search-clear" @click="filterPath = ''; fetchLogs()">✕</button>
      </div>
      <select class="form-select" v-model="filterAction" @change="fetchLogs">
        <option value="">{{ $t('admin.auditAllActions') }}</option>
        <option value="create">{{ $t('admin.auditView.actions.create') }}</option>
        <option value="update">{{ $t('admin.auditView.actions.update') }}</option>
        <option value="delete">{{ $t('admin.auditView.actions.delete') }}</option>
        <option value="login">{{ $t('admin.auditView.actions.login') }}</option>
      </select>
      <select class="form-select" v-model="filterMethod" @change="fetchLogs">
        <option value="">{{ $t('admin.auditAllMethods') }}</option>
        <option value="GET">GET</option>
        <option value="POST">POST</option>
        <option value="PUT">PUT</option>
        <option value="DELETE">DELETE</option>
      </select>
      <select class="form-select" v-model="filterStatus" @change="fetchLogs">
        <option value="">{{ $t('admin.auditAllStatus') }}</option>
        <option value="success">{{ $t('admin.auditSuccess') }}</option>
        <option value="error">{{ $t('admin.auditError') }}</option>
      </select>
      <input type="date" class="form-input date-input" v-model="filterStart" @change="fetchLogs" :placeholder="$t('admin.auditTimeRange')" />
      <input type="date" class="form-input date-input" v-model="filterEnd" @change="fetchLogs" />
      <button v-if="hasActiveFilters" class="btn btn-ghost btn-sm" @click="clearFilters">
        {{ $t('admin.auditClearFilters') }}
      </button>
    </div>

    <LoadingSpinner v-if="loading" />
    <ErrorDisplay v-else-if="error" :message="error" @retry="fetchLogs" />
    <template v-else>
      <div class="audit-table-wrap">
        <table class="audit-table">
          <thead>
            <tr>
              <th style="width:50px">#</th>
              <th style="width:100px">{{ $t('admin.auditView.operator') }}</th>
              <th style="width:80px">{{ $t('admin.auditAction') }}</th>
              <th style="width:70px">{{ $t('admin.auditMethod') }}</th>
              <th>{{ $t('admin.auditView.path') }}</th>
              <th style="width:100px">{{ $t('admin.auditView.resource') }}</th>
              <th style="width:100px">{{ $t('admin.auditView.resourceId') }}</th>
              <th style="width:60px">{{ $t('admin.auditStatus') }}</th>
              <th style="width:120px">IP</th>
              <th style="width:160px">{{ $t('admin.auditView.time') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="logs.length === 0">
              <td colspan="10" style="text-align:center;padding:32px;color:var(--text-tertiary)">
                {{ $t('admin.auditNoLogs') }}
              </td>
            </tr>
            <tr v-for="(log, idx) in logs" :key="log.id">
              <td class="text-muted">{{ (page - 1) * pageSize + idx + 1 }}</td>
              <td>{{ log.username || log.userId }}</td>
              <td>
                <span class="action-badge" :class="`action-${log.action}`">{{ actionLabel(log.action) }}</span>
              </td>
              <td>
                <span class="method-badge" :class="`method-${log.method.toLowerCase()}`">{{ log.method }}</span>
              </td>
              <td class="text-mono text-ellipsis" :title="log.path">{{ log.path }}</td>
              <td>{{ log.resource }}</td>
              <td class="text-muted text-mono">{{ log.resourceId || '-' }}</td>
              <td>
                <span class="status-badge" :class="log.status < 400 ? 'status-ok' : 'status-err'">
                  {{ log.status }}
                </span>
              </td>
              <td class="text-mono text-muted">{{ log.ip || '-' }}</td>
              <td class="text-muted">{{ formatTime(log.createdAt) }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="audit-footer">
        <span class="text-muted">{{ $t('admin.auditRecords', { total }) }}</span>
        <div class="pagination">
          <button class="btn btn-sm btn-outline" :disabled="page <= 1" @click="changePage(page - 1)">{{ $t('admin.auditView.previous') }}</button>
          <span class="page-info">{{ $t('admin.auditView.pageInfo', { page, total: totalPages }) }}</span>
          <button class="btn btn-sm btn-outline" :disabled="page >= totalPages" @click="changePage(page + 1)">{{ $t('admin.auditView.next') }}</button>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { useAppStore } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import ErrorDisplay from '@/components/common/ErrorDisplay.vue'

const { t, te, locale } = useI18n()
const dataStore = useDataStore()
const appStore = useAppStore()
const toast = useToast()

const loading = ref(true)
const errorKey = ref('')
const serverError = ref('')
const error = computed(() => serverError.value || (errorKey.value ? t(errorKey.value) : ''))
const logs = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 50

// Filters
const filterPath = ref('')
const filterAction = ref('')
const filterMethod = ref('')
const filterStatus = ref('')
const filterStart = ref('')
const filterEnd = ref('')

let debounceTimer = null

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

const hasActiveFilters = computed(() => {
  return filterPath.value || filterAction.value || filterMethod.value ||
         filterStatus.value || filterStart.value || filterEnd.value
})

function debouncedFetch() {
  clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    page.value = 1
    fetchLogs()
  }, 400)
}

async function fetchLogs() {
  loading.value = true
  errorKey.value = ''
  serverError.value = ''
  try {
    const params = {
      limit: pageSize,
      offset: (page.value - 1) * pageSize
    }
    if (filterPath.value) params.path = filterPath.value
    if (filterAction.value) params.action = filterAction.value
    if (filterMethod.value) params.method = filterMethod.value
    if (filterStatus.value) params.status = filterStatus.value
    if (filterStart.value) params.startTime = filterStart.value + 'T00:00:00'
    if (filterEnd.value) params.endTime = filterEnd.value + 'T23:59:59'

    const data = await dataStore.fetchAuditLogs(params)
    logs.value = data.list || []
    total.value = data.total || 0
  } catch (e) {
    serverError.value = e.response?.data?.message || ''
    errorKey.value = 'admin.auditView.loadFailed'
  } finally {
    loading.value = false
  }
}

function clearFilters() {
  filterPath.value = ''
  filterAction.value = ''
  filterMethod.value = ''
  filterStatus.value = ''
  filterStart.value = ''
  filterEnd.value = ''
  page.value = 1
  fetchLogs()
}

function changePage(p) {
  page.value = p
  fetchLogs()
}

function actionLabel(action) {
  const key = `admin.auditView.actions.${action}`
  return te(key) ? t(key) : action
}

function formatTime(value) {
  if (!value) return '-'
  const d = new Date(value)
  return d.toLocaleString(locale.value, {
    month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit', second: '2-digit'
  })
}

// 导出走后端端点：CSV 携带水印 ID，且每次导出记录 export 审计（设计文档 §六 增量3）
async function exportCSV() {
  if (total.value === 0) {
    toast.error(t('admin.auditView.noExportData'))
    return
  }
  const params = new URLSearchParams()
  if (filterPath.value) params.set('path', filterPath.value)
  if (filterAction.value) params.set('action', filterAction.value)
  if (filterMethod.value) params.set('method', filterMethod.value)
  if (filterStatus.value) params.set('status', filterStatus.value)
  if (filterStart.value) params.set('startTime', filterStart.value + 'T00:00:00')
  if (filterEnd.value) params.set('endTime', filterEnd.value + 'T23:59:59')
  try {
    const resp = await fetch(`/api/admin/audit-logs/export?${params.toString()}`, {
      headers: { Authorization: `Bearer ${appStore.token}` }
    })
    if (!resp.ok) {
      toast.error(t('admin.auditView.exportFailed'))
      return
    }
    const blob = await resp.blob()
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = `audit-logs-${new Date().toISOString().slice(0, 10)}.csv`
    link.click()
    URL.revokeObjectURL(link.href)
    toast.success(t('admin.auditView.exportSuccess'))
  } catch (e) {
    toast.error(t('admin.auditView.exportFailed'))
  }
}

onMounted(fetchLogs)
</script>

<style scoped>
.audit-filter-bar {
  display: flex;
  gap: 10px;
  margin-bottom: 16px;
  flex-wrap: wrap;
  align-items: center;
}
.audit-search {
  position: relative;
  flex: 1;
  min-width: 220px;
}
.audit-search .search-icon {
  position: absolute;
  left: 10px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 13px;
  opacity: 0.5;
  pointer-events: none;
}
.audit-search .search-input {
  padding-left: 32px;
  padding-right: 28px;
  width: 100%;
}
.audit-search .search-clear {
  position: absolute;
  right: 6px;
  top: 50%;
  transform: translateY(-50%);
  border: none;
  background: var(--bg-muted);
  color: var(--text-tertiary);
  cursor: pointer;
  border-radius: 50%;
  width: 18px;
  height: 18px;
  font-size: 10px;
  display: grid;
  place-items: center;
}
.audit-filter-bar .form-select,
.audit-filter-bar .date-input {
  width: auto;
  min-width: 120px;
}
.date-input {
  padding: 6px 10px;
  font-size: 13px;
}

.audit-table-wrap {
  background: var(--surface);
  border: 1px solid var(--border-light);
  border-radius: var(--radius-md);
  overflow: auto;
  max-height: calc(100vh - 280px);
}
.audit-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}
.audit-table thead {
  position: sticky;
  top: 0;
  z-index: 1;
  background: var(--bg-muted);
}
.audit-table th {
  padding: 10px 12px;
  text-align: left;
  font-weight: 600;
  color: var(--text-secondary);
  white-space: nowrap;
  border-bottom: 1px solid var(--border-light);
}
.audit-table td {
  padding: 8px 12px;
  border-bottom: 1px solid var(--border-light);
  vertical-align: middle;
}
.audit-table tbody tr:hover {
  background: var(--bg-muted);
}
.text-muted { color: var(--text-tertiary); }
.text-mono { font-family: 'SF Mono', 'Fira Code', monospace; font-size: 12px; }
.text-ellipsis {
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.action-badge {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 600;
}
.action-create { background: rgba(16,185,129,.15); color: #10b981; }
.action-update { background: rgba(59,130,246,.15); color: #3b82f6; }
.action-delete { background: rgba(239,68,68,.15); color: #ef4444; }
.action-login   { background: rgba(139,92,246,.15); color: #8b5cf6; }

.method-badge {
  display: inline-block;
  padding: 1px 6px;
  border-radius: 3px;
  font-size: 11px;
  font-weight: 600;
  font-family: monospace;
}
.method-get    { background: rgba(100,116,139,.15); color: #64748b; }
.method-post   { background: rgba(16,185,129,.15); color: #10b981; }
.method-put    { background: rgba(59,130,246,.15); color: #3b82f6; }
.method-delete { background: rgba(239,68,68,.15); color: #ef4444; }

.status-badge {
  display: inline-block;
  padding: 1px 6px;
  border-radius: 3px;
  font-size: 11px;
  font-weight: 600;
}
.status-ok  { background: rgba(16,185,129,.15); color: #10b981; }
.status-err { background: rgba(239,68,68,.15); color: #ef4444; }

.audit-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 0;
}
.pagination {
  display: flex;
  align-items: center;
  gap: 12px;
}
.page-info {
  font-size: 13px;
  color: var(--text-secondary);
}

@media (max-width: 768px) {
  .audit-filter-bar {
    flex-direction: column;
    align-items: stretch;
  }
  .audit-search {
    min-width: 100%;
  }
}
</style>
