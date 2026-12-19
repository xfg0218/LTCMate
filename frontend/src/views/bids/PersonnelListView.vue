<template>
  <div class="page-view">
    <PageHeader :title="$t('bid.personnelProfiles')" :subtitle="$t('bid.personnelSubtitle')">
      <button class="btn btn-primary btn-sm" @click="openModal()">+ {{ $t('bid.addPersonnel') }}</button>
    </PageHeader>

    <div class="filter-bar">
      <input class="form-input" style="max-width:240px" :placeholder="$t('common.search')" v-model="keyword" @input="filterLocal" />
      <select class="form-input" style="max-width:140px" v-model="filterAvail" @change="load">
        <option value="">{{ $t('bid.allStatus') }}</option>
        <option value="available">{{ $t('bid.avail_available') }}</option>
        <option value="busy">{{ $t('bid.avail_busy') }}</option>
        <option value="unavailable">{{ $t('bid.avail_unavailable') }}</option>
      </select>
    </div>

    <table class="table">
      <thead><tr>
        <th>{{ $t('common.name') }}</th><th>{{ $t('bid.personTitle') }}</th>
        <th>{{ $t('bid.expertise') }}</th><th>{{ $t('bid.certifications') }}</th>
        <th>{{ $t('bid.yearsExp') }}</th><th>{{ $t('common.status') }}</th><th></th>
      </tr></thead>
      <tbody>
        <tr v-for="p in filtered" :key="p.id">
          <td style="font-weight:600">{{ p.name }}</td>
          <td>{{ p.title || '-' }}</td>
          <td style="max-width:180px">
            <span v-for="e in (p.expertise || []).slice(0, 3)" :key="e" class="tag-sm">{{ e }}</span>
            <span v-if="(p.expertise || []).length > 3" class="tag-sm">+{{ p.expertise.length - 3 }}</span>
          </td>
          <td style="max-width:160px">
            <span v-for="c in (p.certifications || []).slice(0, 2)" :key="c" class="tag-sm tag-blue">{{ c }}</span>
          </td>
          <td>{{ $t('bid.experienceYears', { count: p.yearsExperience || 0 }) }}</td>
          <td>
            <span class="badge" :class="p.availableStatus === 'available' ? 'badge-success' : p.availableStatus === 'busy' ? 'badge-warning' : 'badge-default'">
              {{ $t(`bid.avail_${p.availableStatus}`) || p.availableStatus }}
            </span>
          </td>
          <td>
            <button class="btn-ghost btn-sm" @click="openModal(p)">✎</button>
            <button class="btn-ghost btn-sm" @click="handleDelete(p)">✕</button>
          </td>
        </tr>
        <tr v-if="!filtered.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('bid.noPersonnel') }}</td></tr>
      </tbody>
    </table>

    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal" style="max-width:640px">
        <div class="modal-header"><h2>{{ form.id ? $t('common.edit') : $t('bid.addPersonnel') }}</h2><button class="btn-ghost" @click="showModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-row">
            <div class="form-group"><label>{{ $t('common.name') }} *</label><input class="form-input" v-model="form.name" /></div>
            <div class="form-group"><label>{{ $t('bid.personTitle') }}</label><input class="form-input" v-model="form.title" /></div>
          </div>
          <div class="form-row">
            <div class="form-group"><label>{{ $t('bid.department') }}</label><input class="form-input" v-model="form.department" /></div>
            <div class="form-group"><label>{{ $t('bid.education') }}</label><input class="form-input" v-model="form.education" /></div>
          </div>
          <div class="form-row">
            <div class="form-group"><label>{{ $t('bid.yearsExp') }}</label><input class="form-input" type="number" v-model.number="form.yearsExperience" /></div>
            <div class="form-group"><label>{{ $t('common.status') }}</label>
              <select class="form-input" v-model="form.availableStatus">
                <option value="available">{{ $t('bid.avail_available') }}</option>
                <option value="busy">{{ $t('bid.avail_busy') }}</option>
                <option value="unavailable">{{ $t('bid.avail_unavailable') }}</option>
              </select>
            </div>
          </div>
          <div class="form-group"><label>{{ $t('bid.expertise') }}{{ $t('bid.commaSeparated') }}</label><input class="form-input" :value="(form.expertise || []).join(', ')" @input="form.expertise = $event.target.value.split(',').map(s => s.trim()).filter(Boolean)" /></div>
          <div class="form-group"><label>{{ $t('bid.skills') }}{{ $t('bid.commaSeparated') }}</label><input class="form-input" :value="(form.skills || []).join(', ')" @input="form.skills = $event.target.value.split(',').map(s => s.trim()).filter(Boolean)" /></div>
          <div class="form-group"><label>{{ $t('bid.certifications') }}{{ $t('bid.commaSeparated') }}</label><input class="form-input" :value="(form.certifications || []).join(', ')" @input="form.certifications = $event.target.value.split(',').map(s => s.trim()).filter(Boolean)" /></div>
          <div class="form-group"><label>{{ $t('bid.bio') }}</label><textarea class="form-input" rows="3" v-model="form.bio"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSave">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import PageHeader from '@/components/common/PageHeader.vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const toast = useToast()
const profiles = ref([])
const keyword = ref('')
const filterAvail = ref('')
const showModal = ref(false)
const form = ref({})

const filtered = computed(() => {
  if (!keyword.value) return profiles.value
  const kw = keyword.value.toLowerCase()
  return profiles.value.filter(p =>
    (p.name || '').toLowerCase().includes(kw) ||
    (p.title || '').toLowerCase().includes(kw) ||
    (p.expertise || []).some(e => e.toLowerCase().includes(kw)) ||
    (p.certifications || []).some(c => c.toLowerCase().includes(kw))
  )
})

async function load() {
  const params = new URLSearchParams()
  if (filterAvail.value) params.set('availability', filterAvail.value)
  const res = await api.get(`/personnel-profiles?${params}`)
  profiles.value = res.data?.data || res.data || []
}

function filterLocal() {}

function openModal(p) {
  form.value = p ? { ...p } : { availableStatus: 'available', expertise: [], skills: [], certifications: [], yearsExperience: 0 }
  showModal.value = true
}

async function handleSave() {
  if (!form.value.name) return toast.error(t('bid.personNameRequired'))
  if (form.value.id) {
    const { id, createdAt, updatedAt, ...u } = form.value
    await api.put(`/personnel-profiles/${id}`, u)
  } else {
    await api.post('/personnel-profiles', form.value)
  }
  showModal.value = false
  toast.success(t('bid.saved'))
  await load()
}

async function handleDelete(p) {
  if (!confirm(t('bid.deletePersonnelConfirm', { name: p.name }))) return
  await api.delete(`/personnel-profiles/${p.id}`)
  toast.success(t('message.deleteSuccess'))
  await load()
}

onMounted(load)
</script>

<style scoped>
.filter-bar { display: flex; gap: 8px; margin-bottom: 16px; }
.tag-sm { display: inline-block; padding: 2px 6px; margin: 1px 2px; font-size: 11px; background: var(--bg-secondary); border-radius: 4px; }
.tag-blue { background: #e8f0fe; color: #1a73e8; }
</style>
