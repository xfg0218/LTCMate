<template>
  <div class="page-view">
    <PageHeader :title="$t('admin.userManagement')" :subtitle="$t('admin.userSubtitle')">
      <button class="btn btn-primary" @click="openCreateModal">+ {{ $t('admin.createUser') }}</button>
    </PageHeader>

    <!-- Loading state -->
    <LoadingSpinner v-if="loading" :text="$t('common.loading')" />

    <!-- Error state -->
    <ErrorDisplay v-else-if="error" :message="error" @retry="loadData" />

    <template v-else>
      <!-- Stats Cards -->
      <div class="user-stats">
        <div class="stat-card">
          <div class="stat-icon stat-icon-total">◎</div>
          <div class="stat-info">
            <div class="stat-value">{{ users.length }}</div>
            <div class="stat-label">{{ $t('admin.totalUsers') }}</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon stat-icon-active">✓</div>
          <div class="stat-info">
            <div class="stat-value">{{ activeCount }}</div>
            <div class="stat-label">{{ $t('admin.activeUsers') }}</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon stat-icon-disabled">✕</div>
          <div class="stat-info">
            <div class="stat-value">{{ disabledCount }}</div>
            <div class="stat-label">{{ $t('admin.disabledUsers') }}</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon stat-icon-admin">★</div>
          <div class="stat-info">
            <div class="stat-value">{{ adminCount }}</div>
            <div class="stat-label">{{ $t('admin.adminUsers') }}</div>
          </div>
        </div>
      </div>

      <!-- Search & Filter Bar -->
      <div class="filter-bar">
        <div class="search-box">
          <span class="search-icon">🔍</span>
          <input
            class="form-input search-input"
            v-model="searchQuery"
            :placeholder="$t('admin.searchUsers')"
          />
          <button v-if="searchQuery" class="search-clear" @click="searchQuery = ''">✕</button>
        </div>
        <select class="form-select role-filter" v-model="roleFilter">
          <option value="">{{ $t('admin.allRoles') }}</option>
          <option v-for="r in roles" :key="r.id" :value="r.id">{{ r.name }}</option>
        </select>
        <select class="form-select status-filter" v-model="statusFilter">
          <option value="">{{ $t('admin.status') }}</option>
          <option :value="1">{{ $t('admin.active') }}</option>
          <option :value="0">{{ $t('admin.disabled') }}</option>
        </select>
      </div>

      <!-- Empty state -->
      <EmptyState v-if="filteredUsers.length === 0" icon="◎" :title="users.length === 0 ? $t('admin.noUsers') : $t('admin.noResults')" />

      <!-- Data table -->
      <div v-else class="table-wrap">
        <table class="table">
          <thead>
            <tr>
              <th>{{ $t('admin.username') }}</th>
              <th>{{ $t('admin.name') }}</th>
              <th>{{ $t('admin.role') }}</th>
              <th>{{ $t('admin.department') }}</th>
              <th>{{ $t('admin.email') }}</th>
              <th>{{ $t('admin.phone') }}</th>
              <th>{{ $t('admin.status') }}</th>
              <th>{{ $t('admin.createdAt') }}</th>
              <th>{{ $t('admin.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in filteredUsers" :key="u.id" :class="{ 'row-disabled': u.status === 0 }">
              <td><span style="font-family:var(--font-mono);font-size:12px">{{ u.username }}</span></td>
              <td>
                <div style="display:flex;align-items:center;gap:8px">
                  <div class="avatar avatar-sm">{{ u.name?.charAt(0) }}</div>
                  <span>{{ u.name }}</span>
                  <span v-if="u.isAdmin" class="badge badge-danger">Admin</span>
                </div>
              </td>
              <td>
                <span class="badge badge-primary">{{ u.roleName || '-' }}</span>
                <span v-for="r in extraRolesOf(u)" :key="r.id" class="badge badge-level" style="margin-left:4px">{{ r.name }}</span>
              </td>
              <td>{{ deptName(u.deptId) }}</td>
              <td>{{ u.email || '-' }}</td>
              <td>{{ u.phone || '-' }}</td>
              <td>
                <span class="badge" :class="u.status === 1 ? 'badge-success' : 'badge-neutral'">
                  {{ u.status === 1 ? $t('admin.active') : $t('admin.disabled') }}
                </span>
              </td>
              <td><span class="date-text">{{ formatDate(u.createdAt) }}</span></td>
              <td>
                <div class="action-buttons">
                  <button class="btn btn-ghost btn-sm" @click="openEditModal(u)" :title="$t('common.edit')">✎</button>
                  <button
                    v-if="!u.isAdmin"
                    class="btn btn-ghost btn-sm"
                    :style="{ color: u.status === 1 ? 'var(--warning)' : 'var(--success)' }"
                    @click="handleToggleStatus(u)"
                    :title="u.status === 1 ? $t('admin.disableUser') : $t('admin.enableUser')"
                  >{{ u.status === 1 ? '⊘' : '◉' }}</button>
                  <button
                    v-if="!u.isAdmin"
                    class="btn btn-ghost btn-sm"
                    style="color:var(--danger)"
                    @click="handleDelete(u)"
                    :title="$t('common.delete')"
                  >🗑</button>
                  <button
                    v-if="!u.isAdmin && u.status === 1"
                    class="btn btn-ghost btn-sm"
                    style="color:var(--warning)"
                    @click="handleDecommission(u)"
                    :title="$t('admin.userView.decommission')"
                  >⏏</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="closeModal">
        <div class="modal">
          <div class="modal-header">
            <h2>{{ editingUser ? $t('admin.editUser') : $t('admin.createUser') }}</h2>
            <button class="btn-ghost btn-icon" @click="closeModal">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group" :class="{ 'form-error': errors.username && touched.username }">
              <label class="form-label form-required">{{ $t('admin.username') }}</label>
              <input class="form-input" v-model="form.username" :disabled="!!editingUser"
                placeholder="username" @blur="touch('username')" />
              <span v-if="errors.username && touched.username" class="form-error-msg">{{ $t(errors.username) }}</span>
            </div>
            <div class="form-group" :class="{ 'form-error': errors.password && touched.password }">
              <label class="form-label" :class="{ 'form-required': !editingUser }">{{ $t('admin.password') }}</label>
              <input class="form-input" type="password" v-model="form.password"
                :placeholder="editingUser ? $t('admin.leaveBlankKeep') : 'password'"
                @blur="touch('password')" @input="checkPasswordStrength" />
              <span v-if="errors.password && touched.password" class="form-error-msg">{{ $t(errors.password) }}</span>
              <!-- Password strength indicator -->
              <div v-if="form.password && !editingUser" class="pwd-strength">
                <div class="pwd-strength-bar">
                  <div class="pwd-strength-fill" :class="`strength-${pwdStrength.level}`"></div>
                </div>
                <span class="pwd-strength-label" :class="`strength-text-${pwdStrength.level}`">
                  {{ $t(`admin.passwordStrength.${pwdStrength.level}`) }}
                </span>
              </div>
            </div>
            <div class="form-group" :class="{ 'form-error': errors.name && touched.name }">
              <label class="form-label form-required">{{ $t('admin.name') }}</label>
              <input class="form-input" v-model="form.name" :placeholder="$t('admin.name')" @blur="touch('name')" />
              <span v-if="errors.name && touched.name" class="form-error-msg">{{ $t(errors.name) }}</span>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('admin.email') }}</label>
                <input class="form-input" v-model="form.email" placeholder="email@example.com" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('admin.phone') }}</label>
                <input class="form-input" v-model="form.phone" placeholder="138-0000-0000" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group" :class="{ 'form-error': errors.roleId && touched.roleId }">
                <label class="form-label form-required">{{ $t('admin.primaryRole') }}</label>
                <select class="form-select" v-model="form.roleId" @blur="touch('roleId')">
                  <option value="" disabled>{{ $t('admin.selectRole') }}</option>
                  <option v-for="r in roles" :key="r.id" :value="r.id">{{ r.name }}</option>
                </select>
                <span v-if="errors.roleId && touched.roleId" class="form-error-msg">{{ $t(errors.roleId) }}</span>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('admin.status') }}</label>
                <select class="form-select" v-model="form.status">
                  <option :value="1">{{ $t('admin.active') }}</option>
                  <option :value="0">{{ $t('admin.disabled') }}</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('admin.department') }}</label>
              <select class="form-select" v-model="form.deptId">
                <option value="">{{ $t('admin.noDept') }}</option>
                <option v-for="d in departments" :key="d.id" :value="d.id">{{ d.name }}</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('admin.extraRoles') }}</label>
              <div class="extra-roles">
                <label v-for="r in availableExtraRoles" :key="r.id" class="extra-role-check">
                  <input type="checkbox" :value="r.id" v-model="form.roleIds" />
                  <span>{{ r.name }}</span>
                </label>
                <span v-if="availableExtraRoles.length === 0" class="form-hint">{{ $t('admin.selectRole') }}</span>
              </div>
              <span class="form-hint">{{ $t('admin.extraRolesHint') }}</span>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="closeModal">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" :disabled="saving" @click="handleSave">
              {{ saving ? $t('common.saving') : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Delete confirmation -->
    <ConfirmDialog
      :visible="showDeleteConfirm"
      :title="$t('admin.deleteUser')"
      :message="deleteMsg"
      variant="danger"
      @confirm="confirmDelete"
      @cancel="showDeleteConfirm = false"
    />

    <!-- Toggle status confirmation -->
    <ConfirmDialog
      :visible="showToggleConfirm"
      :title="toggleUser?.status === 1 ? $t('admin.disableUser') : $t('admin.enableUser')"
      :message="toggleUser?.status === 1
        ? $t('admin.confirmDisable', { name: toggleUser?.name })
        : $t('admin.confirmEnable', { name: toggleUser?.name })"
      :variant="toggleUser?.status === 1 ? 'danger' : 'primary'"
      @confirm="confirmToggleStatus"
      @cancel="showToggleConfirm = false"
    />

    <!-- Decommission modal -->
    <Teleport to="body">
      <div v-if="showDecommissionModal" class="modal-overlay" @click.self="showDecommissionModal = false">
        <div class="modal">
          <div class="modal-header">
            <h2>{{ $t('admin.userView.decommission') }}</h2>
            <button class="btn-ghost btn-icon" @click="showDecommissionModal = false">✕</button>
          </div>
          <div class="modal-body">
            <i18n-t keypath="admin.userView.decommissionHint" tag="p" style="font:var(--text-sm);color:var(--text-secondary);margin-bottom:16px">
              <template #name><strong>{{ decommissionUser?.name }}</strong></template>
            </i18n-t>
            <div class="form-group">
              <label class="form-label form-required">{{ $t('admin.userView.successor') }}</label>
              <select class="form-select" v-model="successorID">
                <option value="" disabled>{{ $t('admin.userView.selectSuccessor') }}</option>
                <option v-for="u in successorCandidates" :key="u.id" :value="u.id">{{ u.name }}（{{ u.roleName || '-' }}）</option>
              </select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showDecommissionModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" :disabled="!successorID || decommissioning" @click="confirmDecommission"
              style="background:var(--warning);border-color:var(--warning)">
              {{ decommissioning ? $t('admin.userView.processing') : $t('admin.userView.confirmDecommission') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import PageHeader from '@/components/common/PageHeader.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import ErrorDisplay from '@/components/common/ErrorDisplay.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'

const { t } = useI18n()
const toast = useToast()
const users = ref([])
const roles = ref([])
const departments = ref([])
const loading = ref(true)
const errorKey = ref('')
const serverError = ref('')
const error = computed(() => serverError.value || (errorKey.value ? t(errorKey.value) : ''))
const saving = ref(false)
const showModal = ref(false)
const editingUser = ref(null)
const showDeleteConfirm = ref(false)
const deletingUser = ref(null)
const showToggleConfirm = ref(false)
const toggleUser = ref(null)

// Search & filter
const searchQuery = ref('')
const roleFilter = ref('')
const statusFilter = ref('')

const form = reactive({ username: '', password: '', name: '', email: '', phone: '', roleId: '', deptId: '', roleIds: [], status: 1 })
const errors = reactive({ username: '', password: '', name: '', roleId: '' })
const touched = reactive({ username: false, password: false, name: false, roleId: false })

// Password strength
const pwdStrength = reactive({ level: 'weak', score: 0 })

// ─── Computed ─────────────────────────────

const filteredUsers = computed(() => {
  let result = users.value
  // Search by username or name
  if (searchQuery.value.trim()) {
    const q = searchQuery.value.trim().toLowerCase()
    result = result.filter(u =>
      u.username?.toLowerCase().includes(q) || u.name?.toLowerCase().includes(q)
    )
  }
  // Filter by role（主角色或任一附加角色命中）
  if (roleFilter.value) {
    result = result.filter(u =>
      u.roleId === roleFilter.value || (u.roles || []).some(r => r.id === roleFilter.value)
    )
  }
  // Filter by status
  if (statusFilter.value !== '') {
    result = result.filter(u => u.status === Number(statusFilter.value))
  }
  return result
})

// 附加角色候选（排除当前主角色）
const availableExtraRoles = computed(() => roles.value.filter(r => r.id !== form.roleId))

function extraRolesOf(user) {
  return (user.roles || []).filter(r => r.id !== user.roleId)
}

function deptName(deptId) {
  const dept = departments.value.find(d => d.id === deptId)
  return dept ? dept.name : '-'
}

const activeCount = computed(() => users.value.filter(u => u.status === 1).length)
const disabledCount = computed(() => users.value.filter(u => u.status === 0).length)
const adminCount = computed(() => users.value.filter(u => u.isAdmin).length)

// ─── Validation ───────────────────────────

function validate(field) {
  const rules = {
    username: [
      { required: !editingUser.value, message: 'admin.userView.usernameRequired' },
      { minLength: 3, message: 'admin.userView.usernameMinLength' }
    ],
    password: [
      { required: !editingUser.value, message: 'admin.userView.passwordRequired' },
      { minLength: 8, message: 'admin.userView.passwordMinLength' }
    ],
    name: [{ required: true, message: 'admin.userView.nameRequired' }],
    roleId: [{ required: true, message: 'admin.selectRole' }],
  }
  const fieldRules = rules[field]
  if (!fieldRules) return ''
  for (const r of fieldRules) {
    const val = form[field]
    if (r.required && (!val || (typeof val === 'string' && !val.trim()))) return r.message
    if (r.minLength && typeof val === 'string' && val.trim().length < r.minLength) return r.message
  }
  return ''
}

function touch(field) {
  touched[field] = true
  errors[field] = validate(field)
}

function validateAll() {
  let valid = true
  for (const f of ['username', 'password', 'name', 'roleId']) {
    touched[f] = true
    errors[f] = validate(f)
    if (errors[f]) valid = false
  }
  return valid
}

function checkPasswordStrength() {
  const pwd = form.password
  if (!pwd) {
    pwdStrength.level = 'weak'
    pwdStrength.score = 0
    return
  }
  let score = 0
  if (pwd.length >= 6) score++
  if (pwd.length >= 10) score++
  if (/[A-Z]/.test(pwd) && /[a-z]/.test(pwd)) score++
  if (/\d/.test(pwd)) score++
  if (/[^A-Za-z0-9]/.test(pwd)) score++
  if (score <= 2) pwdStrength.level = 'weak'
  else if (score <= 3) pwdStrength.level = 'medium'
  else pwdStrength.level = 'strong'
  pwdStrength.score = score
}

// ─── Data Loading ─────────────────────────

async function loadData() {
  loading.value = true
  errorKey.value = ''
  serverError.value = ''
  try {
    const [usersRes, rolesRes, deptsRes] = await Promise.all([
      api.get('/admin/users'),
      api.get('/admin/roles'),
      api.get('/admin/departments')
    ])
    users.value = usersRes.data.data
    roles.value = rolesRes.data.data
    departments.value = deptsRes.data.data || []
  } catch (e) {
    serverError.value = e.response?.data?.message || ''
    errorKey.value = 'admin.userView.loadFailed'
    toast.error(t('admin.userView.loadFailed'))
  } finally {
    loading.value = false
  }
}

// ─── CRUD ─────────────────────────────────

function openCreateModal() {
  editingUser.value = null
  Object.assign(form, { username: '', password: '', name: '', email: '', phone: '', roleId: '', deptId: '', roleIds: [], status: 1 })
  Object.keys(errors).forEach(k => { errors[k] = ''; touched[k] = false })
  pwdStrength.level = 'weak'
  pwdStrength.score = 0
  showModal.value = true
}

function openEditModal(user) {
  editingUser.value = user
  Object.assign(form, {
    username: user.username, password: '',
    name: user.name, email: user.email || '',
    phone: user.phone || '', roleId: user.roleId,
    deptId: user.deptId || '',
    roleIds: (user.roles || []).filter(r => r.id !== user.roleId).map(r => r.id),
    status: user.status
  })
  Object.keys(errors).forEach(k => { errors[k] = ''; touched[k] = false })
  showModal.value = true
}

function closeModal() {
  showModal.value = false
  editingUser.value = null
}

async function handleSave() {
  if (!validateAll()) return
  saving.value = true
  // 附加角色不含主角色
  const extraRoleIds = form.roleIds.filter(id => id !== form.roleId)
  try {
    if (editingUser.value) {
      const updates = {
        name: form.name, email: form.email, phone: form.phone,
        roleId: form.roleId, deptId: form.deptId, roleIds: extraRoleIds, status: form.status
      }
      if (form.password) updates.password = form.password
      await api.put(`/admin/users/${editingUser.value.id}`, updates)
      toast.success(t('admin.userView.updated'))
    } else {
      await api.post('/admin/users', { ...form, roleIds: extraRoleIds })
      toast.success(t('admin.userView.created'))
    }
    closeModal()
    await loadData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('admin.userView.saveFailed'))
  } finally {
    saving.value = false
  }
}

// ─── Delete ───────────────────────────────

const deleteMsg = computed(() => deletingUser.value
  ? t('admin.userView.deleteConfirm', { name: deletingUser.value.name, username: deletingUser.value.username })
  : '')

function handleDelete(user) {
  deletingUser.value = user
  showDeleteConfirm.value = true
}

async function confirmDelete() {
  try {
    await api.delete(`/admin/users/${deletingUser.value.id}`)
    toast.success(t('admin.userView.deleted', { name: deletingUser.value.name }))
    showDeleteConfirm.value = false
    await loadData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('admin.userView.deleteFailed'))
  }
}

// ─── Toggle Status ────────────────────────

function handleToggleStatus(user) {
  toggleUser.value = user
  showToggleConfirm.value = true
}

async function confirmToggleStatus() {
  const user = toggleUser.value
  const newStatus = user.status === 1 ? 0 : 1
  try {
    await api.put(`/admin/users/${user.id}`, { status: newStatus })
    toast.success(newStatus === 1 ? t('admin.userView.enabled') : t('admin.userView.disabled'))
    showToggleConfirm.value = false
    await loadData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('admin.userView.actionFailed'))
  }
}

// ─── Decommission ──────────────────────────

const showDecommissionModal = ref(false)
const decommissionUser = ref(null)
const successorID = ref('')
const decommissioning = ref(false)

const successorCandidates = computed(() =>
  users.value.filter(u => u.status === 1 && u.id !== decommissionUser.value?.id)
)

function handleDecommission(user) {
  decommissionUser.value = user
  successorID.value = ''
  showDecommissionModal.value = true
}

async function confirmDecommission() {
  if (!successorID.value) return
  decommissioning.value = true
  try {
    await api.post(`/admin/users/${decommissionUser.value.id}/decommission`, {
      successorId: successorID.value
    })
    toast.success(t('admin.userView.decommissioned'))
    showDecommissionModal.value = false
    await loadData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('admin.userView.decommissionFailed'))
  } finally {
    decommissioning.value = false
  }
}

