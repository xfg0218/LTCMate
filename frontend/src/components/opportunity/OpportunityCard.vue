<template>
  <div
    class="opp-card"
    :class="{ 'is-terminal': opp.stage === 'closed_won' || opp.stage === 'closed_lost' }"
    :draggable="!isTerminal"
    @dragstart="onDragStart"
    @dragend="onDragEnd"
    @click="$emit('click', opp)"
  >
    <div class="opp-card-header">
      <span class="opp-stage" :style="{ color: stageColor || '#6b7280' }">{{ stageLabel || opp.stage }}</span>
      <span class="opp-prob">{{ opp.probability }}%</span>
    </div>
    <h4 class="opp-name">{{ opp.name }}</h4>
    <div class="opp-customer">{{ opp.customerName }}</div>
    <div class="opp-footer">
      <span class="opp-amount">¥{{ amountText }}</span>
      <span class="opp-owner">{{ opp.owner }}</span>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useOpportunityStages } from '@/composables/useOpportunityStages'

const props = defineProps({
  opp: { type: Object, required: true },
  stageColor: { type: String, default: '' },
  stageLabel: { type: String, default: '' }
})

const emit = defineEmits(['drag', 'click'])

const { isTerminalStage } = useOpportunityStages()

const isTerminal = computed(() => isTerminalStage(props.opp.stage))

const amountText = computed(() => {
  const v = props.opp.amount
  return v >= 10000 ? (v / 10000).toFixed(1) + '万' : v.toLocaleString()
})

function onDragStart(e) {
  if (isTerminal.value) {
    e.preventDefault()
    return
  }
  e.dataTransfer.setData('text/plain', props.opp.id)
  e.dataTransfer.effectAllowed = 'move'
  e.target.classList.add('dragging')
  emit('drag', { opp: props.opp, action: 'start' })
}

function onDragEnd(e) {
  e.target.classList.remove('dragging')
  emit('drag', { opp: props.opp, action: 'end' })
}
</script>

<style scoped>
.opp-card {
  background: var(--surface);
  border: 1px solid var(--border-light);
  border-radius: var(--radius-sm);
  padding: 14px 16px;
  cursor: grab;
  transition: box-shadow 0.15s, border-color 0.15s, transform 0.15s, opacity 0.15s;
  margin-bottom: 8px;
  user-select: none;
}
.opp-card:hover {
  border-color: var(--primary);
  box-shadow: var(--shadow-sm);
}
.opp-card.dragging {
  opacity: 0.4;
  box-shadow: var(--shadow-lg);
  transform: scale(0.97);
}
.opp-card.is-terminal {
  cursor: default;
  opacity: 0.85;
  border-style: dashed;
}
.opp-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 6px;
}
.opp-stage {
  font: var(--text-xs);
  font-weight: 600;
}
.opp-prob {
  font: var(--text-xs);
  color: var(--text-tertiary);
  background: var(--bg-muted);
  padding: 1px 8px;
  border-radius: 100px;
}
.opp-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--ink);
  margin: 0 0 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.opp-customer {
  font: var(--text-xs);
  color: var(--text-tertiary);
  margin-bottom: 8px;
}
.opp-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.opp-amount {
  font: var(--text-sm);
  font-weight: 700;
  color: var(--primary);
}
.opp-owner {
  font: var(--text-xs);
  color: var(--text-tertiary);
}
</style>
