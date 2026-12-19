import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import vm from 'node:vm'
import { createRequire } from 'node:module'
import test from 'node:test'
import zh from '../frontend/src/locales/zh-CN.js'
import en from '../frontend/src/locales/en-US.js'

const root = path.resolve(import.meta.dirname, '..')
const require = createRequire(path.join(root, 'frontend/package.json'))
const vue = require('vue')
const { createI18n } = require('vue-i18n')
const { renderToString } = require('vue/server-renderer')
const { parse: parseSfc } = require('@vue/compiler-sfc')
const { compile } = require('@vue/compiler-ssr')
const { parse: parseTemplate } = require('@vue/compiler-dom')
const { parse } = require('@babel/parser')
const customerText = '客户原文：官网 培育 首呼 套'

const cases = [
  {
    name: 'content source channel', file: 'marketing/ContentMarketingView.vue',
    field: 'sourceChannel', form: 'downloadForm', list: 'downloads', modal: 'showDownloadModal',
    open: 'openDownload', save: 'saveDownload', url: '/content-assets/asset-1/download',
    values: [['官网', 'contentMarketing.channelWebsite', 'Website'], ['公众号', 'contentMarketing.channelWechat', 'WeChat Official Account'], ['活动', 'contentMarketing.channelEvent', 'Event']],
    prepare(state) { state.showDownloads.value = true },
    openArgs: [{ id: 'asset-1', title: customerText }],
    display(nodes) { return nodes.filter(node => node.tag === 'td')[3] },
    empty: () => '—',
  },
  {
    name: 'email template category', file: 'marketing/EdmView.vue',
    field: 'category', form: 'templateForm', list: 'templates', modal: 'showTemplateModal',
    open: 'openCreateTemplate', save: 'saveTemplate', url: '/email-templates',
    values: [['培育', 'edm.catNurture', 'Nurture'], ['活动邀约', 'edm.catEvent', 'Event Invitation'], ['资讯', 'edm.catNews', 'Newsletter'], ['促销', 'edm.catPromo', 'Promotion']],
    prepare(state) { state.tab.value = 'templates' },
    display: nodes => nodes.find(node => attribute(node, 'class') === 'badge badge-neutral'),
    empty: messages => messages.edm.uncategorized,
  },
  {
    name: 'outbound script scene', file: 'marketing/OutboundView.vue',
    field: 'scene', form: 'scriptForm', list: 'scripts', modal: 'showScriptModal',
    open: 'openCreateScript', save: 'saveScript', url: '/outbound-scripts',
    values: [['首呼', 'outbound.sceneFirst', 'First Call'], ['回访', 'outbound.sceneRevisit', 'Follow-up'], ['活动邀约', 'outbound.sceneEvent', 'Event Invitation'], ['唤醒', 'outbound.sceneWake', 'Reactivation']],
    prepare(state) { state.tab.value = 'scripts' },
    display: nodes => nodes.find(node => attribute(node, 'class') === 'badge badge-neutral'),
    empty: () => '—',
  },
  {
    name: 'product unit', file: 'products/ProductListView.vue',
    field: 'unit', form: 'form', list: 'products', modal: 'showModal',
    open: 'openCreate', edit: 'openEdit', save: 'handleSave', url: '/products',
    values: [['套', 'product.unitSet', 'Set']],
    prepare() {},
    display: nodes => nodes.find(node => attribute(node, 'class') === 'meta-value'),
    empty: () => '',
  },
]

function attribute(node, name) {
  return node.props?.find(prop => prop.type === 6 && prop.name === name)?.value?.content
}
function elements(node) {
  return [node, ...(node.children || []).flatMap(elements)].filter(item => item.type === 1)
}
function text(node) {
  assert.ok(node, 'Expected display element to exist')
  return node.type === 2 ? node.content : (node.children || []).filter(child => child.type !== 3).map(text).join('')
}
function message(messages, key) {
  return key.split('.').reduce((value, part) => value?.[part], messages)
}
function record(config, value) {
  return { id: 'record-1', name: customerText, companyName: customerText, subject: customerText, content: customerText,
    category: 'product', status: 'active', [config.field]: value }
}

// Like opportunity-i18n.test.mjs, execute the original setup with real Vue/i18n.
// Only mounting, external components and network effects are isolated. Compile
// the original template for SSR as well so a helper unused by the UI cannot pass.
function setup(config) {
  const filename = path.join(root, 'frontend/src/views', config.file)
  const { descriptor, errors } = parseSfc(fs.readFileSync(filename, 'utf8'), { filename })
  assert.deepEqual(errors, [])
  const source = descriptor.scriptSetup.content
  const nodes = parse(source, { sourceType: 'module' }).program.body.filter(node => node.type !== 'ImportDeclaration')
  const names = nodes.flatMap(node => node.type === 'VariableDeclaration'
    ? node.declarations.filter(item => item.id.type === 'Identifier').map(item => item.id.name)
    : node.type === 'FunctionDeclaration' ? [node.id.name] : [])
  const plugin = createI18n({ legacy: false, locale: 'zh-CN', messages: { 'zh-CN': zh, 'en-US': en } })
  const i18n = plugin.global
  const requests = []
  const api = Object.fromEntries(['get', 'post', 'put', 'delete'].map(method => [method, async (url, payload) => {
    requests.push({ method, url, payload })
    return { data: { data: [] } }
  }]))
  const state = vm.runInNewContext(`(() => {\n${nodes.map(node => source.slice(node.start, node.end)).join('\n')}\nreturn { ${names.join(', ')} }\n})()`, {
    ...vue, useI18n: () => i18n, api, useAppStore: () => ({ api }),
    useToast: () => ({ success() {}, error(value) { assert.fail(value) } }),
    onMounted() {}, watch() {},
  }, { filename })
  state.loading.value = false
  config.prepare(state)
  const ssrRender = new Function('require', compile(descriptor.template.content, { mode: 'function' }).code)(require)
  const warnings = []
  async function render() {
    const app = vue.createSSRApp({ setup: () => state, ssrRender })
    app.use(plugin)
    app.config.warnHandler = warning => warnings.push(warning)
    app.component('AcquisitionOverview', { render: () => null })
    app.component('EmptyState', { render: () => null })
    app.component('router-link', { render: () => null })
    app.directive('perm', { getSSRProps: () => ({}) })
    const context = {}
    const html = await renderToString(app, context)
    assert.deepEqual(warnings, [])
    return elements(parseTemplate(html + (context.teleports?.body || '')))
  }
  return { state, i18n, requests, render, form: () => vue.unref(state[config.form]) }
}

