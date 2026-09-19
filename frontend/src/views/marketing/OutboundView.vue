<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="☎"
      title="外呼任务"
      desc="电话外呼 Outbound:任务派发 → 话术库 → 通话记录 → 线索转化"
      :stats="outboundStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreateTask">+ 新建任务</button>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
      <div class="aq-toolbar">
        <div class="aq-seg">
          <div class="aq-seg-item" :class="{ active: tab === 'tasks' }" @click="tab = 'tasks'">任务</div>
          <div class="aq-seg-item" :class="{ active: tab === 'scripts' }" @click="tab = 'scripts'">话术库</div>
          <div class="aq-seg-item" :class="{ active: tab === 'records' }" @click="tab = 'records'">通话记录</div>
        </div>
        <template v-if="tab === 'scripts'">
          <div class="aq-toolbar-spacer" />
          <button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openCreateScript">+ 新建话术</button>
        </template>
        <template v-else-if="tab === 'records'">
          <div class="aq-toolbar-spacer" />
          <button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openCreateCall(null)">+ 登记通话</button>
        </template>
      </div>

      <!-- 任务 -->
      <template v-if="tab === 'tasks'">
        <div class="aq-count">共 {{ tasks.length }} 个任务</div>
        <EmptyState v-if="tasks.length === 0" icon="☎" title="暂无外呼任务"
          description="点击右上角「新建任务」派发第一个外呼任务" />
        <div v-else class="aq-grid">
          <div v-for="t in tasks" :key="t.id" class="aq-card" :data-tone="taskTone(t.status)">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ t.name }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="taskBadge(t.status)">{{ taskLabel(t.status) }}</span>
              </div>
            </div>
            <div v-if="t.targetDesc" class="aq-card-sub">{{ t.targetDesc }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">目标客群</div><div class="aq-meta-value">{{ t.targetDesc || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">话术</div><div class="aq-meta-value">{{ scriptName(t.scriptId) }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">负责人</div><div class="aq-meta-value">{{ t.ownerName || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">截止日期</div><div class="aq-meta-value">{{ t.deadline || '—' }}</div></div>
            </div>
            <div class="aq-card-bar">
              <div class="aq-bar"><div class="aq-bar-fill" :style="{ width: taskProgress(t) + '%' }"></div></div>
              <span class="aq-bar-num">{{ t.calledCount }}/{{ t.totalCount || '—' }} · 接通 {{ t.connectedCount }}</span>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="openCreateCall(t)">登记通话</button>
                <button v-if="t.status === 'in_progress' || t.status === 'pending'" class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="finishTask(t)">完成</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteTask(t)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 话术库 -->
      <template v-else-if="tab === 'scripts'">
        <div class="aq-count">共 {{ scripts.length }} 条话术</div>
        <EmptyState v-if="scripts.length === 0" icon="✎" title="暂无话术"
          description="点击右上角「新建话术」创建第一条话术" />
        <div v-else class="aq-grid">
          <div v-for="s in scripts" :key="s.id" class="aq-card" data-tone="primary">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ s.name }}</div>
              <div class="aq-card-badges">
                <span class="badge badge-neutral">{{ s.scene || '—' }}</span>
              </div>
            </div>
            <div v-if="s.content" class="aq-card-sub">{{ s.content }}</div>
            <div class="aq-card-meta cols-1">
              <div class="aq-meta"><div class="aq-meta-label">创建人</div><div class="aq-meta-value">{{ s.createdBy || '—' }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreateScript(s)">编辑</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteScript(s)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 通话记录 -->
      <template v-else>
        <div class="aq-count">共 {{ records.length }} 条通话记录</div>
        <EmptyState v-if="records.length === 0" icon="✆" title="暂无通话记录"
          description="点击右上角「登记通话」记录第一通电话" />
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
              <div class="aq-meta"><div class="aq-meta-label">时长</div><div class="aq-meta-value">{{ r.durationSec }}s</div></div>
              <div class="aq-meta"><div class="aq-meta-label">摘要</div><div class="aq-meta-value">{{ r.summary || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">下一步</div><div class="aq-meta-value">{{ r.nextAction || '—' }}<div v-if="r.nextFollowAt" style="font-size:12px;color:var(--text-3)">{{ r.nextFollowAt }}</div></div></div>
              <div class="aq-meta"><div class="aq-meta-label">呼叫人</div><div class="aq-meta-value">{{ r.callerName }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">时间</div><div class="aq-meta-value">{{ r.calledAt }}</div></div>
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
          <div class="modal-header"><h3>新建外呼任务</h3><button class="btn-ghost btn-icon" @click="showTaskModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">任务名称 *</label><input class="form-input" v-model="taskForm.name" /></div>
            <div class="form-group"><label class="form-label">目标客群描述</label><input class="form-input" v-model="taskForm.targetDesc" placeholder="如：华东区未跟进的热线索" /></div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">关联话术</label>
                <select class="form-input" v-model="taskForm.scriptId"><option value="">不关联</option><option v-for="s in scripts" :key="s.id" :value="s.id">{{ s.name }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">预计拨打数</label><input class="form-input" type="number" v-model.number="taskForm.totalCount" /></div>
            </div>
            <div class="form-group"><label class="form-label">截止日期</label><input class="form-input" type="date" v-model="taskForm.deadline" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showTaskModal = false">取消</button>
            <button class="btn btn-primary" @click="saveTask" :disabled="!taskForm.name || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 话术弹窗 -->
    <Teleport to="body">
      <div v-if="showScriptModal" class="modal-overlay" @click.self="showScriptModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>{{ editingScript ? '编辑话术' : '新建话术' }}</h3><button class="btn-ghost btn-icon" @click="showScriptModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">话术名称 *</label><input class="form-input" v-model="scriptForm.name" /></div>
              <div class="form-group">
                <label class="form-label">场景</label>
                <select class="form-input" v-model="scriptForm.scene"><option value="首呼">首呼</option><option value="回访">回访</option><option value="活动邀约">活动邀约</option><option value="唤醒">唤醒</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">话术内容</label><textarea class="form-input" rows="8" v-model="scriptForm.content" placeholder="开场白 → 需求探询 → 产品价值 → 异议处理 → 促成下一步"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showScriptModal = false">取消</button>
            <button class="btn btn-primary" @click="saveScript" :disabled="!scriptForm.name || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 通话登记弹窗 -->
    <Teleport to="body">
      <div v-if="showCallModal" class="modal-overlay" @click.self="showCallModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>登记通话记录</h3><button class="btn-ghost btn-icon" @click="showCallModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group" v-if="tasks.length">
              <label class="form-label">所属任务</label>
              <select class="form-input" v-model="callForm.taskId"><option value="">不关联</option><option v-for="t in tasks" :key="t.id" :value="t.id">{{ t.name }}</option></select>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">公司名称 *</label><input class="form-input" v-model="callForm.companyName" /></div>
              <div class="form-group"><label class="form-label">联系人</label><input class="form-input" v-model="callForm.contactName" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">电话</label><input class="form-input" v-model="callForm.phone" /></div>
              <div class="form-group">
                <label class="form-label">通话结果</label>
                <select class="form-input" v-model="callForm.result">
                  <option value="connected">已接通</option><option value="no_answer">无人接听</option>
                  <option value="busy">占线</option><option value="rejected">拒接</option><option value="wrong_number">空号/错号</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">通话时长（秒）</label><input class="form-input" type="number" v-model.number="callForm.durationSec" /></div>
              <div class="form-group"><label class="form-label">下次跟进日期</label><input class="form-input" type="date" v-model="callForm.nextFollowAt" /></div>
            </div>
            <div class="form-group"><label class="form-label">沟通摘要</label><textarea class="form-input" rows="2" v-model="callForm.summary"></textarea></div>
            <div class="form-group"><label class="form-label">下一步动作</label><input class="form-input" v-model="callForm.nextAction" placeholder="如：发送方案、约演示" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showCallModal = false">取消</button>
            <button class="btn btn-primary" @click="saveCall" :disabled="!callForm.companyName || saving">{{ saving ? '...' : '保存' }}</button>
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
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const toast = useToast()
const tab = ref('tasks')
const loading = ref(true)
const saving = ref(false)
const stats = ref({})

// 外呼总览 KPI:接通率达标提示
const outboundStats = computed(() => [
  { label: '外呼任务', value: stats.value.taskCount || 0, tone: 'primary' },
  { label: '通话总量', value: stats.value.callCount || 0 },
  { label: '接通率', value: stats.value.connectRate || 0, unit: '%', hint: Number(stats.value.connectRate) >= 30 ? '高于 30% 基准' : '低于 30% 基准', hintTone: Number(stats.value.connectRate) >= 30 ? 'up' : 'down' },
  { label: '平均通话时长', value: stats.value.avgDuration || 0, unit: 's', tone: 'accent' },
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

const taskLabel = (s) => ({ pending: '待开始', in_progress: '进行中', finished: '已完成', cancelled: '已取消' }[s] || s)
const taskBadge = (s) => ({ pending: 'badge-default', in_progress: 'badge-info', finished: 'badge-success', cancelled: 'badge-danger' }[s] || 'badge-default')
const taskTone = (s) => ({ pending: 'neutral', in_progress: 'info', finished: 'success', cancelled: 'danger' }[s] || 'neutral')
const taskProgress = (t) => (t.totalCount ? Math.min(100, Math.round((t.calledCount / t.totalCount) * 100)) : 0)
const resultLabel = (r) => ({ connected: '已接通', no_answer: '无人接听', busy: '占线', rejected: '拒接', wrong_number: '空号' }[r] || r)
const resultBadge = (r) => (r === 'connected' ? 'badge-success' : r === 'rejected' || r === 'wrong_number' ? 'badge-danger' : 'badge-neutral')
const recordTone = (r) => (r === 'connected' ? 'success' : r === 'rejected' || r === 'wrong_number' ? 'danger' : 'neutral')
const scriptName = (id) => scripts.value.find(s => s.id === id)?.name || '—'

async function load() {
  loading.value = true
  try {
    const [t, s, r, st] = await Promise.all([
      api.get('/outbound-tasks'), api.get('/outbound-scripts'),
      api.get('/call-records'), api.get('/outbound-stats'),
    ])
    tasks.value = t.data?.data || []
    scripts.value = s.data?.data || []
    records.value = r.data?.data || []
    stats.value = st.data?.data || {}
  } catch (e) { toast.error('加载失败') } finally { loading.value = false }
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
    toast.success('任务已创建')
    showTaskModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function finishTask(t) {
  try { await api.put(`/outbound-tasks/${t.id}`, { status: 'finished' }); toast.success('任务已完成'); await load() }
  catch (e) { toast.error('操作失败') }
}
async function deleteTask(t) {
  if (!confirm(`确认删除任务「${t.name}」？`)) return
  try { await api.delete(`/outbound-tasks/${t.id}`); toast.success('已删除'); await load() }
  catch (e) { toast.error('删除失败') }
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
    toast.success('话术已保存')
    showScriptModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function deleteScript(s) {
  if (!confirm(`确认删除话术「${s.name}」？`)) return
  try { await api.delete(`/outbound-scripts/${s.id}`); toast.success('已删除'); await load() }
  catch (e) { toast.error('删除失败') }
}

function openCreateCall(t) {
  Object.assign(callForm, { taskId: t?.id || '', companyName: '', contactName: '', phone: '', result: 'connected', durationSec: 0, summary: '', nextAction: '', nextFollowAt: '' })
  showCallModal.value = true
}
async function saveCall() {
  saving.value = true
  try {
    await api.post('/call-records', { ...callForm })
    toast.success('通话已登记')
    showCallModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
</script>
