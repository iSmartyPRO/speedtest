<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api/client'
import type { AuthMethods } from '@/types'
import OtpInput from '@/components/OtpInput.vue'

const { t } = useI18n()
const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

type AuthMode = 'password' | 'register' | 'email_otp' | 'whatsapp'

const authMethods = ref<AuthMethods>({ password: true, email_otp: false, whatsapp: false })
const mode = ref<AuthMode>('password')
const email = ref('')
const password = ref('')
const displayName = ref('')
const phone = ref('')
const otpCode = ref('')
const otpSent = ref(false)
const otpError = ref(false)
const error = ref('')
const loading = ref(false)
const otpInputRef = ref<InstanceType<typeof OtpInput> | null>(null)

const availableModes = computed(() => {
  const modes: { id: AuthMode; label: string }[] = []
  if (authMethods.value.password) modes.push({ id: 'password', label: t('auth.modePassword') })
  if (authMethods.value.email_otp) modes.push({ id: 'email_otp', label: t('auth.modeEmailOTP') })
  if (authMethods.value.whatsapp) modes.push({ id: 'whatsapp', label: 'WhatsApp' })
  return modes
})

const showModeTabs = computed(() => availableModes.value.length > 1)
const isOtpMode = computed(() => mode.value === 'email_otp' || mode.value === 'whatsapp')
const otpAccent = computed(() => (mode.value === 'whatsapp' ? '#25d366' : '#0ea5e9'))

const formattedPhone = computed(() => {
  const digits = phone.value.replace(/\D/g, '')
  if (!digits) return ''
  return `+${digits}`
})

function pickDefaultMode() {
  const first = availableModes.value[0]
  mode.value = first?.id ?? 'password'
}

onMounted(async () => {
  try {
    authMethods.value = await api.getAuthMethods()
  } catch {
    // Keep defaults
  }
  pickDefaultMode()
})

function switchMode(newMode: AuthMode) {
  mode.value = newMode
  error.value = ''
  otpSent.value = false
  otpCode.value = ''
  otpError.value = false
}

async function submitPassword() {
  error.value = ''
  loading.value = true
  try {
    if (mode.value === 'register') {
      await auth.register(email.value, password.value, displayName.value)
    } else {
      await auth.login(email.value, password.value)
    }
    router.push((route.query.redirect as string) || '/')
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : t('auth.authError')
  } finally {
    loading.value = false
  }
}

async function sendOTP() {
  error.value = ''
  loading.value = true
  try {
    if (mode.value === 'whatsapp') {
      await auth.requestWhatsAppOTP(phone.value)
    } else {
      await auth.requestEmailOTP(email.value)
    }
    otpSent.value = true
    otpCode.value = ''
    otpError.value = false
    await nextTick()
    otpInputRef.value?.focus()
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : t('auth.otpSendError')
  } finally {
    loading.value = false
  }
}

async function verifyOTP(code = otpCode.value) {
  if (loading.value || code.length !== 6) return

  error.value = ''
  otpError.value = false
  loading.value = true
  otpCode.value = code

  try {
    if (mode.value === 'whatsapp') {
      await auth.loginWhatsApp(phone.value, code)
    } else {
      await auth.loginEmailOTP(email.value, code)
    }
    router.push((route.query.redirect as string) || '/')
  } catch (e: unknown) {
    otpError.value = true
    error.value = e instanceof Error ? e.message : t('auth.invalidCode')
    otpCode.value = ''
    await nextTick()
    otpInputRef.value?.clear()
  } finally {
    loading.value = false
  }
}

function onOtpComplete(code: string) {
  verifyOTP(code)
}

function resetOtp() {
  otpSent.value = false
  otpCode.value = ''
  otpError.value = false
  error.value = ''
}
</script>

