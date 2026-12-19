<template>
  <div class="page-view">
    <div class="pf-layout">
      <!-- ═══ 左:身份卡 ═══ -->
      <aside class="pf-side">
        <!-- 头图 + 头像 -->
        <div class="pf-hero">
          <div class="pf-hero-glow"></div>
          <div class="pf-avatar">{{ userInitial }}</div>
          <div class="pf-name">{{ appStore.userName }}</div>
          <div class="pf-role">{{ appStore.userRole }}<span v-if="appStore.isAdmin" class="pf-admin-chip">Admin</span></div>
        </div>
        <!-- 元信息 -->
        <ul class="pf-meta">
          <li>
            <span class="pf-meta-label">{{ $t('admin.username') }}</span>
            <span class="pf-meta-value pf-mono">{{ appStore.user?.username }}</span>
          </li>
          <li>
            <span class="pf-meta-label">{{ $t('admin.status') }}</span>
            <span class="pf-status-chip ok"><i></i>{{ $t('admin.active') }}</span>
          </li>
          <li>
            <span class="pf-meta-label">{{ $t('admin.createdAt') }}</span>
            <span class="pf-meta-value">{{ formatDate(appStore.user?.createdAt) }}</span>
          </li>
        </ul>
        <!-- 安全概览 -->
        <div class="pf-security">
          <h4 class="pf-sec-title">{{ $t('profile.settingsView.accountSecurity') }}</h4>
          <div class="pf-sec-row">
            <span>{{ $t('profile.settingsView.totp') }}</span>
            <span class="pf-sec-state" :class="appStore.user?.totpEnabled ? 'on' : 'off'">
              {{ appStore.user?.totpEnabled ? $t('profile.totpEnabled') : $t('profile.totpNotSet') }}
            </span>
          </div>
          <div class="pf-sec-row">
            <span>{{ $t('profile.settingsView.accountStatus') }}</span>
            <span class="pf-sec-state on">{{ $t('profile.settingsView.normal') }}</span>
          </div>
          <div class="pf-sec-bar">
            <div class="pf-sec-fill" :style="{ width: securityScore + '%' }" :class="securityScore >= 80 ? 'good' : securityScore >= 40 ? 'mid' : 'low'"></div>
          </div>
          <p class="pf-sec-hint">
            {{ appStore.user?.totpEnabled ? $t('profile.settingsView.securityGood') : $t('profile.settingsView.enableTotpHint') }}
          </p>
        </div>
      </aside>

      <!-- ═══ 右:分节表单 ═══ -->
      <main class="pf-main">
        <div class="page-header pf-pagehead">
          <div>
            <h1 class="page-title">{{ $t('profile.title') }}</h1>
            <p class="page-subtitle">{{ $t('profile.subtitle') }}</p>
          </div>
        </div>

        <!-- ① 基本信息 -->
        <section class="pf-card">
          <header class="pf-card-h">
            <h3><span class="pf-ic">👤</span>{{ $t('profile.editInfo') }}</h3>
            <span class="pf-card-sub">{{ $t('profile.settingsView.contactHint') }}</span>
          </header>
          <div class="pf-grid2">
            <div class="form-group">
              <label class="form-label">{{ $t('admin.name') }}</label>
              <input class="form-input" v-model="form.name" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('admin.phone') }}</label>
              <input class="form-input" v-model="form.phone" />
            </div>
            <div class="form-group pf-col-span">
              <label class="form-label">{{ $t('admin.email') }}</label>
              <input class="form-input" v-model="form.email" type="email" />
            </div>
          </div>
        </section>

        <!-- ② 修改密码 -->
        <section class="pf-card">
          <header class="pf-card-h">
            <h3><span class="pf-ic">🔑</span>{{ $t('profile.changePassword') }}</h3>
            <span class="pf-card-sub">{{ $t('profile.leaveBlank') }}</span>
          </header>
          <div class="pf-grid2">
            <div class="form-group">
              <label class="form-label">{{ $t('profile.newPassword') }}</label>
              <div class="pf-pw-wrap">
                <input class="form-input pf-pw-input" :type="showPwd ? 'text' : 'password'" v-model="form.password" />
                <button type="button" class="pf-eye" :aria-label="showPwd ? $t('profile.settingsView.hidePassword') : $t('profile.settingsView.showPassword')" @click="showPwd = !showPwd">{{ showPwd ? '🙈' : '👁' }}</button>
              </div>
              <div v-if="form.password" class="pwd-strength">
                <div class="pwd-strength-bar">
                  <div class="pwd-strength-fill" :class="`strength-${pwdStrength.level}`"></div>
                </div>
                <span class="pwd-strength-label" :class="`strength-text-${pwdStrength.level}`">
                  {{ $t(`admin.passwordStrength.${pwdStrength.level}`) }}
                </span>
              </div>
              <p class="pf-policy" :class="{ ok: meetsPolicy }">{{ $t('profile.settingsView.passwordPolicy') }}</p>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('profile.confirmPassword') }}</label>
              <input class="form-input" :type="showPwd ? 'text' : 'password'" v-model="form.confirmPassword" />
              <span v-if="passwordMismatch" class="form-error-msg">{{ $t('profile.passwordMismatch') }}</span>
              <span v-else-if="form.confirmPassword && !passwordMismatch" class="pf-ok-msg">✓ {{ $t('profile.settingsView.passwordsMatch') }}</span>
            </div>
          </div>
        </section>

        <!-- ③ TOTP -->
        <section class="pf-card">
          <header class="pf-card-h">
            <h3><span class="pf-ic">🛡</span>{{ $t('profile.totp') }}</h3>
            <span v-if="appStore.user?.totpEnabled" class="badge badge-success">{{ $t('profile.totpEnabled') }}</span>
          </header>
          <p v-if="appStore.user?.totpEnabled" class="pf-totp-hint-ok">{{ $t('profile.totpEnabledHint') }}</p>
          <template v-else>
            <p class="pf-totp-hint">{{ $t('profile.totpHint') }}</p>
            <div v-if="totpSetup.secret" class="pf-totp-setup">
              <div class="pf-totp-secret">
                <span class="pf-totp-secret-label">{{ $t('profile.settingsView.secret') }}</span>
                <code>{{ totpSetup.secret }}</code>
                <button type="button" class="pf-copy" @click="copyText(totpSetup.secret, 'profile.settingsView.secretCopied')">{{ $t('profile.settingsView.copy') }}</button>
              </div>
              <div class="pf-totp-secret" style="margin-top:8px">
                <span class="pf-totp-secret-label">otpauth</span>
                <code class="pf-totp-url">{{ totpSetup.url }}</code>
                <button type="button" class="pf-copy" @click="copyText(totpSetup.url, 'profile.settingsView.linkCopied')">{{ $t('profile.settingsView.copy') }}</button>
              </div>
              <p class="pf-totp-step">{{ $t('profile.totpUrlHint') }}</p>
              <div class="pf-totp-verify">
                <input class="form-input pf-totp-code" v-model="totpCode" :placeholder="$t('login.totpPlaceholder')" maxlength="6" inputmode="numeric" />
                <button class="btn btn-primary" :disabled="totpSaving || totpCode.length < 6" @click="verifyTotp">
                  {{ totpSaving ? $t('common.saving') : $t('profile.totpVerify') }}
                </button>
              </div>
            </div>
            <button v-else class="btn btn-outline" :disabled="totpSaving" @click="setupTotp">
              {{ totpSaving ? $t('common.saving') : $t('profile.totpSetup') }}
            </button>
          </template>
        </section>

        <!-- 吸底保存栏 -->
        <div class="pf-savebar" :class="{ show: dirty }">
          <span class="pf-savebar-hint">{{ dirtyHint }}</span>
          <div>
            <button class="btn btn-outline" :disabled="saving" @click="resetForm">{{ $t('profile.settingsView.discard') }}</button>
            <button class="btn btn-primary" :disabled="saving || passwordMismatch" @click="handleSave">
              {{ saving ? $t('common.saving') : $t('common.save') }}
            </button>
          </div>
        </div>
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import { api } from '@/stores/app'

