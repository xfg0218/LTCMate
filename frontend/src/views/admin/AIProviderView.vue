<template>
  <div class="aip-page">
    <div class="aip-header">
      <h2 class="page-title">{{ t('ai.providers') }}</h2>
      <button class="btn btn-primary" @click="openModal()">{{ t('ai.addProvider') }}</button>
    </div>

    <div class="provider-grid" v-if="providers.length">
      <div class="provider-card" v-for="p in providers" :key="p.id" :class="{ disabled: p.status !== 'active' }">
        <div class="card-top">
          <span class="provider-badge" :class="'badge-' + p.provider">{{ p.provider }}</span>
          <span class="provider-status" :class="p.status">{{ p.status === 'active' ? t('ai.active') : t('ai.disabled') }}</span>
        </div>
        <h4>{{ p.name }}</h4>
        <div class="card-info">
          <div><span>{{ t('ai.providerView.model') }}</span> {{ p.model }}</div>
          <div><span>{{ t('ai.providerView.priority') }}</span> {{ p.priority }}</div>
          <div><span>{{ t('ai.providerView.quota') }}</span> {{ p.quotaUsed }}/{{ p.quotaLimit || '∞' }}</div>
          <div v-if="p.isDefault" class="default-tag">&#11088; {{ t('ai.isDefault') }}</div>
        </div>
        <div class="card-actions">
          <button class="btn btn-sm" @click="testProvider(p)" :disabled="testingId === p.id">{{ testingId === p.id ? t('ai.providerView.testing') : t('ai.providerView.testConnection') }}</button>
          <button class="btn btn-sm" @click="openModal(p)">{{ t('common.edit') }}</button>
          <button class="btn btn-sm btn-danger" @click="delProvider(p.id)">{{ t('common.delete') }}</button>
        </div>
      </div>
    </div>
    <div v-else class="empty-state">
      <p>{{ t('ai.noProviders') }}</p>
      <p class="muted">{{ t('ai.noProvidersHint') }}</p>
    </div>

    <!-- Modal -->
    <div class="modal-overlay" v-if="showModal" @click.self="showModal = false">
      <div class="modal">
        <div class="modal-header">
          <h4>{{ editingId ? t('common.edit') : t('ai.addProvider') }}</h4>
          <button class="modal-close" @click="showModal = false">✕</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label class="form-label">{{ t('ai.providerName') }}</label>
            <input class="form-input" v-model="form.name" placeholder="DeepSeek V3" />
          </div>
          <div class="form-row">
            <div class="form-group">
              <label class="form-label">{{ t('ai.providerType') }}</label>
              <select class="form-input" v-model="form.provider">
                <option value="deepseek">DeepSeek</option>
                <option value="qwen">{{ t('ai.providerView.qwen') }}</option>
                <option value="kimi">Kimi</option>
                <option value="hunyuan">{{ t('ai.providerView.hunyuan') }}</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('ai.model') }}</label>
              <input class="form-input" v-model="form.model" :placeholder="defaultModel" />
            </div>
          </div>
          <div class="form-group">
            <label class="form-label">{{ t('ai.apiKey') }}</label>
            <input class="form-input" type="password" v-model="form.apiKey" placeholder="sk-..." />
          </div>
          <div class="form-group">
            <label class="form-label">{{ t('ai.baseUrl') }}</label>
            <input class="form-input" v-model="form.baseUrl" :placeholder="defaultBaseUrl" />
          </div>
          <div class="form-row">
            <div class="form-group">
              <label class="form-label">{{ t('ai.maxTokens') }}</label>
              <input class="form-input" type="number" v-model.number="form.maxTokens" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('ai.priority') }}</label>
              <input class="form-input" type="number" v-model.number="form.priority" />
            </div>
          </div>
          <div class="form-row">
            <div class="form-group">
              <label class="form-label">{{ t('ai.quotaLimit') }}</label>
              <input class="form-input" type="number" v-model.number="form.quotaLimit" />
            </div>
            <div class="form-group" style="display:flex;align-items:flex-end;gap:8px;padding-bottom:4px">
              <label class="form-check">
                <input type="checkbox" v-model="form.isDefault" />
                <span>{{ t('ai.isDefault') }}</span>
              </label>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="showModal = false">{{ t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="saveProvider">{{ t('common.save') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const toast = useToast()

const { t } = useI18n()
const store = useDataStore()

const providers = ref([])
const showModal = ref(false)
const editingId = ref(null)
const testingId = ref(null)

async function testProvider(p) {
  testingId.value = p.id
  try {
    const res = await api.post(`/ai-providers/${p.id}/test`)
    const d = res.data?.data || res.data
    alert(`\u2705 ${t('ai.providerView.connectionSuccess', { provider: d.provider, model: d.model, duration: d.durationMs, reply: d.reply })}`)
  } catch (e) {
    alert(`\u274c ${e?.response?.data?.message || t('ai.providerView.connectionFailed')}`)
  } finally {
    testingId.value = null
  }
}

const form = reactive({
  name: '', provider: 'deepseek', apiKey: '', baseUrl: '',
  model: '', maxTokens: 4096, priority: 0, quotaLimit: 1000, isDefault: false, status: 'active'
})

const defaultModel = ref('deepseek-chat')
const defaultBaseUrl = ref('https://api.deepseek.com/v1/chat/completions')

function openModal(p) {
  if (p) {
    editingId.value = p.id
    Object.assign(form, {
      // 后端已脱敏(apiKey 只回传 ****xxxx):编辑时不回填密钥,留空=保持原密钥不变
      name: p.name, provider: p.provider, apiKey: '', baseUrl: p.baseUrl || '',
      model: p.model || '', maxTokens: p.maxTokens || 4096, priority: p.priority || 0,
      quotaLimit: p.quotaLimit || 1000, isDefault: p.isDefault, status: p.status
    })
  } else {
    editingId.value = null
    Object.assign(form, {
      name: '', provider: 'deepseek', apiKey: '', baseUrl: '',
      model: '', maxTokens: 4096, priority: 0, quotaLimit: 1000, isDefault: false, status: 'active'
    })
  }
  showModal.value = true
}

async function saveProvider() {
  try {
    const payload = { ...form }
    // 密钥留空时不下发 apiKey 字段,后端保持原密钥(避免把脱敏占位/空值写回覆盖真实密钥)
    if (!payload.apiKey) delete payload.apiKey
    if (editingId.value) {
      await store.updateAIProvider(editingId.value, payload)
    } else {
      await store.createAIProvider(payload)
    }
    showModal.value = false
    await loadData()
  } catch (e) {
    console.warn('保存 AI 服务商失败:', e)
    toast.error(e?.response?.data?.message || t('ai.providerView.saveFailed'))
  }
}

async function delProvider(id) {
  if (!confirm(t('common.deleteConfirm'))) return
  await store.deleteAIProvider(id)
  await loadData()
}

async function loadData() {
  try {
    providers.value = await store.fetchAIProviders()
  } catch (e) {
    console.warn('AI 服务商列表加载失败:', e)
    toast.error(t('ai.providerView.loadFailed'))
  }
}

onMounted(loadData)
</script>

<style scoped>
.aip-page { max-width: 900px; margin: 0 auto; padding: 24px; }
.aip-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 24px; }

.provider-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); gap: 16px; }
.provider-card { background: var(--bg-card); border: 1px solid var(--border); border-radius: 12px; padding: 20px; }
.provider-card.disabled { opacity: 0.6; }
.card-top { display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px; }
.provider-badge { font-size: 12px; padding: 2px 8px; border-radius: 6px; font-weight: 600; text-transform: uppercase; }
.badge-deepseek { background: #4f46e5; color: #fff; }
.badge-qwen { background: #0ea5e9; color: #fff; }
.badge-kimi { background: #a855f7; color: #fff; }
.badge-hunyuan { background: #10b981; color: #fff; }
.provider-status { font-size: 12px; padding: 1px 6px; border-radius: 4px; }
.provider-status.active { background: #dcfce7; color: #16a34a; }
.provider-status.disabled { background: #f3f4f6; color: #9ca3af; }
.card-info { font-size: 13px; color: var(--text-secondary); margin: 8px 0; }
.card-info div { margin-bottom: 2px; }
.card-info span { color: var(--text-tertiary); }
.default-tag { color: #f59e0b; font-weight: 600; margin-top: 4px; }
.card-actions { display: flex; gap: 8px; margin-top: 12px; }
.empty-state { text-align: center; padding: 60px 20px; color: var(--text-secondary); }
.muted { color: var(--text-tertiary); font-size: 13px; margin-top: 8px; }
</style>
