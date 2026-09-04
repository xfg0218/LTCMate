<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('opportunity.board') }}</h1>
        <p class="page-subtitle">{{ $t('opportunity.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="$router.push('/approvals')">审批管理</button>
        <button class="btn btn-primary" v-perm="'opportunity:edit'" @click="openCreate">+ {{ $t('opportunity.create') }}</button>
      </div>
    </div>

    <!-- Board Stats -->
    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
    <div class="opp-board-header">
      <div class="opp-board-stats">
        <div class="opp-board-stat">
          <div class="opp-board-stat-label">{{ $t('opportunity.totalPipeline') }}</div>
          <div class="opp-board-stat-value">¥{{ formatAmount(dataStore.totalPipeline) }}</div>
        </div>
        <div class="opp-board-stat">
          <div class="opp-board-stat-label">{{ $t('opportunity.weightedPipeline') }}</div>
          <div class="opp-board-stat-value">¥{{ formatAmount(dataStore.weightedPipeline) }}</div>
        </div>
        <div class="opp-board-stat">
          <div class="opp-board-stat-label">{{ $t('opportunity.totalCount') }}</div>
          <div class="opp-board-stat-value">{{ dataStore.opportunities.length }}</div>
        </div>
        <div class="opp-board-stat">
          <div class="opp-board-stat-label">待审批</div>
          <div class="opp-board-stat-value">{{ dataStore.pendingApprovals.length }}</div>
        </div>
      </div>
    </div>

    <!-- Kanban Board -->
    <div class="kanban">
      <div
        v-for="stage in kanbanStages"
        :key="stage.key"
        class="kanban-column"
        :class="{
          'drop-active': dragTargetStage === stage.key && canDrop(stage.key),
          'drop-invalid': dragTargetStage === stage.key && !canDrop(stage.key),
          'stage-terminal': stage.isTerminal
        }"
      >
        <div class="kanban-col-header">
          <div class="col-header-left">
            <span class="stage-dot" :style="{ background: stage.color }"></span>
            <span>{{ stage.label }}</span>
            <span v-if="stage.stdCode && stage.stdCode !== '-'" class="stage-std" :title="stage.stdLabel">{{ stage.stdCode }}</span>
            <span class="stage-prob">{{ stage.probability }}%</span>
          </div>
          <span class="count">{{ getStageOpps(stage.key).length }}</span>
        </div>
        <div
          class="kanban-col-body"
          :class="{ 'drop-zone': isDragging }"
          @dragover.prevent="onDragOver(stage.key)"
          @dragleave="onDragLeave"
          @drop="onDrop(stage.key, $event)"
        >
          <div v-if="getStageOpps(stage.key).length === 0" class="kanban-empty">
            {{ isDragging ? '拖拽商机卡片到此处' : '暂无商机' }}
          </div>
          <div
            v-for="opp in getStageOpps(stage.key)"
            :key="opp.id"
            class="kanban-card-wrap"
          >
            <OpportunityCard
              :opp="opp"
              :stage-color="getStageColor(opp.stage)"
              :stage-label="getStageLabel(opp.stage)"
              @click="goDetail"
              @drag="onCardDrag"
            />
            <div class="kanban-card-actions" @click.stop>
              <button class="btn-ghost btn-sm" @click="openEdit(opp)">✎</button>
              <button class="btn-ghost btn-sm" @click="handleDelete(opp)">✕</button>
            </div>
          </div>
        </div>
      </div>
    </div>
    </template>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal">
          <div class="modal-header">
            <h3>{{ editingId ? '编辑商机' : '新建商机' }}</h3>
            <button class="btn-ghost btn-icon" @click="showModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">商机名称 *</label>
              <input class="form-input" :class="{ 'input-error': formErrors.name }" v-model="form.name"
                placeholder="商机名称" @blur="touchField('name')" />
              <div v-if="formErrors.name" class="field-error">{{ formErrors.name }}</div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">客户</label>
                <select class="form-input" v-model="form.customerId">
                  <option value="">请选择客户</option>
                  <option v-for="c in dataStore.customers" :key="c.id" :value="c.id">{{ c.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">金额 (万元)</label>
                <input class="form-input" :class="{ 'input-error': formErrors.amount }" type="number"
                  v-model.number="form.amount" placeholder="金额" @blur="touchField('amount')" />
                <div v-if="formErrors.amount" class="field-error">{{ formErrors.amount }}</div>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">阶段</label>
                <select class="form-input" v-model="form.stage">
                  <option v-for="s in kanbanStages" :key="s.key" :value="s.key">{{ s.label }}{{ s.isTerminal ? '（需审批）' : '' }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">赢单概率 (%)</label>
                <input class="form-input" :class="{ 'input-error': formErrors.probability }" type="number" min="0" max="100"
                  v-model.number="form.probability" @blur="touchField('probability')" />
                <div v-if="formErrors.probability" class="field-error">{{ formErrors.probability }}</div>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">客户预算（#180 预算摸底）</label>
                <input class="form-input" :class="{ 'input-error': formErrors.customerBudget }" type="number" min="0"
                  v-model.number="form.customerBudget" placeholder="客户预算金额" @blur="touchField('customerBudget')" />
                <div v-if="formErrors.customerBudget" class="field-error">{{ formErrors.customerBudget }}</div>
              </div>
              <div class="form-group">
                <label class="form-label">预算来源</label>
                <select class="form-input" v-model="form.budgetSource">
                  <option value="">—</option>
                  <option value="direct">客户直说</option>
                  <option value="bid_file">招标文件</option>
                  <option value="history">历史参考</option>
                  <option value="industry">行业基准</option>
                  <option value="indirect">间接了解</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">价格敏感度</label>
              <select class="form-input" v-model="form.priceSensitivity">
                <option value="">—</option>
                <option value="high">高</option>
                <option value="mid">中</option>
                <option value="low">低</option>
              </select>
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

    <!-- 疑似重复商机确认弹窗（#94 创建查重） -->
    <Teleport to="body">
      <div v-if="showDupModal" class="modal-overlay" @click.self="showDupModal = false">
        <div class="modal">
          <div class="modal-header">
            <h3>疑似重复商机</h3>
            <button class="btn-ghost btn-icon" @click="showDupModal = false">✕</button>
          </div>
          <div class="modal-body">
            <p class="dup-hint">检测到已存在以下相似商机，请确认是否与本次新建重复：</p>
            <div class="dup-list">
              <div v-for="(d, i) in dupList" :key="d.id || i" class="dup-item">
                <div class="dup-item-main">
                  <strong>{{ d.name }}</strong>
                  <span class="dup-num">{{ d.oppNumber || '—' }}</span>
                </div>
                <div class="dup-item-meta">
                  负责人：{{ d.owner || '—' }} · 阶段：{{ getStageLabel(d.stage) || d.stage || '—' }} · 金额：¥{{ (d.amount || 0).toLocaleString() }}
                </div>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showDupModal = false">取消</button>
            <button class="btn btn-primary" @click="confirmForceCreate" :disabled="dupSubmitting">
              {{ dupSubmitting ? '...' : '确认非重复，继续创建' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Stage Transition Confirmation Dialog -->
    <Teleport to="body">
      <div v-if="showTransitionDialog" class="modal-overlay" @click.self="showTransitionDialog = false">
        <div class="modal">
          <div class="modal-header">
            <h3>确认推进阶段</h3>
            <button class="btn-ghost btn-icon" @click="showTransitionDialog = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="transition-info">
              <div class="transition-from">
                <span class="transition-label">当前阶段</span>
                <span class="transition-stage" :style="{ color: getStageColor(transitionFromStage) }">
                  {{ getStageLabel(transitionFromStage) }}
                </span>
              </div>
              <div class="transition-arrow">→</div>
              <div class="transition-to">
                <span class="transition-label">目标阶段</span>
                <span class="transition-stage" :style="{ color: getStageColor(transitionToStage) }">
                  {{ getStageLabel(transitionToStage) }}
                </span>
              </div>
            </div>
            <p class="transition-opp-name">{{ transitionOpp?.name }}</p>
            <p class="transition-hint" v-if="isTargetTerminal">
              ⚠️ 此操作将关闭该商机，无法通过拖拽再次移动。
            </p>
            <div class="form-group">
              <label class="form-label">备注（可选）</label>
              <input class="form-input" v-model="transitionComment" placeholder="填写备注..." />
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showTransitionDialog = false">取消</button>
            <button class="btn btn-primary" @click="confirmTransition" :disabled="transitionSubmitting">
              {{ transitionSubmitting ? '...' : '确认推进' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'
import { useOpportunityStages } from '@/composables/useOpportunityStages'
import { useFormValidation, v } from '@/composables/useFormValidation'
import OpportunityCard from '@/components/opportunity/OpportunityCard.vue'

const router = useRouter()
const dataStore = useDataStore()
const toast = useToast()
const showModal = ref(false)
const editingId = ref(null)
const submitting = ref(false)
const loading = ref(true)
const form = reactive({ name: '', customerId: '', amount: 0, stage: 'discovery', probability: 20, customerBudget: null, budgetSource: '', priceSensitivity: '' })

// P2 字段级校验（激活 useFormValidation，替代"仅按钮 disabled"）
const { errors: formErrors, touch: touchField, validateAll: validateForm } = useFormValidation(form, {
  name: [v.required('请输入商机名称')],
  amount: [v.min(0, '金额不能为负')],
  probability: [v.min(0, '赢单概率不能小于 0'), v.max(100, '赢单概率不能大于 100')],
  customerBudget: [v.min(0, '客户预算不能为负')]
})

// 创建查重（#94）
const showDupModal = ref(false)
const dupList = ref([])
const dupSubmitting = ref(false)
const pendingPayload = ref(null)

// Shared stage definitions
const { kanbanStages, getStageLabel, getStageColor, isTerminalStage, canTransition } = useOpportunityStages()

// Drag & drop state
const isDragging = ref(false)
const dragTargetStage = ref(null)
const draggedOppId = ref(null)

// Transition confirmation dialog
const showTransitionDialog = ref(false)
const transitionFromStage = ref('')
const transitionToStage = ref('')
const transitionOpp = ref(null)
const transitionComment = ref('')
const transitionSubmitting = ref(false)

onMounted(async () => {
  if (!dataStore.loaded) {
    try { await dataStore.fetchAll() } catch (e) { toast.error('加载失败') }
  }
  loading.value = false
})

function getStageOpps(stage) {
  return dataStore.opportunities.filter(o => o.stage === stage)
}

function formatAmount(val) {
  if (val >= 10000) return (val / 10000).toFixed(1) + '万'
  return Math.round(val).toLocaleString()
}

function goDetail(opp) {
  router.push(`/opportunities/${opp.id}`)
}

// ─── Drag & Drop ──────────────────────────

function canDrop(stageKey) {
  if (!draggedOppId.value) return true
  const opp = dataStore.opportunities.find(o => o.id === draggedOppId.value)
  if (!opp) return false
  return canTransition(opp.stage, stageKey)
}

function onCardDrag({ opp, action }) {
  if (action === 'start') {
    isDragging.value = true
    draggedOppId.value = opp.id
  } else if (action === 'end') {
    isDragging.value = false
    dragTargetStage.value = null
    draggedOppId.value = null
  }
}

function onDragOver(stageKey) {
  dragTargetStage.value = stageKey
}

function onDragLeave(e) {
  if (!e.currentTarget.contains(e.relatedTarget)) {
    dragTargetStage.value = null
  }
}

const isTargetTerminal = ref(false)

async function onDrop(stageKey, e) {
  dragTargetStage.value = null
  isDragging.value = false

  const oppId = e.dataTransfer.getData('text/plain')
  if (!oppId) return

  const opp = dataStore.opportunities.find(o => o.id === oppId)
  if (!opp || opp.stage === stageKey) return
  if (!canTransition(opp.stage, stageKey)) {
    toast.error('无法移到此阶段')
    return
  }

  // Show confirmation dialog for terminal stages or for all transitions
  transitionOpp.value = opp
  transitionFromStage.value = opp.stage
  transitionToStage.value = stageKey
  transitionComment.value = ''
  isTargetTerminal.value = isTerminalStage(stageKey)
  showTransitionDialog.value = true
  draggedOppId.value = null
}

async function confirmTransition() {
  if (!transitionOpp.value) return
  transitionSubmitting.value = true
  try {
    const res = await dataStore.moveOpportunityStage(
      transitionOpp.value.id,
      transitionToStage.value,
      transitionComment.value.trim()
    )
    if (res?.pendingApproval) {
      toast.success('已提交关闭审批，待管理层通过后生效')
    } else {
      toast.success(`已移至「${getStageLabel(transitionToStage.value)}」`)
    }
    showTransitionDialog.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || '移动失败')
  } finally {
    transitionSubmitting.value = false
  }
}

// ─── CRUD ─────────────────────────────────

function resetForm() {
  form.name = ''; form.customerId = ''; form.amount = 0
  form.stage = 'discovery'; form.probability = 20
  form.customerBudget = null; form.budgetSource = ''; form.priceSensitivity = ''
  Object.keys(formErrors).forEach(k => { formErrors[k] = '' })
}

function openCreate() {
  editingId.value = null
  resetForm()
  showModal.value = true
}

function openEdit(opp) {
  editingId.value = opp.id
  form.name = opp.name; form.customerId = opp.customerId
  form.amount = opp.amount; form.stage = opp.stage; form.probability = opp.probability
  form.customerBudget = opp.customerBudget ?? null
  form.budgetSource = opp.budgetSource || ''
  form.priceSensitivity = opp.priceSensitivity || ''
  showModal.value = true
}

async function handleSubmit() {
  // P2：提交前字段级校验（原仅 !form.name 粗判）
  if (!validateForm()) {
    toast.warning('请检查表单中标红的字段')
    return
  }
  submitting.value = true
  try {
    const payload = {
      ...form,
      customerName: dataStore.getCustomerById(form.customerId)?.name || '',
      amount: Number(form.amount)
    }
    if (editingId.value) {
      const res = await dataStore.updateOpportunity(editingId.value, payload)
      if (res?.pendingApproval) {
        toast.success('保存成功；关闭/转交已转为审批，待管理层通过后生效')
      } else {
        toast.success('更新成功')
      }
      showModal.value = false
    } else {
      // #94：创建走查重接口，命中时弹出疑似重复确认弹窗
      const res = await dataStore.createOpportunityWithCheck(payload)
      if (res.ok) {
        toast.success('创建成功')
        showModal.value = false
      } else {
        pendingPayload.value = payload
        dupList.value = res.duplicates || []
        showDupModal.value = true
      }
    }
  } catch (e) {
    toast.error(e.response?.data?.message || '操作失败')
  } finally {
    submitting.value = false
  }
}

// #94：确认非重复后以 force:true 强制创建
async function confirmForceCreate() {
  if (!pendingPayload.value) return
  dupSubmitting.value = true
  try {
    const res = await dataStore.createOpportunityWithCheck({ ...pendingPayload.value, force: true })
    if (res.ok) {
      toast.success('创建成功')
      showDupModal.value = false
      showModal.value = false
      pendingPayload.value = null
    }
  } catch (e) {
    toast.error(e.response?.data?.message || '创建失败')
  } finally {
    dupSubmitting.value = false
  }
}

async function handleDelete(opp) {
  if (!confirm(`确定删除商机「${opp.name}」？`)) return
  try {
    await dataStore.deleteOpportunity(opp.id)
    toast.success('删除成功')
  } catch (e) {
    toast.error('删除失败')
  }
}
</script>

<style scoped>
/* P2：字段级校验错误样式 */
.field-error {
  margin-top: 4px;
  font-size: 12px;
  color: var(--danger, #d05045);
  line-height: 1.4;
}
.input-error {
  border-color: var(--danger, #d05045) !important;
  box-shadow: 0 0 0 2px var(--danger-soft, rgba(208, 80, 69, .12));
}

.modal-overlay {
  position: fixed; inset: 0; z-index: 1000;
  background: rgba(0,0,0,.45); backdrop-filter: blur(4px);
  display: grid; place-items: center;
}
.modal-card {
  background: var(--bg-card, #fff); border-radius: 12px;
  width: 520px; max-width: 92vw; max-height: 90vh; overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0,0,0,.2);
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
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }

/* Kanban drag & drop */
.kanban-column {
  transition: opacity 0.2s;
}
.kanban-column.drop-active .kanban-col-body {
  background: color-mix(in srgb, var(--primary) 8%, transparent);
  border-color: var(--primary);
  box-shadow: inset 0 0 0 2px var(--primary);
}
.kanban-column.drop-invalid .kanban-col-body {
  background: color-mix(in srgb, #ef4444 8%, transparent);
  border-color: #ef4444;
  box-shadow: inset 0 0 0 2px #ef4444;
}
.kanban-column.stage-terminal {
  opacity: 0.9;
}
.kanban-col-body.drop-zone {
  transition: background 0.2s, border-color 0.2s, box-shadow 0.2s;
  min-height: 120px;
}
.kanban-empty {
  text-align: center;
  color: var(--text-tertiary);
  font-size: 13px;
  padding: 24px 12px;
  border: 2px dashed var(--border-light);
  border-radius: 8px;
  transition: border-color 0.2s, color 0.2s;
}

/* Card wrapper & actions */
.kanban-card-wrap {
  position: relative;
}
.kanban-card-actions {
  position: absolute;
  top: 4px;
  right: 4px;
  display: flex;
  gap: 2px;
  opacity: 0;
  transition: opacity 0.15s;
  z-index: 2;
}
.kanban-card-wrap:hover .kanban-card-actions {
  opacity: 1;
}

/* Stage dot in header */
.col-header-left {
  display: flex;
  align-items: center;
  gap: 6px;
}
.stage-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}
.stage-prob {
  font-size: 11px;
  font-weight: 500;
  color: var(--text-tertiary);
}
.stage-std {
  font-size: 10px;
  font-weight: 600;
  color: var(--primary);
  background: color-mix(in srgb, var(--primary) 12%, transparent);
  border-radius: 4px;
  padding: 0 4px;
  line-height: 16px;
}

/* Transition confirmation dialog */
.transition-info {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16px;
  padding: 16px;
  background: var(--bg-muted);
  border-radius: 10px;
  margin-bottom: 16px;
}
.transition-from, .transition-to {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}
.transition-label {
  font-size: 11px;
  color: var(--text-tertiary);
}
.transition-stage {
  font-size: 18px;
  font-weight: 700;
}
.transition-arrow {
  font-size: 24px;
  color: var(--text-tertiary);
}
.transition-opp-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--ink);
  margin: 0 0 12px;
  text-align: center;
}
.transition-hint {
  font-size: 13px;
  color: #d97706;
  background: #fef3c7;
  padding: 8px 12px;
  border-radius: 8px;
  margin: 0 0 12px;
}

/* 疑似重复商机确认弹窗（#94） */
.dup-hint {
  font-size: 13px;
  color: var(--text-secondary);
  margin: 0 0 12px;
}
.dup-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 300px;
  overflow-y: auto;
}
.dup-item {
  padding: 10px 12px;
  border: 1px solid var(--border-light);
  border-radius: 8px;
  background: var(--bg-muted);
}
.dup-item-main {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
}
.dup-item-main strong { font-size: 14px; }
.dup-num {
  font-size: 12px;
  color: var(--text-tertiary);
}
.dup-item-meta {
  font-size: 12px;
  color: var(--text-secondary);
}
</style>
