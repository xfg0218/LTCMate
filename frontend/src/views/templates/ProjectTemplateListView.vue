<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('project.template.mgmtTitle') }}</h1>
        <p class="page-subtitle">{{ $t('project.template.mgmtSubtitle') }}</p>
      </div>
      <div class="page-actions">
        <input class="form-input search-input" v-model="search" :placeholder="$t('common.search')" style="width:200px" />
        <button class="btn btn-primary" v-perm="'project:edit'" @click="openTemplateModal()">{{ $t('project.template.create') }}</button>
      </div>
    </div>

    <div class="filter-row">
      <select class="form-input" v-model="filterType" style="width:180px">
        <option value="">{{ $t('common.all') }}</option>
        <option v-for="pt in projectTypes" :key="pt" :value="pt">{{ pt }}</option>
      </select>
    </div>

    <div v-if="loading" class="loading">{{ $t('common.loading') }}</div>

    <div v-else class="tpl-layout">
      <!-- 左：模板列表 -->
      <div class="tpl-list">
        <div
          v-for="tpl in filteredTemplates"
          :key="tpl.id"
          class="tpl-card"
          :class="{ active: selected && selected.id === tpl.id }"
          @click="selectTemplate(tpl.id)"
        >
          <div class="tpl-card-head">
            <span class="tpl-name">{{ tpl.name }}</span>
            <span v-if="tpl.isDefault" class="badge badge-info">{{ $t('common.default') }}</span>
          </div>
          <div class="tpl-meta">
            <span v-if="tpl.projectType" class="tpl-type">{{ tpl.projectType }}</span>
            <span class="tpl-counts">{{ $t('project.template.counts', { ms: tpl.milestoneCount || 0, task: tpl.taskCount || 0, risk: tpl.riskCheckCount || 0 }) }}</span>
          </div>
          <div class="tpl-actions" @click.stop>
            <button class="btn-ghost btn-sm" v-perm="'project:edit'" @click="openTemplateModal(tpl)">{{ $t('common.edit') }}</button>
            <button class="btn-ghost btn-sm" v-perm="'project:edit'" @click="deleteTemplate(tpl)">{{ $t('common.delete') }}</button>
          </div>
        </div>
        <div v-if="!filteredTemplates.length" class="empty-state">{{ $t('project.template.empty') }}</div>
      </div>

      <!-- 右：模板内容 -->
      <div class="tpl-detail">
        <div v-if="!selected" class="empty-state detail-empty">{{ $t('project.template.detail') }}</div>
        <template v-else>
          <div class="detail-section">
            <div class="section-header">
              <h3>{{ $t('project.template.milestones') }} ({{ detail.milestones.length }})</h3>
              <button class="btn btn-sm" v-perm="'project:edit'" @click="openItemModal('milestone')">+ {{ $t('project.template.addMilestone') }}</button>
            </div>
            <table class="table" v-if="detail.milestones.length">
              <thead><tr><th>{{ $t('project.template.mName') }}</th><th>{{ $t('project.template.offsetDays') }}</th><th>{{ $t('project.template.isCritical') }}</th><th></th></tr></thead>
              <tbody>
                <tr v-for="m in detail.milestones" :key="m.id">
                  <td>{{ m.name }}</td>
                  <td>{{ m.offsetDays }}</td>
                  <td>{{ m.isCritical ? '★' : '' }}</td>
                  <td class="row-actions">
                    <button class="btn-ghost btn-sm" v-perm="'project:edit'" @click="openItemModal('milestone', m)">✎</button>
                    <button class="btn-ghost btn-sm" v-perm="'project:edit'" @click="deleteItem('milestone', m)">✕</button>
                  </td>
                </tr>
              </tbody>
            </table>
            <div v-else class="empty-mini">{{ $t('project.milestone.empty') }}</div>
          </div>

          <div class="detail-section">
            <div class="section-header">
              <h3>{{ $t('project.template.tasks') }} ({{ detail.tasks.length }})</h3>
              <button class="btn btn-sm" v-perm="'project:edit'" @click="openItemModal('task')">+ {{ $t('project.template.addTask') }}</button>
            </div>
            <table class="table" v-if="detail.tasks.length">
              <thead><tr><th>{{ $t('project.template.tTitle') }}</th><th>{{ $t('project.template.milestoneRef') }}</th><th>{{ $t('project.template.offsetDays') }}</th><th>{{ $t('project.template.durationDays') }}</th><th>{{ $t('project.priority') }}</th><th></th></tr></thead>
              <tbody>
                <tr v-for="tk in detail.tasks" :key="tk.id">
                  <td>{{ tk.title }}</td>
                  <td>{{ milestoneName(tk.milestoneRef) }}</td>
                  <td>{{ tk.offsetDays }}</td>
                  <td>{{ tk.durationDays }}</td>
                  <td>{{ tk.priority }}</td>
                  <td class="row-actions">
                    <button class="btn-ghost btn-sm" v-perm="'project:edit'" @click="openItemModal('task', tk)">✎</button>
                    <button class="btn-ghost btn-sm" v-perm="'project:edit'" @click="deleteItem('task', tk)">✕</button>
                  </td>
                </tr>
              </tbody>
            </table>
            <div v-else class="empty-mini">{{ $t('project.task.empty') }}</div>
          </div>

          <div class="detail-section">
            <div class="section-header">
              <h3>{{ $t('project.template.riskChecks') }} ({{ detail.riskChecks.length }})</h3>
              <button class="btn btn-sm" v-perm="'project:edit'" @click="openItemModal('risk')">+ {{ $t('project.template.addRiskCheck') }}</button>
            </div>
            <table class="table" v-if="detail.riskChecks.length">
              <thead><tr><th>{{ $t('project.template.rTitle') }}</th><th>{{ $t('project.template.defaultLevel') }}</th><th>{{ $t('project.template.responseStrategy') }}</th><th></th></tr></thead>
              <tbody>
                <tr v-for="rc in detail.riskChecks" :key="rc.id">
                  <td>{{ rc.title }}</td>
                  <td>{{ rc.defaultLevel }}</td>
                  <td>{{ rc.responseStrategy || '-' }}</td>
                  <td class="row-actions">
                    <button class="btn-ghost btn-sm" v-perm="'project:edit'" @click="openItemModal('risk', rc)">✎</button>
                    <button class="btn-ghost btn-sm" v-perm="'project:edit'" @click="deleteItem('risk', rc)">✕</button>
                  </td>
                </tr>
              </tbody>
            </table>
            <div v-else class="empty-mini">{{ $t('project.template.empty') }}</div>
          </div>
        </template>
      </div>
    </div>

    <!-- 模板 modal -->
    <div v-if="showTplModal" class="modal-overlay" @click.self="showTplModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ tplEditing ? $t('project.template.edit') : $t('project.template.create') }}</h2><button class="btn-ghost" @click="showTplModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('project.template.name') }} *</label><input class="form-input" v-model="tplForm.name" /></div>
          <div class="form-grid2">
            <div class="form-group"><label>{{ $t('project.template.projectType') }}</label>
              <input class="form-input" v-model="tplForm.projectType" list="tpl-project-types" placeholder="implementation" />
              <datalist id="tpl-project-types"><option v-for="pt in projectTypes" :key="pt" :value="pt" /></datalist>
            </div>
            <div class="form-group"><label>{{ $t('common.status') }}</label>
              <select class="form-input" v-model="tplForm.status">
                <option value="active">{{ $t('project.template.statusActive') }}</option>
                <option value="archived">{{ $t('project.template.statusInactive') }}</option>
              </select>
            </div>
          </div>
          <div class="form-group"><label>{{ $t('project.template.description') }}</label><textarea class="form-input" v-model="tplForm.description" rows="3"></textarea></div>
          <div class="form-group"><label class="checkbox-label"><input type="checkbox" v-model="tplForm.isDefault" /> {{ $t('project.template.isDefault') }}</label></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showTplModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="saveTemplate">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 子项 modal -->
    <div v-if="showItemModal" class="modal-overlay" @click.self="showItemModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ itemTitle }}</h2><button class="btn-ghost" @click="showItemModal = false">✕</button></div>
        <div class="modal-body">
          <!-- milestone -->
          <template v-if="itemType === 'milestone'">
            <div class="form-group"><label>{{ $t('project.template.mName') }} *</label><input class="form-input" v-model="itemForm.name" /></div>
            <div class="form-grid2">
              <div class="form-group"><label>{{ $t('project.template.offsetDays') }}</label><input class="form-input" type="number" v-model.number="itemForm.offsetDays" /></div>
              <div class="form-group"><label>{{ $t('project.template.sortOrder') }}</label><input class="form-input" type="number" v-model.number="itemForm.sortOrder" /></div>
            </div>
            <div class="form-group"><label>{{ $t('project.common.description') }}</label><textarea class="form-input" v-model="itemForm.description" rows="2"></textarea></div>
            <div class="form-group"><label class="checkbox-label"><input type="checkbox" v-model="itemForm.isCritical" /> {{ $t('project.template.isCritical') }}</label></div>
          </template>
          <!-- task -->
          <template v-else-if="itemType === 'task'">
            <div class="form-group"><label>{{ $t('project.template.tTitle') }} *</label><input class="form-input" v-model="itemForm.title" /></div>
            <div class="form-grid2">
              <div class="form-group"><label>{{ $t('project.template.milestoneRef') }}</label>
                <select class="form-input" v-model="itemForm.milestoneRef">
                  <option value="">{{ $t('project.template.noMilestoneRef') }}</option>
                  <option v-for="m in detail.milestones" :key="m.id" :value="m.id">{{ m.name }}</option>
                </select>
              </div>
              <div class="form-group"><label>{{ $t('project.priority') }}</label>
                <select class="form-input" v-model="itemForm.priority">
                  <option value="high">{{ $t('project.priority_high') }}</option>
                  <option value="medium">{{ $t('project.priority_medium') }}</option>
                  <option value="low">{{ $t('project.priority_low') }}</option>
                </select>
              </div>
            </div>
            <div class="form-grid2">
              <div class="form-group"><label>{{ $t('project.template.offsetDays') }}</label><input class="form-input" type="number" v-model.number="itemForm.offsetDays" /></div>
              <div class="form-group"><label>{{ $t('project.template.durationDays') }}</label><input class="form-input" type="number" v-model.number="itemForm.durationDays" /></div>
            </div>
            <div class="form-group"><label>{{ $t('project.common.description') }}</label><textarea class="form-input" v-model="itemForm.description" rows="2"></textarea></div>
          </template>
          <!-- risk -->
          <template v-else>
            <div class="form-group"><label>{{ $t('project.template.rTitle') }} *</label><input class="form-input" v-model="itemForm.title" /></div>
            <div class="form-grid2">
              <div class="form-group"><label>{{ $t('project.template.defaultLevel') }}</label>
                <select class="form-input" v-model="itemForm.defaultLevel">
                  <option value="low">{{ $t('project.priority_low') }}</option>
                  <option value="medium">{{ $t('project.priority_medium') }}</option>
                  <option value="high">{{ $t('project.priority_high') }}</option>
                  <option value="critical">critical</option>
                </select>
              </div>
              <div class="form-group"><label>{{ $t('project.template.responseStrategy') }}</label>
                <select class="form-input" v-model="itemForm.responseStrategy">
                  <option value="avoid">avoid</option>
                  <option value="mitigate">mitigate</option>
                  <option value="transfer">transfer</option>
                  <option value="accept">accept</option>
                </select>
              </div>
            </div>
            <div class="form-group"><label>{{ $t('project.template.riskCategory') }}</label><input class="form-input" v-model="itemForm.riskCategory" /></div>
            <div class="form-group"><label>{{ $t('project.common.description') }}</label><textarea class="form-input" v-model="itemForm.description" rows="2"></textarea></div>
          </template>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showItemModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="saveItem">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()

