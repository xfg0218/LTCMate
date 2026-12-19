<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="☎"
      :title="$t('outbound.title')"
      :desc="$t('outbound.subtitle')"
      :stats="outboundStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreateTask">{{ $t('outbound.newTask') }}</button>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-else>
      <div class="aq-toolbar">
        <div class="aq-seg">
          <div class="aq-seg-item" :class="{ active: tab === 'tasks' }" @click="tab = 'tasks'">{{ $t('outbound.tabTasks') }}</div>
          <div class="aq-seg-item" :class="{ active: tab === 'scripts' }" @click="tab = 'scripts'">{{ $t('outbound.tabScripts') }}</div>
          <div class="aq-seg-item" :class="{ active: tab === 'records' }" @click="tab = 'records'">{{ $t('outbound.tabRecords') }}</div>
        </div>
        <template v-if="tab === 'scripts'">
          <div class="aq-toolbar-spacer" />
          <button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openCreateScript">{{ $t('outbound.newScript') }}</button>
        </template>
        <template v-else-if="tab === 'records'">
          <div class="aq-toolbar-spacer" />
          <button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openCreateCall(null)">{{ $t('outbound.newCall') }}</button>
        </template>
      </div>

      <!-- 任务 -->
      <template v-if="tab === 'tasks'">
        <div class="aq-count">{{ $t('outbound.totalTasks', { n: tasks.length }) }}</div>
        <EmptyState v-if="tasks.length === 0" icon="☎" :title="$t('outbound.emptyTasksTitle')"
          :description="$t('outbound.emptyTasksDesc')" />
        <div v-else class="aq-grid">
          <div v-for="task in tasks" :key="task.id" class="aq-card" :data-tone="taskTone(task.status)">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ task.name }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="taskBadge(task.status)">{{ taskLabel(task.status) }}</span>
              </div>
            </div>
            <div v-if="task.targetDesc" class="aq-card-sub">{{ task.targetDesc }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('outbound.targetGroup') }}</div><div class="aq-meta-value">{{ task.targetDesc || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('outbound.script') }}</div><div class="aq-meta-value">{{ scriptName(task.scriptId) }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('outbound.owner') }}</div><div class="aq-meta-value">{{ task.ownerName || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('outbound.deadline') }}</div><div class="aq-meta-value">{{ task.deadline || '—' }}</div></div>
            </div>
            <div class="aq-card-bar">
              <div class="aq-bar"><div class="aq-bar-fill" :style="{ width: taskProgress(task) + '%' }"></div></div>
              <span class="aq-bar-num">{{ $t('outbound.progressText', { called: task.calledCount, total: task.totalCount || '—', connected: task.connectedCount }) }}</span>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="openCreateCall(task)">{{ $t('outbound.logCall') }}</button>
                <button v-if="task.status === 'in_progress' || task.status === 'pending'" class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="finishTask(task)">{{ $t('outbound.finish') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteTask(task)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 话术库 -->
      <template v-else-if="tab === 'scripts'">
        <div class="aq-count">{{ $t('outbound.totalScripts', { n: scripts.length }) }}</div>
        <EmptyState v-if="scripts.length === 0" icon="✎" :title="$t('outbound.emptyScriptsTitle')"
          :description="$t('outbound.emptyScriptsDesc')" />
        <div v-else class="aq-grid">
          <div v-for="s in scripts" :key="s.id" class="aq-card" data-tone="primary">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ s.name }}</div>
              <div class="aq-card-badges">
                <span class="badge badge-neutral">{{ sceneLabel(s.scene) || '—' }}</span>
              </div>
            </div>
            <div v-if="s.content" class="aq-card-sub">{{ s.content }}</div>
            <div class="aq-card-meta cols-1">
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('outbound.creator') }}</div><div class="aq-meta-value">{{ s.createdBy || '—' }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreateScript(s)">{{ $t('common.edit') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteScript(s)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 通话记录 -->
      <template v-else>
        <div class="aq-count">{{ $t('outbound.totalRecords', { n: records.length }) }}</div>
        <EmptyState v-if="records.length === 0" icon="✆" :title="$t('outbound.emptyRecordsTitle')"
          :description="$t('outbound.emptyRecordsDesc')" />
        <div v-else class="aq-grid">
          <div v-for="r in records" :key="r.id" class="aq-card" :data-tone="recordTone(r.result)">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ r.companyName }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="resultBadge(r.result)">{{ resultLabel(r.result) }}</span>
              </div>
            </div>
            <div class="aq-card-sub">{{ r.contactName }} · {{ r.phone }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('outbound.duration') }}</div><div class="aq-meta-value">{{ r.durationSec }}s</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('outbound.summary') }}</div><div class="aq-meta-value">{{ r.summary || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('outbound.nextAction') }}</div><div class="aq-meta-value">{{ r.nextAction || '—' }}<div v-if="r.nextFollowAt" style="font-size:12px;color:var(--text-3)">{{ r.nextFollowAt }}</div></div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('outbound.caller') }}</div><div class="aq-meta-value">{{ r.callerName }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('outbound.time') }}</div><div class="aq-meta-value">{{ r.calledAt }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info">{{ r.callerName }} · {{ r.calledAt }}</div>
              <div class="aq-card-actions"></div>
            </div>
          </div>
        </div>
      </template>
    </template>

    <!-- 任务弹窗 -->
    <Teleport to="body">
      <div v-if="showTaskModal" class="modal-overlay" @click.self="showTaskModal = false">
        <div class="modal" style="width:520px;">
          <div class="modal-header"><h3>{{ $t('outbound.newTaskTitle') }}</h3><button class="btn-ghost btn-icon" @click="showTaskModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('outbound.taskName') }}</label><input class="form-input" v-model="taskForm.name" /></div>
            <div class="form-group"><label class="form-label">{{ $t('outbound.targetDescLabel') }}</label><input class="form-input" v-model="taskForm.targetDesc" :placeholder="$t('outbound.targetDescPlaceholder')" /></div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('outbound.linkedScript') }}</label>
                <select class="form-input" v-model="taskForm.scriptId"><option value="">{{ $t('outbound.noLink') }}</option><option v-for="s in scripts" :key="s.id" :value="s.id">{{ s.name }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('outbound.expectedCalls') }}</label><input class="form-input" type="number" v-model.number="taskForm.totalCount" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('outbound.deadline') }}</label><input class="form-input" type="date" v-model="taskForm.deadline" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showTaskModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveTask" :disabled="!taskForm.name || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 话术弹窗 -->
    <Teleport to="body">
      <div v-if="showScriptModal" class="modal-overlay" @click.self="showScriptModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>{{ editingScript ? $t('outbound.editScriptTitle') : $t('outbound.newScriptTitle') }}</h3><button class="btn-ghost btn-icon" @click="showScriptModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('outbound.scriptName') }}</label><input class="form-input" v-model="scriptForm.name" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('outbound.scene') }}</label>
                <select class="form-input" v-model="scriptForm.scene"><option value="首呼">{{ $t('outbound.sceneFirst') }}</option><option value="回访">{{ $t('outbound.sceneRevisit') }}</option><option value="活动邀约">{{ $t('outbound.sceneEvent') }}</option><option value="唤醒">{{ $t('outbound.sceneWake') }}</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('outbound.scriptContent') }}</label><textarea class="form-input" rows="8" v-model="scriptForm.content" :placeholder="$t('outbound.contentPlaceholder')"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showScriptModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveScript" :disabled="!scriptForm.name || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 通话登记弹窗 -->
    <Teleport to="body">
      <div v-if="showCallModal" class="modal-overlay" @click.self="showCallModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>{{ $t('outbound.newCallTitle') }}</h3><button class="btn-ghost btn-icon" @click="showCallModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group" v-if="tasks.length">
              <label class="form-label">{{ $t('outbound.belongTask') }}</label>
              <select class="form-input" v-model="callForm.taskId"><option value="">{{ $t('outbound.noLink') }}</option><option v-for="task in tasks" :key="task.id" :value="task.id">{{ task.name }}</option></select>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('outbound.companyName') }}</label><input class="form-input" v-model="callForm.companyName" /></div>
              <div class="form-group"><label class="form-label">{{ $t('outbound.contactName') }}</label><input class="form-input" v-model="callForm.contactName" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('outbound.phone') }}</label><input class="form-input" v-model="callForm.phone" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('outbound.callResult') }}</label>
                <select class="form-input" v-model="callForm.result">
                  <option value="connected">{{ $t('outbound.resultConnected') }}</option><option value="no_answer">{{ $t('outbound.resultNoAnswer') }}</option>
                  <option value="busy">{{ $t('outbound.resultBusy') }}</option><option value="rejected">{{ $t('outbound.resultRejected') }}</option><option value="wrong_number">{{ $t('outbound.resultWrongNumber') }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('outbound.durationSec') }}</label><input class="form-input" type="number" v-model.number="callForm.durationSec" /></div>
              <div class="form-group"><label class="form-label">{{ $t('outbound.nextFollowDate') }}</label><input class="form-input" type="date" v-model="callForm.nextFollowAt" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('outbound.summaryLabel') }}</label><textarea class="form-input" rows="2" v-model="callForm.summary"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('outbound.nextActionLabel') }}</label><input class="form-input" v-model="callForm.nextAction" :placeholder="$t('outbound.nextActionPlaceholder')" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showCallModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveCall" :disabled="!callForm.companyName || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import AcquisitionOverview from '@/components/common/AcquisitionOverview.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { ref, computed, onMounted, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()
