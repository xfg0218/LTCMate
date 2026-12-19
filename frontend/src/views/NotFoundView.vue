<template>
  <div class="nf-page">
    <div class="nf-card">
      <div class="nf-code">404</div>
      <h1 class="nf-title">{{ t('notFound.title') }}</h1>
      <p class="nf-desc">{{ t('notFound.description') }}</p>
      <div class="nf-actions">
        <button class="nf-btn nf-btn-primary" @click="goWorkbench">{{ t('notFound.workbench') }}</button>
        <button class="nf-btn" @click="goBack">{{ t('notFound.goBack') }}</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const router = useRouter()

function goWorkbench() {
  router.push('/workbench')
}

function goBack() {
  if (window.history.length > 1) {
    router.back()
  } else {
    router.push('/workbench')
  }
}
</script>

<style scoped>
.nf-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg, #f6f5f1);
  padding: var(--sp-6, 24px);
}

.nf-card {
  background: var(--surface, #fff);
  border: 1px solid var(--border, #e6e3da);
  border-radius: 16px;
  padding: 56px 64px;
  text-align: center;
  max-width: 480px;
  box-shadow: 0 8px 32px rgba(28, 31, 39, 0.06);
}

.nf-code {
  font-family: var(--font-display, sans-serif);
  font-size: 88px;
  font-weight: 700;
  color: var(--primary, #0e7c66);
  line-height: 1;
  letter-spacing: 4px;
}

.nf-title {
  font-size: 22px;
  font-weight: 600;
  color: var(--ink, #1c1f27);
  margin: 16px 0 8px;
}

.nf-desc {
  font-size: 14px;
  color: var(--text-2, #5c6270);
  margin: 0 0 28px;
  line-height: 1.6;
}

.nf-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
}

.nf-btn {
  padding: 10px 24px;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  border: 1px solid var(--border-strong, #d5d1c5);
  background: var(--surface, #fff);
  color: var(--text, #23262f);
  transition: all 0.18s ease;
}

.nf-btn:hover {
  background: var(--surface-hover, #f1efe9);
}

.nf-btn-primary {
  background: var(--primary, #0e7c66);
  border-color: var(--primary, #0e7c66);
  color: #fff;
}

.nf-btn-primary:hover {
  background: var(--primary-strong, #0a5f4e);
}
</style>
