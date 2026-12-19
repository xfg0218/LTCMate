<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('approvalFlow.title') }}</h1>
        <p class="page-subtitle">{{ $t('approvalFlow.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="openCreate">+ {{ $t('approvalFlow.createFlow') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-else>
      <!-- 折扣权限矩阵（#182）：报价折扣/毛利 → 审批层级配置 -->
      <div class="matrix-card">
        <div class="matrix-head">
          <div>
            <span class="matrix-title">{{ $t('approvalFlow.discountMatrix.title') }}</span>
            <span class="matrix-sub">{{ $t('approvalFlow.discountMatrix.subtitle') }}</span>
          </div>
          <button class="btn btn-sm btn-outline" @click="addDiscountTier">+ {{ $t('approvalFlow.discountMatrix.addTier') }}</button>
        </div>
        <table class="matrix-table">
          <thead>
            <tr>
              <th>{{ $t('approvalFlow.discountMatrix.tierName') }}</th>
              <th>{{ $t('approvalFlow.condition') }}</th>
              <th>{{ $t('approvalFlow.discountMatrix.threshold') }}</th>
              <th>{{ $t('approvalFlow.discountMatrix.approvalLevels') }}</th>
              <th>{{ $t('approvalFlow.priority') }}</th>
              <th>{{ $t('approvalFlow.discountMatrix.status') }}</th>
              <th style="width:170px;">{{ $t('approvalFlow.discountMatrix.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="f in quotationFlows" :key="f.id">
              <td>{{ f.name }}</td>
              <td><code v-if="f.condition">{{ f.condition }}</code><span v-else style="color:var(--text-tertiary)">{{ $t('approvalFlow.discountMatrix.unconditional') }}</span></td>
              <td>
                <template v-if="parseThreshold(f.condition) !== null">
                  <input class="threshold-input" type="number" :value="parseThreshold(f.condition)"
                    @change="saveThreshold(f, $event.target.value)" />
                </template>
                <span v-else style="color:var(--text-tertiary)">—</span>
              </td>
              <td>
                <span v-for="(n, i) in f.nodes" :key="n.key" class="tier-node">
                  {{ i ? ' → ' : '' }}{{ n.name }}
                </span>
              </td>
              <td>{{ f.priority }}</td>
              <td>
                <span class="badge" :class="f.isActive ? 'badge-success' : 'badge-default'"
                  style="cursor:pointer" @click="toggleFlow(f)">
                  {{ f.isActive ? $t('approvalFlow.active') : $t('approvalFlow.inactive') }}
                </span>
              </td>
              <td>
                <button class="btn btn-sm btn-ghost" @click="openEdit(f)">{{ $t('common.edit') }}</button>
              </td>
            </tr>
            <tr v-if="!quotationFlows.length">
              <td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('approvalFlow.discountMatrix.empty') }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="!flows.length" class="card-flat" style="text-align:center;padding:40px;color:var(--text-tertiary)">
        {{ $t('approvalFlow.noFlows') }}
      </div>

      <div class="flow-list">
        <div v-for="f in flows" :key="f.id" class="flow-card">
          <div class="flow-card-head">
            <div>
              <span class="flow-name">{{ f.name }}</span>
              <span class="flow-code">{{ f.code }}</span>
              <span class="badge" :class="f.resourceType ? 'badge-info' : 'badge-default'">
                {{ $t('approvalFlow.resourceTypes.' + f.resourceType, f.resourceType || '-') }}
              </span>
              <span class="badge" :class="f.isActive ? 'badge-success' : 'badge-default'">
                {{ f.isActive ? $t('approvalFlow.active') : $t('approvalFlow.inactive') }}
              </span>
            </div>
            <div class="flow-actions">
              <button class="btn btn-sm btn-outline" @click="openEdit(f)">{{ $t('common.edit') }}</button>
              <button class="btn btn-sm btn-ghost" @click="removeFlow(f)">{{ $t('common.delete') }}</button>
            </div>
          </div>
          <p v-if="f.description" class="flow-desc">{{ f.description }}</p>
          <p v-if="f.condition" class="flow-cond">{{ $t('approvalFlow.condition') }}: <code>{{ f.condition }}</code></p>
          <div class="flow-nodes">
            <div v-for="(n, idx) in f.nodes" :key="n.key" class="flow-node">
              <span class="flow-node-seq">{{ idx + 1 }}</span>
              <div class="flow-node-body">
                <div class="flow-node-name">
                  {{ n.name }}
                  <span v-if="n.condition" class="flow-node-cond">if <code>{{ n.condition }}</code></span>
                </div>
                <div class="flow-node-meta">
                  {{ approverText(n) }} · {{ modeLabel(n.mode) }}
                  <span v-if="n.allowDelegate"> · {{ $t('approvalFlow.allowDelegate') }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- Flow Editor Modal -->
    <Teleport to="body">
      <div v-if="modal.show" class="modal-overlay" @click.self="modal.show = false">
        <div class="modal" style="width:720px;max-height:88vh;overflow-y:auto">
          <div class="modal-header">
            <h3>{{ modal.isEdit ? $t('approvalFlow.editFlow') : $t('approvalFlow.createFlow') }}</h3>
            <button class="btn-ghost btn-icon" @click="modal.show = false">✕</button>
          </div>
          <div class="modal-body">
            <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px">
              <div class="form-group">
                <label class="form-label">{{ $t('approvalFlow.name') }} *</label>
                <input class="form-input" v-model="form.name" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('approvalFlow.code') }} *</label>
                <input class="form-input" v-model="form.code" placeholder="contract_sign" />
              </div>
            </div>
            <div style="display:grid;grid-template-columns:1fr 1fr 1fr;gap:12px">
              <div class="form-group">
                <label class="form-label">{{ $t('approvalFlow.resourceType') }}</label>
                <select class="form-input" v-model="form.resourceType">
                  <option v-for="rt in resourceTypes" :key="rt" :value="rt">{{ $t('approvalFlow.resourceTypes.' + rt) }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('approvalFlow.priority') }}</label>
                <input class="form-input" type="number" v-model.number="form.priority" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('approvalFlow.active') }}</label>
                <select class="form-input" v-model="form.isActive">
                  <option :value="true">{{ $t('approvalFlow.active') }}</option>
                  <option :value="false">{{ $t('approvalFlow.inactive') }}</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('approvalFlow.condition') }}</label>
              <input class="form-input" v-model="form.condition" :placeholder="$t('approvalFlow.conditionHint')" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('approvalFlow.description') }}</label>
              <input class="form-input" v-model="form.description" />
            </div>

            <!-- Nodes editor -->
            <div class="nodes-editor">
              <div class="nodes-editor-head">
                <label class="form-label" style="margin:0">{{ $t('approvalFlow.nodes') }}</label>
                <button class="btn btn-sm btn-outline" @click="addNode">+ {{ $t('approvalFlow.addNode') }}</button>
              </div>
              <div v-for="(n, idx) in form.nodes" :key="idx" class="node-editor-row">
                <div class="node-editor-seq">{{ idx + 1 }}</div>
                <div class="node-editor-fields">
                  <div style="display:grid;grid-template-columns:1fr 1fr;gap:8px">
                    <input class="form-input" v-model="n.name" :placeholder="$t('approvalFlow.nodeName')" />
                    <input class="form-input" v-model="n.key" :placeholder="$t('approvalFlow.nodeKey')" />
                  </div>
                  <div style="display:grid;grid-template-columns:130px 1fr 150px;gap:8px;margin-top:8px">
                    <select class="form-input" v-model="n.approverType">
                      <option value="user">{{ $t('approvalFlow.approverUser') }}</option>
                      <option value="role">{{ $t('approvalFlow.approverRole') }}</option>
                    </select>
                    <select v-if="n.approverType === 'user'" class="form-input" multiple v-model="n.approverIds">
                      <option v-for="u in users" :key="u.id" :value="u.id">{{ u.name }}</option>
                    </select>
                    <input v-else class="form-input" v-model="n.approverRole" :placeholder="$t('approvalFlow.approverRoleCode')" />
                    <select class="form-input" v-model="n.mode">
                      <option value="all">{{ $t('approvalFlow.modeAll') }}</option>
                      <option value="any">{{ $t('approvalFlow.modeAny') }}</option>
                      <option value="sequential">{{ $t('approvalFlow.modeSequential') }}</option>
                    </select>
                  </div>
                  <div style="display:grid;grid-template-columns:1fr auto;gap:8px;margin-top:8px;align-items:center">
                    <input class="form-input" v-model="n.condition" :placeholder="$t('approvalFlow.nodeConditionHint')" />
                    <label class="checkbox-label">
                      <input type="checkbox" v-model="n.allowDelegate" /> {{ $t('approvalFlow.allowDelegate') }}
                    </label>
                  </div>
                </div>
                <div class="node-editor-ops">
                  <button class="btn btn-sm btn-ghost" :disabled="idx === 0" @click="moveNode(idx, -1)">↑</button>
                  <button class="btn btn-sm btn-ghost" :disabled="idx === form.nodes.length - 1" @click="moveNode(idx, 1)">↓</button>
                  <button class="btn btn-sm btn-ghost" @click="form.nodes.splice(idx, 1)">✕</button>
                </div>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="modal.show = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveFlow">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'

