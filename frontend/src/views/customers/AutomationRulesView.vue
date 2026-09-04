<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">自动化规则</h1>
        <p class="page-subtitle">客户域自动化规则包：大额商机标重点 / BANT 降级 / 未跟进提醒 / 关怀提醒 / 负责人变更审批 / 离职转移（#36）</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="runNow" :disabled="running">{{ running ? '执行中...' : '立即执行' }}</button>
        <button class="btn btn-primary" v-perm="'customer:edit'" @click="openEdit(null)">+ 新建规则</button>
      </div>
    </div>

    <div class="customer-filters" style="margin-bottom:16px;">
      <div class="filter-chip" :class="{ active: tab === 'rules' }" @click="tab = 'rules'">规则列表</div>
      <div class="filter-chip" :class="{ active: tab === 'logs' }" @click="tab = 'logs'; loadLogs()">执行日志</div>
    </div>

    <div v-if="tab === 'rules'" class="table-wrap">
      <table class="table">
        <thead><tr><th>规则名称</th><th>触发类型</th><th>描述</th><th>触发次数</th><th>最近执行</th><th>状态</th><th></th></tr></thead>
        <tbody>
          <tr v-if="rules.length === 0"><td colspan="7" style="text-align:center;padding:32px;color:var(--text-tertiary)">暂无规则</td></tr>
          <tr v-for="r in rules" :key="r.id">
            <td>{{ r.name }}</td>
            <td><span class="badge badge-info">{{ triggerLabel(r.triggerType) }}</span></td>
            <td style="max-width:320px;font-size:13px;color:var(--text-secondary)">{{ r.description }}</td>
            <td>{{ r.fireCount }}</td>
            <td style="font-size:12px;">{{ r.lastRunAt || '—' }}<div v-if="r.lastResult" style="color:var(--text-tertiary)">{{ r.lastResult }}</div></td>
            <td><span class="badge" :class="r.isActive ? 'badge-success' : 'badge-default'">{{ r.isActive ? '启用' : '停用' }}</span></td>
            <td style="white-space:nowrap;">
              <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="openEdit(r)">编辑</button>
              <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="toggle(r)">{{ r.isActive ? '停用' : '启用' }}</button>
              <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="remove(r)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="tab === 'logs'" class="table-wrap">
      <table class="table">
        <thead><tr><th>时间</th><th>规则</th><th>对象</th><th>动作</th><th>结果</th><th>负责人</th></tr></thead>
        <tbody>
          <tr v-if="logs.length === 0"><td colspan="6" style="text-align:center;padding:32px;color:var(--text-tertiary)">暂无执行日志</td></tr>
          <tr v-for="l in logs" :key="l.id">
            <td style="font-size:12px;white-space:nowrap;">{{ (l.createdAt || '').replace('T', ' ').slice(0, 16) }}</td>
            <td>{{ l.ruleName }}</td>
            <td>{{ l.targetName }}<div style="font-size:11px;color:var(--text-tertiary)">{{ targetTypeLabel(l.targetType) }}</div></td>
            <td><span class="badge badge-info">{{ actionLabel(l.action) }}</span></td>
            <td style="font-size:13px;">{{ l.result }}</td>
            <td>{{ l.ownerName || '—' }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <Teleport to="body">
      <div v-if="showEdit" class="modal-overlay" @click.self="showEdit = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header">
            <h3>{{ form.id ? '编辑规则' : '新建规则' }}</h3>
            <button class="btn-ghost btn-icon" @click="showEdit = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">规则名称 *</label><input class="form-input" v-model="form.name" /></div>
              <div class="form-group">
                <label class="form-label">触发类型</label>
                <select class="form-input" v-model="form.triggerType">
                  <option value="opportunity_key_amount">大额商机标重点</option>
                  <option value="opportunity_bant_low">BANT 低分降级</option>
                  <option value="no_follow_remind">未跟进提醒</option>
                  <option value="care_remind">重点客户关怀提醒</option>
                  <option value="owner_change_approval">负责人变更审批</option>
                  <option value="resign_transfer">离职客户转移</option>
                </select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">描述</label><input class="form-input" v-model="form.description" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">优先级（数字小先执行）</label><input class="form-input" type="number" v-model.number="form.priority" /></div>
              <div class="form-group">
                <label class="form-label">状态</label>
                <select class="form-input" v-model="form.isActive"><option :value="true">启用</option><option :value="false">停用</option></select>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showEdit = false">取消</button>
            <button class="btn btn-primary" @click="save" :disabled="!form.name">{{ form.id ? '保存' : '创建' }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const toast = useToast()
const tab = ref('rules')
const rules = ref([])
const logs = ref([])
const running = ref(false)
const showEdit = ref(false)
const form = reactive({ id: '', name: '', triggerType: 'no_follow_remind', description: '', priority: 100, isActive: true })

const triggerLabel = (t) => ({
  opportunity_key_amount: '大额商机标重点',
  opportunity_bant_low: 'BANT低分降级',
  no_follow_remind: '未跟进提醒',
  care_remind: '关怀提醒',
  owner_change_approval: '负责人变更审批',
  resign_transfer: '离职转移',
}[t] || t)
const actionLabel = (a) => ({
  mark_key: '标重点', downgrade: '降级提醒', remind: '提醒', escalate: '升级提醒',
  care_remind: '关怀提醒', approval: '变更复核', transfer: '客户转移',
}[a] || a)
const targetTypeLabel = (t) => ({ customer: '客户', opportunity: '商机' }[t] || t)

async function load() {
  try {
    const res = await api.get('/automation-rules')
    rules.value = res.data?.data || []
  } catch (e) { toast.error('加载规则失败') }
}
async function loadLogs() {
  try {
    const res = await api.get('/automation-rule-logs', { params: { limit: 200 } })
    logs.value = res.data?.data || []
  } catch (e) { toast.error('加载日志失败') }
}
function openEdit(r) {
  Object.assign(form, r
    ? { id: r.id, name: r.name, triggerType: r.triggerType, description: r.description, priority: r.priority, isActive: r.isActive }
    : { id: '', name: '', triggerType: 'no_follow_remind', description: '', priority: 100, isActive: true })
  showEdit.value = true
}
async function save() {
  try {
    const body = { name: form.name, triggerType: form.triggerType, description: form.description, priority: form.priority, isActive: form.isActive }
    if (form.id) await api.put(`/automation-rules/${form.id}`, body)
    else await api.post('/automation-rules', body)
    toast.success('规则已保存')
    showEdit.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') }
}
async function toggle(r) {
  try { await api.put(`/automation-rules/${r.id}`, { isActive: !r.isActive }); await load() }
  catch (e) { toast.error('操作失败') }
}
async function remove(r) {
  if (!confirm(`确认删除规则「${r.name}」？`)) return
  try { await api.delete(`/automation-rules/${r.id}`); toast.success('已删除'); await load() }
  catch (e) { toast.error('删除失败') }
}
async function runNow() {
  running.value = true
  try {
    const res = await api.post('/automation-rules/run')
    toast.success(`执行完成，触发 ${res.data?.data?.fired || 0} 个动作`)
    await load()
  } catch (e) { toast.error('执行失败') } finally { running.value = false }
}
onMounted(load)
</script>
