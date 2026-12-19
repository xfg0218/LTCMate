<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('admin.roleManagement') }}</h1>
        <p class="page-subtitle">{{ $t('admin.roleSubtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="openCreateModal">+ {{ $t('admin.createRole') }}</button>
      </div>
    </div>

    <div class="table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th>{{ $t('admin.roleName') }}</th>
            <th>{{ $t('admin.roleCode') }}</th>
            <th>{{ $t('admin.roleLevel') }}</th>
            <th>{{ $t('admin.dataScope') }}</th>
            <th>{{ $t('admin.description') }}</th>
            <th>{{ $t('admin.menuCount') }}</th>
            <th>{{ $t('admin.status') }}</th>
            <th>{{ $t('admin.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in roles" :key="r.id">
            <td style="font-weight:600">{{ r.name }}</td>
            <td><span style="font-family:var(--font-mono);font-size:12px;background:var(--bg-muted);padding:2px 8px;border-radius:4px">{{ r.code }}</span></td>
            <td><span class="badge badge-level">{{ levelLabel(r.level) }}</span></td>
            <td><span class="badge badge-neutral">{{ scopeLabel(r.dataScope) }}</span></td>
            <td>{{ r.description || '-' }}</td>
            <td><span class="badge badge-info">{{ (r.menuIds || []).length }}</span></td>
            <td>
              <span class="badge" :class="r.status === 1 ? 'badge-success' : 'badge-neutral'">
                {{ r.status === 1 ? $t('admin.active') : $t('admin.disabled') }}
              </span>
            </td>
            <td>
              <div style="display:flex;gap:4px">
                <button class="btn btn-ghost btn-sm" @click="openPermModal(r)">{{ $t('admin.assignPerms') }}</button>
                <button class="btn btn-ghost btn-sm" @click="openEditModal(r)">{{ $t('common.edit') }}</button>
                <button v-if="r.code !== 'admin'" class="btn btn-ghost btn-sm" style="color:var(--danger)" @click="handleDelete(r)">{{ $t('common.delete') }}</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Create/Edit Role Modal -->
    <div v-if="showRoleModal" class="modal-overlay" @click.self="showRoleModal = false">
      <div class="modal">
        <div class="modal-header">
          <h2>{{ editingRole ? $t('admin.editRole') : $t('admin.createRole') }}</h2>
          <button class="btn-ghost btn-icon" @click="showRoleModal = false">✕</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label class="form-label form-required">{{ $t('admin.roleName') }}</label>
            <input class="form-input" v-model="roleForm.name" :placeholder="$t('admin.roleName')" />
          </div>
          <div class="form-group">
            <label class="form-label form-required">{{ $t('admin.roleCode') }}</label>
            <input class="form-input" v-model="roleForm.code" :disabled="!!editingRole" placeholder="role_code" />
          </div>
          <div class="form-group">
            <label class="form-label">{{ $t('admin.description') }}</label>
            <textarea class="form-textarea" v-model="roleForm.description" :placeholder="$t('admin.roleView.descriptionPlaceholder')"></textarea>
          </div>
          <div class="form-row">
            <div class="form-group">
              <label class="form-label">{{ $t('admin.roleLevel') }}</label>
              <select class="form-select" v-model="roleForm.level">
                <option :value="0">{{ $t('admin.levelUnset') }}</option>
                <option v-for="lv in 5" :key="lv" :value="lv">{{ $t(`admin.levelL${lv}`) }}</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('admin.dataScope') }}</label>
              <select class="form-select" v-model="roleForm.dataScope">
                <option value="SELF">{{ $t('admin.scopeSelf') }}</option>
                <option value="DEPT">{{ $t('admin.scopeDept') }}</option>
                <option value="ALL_READ">{{ $t('admin.scopeAllRead') }}</option>
                <option value="ALL">{{ $t('admin.scopeAll') }}</option>
                <option value="DOMAIN">{{ $t('admin.scopeDomain') }}</option>
              </select>
            </div>
          </div>
          <div class="form-group">
            <label class="form-label">{{ $t('admin.status') }}</label>
            <select class="form-select" v-model="roleForm.status">
              <option :value="1">{{ $t('admin.active') }}</option>
              <option :value="0">{{ $t('admin.disabled') }}</option>
            </select>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-outline" @click="showRoleModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSaveRole">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- Permission Assignment Modal -->
    <div v-if="showPermModal" class="modal-overlay" @click.self="showPermModal = false">
      <div class="modal" style="max-width:640px">
        <div class="modal-header">
          <h2>{{ $t('admin.assignPerms') }} - {{ permRole?.name }}</h2>
          <button class="btn-ghost btn-icon" @click="showPermModal = false">✕</button>
        </div>
        <div class="modal-body">
          <div style="display:flex;gap:8px;margin-bottom:12px">
            <button class="btn btn-outline btn-sm" @click="checkAll">{{ $t('admin.checkAll') }}</button>
            <button class="btn btn-outline btn-sm" @click="uncheckAll">{{ $t('admin.uncheckAll') }}</button>
          </div>
          <div class="perm-tree">
            <div v-for="menu in allMenus" :key="menu.id" class="perm-tree-node">
              <label class="perm-check">
                <input type="checkbox" :value="menu.id" v-model="selectedMenuIds" @change="onParentChange(menu)" />
                <span class="perm-icon">{{ menu.icon || '◇' }}</span>
                <span>{{ menu.name }}</span>
                <span style="font-size:11px;color:var(--text-tertiary);margin-left:4px">{{ menu.permKey }}</span>
              </label>
              <div v-if="menu.children && menu.children.length" class="perm-children">
                <label v-for="child in menu.children" :key="child.id" class="perm-check">
                  <input type="checkbox" :value="child.id" v-model="selectedMenuIds" @change="onChildChange(menu, child)" />
                  <span class="perm-icon">{{ child.icon || '◇' }}</span>
                  <span>{{ child.name }}</span>
                  <span style="font-size:11px;color:var(--text-tertiary);margin-left:4px">{{ child.permKey }}</span>
                </label>
              </div>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-outline" @click="showPermModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSavePerms">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'

const { t } = useI18n()
const roles = ref([])
const allMenus = ref([])
const showRoleModal = ref(false)
const showPermModal = ref(false)
const editingRole = ref(null)
const permRole = ref(null)
const selectedMenuIds = ref([])

const roleForm = ref({ name: '', code: '', description: '', status: 1, level: 0, dataScope: 'SELF' })

const scopeKeyMap = { SELF: 'scopeSelf', DEPT: 'scopeDept', ALL_READ: 'scopeAllRead', ALL: 'scopeAll', DOMAIN: 'scopeDomain' }

function levelLabel(level) {
  return level >= 1 && level <= 5 ? t(`admin.levelL${level}`) : t('admin.levelUnset')
}

function scopeLabel(scope) {
  return scopeKeyMap[scope] ? t(`admin.${scopeKeyMap[scope]}`) : (scope || t('admin.levelUnset'))
}

async function loadData() {
  const [rolesRes, menusRes] = await Promise.all([
    api.get('/admin/roles'),
    api.get('/admin/menus')
  ])
  roles.value = rolesRes.data.data
  allMenus.value = menusRes.data.data
}

function openCreateModal() {
  editingRole.value = null
  roleForm.value = { name: '', code: '', description: '', status: 1, level: 0, dataScope: 'SELF' }
  showRoleModal.value = true
}

function openEditModal(role) {
  editingRole.value = role
  roleForm.value = {
    name: role.name, code: role.code, description: role.description || '',
    status: role.status, level: role.level || 0, dataScope: role.dataScope || 'SELF'
  }
  showRoleModal.value = true
}

async function handleSaveRole() {
  if (!roleForm.value.name || !roleForm.value.code) return
  if (editingRole.value) {
    await api.put(`/admin/roles/${editingRole.value.id}`, roleForm.value)
  } else {
    await api.post('/admin/roles', roleForm.value)
  }
  showRoleModal.value = false
  await loadData()
}

async function handleDelete(role) {
  if (!confirm(t('admin.roleView.deleteConfirm', { name: role.name }))) return
  await api.delete(`/admin/roles/${role.id}`)
  await loadData()
}

function openPermModal(role) {
  permRole.value = role
  selectedMenuIds.value = [...(role.menuIds || [])]
  showPermModal.value = true
}

function checkAll() {
  const ids = []
  for (const m of allMenus.value) {
    ids.push(m.id)
    if (m.children) {
      for (const c of m.children) ids.push(c.id)
    }
  }
  selectedMenuIds.value = ids
}

function uncheckAll() {
  selectedMenuIds.value = []
}

function onParentChange(menu) {
  if (selectedMenuIds.value.includes(menu.id) && menu.children) {
    for (const c of menu.children) {
      if (!selectedMenuIds.value.includes(c.id)) {
        selectedMenuIds.value.push(c.id)
      }
    }
  } else if (!selectedMenuIds.value.includes(menu.id) && menu.children) {
    selectedMenuIds.value = selectedMenuIds.value.filter(id => !menu.children.some(c => c.id === id))
  }
}

function onChildChange(parent, child) {
  if (selectedMenuIds.value.includes(child.id) && !selectedMenuIds.value.includes(parent.id)) {
    selectedMenuIds.value.push(parent.id)
  }
}

async function handleSavePerms() {
  await api.put(`/admin/roles/${permRole.value.id}`, { menuIds: selectedMenuIds.value })
  showPermModal.value = false
  await loadData()
}

onMounted(loadData)
</script>

<style scoped>
.perm-tree {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 400px;
  overflow-y: auto;
}
.perm-tree-node {
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  padding: 8px 12px;
}
.perm-check {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  font: var(--text-sm);
  color: var(--ink);
}
.perm-check input[type="checkbox"] {
  width: 16px;
  height: 16px;
  accent-color: var(--primary);
}
.perm-icon {
  font-size: 14px;
  opacity: 0.6;
}
.perm-children {
  margin-top: 8px;
  padding-left: 24px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  border-top: 1px dashed var(--border-light);
  padding-top: 8px;
}
</style>
