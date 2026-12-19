// 项目组合看板字段对齐（#11）：
// Project 模型健康度是状态制 healthStatus(green/yellow/red)，无数值 healthScore/riskLevel；
// 里程碑日期字段为 plannedDate（兼容历史 dueDate/plannedEndDate 写法）。

export function healthClassOf(status) {
  return { green: 'health-green', yellow: 'health-yellow', red: 'health-red' }[status] || ''
}

export function isRiskProject(p) {
  return !!p && (p.healthStatus === 'yellow' || p.healthStatus === 'red')
}

export function milestoneDateOf(ms) {
  if (!ms) return ''
  return ms.plannedDate || ms.dueDate || ms.plannedEndDate || ''
}