const tab = ref('tasks')
const loading = ref(true)
const saving = ref(false)
const stats = ref({})

// 外呼总览 KPI:接通率达标提示
const outboundStats = computed(() => [
  { label: t('outbound.title'), value: stats.value.taskCount || 0, tone: 'primary' },
  { label: t('outbound.statCalls'), value: stats.value.callCount || 0 },
  { label: t('outbound.statConnectRate'), value: stats.value.connectRate || 0, unit: '%', hint: Number(stats.value.connectRate) >= 30 ? t('outbound.aboveBaseline') : t('outbound.belowBaseline'), hintTone: Number(stats.value.connectRate) >= 30 ? 'up' : 'down' },
  { label: t('outbound.statAvgDuration'), value: stats.value.avgDuration || 0, unit: 's', tone: 'accent' },
])
const tasks = ref([])
const scripts = ref([])
const records = ref([])

const showTaskModal = ref(false)
const taskForm = reactive({ name: '', targetDesc: '', scriptId: '', totalCount: 0, deadline: '' })
const showScriptModal = ref(false)
const editingScript = ref(null)
const scriptForm = reactive({ name: '', scene: '首呼', content: '' })
const showCallModal = ref(false)
const callForm = reactive({ taskId: '', companyName: '', contactName: '', phone: '', result: 'connected', durationSec: 0, summary: '', nextAction: '', nextFollowAt: '' })

