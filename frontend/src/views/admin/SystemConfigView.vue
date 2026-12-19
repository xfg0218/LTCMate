<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('config.title') }}</h1>
        <p class="page-subtitle">{{ $t('config.subtitle') }}</p>
      </div>
    </div>

    <div class="config-layout">
      <div class="config-card">
        <h3 class="config-section-title">{{ $t('config.basic') }}</h3>
        <div class="form-group">
          <label class="form-label">{{ $t('config.platformName') }}</label>
          <input class="form-input" v-model="form.platformName" />
        </div>
        <div class="form-group">
          <label class="form-label">{{ $t('config.platformSubtitle') }}</label>
          <input class="form-input" v-model="form.platformSubtitle" />
        </div>
        <div class="form-group">
          <label class="form-label">{{ $t('config.announcement') }}</label>
          <textarea class="form-textarea" v-model="form.announcement" rows="3" :placeholder="$t('config.announcementPlaceholder')" />
          <span class="form-hint">{{ $t('config.announcementHint') }}</span>
        </div>
        <div class="form-group">
          <label class="form-label">{{ $t('config.pageSize') }}</label>
          <select class="form-select" v-model.number="form.pageSize">
            <option :value="10">10</option>
            <option :value="20">20</option>
            <option :value="50">50</option>
            <option :value="100">100</option>
          </select>
        </div>

        <div class="config-actions">
          <button class="btn btn-outline" @click="handleReset">{{ $t('config.reset') }}</button>
          <button class="btn btn-primary" :disabled="saving" @click="handleSave">
            {{ saving ? $t('common.saving') : $t('common.save') }}
          </button>
        </div>
      </div>

      <div class="config-card">
        <h3 class="config-section-title">{{ $t('config.preview') }}</h3>
        <div class="preview-box">
          <div class="preview-brand">
            <div class="preview-icon">L</div>
            <div>
              <div class="preview-name">{{ form.platformName || 'LTCMate' }}</div>
              <div class="preview-subtitle">{{ form.platformSubtitle || $t('config.systemView.defaultSubtitle') }}</div>
            </div>
          </div>
          <div v-if="form.announcement" class="preview-announcement">
            <span class="preview-announcement-label">📢</span>
            <span>{{ form.announcement }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const appStore = useAppStore()
const toast = useToast()

const saving = ref(false)
const form = reactive({
  platformName: appStore.config.platformName,
  platformSubtitle: appStore.config.platformSubtitle,
  announcement: appStore.config.announcement,
  pageSize: appStore.config.pageSize
})

function handleSave() {
  saving.value = true
  appStore.saveConfig({
    platformName: form.platformName,
    platformSubtitle: form.platformSubtitle,
    announcement: form.announcement,
    pageSize: form.pageSize
  })
  saving.value = false
  toast.success(t('config.saveSuccess'))
}

function handleReset() {
  if (!confirm(t('config.systemView.resetConfirm'))) return
  appStore.resetConfig()
  form.platformName = appStore.config.platformName
  form.platformSubtitle = appStore.config.platformSubtitle
  form.announcement = appStore.config.announcement
  form.pageSize = appStore.config.pageSize
  toast.success(t('config.systemView.resetSuccess'))
}
</script>

<style scoped>
.config-layout {
  display: grid;
  grid-template-columns: 1fr 360px;
  gap: 24px;
}
.config-card {
  background: var(--surface);
  border: 1px solid var(--border-light);
  border-radius: var(--radius);
  padding: 24px;
}
.config-section-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--ink);
  margin: 0 0 20px;
}
.form-group {
  margin-bottom: 18px;
}
.form-label {
  display: block;
  font-size: 13px;
  font-weight: 500;
  color: var(--text-secondary);
  margin-bottom: 6px;
}
.form-input, .form-textarea, .form-select {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm, 6px);
  font-size: 14px;
  color: var(--ink);
  background: var(--surface);
  transition: border-color 0.15s, box-shadow 0.15s;
}
.form-input:focus, .form-textarea:focus, .form-select:focus {
  outline: none;
  border-color: var(--primary);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--primary) 15%, transparent);
}
.form-textarea {
  resize: vertical;
  min-height: 80px;
}
.form-hint {
  font-size: 12px;
  color: var(--text-tertiary);
  margin-top: 4px;
  display: block;
}
.config-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 8px;
}

/* Preview */
.preview-box {
  background: var(--bg-muted);
  border-radius: var(--radius-sm);
  padding: 20px;
}
.preview-brand {
  display: flex;
  align-items: center;
  gap: 12px;
}
.preview-icon {
  width: 44px;
  height: 44px;
  border-radius: 10px;
  background: var(--primary);
  color: white;
  display: grid;
  place-items: center;
  font-size: 20px;
  font-weight: 700;
}
.preview-name {
  font-size: 16px;
  font-weight: 600;
  color: var(--ink);
}
.preview-subtitle {
  font-size: 12px;
  color: var(--text-tertiary);
  margin-top: 2px;
}
.preview-announcement {
  margin-top: 16px;
  padding: 10px 14px;
  background: color-mix(in srgb, var(--warning) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--warning) 20%, transparent);
  border-radius: var(--radius-sm);
  font-size: 13px;
  color: var(--text-secondary);
  display: flex;
  align-items: flex-start;
  gap: 8px;
}
.preview-announcement-label {
  flex-shrink: 0;
}

@media (max-width: 768px) {
  .config-layout {
    grid-template-columns: 1fr;
  }
}
</style>
