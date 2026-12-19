<template>
  <div class="page-view">
    <PageList
      :title="$t('approval.title')"
      :items="filteredApprovals"
      :loading="loading"
      :show-search="false"
      :show-pagination="false"
    >
      <template #title>
        <div>
          <h1 class="page-title">{{ $t('approval.title') }}</h1>
          <p class="page-subtitle">{{ $t('approval.subtitle') }}</p>
        </div>
      </template>
      <template #header-actions>
        <div class="page-actions">
          <button class="btn btn-outline" :disabled="delegatesLoading || processingId !== null" @click="openDelegatesDialog">{{ $t('approval.myDelegates') }}</button>
        </div>
      </template>
      <template #filters>
        <div class="approval-stats">
          <div class="approval-stat" :class="{ active: currentFilter === 'pending' }" @click="setFilter('pending')">
            <span class="stat-num">{{ pendingCount }}</span>
            <span class="stat-label">{{ $t('approval.pending') }}</span>
          </div>
          <div class="approval-stat" :class="{ active: currentFilter === 'approved' }" @click="setFilter('approved')">
            <span class="stat-num">{{ approvedCount }}</span>
            <span class="stat-label">{{ $t('approval.approved') }}</span>
          </div>
          <div class="approval-stat" :class="{ active: currentFilter === 'rejected' }" @click="setFilter('rejected')">
            <span class="stat-num">{{ rejectedCount }}</span>
            <span class="stat-label">{{ $t('approval.rejected') }}</span>
          </div>
          <div class="approval-stat" :class="{ active: currentFilter === '' }" @click="setFilter('')">
            <span class="stat-num">{{ allApprovals.length }}</span>
            <span class="stat-label">{{ $t('approval.all') }}</span>
          </div>
        </div>
      </template>
      <template #default="{ items, loading: listLoading }">
        <div v-if="listLoading" class="loading-state">{{ $t('common.loading') }}</div>
        <div v-else-if="items.length === 0" class="card-flat" style="text-align:center;padding:40px;color:var(--text-tertiary)">
          {{ $t('approval.noData') }}
        </div>
        <div v-else class="approval-list">
          <div v-for="item in items" :key="item.id" class="approval-item">
            <div class="approval-item-header">
              <span class="approval-type-badge" :class="item.type">{{ $t('approval.typeLabels.' + item.type, item.type) }}</span>
              <span class="approval-status-badge" :class="item.status">{{ statusLabel(item.status) }}</span>
            </div>
            <h4 class="approval-item-title">{{ item.title }}</h4>
            <p class="approval-item-desc" v-if="item.desc">{{ item.desc }}</p>
            <div class="approval-item-meta">
              <span>{{ $t('approval.applicant') }}：{{ item.applicantName }}</span>
              <span v-if="item.approverName">{{ $t('approval.approver') }}：{{ item.approverName }}</span>
              <span>{{ formatTime(item.createdAt) }}</span>
            </div>
            <div v-if="item.comment" class="approval-item-comment">
              <strong>{{ $t('approval.comment') }}：</strong>{{ item.comment }}
            </div>

            <!-- 多级审批进度时间线 -->
            <div v-if="stepsMap[item.id] && stepsMap[item.id].length" class="step-timeline">
              <div class="step-timeline-title">{{ $t('approval.progress') }}</div>
              <div v-for="step in stepsMap[item.id]" :key="step.id" class="step-row">
                <span class="step-dot" :class="step.status"></span>
                <span class="step-node-name">{{ step.nodeName || '-' }}</span>
                <span class="step-approver">{{ step.approverName }}</span>
                <span class="step-status" :class="step.status">{{ stepStatusLabel(step.status) }}</span>
                <span v-if="step.comment" class="step-comment" :title="step.comment">“{{ step.comment }}”</span>
              </div>
            </div>

            <!-- 审批人身份和步骤选择由共享 composable 判定 -->
            <div v-if="canAct(item)" class="approval-item-actions">
              <button
                class="btn btn-primary btn-sm"
                @click="handleApprove(item)"
                :disabled="processingId !== null"
              >
                {{ processingId === item.id ? '...' : $t('approval.approve') }}
              </button>
              <button
                class="btn btn-outline btn-sm"
                @click="handleReject(item)"
                :disabled="processingId !== null"
              >
                {{ $t('approval.reject') }}
              </button>
              <button
                class="btn btn-ghost btn-sm"
                @click="handleDelegate(item)"
                :disabled="processingId !== null"
              >
                {{ $t('approval.delegate') }}
              </button>
            </div>
          </div>
        </div>
      </template>
    </PageList>

    <!-- Comment Dialog (approve/reject) -->
    <AppModal
      v-model="showCommentDialog"
      :title="approvalAction === 'approve' ? $t('approval.approveTitle') : $t('approval.rejectTitle')"
      :loading="processingId !== null"
    >
      <p style="margin-bottom:12px;color:var(--text-secondary)">
        <strong>{{ pendingItem?.title }}</strong>
      </p>
      <div class="form-group">
        <label class="form-label">{{ $t('approval.commentOptional') }}</label>
        <textarea
          class="form-input"
          v-model="approvalComment"
          rows="3"
          :disabled="processingId !== null"
          :placeholder="approvalAction === 'approve' ? $t('approval.approvePlaceholder') : $t('approval.rejectPlaceholder')"
        ></textarea>
      </div>
      <template #footer>
        <button class="btn btn-outline" :disabled="processingId !== null" @click="showCommentDialog = false">{{ $t('common.cancel') }}</button>
        <button
          class="btn"
          :class="approvalAction === 'approve' ? 'btn-primary' : 'btn-danger'"
          :disabled="processingId !== null"
          @click="confirmApprovalAction"
        >
          {{ processingId !== null ? $t('common.saving') : approvalAction === 'approve' ? $t('approval.confirmApprove') : $t('approval.confirmReject') }}
        </button>
      </template>
    </AppModal>

    <!-- Delegate Dialog -->
    <AppModal
      v-model="showDelegateDialog"
      :title="$t('approval.delegateTitle')"
      :loading="processingId !== null"
    >
      <p style="margin-bottom:12px;color:var(--text-secondary)">
        <strong>{{ pendingItem?.title }}</strong>
      </p>
      <div class="form-group">
        <label class="form-label">{{ $t('approval.delegateTo') }} *</label>
        <select class="form-input" v-model="delegateForm.userId" :disabled="processingId !== null">
          <option value="" disabled>{{ $t('approval.selectUser') }}</option>
          <option v-for="u in users" :key="u.id" :value="u.id">{{ u.name }}（{{ u.roleName }}）</option>
        </select>
      </div>
      <div class="form-group">
        <label class="form-label">{{ $t('approval.delegateComment') }}</label>
        <textarea class="form-input" v-model="delegateForm.comment" rows="2" :disabled="processingId !== null"></textarea>
      </div>
      <template #footer>
        <button class="btn btn-outline" :disabled="processingId !== null" @click="showDelegateDialog = false">{{ $t('common.cancel') }}</button>
        <button class="btn btn-primary" :disabled="processingId !== null" @click="confirmDelegate">
          {{ processingId !== null ? $t('common.saving') : $t('approval.confirmDelegate') }}
        </button>
      </template>
    </AppModal>

    <!-- My Delegation Rules Dialog -->
    <AppModal
      v-model="showDelegatesDialog"
      :title="$t('approval.myDelegates')"
      :loading="delegatesLoading"
      :show-footer="false"
    >
      <div v-if="delegatesLoading" class="loading-state">{{ $t('common.loading') }}</div>
      <table class="table" v-if="myDelegates.length">
        <thead>
          <tr>
            <th>{{ $t('approval.delegateTo') }}</th>
            <th>{{ $t('delegateRule.period') }}</th>
            <th>{{ $t('delegateRule.scope') }}</th>
            <th>{{ $t('common.status') }}</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="d in myDelegates" :key="d.id">
            <td>{{ d.delegateToName || d.delegateToId }}</td>
            <td style="font-size:12px">{{ fmtDT(d.startTime) }} ~ {{ fmtDT(d.endTime) }}</td>
            <td>{{ d.scope === 'all' ? $t('delegateRule.scopeAll') : (d.flowCode || '-') }}</td>
            <td>
              <span class="badge" :class="delegateActive(d) ? 'badge-success' : 'badge-default'">
                {{ delegateActive(d) ? $t('approvalFlow.active') : $t('approvalFlow.inactive') }}
              </span>
            </td>
            <td>
              <button class="btn btn-sm btn-ghost" :disabled="delegatesLoading" @click="removeDelegate(d)">{{ $t('common.delete') }}</button>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-else-if="!delegatesLoading" style="text-align:center;color:var(--text-tertiary);padding:16px">{{ $t('approval.noData') }}</div>

      <div class="delegate-form">
        <div class="form-group">
          <label class="form-label">{{ $t('approval.delegateTo') }} *</label>
          <select class="form-input" v-model="newDelegate.userId" :disabled="delegatesLoading">
            <option value="" disabled>{{ $t('approval.selectUser') }}</option>
            <option v-for="u in users" :key="u.id" :value="u.id">{{ u.name }}</option>
          </select>
        </div>
        <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px">
          <div class="form-group">
            <label class="form-label">{{ $t('delegateRule.start') }}</label>
            <input type="datetime-local" class="form-input" v-model="newDelegate.start" :disabled="delegatesLoading" />
          </div>
          <div class="form-group">
            <label class="form-label">{{ $t('delegateRule.end') }}</label>
            <input type="datetime-local" class="form-input" v-model="newDelegate.end" :disabled="delegatesLoading" />
          </div>
        </div>
        <div class="form-group">
          <label class="form-label">{{ $t('delegateRule.reason') }}</label>
          <input class="form-input" v-model="newDelegate.reason" :disabled="delegatesLoading" />
        </div>
        <button class="btn btn-primary btn-sm" :disabled="delegatesLoading" @click="addDelegate">+ {{ $t('common.save') }}</button>
      </div>
    </AppModal>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useCommonStore } from '@/stores/common'