const dataStore = useDataStore()
const toast = useToast()
const { t } = useI18n()

const loading = ref(true)
const flows = ref([])
const users = ref([])
const resourceTypes = ['contract', 'opportunity', 'customer', 'quotation', 'order']

// ── 折扣权限矩阵（#182） ──
const quotationFlows = computed(() =>
  (flows.value || []).filter(f => f.resourceType === 'quotation').sort((a, b) => (a.priority || 0) - (b.priority || 0))
)
function parseThreshold(condition) {
  const m = /profitRate\s*<\s*([\d.]+)/.exec(condition || '')
  return m ? Number(m[1]) : null
}
async function reloadFlows() {
  flows.value = await dataStore.fetchApprovalFlows()
}
async function saveThreshold(f, val) {
  const v = Number(val)
  if (Number.isNaN(v)) return
  try {
    await dataStore.updateApprovalFlow(f.id, { condition: `profitRate < ${v}` })
    toast.success(t('approvalFlow.discountMatrix.thresholdUpdated', { name: f.name, value: v }))
    await reloadFlows()
  } catch (e) {
    toast.error(e.response?.data?.message || t('approval.actionFailed'))
  }
}
async function toggleFlow(f) {
  try {
    await dataStore.updateApprovalFlow(f.id, { isActive: !f.isActive })
    await reloadFlows()
  } catch (e) {
    toast.error(e.response?.data?.message || t('approval.actionFailed'))
  }
}
async function addDiscountTier() {
  try {
    await dataStore.createApprovalFlow({
      name: '报价审批（新折扣档位）',
      code: `quotation_approve_tier_${Date.now()}`,
      resourceType: 'quotation',
      description: '折扣权限矩阵新增档位：请按实际毛利阈值与审批人调整',
      priority: 50,
      condition: 'profitRate < 15',
      isActive: false,
      nodes: [{ key: 'director', name: '销售总监审批', approverType: 'role', approverIds: [], approverRole: 'role-director', mode: 'any', allowDelegate: true, condition: '', sort: 1 }],
    })
    toast.success(t('approvalFlow.discountMatrix.tierAdded'))
    await reloadFlows()
  } catch (e) {
    toast.error(e.response?.data?.message || t('approval.actionFailed'))
  }
}

