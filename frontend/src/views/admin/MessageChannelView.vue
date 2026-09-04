<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('messageChannel.title') }}</h1>
        <p class="page-subtitle">{{ $t('messageChannel.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="openModal()">+ {{ $t('messageChannel.addChannel') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>{{ $t('common.loading') }}</div>
    </div>

    <template v-else>
      <div class="contract-summary">
        <div class="stat-card">
          <div class="stat-label">{{ $t('common.total') }}</div>
          <div class="stat-value">{{ channels.length }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('messageChannel.statusActive') }}</div>
          <div class="stat-value">{{ channels.filter(c => c.status === 'active').length }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('messageChannel.channelType') }}</div>
          <div class="stat-value">{{ channelTypes.size }}</div>
        </div>
      </div>

      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr>
              <th>{{ $t('messageChannel.channelName') }}</th>
              <th>{{ $t('messageChannel.channelType') }}</th>
              <th>{{ $t('messageChannel.provider') }}</th>
              <th>{{ $t('common.status') }}</th>
              <th>{{ $t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="ch in channels" :key="ch.id">
              <td style="font-weight:500;color:var(--ink)">{{ ch.name }}</td>
              <td><span class="badge" :class="typeBadge(ch.channelType)">{{ typeLabel(ch.channelType) }}</span></td>
              <td>{{ ch.provider || '-' }}</td>
              <td>
                <span class="badge" :class="ch.status === 'active' ? 'badge-success' : 'badge-neutral'">
                  {{ ch.status === 'active' ? $t('messageChannel.statusActive') : $t('messageChannel.statusInactive') }}
                </span>
              </td>
              <td style="white-space:nowrap">
                <button class="btn btn-ghost btn-sm" @click="openModal(ch)" :title="$t('common.edit')">&#x270E;</button>
                <button class="btn btn-ghost btn-sm" :disabled="testingId === ch.id" @click="handleTest(ch.id)" :title="$t('messageChannel.testSend')">
                  {{ testingId === ch.id ? $t('messageChannel.testing') : '&#x2709;' }}
                </button>
                <button class="btn btn-ghost btn-sm" @click="handleDelete(ch.id)" :title="$t('common.delete')" style="color:var(--danger,#ef4444)">&#x2715;</button>
              </td>
            </tr>
            <tr v-if="channels.length === 0">
              <td colspan="5" style="text-align:center;padding:40px;color:var(--text-tertiary)">
                {{ $t('messageChannel.emptyHint') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal">
          <div class="modal-header">
            <h2>{{ editingId ? $t('messageChannel.editChannel') : $t('messageChannel.addChannel') }}</h2>
            <button class="btn-ghost btn-icon" @click="showModal = false">&#x2715;</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label form-required">{{ $t('messageChannel.channelName') }}</label>
              <input class="form-input" v-model="form.name" :placeholder="$t('messageChannel.namePlaceholder')" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('messageChannel.channelType') }}</label>
                <select class="form-select" v-model="form.channelType">
                  <option value="email">Email</option>
                  <option value="sms">SMS</option>
                  <option value="wecom">WeCom</option>
                  <option value="dingtalk">DingTalk</option>
                  <option value="webhook">Webhook</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('common.status') }}</label>
                <select class="form-select" v-model="form.status">
                  <option value="active">{{ $t('messageChannel.statusActive') }}</option>
                  <option value="inactive">{{ $t('messageChannel.statusInactive') }}</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('messageChannel.provider') }}</label>
              <input class="form-input" v-model="form.provider" :placeholder="$t('messageChannel.providerPlaceholder')" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('messageChannel.config') }}</label>
              <textarea class="form-textarea" v-model="form.configJson" rows="4" :placeholder="$t('messageChannel.configPlaceholder')"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" :disabled="saving" @click="handleSave">
              {{ saving ? $t('common.saving') : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const dataStore = useDataStore()
const toast = useToast()

const loading = ref(true)
const saving = ref(false)
const showModal = ref(false)
const editingId = ref(null)
const testingId = ref(null)
const channels = ref([])

const form = ref({
  name: '',
  channelType: 'email',
  provider: '',
  status: 'active',
  configJson: ''
})

const channelTypes = computed(() => new Set(channels.value.map(c => c.channelType)))

function typeLabel(type) {
  return { email: 'Email', sms: 'SMS', wecom: 'WeCom', dingtalk: 'DingTalk', webhook: 'Webhook' }[type] || type
}

function typeBadge(type) {
  return { email: 'badge-primary', sms: 'badge-success', wecom: 'badge-warning', dingtalk: 'badge-info', webhook: 'badge-neutral' }[type] || 'badge-neutral'
}

function openModal(channel) {
  if (channel) {
    editingId.value = channel.id
    form.value = {
      name: channel.name,
      channelType: channel.channelType || 'email',
      provider: channel.provider || '',
      status: channel.status || 'active',
      configJson: typeof channel.config === 'object' ? JSON.stringify(channel.config, null, 2) : (channel.config || '')
    }
  } else {
    editingId.value = null
    form.value = { name: '', channelType: 'email', provider: '', status: 'active', configJson: '' }
  }
  showModal.value = true
}

async function handleSave() {
  if (!form.value.name.trim()) { toast.error(t('messageChannel.nameRequired') || 'Please enter channel name'); return }
  saving.value = true
  try {
    let config = form.value.configJson
    if (config) {
      try { config = JSON.parse(config) } catch { /* keep as string */ }
    }
    const payload = { ...form.value, config }
    if (editingId.value) {
      await dataStore.updateMessageChannel(editingId.value, payload)
      toast.success(t('messageChannel.updated'))
    } else {
      await dataStore.createMessageChannel(payload)
      toast.success(t('messageChannel.created'))
    }
    showModal.value = false
    await loadData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('common.saveFailed'))
  } finally {
    saving.value = false
  }
}

async function handleTest(id) {
  testingId.value = id
  try {
    await dataStore.testMessageChannel(id)
    toast.success(t('messageChannel.testSuccess'))
  } catch (e) {
    toast.error(t('messageChannel.testFailed'))
  } finally {
    testingId.value = null
  }
}

async function handleDelete(id) {
  if (!confirm(t('messageChannel.confirmDelete'))) return
  try {
    await dataStore.deleteMessageChannel(id)
    toast.success(t('messageChannel.deleted'))
    await loadData()
  } catch (e) {
    toast.error(t('common.deleteFailed'))
  }
}

async function loadData() {
  loading.value = true
  try {
    const list = await dataStore.fetchMessageChannels()
    channels.value = Array.isArray(list) ? list : []
  } catch (e) {
    toast.error(t('common.loadFailed'))
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

<style scoped>
.modal-overlay { position: fixed; inset: 0; z-index: 1000; background: rgba(0,0,0,0.45); backdrop-filter: blur(4px); display: grid; place-items: center; }
.modal { background: var(--surface); border-radius: var(--radius); width: 520px; max-width: 92vw; max-height: 90vh; overflow-y: auto; box-shadow: 0 20px 60px rgba(0,0,0,0.2); }
.modal-header { display: flex; justify-content: space-between; align-items: center; padding: 20px 24px 0; }
.modal-header h2 { font: var(--text-lg); font-weight: 600; margin: 0; }
.modal-body { padding: 20px 24px; }
.modal-footer { display: flex; justify-content: flex-end; gap: 8px; padding: 0 24px 20px; }
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.form-group { margin-bottom: 16px; }
.form-label { display: block; font: var(--text-sm); font-weight: 500; color: var(--text-secondary); margin-bottom: 6px; }
.form-required::after { content: ' *'; color: var(--danger, #ef4444); }
.form-input, .form-select { width: 100%; padding: 8px 12px; border: 1px solid var(--border); border-radius: var(--radius-sm, 6px); font: var(--text-sm); color: var(--ink); background: var(--surface); }
.form-input:focus, .form-select:focus { outline: none; border-color: var(--primary); box-shadow: 0 0 0 3px color-mix(in srgb, var(--primary) 15%, transparent); }
.form-textarea { width: 100%; padding: 8px 12px; border: 1px solid var(--border); border-radius: var(--radius-sm, 6px); font: var(--text-sm); color: var(--ink); background: var(--surface); resize: vertical; min-height: 80px; font-family: var(--font-mono, monospace); }
.form-textarea:focus { outline: none; border-color: var(--primary); box-shadow: 0 0 0 3px color-mix(in srgb, var(--primary) 15%, transparent); }

.table-wrap { background: var(--surface); border: 1px solid var(--border-light); border-radius: var(--radius); overflow: hidden; }
.table { width: 100%; border-collapse: collapse; }
.table th { text-align: left; padding: 12px 16px; font: var(--text-xs); font-weight: 600; text-transform: uppercase; letter-spacing: 0.05em; color: var(--text-tertiary); border-bottom: 1px solid var(--border-light); background: var(--bg-muted); }
.table td { padding: 12px 16px; font: var(--text-sm); color: var(--text-secondary); border-bottom: 1px solid var(--border-light); }
.table tr:last-child td { border-bottom: none; }
.table tbody tr:hover { background: var(--bg-muted); }

.badge { display: inline-block; padding: 2px 10px; border-radius: 100px; font: var(--text-xs); font-weight: 600; }
.badge-success { background: color-mix(in srgb, var(--success, #10b981) 15%, transparent); color: var(--success, #10b981); }
.badge-primary { background: color-mix(in srgb, var(--primary) 15%, transparent); color: var(--primary); }
.badge-warning { background: color-mix(in srgb, var(--warning, #f59e0b) 15%, transparent); color: var(--warning, #f59e0b); }
.badge-info { background: color-mix(in srgb, var(--info, #3b82f6) 15%, transparent); color: var(--info, #3b82f6); }
.badge-neutral { background: var(--bg-muted); color: var(--text-tertiary); }
</style>