import { useToast } from '@/composables/useToast'
import { useApprovalActions } from '@/composables/useApprovalActions'
import { useI18n } from 'vue-i18n'
import PageList from '@/components/common/PageList.vue'
import AppModal from '@/components/common/AppModal.vue'

const commonStore = useCommonStore()
const toast = useToast()
// P2：审批操作统一走共享 composable——补齐 PC 端缺失的多级步骤能力与审批人身份校验
// （原实现不校验当前用户是否审批人、多级审批直接调顶层接口）
const { canAct: canActBase, act: actApproval } = useApprovalActions()
function canAct(item) {
  return canActBase(item, stepsMap.value[item.id])
}
const { t } = useI18n()

const loading = ref(true)
const currentFilter = ref('pending')
const processingId = ref(null)
const stepsMap = ref({})
const users = ref([])

// Comment dialog
const showCommentDialog = ref(false)
const approvalAction = ref('approve')
const approvalComment = ref('')
const pendingItem = ref(null)

// Delegate dialog
const showDelegateDialog = ref(false)
const delegateForm = ref({ userId: '', comment: '' })

// Delegation rules dialog
const showDelegatesDialog = ref(false)
const myDelegates = ref([])
const newDelegate = ref({ userId: '', start: '', end: '', reason: '' })

