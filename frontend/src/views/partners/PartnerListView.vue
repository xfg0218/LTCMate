<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ t('partner.title') }}</h1>
        <p class="page-subtitle">{{ t('partner.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="openCreate">+ {{ t('partner.create') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ t('partner.loading') }}</div>

    <template v-else>
      <!-- Table -->
      <div class="table-wrap" v-if="partners.length">
        <table class="table">
          <thead>
            <tr>
              <th>{{ t('partner.name') }}</th>
              <th>{{ t('partner.type') }}</th>
              <th>{{ t('partner.contactName') }}</th>
              <th>{{ t('partner.phone') }}</th>
              <th>{{ t('partner.commissionRate') }}</th>
              <th>{{ t('partner.status') }}</th>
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
                <button class="btn btn-outline btn-sm" style="margin-right:4px" @click="openCommissions(p)">{{ t('partner.commissionRecords') }}</button>
                <button class="btn-ghost btn-sm" @click="openEdit(p)">✎</button>
                <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="handleDelete(p)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else class="partner-empty">{{ t('partner.empty') }}</div>
    </template>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal" style="width:560px">
          <div class="modal-header">
            <h3>{{ editingId ? t('partner.edit') : t('partner.create') }}</h3>
            <button class="btn-ghost btn-icon" @click="showModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">{{ t('partner.name') }} *</label>
              <input class="form-input" v-model="form.name" :placeholder="t('partner.namePlaceholder')" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ t('partner.type') }}</label>
                <select class="form-input" v-model="form.type">
                  <option value="integrator">{{ t('partner.types.integrator') }}</option>
                  <option value="isv">{{ t('partner.types.isv') }}</option>
                  <option value="channel">{{ t('partner.types.channel') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('partner.commissionRate') }} (%)</label>
                <input class="form-input" type="number" min="0" max="100" v-model.number="form.commissionRate" :placeholder="t('partner.commissionRatePlaceholder')" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ t('partner.contactName') }}</label>
                <input class="form-input" v-model="form.contactName" :placeholder="t('partner.contactNamePlaceholder')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('partner.phone') }}</label>
                <input class="form-input" v-model="form.phone" :placeholder="t('partner.phonePlaceholder')" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('partner.email') }}</label>
              <input class="form-input" v-model="form.email" :placeholder="t('partner.emailPlaceholder')" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('partner.note') }}</label>
              <textarea class="form-input" v-model="form.note" rows="2" :placeholder="t('partner.notePlaceholder')"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">{{ t('partner.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSubmit" :disabled="!form.name || submitting">
              {{ submitting ? '...' : t('partner.save') }}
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
            <h3>{{ t('partner.commissionRecordsTitle', { name: commPartner?.name || '' }) }}</h3>
            <button class="btn-ghost btn-icon" @click="showCommModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div v-if="commLoading" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ t('partner.loading') }}</div>
            <template v-else>
              <div class="table-wrap" v-if="commissions.length">
                <table class="table">
                  <thead>
                    <tr>
                      <th>{{ t('partner.opportunity') }}</th>
                      <th>{{ t('partner.amount') }}</th>
                      <th>{{ t('partner.rate') }}</th>
                      <th>{{ t('partner.status') }}</th>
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
                          {{ cm.status === 'paid' ? t('partner.commissionPaid') : t('partner.commissionPending') }}
                        </span>
                      </td>
                      <td>
                        <button v-if="cm.status === 'pending'" class="btn btn-outline btn-sm" @click="markPaid(cm)">{{ t('partner.markPaid') }}</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
              <div v-else class="partner-empty" style="padding:24px">{{ t('partner.commissionsEmpty') }}</div>
            </template>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showCommModal = false">{{ t('partner.close') }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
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
    toast.error(t('partner.loadFailed'))
  } finally {
    loading.value = false
  }
}

function typeLabel(type) {
  return { integrator: t('partner.types.integrator'), isv: t('partner.types.isv'), channel: t('partner.types.channel') }[type] || type || '—'
}

function statusLabel(status) {
  return { active: t('partner.statuses.active'), inactive: t('partner.statuses.inactive') }[status] || status || t('partner.statuses.active')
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
      toast.success(t('partner.updateSuccess'))
    } else {
      await dataStore.createPartner(payload)
      toast.success(t('partner.createSuccess'))
    }
    showModal.value = false
    await loadPartners()
  } catch (e) {
    toast.error(e.response?.data?.message || t('partner.operationFailed'))
  } finally {
    submitting.value = false
  }
}

async function handleDelete(p) {
  if (!confirm(t('partner.deleteConfirm', { name: p.name }))) return
  try {
    await dataStore.deletePartner(p.id)
    toast.success(t('partner.deleteSuccess'))
    await loadPartners()
  } catch (e) {
    toast.error(t('partner.deleteFailed'))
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
    toast.error(t('partner.commissionsLoadFailed'))
  } finally {
    commLoading.value = false
  }
}

async function markPaid(comm) {
  try {
    await dataStore.markCommissionPaid(comm.id)
    toast.success(t('partner.markPaidSuccess'))
    const detail = await dataStore.fetchPartnerDetail(commPartner.value.id)
    commissions.value = detail?.commissions || []
  } catch (e) {
    toast.error(t('partner.operationFailed'))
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
