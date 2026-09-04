<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('documentTemplate.title') }}</h1>
        <p class="page-subtitle">{{ $t('documentTemplate.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <input class="form-input search-input" v-model="search" :placeholder="$t('common.search')" style="width:200px" />
        <button class="btn btn-primary" @click="openCreate">{{ $t('common.create') }}</button>
      </div>
    </div>

    <div class="filter-row">
      <select class="form-input" v-model="filterCategory" style="width:150px">
        <option value="">全部类型</option>
        <option value="proposal">项目建议书</option>
        <option value="plan">项目计划</option>
        <option value="report">报告模板</option>
        <option value="checklist">检查清单</option>
        <option value="presentation">演示文稿</option>
        <option value="other">其他</option>
      </select>
    </div>

    <div v-if="loading" class="loading">加载中...</div>

    <div v-else class="template-grid">
      <div v-for="t in filteredTemplates" :key="t.id" class="template-card">
        <div class="template-icon">{{ iconFor(t.category) }}</div>
        <div class="template-body">
          <div class="template-name">{{ t.name }}</div>
          <div class="template-meta">{{ t.category }} | v{{ t.version || 1 }}</div>
          <div class="template-desc">{{ (t.description || '').slice(0, 80) }}</div>
        </div>
        <div class="template-actions">
          <button class="btn-ghost btn-sm" @click="openEdit(t)">{{ $t('common.edit') }}</button>
          <button class="btn-ghost btn-sm" @click="handleDelete(t.id)">{{ $t('common.delete') }}</button>
        </div>
      </div>
      <div v-if="!filteredTemplates.length" class="empty-state">暂无模板</div>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ editing ? '编辑模板' : '新建模板' }}</h2><button class="btn-ghost" @click="showModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>模板名称 *</label><input class="form-input" v-model="form.name" /></div>
          <div class="form-grid2">
            <div class="form-group"><label>分类</label>
              <select class="form-input" v-model="form.category">
                <option value="proposal">项目建议书</option><option value="plan">项目计划</option><option value="report">报告模板</option>
                <option value="checklist">检查清单</option><option value="presentation">演示文稿</option><option value="other">其他</option>
              </select>
            </div>
            <div class="form-group"><label>版本</label><input class="form-input" type="number" v-model="form.version" /></div>
          </div>
          <div class="form-group"><label>描述</label><textarea class="form-input" v-model="form.description" rows="3"></textarea></div>
          <div class="form-group"><label>模板内容</label><textarea class="form-input" v-model="form.content" rows="5" placeholder="支持Markdown格式..."></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showModal = false">取消</button>
          <button class="btn btn-primary" @click="handleSave">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useDataStore } from '@/stores/data'

const store = useDataStore()
const templates = ref([])
const loading = ref(false)
const search = ref('')
const filterCategory = ref('')
const showModal = ref(false)
const editing = ref(false)
const form = ref({})

const filteredTemplates = computed(() => {
  let list = templates.value
  if (filterCategory.value) list = list.filter(t => t.category === filterCategory.value)
  if (search.value) list = list.filter(t => t.name.includes(search.value) || (t.description||'').includes(search.value))
  return list
})

function iconFor(c) {
  return { proposal: '📋', plan: '📊', report: '📈', checklist: '✅', presentation: '🖥️' }[c] || '📄'
}

function openCreate() { editing.value = false; form.value = { category: 'report', version: 1 }; showModal.value = true }
function openEdit(t) { editing.value = true; form.value = { ...t }; showModal.value = true }

async function handleSave() {
  if (!form.value.name) return
  if (editing.value) await store.updateDocumentTemplate(form.value.id, form.value)
  else await store.createDocumentTemplate(form.value)
  showModal.value = false
  await load()
}

async function handleDelete(id) {
  if (!confirm('确认删除？')) return
  await store.deleteDocumentTemplate(id)
  await load()
}

async function load() { templates.value = await store.fetchDocumentTemplates() }

onMounted(async () => { loading.value = true; await load(); loading.value = false })
</script>

<style scoped>
.template-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(320px, 1fr)); gap: 16px; }
.template-card { display: flex; gap: 12px; padding: 16px; background: var(--bg-card); border: 1px solid var(--border-color); border-radius: 12px; transition: box-shadow 0.2s; }
.template-card:hover { box-shadow: 0 2px 12px rgba(0,0,0,0.06); }
.template-icon { font-size: 28px; width: 48px; height: 48px; display: flex; align-items: center; justify-content: center; background: var(--bg-secondary); border-radius: 10px; flex-shrink: 0; }
.template-body { flex: 1; min-width: 0; }
.template-name { font-weight: 600; font-size: 14px; margin-bottom: 4px; }
.template-meta { font-size: 11px; color: var(--text-tertiary); margin-bottom: 4px; }
.template-desc { font-size: 12px; color: var(--text-secondary); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.template-actions { display: flex; flex-direction: column; gap: 4px; flex-shrink: 0; }
.form-grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.search-input { margin-right: 8px; }
.filter-row { margin-bottom: 16px; }
.loading { text-align: center; padding: 60px; color: var(--text-tertiary); }
.empty-state { text-align: center; color: var(--text-tertiary); padding: 40px; grid-column: 1/-1; }
</style>
