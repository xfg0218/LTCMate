<template>
  <div class="page-view">
    <!-- 一体式指标区:KPI 带 + 培育流水线合并为同一视觉块 -->
    <AcquisitionOverview
      icon="❋"
      title="培育管理"
      desc="线索进入 → 自动评分 → 流程培育 → MQL 判定 → 交接销售 → 转化,规则与监控一站收口"
      :stats="nurtureStats"
    >
      <template #extra>
        <div class="nv-pipeline" aria-label="培育流水线">
          <template v-for="(step, i) in pipelineSteps" :key="step.label">
            <div class="nv-step" :class="{ 'nv-step-hot': step.value > 0 && step.hot }">
              <div class="nv-step-icon">{{ step.icon }}</div>
              <div class="nv-step-body">
                <div class="nv-step-value">{{ step.value ?? '—' }}</div>
                <div class="nv-step-label">{{ step.label }}</div>
              </div>
            </div>
            <div v-if="i < pipelineSteps.length - 1" class="nv-arrow" aria-hidden="true">›</div>
          </template>
        </div>
      </template>
    </AcquisitionOverview>

    <!-- 分组 Tab 导航:规则配置 | 运营监控 | 右侧随 Tab 切换的主操作 -->
    <nav class="nv-tabs">
      <div class="nv-tab-group">
        <span class="nv-tab-title">规则与配置</span>
        <div class="nv-segment">
          <button :class="{ active: tab === 'flows' }" @click="tab = 'flows'">培育流程</button>
          <button :class="{ active: tab === 'scoreRules' }" @click="tab = 'scoreRules'">评分规则</button>
          <button :class="{ active: tab === 'assignRules' }" @click="tab = 'assignRules'">分配规则</button>
          <button :class="{ active: tab === 'config' }" @click="tab = 'config'">全局配置</button>
        </div>
      </div>
      <div class="nv-tab-group">
        <span class="nv-tab-title">运营监控</span>
        <div class="nv-segment">
          <button :class="{ active: tab === 'funnel' }" @click="tab = 'funnel'; loadFunnel()">培育漏斗</button>
          <button :class="{ active: tab === 'execs' }" @click="tab = 'execs'; loadExecs()">执行日志</button>
          <button :class="{ active: tab === 'contents' }" @click="tab = 'contents'; loadContentStats()">内容库</button>
          <button :class="{ active: tab === 'coldPool' }" @click="tab = 'coldPool'; loadColdPool()">冷池</button>
        </div>
      </div>
      <div class="nv-tabs-actions">
        <button v-if="tab === 'flows'" class="btn btn-primary" v-perm="'lead:edit'" @click="openFlowEdit(null)">+ 新建培育流程</button>
        <button v-else-if="tab === 'scoreRules'" class="btn btn-primary" v-perm="'lead:edit'" @click="openScoreRuleEdit(null)">+ 新建规则</button>
        <button v-else-if="tab === 'assignRules'" class="btn btn-primary" v-perm="'lead:edit'" @click="openAssignRuleEdit(null)">+ 新建规则</button>
        <button v-else-if="tab === 'contents'" class="btn btn-primary" v-perm="'lead:edit'" @click="openContentEdit(null)">+ 新建内容</button>
      </div>
    </nav>

    <!-- ── 培育流程：卡片化旅程视图 ── -->
    <div v-if="tab === 'flows'">
      <div v-if="flows.length === 0" class="nv-empty">
        <div class="nv-empty-icon">❋</div>
        <p>暂无培育流程</p>
        <span>创建流程后，线索将按「触发 → 延时 → 动作」自动推进</span>
      </div>
      <div class="nv-flow-cards">
        <article v-for="f in flows" :key="f.id" class="nv-flow-card" :class="{ off: !f.isActive }">
          <header class="nv-flow-head">
            <div class="nv-flow-title">
              <strong>{{ f.name }}</strong>
              <span class="badge badge-info">{{ triggerLabel(f.triggerType) }}</span>
              <span class="badge" :class="f.isActive ? 'badge-success' : 'badge-default'">{{ f.isActive ? '启用' : '停用' }}</span>
            </div>
            <div class="nv-flow-actions">
              <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="openEnroll(f)">纳入线索</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openFlowEdit(f)">编辑</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="toggleFlow(f)">{{ f.isActive ? '停用' : '启用' }}</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteFlow(f)">✕</button>
            </div>
          </header>
          <p v-if="f.description" class="nv-flow-desc">{{ f.description }}</p>
          <div class="nv-flow-steps">
            <template v-for="(s, i) in (f.stepsParsed || [])" :key="i">
              <span class="nv-flow-step">
                <em class="nv-step-delay">+{{ s.delay_days }}天</em>
                <b>{{ actionLabel(s.action) }}</b>
              </span>
              <span v-if="i < (f.stepsParsed || []).length - 1" class="nv-step-arrow">→</span>
            </template>
            <span v-if="!(f.stepsParsed || []).length" class="nv-flow-step"><b>未配置步骤</b></span>
          </div>
        </article>
      </div>
    </div>

    <!-- ── 评分规则：按类型分组 + 分值权重条 ── -->
    <div v-if="tab === 'scoreRules'">
      <p class="nv-section-hint">属性分 + 行为分叠加，达到 MQL 阈值自动判定（全局配置可调）</p>
      <div v-if="scoreRules.length === 0" class="nv-empty">
        <div class="nv-empty-icon">⚖</div>
        <p>暂无评分规则</p>
        <span>规则决定线索热度，是分级与 MQL 判定的依据</span>
      </div>
      <div v-for="kind in ['attribute', 'behavior']" :key="kind" class="nv-rule-group">
        <h3 class="nv-rule-group-title">
          <span class="nv-rule-kind-dot" :class="kind"></span>
          {{ kind === 'attribute' ? '属性规则' : '行为规则' }}
          <em>{{ scoreRules.filter(r => r.kind === kind).length }} 条</em>
        </h3>
        <div class="nv-rule-cards">
          <article v-for="r in scoreRules.filter(x => x.kind === kind)" :key="r.id" class="nv-rule-card" :class="{ off: !r.isActive }">
            <header>
              <strong>{{ r.name }}</strong>
              <span class="nv-rule-score" :class="kind">+{{ r.score }}</span>
            </header>
            <div class="nv-rule-bar"><div :style="{ width: ruleWidth(r) }"></div></div>
            <p class="nv-rule-meta">
              <code>{{ r.field }}</code>
              <span v-if="kind === 'attribute'">{{ opLabel(r.op) }} {{ r.value || '' }}</span>
              <span v-else>行为事件触发</span>
            </p>
            <footer>
              <span class="badge" :class="r.isActive ? 'badge-success' : 'badge-default'">{{ r.isActive ? '启用' : '停用' }}</span>
              <span class="nv-rule-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openScoreRuleEdit(r)">编辑</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteScoreRule(r)">✕</button>
              </span>
            </footer>
          </article>
        </div>
      </div>
    </div>

    <!-- ── 分配规则 ── -->
    <div v-if="tab === 'assignRules'">
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>规则名称</th><th>方式</th><th>匹配条件</th><th>候选销售</th><th>优先级</th><th>状态</th><th></th></tr></thead>
          <tbody>
            <tr v-if="assignRules.length === 0"><td colspan="7" style="text-align:center;padding:32px;color:var(--text-tertiary)">暂无分配规则（未配置时新线索进公海池）</td></tr>
            <tr v-for="r in assignRules" :key="r.id">
              <td>{{ r.name }}</td>
              <td><span class="badge badge-info">{{ assignTypeLabel(r.type) }}</span></td>
              <td style="font-size:13px;">{{ matchDesc(r) }}</td>
              <td style="font-size:13px;">{{ userNames(r.userIds) }}</td>
              <td>{{ r.priority }}</td>
              <td><span class="badge" :class="r.isActive ? 'badge-success' : 'badge-default'">{{ r.isActive ? '启用' : '停用' }}</span></td>
              <td style="white-space:nowrap;">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openAssignRuleEdit(r)">编辑</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteAssignRule(r)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ── 全局配置 ── -->
    <div v-if="tab === 'config'" style="max-width:680px;">
      <div class="card" style="padding:20px;">
        <div class="form-row">
          <div class="form-group">
            <label class="form-label">每人每日公海领取上限（条）</label>
            <input class="form-input" type="number" v-model.number="cfg.claimDailyLimit" />
          </div>
          <div class="form-group">
            <label class="form-label">未跟进自动回收天数</label>
            <input class="form-input" type="number" v-model.number="cfg.reclaimDays" />
          </div>
        </div>
        <div class="form-row">
          <div class="form-group">
            <label class="form-label">评分衰减：无互动天数</label>
            <input class="form-input" type="number" v-model.number="cfg.decayDays" />
          </div>
          <div class="form-group">
            <label class="form-label">衰减比例（%）</label>
            <input class="form-input" type="number" v-model.number="cfg.decayPercent" />
          </div>
        </div>
        <div class="form-row">
          <div class="form-group">
            <label class="form-label">二级衰减：无互动天数</label>
            <input class="form-input" type="number" v-model.number="cfg.decayL2Days" />
          </div>
          <div class="form-group">
            <label class="form-label">二级衰减比例（%）</label>
            <input class="form-input" type="number" v-model.number="cfg.decayL2Percent" />
          </div>
        </div>
        <div class="form-row">
          <div class="form-group">
            <label class="form-label">三级衰减：无互动天数</label>
            <input class="form-input" type="number" v-model.number="cfg.decayL3Days" />
          </div>
          <div class="form-group">
            <label class="form-label">三级衰减比例（%）</label>
            <input class="form-input" type="number" v-model.number="cfg.decayL3Percent" />
          </div>
        </div>
        <div class="form-row">
          <div class="form-group">
            <label class="form-label">三级衰减后转入冷池</label>
            <select class="form-input" v-model="cfg.coldPoolEnabled">
              <option :value="true">启用</option>
              <option :value="false">停用</option>
            </select>
          </div>
          <div class="form-group"></div>
        </div>
        <div class="form-row">
          <div class="form-group">
            <label class="form-label">MQL 判定分数线</label>
            <input class="form-input" type="number" v-model.number="cfg.mqlScore" />
          </div>
          <div class="form-group">
            <label class="form-label">培育毕业分数线</label>
            <input class="form-input" type="number" v-model.number="cfg.graduateScore" />
          </div>
        </div>
        <div class="form-row">
          <div class="form-group">
            <label class="form-label">热线索分数线（hot）</label>
            <input class="form-input" type="number" v-model.number="cfg.hotScore" />
          </div>
          <div class="form-group">
            <label class="form-label">温线索分数线（warm）</label>
            <input class="form-input" type="number" v-model.number="cfg.warmScore" />
          </div>
        </div>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="saveCfg">保存配置</button>
      </div>
    </div>

    <!-- ── 培育漏斗 ── -->
    <div v-if="tab === 'funnel'">
      <div style="display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin-bottom:16px;">
        <div class="stat-card" v-for="s in funnelCards" :key="s.label">
          <div class="stat-num">{{ s.value }}</div>
          <div class="stat-label">{{ s.label }}</div>
        </div>
      </div>

      <!-- 漏斗阶段条：线索 → MQL → SQL → 转化 逐级收窄 -->
      <div class="nv-funnel-viz">
        <div v-for="stage in funnelStages" :key="stage.label" class="nv-funnel-row">
          <span class="nv-funnel-label">{{ stage.label }}</span>
          <div class="nv-funnel-track">
            <div class="nv-funnel-bar" :class="stage.cls" :style="{ width: funnelWidth(stage.value) }">
              <b>{{ stage.value ?? 0 }}</b>
            </div>
          </div>
          <span class="nv-funnel-rate">{{ stage.rate }}</span>
        </div>
      </div>

      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>渠道（二级来源）</th><th>投入成本</th><th>线索数</th><th>转化数</th><th>CAC（获客成本）</th></tr></thead>
          <tbody>
            <tr v-if="!(funnel.channelCosts || []).length"><td colspan="5" style="text-align:center;padding:20px;color:var(--text-tertiary)">暂无活动成本数据（在活动管理中录入实际成本）</td></tr>
            <tr v-for="row in funnel.channelCosts || []" :key="row.channel">
              <td>{{ row.channel }}</td>
              <td>¥{{ Number(row.cost).toLocaleString() }}</td>
              <td>{{ row.leadCount }}</td>
              <td>{{ row.convertedCount }}</td>
              <td>{{ row.cac > 0 ? '¥' + row.cac.toLocaleString() : '—' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ── 执行日志：状态时间线 ── -->
    <div v-if="tab === 'execs'">
      <div v-if="execs.length === 0" class="nv-empty">
        <div class="nv-empty-icon">▤</div>
        <p>暂无执行记录</p>
        <span>线索纳入培育流程后，每一步动作的执行都会记录在此</span>
      </div>
      <ol v-else class="nv-timeline">
        <li v-for="e in execs" :key="e.id" class="nv-tl-item">
          <span class="nv-tl-dot" :class="e.status"></span>
          <div class="nv-tl-card">
            <header>
              <router-link :to="`/leads/${e.leadId}`" class="table-link">{{ e.leadCompany || e.leadId }}</router-link>
              <span class="nv-tl-flow">{{ e.flowName }} · 步骤 {{ e.stepIndex + 1 }}</span>
              <span class="badge" :class="execBadge(e.status)">{{ execLabel(e.status) }}</span>
              <span class="nv-tl-time">{{ e.nextActionAt || '' }}</span>
              <button v-if="e.status === 'scheduled'" class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="runExec(e)">立即执行</button>
            </header>
            <div v-if="parseLog(e.log).length" class="nv-tl-log">
              <div v-for="(line, i) in parseLog(e.log).slice(-3)" :key="i">{{ line }}</div>
            </div>
          </div>
        </li>
      </ol>
    </div>

    <!-- ── 培育内容库（#34）── -->
    <div v-if="tab === 'contents'">
      <div style="display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin-bottom:16px;">
        <div class="stat-card"><div class="stat-num">{{ contentStats.contentCount ?? '—' }}</div><div class="stat-label">内容总数</div></div>
        <div class="stat-card"><div class="stat-num">{{ contentStats.totalSend ?? 0 }}</div><div class="stat-label">累计发送</div></div>
        <div class="stat-card"><div class="stat-num">{{ contentStats.totalOpen ?? 0 }}</div><div class="stat-label">累计打开</div></div>
        <div class="stat-card"><div class="stat-num">{{ contentStats.openRate ?? 0 }}%</div><div class="stat-label">打开率</div></div>
        <div class="stat-card"><div class="stat-num">{{ contentStats.totalLead ?? 0 }}</div><div class="stat-label">带来线索</div></div>
      </div>
      <div class="customer-filters" style="margin-bottom:12px;">
        <div class="filter-chip" :class="{ active: contentStage === '' }" @click="contentStage = ''; loadContents()">全部</div>
        <div class="filter-chip" :class="{ active: contentStage === 'awareness' }" @click="contentStage = 'awareness'; loadContents()">认知</div>
        <div class="filter-chip" :class="{ active: contentStage === 'consideration' }" @click="contentStage = 'consideration'; loadContents()">考虑</div>
        <div class="filter-chip" :class="{ active: contentStage === 'decision' }" @click="contentStage = 'decision'; loadContents()">决策</div>
        <div style="flex:1"></div>
        <button class="btn btn-outline btn-sm" v-perm="'lead:edit'" @click="simulateNurtureOpens">模拟打开 ×3</button>
      </div>
      <div v-if="contents.length === 0" class="nv-empty">
        <div class="nv-empty-icon">✎</div>
        <p>暂无培育内容</p>
        <span>按「认知 → 考虑 → 决策」三阶段准备内容，培育动作会自动触达</span>
      </div>
      <div v-else class="nv-content-grid">
        <article v-for="n in contents" :key="n.id" class="nv-content-card" :class="{ off: !n.isActive }">
          <header>
            <span class="nv-content-stage" :class="n.stage">{{ stageLabel(n.stage) }}</span>
            <span class="badge" :class="n.isActive ? 'badge-success' : 'badge-default'">{{ n.isActive ? '启用' : '停用' }}</span>
          </header>
          <strong class="nv-content-title">{{ n.title }}</strong>
          <p class="nv-content-excerpt">{{ (n.content || '').slice(0, 56) || '暂无文案摘要' }}</p>
          <div class="nv-content-stats">
            <span><b>{{ n.sendCount || 0 }}</b>发送</span>
            <span><b>{{ n.openCount || 0 }}</b>打开</span>
            <span><b>{{ n.leadCount || 0 }}</b>留资</span>
            <span class="nv-content-channel">{{ channelLabel(n.channel) }}</span>
          </div>
          <footer>
            <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openContentEdit(n)">编辑</button>
            <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteContent(n)">✕</button>
          </footer>
        </article>
      </div>
    </div>

    <!-- ── 冷池（#48）── -->
    <div v-if="tab === 'coldPool'">
      <p style="font-size:13px;color:var(--text-secondary);margin-bottom:12px;">连续 90 天无互动并完成三级衰减的线索自动转入冷池；激活后重置衰减档位并通知负责人。</p>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>公司</th><th>联系人</th><th>负责人</th><th>评分</th><th>进入冷池时间</th><th></th></tr></thead>
          <tbody>
            <tr v-if="coldLeads.length === 0"><td colspan="6" style="text-align:center;padding:32px;color:var(--text-tertiary)">冷池暂无线索</td></tr>
            <tr v-for="l in coldLeads" :key="l.id">
              <td><router-link :to="`/leads/${l.id}`" class="table-link">{{ l.companyName }}</router-link></td>
              <td>{{ l.contactName || '—' }}</td>
              <td>{{ l.owner || '公海' }}</td>
              <td>{{ l.score }}</td>
              <td style="font-size:13px;">{{ l.coldAt || '—' }}</td>
              <td>
                <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="reviveLead(l)">激活</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- 培育流程编辑弹窗:卡片触发选择 + 时间线步骤编辑器 -->
    <Teleport to="body">
      <div v-if="showFlowEdit" class="modal-overlay" @click.self="showFlowEdit = false">
        <div class="modal nf-modal">
          <div class="modal-header">
            <h3>{{ flowForm.id ? '编辑培育流程' : '新建培育流程' }}</h3>
            <button class="btn-ghost btn-icon" @click="showFlowEdit = false">✕</button>
          </div>

          <!-- 实时旅程预览:所见即所得 -->
          <div class="nf-preview">
            <span class="nf-preview-label">旅程预览</span>
            <div class="nf-preview-track">
              <span class="nf-preview-trigger">{{ triggerLabel(flowForm.triggerType) }}</span>
              <template v-for="(s, i) in steps" :key="i">
                <span class="nf-preview-arrow">→</span>
                <span class="nf-preview-step">+{{ s.delay_days }}天 {{ actionLabel(s.action) }}</span>
              </template>
              <span v-if="!steps.length" class="nf-preview-step dim">尚未添加步骤</span>
            </div>
          </div>

          <div class="modal-body">
            <!-- ① 基本信息 -->
            <section class="nf-section">
              <h4 class="nf-section-title">基本信息</h4>
              <div class="form-row">
                <div class="form-group">
                  <label class="form-label">流程名称 *</label>
                  <input class="form-input" v-model="flowForm.name" placeholder="如：温线索标准培育" />
                </div>
                <div class="form-group">
                  <label class="form-label">描述</label>
                  <input class="form-input" v-model="flowForm.description" placeholder="一句话说明流程意图（可选）" />
                </div>
              </div>
            </section>

            <!-- ② 触发条件:卡片式选择 -->
            <section class="nf-section">
              <h4 class="nf-section-title">触发条件 <em>线索何时进入本流程</em></h4>
              <div class="nf-trigger-grid">
                <button v-for="tr in triggerOptions" :key="tr.value" type="button" class="nf-trigger-card"
                  :class="{ active: flowForm.triggerType === tr.value }" @click="flowForm.triggerType = tr.value">
                  <span class="nf-trigger-icon">{{ tr.icon }}</span>
                  <span class="nf-trigger-name">{{ tr.name }}</span>
                  <span class="nf-trigger-desc">{{ tr.desc }}</span>
                </button>
              </div>
              <!-- 触发参数:跟随所选卡片 -->
              <div v-if="flowForm.triggerType === 'score'" class="nf-trigger-cfg">
                <label class="form-label">评分区间</label>
                <div class="nf-cfg-inline">
                  <input class="form-input" type="number" v-model.number="triggerCfg.min_score" placeholder="最低分" />
                  <span class="nf-cfg-sep">—</span>
                  <input class="form-input" type="number" v-model.number="triggerCfg.max_score" placeholder="最高分（0=不限）" />
                </div>
              </div>
              <div v-else-if="flowForm.triggerType === 'behavior'" class="nf-trigger-cfg">
                <label class="form-label">触发行为</label>
                <select class="form-input" v-model="triggerCfg.behavior">
                  <option value="page_view">浏览官网</option>
                  <option value="pricing_view">浏览定价页</option>
                  <option value="download">下载资料</option>
                  <option value="event_attend">参加活动</option>
                  <option value="inquiry">主动咨询</option>
                  <option value="email_open">打开邮件</option>
                  <option value="email_click">点击邮件链接</option>
                </select>
              </div>
            </section>

            <!-- ③ 动作步骤:时间线编辑器 -->
            <section class="nf-section">
              <h4 class="nf-section-title">
                动作步骤
                <em>按时间顺序自动执行</em>
                <button class="btn btn-outline btn-sm nf-add-step" type="button" @click="steps.push({ delay_days: 1, action: 'notify', config: {} })">+ 添加步骤</button>
              </h4>
              <ol v-if="steps.length" class="nf-steps">
                <li v-for="(s, i) in steps" :key="i" class="nf-step">
                  <div class="nf-step-rail">
                    <span class="nf-step-day">+{{ s.delay_days }}天</span>
                    <span class="nf-step-line" v-if="i < steps.length - 1"></span>
                  </div>
                  <div class="nf-step-card">
                    <header class="nf-step-head">
                      <select class="form-input nf-step-action" v-model="s.action">
                        <option value="notify">站内通知</option>
                        <option value="todo">生成待办</option>
                        <option value="score">评分调整</option>
                        <option value="assign">转派</option>
                        <option value="status">状态变更</option>
                        <option value="send">消息触达</option>
                        <option value="call">电话外呼</option>
                        <option value="graduate">毕业</option>
                      </select>
                      <label class="nf-step-delay">
                        触发后
                        <input type="number" class="form-input" v-model.number="s.delay_days" min="0" />
                        天执行
                      </label>
                      <button class="btn-ghost btn-sm nf-step-del" type="button" @click="steps.splice(i, 1)" :disabled="steps.length <= 1">✕</button>
                    </header>
                    <div class="nf-step-cfg">
                      <input class="form-input" v-if="s.action === 'notify'" v-model="s.config.content" placeholder="通知内容" />
                      <div v-else-if="s.action === 'send'" class="nf-cfg-inline">
                        <select class="form-input" style="flex:0 0 90px;" v-model="s.config.channel">
                          <option value="sms">短信</option><option value="email">邮件</option><option value="wechat">微信</option>
                        </select>
                        <select class="form-input" style="flex:0 0 170px;" v-model="s.config.contentId">
                          <option value="">内容库：不使用</option>
                          <option v-for="n in activeContents" :key="n.id" :value="n.id">[{{ stageLabel(n.stage) }}] {{ n.title }}</option>
                        </select>
                        <input class="form-input" v-model="s.config.content" placeholder="触达文案（空=内容库/默认）" />
                      </div>
                      <input class="form-input" v-else-if="s.action === 'call'" v-model="s.config.taskName" placeholder="外呼任务名（空=SDR电话培育-公司名）" />
                      <input class="form-input" v-else-if="s.action === 'todo'" v-model="s.config.text" placeholder="待办内容" />
                      <input class="form-input" v-else-if="s.action === 'score'" type="number" v-model.number="s.config.points" placeholder="分值（可负）" />
                      <input class="form-input" v-else-if="s.action === 'status'" v-model="s.config.status" placeholder="new/assigned/following" />
                      <input class="form-input" v-else-if="s.action === 'assign'" v-model="s.config.userId" placeholder="转派用户ID（空=按规则）" />
                      <div v-else class="nf-cfg-none">此动作无需参数</div>
                    </div>
                  </div>
                </li>
              </ol>
              <div v-else class="nf-empty" style="padding:24px">
                <p>暂无步骤</p>
                <span>至少添加一个动作,线索纳入后将按设定天数自动执行</span>
              </div>
            </section>
          </div>

          <div class="modal-footer">
            <span class="nf-footer-hint">{{ steps.length }} 个步骤 · 总跨度 {{ totalDays }} 天</span>
            <div style="display:flex;gap:8px;">
              <button class="btn btn-outline" @click="showFlowEdit = false">取消</button>
              <button class="btn btn-primary" @click="saveFlow" :disabled="!flowForm.name || !steps.length">保存流程</button>
            </div>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 评分规则编辑弹窗 -->
    <Teleport to="body">
      <div v-if="showScoreRule" class="modal-overlay" @click.self="showScoreRule = false">
        <div class="modal" style="width:480px;">
          <div class="modal-header">
            <h3>{{ scoreRuleForm.id ? '编辑评分规则' : '新建评分规则' }}</h3>
            <button class="btn-ghost btn-icon" @click="showScoreRule = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">规则名称 *</label>
                <input class="form-input" v-model="scoreRuleForm.name" />
              </div>
              <div class="form-group">
                <label class="form-label">类型</label>
                <select class="form-input" v-model="scoreRuleForm.kind">
                  <option value="attribute">属性规则</option>
                  <option value="behavior">行为规则</option>
                </select>
              </div>
            </div>
            <div class="form-row" v-if="scoreRuleForm.kind === 'attribute'">
              <div class="form-group">
                <label class="form-label">线索字段</label>
                <select class="form-input" v-model="scoreRuleForm.field">
                  <option value="industry">行业</option>
                  <option value="scale">规模</option>
                  <option value="region">区域</option>
                  <option value="demand">需求描述</option>
                  <option value="validated">已验证</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">匹配方式</label>
                <select class="form-input" v-model="scoreRuleForm.op">
                  <option value="not_empty">非空</option>
                  <option value="eq">等于</option>
                  <option value="contains">包含</option>
                </select>
              </div>
            </div>
            <div class="form-group" v-if="scoreRuleForm.kind === 'behavior'">
              <label class="form-label">行为类型</label>
              <select class="form-input" v-model="scoreRuleForm.field">
                <option value="page_view">浏览官网</option>
                <option value="pricing_view">浏览定价页</option>
                <option value="download">下载资料</option>
                <option value="event_attend">参加活动</option>
                <option value="inquiry">主动咨询</option>
                <option value="email_open">打开邮件</option>
                <option value="email_click">点击邮件链接</option>
              </select>
            </div>
            <div class="form-row" v-if="scoreRuleForm.kind === 'attribute' && scoreRuleForm.op !== 'not_empty'">
              <div class="form-group">
                <label class="form-label">匹配值</label>
                <input class="form-input" v-model="scoreRuleForm.value" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">分值</label>
              <input class="form-input" type="number" v-model.number="scoreRuleForm.score" />
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showScoreRule = false">取消</button>
            <button class="btn btn-primary" @click="saveScoreRule" :disabled="!scoreRuleForm.name || !scoreRuleForm.field">保存</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 分配规则编辑弹窗 -->
    <Teleport to="body">
      <div v-if="showAssignRule" class="modal-overlay" @click.self="showAssignRule = false">
        <div class="modal" style="width:520px;">
          <div class="modal-header">
            <h3>{{ assignRuleForm.id ? '编辑分配规则' : '新建分配规则' }}</h3>
            <button class="btn-ghost btn-icon" @click="showAssignRule = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">规则名称 *</label>
                <input class="form-input" v-model="assignRuleForm.name" />
              </div>
              <div class="form-group">
                <label class="form-label">分配方式</label>
                <select class="form-input" v-model="assignRuleForm.type">
                  <option value="round_robin">轮询</option>
                  <option value="load">按负载</option>
                  <option value="region">按区域</option>
                  <option value="industry">按行业</option>
                </select>
              </div>
            </div>
            <div class="form-row" v-if="assignRuleForm.type === 'region' || assignRuleForm.type === 'industry'">
              <div class="form-group">
                <label class="form-label">匹配值（线索{{ assignRuleForm.type === 'region' ? '区域' : '行业' }}包含）</label>
                <input class="form-input" v-model="assignMatch.value" placeholder="如：华东 / 制造" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">候选销售（多选）</label>
              <select class="form-input" multiple size="5" v-model="assignRuleForm.selectedUsers">
                <option v-for="u in users" :key="u.id" :value="u.id">{{ u.name }}（{{ u.username }}）</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">优先级（数字越小越先匹配）</label>
              <input class="form-input" type="number" v-model.number="assignRuleForm.priority" />
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showAssignRule = false">取消</button>
            <button class="btn btn-primary" @click="saveAssignRule" :disabled="!assignRuleForm.name || !assignRuleForm.selectedUsers.length">保存</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 纳入培育弹窗 -->
    <Teleport to="body">
      <div v-if="showEnroll" class="modal-overlay" @click.self="showEnroll = false">
        <div class="modal" style="width:420px;">
          <div class="modal-header">
            <h3>纳入培育：{{ enrollFlow?.name }}</h3>
            <button class="btn-ghost btn-icon" @click="showEnroll = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">选择线索（未转化、未在培育中）</label>
              <select class="form-input" v-model="enrollLeadId">
                <option value="">请选择</option>
                <option v-for="l in enrollableLeads" :key="l.id" :value="l.id">{{ l.companyName }}（评分 {{ l.score }}）</option>
              </select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showEnroll = false">取消</button>
            <button class="btn btn-primary" @click="doEnroll" :disabled="!enrollLeadId">确认纳入</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 培育内容编辑弹窗（#34） -->
    <Teleport to="body">
      <div v-if="showContentEdit" class="modal-overlay" @click.self="showContentEdit = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header">
            <h3>{{ contentForm.id ? '编辑培育内容' : '新建培育内容' }}</h3>
            <button class="btn-ghost btn-icon" @click="showContentEdit = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">标题 *</label>
              <input class="form-input" v-model="contentForm.title" placeholder="如：制造业数字化转型白皮书" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">培育阶段</label>
                <select class="form-input" v-model="contentForm.stage">
                  <option value="awareness">认知</option>
                  <option value="consideration">考虑</option>
                  <option value="decision">决策</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">适用渠道</label>
                <select class="form-input" v-model="contentForm.channel">
                  <option value="all">全渠道</option>
                  <option value="sms">短信</option>
                  <option value="email">邮件</option>
                  <option value="wechat">微信</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">触达文案</label>
              <textarea class="form-input" rows="4" v-model="contentForm.content" placeholder="培育 send 步骤选用本内容时以此文案发送"></textarea>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">内容链接</label>
                <input class="form-input" v-model="contentForm.url" placeholder="https://..." />
              </div>
              <div class="form-group">
                <label class="form-label">状态</label>
                <select class="form-input" v-model="contentForm.isActive">
                  <option :value="true">启用</option>
                  <option :value="false">停用</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">备注</label>
              <input class="form-input" v-model="contentForm.notes" />
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showContentEdit = false">取消</button>
            <button class="btn btn-primary" @click="saveContent" :disabled="!contentForm.title">保存</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import AcquisitionOverview from '@/components/common/AcquisitionOverview.vue'

const toast = useToast()
const tab = ref('flows')
const flows = ref([])
const scoreRules = ref([])
const assignRules = ref([])
const cfg = reactive({})
const funnel = ref({})
const execs = ref([])
const users = ref([])
const leads = ref([])

const showFlowEdit = ref(false)
const flowForm = reactive({})
const triggerCfg = reactive({})
const steps = ref([])
const showScoreRule = ref(false)
const scoreRuleForm = reactive({})
const showAssignRule = ref(false)
const assignRuleForm = reactive({ selectedUsers: [] })
const assignMatch = reactive({ value: '' })
const showEnroll = ref(false)
const enrollFlow = ref(null)
const enrollLeadId = ref('')

// 内容库（#34）与冷池（#48）
const contents = ref([])
const contentStats = ref({})
const contentStage = ref('')
const coldLeads = ref([])
const showContentEdit = ref(false)
const contentForm = reactive({})

const triggerLabel = (t) => ({ grade_warm: '分级变温', grade_cold: '分级变冷', score: '评分区间', behavior: '行为触发', manual: '手动' }[t] || t)
const actionLabel = (a) => ({ notify: '站内通知', todo: '生成待办', score: '评分调整', assign: '转派', status: '状态变更', send: '消息触达', call: '电话外呼', graduate: '毕业' }[a] || a)

// 触发条件卡片选项(新建/编辑流程弹窗)
const triggerOptions = [
  { value: 'grade_warm', icon: '🔥', name: '分级变温', desc: '线索热度升为温线索时进入' },
  { value: 'grade_cold', icon: '❄', name: '分级变冷', desc: '线索热度降为冷线索时进入' },
  { value: 'score', icon: '⚖', name: '评分区间', desc: '评分达到设定区间时进入' },
  { value: 'behavior', icon: '⚡', name: '行为触发', desc: '发生指定行为(下载/咨询等)时进入' },
  { value: 'manual', icon: '✋', name: '仅手动纳入', desc: '不自动触发,由销售手动加入' },
]
// 步骤总时间跨度(最后一个非负天数)
const totalDays = computed(() => steps.value.length ? Math.max(...steps.value.map(s => Number(s.delay_days) || 0)) : 0)
const stageLabel = (s) => ({ awareness: '认知', consideration: '考虑', decision: '决策' }[s] || s)
const channelLabel = (c) => ({ sms: '短信', email: '邮件', wechat: '微信', all: '全渠道' }[c] || c)
const opLabel = (op) => ({ not_empty: '非空', eq: '等于', contains: '包含' }[op] || op)
const assignTypeLabel = (t) => ({ round_robin: '轮询', load: '按负载', region: '按区域', industry: '按行业' }[t] || t)
const execLabel = (s) => ({ scheduled: '进行中', completed: '已完成', graduated: '已毕业', cancelled: '已取消' }[s] || s)
const execBadge = (s) => ({ scheduled: 'badge-info', completed: 'badge-success', graduated: 'badge-success', cancelled: 'badge-default' }[s] || 'badge-default')

const funnelCards = computed(() => {
  const f = funnel.value
  return [
    { label: '线索总数', value: f.totalLeads ?? '—' },
    { label: 'MQL', value: f.mqlCount ?? '—' },
    { label: 'SQL', value: f.sqlCount ?? '—' },
    { label: '已转化', value: f.convertedCount ?? '—' },
    { label: '平均培育周期(天)', value: f.avgCycleDays ?? '—' },
    { label: '平均响应(分钟)', value: f.avgResponseMinutes ?? '—' }
  ]
})

// 评分规则分值权重条宽度（相对最高分）
const ruleWidth = (r) => {
  const max = Math.max(1, ...scoreRules.value.map(x => Number(x.score) || 0))
  return Math.max(6, ((Number(r.score) || 0) / max) * 100) + '%'
}

// 漏斗阶段条：逐级收窄 + 转化率
const funnelStages = computed(() => {
  const f = funnel.value
  const total = Number(f.totalLeads) || 0
  const mql = Number(f.mqlCount) || 0
  const sql = Number(f.sqlCount) || 0
  const conv = Number(f.convertedCount) || 0
  const pct = (a, b) => (b ? Math.round(a / b * 100) + '%' : '—')
  return [
    { label: '线索进入', value: total, cls: 's1', rate: '100%' },
    { label: 'MQL 判定', value: mql, cls: 's2', rate: pct(mql, total) },
    { label: '交接 SQL', value: sql, cls: 's3', rate: pct(sql, mql) },
    { label: '转化客户', value: conv, cls: 's4', rate: pct(conv, sql) },
  ]
})
const funnelWidth = (v) => {
  const max = Math.max(1, Number(funnel.value.totalLeads) || 0)
  return Math.max(4, ((Number(v) || 0) / max) * 100) + '%'
}

// 顶部 KPI:流程/规则资产 + 培育产出
const nurtureStats = computed(() => {
  const f = funnel.value
  const inNurture = execs.value.filter(e => e.status === 'scheduled').length
  const mqlRate = f.totalLeads ? Math.round((f.mqlCount || 0) / f.totalLeads * 100) : null
  return [
    { label: '在用培育流程', value: flows.value.filter(x => x.active !== false).length, hint: `评分规则 ${scoreRules.value.length} · 分配规则 ${assignRules.value.length}`, tone: 'primary' },
    { label: '培育进行中', value: inNurture || '—', hint: '执行日志中待执行动作' },
    { label: 'MQL 产出', value: f.mqlCount ?? '—', hint: mqlRate !== null ? `线索→MQL ${mqlRate}%` : '打开培育漏斗查看全链路', hintTone: (mqlRate ?? 0) >= 15 ? 'up' : '', tone: 'accent' },
    { label: '冷池积压', value: coldLeads.value.length || 0, hint: coldLeads.value.length ? '建议激活或回收' : '无衰减线索', tone: coldLeads.value.length > 0 ? 'danger' : '' },
  ]
})

// 培育流水线:线索在哪一层,一眼看清
const pipelineSteps = computed(() => {
  const f = funnel.value
  return [
    { icon: '◎', label: '线索进入', value: f.totalLeads ?? leads.value.length, hot: false },
    { icon: '⚖', label: '自动评分', value: scoreRules.value.length ? `${scoreRules.value.length} 规则` : '—', hot: false },
    { icon: '❋', label: '流程培育', value: execs.value.filter(e => e.status === 'scheduled').length || (flows.value.length ? `${flows.value.length} 流程` : '—'), hot: true },
    { icon: '✓', label: 'MQL 判定', value: f.mqlCount, hot: true },
    { icon: '⇄', label: '交接销售', value: f.sqlCount, hot: false },
    { icon: '★', label: '转化客户', value: f.convertedCount, hot: false },
  ]
})

const enrollableLeads = computed(() =>
  leads.value.filter((l) => !['converted', 'closed'].includes(l.status)))

const activeContents = computed(() => contents.value.filter((n) => n.isActive))

const parseLog = (log) => {
  try { return JSON.parse(log || '[]') } catch { return [] }
}

const userNames = (idsJson) => {
  let ids = []
  try { ids = JSON.parse(idsJson || '[]') } catch { return '—' }
  const names = ids.map((id) => users.value.find((u) => u.id === id)?.name || id)
  return names.join('、') || '—'
}

const matchDesc = (r) => {
  if (r.type === 'round_robin') return '无条件（兜底轮询）'
  if (r.type === 'load') return '无条件（兜底负载）'
  try {
    const mc = JSON.parse(r.matchConfig || '{}')
    return `${r.type === 'region' ? '区域' : '行业'}包含「${mc.value || ''}」`
  } catch { return '—' }
}

async function loadFlows() {
  const res = await api.get('/nurture-flows')
  flows.value = res.data?.data || []
}
async function loadScoreRules() {
  const res = await api.get('/lead-score-rules')
  scoreRules.value = res.data?.data || []
}
async function loadAssignRules() {
  const res = await api.get('/lead-assign-rules')
  assignRules.value = res.data?.data || []
}
async function loadCfg() {
  const res = await api.get('/ma-config')
  Object.assign(cfg, res.data?.data || {})
}
async function loadFunnel() {
  const res = await api.get('/nurture-analytics')
  funnel.value = res.data?.data || {}
}
async function loadExecs() {
  const res = await api.get('/nurture-executions')
  execs.value = res.data?.data || []
}
async function loadUsersAndLeads() {
  const [u, l] = await Promise.all([api.get('/users'), api.get('/leads')])
  users.value = u.data?.data || []
  leads.value = l.data?.data || []
}

// ── 培育流程 ──
function openFlowEdit(f) {
  Object.keys(flowForm).forEach((k) => delete flowForm[k])
  Object.keys(triggerCfg).forEach((k) => delete triggerCfg[k])
  if (f) {
    Object.assign(flowForm, { id: f.id, name: f.name, triggerType: f.triggerType, description: f.description, isActive: f.isActive })
    try { Object.assign(triggerCfg, JSON.parse(f.triggerConfig || '{}')) } catch { /* ignore */ }
    steps.value = (f.stepsParsed || []).map((s) => ({ delay_days: s.delay_days, action: s.action, config: { ...(s.config || {}) } }))
  } else {
    Object.assign(flowForm, { name: '', triggerType: 'grade_warm', description: '', isActive: true })
    steps.value = [{ delay_days: 0, action: 'notify', config: {} }]
  }
  showFlowEdit.value = true
}

async function saveFlow() {
  const body = {
    name: flowForm.name,
    triggerType: flowForm.triggerType,
    description: flowForm.description,
    isActive: flowForm.isActive !== false,
    triggerConfig: JSON.stringify(triggerCfg),
    steps: JSON.stringify(steps.value.map((s, i) => ({ delay_days: Number(s.delay_days) || 0, action: s.action, config: s.config || {} })))
  }
  try {
    if (flowForm.id) await api.put(`/nurture-flows/${flowForm.id}`, body)
    else await api.post('/nurture-flows', body)
    toast.success('已保存')
    showFlowEdit.value = false
    await loadFlows()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  }
}

async function toggleFlow(f) {
  await api.put(`/nurture-flows/${f.id}`, { isActive: !f.isActive })
  await loadFlows()
}
async function deleteFlow(f) {
  if (!confirm(`确认删除流程「${f.name}」？`)) return
  await api.delete(`/nurture-flows/${f.id}`)
  toast.success('已删除')
  await loadFlows()
}
function openEnroll(f) {
  enrollFlow.value = f
  enrollLeadId.value = ''
  showEnroll.value = true
}
async function doEnroll() {
  try {
    await api.post(`/nurture-flows/${enrollFlow.value.id}/enroll`, { leadId: enrollLeadId.value })
    toast.success('已纳入培育')
    showEnroll.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || '纳入失败')
  }
}

// ── 评分规则 ──
function openScoreRuleEdit(r) {
  Object.keys(scoreRuleForm).forEach((k) => delete scoreRuleForm[k])
  Object.assign(scoreRuleForm, r ? { ...r } : { kind: 'attribute', field: 'industry', op: 'not_empty', value: '', score: 5, isActive: true })
  showScoreRule.value = true
}
async function saveScoreRule() {
  try {
    if (scoreRuleForm.id) await api.put(`/lead-score-rules/${scoreRuleForm.id}`, scoreRuleForm)
    else await api.post('/lead-score-rules', scoreRuleForm)
    toast.success('已保存')
    showScoreRule.value = false
    await loadScoreRules()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  }
}
async function deleteScoreRule(r) {
  if (!confirm(`确认删除规则「${r.name}」？`)) return
  await api.delete(`/lead-score-rules/${r.id}`)
  await loadScoreRules()
}

// ── 分配规则 ──
function openAssignRuleEdit(r) {
  Object.keys(assignRuleForm).forEach((k) => delete assignRuleForm[k])
  assignMatch.value = ''
  if (r) {
    let ids = [], mc = {}
    try { ids = JSON.parse(r.userIds || '[]') } catch { /* ignore */ }
    try { mc = JSON.parse(r.matchConfig || '{}') } catch { /* ignore */ }
    Object.assign(assignRuleForm, { id: r.id, name: r.name, type: r.type, priority: r.priority, isActive: r.isActive, selectedUsers: ids })
    assignMatch.value = mc.value || ''
  } else {
    Object.assign(assignRuleForm, { name: '', type: 'round_robin', priority: 100, isActive: true, selectedUsers: [] })
  }
  showAssignRule.value = true
}
async function saveAssignRule() {
  const body = {
    name: assignRuleForm.name,
    type: assignRuleForm.type,
    priority: assignRuleForm.priority,
    isActive: assignRuleForm.isActive !== false,
    userIds: JSON.stringify(assignRuleForm.selectedUsers),
    matchConfig: JSON.stringify({ field: assignRuleForm.type, value: assignMatch.value })
  }
  try {
    if (assignRuleForm.id) await api.put(`/lead-assign-rules/${assignRuleForm.id}`, body)
    else await api.post('/lead-assign-rules', body)
    toast.success('已保存')
    showAssignRule.value = false
    await loadAssignRules()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  }
}
async function deleteAssignRule(r) {
  if (!confirm(`确认删除规则「${r.name}」？`)) return
  await api.delete(`/lead-assign-rules/${r.id}`)
  await loadAssignRules()
}

// ── 配置 / 执行 ──
async function saveCfg() {
  await api.put('/ma-config', { ...cfg })
  toast.success('配置已保存')
  await loadCfg()
}
async function runExec(e) {
  try {
    await api.post(`/nurture-executions/${e.id}/run`)
    toast.success('已执行当前步骤')
    await loadExecs()
  } catch (err) {
    toast.error(err.response?.data?.message || '执行失败')
  }
}

// ── 培育内容库（#34）──
async function loadContents() {
  const res = await api.get('/nurture-contents', { params: { stage: contentStage.value || undefined } })
  contents.value = res.data?.data || []
}
async function loadContentStats() {
  await loadContents()
  const res = await api.get('/nurture-content-stats')
  contentStats.value = res.data?.data || {}
}
function openContentEdit(n) {
  Object.keys(contentForm).forEach((k) => delete contentForm[k])
  Object.assign(contentForm, n ? { ...n } : { title: '', stage: 'awareness', channel: 'all', content: '', url: '', isActive: true, notes: '' })
  showContentEdit.value = true
}
async function saveContent() {
  try {
    if (contentForm.id) await api.put(`/nurture-contents/${contentForm.id}`, { ...contentForm })
    else await api.post('/nurture-contents', { ...contentForm })
    toast.success('已保存')
    showContentEdit.value = false
    await loadContentStats()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  }
}
async function deleteContent(n) {
  if (!confirm(`确认删除内容「${n.title}」？`)) return
  await api.delete(`/nurture-contents/${n.id}`)
  toast.success('已删除')
  await loadContentStats()
}
async function simulateNurtureOpens() {
  const res = await api.post('/message-deliveries/simulate-opens', { resourceType: 'nurture_execution', count: 3 })
  toast.success(`已模拟打开 ${res.data?.data?.opened ?? 0} 条`)
  await loadContentStats()
}

// ── 冷池（#48）──
async function loadColdPool() {
  const res = await api.get('/cold-pool')
  coldLeads.value = res.data?.data || []
}
async function reviveLead(l) {
  try {
    await api.post(`/cold-pool/${l.id}/revive`)
    toast.success(`线索「${l.companyName}」已激活`)
    await loadColdPool()
  } catch (e) {
    toast.error(e.response?.data?.message || '激活失败')
  }
}

onMounted(async () => {
  // 首屏并行加载:规则数据 + 漏斗分析(KPI/流水线需要) + 冷池计数
  await Promise.all([loadFlows(), loadScoreRules(), loadAssignRules(), loadCfg(), loadUsersAndLeads(), loadContents(), loadFunnel(), loadExecs(), loadColdPool()])
})
</script>

<style scoped>
/* 培育流水线（并入总览带指标区，跨整行） */
.nv-pipeline {
  grid-column: 1 / -1;
  display: flex;
  align-items: stretch;
  gap: 4px;
  background: var(--surface-2, #f6f5f2);
  border: 1px solid var(--border);
  border-radius: var(--radius-md, 10px);
  padding: 10px 14px;
  overflow-x: auto;
}
.nv-step {
  flex: 1;
  min-width: 96px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 10px;
  border-radius: var(--radius-sm, 8px);
  transition: background var(--motion-fast, .16s);
}
.nv-step:hover { background: var(--surface-2, #f6f5f2); }
.nv-step-icon {
  flex: none;
  width: 34px; height: 34px;
  display: flex; align-items: center; justify-content: center;
  border-radius: 50%;
  background: var(--primary-soft, #e2f0ec);
  color: var(--primary);
  font-size: 15px;
}
.nv-step-hot .nv-step-icon {
  background: linear-gradient(150deg, #0e7c66, #0a5f4e);
  color: #fff;
  box-shadow: 0 3px 10px rgba(14,124,102,.3);
}
.nv-step-value {
  font-family: var(--font-display);
  font-size: 17px; font-weight: 700;
  color: var(--ink);
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.nv-step-label { font-size: 12px; color: var(--text-secondary); white-space: nowrap; }
.nv-arrow {
  align-self: center;
  color: var(--text-tertiary);
  font-size: 18px;
  padding: 0 2px;
  user-select: none;
}

/* 分组 Tab 导航 */
.nv-tabs { display: flex; gap: var(--sp-6, 24px); flex-wrap: wrap; align-items: center; }
.nv-tabs-actions { margin-left: auto; display: flex; gap: 8px; }
.nv-section-hint { font-size: 12px; color: var(--text-tertiary); margin: 0 0 12px; }
.nv-tab-group { display: flex; align-items: center; gap: 10px; }
.nv-tab-title { font-size: 11px; letter-spacing: .05em; color: var(--text-tertiary); font-weight: 600; white-space: nowrap; }
.nv-segment {
  display: inline-flex;
  background: var(--surface-2, #f1efe9);
  border: 1px solid var(--border);
  border-radius: 999px;
  padding: 3px;
  gap: 2px;
}
.nv-segment button {
  border: none;
  background: transparent;
  padding: 6px 14px;
  border-radius: 999px;
  font-size: 13px;
  color: var(--text-secondary);
  cursor: pointer;
  transition: all var(--motion-fast, .16s);
  white-space: nowrap;
}
.nv-segment button:hover { color: var(--ink); }
.nv-segment button.active {
  background: var(--surface);
  color: var(--primary);
  font-weight: 600;
  box-shadow: 0 1px 4px rgba(28,31,39,.12);
}

@media (max-width: 800px) {
  .nv-step { min-width: 84px; flex-direction: column; gap: 4px; text-align: center; }
  .nv-arrow { display: none; }
}

/* ── 空态 ── */
.nv-empty {
  text-align: center;
  padding: 48px 20px;
  background: var(--surface);
  border: 1px dashed var(--border);
  border-radius: var(--radius-md, 10px);
}
.nv-empty-icon { font-size: 30px; color: var(--primary); opacity: .5; margin-bottom: 8px; }
.nv-empty p { font-size: 15px; font-weight: 600; color: var(--ink); margin: 0 0 4px; }
.nv-empty span { font-size: 13px; color: var(--text-tertiary); }
.nv-hint { font-size: 12px; color: var(--text-tertiary); }

/* ── 培育流程卡片 ── */
.nv-flow-cards { display: flex; flex-direction: column; gap: 12px; }
.nv-flow-card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-left: 3px solid var(--primary);
  border-radius: var(--radius-md, 10px);
  padding: 14px 16px;
}
.nv-flow-card.off { border-left-color: var(--border); opacity: .72; }
.nv-flow-head { display: flex; justify-content: space-between; align-items: center; gap: 12px; flex-wrap: wrap; }
.nv-flow-title { display: flex; align-items: center; gap: 8px; }
.nv-flow-title strong { font-size: 14px; color: var(--ink); }
.nv-flow-actions { display: flex; gap: 4px; }
.nv-flow-desc { font-size: 12px; color: var(--text-secondary); margin: 6px 0 0; }
.nv-flow-steps { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; margin-top: 12px; }
.nv-flow-step {
  display: inline-flex; align-items: center; gap: 6px;
  background: var(--primary-soft, #e2f0ec);
  border-radius: 999px; padding: 4px 12px;
}
.nv-flow-step .nv-step-delay { font-style: normal; font-size: 11px; color: var(--primary-ink, #0d5a4b); opacity: .75; }
.nv-flow-step b { font-size: 12px; color: var(--primary-ink, #0d5a4b); }
.nv-step-arrow { color: var(--text-tertiary); font-size: 14px; }

/* ── 评分规则卡片 ── */
.nv-rule-group { margin-bottom: 20px; }
.nv-rule-group-title { display: flex; align-items: center; gap: 8px; font-size: 13px; font-weight: 600; color: var(--ink); margin: 0 0 10px; }
.nv-rule-group-title em { font-style: normal; font-size: 12px; color: var(--text-tertiary); font-weight: 400; }
.nv-rule-kind-dot { width: 8px; height: 8px; border-radius: 50%; }
.nv-rule-kind-dot.attribute { background: #4a6fa5; }
.nv-rule-kind-dot.behavior { background: var(--primary); }
.nv-rule-cards { display: grid; grid-template-columns: repeat(auto-fill, minmax(240px, 1fr)); gap: 12px; }
.nv-rule-card {
  background: var(--surface); border: 1px solid var(--border);
  border-radius: var(--radius-md, 10px); padding: 12px 14px;
  display: flex; flex-direction: column; gap: 8px;
}
.nv-rule-card.off { opacity: .65; }
.nv-rule-card header { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
.nv-rule-card header strong { font-size: 13px; color: var(--ink); }
.nv-rule-score { font-family: var(--font-display); font-size: 15px; font-weight: 700; }
.nv-rule-score.attribute { color: #4a6fa5; }
.nv-rule-score.behavior { color: var(--primary); }
.nv-rule-bar { height: 6px; background: var(--surface-2, #f1efe9); border-radius: 3px; overflow: hidden; }
.nv-rule-bar div { height: 100%; border-radius: 3px; background: linear-gradient(90deg, #4a6fa5, #6b8fc0); }
.nv-rule-card .nv-rule-bar div { background: linear-gradient(90deg, var(--primary), #14a087); }
.nv-rule-meta { display: flex; align-items: center; gap: 8px; font-size: 12px; color: var(--text-secondary); margin: 0; }
.nv-rule-card footer { display: flex; justify-content: space-between; align-items: center; }
.nv-rule-actions { display: flex; gap: 4px; }

/* ── 执行日志时间线 ── */
.nv-timeline { list-style: none; margin: 0; padding: 0 0 0 4px; position: relative; }
.nv-timeline::before { content: ''; position: absolute; left: 9px; top: 8px; bottom: 8px; width: 2px; background: var(--border); }
.nv-tl-item { position: relative; padding: 0 0 14px 30px; }
.nv-tl-dot { position: absolute; left: 3px; top: 8px; width: 14px; height: 14px; border-radius: 50%; border: 3px solid var(--surface); box-shadow: 0 0 0 1px var(--border); background: var(--text-tertiary); }
.nv-tl-dot.scheduled { background: #4a6fa5; }
.nv-tl-dot.completed, .nv-tl-dot.graduated { background: var(--primary); }
.nv-tl-dot.cancelled { background: var(--text-tertiary); }
.nv-tl-card { background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius-md, 10px); padding: 10px 14px; }
.nv-tl-card header { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.nv-tl-flow { font-size: 12px; color: var(--text-secondary); }
.nv-tl-time { font-size: 12px; color: var(--text-tertiary); margin-left: auto; }
.nv-tl-log { margin-top: 8px; padding-top: 8px; border-top: 1px dashed var(--border); }
.nv-tl-log div { font-size: 12px; color: var(--text-secondary); line-height: 1.6; }

/* ── 内容库卡片 ── */
.nv-content-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(240px, 1fr)); gap: 12px; }
.nv-content-card {
  background: var(--surface); border: 1px solid var(--border);
  border-radius: var(--radius-md, 10px); padding: 14px;
  display: flex; flex-direction: column; gap: 8px;
}
.nv-content-card.off { opacity: .65; }
.nv-content-card header { display: flex; justify-content: space-between; align-items: center; }
.nv-content-stage { font-size: 11px; font-weight: 600; border-radius: 999px; padding: 2px 10px; }
.nv-content-stage.awareness { background: #e8f0fb; color: #4a6fa5; }
.nv-content-stage.consideration { background: var(--accent-soft, #faf0dc); color: #8a6116; }
.nv-content-stage.decision { background: var(--primary-soft, #e2f0ec); color: var(--primary-ink, #0d5a4b); }
.nv-content-title { font-size: 14px; color: var(--ink); line-height: 1.4; }
.nv-content-excerpt { font-size: 12px; color: var(--text-secondary); line-height: 1.6; margin: 0; min-height: 38px; }
.nv-content-stats { display: flex; gap: 12px; font-size: 12px; color: var(--text-secondary); }
.nv-content-stats b { color: var(--ink); margin-right: 2px; }
.nv-content-channel { margin-left: auto; color: var(--text-tertiary); }
.nv-content-card footer { display: flex; justify-content: flex-end; gap: 4px; border-top: 1px dashed var(--border); padding-top: 8px; }

/* ── 新建/编辑培育流程弹窗 ── */
.nf-modal { width: 720px; max-width: calc(100vw - 32px); }
.nf-preview {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 20px;
  background: var(--primary-soft, #e2f0ec);
  border-bottom: 1px solid var(--border);
}
.nf-preview-label { flex: none; font-size: 11px; font-weight: 600; color: var(--primary-ink, #0d5a4b); letter-spacing: .05em; }
.nf-preview-track { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; min-width: 0; }
.nf-preview-trigger {
  font-size: 12px; font-weight: 600;
  background: var(--primary); color: #fff;
  border-radius: 999px; padding: 3px 12px;
}
.nf-preview-step {
  font-size: 12px; color: var(--primary-ink, #0d5a4b);
  background: var(--surface);
  border: 1px solid rgba(14,124,102,.3);
  border-radius: 999px; padding: 3px 12px;
}
.nf-preview-step.dim { color: var(--text-tertiary); border-color: var(--border); }
.nf-preview-arrow { color: var(--primary); font-size: 12px; }

.nf-section { margin-bottom: 20px; }
.nf-section-title {
  display: flex; align-items: center; gap: 8px;
  font-size: 13px; font-weight: 600; color: var(--ink);
  margin: 0 0 10px;
}
.nf-section-title em { font-style: normal; font-size: 11.5px; font-weight: 400; color: var(--text-tertiary); }
.nf-add-step { margin-left: auto; }

/* 触发条件卡片 */
.nf-trigger-grid { display: grid; grid-template-columns: repeat(5, 1fr); gap: 8px; }
.nf-trigger-card {
  display: flex; flex-direction: column; align-items: center; text-align: center; gap: 4px;
  padding: 12px 8px 10px;
  background: var(--surface);
  border: 1.5px solid var(--border);
  border-radius: var(--radius-md, 10px);
  cursor: pointer;
  transition: all .16s;
  font-family: inherit;
}
.nf-trigger-card:hover { border-color: rgba(14,124,102,.5); }
.nf-trigger-card.active {
  border-color: var(--primary);
  background: linear-gradient(150deg, #f2faf7, var(--surface));
  box-shadow: 0 2px 8px rgba(14,124,102,.15);
}
.nf-trigger-icon { font-size: 18px; line-height: 1; }
.nf-trigger-name { font-size: 12.5px; font-weight: 600; color: var(--ink); }
.nf-trigger-card.active .nf-trigger-name { color: var(--primary-ink, #0d5a4b); }
.nf-trigger-desc { font-size: 10.5px; color: var(--text-tertiary); line-height: 1.4; }
.nf-trigger-cfg { margin-top: 10px; }
.nf-cfg-inline { display: flex; gap: 8px; align-items: center; }
.nf-cfg-sep { color: var(--text-tertiary); }
.nf-cfg-none { font-size: 12px; color: var(--text-tertiary); padding: 8px 2px; }

/* 步骤时间线编辑器 */
.nf-steps { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; }
.nf-step { display: flex; gap: 10px; }
.nf-step-rail { flex: none; width: 64px; display: flex; flex-direction: column; align-items: center; }
.nf-step-day {
  flex: none;
  font-size: 11px; font-weight: 700;
  color: var(--primary-ink, #0d5a4b);
  background: var(--primary-soft, #e2f0ec);
  border-radius: 999px;
  padding: 3px 10px;
  font-variant-numeric: tabular-nums;
}
.nf-step-line { flex: 1; width: 2px; min-height: 14px; background: var(--border); margin: 4px 0; border-radius: 1px; }
.nf-step-card {
  flex: 1; min-width: 0;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md, 10px);
  padding: 10px 12px;
  margin-bottom: 10px;
}
.nf-step-head { display: flex; align-items: center; gap: 10px; }
.nf-step-action { flex: 0 0 140px; }
.nf-step-delay { display: flex; align-items: center; gap: 6px; font-size: 12px; color: var(--text-secondary); white-space: nowrap; }
.nf-step-delay input { width: 64px; text-align: center; }
.nf-step-del { margin-left: auto; opacity: .55; }
.nf-step-del:hover:not(:disabled) { opacity: 1; color: var(--danger, #c03f41); }
.nf-step-cfg { margin-top: 8px; }

/* footer */
.nf-footer-hint { font-size: 12px; color: var(--text-tertiary); margin-right: auto; font-variant-numeric: tabular-nums; }

@media (max-width: 640px) {
  .nf-trigger-grid { grid-template-columns: repeat(2, 1fr); }
  .nf-step-rail { width: 52px; }
  .nf-step-head { flex-wrap: wrap; }
  .nf-step-action { flex: 1; }
}

/* ── 漏斗条 ── */
.nv-funnel-viz { background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius-md, 10px); padding: 16px; margin-bottom: 16px; display: flex; flex-direction: column; gap: 10px; }
.nv-funnel-row { display: grid; grid-template-columns: 76px 1fr 56px; gap: 12px; align-items: center; }
.nv-funnel-label { font-size: 12px; color: var(--text-secondary); }
.nv-funnel-track { background: var(--surface-2, #f1efe9); border-radius: 5px; height: 22px; overflow: hidden; }
.nv-funnel-bar { height: 100%; border-radius: 5px; display: flex; align-items: center; padding-left: 8px; min-width: 28px; }
.nv-funnel-bar b { font-size: 12px; color: #fff; font-variant-numeric: tabular-nums; }
.nv-funnel-bar.s1 { background: linear-gradient(90deg, #0a5f4e, #0e7c66); }
.nv-funnel-bar.s2 { background: linear-gradient(90deg, #0e7c66, #14a087); }
.nv-funnel-bar.s3 { background: linear-gradient(90deg, #2f9c86, #4ab39c); }
.nv-funnel-bar.s4 { background: linear-gradient(90deg, #c98f2b, #e8b04b); }
.nv-funnel-rate { font-size: 12px; color: var(--text-tertiary); text-align: right; font-variant-numeric: tabular-nums; }

.stat-card {
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  border-radius: 10px;
  padding: 16px;
  text-align: center;
}
.stat-num { font-size: 24px; font-weight: 700; color: var(--text-primary); }
.stat-label { font-size: 12px; color: var(--text-tertiary); margin-top: 4px; }
code { background: var(--bg-hover); padding: 1px 6px; border-radius: 4px; font-size: 12px; }
</style>
