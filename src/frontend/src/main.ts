import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import './assets/style.css'
import { createAppI18n, DEFAULT_LOCALES_PUBLIC, resolveInitialLocale } from './i18n'
import { api } from './api/client'
import { useLocaleStore } from './stores/locale'
import { useThemeStore } from './stores/theme'
import type { LocalesPublic } from '@/types'

async function loadLocalesConfig(): Promise<LocalesPublic> {
  try {
    return await api.getLocales()
  } catch (err) {
    console.error('Failed to load locale settings, using defaults', err)
    return DEFAULT_LOCALES_PUBLIC
  }
}

async function bootstrap() {
  const pinia = createPinia()
  const localeStore = useLocaleStore(pinia)
  useThemeStore(pinia)

  const config = await loadLocalesConfig()
  localeStore.$patch({ publicConfig: config, ready: true })

  const initialLocale = resolveInitialLocale(config)
  const i18n = createAppI18n(initialLocale)

  const app = createApp(App)
  app.use(pinia)
  app.use(i18n)
  app.use(router)
  app.mount('#app')
}

bootstrap().catch((err) => {
  console.error('Application bootstrap failed', err)
  const root = document.getElementById('app')
  if (root) {
    root.innerHTML = '<p style="padding:2rem;font-family:sans-serif;color:#e2e8f0;background:#0f172a;min-height:100vh">Failed to load application. Please refresh the page.</p>'
  }
})
