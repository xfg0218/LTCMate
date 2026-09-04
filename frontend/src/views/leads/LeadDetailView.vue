<template>
  <div class="page-view" v-if="lead">
    <div class="page-header">
      <div>
        <router-link to="/leads" class="back-link">← 返回线索列表</router-link>
        <h1 class="page-title" style="margin-top:4px;">{{ lead.companyName }}</h1>
        <p class="page-subtitle">{{ lead.contactName }} · {{ lead.phone }}</p>
      </div>
      <div class="page-actions" v-if="lead.status !== 'converted' && lead.status !== 'closed'">
        <button class="btn btn-outline" @click="showScoreEdit = !showScoreEdit">评分</button>
        <button class="btn btn-outline" v-perm="'lead:edit'" :disabled="aiScoring" @click="runAIScore">{{ aiScoring ? 'AI 评分中…' : 'AI 评分' }}</button>
        <button v-if="lead.status === 'new'" class="btn btn-primary" @click="showAssign = true">分配</button>
        <button v-else class="btn btn-outline" @click="handleReclaim">回收</button>
        <button class="btn btn-primary" @click="showConvert = true">转化为客户</button>
      </div>
      <div class="page-actions" v-if="lead.status === 'converted'">
        <button v-if="lead.convertedCustId" class="btn btn-primary" @click="$router.push(`/customers/${lead.convertedCustId}`)">查看客户 →</button>
      </div>
    </div>

    <div class="detail-grid">
      <!-- Left Column -->
      <div class="detail-main">
        <!-- Status + Score Bar -->
        <div class="card" style="margin-bottom:16px;">
          <div class="status-score-row">
            <div>
              <span class="badge" :class="statusBadgeCls">{{ statusLabel }}</span>
              <span v-if="lead.grade" class="grade-badge" :class="'grade-' + lead.grade" style="margin-left:8px;">{{ gradeLabel }}</span>
            </div>
            <div class="score-display-lg">
              <span style="font-size:12px;color:var(--text-tertiary);">评分</span>
              <div style="display:flex;align-items:center;gap:8px;">
                <div class="score-bar-lg">
                  <div class="score-fill-lg" :style="{ width: lead.score + '%', background: scoreColor }"></div>
                </div>
                <span style="font-weight:700;font-size:18px;">{{ lead.score }}</span>
              </div>
            </div>
          </div>
          <!-- Quick score edit -->
          <div v-if="showScoreEdit" style="margin-top:12px;display:flex;gap:8px;align-items:center;">
            <input type="range" min="0" max="100" v-model.number="scoreValue" style="flex:1;" />
            <span style="font-weight:600;min-width:36px;">{{ scoreValue }}</span>
            <button class="btn btn-sm btn-primary" @click="updateScore">更新</button>
          </div>
          <!-- AI 评分结果 -->
          <div v-if="lead.aiScore" class="ai-score-box">
            <div style="display:flex;align-items:center;gap:8px;">
              <span class="badge badge-info">AI 评分 {{ lead.aiScore }}</span>
              <span v-if="lead.aiScoredAt" style="font-size:11px;color:var(--text-tertiary);">{{ lead.aiScoredAt.replace('T', ' ').slice(0, 16) }}</span>
            </div>
            <div v-if="lead.aiScoreReason" style="font-size:13px;color:var(--text-secondary);margin-top:6px;">{{ lead.aiScoreReason }}</div>
          </div>
        </div>

        <!-- Basic Info -->
        <div class="card" style="margin-bottom:16px;">
          <h3 class="card-title">基本信息</h3>
          <div class="info-grid">
            <div class="info-item"><span class="info-label">公司名称</span><span class="info-value">{{ lead.companyName }}</span></div>
            <div class="info-item"><span class="info-label">联系人</span><span class="info-value">{{ lead.contactName }}</span></div>
            <div class="info-item"><span class="info-label">电话</span><span class="info-value">{{ lead.phone }} <span v-if="lead.validated" style="color:#10b981;font-size:12px;">✓ 已验证</span></span></div>
            <div class="info-item"><span class="info-label">邮箱</span><span class="info-value">{{ lead.email || '—' }}</span></div>
            <div class="info-item"><span class="info-label">行业</span><span class="info-value">{{ lead.industry || '—' }}</span></div>
            <div class="info-item"><span class="info-label">规模</span><span class="info-value">{{ scaleLabel(lead.scale) }}</span></div>
            <div class="info-item"><span class="info-label">区域</span><span class="info-value">{{ lead.region || '—' }}</span></div>
            <div class="info-item"><span class="info-label">需求描述</span><span class="info-value">{{ lead.demand || '—' }}</span></div>
            <div class="info-item"><span class="info-label">负责人</span><span class="info-value">{{ lead.owner || '未分配' }}</span></div>
            <div class="info-item"><span class="info-label">下次跟进</span><span class="info-value">{{ lead.nextFollowUp || '—' }}</span></div>
            <div class="info-item" v-if="lead.closeReason"><span class="info-label">关闭原因</span><span class="info-value" style="color:#ef4444;">{{ lead.closeReason }}</span></div>
          </div>
        </div>

        <!-- Source Info -->
        <div class="card" style="margin-bottom:16px;">
          <h3 class="card-title">来源信息</h3>
          <div class="info-grid">
            <div class="info-item"><span class="info-label">一级来源</span><span class="info-value">{{ sourceCategoryLabel(lead.sourcePrimary) }}</span></div>
            <div class="info-item"><span class="info-label">二级来源</span><span class="info-value">{{ sourceOptionLabel(lead.sourcePrimary, lead.sourceSecondary) }}</span></div>
            <div class="info-item"><span class="info-label">具体活动</span><span class="info-value">{{ lead.sourceActivity || '—' }}</span></div>
            <div class="info-item" v-if="lead.utmSource"><span class="info-label">UTM Source</span><span class="info-value">{{ lead.utmSource }}</span></div>
            <div class="info-item" v-if="lead.utmMedium"><span class="info-label">UTM Medium</span><span class="info-value">{{ lead.utmMedium }}</span></div>
            <div class="info-item" v-if="lead.utmCampaign"><span class="info-label">UTM Campaign</span><span class="info-value">{{ lead.utmCampaign }}</span></div>
          </div>
        </div>

        <!-- 资格判定与交接（增量4 获客线 #40-44） -->
        <div class="card" style="margin-bottom:16px;">
          <h3 class="card-title">资格判定与交接</h3>
          <div style="display:flex;gap:8px;margin-bottom:12px;flex-wrap:wrap;">
            <span v-if="lead.mqlStatus === 'mql'" class="badge badge-info">MQL · {{ lead.mqlAt }}</span>
            <span v-else class="badge badge-default">未达 MQL</span>
            <span v-if="lead.sqlStatus === 'sql'" class="badge badge-success">SQL · {{ lead.sqlAt }}</span>
            <span v-else class="badge badge-default">未达 SQL</span>
          </div>
          <div v-if="lead.mqlStatus !== 'mql'" style="margin-bottom:12px;">
            <button class="btn btn-sm btn-outline" v-perm="'lead:edit'" @click="confirmMQL">人工确认 MQL</button>
            <span style="font-size:12px;color:var(--text-tertiary);margin-left:8px;">自动判定：评分≥60 + 有需求 + 已验证 + 行业完整</span>
          </div>
          <div style="border-top:1px solid var(--border-color);padding-top:12px;">
            <div style="font-weight:600;margin-bottom:8px;">BANT 确认（四项达标 → SQL）</div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">Budget 预算</label>
                <select class="form-input" v-model="bant.budget">
                  <option value="">请选择</option><option value="有">有</option><option value="无">无</option><option value="待确认">待确认</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">Authority 决策权</label>
                <select class="form-input" v-model="bant.authority">
                  <option value="">请选择</option><option value="决策者">决策者</option><option value="影响者">影响者</option><option value="使用者">使用者</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">Need 需求</label>
                <select class="form-input" v-model="bant.need">
                  <option value="">请选择</option><option value="明确">明确</option><option value="模糊">模糊</option><option value="无">无</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">Timeline 时间表</label>
                <select class="form-input" v-model="bant.timeline">
                  <option value="">请选择</option><option value="3月内">3月内</option><option value="6月内">6月内</option><option value="1年内">1年内</option><option value="无">无</option>
                </select>
              </div>
            </div>
            <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap;">
              <button class="btn btn-sm btn-primary" v-perm="'lead:edit'" @click="submitBant">提交 BANT</button>
              <button v-if="lead.mqlStatus === 'mql' && !pendingHandoff" class="btn btn-sm btn-outline" v-perm="'lead:edit'" @click="showHandoff = true">发起交接 →</button>
              <template v-if="pendingHandoff">
                <span class="badge badge-warning">交接单待确认（{{ pendingHandoff.toUserName }}）</span>
                <button class="btn btn-sm btn-primary" v-if="pendingHandoff.toUserId === currentUserId" @click="acceptHandoff">接收</button>
                <button class="btn btn-sm btn-outline" v-if="pendingHandoff.toUserId === currentUserId" @click="returnHandoff">退回</button>
                <template v-if="pendingHandoff.status === 'returned'">
                  <button class="btn btn-sm btn-outline" v-perm="'lead:edit'" @click="resolveHandoff('renurture')">审核：重新培育</button>
                  <button class="btn btn-sm btn-outline" v-perm="'lead:edit'" @click="resolveHandoff('close')">审核：关闭线索</button>
                </template>
              </template>
            </div>
          </div>
        </div>

        <!-- 行为时间线（#38） -->
        <div class="card" style="margin-bottom:16px;">
          <h3 class="card-title">行为时间线</h3>
          <div style="display:flex;gap:8px;margin-bottom:8px;flex-wrap:wrap;" v-perm="'lead:edit'">
            <select class="form-input" style="width:160px;" v-model="behaviorType">
              <option value="page_view">浏览官网</option>
              <option value="pricing_view">浏览定价页</option>
              <option value="download">下载资料</option>
              <option value="event_attend">参加活动</option>
              <option value="inquiry">主动咨询</option>
              <option value="email_open">打开邮件</option>
              <option value="email_click">点击邮件链接</option>
            </select>
            <input class="form-input" style="flex:1;min-width:160px;" v-model="behaviorDetail" placeholder="行为详情（可选）" />
            <button class="btn btn-sm btn-primary" @click="addBehavior">+ 记录行为</button>
          </div>
          <div v-if="!behaviors.length" style="color:var(--text-tertiary);font-size:13px;padding:8px 0;">暂无行为记录</div>
          <div v-for="b in behaviors" :key="b.id" class="timeline-item">
            <span class="badge badge-info" style="font-size:11px;">{{ behaviorLabel(b.type) }}</span>
            <span style="flex:1;font-size:13px;">{{ b.detail || '—' }}</span>
            <span v-if="b.points" style="color:#10b981;font-size:13px;font-weight:600;">+{{ b.points }}</span>
            <span style="color:var(--text-tertiary);font-size:12px;">{{ b.createdAt }}</span>
          </div>
        </div>

        <!-- 评分历史（#47） -->
        <div class="card" style="margin-bottom:16px;">
          <h3 class="card-title">评分历史</h3>
          <div v-if="!scoreHistory.length" style="color:var(--text-tertiary);font-size:13px;">暂无评分变更记录</div>
          <div v-for="h in scoreHistory" :key="h.id" class="timeline-item">
            <span style="font-weight:600;min-width:80px;">{{ h.oldScore }} → {{ h.newScore }}</span>
            <span style="flex:1;font-size:13px;color:var(--text-secondary);">{{ h.reason }}</span>
            <span style="color:var(--text-tertiary);font-size:12px;">{{ h.createdAt }}</span>
          </div>
        </div>

        <!-- Tags -->
        <div class="card" style="margin-bottom:16px;" v-if="lead.tags && lead.tags.length">
          <h3 class="card-title">标签</h3>
          <div class="tags-row">
            <span v-for="t in lead.tags" :key="t" class="tag-badge">{{ t }}</span>
            <button class="add-tag-btn" @click="showTagInput = !showTagInput">+ 添加</button>
          </div>
          <div v-if="showTagInput" style="margin-top:8px;display:flex;gap:8px;">
            <input class="form-input" v-model="newTag" placeholder="输入标签名" @keyup.enter="addTag" style="flex:1;" />
            <button class="btn btn-sm btn-primary" @click="addTag">添加</button>
          </div>
        </div>
      </div>

      <!-- Right Column -->
      <div class="detail-side">
        <!-- Conversion Info -->
        <div class="card" style="margin-bottom:16px;" v-if="lead.status === 'converted'">
          <h3 class="card-title">转化信息</h3>
          <div class="info-grid">
            <div class="info-item"><span class="info-label">转化客户</span>
              <router-link v-if="lead.convertedCustId" :to="`/customers/${lead.convertedCustId}`" class="table-link">
                {{ lead.convertedCustId }}
              </router-link>
            </div>
            <div class="info-item"><span class="info-label">转化时间</span><span class="info-value">{{ lead.convertedAt || '—' }}</span></div>
          </div>
        </div>

        <!-- Pool Info -->
        <div class="card" style="margin-bottom:16px;" v-if="lead.pooledAt || lead.claimedAt">
          <h3 class="card-title">公海信息</h3>
          <div class="info-grid">
            <div class="info-item" v-if="lead.pooledAt"><span class="info-label">回收时间</span><span class="info-value">{{ lead.pooledAt }}</span></div>
            <div class="info-item" v-if="lead.claimedAt"><span class="info-label">领取时间</span><span class="info-value">{{ lead.claimedAt }}</span></div>
            <div class="info-item"><span class="info-label">领取次数</span><span class="info-value">{{ lead.claimedCount || 0 }}</span></div>
          </div>
        </div>

        <!-- Verify / Clean / SLA -->
        <div class="card" style="margin-bottom:16px;">
          <h3 class="card-title">验证与时效</h3>
          <div class="info-grid">
            <div class="info-item">
              <span class="info-label">验证状态</span>
              <span class="info-value">
                <span v-if="lead.validated" style="color:#059669;">✓ 已验证（{{ verifyMethodLabel(lead.verifyMethod) }} · {{ lead.verifiedAt }}）</span>
                <span v-else style="color:#d97706;">⚠ 未验证</span>
                <button v-if="!lead.validated" class="btn btn-sm btn-outline" style="margin-left:8px;" @click="handleVerify">验证</button>
              </span>
            </div>
            <div class="info-item" v-if="lead.cleaningStatus && lead.cleaningStatus !== 'clean'">
              <span class="info-label">清洗状态</span>
              <span class="info-value">
                <span class="cleaning-badge" :class="'cleaning-' + lead.cleaningStatus">{{ cleaningLabel(lead.cleaningStatus) }}</span>
                <span v-if="lead.cleaningNotes" style="font-size:12px;color:var(--text-tertiary);margin-left:4px;">{{ lead.cleaningNotes }}</span>
              </span>
            </div>
            <div class="info-item">
              <span class="info-label">智能补全</span>
              <span class="info-value">
                <span v-if="lead.autoCompleted" style="color:#6366f1;">⚡ 已补全 ({{ lead.completedFields?.join('、') }})</span>
                <button v-else class="btn btn-sm btn-outline" @click="handleAutoComplete">⚡ 智能补全</button>
              </span>
            </div>
            <div class="info-item" v-if="lead.assignedAt">
              <span class="info-label">分配时间</span><span class="info-value">{{ lead.assignedAt }}</span>
            </div>
            <div class="info-item" v-if="lead.firstResponseAt">
              <span class="info-label">首次响应</span><span class="info-value">{{ lead.firstResponseAt }}</span>
            </div>
            <div class="info-item" v-if="lead.responseMinutes > 0">
              <span class="info-label">响应时长</span>
              <span class="info-value">
                <span :class="{ 'sla-over': lead.responseMinutes > 5 }">{{ lead.responseMinutes }} 分钟</span>
                <span v-if="lead.responseMinutes <= 5" style="color:#059669;font-size:12px;margin-left:4px;">✓ SLA达标</span>
                <span v-else style="color:#dc2626;font-size:12px;margin-left:4px;">⚠ SLA未达标</span>
              </span>
            </div>
          </div>
        </div>

        <!-- Timeline -->
        <div class="card">
          <h3 class="card-title">跟进记录</h3>
          <button class="btn btn-sm btn-outline" style="margin-bottom:12px;" @click="showFuForm = !showFuForm">+ 新建跟进</button>

          <!-- Add follow-up form -->
          <div v-if="showFuForm" class="fu-form">
            <div class="form-group">
              <label class="form-label">跟进方式</label>
              <select class="form-input" v-model="fuForm.type">
                <option value="call">电话</option>
                <option value="email">邮件</option>
                <option value="wechat">微信</option>
                <option value="visit">拜访</option>
                <option value="message">短信</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">跟进内容 *</label>
              <textarea class="form-input" v-model="fuForm.content" rows="2" placeholder="记录跟进内容..."></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">客户反馈</label>
              <input class="form-input" v-model="fuForm.feedback" placeholder="客户反馈" />
            </div>
            <div class="form-group">
              <label class="form-label">下一步计划</label>
              <input class="form-input" v-model="fuForm.nextStep" placeholder="下一步计划" />
            </div>
            <div style="display:flex;gap:8px;justify-content:flex-end;">
              <button class="btn btn-outline btn-sm" @click="showFuForm = false">取消</button>
              <button class="btn btn-primary btn-sm" @click="addFollowUp" :disabled="!fuForm.content">提交</button>
            </div>
          </div>

          <!-- Follow-up timeline -->
          <div v-if="lead.followUps && lead.followUps.length > 0" class="fu-timeline">
            <div v-for="fu in lead.followUps" :key="fu.id" class="fu-item">
              <div class="fu-marker" :class="'fu-' + fu.type"></div>
              <div class="fu-body">
                <div class="fu-header">
                  <span class="fu-type">{{ fuTypeLabel(fu.type) }}</span>
                  <span class="fu-date">{{ fu.date }}</span>
                </div>
                <div class="fu-content">{{ fu.content }}</div>
                <div v-if="fu.feedback" class="fu-feedback">💬 {{ fu.feedback }}</div>
                <div v-if="fu.nextStep" class="fu-next">→ {{ fu.nextStep }}</div>
              </div>
            </div>
          </div>
          <div v-else style="text-align:center;padding:20px;color:var(--text-tertiary);">暂无跟进记录</div>
        </div>
      </div>
    </div>

    <!-- Assign Modal -->
    <Teleport to="body">
      <div v-if="showAssign" class="modal-overlay" @click.self="showAssign = false">
        <div class="modal" style="width:400px;">
          <div class="modal-header">
            <h3>分配线索</h3>
            <button class="btn-ghost btn-icon" @click="showAssign = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin-bottom:16px;color:var(--text-secondary);">将「{{ lead.companyName }}」分配给：</p>
            <div class="form-group">
              <select class="form-input" v-model="assignUserId">
                <option value="">请选择负责人</option>
                <option v-for="u in salesUsers" :key="u.id" :value="u.id">{{ u.name }}</option>
              </select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showAssign = false">取消</button>
            <button class="btn btn-primary" @click="handleAssign" :disabled="!assignUserId">确认</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Convert Modal -->
    <Teleport to="body">
      <div v-if="showConvert" class="modal-overlay" @click.self="showConvert = false">
        <div class="modal" style="width:480px;">
          <div class="modal-header">
            <h3>转化为客户</h3>
            <button class="btn-ghost btn-icon" @click="showConvert = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin-bottom:16px;color:var(--text-secondary);">将线索「{{ lead.companyName }}」转化为正式客户</p>
            <div class="form-group">
              <label class="form-label">客户名称 *</label>
              <input class="form-input" v-model="convertForm.name" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">类型</label>
                <select class="form-input" v-model="convertForm.type">
                  <option value="enterprise">企业</option>
                  <option value="partner">合作伙伴</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">等级</label>
                <select class="form-input" v-model="convertForm.level">
                  <option value="A">A</option>
                  <option value="B">B</option>
                  <option value="C">C</option>
                </select>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showConvert = false">取消</button>
            <button class="btn btn-primary" @click="handleConvert" :disabled="!convertForm.name">确认转化</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Handoff Modal（MQL→SQL 交接） -->
    <Teleport to="body">
      <div v-if="showHandoff" class="modal-overlay" @click.self="showHandoff = false">
        <div class="modal" style="width:420px;">
          <div class="modal-header">
            <h3>发起 MQL→SQL 交接</h3>
            <button class="btn-ghost btn-icon" @click="showHandoff = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin-bottom:12px;color:var(--text-secondary);">将线索「{{ lead.companyName }}」交接给销售跟进（附培育历史快照）</p>
            <div class="form-group">
              <label class="form-label">接收销售 *</label>
              <select class="form-input" v-model="handoffUserId">
                <option value="">请选择</option>
                <option v-for="u in salesUsers" :key="u.id" :value="u.id">{{ u.name }}（{{ u.username }}）</option>
              </select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showHandoff = false">取消</button>
            <button class="btn btn-primary" @click="createHandoff" :disabled="!handoffUserId">确认交接</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>

  <div v-else-if="dataStore.loaded" style="text-align:center;padding:60px;">
    <p style="color:var(--text-tertiary);margin-bottom:12px;">线索不存在或已删除</p>
    <router-link to="/leads" class="btn btn-outline">← 返回线索列表</router-link>
  </div>

  <div v-else style="text-align:center;padding:60px;color:var(--text-tertiary);">加载中...</div>
