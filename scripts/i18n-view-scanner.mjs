import assert from 'node:assert/strict'
import path from 'node:path'
import { createRequire } from 'node:module'

const require = createRequire(path.resolve(import.meta.dirname, '../frontend/package.json'))
const { parse: parseSfc } = require('@vue/compiler-sfc')
const { parse: parseTemplate } = require('@vue/compiler-dom')
const { parse, parseExpression } = require('@babel/parser')
const han = /\p{Script=Han}/u
const metadata = new Set(['loc', 'extra', 'comments', 'leadingComments', 'trailingComments', 'innerComments', 'tokens'])
const consoleMethods = new Set(['log', 'warn', 'error', 'info', 'debug', 'trace', 'assert', 'dir', 'table'])

function walk(node, visit, ancestors = []) {
  if (!node || typeof node.type !== 'string') return
  visit(node, ancestors)
  const parents = [...ancestors, node]
  for (const [key, value] of Object.entries(node)) {
    if (metadata.has(key)) continue
    if (Array.isArray(value)) value.forEach(child => walk(child, visit, parents))
    else if (value && typeof value === 'object') walk(value, visit, parents)
  }
}

function hasTranslation(messages, key) {
  let value = messages
  for (const part of key.split('.')) {
    if (!value || !Object.hasOwn(value, part)) return false
    value = value[part]
  }
  return typeof value === 'string' && value.trim().length > 0
}

function isTranslatedFallback(node, parent, locales) {
  if (node.type !== 'StringLiteral' || parent?.type !== 'CallExpression') return false
  const key = parent.arguments[0]
  return parent.callee.type === 'Identifier' && ['t', '$t'].includes(parent.callee.name)
    && parent.arguments[1] === node && key?.type === 'StringLiteral'
    && hasTranslation(locales.zh, key.value) && hasTranslation(locales.en, key.value)
}

function isConsoleArgument(node, ancestors) {
  let argument = node
  let call = ancestors.at(-1)
  if (node.type === 'TemplateElement' && call?.type === 'TemplateLiteral') {
    argument = call
    call = ancestors.at(-2)
  }
  const callee = call?.callee
  return call?.type === 'CallExpression' && call.arguments.includes(argument)
    && callee.type === 'MemberExpression' && !callee.computed
    && callee.object.type === 'Identifier' && callee.object.name === 'console'
    && consoleMethods.has(callee.property.name)
}

function bindsConsole(node) {
  if (!node) return false
  if (node.type === 'Identifier') return node.name === 'console'
  if (node.type === 'AssignmentPattern') return bindsConsole(node.left)
  if (node.type === 'RestElement') return bindsConsole(node.argument)
  if (node.type === 'ArrayPattern') return node.elements.some(bindsConsole)
  if (node.type === 'ObjectPattern') return node.properties.some(prop => bindsConsole(prop.value || prop.argument))
  if (node.type === 'MemberExpression') return bindsConsole(node.object)
  return false
}

// Fail closed if console is locally bound or overwritten anywhere in the SFC.
// No alias/data-flow inference can turn such a call into a diagnostic exemption.
function changesConsole(ast) {
  let changed = false
  walk(ast, node => {
    if ((node.type === 'VariableDeclarator' && bindsConsole(node.id))
      || (node.type === 'AssignmentExpression' && bindsConsole(node.left))
      || (node.params?.some(bindsConsole))
      || (node.type.startsWith('Import') && bindsConsole(node.local))
      || (node.type === 'CatchClause' && bindsConsole(node.param))
      || (['FunctionDeclaration', 'ClassDeclaration'].includes(node.type) && bindsConsole(node.id))) changed = true
  })
  return changed
}

function matchesAnchor(candidate, ancestors, code) {
  const index = ancestors.findIndex(anchor => anchor.type === candidate.nodeType && code.slice(anchor.start, anchor.end) === candidate.source)
  if (index < 0) return false
  // A reviewed write cannot be relocated into toast/HTML/label consumers. Only
  // inert reactive wrappers may surround an anchor; unknown consumers fail closed.
  const displayProperties = new Set(['label', 'title', 'tooltip', 'placeholder', 'message', 'html', 'innerHTML', 'outerHTML', 'innerText', 'textContent'])
  return !ancestors.slice(0, index).some(parent => {
    if (parent.type === 'CallExpression') return parent.callee.type !== 'Identifier' || !['ref', 'reactive', 'computed'].includes(parent.callee.name)
    if (parent.type === 'ObjectProperty') return displayProperties.has(parent.key.name || parent.key.value)
    if (parent.type === 'AssignmentExpression' && parent.left.type === 'MemberExpression') return displayProperties.has(parent.left.property.name || parent.left.property.value)
    return false
  })
}

// Native option values and radio/checkbox values are submitted data, not labels.
// A valueless-label option may display its value, so it is deliberately not ignored.
function isNonDisplayValue(element) {
  if (element.tag === 'option') return element.children.some(child => child.type === 5 || (child.type === 2 && child.content.trim()))
  return element.tag === 'input' && element.props.some(prop => prop.type === 6 && prop.name === 'type' && ['radio', 'checkbox'].includes(prop.value?.content))
}

