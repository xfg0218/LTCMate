<template>
  <div class="m-page">
    <header class="m-subhead">
      <router-link to="/m" class="m-back">‹</router-link>
      <span class="m-title">{{ $t('mobile.approvals') }}</span>
      <span class="m-refresh" @click="load">⟳</span>
    </header>

    <div class="m-tabs">
      <button v-for="tab in tabs" :key="tab.key" class="m-tab" :class="{ active: tab.key === activeTab }" @click="switchTab(tab.key)">
        {{ tab.label }}
      </button>
    </div>

    <div class="m-body">
      <div v-if="loading" class="m-loading">{{ $t('mobile.loading') }}</div>
      <div v-else-if="list.length === 0" class="m-empty">{{ $t('approval.noData') }}</div>

      <div v-for="a in list" :key="a.id" class="m-card" :class="{ expanded: expanded === a.id }">
        <div class="m-card-head" @click="toggle(a)">
          <div class="m-card-main">
            <div class="m-card-title">{{ a.title }}</div>
            <div class="m-card-meta">
              <span class="m-tag">{{ $t('approval.typeLabels.' + (a.type || 'custom')) }}</span>
              <span>{{ $t('approval.applicant') }}: {{ a.applicantName || '-' }}</span>
            </div>
          </div>
          <span class="m-status" :class="'st-' + a.status">{{ statusLabel(a.status) }}</span>
        </div>

        <div v-if="expanded === a.id" class="m-card-body">
          <div v-if="a.desc" class="m-desc">{{ a.desc }}</div>

          <div v-if="stepsMap[a.id] && stepsMap[a.id].length" class="m-steps">
            <div v-for="(s, i) in stepsMap[a.id]" :key="s.id" class="m-step">
              <span class="m-step-dot" :class="'dot-' + s.status">{{ i + 1 }}</span>
              <div class="m-step-info">
                <div class="m-step-name">{{ s.nodeName || s.nodeKey }}</div>
                <div class="m-step-meta">{{ s.approverName }} · {{ stepLabel(s.status) }}</div>
                <div v-if="s.comment" class="m-step-comment">{{ s.comment }}</div>
              </div>
            </div>
          </div>

          <template v-if="a.status === 'pending' && canAct(a)">
            <textarea v-model="comment" class="m-input" :placeholder="$t('approval.commentOptional')" rows="2"></textarea>
            <div class="m-actions">
              <button class="m-btn m-btn-reject" :disabled="acting" @click="act(a, 'reject')">{{ $t('approval.reject') }}</button>
              <button class="m-btn m-btn-approve" :disabled="acting" @click="act(a, 'approve')">{{ $t('approval.approve') }}</button>
            </div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useCommonStore } from '@/stores/common'
import { useToast } from '@/composables/useToast'
import { useApprovalActions } from '@/composables/useApprovalActions'

const { t } = useI18n()
const appStore = useAppStore()
const commonStore = useCommonStore()
const toast = useToast()
// P2：审批操作逻辑统一走共享 composable（原与桌面端双写且分化）
const { canAct: canActBase, act: actApproval } = useApprovalActions()

const myId = computed(() => appStore.user?.id)
const loading = ref(false)
const acting = ref(false)
const activeTab = ref('pending')
const expanded = ref(null)
const stepsMap = ref({})
const comment = ref('')

const tabs = computed(() => [
  { key: 'pending', label: t('approval.pending') },
  { key: 'mine', label: t('mobile.initiatedByMe') },
  { key: 'all', label: t('approval.all') },
])

const list = computed(() => {
  const all = commonStore.approvals || []
  if (activeTab.value === 'pending') return all.filter(a => a.status === 'pending')
  if (activeTab.value === 'mine') return all.filter(a => a.applicantId === myId.value)
  return all
})

function statusLabel(s) {
  if (s === 'pending') return t('approval.pending')
  if (s === 'approved') return t('approval.approved')
  if (s === 'rejected') return t('approval.rejected')
  return s
}

function stepLabel(s) {
  if (s === 'pending') return t('approval.pending')
  if (s === 'waiting') return t('approval.waiting')
  if (s === 'approved') return t('approval.approved')
  if (s === 'rejected') return t('approval.rejected')
  if (s === 'skipped') return t('approval.skipped')
  if (s === 'delegated') return t('approval.delegated')
  return s
}

async function load() {
  loading.value = true
  try {
    await commonStore.fetchApprovals()
  } catch {
    toast.error(t('approval.loadFailed'))
  } finally {
    loading.value = false
  }
}

