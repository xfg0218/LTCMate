<template>
  <div class="page-view">
    <PageHeader :title="$t('pl.myWork.title')" :subtitle="$t('pl.myWork.subtitle')" />

    <LoadingSpinner v-if="loading" :text="$t('common.loading')" />

    <div v-else class="mywork-grid">
      <!-- 我的整改行动项 -->
      <div class="card">
        <div class="card-header">
          <h3>{{ $t('pl.myWork.gateConditions') }}</h3>
          <span class="count-chip" v-if="conditions.length">{{ conditions.length }}</span>
        </div>
        <div class="card-body">
          <div v-if="conditions.length" class="table-wrap">
            <table class="table">
              <thead>
                <tr><th>{{ $t('pl.cockpit.conditionDesc') }}</th><th>{{ $t('pl.myWork.due') }}</th><th>{{ $t('common.status') }}</th><th></th></tr>
              </thead>
              <tbody>
                <tr v-for="gc in conditions" :key="gc.id">
                  <td>
                    {{ gc.description }}
                    <router-link v-if="gc.projectId" :to="`/projects/${gc.projectId}/cockpit`" class="link-sm">{{ $t('pl.kanban.openCockpit') }}</router-link>
                  </td>
                  <td>
                    {{ gc.dueDate || '-' }}
                    <span v-if="isOverdue(gc)" class="badge badge-danger">{{ $t('pl.myWork.overdue') }}</span>
                  </td>
                  <td><span class="badge" :class="condBadge(gc.status)">{{ $t(`pl.conditionStatus.${gc.status}`) }}</span></td>
                  <td>
                    <button v-if="gc.status !== 'done' && gc.status !== 'waived'" class="btn-ghost btn-sm" @click="markDone(gc)">{{ $t('pl.myWork.markDone') }}</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <EmptyState v-else :description="$t('pl.myWork.emptyConditions')" />
        </div>
      </div>

      <!-- 开票条件核对待办 -->
      <div class="card">
        <div class="card-header">
          <h3>{{ $t('pl.myWork.billingTodos') }}</h3>
          <span class="count-chip" v-if="billingTodos.length">{{ billingTodos.length }}</span>
        </div>
        <div class="card-body">
          <div v-if="billingTodos.length" class="todo-list">
            <div v-for="td in billingTodos" :key="td.id" class="todo-row" :class="{ done: td.done }">
              <input type="checkbox" :checked="td.done" @change="toggleTodo(td)" />
              <div class="todo-text">
                <div>{{ td.text }}</div>
                <div class="todo-due" v-if="td.due">{{ $t('pl.myWork.due') }}: {{ td.due }}</div>
              </div>
            </div>
          </div>
          <EmptyState v-else :description="$t('pl.myWork.emptyTodos')" />
        </div>
      </div>

      <!-- 待我审批 -->
      <div class="card">
        <div class="card-header">
          <h3>{{ $t('pl.myWork.approvals') }}</h3>
          <span class="count-chip" v-if="approvals.length">{{ approvals.length }}</span>
        </div>
        <div class="card-body">
          <div v-if="approvals.length" class="table-wrap">
            <table class="table">
              <thead><tr><th>{{ $t('common.name') }}</th><th>{{ $t('common.status') }}</th><th></th></tr></thead>
              <tbody>
                <tr v-for="ap in approvals" :key="ap.id">
                  <td>
                    <div>{{ ap.title }}</div>
                    <div class="todo-due">{{ ap.desc }}</div>
                  </td>
                  <td><span class="badge badge-warning">{{ ap.status }}</span></td>
                  <td><router-link :to="`/approvals`" class="link-sm">{{ $t('common.viewAll') }}</router-link></td>
                </tr>
              </tbody>
            </table>
          </div>
          <EmptyState v-else :description="$t('pl.myWork.emptyApprovals')" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '@/stores/app'
import PageHeader from '@/components/common/PageHeader.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const loading = ref(true)
const conditions = ref([])
const todos = ref([])
const approvals = ref([])

const billingTodos = computed(() => todos.value.filter(t => t.type === 'billing_check' && !t.done))

const condBadge = s => ({ open: 'badge-warning', in_progress: 'badge-info', done: 'badge-success', overdue: 'badge-danger', waived: 'badge-default' })[s] || 'badge-default'
const isOverdue = gc => gc.dueDate && new Date(gc.dueDate) < new Date() && gc.status !== 'done' && gc.status !== 'waived'

async function markDone(gc) {
  try {
    await api.put(`/gate-conditions/${gc.id}`, { status: 'done' })
    await loadData()
  } catch (e) { alert(e.response?.data?.message || 'error') }
}

async function toggleTodo(td) {
  try {
    await api.post(`/todos/${td.id}/toggle`, {})
    td.done = !td.done
  } catch (e) { alert(e.response?.data?.message || 'error') }
}

async function loadData() {
  try {
    const [gc, td, ap] = await Promise.all([
      api.get('/my-gate-conditions'),
      api.get('/todos'),
      api.get('/approvals', { params: { status: 'pending' } }),
    ])
    conditions.value = gc.data?.data || []
    todos.value = td.data?.data || []
    approvals.value = ap.data?.data || []
  } catch (e) {
    alert(e.response?.data?.message || 'load error')
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

<style scoped>
.mywork-grid { display: grid; grid-template-columns: 1fr; gap: 16px; }
.count-chip { background: var(--primary, #3b82f6); color: #fff; border-radius: 10px; padding: 1px 9px; font-size: 12px; font-weight: 600; }
.card-header { display: flex; align-items: center; gap: 8px; }
.todo-list { display: flex; flex-direction: column; gap: 10px; }
.todo-row { display: flex; gap: 10px; align-items: flex-start; }
.todo-row.done .todo-text { opacity: 0.5; text-decoration: line-through; }
.todo-text { font-size: 13px; }
.todo-due { font-size: 12px; color: var(--text-tertiary, #9ca3af); }
.link-sm { font-size: 12px; margin-left: 8px; color: var(--primary, #3b82f6); }
</style>
