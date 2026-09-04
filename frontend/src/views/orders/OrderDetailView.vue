<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <router-link to="/orders" class="back-link">← 返回订单列表</router-link>
        <h1 class="page-title" v-if="order">{{ order.orderNumber }}</h1>
      </div>
      <div v-if="order" style="display:flex;gap:8px">
        <button v-if="order.status === 'draft'" class="btn btn-primary" @click="submitApproval">提交审批</button>
        <button v-if="order.status === 'delivered' || order.status === 'shipping'" class="btn btn-primary" @click="signoff">签收确认</button>
      </div>
    </div>

    <div v-if="!order" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-if="order">
      <div class="contract-summary">
        <div class="stat-card"><div class="stat-label">订单金额</div><div class="stat-value">¥{{ (order.totalAmount || 0).toLocaleString() }}</div></div>
        <div class="stat-card accent"><div class="stat-label">折后金额</div><div class="stat-value">¥{{ (order.finalAmount || 0).toLocaleString() }}</div></div>
        <div class="stat-card info"><div class="stat-label">状态</div><div class="stat-value" style="font-size:16px">{{ statusLabel(order.status) }}</div></div>
        <div class="stat-card"><div class="stat-label">类型</div><div class="stat-value" style="font-size:16px">{{ typeLabel(order.orderType) }}</div></div>
      </div>

      <div class="detail-grid" style="margin-bottom:16px">
        <div class="detail-item"><span class="detail-label">关联合同</span>
          <router-link v-if="order.contractId" :to="`/contracts/${order.contractId}`" class="btn-link">{{ order.contractId.slice(0, 12) }}…</router-link>
          <span v-else>-</span>
        </div>
        <div class="detail-item"><span class="detail-label">发货日期</span><span>{{ order.shippingDate || '-' }}</span></div>
        <div class="detail-item"><span class="detail-label">交付日期</span><span>{{ order.deliveryDate || '-' }}</span></div>
        <div class="detail-item"><span class="detail-label">签收</span><span>{{ order.signoffDate ? `${order.signoffDate}（${order.signoffBy || ''}）` : '-' }}</span></div>
        <div class="detail-item"><span class="detail-label">创建时间</span><span>{{ (order.createdAt || '').slice(0, 10) }}</span></div>
        <div class="detail-item"><span class="detail-label">备注</span><span>{{ order.remark || '-' }}</span></div>
      </div>

      <h3 style="margin:16px 0 8px">物流信息
        <button v-if="['approved','confirmed','shipping'].includes(order.status)" class="btn btn-primary" style="float:right" @click="openShippingModal">更新发货</button>
      </h3>
      <div class="detail-grid" style="margin-bottom:16px">
        <div class="detail-item"><span class="detail-label">承运商</span><span>{{ order.shippingCarrier || '-' }}</span></div>
        <div class="detail-item"><span class="detail-label">物流单号</span><span style="font-family:var(--font-mono)">{{ order.trackingNumber || '-' }}</span></div>
        <div class="detail-item"><span class="detail-label">关闭信息</span><span>{{ order.closedAt ? `${order.closedAt.slice(0,10)}（${order.closeReason || ''}）` : '-' }}</span></div>
      </div>

      <h3 style="margin:16px 0 8px">发货清单
        <button v-if="order.status === 'shipping'" class="btn btn-primary" style="float:right" @click="confirmDelivery">确认收货</button>
      </h3>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>产品</th><th>数量</th><th>发货时间</th><th>收货时间</th><th>状态</th></tr></thead>
          <tbody>
            <tr v-for="item in shippingItems" :key="item.id">
              <td>{{ item.productName }}</td>
              <td>{{ item.quantity }}</td>
              <td>{{ (item.shippedAt || '').slice(0, 16) || '-' }}</td>
              <td>{{ (item.deliveredAt || '').slice(0, 16) || '-' }}</td>
              <td><span class="badge" :class="{ pending: 'badge-default', shipped: 'badge-warning', delivered: 'badge-success' }[item.status] || 'badge-default'">{{ { pending: '待发货', shipped: '已发货', delivered: '已收货' }[item.status] || item.status }}</span></td>
            </tr>
            <tr v-if="!shippingItems.length"><td colspan="5" style="text-align:center;color:var(--text-tertiary)">暂无发货清单</td></tr>
          </tbody>
        </table>
      </div>

      <h3 style="margin:16px 0 8px">订单明细
        <button class="btn btn-primary" style="float:right" @click="openAddItem">＋ 添加明细</button>
      </h3>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>产品</th><th>规格</th><th>数量</th><th>单价</th><th>折扣%</th><th>小计</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="it in items" :key="it.id">
              <td>{{ it.productName }}</td>
              <td>{{ it.spec || '-' }}</td>
              <td>{{ it.quantity }}</td>
              <td>¥{{ (it.unitPrice || 0).toLocaleString() }}</td>
              <td>{{ it.discount || 0 }}</td>
              <td style="font-weight:600">¥{{ (it.subtotal || 0).toLocaleString() }}</td>
              <td><button class="btn-link danger" @click="removeItem(it)">删除</button></td>
            </tr>
            <tr v-if="!items.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">暂无明细，请添加</td></tr>
          </tbody>
        </table>
      </div>
      <div v-if="items.length" style="margin-top:8px;text-align:right">
        <button class="btn" @click="recalc">重算订单总额</button>
        <span style="margin-left:12px;font-size:13px;color:var(--text-secondary)">明细合计：¥{{ itemsTotal.toLocaleString() }}</span>
      </div>
    </template>

    <!-- 添加明细弹窗 -->
    <div v-if="itemModal.show" class="modal-overlay" @click.self="itemModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>添加订单明细</h3><button class="modal-close" @click="itemModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>产品名称 *</label><input class="form-input" v-model="itemModal.productName" /></div>
          <div class="form-group"><label>规格</label><input class="form-input" v-model="itemModal.spec" /></div>
          <div class="form-group"><label>数量 *</label><input class="form-input" type="number" v-model.number="itemModal.quantity" /></div>
          <div class="form-group"><label>单价 *</label><input class="form-input" type="number" v-model.number="itemModal.unitPrice" /></div>
          <div class="form-group"><label>折扣 %</label><input class="form-input" type="number" v-model.number="itemModal.discount" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="itemModal.show = false">取消</button>
          <button class="btn btn-primary" @click="submitItem">添加</button>
        </div>
      </div>
    </div>

    <!-- 发货管理弹窗 -->
    <div v-if="shippingModal.show" class="modal-overlay" @click.self="shippingModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>更新发货信息</h3><button class="modal-close" @click="shippingModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>承运商</label><input class="form-input" v-model="shippingModal.carrier" placeholder="如：顺丰速运" /></div>
          <div class="form-group"><label>物流单号</label><input class="form-input" v-model="shippingModal.trackingNo" placeholder="如：SF1234567890" /></div>
          <div class="form-group"><label>发货清单（每行：产品名,数量）</label>
            <textarea class="form-input" rows="4" v-model="shippingModal.itemsText" placeholder="产品A,10&#10;产品B,5"></textarea>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="shippingModal.show = false">取消</button>
          <button class="btn btn-primary" @click="submitShipping">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '@/stores/app'
