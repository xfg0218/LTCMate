<template>
  <div class="page-view">
    <PageHeader :title="$t('pl.kanban.title')" :subtitle="$t('pl.kanban.subtitle')" />

    <LoadingSpinner v-if="loading" :text="$t('common.loading')" />

    <div v-else class="kanban">
      <div v-for="col in columns" :key="col.key" class="kanban-col">
        <div class="kanban-col-head" :class="col.key">
          <span class="col-title">{{ col.key === 'none' ? $t('pl.kanban.noGate') : $t(`pl.gates.${col.key}`) }}</span>
          <span class="col-count">{{ col.items.length }} {{ $t('pl.kanban.projects') }}</span>
        </div>
        <div class="kanban-col-body">
          <div v-for="p in col.items" :key="p.id" class="kanban-card">
            <div class="kc-top">
              <router-link :to="`/projects/${p.id}`" class="kc-name">{{ p.name }}</router-link>
              <span class="badge" :class="healthBadge(p.healthStatus)">{{ $t(`pl.health.${p.healthStatus || 'green'}`) }}</span>
            </div>
            <div class="kc-meta">
              <span>{{ $t('pl.kanban.pm') }}: {{ p.projectManager || '-' }}</span>
            </div>
            <div class="progress-bar"><div class="progress-fill" :style="{ width: (p.progressPct || 0) + '%' }"></div></div>
            <div class="kc-actions">
              <router-link :to="`/projects/${p.id}/cockpit`" class="btn-ghost btn-sm">{{ $t('pl.kanban.openCockpit') }}</router-link>
            </div>
          </div>
          <div v-if="!col.items.length" class="kanban-empty">—</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '@/stores/app'
import PageHeader from '@/components/common/PageHeader.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const loading = ref(true)
const projects = ref([])

const gateKeys = ['G0', 'G1', 'G2', 'G3', 'G4', 'none']
const columns = computed(() => gateKeys.map(key => ({
  key,
  items: projects.value.filter(p => (p.currentGate || 'none') === key),
})))

const healthBadge = s => ({ green: 'badge-success', yellow: 'badge-warning', red: 'badge-danger' })[s] || 'badge-default'

// 服务端分页加载（pageSize 上限 100），避免一次性 fetchAll；最多 50 页（5000 项目）兜底。
async function loadProjects() {
  const all = []
  let page = 1
  const pageSize = 100
  for (;;) {
    const res = await api.get('/projects', { params: { page, pageSize } })
    const result = res.data?.data
    const items = Array.isArray(result) ? result : (result?.data || [])
    all.push(...items)
    const totalPages = Array.isArray(result) ? 1 : (result?.totalPages || 1)
    if (page >= totalPages || page >= 50) break
    page++
  }
  return all
}

async function loadData() {
  try {
    projects.value = await loadProjects()
  } catch (e) {
    alert(e.response?.data?.message || 'load error')
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

<style scoped>
.kanban { display: flex; gap: 12px; overflow-x: auto; padding-bottom: 8px; }
.kanban-col { flex: 1; min-width: 230px; background: var(--bg-subtle, #f9fafb); border-radius: 10px; display: flex; flex-direction: column; }
.kanban-col-head { padding: 10px 12px; border-radius: 10px 10px 0 0; display: flex; justify-content: space-between; align-items: center; font-weight: 600; font-size: 13px; border-bottom: 2px solid var(--border, #e5e7eb); }
.kanban-col-head.G0 { border-color: #6b7280; }
.kanban-col-head.G1 { border-color: #3b82f6; }
.kanban-col-head.G2 { border-color: #8b5cf6; }
.kanban-col-head.G3 { border-color: #10b981; }
.kanban-col-head.G4 { border-color: #6366f1; }
.col-count { font-size: 12px; color: var(--text-tertiary, #9ca3af); font-weight: 500; }
.kanban-col-body { padding: 10px; display: flex; flex-direction: column; gap: 10px; min-height: 80px; }
.kanban-card { background: var(--card-bg, #fff); border: 1px solid var(--border, #e5e7eb); border-radius: 8px; padding: 10px; }
.kc-top { display: flex; justify-content: space-between; gap: 8px; align-items: flex-start; }
.kc-name { font-size: 13px; font-weight: 600; color: var(--text-primary, #111827); }
.kc-meta { font-size: 12px; color: var(--text-tertiary, #9ca3af); margin: 6px 0; }
.kc-actions { margin-top: 8px; text-align: right; }
.kanban-empty { text-align: center; color: var(--text-tertiary, #d1d5db); font-size: 18px; padding: 16px 0; }
</style>
