<script setup>
import { ref, onMounted, watch } from 'vue'
import api from '@/api'

const props = defineProps({
  title: { type: String, default: '' },
  endpoint: { type: String, required: true },
  columns: { type: Array, default: () => [] },
  actions: { type: Array, default: () => [] }
})

const loading = ref(true)
const data = ref(null)
const error = ref('')

async function fetchData() {
  loading.value = true
  error.value = ''
  try {
    const res = await api.get(props.endpoint)
    data.value = res.data?.data || res.data
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
}

async function doAction(action) {
  try {
    await api.post(action.endpoint || props.endpoint + '/' + action.path)
    await fetchData()
  } catch (e) {
    error.value = e.message || '操作失败'
  }
}

onMounted(fetchData)
watch(() => props.endpoint, fetchData)
</script>

<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ title }}</h1>
      </div>
      <div class="page-actions" v-if="actions.length">
        <button v-for="a in actions" :key="a.label" class="btn btn-primary" @click="doAction(a)">
          {{ a.label }}
        </button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>
    <div v-else-if="error" style="text-align:center;padding:40px;color:var(--danger)">{{ error }}</div>

    <template v-else>
      <div v-if="data?.items" class="table-wrap">
        <table class="table">
          <thead>
            <tr>
              <th v-for="col in columns" :key="col.key">{{ col.label }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(item, idx) in data.items" :key="item.id || idx">
              <td v-for="col in columns" :key="col.key">{{ item[col.key] ?? '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else class="config-grid">
        <pre style="white-space:pre-wrap;font-size:13px">{{ JSON.stringify(data, null, 2) }}</pre>
      </div>
    </template>
  </div>
</template>

<style scoped>
.config-grid { padding: 20px; background: var(--bg-card); border-radius: 8px; }
</style>