<template>
  <div>
    <div class="section-head">
      <h3 class="section-title">{{ tr('presales.gantt.title') }}</h3>
      <span class="text-dim" style="font-size:12px;">{{ tr('presales.gantt.dragHint') }}</span>
    </div>

    <div v-if="tasks.length === 0" class="empty-cell" style="padding:32px;">{{ tr('presales.gantt.empty') }}</div>

    <div v-else class="gantt-wrap">
      <div class="gantt-grid" :style="{ width: totalDays * dayWidth + 220 + 'px' }">
        <!-- 日期头 -->
        <div class="gantt-head">
          <div class="gantt-label-col">{{ tr('presales.gantt.task') }}</div>
          <div class="gantt-timeline">
            <div v-for="d in days" :key="d.key" class="gantt-day-head" :class="{ weekend: d.weekend, today: d.today }" :style="{ width: dayWidth + 'px' }">
              {{ d.label }}
            </div>
          </div>
        </div>
        <!-- 任务行 -->
        <div v-for="t in tasks" :key="t.id" class="gantt-row">
          <div class="gantt-label-col" :title="t.title">
            <span class="gantt-title">{{ t.title }}</span>
            <span class="text-dim" style="font-size:11px;">{{ t.assigneeName || tr('presales.gantt.unassigned') }}</span>
          </div>
          <div class="gantt-timeline">
            <div v-for="d in days" :key="d.key" class="gantt-day-cell" :class="{ weekend: d.weekend, today: d.today }" :style="{ width: dayWidth + 'px' }"></div>
            <div
              class="gantt-bar"
              :class="'bar-' + (t.status || 'pending')"
              :style="barStyle(t)"
              :title="`${t.startDate} ~ ${t.dueDate}`"
              @mousedown="startDrag($event, t)"
            >
              {{ tr('presales.gantt.duration', { count: durationDays(t) }) }}
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const props = defineProps({ opportunityId: { type: String, default: '' } })

const { t: tr } = useI18n()
const dataStore = useDataStore()
const toast = useToast()

const dayWidth = 28
const tasks = ref([])