const modal = ref({ show: false, isEdit: false, editId: null })
const form = ref(emptyForm())

function emptyForm() {
  return {
    name: '', code: '', resourceType: 'contract', description: '',
    priority: 100, condition: '', isActive: true, nodes: [],
  }
}
function emptyNode(idx) {
  return {
    key: `node_${idx + 1}`, name: '', approverType: 'user', approverIds: [],
    approverRole: '', mode: 'all', allowDelegate: true, condition: '', sort: idx + 1,
  }
}

onMounted(async () => {
  try {
    const [f, u] = await Promise.all([dataStore.fetchApprovalFlows(), dataStore.fetchUsers()])
    flows.value = f || []
    users.value = u || []
  } catch (e) {
    toast.error(t('approval.actionFailed'))
  } finally {
    loading.value = false
  }
})

function approverText(n) {
  if (n.approverType === 'role') return `${t('approvalFlow.approverRole')}: ${n.approverRole || '-'}`
  const names = (n.approverIds || []).map((id) => users.value.find((u) => u.id === id)?.name || id)
  return names.join(', ') || '-'
}
function modeLabel(mode) {
  return { all: t('approvalFlow.modeAll'), any: t('approvalFlow.modeAny'), sequential: t('approvalFlow.modeSequential') }[mode] || mode
}