const templates = ref([])
const loading = ref(false)
const search = ref('')
const filterType = ref('')
const selected = ref(null)
const detail = ref({ milestones: [], tasks: [], riskChecks: [] })

const projectTypes = computed(() => {
  const set = new Set()
  templates.value.forEach(tp => { if (tp.projectType) set.add(tp.projectType) })
  ;['implementation', 'consulting', 'maintenance', 'integration'].forEach(p => set.add(p))
  return Array.from(set)
})

const filteredTemplates = computed(() => {
  let list = templates.value
  if (filterType.value) list = list.filter(tp => tp.projectType === filterType.value)
  if (search.value) list = list.filter(tp => tp.name.includes(search.value) || (tp.description || '').includes(search.value))
  return list
})

function unwrap(r) { return r.data?.data }

async function load() {
  templates.value = unwrap(await api.get('/project-templates')) || []
}

async function selectTemplate(id) {
  const d = unwrap(await api.get(`/project-templates/${id}`))
  if (!d) return
  selected.value = d.template
  detail.value = { milestones: d.milestones || [], tasks: d.tasks || [], riskChecks: d.riskChecks || [] }
}

function milestoneName(ref) {
  if (!ref) return t('project.template.noMilestoneRef')
  const m = detail.value.milestones.find(x => x.id === ref)
  return m ? m.name : t('project.template.noneRef')
}