const { t } = useI18n()
const appStore = useAppStore()
const toast = useToast()
const showPwd = ref(false)

const saving = ref(false)
const initial = reactive({
  name: appStore.user?.name || '',
  email: appStore.user?.email || '',
  phone: appStore.user?.phone || ''
})
const form = reactive({
  name: appStore.user?.name || '',
  email: appStore.user?.email || '',
  phone: appStore.user?.phone || '',
  password: '',
  confirmPassword: ''
})

// 脏检查:字段与初始值比较(密码任填即为脏)
const dirty = computed(() =>
  form.name !== initial.name || form.email !== initial.email ||
  form.phone !== initial.phone || !!form.password || !!form.confirmPassword
)
const dirtyHint = computed(() => form.password ? t('profile.settingsView.unsavedPassword') : t('profile.settingsView.unsavedProfile'))
function resetForm() {
  form.name = initial.name; form.email = initial.email; form.phone = initial.phone
  form.password = ''; form.confirmPassword = ''
}

// 密码策略提示:≥8 位 + 大小写 + 数字(与后端策略一致)
const meetsPolicy = computed(() =>
  form.password.length >= 8 && /[A-Z]/.test(form.password) && /[a-z]/.test(form.password) && /\d/.test(form.password)
)

// 安全分:TOTP 50 + 密码强度 50(供左卡进度条)
const securityScore = computed(() => {
  let s = 0
  if (appStore.user?.totpEnabled) s += 50
  if (form.password ? meetsPolicy.value : true) s += 50
  return s
})

