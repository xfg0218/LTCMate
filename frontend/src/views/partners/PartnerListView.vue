<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">合作伙伴</h1>
        <p class="page-subtitle">管理集成商、ISV 与渠道伙伴，跟踪商机分成结算</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="openCreate">+ 新建伙伴</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
      <!-- Table -->
      <div class="table-wrap" v-if="partners.length">
        <table class="table">
          <thead>
            <tr>
              <th>名称</th>
              <th>类型</th>
              <th>联系人</th>
              <th>电话</th>
              <th>分成比例</th>
              <th>状态</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in partners" :key="p.id">
              <td>
                <strong>{{ p.name }}</strong>
                <div v-if="p.note" class="partner-note">{{ p.note }}</div>
              </td>
              <td><span class="partner-type" :class="'partner-type-' + p.type">{{ typeLabel(p.type) }}</span></td>
              <td>{{ p.contactName || '—' }}</td>
              <td>{{ p.phone || '—' }}</td>
              <td>{{ p.commissionRate || 0 }}%</td>
              <td><span class="partner-status" :class="'partner-status-' + (p.status || 'active')">{{ statusLabel(p.status) }}</span></td>
              <td>
                <button class="btn btn-outline btn-sm" style="margin-right:4px" @click="openCommissions(p)">分成记录</button>
                <button class="btn-ghost btn-sm" @click="openEdit(p)">✎</button>
                <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="handleDelete(p)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else class="partner-empty">暂无合作伙伴数据，点击右上角「新建伙伴」添加</div>
    </template>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal" style="width:560px">
          <div class="modal-header">
            <h3>{{ editingId ? '编辑伙伴' : '新建伙伴' }}</h3>
            <button class="btn-ghost btn-icon" @click="showModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">名称 *</label>
              <input class="form-input" v-model="form.name" placeholder="伙伴名称" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">类型</label>
                <select class="form-input" v-model="form.type">
                  <option value="integrator">集成商</option>
                  <option value="isv">ISV</option>
                  <option value="channel">渠道</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">分成比例 (%)</label>
                <input class="form-input" type="number" min="0" max="100" v-model.number="form.commissionRate" placeholder="如 10" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">联系人</label>
                <input class="form-input" v-model="form.contactName" placeholder="联系人姓名" />
              </div>
              <div class="form-group">
                <label class="form-label">电话</label>
                <input class="form-input" v-model="form.phone" placeholder="联系电话" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">邮箱</label>
              <input class="form-input" v-model="form.email" placeholder="邮箱地址" />
            </div>
            <div class="form-group">
              <label class="form-label">备注</label>
              <textarea class="form-input" v-model="form.note" rows="2" placeholder="备注信息"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">取消</button>
            <button class="btn btn-primary" @click="handleSubmit" :disabled="!form.name || submitting">
              {{ submitting ? '...' : '保存' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Commission Records Modal -->
    <Teleport to="body">
      <div v-if="showCommModal" class="modal-overlay" @click.self="showCommModal = false">
        <div class="modal" style="width:640px">
          <div class="modal-header">
            <h3>分成记录 — {{ commPartner?.name || '' }}</h3>
            <button class="btn-ghost btn-icon" @click="showCommModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div v-if="commLoading" style="text-align:center;padding:24px;color:var(--text-tertiary)">加载中...</div>
            <template v-else>
              <div class="table-wrap" v-if="commissions.length">
                <table class="table">
                  <thead>
                    <tr>
                      <th>商机</th>
                      <th>金额</th>
                      <th>比例</th>
                      <th>状态</th>
                      <th></th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="cm in commissions" :key="cm.id">
                      <td>{{ cm.opportunityName || cm.opportunityId || '—' }}</td>
                      <td>¥{{ Number(cm.amount || 0).toLocaleString() }}</td>
                      <td>{{ cm.rate || 0 }}%</td>
                      <td>
                        <span class="partner-comm-status" :class="'partner-comm-' + cm.status">
                          {{ cm.status === 'paid' ? '已结算' : '待结算' }}
                        </span>
                      </td>
                      <td>
                        <button v-if="cm.status === 'pending'" class="btn btn-outline btn-sm" @click="markPaid(cm)">标记已结算</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
              <div v-else class="partner-empty" style="padding:24px">暂无分成记录</div>
            </template>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showCommModal = false">关闭</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const dataStore = useDataStore()
const toast = useToast()

const loading = ref(true)
const partners = ref([])
const showModal = ref(false)
const editingId = ref(null)
const submitting = ref(false)
const form = reactive({ name: '', type: 'integrator', contactName: '', phone: '', email: '', commissionRate: 0, note: '' })

// 分成记录弹窗
const showCommModal = ref(false)
const commLoading = ref(false)
const commPartner = ref(null)
const commissions = ref([])

onMounted(loadPartners)

async function loadPartners() {
  loading.value = true
  try {
    partners.value = await dataStore.fetchPartners() || []
  } catch (e) {
    toast.error('加载失败')
  } finally {
    loading.value = false
  }
}

function typeLabel(type) {
  return { integrator: '集成商', isv: 'ISV', channel: '渠道' }[type] || type || '—'
}

function statusLabel(status) {
  return { active: '合作中', inactive: '已停用' }[status] || status || '合作中'
}

function resetForm() {
  form.name = ''; form.type = 'integrator'; form.contactName = ''
  form.phone = ''; form.email = ''; form.commissionRate = 0; form.note = ''
}

function openCreate() {
  editingId.value = null
  resetForm()
  showModal.value = true
}

function openEdit(p) {
  editingId.value = p.id
  form.name = p.name || ''; form.type = p.type || 'integrator'
  form.contactName = p.contactName || ''; form.phone = p.phone || ''
  form.email = p.email || ''; form.commissionRate = p.commissionRate || 0
  form.note = p.note || ''
  showModal.value = true
}

async function handleSubmit() {
  if (!form.name) return
  submitting.value = true
  try {
    const payload = { ...form, commissionRate: Number(form.commissionRate || 0) }
    if (editingId.value) {
      await dataStore.updatePartner(editingId.value, payload)
      toast.success('更新成功')
    } else {
      await dataStore.createPartner(payload)
      toast.success('创建成功')
    }
    showModal.value = false
    await loadPartners()
  } catch (e) {
    toast.error(e.response?.data?.message || '操作失败')
  } finally {
    submitting.value = false
  }
}

async function handleDelete(p) {
  if (!confirm(`确定删除伙伴「${p.name}」？`)) return
  try {
    await dataStore.deletePartner(p.id)
    toast.success('删除成功')
    await loadPartners()
  } catch (e) {
    toast.error('删除失败')
  }
}

async function openCommissions(p) {
  commPartner.value = p
  commissions.value = []
  showCommModal.value = true
  commLoading.value = true
  try {
    const detail = await dataStore.fetchPartnerDetail(p.id)
    commissions.value = detail?.commissions || []
  } catch (e) {
    toast.error('加载分成记录失败')
  } finally {
    commLoading.value = false
  }
}

async function markPaid(comm) {
  try {
    await dataStore.markCommissionPaid(comm.id)
    toast.success('已标记为已结算')
    const detail = await dataStore.fetchPartnerDetail(commPartner.value.id)
    commissions.value = detail?.commissions || []
  } catch (e) {
    toast.error('操作失败')
  }
}
</script>

<style scoped>
.partner-note {
  font-size: 12px;
  color: var(--text-tertiary);
  margin-top: 2px;
}
.partner-type {
  padding: 2px 10px;
  border-radius: 10px;
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
}
.partner-type-integrator { background: rgba(14,124,102,.1); color: var(--primary); }
.partner-type-isv { background: rgba(59,130,246,.1); color: #2563eb; }
.partner-type-channel { background: rgba(232,176,75,.15); color: #b8860b; }
.partner-status {
  padding: 2px 10px;
  border-radius: 10px;
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
}
.partner-status-active { background: rgba(16,185,129,.1); color: #10b981; }
.partner-status-inactive { background: rgba(107,114,128,.1); color: #6b7280; }
.partner-comm-status {
  padding: 2px 10px;
  border-radius: 10px;
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
}
.partner-comm-pending { background: rgba(245,158,11,.1); color: #d97706; }
.partner-comm-paid { background: rgba(16,185,129,.1); color: #10b981; }
.partner-empty {
  text-align: center;
  color: var(--text-tertiary);
  font-size: 13px;
  padding: 48px 16px;
  border: 2px dashed var(--border-light);
  border-radius: 8px;
}
</style>
