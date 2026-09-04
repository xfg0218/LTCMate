<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">客户域配置</h1>
        <p class="page-subtitle">行业分类树（#53）/ 标签体系（#55）</p>
      </div>
    </div>

    <div class="customer-filters" style="margin-bottom:16px;">
      <div class="filter-chip" :class="{ active: tab === 'industry' }" @click="tab = 'industry'">行业分类树</div>
      <div class="filter-chip" :class="{ active: tab === 'tags' }" @click="tab = 'tags'">标签管理</div>
    </div>

    <!-- 行业树 -->
    <div v-if="tab === 'industry'">
      <div style="margin-bottom:12px;">
        <button class="btn btn-primary btn-sm" v-perm="'customer:edit'" @click="openNode(null)">+ 新增一级行业</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>行业名称</th><th>编码</th><th>客户数</th><th></th></tr></thead>
          <tbody>
            <template v-for="n in roots" :key="n.id">
              <tr>
                <td style="font-weight:600;">{{ n.name }}</td>
                <td><code>{{ n.code }}</code></td>
                <td>{{ n.customerCount }}</td>
                <td style="white-space:nowrap;">
                  <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="openNode(n)">+ 子行业</button>
                  <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="renameNode(n)">改名</button>
                  <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="deleteNode(n)">✕</button>
                </td>
              </tr>
              <tr v-for="ch in children(n.id)" :key="ch.id">
                <td style="padding-left:36px;color:var(--text-secondary)">{{ ch.name }}</td>
                <td><code>{{ ch.code }}</code></td>
                <td>{{ ch.customerCount }}</td>
                <td>
                  <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="renameNode(ch)">改名</button>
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
        <button class="btn btn-primary btn-sm" v-perm="'customer:edit'" @click="openTag(null)">+ 新建标签</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>标签</th><th>适用对象</th><th>说明</th><th>使用次数</th><th></th></tr></thead>
          <tbody>
            <tr v-if="tags.length === 0"><td colspan="5" style="text-align:center;padding:32px;color:var(--text-tertiary)">暂无标签</td></tr>
            <tr v-for="t in tags" :key="t.id">
              <td><span class="badge" :style="{ background: t.color + '22', color: t.color, border: `1px solid ${t.color}` }">{{ t.name }}</span></td>
              <td>{{ { customer: '客户', lead: '线索', opportunity: '商机' }[t.category] || t.category }}</td>
              <td style="color:var(--text-secondary);font-size:13px;">{{ t.description || '—' }}</td>
              <td>{{ t.useCount }}</td>
              <td style="white-space:nowrap;">
                <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="openTag(t)">编辑</button>
                <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="deleteTag(t)">✕</button>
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
          <div class="modal-header"><h3>新增行业节点</h3><button class="btn-ghost btn-icon" @click="showNode = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">名称 *</label><input class="form-input" v-model="nodeForm.name" /></div>
            <div class="form-group"><label class="form-label">编码</label><input class="form-input" v-model="nodeForm.code" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showNode = false">取消</button>
            <button class="btn btn-primary" @click="saveNode" :disabled="!nodeForm.name">保存</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 标签弹窗 -->
    <Teleport to="body">
      <div v-if="showTag" class="modal-overlay" @click.self="showTag = false">
        <div class="modal" style="width:460px;">
          <div class="modal-header"><h3>{{ tagForm.id ? '编辑标签' : '新建标签' }}</h3><button class="btn-ghost btn-icon" @click="showTag = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">名称 *</label><input class="form-input" v-model="tagForm.name" /></div>
              <div class="form-group"><label class="form-label">颜色</label><input class="form-input" type="color" v-model="tagForm.color" style="height:38px;" /></div>
            </div>
            <div class="form-group">
              <label class="form-label">适用对象</label>
              <select class="form-input" v-model="tagForm.category">
                <option value="customer">客户</option><option value="lead">线索</option><option value="opportunity">商机</option>
              </select>
            </div>
            <div class="form-group"><label class="form-label">说明</label><input class="form-input" v-model="tagForm.description" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showTag = false">取消</button>
            <button class="btn btn-primary" @click="saveTag" :disabled="!tagForm.name">保存</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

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

async function loadTree() {
  try {
    const res = await api.get('/industry-tree')
    nodes.value = res.data?.data || []
  } catch (e) { toast.error('加载行业树失败') }
}
async function loadTags() {
  try {
    const res = await api.get('/tags')
    tags.value = res.data?.data || []
  } catch (e) { toast.error('加载标签失败') }
}
function openNode(parent) {
  Object.assign(nodeForm, { parentId: parent?.id || '', name: '', code: '' })
  showNode.value = true
}
async function saveNode() {
  try {
    await api.post('/industry-tree', { parentId: nodeForm.parentId, name: nodeForm.name, code: nodeForm.code })
    toast.success('行业已添加')
    showNode.value = false
    await loadTree()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') }
}
async function renameNode(n) {
  const name = prompt('新名称', n.name)
  if (!name || name === n.name) return
  try { await api.put(`/industry-tree/${n.id}`, { name }); await loadTree() }
  catch (e) { toast.error('改名失败') }
}
async function deleteNode(n) {
  if (!confirm(`确认删除行业「${n.name}」？`)) return
  try { await api.delete(`/industry-tree/${n.id}`); toast.success('已删除'); await loadTree() }
  catch (e) { toast.error(e.response?.data?.message || '删除失败') }
}
function openTag(t) {
  Object.assign(tagForm, t
    ? { id: t.id, name: t.name, color: t.color, category: t.category, description: t.description }
    : { id: '', name: '', color: '#6366f1', category: 'customer', description: '' })
  showTag.value = true
}
async function saveTag() {
  try {
    if (tagForm.id) await api.put(`/tags/${tagForm.id}`, { name: tagForm.name, color: tagForm.color, category: tagForm.category, description: tagForm.description })
    else await api.post('/tags', { name: tagForm.name, color: tagForm.color, category: tagForm.category, description: tagForm.description })
    toast.success('标签已保存')
    showTag.value = false
    await loadTags()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') }
}
async function deleteTag(t) {
  if (!confirm(`确认删除标签「${t.name}」？`)) return
  try { await api.delete(`/tags/${t.id}`); toast.success('已删除'); await loadTags() }
  catch (e) { toast.error('删除失败') }
}
onMounted(() => { loadTree(); loadTags() })
</script>
