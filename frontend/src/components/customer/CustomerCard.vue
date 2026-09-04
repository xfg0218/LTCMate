<template>
  <div class="customer-card">
    <div class="cc-avatar">{{ initial }}</div>
    <div class="cc-info">
      <div class="cc-name">{{ customer.name }}</div>
      <div class="cc-meta">
        <StatusBadge :status="customer.level" :labels="levelLabels" />
        <span>{{ customer.industry }}</span>
        <span>{{ customer.region }}</span>
      </div>
    </div>
    <div class="cc-score">
      <div class="score-ring" :style="{ '--pct': customer.healthScore + '%' }">
        {{ customer.healthScore }}
      </div>
      <span class="score-label">健康度</span>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import StatusBadge from '@/components/common/StatusBadge.vue'

const props = defineProps({
  customer: { type: Object, required: true }
})

const initial = computed(() => (props.customer.name || '?')[0])

const levelLabels = {
  S: 'S级', A: 'A级', B: 'B级', C: 'C级'
}
</script>

<style scoped>
.customer-card {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 16px;
  background: var(--surface);
  border: 1px solid var(--border-light);
  border-radius: var(--radius);
  transition: border-color 0.15s;
}
.customer-card:hover {
  border-color: var(--primary);
}
.cc-avatar {
  width: 44px;
  height: 44px;
  border-radius: var(--radius-sm);
  background: var(--primary);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
  font-size: 18px;
  flex-shrink: 0;
}
.cc-info {
  flex: 1;
  min-width: 0;
}
.cc-name {
  font-weight: 600;
  color: var(--ink);
  font-size: 15px;
}
.cc-meta {
  display: flex;
  gap: 12px;
  align-items: center;
  margin-top: 4px;
  font: var(--text-xs);
  color: var(--text-tertiary);
}
.cc-score {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
}
.score-ring {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: conic-gradient(var(--primary) var(--pct), var(--border-light) var(--pct));
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 700;
  color: var(--ink);
  position: relative;
}
.score-ring::before {
  content: '';
  position: absolute;
  inset: 4px;
  border-radius: 50%;
  background: var(--surface);
}
.score-ring > * { position: relative; z-index: 1; }
.score-label {
  font: var(--text-2xs);
  color: var(--text-tertiary);
}
</style>
