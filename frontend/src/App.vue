<template>
  <router-view />
  <!-- Toast 容器挂在根组件:登录页/移动端 /m(不走 MainLayout)的 toast 也能正常显示(修复原只在 MainLayout 挂载导致布局外 toast 不可见) -->
  <ToastContainer />
</template>

<script setup>
import ToastContainer from '@/components/ToastContainer.vue'
// Root component - routing handled by vue-router
</script>