import { useDataStore } from '@/stores/data'

const route = useRoute()
const store = useDataStore()
const order = ref(null)
const items = ref([])
const shippingItems = ref([])
const itemModal = ref({ show: false, productName: '', spec: '', quantity: 1, unitPrice: 0, discount: 0 })
const shippingModal = ref({ show: false, carrier: '', trackingNo: '', itemsText: '' })

const itemsTotal = computed(() => items.value.reduce((s, it) => s + (it.subtotal || 0), 0))

function statusLabel(s) { return { draft: '草稿', approved: '已审批', confirmed: '已确认', shipping: '发货中', delivered: '已交付', completed: '已完成', canceled: '已取消', closed: '已关闭' }[s] || s }
function typeLabel(t) { return { new: '新购', standard: '标准', renewal: '续约', upsell: '增购', cross_sell: '交叉销售' }[t] || t || '-' }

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
  if (!m.productName || !m.quantity || !m.unitPrice) { alert('请填写产品/数量/单价'); return }
  const subtotal = m.quantity * m.unitPrice * (1 - (m.discount || 0) / 100)
  try {
    await api.post(`/orders/${route.params.id}/items`, {
      productName: m.productName, spec: m.spec, quantity: m.quantity,
      unitPrice: m.unitPrice, discount: m.discount || 0, subtotal
    })
    m.show = false
    await load()
  } catch (e) { alert(e?.response?.data?.message || '添加失败') }
}
async function removeItem(it) {
  if (!confirm(`删除明细「${it.productName}」？`)) return
  try { await api.delete(`/orders/${route.params.id}/items/${it.id}`); await load() } catch (e) { alert(e?.response?.data?.message || '删除失败') }
}
async function recalc() {
  try {
    order.value = store._unwrap(await api.post(`/orders/${route.params.id}/recalc`))
  } catch (e) { alert(e?.response?.data?.message || '重算失败') }
}
async function submitApproval() {
  try { await api.post(`/orders/${route.params.id}/submit-approval`); await load() } catch (e) { alert(e?.response?.data?.message || '提交失败') }
}
async function signoff() {
  if (!confirm('确认签收该订单？')) return
  try { await api.post(`/orders/${route.params.id}/signoff`); await load() } catch (e) { alert(e?.response?.data?.message || '签收失败') }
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
  } catch (e) { alert(e?.response?.data?.message || '保存失败') }
}
async function confirmDelivery() {
  if (!confirm('确认所有发货项已收货？')) return
  try { await api.post(`/orders/${route.params.id}/confirm-delivery`); await load() } catch (e) { alert(e?.response?.data?.message || '操作失败') }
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
