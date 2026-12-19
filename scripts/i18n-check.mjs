#!/usr/bin/env node
// i18n 健康校验：重复顶层key / TODO残留 / zh-en叶子平价 / 视图引用key存在性
// 用法: node scripts/i18n-check.mjs
import fs from 'fs';
import path from 'path';
import { createRequire } from 'node:module';
import { compareLocales, translationKeys } from './check-i18n.mjs';

const ROOT = path.resolve(import.meta.dirname, '..');
const ZH = path.join(ROOT, 'frontend/src/locales/zh-CN.js');
const EN = path.join(ROOT, 'frontend/src/locales/en-US.js');
const VIEWS = path.join(ROOT, 'frontend/src/views');

// 字符串感知的顶层命名空间扫描
function scanNamespaces(src) {
  const out = [];
  const re = /^ {2}"?([A-Za-z0-9_]+)"?:\s*\{/gm;
  let m;
  while ((m = re.exec(src))) {
    const key = m[1];
    const braceStart = src.indexOf('{', m.index + m[0].length - 1);
    let i = braceStart, depth = 0, q = null, esc = false;
    for (; i < src.length; i++) {
      const c = src[i];
      if (q) { if (esc) esc = false; else if (c === '\\') esc = true; else if (c === q) q = null; continue; }
      if (c === "'" || c === '"' || c === '`') { q = c; continue; }
      if (c === '{') depth++;
      else if (c === '}') { depth--; if (depth === 0) { i++; break; } }
    }
    out.push({ key, braceStart, braceEnd: i });
  }
  return out;
}

let fail = 0;
function report(ok, label, detail) {
  console.log((ok ? 'PASS' : 'FAIL') + '  ' + label + (detail ? '  ' + detail : ''));
  if (!ok) fail++;
}

// 1) 顶层重复 key
for (const [lang, fn] of [['zh', ZH], ['en', EN]]) {
  const ns = scanNamespaces(fs.readFileSync(fn, 'utf8'));
  const seen = {}, d = [];
  ns.forEach(n => { if (seen[n.key]) d.push(n.key); else seen[n.key] = 1; });
  report(d.length === 0, `${lang} 无重复顶层key`, d.join(','));
}

// 2) TODO 残留
const enSrc = fs.readFileSync(EN, 'utf8');
const todos = (enSrc.match(/TODO: translate/g) || []).length;
report(todos === 0, 'en 无 [TODO: translate] 残留', `count=${todos}`);

// 3) 叶子平价（动态 import 折叠后的对象）
const zh = (await import('file://' + ZH)).default;
const en = (await import('file://' + EN)).default;
function leaves(o, p, a) { for (const k of Object.keys(o)) { const v = o[k], n = p ? p + '.' + k : k; if (v && typeof v === 'object') leaves(v, n, a); else a.add(n); } return a; }
const zl = leaves(zh, '', new Set()), el = leaves(en, '', new Set());
const enMiss = [...zl].filter(k => !el.has(k));
report(enMiss.length === 0, 'en 覆盖所有 zh 叶子key', `missing=${enMiss.length} ` + enMiss.slice(0, 20).join(','));
const zhExtra = [...el].filter(k => !zl.has(k));
console.log('INFO  en 独有(无害死键): ' + zhExtra.length + ' ' + zhExtra.slice(0, 10).join(','));
const parity = compareLocales(zh, en, { allowExtra: true });
report(parity.length === 0, '中英叶子类型与插值参数一致', parity.slice(0, 20).join(', '));

const require = createRequire(path.join(ROOT, 'frontend/package.json'));
const { baseCompile } = require('@intlify/message-compiler');
for (const [lang, messages] of [['zh', zh], ['en', en]]) {
  const errors = [];
  function compileMessages(node, prefix = '') {
    for (const [key, value] of Object.entries(node)) {
      const fullKey = prefix ? `${prefix}.${key}` : key;
      if (value && typeof value === 'object') compileMessages(value, fullKey);
      else if (typeof value === 'string') baseCompile(value, { onError: error => errors.push(`${fullKey}: ${error.message}`) });
    }
  }
  compileMessages(messages);
  report(errors.length === 0, `${lang} 翻译词条可编译`, errors.slice(0, 20).join(', '));
}

// 4) 视图引用 key 存在性（排除动态拼接前缀：以 . 或 _ 结尾，或后接 + ）
const refs = new Map();
function scan(f) {
  for (const key of translationKeys(fs.readFileSync(f, 'utf8'))) {
    if (!refs.has(key)) refs.set(key, new Set());
    refs.get(key).add(path.relative(VIEWS, f));
  }
}
function walk(d) { for (const e of fs.readdirSync(d, { withFileTypes: true })) { const p = path.join(d, e.name); if (e.isDirectory()) walk(p); else if (/\.vue$/.test(e.name)) scan(p); } }
walk(VIEWS);
const miss = [...refs.keys()].filter(k => !zl.has(k));
report(miss.length === 0, '视图引用的静态key均存在于zh', `missing=${miss.length}`);
miss.slice(0, 40).forEach(k => console.log('     ' + k + '  <- ' + [...refs.get(k)].slice(0, 3).join(',')));

console.log('\n' + (fail === 0 ? '✅ i18n-check ALL PASS' : `❌ i18n-check ${fail} FAILED`));
process.exit(fail === 0 ? 0 : 1);
