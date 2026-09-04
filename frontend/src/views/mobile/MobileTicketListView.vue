<template>
  <div class="m-page">
    <header class="m-head">
      <router-link to="/m" class="m-back">‹</router-link>
      <span class="m-title">我的工单</span>
      <span class="m-head-spacer"></span>
    </header>

    <!-- 顶部筛选 -->
    <div class="m-filters">
      <button v-for="f in filters" :key="f.value"
        :class="['m-filter-btn', { active: activeFilter === f.value }]"
        @click="activeFilter = f.value">
        {{ f.label }}
      </button>
    </div>

    <div class="m-body">
      <div v-if="loading" class="m-loading">加载中...</div>
      <div v-else-if="filteredTickets.length === 0" class="m-empty">暂无工单</div>

      <div v-for="ticket in filteredTickets" :key="ticket.id"
        class="m-card" @click="toggleExpand(ticket.id)">
        <div class="m-card-header">
          <span class="m-card-title">{{ ticket.title }}</span>
          <span :class="['m-priority', 'p' + (ticket.priority || 3)]">
            P{{ ticket.priority || 3 }}
          </span>
        </div>
        <div class="m-card-meta">
          <span :class="['m-status', ticket.status]">{{ statusLabel(ticket.status) }}</span>
          <span class="m-card-customer">{{ ticket.customerName || '-' }}</span>
          <span class="m-card-time">{{ formatDate(ticket.createdAt) }}</span>
        </div>
        <!-- 展开详情 -->
        <div v-if="expandedId === ticket.id" class="m-card-detail">
          <p>{{ ticket.description || '暂无描述' }}</p>
        </div>
      </div>
    </div>

    <div class="m-foot">
      <router-link to="/m" class="m-back-btn">返回首页</router-link>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '@/stores/app'

const tickets = ref([])
const loading = ref(true)
const activeFilter = ref('all')
const expandedId = ref(null)

const filters = [
  { label: '全部', value: 'all' },
  { label: '待处理', value: 'pending' },
  { label: '处理中', value: 'processing' },
  { label: '已完成', value: 'done' }
]

const filteredTickets = computed(() => {
  if (activeFilter.value === 'all') return tickets.value
  return tickets.value.filter(t => t.status === activeFilter.value)
})

function statusLabel(s) {
  const map = { pending: '待处理', processing: '处理中', done: '已完成', closed: '已关闭' }
  return map[s] || s
}

function toggleExpand(id) {
  expandedId.value = expandedId.value === id ? null : id
}

function formatDate(d) {
  if (!d) return ''
  return new Date(d).toLocaleDateString('zh-CN')
}

onMounted(async () => {
  try {
    const res = await api.get('/all/support-tickets')
    tickets.value = res.data?.data || res.data || []
  } catch { tickets.value = [] }
  finally { loading.value = false }
})
</script>

<style scoped>
.m-page { min-height: 100vh; background: #f5f6f8; }
.m-head {
  display: flex; align-items: center; justify-content: space-between;
  padding: 16px 20px; background: linear-gradient(135deg, #1a73e8, #4a9af5); color: #fff;
}
.m-back { font-size: 28px; color: #fff; text-decoration: none; line-height: 1; }
.m-title { font-size: 17px; font-weight: 600; }
.m-head-spacer { width: 28px; }
.m-filters {
  display: flex; gap: 8px; padding: 12px 16px; overflow-x: auto;
}
.m-filter-btn {
  padding: 6px 14px; border-radius: 16px; border: 1px solid #ddd;
  background: #fff; font-size: 13px; white-space: nowrap; cursor: pointer;
}
.m-filter-btn.active { background: #1a73e8; color: #fff; border-color: #1a73e8; }
.m-body { padding: 0 16px 16px; display: flex; flex-direction: column; gap: 10px; }
.m-loading, .m-empty { text-align: center; color: #999; padding: 40px 0; font-size: 14px; }
.m-card {
  background: #fff; border-radius: 12px; padding: 14px 16px;
  box-shadow: 0 1px 4px rgba(0,0,0,.06);
}
.m-card-header { display: flex; justify-content: space-between; align-items: center; }
.m-card-title { font-size: 15px; font-weight: 600; flex: 1; margin-right: 8px; }
.m-priority {
  font-size: 11px; font-weight: 700; padding: 2px 8px; border-radius: 4px; color: #fff;
}
.m-priority.p0 { background: #e5484d; }
.m-priority.p1 { background: #f76b15; }
.m-priority.p2 { background: #f5a623; }
.m-priority.p3 { background: #aaa; }
.m-card-meta { display: flex; gap: 10px; align-items: center; margin-top: 8px; font-size: 12px; color: #888; }
.m-status { font-size: 11px; padding: 2px 8px; border-radius: 4px; }
.m-status.pending { background: #fff3e0; color: #e65100; }
.m-status.processing { background: #e3f2fd; color: #1565c0; }
.m-status.done { background: #e8f5e9; color: #2e7d32; }
.m-status.closed { background: #f5f5f5; color: #666; }
.m-card-detail { margin-top: 10px; padding-top: 10px; border-top: 1px solid #f0f0f0; font-size: 13px; color: #555; line-height: 1.5; }
.m-foot { text-align: center; padding: 20px 0 40px; }
.m-back-btn {
  display: inline-block; padding: 10px 32px; border-radius: 8px;
  background: #fff; color: #1a73e8; text-decoration: none; font-size: 14px;
  box-shadow: 0 1px 4px rgba(0,0,0,.08);
}
</style>
