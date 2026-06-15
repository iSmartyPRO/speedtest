import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { LocalesConfig, LocalesPublic } from '@/types'
import { api } from '@/api/client'
import {
  type LocaleCode,
  resolveInitialLocale,
  persistLocale,
  isLocaleCode,
  SUPPORTED_LOCALE_CODES,
} from '@/i18n'

export const useLocaleStore = defineStore('locale', () => {
  const publicConfig = ref<LocalesPublic | null>(null)
  const adminConfig = ref<LocalesConfig | null>(null)
  const ready = ref(false)

  const enabledLocales = computed(() => publicConfig.value?.locales ?? [])
  const orderedCodes = computed(() => enabledLocales.value.map(l => l.code))

  async function loadPublic() {
    publicConfig.value = await api.getLocales()
    return publicConfig.value
  }

  async function loadAdmin() {
    adminConfig.value = await api.getLocalesSettings()
    return adminConfig.value
  }

  async function saveAdmin(config: LocalesConfig) {
    adminConfig.value = await api.updateLocalesSettings(config)
    publicConfig.value = await api.getLocales()
    return adminConfig.value
  }

  function setLocale(i18n: { global: { locale: { value: string } } }, code: LocaleCode) {
    i18n.global.locale.value = code
    persistLocale(code)
  }

  function initAdminForm(): LocalesConfig {
    const cfg = adminConfig.value
    if (cfg) return structuredClone(cfg)
    return {
      enabled: [...SUPPORTED_LOCALE_CODES],
      order: [...SUPPORTED_LOCALE_CODES],
      default_mode: 'auto',
      default_locale: 'ru',
    }
  }

  return {
    publicConfig,
    adminConfig,
    ready,
    enabledLocales,
    orderedCodes,
    loadPublic,
    loadAdmin,
    saveAdmin,
    setLocale,
    initAdminForm,
    resolveInitialLocale,
    isLocaleCode,
  }
})
