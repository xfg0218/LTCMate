<template>
  <Teleport to="body">
    <div v-if="toasts.length" class="toast-container">
      <TransitionGroup name="toast">
        <div
          v-for="t in toasts"
          :key="t.id"
          class="toast"
          :class="t.type"
        >
          <span class="toast-icon">{{ t.type === 'success' ? '✓' : t.type === 'error' ? '✕' : t.type === 'warning' ? '!' : 'ℹ' }}</span>
          <span class="toast-msg">{{ t.msg }}</span>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup>
import { useToast } from '@/composables/useToast'
const { toasts } = useToast()
</script>

<style scoped>
.toast-container {
  position: fixed;
  top: 20px;
  right: 20px;
  z-index: 9999;
  display: flex;
  flex-direction: column;
  gap: 8px;
  pointer-events: none;
}
.toast {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 16px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 500;
  box-shadow: 0 4px 16px rgba(0,0,0,.12);
  pointer-events: auto;
  min-width: 220px;
  backdrop-filter: blur(8px);
}
.toast.success { background: rgba(16, 185, 129, .95); color: #fff; }
.toast.error { background: rgba(239, 68, 68, .95); color: #fff; }
.toast.warning { background: rgba(245, 158, 11, .95); color: #fff; }
.toast.info { background: rgba(59, 130, 246, .95); color: #fff; }
.toast-icon {
  width: 20px; height: 20px;
  display: grid; place-items: center;
  border-radius: 50%;
  background: rgba(255,255,255,.2);
  font-size: 11px;
  flex-shrink: 0;
}
.toast-msg { flex: 1; }
.toast-enter-active { transition: all .3s ease; }
.toast-leave-active { transition: all .3s ease; }
.toast-enter-from { opacity: 0; transform: translateX(40px); }
.toast-leave-to { opacity: 0; transform: translateX(40px); }
</style>
