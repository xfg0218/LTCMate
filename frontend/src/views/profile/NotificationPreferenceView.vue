<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('notifPref.title') }}</h1>
        <p class="page-subtitle">{{ $t('notifPref.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="save">{{ $t('common.save') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-else>
      <!-- Priority Levels -->
      <div class="card" style="margin-bottom:16px">
        <div class="card-header">
          <h3>{{ $t('notifPref.priorityLevels') }}</h3>
        </div>
        <div class="card-body">
          <div class="pref-list">
            <div class="pref-item">
              <div class="pref-info">
                <div class="pref-title">
                  <span class="priority-badge p0">P0</span>
                  {{ $t('notifPref.p0') }}
                </div>
                <div class="pref-desc">{{ $t('notifPref.p0Desc') }}</div>
              </div>
              <label class="switch">
                <input type="checkbox" v-model="pref.enableP0" />
                <span class="slider"></span>
              </label>
            </div>
            <div class="pref-item">
              <div class="pref-info">
                <div class="pref-title">
                  <span class="priority-badge p1">P1</span>
                  {{ $t('notifPref.p1') }}
                </div>
                <div class="pref-desc">{{ $t('notifPref.p1Desc') }}</div>
              </div>
              <label class="switch">
                <input type="checkbox" v-model="pref.enableP1" />
                <span class="slider"></span>
              </label>
            </div>
            <div class="pref-item">
              <div class="pref-info">
                <div class="pref-title">
                  <span class="priority-badge p2">P2</span>
                  {{ $t('notifPref.p2') }}
                </div>
                <div class="pref-desc">{{ $t('notifPref.p2Desc') }}</div>
              </div>
              <label class="switch">
                <input type="checkbox" v-model="pref.enableP2" />
                <span class="slider"></span>
              </label>
            </div>
            <div class="pref-item">
              <div class="pref-info">
                <div class="pref-title">
                  <span class="priority-badge p3">P3</span>
                  {{ $t('notifPref.p3') }}
                </div>
                <div class="pref-desc">{{ $t('notifPref.p3Desc') }}</div>
              </div>
              <label class="switch">
                <input type="checkbox" v-model="pref.enableP3" />
                <span class="slider"></span>
              </label>
            </div>
          </div>
        </div>
      </div>

      <!-- Do Not Disturb -->
      <div class="card" style="margin-bottom:16px">
        <div class="card-header">
          <h3>{{ $t('notifPref.dnd') }}</h3>
        </div>
        <div class="card-body">
          <div class="pref-item">
            <div class="pref-info">
              <div class="pref-title">{{ $t('notifPref.dndEnabled') }}</div>
              <div class="pref-desc">{{ $t('notifPref.dndDesc') }}</div>
            </div>
            <label class="switch">
              <input type="checkbox" v-model="pref.dndEnabled" />
              <span class="slider"></span>
            </label>
          </div>

          <template v-if="pref.dndEnabled">
            <div style="display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-top:16px">
              <div class="form-group">
                <label>{{ $t('notifPref.dndStart') }}</label>
                <select v-model.number="pref.dndStartHour" class="form-input">
                  <option v-for="h in 24" :key="h-1" :value="h-1">{{ String(h-1).padStart(2,'0') }}:00</option>
                </select>
              </div>
              <div class="form-group">
                <label>{{ $t('notifPref.dndEnd') }}</label>
                <select v-model.number="pref.dndEndHour" class="form-input">
                  <option v-for="h in 24" :key="h-1" :value="h-1">{{ String(h-1).padStart(2,'0') }}:00</option>
                </select>
              </div>
            </div>
            <div class="pref-item" style="margin-top:12px">
              <div class="pref-info">
                <div class="pref-title">{{ $t('notifPref.dndAllowP0') }}</div>
                <div class="pref-desc">{{ $t('notifPref.dndAllowP0Desc') }}</div>
              </div>
              <label class="switch">
                <input type="checkbox" v-model="pref.dndAllowP0" />
                <span class="slider"></span>
              </label>
            </div>
          </template>
        </div>
      </div>

      <!-- Daily Digest -->
      <div class="card">
        <div class="card-header">
          <h3>{{ $t('notifPref.digest') }}</h3>
        </div>
        <div class="card-body">
          <div class="pref-item">
            <div class="pref-info">
              <div class="pref-title">{{ $t('notifPref.digestEnabled') }}</div>
              <div class="pref-desc">{{ $t('notifPref.digestDesc') }}</div>
            </div>
            <label class="switch">
              <input type="checkbox" v-model="pref.digestEnabled" />
              <span class="slider"></span>
            </label>
          </div>
          <div v-if="pref.digestEnabled" class="form-group" style="margin-top:12px;max-width:200px">
            <label>{{ $t('notifPref.digestHour') }}</label>
            <select v-model.number="pref.digestHour" class="form-input">
              <option v-for="h in 24" :key="h-1" :value="h-1">{{ String(h-1).padStart(2,'0') }}:00</option>
            </select>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()
const loading = ref(true)
const pref = ref({
  enableP0: true,
  enableP1: true,
  enableP2: true,
  enableP3: false,
  dndEnabled: false,
  dndStartHour: 22,
  dndEndHour: 8,
  dndAllowP0: true,
  digestEnabled: true,
  digestHour: 9,
  mutedCategories: []
})

async function load() {
  loading.value = true
  try {
    const res = await api.get('/notification-preference')
    const data = res.data?.data || res.data
    if (data) Object.assign(pref.value, data)
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

async function save() {
  try {
    await api.put('/notification-preference', pref.value)
    toast.success(t('notifPref.view.saved'))
  } catch (e) {
    toast.error(t('notifPref.view.saveFailed'))
  }
}

onMounted(load)
</script>

<style scoped>
.pref-list { display: flex; flex-direction: column; gap: 16px; }
.pref-item { display: flex; justify-content: space-between; align-items: center; }
.pref-info { flex: 1; }
.pref-title { font-weight: 500; margin-bottom: 4px; display: flex; align-items: center; gap: 8px; }
.pref-desc { font-size: 13px; color: var(--text-tertiary); }

.priority-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 700;
}
.priority-badge.p0 { background: #fee2e2; color: #dc2626; }
.priority-badge.p1 { background: #fef3c7; color: #d97706; }
.priority-badge.p2 { background: #dbeafe; color: #2563eb; }
.priority-badge.p3 { background: #f3f4f6; color: #6b7280; }

.switch {
  position: relative;
  display: inline-block;
  width: 44px;
  height: 24px;
  flex-shrink: 0;
}
.switch input { opacity: 0; width: 0; height: 0; }
.slider {
  position: absolute;
  cursor: pointer;
  inset: 0;
  background-color: #cbd5e1;
  transition: .3s;
  border-radius: 24px;
}
.slider:before {
  position: absolute;
  content: "";
  height: 18px;
  width: 18px;
  left: 3px;
  bottom: 3px;
  background-color: white;
  transition: .3s;
  border-radius: 50%;
}
input:checked + .slider { background-color: var(--primary-color); }
input:checked + .slider:before { transform: translateX(20px); }

.form-group label { display: block; margin-bottom: 6px; font-size: 13px; color: var(--text-secondary); }
.form-input { width: 100%; padding: 8px 12px; border: 1px solid var(--border-color); border-radius: 6px; background: var(--bg-primary); color: var(--text-primary); }
</style>