const taskLabel = (s) => ({ pending: t('outbound.statusPending'), in_progress: t('outbound.statusInProgress'), finished: t('outbound.statusFinished'), cancelled: t('outbound.statusCancelled') }[s] || s)
const taskBadge = (s) => ({ pending: 'badge-default', in_progress: 'badge-info', finished: 'badge-success', cancelled: 'badge-danger' }[s] || 'badge-default')
const taskTone = (s) => ({ pending: 'neutral', in_progress: 'info', finished: 'success', cancelled: 'danger' }[s] || 'neutral')
const taskProgress = (task) => (task.totalCount ? Math.min(100, Math.round((task.calledCount / task.totalCount) * 100)) : 0)
const resultLabel = (r) => ({ connected: t('outbound.resultConnected'), no_answer: t('outbound.resultNoAnswer'), busy: t('outbound.resultBusy'), rejected: t('outbound.resultRejected'), wrong_number: t('outbound.resultWrongNumber') }[r] || r)
const resultBadge = (r) => (r === 'connected' ? 'badge-success' : r === 'rejected' || r === 'wrong_number' ? 'badge-danger' : 'badge-neutral')
const recordTone = (r) => (r === 'connected' ? 'success' : r === 'rejected' || r === 'wrong_number' ? 'danger' : 'neutral')
const scriptName = (id) => scripts.value.find(s => s.id === id)?.name || '—'

