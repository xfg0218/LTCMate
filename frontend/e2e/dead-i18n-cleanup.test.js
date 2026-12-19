// #23 死文案清理：已物理删除的功能（资源分配/资源日历/技能矩阵/绩效评审/质量清单）
// 与恒 0 死字段（周报工时/月报总工时/资源利用率）的 i18n 键不得残留。
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const zh = readFileSync(join(root, 'src/locales/zh-CN.js'), 'utf8')
const en = readFileSync(join(root, 'src/locales/en-US.js'), 'utf8')

test('已删除功能的 i18n 块不得残留', () => {
  for (const block of ['resourceAllocation', 'resourceCalendar', 'skillMatrix', 'performanceReview', 'qualityMetric']) {
    assert.ok(!zh.includes(`${block}: {`), `zh-CN 残留死块 ${block}`)
    assert.ok(!en.includes(`"${block}": {`), `en-US 残留死块 ${block}`)
  }
})

test('周报/月报死工时字段文案不得残留', () => {
  assert.ok(!zh.includes("workHours: '本周工时'"), 'zh-CN 残留周报工时键')
  assert.ok(!zh.includes('本月总工时'), 'zh-CN 残留月报总工时文案')
  assert.ok(!zh.includes('资源利用率'), 'zh-CN 残留资源利用率文案')
  assert.ok(!en.includes('workHoursTotal'), 'en-US 残留 workHoursTotal 键')
  assert.ok(!en.includes('utilizationRate'), 'en-US 残留 utilizationRate 键')
  assert.ok(!/weeklyReport[\s\S]{0,2000}?"workHours"/.test(en), 'en-US weeklyReport 块残留 workHours 键')
})
