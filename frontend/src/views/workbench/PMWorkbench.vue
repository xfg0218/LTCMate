<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.pm.title') }}</h1>
        <p class="page-subtitle">{{ $t('workbench.subtitle', { name: appStore.userName }) }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="generateReport">{{ $t('workbench.pm.generateReport') }}</button>
        <button class="btn btn-primary" @click="$router.push('/projects')">查看项目</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>加载中...</div>
    </div>

    <template v-else>
      <!-- Stats Row -->
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('workbench.pm.myProjects') }}</div>
          <div class="stat-value">{{ myProjects.length }}</div>
          <div class="stat-change up">{{ activeProjects.length }} 进行中</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.pm.projectHealth') }}</div>
          <div class="stat-value">{{ healthyProjects.length }}/{{ myProjects.length }}</div>
          <div class="stat-change" :class="healthRate >= 80 ? 'up' : 'down'">{{ healthRate }}% 健康</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.pm.overdueTasks') }}</div>
          <div class="stat-value">{{ overdueTasks.length }}</div>
          <div class="stat-change down">{{ $t('workbench.needAttention') }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('workbench.pm.weeklyMilestones') }}</div>
          <div class="stat-value">{{ weeklyMilestones.length }}</div>
          <div class="stat-change down">本周到期</div>
        </div>
      </div>

      <!-- Main Content -->
      <div class="workbench-main">
        <div>
          <!-- Project Health Overview -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              {{ $t('workbench.pm.projectHealth') }}
              <button class="btn-ghost btn-sm" @click="$router.push('/projects')">查看全部 →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <div class="health-grid">
                  <div v-for="p in myProjects" :key="p.id" class="health-card" :class="p.healthStatus" @click="$router.push(`/projects/${p.id}`)">
                    <div class="health-header">
                      <span class="health-name">{{ p.name }}</span>
                      <span class="health-badge" :class="p.healthStatus">{{ p.healthText }}</span>
                    </div>
                    <div class="health-progress">
                      <div class="progress-bar">
                        <div class="progress-fill" :class="p.healthStatus" :style="{ width: p.progress + '%' }"></div>
                      </div>
                      <span class="health-percent">{{ p.progress }}%</span>
                    </div>
                    <div class="health-meta">
                      <span>{{ p.customerName }}</span>
                      <span>{{ p.endDate }}</span>
                    </div>
                  </div>
                  <div v-if="!myProjects.length" style="grid-column:1/-1;padding:40px;text-align:center;color:var(--text-tertiary)">
                    暂无项目
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Overdue Tasks -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              {{ $t('workbench.pm.overdueTasks') }}
              <button class="btn-ghost btn-sm" @click="$router.push('/projects')">查看全部 →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead>
                    <tr>
                      <th>任务名称</th>
                      <th>所属项目</th>
                      <th>负责人</th>
                      <th>逾期天数</th>
                      <th>操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="task in overdueTasks" :key="task.id">
                      <td class="table-link" @click="$router.push(`/projects/${task.projectId}`)">{{ task.name }}</td>
                      <td>{{ task.projectName }}</td>
                      <td>{{ task.assigneeName }}</td>
                      <td><span class="badge badge-danger">{{ task.overdueDays }}天</span></td>
                      <td>
                        <button class="btn btn-sm btn-outline" @click="$router.push(`/projects/${task.projectId}`)">催办</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
                <div v-if="!overdueTasks.length" style="padding:40px;text-align:center;color:var(--text-tertiary)">
                  暂无逾期任务 🎉
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Right Sidebar -->
        <div>
          <!-- Weekly Milestones -->
          <div class="card">
            <div class="card-header">
              <h3>{{ $t('workbench.pm.weeklyMilestones') }}</h3>
              <span class="badge badge-primary badge-dot">{{ weeklyMilestones.length }}</span>
            </div>
            <div class="card-body">
              <div class="milestone-list">
                <div v-for="m in weeklyMilestones" :key="m.id" class="milestone-item" @click="$router.push(`/projects/${m.projectId}`)">
                  <div class="milestone-date">{{ m.date }}</div>
                  <div class="milestone-body">
                    <div class="milestone-title">{{ m.name }}</div>
                    <div class="milestone-project">{{ m.projectName }}</div>
                  </div>
                  <div class="milestone-status" :class="m.status">{{ m.statusText }}</div>
                </div>
                <div v-if="!weeklyMilestones.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">
                  本周暂无里程碑
                </div>
              </div>
            </div>
          </div>

          <!-- Quick Actions -->
          <div class="card" style="margin-top: var(--sp-4)">
            <div class="card-header">
              <h3>快捷操作</h3>
            </div>
            <div class="card-body">
              <div class="quick-actions">
                <button class="quick-action-btn" @click="$router.push('/projects')">
                  <span>📊</span>
                  <span>项目看板</span>
                </button>
                <button class="quick-action-btn" @click="$router.push('/reports')">
                  <span>📝</span>
                  <span>周报管理</span>
                </button>
                <button class="quick-action-btn" @click="$router.push('/resources')">
                  <span>👥</span>
                  <span>资源管理</span>
                </button>
                <button class="quick-action-btn" @click="$router.push('/risks')">
                  <span>⚠️</span>
                  <span>风险管理</span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useAppStore } from '@/stores/app'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const appStore = useAppStore()
