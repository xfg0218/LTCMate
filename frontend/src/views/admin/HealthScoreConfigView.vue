<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">健康分权重配置</h1>
        <p class="page-subtitle">调整客户健康度评分的维度权重与阈值（修改后自动重算所有客户健康分）</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="$router.back()">返回</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
      <div class="config-card">
        <h3 style="margin-bottom:16px">维度权重（总和 = 100%）</h3>
        <div class="weight-row">
          <label>信息完整度</label>
          <input type="range" min="0" max="100" v-model.number="cfg.completenessWeight" @input="normalizeWeights('completenessWeight')" />
          <span class="weight-value">{{ cfg.completenessWeight }}%</span>
        </div>
        <div class="weight-row">
          <label>跟进时效</label>
          <input type="range" min="0" max="100" v-model.number="cfg.followUpWeight" @input="normalizeWeights('followUpWeight')" />
          <span class="weight-value">{{ cfg.followUpWeight }}%</span>
        </div>
        <div class="weight-row">
          <label>活跃度</label>
          <input type="range" min="0" max="100" v-model.number="cfg.activityWeight" @input="normalizeWeights('activityWeight')" />
          <span class="weight-value">{{ cfg.activityWeight }}%</span>
        </div>
        <div class="weight-row">
          <label>活跃商机</label>
          <input type="range" min="0" max="100" v-model.number="cfg.opportunityWeight" @input="normalizeWeights('opportunityWeight')" />
          <span class="weight-value">{{ cfg.opportunityWeight }}%</span>
        </div>
        <div class="weight-total" :class="{ ok: totalWeight === 100, warn: totalWeight !== 100 }">
          权重合计：{{ totalWeight }}%<span v-if="totalWeight !== 100">（建议调整为 100%）</span>
        </div>
      </div>

      <div class="config-card">
        <h3 style="margin-bottom:16px">跟进时效阈值（天）</h3>
        <p style="font-size:13px;color:var(--text-tertiary);margin-bottom:8px">逗号分隔，如 7,14,30,60 表示 ≤7天满分、≤14天75%、≤30天50%、≤60天25%</p>
        <input class="form-input" v-model="cfg.followUpThresholds" placeholder="7,14,30,60" style="max-width:300px" />
      </div>

      <div class="config-card">
        <h3 style="margin-bottom:16px">活跃度阈值（次数/90天）</h3>
        <p style="font-size:13px;color:var(--text-tertiary);margin-bottom:8px">逗号分隔，如 10,5,2 表示 ≥10次满分、≥5次66%、≥2次33%</p>
        <input class="form-input" v-model="cfg.activityThresholds" placeholder="10,5,2" style="max-width:300px" />
      </div>

      <div style="margin-top:20px;display:flex;gap:12px">
        <button class="btn btn-primary" :disabled="saving" @click="handleSave">
          {{ saving ? '保存中...' : '保存配置' }}
        </button>
        <button class="btn btn-outline" @click="handleSaveAndRecalc" :disabled="saving">
          保存并重算健康分
        </button>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '@/stores/app'

const loading = ref(true)
const saving = ref(false)
const cfg = ref({
  completenessWeight: 20,
  followUpWeight: 30,
  activityWeight: 30,
  opportunityWeight: 20,
  followUpThresholds: '7,14,30,60',
  activityThresholds: '10,5,2'
})

const totalWeight = computed(() =>
  cfg.value.completenessWeight + cfg.value.followUpWeight +
  cfg.value.activityWeight + cfg.value.opportunityWeight
)

function normalizeWeights(changed) {
  // 不强制归一化，仅提示
}

async function loadConfig() {
  loading.value = true
  try {
    const res = await api.get('/admin/health-score-config')
    Object.assign(cfg.value, res.data.data)
  } catch (e) { /* use defaults */ }
  loading.value = false
}

async function handleSave() {
  saving.value = true
  try {
    await api.put('/admin/health-score-config', cfg.value)
    alert('配置已保存')
  } catch (e) {
    alert(e.response?.data?.message || '保存失败')
  }
  saving.value = false
}

async function handleSaveAndRecalc() {
  saving.value = true
  try {
    await api.put('/admin/health-score-config', cfg.value)
    await api.post('/admin/recalc-all-health')
    alert('配置已保存，健康分重算完成')
  } catch (e) {
    alert(e.response?.data?.message || '操作失败')
  }
  saving.value = false
}

onMounted(loadConfig)
</script>

<style scoped>
.config-card {
  background: var(--bg-card, #fff);
  border: 1px solid var(--border-color, #e5e7eb);
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 16px;
}
.weight-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.weight-row label {
  width: 100px;
  font-size: 14px;
  font-weight: 500;
}
.weight-row input[type="range"] {
  flex: 1;
  max-width: 300px;
}
.weight-value {
  width: 50px;
  text-align: right;
  font-weight: 600;
  font-family: var(--font-mono);
}
.weight-total {
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 14px;
  font-weight: 600;
  margin-top: 4px;
}
.weight-total.ok { background: #ecfdf5; color: #059669; }
.weight-total.warn { background: #fef3c7; color: #d97706; }
</style>
