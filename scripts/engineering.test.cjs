const { test } = require('node:test');
const assert = require('node:assert/strict');
const { violations } = require('./check-e2e-quality.cjs');

for (const source of [
  'test.skip(true)',
  'test.fixme(true)',
  'test.only("x")',
  'await page.waitForTimeout(100)',
  'errors.filter(e => !e.message.includes("404"))',
  'expect(text.length).toBeGreaterThan(20)',
  'require("@playwright/test")',
]) {
  test(`质量门禁拒绝 ${source}`, () => assert.notEqual(violations(source).length, 0));
}

test('语言键检查比较键集合而非键数', async () => {
  const { compareLocales } = await import('./check-i18n.mjs');
  assert.deepEqual(compareLocales({ a: '中' }, { a: 'EN' }), []);
  assert.notDeepEqual(compareLocales({ a: '中' }, { b: 'EN' }), []);
});

test('语言键检查递归比较命名、列表插值，忽略顺序和字面量', async () => {
  const { compareLocales } = await import('./check-i18n.mjs');
  assert.deepEqual(compareLocales({ a: { b: '{name} {0}' } }, { a: { b: '{0}: {name}' } }), []);
  assert.notDeepEqual(compareLocales({ a: '{name}' }, { a: '{count}' }), []);
  assert.notDeepEqual(compareLocales({ a: '{0}' }, { a: '{1}' }), []);
  assert.deepEqual(compareLocales({ a: "{'@'} {name}" }, { a: '{name}' }), []);
  assert.notDeepEqual(compareLocales({ a: 42 }, { a: '42' }), []);
});

test('静态翻译引用包含别名与插值参数，忽略动态键前缀', async () => {
  const { translationKeys } = await import('./check-i18n.mjs');
  const source = `const { t: tr } = useI18n();
    tr('survey.title'); $t('common.save'); t('common.count', { n: 2 });
    tr('survey.status.' + status); t('prefix' + suffix);`;
  assert.deepEqual(translationKeys(source), ['common.count', 'common.save', 'survey.title']);
});

test('严格浏览器检查只允许本用例显式预期的一次登录401', () => {
  const { createErrorPolicy } = require('../frontend/e2e/error-policy.cjs');
  const policy = createErrorPolicy(true);
  assert.equal(policy.response('POST', '/api/auth/login', 401), undefined);
  for (const [method, url, status] of [
    ['POST', '/api/auth/login', 401],
    ['GET', '/api/auth/login', 401],
    ['GET', '/api/customers', 401],
    ['GET', '/api/customers', 404],
    ['GET', '/api/customers', 500],
  ]) assert.match(policy.response(method, url, status), /HTTP/);
  assert.equal(policy.response('GET', '/api/customers', 200), undefined);
  assert.match(createErrorPolicy(false).response('POST', '/api/auth/login', 401), /HTTP/);
});
