// #18 任务编辑 payload 对齐：UpdateProjectTask 后端按 map 键直作列名（snake_case），
// 前端表单是 camelCase JSON 字段，直接透传会生成不存在的列（assigneeId 等）导致 SQL 错误。
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { taskUpdatePayload } from '../src/utils/tasks.js'

test('taskUpdatePayload 输出 snake_case 列名且不携带保护字段', () => {
  const form = {
    id: 'task-1', projectId: 'proj-1', createdAt: '2026-01-01', updatedAt: '2026-01-02',
    title: '任务A', status: 'completed', priority: 'high', description: '说明',
    assigneeId: 'u1', startDate: '2026-12-01', dueDate: '2026-12-20',
    plannedHours: 8, actualHours: 6.5,
  }
  const p = taskUpdatePayload(form)
  assert.equal(p.title, '任务A')
  assert.equal(p.status, 'completed')
  assert.equal(p.priority, 'high')
  assert.equal(p.assignee_id, 'u1')
  assert.equal(p.start_date, '2026-12-01')
  assert.equal(p.due_date, '2026-12-20')
  assert.equal(p.planned_hours, 8)
  assert.equal(p.actual_hours, 6.5)
  for (const k of ['id', 'projectId', 'createdAt', 'updatedAt', 'assigneeId', 'startDate', 'dueDate', 'plannedHours', 'actualHours']) {
    assert.ok(!(k in p), `payload 不应包含键 ${k}`)
  }
})

test('taskUpdatePayload 工时数字化：字符串转数值、空/非法/负数归 0', () => {
  const p = taskUpdatePayload({ title: 'x', plannedHours: '8.5', actualHours: '' })
  assert.equal(p.planned_hours, 8.5)
  assert.equal(p.actual_hours, 0)
  const p2 = taskUpdatePayload({ title: 'x', plannedHours: 'abc', actualHours: -3 })
  assert.equal(p2.planned_hours, 0)
  assert.equal(p2.actual_hours, 0)
})