// #8 前后端项目状态枚举对齐：后端统一字典为
// draft/pending_initiation/initiated/planning/in_progress/accepting/closing/closed/on_hold/canceled，
// 列表统计卡/过滤 chips 与详情状态映射不得再用 completed/suspended 旧枚举作主口径。
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const list = readFileSync(join(root, 'src/views/projects/ProjectListView.vue'), 'utf8')
const detail = readFileSync(join(root, 'src/views/projects/ProjectDetailView.vue'), 'utf8')

test('ProjectListView 统计卡与过滤 chips 使用统一状态枚举', () => {
  assert.ok(list.includes("statusCount('closed')"), '完结统计卡应为 closed（completed 恒 0）')
  assert.ok(!list.includes("statusCount('completed')"), '不得再统计旧枚举 completed')
  assert.ok(!list.includes("statusFilter = 'completed'"), 'completed 过滤 chip 应改为 closed')
  assert.ok(!list.includes("statusFilter = 'suspended'"), 'suspended 过滤 chip 应改为 on_hold')
  assert.ok(list.includes("statusFilter = 'closed'"), '应有 closed 过滤 chip')
  assert.ok(list.includes("statusFilter = 'on_hold'"), '应有 on_hold 过滤 chip')
})

test('ProjectDetailView 状态映射覆盖统一状态字典', () => {
  for (const s of ['planning', 'accepting', 'closing', 'closed', 'on_hold', 'canceled']) {
    assert.ok(detail.includes(`${s}: t('project.status_${s}')`), `L.status 缺少 ${s}`)
    assert.ok(new RegExp(`${s}: 'badge-`).test(detail), `L.statusBadge 缺少 ${s}`)
  }
})