for (const config of cases) {
  test(`${config.name}: default display changes zh/en/zh without rerunning setup`, async () => {
    const { state, i18n, render, form } = setup(config)
    const [value, key, english] = config.values[0]
    assert.equal(form()[config.field], value)
    state[config.list].value = [record(config, value)]
    for (const [locale, expected] of [['zh-CN', value], ['en-US', english], ['zh-CN', value]]) {
      i18n.locale.value = locale
      const nodes = await render()
      assert.equal(text(config.display(nodes)), expected)
      assert.equal(form()[config.field], value)
      assert.equal(state[config.list].value[0][config.field], value)
    }
    assert.equal(message(zh, key), value)
    assert.equal(message(en, key), english)
  })

  test(`${config.name}: all built-in display labels match the localized options`, async () => {
    const { state, i18n, render } = setup(config)
    for (const [locale, messages] of [['zh-CN', zh], ['en-US', en]]) {
      i18n.locale.value = locale
      for (const [value, key, english] of config.values) {
        state[config.list].value = [record(config, value)]
        assert.equal(text(config.display(await render())), locale === 'zh-CN' ? value : english)
        assert.equal(message(messages, key), locale === 'zh-CN' ? value : english)
      }
    }
  })

  test(`${config.name}: custom labels, customer data and empty fallbacks are preserved`, async () => {
    const { state, i18n, render } = setup(config)
    const customValues = ['客户自定义标签', 'custom-value', 'constructor', '__proto__', 'toString', ` ${config.values[0][0]} `]
    if (config.field === 'unit') customValues.push('个', '台', '人天', '套/月', 'Set')
    for (const [locale, messages] of [['zh-CN', zh], ['en-US', en]]) {
      i18n.locale.value = locale
      for (const value of [...customValues, '', null, undefined]) {
        state[config.list].value = [record(config, value)]
        const nodes = await render()
        assert.equal(text(config.display(nodes)), value || config.empty(messages))
        assert.ok(nodes.some(node => text(node) === customerText), 'Customer-authored fields must remain verbatim')
        assert.equal(state[config.list].value[0][config.field], value)
      }
    }
  })

  test(`${config.name}: form option/input values do not change with the locale`, async () => {
    const { state, i18n, render, form } = setup(config)
    state[config.open](...(config.openArgs || []))
    const value = config.values[0][0]
    for (const [locale, messages] of [['zh-CN', zh], ['en-US', en], ['zh-CN', zh]]) {
      i18n.locale.value = locale
      state[config.modal].value = true
      const nodes = await render()
      if (config.field === 'unit') {
        const input = nodes.find(node => node.tag === 'input' && attribute(node, 'placeholder') === messages.product.unitPlaceholder)
        assert.equal(attribute(input, 'value'), value)
      } else {
        const select = nodes.find(node => node.tag === 'select' && elements(node).some(child => child.tag === 'option' && attribute(child, 'value') === value))
        assert.ok(select)
        const options = elements(select).filter(node => node.tag === 'option')
        assert.deepEqual(options.map(node => attribute(node, 'value')), config.values.map(([stored]) => stored))
        assert.deepEqual(options.map(text), config.values.map(([, key]) => message(messages, key)))
      }
      assert.equal(form()[config.field], value)
    }
  })

  test(`${config.name}: create/edit payloads keep stored defaults and custom values`, async () => {
    const { state, i18n, requests, form } = setup(config)
    for (const locale of ['zh-CN', 'en-US']) {
      i18n.locale.value = locale
      state[config.open](...(config.openArgs || []))
      assert.equal(form()[config.field], config.values[0][0])
      for (const value of [...config.values.map(([stored]) => stored), '客户自定义标签']) {
        Object.assign(form(), { name: customerText, companyName: customerText, [config.field]: value })
        await state[config.save]()
        const request = requests.findLast(item => item.method === 'post')
        assert.equal(request.url, config.url)
        assert.equal(request.payload[config.field], value)
        assert.equal(request.payload.name, customerText)
      }
      if (!config.openArgs) {
        state[config.edit || config.open](record(config, '客户自定义标签'))
        assert.equal(form()[config.field], '客户自定义标签')
        await state[config.save]()
        const request = requests.findLast(item => item.method === 'put')
        assert.equal(request.url, `${config.url}/record-1`)
        assert.equal(request.payload[config.field], '客户自定义标签')
        assert.equal(request.payload.name, customerText)
      }
    }
  })
}
