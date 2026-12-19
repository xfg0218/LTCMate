import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'
import test from 'node:test'
import zh from '../frontend/src/locales/zh-CN.js'
import en from '../frontend/src/locales/en-US.js'

const root = path.resolve(import.meta.dirname, '..')
const require = createRequire(path.join(root, 'frontend/package.json'))
const vue = require('vue')
const { createI18n } = require('vue-i18n')
const { parse: parseSfc } = require('@vue/compiler-sfc')
const { parse } = require('@babel/parser')
const detailFile = 'views/opportunities/OpportunityDetailView.vue'
const reviewFile = 'views/opportunities/OpportunityReviewView.vue'
const read = file => fs.readFileSync(path.join(root, 'frontend/src', file), 'utf8')

// Execute the original setup/composable body with isolated external dependencies.
// Vue reactivity and vue-i18n are real; mounting and network effects are stubbed.
function execute(file, dependencies) {
  const source = file.endsWith('.vue') ? parseSfc(read(file)).descriptor.scriptSetup.content : read(file)
  const body = parse(source, { sourceType: 'module' }).program.body
  const names = []
  const code = body.filter(node => node.type !== 'ImportDeclaration').map(node => {
    const declaration = node.type === 'ExportNamedDeclaration' ? node.declaration : node
    if (declaration.type === 'VariableDeclaration') {
      for (const item of declaration.declarations) if (item.id.type === 'Identifier') names.push(item.id.name)
    } else if (declaration.type === 'FunctionDeclaration') names.push(declaration.id.name)
    return source.slice(declaration.start, declaration.end)
  }).join('\n')
  return new Function(...Object.keys(dependencies), `${code}\nreturn { ${names.join(', ')} }`)(...Object.values(dependencies))
}

function setup(file = detailFile) {
  const i18n = createI18n({ legacy: false, locale: 'zh-CN', messages: { 'zh-CN': zh, 'en-US': en } }).global
  const store = vue.reactive({ opportunityStages: [], opportunities: [], contracts: [], quotations: [] })
  const messages = [], requests = [], confirmations = []
  let fail = false
  const request = async (url, payload) => {
    requests.push({ url, payload })
    if (fail) throw new Error('Network failure')
    return { data: { data: [] } }
  }
  store._unwrap = response => response.data.data
  const dependencies = {
    ...vue, useI18n: () => i18n, useDataStore: () => store,
    useRoute: () => ({ params: { id: 'opp-1' } }), useRouter: () => ({}),
    useToast: () => ({ error: value => messages.push(value), success: value => messages.push(value) }),
    api: { get: request, post: request, put: request, delete: request },
    confirm: value => { confirmations.push(value); return true },
    onMounted: () => {}, watch: () => {},
  }
  dependencies.useOpportunityStages = execute('composables/useOpportunityStages.js', dependencies).useOpportunityStages
  const state = execute(file, dependencies)
  return { state, i18n, store, messages, requests, confirmations, failRequests: () => { fail = true }, stages: dependencies.useOpportunityStages() }
}

test('built-in stage labels and tooltip descriptions react to locale changes', () => {
  const { stages, i18n } = setup()
  const before = stages.stages.value.map(({ label, stdLabel, ...metadata }) => metadata)
  assert.equal(stages.getStageLabel('discovery'), '发现')
  i18n.locale.value = 'en-US'
  assert.equal(stages.getStageLabel('discovery'), 'Discovery')
  for (const stage of stages.stages.value) {
    assert.equal(stage.label, en.opportunity[`stage_${stage.key}`])
    assert.ok(!/\p{Script=Han}/u.test(stage.stdLabel), stage.stdLabel)
  }
  assert.deepEqual(stages.stages.value.map(({ label, stdLabel, ...metadata }) => metadata), before)
  assert.equal(stages.activeStages.value.length, 4)
  assert.equal(stages.terminalStages.value.length, 2)
  assert.equal(stages.canTransition('closed_won', 'discovery'), false)
  assert.equal(stages.canTransition('discovery', 'qualification'), true)
  assert.equal(stages.getStageLabel('unknown-stage'), 'unknown-stage')
})

test('API stage labels remain user data, including customized built-in stages', () => {
  const { stages, store, i18n } = setup()
  store.opportunityStages = [{ key: 'discovery', label: '客户自定义发现', stdLabel: '用户说明', probability: 31, isTerminal: false }]
  for (const locale of ['zh-CN', 'en-US']) {
    i18n.locale.value = locale
    assert.equal(stages.stages.value, store.opportunityStages)
    assert.equal(stages.getStageLabel('discovery'), '客户自定义发现')
    assert.equal(stages.getStage('discovery').stdLabel, '用户说明')
  }
})

