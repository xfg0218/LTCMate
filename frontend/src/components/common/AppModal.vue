<template>
  <Teleport to="body">
    <Transition name="modal">
      <div
        v-if="modelValue"
        class="modal-overlay"
        :style="{ zIndex: 9999 + openModals.indexOf(handleEsc) }"
        @click="handleOverlayClick"
      >
        <div
          class="modal-container"
          :class="[`modal-container--${size}`]"
          role="dialog"
          aria-modal="true"
          :aria-label="title || t('common.confirm')"
          @click.stop
        >
          <!-- 头部 -->
          <div class="modal-header" v-if="title || $slots.header">
            <slot name="header">
              <h3 class="modal-title">{{ title }}</h3>
            </slot>
            <button
              v-if="showClose"
              class="modal-close"
              type="button"
              @click="close"
              :disabled="loading"
              :aria-label="t('common.cancel')"
            >
              ×
            </button>
          </div>

          <!-- 内容 -->
          <div class="modal-body">
            <slot name="default">
              <p class="modal-message">{{ message }}</p>
            </slot>
          </div>

          <!-- 底部 -->
          <div class="modal-footer" v-if="showFooter">
            <slot name="footer">
              <button
                v-if="showCancel"
                class="modal-btn modal-btn--secondary"
                type="button"
                @click="handleCancel"
                :disabled="loading"
              >
                {{ cancelText || t('common.cancel') }}
              </button>
              <button
                v-if="showConfirm"
                class="modal-btn modal-btn--primary"
                type="button"
                @click="handleConfirm"
                :disabled="loading"
                :class="{ 'modal-btn--loading': loading }"
              >
                <span v-if="loading" class="modal-btn__spinner"></span>
                {{ confirmText || t('common.confirm') }}
              </button>
            </slot>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script>
import { shallowReactive } from 'vue'

// 所有实例共用滚动锁和 Escape 入口，仅最后打开的弹窗处理按键。
const openModals = shallowReactive([])
let previousOverflow = ''

function handleTopmostEsc(event) {
  openModals[openModals.length - 1]?.(event)
}
</script>

<script setup>
import { watch, onUnmounted } from 'vue'
import i18n from '@/i18n'

const { t } = i18n.global

const props = defineProps({
  /**
   * 控制模态框显示/隐藏
   */
  modelValue: {
    type: Boolean,
    default: false
  },
  
  /**
   * 模态框标题
   */
  title: {
    type: String,
    default: ''
  },
  
  /**
   * 模态框消息（默认内容）
   */
  message: {
    type: String,
    default: ''
  },
  
  /**
   * 模态框尺寸
   * @values small, medium, large
   */
  size: {
    type: String,
    default: 'medium',
    validator: (value) => ['small', 'medium', 'large'].includes(value)
  },
  
  /**
   * 是否显示关闭按钮
   */
  showClose: {
    type: Boolean,
    default: true
  },
  
  /**
   * 是否显示底部
   */
  showFooter: {
    type: Boolean,
    default: true
  },
  
  /**
   * 是否显示取消按钮
   */
  showCancel: {
    type: Boolean,
    default: true
  },
  
  /**
   * 是否显示确认按钮
   */
  showConfirm: {
    type: Boolean,
    default: true
  },
  
  /**
   * 取消按钮文本
   */
  cancelText: {
    type: String,
    default: ''
  },
  
  /**
   * 确认按钮文本
   */
  confirmText: {
    type: String,
    default: ''
  },
  
  /**
   * 加载状态
   */
  loading: {
    type: Boolean,
    default: false
  },
  
  /**
   * 点击遮罩层是否关闭
   */
  closeOnOverlay: {
    type: Boolean,
    default: true
  },
  
  /**
   * 按 ESC 键是否关闭
   */
  closeOnEsc: {
    type: Boolean,
    default: true
  }
})