/** Exceptions are scoped to a view, a verbatim AST anchor and one literal value.
 * Counts detect removed/moved/duplicated anchors; no exception applies to templates.
 * This is a literal scanner, not interprocedural data-flow analysis: persisted
 * values still need localized display mappings at every read/UI boundary.
 */
export function scanVue(source, { view = 'anonymous.vue', locales = {}, exceptions = [] } = {}) {
  for (const entry of exceptions) {
    assert.ok(['view', 'nodeType', 'source', 'text', 'reason'].every(key => typeof entry[key] === 'string' && entry[key].trim())
      && Number.isInteger(entry.count) && entry.count > 0, 'Invalid persistence exception')
  }
  const active = exceptions.filter(entry => entry.view === view).map(entry => ({ ...entry, found: 0 }))
  const { descriptor, errors } = parseSfc(source, { filename: view })
  assert.deepEqual(errors, [], `${view}: SFC parse errors`)
  const scripts = [descriptor.scriptSetup, descriptor.script].filter(Boolean).map(block => ({
    block, ast: parse(block.content, { sourceType: 'module', plugins: block.lang === 'ts' ? ['typescript'] : [] }),
  }))
  const consoleChanged = scripts.some(({ ast }) => changesConsole(ast))
  const hits = []
  function hit(text, offset, kind) {
    hits.push({ text, line: source.slice(0, offset).split('\n').length, kind })
  }
  function inspectJs(ast, code, offset, kind) {
    walk(ast, (node, ancestors) => {
      const text = node.type === 'StringLiteral' ? node.value
        : node.type === 'TemplateElement' ? (node.value.cooked ?? node.value.raw) : ''
      if (!han.test(text)) return
      if (isTranslatedFallback(node, ancestors.at(-1), locales)
        || (!consoleChanged && isConsoleArgument(node, ancestors))) return
      if (kind === 'script') {
        const entry = active.find(candidate => candidate.text === text && matchesAnchor(candidate, ancestors, code))
        if (entry) {
          entry.found++
          return
        }
      }
      hit(text, offset + node.start, kind)
    })
  }
  if (descriptor.template) {
    const blockOffset = descriptor.template.loc.start.offset
    function expression(exp, directive) {
      let code = exp.content
      let offset = blockOffset + exp.loc.start.offset
      if (directive === 'for') {
        const match = code.match(/^([\s\S]*?)\s+(?:in|of)\s+([\s\S]+)$/)
        assert.ok(match, `${view}: invalid v-for expression: ${code}`)
        const alias = match[1].trim()
        const wrapped = !alias.startsWith('(')
        const bindingCode = `${wrapped ? `(${alias})` : alias} => {}`
        inspectJs(parseExpression(bindingCode), bindingCode, offset + code.indexOf(alias) - Number(wrapped), 'template')
        offset += code.length - match[2].length
        code = match[2]
      }
      const options = { sourceType: 'module' }
      const ast = directive === 'on' ? parse(code, options) : parseExpression(code, options)
      inspectJs(ast, code, offset, 'template')
    }
    function template(node) {
      if (node.type === 2 && han.test(node.content)) hit(node.content.trim(), blockOffset + node.loc.start.offset, 'template')
      if (node.type === 5) expression(node.content)
      for (const prop of node.props || []) {
        if (prop.type === 6 && prop.value && han.test(prop.value.content)) {
          if (!(prop.name === 'value' && isNonDisplayValue(node))) hit(prop.value.content, blockOffset + prop.loc.start.offset, 'template')
        }
        if (prop.type === 7) {
          if (prop.arg && !prop.arg.isStatic) expression(prop.arg)
          if (!prop.exp?.content.trim()) continue
          if (prop.name === 'bind' && prop.arg?.isStatic && prop.arg.content === 'value' && isNonDisplayValue(node)) {
            // Only a direct literal is data; nested expressions may contain UI calls.
            const ast = parseExpression(prop.exp.content)
            if (ast.type === 'StringLiteral') continue
          }
          expression(prop.exp, prop.name)
        }
      }
      for (const child of node.children || []) template(child)
    }
    template(parseTemplate(descriptor.template.content))
  }
  for (const { block, ast } of scripts) {
    inspectJs(ast, block.content, block.loc.start.offset, 'script')
  }
  return {
    hits,
    staleExceptions: active.filter(entry => entry.found !== entry.count).map(entry =>
      `${entry.view}: ${JSON.stringify(entry.text)} at ${entry.nodeType} ${entry.source}: expected ${entry.count}, found ${entry.found} (${entry.reason})`),
  }
}

// I18N_VIEWS accepts exact view paths or directory prefixes ending in /.
// No opt-in is required for full coverage; misspelled targets fail closed.
export function selectViews(files, targets = '') {
  const all = [...files].sort()
  if (!targets.trim()) return all
  const selected = new Set()
  for (const target of targets.split(',').map(value => value.trim())) {
    const matches = all.filter(file => target.endsWith('/') ? file.startsWith(target) : file === target)
    assert.ok(target && matches.length, `No views match I18N_VIEWS target: ${target}`)
    matches.forEach(file => selected.add(file))
  }
  return [...selected].sort()
}
