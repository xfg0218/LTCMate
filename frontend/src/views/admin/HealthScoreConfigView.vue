<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ tr('healthScore.configTitle') }}</h1>
        <p class="page-subtitle">{{ tr('healthScore.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="$router.back()">{{ tr('common.back') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ tr('common.loading') }}</div>

    <template v-else>
      <div class="config-card">
        <h3 style="margin-bottom:16px">{{ tr('healthScore.weights') }}</h3>
        <div class="weight-row">
          <label>{{ tr('healthScore.completeness') }}</label>
          <input type="range" min="0" max="100" v-model.number="cfg.completenessWeight" @input="normalizeWeights('completenessWeight')" />
          <span class="weight-value">{{ tr('healthScore.percentage', { value: cfg.completenessWeight }) }}</span>
        </div>
        <div class="weight-row">
          <label>{{ tr('healthScore.followUp') }}</label>
          <input type="range" min="0" max="100" v-model.number="cfg.followUpWeight" @input="normalizeWeights('followUpWeight')" />
          <span class="weight-value">{{ tr('healthScore.percentage', { value: cfg.followUpWeight }) }}</span>
        </div>
        <div class="weight-row">
          <label>{{ tr('healthScore.activity') }}</label>
          <input type="range" min="0" max="100" v-model.number="cfg.activityWeight" @input="normalizeWeights('activityWeight')" />
          <span class="weight-value">{{ tr('healthScore.percentage', { value: cfg.activityWeight }) }}</span>
        </div>
        <div class="weight-row">
          <label>{{ tr('healthScore.opportunities') }}</label>
          <input type="range" min="0" max="100" v-model.number="cfg.opportunityWeight" @input="normalizeWeights('opportunityWeight')" />
          <span class="weight-value">{{ tr('healthScore.percentage', { value: cfg.opportunityWeight }) }}</span>
        </div>
        <div class="weight-total" :class="{ ok: totalWeight === 100, warn: totalWeight !== 100 }">
          {{ tr('healthScore.totalWeight', { value: totalWeight }) }}<span v-if="totalWeight !== 100">{{ tr('healthScore.weightAdvice') }}</span>
        </div>
      </div>

      <div class="config-card">
        <h3 style="margin-bottom:16px">{{ tr('healthScore.followUpThresholds') }}</h3>
        <p style="font-size:13px;color:var(--text-tertiary);margin-bottom:8px">{{ tr('healthScore.followUpHint') }}</p>
        <input class="form-input" v-model="cfg.followUpThresholds" :placeholder="tr('healthScore.followUpPlaceholder')" style="max-width:300px" />
      </div>

      <div class="config-card">
        <h3 style="margin-bottom:16px">{{ tr('healthScore.activityThresholds') }}</h3>
        <p style="font-size:13px;color:var(--text-tertiary);margin-bottom:8px">{{ tr('healthScore.activityHint') }}</p>
        <input class="form-input" v-model="cfg.activityThresholds" :placeholder="tr('healthScore.activityPlaceholder')" style="max-width:300px" />
      </div>

      <div style="margin-top:20px;display:flex;gap:12px">
        <button class="btn btn-primary" :disabled="saving" @click="handleSave">
          {{ saving ? tr('common.saving') : tr('healthScore.saveConfig') }}
        </button>
        <button class="btn btn-outline" @click="handleSaveAndRecalc" :disabled="saving">
          {{ tr('healthScore.saveAndRecalculate') }}
        </button>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'

const { t: tr } = useI18n()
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
    alert(tr('healthScore.saved'))
  } catch (e) {
    alert(e.response?.data?.message || tr('common.saveFailed'))
  }
  saving.value = false
}

async function handleSaveAndRecalc() {
  saving.value = true
  try {
    await api.put('/admin/health-score-config', cfg.value)
    await api.post('/admin/recalc-all-health')
    alert(tr('healthScore.recalculated'))
  } catch (e) {
    alert(e.response?.data?.message || tr('healthScore.operationFailed'))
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
