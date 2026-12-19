<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('product.title') }}</h1>
        <p class="page-subtitle">{{ $t('product.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="openCreate">{{ $t('product.create') }}</button>
      </div>
    </div>

    <!-- Filters -->
    <div class="customer-filters">
      <div class="search-box">
        <span class="search-icon">⌕</span>
        <input class="form-input" v-model="search" :placeholder="$t('product.search')" @input="onSearch" />
      </div>
      <div class="filter-chip" :class="{ active: catFilter === '' }" @click="catFilter = ''">{{ $t('common.viewAll') }}</div>
      <div class="filter-chip" :class="{ active: catFilter === 'product' }" @click="catFilter = 'product'">{{ $t('product.category_product') }}</div>
      <div class="filter-chip" :class="{ active: catFilter === 'service' }" @click="catFilter = 'service'">{{ $t('product.category_service') }}</div>
      <div class="filter-chip" :class="{ active: catFilter === 'solution' }" @click="catFilter = 'solution'">{{ $t('product.category_solution') }}</div>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="loading-wrap">
      <div class="spinner"></div>
      <span>{{ $t('common.loading') }}</span>
    </div>

    <!-- Empty -->
    <div v-else-if="filteredProducts.length === 0" class="empty-wrap">
      <div class="empty-icon">📦</div>
      <p class="empty-text">{{ $t('product.noProducts') }}</p>
      <p class="empty-hint">{{ $t('product.noProductsHint') }}</p>
    </div>

    <!-- Product Grid -->
    <div v-else class="product-grid">
      <div v-for="p in filteredProducts" :key="p.id" class="product-card" @click="openEdit(p)">
        <div class="product-card-header">
          <span class="product-code">{{ p.productCode }}</span>
          <span class="badge" :class="'badge-' + statusBadgeClass(p.status)">{{ $t('product.status_' + p.status) }}</span>
        </div>
        <h3 class="product-name">{{ p.name }}</h3>
        <p v-if="p.description" class="product-desc">{{ truncate(p.description, 80) }}</p>
        <div class="product-category-tag">
          <span class="category-chip">{{ $t('product.category_' + p.category) }}</span>
          <span v-if="p.subCategory" class="sub-category">{{ p.subCategory }}</span>
        </div>
        <div class="product-meta">
          <div class="meta-item">
            <span class="meta-label">{{ $t('product.unitPrice') }}</span>
            <span class="meta-value price">¥{{ (p.unitPrice || 0).toLocaleString() }}</span>
          </div>
          <div class="meta-item">
            <span class="meta-label">{{ $t('product.unit') }}</span>
            <span class="meta-value">{{ unitLabel(p.unit) }}</span>
          </div>
          <div v-if="p.leadTime > 0" class="meta-item">
            <span class="meta-label">{{ $t('product.leadTime') }}</span>
            <span class="meta-value">{{ p.leadTime }}{{ $t('product.dayUnit') }}</span>
          </div>
        </div>
        <div v-if="p.tags && p.tags.length > 0" class="product-tags">
          <span v-for="tag in p.tags" :key="tag" class="tag">{{ tag }}</span>
        </div>
        <div v-if="p.specifications && p.specifications.length > 0" class="product-specs">
          <span v-for="spec in p.specifications.slice(0, 3)" :key="spec.name" class="spec-item">
            {{ spec.name }}: {{ spec.value }}{{ spec.unit || '' }}
          </span>
        </div>
        <div class="product-card-actions">
          <button class="btn btn-sm btn-outline" @click.stop="openEdit(p)">{{ $t('common.edit') }}</button>
          <button class="btn btn-sm btn-outline-danger" @click.stop="confirmDelete(p)">{{ $t('common.delete') }}</button>
        </div>
      </div>
    </div>

    <!-- Create/Edit Modal -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal-content modal-lg">
        <div class="modal-header">
          <h3>{{ editingProduct ? $t('common.edit') : $t('product.create') }}</h3>
          <button class="modal-close" @click="showModal = false">✕</button>
        </div>
        <div class="modal-body">
          <div class="form-row">
            <div class="form-group">
              <label>{{ $t('product.code') }} *</label>
              <input class="form-input" v-model="form.productCode" placeholder="PRD-001" />
            </div>
            <div class="form-group">
              <label>{{ $t('product.name') }} *</label>
              <input class="form-input" v-model="form.name" :placeholder="$t('product.name')" />
            </div>
          </div>
          <div class="form-row">
            <div class="form-group">
              <label>{{ $t('product.category') }} *</label>
              <select class="form-input" v-model="form.category">
                <option value="product">{{ $t('product.category_product') }}</option>
                <option value="service">{{ $t('product.category_service') }}</option>
                <option value="solution">{{ $t('product.category_solution') }}</option>
              </select>
            </div>
            <div class="form-group">
              <label>{{ $t('product.subCategory') }}</label>
              <input class="form-input" v-model="form.subCategory" :placeholder="$t('product.subCategoryPlaceholder')" />
            </div>
            <div class="form-group">
              <label>{{ $t('product.status') }}</label>
              <select class="form-input" v-model="form.status">
                <option value="active">{{ $t('product.status_active') }}</option>
                <option value="inactive">{{ $t('product.status_inactive') }}</option>
                <option value="archived">{{ $t('product.status_archived') }}</option>
              </select>
            </div>
          </div>
          <div class="form-row">
            <div class="form-group">
              <label>{{ $t('product.unitPrice') }} (¥)</label>
              <input class="form-input" v-model.number="form.unitPrice" type="number" step="0.01" />
            </div>
            <div class="form-group">
              <label>{{ $t('product.costPrice') }} (¥)</label>
              <input class="form-input" v-model.number="form.costPrice" type="number" step="0.01" />
            </div>
            <div class="form-group">
              <label>{{ $t('product.unit') }}</label>
              <input class="form-input" v-model="form.unit" :placeholder="$t('product.unitPlaceholder')" />
            </div>
          </div>
          <div class="form-row">
            <div class="form-group">
              <label>{{ $t('product.minOrderQty') }}</label>
              <input class="form-input" v-model.number="form.minOrderQty" type="number" min="1" />
            </div>
            <div class="form-group">
              <label>{{ $t('product.leadTime') }}</label>
              <input class="form-input" v-model.number="form.leadTime" type="number" min="0" />
            </div>
          </div>
          <div class="form-group">
            <label>{{ $t('product.description') }}</label>
            <textarea class="form-input" v-model="form.description" rows="3" :placeholder="$t('product.descriptionPlaceholder')"></textarea>
          </div>
          <div class="form-group">
            <label>{{ $t('product.tags') }}</label>
            <input class="form-input" v-model="tagsInput" :placeholder="$t('product.tagsPlaceholder')" @blur="parseTags" />
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-outline" @click="showModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSave" :disabled="saving">
            {{ saving ? $t('common.saving') : (editingProduct ? $t('common.save') : $t('product.create')) }}
          </button>
        </div>
      </div>
    </div>

    <!-- Delete Confirm -->
    <div v-if="showDeleteModal" class="modal-overlay" @click.self="showDeleteModal = false">
      <div class="modal-content modal-sm">
        <div class="modal-header">
          <h3>{{ $t('message.deleteConfirm') }}</h3>
        </div>
        <div class="modal-body">
          <i18n-t keypath="product.confirmDelete" tag="p">
            <template #name><strong>{{ deleteTarget?.name }}</strong></template>
          </i18n-t>
        </div>
        <div class="modal-footer">
          <button class="btn btn-outline" @click="showDeleteModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-danger" @click="handleDelete">{{ $t('common.delete') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useAppStore } from '@/stores/app'
import { api } from '@/api/client'
import { useI18n } from 'vue-i18n'
const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(true)
const products = ref([])
const search = ref('')
const catFilter = ref('')
const showModal = ref(false)
const showDeleteModal = ref(false)
const editingProduct = ref(null)
const deleteTarget = ref(null)
const saving = ref(false)
const tagsInput = ref('')

const form = ref({
  productCode: '', name: '', description: '', category: 'product',
  subCategory: '', unit: '套', unitPrice: 0, costPrice: 0,
  status: 'active', minOrderQty: 1, leadTime: 0, tags: []
})

// Debounced search
let searchTimer = null
function onSearch() {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => fetchProducts(), 300)
}

const filteredProducts = computed(() => {
  let list = products.value
  if (catFilter.value) list = list.filter(p => p.category === catFilter.value)
  return list
})

async function fetchProducts() {
  loading.value = true
  try {
    const res = await api.get('/products', { params: { search: search.value, category: catFilter.value } })
    products.value = res.data?.data ?? res.data ?? []
  } catch (e) {
    console.error('Failed to fetch products:', e)
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingProduct.value = null
  form.value = { productCode: '', name: '', description: '', category: 'product', subCategory: '', unit: '套', unitPrice: 0, costPrice: 0, status: 'active', minOrderQty: 1, leadTime: 0, tags: [] }
  tagsInput.value = ''
  showModal.value = true
}

function openEdit(p) {
  editingProduct.value = p
  form.value = { ...p }
  tagsInput.value = (p.tags || []).join(', ')
  showModal.value = true
}

function parseTags() {
  form.value.tags = tagsInput.value.split(',').map(t => t.trim()).filter(Boolean)
}

async function handleSave() {
  saving.value = true
  try {
    const payload = {
      productCode: form.value.productCode,
      name: form.value.name,
      description: form.value.description,
      category: form.value.category,
      subCategory: form.value.subCategory,
      unit: form.value.unit,
      unitPrice: Number(form.value.unitPrice),
      costPrice: Number(form.value.costPrice),
      status: form.value.status,
      minOrderQty: Number(form.value.minOrderQty),
      leadTime: Number(form.value.leadTime),
      tags: form.value.tags
    }
    if (editingProduct.value) {
      await api.put(`/products/${editingProduct.value.id}`, payload)
    } else {
      await api.post('/products', payload)
    }
    showModal.value = false
    await fetchProducts()
  } catch (e) {
    console.error('Save product failed:', e)
    alert(t('product.saveFailed', { message: e.response?.data?.message || e.message }))
  } finally {
    saving.value = false
  }
}

function confirmDelete(p) {
  deleteTarget.value = p
  showDeleteModal.value = true
}

async function handleDelete() {
  try {
    await api.delete(`/products/${deleteTarget.value.id}`)
    showDeleteModal.value = false
    await fetchProducts()
  } catch (e) {
    console.error('Delete product failed:', e)
    alert(t('product.deleteFailed'))
  }
}

function statusBadgeClass(status) {
  return { active: 'success', inactive: 'warning', archived: 'secondary' }[status] || 'secondary'
}

function unitLabel(value) {
  const labels = { 套: t('product.unitSet') }
  return Object.hasOwn(labels, value) ? labels[value] : value
}

function truncate(str, len) {
  return str.length > len ? str.slice(0, len) + '...' : str
}

onMounted(fetchProducts)
</script>

<style scoped>
.product-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
  padding: 8px 0;
}
.product-card {
  background: var(--bg-card, #fff);
  border: 1px solid var(--border-color, #e0e0e0);
  border-radius: 12px;
  padding: 20px;
  cursor: pointer;
  transition: all 0.2s ease;
}
.product-card:hover {
  box-shadow: 0 4px 20px rgba(0,0,0,0.08);
  transform: translateY(-2px);
  border-color: var(--color-primary, #1976d2);
}
.product-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
.product-code {
  font-family: var(--font-mono, monospace);
  font-size: 11px;
  color: var(--text-tertiary, #999);
  background: var(--bg-tertiary, #f5f5f5);
  padding: 2px 8px;
  border-radius: 4px;
}
.product-name {
  font-size: 16px;
  font-weight: 600;
  margin: 0 0 6px 0;
  color: var(--text-primary, #222);
}
.product-desc {
  font-size: 13px;
  color: var(--text-secondary, #666);
  margin: 0 0 10px 0;
  line-height: 1.5;
}
.product-category-tag {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}
.category-chip {
  font-size: 11px;
  padding: 2px 10px;
  border-radius: 12px;
  background: #e3f2fd;
  color: #1565c0;
  font-weight: 500;
}
.sub-category {
  font-size: 12px;
  color: var(--text-tertiary, #999);
}
.product-meta {
  display: flex;
  gap: 20px;
  margin-bottom: 10px;
}
.meta-item {
  display: flex;
  flex-direction: column;
}
.meta-label {
  font-size: 11px;
  color: var(--text-tertiary, #999);
}
.meta-value {
  font-size: 14px;
  font-weight: 500;
  color: var(--text-primary, #222);
}
.meta-value.price {
  color: #e65100;
  font-weight: 600;
}
.product-tags {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  margin-bottom: 10px;
}
.tag {
  font-size: 11px;
  padding: 1px 8px;
  border-radius: 10px;
  background: #f3e5f5;
  color: #7b1fa2;
}
.product-specs {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 14px;
  padding: 8px;
  background: var(--bg-tertiary, #fafafa);
  border-radius: 6px;
}
.spec-item {
  font-size: 11px;
  color: var(--text-secondary, #666);
}
.product-card-actions {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
  padding-top: 12px;
  border-top: 1px solid var(--border-color, #eee);
}

/* Modal styles */
.modal-overlay {
  position: fixed; inset: 0;
  background: rgba(0,0,0,0.4);
  display: flex; align-items: center; justify-content: center;
  z-index: 1000;
}
.modal-content {
  background: var(--bg-card, #fff);
  border-radius: 12px;
  width: 90%;
  max-width: 640px;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 8px 32px rgba(0,0,0,0.15);
}
.modal-sm { max-width: 420px; }
.modal-header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 16px 24px; border-bottom: 1px solid var(--border-color, #eee);
}
.modal-header h3 { margin: 0; font-size: 16px; }
.modal-close {
  background: none; border: none; font-size: 18px; cursor: pointer;
  color: var(--text-tertiary, #999);
  padding: 4px 8px; border-radius: 4px;
}
.modal-close:hover { background: var(--bg-hover, #f0f0f0); color: var(--text-primary, #222); }
.modal-body { padding: 20px 24px; }
.modal-footer {
  display: flex; justify-content: flex-end; gap: 10px;
  padding: 12px 24px; border-top: 1px solid var(--border-color, #eee);
}
.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-bottom: 12px;
}
.form-group { display: flex; flex-direction: column; gap: 4px; }
.form-group label { font-size: 13px; font-weight: 500; color: var(--text-secondary, #555); }
.form-input {
  padding: 8px 12px;
  border: 1px solid var(--border-color, #ddd);
  border-radius: 6px;
  font-size: 14px;
  background: var(--bg-input, #fff);
  color: var(--text-primary, #222);
  transition: border-color 0.2s;
}
.form-input:focus { outline: none; border-color: var(--color-primary, #1976d2); }
textarea.form-input { resize: vertical; }

.product-grid .btn-sm {
  padding: 4px 12px;
  font-size: 12px;
  border-radius: 6px;
  border: 1px solid var(--border-color, #ddd);
  background: var(--bg-card, #fff);
  color: var(--text-secondary, #555);
  cursor: pointer;
  transition: all 0.15s;
}
.product-grid .btn-sm:hover { background: var(--bg-hover, #f5f5f5); }
.btn-outline-danger { color: #d32f2f; border-color: #ffcdd2; }
.btn-outline-danger:hover { background: #ffebee; }
.btn-outline { background: var(--bg-card, #fff); border: 1px solid var(--border-color, #ddd); color: var(--text-primary, #222); cursor: pointer; padding: 8px 16px; border-radius: 6px; font-size: 14px; }
.btn-primary { background: var(--color-primary, #1976d2); border: none; color: #fff; cursor: pointer; padding: 8px 16px; border-radius: 6px; font-size: 14px; font-weight: 500; }
.btn-primary:disabled { opacity: 0.6; cursor: not-allowed; }
.btn-danger { background: #d32f2f; border: none; color: #fff; cursor: pointer; padding: 8px 16px; border-radius: 6px; font-size: 14px; }

/* Loading & Empty */
.loading-wrap { display: flex; flex-direction: column; align-items: center; padding: 60px 20px; color: var(--text-tertiary, #999); gap: 12px; }
.spinner { width: 32px; height: 32px; border: 3px solid var(--border-color, #eee); border-top-color: var(--color-primary, #1976d2); border-radius: 50%; animation: spin 0.8s infinite linear; }
@keyframes spin { to { transform: rotate(360deg); } }
.empty-wrap { text-align: center; padding: 60px 20px; }
.empty-icon { font-size: 48px; margin-bottom: 12px; }
.empty-text { font-size: 16px; color: var(--text-secondary, #666); margin: 0 0 6px 0; }
.empty-hint { font-size: 13px; color: var(--text-tertiary, #999); margin: 0; }
</style>