function openCreate() {
  form.value = emptyForm()
  form.value.nodes = [emptyNode(0)]
  modal.value = { show: true, isEdit: false, editId: null }
}
function openEdit(f) {
  form.value = {
    name: f.name, code: f.code, resourceType: f.resourceType || 'contract',
    description: f.description || '', priority: f.priority ?? 100,
    condition: f.condition || '', isActive: !!f.isActive,
    nodes: (f.nodes || []).map((n) => ({ ...n, approverIds: [...(n.approverIds || [])] })),
  }
  modal.value = { show: true, isEdit: true, editId: f.id }
}
function addNode() {
  form.value.nodes.push(emptyNode(form.value.nodes.length))
}
function moveNode(idx, dir) {
  const arr = form.value.nodes
  const j = idx + dir
  if (j < 0 || j >= arr.length) return
  ;[arr[idx], arr[j]] = [arr[j], arr[idx]]
}

async function saveFlow() {
  if (!form.value.name || !form.value.nodes.length) {
    toast.error(t('approvalFlow.fillRequired'))
    return
  }
  for (let i = 0; i < form.value.nodes.length; i++) {
    const n = form.value.nodes[i]
    if (!n.key) n.key = `node_${i + 1}`
    n.sort = i + 1
    const hasApprover = n.approverType === 'role' ? !!n.approverRole : (n.approverIds || []).length > 0
    if (!n.name || !hasApprover) {
      toast.error(t('approvalFlow.nodeFillRequired'))
      return
    }
  }
  const payload = { ...form.value }
  try {
    if (modal.value.isEdit) {
      await dataStore.updateApprovalFlow(modal.value.editId, payload)
    } else {
      await dataStore.createApprovalFlow(payload)
    }
    toast.success(t('approvalFlow.saveSuccess'))
    modal.value.show = false
    flows.value = await dataStore.fetchApprovalFlows()
  } catch (e) {
    toast.error(e.response?.data?.message || t('approval.actionFailed'))
  }
}

async function removeFlow(f) {
  if (!confirm(t('approvalFlow.deleteConfirm', { name: f.name }))) return
  try {
    await dataStore.deleteApprovalFlow(f.id)
    toast.success(t('approvalFlow.deleteSuccess'))
    flows.value = await dataStore.fetchApprovalFlows()
  } catch (e) {
    toast.error(e.response?.data?.message || t('approval.actionFailed'))
  }
}
</script>

