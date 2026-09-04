<template>
  <div class="empty-state">
    <div class="empty-icon">{{ icon }}</div>
    <h3 class="empty-title">{{ title }}</h3>
    <p v-if="description" class="empty-desc">{{ description }}</p>
    <slot />
  </div>
</template>

<script setup>
defineProps({
  icon: { type: String, default: '◇' },
  title: { type: String, default: '暂无数据' },
  description: { type: String, default: '' }
})
</script>

<style scoped>
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px 20px;
  gap: 12px;
  text-align: center;
}
.empty-icon {
  font-size: 40px;
  opacity: 0.3;
}
.empty-title {
  font: var(--text-base);
  font-weight: 600;
  color: var(--text-secondary);
  margin: 0;
}
.empty-desc {
  font: var(--text-sm);
  color: var(--text-tertiary);
  margin: 0;
}
</style>