const allApprovals = computed(() => commonStore.approvals)
const filteredApprovals = computed(() => {
  if (!currentFilter.value) return allApprovals.value
  return allApprovals.value.filter((a) => a.status === currentFilter.value)
})
const pendingCount = computed(() => allApprovals.value.filter((a) => a.status === 'pending').length)
const approvedCount = computed(() => allApprovals.value.filter((a) => a.status === 'approved').length)
const rejectedCount = computed(() => allApprovals.value.filter((a) => a.status === 'rejected').length)

function statusLabel(s) {
  return { pending: t('approval.pending'), approved: t('approval.approved'), rejected: t('approval.rejected') }[s] || s
}
function stepStatusLabel(s) {
  return {
    pending: t('approval.pending'),
    waiting: t('approval.waiting'),
    approved: t('approval.approved'),
    rejected: t('approval.rejected'),
    skipped: t('approval.skipped'),
    delegated: t('approval.delegated'),
  }[s] || s
}

onMounted(async () => {
  try {
    await commonStore.fetchApprovals()
    users.value = await commonStore.fetchUsers()
    await loadAllSteps()
  } catch (e) {
    toast.error(t('approval.loadFailed'))
  } finally {
    loading.value = false
  }
})

async function loadAllSteps() {
  const entries = await Promise.all(
    allApprovals.value.map(async (a) => {
      try {
        return [a.id, await commonStore.fetchApprovalSteps(a.id)]
      } catch (e) {
        return [a.id, []]
      }
    })
  )
  stepsMap.value = Object.fromEntries(entries)
}