</template>

<script setup>
import { ref, computed, onMounted, reactive } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useDataStore } from '@/stores/data'
import { api, useAppStore } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const route = useRoute()
const router = useRouter()
const dataStore = useDataStore()
const appStore = useAppStore()
const toast = useToast()

const currentUserId = computed(() => appStore.user?.id || '')

const showScoreEdit = ref(false)
const showFuForm = ref(false)
const showTagInput = ref(false)
const showAssign = ref(false)
const showConvert = ref(false)
const showHandoff = ref(false)
const scoreValue = ref(0)
const aiScoring = ref(false)
const newTag = ref('')
const assignUserId = ref('')
const handoffUserId = ref('')
const salesUsers = ref([])

// 增量4 获客线：资格判定 / 行为 / 评分历史 / 交接
const bant = reactive({ budget: '', authority: '', need: '', timeline: '' })
const behaviors = ref([])
const scoreHistory = ref([])
const handoffs = ref([])
const behaviorType = ref('page_view')
const behaviorDetail = ref('')
const pendingHandoff = computed(() =>
  handoffs.value.find((h) => h.status === 'pending' || h.status === 'returned') || null)

function behaviorLabel(t) {
  const map = {
    page_view: '浏览官网', pricing_view: '浏览定价页', download: '下载资料',
    event_attend: '参加活动', inquiry: '主动咨询', email_open: '打开邮件', email_click: '点击邮件链接'
  }
  return map[t] || t
}

