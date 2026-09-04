<template>
  <Teleport to="body">
    <div v-if="visible" class="confirm-overlay" @click.self="$emit('cancel')">
      <div class="confirm-dialog" :style="{ maxWidth: width }">
        <div class="confirm-header">
          <h3>{{ title }}</h3>
        </div>
        <div class="confirm-body">
          <p>{{ message }}</p>
        </div>
        <div class="confirm-footer">
          <button class="btn btn-outline" @click="$emit('cancel')">{{ cancelText }}</button>
          <button class="btn" :class="`btn-${variant}`" @click="$emit('confirm')">{{ confirmText }}</button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
defineProps({
  visible: { type: Boolean, default: false },
  title: { type: String, default: '确认操作' },
  message: { type: String, default: '确定要执行此操作吗？' },
  confirmText: { type: String, default: '确定' },
  cancelText: { type: String, default: '取消' },
  variant: { type: String, default: 'primary' },
  width: { type: String, default: '400px' }
})
defineEmits(['confirm', 'cancel'])
</script>

<style scoped>
.confirm-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}
.confirm-dialog {
  background: var(--surface);
  border-radius: var(--radius);
  box-shadow: var(--shadow-lg);
  width: 90%;
  overflow: hidden;
}
.confirm-header {
  padding: 20px 24px 0;
}
.confirm-header h3 {
  margin: 0;
  font: var(--text-lg);
  font-weight: 600;
  color: var(--ink);
}
.confirm-body {
  padding: 12px 24px 20px;
}
.confirm-body p {
  margin: 0;
  font: var(--text-sm);
  color: var(--text-secondary);
  line-height: 1.6;
}
.confirm-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding: 12px 24px;
  border-top: 1px solid var(--border-light);
}
</style>