function setFilter(status) {
  currentFilter.value = status
}

function handleApprove(item) {
  pendingItem.value = item
  approvalAction.value = 'approve'
  approvalComment.value = ''
  showCommentDialog.value = true
}

function handleReject(item) {
  pendingItem.value = item
  approvalAction.value = 'reject'
  approvalComment.value = ''
  showCommentDialog.value = true
}

async function confirmApprovalAction() {
  if (!pendingItem.value) return
  processingId.value = pendingItem.value.id
  try {
    // P2：多级优先走步骤动作（composable），无步骤回退单级接口
    await actApproval(pendingItem.value, stepsMap.value[pendingItem.value.id] || [], approvalAction.value, approvalComment.value)
    toast.success(approvalAction.value === 'approve' ? t('approval.approvedMsg') : t('approval.rejectedMsg'))
    showCommentDialog.value = false
    await commonStore.fetchApprovals()
    await loadAllSteps()
  } catch (e) {
    toast.error(e.response?.data?.message || t('approval.actionFailed'))
  } finally {
    processingId.value = null
  }
}

function handleDelegate(item) {
  pendingItem.value = item
  delegateForm.value = { userId: '', comment: '' }
  showDelegateDialog.value = true
}

async function confirmDelegate() {
  if (!pendingItem.value || !delegateForm.value.userId) {
    toast.error(t('approval.selectUser'))
    return
  }
  processingId.value = pendingItem.value.id
  try {
    const u = users.value.find((x) => x.id === delegateForm.value.userId)
    await commonStore.delegateApproval(pendingItem.value.id, delegateForm.value.userId, u?.name || '', delegateForm.value.comment)
    toast.success(t('approval.delegatedMsg'))
    showDelegateDialog.value = false
    await commonStore.fetchApprovals()
    await loadAllSteps()
  } catch (e) {
    toast.error(e.response?.data?.message || t('approval.actionFailed'))
  } finally {
    processingId.value = null
  }
}

// ── Delegation rules ──
async function openDelegatesDialog() {
  showDelegatesDialog.value = true
  if (!users.value.length) users.value = await commonStore.fetchUsers()
  await refreshMyDelegates()
}
async function refreshMyDelegates() {
  try {
    myDelegates.value = await commonStore.fetchApprovalDelegates()
  } catch (e) {
    myDelegates.value = []
  }
}
function delegateActive(d) {
  if (!d.isActive) return false
  const now = new Date().toISOString()
  return (d.startTime || '') <= now && (d.endTime || '') >= now
}
function fmtDT(s) {
  return (s || '').slice(0, 16).replace('T', ' ')
}
async function addDelegate() {
  if (!newDelegate.value.userId || !newDelegate.value.start || !newDelegate.value.end) {
    toast.error(t('approval.selectUser'))
    return
  }
  const u = users.value.find((x) => x.id === newDelegate.value.userId)
  try {
    await commonStore.createApprovalDelegate({
      delegateToId: newDelegate.value.userId,
      delegateToName: u?.name || '',
      startTime: new Date(newDelegate.value.start).toISOString(),
      endTime: new Date(newDelegate.value.end).toISOString(),
      scope: 'all',
      reason: newDelegate.value.reason,
      isActive: true,
    })
    newDelegate.value = { userId: '', start: '', end: '', reason: '' }
    await refreshMyDelegates()
  } catch (e) {
    toast.error(e.response?.data?.message || t('approval.actionFailed'))
  }
}
async function removeDelegate(d) {
  try {
    await commonStore.deleteApprovalDelegate(d.id)
    await refreshMyDelegates()
  } catch (e) {
    toast.error(e.response?.data?.message || t('approval.actionFailed'))
  }
}

function formatTime(tm) {
  if (!tm) return ''
  const d = new Date(tm)
  const now = new Date()
  const diff = now - d
  if (diff < 3600000) return Math.ceil(diff / 60000) + 'min ago'
  if (diff < 86400000) return Math.ceil(diff / 3600000) + 'h ago'
  if (diff < 604800000) return Math.ceil(diff / 86400000) + 'd ago'
  return d.toLocaleDateString()
}
</script>

