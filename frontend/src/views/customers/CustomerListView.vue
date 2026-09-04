<template>
  <div class="page-view">
    <!-- 一级 Tab 切换 -->
    <div class="ctabs">
      <button class="ctab-item" :class="{ active: viewTab === 'list' }" @click="viewTab = 'list'">客户列表</button>
      <button class="ctab-item" :class="{ active: viewTab === 'segments' }" @click="switchToSegments()">客户分群</button>
      <button class="ctab-item" :class="{ active: viewTab === 'churn' }" @click="switchToChurn()">流失预警</button>
      <button class="ctab-item" :class="{ active: viewTab === 'ranking' }" @click="switchToRanking()">价值排名</button>
    </div>

    <template v-if="viewTab === 'list'">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('customer.title') }}</h1>
        <p class="page-subtitle">{{ $t('customer.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="handleExportCustomers" v-perm="'customer:view'" title="导出客户CSV">⬇ 导出</button>
        <button class="btn btn-outline" @click="showImportModal = true" v-perm="'customer:edit'" title="导入客户CSV">⬆ 导入</button>
        <button class="btn btn-outline" @click="showDedup = !showDedup" :title="$t('customer.checkDuplicate')">⊞ 查重</button>
        <button class="btn btn-primary" v-perm="'customer:edit'" @click="openCreate">+ {{ $t('customer.create') }}</button>
      </div>
    </div>

    <!-- Dedup Panel -->
    <div v-if="showDedup" class="dedup-panel card" style="margin-bottom:var(--sp-4)">
      <div class="card-body" style="display:flex;align-items:center;gap:var(--sp-3)">
        <span style="font-weight:600;white-space:nowrap">{{ $t('customer.checkDuplicate') }}：</span>
        <input class="form-input" v-model="dedupName" :placeholder="$t('customer.dedupPlaceholder')" style="flex:1" @keyup.enter="handleCheckDedup" />
        <button class="btn btn-outline btn-sm" @click="handleCheckDedup" :disabled="!dedupName.trim() || deduping">{{ deduping ? '...' : $t('common.search') }}</button>
      </div>
      <div v-if="dedupResults.length" style="padding:0 var(--sp-5) var(--sp-4)">
        <div v-for="d in dedupResults" :key="d.id" class="dedup-row">
          <div>
            <strong>{{ d.name }}</strong>
            <span style="color:var(--text-secondary);margin-left:8px">{{ d.industry }} · {{ d.region }}</span>
          </div>
          <div style="display:flex;align-items:center;gap:8px">
            <span class="badge" :class="d.level === 'S' ? 'badge-danger' : d.level === 'A' ? 'badge-warning' : 'badge-info'">{{ d.level }}</span>
            <button class="btn btn-outline btn-sm" @click="openMergeModal(d)" v-perm="'customer:edit'">合并</button>
          </div>
        </div>
      </div>
      <div v-if="dedupSearched && !dedupResults.length" style="padding:0 var(--sp-5) var(--sp-4);color:var(--success)">✓ 未发现重复客户</div>
    </div>

    <!-- Filters -->
    <div class="customer-filters">
      <div class="search-box">
        <span class="search-icon">⌕</span>
        <input class="form-input" v-model="search" :placeholder="$t('customer.searchPlaceholder')" />
      </div>
      <div class="filter-chip" :class="{ active: filter === 'all' }" @click="filter = 'all'">{{ $t('customer.all') }}</div>
      <div class="filter-chip" :class="{ active: filter === 'enterprise' }" @click="filter = 'enterprise'">{{ $t('customer.enterprise') }}</div>
      <div class="filter-chip" :class="{ active: filter === 'partner' }" @click="filter = 'partner'">{{ $t('customer.partner') }}</div>
      <div class="filter-chip" :class="{ active: filter === 'strategic' }" @click="filter = 'strategic'">{{ $t('customer.tier_strategic') }}</div>
      <div class="filter-chip" :class="{ active: filter === 'key' }" @click="filter = 'key'">{{ $t('customer.tier_key') }}</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
    <!-- Table -->
    <div class="table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th>{{ $t('customer.name') }}</th>
            <th>{{ $t('customer.type') }}</th>
            <th>{{ $t('customer.tier') }}</th>
            <th>{{ $t('customer.industry') }}</th>
            <th>{{ $t('customer.region') }}</th>
            <th>{{ $t('customer.owner') }}</th>
            <th>{{ $t('customer.completeness') }}</th>
            <th>{{ $t('customer.tags') }}</th>
            <th>{{ $t('customer.source') }}</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in filteredCustomers" :key="c.id">
            <td>
              <router-link :to="`/customers/${c.id}`" class="table-link">{{ c.name }}</router-link>
            </td>
            <td><span class="tag" :class="typeTagClass(c.type)">{{ typeLabel(c.type) }}</span></td>
            <td><span class="tag" :class="tierTagClass(c.tier)">{{ tierLabel(c.tier) || c.level || '-' }}</span></td>
            <td>{{ c.industry || '-' }}</td>
            <td>{{ c.region || '-' }}</td>
            <td>{{ c.owner || '-' }}</td>
            <td>
              <div class="completeness-cell">
                <div class="progress-bar-mini">
                  <div class="progress-fill-mini" :style="{ width: (c.completeness || 0) + '%' }" :class="completenessColor(c.completeness)"></div>
                </div>
                <span style="font-size:11px;color:var(--text-secondary);margin-left:6px">{{ c.completeness || 0 }}%</span>
              </div>
            </td>
            <td>
              <div class="tags-cell" v-if="c.tags?.length">
                <span v-for="t in c.tags.slice(0, 3)" :key="t" class="mini-tag">{{ t }}</span>
                <span v-if="c.tags.length > 3" class="mini-tag more">+{{ c.tags.length - 3 }}</span>
              </div>
              <span v-else style="color:var(--text-tertiary);font-size:12px">-</span>
            </td>
            <td><span v-if="c.source" class="source-text">{{ c.source }}</span><span v-else style="color:var(--text-tertiary)">-</span></td>
            <td>
              <button class="btn-ghost btn-sm" @click="openEdit(c)">✎</button>
              <button class="btn-ghost btn-sm" @click="handleDelete(c)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="pagination">
      <span>{{ $t('common.showing', { count: filteredCustomers.length }) }}</span>
    </div>
    </template>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal" style="width:600px">
          <div class="modal-header">
            <h3>{{ editingId ? $t('common.edit') : $t('customer.create') }}</h3>
            <button class="btn-ghost btn-icon" @click="showModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">{{ $t('customer.name') }} *</label>
              <input class="form-input" v-model="form.name" placeholder="客户名称" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.type') }}</label>
                <select class="form-input" v-model="form.type">
                  <option value="enterprise">企业</option>
                  <option value="partner">合作伙伴</option>
                  <option value="normal">普通</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.tier') }}</label>
                <select class="form-input" v-model="form.tier">
                  <option value="">{{ $t('customer.tier_none') }}</option>
                  <option value="strategic">战略客户</option>
                  <option value="key">重点客户</option>
                  <option value="normal">普通客户</option>
                  <option value="small">小微客户</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.level') }}</label>
                <select class="form-input" v-model="form.level">
                  <option value="S">S</option>
                  <option value="A">A</option>
                  <option value="B">B</option>
                  <option value="C">C</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.lifecycleStage') }}</label>
                <select class="form-input" v-model="form.lifecycleStage">
                  <option value="">{{ $t('customer.lifecycle_none') }}</option>
                  <option value="new">新客户</option>
                  <option value="growth">成长期</option>
                  <option value="mature">成熟期</option>
                  <option value="decline">衰退期</option>
                  <option value="lost">流失</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.industry') }}</label>
                <input class="form-input" v-model="form.industry" placeholder="行业" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.industrySub') }}</label>
                <input class="form-input" v-model="form.industrySub" placeholder="二级行业" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.region') }}</label>
                <input class="form-input" v-model="form.region" placeholder="区域" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.source') }}</label>
                <input class="form-input" v-model="form.source" placeholder="来源渠道" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.website') }}</label>
                <input class="form-input" v-model="form.website" placeholder="网站" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.phone') }}</label>
                <input class="form-input" v-model="form.phone" placeholder="电话" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.tags') }}</label>
              <input class="form-input" v-model="tagsInput" :placeholder="$t('customer.tagsPlaceholder')" />
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSubmit" :disabled="!form.name || submitting">
              {{ submitting ? '...' : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
    </template>

    <!-- 客户分群 Tab -->
    <template v-if="viewTab === 'segments'">
      <div class="seg-toolbar">
        <button class="btn btn-primary btn-sm" @click="openSegmentModal()">+ 新建分群</button>
      </div>
      <div v-if="segLoading" class="ctab-empty">加载中...</div>
      <div v-else-if="!segments.length" class="ctab-empty">暂无客户分群</div>
      <div v-else class="seg-grid">
        <div v-for="s in segments" :key="s.id" class="seg-card">
          <div class="seg-card-head">
            <span class="seg-name">{{ s.name }}</span>
            <span class="seg-count">{{ s.memberCount || 0 }} 位成员</span>
          </div>
          <div v-if="s.description" class="seg-desc">{{ s.description }}</div>
          <div v-if="s.rules?.length" class="seg-rules">规则：{{ segRulesSummary(s.rules) }}</div>
          <div v-if="s.strategy" class="seg-strategy"><strong>策略：</strong>{{ s.strategy }}</div>
          <div class="seg-card-actions">
            <button class="btn-ghost btn-sm" @click="openSegmentMembers(s)">查看成员</button>
            <button class="btn-ghost btn-sm" @click="openSegmentModal(s)">✎</button>
            <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="handleDeleteSegment(s)">✕</button>
          </div>
        </div>
      </div>
    </template>

    <!-- 流失预警 Tab -->
    <template v-if="viewTab === 'churn'">
      <div v-if="churnLoading" class="ctab-empty">加载中...</div>
      <template v-else>
        <div class="table-wrap" v-if="churnAlerts.length">
          <table class="table">
            <thead>
              <tr><th>客户</th><th>负责人</th><th>风险</th><th>流失信号</th><th></th></tr>
            </thead>
            <tbody>
              <tr v-for="c in churnAlerts" :key="c.id">
                <td><router-link :to="`/customers/${c.id}`" class="table-link">{{ c.name }}</router-link></td>
                <td>{{ c.owner || '-' }}</td>
                <td><span :class="['churn-badge', 'churn-' + c.churnRisk]">{{ c.churnRisk === 'red' ? '高风险' : '关注' }}</span></td>
                <td>
                  <div class="churn-signals">
                    <span v-for="sig in (c.churnSignals || [])" :key="sig" class="churn-signal-chip">{{ churnSignalLabel(sig) }}</span>
                    <span v-if="!(c.churnSignals || []).length" style="color:var(--text-tertiary);font-size:12px">-</span>
                  </div>
                </td>
                <td style="text-align:right">
                  <button class="btn btn-outline btn-sm" @click="openRetainModal(c)">挽留任务</button>
                  <button class="btn btn-outline btn-sm" @click="openRetentionPlanModal(c)">挽留计划</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="ctab-empty">暂无流失预警客户</div>

        <!-- 挽留计划管理（增量5 CS-01 #458） -->
        <div style="display:flex;justify-content:space-between;align-items:center;margin:20px 0 8px">
          <h3 style="font-size:15px;font-weight:600">挽留计划</h3>
          <button class="btn btn-outline btn-sm" @click="openRetentionPlanModal()">+ 新建挽留计划</button>
        </div>
        <div class="table-wrap" v-if="retentionPlans.length">
          <table class="table">
            <thead><tr><th>计划</th><th>客户</th><th>触发信号</th><th>状态</th><th>效果评估</th><th></th></tr></thead>
            <tbody>
              <tr v-for="p in retentionPlans" :key="p.id">
                <td>{{ p.planName }}</td>
                <td>{{ customerNameOf(p.customerId) }}</td>
                <td style="font-size:12px">{{ p.churnSignal ? churnSignalLabel(p.churnSignal) : '-' }}</td>
                <td><span class="badge" :class="retentionBadge(p.status)">{{ retentionStatusLabel(p.status) }}</span></td>
                <td style="max-width:180px;font-size:12px">{{ p.effect || '-' }}</td>
                <td style="text-align:right;white-space:nowrap">
                  <button v-if="p.status === 'open'" class="btn-ghost btn-sm" @click="advanceRetention(p, 'in_progress')">启动</button>
                  <button v-if="p.status === 'in_progress'" class="btn-ghost btn-sm" @click="advanceRetention(p, 'won_back')">挽留成功</button>
                  <button class="btn-ghost btn-sm" @click="deleteRetention(p.id)">✕</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="ctab-empty">暂无挽留计划</div>
      </template>
    </template>

    <!-- 价值排名 Tab -->
    <template v-if="viewTab === 'ranking'">
      <div v-if="rankingLoading" class="ctab-empty">加载中...</div>
      <template v-else>
        <div class="table-wrap" v-if="rankingList.length">
          <table class="table">
            <thead>
              <tr><th>排名</th><th>客户</th><th>负责人</th><th>CLV</th><th>价值分层</th></tr>
            </thead>
            <tbody>
              <tr v-for="(c, idx) in rankingList" :key="c.id">
                <td><span class="rank-num" :class="{ top: idx < 3 }">{{ idx + 1 }}</span></td>
                <td><router-link :to="`/customers/${c.id}`" class="table-link">{{ c.name }}</router-link></td>
                <td>{{ c.owner || '-' }}</td>
                <td>{{ fmtMoney(c.clvValue) }}</td>
                <td><span :class="['clv-level', 'clv-level-' + (c.clvLevel || 'low')]">{{ clvLevelLabel(c.clvLevel) }}</span></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="ctab-empty">暂无数据</div>
      </template>
    </template>

    <!-- 分群新建/编辑 Modal -->
    <Teleport to="body">
      <div v-if="showSegModal" class="modal-overlay" @click.self="showSegModal = false">
        <div class="modal" style="width:560px">
          <div class="modal-header">
            <h3>{{ editingSegId ? '编辑分群' : '新建分群' }}</h3>
            <button class="btn-ghost btn-icon" @click="showSegModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label form-required">名称</label>
              <input class="form-input" v-model="segForm.name" placeholder="分群名称" />
            </div>
            <div class="form-group">
              <label class="form-label">描述</label>
              <input class="form-input" v-model="segForm.description" placeholder="分群描述" />
            </div>
            <div class="form-group">
              <label class="form-label">规则</label>
              <div v-for="(r, i) in segForm.rules" :key="i" class="seg-rule-row">
                <select class="form-input" v-model="r.field">
                  <option value="industry">行业</option>
                  <option value="tier">客户层级</option>
                  <option value="level">客户等级</option>
                  <option value="lifecycle_stage">生命周期</option>
                  <option value="health_score">健康度</option>
                  <option value="completeness">完善度</option>
                  <option value="tags">标签</option>
                </select>
                <select class="form-input" v-model="r.op">
                  <option value="eq">等于</option>
                  <option value="contains">包含</option>
                  <option value="gte">≥</option>
                  <option value="lte">≤</option>
                </select>
                <input class="form-input" v-model="r.value" placeholder="值" />
                <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="segForm.rules.splice(i, 1)">✕</button>
              </div>
              <button class="btn btn-outline btn-sm" @click="segForm.rules.push({ field: 'industry', op: 'eq', value: '' })">+ 添加规则</button>
            </div>
            <div class="form-group">
              <label class="form-label">策略</label>
              <textarea class="form-input" v-model="segForm.strategy" rows="3" placeholder="针对该分群的经营策略..."></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showSegModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSaveSegment" :disabled="!segForm.name || segSubmitting">
              {{ segSubmitting ? '...' : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 分群成员 Modal -->
    <Teleport to="body">
      <div v-if="showSegMembersModal" class="modal-overlay" @click.self="showSegMembersModal = false">
        <div class="modal" style="width:640px">
          <div class="modal-header">
            <h3>分群成员{{ segMembersData?.segment?.name ? '：' + segMembersData.segment.name : '' }}</h3>
            <button class="btn-ghost btn-icon" @click="showSegMembersModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div v-if="segMembersLoading" style="padding:24px;text-align:center;color:var(--text-tertiary)">加载中...</div>
            <template v-else>
              <div class="table-wrap" v-if="(segMembersData?.members || []).length">
                <table class="table">
                  <thead>
                    <tr><th>名称</th><th>负责人</th><th>层级</th><th>行业</th></tr>
                  </thead>
                  <tbody>
                    <tr v-for="m in segMembersData.members" :key="m.id">
                      <td>{{ m.name }}</td>
                      <td>{{ m.owner || '-' }}</td>
                      <td>{{ tierLabel(m.tier) || m.level || '-' }}</td>
                      <td>{{ m.industry || '-' }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
              <div v-else style="padding:24px;text-align:center;color:var(--text-tertiary)">暂无成员</div>
            </template>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showSegMembersModal = false">关闭</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 挽留任务 Modal -->
    <Teleport to="body">
      <div v-if="showRetainModal" class="modal-overlay" @click.self="showRetainModal = false">
        <div class="modal" style="width:480px">
          <div class="modal-header">
            <h3>创建挽留任务</h3>
            <button class="btn-ghost btn-icon" @click="showRetainModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label form-required">标题</label>
              <input class="form-input" v-model="retainForm.title" placeholder="任务标题" />
            </div>
            <div class="form-group">
              <label class="form-label">任务描述</label>
              <textarea class="form-input" v-model="retainForm.description" rows="3" placeholder="挽留行动计划..."></textarea>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">负责人</label>
                <select class="form-input" v-model="retainForm.assigneeId">
                  <option value="">选择负责人</option>
                  <option v-for="u in userOptions" :key="u.id" :value="u.id">{{ u.name || u.username }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">截止日期</label>
                <input class="form-input" type="date" v-model="retainForm.dueDate" />
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showRetainModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleCreateRetainTask" :disabled="!retainForm.title || retainSubmitting">
              {{ retainSubmitting ? '...' : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 挽留计划弹窗（增量5 CS-01 #458） -->
    <Teleport to="body">
      <div v-if="showRetentionModal" class="modal-overlay" @click.self="showRetentionModal = false">
        <div class="modal" style="width:520px">
          <div class="modal-header">
            <h3>新建挽留计划</h3>
            <button class="btn-ghost btn-icon" @click="showRetentionModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label form-required">计划名称</label>
              <input class="form-input" v-model="retentionForm.planName" placeholder="如：XX 客户专项挽留计划" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label form-required">客户</label>
                <select class="form-input" v-model="retentionForm.customerId">
                  <option value="" disabled>选择客户</option>
                  <option v-for="c in customerOptions" :key="c.id" :value="c.id">{{ c.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">触发信号</label>
                <select class="form-input" v-model="retentionForm.churnSignal">
                  <option value="">无</option>
                  <option v-for="(label, key) in churnSignalLabels" :key="key" :value="key">{{ label }}</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">挽留措施（每行一条）</label>
              <textarea class="form-input" v-model="retentionForm.measuresText" rows="3" placeholder="上门回访&#10;专属优惠方案"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showRetentionModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleCreateRetentionPlan" :disabled="!retentionForm.planName || !retentionForm.customerId">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 客户合并弹窗（#55） -->
    <Teleport to="body">
      <div v-if="showMergeModal" class="modal-overlay" @click.self="showMergeModal = false">
        <div class="modal" style="width:560px">
          <div class="modal-header">
            <h3>合并客户</h3>
            <button class="btn-ghost btn-icon" @click="showMergeModal = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="font-size:13px;color:var(--text-secondary);margin-bottom:16px">
              选择保留的主客户（被合并方的联系人、跟进记录、商机等将迁移至主客户）：
            </p>
            <div class="merge-compare">
              <div class="merge-option" :class="{ selected: mergeTargetId === mergeSource?.id }" @click="mergeTargetId = mergeSource?.id">
                <div class="merge-radio"><span v-if="mergeTargetId === mergeSource?.id">●</span><span v-else>○</span></div>
                <div>
                  <strong>{{ mergeSource?.name }}</strong>
                  <div style="font-size:12px;color:var(--text-secondary)">{{ mergeSource?.industry }} · {{ mergeSource?.region }} · {{ mergeSource?.level }}</div>
                  <div style="font-size:11px;color:var(--text-tertiary);margin-top:2px">ID: {{ mergeSource?.id?.slice(0, 16) }}...</div>
                </div>
                <span class="merge-badge" v-if="mergeTargetId === mergeSource?.id">主客户</span>
              </div>
              <div style="text-align:center;color:var(--text-tertiary);font-size:20px;padding:4px 0">⇄</div>
              <div class="merge-option" :class="{ selected: mergeTargetId === mergeDup?.id }" @click="mergeTargetId = mergeDup?.id">
                <div class="merge-radio"><span v-if="mergeTargetId === mergeDup?.id">●</span><span v-else>○</span></div>
                <div>
                  <strong>{{ mergeDup?.name }}</strong>
                  <div style="font-size:12px;color:var(--text-secondary)">{{ mergeDup?.industry }} · {{ mergeDup?.region }} · {{ mergeDup?.level }}</div>
                  <div style="font-size:11px;color:var(--text-tertiary);margin-top:2px">ID: {{ mergeDup?.id?.slice(0, 16) }}...</div>
                </div>
                <span class="merge-badge" v-if="mergeTargetId === mergeDup?.id">主客户</span>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showMergeModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleMerge" :disabled="!mergeTargetId || mergeSubmitting">
              {{ mergeSubmitting ? '...' : '确认合并' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 客户导入弹窗（#56） -->
    <Teleport to="body">
      <div v-if="showImportModal" class="modal-overlay" @click.self="showImportModal = false">
        <div class="modal" style="width:520px">
          <div class="modal-header">
            <h3>导入客户（CSV）</h3>
            <button class="btn-ghost btn-icon" @click="showImportModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">选择 CSV 文件</label>
              <input type="file" accept=".csv" ref="importFileInput" @change="handleImportFileChange" class="form-input" style="padding:6px" />
            </div>
            <div v-if="importResult" style="margin-top:12px">
              <div style="padding:12px;border-radius:8px;background:var(--bg-muted,#f5f5f5)">
                <div style="font-weight:600;margin-bottom:6px">导入结果</div>
                <div>成功导入：<strong style="color:var(--success)">{{ importResult.imported }}</strong> 条</div>
                <div v-if="importResult.errors?.length" style="margin-top:8px">
                  <div style="color:var(--danger);font-weight:500">以下行存在问题：</div>
                  <div v-for="e in importResult.errors" :key="e.row" style="font-size:12px;color:var(--text-secondary)">
                    第 {{ e.row }} 行：{{ e.message }}
                  </div>
                </div>
              </div>
            </div>
            <div style="margin-top:12px;font-size:12px;color:var(--text-secondary);line-height:1.8">
              <strong>CSV 格式要求：</strong>首行为表头，必须包含「客户名称」列。<br>
              可选列：客户类型、层级、行业、区域、负责人、电话、官网、来源、标签
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showImportModal = false">关闭</button>
            <button class="btn btn-primary" @click="handleImportCustomers" :disabled="!importFile || importSubmitting">
              {{ importSubmitting ? '导入中...' : '开始导入' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, reactive } from 'vue'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'
import { api } from '@/stores/app'

const dataStore = useDataStore()
const toast = useToast()
const search = ref('')
const filter = ref('all')
const showModal = ref(false)
const editingId = ref(null)
const submitting = ref(false)
const loading = ref(true)
const tagsInput = ref('')
const form = reactive({
  name: '', type: 'enterprise', level: 'A', tier: '', lifecycleStage: '',
  industry: '', industrySub: '', region: '', source: '', website: '', phone: ''
})

// Dedup
const showDedup = ref(false)
const dedupName = ref('')
const deduping = ref(false)
const dedupSearched = ref(false)
const dedupResults = ref([])

onMounted(async () => {
  if (!dataStore.loaded) {
    try { await dataStore.fetchAll() } catch (e) { toast.error('加载失败') }
  }
  loading.value = false
})

const filteredCustomers = computed(() => {
  let list = dataStore.customers
  if (filter.value === 'strategic') list = list.filter(c => c.tier === 'strategic')
  else if (filter.value === 'key') list = list.filter(c => c.tier === 'key')
  else if (filter.value !== 'all') list = list.filter(c => c.type === filter.value)
  if (search.value.trim()) {
    const q = search.value.toLowerCase()
    list = list.filter(c =>
      c.name.toLowerCase().includes(q) ||
      (c.industry || '').toLowerCase().includes(q) ||
      (c.owner || '').toLowerCase().includes(q) ||
      (c.source || '').toLowerCase().includes(q)
    )
  }
  return list
})

function typeLabel(type) {
  if (type === 'enterprise') return '企业'
  if (type === 'partner') return '合作伙伴'
  return type || '-'
}

function typeTagClass(type) {
  if (type === 'enterprise') return 'tag-primary'
  if (type === 'partner') return 'tag-accent'
  return ''
}

function tierLabel(tier) {
  const map = { strategic: '战略', key: '重点', normal: '普通', small: '小微' }
  return tier ? map[tier] || tier : ''
}

function tierTagClass(tier) {
  if (tier === 'strategic') return 'tag-danger'
  if (tier === 'key') return 'tag-warning'
  if (tier === 'normal') return 'tag-info'
  if (tier === 'small') return ''
  return ''
}

function completenessColor(val) {
  if (!val) return ''
  if (val >= 80) return 'fill-green'
  if (val >= 50) return 'fill-yellow'
  return 'fill-red'
}

function resetForm() {
  form.name = ''; form.type = 'enterprise'; form.level = 'A'; form.tier = ''
  form.lifecycleStage = ''; form.industry = ''; form.industrySub = ''
  form.region = ''; form.source = ''; form.website = ''; form.phone = ''
  tagsInput.value = ''
}

function openCreate() {
  editingId.value = null
  resetForm()
  showModal.value = true
}

function openEdit(c) {
  editingId.value = c.id
  form.name = c.name; form.type = c.type; form.level = c.level
  form.tier = c.tier || ''; form.lifecycleStage = c.lifecycleStage || ''
  form.industry = c.industry || ''; form.industrySub = c.industrySub || ''
  form.region = c.region || ''; form.source = c.source || ''
  form.website = c.website || ''; form.phone = c.phone || ''
  tagsInput.value = (c.tags || []).join(', ')
  showModal.value = true
}

async function handleSubmit() {
  if (!form.name) return
  submitting.value = true
  try {
    const payload = { ...form }
    payload.tags = tagsInput.value ? tagsInput.value.split(',').map(t => t.trim()).filter(Boolean) : []
    if (editingId.value) {
      await dataStore.updateCustomer(editingId.value, payload)
      toast.success('更新成功')
    } else {
      await dataStore.createCustomer(payload)
      toast.success('创建成功')
    }
    showModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || '操作失败')
  } finally {
    submitting.value = false
  }
}

async function handleDelete(c) {
  if (!confirm(`确定删除客户「${c.name}」？`)) return
  try {
    await dataStore.deleteCustomer(c.id)
    toast.success('删除成功')
  } catch (e) {
    toast.error('删除失败')
  }
}

async function handleCheckDedup() {
  if (!dedupName.value.trim()) return
  deduping.value = true
  dedupSearched.value = false
  try {
    const res = await dataStore.checkCustomerDuplicate(dedupName.value.trim())
    dedupResults.value = res?.customers || []
    dedupSearched.value = true
  } catch (e) {
    toast.error('查重失败')
  } finally {
    deduping.value = false
  }
}

// ── 客户合并（#55）──
const showMergeModal = ref(false)
const mergeSource = ref(null)   // 查重结果中点击"合并"的那条
const mergeDup = ref(null)      // 查重结果中的另一条（用于对比）
const mergeTargetId = ref('')   // 用户选择保留的主客户 ID
const mergeSubmitting = ref(false)

function openMergeModal(d) {
  // d 是查重结果中点击合并的那条；取查重结果中另一条作为对比方
  mergeSource.value = d
  const other = dedupResults.value.find(x => x.id !== d.id)
  mergeDup.value = other || d
  // 默认保留当前点击的那条
  mergeTargetId.value = d.id
  showMergeModal.value = true
}

async function handleMerge() {
  if (!mergeTargetId.value) return
  mergeSubmitting.value = true
  try {
    // sourceId = 被合并方（非主客户），targetId = 主客户（保留方）
    const sourceId = mergeSource.value.id === mergeTargetId.value ? mergeDup.value.id : mergeSource.value.id
    const targetId = mergeTargetId.value
    await api.post('/customers/merge', { sourceId, targetId })
    toast.success('合并成功')
    showMergeModal.value = false
    // 刷新查重结果和列表
    await handleCheckDedup()
    await dataStore.fetchAll()
  } catch (e) {
    toast.error(e.response?.data?.message || '合并失败')
  } finally {
    mergeSubmitting.value = false
  }
}

// ── 客户导入导出（#56）──
const showImportModal = ref(false)
const importFile = ref(null)
const importFileInput = ref(null)
const importSubmitting = ref(false)
const importResult = ref(null)

function handleImportFileChange(e) {
  importFile.value = e.target.files?.[0] || null
  importResult.value = null
}

async function handleExportCustomers() {
  try {
    const params = {}
    if (search.value.trim()) params.search = search.value.trim()
    if (filter.value !== 'all') {
      if (['enterprise', 'partner', 'normal'].includes(filter.value)) params.type = filter.value
      else params.tier = filter.value
    }
    const res = await api.get('/customers/export', { params, responseType: 'blob' })
    const blob = new Blob([res.data], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `customers_${new Date().toISOString().slice(0, 10)}.csv`
    a.click()
    URL.revokeObjectURL(url)
    toast.success('导出成功')
  } catch (e) {
    toast.error('导出失败')
  }
}

async function handleImportCustomers() {
  if (!importFile.value) return
  importSubmitting.value = true
  importResult.value = null
  try {
    const formData = new FormData()
    formData.append('file', importFile.value)
    const res = await api.post('/customers/import', formData)
    importResult.value = res.data?.data || res.data || {}
    toast.success(`成功导入 ${importResult.value.imported || 0} 条`)
    // 刷新列表
    await dataStore.fetchAll()
  } catch (e) {
    toast.error(e.response?.data?.message || '导入失败')
  } finally {
    importSubmitting.value = false
  }
}

// ── 一级 Tab：客户列表 / 客户分群 / 流失预警 / 价值排名 ──
const viewTab = ref('list')
const userOptions = ref([])
async function ensureUsers() {
  if (userOptions.value.length) return
  try { userOptions.value = (await dataStore.fetchUsers()) || [] } catch { userOptions.value = [] }
}
function fmtMoney(v) {
  return '¥' + Math.round(Number(v) || 0).toLocaleString('zh-CN')
}
function clvLevelLabel(level) {
  const map = { high: '高价值', mid: '中价值', low: '低价值' }
  return map[level] || '低价值'
}

// ── 客户分群（#82）──
const segments = ref([])
const segLoading = ref(false)
const showSegModal = ref(false)
const segSubmitting = ref(false)
const editingSegId = ref(null)
const segForm = reactive({ name: '', description: '', rules: [], strategy: '' })
const showSegMembersModal = ref(false)
const segMembersLoading = ref(false)
const segMembersData = ref(null)

const segFieldLabels = {
  industry: '行业', tier: '客户层级', level: '客户等级',
  lifecycle_stage: '生命周期', health_score: '健康度', completeness: '完善度', tags: '标签'
}
const segOpLabels = { eq: '等于', contains: '包含', gte: '≥', lte: '≤' }
function segRulesSummary(rules) {
  return (rules || [])
    .map(r => `${segFieldLabels[r.field] || r.field} ${segOpLabels[r.op] || r.op} ${r.value}`)
    .join('、')
}

async function switchToSegments() {
  viewTab.value = 'segments'
  await loadSegments()
}
async function loadSegments() {
  segLoading.value = true
  try {
    segments.value = (await dataStore.fetchCustomerSegments()) || []
  } catch (e) {
    toast.error('加载客户分群失败')
    segments.value = []
  } finally {
    segLoading.value = false
  }
}
function openSegmentModal(seg) {
  if (seg) {
    editingSegId.value = seg.id
    segForm.name = seg.name || ''
    segForm.description = seg.description || ''
    segForm.rules = (seg.rules || []).map(r => ({ field: r.field, op: r.op, value: r.value }))
    segForm.strategy = seg.strategy || ''
  } else {
    editingSegId.value = null
    segForm.name = ''; segForm.description = ''; segForm.strategy = ''
    segForm.rules = []
  }
  showSegModal.value = true
}
async function handleSaveSegment() {
  if (!segForm.name.trim()) return
  segSubmitting.value = true
  try {
    const payload = {
      name: segForm.name.trim(),
      description: segForm.description,
      rules: segForm.rules.filter(r => r.value !== '' && r.value != null),
      strategy: segForm.strategy
    }
    if (editingSegId.value) {
      await dataStore.updateCustomerSegment(editingSegId.value, payload)
      toast.success('更新成功')
    } else {
      await dataStore.createCustomerSegment(payload)
      toast.success('创建成功')
    }
    showSegModal.value = false
    await loadSegments()
  } catch (e) {
    toast.error(e.response?.data?.message || '操作失败')
  } finally {
    segSubmitting.value = false
  }
}
async function handleDeleteSegment(seg) {
  if (!confirm(`确定删除分群「${seg.name}」？`)) return
  try {
    await dataStore.deleteCustomerSegment(seg.id)
    toast.success('删除成功')
    await loadSegments()
  } catch (e) {
    toast.error('删除失败')
  }
}
async function openSegmentMembers(seg) {
  showSegMembersModal.value = true
  segMembersLoading.value = true
  segMembersData.value = { segment: seg, members: [] }
  try {
    const res = await dataStore.fetchSegmentMembers(seg.id)
    segMembersData.value = res || { segment: seg, members: [] }
  } catch (e) {
    toast.error('加载分群成员失败')
    segMembersData.value = { segment: seg, members: [] }
  } finally {
    segMembersLoading.value = false
  }
}

// ── 流失预警（#84）──
const churnAlerts = ref([])
const churnLoading = ref(false)
const showRetainModal = ref(false)
const retainSubmitting = ref(false)
const retainTarget = ref(null)
const retainForm = reactive({ title: '', description: '', assigneeId: '', dueDate: '' })

const churnSignalLabels = {
  no_followup_90d: '超90天未跟进',
  low_health: '健康度低',
  lifecycle_decline: '生命周期衰退',
  lifecycle_lost: '已流失',
  low_nps: 'NPS≤6',
  open_tickets: '未结工单≥3'
}
function churnSignalLabel(sig) { return churnSignalLabels[sig] || sig }

async function switchToChurn() {
  viewTab.value = 'churn'
  await loadChurn()
  await loadRetentionPlans()
  ensureUsers()
}
async function loadChurn() {
  churnLoading.value = true
  try {
    churnAlerts.value = (await dataStore.fetchCustomerChurnAlerts()) || []
  } catch (e) {
    toast.error('加载流失预警失败')
    churnAlerts.value = []
  } finally {
    churnLoading.value = false
  }
}
function openRetainModal(c) {
  retainTarget.value = c
  retainForm.title = `客户挽留：${c.name}`
  retainForm.description = ''
  retainForm.assigneeId = c.ownerId || ''
  retainForm.dueDate = ''
  showRetainModal.value = true
  ensureUsers()
}
async function handleCreateRetainTask() {
  if (!retainForm.title.trim() || !retainTarget.value) return
  retainSubmitting.value = true
  try {
    const u = userOptions.value.find(x => x.id === retainForm.assigneeId)
    await dataStore.createActionTask({
      title: retainForm.title.trim(),
      description: retainForm.description,
      customerId: retainTarget.value.id,
      assigneeId: retainForm.assigneeId || undefined,
      assigneeName: u ? (u.name || u.username) : (retainTarget.value.owner || ''),
      dueDate: retainForm.dueDate,
      source: 'churn'
    })
    toast.success('挽留任务已创建')
    showRetainModal.value = false
    await loadChurn()
  } catch (e) {
    toast.error(e.response?.data?.message || '创建失败')
  } finally {
    retainSubmitting.value = false
  }
}

// ── 挽留计划（增量5 CS-01 #458）──
const retentionPlans = ref([])
const showRetentionModal = ref(false)
const retentionForm = reactive({ planName: '', customerId: '', churnSignal: '', measuresText: '' })
const customerOptions = computed(() => dataStore.customers || [])

function customerNameOf(id) {
  const c = (dataStore.customers || []).find(x => x.id === id)
  return c ? c.name : (id || '-').slice(0, 8)
}
function retentionStatusLabel(s) { return { open: '待启动', in_progress: '进行中', won_back: '挽留成功', cancelled: '已取消' }[s] || s }
function retentionBadge(s) { return { open: 'badge-warning', in_progress: 'badge-info', won_back: 'badge-success', cancelled: 'badge-default' }[s] || 'badge-default' }
async function loadRetentionPlans() {
  try {
    const res = await api.get('/retention-plans')
    retentionPlans.value = res.data?.data || []
  } catch (e) { retentionPlans.value = [] }
}
function openRetentionPlanModal(c) {
  retentionForm.planName = c ? `客户挽留：${c.name}` : ''
  retentionForm.customerId = c ? c.id : ''
  retentionForm.churnSignal = (c?.churnSignals || [])[0] || ''
  retentionForm.measuresText = ''
  showRetentionModal.value = true
}
async function handleCreateRetentionPlan() {
  const measures = retentionForm.measuresText.split('\n').map(s => s.trim()).filter(Boolean)
    .map(m => ({ measure: m, done: false }))
  try {
    await api.post('/retention-plans', {
      planName: retentionForm.planName,
      customerId: retentionForm.customerId,
      churnSignal: retentionForm.churnSignal,
      measures,
      status: 'open',
    })
    toast.success('挽留计划已创建')
    showRetentionModal.value = false
    await loadRetentionPlans()
  } catch (e) { toast.error(e.response?.data?.message || '创建失败') }
}
async function advanceRetention(p, status) {
  await api.put(`/retention-plans/${p.id}`, { status })
  await loadRetentionPlans()
}
async function deleteRetention(id) {
  if (!confirm('确认删除该挽留计划？')) return
  await api.delete(`/retention-plans/${id}`)
  await loadRetentionPlans()
}

// ── 价值排名（#80）──
const rankingList = ref([])
const rankingLoading = ref(false)
async function switchToRanking() {
  viewTab.value = 'ranking'
  rankingLoading.value = true
  try {
    rankingList.value = (await dataStore.fetchCustomerValueRanking(20)) || []
  } catch (e) {
    toast.error('加载价值排名失败')
    rankingList.value = []
  } finally {
    rankingLoading.value = false
  }
}
</script>

<style scoped>
.modal-overlay {
  position: fixed; inset: 0; z-index: 1000;
  background: rgba(0,0,0,.45); backdrop-filter: blur(4px);
  display: grid; place-items: center;
}
.modal-card {
  background: var(--bg-card, #fff); border-radius: 12px;
  max-width: 92vw; max-height: 90vh; overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0,0,0,.2);
}
.modal-header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 20px 24px 0;
}
.modal-header h3 { font-size: 16px; font-weight: 600; margin: 0; }
.modal-body { padding: 20px 24px; }
.modal-footer {
  display: flex; justify-content: flex-end; gap: 8px;
  padding: 0 24px 20px;
}
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }

/* Completeness bar */
.completeness-cell { display: flex; align-items: center; }
.progress-bar-mini {
  width: 60px; height: 6px; background: var(--bg-muted, #eee);
  border-radius: 3px; overflow: hidden;
}
.progress-fill-mini {
  height: 100%; border-radius: 3px; background: #6366f1;
  transition: width .3s ease;
}
.progress-fill-mini.fill-green { background: #22c55e; }
.progress-fill-mini.fill-yellow { background: #eab308; }
.progress-fill-mini.fill-red { background: #ef4444; }

/* Tags */
.tags-cell { display: flex; gap: 4px; flex-wrap: wrap; }
.mini-tag {
  font-size: 10px; padding: 2px 6px; border-radius: 4px;
  background: var(--bg-muted, #f0f0f0); color: var(--text-secondary);
  white-space: nowrap;
}
.mini-tag.more { background: var(--primary-light); color: var(--primary); }

.source-text { font-size: 12px; color: var(--text-secondary); }

/* Dedup */
.dedup-panel { border: 1px solid var(--border, #e5e7eb); }
.dedup-row {
  display: flex; justify-content: space-between; align-items: center;
  padding: 10px 0; border-bottom: 1px solid var(--border-light, #f0f0f0);
}
.dedup-row:last-child { border-bottom: none; }

/* ── 一级 Tab ── */
.ctabs {
  display: flex; gap: 4px; margin-bottom: var(--sp-4);
  border-bottom: 1px solid var(--border-light, #f0f0f0);
}
.ctab-item {
  padding: 8px 16px; font-size: 14px; font-weight: 500;
  color: var(--text-secondary); background: none; border: none;
  border-bottom: 2px solid transparent; cursor: pointer;
}
.ctab-item:hover { color: var(--primary); }
.ctab-item.active {
  color: var(--primary); border-bottom-color: var(--primary); font-weight: 600;
}
.ctab-empty {
  padding: 40px; text-align: center; color: var(--text-tertiary);
}
.form-required::after { content: ' *'; color: var(--danger); }
textarea.form-input { resize: vertical; min-height: 60px; }

/* ── 客户分群 ── */
.seg-toolbar {
  display: flex; justify-content: flex-end; margin-bottom: var(--sp-3);
}
.seg-grid {
  display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 12px;
}
.seg-card {
  border: 1px solid var(--border-light, #f0f0f0); border-radius: 10px;
  padding: 14px; background: var(--bg-card, #fff);
}
.seg-card-head {
  display: flex; justify-content: space-between; align-items: center;
  margin-bottom: 6px;
}
.seg-name { font-weight: 600; font-size: 14px; }
.seg-count {
  font-size: 11px; padding: 2px 8px; border-radius: 10px;
  background: var(--bg-muted, #f0f0f0); color: var(--text-secondary);
  white-space: nowrap;
}
.seg-desc {
  font-size: 12px; color: var(--text-secondary); margin-bottom: 6px;
}
.seg-rules {
  font-size: 12px; color: var(--text-secondary); margin-bottom: 6px;
  line-height: 1.6;
}
.seg-strategy {
  font-size: 12px; color: var(--text-primary); margin-bottom: 6px;
  line-height: 1.6;
}
.seg-card-actions {
  display: flex; gap: 4px; margin-top: 8px;
  border-top: 1px dashed var(--border-light, #f0f0f0); padding-top: 8px;
}
.seg-rule-row {
  display: flex; gap: 6px; align-items: center; margin-bottom: 6px;
}
.seg-rule-row .form-input { flex: 1; font-size: 13px; }

/* ── 流失预警 ── */
.churn-badge {
  font-size: 11px; padding: 2px 8px; border-radius: 4px; white-space: nowrap;
}
.churn-red { background: #fee2e2; color: #991b1b; }
.churn-yellow { background: #fef3c7; color: #92400e; }
.churn-signals { display: flex; gap: 4px; flex-wrap: wrap; }
.churn-signal-chip {
  font-size: 10px; padding: 2px 6px; border-radius: 4px;
  background: var(--bg-muted, #f0f0f0); color: var(--text-secondary);
  white-space: nowrap;
}

/* ── 价值排名 ── */
.rank-num {
  display: inline-flex; align-items: center; justify-content: center;
  width: 22px; height: 22px; border-radius: 50%; font-size: 12px;
  background: var(--bg-muted, #f0f0f0); color: var(--text-secondary);
}
.rank-num.top { background: #fef3c7; color: #92400e; font-weight: 700; }
.clv-level { font-size: 11px; padding: 2px 9px; border-radius: 10px; font-weight: 500; }
.clv-level-high { background: #d1fae5; color: #065f46; }
.clv-level-mid { background: #dbeafe; color: #1e40af; }
.clv-level-low { background: #e5e7eb; color: #374151; }

/* ── 客户合并弹窗 ── */
.merge-compare {
  display: flex; align-items: center; gap: 12px;
}
.merge-option {
  flex: 1; display: flex; align-items: flex-start; gap: 10px;
  padding: 14px; border: 1px solid var(--border, #e5e7eb); border-radius: 10px;
  cursor: pointer; transition: all .2s;
}
.merge-option:hover { border-color: var(--primary); background: var(--primary-light, #f0f0ff); }
.merge-option.selected { border-color: var(--primary); background: var(--primary-light, #eef2ff); }
.merge-radio { font-size: 16px; color: var(--primary); line-height: 1; margin-top: 2px; }
.merge-badge {
  font-size: 10px; padding: 2px 8px; border-radius: 10px;
  background: var(--primary); color: #fff; white-space: nowrap;
  margin-left: auto; align-self: center;
}
</style>
