<template>
  <div class="aq-band">
    <header class="aq-head">
      <span class="aq-icon" aria-hidden="true">{{ icon }}</span>
      <div>
        <p class="aq-kicker">线索获取 · 获客渠道</p>
        <h1 class="aq-title">{{ title }}</h1>
        <p class="aq-desc">{{ desc }}</p>
      </div>
      <div class="aq-head-actions"><slot name="actions" /></div>
    </header>
    <div class="aq-stats">
      <div v-for="s in stats" :key="s.label" class="aq-stat" :class="s.tone || ''">
        <div class="aq-stat-label">{{ s.label }}</div>
        <div class="aq-stat-value">
          {{ s.value }}<span v-if="s.unit" class="aq-stat-unit">{{ s.unit }}</span>
        </div>
        <div v-if="s.hint" class="aq-stat-hint" :class="s.hintTone || ''">{{ s.hint }}</div>
      </div>
      <slot name="extra" />
    </div>
  </div>
</template>

<script setup>
defineProps({
  icon: { type: String, default: '◎' },
  title: { type: String, required: true },
  desc: { type: String, default: '' },
  stats: { type: Array, default: () => [] },
})
</script>

<style scoped>
.aq-band { display: flex; flex-direction: column; gap: var(--sp-4, 16px); }
.aq-head { display: flex; align-items: flex-start; gap: var(--sp-4); }
.aq-icon {
  flex: none;
  width: 44px; height: 44px;
  display: flex; align-items: center; justify-content: center;
  border-radius: var(--radius-md, 10px);
  background: linear-gradient(150deg, #0e7c66, #0a5f4e);
  color: #fff;
  font-size: 20px;
  box-shadow: 0 4px 12px rgba(14,124,102,.25);
}
.aq-kicker { font-size: 11px; letter-spacing: .06em; color: var(--primary); font-weight: 600; margin: 0 0 2px; }
.aq-title { font-family: var(--font-display); font-size: 21px; font-weight: 700; color: var(--ink); margin: 0; line-height: 1.25; }
.aq-desc { font-size: 13px; color: var(--text-secondary); margin: 3px 0 0; }
.aq-head-actions { margin-left: auto; display: flex; gap: 8px; flex-wrap: wrap; justify-content: flex-end; }

.aq-stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: var(--sp-3, 12px); }
.aq-stat {
  position: relative;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md, 10px);
  padding: 14px 14px 12px;
  min-width: 0;
  box-shadow: var(--shadow-card, none);
  transition: transform .16s cubic-bezier(.22,1,.36,1), box-shadow .16s cubic-bezier(.22,1,.36,1);
}
.aq-stat::before {
  content: '';
  position: absolute; top: 0; left: 14px; right: 14px; height: 3px;
  border-radius: 0 0 3px 3px;
  background: var(--border);
}
.aq-stat:hover { transform: translateY(-1px); box-shadow: 0 2px 8px rgba(28,31,39,.07), 0 1px 2px rgba(28,31,39,.05); }
.aq-stat.primary { border-color: rgba(14,124,102,.35); background: linear-gradient(150deg, #f2faf7, var(--surface)); }
.aq-stat.primary::before { background: linear-gradient(90deg, #0e7c66, #35a08a); }
.aq-stat.accent { border-color: rgba(232,176,75,.45); background: linear-gradient(150deg, #fdf8ec, var(--surface)); }
.aq-stat.accent::before { background: linear-gradient(90deg, #e8b04b, #f0c97e); }
.aq-stat.danger { border-color: rgba(204,63,65,.4); background: linear-gradient(150deg, #fdf4f4, var(--surface)); }
.aq-stat.danger::before { background: linear-gradient(90deg, #cc3f41, #e08a82); }
.aq-stat-label { font-size: 12px; color: var(--text-secondary); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.aq-stat-value {
  font-family: var(--font-display);
  font-size: 22px; font-weight: 700;
  color: var(--ink);
  margin-top: 4px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
}
.aq-stat-unit { font-size: 12px; font-weight: 500; color: var(--text-secondary); margin-left: 3px; }
.aq-stat-hint { font-size: 11px; color: var(--text-tertiary); margin-top: 3px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.aq-stat-hint.up { color: #0a7d55; }
.aq-stat-hint.down { color: #c03f41; }

@media (max-width: 800px) {
  .aq-head { flex-wrap: wrap; }
  .aq-head-actions { margin-left: 0; width: 100%; }
  .aq-stats { grid-template-columns: 1fr 1fr; }
}
</style>
