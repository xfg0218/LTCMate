// 表单关联下拉的客户归属过滤（#2/#26）：
// 合同/项目必须属于所选客户；未选客户时不给选项，避免跨客户错挂。
export function contractsOfCustomer(contracts, customerId) {
  if (!customerId || !Array.isArray(contracts)) return []
  return contracts.filter(c => c.customerId === customerId)
}

export function projectsOfCustomer(projects, customerId) {
  if (!customerId || !Array.isArray(projects)) return []
  return projects.filter(p => p.customerId === customerId)
}