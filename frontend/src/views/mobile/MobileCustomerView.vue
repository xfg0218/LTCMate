<template>
  <div class="m-page">
    <header class="m-subhead">
      <router-link to="/m" class="m-back">‹</router-link>
      <span class="m-title">{{ $t('mobile.customers') }}</span>
      <span class="m-refresh" @click="load">⟳</span>
    </header>

    <div class="m-search">
      <input v-model="kw" class="m-search-input" :placeholder="$t('common.search')" />
    </div>

    <div class="m-body">
      <div v-if="loading" class="m-loading">{{ $t('mobile.loading') }}</div>
      <div v-else-if="list.length === 0" class="m-empty">{{ $t('mobile.noData') }}</div>

      <div v-for="c in list" :key="c.id" class="m-card">
        <div class="m-card-row1">
          <span class="m-card-title">{{ c.name }}</span>
          <span v-if="c.level" class="m-level">{{ c.level }}</span>
        </div>
        <div class="m-card-meta">
          <span v-if="c.industry">{{ c.industry }}</span>
          <span v-if="c.region">· {{ c.region }}</span>
        </div>
        <div class="m-card-meta">{{ $t('mobile.owner') }}: {{ c.owner || '-' }}</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const dataStore = useDataStore()
const loading = ref(false)
const kw = ref('')

const list = computed(() => {
  const all = dataStore.customers || []
  const k = kw.value.trim().toLowerCase()
  const filtered = k ? all.filter(c => (c.name || '').toLowerCase().includes(k)) : all
  return filtered.slice(0, 50)
})

async function load() {
  loading.value = true
  try {
    await dataStore.fetchCustomers()
  } catch (e) {
    console.warn('移动端客户列表加载失败:', e)
    useToast().error(t('mobile.customersLoadFailed'))
  }
  loading.value = false
}

onMounted(load)
</script>

<style scoped>
.m-page { min-height: 100vh; background: #f5f6f8; }
.m-subhead {
  position: sticky; top: 0; z-index: 10;
  display: flex; align-items: center; gap: 12px;
  padding: 14px 16px; background: #fff; border-bottom: 1px solid #eee;
}
.m-back { font-size: 26px; line-height: 1; color: #333; text-decoration: none; }
.m-title { flex: 1; font-size: 17px; font-weight: 600; }
.m-refresh { font-size: 20px; color: #666; cursor: pointer; }
.m-search { padding: 12px 16px 0; }
.m-search-input {
  width: 100%; box-sizing: border-box;
  border: 1px solid #e0e0e0; border-radius: 10px; padding: 10px 14px; font-size: 14px; background: #fff;
}
.m-body { padding: 12px 16px 40px; display: flex; flex-direction: column; gap: 10px; }
.m-loading, .m-empty { text-align: center; color: #999; padding: 48px 0; font-size: 14px; }
.m-card { background: #fff; border-radius: 12px; padding: 14px; box-shadow: 0 1px 3px rgba(0,0,0,.05); }
.m-card-row1 { display: flex; align-items: center; gap: 8px; }
.m-card-title { font-size: 15px; font-weight: 600; flex: 1; }
.m-level { font-size: 11px; font-weight: 700; border-radius: 4px; padding: 1px 6px; background: #fff3e0; color: #d35400; }
.m-card-meta { font-size: 12px; color: #888; margin-top: 5px; }
</style>
