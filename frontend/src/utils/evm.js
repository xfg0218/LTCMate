// EVM 挣值展示归一化（#17）：
// 后端 GET /projects/:id/evm 返回大写键 PV/EV/AC/SPI/CPI/EAC/BAC/ETC/VAC/TCPI。
// 缺失指标一律为 null（视图显示"无数据"），禁止 ||0/||1 兜底伪装健康。

const KEYS = ['pv', 'ev', 'ac', 'spi', 'cpi', 'bac', 'eac', 'etc', 'vac', 'tcpi']

export function normalizeEVM(raw) {
  if (!raw || typeof raw !== 'object') return null
  const out = {}
  let hasAny = false
  for (const key of KEYS) {
    const value = raw[key.toUpperCase()]
    if (typeof value === 'number' && Number.isFinite(value)) {
      out[key] = value
      hasAny = true
    } else {
      out[key] = null
    }
  }
  if (!hasAny) return null
  // 后端无成本数据时 PV/EV/AC 返回 0 而非缺键：三者全零视为无数据，避免 0.00 假指标
  if ((out.pv || 0) === 0 && (out.ev || 0) === 0 && (out.ac || 0) === 0) return null
  return out
}

// 比率类指标（CPI/SPI/TCPI）着色：缺数据不着色，>=1 健康，<1 预警
export function evmRatioClass(value) {
  if (value == null || !Number.isFinite(value)) return ''
  return value >= 1 ? 'text-success' : 'text-danger'
}

// 月报 CPI/SPI 指数展示（#19）：0/null 表示无度量，显示"-"，不得 ||1 伪装健康
export function fmtEvmIndex(value) {
  if (value == null || !Number.isFinite(value) || value === 0) return '-'
  return value.toFixed(2)
}

// 月报指数徽章着色：无度量不着色，>=1 绿（evm-good），<1 黄（evm-bad）
export function evmIndexClass(value) {
  if (value == null || !Number.isFinite(value) || value === 0) return ''
  return value >= 1 ? 'evm-good' : 'evm-bad'
}

// 累计实际成本手工录入校验（#20）：非负有限数字才合法，否则 null
export function parseCostInput(raw) {
  if (raw == null) return null
  const s = String(raw).trim()
  if (s === '') return null
  const n = Number(s)
  if (!Number.isFinite(n) || n < 0) return null
  return n
}