<template>
  <div class="container">
    <div
      class="card auth-card"
      :class="{
        'auth-card--whatsapp': mode === 'whatsapp',
        'auth-card--email': mode === 'email_otp',
      }"
    >
      <h1>
        {{
          mode === 'register'
            ? t('auth.register')
            : mode === 'whatsapp'
              ? t('auth.whatsappLogin')
              : mode === 'email_otp'
                ? t('auth.emailOTPLogin')
                : t('auth.login')
        }}
      </h1>

      <div v-if="showModeTabs" class="mode-tabs">
        <button
          v-for="m in availableModes"
          :key="m.id"
          type="button"
          :class="{ active: mode === m.id, 'mode-whatsapp': m.id === 'whatsapp', 'mode-email': m.id === 'email_otp' }"
          @click="switchMode(m.id)"
        >
          {{ m.label }}
        </button>
      </div>

      <p v-if="availableModes.length === 0" class="error">{{ t('auth.noMethods') }}</p>

      <!-- Password login / register -->
      <form v-else-if="mode === 'password' || mode === 'register'" @submit.prevent="submitPassword">
        <div v-if="mode === 'register'" class="form-group">
          <label>{{ t('auth.name') }}</label>
          <input v-model="displayName" type="text" :placeholder="t('auth.namePlaceholder')" />
        </div>
        <div class="form-group">
          <label>{{ t('auth.email') }}</label>
          <input v-model="email" type="email" required placeholder="email@example.com" />
        </div>
        <div class="form-group">
          <label>{{ t('auth.password') }}</label>
          <input v-model="password" type="password" required placeholder="••••••••" />
        </div>
        <p v-if="error" class="error">{{ error }}</p>
        <button type="submit" class="btn btn-primary" :disabled="loading" style="width:100%">
          {{ loading ? t('common.loading') : (mode === 'register' ? t('auth.signUp') : t('auth.signIn')) }}
        </button>
      </form>

      <!-- OTP flows: email & WhatsApp -->
      <div v-else-if="isOtpMode" class="otp-auth">
        <div v-if="!otpSent" class="otp-step">
          <div class="otp-hero">
            <div class="otp-icon" :style="{ '--accent': otpAccent }" aria-hidden="true">
              <svg v-if="mode === 'whatsapp'" viewBox="0 0 24 24" fill="currentColor">
                <path d="M17.472 14.382c-.297-.149-1.758-.867-2.03-.967-.273-.099-.471-.148-.67.15-.197.297-.767.966-.94 1.164-.173.199-.347.223-.644.075-.297-.15-1.255-.463-2.39-1.475-.883-.788-1.48-1.761-1.653-2.059-.173-.297-.018-.458.13-.606.134-.133.298-.347.446-.52.149-.174.198-.298.298-.497.099-.198.05-.371-.025-.52-.075-.149-.669-1.612-.916-2.207-.242-.579-.487-.5-.669-.51-.173-.008-.371-.01-.57-.01-.198 0-.52.074-.792.372-.272.297-1.04 1.016-1.04 2.479 0 1.462 1.065 2.875 1.213 3.074.149.198 2.096 3.2 5.077 4.487.709.306 1.262.489 1.694.625.712.227 1.36.195 1.871.118.571-.085 1.758-.719 2.006-1.413.248-.694.248-1.289.173-1.413-.074-.124-.272-.198-.57-.347m-5.421 7.403h-.004a9.87 9.87 0 01-5.031-1.378l-.361-.214-3.741.982.998-3.648-.235-.374a9.86 9.86 0 01-1.51-5.26c.001-5.45 4.436-9.884 9.888-9.884 2.64 0 5.122 1.03 6.988 2.898a9.825 9.825 0 012.893 6.994c-.003 5.45-4.435 9.884-9.885 9.884m8.413-18.297A11.815 11.815 0 0012.05 0C5.495 0 .16 5.335.157 11.892c0 2.096.547 4.142 1.588 5.945L.057 24l6.305-1.654a11.882 11.882 0 005.683 1.448h.005c6.554 0 11.89-5.335 11.893-11.893a11.821 11.821 0 00-3.48-8.413z" />
              </svg>
              <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75">
                <path stroke-linecap="round" stroke-linejoin="round" d="M21.75 6.75v10.5a2.25 2.25 0 01-2.25 2.25h-15a2.25 2.25 0 01-2.25-2.25V6.75m19.5 0A2.25 2.25 0 0019.5 4.5h-15a2.25 2.25 0 00-2.25 2.25m19.5 0v.243a2.25 2.25 0 01-1.07 1.916l-7.5 4.615a2.25 2.25 0 01-2.36 0L3.32 8.91a2.25 2.25 0 01-1.07-1.916V6.75" />
              </svg>
            </div>
            <p class="otp-lead">
              {{ mode === 'whatsapp' ? t('auth.whatsappLead') : t('auth.emailOTPLead') }}
            </p>
          </div>

          <form @submit.prevent="sendOTP">
            <div v-if="mode === 'whatsapp'" class="form-group">
              <label>{{ t('auth.phone') }}</label>
              <input v-model="phone" type="tel" required placeholder="79001234567" inputmode="tel" autocomplete="tel" />
              <small>{{ t('auth.phoneHint') }}</small>
            </div>
            <div v-else class="form-group">
              <label>{{ t('auth.email') }}</label>
              <input v-model="email" type="email" required placeholder="email@example.com" autocomplete="email" />
              <small>{{ t('auth.emailOTPHint') }}</small>
            </div>
            <p v-if="error" class="error">{{ error }}</p>
            <button
              type="submit"
              class="btn"
              :class="mode === 'whatsapp' ? 'btn-whatsapp' : 'btn-email'"
              :disabled="loading"
              style="width:100%"
            >
              {{ loading ? t('common.sending') : t('auth.sendCode') }}
            </button>
          </form>
        </div>

        <div v-else class="otp-step">
          <div class="otp-hero otp-hero--compact">
            <div class="otp-icon otp-icon--small" :style="{ '--accent': otpAccent }" aria-hidden="true">
              <svg v-if="mode === 'whatsapp'" viewBox="0 0 24 24" fill="currentColor">
                <path d="M17.472 14.382c-.297-.149-1.758-.867-2.03-.967-.273-.099-.471-.148-.67.15-.197.297-.767.966-.94 1.164-.173.199-.347.223-.644.075-.297-.15-1.255-.463-2.39-1.475-.883-.788-1.48-1.761-1.653-2.059-.173-.297-.018-.458.13-.606.134-.133.298-.347.446-.52.149-.174.198-.298.298-.497.099-.198.05-.371-.025-.52-.075-.149-.669-1.612-.916-2.207-.242-.579-.487-.5-.669-.51-.173-.008-.371-.01-.57-.01-.198 0-.52.074-.792.372-.272.297-1.04 1.016-1.04 2.479 0 1.462 1.065 2.875 1.213 3.074.149.198 2.096 3.2 5.077 4.487.709.306 1.262.489 1.694.625.712.227 1.36.195 1.871.118.571-.085 1.758-.719 2.006-1.413.248-.694.248-1.289.173-1.413-.074-.124-.272-.198-.57-.347m-5.421 7.403h-.004a9.87 9.87 0 01-5.031-1.378l-.361-.214-3.741.982.998-3.648-.235-.374a9.86 9.86 0 01-1.51-5.26c.001-5.45 4.436-9.884 9.888-9.884 2.64 0 5.122 1.03 6.988 2.898a9.825 9.825 0 012.893 6.994c-.003 5.45-4.435 9.884-9.885 9.884m8.413-18.297A11.815 11.815 0 0012.05 0C5.495 0 .16 5.335.157 11.892c0 2.096.547 4.142 1.588 5.945L.057 24l6.305-1.654a11.882 11.882 0 005.683 1.448h.005c6.554 0 11.89-5.335 11.893-11.893a11.821 11.821 0 00-3.48-8.413z" />
              </svg>
              <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75">
                <path stroke-linecap="round" stroke-linejoin="round" d="M21.75 6.75v10.5a2.25 2.25 0 01-2.25 2.25h-15a2.25 2.25 0 01-2.25-2.25V6.75m19.5 0A2.25 2.25 0 0019.5 4.5h-15a2.25 2.25 0 00-2.25 2.25m19.5 0v.243a2.25 2.25 0 01-1.07 1.916l-7.5 4.615a2.25 2.25 0 01-2.36 0L3.32 8.91a2.25 2.25 0 01-1.07-1.916V6.75" />
              </svg>
            </div>
            <p class="otp-lead">{{ mode === 'whatsapp' ? t('auth.enterCode') : t('auth.enterEmailCode') }}</p>
            <p class="otp-target">{{ mode === 'whatsapp' ? formattedPhone : email }}</p>
          </div>

          <div class="otp-section" :style="{ '--otp-accent': otpAccent }">
            <OtpInput
              ref="otpInputRef"
              v-model="otpCode"
              :disabled="loading"
              :error="otpError"
              @complete="onOtpComplete"
            />
            <div v-if="loading" class="otp-loading">
              <span class="otp-spinner" aria-hidden="true" />
              <span>{{ t('auth.verifyingCode') }}</span>
            </div>
            <p v-if="error" class="error otp-error">{{ error }}</p>
            <p v-else-if="mode === 'email_otp'" class="otp-hint">{{ t('auth.emailOTPLinkHint') }}</p>
            <p v-else class="otp-hint">{{ t('auth.otpAutoHint') }}</p>
          </div>

          <div class="otp-actions">
            <button type="button" class="btn-link" :style="{ color: otpAccent }" :disabled="loading" @click="resetOtp">
              {{ mode === 'whatsapp' ? t('auth.changeNumber') : t('auth.changeEmail') }}
            </button>
            <button type="button" class="btn-link" :style="{ color: otpAccent }" :disabled="loading" @click="sendOTP">
              {{ t('auth.sendCode') }}
            </button>
          </div>
        </div>
      </div>

      <p v-if="mode === 'password' && authMethods.password" class="toggle">
        <a href="#" @click.prevent="switchMode('register')">
          {{ t('auth.noAccount') }} {{ t('auth.switchToRegister') }}
        </a>
      </p>
      <p v-else-if="mode === 'register'" class="toggle">
        <a href="#" @click.prevent="switchMode('password')">
          {{ t('auth.hasAccount') }} {{ t('auth.switchToLogin') }}
        </a>
      </p>
    </div>
  </div>
