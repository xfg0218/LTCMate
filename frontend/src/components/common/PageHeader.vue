<template>
  <div class="page-header">
    <div>
      <h1 class="ph-title">{{ title }}</h1>
      <p v-if="subtitle" class="ph-subtitle">{{ subtitle }}</p>
    </div>
    <div class="ph-actions">
      <slot />
    </div>
  </div>
</template>

<script setup>
defineProps({
  title: { type: String, required: true },
  subtitle: { type: String, default: '' }
})
</script>

<style scoped>
.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 24px;
  flex-wrap: wrap;
}
.ph-title {
  font: var(--text-2xl);
  font-weight: 700;
  color: var(--ink);
  margin: 0;
  line-height: 1.3;
}
.ph-subtitle {
  font: var(--text-sm);
  color: var(--text-tertiary);
  margin: 4px 0 0;
}
.ph-actions {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-shrink: 0;
}
</style>
