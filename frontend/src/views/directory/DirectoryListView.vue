<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="▦"
      title="名录管理"
      desc="行业协会 / 政府资源 / 行业报告名录,条目可一键转为销售线索"
      :stats="dirStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreateDir">+ 新建名录</button>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
      <div class="aq-toolbar">
        <div class="aq-chip" :class="{ active: catFilter === '' }" @click="catFilter = ''">全部</div>
        <div class="aq-chip" :class="{ active: catFilter === 'association' }" @click="catFilter = 'association'">行业协会</div>
        <div class="aq-chip" :class="{ active: catFilter === 'government' }" @click="catFilter = 'government'">政府资源</div>
        <div class="aq-chip" :class="{ active: catFilter === 'report' }" @click="catFilter = 'report'">行业报告</div>
        <div class="aq-chip" :class="{ active: catFilter === 'other' }" @click="catFilter = 'other'">其他</div>
      </div>

      <div class="aq-count">共 {{ filteredDirs.length }} 个名录</div>
      <EmptyState v-if="filteredDirs.length === 0" icon="▦" title="暂无名录"
        description="点击右上角「新建名录」创建第一个名录" />
      <div v-else class="aq-grid">
        <div v-for="d in filteredDirs" :key="d.id" class="aq-card" :data-tone="catTone(d.category)">
          <div class="aq-card-head">
            <div class="aq-card-title"><a @click.prevent="openEntries(d)">{{ d.name }}</a></div>
            <div class="aq-card-badges">
              <span class="badge badge-neutral">{{ catLabel(d.category) }}</span>
              <span v-if="d.convertedCount > 0" class="badge badge-success">已转 {{ d.convertedCount }}</span>
            </div>
          </div>
          <div v-if="d.description" class="aq-card-sub">{{ d.description }}</div>
          <div class="aq-card-meta">
            <div class="aq-meta"><div class="aq-meta-label">来源</div><div class="aq-meta-value">{{ d.source || '—' }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">条目数</div><div class="aq-meta-value">{{ d.entryCount }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">已转线索</div><div class="aq-meta-value" :class="{ positive: d.convertedCount > 0 }">{{ d.convertedCount || 0 }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">创建人</div><div class="aq-meta-value">{{ d.createdBy || '—' }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">创建时间</div><div class="aq-meta-value">{{ d.createdAt }}</div></div>
          </div>
          <div class="aq-card-foot">
            <div class="aq-card-info"></div>
            <div class="aq-card-actions">
              <button class="btn-ghost btn-sm btn-action" @click="openEntries(d)">条目</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openEditDir(d)">编辑</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="handleDeleteDir(d)">✕</button>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- 名录新建/编辑 -->
    <Teleport to="body">
      <div v-if="showDirModal" class="modal-overlay" @click.self="showDirModal = false">
        <div class="modal" style="width:520px;">
          <div class="modal-header">
            <h3>{{ editingDir ? '编辑名录' : '新建名录' }}</h3>
            <button class="btn-ghost btn-icon" @click="showDirModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">名录名称 *</label>
              <input class="form-input" v-model="dirForm.name" placeholder="如：广东省智能制造产业协会名录" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">分类</label>
                <select class="form-input" v-model="dirForm.category">
                  <option value="association">行业协会</option>
                  <option value="government">政府资源</option>
                  <option value="report">行业报告</option>
                  <option value="other">其他</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">来源</label>
                <input class="form-input" v-model="dirForm.source" placeholder="网站/文件/购买渠道" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">描述</label>
              <textarea class="form-input" v-model="dirForm.description" rows="2" placeholder="名录用途说明"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showDirModal = false">取消</button>
            <button class="btn btn-primary" @click="handleSaveDir" :disabled="!dirForm.name || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 条目管理 -->
    <Teleport to="body">
      <div v-if="showEntries" class="modal-overlay" @click.self="showEntries = false">
        <div class="modal" style="width:920px;max-width:94vw;">
          <div class="modal-header">
            <h3>{{ currentDir?.name }} — 条目管理</h3>
            <div style="display:flex;gap:8px;align-items:center;">
              <button class="btn btn-outline btn-sm" v-perm="'lead:edit'" @click="showImport = true">📄 批量导入</button>
              <button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openCreateEntry">+ 新增条目</button>
              <button class="btn-ghost btn-icon" @click="showEntries = false">✕</button>
            </div>
          </div>
          <div class="modal-body" style="max-height:64vh;overflow:auto;">
            <div v-if="entriesLoading" style="text-align:center;padding:24px;color:var(--text-tertiary)">加载中...</div>
            <table v-else class="table">
              <thead>
                <tr>
                  <th>单位名称</th>
                  <th>联系人</th>
                  <th>电话</th>
                  <th>区域/行业</th>
                  <th>备注</th>
                  <th></th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="entries.length === 0">
                  <td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">暂无条目</td>
                </tr>
                <tr v-for="e in entries" :key="e.id">
                  <td>{{ e.companyName }}</td>
                  <td>{{ e.contactName || '—' }}</td>
                  <td>{{ e.phone || '—' }}<div v-if="e.email" style="font-size:12px;color:var(--text-tertiary)">{{ e.email }}</div></td>
                  <td>{{ [e.region, e.industry].filter(Boolean).join(' / ') || '—' }}</td>
                  <td style="max-width:160px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" :title="e.remark">{{ e.remark || '—' }}</td>
                  <td style="white-space:nowrap;">
                    <span v-if="e.convertedLeadId" class="badge badge-success">已转线索</span>
                    <button v-else class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="handleToLead(e)">转线索</button>
                    <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="handleDeleteEntry(e)">✕</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 新增条目 -->
    <Teleport to="body">
      <div v-if="showEntryModal" class="modal-overlay" @click.self="showEntryModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header">
            <h3>新增条目</h3>
            <button class="btn-ghost btn-icon" @click="showEntryModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">单位名称 *</label>
              <input class="form-input" v-model="entryForm.companyName" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">联系人</label>
                <input class="form-input" v-model="entryForm.contactName" />
              </div>
              <div class="form-group">
                <label class="form-label">电话</label>
                <input class="form-input" v-model="entryForm.phone" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">邮箱</label>
                <input class="form-input" v-model="entryForm.email" />
              </div>
              <div class="form-group">
                <label class="form-label">区域</label>
                <input class="form-input" v-model="entryForm.region" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">行业</label>
                <input class="form-input" v-model="entryForm.industry" />
              </div>
              <div class="form-group">
                <label class="form-label">备注</label>
                <input class="form-input" v-model="entryForm.remark" />
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showEntryModal = false">取消</button>
            <button class="btn btn-primary" @click="handleSaveEntry" :disabled="!entryForm.companyName || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 批量导入 -->
    <Teleport to="body">
      <div v-if="showImport" class="modal-overlay" @click.self="showImport = false">
        <div class="modal" style="width:640px;">
          <div class="modal-header">
            <h3>批量导入条目</h3>
            <button class="btn-ghost btn-icon" @click="showImport = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin-bottom:8px;color:var(--text-secondary);font-size:13px;">
              选择 CSV 文件或直接粘贴内容，列顺序：单位名称, 联系人, 电话, 邮箱, 区域, 行业, 备注（首行为表头时自动跳过）
            </p>
            <input type="file" accept=".csv,text/csv" @change="onFilePick" style="margin-bottom:8px;" />
            <textarea class="form-input" v-model="importText" rows="8" placeholder="单位名称,联系人,电话,邮箱,区域,行业,备注"></textarea>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showImport = false">取消</button>
            <button class="btn btn-primary" @click="handleImport" :disabled="!importText.trim() || saving">{{ saving ? '...' : '导入' }}</button>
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
const loading = ref(true)
const saving = ref(false)
const dirs = ref([])
const catFilter = ref('')
const showDirModal = ref(false)
const editingDir = ref(null)

// 名录总览 KPI
const dirStats = computed(() => {
  const ds = dirs.value
  const entries = ds.reduce((s, d) => s + (Number(d.entryCount) || 0), 0)
  const byCat = c => ds.filter(d => d.category === c).length
  return [
    { label: '名录总量', value: ds.length, tone: 'primary' },
    { label: '条目总数', value: entries, hint: `平均 ${ds.length ? Math.round(entries / ds.length) : 0} 条/名录` },
    { label: '协会/政府', value: `${byCat('association')}/${byCat('government')}`, hint: `报告 ${byCat('report')} · 其他 ${byCat('other')}` },
    { label: '待转化入口', value: '名录 → 线索', hint: '点名录名查看条目并可转线索', tone: 'accent' },
  ]
})
const dirForm = reactive({ name: '', category: 'association', source: '', description: '' })

const showEntries = ref(false)
const currentDir = ref(null)
const entries = ref([])
const entriesLoading = ref(false)
const showEntryModal = ref(false)
const entryForm = reactive({ companyName: '', contactName: '', phone: '', email: '', region: '', industry: '', remark: '' })
const showImport = ref(false)
const importText = ref('')

const catLabel = (c) => ({ association: '行业协会', government: '政府资源', report: '行业报告', other: '其他' }[c] || c)
const catTone = (c) => ({ association: 'primary', government: 'info', report: 'warning', other: 'neutral' }[c] || 'neutral')

const filteredDirs = computed(() => catFilter.value ? dirs.value.filter(d => d.category === catFilter.value) : dirs.value)

async function load() {
  loading.value = true
  try {
    const res = await api.get('/resource-directories')
    dirs.value = res.data?.data || []
  } catch (e) {
    toast.error('加载名录失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)

function openCreateDir() {
  editingDir.value = null
  Object.assign(dirForm, { name: '', category: 'association', source: '', description: '' })
  showDirModal.value = true
}

function openEditDir(d) {
  editingDir.value = d
  Object.assign(dirForm, { name: d.name, category: d.category, source: d.source, description: d.description })
  showDirModal.value = true
}

async function handleSaveDir() {
  saving.value = true
  try {
    if (editingDir.value) {
      await api.put(`/resource-directories/${editingDir.value.id}`, { ...dirForm })
      toast.success('名录已更新')
    } else {
      await api.post('/resource-directories', { ...dirForm })
      toast.success('名录已创建')
    }
    showDirModal.value = false
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function handleDeleteDir(d) {
  if (!confirm(`确认删除名录「${d.name}」？其下 ${d.entryCount} 条目将一并删除。`)) return
  try {
    await api.delete(`/resource-directories/${d.id}`)
    toast.success('名录已删除')
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || '删除失败')
  }
}

async function openEntries(d) {
  currentDir.value = d
  showEntries.value = true
  entriesLoading.value = true
  try {
    const res = await api.get(`/resource-directories/${d.id}/entries`)
    entries.value = res.data?.data || []
  } catch (e) {
    toast.error('加载条目失败')
  } finally {
    entriesLoading.value = false
  }
}

function openCreateEntry() {
  Object.assign(entryForm, { companyName: '', contactName: '', phone: '', email: '', region: '', industry: '', remark: '' })
  showEntryModal.value = true
}

async function handleSaveEntry() {
  saving.value = true
  try {
    await api.post(`/resource-directories/${currentDir.value.id}/entries`, { ...entryForm })
    toast.success('条目已添加')
    showEntryModal.value = false
    await openEntries(currentDir.value)
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

function onFilePick(ev) {
  const file = ev.target.files?.[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = () => { importText.value = String(reader.result || '') }
  reader.readAsText(file, 'utf-8')
}

function parseCsvRows(text) {
  return text.split(/\r?\n/).map(line => line.trim()).filter(Boolean).map(line => {
    const cols = []
    let cur = '', inQ = false
    for (let i = 0; i < line.length; i++) {
      const ch = line[i]
      if (ch === '"') {
        if (inQ && line[i + 1] === '"') { cur += '"'; i++ } else inQ = !inQ
      } else if (ch === ',' && !inQ) {
        cols.push(cur.trim()); cur = ''
      } else cur += ch
    }
    cols.push(cur.trim())
    return cols
  })
}

async function handleImport() {
  let rows = parseCsvRows(importText.value)
  if (rows.length === 0) return
  const head = rows[0].join(',')
  if (/单位|公司|名称|联系人/.test(head) && rows.length > 1) rows = rows.slice(1)
  saving.value = true
  try {
    const res = await api.post(`/resource-directories/${currentDir.value.id}/entries/import`, { rows })
    const r = res.data?.data || {}
    toast.success(`导入完成：成功 ${r.imported || 0} 条${r.failed ? `，失败 ${r.failed} 条` : ''}`)
    showImport.value = false
    importText.value = ''
    await openEntries(currentDir.value)
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || '导入失败')
  } finally {
    saving.value = false
  }
}

async function handleToLead(e) {
  try {
    await api.post(`/directory-entries/${e.id}/to-lead`)
    toast.success(`「${e.companyName}」已转为线索`)
    await openEntries(currentDir.value)
    await load()
  } catch (err) {
    toast.error(err.response?.data?.message || '转线索失败')
  }
}

async function handleDeleteEntry(e) {
  if (!confirm(`确认删除条目「${e.companyName}」？`)) return
  try {
    await api.delete(`/directory-entries/${e.id}`)
    toast.success('条目已删除')
    await openEntries(currentDir.value)
    await load()
  } catch (err) {
    toast.error(err.response?.data?.message || '删除失败')
  }
}
</script>