<style scoped>
.approval-stats {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
  margin-bottom: 24px;
}
.approval-stat {
  background: var(--bg-card);
  border: 2px solid var(--border-light);
  border-radius: 12px;
  padding: 16px;
  text-align: center;
  cursor: pointer;
  transition: border-color 0.2s, background 0.2s, transform 0.15s;
}
.approval-stat:hover {
  border-color: var(--primary);
  transform: translateY(-1px);
}
.approval-stat.active {
  border-color: var(--primary);
  background: color-mix(in srgb, var(--primary) 8%, transparent);
}
.stat-num {
  display: block;
  font-size: 28px;
  font-weight: 700;
  color: var(--ink);
}
.stat-label {
  font-size: 13px;
  color: var(--text-secondary);
}
.approval-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.approval-item {
  background: var(--bg-card);
  border: 1px solid var(--border-light);
  border-radius: 12px;
  padding: 20px;
  transition: border-color 0.15s;
}
.approval-item:hover {
  border-color: var(--primary);
}
.approval-item-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.approval-type-badge {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 100px;
  background: var(--bg-muted);
  color: var(--text-secondary);
}
.approval-type-badge.opportunity_stage { background: #ede9fe; color: #7c3aed; }
.approval-type-badge.contract_sign { background: #dbeafe; color: #2563eb; }
.approval-type-badge.discount { background: #fef3c7; color: #d97706; }
.approval-status-badge {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 100px;
}
.approval-status-badge.pending { background: #fef3c7; color: #d97706; }
.approval-status-badge.approved { background: #d1fae5; color: #059669; }
.approval-status-badge.rejected { background: #fee2e2; color: #dc2626; }
.approval-item-title {
  font-size: 15px;
  font-weight: 600;
  margin: 0 0 4px;
}
.approval-item-desc {
  font-size: 13px;
  color: var(--text-secondary);
  margin: 0 0 12px;
}
.approval-item-meta {
  display: flex;
  gap: 16px;
  font-size: 12px;
  color: var(--text-tertiary);
  margin-bottom: 8px;
}
.approval-item-comment {
  font-size: 13px;
  color: var(--text-secondary);
  background: var(--bg-muted);
  padding: 8px 12px;
  border-radius: 8px;
  margin-bottom: 12px;
}
.approval-item-actions {
  display: flex;
  gap: 8px;
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--border-light);
}
.btn-danger {
  background: #ef4444;
  color: #fff;
  border: none;
}
.btn-danger:hover {
  background: #dc2626;
}
.loading-state {
  text-align: center;
  padding: 40px;
  color: var(--text-tertiary);
}
/* Step timeline */
.step-timeline {
  margin-top: 12px;
  padding: 12px;
  background: var(--bg-muted);
  border-radius: 8px;
}
.step-timeline-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
  margin-bottom: 8px;
}
.step-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 0;
  font-size: 12px;
}
.step-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  flex-shrink: 0;
  background: var(--border-color);
}
.step-dot.pending { background: #f59e0b; box-shadow: 0 0 0 3px rgba(245, 158, 11, 0.2); }
.step-dot.waiting { background: var(--border-color); }
.step-dot.approved { background: #10b981; }
.step-dot.rejected { background: #ef4444; }
.step-dot.skipped { background: #9ca3af; }
.step-dot.delegated { background: #6366f1; }
.step-node-name { font-weight: 600; color: var(--text-primary); }
.step-approver { color: var(--text-secondary); }
.step-status { margin-left: auto; font-weight: 500; }
.step-status.pending { color: #d97706; }
.step-status.waiting { color: var(--text-tertiary); }
.step-status.approved { color: #059669; }
.step-status.rejected { color: #dc2626; }
.step-status.skipped { color: var(--text-tertiary); }
.step-status.delegated { color: #6366f1; }
.step-comment {
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--text-tertiary);
}
.delegate-form {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px dashed var(--border-color);
}
/* Modal overrides */
.modal-overlay {
  position: fixed; inset: 0; z-index: 1000;
  background: rgba(0,0,0,.45); backdrop-filter: blur(4px);
  display: grid; place-items: center;
}
.modal-header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 20px 24px 0;
}
.modal-header h3 { font-size: 16px; font-weight: 600; margin: 0; }
.modal-body { padding: 20px 24px; }
.modal-footer {
  display: flex; justify-content: flex-end; gap: 8px;
  padding: 0 24px 20px;
}
</style>