function parseDate(s) {
  if (!s) return null
  const d = new Date(s.slice(0, 10) + 'T00:00:00')
  return isNaN(d.getTime()) ? null : d
}
function fmtDate(d) {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${dd}`
}

async function load() {
  const opps = props.opportunityId
    ? dataStore.opportunities.filter(o => o.id === props.opportunityId)
    : dataStore.opportunities.slice(0, 30)
  const all = []
  for (const o of opps) {
    try {
      const list = await dataStore.fetchPresalesTasks(o.id) || []
      for (const t of list) {
        if (parseDate(t.startDate) && parseDate(t.dueDate)) all.push(t)
      }
    } catch (e) { /* ignore */ }
  }
  tasks.value = all
}

const range = computed(() => {
  let min = null, max = null
  for (const t of tasks.value) {
    const s = parseDate(t.startDate), e = parseDate(t.dueDate)
    if (s && (!min || s < min)) min = s
    if (e && (!max || e > max)) max = e
  }
  if (!min || !max) return null
  min = new Date(min); min.setDate(min.getDate() - 2)
  max = new Date(max); max.setDate(max.getDate() + 2)
  const today = parseDate(fmtDate(new Date()))
  if (today < min) min = new Date(today.getTime() - 2 * 86400000)
  if (today > max) max = new Date(today.getTime() + 2 * 86400000)
  return { min, max }
})

const days = computed(() => {
  if (!range.value) return []
  const out = []
  const todayStr = fmtDate(new Date())
  const d = new Date(range.value.min)
  while (d <= range.value.max) {
    const key = fmtDate(d)
    out.push({
      key,
      label: `${d.getMonth() + 1}/${d.getDate()}`,
      weekend: d.getDay() === 0 || d.getDay() === 6,
      today: key === todayStr,
    })
    d.setDate(d.getDate() + 1)
  }
  return out
})

const totalDays = computed(() => days.value.length)

function durationDays(t) {
  const s = parseDate(t.startDate), e = parseDate(t.dueDate)
  if (!s || !e) return 0
  return Math.max(1, Math.round((e - s) / 86400000) + 1)
}

function barStyle(t) {
  if (!range.value) return {}
  const s = parseDate(t.startDate)
  const offset = Math.round((s - range.value.min) / 86400000)
  return {
    left: offset * dayWidth + 'px',
    width: durationDays(t) * dayWidth - 4 + 'px',
  }
}

// ── 拖拽平移 ──
let drag = null

function startDrag(e, t) {
  e.preventDefault()
  drag = { task: t, startX: e.clientX, origStart: parseDate(t.startDate), origDue: parseDate(t.dueDate), moved: false }
  document.addEventListener('mousemove', onDrag)
  document.addEventListener('mouseup', endDrag)
}

function onDrag(e) {
  if (!drag) return
  const delta = Math.round((e.clientX - drag.startX) / dayWidth)
  if (delta === 0) return
  drag.moved = true
  const s = new Date(drag.origStart), d = new Date(drag.origDue)
  s.setDate(s.getDate() + delta)
  d.setDate(d.getDate() + delta)
  drag.task.startDate = fmtDate(s)
  drag.task.dueDate = fmtDate(d)
}

async function endDrag() {
  document.removeEventListener('mousemove', onDrag)
  document.removeEventListener('mouseup', endDrag)
  if (!drag) return
  const { task, moved } = drag
  drag = null
  if (!moved) return
  try {
    await dataStore.updatePresalesTask(task.opportunityId, task.id, { startDate: task.startDate, dueDate: task.dueDate })
    toast.success(tr('presales.gantt.updated', { title: task.title, start: task.startDate, end: task.dueDate }))
  } catch (e) {
    toast.error(tr('presales.gantt.saveFailed'))
    await load()
  }
}

watch(() => props.opportunityId, () => load())
onMounted(() => load())
</script>

<style scoped>
.gantt-wrap {
  overflow-x: auto;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--card-bg, #fff);
}
.gantt-head, .gantt-row {
  display: flex;
  align-items: stretch;
  border-bottom: 1px solid var(--border);
}
.gantt-row:last-child { border-bottom: none; }
.gantt-label-col {
  width: 220px;
  flex-shrink: 0;
  padding: 8px 12px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  border-right: 1px solid var(--border);
  background: var(--card-bg, #fff);
}
.gantt-title {
  font-size: 13px;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 200px;
}
.gantt-timeline {
  position: relative;
  display: flex;
}
.gantt-day-head {
  font-size: 10px;
  color: var(--text-tertiary);
  text-align: center;
  padding: 6px 0;
  border-right: 1px solid color-mix(in srgb, var(--border) 50%, transparent);
  flex-shrink: 0;
}
.gantt-day-cell {
  border-right: 1px solid color-mix(in srgb, var(--border) 40%, transparent);
  flex-shrink: 0;
}
.gantt-day-head.weekend, .gantt-day-cell.weekend {
  background: color-mix(in srgb, var(--text-tertiary) 6%, transparent);
}
.gantt-day-head.today, .gantt-day-cell.today {
  background: color-mix(in srgb, var(--primary) 10%, transparent);
}
.gantt-bar {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  height: 22px;
  border-radius: 6px;
  font-size: 11px;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: grab;
  user-select: none;
  background: var(--primary, #3b82f6);
  z-index: 2;
}
.gantt-bar:active { cursor: grabbing; }
.bar-completed { background: var(--success, #10b981); }
.bar-in_progress { background: var(--primary, #3b82f6); }
.bar-pending { background: var(--text-tertiary, #94a3b8); }
.bar-cancelled { background: var(--danger, #ef4444); opacity: .7; }
</style>