// ── 模板 CRUD ──
const showTplModal = ref(false)
const tplEditing = ref(false)
const tplForm = ref({})

function openTemplateModal(tpl) {
  tplEditing.value = !!tpl
  tplForm.value = tpl ? { ...tpl } : { name: '', projectType: '', description: '', status: 'active', isDefault: false }
  showTplModal.value = true
}

async function saveTemplate() {
  if (!tplForm.value.name) { toast.error(t('project.template.name')); return }
  if (tplEditing.value) {
    await api.put(`/project-templates/${tplForm.value.id}`, tplForm.value)
  } else {
    await api.post('/project-templates', tplForm.value)
  }
  showTplModal.value = false
  toast.success(t('common.saveSuccess'))
  await load()
}

async function deleteTemplate(tpl) {
  if (!confirm(t('common.confirmDelete'))) return
  await api.delete(`/project-templates/${tpl.id}`)
  if (selected.value && selected.value.id === tpl.id) { selected.value = null; detail.value = { milestones: [], tasks: [], riskChecks: [] } }
  toast.success(t('common.deleteSuccess'))
  await load()
}

// ── 子项 CRUD ──
const showItemModal = ref(false)
const itemType = ref('milestone')
const itemEditing = ref(false)
const itemForm = ref({})

const itemTitle = computed(() => {
  const base = { milestone: t('project.template.addMilestone'), task: t('project.template.addTask'), risk: t('project.template.addRiskCheck') }[itemType.value]
  return itemEditing.value ? t('common.edit') : base
})