const pwdStrength = reactive({ level: 'weak', score: 0 })

const userInitial = computed(() => {
  const name = appStore.userName
  return name ? name.charAt(0).toUpperCase() : '?'
})

const passwordMismatch = computed(() => {
  return form.password && form.confirmPassword && form.password !== form.confirmPassword
})

watch(() => form.password, (pwd) => {
  if (!pwd) {
    pwdStrength.level = 'weak'
    pwdStrength.score = 0
    return
  }
  let score = 0
  if (pwd.length >= 6) score++
  if (pwd.length >= 10) score++
  if (/[A-Z]/.test(pwd) && /[a-z]/.test(pwd)) score++
  if (/\d/.test(pwd)) score++
  if (/[^A-Za-z0-9]/.test(pwd)) score++
  if (score <= 2) pwdStrength.level = 'weak'
  else if (score <= 3) pwdStrength.level = 'medium'
  else pwdStrength.level = 'strong'
  pwdStrength.score = score
})

function formatDate(dateStr) {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  if (isNaN(d.getTime())) return '-'
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function copyText(text, tipKey) {
  navigator.clipboard?.writeText(text).then(() => toast.success(t(tipKey))).catch(() => {})
}

async function handleSave() {
  if (passwordMismatch.value) return
  saving.value = true
  try {
    const payload = {
      name: form.name,
      email: form.email,
      phone: form.phone
    }
    if (form.password) payload.password = form.password
    const res = await api.put('/auth/me', payload)
    // Update local user data
    appStore.user = res.data.data
    localStorage.setItem('ltc.user', JSON.stringify(appStore.user))
    initial.name = form.name; initial.email = form.email; initial.phone = form.phone
    toast.success(t('profile.settingsView.updated'))
    form.password = ''
    form.confirmPassword = ''
    pwdStrength.level = 'weak'
    pwdStrength.score = 0
  } catch (e) {
    toast.error(e.response?.data?.message || t('profile.settingsView.updateFailed'))
  } finally {
    saving.value = false
  }
}

// ─── TOTP 双因子绑定(设计文档 §3.3) ───

const totpSetup = reactive({ secret: '', url: '' })
const totpCode = ref('')
const totpSaving = ref(false)

async function setupTotp() {
  totpSaving.value = true
  try {
    const res = await api.post('/auth/totp/setup')
    totpSetup.secret = res.data.data.secret
    totpSetup.url = res.data.data.url
  } catch (e) {
    toast.error(e.response?.data?.message || t('profile.settingsView.totpSetupFailed'))
  } finally {
    totpSaving.value = false
  }
}

async function verifyTotp() {
  if (!totpCode.value) return
  totpSaving.value = true
  try {
    await api.post('/auth/totp/verify', { code: totpCode.value })
    appStore.user = { ...appStore.user, totpEnabled: true }
    localStorage.setItem('ltc.user', JSON.stringify(appStore.user))
    toast.success(t('profile.settingsView.totpEnabled'))
    totpSetup.secret = ''
    totpSetup.url = ''
    totpCode.value = ''
  } catch (e) {
    toast.error(e.response?.data?.message || t('profile.settingsView.invalidCode'))
  } finally {
    totpSaving.value = false
  }
}
</script>

<style scoped>
/* ═══ 布局:左身份卡 + 右表单 ═══ */
.pf-layout {
  display: grid;
  grid-template-columns: 280px minmax(0, 1fr);
  gap: 20px;
  align-items: start;
}

/* ── 左侧身份卡 ── */
.pf-side {
  position: sticky;
  top: 16px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md, 12px);
  overflow: hidden;
}
.pf-hero {
  position: relative;
  padding: 28px 20px 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  background:
    radial-gradient(300px 140px at 85% -20%, rgba(232,176,75,.22), transparent 65%),
    radial-gradient(260px 130px at 10% 120%, rgba(10,95,78,.35), transparent 60%),
    linear-gradient(160deg, #0e7c66, #0a5f4e);
}
.pf-hero-glow {
  position: absolute;
  top: -60px; right: -40px;
  width: 180px; height: 180px;
  background: radial-gradient(circle, rgba(255,255,255,.12), transparent 70%);
  border-radius: 50%;
}
.pf-avatar {
  position: relative;
  width: 72px; height: 72px;
  border-radius: 50%;
  background: rgba(255,255,255,.16);
  border: 2px solid rgba(255,255,255,.75);
  color: #fff;
  display: grid;
  place-items: center;
  font-size: 26px;
  font-weight: 700;
  margin-bottom: 10px;
}
.pf-name { font-family: var(--font-display); font-size: 18px; font-weight: 700; color: #fff; }
.pf-role { font-size: 12px; color: rgba(255,255,255,.75); margin-top: 3px; display: flex; align-items: center; gap: 6px; }
.pf-admin-chip {
  font-size: 10px; font-weight: 700;
  background: rgba(232,176,75,.9); color: #5c3d07;
  border-radius: 999px; padding: 1px 8px;
}
.pf-meta { list-style: none; margin: 0; padding: 14px 18px; display: flex; flex-direction: column; gap: 10px; }
.pf-meta li { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
.pf-meta-label { font-size: 12px; color: var(--text-tertiary); flex: none; }
.pf-meta-value { font-size: 13px; color: var(--text-secondary); font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.pf-mono { font-family: var(--font-mono, monospace); }
.pf-status-chip { display: inline-flex; align-items: center; gap: 5px; font-size: 12px; color: var(--success, #10b981); font-weight: 600; }
.pf-status-chip i { width: 7px; height: 7px; border-radius: 50%; background: var(--success, #10b981); }

/* 安全概览 */
.pf-security { padding: 14px 18px 16px; border-top: 1px solid var(--border); }
.pf-sec-title { font-size: 12px; font-weight: 700; color: var(--ink); margin: 0 0 10px; letter-spacing: .03em; }
.pf-sec-row { display: flex; justify-content: space-between; align-items: center; font-size: 12.5px; color: var(--text-secondary); padding: 4px 0; }
.pf-sec-state { font-size: 12px; font-weight: 600; }
.pf-sec-state.on { color: var(--success, #10b981); }
.pf-sec-state.off { color: var(--warning, #d97706); }
.pf-sec-bar { height: 6px; background: var(--surface-2, #f1efe9); border-radius: 3px; overflow: hidden; margin-top: 10px; }
.pf-sec-fill { height: 100%; border-radius: 3px; transition: width .3s, background .3s; }
.pf-sec-fill.good { background: linear-gradient(90deg, #0a7d55, #10b981); }
.pf-sec-fill.mid { background: linear-gradient(90deg, #b45309, #d97706); }
.pf-sec-fill.low { background: linear-gradient(90deg, #b91c1c, #ef4444); }
.pf-sec-hint { font-size: 11px; color: var(--text-tertiary); margin: 8px 0 0; }

/* ── 右侧 ── */
.pf-pagehead { margin-bottom: 16px; }
.pf-main { min-width: 0; }

.pf-card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md, 12px);
  padding: 18px 20px;
  margin-bottom: 16px;
}
.pf-card-h {
  display: flex;
  align-items: baseline;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}
.pf-card-h h3 { font-size: 14.5px; font-weight: 700; color: var(--ink); margin: 0; display: flex; align-items: center; gap: 8px; }
.pf-ic { font-size: 15px; }
.pf-card-sub { font-size: 12px; color: var(--text-tertiary); }
.pf-grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 14px 16px; }
.pf-col-span { grid-column: 1 / -1; }

/* 密码可见切换 */
.pf-pw-wrap { position: relative; }
.pf-pw-input { padding-right: 40px; width: 100%; }
.pf-eye {
  position: absolute; right: 4px; top: 50%;
  transform: translateY(-50%);
  width: 30px; height: 30px;
  display: flex; align-items: center; justify-content: center;
  border: none; background: transparent; border-radius: 6px;
  cursor: pointer; font-size: 14px; opacity: .6;
}
.pf-eye:hover { opacity: 1; background: var(--surface-hover, #f1efe9); }

/* 策略提示 */
.pf-policy { font-size: 11.5px; color: var(--text-tertiary); margin: 6px 0 0; }
.pf-policy.ok { color: var(--success, #10b981); }
.pf-ok-msg { font-size: 12px; color: var(--success, #10b981); margin-top: 5px; display: block; }

/* ── TOTP ── */
.pf-totp-hint { font-size: 13px; color: var(--text-secondary); margin: 0 0 12px; line-height: 1.6; }
.pf-totp-hint-ok { font-size: 13px; color: var(--text-secondary); margin: 0; }
.pf-totp-setup { max-width: 560px; }
.pf-totp-secret {
  display: flex;
  align-items: center;
  gap: 10px;
  background: var(--surface-2, #f6f5f2);
  border: 1px dashed var(--border);
  border-radius: 8px;
  padding: 8px 12px;
}
.pf-totp-secret-label { flex: none; font-size: 11px; font-weight: 600; color: var(--text-tertiary); }
.pf-totp-secret code { font-size: 13px; font-weight: 600; letter-spacing: .06em; color: var(--ink); word-break: break-all; }
.pf-totp-url { font-size: 10.5px; }
.pf-copy { margin-left: auto; flex: none; border: 1px solid var(--border); background: var(--surface); border-radius: 6px; padding: 3px 10px; font-size: 12px; color: var(--text-secondary); cursor: pointer; }
.pf-copy:hover { color: var(--primary); border-color: var(--primary); }
.pf-totp-step { font-size: 12px; color: var(--text-tertiary); margin: 8px 0 10px; }
.pf-totp-verify { display: flex; gap: 10px; }
.pf-totp-code {
  width: 180px;
  font-family: var(--font-mono, monospace);
  font-size: 16px;
  letter-spacing: .3em;
  text-align: center;
}

/* ── 吸底保存栏 ── */
.pf-savebar {
  position: sticky;
  bottom: 12px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  background: var(--surface);
  border: 1px solid rgba(14,124,102,.35);
  border-radius: var(--radius-md, 12px);
  box-shadow: 0 6px 20px rgba(28,31,39,.14);
  padding: 10px 18px;
  opacity: 0;
  transform: translateY(8px);
  pointer-events: none;
  transition: all .22s;
}
.pf-savebar.show { opacity: 1; transform: none; pointer-events: auto; }
.pf-savebar-hint { font-size: 12.5px; color: var(--text-secondary); }
.pf-savebar > div { display: flex; gap: 8px; }

/* 密码强度(沿用) */
.pwd-strength { display: flex; align-items: center; gap: 8px; margin-top: 8px; }
.pwd-strength-bar { flex: 1; height: 4px; background: var(--surface-2, #f1efe9); border-radius: 2px; overflow: hidden; }
.pwd-strength-fill { height: 100%; border-radius: 2px; transition: width .3s, background .3s; }
.strength-weak { width: 33%; background: var(--danger, #ef4444); }
.strength-medium { width: 66%; background: var(--warning, #f59e0b); }
.strength-strong { width: 100%; background: var(--success, #10b981); }
.pwd-strength-label { font-size: 12px; font-weight: 600; white-space: nowrap; }
.strength-text-weak { color: var(--danger, #ef4444); }
.strength-text-medium { color: var(--warning, #f59e0b); }
.strength-text-strong { color: var(--success, #10b981); }

.form-error-msg { font-size: 12px; color: var(--danger, #ef4444); margin-top: 5px; display: block; }
.badge { display: inline-block; padding: 2px 10px; border-radius: 100px; font-size: 12px; font-weight: 600; }
.badge-success { background: color-mix(in srgb, var(--success, #10b981) 15%, transparent); color: var(--success, #10b981); }

@media (max-width: 860px) {
  .pf-layout { grid-template-columns: 1fr; }
  .pf-side { position: static; }
  .pf-grid2 { grid-template-columns: 1fr; }
}
</style>
