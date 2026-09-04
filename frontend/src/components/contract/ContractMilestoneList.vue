<template>
  <div class="milestone-list">
    <div v-for="(ms, idx) in milestones" :key="ms.id" class="milestone-item">
      <div class="ms-indicator" :class="`ms-${ms.status}`"></div>
      <div class="ms-content">
        <div class="ms-name">{{ ms.name }}</div>
        <div class="ms-meta">
          <span class="ms-amount">¥{{ (ms.amount / 10000).toFixed(0) }}万</span>
          <span class="ms-date">{{ ms.date }}</span>
          <StatusBadge :status="ms.status" :labels="msLabels" />
        </div>
      </div>
      <div v-if="idx < milestones.length - 1" class="ms-connector" :class="`ms-conn-${ms.status}`"></div>
    </div>
  </div>
</template>

<script setup>
import StatusBadge from '@/components/common/StatusBadge.vue'

defineProps({
  milestones: { type: Array, default: () => [] }
})

const msLabels = {
  done: '已完成', pending: '待处理', upcoming: '即将到来'
}
</script>

<style scoped>
.milestone-list {
  position: relative;
  padding-left: 8px;
}
.milestone-item {
  position: relative;
  padding-left: 24px;
  padding-bottom: 20px;
}
.ms-indicator {
  position: absolute;
  left: 0;
  top: 4px;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  border: 2px solid var(--border);
  background: var(--surface);
}
.ms-done { background: var(--success); border-color: var(--success); }
.ms-pending { background: var(--warning); border-color: var(--warning); }
.ms-upcoming { background: var(--surface); border-color: var(--border); }
.ms-content {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.ms-name {
  font-weight: 600;
  font-size: 14px;
  color: var(--ink);
}
.ms-meta {
  display: flex;
  gap: 12px;
  align-items: center;
  font: var(--text-xs);
}
.ms-amount {
  font-weight: 600;
  color: var(--primary);
}
.ms-date {
  color: var(--text-tertiary);
}
.ms-connector {
  position: absolute;
  left: 4px;
  top: 20px;
  width: 2px;
  height: calc(100% - 4px);
  background: var(--border-light);
}
.ms-conn-done { background: var(--success); }
</style>
