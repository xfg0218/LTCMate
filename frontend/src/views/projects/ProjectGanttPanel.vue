<template>
  <div>
    <div class="section-head">
      <h3 class="section-title">{{ $t('project.gantt.title') }}</h3>
      <div style="display:flex;gap:8px;align-items:center;">
        <button class="btn-sm btn-primary" @click="recalcCritical" :disabled="criticalLoading">
          {{ criticalLoading ? $t('project.gantt.calculating') : $t('project.gantt.recalc') }}
        </button>
        <span class="text-dim" style="font-size:12px;">{{ $t('project.gantt.dragHint') }}</span>
      </div>
    </div>

    <div v-if="tasks.length === 0" class="empty-cell" style="padding:32px;">{{ $t('project.gantt.empty') }}</div>

    <div v-else class="gantt-wrap">
      <div class="gantt-grid" :style="{ width: totalDays * dayWidth + 220 + 'px' }">
        <div class="gantt-head">
          <div class="gantt-label-col">{{ $t('project.gantt.taskCol') }}</div>
          <div class="gantt-timeline">
            <div v-for="d in days" :key="d.key" class="gantt-day-head" :class="{ weekend: d.weekend, today: d.today }" :style="{ width: dayWidth + 'px' }">
              {{ d.label }}
            </div>
          </div>
        </div>
        <div v-for="task in tasks" :key="task.id" class="gantt-row">
          <div class="gantt-label-col" :title="task.title">
            <span class="gantt-title">
              <span v-if="task.isCritical" class="critical-dot" :title="$t('project.gantt.criticalPath')"></span>
              {{ task.title }}
            </span>
            <span class="text-dim" style="font-size:11px;">{{ task.status || $t('project.gantt.notStarted') }}</span>
          </div>
          <div class="gantt-timeline">
            <div v-for="d in days" :key="d.key" class="gantt-day-cell" :class="{ weekend: d.weekend, today: d.today }" :style="{ width: dayWidth + 'px' }"></div>
            <div
              class="gantt-bar"
              :class="barClass(task)"
              :style="barStyle(task)"
              :title="`${task.startDate || task.start_date} ~ ${task.dueDate || task.due_date}${task.isCritical ? ' [' + $t('project.gantt.criticalPath') + ']' : ''}`"
              @mousedown="startDrag($event, task)"
            >
              {{ $t('project.gantt.daysCount', { n: durationDays(task) }) }}
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-if="criticalInfo" class="critical-summary">
      <span>{{ $t('project.gantt.totalDuration') }}<strong>{{ criticalInfo.projectDuration }}</strong> {{ $t('common.days') }}</span>
      <span style="margin-left:16px;">{{ $t('project.gantt.criticalTasks') }}<strong class="text-danger">{{ criticalInfo.criticalCount }}</strong> / {{ criticalInfo.total }}</span>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const props = defineProps({ projectId: { type: String, default: '' } })

const { t } = useI18n()
const dataStore = useDataStore()
const toast = useToast()

const dayWidth = 28
const tasks = ref([])
const criticalLoading = ref(false)
const criticalInfo = ref(null)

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

function getStartDate(t) { return t.startDate || t.start_date }
function getDueDate(t) { return t.dueDate || t.due_date }

async function load() {
  try {
    const list = await dataStore.fetchProjectTasks(props.projectId) || []
    tasks.value = list.filter(x => parseDate(getStartDate(x)) && parseDate(getDueDate(x)))
  } catch (e) {
    tasks.value = []
  }
}

const range = computed(() => {
  let min = null, max = null
  for (const tk of tasks.value) {
    const s = parseDate(getStartDate(tk)), e = parseDate(getDueDate(tk))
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
  const s = parseDate(getStartDate(t)), e = parseDate(getDueDate(t))
  if (!s || !e) return 0
  return Math.max(1, Math.round((e - s) / 86400000) + 1)
}

function barStyle(t) {
  if (!range.value) return {}
  const s = parseDate(getStartDate(t))
  const offset = Math.round((s - range.value.min) / 86400000)
  return {
    left: offset * dayWidth + 'px',
    width: durationDays(t) * dayWidth - 4 + 'px',
  }
}

function barClass(t) {
  const cls = ['bar-' + (t.status || 'pending')]
  if (t.isCritical) cls.push('bar-critical')
  return cls
}

// ── 拖拽平移 ──
let drag = null

function startDrag(e, t) {
  e.preventDefault()
  drag = {
    task: t,
    startX: e.clientX,
    origStart: parseDate(getStartDate(t)),
    origDue: parseDate(getDueDate(t)),
    moved: false,
  }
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
  drag.task.start_date = fmtDate(s)
  drag.task.dueDate = fmtDate(d)
  drag.task.due_date = fmtDate(d)
}

async function endDrag() {
  document.removeEventListener('mousemove', onDrag)
  document.removeEventListener('mouseup', endDrag)
  if (!drag) return
  const { task, moved } = drag
  drag = null
  if (!moved) return
  try {
    await dataStore.updateProjectTask(props.projectId, task.id, {
      startDate: getStartDate(task),
      dueDate: getDueDate(task),
    })
    toast.success(t('project.gantt.scheduleUpdated', { title: task.title }))
  } catch (e) {
    toast.error(t('project.gantt.scheduleSaveFailed'))
    await load()
  }
}

async function recalcCritical() {
  criticalLoading.value = true
  try {
    const result = await dataStore.computeCriticalPath(props.projectId) || []
    const taskMap = {}
    for (const tk of tasks.value) taskMap[tk.id] = tk
    let maxEF = 0
    let criticalCount = 0
    for (const r of result) {
      if (taskMap[r.id]) {
        taskMap[r.id].isCritical = r.isCritical
        taskMap[r.id].es = r.es
        taskMap[r.id].ef = r.ef
        taskMap[r.id].ls = r.ls
        taskMap[r.id].lf = r.lf
        taskMap[r.id].slack = r.slack
      }
      if (r.ef > maxEF) maxEF = r.ef
      if (r.isCritical) criticalCount++
    }
    tasks.value = [...tasks.value]
    criticalInfo.value = {
      projectDuration: Math.round(maxEF),
      criticalCount,
      total: result.length,
    }
    toast.success(t('project.gantt.calcDone'))
  } catch (e) {
    toast.error(t('project.gantt.calcFailed'))
  } finally {
    criticalLoading.value = false
  }
}

watch(() => props.projectId, () => load())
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
  display: flex;
  align-items: center;
  gap: 4px;
}
.critical-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--danger, #ef4444);
  flex-shrink: 0;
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
.bar-critical {
  box-shadow: 0 0 0 2px var(--danger, #ef4444);
}
.critical-summary {
  margin-top: 12px;
  padding: 8px 12px;
  background: var(--card-bg, #fff);
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: 13px;
}
.text-danger { color: var(--danger, #ef4444); }
</style>
