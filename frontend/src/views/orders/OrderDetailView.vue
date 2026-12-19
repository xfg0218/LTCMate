<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <router-link to="/orders" class="back-link">← {{ $t('order.backToOrders') }}</router-link>
        <h1 class="page-title" v-if="order">{{ order.orderNumber }}</h1>
      </div>
      <div v-if="order" style="display:flex;gap:8px">
        <button v-if="order.status === 'draft'" class="btn btn-primary" @click="submitApproval">{{ $t('order.submitApproval') }}</button>
        <button v-if="order.status === 'delivered' || order.status === 'shipping'" class="btn btn-primary" @click="signoff">{{ $t('order.signoffConfirmBtn') }}</button>
      </div>
    </div>

    <div v-if="!order" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-if="order">
      <div class="contract-summary">
        <div class="stat-card"><div class="stat-label">{{ $t('order.orderAmount') }}</div><div class="stat-value">¥{{ (order.totalAmount || 0).toLocaleString() }}</div></div>
        <div class="stat-card accent"><div class="stat-label">{{ $t('order.discountedAmount') }}</div><div class="stat-value">¥{{ (order.finalAmount || 0).toLocaleString() }}</div></div>
        <div class="stat-card info"><div class="stat-label">{{ $t('order.status') }}</div><div class="stat-value" style="font-size:16px">{{ statusLabel(order.status) }}</div></div>
        <div class="stat-card"><div class="stat-label">{{ $t('order.type') }}</div><div class="stat-value" style="font-size:16px">{{ typeLabel(order.orderType) }}</div></div>
      </div>

      <div class="detail-grid" style="margin-bottom:16px">
        <div class="detail-item"><span class="detail-label">{{ $t('order.relatedContract') }}</span>
          <router-link v-if="order.contractId" :to="`/contracts/${order.contractId}`" class="btn-link">{{ order.contractId.slice(0, 12) }}…</router-link>
          <span v-else>-</span>
        </div>
        <div class="detail-item"><span class="detail-label">{{ $t('order.shippingDate') }}</span><span>{{ order.shippingDate || '-' }}</span></div>
        <div class="detail-item"><span class="detail-label">{{ $t('order.deliveryDate') }}</span><span>{{ order.deliveryDate || '-' }}</span></div>
        <div class="detail-item"><span class="detail-label">{{ $t('order.signoff') }}</span><span>{{ order.signoffDate ? `${order.signoffDate}（${order.signoffBy || ''}）` : '-' }}</span></div>
        <div class="detail-item"><span class="detail-label">{{ $t('order.createdAt') }}</span><span>{{ (order.createdAt || '').slice(0, 10) }}</span></div>
        <div class="detail-item"><span class="detail-label">{{ $t('order.remark') }}</span><span>{{ order.remark || '-' }}</span></div>
      </div>

      <h3 style="margin:16px 0 8px">{{ $t('order.logistics') }}
        <button v-if="['approved','confirmed','shipping'].includes(order.status)" class="btn btn-primary" style="float:right" @click="openShippingModal">{{ $t('order.updateShipping') }}</button>
      </h3>
      <div class="detail-grid" style="margin-bottom:16px">
        <div class="detail-item"><span class="detail-label">{{ $t('order.carrier') }}</span><span>{{ order.shippingCarrier || '-' }}</span></div>
        <div class="detail-item"><span class="detail-label">{{ $t('order.trackingNumber') }}</span><span style="font-family:var(--font-mono)">{{ order.trackingNumber || '-' }}</span></div>
        <div class="detail-item"><span class="detail-label">{{ $t('order.closeInfo') }}</span><span>{{ order.closedAt ? `${order.closedAt.slice(0,10)}（${order.closeReason || ''}）` : '-' }}</span></div>
      </div>

      <h3 style="margin:16px 0 8px">{{ $t('order.shippingList') }}
        <button v-if="order.status === 'shipping'" class="btn btn-primary" style="float:right" @click="confirmDelivery">{{ $t('order.confirmReceipt') }}</button>
      </h3>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('order.product') }}</th><th>{{ $t('order.quantity') }}</th><th>{{ $t('order.shippedAt') }}</th><th>{{ $t('order.receivedAt') }}</th><th>{{ $t('order.status') }}</th></tr></thead>
          <tbody>
            <tr v-for="item in shippingItems" :key="item.id">
              <td>{{ item.productName }}</td>
              <td>{{ item.quantity }}</td>
              <td>{{ (item.shippedAt || '').slice(0, 16) || '-' }}</td>
              <td>{{ (item.deliveredAt || '').slice(0, 16) || '-' }}</td>
              <td><span class="badge" :class="{ pending: 'badge-default', shipped: 'badge-warning', delivered: 'badge-success' }[item.status] || 'badge-default'">{{ { pending: $t('order.toShip'), shipped: $t('order.shipped'), delivered: $t('order.itemReceived') }[item.status] || item.status }}</span></td>
            </tr>
            <tr v-if="!shippingItems.length"><td colspan="5" style="text-align:center;color:var(--text-tertiary)">{{ $t('order.noShippingItems') }}</td></tr>
          </tbody>
        </table>
      </div>

      <h3 style="margin:16px 0 8px">{{ $t('order.items') }}
        <button class="btn btn-primary" style="float:right" @click="openAddItem">＋ {{ $t('order.addItem') }}</button>
      </h3>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('order.product') }}</th><th>{{ $t('order.spec') }}</th><th>{{ $t('order.quantity') }}</th><th>{{ $t('order.unitPrice') }}</th><th>{{ $t('order.discountPct') }}</th><th>{{ $t('order.subtotal') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
          <tbody>
            <tr v-for="it in items" :key="it.id">
              <td>{{ it.productName }}</td>
              <td>{{ it.spec || '-' }}</td>
              <td>{{ it.quantity }}</td>
              <td>¥{{ (it.unitPrice || 0).toLocaleString() }}</td>
              <td>{{ it.discount || 0 }}</td>
              <td style="font-weight:600">¥{{ (it.subtotal || 0).toLocaleString() }}</td>
              <td><button class="btn-link danger" @click="removeItem(it)">{{ $t('common.delete') }}</button></td>
            </tr>
            <tr v-if="!items.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('order.noItemsHint') }}</td></tr>
          </tbody>
        </table>
      </div>
      <div v-if="items.length" style="margin-top:8px;text-align:right">
        <button class="btn" @click="recalc">{{ $t('order.recalcTotal') }}</button>
        <span style="margin-left:12px;font-size:13px;color:var(--text-secondary)">{{ $t('order.itemsTotal') }}¥{{ itemsTotal.toLocaleString() }}</span>
      </div>
    </template>

    <!-- 添加明细弹窗 -->
    <div v-if="itemModal.show" class="modal-overlay" @click.self="itemModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('order.addItemTitle') }}</h3><button class="modal-close" @click="itemModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('order.productName') }} *</label><input class="form-input" v-model="itemModal.productName" /></div>
          <div class="form-group"><label>{{ $t('order.spec') }}</label><input class="form-input" v-model="itemModal.spec" /></div>
          <div class="form-group"><label>{{ $t('order.quantity') }} *</label><input class="form-input" type="number" v-model.number="itemModal.quantity" /></div>
          <div class="form-group"><label>{{ $t('order.unitPrice') }} *</label><input class="form-input" type="number" v-model.number="itemModal.unitPrice" /></div>
          <div class="form-group"><label>{{ $t('order.discountPct') }}</label><input class="form-input" type="number" v-model.number="itemModal.discount" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="itemModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitItem">{{ $t('common.add') }}</button>
        </div>
      </div>
    </div>

    <!-- 发货管理弹窗 -->
    <div v-if="shippingModal.show" class="modal-overlay" @click.self="shippingModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('order.updateShippingTitle') }}</h3><button class="modal-close" @click="shippingModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('order.carrier') }}</label><input class="form-input" v-model="shippingModal.carrier" :placeholder="$t('order.carrierPlaceholder')" /></div>
          <div class="form-group"><label>{{ $t('order.trackingNumber') }}</label><input class="form-input" v-model="shippingModal.trackingNo" :placeholder="$t('order.trackingPlaceholder')" /></div>
          <div class="form-group"><label>{{ $t('order.shippingItemsLabel') }}</label>
            <textarea class="form-input" rows="4" v-model="shippingModal.itemsText" :placeholder="$t('order.shippingItemsPlaceholder')"></textarea>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="shippingModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitShipping">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useDataStore } from '@/stores/data'

