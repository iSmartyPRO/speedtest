<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

const loading = ref(true)
const error = ref('')

onMounted(async () => {
  const token = route.query.token as string
  if (!token) {
    error.value = t('auth.invalidLink')
    loading.value = false
    return
  }

  try {
    await auth.loginEmailMagicLink(token)
    router.replace((route.query.redirect as string) || '/')
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : t('auth.invalidLink')
    loading.value = false
  }
})
</script>

<template>
  <div class="container">
    <div class="card auth-card">
      <div v-if="loading" class="state">
        <span class="spinner" aria-hidden="true" />
        <p>{{ t('auth.magicLinkLoading') }}</p>
      </div>
      <div v-else class="state state--error">
        <p class="error">{{ error }}</p>
        <router-link to="/login" class="btn btn-primary">{{ t('auth.backToLogin') }}</router-link>
      </div>
    </div>
  </div>
</template>

<style scoped>
.container { max-width: 420px; margin: 2rem auto; padding: 0 1.5rem; }
.state { text-align: center; padding: 2rem 1rem; }
.state--error { display: flex; flex-direction: column; gap: 1rem; align-items: center; }
.spinner {
  display: inline-block; width: 2rem; height: 2rem; margin-bottom: 1rem;
  border: 3px solid color-mix(in srgb, var(--primary) 25%, transparent);
  border-top-color: var(--primary); border-radius: 50%;
  animation: spin 0.8s linear infinite;
}
@keyframes spin { to { transform: rotate(360deg); } }
</style>