function sceneLabel(value) {
  const labels = {
    首呼: t('outbound.sceneFirst'),
    回访: t('outbound.sceneRevisit'),
    活动邀约: t('outbound.sceneEvent'),
    唤醒: t('outbound.sceneWake'),
  }
  return Object.hasOwn(labels, value) ? labels[value] : value
}

async function load() {
  loading.value = true
  try {
    const [tk, sk, rk, st] = await Promise.all([
      api.get('/outbound-tasks'), api.get('/outbound-scripts'),
      api.get('/call-records'), api.get('/outbound-stats'),
    ])
    tasks.value = tk.data?.data || []
    scripts.value = sk.data?.data || []
    records.value = rk.data?.data || []
    stats.value = st.data?.data || {}
  } catch (e) { toast.error(t('common.loadFailed')) } finally { loading.value = false }
}
onMounted(load)

function openCreateTask() {
  Object.assign(taskForm, { name: '', targetDesc: '', scriptId: '', totalCount: 0, deadline: '' })
  showTaskModal.value = true
}
async function saveTask() {
  saving.value = true
  try {
    await api.post('/outbound-tasks', { ...taskForm })
    toast.success(t('outbound.taskCreated'))
    showTaskModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) } finally { saving.value = false }
}
async function finishTask(task) {
  try { await api.put(`/outbound-tasks/${task.id}`, { status: 'finished' }); toast.success(t('outbound.taskDone')); await load() }
  catch (e) { toast.error(t('outbound.operationFailed')) }
}
async function deleteTask(task) {
  if (!confirm(t('outbound.confirmDeleteTask', { name: task.name }))) return
  try { await api.delete(`/outbound-tasks/${task.id}`); toast.success(t('common.deleted')); await load() }
  catch (e) { toast.error(t('common.deleteFailed')) }
}

function openCreateScript(s) {
  editingScript.value = s || null
  Object.assign(scriptForm, s ? { name: s.name, scene: s.scene || '首呼', content: s.content } : { name: '', scene: '首呼', content: '' })
  showScriptModal.value = true
}
async function saveScript() {
  saving.value = true
  try {
    if (editingScript.value) await api.put(`/outbound-scripts/${editingScript.value.id}`, { ...scriptForm })
    else await api.post('/outbound-scripts', { ...scriptForm })
    toast.success(t('outbound.scriptSaved'))
    showScriptModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) } finally { saving.value = false }
}
async function deleteScript(s) {
  if (!confirm(t('outbound.confirmDeleteScript', { name: s.name }))) return
  try { await api.delete(`/outbound-scripts/${s.id}`); toast.success(t('common.deleted')); await load() }
  catch (e) { toast.error(t('common.deleteFailed')) }
}

function openCreateCall(task) {
  Object.assign(callForm, { taskId: task?.id || '', companyName: '', contactName: '', phone: '', result: 'connected', durationSec: 0, summary: '', nextAction: '', nextFollowAt: '' })
  showCallModal.value = true
}
async function saveCall() {
  saving.value = true
  try {
    await api.post('/call-records', { ...callForm })
    toast.success(t('outbound.callSaved'))
    showCallModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) } finally { saving.value = false }
}
</script>
