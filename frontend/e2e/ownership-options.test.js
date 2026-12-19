// 第二批前端修复（#2/#26）：项目/工单表单的合同、项目下拉必须按所选客户过滤，
// 防止跨客户错挂关联（后端 CreateProject/CreateSupportTicketWithSLA 已做归属校验）。
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { contractsOfCustomer, projectsOfCustomer } from '../src/utils/ownership.js'

const contracts = [
  { id: 'ct1', name: '合同一', customerId: 'c1' },
  { id: 'ct2', name: '合同二', customerId: 'c2' },
  { id: 'ct3', name: '无主合同', customerId: '' },
]
const projects = [
  { id: 'pj1', name: '项目一', customerId: 'c1' },
  { id: 'pj2', name: '项目二', customerId: 'c2' },
]

test('contractsOfCustomer 只返回所选客户的合同', () => {
  assert.deepEqual(contractsOfCustomer(contracts, 'c1').map(c => c.id), ['ct1'])
  assert.deepEqual(contractsOfCustomer(contracts, 'c2').map(c => c.id), ['ct2'])
})

test('contractsOfCustomer 未选客户时不给选项（避免错挂）', () => {
  assert.deepEqual(contractsOfCustomer(contracts, ''), [])
  assert.deepEqual(contractsOfCustomer(contracts, undefined), [])
})

test('contractsOfCustomer 容忍空列表/未知客户', () => {
  assert.deepEqual(contractsOfCustomer(null, 'c1'), [])
  assert.deepEqual(contractsOfCustomer(undefined, 'c1'), [])
  assert.deepEqual(contractsOfCustomer(contracts, 'ghost'), [])
})

test('projectsOfCustomer 只返回所选客户的项目', () => {
  assert.deepEqual(projectsOfCustomer(projects, 'c1').map(p => p.id), ['pj1'])
  assert.deepEqual(projectsOfCustomer(projects, ''), [])
  assert.deepEqual(projectsOfCustomer(null, 'c1'), [])
  assert.deepEqual(projectsOfCustomer(projects, 'ghost'), [])
})