</template>

<style scoped>
.container { max-width: 420px; margin: 0 auto; padding: 0 1.5rem; }
.auth-card h1 { text-align: center; margin-bottom: 1.5rem; }
.auth-card--whatsapp { border-color: color-mix(in srgb, #25d366 28%, var(--border)); }
.auth-card--email { border-color: color-mix(in srgb, #0ea5e9 28%, var(--border)); }

.mode-tabs { display: flex; gap: 0.5rem; margin-bottom: 1.5rem; flex-wrap: wrap; }
.mode-tabs button {
  flex: 1; min-width: 0; padding: 0.5rem; border: 1px solid var(--border);
  background: transparent; border-radius: 6px; cursor: pointer; color: var(--text-muted);
}
.mode-tabs button.active { background: var(--primary); color: #fff; border-color: var(--primary); }
.mode-tabs button.active.mode-whatsapp { background: #25d366; border-color: #25d366; color: #052e16; }
.mode-tabs button.active.mode-email { background: #0ea5e9; border-color: #0ea5e9; color: #fff; }

.toggle { text-align: center; margin-top: 1.5rem; font-size: 0.875rem; }
small { display: block; margin-top: 0.25rem; color: var(--text-muted); font-size: 0.75rem; }

.otp-hero { text-align: center; margin-bottom: 1.5rem; }
.otp-hero--compact { margin-bottom: 1.25rem; }
.otp-icon {
  --accent: #0ea5e9;
  width: 3.5rem; height: 3.5rem; margin: 0 auto 0.875rem;
  display: flex; align-items: center; justify-content: center; border-radius: 50%;
  background: linear-gradient(145deg, color-mix(in srgb, var(--accent) 22%, transparent), color-mix(in srgb, var(--accent) 8%, transparent));
  color: var(--accent);
}
.otp-icon svg { width: 1.75rem; height: 1.75rem; }
.otp-icon--small { width: 2.75rem; height: 2.75rem; margin-bottom: 0.75rem; }
.otp-icon--small svg { width: 1.35rem; height: 1.35rem; }
.otp-lead { color: var(--text-muted); font-size: 0.9rem; line-height: 1.5; }
.otp-target { margin-top: 0.35rem; font-size: 1.05rem; font-weight: 600; color: var(--text); word-break: break-all; }

.btn-whatsapp {
  background: linear-gradient(135deg, #25d366 0%, #1ebe57 100%);
  color: #052e16; font-weight: 600;
}
.btn-email {
  background: linear-gradient(135deg, #0ea5e9 0%, #6366f1 100%);
  color: #fff; font-weight: 600;
}

.otp-section { margin: 1.25rem 0 1rem; }
.otp-loading { display: flex; align-items: center; justify-content: center; gap: 0.625rem; margin-top: 1rem; color: var(--text-muted); font-size: 0.875rem; }
.otp-spinner {
  width: 1rem; height: 1rem;
  border: 2px solid color-mix(in srgb, var(--otp-accent, #0ea5e9) 25%, transparent);
  border-top-color: var(--otp-accent, #0ea5e9);
  border-radius: 50%; animation: spin 0.7s linear infinite;
}
.otp-hint { text-align: center; margin-top: 1rem; font-size: 0.8rem; color: var(--text-muted); }
.otp-error { text-align: center; margin-top: 1rem; }
.otp-actions { display: flex; justify-content: center; gap: 1.25rem; flex-wrap: wrap; margin-top: 0.5rem; }
.btn-link { background: none; border: none; padding: 0.25rem 0; font-size: 0.875rem; cursor: pointer; text-decoration: underline; text-underline-offset: 3px; }
.btn-link:disabled { opacity: 0.5; cursor: not-allowed; }
.otp-step { animation: fade-in 0.35s ease; }
@keyframes fade-in { from { opacity: 0; transform: translateY(8px); } to { opacity: 1; transform: translateY(0); } }
@keyframes spin { to { transform: rotate(360deg); } }
</style>
