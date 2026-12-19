<template>
  <div class="lm-page">
    <!-- 品牌展示区(桌面端左栏,移动端折叠) -->
    <aside class="lm-hero" aria-hidden="true">
      <div class="lm-hero-glow lm-hero-glow-a"></div>
      <div class="lm-hero-glow lm-hero-glow-b"></div>
      <div class="lm-hero-inner">
        <div class="lm-wordmark">
          <span class="lm-wordmark-ltc">LTC</span><span class="lm-wordmark-mate">Mate</span>
        </div>
        <p class="lm-hero-tagline">{{ $t('login.heroTagline') }}</p>

        <!-- 链路示意装饰:线索 → 现金 -->
        <div class="lm-pipeline" aria-hidden="true">
          <span class="lm-node">{{ $t('login.view.lead') }}</span>
          <span class="lm-link"></span>
          <span class="lm-node">{{ $t('login.view.opportunity') }}</span>
          <span class="lm-link"></span>
          <span class="lm-node">{{ $t('login.view.contract') }}</span>
          <span class="lm-link"></span>
          <span class="lm-node lm-node-hot">{{ $t('login.view.payment') }}</span>
        </div>

        <ul class="lm-points">
          <li>
            <span class="lm-point-dot"></span>
            <div><strong>{{ $t('login.point1Title') }}</strong><span>{{ $t('login.point1Desc') }}</span></div>
          </li>
          <li>
            <span class="lm-point-dot"></span>
            <div><strong>{{ $t('login.point2Title') }}</strong><span>{{ $t('login.point2Desc') }}</span></div>
          </li>
          <li>
            <span class="lm-point-dot"></span>
            <div><strong>{{ $t('login.point3Title') }}</strong><span>{{ $t('login.point3Desc') }}</span></div>
          </li>
        </ul>
      </div>
      <div class="lm-hero-foot">© {{ year }} LTCMate</div>
    </aside>

    <!-- 登录表单区 -->
    <main class="lm-panel">
      <div class="lm-card">
        <div class="lm-brand-sm">
          <BrandLogo :size="46" />
          <div>
            <h1 class="lm-title">LTC<span class="lm-title-mate">Mate</span></h1>
            <p class="lm-subtitle">{{ $t('login.subtitle') }}</p>
          </div>
        </div>

        <div class="form-group">
          <label class="form-label" for="lm-username">{{ $t('login.username') }}</label>
          <input id="lm-username" class="form-input" v-model="username" autocomplete="username"
            :placeholder="$t('login.usernamePlaceholder')" @keyup.enter="handleLogin" />
        </div>

        <div class="form-group">
          <label class="form-label" for="lm-password">{{ $t('login.password') }}</label>
          <div class="lm-pw-wrap">
            <input id="lm-password" class="form-input lm-pw-input" :type="showPassword ? 'text' : 'password'"
              v-model="password" autocomplete="current-password" :placeholder="$t('login.passwordPlaceholder')"
              @keyup.enter="handleLogin" />
            <button type="button" class="lm-pw-toggle" :aria-label="showPassword ? $t('login.hidePassword') : $t('login.showPassword')"
              @click="showPassword = !showPassword">
              {{ showPassword ? '🙈' : '👁' }}
            </button>
          </div>
        </div>

        <div v-if="totpRequired" class="form-group">
          <label class="form-label" for="lm-totp">{{ $t('login.totpCode') }}</label>
          <input id="lm-totp" class="form-input lm-totp-input" v-model="totpCode" inputmode="numeric"
            :placeholder="$t('login.totpPlaceholder')" maxlength="6" @keyup.enter="handleLogin" />
        </div>

        <div v-if="error" class="lm-error" role="alert">
          <span aria-hidden="true">⚠</span>{{ error }}
        </div>

        <button class="btn btn-primary btn-lg lm-submit" @click="handleLogin" :disabled="loading">
          <span v-if="loading" class="lm-spinner" aria-hidden="true"></span>
          {{ loading ? $t('login.logging') : $t('login.submit') }}
        </button>

        <p class="lm-foot">{{ $t('login.secureNote') }}</p>
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import BrandLogo from '@/components/BrandLogo.vue'

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()
const toast = useToast()

const username = ref('')
const password = ref('')
const totpCode = ref('')
const totpRequired = ref(false)
const showPassword = ref(false)
const errorKey = ref('')
const serverError = ref('')
const error = computed(() => serverError.value || (errorKey.value ? t(errorKey.value) : ''))
const loading = ref(false)
const year = new Date().getFullYear()

async function handleLogin() {
  errorKey.value = ''
  serverError.value = ''
  if (!username.value || !password.value) {
    errorKey.value = 'login.view.credentialsRequired'
    return
  }
  loading.value = true
  try {
    const result = await appStore.login({
      username: username.value,
      password: password.value,
      totpCode: totpCode.value || undefined
    })
    if (result.mustSetupTotp) {
      toast.warning(t('login.view.totpSetupRequired'))
    }
    router.push('/workbench')
  } catch (err) {
    // 已绑定 TOTP 的账号需要补充验证码（设计文档 §3.4）
    if (err.response?.data?.totpRequired) {
      totpRequired.value = true
    }
    if (err.response?.data?.message) {
      serverError.value = err.response.data.message
    } else if (err.response) {
      errorKey.value = 'login.view.failed'
    } else {
      // 无响应 = 后端不可达（未启动/重启初始化中），不要误导为密码错误
      errorKey.value = 'login.view.serviceUnavailable'
    }
  } finally {
    loading.value = false
  }
}
</script>