async function loadMarketingData() {
  const id = route.params.id
  const [b, s, h] = await Promise.all([
    api.get(`/leads/${id}/behaviors`).catch(() => null),
    api.get(`/leads/${id}/score-history`).catch(() => null),
    api.get(`/lead-handoffs?leadId=${id}`).catch(() => null)
  ])
  behaviors.value = b?.data?.data || []
  scoreHistory.value = s?.data?.data || []
  handoffs.value = h?.data?.data || []
  if (lead.value?.bant) Object.assign(bant, lead.value.bant)
}

async function confirmMQL() {
  try {
    await api.post(`/leads/${lead.value.id}/mql/confirm`)
    toast.success('已确认 MQL')
    await dataStore.fetchLeads()
    await loadMarketingData()
  } catch (e) {
    toast.error(e.response?.data?.message || '操作失败')
  }
}

async function submitBant() {
  try {
    const res = await api.post(`/leads/${lead.value.id}/bant`, { ...bant })
    const qualified = res.data?.data?.qualified
    toast.success(qualified ? 'BANT 达标，已标记 SQL' : 'BANT 已记录（未达标）')
    await dataStore.fetchLeads()
    await loadMarketingData()
  } catch (e) {
    toast.error(e.response?.data?.message || '提交失败')
  }
}