function switchTab(key) {
  activeTab.value = key
  expanded.value = null
}

async function toggle(a) {
  expanded.value = expanded.value === a.id ? null : a.id
  comment.value = ''
  if (expanded.value === a.id && !stepsMap.value[a.id]) {
    try {
      const steps = await commonStore.fetchApprovalSteps(a.id)
      stepsMap.value[a.id] = Array.isArray(steps) ? steps : []
    } catch { /* 无步骤则为单级审批 */ }
  }
}

// 是否可操作：委托共享 composable 判定（多级步骤审批人 / 单级指定审批人 / 管理员兜底）
function canAct(a) {
  return canActBase(a, stepsMap.value[a.id])
}

async function act(a, action) {
  acting.value = true
  try {
    await actApproval(a, stepsMap.value[a.id] || [], action, comment.value)
    toast.success(action === 'approve' ? t('approval.approvedMsg') : t('approval.rejectedMsg'))
    expanded.value = null
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || t('approval.actionFailed'))
  } finally {
    acting.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.m-page { min-height: 100vh; background: #f5f6f8; }
.m-subhead {
  position: sticky; top: 0; z-index: 10;
  display: flex; align-items: center; gap: 12px;
  padding: 14px 16px; background: #fff; border-bottom: 1px solid #eee;
}
.m-back { font-size: 26px; line-height: 1; color: #333; text-decoration: none; }
.m-title { flex: 1; font-size: 17px; font-weight: 600; }
.m-refresh { font-size: 20px; color: #666; cursor: pointer; }
.m-tabs { display: flex; gap: 8px; padding: 12px 16px 0; }
.m-tab {
  flex: 1; padding: 8px 0; border: none; border-radius: 8px;
  background: #fff; color: #666; font-size: 14px; cursor: pointer;
}
.m-tab.active { background: #1a73e8; color: #fff; font-weight: 600; }
.m-body { padding: 12px 16px 40px; display: flex; flex-direction: column; gap: 10px; }
.m-loading, .m-empty { text-align: center; color: #999; padding: 48px 0; font-size: 14px; }
.m-card { background: #fff; border-radius: 12px; overflow: hidden; box-shadow: 0 1px 3px rgba(0,0,0,.05); }
.m-card-head { display: flex; align-items: center; gap: 8px; padding: 14px; cursor: pointer; }
.m-card-main { flex: 1; min-width: 0; }
.m-card-title { font-size: 15px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.m-card-meta { display: flex; align-items: center; gap: 8px; font-size: 12px; color: #888; margin-top: 4px; }
.m-tag { background: #eef4ff; color: #1a73e8; border-radius: 4px; padding: 1px 6px; font-size: 11px; }
.m-status { font-size: 12px; font-weight: 600; flex-shrink: 0; }
.st-pending { color: #d35400; }
.st-approved { color: #27ae60; }
.st-rejected { color: #e5484d; }
.m-card-body { padding: 0 14px 14px; border-top: 1px dashed #eee; }
.m-desc { font-size: 13px; color: #555; margin: 10px 0; }
.m-steps { margin: 10px 0; }
.m-step { display: flex; gap: 10px; padding: 6px 0; }
.m-step-dot {
  width: 22px; height: 22px; border-radius: 50%; flex-shrink: 0;
  font-size: 12px; line-height: 22px; text-align: center;
  background: #eee; color: #888;
}
.dot-pending { background: #fff3e0; color: #d35400; font-weight: 700; }
.dot-approved { background: #e6f7ee; color: #27ae60; }
.dot-rejected { background: #fde8e8; color: #e5484d; }
.dot-waiting { background: #f0f0f0; color: #aaa; }
.m-step-name { font-size: 13px; font-weight: 600; }
.m-step-meta { font-size: 12px; color: #888; }
.m-step-comment { font-size: 12px; color: #666; background: #f7f7f8; border-radius: 6px; padding: 4px 8px; margin-top: 3px; }
.m-input {
  width: 100%; box-sizing: border-box; margin-top: 8px;
  border: 1px solid #ddd; border-radius: 8px; padding: 8px 10px; font-size: 14px; resize: none;
}
.m-actions { display: flex; gap: 10px; margin-top: 10px; }
.m-btn { flex: 1; padding: 11px 0; border: none; border-radius: 8px; font-size: 15px; font-weight: 600; cursor: pointer; }
.m-btn:disabled { opacity: .5; }
.m-btn-approve { background: #27ae60; color: #fff; }
.m-btn-reject { background: #fde8e8; color: #e5484d; }
</style>
