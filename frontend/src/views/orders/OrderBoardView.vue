<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('order.boardTitle') }}</h1>
        <p class="page-subtitle">{{ $t('order.boardSubtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="$router.push('/orders')">{{ $t('order.backToList') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <div v-else class="board-grid">
      <div v-for="col in columns" :key="col.key" class="board-column">
        <div class="board-col-header" :style="{ borderTopColor: col.color }">
          <span class="col-title">{{ col.label }}</span>
          <div class="col-summary">
            <span class="col-count">{{ $t('order.boardCount', { n: col.orders.length }) }}</span>
            <span class="col-amount">¥{{ col.totalAmount.toLocaleString() }}</span>
          </div>
        </div>
        <div class="board-col-body">
          <div v-if="!col.orders.length" class="board-empty">{{ $t('order.noOrders') }}</div>
          <div
            v-for="order in col.orders"
            :key="order.id"
            class="board-card"
            @click="$router.push(`/orders/${order.id}`)"
          >
            <div class="card-top">
              <span class="card-order-no">{{ order.orderNumber }}</span>
              <span class="card-days-badge">{{ $t('order.dayCount', { n: calcDays(order) }) }}</span>
            </div>
            <div class="card-customer">{{ order.customerName || $t('order.unknownCustomer') }}</div>
            <div class="card-bottom">
              <span class="card-amount">¥{{ (order.finalAmount || order.totalAmount || 0).toLocaleString() }}</span>
              <span class="card-owner">{{ order.ownerName || '-' }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'

const { t } = useI18n()
const loading = ref(false)
const orders = ref([])

// 状态列定义：key 对应后端状态值，多个 key 可归入同一列
const columnDefs = [
  { key: 'pending_approval', labelKey: 'order.boardPendingApproval', statuses: ['draft', 'pending_approval'], color: 'var(--warning)' },
  { key: 'signed', labelKey: 'order.boardSigned', statuses: ['approved', 'signed'], color: 'var(--info)' },
  { key: 'producing', labelKey: 'order.boardProducing', statuses: ['producing', 'shipping'], color: 'var(--primary)' },
  { key: 'delivered', labelKey: 'order.delivered', statuses: ['delivered'], color: 'var(--success)' },
  { key: 'paid', labelKey: 'order.paid', statuses: ['paid'], color: 'var(--success)' },
  { key: 'closed', labelKey: 'order.closed', statuses: ['closed', 'cancelled', 'canceled'], color: 'var(--danger)' },
]

// 将订单按状态分组到各列
const columns = computed(() =>
  columnDefs.map(def => {
    const list = orders.value.filter(o => def.statuses.includes(o.status))
    const totalAmount = list.reduce((s, o) => s + (o.finalAmount || o.totalAmount || 0), 0)
    return { ...def, label: t(def.labelKey), orders: list, totalAmount }
  })
)

// 计算订单在当前状态停留的天数
function calcDays(order) {
  const from = order.updatedAt || order.createdAt
  if (!from) return 0
  const diff = Date.now() - new Date(from).getTime()
  return Math.max(0, Math.floor(diff / 86400000))
}

async function loadData() {
  loading.value = true
  try {
    const res = await api.get('/all/orders')
    orders.value = Array.isArray(res) ? res : (res?.data || [])
  } catch (e) {
    console.error(e)
  }
  loading.value = false
}

onMounted(loadData)
</script>

<style scoped>
.board-grid {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 16px;
  min-height: 60vh;
}

.board-column {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.board-col-header {
  padding: 12px 14px;
  background: var(--surface, #fff);
  border: 1px solid var(--border-color, #e5e7eb);
  border-top: 3px solid var(--border-color);
  border-radius: 8px 8px 0 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.col-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary, #1f2937);
}

.col-summary {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.col-count {
  font-size: 12px;
  color: var(--text-tertiary, #9ca3af);
}

.col-amount {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary, #1f2937);
}

.board-col-body {
  flex: 1;
  padding: 8px;
  background: var(--bg-secondary, #f9fafb);
  border: 1px solid var(--border-color, #e5e7eb);
  border-top: none;
  border-radius: 0 0 8px 8px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  overflow-y: auto;
  max-height: 70vh;
}

.board-empty {
  text-align: center;
  color: var(--text-tertiary, #9ca3af);
  font-size: 13px;
  padding: 24px 8px;
}

.board-card {
  background: #fff;
  border: 1px solid var(--border-color, #e5e7eb);
  border-radius: 8px;
  padding: 12px;
  cursor: pointer;
  transition: box-shadow 0.2s, border-color 0.2s;
}

.board-card:hover {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
  border-color: var(--primary, #0e7c66);
}

.card-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 6px;
}

.card-order-no {
  font-family: var(--font-mono, monospace);
  font-size: 12px;
  color: var(--primary, #0e7c66);
  font-weight: 500;
}

.card-days-badge {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 10px;
  background: var(--bg-secondary, #f3f4f6);
  color: var(--text-tertiary, #6b7280);
  white-space: nowrap;
}

.card-customer {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-primary, #1f2937);
  margin-bottom: 8px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-bottom {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-amount {
  font-size: 14px;
  font-weight: 700;
  color: var(--text-primary, #1f2937);
}

.card-owner {
  font-size: 12px;
  color: var(--text-tertiary, #9ca3af);
}
</style>
