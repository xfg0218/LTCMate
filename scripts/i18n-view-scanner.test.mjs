import assert from 'node:assert/strict'
import test from 'node:test'
import { scanVue, selectViews } from './i18n-view-scanner.mjs'

const locales = { zh: { known: { key: '已翻译' } }, en: { known: { key: 'Translated' } } }
const script = code => `<script setup>${code || ';'}</script>`
const scan = (source, options = {}) => scanVue(source, { view: 'fixture.vue', locales, ...options })
const texts = result => result.hits.map(hit => hit.text)
const persistence = {
  view: 'fixture.vue',
  nodeType: 'VariableDeclarator',
  source: "form = reactive({ channel: '官网' })",
  text: '官网',
  count: 1,
  reason: '渠道为 API 持久化枚举；只豁免该表单默认值，显示需另外翻译。',
}

test('console exemptions apply only to literal arguments of direct console calls', () => {
  const result = scan(script("console.warn('诊断', error); console.log(`诊断${error}`)"))
  assert.deepEqual(texts(result), [])
})

test('console calls do not exempt nested UI calls, callbacks, assignments or aliases', () => {
  const result = scan(script(`
    const message = '共享诊断'; console.warn(message); toast.error(message)
    const log = console.warn; log('别名诊断')
    console.warn(toast.error('嵌套通知'))
    console.warn(() => '回调文本')
    console.warn(message = '赋值文本')
    console.log(\`诊断\${toast.error('插值通知')}\`)
    logger.warn('普通日志')
  `))
  assert.deepEqual(texts(result), ['共享诊断', '别名诊断', '嵌套通知', '回调文本', '赋值文本', '插值通知', '普通日志'])
})

test('console diagnostics never exempt identical UI text', () => {
  const result = scan(`<template><p>诊断</p><i :title="'诊断'" /></template>${script("console.warn('诊断'); toast.error('诊断')")}`)
  assert.deepEqual(texts(result), ['诊断', '诊断', '诊断'])
})

test('a shadowed or reassigned console must not forward exempt text to the UI', () => {
  for (const code of [
    "const console = { warn: toast.error }; console.warn('通知')",
    "function show(console) { console.warn('通知') }",
    "console.warn = toast.error; console.warn('通知')",
  ]) assert.deepEqual(texts(scan(script(code))), ['通知'])
})

test('moving an allowed assignment into a toast does not carry the exemption', () => {
  const entry = { ...persistence, nodeType: 'AssignmentExpression', source: "form.channel = '官网'" }
  const result = scan(script("toast.error(form.channel = '官网')"), { exceptions: [entry] })
  assert.deepEqual(texts(result), ['官网'])
  assert.equal(result.staleExceptions.length, 1)
})

test('v-for binding defaults remain display text', () => {
  const result = scan(`<template><i v-for="({ label = '中文' }, index) in rows">{{ label }}</i></template>`)
  assert.deepEqual(texts(result), ['中文'])
})

test('translation fallback requires a string key present in both locales', () => {
  assert.deepEqual(texts(scan(`<template>{{ $t('known.key', '中文后备') }}</template>${script("t('known.key', '中文后备')")}`)), [])
  for (const messages of [{ zh: locales.zh, en: {} }, { zh: {}, en: locales.en }, { zh: { known: { key: '' } }, en: locales.en }]) {
    assert.deepEqual(texts(scan(script("t('known.key', '中文后备')"), { locales: messages })), ['中文后备'])
  }
})

test('missing, dynamic and non-translation keys do not exempt fallback or interpolation text', () => {
  const result = scan(script(`
    t('missing.key', '缺失翻译')
    t(key, '动态翻译')
    other('known.key', '普通调用')
    t('known.key', { name: '插值文本' })
    t('known.key') || '逻辑后备'
  `))
  assert.deepEqual(texts(result), ['缺失翻译', '动态翻译', '普通调用', '插值文本', '逻辑后备'])
})

