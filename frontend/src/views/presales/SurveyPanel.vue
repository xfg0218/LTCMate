<template>
  <div>
    <div class="section-head">
      <h3 class="section-title">{{ t('presales.survey.section') }}</h3>
      <button class="btn btn-primary btn-sm" @click="openModal()">+ {{ t('presales.survey.create') }}</button>
    </div>
    <div class="table-wrap">
      <table class="table">
        <thead><tr><th>{{ t('presales.survey.title') }}</th><th>{{ t('presales.label.opp') }}</th><th>{{ t('presales.survey.questionCount') }}</th><th>{{ t('presales.survey.channels') }}</th><th>{{ t('presales.survey.responses') }}</th><th>{{ t('common.status') }}</th><th></th></tr></thead>
        <tbody>
          <tr v-if="surveys.length === 0"><td colspan="7" class="empty-cell">{{ t('presales.survey.empty') }}</td></tr>
          <tr v-for="s in surveys" :key="s.id">
            <td><span class="table-link" @click="openModal(s)">{{ s.title }}</span></td>
            <td>{{ oppName(s.opportunityId) }}</td>
            <td>{{ t('presales.survey.questionsUnit', { count: (s.questions || []).length }) }}</td>
            <td><span class="tag" v-for="ch in (s.channels || [])" :key="ch">{{ channelLabel(ch) }}</span></td>
            <td>{{ t('presales.survey.responsesUnit', { count: s.responseCount || 0 }) }} <button v-if="s.status === 'published'" class="btn-ghost btn-sm" @click="viewResponses(s)">{{ t('common.view') }}</button></td>
            <td><span class="status-pill" :class="'st-' + s.status">{{ statusLabel(s.status) }}</span></td>
            <td class="row-actions" @click.stop>
              <button v-if="s.status === 'draft'" class="btn-ghost btn-sm" @click="publish(s)">{{ t('presales.survey.publish') }}</button>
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
          <div class="modal-header"><h3>{{ form.id ? t('presales.survey.edit') : t('presales.survey.create') }}</h3><button class="btn-ghost btn-icon" @click="showModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ t('presales.survey.title') }}</label><input class="form-input" v-model="form.title" /></div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ t('presales.modal.linkedOpp') }}</label>
                <select class="form-input" v-model="form.opportunityId">
                  <option value="">{{ t('common.pleaseSelect') }}</option>
                  <option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('presales.taskDueDate') }}</label>
                <input class="form-input" type="date" v-model="form.deadline" />
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ t('presales.survey.description') }}</label><textarea class="form-input" rows="2" v-model="form.description"></textarea></div>
            <div class="form-group">
              <label class="form-label">{{ t('presales.survey.channels') }}</label>
              <div style="display:flex;gap:12px;flex-wrap:wrap;">
                <label v-for="ch in channelOptions" :key="ch.value" style="display:flex;align-items:center;gap:4px;font-size:13px;">
                  <input type="checkbox" :value="ch.value" v-model="form.channels" /> {{ ch.label }}
                </label>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('presales.survey.design') }}</label>
              <div v-for="(q, i) in form.questions" :key="i" class="survey-q-row">
                <select class="form-input" style="width:110px;" v-model="q.qType">
                  <option value="single">{{ t('presales.survey.types.single') }}</option>
                  <option value="multiple">{{ t('presales.survey.types.multiple') }}</option>
                  <option value="text">{{ t('presales.survey.types.text') }}</option>
                  <option value="rating">{{ t('presales.survey.types.rating') }}</option>
                </select>
                <input class="form-input" style="flex:1;" v-model="q.title" :placeholder="t('presales.survey.questionPlaceholder')" />
                <label style="display:flex;align-items:center;gap:4px;font-size:12px;"><input type="checkbox" v-model="q.required" />{{ t('presales.survey.required') }}</label>
                <button class="btn-ghost btn-sm" @click="form.questions.splice(i, 1)">✕</button>
                <input v-if="q.qType === 'single' || q.qType === 'multiple'" class="form-input" style="flex-basis:100%;" v-model="q.optionsText" :placeholder="t('presales.survey.optionsPlaceholder')" />
              </div>
              <button class="btn btn-outline btn-sm" style="margin-top:8px;" @click="addQuestion">+ {{ t('presales.survey.addQuestion') }}</button>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" :disabled="!form.title || !form.opportunityId || saving" @click="save">{{ saving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 答卷查看弹窗 -->
    <Teleport to="body">
      <div v-if="showRespModal" class="modal-overlay" @click.self="showRespModal = false">
        <div class="modal" style="max-width:560px;">
          <div class="modal-header"><h3>{{ t('presales.survey.responsesTitle', { title: respSurvey?.title, count: responses.length }) }}</h3><button class="btn-ghost btn-icon" @click="showRespModal = false">✕</button></div>
          <div class="modal-body">
            <p v-if="responses.length === 0" class="empty-cell">{{ t('presales.survey.noResponses') }}</p>
            <div v-for="r in responses" :key="r.id" class="resp-card">
              <div style="font-size:12px;color:var(--text-tertiary);">{{ r.respondent || t('presales.survey.anonymous') }} · {{ channelLabel(r.channel) }} · {{ r.submittedAt }}</div>
              <div v-for="(v, k) in r.answers" :key="k" style="font-size:13px;margin-top:4px;">
                <span class="text-dim">{{ t('presales.survey.answerLabel', { title: questionTitle(k) }) }}</span>{{ v }}
              </div>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const props = defineProps({ opportunityId: { type: String, default: '' } })

const { t } = useI18n()
const dataStore = useDataStore()
const toast = useToast()

const surveys = ref([])
const showModal = ref(false)
const saving = ref(false)
const form = reactive({ id: '', opportunityId: '', title: '', description: '', deadline: '', channels: ['link'], questions: [] })

const channelOptions = computed(() => [
  { value: 'link', label: t('presales.survey.channel.link') },
  { value: 'email', label: t('presales.survey.channel.email') },
  { value: 'sms', label: t('presales.survey.channel.sms') },
  { value: 'wechat', label: t('presales.survey.channel.wechat') },
])
const channelMap = computed(() => Object.fromEntries(channelOptions.value.map(c => [c.value, c.label])))
const channelLabel = v => channelMap.value[v] || v || '—'
const statusMap = computed(() => ({ draft: t('presales.opt.draft'), published: t('presales.survey.published'), closed: t('presales.opt.closed') }))
const statusLabel = v => statusMap.value[v] || v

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
    toast.success(t('presales.survey.saved'))
    showModal.value = false
    await loadAll()
  } catch (e) {
    toast.error(t('common.saveFailed'))
  } finally {
    saving.value = false
  }
}

async function publish(s) {
  try {
    const res = await api.post(`/surveys/${s.id}/publish`)
    toast.success(t('presales.survey.distributed', { channels: (s.channels || []).map(channelLabel).join(t('presales.survey.channelSeparator')) }))
    if (res.data?.data?.shareUrl) toast.info(t('presales.survey.shareLink', { url: res.data.data.shareUrl }))
    await loadAll()
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.survey.publishFailed'))
  }
}

async function remove(s) {
  if (!confirm(t('presales.survey.deleteConfirm', { title: s.title }))) return
  try {
    await api.delete(`/surveys/${s.id}`)
    toast.success(t('common.deleted'))
    await loadAll()
  } catch (e) {
    toast.error(t('common.deleteFailed'))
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