const emit = defineEmits([
  'update:modelValue',
  'confirm',
  'cancel',
  'close'
])

// 关闭模态框
function close() {
  emit('update:modelValue', false)
  emit('close')
}

// 处理遮罩层点击
function handleOverlayClick() {
  if (props.closeOnOverlay) {
    close()
  }
}

// 处理取消
function handleCancel() {
  emit('cancel')
  close()
}

// 处理确认
function handleConfirm() {
  emit('confirm')
}

// ESC 键关闭——loading 时禁止关闭，避免中断进行中的操作。
function handleEsc(event) {
  if (event.key === 'Escape' && props.closeOnEsc && props.modelValue && !props.loading) {
    close()
  }
}

// 保存/恢复 body overflow，避免嵌套弹窗或初始开启时丢失页面原始值。
let savedOverflow = ''

// 监听显示状态——immediate 支持初始 modelValue=true 的场景。
watch(() => props.modelValue, (newValue) => {
  if (newValue) {
    savedOverflow = document.body.style.overflow
    document.addEventListener('keydown', handleEsc)
    document.body.style.overflow = 'hidden'
  } else {
    document.removeEventListener('keydown', handleEsc)
    document.body.style.overflow = savedOverflow
  }
}, { immediate: true })

// 组件卸载时清理
onUnmounted(() => {
  document.removeEventListener('keydown', handleEsc)
  document.body.style.overflow = savedOverflow
})

// 暴露方法
defineExpose({
  close
})
</script>

<style scoped>
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 9999;
  padding: 20px;
}

.modal-container {
  background: var(--bg-primary, #fff);
  border-radius: 12px;
  box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04);
  max-width: 100%;
  max-height: 90vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.modal-container--small {
  width: 400px;
}

.modal-container--medium {
  width: 600px;
}

.modal-container--large {
  width: 900px;
}

.modal-header {
  padding: 20px 24px;
  border-bottom: 1px solid var(--border-color, #e5e7eb);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.modal-title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: var(--text-primary, #111827);
}

.modal-close {
  background: none;
  border: none;
  font-size: 28px;
  line-height: 1;
  color: var(--text-secondary, #6b7280);
  cursor: pointer;
  padding: 0;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  transition: all 0.2s;
}

.modal-close:hover {
  background: var(--bg-hover, #f9fafb);
  color: var(--text-primary, #111827);
}

.modal-body {
  padding: 24px;
  overflow-y: auto;
  flex: 1;
}

.modal-message {
  margin: 0;
  font-size: 14px;
  color: var(--text-secondary, #6b7280);
  line-height: 1.6;
}

.modal-footer {
  padding: 16px 24px;
  border-top: 1px solid var(--border-color, #e5e7eb);
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

.modal-btn {
  padding: 8px 20px;
  border-radius: 6px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-width: 80px;
}

.modal-btn--secondary {
  background: var(--bg-primary, #fff);
  border: 1px solid var(--border-color, #e5e7eb);
  color: var(--text-primary, #111827);
}

.modal-btn--secondary:hover:not(:disabled) {
  background: var(--bg-hover, #f9fafb);
  border-color: var(--border-hover, #d1d5db);
}

.modal-btn--primary {
  background: var(--primary-color, #3b82f6);
  border: 1px solid var(--primary-color, #3b82f6);
  color: #fff;
}

.modal-btn--primary:hover:not(:disabled) {
  background: var(--primary-hover, #2563eb);
  border-color: var(--primary-hover, #2563eb);
}

.modal-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.modal-btn--loading {
  position: relative;
}

.modal-btn__spinner {
  width: 14px;
  height: 14px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.6s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

/* 过渡动画 */
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.2s ease;
}

.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}

.modal-enter-active .modal-container,
.modal-leave-active .modal-container {
  transition: transform 0.2s ease;
}

.modal-enter-from .modal-container,
.modal-leave-to .modal-container {
  transform: scale(0.95);
}
</style>
