<template>
  <div class="stat-card">
    <div class="stat-label">{{ label }}</div>
    <div class="stat-value">{{ formattedValue }}</div>
    <div v-if="trend !== undefined" class="stat-trend" :class="trend >= 0 ? 'trend-up' : 'trend-down'">
      {{ trend >= 0 ? '↑' : '↓' }} {{ Math.abs(trend) }}%
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  label: { type: String, required: true },
  value: { type: [Number, String], required: true },
  format: { type: String, default: 'number' }, // number | currency | percent
  trend: { type: Number, default: undefined }
})

const formattedValue = computed(() => {
  const v = props.value
  if (props.format === 'currency') {
    if (typeof v === 'number' && v >= 10000) {
      return '¥' + (v / 10000).toFixed(v % 10000 === 0 ? 0 : 1) + '万'
    }
    return '¥' + Number(v).toLocaleString()
  }
  if (props.format === 'percent') return v + '%'
  return typeof v === 'number' ? v.toLocaleString() : v
})
</script>

<style scoped>
.stat-card {
  background: var(--surface);
  border: 1px solid var(--border-light);
  border-radius: var(--radius);
  padding: 16px 20px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.stat-label {
  font: var(--text-xs);
  color: var(--text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.05em;
}
.stat-value {
  font: var(--text-2xl);
  font-weight: 700;
  color: var(--ink);
}
.stat-trend {
  font: var(--text-xs);
  font-weight: 600;
}
.trend-up { color: var(--danger, #dc2626); }
.trend-down { color: var(--success, #16a34a); }
</style>