async function addBehavior() {
  try {
    await api.post(`/leads/${lead.value.id}/behaviors`, { type: behaviorType.value, detail: behaviorDetail.value })
    behaviorDetail.value = ''
    toast.success('行为已记录')
    await dataStore.fetchLeads()
    await loadMarketingData()
  } catch (e) {
    toast.error(e.response?.data?.message || '记录失败')
  }
}

async function createHandoff() {
  try {
    await api.post(`/leads/${lead.value.id}/handoff`, { toUserId: handoffUserId.value })
    toast.success('交接单已发起，等待销售确认')
    showHandoff.value = false
    await loadMarketingData()
  } catch (e) {
    toast.error(e.response?.data?.message || '发起失败')
  }
}

async function acceptHandoff() {
  await api.post(`/lead-handoffs/${pendingHandoff.value.id}/accept`)
  toast.success('已接收交接线索')
  await dataStore.fetchLeads()
  await loadMarketingData()
}

async function returnHandoff() {
  const reason = prompt('请填写退回原因（必填）')
  if (!reason) return
  try {
    await api.post(`/lead-handoffs/${pendingHandoff.value.id}/return`, { reason })
    toast.success('已退回，等待市场审核')
    await loadMarketingData()
  } catch (e) {
    toast.error(e.response?.data?.message || '退回失败')
  }
}

