<template>
  <div>
    <div class="section-head">
      <h3 class="section-title">调研问卷（#125 问卷设计器）</h3>
      <button class="btn btn-primary btn-sm" @click="openModal()">+ 新建问卷</button>
    </div>
    <div class="table-wrap">
      <table class="table">
        <thead><tr><th>问卷标题</th><th>商机</th><th>题目数</th><th>分发渠道</th><th>回收</th><th>状态</th><th></th></tr></thead>
        <tbody>
          <tr v-if="surveys.length === 0"><td colspan="7" class="empty-cell">暂无问卷</td></tr>
          <tr v-for="s in surveys" :key="s.id">
            <td><span class="table-link" @click="openModal(s)">{{ s.title }}</span></td>
            <td>{{ oppName(s.opportunityId) }}</td>
            <td>{{ (s.questions || []).length }} 题</td>
            <td><span class="tag" v-for="ch in (s.channels || [])" :key="ch">{{ channelLabel(ch) }}</span></td>
            <td>{{ s.responseCount || 0 }} 份 <button v-if="s.status === 'published'" class="btn-ghost btn-sm" @click="viewResponses(s)">查看</button></td>
            <td><span class="status-pill" :class="'st-' + s.status">{{ statusLabel(s.status) }}</span></td>
            <td class="row-actions" @click.stop>
              <button v-if="s.status === 'draft'" class="btn-ghost btn-sm" @click="publish(s)">发布分发</button>
              <button class="btn-ghost btn-sm" @click="openModal(s)">✎</button>
              <button class="btn-ghost btn-sm" @click="remove(s)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 问卷编辑弹窗 -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal" style="max-width:680px;">
          <div class="modal-header"><h3>{{ form.id ? '编辑问卷' : '新建问卷' }}</h3><button class="btn-ghost btn-icon" @click="showModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">问卷标题</label><input class="form-input" v-model="form.title" /></div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">关联商机</label>
                <select class="form-input" v-model="form.opportunityId">
                  <option value="">请选择</option>
                  <option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">截止日期</label>
                <input class="form-input" type="date" v-model="form.deadline" />
              </div>
            </div>
            <div class="form-group"><label class="form-label">问卷说明</label><textarea class="form-input" rows="2" v-model="form.description"></textarea></div>
            <div class="form-group">
              <label class="form-label">分发渠道</label>
              <div style="display:flex;gap:12px;flex-wrap:wrap;">
                <label v-for="ch in channelOptions" :key="ch.value" style="display:flex;align-items:center;gap:4px;font-size:13px;">
                  <input type="checkbox" :value="ch.value" v-model="form.channels" /> {{ ch.label }}
                </label>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">题目设计</label>
              <div v-for="(q, i) in form.questions" :key="i" class="survey-q-row">
                <select class="form-input" style="width:110px;" v-model="q.qType">
                  <option value="single">单选</option>
                  <option value="multiple">多选</option>
                  <option value="text">开放问答</option>
                  <option value="rating">评分(1-5)</option>
                </select>
                <input class="form-input" style="flex:1;" v-model="q.title" placeholder="题目内容" />
                <label style="display:flex;align-items:center;gap:4px;font-size:12px;"><input type="checkbox" v-model="q.required" />必答</label>
                <button class="btn-ghost btn-sm" @click="form.questions.splice(i, 1)">✕</button>
                <input v-if="q.qType === 'single' || q.qType === 'multiple'" class="form-input" style="flex-basis:100%;" v-model="q.optionsText" placeholder="选项（用 / 分隔）" />
              </div>
              <button class="btn btn-outline btn-sm" style="margin-top:8px;" @click="addQuestion">+ 添加题目</button>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">取消</button>
            <button class="btn btn-primary" :disabled="!form.title || !form.opportunityId || saving" @click="save">{{ saving ? '保存中...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 答卷查看弹窗 -->
    <Teleport to="body">
      <div v-if="showRespModal" class="modal-overlay" @click.self="showRespModal = false">
        <div class="modal" style="max-width:560px;">
          <div class="modal-header"><h3>「{{ respSurvey?.title }}」回收答卷（{{ responses.length }} 份）</h3><button class="btn-ghost btn-icon" @click="showRespModal = false">✕</button></div>
          <div class="modal-body">
            <p v-if="responses.length === 0" class="empty-cell">暂无回收答卷</p>
            <div v-for="r in responses" :key="r.id" class="resp-card">
              <div style="font-size:12px;color:var(--text-tertiary);">{{ r.respondent || '匿名' }} · {{ channelLabel(r.channel) }} · {{ r.submittedAt }}</div>
              <div v-for="(v, k) in r.answers" :key="k" style="font-size:13px;margin-top:4px;">
                <span class="text-dim">{{ questionTitle(k) }}：</span>{{ v }}
              </div>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, watch, onMounted } from 'vue'
import { api } from '@/stores/app'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const props = defineProps({ opportunityId: { type: String, default: '' } })

const dataStore = useDataStore()
const toast = useToast()

const surveys = ref([])
const showModal = ref(false)
const saving = ref(false)
const form = reactive({ id: '', opportunityId: '', title: '', description: '', deadline: '', channels: ['link'], questions: [] })

const channelOptions = [
  { value: 'link', label: '链接' },
  { value: 'email', label: '邮件' },
  { value: 'sms', label: '短信' },
  { value: 'wechat', label: '微信' },
]
const channelMap = Object.fromEntries(channelOptions.map(c => [c.value, c.label]))
const channelLabel = v => channelMap[v] || v || '—'
const statusMap = { draft: '草稿', published: '已发布', closed: '已关闭' }
const statusLabel = v => statusMap[v] || v

function oppName(id) {
  const o = dataStore.opportunities.find(x => x.id === id)
  return o ? o.name : (id || '—')
}

async function loadAll() {
  if (props.opportunityId) {
    try {
      const res = await api.get(`/opportunities/${props.opportunityId}/surveys`)
      surveys.value = res.data?.data || []
    } catch (e) {
      surveys.value = []
    }
    return
  }
  const all = []
  for (const o of dataStore.opportunities.slice(0, 30)) {
    try {
      const res = await api.get(`/opportunities/${o.id}/surveys`)
      all.push(...(res.data?.data || []))
    } catch (e) { /* ignore */ }
  }
  surveys.value = all
}

function openModal(s) {
  Object.assign(form, {
    id: s?.id || '', opportunityId: s?.opportunityId || props.opportunityId || '',
    title: s?.title || '', description: s?.description || '', deadline: s?.deadline || '',
    channels: s?.channels?.length ? [...s.channels] : ['link'],
    questions: (s?.questions || []).map(q => ({ ...q, optionsText: (q.options || []).join(' / ') })),
  })
  showModal.value = true
}

function addQuestion() {
  form.questions.push({ qType: 'single', title: '', required: true, optionsText: '', options: [] })
}

async function save() {
  saving.value = true
  try {
    const payload = {
      opportunityId: form.opportunityId, title: form.title, description: form.description,
      deadline: form.deadline, channels: form.channels,
      questions: form.questions.map((q, i) => ({
        id: q.id || `q${i + 1}`, qType: q.qType, title: q.title, required: q.required, sort: i + 1,
        options: (q.optionsText || '').split('/').map(x => x.trim()).filter(Boolean),
      })),
    }
    if (form.id) await api.put(`/surveys/${form.id}`, payload)
    else await api.post(`/opportunities/${form.opportunityId}/surveys`, payload)
    toast.success('问卷已保存')
    showModal.value = false
    await loadAll()
  } catch (e) {
    toast.error('保存失败')
  } finally {
    saving.value = false
  }
}

async function publish(s) {
  try {
    const res = await api.post(`/surveys/${s.id}/publish`)
    toast.success(`已发布并通过渠道分发（${(s.channels || []).map(channelLabel).join('、')}，模拟）`)
    if (res.data?.data?.shareUrl) toast.info(`分享链接：${res.data.data.shareUrl}`)
    await loadAll()
  } catch (e) {
    toast.error(e.response?.data?.message || '发布失败')
  }
}

async function remove(s) {
  if (!confirm(`确认删除问卷「${s.title}」？`)) return
  try {
    await api.delete(`/surveys/${s.id}`)
    toast.success('已删除')
    await loadAll()
  } catch (e) {
    toast.error('删除失败')
  }
}

// ── 答卷 ──
const showRespModal = ref(false)
const respSurvey = ref(null)
const responses = ref([])

async function viewResponses(s) {
  respSurvey.value = s
  try {
    const res = await api.get(`/surveys/${s.id}/responses`)
    responses.value = res.data?.data || []
  } catch (e) {
    responses.value = []
  }
  showRespModal.value = true
}

function questionTitle(qid) {
  const q = (respSurvey.value?.questions || []).find(x => x.id === qid)
  return q?.title || qid
}

watch(() => props.opportunityId, () => loadAll())
onMounted(() => loadAll())
</script>

<style scoped>
.survey-q-row {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
  padding: 8px;
  border: 1px solid var(--border);
  border-radius: 8px;
  margin-bottom: 8px;
}
.resp-card {
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 10px 12px;
  margin-bottom: 8px;
}
</style>