function openItemModal(type, item) {
  itemType.value = type
  itemEditing.value = !!item
  if (item) {
    itemForm.value = { ...item }
  } else if (type === 'milestone') {
    itemForm.value = { name: '', offsetDays: 0, sortOrder: 0, description: '', isCritical: false }
  } else if (type === 'task') {
    itemForm.value = { title: '', milestoneRef: '', priority: 'medium', offsetDays: 0, durationDays: 1, description: '' }
  } else {
    itemForm.value = { title: '', defaultLevel: 'medium', responseStrategy: 'mitigate', riskCategory: '', description: '' }
  }
  showItemModal.value = true
}

function itemEndpoints(type) {
  return {
    milestone: { base: `/project-templates/${selected.value.id}/milestones`, one: id => `/template-milestones/${id}` },
    task: { base: `/project-templates/${selected.value.id}/tasks`, one: id => `/template-tasks/${id}` },
    risk: { base: `/project-templates/${selected.value.id}/risk-checks`, one: id => `/template-risk-checks/${id}` },
  }[type]
}

async function saveItem() {
  const f = itemForm.value
  const need = itemType.value === 'milestone' ? f.name : f.title
  if (!need) { toast.error(itemType.value === 'milestone' ? t('project.template.mName') : t('project.template.rTitle')); return }
  const ep = itemEndpoints(itemType.value)
  if (itemEditing.value) await api.put(ep.one(f.id), f)
  else await api.post(ep.base, f)
  showItemModal.value = false
  toast.success(t('common.saveSuccess'))
  await selectTemplate(selected.value.id)
  await load()
}

async function deleteItem(type, item) {
  if (!confirm(t('common.confirmDelete'))) return
  await api.delete(itemEndpoints(type).one(item.id))
  toast.success(t('common.deleteSuccess'))
  await selectTemplate(selected.value.id)
  await load()
}

onMounted(async () => { loading.value = true; await load(); loading.value = false })
</script>

<style scoped>
.search-input { margin-right: 8px; }
.filter-row { margin-bottom: 16px; }
.loading { text-align: center; padding: 60px; color: var(--text-tertiary); }
.tpl-layout { display: grid; grid-template-columns: 340px 1fr; gap: 20px; align-items: start; }
.tpl-list { display: flex; flex-direction: column; gap: 12px; }
.tpl-card { padding: 14px 16px; background: var(--bg-card); border: 1px solid var(--border-color); border-radius: 12px; cursor: pointer; transition: box-shadow 0.2s, border-color 0.2s; }
.tpl-card:hover { box-shadow: 0 2px 12px rgba(0,0,0,0.06); }
.tpl-card.active { border-color: var(--color-primary, #4f7cff); box-shadow: 0 0 0 1px var(--color-primary, #4f7cff) inset; }
.tpl-card-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.tpl-name { font-weight: 600; font-size: 14px; }
.tpl-meta { display: flex; flex-direction: column; gap: 4px; margin: 6px 0; }
.tpl-type { font-size: 11px; color: var(--text-tertiary); font-family: var(--font-mono); }
.tpl-counts { font-size: 12px; color: var(--text-secondary); }
.tpl-actions { display: flex; gap: 6px; }
.tpl-detail { background: var(--bg-card); border: 1px solid var(--border-color); border-radius: 12px; padding: 16px 20px; min-height: 300px; }
.detail-section { margin-bottom: 24px; }
.detail-section:last-child { margin-bottom: 0; }
.section-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 10px; }
.section-header h3 { font-size: 14px; font-weight: 600; margin: 0; }
.row-actions { display: flex; gap: 4px; justify-content: flex-end; }
.empty-state { text-align: center; color: var(--text-tertiary); padding: 40px; }
.detail-empty { padding: 120px 40px; }
.empty-mini { text-align: center; color: var(--text-tertiary); padding: 16px; font-size: 13px; }
.form-grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.checkbox-label { display: flex; align-items: center; gap: 8px; font-weight: 400; }
</style>
