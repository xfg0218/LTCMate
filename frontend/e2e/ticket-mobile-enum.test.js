// #30 移动端工单筛选枚举对齐 + 优先级渲染修复 + 桌面建单相似预检：
// 后端工单状态为 open/assigned/in_progress/waiting/resolved/escalated/reopened/closed，
// 移动端不得用 pending/processing/done 直接等值过滤（恒空）；优先级值本身含 P 前缀，不得再拼 P。
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const mobile = readFileSync(join(root, 'src/views/mobile/MobileTicketListView.vue'), 'utf8')
const desktop = readFileSync(join(root, 'src/views/tickets/TicketListView.vue'), 'utf8')
const zh = readFileSync(join(root, 'src/locales/zh-CN.js'), 'utf8')
const en = readFileSync(join(root, 'src/locales/en-US.js'), 'utf8')

test('MobileTicketListView 筛选按后端状态分组映射，不再等值匹配旧枚举', () => {
  assert.ok(!mobile.includes("value: 'pending'"), 'pending 不是后端工单状态，不得作过滤值')
  assert.ok(mobile.includes('statusGroups'), '应有后端状态分组映射')
  for (const s of ['open', 'assigned', 'reopened', 'escalated', 'in_progress', 'waiting', 'resolved', 'closed']) {
    assert.ok(mobile.includes(`'${s}'`), `状态分组/标签缺少 ${s}`)
  }
  assert.ok(!/ticket\.status === activeFilter\.value/.test(mobile), '不得再按单一状态等值过滤')
  assert.ok(mobile.includes('statusClass'), '状态徽章样式应经分组映射（CSS 仅有 pending/processing/done/closed 类）')
  assert.ok(!mobile.includes("['m-status', ticket.status]"), '不得直接把后端状态绑为样式类')
})

test('MobileTicketListView 优先级不再重复拼 P 前缀', () => {
  assert.ok(!mobile.includes('P{{ ticket.priority'), '优先级值已含 P 前缀，模板不得再拼 P')
  assert.ok(mobile.includes("ticket.priority || 'P2'"), '缺省优先级应显示 P2')
  assert.ok(mobile.includes('priorityClass'), '样式类应经映射（P2→p2），不得直接拼小写 p+P2')
})

test('桌面建单前调用相似工单预检并有 i18n 提示文案', () => {
  assert.ok(desktop.includes('support-tickets/similar'), '建单前应调用相似工单预检端点')
  assert.ok(zh.includes('similarHint'), 'zh-CN 缺少 ticket.similarHint')
  assert.ok(en.includes('similarHint'), 'en-US 缺少 ticket.similarHint')
})