<style scoped>
.flow-list { display: flex; flex-direction: column; gap: 16px; }
.flow-card {
  background: var(--bg-card);
  border: 1px solid var(--border-light);
  border-radius: 12px;
  padding: 20px;
}
.flow-card-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 12px; }
.flow-name { font-size: 16px; font-weight: 700; margin-right: 8px; }
.flow-code {
  font-family: monospace; font-size: 12px; color: var(--text-tertiary);
  background: var(--bg-muted); padding: 2px 8px; border-radius: 6px; margin-right: 8px;
}
.flow-actions { display: flex; gap: 8px; flex-shrink: 0; }
.flow-desc { font-size: 13px; color: var(--text-secondary); margin: 8px 0 0; }
.flow-cond { font-size: 12px; color: var(--text-secondary); margin: 6px 0 0; }
.flow-cond code, .flow-node-cond code {
  background: var(--bg-muted); padding: 1px 6px; border-radius: 4px; font-size: 11px;
}
.flow-nodes { margin-top: 14px; display: flex; flex-direction: column; gap: 8px; }
.flow-node { display: flex; gap: 10px; align-items: flex-start; }
.flow-node-seq {
  width: 24px; height: 24px; border-radius: 50%; flex-shrink: 0;
  background: var(--primary); color: #fff; font-size: 12px; font-weight: 700;
  display: flex; align-items: center; justify-content: center;
}
.flow-node-body { flex: 1; background: var(--bg-muted); border-radius: 8px; padding: 8px 12px; }
.flow-node-name { font-size: 13px; font-weight: 600; }
.flow-node-cond { margin-left: 8px; font-size: 11px; color: var(--warning-color, #d97706); font-weight: 400; }
.flow-node-meta { font-size: 12px; color: var(--text-secondary); margin-top: 2px; }

.nodes-editor { margin-top: 8px; border-top: 1px dashed var(--border-color); padding-top: 16px; }
.nodes-editor-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; }
.node-editor-row {
  display: flex; gap: 10px; padding: 12px;
  background: var(--bg-muted); border-radius: 8px; margin-bottom: 10px;
}
.node-editor-seq {
  width: 24px; height: 24px; border-radius: 50%; flex-shrink: 0;
  background: var(--primary); color: #fff; font-size: 12px; font-weight: 700;
  display: flex; align-items: center; justify-content: center;
}
.node-editor-fields { flex: 1; }
.node-editor-ops { display: flex; flex-direction: column; gap: 4px; }
.checkbox-label { display: flex; align-items: center; gap: 6px; font-size: 12px; color: var(--text-secondary); white-space: nowrap; }
.form-label { display: block; font-size: 13px; color: var(--text-secondary); margin-bottom: 6px; }
.form-group { margin-bottom: 14px; }

.modal-overlay {
  position: fixed; inset: 0; z-index: 1000;
  background: rgba(0,0,0,.45); backdrop-filter: blur(4px);
  display: grid; place-items: center;
}
.modal-header { display: flex; justify-content: space-between; align-items: center; padding: 20px 24px 0; }
.modal-header h3 { font-size: 16px; font-weight: 600; margin: 0; }
.modal-body { padding: 20px 24px; }
.modal-footer { display: flex; justify-content: flex-end; gap: 8px; padding: 0 24px 20px; }

/* ── #182 折扣权限矩阵 ── */
.matrix-card {
  background: var(--bg-card);
  border: 1px solid var(--border-light);
  border-radius: 12px;
  padding: 20px;
  margin-bottom: 20px;
}
.matrix-head { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 12px; }
.matrix-title { font-size: 16px; font-weight: 700; }
.matrix-sub { display: block; font-size: 12px; color: var(--text-tertiary); margin-top: 2px; }
.matrix-table { width: 100%; border-collapse: collapse; font-size: 13px; }
.matrix-table th {
  text-align: left; font-size: 12px; color: var(--text-tertiary);
  padding: 6px 8px; border-bottom: 1px solid var(--border-light);
}
.matrix-table td { padding: 8px; border-bottom: 1px solid var(--border-light); }
.matrix-table code {
  background: var(--bg-muted); padding: 1px 6px; border-radius: 4px; font-size: 11px;
}
.threshold-input {
  width: 80px; padding: 4px 8px; border: 1px solid var(--border-light);
  border-radius: 6px; font-size: 13px;
}
.tier-node { font-size: 12px; color: var(--text-secondary); }
</style>
