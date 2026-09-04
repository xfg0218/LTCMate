<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">售前支持</h1>
        <p class="page-subtitle">需求调研 · 方案设计 · 产品演示 · POC验证 · 技术交流（事项 #122-#176）</p>
      </div>
      <div class="page-actions">
        <select class="form-input" v-model="oppFilter" style="min-width:260px;">
          <option value="">全部商机</option>
          <option v-for="opp in dataStore.opportunities" :key="opp.id" :value="opp.id">
            {{ opp.customerName || '—' }} — {{ opp.name }}
          </option>
        </select>
        <button class="btn btn-outline btn-sm" :disabled="!oppFilter" :title="oppFilter ? '生成演示用脱敏数据（#157）' : '请先选择商机'" @click="openMaskedPreview">数据脱敏预览</button>
      </div>
    </div>

    <div class="presales-tabs">
      <button v-for="tab in tabs" :key="tab.key" class="presales-tab" :class="{ active: activeTab === tab.key }" @click="switchTab(tab.key)">
        {{ tab.label }}
        <span class="tab-count">{{ tabCount(tab.key) }}</span>
      </button>
    </div>

    <LoadingSpinner v-if="loading" text="加载中..." />

    <!-- ══ 调研任务 + 调研记录 ══ -->
    <template v-else-if="activeTab === 'research'">
      <div class="section-head">
        <h3 class="section-title">调研任务单</h3>
        <button class="btn btn-primary btn-sm" @click="openResearchTaskModal()">+ 新建调研任务</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>标题</th><th>商机</th><th>调研方式</th><th>计划时间</th><th>负责人</th><th>状态</th><th></th></tr></thead>
          <tbody>
            <tr v-if="researchTasks.length === 0"><td colspan="7" class="empty-cell">暂无调研任务</td></tr>
            <tr v-for="rt in researchTasks" :key="rt.id">
              <td><span class="table-link" @click="openResearchTaskModal(rt)">{{ rt.title }}</span></td>
              <td>{{ oppName(rt.opportunityId) }}</td>
              <td>{{ researchTypeLabel(rt.researchType) }}</td>
              <td>{{ rt.plannedAt || '—' }}</td>
              <td>{{ rt.assigneeName || '—' }}</td>
              <td><span class="status-pill" :class="'st-' + rt.status">{{ researchTaskStatusLabel(rt.status) }}</span></td>
              <td class="row-actions" @click.stop>
                <button class="btn-ghost btn-sm" @click="openResearchTaskModal(rt)">✎</button>
                <button class="btn-ghost btn-sm" @click="removeResearchTask(rt)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="section-head" style="margin-top:28px;">
        <h3 class="section-title">调研 / 访谈记录</h3>
        <button class="btn btn-primary btn-sm" @click="openResearchRecordModal()">+ 新建调研记录</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>标题</th><th>商机</th><th>类型</th><th>对象层级</th><th>关键需求</th><th>调研时间</th><th></th></tr></thead>
          <tbody>
            <tr v-if="researchRecords.length === 0"><td colspan="7" class="empty-cell">暂无调研记录</td></tr>
            <tr v-for="rr in researchRecords" :key="rr.id">
              <td><span class="table-link" @click="openResearchRecordModal(rr)">{{ rr.title || '(未命名)' }}</span></td>
              <td>{{ oppName(rr.opportunityId) }}</td>
              <td>{{ researchTypeLabel(rr.recordType) }}</td>
              <td>{{ roleLabel(rr.intervieweeRole) }}</td>
              <td><span class="tag" v-for="(k, i) in (rr.keyRequirements || []).slice(0, 2)" :key="i">{{ k }}</span><span v-if="(rr.keyRequirements || []).length > 2" class="tag">+{{ rr.keyRequirements.length - 2 }}</span></td>
              <td>{{ rr.researchedAt || '—' }}</td>
              <td class="row-actions" @click.stop>
                <button v-if="rr.recordingFile && rr.transcribeStatus !== 'done'" class="btn-ghost btn-sm" @click="transcribeRecord(rr)">转写</button>
                <button v-if="rr.transcript" class="btn-ghost btn-sm" @click="viewTranscript(rr)">转写稿</button>
                <button class="btn-ghost btn-sm" @click="openResearchRecordModal(rr)">✎</button>
                <button class="btn-ghost btn-sm" @click="removeResearchRecord(rr)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ══ 问卷分发（#125） ══ -->
    <template v-else-if="activeTab === 'surveys'">
      <SurveyPanel :opportunity-id="oppFilter" />
    </template>

    <!-- ══ 方案库 ══ -->
    <template v-else-if="activeTab === 'solutions'">
      <div class="section-head">
        <h3 class="section-title">方案文档</h3>
        <button class="btn btn-primary btn-sm" @click="openSolutionModal()">+ 新建方案</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>方案标题</th><th>商机</th><th>类型</th><th>版本</th><th>评审</th><th>状态</th><th></th></tr></thead>
          <tbody>
            <tr v-if="solutions.length === 0"><td colspan="7" class="empty-cell">暂无方案</td></tr>
            <tr v-for="s in solutions" :key="s.id">
              <td><span class="table-link" @click="openSolutionModal(s)">{{ s.title }}</span></td>
              <td>{{ oppName(s.opportunityId) }}</td>
              <td>{{ solutionTypeLabel(s.solutionType) }}</td>
              <td>{{ s.version }}</td>
              <td>
                <span v-if="(s.reviews || []).length === 0" class="text-dim">未评审</span>
                <span v-else class="tag">{{ (s.reviews || []).length }} 次评审</span>
              </td>
              <td><span class="status-pill" :class="'st-' + s.status">{{ solutionStatusLabel(s.status) }}</span></td>
              <td class="row-actions" @click.stop>
                <button class="btn-ghost btn-sm" @click="openReviewModal(s)">评审</button>
                <button class="btn-ghost btn-sm" @click="generatePPT(s)">PPT</button>
                <button v-if="s.status === 'approved'" class="btn-ghost btn-sm" @click="sendSolution(s)">发送客户</button>
                <button class="btn-ghost btn-sm" @click="openSolutionModal(s)">✎</button>
                <button class="btn-ghost btn-sm" @click="removeSolution(s)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ══ 产品演示 ══ -->
    <template v-else-if="activeTab === 'demos'">
      <div class="section-head">
        <h3 class="section-title">产品演示</h3>
        <button class="btn btn-primary btn-sm" @click="openDemoModal()">+ 新建演示</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>演示标题</th><th>商机</th><th>类型</th><th>演示时间</th><th>彩排</th><th>环境</th><th>反馈</th><th>状态</th><th></th></tr></thead>
          <tbody>
            <tr v-if="demos.length === 0"><td colspan="9" class="empty-cell">暂无演示安排</td></tr>
            <tr v-for="d in demos" :key="d.id">
              <td><span class="table-link" @click="openDemoModal(d)">{{ d.title }}</span></td>
              <td>{{ oppName(d.opportunityId) }}</td>
              <td>{{ d.demoType === 'second' ? '二次演示' : '首次演示' }}</td>
              <td>{{ d.scheduledAt || '—' }}</td>
              <td>{{ d.rehearsed ? '✓ 已彩排' : '未彩排' }}</td>
              <td>
                <span v-if="d.envStatus === 'running'" class="status-pill st-in_progress" :title="`到期 ${d.envExpireAt || '—'}`">运行中</span>
                <span v-else-if="d.envStatus === 'recycled'" class="status-pill st-cancelled">已回收</span>
                <span v-else class="text-dim">未部署</span>
              </td>
              <td><span v-if="(d.feedbacks || []).length" class="tag">{{ d.feedbacks.length }} 条</span><span v-else class="text-dim">—</span></td>
              <td><span class="status-pill" :class="'st-' + d.status">{{ demoStatusLabel(d.status) }}</span></td>
              <td class="row-actions" @click.stop>
                <button v-if="d.envStatus !== 'running'" class="btn-ghost btn-sm" @click="deployEnv('demo', d)">一键部署</button>
                <button v-else class="btn-ghost btn-sm" @click="recycleEnv('demo', d)">回收</button>
                <button class="btn-ghost btn-sm" @click="openDemoModal(d)">✎</button>
                <button class="btn-ghost btn-sm" @click="removeDemo(d)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ══ POC 验证 ══ -->
    <template v-else-if="activeTab === 'poc'">
      <div class="section-head">
        <h3 class="section-title">POC 验证项目</h3>
        <button class="btn btn-primary btn-sm" @click="openPocModal()">+ 新建 POC</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>POC 名称</th><th>商机</th><th>周期</th><th>成功标准</th><th>成本</th><th>环境</th><th>客户确认</th><th>状态</th><th></th></tr></thead>
          <tbody>
            <tr v-if="pocs.length === 0"><td colspan="9" class="empty-cell">暂无 POC 项目</td></tr>
            <tr v-for="p in pocs" :key="p.id">
              <td><span class="table-link" @click="openPocModal(p)">{{ p.name }}</span></td>
              <td>{{ oppName(p.opportunityId) }}</td>
              <td style="font-size:12px;">{{ p.startDate || '?' }} ~ {{ p.endDate || '?' }}</td>
              <td>
                <span v-if="(p.successCriteria || []).length" class="tag">{{ criteriaPassed(p) }}/{{ p.successCriteria.length }} 达成</span>
                <span v-else class="text-dim">未定义</span>
              </td>
              <td style="text-align:right;">¥{{ Number(p.totalCost || 0).toLocaleString() }}</td>
              <td>
                <span v-if="p.envStatus === 'running'" class="status-pill st-in_progress" :title="`到期 ${p.envExpireAt || '—'}`">运行中</span>
                <span v-else-if="p.envStatus === 'recycled'" class="status-pill st-cancelled">已回收</span>
                <span v-else class="text-dim">未部署</span>
              </td>
              <td>{{ confirmLabel(p.customerConfirm) }}</td>
              <td><span class="status-pill" :class="'st-' + p.status">{{ pocStatusLabel(p.status) }}</span></td>
              <td class="row-actions" @click.stop>
                <button v-if="p.envStatus !== 'running'" class="btn-ghost btn-sm" @click="deployEnv('poc', p)">一键部署</button>
                <button v-else class="btn-ghost btn-sm" @click="recycleEnv('poc', p)">回收</button>
                <button class="btn-ghost btn-sm" @click="openPocDetail(p)">详情/问题</button>
                <button v-if="p.status === 'completed' || p.status === 'in_progress'" class="btn-ghost btn-sm" @click="openConfirmModal(p)">客户确认</button>
                <button class="btn-ghost btn-sm" @click="openPocModal(p)">✎</button>
                <button class="btn-ghost btn-sm" @click="removePoc(p)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- POC 问题面板 -->
      <template v-if="pocDetail">
        <div class="section-head" style="margin-top:28px;">
          <h3 class="section-title">「{{ pocDetail.name }}」的问题记录</h3>
          <button class="btn btn-primary btn-sm" @click="openIssueModal()">+ 记录问题</button>
        </div>
        <div class="table-wrap">
          <table class="table">
            <thead><tr><th>问题</th><th>严重程度</th><th>处理人</th><th>状态</th><th></th></tr></thead>
            <tbody>
              <tr v-if="pocIssues.length === 0"><td colspan="5" class="empty-cell">暂无问题记录</td></tr>
              <tr v-for="iss in pocIssues" :key="iss.id">
                <td><span class="table-link" @click="openIssueModal(iss)">{{ iss.title }}</span></td>
                <td><span class="status-pill" :class="'sev-' + iss.severity">{{ severityLabel(iss.severity) }}</span></td>
                <td>{{ iss.assigneeName || '—' }}</td>
                <td>{{ issueStatusLabel(iss.status) }}</td>
                <td class="row-actions" @click.stop>
                  <button v-if="iss.status !== 'resolved' && iss.status !== 'closed'" class="btn-ghost btn-sm" @click="resolveIssue(iss)">标记解决</button>
                  <button class="btn-ghost btn-sm" @click="openIssueModal(iss)">✎</button>
                  <button class="btn-ghost btn-sm" @click="removeIssue(iss)">✕</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </template>

    <!-- ══ 技术交流 ══ -->
    <template v-else-if="activeTab === 'exchange'">
      <div class="section-head">
        <h3 class="section-title">技术交流 / 纪要</h3>
        <button class="btn btn-primary btn-sm" @click="openExchangeModal()">+ 新建交流记录</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>主题</th><th>商机</th><th>类型</th><th>结论</th><th>待办</th><th>时间</th><th></th></tr></thead>
          <tbody>
            <tr v-if="exchanges.length === 0"><td colspan="7" class="empty-cell">暂无技术交流记录</td></tr>
            <tr v-for="ex in exchanges" :key="ex.id">
              <td><span class="table-link" @click="openExchangeModal(ex)">{{ ex.topic }}</span></td>
              <td>{{ oppName(ex.opportunityId) }}</td>
              <td>{{ exchangeTypeLabel(ex.exchangeType) }}</td>
              <td class="cell-ellipsis">{{ ex.conclusions || '—' }}</td>
              <td><span v-if="(ex.actionItems || []).length" class="tag">{{ ex.actionItems.length }} 项</span><span v-else class="text-dim">—</span></td>
              <td>{{ ex.exchangedAt || '—' }}</td>
              <td class="row-actions" @click.stop>
                <button class="btn-ghost btn-sm" @click="openExchangeModal(ex)">✎</button>
                <button class="btn-ghost btn-sm" @click="removeExchange(ex)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ══ 技术答疑 ══ -->
    <template v-else-if="activeTab === 'questions'">
      <div class="section-head">
        <h3 class="section-title">客户疑虑与技术答疑</h3>
        <button class="btn btn-primary btn-sm" @click="openQuestionModal()">+ 记录问题</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>问题</th><th>类型</th><th>商机</th><th>负责人</th><th>截止</th><th>状态</th><th></th></tr></thead>
          <tbody>
            <tr v-if="questions.length === 0"><td colspan="7" class="empty-cell">暂无问题</td></tr>
            <tr v-for="q in questions" :key="q.id">
              <td><span class="table-link" @click="openQuestionModal(q)">{{ q.question }}</span></td>
              <td>{{ questionTypeLabel(q.questionType) }}</td>
              <td>{{ q.opportunityId ? oppName(q.opportunityId) : '通用' }}</td>
              <td>{{ q.assigneeName || '—' }}</td>
              <td>{{ q.dueDate || '—' }}</td>
              <td><span class="status-pill" :class="'st-' + q.status">{{ questionStatusLabel(q.status) }}</span></td>
              <td class="row-actions" @click.stop>
                <button v-if="q.status === 'open'" class="btn-ghost btn-sm" @click="openQuestionModal(q)">解答</button>
                <button class="btn-ghost btn-sm" @click="removeQuestion(q)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ══ 排期甘特（#138/#173） ══ -->
    <template v-else-if="activeTab === 'gantt'">
      <GanttPanel :opportunity-id="oppFilter" />
    </template>

    <!-- ══ 工作量与成本 ══ -->
    <template v-else-if="activeTab === 'cost'">
      <div class="section-head">
        <h3 class="section-title">售前成本归集（#172）</h3>
        <div style="display:flex;gap:8px;align-items:center;">
          <label class="form-label" style="margin:0;">人时单价 ¥</label>
          <input class="form-input" type="number" v-model.number="hourlyRate" style="width:100px;" />
          <button class="btn btn-outline btn-sm" @click="loadCost">刷新</button>
        </div>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>商机</th><th>任务数</th><th>工时记录</th><th>总工时(h)</th><th>工时成本</th><th>POC成本</th><th>售前总投入</th></tr></thead>
          <tbody>
            <tr v-if="costItems.length === 0"><td colspan="7" class="empty-cell">暂无售前投入数据</td></tr>
            <tr v-for="ci in costItems" :key="ci.opportunityId">
              <td>{{ ci.opportunityName || ci.opportunityId }}</td>
              <td>{{ ci.taskCount }}</td>
              <td>{{ ci.workHourEntries }}</td>
              <td>{{ ci.totalHours }}</td>
              <td style="text-align:right;">¥{{ Number(ci.estimatedCost || 0).toLocaleString() }}</td>
              <td style="text-align:right;">¥{{ Number(ci.pocCost || 0).toLocaleString() }}</td>
              <td style="text-align:right;font-weight:700;color:var(--primary);">¥{{ Number(ci.totalPresalesCost || 0).toLocaleString() }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p class="text-dim" style="margin-top:8px;font-size:12px;">工时成本 = 总工时 × 人时单价；报价成本（cost_estimations）见商机详情成本测算。</p>
    </template>

    <!-- ═══════════ 弹窗们 ═══════════ -->
    <Teleport to="body">
      <!-- 调研任务 -->
      <div v-if="showRtModal" class="modal-overlay" @click.self="showRtModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ rtForm.id ? '编辑调研任务' : '新建调研任务' }}</h3><button class="btn-ghost btn-icon" @click="showRtModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">标题 *</label><input class="form-input" v-model="rtForm.title" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">关联商机 *</label>
                <select class="form-input" v-model="rtForm.opportunityId"><option value="">请选择</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">调研方式</label>
                <select class="form-input" v-model="rtForm.researchType"><option value="interview">客户访谈</option><option value="onsite">现场调研</option><option value="questionnaire">问卷调研</option><option value="remote">远程交流</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">计划时间</label><input class="form-input" type="date" v-model="rtForm.plannedAt" /></div>
              <div class="form-group"><label class="form-label">地点</label><input class="form-input" v-model="rtForm.location" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">负责人</label><input class="form-input" v-model="rtForm.assigneeName" /></div>
              <div class="form-group"><label class="form-label">状态</label>
                <select class="form-input" v-model="rtForm.status"><option value="pending">待开始</option><option value="in_progress">进行中</option><option value="completed">已完成</option><option value="cancelled">已取消</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">客户背景</label><textarea class="form-input" rows="2" v-model="rtForm.background"></textarea></div>
            <div class="form-group"><label class="form-label">调研提纲</label><textarea class="form-input" rows="3" v-model="rtForm.outline"></textarea></div>
            <div class="form-group"><label class="form-label">参与人（逗号分隔）</label><input class="form-input" v-model="rtForm.participantsText" placeholder="张三,李四" /></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showRtModal = false">取消</button><button class="btn btn-primary" :disabled="!rtForm.title || !rtForm.opportunityId || saving" @click="saveResearchTask">{{ saving ? '保存中...' : '保存' }}</button></div>
        </div>
      </div>

      <!-- 调研记录 -->
      <div v-if="showRrModal" class="modal-overlay" @click.self="showRrModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ rrForm.id ? '编辑调研记录' : '新建调研记录' }}</h3><button class="btn-ghost btn-icon" @click="showRrModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">标题</label><input class="form-input" v-model="rrForm.title" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">关联商机 *</label>
                <select class="form-input" v-model="rrForm.opportunityId"><option value="">请选择</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">类型</label>
                <select class="form-input" v-model="rrForm.recordType"><option value="interview">客户访谈</option><option value="onsite">现场调研</option><option value="questionnaire">问卷调研</option><option value="remote">远程交流</option><option value="other">其他</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">对象层级</label>
                <select class="form-input" v-model="rrForm.intervieweeRole"><option value="">—</option><option value="management">管理层</option><option value="business">业务层</option><option value="technical">技术层</option></select>
              </div>
              <div class="form-group"><label class="form-label">访谈对象</label><input class="form-input" v-model="rrForm.interviewee" /></div>
            </div>
            <div class="form-group"><label class="form-label">调研内容</label><textarea class="form-input" rows="4" v-model="rrForm.content"></textarea></div>
            <div class="form-group"><label class="form-label">关键需求点（每行一条）</label><textarea class="form-input" rows="3" v-model="rrForm.keyRequirementsText"></textarea></div>
            <div class="form-group"><label class="form-label">发现的问题与约束（每行一条）</label><textarea class="form-input" rows="2" v-model="rrForm.issuesText"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">调研时间</label><input class="form-input" type="date" v-model="rrForm.researchedAt" /></div>
              <div class="form-group"><label class="form-label">下一步行动</label><input class="form-input" v-model="rrForm.nextAction" /></div>
            </div>
            <div class="form-group"><label class="form-label">录音文件（保存后可一键转写，#123）</label><input class="form-input" v-model="rrForm.recordingFile" placeholder="如：客户访谈-20260809.mp3" /></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showRrModal = false">取消</button><button class="btn btn-primary" :disabled="!rrForm.opportunityId || saving" @click="saveResearchRecord">{{ saving ? '保存中...' : '保存' }}</button></div>
        </div>
      </div>

      <!-- 方案 -->
      <div v-if="showSolModal" class="modal-overlay" @click.self="showSolModal = false">
        <div class="modal modal-wide">
          <div class="modal-header"><h3>{{ solForm.id ? '编辑方案' : '新建方案' }}</h3><button class="btn-ghost btn-icon" @click="showSolModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">方案标题 *</label><input class="form-input" v-model="solForm.title" /></div>
              <div class="form-group"><label class="form-label">关联商机 *</label>
                <select class="form-input" v-model="solForm.opportunityId"><option value="">请选择</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">方案类型</label>
                <select class="form-input" v-model="solForm.solutionType">
                  <option value="overall">总体方案</option><option value="architecture">架构设计</option><option value="functional">功能方案</option><option value="integration">集成方案</option><option value="data">数据方案</option><option value="security">安全方案</option><option value="performance">性能方案</option><option value="implementation">实施方案</option><option value="training">培训方案</option><option value="operations">运维方案</option>
                </select>
              </div>
              <div class="form-group"><label class="form-label">版本号</label><input class="form-input" v-model="solForm.version" placeholder="V1.0" /></div>
            </div>
            <div class="form-group"><label class="form-label">方案内容（Markdown）</label><textarea class="form-input" rows="8" v-model="solForm.content"></textarea></div>
            <div class="form-group"><label class="form-label">需求覆盖率说明</label><input class="form-input" v-model="solForm.coverageNote" placeholder="如：Must 需求覆盖率 92%" /></div>
            <div v-if="solForm.id" class="form-group">
              <label class="form-label">版本变更记录（追加）</label>
              <div class="form-row">
                <input class="form-input" v-model="solForm.changeText" placeholder="本次修改内容" />
                <input class="form-input" v-model="solForm.changeReason" placeholder="修改原因" />
              </div>
            </div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showSolModal = false">取消</button><button class="btn btn-primary" :disabled="!solForm.title || !solForm.opportunityId || saving" @click="saveSolution">{{ saving ? '保存中...' : '保存' }}</button></div>
        </div>
      </div>

      <!-- 方案评审 -->
      <div v-if="showReviewModal" class="modal-overlay" @click.self="showReviewModal = false">
        <div class="modal">
          <div class="modal-header"><h3>方案内部评审「{{ reviewTarget?.title }}」</h3><button class="btn-ghost btn-icon" @click="showReviewModal = false">✕</button></div>
          <div class="modal-body">
            <div v-if="(reviewTarget?.reviews || []).length" style="margin-bottom:12px;">
              <div v-for="(r, i) in reviewTarget.reviews" :key="i" class="review-item">
                <span class="status-pill" :class="r.conclusion === 'passed' ? 'st-approved' : r.conclusion === 'rejected' ? 'st-rejected' : 'st-reviewing'">{{ reviewConclusionLabel(r.conclusion) }}</span>
                <span style="font-weight:600;">{{ r.reviewer }}</span>
                <span class="text-dim">{{ r.reviewedAt }}</span>
                <div class="text-dim" style="width:100%;">{{ r.comments }}</div>
              </div>
            </div>
            <div class="form-group"><label class="form-label">评审结论 *</label>
              <select class="form-input" v-model="reviewForm.conclusion"><option value="passed">通过</option><option value="conditional">有条件通过</option><option value="rejected">不通过</option></select>
            </div>
            <div class="form-group"><label class="form-label">评审意见</label><textarea class="form-input" rows="3" v-model="reviewForm.comments"></textarea></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showReviewModal = false">取消</button><button class="btn btn-primary" :disabled="saving" @click="submitReview">{{ saving ? '提交中...' : '提交评审' }}</button></div>
        </div>
      </div>

      <!-- 演示 -->
      <div v-if="showDemoModal" class="modal-overlay" @click.self="showDemoModal = false">
        <div class="modal modal-wide">
          <div class="modal-header"><h3>{{ demoForm.id ? '编辑演示' : '新建演示' }}</h3><button class="btn-ghost btn-icon" @click="showDemoModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">演示标题 *</label><input class="form-input" v-model="demoForm.title" /></div>
              <div class="form-group"><label class="form-label">关联商机 *</label>
                <select class="form-input" v-model="demoForm.opportunityId"><option value="">请选择</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">演示类型</label>
                <select class="form-input" v-model="demoForm.demoType"><option value="first">首次演示</option><option value="second">二次演示</option></select>
              </div>
              <div class="form-group"><label class="form-label">演示时间</label><input class="form-input" type="date" v-model="demoForm.scheduledAt" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">演示环境</label><input class="form-input" v-model="demoForm.environment" placeholder="如：演示云环境 A" /></div>
              <div class="form-group"><label class="form-label">状态</label>
                <select class="form-input" v-model="demoForm.status"><option value="planned">已计划</option><option value="rehearsing">彩排中</option><option value="completed">已完成</option><option value="cancelled">已取消</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">演示脚本大纲</label><textarea class="form-input" rows="3" v-model="demoForm.scriptOutline" placeholder="开场 → 场景1 → 场景2 → 亮点 → Q&A"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label" style="display:flex;gap:6px;align-items:center;"><input type="checkbox" v-model="demoForm.rehearsed" /> 已完成彩排</label>
                <textarea class="form-input" rows="2" v-model="demoForm.rehearsalNote" placeholder="彩排记录与问题"></textarea>
              </div>
              <div class="form-group"><label class="form-label">效果评估</label>
                <select class="form-input" v-model="demoForm.effectRating"><option value="">—</option><option value="high">好</option><option value="medium">中</option><option value="low">差</option></select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">客户反馈（维度/1-5分/意见，每行一条，用 | 分隔）</label>
              <textarea class="form-input" rows="3" v-model="demoForm.feedbacksText" placeholder="功能满足度|4|基本满足&#10;界面体验|5|很流畅"></textarea>
            </div>
            <div class="form-group"><label class="form-label">后续跟进</label><input class="form-input" v-model="demoForm.followUp" /></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showDemoModal = false">取消</button><button class="btn btn-primary" :disabled="!demoForm.title || !demoForm.opportunityId || saving" @click="saveDemo">{{ saving ? '保存中...' : '保存' }}</button></div>
        </div>
      </div>

      <!-- POC -->
      <div v-if="showPocModal" class="modal-overlay" @click.self="showPocModal = false">
        <div class="modal modal-wide">
          <div class="modal-header"><h3>{{ pocForm.id ? '编辑 POC' : '新建 POC' }}</h3><button class="btn-ghost btn-icon" @click="showPocModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">POC 名称 *</label><input class="form-input" v-model="pocForm.name" /></div>
              <div class="form-group"><label class="form-label">关联商机 *</label>
                <select class="form-input" v-model="pocForm.opportunityId"><option value="">请选择</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">开始日期</label><input class="form-input" type="date" v-model="pocForm.startDate" /></div>
              <div class="form-group"><label class="form-label">结束日期</label><input class="form-input" type="date" v-model="pocForm.endDate" /></div>
            </div>
            <div class="form-group"><label class="form-label">POC 目标</label><textarea class="form-input" rows="2" v-model="pocForm.objective"></textarea></div>
            <div class="form-group"><label class="form-label">验证范围</label><textarea class="form-input" rows="2" v-model="pocForm.scope"></textarea></div>
            <div class="form-group">
              <label class="form-label">成功标准（名称|类型|目标值|实际值|是否达成，每行一条）</label>
              <textarea class="form-input" rows="3" v-model="pocForm.criteriaText" placeholder="并发用户数|performance|>=100|120|true"></textarea>
            </div>
            <div class="form-group"><label class="form-label">POC 方案</label><textarea class="form-input" rows="3" v-model="pocForm.planContent"></textarea></div>
            <div class="form-group"><label class="form-label">POC 报告</label><textarea class="form-input" rows="3" v-model="pocForm.reportContent"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">状态</label>
                <select class="form-input" v-model="pocForm.status"><option value="planned">计划中</option><option value="in_progress">进行中</option><option value="completed">已完成</option><option value="closed">已关闭</option></select>
              </div>
              <div class="form-group"><label class="form-label">负责人</label><input class="form-input" v-model="pocForm.ownerName" /></div>
            </div>
            <div class="form-row" style="grid-template-columns:repeat(4,1fr);">
              <div class="form-group"><label class="form-label">人力成本</label><input class="form-input" type="number" v-model.number="pocForm.laborCost" /></div>
              <div class="form-group"><label class="form-label">环境成本</label><input class="form-input" type="number" v-model.number="pocForm.envCost" /></div>
              <div class="form-group"><label class="form-label">许可证成本</label><input class="form-input" type="number" v-model.number="pocForm.licenseCost" /></div>
              <div class="form-group"><label class="form-label">差旅成本</label><input class="form-input" type="number" v-model.number="pocForm.travelCost" /></div>
            </div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showPocModal = false">取消</button><button class="btn btn-primary" :disabled="!pocForm.name || !pocForm.opportunityId || saving" @click="savePoc">{{ saving ? '保存中...' : '保存' }}</button></div>
        </div>
      </div>

      <!-- POC 客户确认 -->
      <div v-if="showConfirmModal" class="modal-overlay" @click.self="showConfirmModal = false">
        <div class="modal">
          <div class="modal-header"><h3>POC 客户确认「{{ confirmTarget?.name }}」</h3><button class="btn-ghost btn-icon" @click="showConfirmModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">确认结果 *</label>
              <select class="form-input" v-model="confirmForm.confirm"><option value="passed">客户确认通过</option><option value="failed">客户确认不通过</option></select>
            </div>
            <div class="form-group"><label class="form-label">下一步意向</label>
              <select class="form-input" v-model="confirmForm.nextIntent"><option value="">—</option><option value="sign">签约</option><option value="expand">扩大 POC</option><option value="terminate">终止</option></select>
            </div>
            <div class="form-group"><label class="form-label">备注</label><textarea class="form-input" rows="2" v-model="confirmForm.note"></textarea></div>
            <p class="text-dim" style="font-size:12px;">确认通过后，关联商机将自动推进到「报价谈判」阶段（规则 A5-05）。</p>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showConfirmModal = false">取消</button><button class="btn btn-primary" :disabled="saving" @click="submitConfirm">{{ saving ? '提交中...' : '确认' }}</button></div>
        </div>
      </div>

      <!-- POC 问题 -->
      <div v-if="showIssueModal" class="modal-overlay" @click.self="showIssueModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ issueForm.id ? '编辑问题' : '记录问题' }}</h3><button class="btn-ghost btn-icon" @click="showIssueModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">问题标题 *</label><input class="form-input" v-model="issueForm.title" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">严重程度</label>
                <select class="form-input" v-model="issueForm.severity"><option value="blocking">阻断</option><option value="serious">严重</option><option value="normal">一般</option><option value="suggestion">建议</option></select>
              </div>
              <div class="form-group"><label class="form-label">处理人</label><input class="form-input" v-model="issueForm.assigneeName" /></div>
            </div>
            <div class="form-group"><label class="form-label">问题描述 / 复现步骤</label><textarea class="form-input" rows="3" v-model="issueForm.description"></textarea></div>
            <div class="form-group"><label class="form-label">临时解决方案</label><input class="form-input" v-model="issueForm.workaround" /></div>
            <div class="form-group"><label class="form-label">最终解决方案</label><input class="form-input" v-model="issueForm.resolution" /></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showIssueModal = false">取消</button><button class="btn btn-primary" :disabled="!issueForm.title || saving" @click="saveIssue">{{ saving ? '保存中...' : '保存' }}</button></div>
        </div>
      </div>

      <!-- 技术交流 -->
      <div v-if="showExModal" class="modal-overlay" @click.self="showExModal = false">
        <div class="modal modal-wide">
          <div class="modal-header"><h3>{{ exForm.id ? '编辑交流记录' : '新建交流记录' }}</h3><button class="btn-ghost btn-icon" @click="showExModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">交流主题 *</label><input class="form-input" v-model="exForm.topic" /></div>
              <div class="form-group"><label class="form-label">关联商机 *</label>
                <select class="form-input" v-model="exForm.opportunityId"><option value="">请选择</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">类型</label>
                <select class="form-input" v-model="exForm.exchangeType"><option value="meeting">交流会</option><option value="preparation">交流准备</option><option value="qa">技术答疑</option><option value="minutes">纪要</option><option value="benchmark">技术对标</option></select>
              </div>
              <div class="form-group"><label class="form-label">交流时间</label><input class="form-input" type="date" v-model="exForm.exchangedAt" /></div>
            </div>
            <div class="form-group"><label class="form-label">参与人</label><input class="form-input" v-model="exForm.participants" /></div>
            <div class="form-group"><label class="form-label">交流内容</label><textarea class="form-input" rows="3" v-model="exForm.content"></textarea></div>
            <div class="form-group"><label class="form-label">技术结论</label><textarea class="form-input" rows="2" v-model="exForm.conclusions"></textarea></div>
            <div class="form-group"><label class="form-label">客户关注点与顾虑</label><textarea class="form-input" rows="2" v-model="exForm.concerns"></textarea></div>
            <div class="form-group"><label class="form-label">待办行动项（行动|负责人|截止，每行一条）</label><textarea class="form-input" rows="2" v-model="exForm.actionItemsText" placeholder="提供性能测试报告|赵敏|2026-08-15"></textarea></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showExModal = false">取消</button><button class="btn btn-primary" :disabled="!exForm.topic || !exForm.opportunityId || saving" @click="saveExchange">{{ saving ? '保存中...' : '保存' }}</button></div>
        </div>
      </div>

      <!-- 技术答疑 -->
      <div v-if="showQModal" class="modal-overlay" @click.self="showQModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ qForm.id ? (qForm.status === 'open' ? '解答问题' : '编辑问题') : '记录问题' }}</h3><button class="btn-ghost btn-icon" @click="showQModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">问题描述 *</label><textarea class="form-input" rows="2" v-model="qForm.question"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">疑虑类型</label>
                <select class="form-input" v-model="qForm.questionType"><option value="technical">技术</option><option value="price">价格</option><option value="service">服务</option><option value="company">公司实力</option><option value="other">其他</option></select>
              </div>
              <div class="form-group"><label class="form-label">来源</label>
                <select class="form-input" v-model="qForm.source"><option value="exchange">技术交流</option><option value="demo">演示</option><option value="quotation">报价</option><option value="other">其他</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">关联商机（可选）</label>
                <select class="form-input" v-model="qForm.opportunityId"><option value="">通用/不关联</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">截止日期</label><input class="form-input" type="date" v-model="qForm.dueDate" /></div>
            </div>
            <div class="form-group"><label class="form-label">负责人</label><input class="form-input" v-model="qForm.assigneeName" /></div>
            <div class="form-group"><label class="form-label">解答内容</label><textarea class="form-input" rows="3" v-model="qForm.answer"></textarea></div>
            <div class="form-group"><label class="form-label">参考材料</label><input class="form-input" v-model="qForm.reference" /></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showQModal = false">取消</button><button class="btn btn-primary" :disabled="!qForm.question || saving" @click="saveQuestion">{{ saving ? '保存中...' : '保存' }}</button></div>
        </div>
      </div>

      <!-- 转写稿（#123） -->
      <div v-if="showTranscriptModal" class="modal-overlay" @click.self="showTranscriptModal = false">
        <div class="modal" style="max-width:600px;">
          <div class="modal-header"><h3>录音转写稿（模拟引擎）</h3><button class="btn-ghost btn-icon" @click="showTranscriptModal = false">✕</button></div>
          <div class="modal-body"><pre class="transcript-pre">{{ transcriptText }}</pre></div>
        </div>
      </div>

      <!-- 数据脱敏预览（#157） -->
      <div v-if="showMaskedModal" class="modal-overlay" @click.self="showMaskedModal = false">
        <div class="modal" style="max-width:640px;">
          <div class="modal-header"><h3>数据脱敏预览（演示/对外导出数据）</h3><button class="btn-ghost btn-icon" @click="showMaskedModal = false">✕</button></div>
          <div class="modal-body">
            <p class="text-dim" style="font-size:12px;">脱敏规则：{{ (maskedData.rules || []).join('；') }}</p>
            <div v-if="maskedData.customer" class="form-group">
              <label class="form-label">客户</label>
              <div style="font-size:13px;">{{ maskedData.customer.name }} · 电话 {{ maskedData.customer.phone || '—' }}</div>
            </div>
            <div class="form-group">
              <label class="form-label">联系人（脱敏后）</label>
              <div class="table-wrap">
                <table class="table">
                  <thead><tr><th>姓名</th><th>职务</th><th>电话</th><th>邮箱</th></tr></thead>
                  <tbody>
                    <tr v-if="!(maskedData.contacts || []).length"><td colspan="4" class="empty-cell">无联系人</td></tr>
                    <tr v-for="(ct, i) in maskedData.contacts || []" :key="i"><td>{{ ct.name }}</td><td>{{ ct.title || '—' }}</td><td>{{ ct.phone || '—' }}</td><td>{{ ct.email || '—' }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">需求清单（脱敏后）</label>
              <div style="font-size:13px;" v-if="(maskedData.requirements || []).length">
                <div v-for="(r, i) in maskedData.requirements" :key="i">· {{ r.title }} <span class="text-dim">（来源：{{ r.source || '—' }}）</span></div>
              </div>
              <p v-else class="empty-cell">无需求条目</p>
            </div>
          </div>
        </div>
      </div>

      <!-- 方案 PPT 大纲（#161） -->
      <div v-if="showPptModal" class="modal-overlay" @click.self="showPptModal = false">
        <div class="modal" style="max-width:640px;">
          <div class="modal-header"><h3>方案汇报 PPT 大纲（自动生成）</h3><button class="btn-ghost btn-icon" @click="showPptModal = false">✕</button></div>
          <div class="modal-body">
            <div v-for="(sl, i) in pptSlides" :key="i" class="ppt-slide">
              <div class="ppt-slide-no">第 {{ i + 1 }} 页</div>
              <div class="ppt-slide-title">{{ sl.title }}</div>
              <ul><li v-for="(b, j) in sl.bullets" :key="j">{{ b }}</li></ul>
            </div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="copyPptOutline">复制大纲</button><button class="btn btn-primary" @click="showPptModal = false">关闭</button></div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import SurveyPanel from './SurveyPanel.vue'
import GanttPanel from './GanttPanel.vue'

const dataStore = useDataStore()
const toast = useToast()

const tabs = [
  { key: 'research', label: '需求调研' },
  { key: 'surveys', label: '问卷分发' },
  { key: 'solutions', label: '方案库' },
  { key: 'demos', label: '产品演示' },
  { key: 'poc', label: 'POC验证' },
  { key: 'exchange', label: '技术交流' },
  { key: 'questions', label: '技术答疑' },
  { key: 'gantt', label: '排期甘特' },
  { key: 'cost', label: '工作量与成本' },
]
const activeTab = ref('research')
const oppFilter = ref('')
const loading = ref(true)
const saving = ref(false)

const researchTasks = ref([])
const researchRecords = ref([])
const solutions = ref([])
const demos = ref([])
const pocs = ref([])
const exchanges = ref([])
const questions = ref([])
const costItems = ref([])
const hourlyRate = ref(800)
const pocDetail = ref(null)
const pocIssues = ref([])

function oppName(id) {
  const o = dataStore.opportunities.find(x => x.id === id)
  return o ? o.name : (id || '—')
}

// ── label maps ──
const researchTypeMap = { interview: '客户访谈', onsite: '现场调研', questionnaire: '问卷调研', remote: '远程交流', other: '其他' }
const researchTypeLabel = v => researchTypeMap[v] || v || '—'
const researchTaskStatusMap = { pending: '待开始', in_progress: '进行中', completed: '已完成', cancelled: '已取消' }
const researchTaskStatusLabel = v => researchTaskStatusMap[v] || v
const roleMap = { management: '管理层', business: '业务层', technical: '技术层' }
const roleLabel = v => roleMap[v] || '—'
const solutionTypeMap = { overall: '总体方案', architecture: '架构设计', functional: '功能方案', integration: '集成方案', data: '数据方案', security: '安全方案', performance: '性能方案', implementation: '实施方案', training: '培训方案', operations: '运维方案' }
const solutionTypeLabel = v => solutionTypeMap[v] || v
const solutionStatusMap = { draft: '草稿', reviewing: '评审中', approved: '已通过', rejected: '已退回', sent: '已发送' }
const solutionStatusLabel = v => solutionStatusMap[v] || v
const reviewConclusionMap = { passed: '通过', conditional: '有条件通过', rejected: '不通过' }
const reviewConclusionLabel = v => reviewConclusionMap[v] || v
const demoStatusMap = { planned: '已计划', rehearsing: '彩排中', completed: '已完成', cancelled: '已取消' }
const demoStatusLabel = v => demoStatusMap[v] || v
const pocStatusMap = { planned: '计划中', in_progress: '进行中', completed: '已完成', confirmed: '客户确认通过', rejected: '客户确认不通过', closed: '已关闭' }
const pocStatusLabel = v => pocStatusMap[v] || v
const confirmMap = { pending: '待确认', passed: '✓ 通过', failed: '✕ 不通过' }
const confirmLabel = v => confirmMap[v] || '—'
const severityMap = { blocking: '阻断', serious: '严重', normal: '一般', suggestion: '建议' }
const severityLabel = v => severityMap[v] || v
const issueStatusMap = { open: '待处理', in_progress: '处理中', resolved: '已解决', closed: '已关闭' }
const issueStatusLabel = v => issueStatusMap[v] || v
const exchangeTypeMap = { preparation: '交流准备', meeting: '交流会', qa: '技术答疑', minutes: '纪要', benchmark: '技术对标' }
const exchangeTypeLabel = v => exchangeTypeMap[v] || v
const questionTypeMap = { technical: '技术', price: '价格', service: '服务', company: '公司实力', other: '其他' }
const questionTypeLabel = v => questionTypeMap[v] || v
const questionStatusMap = { open: '待解答', answered: '已解答', closed: '已关闭' }
const questionStatusLabel = v => questionStatusMap[v] || v

function criteriaPassed(p) {
  return (p.successCriteria || []).filter(c => c.passed).length
}

function tabCount(key) {
  switch (key) {
    case 'research': return researchTasks.value.length + researchRecords.value.length
    case 'solutions': return solutions.value.length
    case 'demos': return demos.value.length
    case 'poc': return pocs.value.length
    case 'exchange': return exchanges.value.length
    case 'questions': return questions.value.length
    case 'cost': return costItems.value.length
  }
  return 0
}

async function loadTab() {
  if (activeTab.value === 'surveys' || activeTab.value === 'gantt') {
    loading.value = false
    return
  }
  loading.value = true
  try {
    const opp = oppFilter.value
    switch (activeTab.value) {
      case 'research':
        researchTasks.value = await dataStore.fetchResearchTasks(opp) || []
        researchRecords.value = await dataStore.fetchResearchRecords(opp) || []
        break
      case 'solutions':
        solutions.value = await dataStore.fetchSolutions(opp) || []
        break
      case 'demos':
        demos.value = await dataStore.fetchDemos(opp) || []
        break
      case 'poc':
        pocs.value = await dataStore.fetchPocProjects(opp) || []
        break
      case 'exchange':
        exchanges.value = await dataStore.fetchTechExchanges(opp) || []
        break
      case 'questions':
        questions.value = await dataStore.fetchTechQuestions(opp) || []
        break
      case 'cost':
        await loadCost()
        break
    }
  } catch (e) {
    toast.error('加载失败')
  } finally {
    loading.value = false
  }
}

async function loadCost() {
  const data = await dataStore.fetchPresalesCost({ opportunityId: oppFilter.value || undefined, hourlyRate: hourlyRate.value })
  costItems.value = data?.items || []
}

function switchTab(key) {
  activeTab.value = key
  pocDetail.value = null
  loadTab()
}

watch(oppFilter, () => loadTab())

onMounted(async () => {
  try {
    await dataStore.fetchOpportunities()
  } catch (e) { /* ignore */ }
  await loadTab()
})

// ── 调研任务 ──
const showRtModal = ref(false)
const rtForm = reactive({ id: '', opportunityId: '', title: '', researchType: 'interview', background: '', outline: '', plannedAt: '', location: '', participantsText: '', status: 'pending', assigneeName: '' })

function openResearchTaskModal(rt) {
  Object.assign(rtForm, {
    id: rt?.id || '', opportunityId: rt?.opportunityId || oppFilter.value || '', title: rt?.title || '',
    researchType: rt?.researchType || 'interview', background: rt?.background || '', outline: rt?.outline || '',
    plannedAt: rt?.plannedAt || '', location: rt?.location || '', participantsText: (rt?.participants || []).join('，'),
    status: rt?.status || 'pending', assigneeName: rt?.assigneeName || ''
  })
  showRtModal.value = true
}

async function saveResearchTask() {
  saving.value = true
  try {
    const payload = {
      opportunityId: rtForm.opportunityId, title: rtForm.title, researchType: rtForm.researchType,
      background: rtForm.background, outline: rtForm.outline, plannedAt: rtForm.plannedAt, location: rtForm.location,
      participants: rtForm.participantsText.split(/[,，]/).map(s => s.trim()).filter(Boolean),
      status: rtForm.status, assigneeName: rtForm.assigneeName
    }
    if (rtForm.id) await dataStore.updateResearchTask(rtForm.id, payload)
    else await dataStore.createResearchTask(payload)
    toast.success('保存成功')
    showRtModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally { saving.value = false }
}

async function removeResearchTask(rt) {
  if (!confirm(`删除调研任务「${rt.title}」？`)) return
  try { await dataStore.deleteResearchTask(rt.id); await loadTab() } catch (e) { toast.error('删除失败') }
}

// ── 调研记录 ──
const showRrModal = ref(false)
const rrForm = reactive({ id: '', opportunityId: '', researchTaskId: '', recordType: 'interview', title: '', intervieweeRole: '', interviewee: '', content: '', keyRequirementsText: '', issuesText: '', nextAction: '', researchedAt: '', recordingFile: '' })

function openResearchRecordModal(rr) {
  Object.assign(rrForm, {
    id: rr?.id || '', opportunityId: rr?.opportunityId || oppFilter.value || '', researchTaskId: rr?.researchTaskId || '',
    recordType: rr?.recordType || 'interview', title: rr?.title || '', intervieweeRole: rr?.intervieweeRole || '',
    interviewee: rr?.interviewee || '', content: rr?.content || '',
    keyRequirementsText: (rr?.keyRequirements || []).join('\n'), issuesText: (rr?.issues || []).join('\n'),
    nextAction: rr?.nextAction || '', researchedAt: rr?.researchedAt || '', recordingFile: rr?.recordingFile || ''
  })
  showRrModal.value = true
}

async function saveResearchRecord() {
  saving.value = true
  try {
    const payload = {
      opportunityId: rrForm.opportunityId, researchTaskId: rrForm.researchTaskId || undefined,
      recordType: rrForm.recordType, title: rrForm.title, intervieweeRole: rrForm.intervieweeRole,
      interviewee: rrForm.interviewee, content: rrForm.content,
      keyRequirements: rrForm.keyRequirementsText.split('\n').map(s => s.trim()).filter(Boolean),
      issues: rrForm.issuesText.split('\n').map(s => s.trim()).filter(Boolean),
      nextAction: rrForm.nextAction, researchedAt: rrForm.researchedAt, recordingFile: rrForm.recordingFile
    }
    if (rrForm.id) await dataStore.updateResearchRecord(rrForm.id, payload)
    else await dataStore.createResearchRecord(payload)
    toast.success('保存成功')
    showRrModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally { saving.value = false }
}

async function removeResearchRecord(rr) {
  if (!confirm('删除该调研记录？')) return
  try { await dataStore.deleteResearchRecord(rr.id); await loadTab() } catch (e) { toast.error('删除失败') }
}

// ── #123 录音转写（模拟） ──
const showTranscriptModal = ref(false)
const transcriptText = ref('')

async function transcribeRecord(rr) {
  try {
    const res = await api.post(`/presales-research-records/${rr.id}/transcribe`)
    toast.success('转写完成（模拟引擎）')
    transcriptText.value = res.data?.data?.transcript || ''
    showTranscriptModal.value = true
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || '转写失败')
  }
}

function viewTranscript(rr) {
  transcriptText.value = rr.transcript || ''
  showTranscriptModal.value = true
}

// ── #146/#156/#163 环境一键部署与回收（模拟） ──
async function deployEnv(kind, item) {
  try {
    const url = kind === 'demo' ? `/demos/${item.id}/deploy-env` : `/poc-projects/${item.id}/deploy-env`
    const res = await api.post(url)
    const env = res.data?.data || {}
    toast.success(`环境已部署（模拟）：${env.envUrl || ''}，到期 ${env.envExpireAt || '—'} 自动回收`)
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || '部署失败')
  }
}

async function recycleEnv(kind, item) {
  if (!confirm('确认立即回收该环境？')) return
  try {
    const url = kind === 'demo' ? `/demos/${item.id}/recycle-env` : `/poc-projects/${item.id}/recycle-env`
    await api.post(url)
    toast.success('环境已回收')
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || '回收失败')
  }
}

// ── #157 数据脱敏预览 ──
const showMaskedModal = ref(false)
const maskedData = ref({})

async function openMaskedPreview() {
  if (!oppFilter.value) return
  try {
    const res = await api.get(`/opportunities/${oppFilter.value}/masked-preview`)
    maskedData.value = res.data?.data || {}
    showMaskedModal.value = true
  } catch (e) {
    toast.error('生成脱敏预览失败')
  }
}

// ── #161 方案 PPT 大纲 ──
const showPptModal = ref(false)
const pptSlides = ref([])

async function generatePPT(s) {
  try {
    const res = await api.post(`/solutions/${s.id}/ppt-outline`)
    pptSlides.value = res.data?.data?.slides || []
    showPptModal.value = true
  } catch (e) {
    toast.error(e.response?.data?.message || 'PPT 大纲生成失败')
  }
}

async function copyPptOutline() {
  const text = pptSlides.value.map((sl, i) => `第 ${i + 1} 页：${sl.title}\n${sl.bullets.map(b => '  - ' + b).join('\n')}`).join('\n\n')
  try {
    await navigator.clipboard.writeText(text)
    toast.success('大纲已复制到剪贴板')
  } catch (e) {
    toast.error('复制失败，请手动选择复制')
  }
}

// ── 方案 ──
const showSolModal = ref(false)
const solForm = reactive({ id: '', opportunityId: '', title: '', solutionType: 'overall', content: '', version: 'V1.0', coverageNote: '', changeText: '', changeReason: '', changeLog: [] })

function openSolutionModal(s) {
  Object.assign(solForm, {
    id: s?.id || '', opportunityId: s?.opportunityId || oppFilter.value || '', title: s?.title || '',
    solutionType: s?.solutionType || 'overall', content: s?.content || '', version: s?.version || 'V1.0',
    coverageNote: s?.coverageNote || '', changeText: '', changeReason: '', changeLog: s?.changeLog || []
  })
  showSolModal.value = true
}

async function saveSolution() {
  saving.value = true
  try {
    const payload = {
      opportunityId: solForm.opportunityId, title: solForm.title, solutionType: solForm.solutionType,
      content: solForm.content, version: solForm.version, coverageNote: solForm.coverageNote
    }
    if (solForm.id) {
      if (solForm.changeText) {
        payload.changeLog = [...solForm.changeLog, { version: solForm.version, change: solForm.changeText, reason: solForm.changeReason, changedAt: new Date().toISOString().slice(0, 10) }]
      }
      await dataStore.updateSolution(solForm.id, payload)
    } else {
      await dataStore.createSolution(payload)
    }
    toast.success('保存成功')
    showSolModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally { saving.value = false }
}

async function removeSolution(s) {
  if (!confirm(`删除方案「${s.title}」？`)) return
  try { await dataStore.deleteSolution(s.id); await loadTab() } catch (e) { toast.error('删除失败') }
}

async function sendSolution(s) {
  try {
    await dataStore.updateSolutionStatus(s.id, 'sent')
    toast.success('已标记为已发送客户')
    await loadTab()
  } catch (e) { toast.error('操作失败') }
}

const showReviewModal = ref(false)
const reviewTarget = ref(null)
const reviewForm = reactive({ conclusion: 'passed', comments: '' })

function openReviewModal(s) {
  reviewTarget.value = s
  reviewForm.conclusion = 'passed'
  reviewForm.comments = ''
  showReviewModal.value = true
}

async function submitReview() {
  saving.value = true
  try {
    await dataStore.reviewSolution(reviewTarget.value.id, { conclusion: reviewForm.conclusion, comments: reviewForm.comments })
    toast.success('评审已记录')
    showReviewModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || '评审失败')
  } finally { saving.value = false }
}

// ── 演示 ──
const showDemoModal = ref(false)
const demoForm = reactive({ id: '', opportunityId: '', title: '', demoType: 'first', environment: '', scriptOutline: '', rehearsed: false, rehearsalNote: '', scheduledAt: '', status: 'planned', effectRating: '', feedbacksText: '', followUp: '' })

function openDemoModal(d) {
  Object.assign(demoForm, {
    id: d?.id || '', opportunityId: d?.opportunityId || oppFilter.value || '', title: d?.title || '',
    demoType: d?.demoType || 'first', environment: d?.environment || '', scriptOutline: d?.scriptOutline || '',
    rehearsed: !!d?.rehearsed, rehearsalNote: d?.rehearsalNote || '', scheduledAt: d?.scheduledAt || '',
    status: d?.status || 'planned', effectRating: d?.effectRating || '',
    feedbacksText: (d?.feedbacks || []).map(f => `${f.dimension}|${f.score}|${f.comment || ''}`).join('\n'),
    followUp: d?.followUp || ''
  })
  showDemoModal.value = true
}

async function saveDemo() {
  saving.value = true
  try {
    const feedbacks = demoForm.feedbacksText.split('\n').map(line => {
      const [dimension, score, comment] = line.split('|').map(s => (s || '').trim())
      return dimension ? { dimension, score: Number(score) || 0, comment: comment || '' } : null
    }).filter(Boolean)
    const payload = {
      opportunityId: demoForm.opportunityId, title: demoForm.title, demoType: demoForm.demoType,
      environment: demoForm.environment, scriptOutline: demoForm.scriptOutline, rehearsed: demoForm.rehearsed,
      rehearsalNote: demoForm.rehearsalNote, scheduledAt: demoForm.scheduledAt, status: demoForm.status,
      effectRating: demoForm.effectRating, feedbacks, followUp: demoForm.followUp
    }
    if (demoForm.id) await dataStore.updateDemo(demoForm.id, payload)
    else await dataStore.createDemo(payload)
    toast.success('保存成功')
    showDemoModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally { saving.value = false }
}

async function removeDemo(d) {
  if (!confirm(`删除演示「${d.title}」？`)) return
  try { await dataStore.deleteDemo(d.id); await loadTab() } catch (e) { toast.error('删除失败') }
}

// ── POC ──
const showPocModal = ref(false)
const pocForm = reactive({ id: '', opportunityId: '', name: '', objective: '', scope: '', criteriaText: '', startDate: '', endDate: '', status: 'planned', planContent: '', reportContent: '', ownerName: '', laborCost: 0, envCost: 0, licenseCost: 0, travelCost: 0 })

function openPocModal(p) {
  Object.assign(pocForm, {
    id: p?.id || '', opportunityId: p?.opportunityId || oppFilter.value || '', name: p?.name || '',
    objective: p?.objective || '', scope: p?.scope || '',
    criteriaText: (p?.successCriteria || []).map(c => `${c.name}|${c.criterionType || ''}|${c.target || ''}|${c.actual || ''}|${c.passed}`).join('\n'),
    startDate: p?.startDate || '', endDate: p?.endDate || '', status: p?.status || 'planned',
    planContent: p?.planContent || '', reportContent: p?.reportContent || '', ownerName: p?.ownerName || '',
    laborCost: p?.laborCost || 0, envCost: p?.envCost || 0, licenseCost: p?.licenseCost || 0, travelCost: p?.travelCost || 0
  })
  showPocModal.value = true
}

function parseCriteria(text) {
  return text.split('\n').map(line => {
    const [name, criterionType, target, actual, passed] = line.split('|').map(s => (s || '').trim())
    return name ? { name, criterionType: criterionType || 'function', target: target || '', actual: actual || '', passed: passed === 'true' || passed === '1' } : null
  }).filter(Boolean)
}

async function savePoc() {
  saving.value = true
  try {
    const payload = {
      opportunityId: pocForm.opportunityId, name: pocForm.name, objective: pocForm.objective, scope: pocForm.scope,
      successCriteria: parseCriteria(pocForm.criteriaText), startDate: pocForm.startDate, endDate: pocForm.endDate,
      status: pocForm.status, planContent: pocForm.planContent, reportContent: pocForm.reportContent,
      ownerName: pocForm.ownerName, laborCost: Number(pocForm.laborCost) || 0, envCost: Number(pocForm.envCost) || 0,
      licenseCost: Number(pocForm.licenseCost) || 0, travelCost: Number(pocForm.travelCost) || 0
    }
    if (pocForm.id) await dataStore.updatePocProject(pocForm.id, payload)
    else await dataStore.createPocProject(payload)
    toast.success('保存成功')
    showPocModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally { saving.value = false }
}

async function removePoc(p) {
  if (!confirm(`删除 POC「${p.name}」及其问题记录？`)) return
  try { await dataStore.deletePocProject(p.id); if (pocDetail.value?.id === p.id) pocDetail.value = null; await loadTab() } catch (e) { toast.error('删除失败') }
}

async function openPocDetail(p) {
  pocDetail.value = p
  try { pocIssues.value = await dataStore.fetchPocIssues(p.id) || [] } catch (e) { pocIssues.value = [] }
}

const showConfirmModal = ref(false)
const confirmTarget = ref(null)
const confirmForm = reactive({ confirm: 'passed', nextIntent: '', note: '' })

function openConfirmModal(p) {
  confirmTarget.value = p
  Object.assign(confirmForm, { confirm: 'passed', nextIntent: '', note: '' })
  showConfirmModal.value = true
}

async function submitConfirm() {
  saving.value = true
  try {
    await dataStore.confirmPocProject(confirmTarget.value.id, { confirm: confirmForm.confirm, nextIntent: confirmForm.nextIntent, note: confirmForm.note })
    toast.success(confirmForm.confirm === 'passed' ? '客户确认通过，商机已推进到报价谈判' : '已记录客户确认不通过')
    showConfirmModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || '确认失败')
  } finally { saving.value = false }
}

const showIssueModal = ref(false)
const issueForm = reactive({ id: '', title: '', description: '', severity: 'normal', impactScope: '', workaround: '', assigneeName: '', resolution: '' })

function openIssueModal(iss) {
  Object.assign(issueForm, {
    id: iss?.id || '', title: iss?.title || '', description: iss?.description || '',
    severity: iss?.severity || 'normal', impactScope: iss?.impactScope || '', workaround: iss?.workaround || '',
    assigneeName: iss?.assigneeName || '', resolution: iss?.resolution || ''
  })
  showIssueModal.value = true
}

async function saveIssue() {
  if (!pocDetail.value) return
  saving.value = true
  try {
    const payload = {
      title: issueForm.title, description: issueForm.description, severity: issueForm.severity,
      impactScope: issueForm.impactScope, workaround: issueForm.workaround,
      assigneeName: issueForm.assigneeName, resolution: issueForm.resolution
    }
    if (issueForm.id) await dataStore.updatePocIssue(pocDetail.value.id, issueForm.id, payload)
    else await dataStore.createPocIssue(pocDetail.value.id, payload)
    toast.success('保存成功')
    showIssueModal.value = false
    pocIssues.value = await dataStore.fetchPocIssues(pocDetail.value.id) || []
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally { saving.value = false }
}

async function resolveIssue(iss) {
  try {
    await dataStore.updatePocIssue(pocDetail.value.id, iss.id, { status: 'resolved' })
    pocIssues.value = await dataStore.fetchPocIssues(pocDetail.value.id) || []
  } catch (e) { toast.error('操作失败') }
}

async function removeIssue(iss) {
  if (!confirm('删除该问题记录？')) return
  try {
    await dataStore.deletePocIssue(pocDetail.value.id, iss.id)
    pocIssues.value = await dataStore.fetchPocIssues(pocDetail.value.id) || []
  } catch (e) { toast.error('删除失败') }
}

// ── 技术交流 ──
const showExModal = ref(false)
const exForm = reactive({ id: '', opportunityId: '', exchangeType: 'meeting', topic: '', content: '', conclusions: '', concerns: '', actionItemsText: '', participants: '', exchangedAt: '' })

function openExchangeModal(ex) {
  Object.assign(exForm, {
    id: ex?.id || '', opportunityId: ex?.opportunityId || oppFilter.value || '', exchangeType: ex?.exchangeType || 'meeting',
    topic: ex?.topic || '', content: ex?.content || '', conclusions: ex?.conclusions || '', concerns: ex?.concerns || '',
    actionItemsText: (ex?.actionItems || []).map(a => `${a.action}|${a.owner || ''}|${a.due || ''}`).join('\n'),
    participants: ex?.participants || '', exchangedAt: ex?.exchangedAt || ''
  })
  showExModal.value = true
}

async function saveExchange() {
  saving.value = true
  try {
    const actionItems = exForm.actionItemsText.split('\n').map(line => {
      const [action, owner, due] = line.split('|').map(s => (s || '').trim())
      return action ? { action, owner: owner || '', due: due || '' } : null
    }).filter(Boolean)
    const payload = {
      opportunityId: exForm.opportunityId, exchangeType: exForm.exchangeType, topic: exForm.topic,
      content: exForm.content, conclusions: exForm.conclusions, concerns: exForm.concerns,
      actionItems, participants: exForm.participants, exchangedAt: exForm.exchangedAt
    }
    if (exForm.id) await dataStore.updateTechExchange(exForm.id, payload)
    else await dataStore.createTechExchange(payload)
    toast.success('保存成功')
    showExModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally { saving.value = false }
}

async function removeExchange(ex) {
  if (!confirm('删除该交流记录？')) return
  try { await dataStore.deleteTechExchange(ex.id); await loadTab() } catch (e) { toast.error('删除失败') }
}

// ── 技术答疑 ──
const showQModal = ref(false)
const qForm = reactive({ id: '', opportunityId: '', questionType: 'technical', question: '', answer: '', reference: '', source: 'exchange', assigneeName: '', dueDate: '', status: 'open' })

function openQuestionModal(q) {
  Object.assign(qForm, {
    id: q?.id || '', opportunityId: q?.opportunityId || oppFilter.value || '', questionType: q?.questionType || 'technical',
    question: q?.question || '', answer: q?.answer || '', reference: q?.reference || '',
    source: q?.source || 'exchange', assigneeName: q?.assigneeName || '', dueDate: q?.dueDate || '', status: q?.status || 'open'
  })
  showQModal.value = true
}

async function saveQuestion() {
  saving.value = true
  try {
    const payload = {
      opportunityId: qForm.opportunityId || undefined, questionType: qForm.questionType, question: qForm.question,
      answer: qForm.answer, reference: qForm.reference, source: qForm.source,
      assigneeName: qForm.assigneeName, dueDate: qForm.dueDate
    }
    if (qForm.id) await dataStore.updateTechQuestion(qForm.id, payload)
    else await dataStore.createTechQuestion(payload)
    toast.success('保存成功')
    showQModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally { saving.value = false }
}

async function removeQuestion(q) {
  if (!confirm('删除该问题？')) return
  try { await dataStore.deleteTechQuestion(q.id); await loadTab() } catch (e) { toast.error('删除失败') }
}
</script>

<style scoped>
.presales-tabs {
  display: flex;
  gap: 4px;
  border-bottom: 1px solid var(--border-light);
  margin-bottom: 20px;
  flex-wrap: wrap;
}
.presales-tab {
  padding: 10px 16px;
  border: none;
  background: transparent;
  font-size: 14px;
  color: var(--text-secondary);
  cursor: pointer;
  border-bottom: 2px solid transparent;
  display: flex;
  align-items: center;
  gap: 6px;
}
.presales-tab.active {
  color: var(--primary);
  border-bottom-color: var(--primary);
  font-weight: 600;
}
.tab-count {
  font-size: 11px;
  background: var(--surface, #f1f3f5);
  border-radius: 8px;
  padding: 1px 7px;
  color: var(--text-tertiary);
}
.presales-tab.active .tab-count {
  background: color-mix(in srgb, var(--primary) 12%, transparent);
  color: var(--primary);
}
.section-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}
.section-title {
  font-size: 15px;
  font-weight: 600;
  margin: 0;
}
.empty-cell {
  text-align: center;
  color: var(--text-tertiary);
  padding: 28px 0 !important;
}
.row-actions {
  white-space: nowrap;
  display: flex;
  gap: 2px;
}
.status-pill {
  display: inline-block;
  padding: 2px 10px;
  border-radius: 10px;
  font-size: 12px;
  background: var(--surface, #f1f3f5);
  color: var(--text-secondary);
}
.status-pill.st-completed, .status-pill.st-approved, .status-pill.st-passed, .status-pill.st-confirmed, .status-pill.st-resolved, .status-pill.st-answered, .status-pill.st-closed {
  background: color-mix(in srgb, var(--success, #2e7d32) 14%, transparent);
  color: var(--success, #2e7d32);
}
.status-pill.st-in_progress, .status-pill.st-reviewing, .status-pill.st-rehearsing, .status-pill.st-answered {
  background: color-mix(in srgb, var(--warning, #ed6c02) 14%, transparent);
  color: var(--warning, #ed6c02);
}
.status-pill.st-rejected, .status-pill.st-cancelled, .status-pill.st-expired {
  background: color-mix(in srgb, var(--danger, #d32f2f) 12%, transparent);
  color: var(--danger, #d32f2f);
}
.status-pill.st-sent, .status-pill.st-confirmed {
  background: color-mix(in srgb, var(--info, #0288d1) 14%, transparent);
  color: var(--info, #0288d1);
}
.status-pill.sev-blocking {
  background: color-mix(in srgb, var(--danger, #d32f2f) 16%, transparent);
  color: var(--danger, #d32f2f);
  font-weight: 600;
}
.status-pill.sev-serious {
  background: color-mix(in srgb, var(--warning, #ed6c02) 16%, transparent);
  color: var(--warning, #ed6c02);
}
.tag {
  display: inline-block;
  padding: 1px 8px;
  border-radius: 8px;
  font-size: 11px;
  background: var(--surface, #f1f3f5);
  color: var(--text-secondary);
  margin-right: 4px;
}
.text-dim {
  color: var(--text-tertiary);
  font-size: 12px;
}
.cell-ellipsis {
  max-width: 260px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.btn-sm {
  padding: 4px 10px;
  font-size: 12px;
}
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
  background: var(--bg-card, #fff);
  border-radius: 12px;
  width: 520px;
  max-width: 94vw;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.2);
}
.modal-wide {
  width: 680px;
}
.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 18px 22px 0;
}
.modal-header h3 {
  font-size: 16px;
  font-weight: 600;
  margin: 0;
}
.modal-body {
  padding: 16px 22px;
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding: 0 22px 18px;
}
.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.form-group {
  margin-bottom: 12px;
}
.review-item {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
  padding: 8px 10px;
  border: 1px solid var(--border-light);
  border-radius: 8px;
  margin-bottom: 6px;
  font-size: 13px;
}
.transcript-pre {
  white-space: pre-wrap;
  font-size: 13px;
  line-height: 1.7;
  background: var(--bg-subtle, #f8fafc);
  border-radius: 8px;
  padding: 12px;
  max-height: 420px;
  overflow-y: auto;
}
.ppt-slide {
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 12px 14px;
  margin-bottom: 10px;
}
.ppt-slide-no {
  font-size: 11px;
  color: var(--text-tertiary);
}
.ppt-slide-title {
  font-size: 15px;
  font-weight: 700;
  margin: 2px 0 6px;
}
.ppt-slide ul {
  margin: 0;
  padding-left: 20px;
  font-size: 13px;
  color: var(--text-secondary);
}
</style>
