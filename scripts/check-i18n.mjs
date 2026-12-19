import { pathToFileURL } from 'node:url'
import path from 'node:path'

function flatten(value, prefix = '', result = new Map()) {
  if (value !== null && typeof value === 'object') {
    for (const [key, child] of Object.entries(value)) flatten(child, prefix ? `${prefix}.${key}` : key, result)
  } else result.set(prefix, value)
  return result
}

function parameters(message) {
  // Literal interpolation such as {'@'} is text, not a named/list parameter.
  const tokens = message.matchAll(/\{\s*([A-Za-z_][\w]*|\d+)\s*\}/g)
  return [...new Set([...tokens].map(match => match[1]))].sort()
}

export function translationKeys(source) {
  const names = new Set(['t', '$t'])
  for (const match of source.matchAll(/\{([^}]+)\}\s*=\s*useI18n\s*\(/g)) {
    const alias = match[1].match(/\bt\s*:\s*([\w$]+)/)
    if (alias) names.add(alias[1])
  }
  const escaped = [...names].map(name => name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
  const calls = new RegExp(`(?<![\\w$])(?:${escaped.join('|')})\\s*\\(\\s*['\"]([\\w.]+)['\"]\\s*(?=[,)])`, 'g')
  return [...new Set([...source.matchAll(calls)].map(match => match[1]))].sort()
}

export function compareLocales(source, target, { allowExtra = false } = {}) {
  const left = flatten(source), right = flatten(target), issues = []
  for (const [key, value] of left) {
    if (!right.has(key)) { issues.push(`${key}: missing translation`); continue }
    const translated = right.get(key)
    if (typeof value !== 'string' || typeof translated !== 'string') {
      issues.push(`${key}: locale leaves must be strings`)
    } else if (JSON.stringify(parameters(value)) !== JSON.stringify(parameters(translated))) {
      issues.push(`${key}: interpolation parameters differ`)
    }
  }
  if (!allowExtra) for (const key of right.keys()) if (!left.has(key)) issues.push(`${key}: unexpected translation`)
  return issues
}

if (process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href) {
  const zh = (await import('../frontend/src/locales/zh-CN.js')).default
  const en = (await import('../frontend/src/locales/en-US.js')).default
  const issues = compareLocales(zh, en, { allowExtra: true })
  if (issues.length) { console.error(issues.join('\n')); process.exitCode = 1 }
  else console.log('Locale keys, leaf types and interpolation parameters match')
}