async function resolveHandoff(action) {
  try {
    await api.post(`/lead-handoffs/${pendingHandoff.value.id}/resolve`, { action })
    toast.success(action === 'renurture' ? '已重新纳入培育' : '线索已关闭')
    await dataStore.fetchLeads()
    await loadMarketingData()
  } catch (e) {
    toast.error(e.response?.data?.message || '审核失败')
  }
}

const fuForm = reactive({
  type: 'call', content: '', feedback: '', nextStep: ''
})
const convertForm = reactive({
  name: '', type: 'enterprise', level: 'A', industry: ''
})

const lead = computed(() => {
  const id = route.params.id
  return dataStore.leads.find(l => l.id === id) || null
})

onMounted(async () => {
  if (!dataStore.loaded) {
    try { await dataStore.fetchAll() } catch (e) { toast.error('加载失败') }
  } else {
    await dataStore.fetchLeads()
  }
  try {
    const res = await api.get('/users/lookup')
    salesUsers.value = res.data?.data || []
  } catch (e) { /* non-critical */ }
  scoreValue.value = lead.value?.score || 0
  if (lead.value) {
    convertForm.name = lead.value.companyName
    convertForm.industry = lead.value.industry || ''
  }
  try { await loadMarketingData() } catch (e) { /* non-critical */ }
})

