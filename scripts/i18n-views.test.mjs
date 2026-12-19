import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import zh from '../frontend/src/locales/zh-CN.js'
import en from '../frontend/src/locales/en-US.js'
import { scanVue, selectViews } from './i18n-view-scanner.mjs'

const root = path.resolve(import.meta.dirname, '..')
const viewsRoot = path.join(root, 'frontend/src/views')
const allViews = fs.readdirSync(viewsRoot, { recursive: true }).filter(file => file.endsWith('.vue'))
// Full coverage is now the default (I18N_ALL_VIEWS=1 remains compatible).
// Target one/more files or directories: I18N_VIEWS=marketing/,mobile/MobileHomeView.vue
// Node's --test-name-pattern also remains available.
const views = selectViews(allViews, process.env.I18N_VIEWS)

function allow(view, nodeType, source, text, count, reason) {
  return { view, nodeType, source, text, count, reason }
}

// Only reviewed write defaults / enum keys are listed, never display strings.
// Verbatim AST anchors intentionally fail closed on source changes. Each count
// is checked on every scan of its view, including targeted runs. Do not replace
// this with a global string allowlist or auto-refresh counts from current source.
const persistenceExceptions = [
  // Channel is submitted by saveDownload; the option label is translated separately.
  ...[
    ['VariableDeclarator', "downloadForm = reactive({ companyName: '', contactName: '', phone: '', email: '', sourceChannel: '官网' })"],
    ['CallExpression', "Object.assign(downloadForm, { companyName: '', contactName: '', phone: '', email: '', sourceChannel: '官网' })"],
  ].map(([type, source]) => allow('marketing/ContentMarketingView.vue', type, source, '官网', 1,
    '下载登记 API 的渠道默认值；列表显示仍需独立的双语映射。')),

  // Category is stored in the email-template payload, not a translated UI label.
  allow('marketing/EdmView.vue', 'VariableDeclarator',
    "templateForm = reactive({ name: '', category: '培育', subject: '', content: '' })", '培育', 1,
    '邮件模板分类的持久化默认值；不能因切换语言而改变提交内容。'),
  allow('marketing/EdmView.vue', 'CallExpression',
    "Object.assign(templateForm, tpl ? { name: tpl.name, category: tpl.category || '培育', subject: tpl.subject, content: tpl.content } : { name: '', category: '培育', subject: '', content: '' })", '培育', 2,
    '编辑/新建邮件模板的分类默认值；列表分类显示需另行映射。'),

  // Scene is the outbound script's stored business enum.
  allow('marketing/OutboundView.vue', 'VariableDeclarator',
    "scriptForm = reactive({ name: '', scene: '首呼', content: '' })", '首呼', 1,
    '外呼话术场景的持久化默认值。'),
  allow('marketing/OutboundView.vue', 'CallExpression',
    "Object.assign(scriptForm, s ? { name: s.name, scene: s.scene || '首呼', content: s.content } : { name: '', scene: '首呼', content: '' })", '首呼', 2,
    '编辑/新建外呼话术的场景默认值；卡片显示需另行映射。'),

  // Units are submitted unchanged in the products API payload.
  allow('products/ProductListView.vue', 'VariableDeclarator', `form = ref({
  productCode: '', name: '', description: '', category: 'product',
  subCategory: '', unit: '套', unitPrice: 0, costPrice: 0,
  status: 'active', minOrderQty: 1, leadTime: 0, tags: []
})`, '套', 1, '产品单位的持久化默认值，不是表头或占位提示。'),
  allow('products/ProductListView.vue', 'AssignmentExpression',
    "form.value = { productCode: '', name: '', description: '', category: 'product', subCategory: '', unit: '套', unitPrice: 0, costPrice: 0, status: 'active', minOrderQty: 1, leadTime: 0, tags: [] }", '套', 1,
    '新建产品表单重置时保持产品 API 单位值。'),

  // The actual node field is nodes[].name (not nodeName). These seed a new record.
  ...['报价审批（新折扣档位）', '折扣权限矩阵新增档位：请按实际毛利阈值与审批人调整', '销售总监审批'].map(text =>
    allow('admin/ApprovalFlowAdminView.vue', 'CallExpression', `dataStore.createApprovalFlow({
      name: '报价审批（新折扣档位）',
      code: \`quotation_approve_tier_\${Date.now()}\`,
      resourceType: 'quotation',
      description: '折扣权限矩阵新增档位：请按实际毛利阈值与审批人调整',
      priority: 50,
      condition: 'profitRate < 15',
      isActive: false,
      nodes: [{ key: 'director', name: '销售总监审批', approverType: 'role', approverIds: [], approverRole: 'role-director', mode: 'any', allowDelegate: true, condition: '', sort: 1 }],
    })`, text, 1, '创建审批流及节点的默认业务记录，后续可由用户编辑；不豁免页面标签。')),

  // Editable titles become createActionTask / retention-plans payload fields.
  ...[
    'retainForm.title = `客户挽留：${c.name}`',
    "retentionForm.planName = c ? `客户挽留：${c.name}` : ''",
  ].map(source => allow('customers/CustomerListView.vue', 'AssignmentExpression', source, '客户挽留：', 1,
    '客户挽留任务/计划的可编辑持久化标题前缀，不是提示或通知文案。')),

  // Follow-up API enum values stay Chinese; followTypeLabel handles their display.
  allow('opportunities/OpportunityDetailView.vue', 'VariableDeclarator',
    "fuForm = reactive({ followType: '电话', content: '', nextAction: '', sentiment: 'neutral' })", '电话', 1,
    '跟进记录持久化类型的默认值。'),
  ...[
    "Object.assign(fuForm, { followType: fu.followType||'电话', content: fu.content||'', nextAction: fu.nextAction||'', sentiment: fu.sentiment||'neutral' })",
    "Object.assign(fuForm, { followType: '电话', content: '', nextAction: '', sentiment: 'neutral' })",
  ].map(source => allow('opportunities/OpportunityDetailView.vue', 'CallExpression', source, '电话', 1,
    '编辑/新建跟进记录时保持 API 枚举，不改变保存值。')),
  ...[['电话', 'Phone'], ['邮件', 'Email'], ['微信', 'Wechat'], ['拜访', 'Visit']].map(([text, key]) =>
    allow('opportunities/OpportunityDetailView.vue', 'ObjectProperty',
      `'${text}': t('opportunity.detail.followType${key}')`, text, 1,
      '仅为跟进类型翻译映射的业务键；属性值必须保持翻译调用。')),
  allow('opportunities/OpportunityDetailView.vue', 'CallExpression',
    "api.post(`/sign-records/${sr.id}/complete`, { signerName: '客户方代表' })", '客户方代表', 1,
    '签署完成接口的默认签署人业务数据，不是 toast 或显示标签。'),

  // Performance region values are persisted, and each option has a localized label.
  ...[['华东', 'east'], ['华南', 'south'], ['华北', 'north'], ['华中', 'central'], ['西南', 'southwest'], ['西北', 'northwest'], ['东北', 'northeast']].map(([text, key]) =>
    allow('bids/PerformanceListView.vue', 'ObjectExpression',
      `{ value: '${text}', label: t('bid.region_${key}') }`, text, 1,
      '业绩记录及筛选参数的既有地区值；显示使用独立翻译 label。')),
]

// This runs even with I18N_VIEWS targeting: deleted/renamed files must not leave
// dead whitelist entries. Counts for unselected existing views are not evaluated.
test('persistence exception files still exist', () => {
  for (const entry of persistenceExceptions) assert.ok(allViews.includes(entry.view), `Stale persistence exception file: ${entry.view}`)
})

for (const view of views) {
  test(`${view}: no hard-coded Chinese display text`, () => {
    const result = scanVue(fs.readFileSync(path.join(viewsRoot, view), 'utf8'), {
      view, locales: { zh, en }, exceptions: persistenceExceptions,
    })
    const failures = [
      ...result.hits.map(hit => `${view}:${hit.line} [${hit.kind}] ${hit.text}`),
      ...result.staleExceptions,
    ]
    assert.deepEqual(failures, [], `${view}: hard-coded display text or stale exceptions:\n${failures.join('\n')}`)
  })
}