// ─── Utils ────────────────────────────────

function formatDate(dateStr) {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  if (isNaN(d.getTime())) return '-'
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

onMounted(loadData)
</script>

<style scoped>
/* Stats cards */
.user-stats {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 24px;
}
.stat-card {
  display: flex;
  align-items: center;
  gap: 12px;
  background: var(--surface);
  border: 1px solid var(--border-light);
  border-radius: var(--radius);
  padding: 16px 20px;
}
.stat-icon {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  font-size: 18px;
  flex-shrink: 0;
}
.stat-icon-total { background: color-mix(in srgb, var(--primary) 12%, transparent); color: var(--primary); }
.stat-icon-active { background: color-mix(in srgb, var(--success, #10b981) 12%, transparent); color: var(--success, #10b981); }
.stat-icon-disabled { background: color-mix(in srgb, var(--text-tertiary) 12%, transparent); color: var(--text-tertiary); }
.stat-icon-admin { background: color-mix(in srgb, var(--danger, #ef4444) 12%, transparent); color: var(--danger, #ef4444); }
.stat-value {
  font: var(--text-xl);
  font-weight: 700;
  color: var(--ink);
  line-height: 1.2;
}
.stat-label {
  font: var(--text-xs);
  color: var(--text-tertiary);
  margin-top: 2px;
}

/* Filter bar */
.filter-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
  flex-wrap: wrap;
}
.search-box {
  position: relative;
  flex: 1;
  min-width: 240px;
}
.search-icon {
  position: absolute;
  left: 12px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 14px;
  opacity: 0.5;
  pointer-events: none;
}
.search-input {
  padding-left: 36px;
  padding-right: 32px;
  width: 100%;
}
.search-clear {
  position: absolute;
  right: 8px;
  top: 50%;
  transform: translateY(-50%);
  border: none;
  background: var(--bg-muted);
  color: var(--text-tertiary);
  cursor: pointer;
  border-radius: 50%;
  width: 20px;
  height: 20px;
  font-size: 11px;
  display: grid;
  place-items: center;
}
.role-filter, .status-filter {
  width: auto;
  min-width: 140px;
}

/* Table */
.table-wrap {
  background: var(--surface);
  border: 1px solid var(--border-light);
  border-radius: var(--radius);
  overflow: hidden;
}
.table {
  width: 100%;
  border-collapse: collapse;
}
.table th {
  text-align: left;
  padding: 12px 16px;
  font: var(--text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--text-tertiary);
  border-bottom: 1px solid var(--border-light);
  background: var(--bg-muted);
}
.table td {
  padding: 12px 16px;
  font: var(--text-sm);
  color: var(--text-secondary);
  border-bottom: 1px solid var(--border-light);
}
.table tr:last-child td {
  border-bottom: none;
}
.table tbody tr {
  transition: background 0.15s;
}
.table tbody tr:hover {
  background: var(--bg-muted);
}
.row-disabled {
  opacity: 0.55;
}
.date-text {
  font: var(--text-xs);
  color: var(--text-tertiary);
  font-family: var(--font-mono, monospace);
}

/* Action buttons */
.action-buttons {
  display: flex;
  gap: 2px;
}
.action-buttons .btn-ghost {
  width: 30px;
  height: 30px;
  display: grid;
  place-items: center;
  padding: 0;
  font-size: 14px;
}

/* Badges */
.badge {
  display: inline-block;
  padding: 2px 10px;
  border-radius: 100px;
  font: var(--text-xs);
  font-weight: 600;
}
.badge-success { background: color-mix(in srgb, var(--success, #10b981) 15%, transparent); color: var(--success, #10b981); }
.badge-danger { background: color-mix(in srgb, var(--danger, #ef4444) 15%, transparent); color: var(--danger, #ef4444); }
.badge-primary { background: color-mix(in srgb, var(--primary) 15%, transparent); color: var(--primary); }
.badge-neutral { background: var(--bg-muted); color: var(--text-tertiary); }

/* Avatar */
.avatar {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: var(--primary);
  color: white;
  display: grid;
  place-items: center;
  font: var(--text-xs);
  font-weight: 600;
  flex-shrink: 0;
}

/* Modal */
.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 1000;
  background: rgba(0, 0, 0, 0.45);
  backdrop-filter: blur(4px);
  display: grid;
  place-items: center;
}
.modal {
  background: var(--surface);
  border-radius: var(--radius);
  width: 520px;
  max-width: 92vw;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.2);
}
.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px 0;
}
.modal-header h2 {
  font: var(--text-lg);
  font-weight: 600;
  margin: 0;
}
.modal-body {
  padding: 20px 24px;
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding: 0 24px 20px;
}

/* Form */
.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.form-group {
  margin-bottom: 16px;
}
.form-label {
  display: block;
  font: var(--text-sm);
  font-weight: 500;
  color: var(--text-secondary);
  margin-bottom: 6px;
}
.form-required::after {
  content: ' *';
  color: var(--danger, #ef4444);
}
.form-input, .form-select {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm, 6px);
  font: var(--text-sm);
  color: var(--ink);
  background: var(--surface);
  transition: border-color 0.15s, box-shadow 0.15s;
}
.form-input:focus, .form-select:focus {
  outline: none;
  border-color: var(--primary);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--primary) 15%, transparent);
}
.form-input:disabled {
  background: var(--bg-muted);
  color: var(--text-tertiary);
  cursor: not-allowed;
}
.form-error .form-input,
.form-error .form-select {
  border-color: var(--danger, #ef4444);
}
.form-error-msg {
  font: var(--text-xs);
  color: var(--danger, #ef4444);
  margin-top: 4px;
  display: block;
}

/* Extra roles */
.extra-roles {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 16px;
  padding: 8px 12px;
  border: 1px solid var(--border-light);
  border-radius: var(--radius-sm, 6px);
  background: var(--bg-muted);
  max-height: 140px;
  overflow-y: auto;
}
.extra-role-check {
  display: flex;
  align-items: center;
  gap: 6px;
  font: var(--text-sm);
  color: var(--text-secondary);
  cursor: pointer;
  white-space: nowrap;
}
.extra-role-check input[type="checkbox"] {
  width: 15px;
  height: 15px;
  accent-color: var(--primary);
}
.form-hint {
  display: block;
  font: var(--text-xs);
  color: var(--text-tertiary);
  margin-top: 4px;
}

/* Password strength */
.pwd-strength {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 6px;
}
.pwd-strength-bar {
  flex: 1;
  height: 4px;
  background: var(--bg-muted);
  border-radius: 2px;
  overflow: hidden;
}
.pwd-strength-fill {
  height: 100%;
  border-radius: 2px;
  transition: width 0.3s, background 0.3s;
}
.strength-weak { width: 33%; background: var(--danger, #ef4444); }
.strength-medium { width: 66%; background: var(--warning, #f59e0b); }
.strength-strong { width: 100%; background: var(--success, #10b981); }
.pwd-strength-label {
  font: var(--text-xs);
  font-weight: 600;
  white-space: nowrap;
}
.strength-text-weak { color: var(--danger, #ef4444); }
.strength-text-medium { color: var(--warning, #f59e0b); }
.strength-text-strong { color: var(--success, #10b981); }

/* Responsive */
@media (max-width: 768px) {
  .user-stats {
    grid-template-columns: repeat(2, 1fr);
  }
  .form-row {
    grid-template-columns: 1fr;
  }
}
</style>