test('persistence exemption matches file and exact AST source, not a global string', () => {
  const source = script("const form = reactive({ channel: '官网' })")
  const result = scan(source, { exceptions: [persistence] })
  assert.deepEqual(texts(result), [])
  assert.deepEqual(result.staleExceptions, [])
  assert.deepEqual(texts(scan(source, { view: 'other.vue', exceptions: [persistence] })), ['官网'])
  assert.deepEqual(texts(scan(source.replace('channel:', 'label:'), { exceptions: [persistence] })), ['官网'])
  assert.deepEqual(texts(scan(source, { exceptions: [{ ...persistence, nodeType: 'ObjectProperty' }] })), ['官网'])
})

test('same persisted Chinese remains rejected in template, label, tooltip, toast and HTML', () => {
  const result = scan(`<template>
    <p>官网</p><span>{{ '官网' }}</span><i title="官网" :title="'官网'" />
    <div v-html="'官网'"></div><Widget label="官网" :label="'官网'" />
  </template>${script("const form = reactive({ channel: '官网' }); toast.error('官网'); const option = { label: '官网' }; const html = '<b>官网</b>'")}`, { exceptions: [persistence] })
  assert.deepEqual(texts(result), [...Array(9).fill('官网'), '<b>官网</b>'])
  assert.deepEqual(result.staleExceptions, [])
})

test('exceptions never apply to template AST, even for identical source fragments', () => {
  const source = `<template><button @click="form = reactive({ channel: '官网' })">Save</button></template>`
  const result = scan(source, { exceptions: [{ ...persistence, nodeType: 'AssignmentExpression' }] })
  assert.deepEqual(texts(result), ['官网'])
  assert.equal(result.staleExceptions.length, 1)
})

test('exception counts reject removals, duplicates and source drift', () => {
  for (const code of ['', "const form = reactive({ channel: '其他' })", "function a() { const form = reactive({ channel: '官网' }) } function b() { const form = reactive({ channel: '官网' }) }"]) {
    const result = scan(script(code), { exceptions: [persistence] })
    assert.equal(result.staleExceptions.length, 1)
    assert.match(result.staleExceptions[0], /expected 1.*found [02]/)
  }
})

test('exceptions require an auditable reason and positive count', () => {
  for (const override of [{ reason: '' }, { count: 0 }, { source: '' }, { view: '' }]) {
    assert.throws(() => scan(script(''), { exceptions: [{ ...persistence, ...override }] }), /Invalid persistence exception/)
  }
})

test('comments and regex stay ignored, but escaped Chinese literals are detected', () => {
  const result = scan(`<template><!-- 中文注释 --></template>${script("// 中文注释\nconst pattern = /中文/; const label = '\\u4e2d\\u6587'; const escaped = `\\u4e2d\\u6587`")}`)
  assert.deepEqual(texts(result), ['中文', '中文'])
})

test('only non-displaying native form values are ignored, not visible input values', () => {
  const result = scan(`<template>
    <select><option value="官网">{{ $t('known.key') }}</option><option :value="'官网'">{{ $t('known.key') }}</option></select>
    <input type="radio" value="官网" /><input type="checkbox" value="官网" />
    <input value="官网" /><input type="button" value="官网" /><Widget value="官网" />
    <option value="官网"></option><option value="官网">官网</option>
  </template>`)
  assert.deepEqual(texts(result), Array(5).fill('官网'))
})

test('directives support statements and v-for without losing Chinese diagnostics', () => {
  const result = scan(`<template><button @click="save(); toast.error('失败')">Save</button><i v-for="label in ['中文']">{{ label }}</i></template>`)
  assert.deepEqual(texts(result), ['失败', '中文'])
})

test('hit diagnostics identify the original SFC line', () => {
  const result = scan(`<template>\n  <p>标题</p>\n</template>\n<script setup>\nconst label = '标签'\n</script>`)
  assert.deepEqual(result.hits.map(({ text, line }) => [text, line]), [['标题', 2], ['标签', 5]])
})

test('all views are scanned by default with explicit targeting and typo rejection', () => {
  const files = ['z/Z.vue', 'a/A.vue', 'a/B.vue']
  assert.deepEqual(selectViews(files), ['a/A.vue', 'a/B.vue', 'z/Z.vue'])
  assert.deepEqual(selectViews(files, 'a/A.vue,z/Z.vue'), ['a/A.vue', 'z/Z.vue'])
  assert.deepEqual(selectViews(files, 'a/'), ['a/A.vue', 'a/B.vue'])
  assert.throws(() => selectViews(files, 'missing.vue'), /No views match/)
})
