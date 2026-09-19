export function isTerminal(ticket) {
  return ['resolved', 'verified', 'closed'].includes(ticket.status)
}

function clockAt(ticket, now) {
  return ticket.status === 'waiting' ? Date.parse(ticket.slaPausedAt) : now
}

export function isOverdue(ticket, now = Date.now()) {
  const due = Date.parse(ticket.slaDueAt)
  const clock = clockAt(ticket, now)
  return !isTerminal(ticket) && Number.isFinite(due) && Number.isFinite(clock) && due < clock
}

export function slaCountdown(ticket, now = Date.now()) {
  if (isTerminal(ticket)) return ticket.status === 'closed' ? '已关闭' : '已解决'
  if (ticket.status === 'waiting' && !ticket.slaPausedAt) return '已暂停（历史起点未记录）'
  if (!ticket.slaDueAt) return ticket.status === 'waiting' ? '已暂停' : '-'
  const ms = Date.parse(ticket.slaDueAt) - clockAt(ticket, now)
  if (!Number.isFinite(ms)) return '-'
  const paused = ticket.status === 'waiting'
  if (ms < 0) return (paused ? '已暂停 · 暂停前已超时 ' : '已超时 ') + Math.round(-ms / 3600000) + 'h'
  const hours = ms / 3600000
  const left = hours >= 24 ? Math.round(hours / 24) + 'd' : hours.toFixed(1) + 'h'
  return (paused ? '已暂停 · 剩余 ' : '') + left
}

export function slaClass(ticket) {
  if (isOverdue(ticket) || ticket.slaBreached) return 'sla-overdue'
  if (ticket.slaWarnStage === '80') return 'sla-warn80'
  if (ticket.slaWarnStage === '50') return 'sla-warn50'
  return ''
}

export function ticketStatusOptions(status, editing) {
  if (!editing) return ['open', 'waiting']
  const next = {
    open: ['assigned', 'in_progress', 'waiting', 'resolved', 'escalated'],
    assigned: ['in_progress', 'waiting', 'resolved', 'escalated'],
    in_progress: ['waiting', 'resolved', 'escalated'],
    waiting: ['open', 'assigned', 'in_progress', 'resolved', 'escalated'],
    escalated: ['in_progress', 'waiting', 'resolved'],
    reopened: ['assigned', 'in_progress', 'waiting', 'resolved', 'escalated'],
    resolved: ['reopened'], verified: ['reopened'], closed: ['reopened'],
  }
  return [status, ...(next[status] || [])]
}

export function ticketEditPayload(form) {
  const keys = ['status', 'priority', 'assigneeId', 'resolution', 'complaintLevel']
  return Object.fromEntries(keys.filter(key => form[key] !== undefined).map(key => [key, form[key]]))
}
