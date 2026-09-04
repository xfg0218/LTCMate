<template>
  <div class="error-display">
    <div class="error-icon">!</div>
    <h3 class="error-title">{{ title }}</h3>
    <p v-if="message" class="error-message">{{ message }}</p>
    <button v-if="retryable" class="btn btn-outline btn-sm" @click="$emit('retry')">
      {{ retryText }}
    </button>
  </div>
</template>

<script setup>
defineProps({
  title: { type: String, default: '加载失败' },
  message: { type: String, default: '' },
  retryable: { type: Boolean, default: true },
  retryText: { type: String, default: '重试' }
})
defineEmits(['retry'])
</script>

<style scoped>
.error-display {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px 20px;
  gap: 12px;
  text-align: center;
}
.error-icon {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  background: var(--danger-light, #fef2f2);
  color: var(--danger, #dc2626);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  font-weight: 700;
}
.error-title {
  font: var(--text-lg);
  font-weight: 600;
  color: var(--ink);
  margin: 0;
}
.error-message {
  font: var(--text-sm);
  color: var(--text-secondary);
  margin: 0;
  max-width: 400px;
}
</style>