const { t } = useI18n()
const route = useRoute()
const store = useDataStore()
const order = ref(null)
const items = ref([])
const shippingItems = ref([])
const itemModal = ref({ show: false, productName: '', spec: '', quantity: 1, unitPrice: 0, discount: 0 })
const shippingModal = ref({ show: false, carrier: '', trackingNo: '', itemsText: '' })

const itemsTotal = computed(() => items.value.reduce((s, it) => s + (it.subtotal || 0), 0))

function statusLabel(s) { return { draft: t('order.draft'), approved: t('order.approved'), confirmed: t('order.confirmed'), shipping: t('order.shipping'), delivered: t('order.delivered'), completed: t('order.status_completed'), canceled: t('order.cancelled'), closed: t('order.closed') }[s] || s }
function typeLabel(ty) { return { new: t('order.type_new'), standard: t('order.type_standard'), renewal: t('order.type_renewal'), upsell: t('order.type_upsell'), cross_sell: t('order.type_crossSell') }[ty] || ty || '-' }

async function load() {
  try {
    order.value = store._unwrap(await api.get(`/orders/${route.params.id}`))
    items.value = store._unwrap(await api.get(`/orders/${route.params.id}/items`))
    shippingItems.value = store._unwrap(await api.get(`/orders/${route.params.id}/shipping-items`))
  } catch (e) { console.error(e) }
}