const statusLabel = computed(() => {
  const map = { new: '新建', assigned: '已分配', following: '跟进中', converted: '已转化', closed: '已关闭' }
  return map[lead.value?.status] || lead.value?.status
})

const statusBadgeCls = computed(() => {
  const map = { new: 'badge-info', assigned: 'badge-neutral', following: 'badge-warning', converted: 'badge-success', closed: 'badge-danger' }
  return map[lead.value?.status] || ''
})

const gradeLabel = computed(() => {
  const map = { hot: '热线索', warm: '温线索', cold: '冷线索' }
  return map[lead.value?.grade] || lead.value?.grade
})

const scoreColor = computed(() => {
  const s = lead.value?.score || 0
  if (s >= 80) return '#10b981'
  if (s >= 50) return '#f59e0b'
  return '#ef4444'
})

function scaleLabel(s) {
  const map = { large: '大型', medium: '中型', small: '小型' }
  return map[s] || s || '—'
}

function sourceCategoryLabel(key) {
  const cat = dataStore.leadSources.find(s => s.key === key)
  return cat ? cat.label : key || '—'
}

function sourceOptionLabel(primary, secondary) {
  const cat = dataStore.leadSources.find(s => s.key === primary)
  if (!cat) return secondary || '—'
  const opt = cat.children.find(c => c.key === secondary)
  return opt ? opt.label : secondary || '—'
}

