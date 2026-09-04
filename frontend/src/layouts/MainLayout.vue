<template>
  <div class="app-shell" :class="{ collapsed: appStore.sidebarCollapsed }">
    <AppSidebar />
    <div class="main-col">
      <AppTopbar />
      <main class="page-content">
        <router-view v-slot="{ Component }">
          <transition name="page" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </main>
    </div>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useAppStore } from '@/stores/app'
import AppSidebar from '@/components/AppSidebar.vue'
import AppTopbar from '@/components/AppTopbar.vue'

const appStore = useAppStore()

// 每次进入主布局都拉取最新菜单树,避免 localStorage 缓存旧结构
onMounted(() => {
  appStore.refreshMenus().catch(() => {})
})
</script>
