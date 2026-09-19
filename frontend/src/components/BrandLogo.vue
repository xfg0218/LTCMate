<template>
  <!-- 品牌 LOGO：绿色渐变方块 + 链路增长折线，象征线索到现金的转化增长 -->
  <span
    class="brand-logo"
    :style="{ width: size + 'px', height: size + 'px', borderRadius: radius + 'px' }"
    aria-hidden="true"
  >
    <svg class="brand-logo-svg" viewBox="0 0 48 48" fill="none" xmlns="http://www.w3.org/2000/svg">
      <!-- 链路增长折线：双峰波动、终点走高，隐含 M 形态 -->
      <path
        d="M10 34 L18 22 L24 29 L31 19 L38 14"
        stroke="#fff"
        stroke-width="3.2"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
      <!-- 起点：线索节点 -->
      <circle cx="10" cy="34" r="2.6" fill="#fff" />
      <!-- 终点：成交节点（现金落袋，节点最大最高） -->
      <circle cx="38" cy="14" r="4" fill="#fff" />
    </svg>
  </span>
</template>

<script setup>
// 品牌 LOGO 组件：统一侧边栏、登录页、强制改密页的品牌标识
import { computed } from 'vue'

const props = defineProps({
  // LOGO 边长（像素）
  size: { type: Number, default: 36 }
})

// 圆角随尺寸等比缩放，保持与方块一致的视觉比例
const radius = computed(() => Math.round(props.size * 0.28))
</script>

<style scoped>
.brand-logo {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(150deg, #0e7c66 0%, #0a5f4e 100%);
  box-shadow: 0 4px 12px rgba(14, 124, 102, 0.32);
}
.brand-logo-svg {
  width: 64%;
  height: 64%;
  display: block;
}
</style>
