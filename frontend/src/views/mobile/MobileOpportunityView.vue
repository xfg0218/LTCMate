<template>
  <div class="m-page">
    <header class="m-subhead">
      <router-link to="/m" class="m-back">‹</router-link>
      <span class="m-title">{{ $t('mobile.opportunities') }}</span>
      <span class="m-refresh" @click="load">⟳</span>
    </header>

    <div class="m-body">
      <div v-if="loading" class="m-loading">{{ $t('mobile.loading') }}</div>
      <div v-else-if="list.length === 0" class="m-empty">{{ $t('mobile.noData') }}</div>

      <div v-for="o in list" :key="o.id" class="m-card">
        <div class="m-card-title">{{ o.name }}</div>
        <div class="m-card-row">
          <span class="m-customer">🏢 {{ o.customerName || '-' }}</span>
          <span class="m-amount">¥{{ formatAmount(o.amount) }}</span>
        </div>
        <div class="m-card-row">
          <span class="m-stage" :class="'stage-' + o.stage">{{ stageName(o.stage) }}</span>
          <span class="m-owner">{{ o.owner }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useDataStore } from '@/stores/data'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const dataStore = useDataStore()
const loading = ref(false)

const list = computed(() => (dataStore.opportunities || []).slice(0, 50))

function stageName(key) {
  return dataStore.getStageByKey(key)?.name || key
}

function formatAmount(v) {
  const n = Number(v) || 0
  if (n >= 100000000) return (n / 100000000).toFixed(1) + t('mobile.hundredMillionUnit')
  if (n >= 10000) return (n / 10000).toFixed(1) + t('mobile.tenThousandUnit')
  return String(n)
}

async function load() {
  loading.value = true
  try {
    await Promise.all([dataStore.fetchOpportunities(), dataStore.fetchOppStages ? dataStore.fetchOppStages() : Promise.resolve()])
  } catch { /* 移动端只读视图，静默失败 */ }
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
.m-body { padding: 12px 16px 40px; display: flex; flex-direction: column; gap: 10px; }
.m-loading, .m-empty { text-align: center; color: #999; padding: 48px 0; font-size: 14px; }
.m-card { background: #fff; border-radius: 12px; padding: 14px; box-shadow: 0 1px 3px rgba(0,0,0,.05); }
.m-card-title { font-size: 15px; font-weight: 600; }
.m-card-row { display: flex; justify-content: space-between; align-items: center; margin-top: 8px; font-size: 13px; color: #666; }
.m-amount { font-weight: 700; color: #1a73e8; }
.m-stage { font-size: 12px; border-radius: 4px; padding: 2px 8px; background: #eef4ff; color: #1a73e8; }
.stage-closed_won { background: #e6f7ee; color: #27ae60; }
.stage-closed_lost { background: #f0f0f0; color: #999; }
.m-owner { color: #999; font-size: 12px; }
</style>
