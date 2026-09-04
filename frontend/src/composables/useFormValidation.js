import { reactive, computed, isReactive } from 'vue'

/**
 * Generic form validation composable.
 * Usage: const { form, errors, validate, isValid } = useFormValidation(initialData, rules)
 * P2 激活：支持传入已有 reactive 表单（原样复用，便于存量表单渐进接入字段级校验）
 */
export function useFormValidation(initialData, rules) {
  const form = isReactive(initialData) ? initialData : reactive({ ...initialData })
  const errors = reactive({})
  const touched = reactive({})

  // Initialize errors from initialData keys
  for (const key of Object.keys(initialData)) {
    errors[key] = ''
    touched[key] = false
  }

  function validateField(field) {
    const value = form[field]
    const fieldRules = rules[field]
    if (!fieldRules) return ''

    for (const rule of fieldRules) {
      if (rule.required && (!value || (typeof value === 'string' && !value.trim()))) {
        return rule.message || `${field} 不能为空`
      }
      if (rule.minLength && typeof value === 'string' && value.trim().length < rule.minLength) {
        return rule.message || `${field} 至少需要 ${rule.minLength} 个字符`
      }
      if (rule.maxLength && typeof value === 'string' && value.trim().length > rule.maxLength) {
        return rule.message || `${field} 不能超过 ${rule.maxLength} 个字符`
      }
      if (rule.pattern && typeof value === 'string' && !rule.pattern.test(value)) {
        return rule.message || `${field} 格式不正确`
      }
      if (rule.min !== undefined && Number(value) < rule.min) {
        return rule.message || `${field} 不能小于 ${rule.min}`
      }
      if (rule.max !== undefined && Number(value) > rule.max) {
        return rule.message || `${field} 不能大于 ${rule.max}`
      }
      if (rule.custom && !rule.custom(value, form)) {
        return rule.message || `${field} 校验失败`
      }
    }
    return ''
  }

  function touch(field) {
    touched[field] = true
    errors[field] = validateField(field)
  }

  function validateAll() {
    let valid = true
    for (const key of Object.keys(rules)) {
      touched[key] = true
      errors[key] = validateField(key)
      if (errors[key]) valid = false
    }
    return valid
  }

  function reset() {
    Object.assign(form, initialData)
    for (const key of Object.keys(errors)) {
      errors[key] = ''
      touched[key] = false
    }
  }

  const isValid = computed(() => {
    for (const key of Object.keys(rules)) {
      if (validateField(key)) return false
    }
    return true
  })

  return { form, errors, touched, validateField, touch, validateAll, reset, isValid }
}

/**
 * Common validation rules factory
 */
export const v = {
  required: (message = '此项不能为空') => ({ required: true, message }),
  minLength: (n, message) => ({ minLength: n, message: message || `至少 ${n} 个字符` }),
  maxLength: (n, message) => ({ maxLength: n, message: message || `不能超过 ${n} 个字符` }),
  email: (message = '邮箱格式不正确') => ({
    pattern: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
    message
  }),
  phone: (message = '手机号格式不正确') => ({
    pattern: /^1[3-9]\d{9}$/,
    message
  }),
  min: (n, message) => ({ min: n, message: message || `不能小于 ${n}` }),
  max: (n, message) => ({ max: n, message: message || `不能大于 ${n}` }),
  pattern: (regex, message) => ({ pattern: regex, message: message || '格式不正确' }),
}
