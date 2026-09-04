<template>
  <!-- AI 结果展示面板组件 -->
  <div class="ai-result-panel" v-if="visible">
    <div class="ai-header">
      <span class="ai-badge" :class="generatedBy">{{ generatedBy === 'ai' ? 'AI' : $t('ai.statusInactive') }}</span>
      <span class="ai-meta" v-if="tokens || duration">
        <span v-if="tokens">{{ tokens }} tokens</span>
        <span v-if="duration">{{ duration }}ms</span>
      </span>
      <button class="btn-sm" @click="$emit('regenerate')">{{ $t('ai.aiRegenerate') }}</button>
      <button class="btn-sm btn-close" @click="visible = false">&times;</button>
    </div>
    <div class="ai-content">
      <slot></slot>
    </div>
    <div class="ai-actions" v-if="showActions">
      <button class="btn-primary" @click="$emit('accept')">{{ $t('ai.aiAccept') }}</button>
      <button class="btn-secondary" @click="$emit('ignore')">{{ $t('ai.aiIgnore') }}</button>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

// 组件属性
const props = defineProps({
  generatedBy: { type: String, default: 'rule' },
  tokens: { type: Number, default: 0 },
  duration: { type: Number, default: 0 },
  showActions: { type: Boolean, default: true },
})

// 事件定义
defineEmits(['regenerate', 'accept', 'ignore'])

// 面板可见性
const visible = ref(true)
</script>

<style scoped>
.ai-result-panel { border: 1px solid var(--border-color, #e5e7eb); border-radius: 8px; margin: 12px 0; overflow: hidden; }
.ai-header { display: flex; align-items: center; gap: 8px; padding: 8px 12px; background: var(--bg-secondary, #f9fafb); border-bottom: 1px solid var(--border-color, #e5e7eb); }
.ai-badge { font-size: 11px; padding: 2px 8px; border-radius: 10px; font-weight: 600; }
.ai-badge.ai { background: #ede9fe; color: #5b21b6; }
.ai-badge.rule { background: #e0e7ff; color: #3730a3; }
.ai-meta { font-size: 11px; color: var(--text-secondary, #6b7280); margin-left: auto; }
.btn-sm { padding: 2px 8px; font-size: 11px; border: 1px solid var(--border-color, #e5e7eb); border-radius: 4px; background: white; cursor: pointer; }
.btn-close { border: none; font-size: 16px; }
.ai-content { padding: 12px; font-size: 13px; line-height: 1.6; white-space: pre-wrap; }
.ai-actions { display: flex; gap: 8px; padding: 8px 12px; border-top: 1px solid var(--border-color, #e5e7eb); }
.btn-primary { padding: 4px 12px; background: var(--primary, #4f46e5); color: white; border: none; border-radius: 4px; cursor: pointer; font-size: 12px; }
.btn-secondary { padding: 4px 12px; background: white; border: 1px solid var(--border-color, #e5e7eb); border-radius: 4px; cursor: pointer; font-size: 12px; }
</style>