const dataStore = useDataStore()
const toast = useToast()
const loading = ref(true)

const myProjects = computed(() => {
  return dataStore.projects.map(p => ({
    ...p,
    healthStatus: p.healthScore >= 80 ? 'healthy' : p.healthScore >= 60 ? 'warning' : 'danger',
    healthText: p.healthScore >= 80 ? '健康' : p.healthScore >= 60 ? '预警' : '风险',
    progress: p.progress || 0
  }))
})
const activeProjects = computed(() => myProjects.value.filter(p => p.status === 'in_progress'))
const healthyProjects = computed(() => myProjects.value.filter(p => p.healthStatus === 'healthy'))
const healthRate = computed(() => myProjects.value.length ? Math.round(healthyProjects.value.length / myProjects.value.length * 100) : 0)

const overdueTasks = computed(() => {
  return dataStore.todos
    .filter(t => t.overdue && !t.done)
    .slice(0, 5)
    .map(t => ({
      ...t,
      projectName: t.projectName || '未知项目',
      assigneeName: t.assigneeName || '未分配',
      overdueDays: Math.ceil((new Date() - new Date(t.due)) / (1000 * 60 * 60 * 24))
    }))
})

const weeklyMilestones = computed(() => {
  const now = new Date()
  const weekEnd = new Date(now.getTime() + 7 * 24 * 60 * 60 * 1000)
  return dataStore.projects
    .flatMap(p => (p.milestones || []).map(m => ({ ...m, projectId: p.id, projectName: p.name })))
    .filter(m => new Date(m.date) <= weekEnd && new Date(m.date) >= now)
    .slice(0, 5)
    .map(m => ({
      ...m,
      status: new Date(m.date) < now ? 'overdue' : 'pending',
      statusText: new Date(m.date) < now ? '已逾期' : '待完成'
    }))
})

onMounted(async () => {
  try {
    await dataStore.fetchAll()
  } catch (e) {
    toast.error('加载数据失败')
  } finally {
    loading.value = false
  }
})

function generateReport() {
  toast.success('周报生成中，请稍候...')
  // In real implementation, this would call an API to generate the report
}
</script>

<style scoped>
.health-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: var(--sp-3);
}
.health-card {
  background: var(--bg-secondary);
  border-radius: var(--radius-md);
  padding: var(--sp-3);
  cursor: pointer;
  transition: all 0.2s;
  border-left: 3px solid var(--border-color);
}
.health-card.healthy { border-left-color: var(--success-color); }
.health-card.warning { border-left-color: var(--warning-color); }
.health-card.danger { border-left-color: var(--danger-color); }
.health-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-md);
}
.health-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: var(--sp-2);
}
.health-name {
  font-weight: 600;
  font-size: var(--text-sm);
}
.health-badge {
  padding: 2px 8px;
  border-radius: var(--radius-sm);
  font-size: var(--text-xs);
}
.health-badge.healthy { background: var(--success-bg); color: var(--success-color); }
.health-badge.warning { background: var(--warning-bg); color: var(--warning-color); }
.health-badge.danger { background: var(--danger-bg); color: var(--danger-color); }
.health-progress {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  margin-bottom: var(--sp-2);
}
.health-progress .progress-bar {
  flex: 1;
}
.health-percent {
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--text-secondary);
}
.health-meta {
  display: flex;
  justify-content: space-between;
  font-size: var(--text-xs);
  color: var(--text-tertiary);
}
.milestone-list {
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}
.milestone-item {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
  padding: var(--sp-2);
  background: var(--bg-secondary);
  border-radius: var(--radius-sm);
  cursor: pointer;
}
.milestone-date {
  font-size: var(--text-xs);
  color: var(--text-tertiary);
  min-width: 60px;
}
.milestone-body {
  flex: 1;
}
.milestone-title {
  font-weight: 500;
  font-size: var(--text-sm);
}
.milestone-project {
  font-size: var(--text-xs);
  color: var(--text-tertiary);
}
.milestone-status {
  padding: 2px 8px;
  border-radius: var(--radius-sm);
  font-size: var(--text-xs);
}
.milestone-status.pending { background: var(--info-bg); color: var(--info-color); }
.milestone-status.overdue { background: var(--danger-bg); color: var(--danger-color); }
.quick-actions {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: var(--sp-2);
}
.quick-action-btn {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--sp-1);
  padding: var(--sp-3);
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: all 0.2s;
}
.quick-action-btn:hover {
  background: var(--primary-color);
  color: white;
}
.quick-action-btn span:first-child {
  font-size: 20px;
}
.quick-action-btn span:last-child {
  font-size: var(--text-xs);
}
</style>
