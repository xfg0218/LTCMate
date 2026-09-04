<template>
  <span class="status-badge" :class="typeClass">{{ label }}</span>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  status: { type: String, required: true },
  labels: { type: Object, default: () => ({}) },
  type: { type: String, default: '' }
})

const label = computed(() => props.labels[props.status] || props.status)

const typeClass = computed(() => {
  if (props.type) return `badge-${props.type}`
  // Auto-detect
  const s = props.status
  if (s === 'done' || s === 'completed' || s === 'signed' || s === 'active' || s === 'closed_won') return 'badge-success'
  if (s === 'pending' || s === 'upcoming' || s === 'draft') return 'badge-warning'
  if (s === 'overdue' || s === 'closed_lost' || s === 'disabled') return 'badge-danger'
  if (s === 'discovery' || s === 'qualification') return 'badge-info'
  return 'badge-neutral'
})
</script>

<style scoped>
.status-badge {
  display: inline-flex;
  align-items: center;
  font: var(--text-xs);
  font-weight: 600;
  padding: 2px 10px;
  border-radius: 100px;
}
</style>