function fuTypeLabel(type) {
  const map = { call: '电话', email: '邮件', wechat: '微信', visit: '拜访', message: '短信' }
  return map[type] || type
}

async function updateScore() {
  try {
    await dataStore.scoreLead(lead.value.id, scoreValue.value)
    toast.success('评分已更新')
    showScoreEdit.value = false
  } catch (e) {
    toast.error('更新失败')
  }
}

async function runAIScore() {
  aiScoring.value = true
  try {
    const res = await api.post(`/leads/${lead.value.id}/ai-score`)
    const d = res.data?.data || {}
    toast.success(`AI 评分完成：${d.aiScore ?? '-'} 分`)
    await dataStore.fetchLeads()
  } catch (e) {
    toast.error(e.response?.data?.message || 'AI 评分失败')
  } finally {
    aiScoring.value = false
  }
}

async function addTag() {
  if (!newTag.value.trim()) return
  const tags = [...(lead.value.tags || []), newTag.value.trim()]
  try {
    await dataStore.updateLead(lead.value.id, { tags })
    newTag.value = ''
    showTagInput.value = false
    toast.success('标签已添加')
  } catch (e) {
    toast.error('添加失败')
  }
}

async function addFollowUp() {
  if (!fuForm.content) return
  try {
    await dataStore.createLeadFollowUp(lead.value.id, { ...fuForm })
    fuForm.content = ''; fuForm.feedback = ''; fuForm.nextStep = ''
    showFuForm.value = false
    toast.success('跟进记录已添加')
  } catch (e) {
    toast.error('添加失败')
  }
}

async function handleAssign() {
  const user = salesUsers.value.find(u => u.id === assignUserId.value)
  if (!user) return
  try {
    await dataStore.assignLead(lead.value.id, user.id, user.name)
    toast.success('线索分配成功')
    showAssign.value = false
  } catch (e) {
    toast.error('分配失败')
  }
}

async function handleReclaim() {
  if (!confirm('确定要将该线索回收至公海吗？')) return
  try {
    await dataStore.reclaimLead(lead.value.id)
    toast.success('已回收至公海')
  } catch (e) {
    toast.error('回收失败')
  }
}

async function handleConvert() {
  if (!convertForm.name) return
  try {
    const result = await dataStore.convertLead(lead.value.id, { ...convertForm })
    toast.success('线索已成功转化为客户')
    showConvert.value = false
    if (result.customer?.id) {
      router.push(`/customers/${result.customer.id}`)
    }
  } catch (e) {
    toast.error('转化失败')
  }
}

// ── Verify / Clean / Autocomplete ──
async function handleVerify() {
  try {
    await dataStore.verifyLead(lead.value.id, 'phone')
    toast.success('线索已验证')
  } catch (e) { toast.error('验证失败') }
}

async function handleAutoComplete() {
  try {
    const res = await dataStore.autoCompleteLead(lead.value.id)
    toast.success(`已补全：${res.completedFields?.join('、')}`)
  } catch (e) { toast.error('补全失败') }
}

function cleaningLabel(status) {
  const m = { needs_cleaning: '待清洗', invalid_phone: '无效号码', wrong_industry: '非目标行业', no_demand: '无需求', duplicate: '重复' }
  return m[status] || status
}
function verifyMethodLabel(method) {
  const m = { phone: '电话验证', sms: '短信验证', email: '邮箱验证' }
  return m[method] || method
}
</script>