function openAddItem() { itemModal.value = { show: true, productName: '', spec: '', quantity: 1, unitPrice: 0, discount: 0 } }
async function submitItem() {
  const m = itemModal.value
  if (!m.productName || !m.quantity || !m.unitPrice) { alert(t('order.fillItemFields')); return }
  const subtotal = m.quantity * m.unitPrice * (1 - (m.discount || 0) / 100)
  try {
    await api.post(`/orders/${route.params.id}/items`, {
      productName: m.productName, spec: m.spec, quantity: m.quantity,
      unitPrice: m.unitPrice, discount: m.discount || 0, subtotal
    })
    m.show = false
    await load()
  } catch (e) { alert(e?.response?.data?.message || t('order.addFailed')) }
}
async function removeItem(it) {
  if (!confirm(t('order.deleteItemConfirm', { name: it.productName }))) return
  try { await api.delete(`/orders/${route.params.id}/items/${it.id}`); await load() } catch (e) { alert(e?.response?.data?.message || t('common.deleteFailed')) }
}
async function recalc() {
  try {
    order.value = store._unwrap(await api.post(`/orders/${route.params.id}/recalc`))
  } catch (e) { alert(e?.response?.data?.message || t('order.recalcFailed')) }
}
async function submitApproval() {
  try { await api.post(`/orders/${route.params.id}/submit-approval`); await load() } catch (e) { alert(e?.response?.data?.message || t('order.submitFailed')) }
}
async function signoff() {
  if (!confirm(t('order.signoffThisOrder'))) return
  try { await api.post(`/orders/${route.params.id}/signoff`); await load() } catch (e) { alert(e?.response?.data?.message || t('order.signoffFailed')) }
}

function openShippingModal() {
  shippingModal.value = {
    show: true,
    carrier: order.value.shippingCarrier || '',
    trackingNo: order.value.trackingNumber || '',
    itemsText: ''
  }
}
async function submitShipping() {
  const m = shippingModal.value
  const itemsList = m.itemsText.split('\n').filter(Boolean).map(line => {
    const [name, qty] = line.split(',').map(s => s.trim())
    return { productName: name, quantity: parseFloat(qty) || 1 }
  })
  try {
    await api.put(`/orders/${route.params.id}/shipping`, {
      shippingCarrier: m.carrier,
      trackingNumber: m.trackingNo,
      items: itemsList
    })
    m.show = false
    await load()
  } catch (e) { alert(e?.response?.data?.message || t('common.saveFailed')) }
}
async function confirmDelivery() {
  if (!confirm(t('order.confirmDeliveryTip'))) return
  try { await api.post(`/orders/${route.params.id}/confirm-delivery`); await load() } catch (e) { alert(e?.response?.data?.message || t('order.operationFailed')) }
}

onMounted(load)
</script>

<style scoped>
.back-link { font-size: 13px; color: var(--text-secondary); text-decoration: none; }
.back-link:hover { color: var(--primary-color); }
.btn-link { background: none; border: none; color: var(--primary-color); cursor: pointer; font-size: 13px; text-decoration: none; }
.btn-link.danger { color: var(--danger-color); }
.detail-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 12px; padding: 16px; background: var(--bg-secondary); border-radius: 8px; }
.detail-item { display: flex; flex-direction: column; gap: 4px; font-size: 13px; }
.detail-label { color: var(--text-tertiary); font-size: 12px; }

.modal-overlay { position: fixed; inset: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 1000; }
.modal { background: var(--bg-primary); border-radius: 12px; width: 480px; max-width: 90vw; }
.modal-header { display: flex; justify-content: space-between; align-items: center; padding: 16px 20px; border-bottom: 1px solid var(--border-color); }
.modal-header h3 { margin: 0; }
.modal-close { background: none; border: none; font-size: 24px; cursor: pointer; color: var(--text-tertiary); }
.modal-body { padding: 20px; }
.modal-footer { display: flex; justify-content: flex-end; gap: 8px; padding: 16px 20px; border-top: 1px solid var(--border-color); }
.form-group { margin-bottom: 16px; }
.form-group label { display: block; margin-bottom: 6px; font-size: 13px; color: var(--text-secondary); }
.form-input { width: 100%; padding: 8px 12px; border: 1px solid var(--border-color); border-radius: 6px; background: var(--bg-primary); color: var(--text-primary); }
</style>
