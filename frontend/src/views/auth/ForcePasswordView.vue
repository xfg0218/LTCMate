<template>
  <div class="login-page">
    <div class="login-card">
      <div class="login-brand">
        <BrandLogo :size="48" class="login-logo" />
        <p class="login-brand-name">LTC<span style="color:var(--primary)">Mate</span></p>
        <h1>{{ $t('force.title') }}</h1>
        <p>{{ $t('force.subtitle') }}</p>
      </div>

      <div class="form-group">
        <label class="form-label">{{ $t('profile.newPassword') }}</label>
        <input class="form-input" type="password" v-model="password" :placeholder="$t('force.policyHint')" @keyup.enter="submit" />
      </div>

      <div class="form-group">
        <label class="form-label">{{ $t('profile.confirmPassword') }}</label>
        <input class="form-input" type="password" v-model="confirmPassword" @keyup.enter="submit" />
        <span v-if="confirmPassword && password !== confirmPassword" class="form-error-msg">{{ $t('profile.passwordMismatch') }}</span>
      </div>

      <div v-if="error" class="form-error" style="margin-bottom:12px">{{ error }}</div>

      <button class="btn btn-primary btn-lg" style="width:100%" @click="submit" :disabled="loading || !valid">
        {{ loading ? $t('common.saving') : $t('common.save') }}
      </button>
      <button class="btn btn-ghost" style="width:100%;margin-top:8px" @click="handleLogout">{{ $t('force.logout') }}</button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore, api } from '@/stores/app'
import BrandLogo from '@/components/BrandLogo.vue'

const router = useRouter()
const appStore = useAppStore()

const password = ref('')
const confirmPassword = ref('')
const error = ref('')
const loading = ref(false)

const valid = computed(() => password.value.length >= 8 && password.value === confirmPassword.value)

async function submit() {
  error.value = ''
  if (!valid.value) return
  loading.value = true
  try {
    await api.put('/auth/me', { password: password.value })
    appStore.markPasswordChanged()
    router.push('/workbench')
  } catch (e) {
    error.value = e.response?.data?.message || '修改失败'
  } finally {
    loading.value = false
  }
}

function handleLogout() {
  appStore.logout()
  router.push('/login')
}
</script>
