<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="✎"
      title="内容营销"
      desc="内容资产库 → 下载留资 → 自动转线索 → 效果看板"
      :stats="contentStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreateAsset">+ 新建内容</button>
      </template>
    </AcquisitionOverview>


    <div class="aq-toolbar">
      <div class="aq-chip" :class="{ active: typeFilter === '' }" @click="typeFilter = ''">全部</div>
      <div class="aq-chip" :class="{ active: typeFilter === 'whitepaper' }" @click="typeFilter = 'whitepaper'">白皮书</div>
      <div class="aq-chip" :class="{ active: typeFilter === 'case' }" @click="typeFilter = 'case'">案例</div>
      <div class="aq-chip" :class="{ active: typeFilter === 'video' }" @click="typeFilter = 'video'">视频</div>
      <div class="aq-chip" :class="{ active: typeFilter === 'report' }" @click="typeFilter = 'report'">报告</div>
      <div class="aq-chip" :class="{ active: typeFilter === 'article' }" @click="typeFilter = 'article'">文章</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <div v-else>
      <div class="aq-count">共 {{ assets.length }} 个内容资产</div>
      <EmptyState v-if="assets.length === 0" icon="✎" title="暂无内容资产"
        description="创建白皮书/案例/视频等内容资产，开启下载留资自动转线索" />
      <div v-else class="aq-grid">
        <div v-for="a in assets" :key="a.id" class="aq-card" :data-tone="cardTone(a.status)">
          <div class="aq-card-head">
            <div class="aq-card-title">{{ a.title }}</div>
            <div class="aq-card-badges">
              <span class="badge badge-neutral">{{ typeLabel(a.type) }}</span>
              <span class="badge" :class="a.gated ? 'badge-warning' : 'badge-neutral'">{{ a.gated ? '需留资' : '免留资' }}</span>
            </div>
          </div>
          <div v-if="a.summary" class="aq-card-sub">{{ a.summary }}</div>
          <div class="aq-card-meta">
            <div class="aq-meta"><div class="aq-meta-label">下载数</div><div class="aq-meta-value">{{ a.downloadCount }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">线索数</div><div class="aq-meta-value" :class="a.leadCount > 0 ? 'positive' : ''">{{ a.leadCount }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">状态</div><div class="aq-meta-value">{{ a.status === 'published' ? '已发布' : '草稿' }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">创建人</div><div class="aq-meta-value">{{ a.createdBy || '—' }}</div></div>
          </div>
          <div class="aq-card-foot">
            <div class="aq-card-info"></div>
            <div class="aq-card-actions">
              <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="openDownload(a)">模拟留资</button>
              <button class="btn-ghost btn-sm" @click="viewDownloads(a)">留资记录</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreateAsset(a)">编辑</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteAsset(a)">✕</button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 内容弹窗 -->
    <Teleport to="body">
      <div v-if="showAssetModal" class="modal-overlay" @click.self="showAssetModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>{{ editingAsset ? '编辑内容' : '新建内容' }}</h3><button class="btn-ghost btn-icon" @click="showAssetModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">标题 *</label><input class="form-input" v-model="assetForm.title" /></div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">类型</label>
                <select class="form-input" v-model="assetForm.type">
                  <option value="whitepaper">白皮书</option><option value="case">案例</option>
                  <option value="video">视频</option><option value="report">报告</option><option value="article">文章</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">留资门槛</label>
                <select class="form-input" v-model="assetForm.gated"><option :value="true">需留资（gated）</option><option :value="false">免留资</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">摘要</label><textarea class="form-input" rows="2" v-model="assetForm.summary"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">文件链接</label><input class="form-input" v-model="assetForm.fileUrl" placeholder="https://..." /></div>
              <div class="form-group"><label class="form-label">标签</label><input class="form-input" v-model="assetForm.tags" placeholder="逗号分隔" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showAssetModal = false">取消</button>
            <button class="btn btn-primary" @click="saveAsset" :disabled="!assetForm.title || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 留资弹窗 -->
    <Teleport to="body">
      <div v-if="showDownloadModal" class="modal-overlay" @click.self="showDownloadModal = false">
        <div class="modal" style="width:480px;">
          <div class="modal-header"><h3>下载留资 — {{ currentAsset?.title }}</h3><button class="btn-ghost btn-icon" @click="showDownloadModal = false">✕</button></div>
          <div class="modal-body">
            <p style="margin-bottom:12px;color:var(--text-secondary);font-size:13px;">模拟官网/公众号留资下载；留资齐全时自动查重并转为销售线索。</p>
            <div class="form-group"><label class="form-label">公司名称 *</label><input class="form-input" v-model="downloadForm.companyName" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">联系人</label><input class="form-input" v-model="downloadForm.contactName" /></div>
              <div class="form-group"><label class="form-label">电话 *</label><input class="form-input" v-model="downloadForm.phone" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">邮箱</label><input class="form-input" v-model="downloadForm.email" /></div>
              <div class="form-group">
                <label class="form-label">来源渠道</label>
                <select class="form-input" v-model="downloadForm.sourceChannel"><option value="官网">官网</option><option value="公众号">公众号</option><option value="活动">活动</option></select>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showDownloadModal = false">取消</button>
            <button class="btn btn-primary" @click="saveDownload" :disabled="!downloadForm.companyName || saving">{{ saving ? '...' : '提交留资' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 留资记录弹窗 -->
    <Teleport to="body">
      <div v-if="showDownloads" class="modal-overlay" @click.self="showDownloads = false">
        <div class="modal" style="width:760px;">
          <div class="modal-header"><h3>{{ currentAsset?.title }} — 留资记录</h3><button class="btn-ghost btn-icon" @click="showDownloads = false">✕</button></div>
          <div class="modal-body" style="max-height:60vh;overflow:auto;">
            <table class="table">
              <thead><tr><th>公司</th><th>联系人</th><th>电话/邮箱</th><th>渠道</th><th>线索</th><th>时间</th></tr></thead>
              <tbody>
                <tr v-if="downloads.length === 0"><td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">暂无留资记录</td></tr>
                <tr v-for="d in downloads" :key="d.id">
                  <td>{{ d.companyName }}</td>
                  <td>{{ d.contactName || '—' }}</td>
                  <td>{{ d.phone || '—' }}<div v-if="d.email" style="font-size:12px;color:var(--text-tertiary)">{{ d.email }}</div></td>
                  <td>{{ d.sourceChannel || '—' }}</td>
                  <td>
                    <router-link v-if="d.convertedLeadId" class="table-link" :to="`/leads/${d.convertedLeadId}`">已转线索</router-link>
                    <span v-else style="color:var(--text-tertiary)">—</span>
                  </td>
                  <td>{{ d.createdAt }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import AcquisitionOverview from '@/components/common/AcquisitionOverview.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { ref, computed, onMounted, reactive, watch } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const toast = useToast()
const loading = ref(true)
const saving = ref(false)
const stats = ref({})

// 内容营销总览 KPI
const contentStats = computed(() => [
  { label: '内容资产', value: stats.value.assetCount || 0, tone: 'primary' },
  { label: '下载/留资', value: stats.value.downloadCount || 0 },
  { label: '转化线索', value: stats.value.converted || 0, hint: `转化率 ${stats.value.convertRate || 0}%`, hintTone: Number(stats.value.convertRate) >= 10 ? 'up' : '' },
  { label: '内容类型', value: (stats.value.typeDist ? Object.keys(stats.value.typeDist).length : 0) || '—', hint: '白皮书/案例/视频等', tone: 'accent' },
])
const assets = ref([])
const typeFilter = ref('')
const downloads = ref([])
const currentAsset = ref(null)
const showDownloads = ref(false)

const showAssetModal = ref(false)
const editingAsset = ref(null)
const assetForm = reactive({ title: '', type: 'whitepaper', gated: true, summary: '', fileUrl: '', tags: '' })
const showDownloadModal = ref(false)
const downloadForm = reactive({ companyName: '', contactName: '', phone: '', email: '', sourceChannel: '官网' })

const typeLabel = (t) => ({ whitepaper: '白皮书', case: '案例', video: '视频', report: '报告', article: '文章' }[t] || t)
const cardTone = (s) => ({ published: 'success', draft: 'neutral' }[s] || '')

async function load() {
  loading.value = true
  try {
    const [a, st] = await Promise.all([
      api.get('/content-assets', { params: typeFilter.value ? { type: typeFilter.value } : {} }),
      api.get('/content-stats'),
    ])
    assets.value = a.data?.data || []
    stats.value = st.data?.data || {}
  } catch (e) { toast.error('加载失败') } finally { loading.value = false }
}
onMounted(load)
watch(typeFilter, load)

function openCreateAsset(a) {
  editingAsset.value = a || null
  Object.assign(assetForm, a
    ? { title: a.title, type: a.type, gated: a.gated, summary: a.summary, fileUrl: a.fileUrl, tags: a.tags }
    : { title: '', type: 'whitepaper', gated: true, summary: '', fileUrl: '', tags: '' })
  showAssetModal.value = true
}
async function saveAsset() {
  saving.value = true
  try {
    if (editingAsset.value) await api.put(`/content-assets/${editingAsset.value.id}`, { ...assetForm })
    else await api.post('/content-assets', { ...assetForm })
    toast.success('内容已保存')
    showAssetModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function deleteAsset(a) {
  if (!confirm(`确认删除内容「${a.title}」？`)) return
  try { await api.delete(`/content-assets/${a.id}`); toast.success('已删除'); await load() }
  catch (e) { toast.error('删除失败') }
}

function openDownload(a) {
  currentAsset.value = a
  Object.assign(downloadForm, { companyName: '', contactName: '', phone: '', email: '', sourceChannel: '官网' })
  showDownloadModal.value = true
}
async function saveDownload() {
  saving.value = true
  try {
    const res = await api.post(`/content-assets/${currentAsset.value.id}/download`, { ...downloadForm })
    const r = res.data?.data || {}
    toast.success(r.converted ? '留资成功，已转为线索' : (r.message || '留资成功'))
    showDownloadModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '提交失败') } finally { saving.value = false }
}

async function viewDownloads(a) {
  currentAsset.value = a
  showDownloads.value = true
  try {
    const res = await api.get(`/content-assets/${a.id}/downloads`)
    downloads.value = res.data?.data || []
  } catch (e) { toast.error('加载留资记录失败') }
}
</script>
