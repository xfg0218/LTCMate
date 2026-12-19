// 任务表单（camelCase JSON）→ UpdateProjectTask 更新 payload（snake_case 列名）。
// 后端按 map 键直作 GORM 列名，camelCase 键会生成不存在的列导致 SQL 错误。
function toHours(v) {
  const n = Number(v)
  if (!Number.isFinite(n) || n < 0) return 0
  return n
}

export function taskUpdatePayload(form) {
  return {
    title: form.title || '',
    status: form.status || 'todo',
    priority: form.priority || 'medium',
    description: form.description || '',
    assignee_id: form.assigneeId || '',
    start_date: form.startDate || '',
    due_date: form.dueDate || '',
    planned_hours: toHours(form.plannedHours),
    actual_hours: toHours(form.actualHours),
  }
}