<style scoped>
.detail-grid {
  display: grid; grid-template-columns: 1fr 360px; gap: 16px; align-items: start;
}
@media (max-width: 900px) {
  .detail-grid { grid-template-columns: 1fr; }
}

.card {
  background: var(--bg-card, #fff); border-radius: 10px;
  padding: 20px; border: 1px solid var(--border-color, #e5e7eb);
}
.card-title {
  font-size: 14px; font-weight: 600; margin: 0 0 12px;
  color: var(--text-primary);
}

.status-score-row {
  display: flex; justify-content: space-between; align-items: center;
  flex-wrap: wrap; gap: 12px;
}
.score-display-lg { display: flex; flex-direction: column; align-items: flex-end; gap: 4px; }
.score-bar-lg { width: 120px; height: 6px; border-radius: 3px; background: var(--bg-secondary); overflow: hidden; }
.score-fill-lg { height: 100%; border-radius: 3px; transition: width .3s; }

.info-grid {
  display: grid; grid-template-columns: 1fr 1fr; gap: 8px 24px;
}
.info-item {
  display: flex; flex-direction: column; gap: 2px;
  padding: 6px 0; border-bottom: 1px solid var(--border-color, #f3f4f6);
}
.info-label {
  font-size: 12px; color: var(--text-tertiary); text-transform: uppercase; letter-spacing: .5px;
}
.info-value { font-size: 14px; color: var(--text-primary); word-break: break-all; }

.tags-row { display: flex; flex-wrap: wrap; gap: 6px; align-items: center; }
.tag-badge {
  font-size: 12px; padding: 3px 10px; border-radius: 12px;
  background: #ede9fe; color: #7c3aed;
}
.add-tag-btn {
  font-size: 12px; padding: 3px 10px;
  background: none; border: 1px dashed var(--border-color); border-radius: 12px;
  cursor: pointer; color: var(--text-tertiary);
}

.fu-form {
  background: var(--bg-secondary, #f9fafb); border-radius: 8px;
  padding: 12px; margin-bottom: 12px;
}
.fu-timeline { position: relative; padding-left: 24px; }
.fu-timeline::before {
  content: ''; position: absolute; left: 7px; top: 0; bottom: 0;
  width: 2px; background: var(--border-color);
}
.fu-item { position: relative; margin-bottom: 16px; }
.fu-marker {
  position: absolute; left: -24px; top: 4px;
  width: 16px; height: 16px; border-radius: 50%;
  border: 2px solid var(--bg-card); z-index: 1;
}
.fu-call { background: #3b82f6; }
.fu-email { background: #8b5cf6; }
.fu-wechat { background: #10b981; }
.fu-visit { background: #f59e0b; }
.fu-message { background: #06b6d4; }
.fu-body { padding-left: 8px; }
.fu-header { display: flex; justify-content: space-between; margin-bottom: 4px; }
.fu-type { font-size: 12px; font-weight: 600; color: #3b82f6; }
.fu-date { font-size: 12px; color: var(--text-tertiary); }
.fu-content { font-size: 14px; color: var(--text-primary); line-height: 1.5; }
.fu-feedback { font-size: 13px; color: var(--text-secondary); margin-top: 4px; font-style: italic; }
.fu-next { font-size: 12px; color: #3b82f6; margin-top: 4px; }

.grade-badge {
  font-size: 12px; padding: 2px 8px; border-radius: 4px;
}
.grade-hot { background: #fef2f2; color: #dc2626; }
.grade-warm { background: #fffbeb; color: #d97706; }
.grade-cold { background: #f3f4f6; color: #6b7280; }
.ai-score-box { margin-top: 12px; padding: 10px 12px; border-radius: 8px; background: var(--bg-secondary); }

.back-link { font-size: 13px; color: #3b82f6; text-decoration: none; }

/* Modals */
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

.cleaning-badge {
  display: inline-block; padding: 2px 8px; border-radius: 10px; font-size: 11px; font-weight: 500;
}
.cleaning-needs_cleaning { background: #fef3c7; color: #92400e; }
.cleaning-invalid_phone { background: #fee2e2; color: #991b1b; }
.cleaning-wrong_industry { background: #fef3c7; color: #92400e; }
.cleaning-no_demand { background: #e5e7eb; color: #374151; }
.cleaning-duplicate { background: #fee2e2; color: #991b1b; }
.sla-over { color: #dc2626; font-weight: 500; }

.timeline-item {
  display: flex; align-items: center; gap: 10px;
  padding: 8px 0; border-bottom: 1px dashed var(--border-color);
}
.timeline-item:last-child { border-bottom: none; }
</style>
