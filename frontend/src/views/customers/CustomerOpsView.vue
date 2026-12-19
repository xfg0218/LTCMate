<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('customerOps.title') }}</h1>
        <p class="page-subtitle">{{ $t('customerOps.subtitle') }}</p>
      </div>
    </div>

    <div class="customer-filters" style="margin-bottom:16px;">
      <div class="filter-chip" :class="{ active: tab === 'industry' }" @click="tab = 'industry'">{{ $t('customerOps.tabIndustry') }}</div>
      <div class="filter-chip" :class="{ active: tab === 'tags' }" @click="tab = 'tags'">{{ $t('customerOps.tabTags') }}</div>
    </div>

    <!-- 行业树 -->
    <div v-if="tab === 'industry'">
      <div style="margin-bottom:12px;">
        <button class="btn btn-primary btn-sm" v-perm="'customer:edit'" @click="openNode(null)">+ {{ $t('customerOps.addRootIndustry') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('customerOps.colIndustryName') }}</th><th>{{ $t('customerOps.colCode') }}</th><th>{{ $t('customerOps.colCustomerCount') }}</th><th></th></tr></thead>
          <tbody>
            <template v-for="n in roots" :key="n.id">
              <tr>
                <td style="font-weight:600;">{{ n.name }}</td>
                <td><code>{{ n.code }}</code></td>
                <td>{{ n.customerCount }}</td>
                <td style="white-space:nowrap;">
                  <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="openNode(n)">+ {{ $t('customerOps.addSubIndustry') }}</button>
                  <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="renameNode(n)">{{ $t('customerOps.rename') }}</button>
                  <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="deleteNode(n)">✕</button>
                </td>
              </tr>
              <tr v-for="ch in children(n.id)" :key="ch.id">
                <td style="padding-left:36px;color:var(--text-secondary)">{{ ch.name }}</td>
                <td><code>{{ ch.code }}</code></td>
                <td>{{ ch.customerCount }}</td>
                <td>
                  <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="renameNode(ch)">{{ $t('customerOps.rename') }}</button>
                  <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="deleteNode(ch)">✕</button>
                </td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>
    </div>

    <!-- 标签 -->
    <div v-if="tab === 'tags'">
      <div style="margin-bottom:12px;">
        <button class="btn btn-primary btn-sm" v-perm="'customer:edit'" @click="openTag(null)">+ {{ $t('customerOps.newTag') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('customerOps.colTag') }}</th><th>{{ $t('customerOps.colCategory') }}</th><th>{{ $t('customerOps.description') }}</th><th>{{ $t('customerOps.colUseCount') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-if="tags.length === 0"><td colspan="5" style="text-align:center;padding:32px;color:var(--text-tertiary)">{{ $t('customerOps.noTags') }}</td></tr>
            <tr v-for="tg in tags" :key="tg.id">
              <td><span class="badge" :style="{ background: tg.color + '22', color: tg.color, border: `1px solid ${tg.color}` }">{{ tg.name }}</span></td>
              <td>{{ catLabel(tg.category) }}</td>
              <td style="color:var(--text-secondary);font-size:13px;">{{ tg.description || '—' }}</td>
              <td>{{ tg.useCount }}</td>
              <td style="white-space:nowrap;">
                <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="openTag(tg)">{{ $t('common.edit') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="deleteTag(tg)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- 行业节点弹窗 -->
    <Teleport to="body">
      <div v-if="showNode" class="modal-overlay" @click.self="showNode = false">
        <div class="modal" style="width:440px;">
          <div class="modal-header"><h3>{{ $t('customerOps.nodeModalTitle') }}</h3><button class="btn-ghost btn-icon" @click="showNode = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('common.name') }} *</label><input class="form-input" v-model="nodeForm.name" /></div>
            <div class="form-group"><label class="form-label">{{ $t('customerOps.colCode') }}</label><input class="form-input" v-model="nodeForm.code" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showNode = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveNode" :disabled="!nodeForm.name">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 标签弹窗 -->
    <Teleport to="body">
      <div v-if="showTag" class="modal-overlay" @click.self="showTag = false">
        <div class="modal" style="width:460px;">
          <div class="modal-header"><h3>{{ tagForm.id ? $t('customerOps.editTag') : $t('customerOps.newTag') }}</h3><button class="btn-ghost btn-icon" @click="showTag = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('common.name') }} *</label><input class="form-input" v-model="tagForm.name" /></div>
              <div class="form-group"><label class="form-label">{{ $t('customerOps.color') }}</label><input class="form-input" type="color" v-model="tagForm.color" style="height:38px;" /></div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customerOps.colCategory') }}</label>
              <select class="form-input" v-model="tagForm.category">
                <option value="customer">{{ $t('customerOps.categories.customer') }}</option><option value="lead">{{ $t('customerOps.categories.lead') }}</option><option value="opportunity">{{ $t('customerOps.categories.opportunity') }}</option>
              </select>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('customerOps.description') }}</label><input class="form-input" v-model="tagForm.description" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showTag = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveTag" :disabled="!tagForm.name">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()
const tab = ref('industry')
const nodes = ref([])
const tags = ref([])
const showNode = ref(false)
const nodeForm = reactive({ parentId: '', name: '', code: '' })
const showTag = ref(false)
const tagForm = reactive({ id: '', name: '', color: '#6366f1', category: 'customer', description: '' })

const roots = computed(() => nodes.value.filter((n) => !n.parentId))
const children = (id) => nodes.value.filter((n) => n.parentId === id)

const catLabel = (c) => ({
  customer: t('customerOps.categories.customer'),
  lead: t('customerOps.categories.lead'),
  opportunity: t('customerOps.categories.opportunity'),
}[c] || c)

async function loadTree() {
  try {
    const res = await api.get('/industry-tree')
    nodes.value = res.data?.data || []
  } catch (e) { toast.error(t('customerOps.loadTreeFailed')) }
}
async function loadTags() {
  try {
    const res = await api.get('/tags')
    tags.value = res.data?.data || []
  } catch (e) { toast.error(t('customerOps.loadTagsFailed')) }
}
function openNode(parent) {
  Object.assign(nodeForm, { parentId: parent?.id || '', name: '', code: '' })
  showNode.value = true
}
async function saveNode() {
  try {
    await api.post('/industry-tree', { parentId: nodeForm.parentId, name: nodeForm.name, code: nodeForm.code })
    toast.success(t('customerOps.industryAdded'))
    showNode.value = false
    await loadTree()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) }
}
async function renameNode(n) {
  const name = prompt(t('customerOps.newNamePrompt'), n.name)
  if (!name || name === n.name) return
  try { await api.put(`/industry-tree/${n.id}`, { name }); await loadTree() }
  catch (e) { toast.error(t('customerOps.renameFailed')) }
}
async function deleteNode(n) {
  if (!confirm(t('customerOps.deleteIndustryConfirm', { name: n.name }))) return
  try { await api.delete(`/industry-tree/${n.id}`); toast.success(t('common.deleted')); await loadTree() }
  catch (e) { toast.error(e.response?.data?.message || t('common.deleteFailed')) }
}
function openTag(tag) {
  Object.assign(tagForm, tag
    ? { id: tag.id, name: tag.name, color: tag.color, category: tag.category, description: tag.description }
    : { id: '', name: '', color: '#6366f1', category: 'customer', description: '' })
  showTag.value = true
}
async function saveTag() {
  try {
    if (tagForm.id) await api.put(`/tags/${tagForm.id}`, { name: tagForm.name, color: tagForm.color, category: tagForm.category, description: tagForm.description })
    else await api.post('/tags', { name: tagForm.name, color: tagForm.color, category: tagForm.category, description: tagForm.description })
    toast.success(t('customerOps.tagSaved'))
    showTag.value = false
    await loadTags()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) }
}
async function deleteTag(tag) {
  if (!confirm(t('customerOps.deleteTagConfirm', { name: tag.name }))) return
  try { await api.delete(`/tags/${tag.id}`); toast.success(t('common.deleted')); await loadTags() }
  catch (e) { toast.error(t('common.deleteFailed')) }
}
onMounted(() => { loadTree(); loadTags() })
</script>
