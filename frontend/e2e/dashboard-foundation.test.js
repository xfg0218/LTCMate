import { test } from 'node:test'
import assert from 'node:assert/strict'
import { normalizeEVM, evmRatioClass, fmtEvmIndex, evmIndexClass, parseCostInput } from '../src/utils/evm.js'
import { healthClassOf, isRiskProject, milestoneDateOf } from '../src/utils/portfolio.js'

// #17 EVM 键名统一：后端返回大写 PV/EV/AC/SPI/CPI/EAC/BAC/ETC/VAC/TCPI，
// 前端必须读大写键；缺数据显式 null（显示"无数据"），不得用 ||1 兜底伪装健康。

test('normalizeEVM 读取后端大写键', () => {
  const raw = { PV: 100, EV: 80, AC: 90, SPI: 0.8, CPI: 0.89, BAC: 200, EAC: 225, ETC: 135, VAC: -25, TCPI: 1.1 }
  assert.deepEqual(normalizeEVM(raw), {
    pv: 100, ev: 80, ac: 90, spi: 0.8, cpi: 0.89, bac: 200, eac: 225, etc: 135, vac: -25, tcpi: 1.1
  })
})

test('normalizeEVM 不再读取小写键（防回归旧错配 bug）', () => {
  assert.equal(normalizeEVM({ pv: 100, ev: 80, cpi: 1.2 }), null)
})

test('normalizeEVM 空响应返回 null', () => {
  assert.equal(normalizeEVM(null), null)
  assert.equal(normalizeEVM(undefined), null)
  assert.equal(normalizeEVM({}), null)
})

test('normalizeEVM PV/EV/AC 全零视为无数据（后端缺数据时返回 0 而非缺键）', () => {
  assert.equal(normalizeEVM({ PV: 0, EV: 0, AC: 0, BAC: 200, SPI: 0, CPI: 0, EAC: 0, ETC: 0, VAC: 200, TCPI: 0 }), null)
  const got = normalizeEVM({ PV: 0, EV: 0, AC: 50, BAC: 200, SPI: 0, CPI: 0 })
  assert.ok(got, 'AC 有值即视为有数据')
  assert.equal(got.ac, 50)
})

test('normalizeEVM 缺失指标为 null 而非 0/1 兜底', () => {
  const got = normalizeEVM({ PV: 100 })
  assert.equal(got.pv, 100)
  assert.equal(got.ev, null)
  assert.equal(got.cpi, null)
  assert.equal(got.spi, null)
  assert.equal(got.tcpi, null)
})

test('evmRatioClass 缺数据不着色，>=1 绿，<1 红', () => {
  assert.equal(evmRatioClass(null), '')
  assert.equal(evmRatioClass(undefined), '')
  assert.equal(evmRatioClass(1), 'text-success')
  assert.equal(evmRatioClass(1.2), 'text-success')
  assert.equal(evmRatioClass(0.8), 'text-danger')
})

// #11 项目组合看板字段对齐：Project 只有 healthStatus(green/yellow/red)，
// 里程碑日期字段是 plannedDate；不得再读不存在的 healthScore/riskLevel/dueDate。

test('healthClassOf 按健康状态映射样式', () => {
  assert.equal(healthClassOf('green'), 'health-green')
  assert.equal(healthClassOf('yellow'), 'health-yellow')
  assert.equal(healthClassOf('red'), 'health-red')
  assert.equal(healthClassOf(undefined), '')
  assert.equal(healthClassOf(''), '')
})

test('isRiskProject 以黄/红健康度判定风险项目', () => {
  assert.equal(isRiskProject({ healthStatus: 'red' }), true)
  assert.equal(isRiskProject({ healthStatus: 'yellow' }), true)
  assert.equal(isRiskProject({ healthStatus: 'green' }), false)
  assert.equal(isRiskProject({}), false)
  assert.equal(isRiskProject(null), false)
})

test('milestoneDateOf 优先 plannedDate 并兼容历史字段', () => {
  assert.equal(milestoneDateOf({ plannedDate: '2026-12-01' }), '2026-12-01')
  assert.equal(milestoneDateOf({ plannedDate: '2026-12-01', dueDate: '2026-11-01' }), '2026-12-01')
  assert.equal(milestoneDateOf({ dueDate: '2026-11-01' }), '2026-11-01')
  assert.equal(milestoneDateOf({ plannedEndDate: '2026-10-01' }), '2026-10-01')
  assert.equal(milestoneDateOf({}), '')
  assert.equal(milestoneDateOf(null), '')
})

// #19 月报 CPI/SPI 空数据守卫：0/null 表示无度量，显示"-"且不着色，
// 不得用 ||1 兜底伪装健康（后端已去掉 default:1）。

test('fmtEvmIndex 无度量显示 -，有值保留两位小数', () => {
  assert.equal(fmtEvmIndex(null), '-')
  assert.equal(fmtEvmIndex(undefined), '-')
  assert.equal(fmtEvmIndex(0), '-')
  assert.equal(fmtEvmIndex(NaN), '-')
  assert.equal(fmtEvmIndex(1), '1.00')
  assert.equal(fmtEvmIndex(0.856), '0.86')
})

test('evmIndexClass 无度量不着色，>=1 绿，<1 黄', () => {
  assert.equal(evmIndexClass(null), '')
  assert.equal(evmIndexClass(0), '')
  assert.equal(evmIndexClass(1), 'evm-good')
  assert.equal(evmIndexClass(1.2), 'evm-good')
  assert.equal(evmIndexClass(0.8), 'evm-bad')
})

// #20 累计实际成本手工录入校验：非负数字才合法，空/负数/非数字返回 null

test('parseCostInput 合法非负数字', () => {
  assert.equal(parseCostInput('123.45'), 123.45)
  assert.equal(parseCostInput('0'), 0)
  assert.equal(parseCostInput(123), 123)
  assert.equal(parseCostInput('  500 '), 500)
})

test('parseCostInput 非法输入返回 null', () => {
  assert.equal(parseCostInput(''), null)
  assert.equal(parseCostInput('   '), null)
  assert.equal(parseCostInput(null), null)
  assert.equal(parseCostInput(undefined), null)
  assert.equal(parseCostInput('-5'), null)
  assert.equal(parseCostInput('abc'), null)
  assert.equal(parseCostInput(NaN), null)
  assert.equal(parseCostInput(Infinity), null)
})