test('detail tabs and resource options update without recreating the view', () => {
  const { state, i18n } = setup()
  assert.equal(state.tabGroups.value[0].items[0].label, zh.opportunity.tabs.overview)
  assert.equal(state.resTypeLabel('presales'), zh.opportunity.detail.resTypePresales)
  i18n.locale.value = 'en-US'
  assert.equal(state.tabGroups.value[0].items[0].label, en.opportunity.tabs.overview)
  assert.equal(state.resTypeLabel('presales'), en.opportunity.detail.resTypePresales)
  assert.equal(state.resTypeLabel('custom-resource'), 'custom-resource')
})

test('detail renders localized enum labels while keeping API values unchanged', () => {
  const { state, i18n } = setup()
  const source = read(detailFile)
  for (const [helper, expression] of [['followTypeLabel', 'fu.followType'], ['taskTypeLabel', 'task.taskType'], ['workTypeLabel', 'wh.workType'], ['negTypeLabel', 'neg.concessionType']]) {
    assert.ok(source.includes(`${helper}(${expression})`), `${expression} must use a display label`)
    assert.equal(typeof state[helper], 'function')
    assert.equal(state[helper]('custom-value'), 'custom-value')
  }
  for (const [locale, messages] of [['zh-CN', zh], ['en-US', en]]) {
    i18n.locale.value = locale
    for (const [value, key] of [['电话', 'Phone'], ['邮件', 'Email'], ['微信', 'Wechat'], ['拜访', 'Visit']]) {
      assert.equal(state.followTypeLabel(value), messages.opportunity.detail[`followType${key}`])
    }
    assert.equal(state.taskTypeLabel('solution'), messages.opportunity.detail.taskTypeSolution)
    assert.equal(state.workTypeLabel('meeting'), messages.opportunity.detail.workTypeMeeting)
    assert.equal(state.negTypeLabel('price'), messages.opportunity.detail.negTypePrice)
    state.openFollowUp()
    assert.equal(state.fuForm.followType, '电话')
    assert.equal(state.psTaskForm.taskType, 'solution')
    assert.equal(state.whForm.workType, 'solution')
    assert.equal(state.negForm.concessionType, 'price')
  }
  assert.ok(source.includes("signerName: '客户方代表'"))
})

test('detail stage flow and history preserve customized stage names', () => {
  const source = read(detailFile)
  for (const expression of ['s.key', 'h.from', 'h.to', 'next.key']) {
    assert.ok(source.includes(`getStageLabel(${expression})`), expression)
  }
})

test('review amounts preserve ten-thousand CNY scaling across languages', () => {
  const { state, i18n } = setup(reviewFile)
  const amount = vue.computed(() => state.formatAmount(12500))
  assert.equal(amount.value, '1.3万')
  assert.equal(state.formatAmount(0), '0')
  assert.equal(state.formatAmount(999), '999')
  i18n.locale.value = 'en-US'
  assert.equal(amount.value, '1.3 × 10,000')
})

test('review validation, success toasts and confirmation use the current locale', async () => {
  const { state, i18n, messages, requests, confirmations } = setup(reviewFile)
  await state.submitForm()
  assert.equal(messages.pop(), '请填写评审会主题')
  i18n.locale.value = 'en-US'
  await state.submitForm()
  assert.equal(messages.pop(), 'Please enter a review title')
  state.form.value.title = '客户评审'
  await state.submitForm()
  assert.equal(messages.pop(), 'Created successfully')
  assert.equal(requests[0].payload.status, 'draft')
  state.modal.value.isEdit = true
  await state.submitForm()
  assert.equal(messages.pop(), 'Updated successfully')
  await state.deleteReview({ id: 'review-1', title: '客户评审' })
  assert.equal(confirmations.pop(), 'Delete review "客户评审"?')
  assert.equal(messages.pop(), 'Deleted successfully')
  await state.computeForecast()
  assert.equal(messages.pop(), 'Forecast calculation completed')
  await state.saveForecast()
  assert.equal(messages.pop(), 'Forecast saved')
})

test('review error toasts use the current locale', async () => {
  const { state, i18n, messages, failRequests } = setup(reviewFile)
  i18n.locale.value = 'en-US'
  failRequests()
  state.form.value.title = 'Review'
  await state.submitForm()
  assert.equal(messages.pop(), 'Operation failed')
  await state.deleteReview({ id: 'review-1', title: 'Review' })
  assert.equal(messages.pop(), 'Failed to delete review')
  await state.computeForecast()
  assert.equal(messages.pop(), 'Forecast calculation failed')
  await state.saveForecast()
  assert.equal(messages.pop(), 'Failed to save forecast')
})
