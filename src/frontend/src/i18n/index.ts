import { createI18n } from 'vue-i18n'
import ru from './locales/ru'
import en from './locales/en'
import tr from './locales/tr'
import ky from './locales/ky'

export const SUPPORTED_LOCALE_CODES = ['ru', 'en', 'tr', 'ky'] as const
export type LocaleCode = (typeof SUPPORTED_LOCALE_CODES)[number]

export const messages = { ru, en, tr, ky }

const STORAGE_KEY = 'locale'

export const DEFAULT_LOCALES_PUBLIC = {
  locales: [
    { code: 'ru', name: 'Russian', native_name: 'Русский' },
    { code: 'en', name: 'English', native_name: 'English' },
    { code: 'tr', name: 'Turkish', native_name: 'Türkçe' },
    { code: 'ky', name: 'Kyrgyz', native_name: 'Кыргызча' },
  ],
  default_mode: 'auto' as const,
  default_locale: 'ru',
}

export function detectBrowserLocale(enabled: string[]): LocaleCode {
  const langs = navigator.languages?.length ? navigator.languages : [navigator.language]
  for (const lang of langs) {
    const base = lang.split('-')[0].toLowerCase()
    if (enabled.includes(base) && isLocaleCode(base)) {
      return base
    }
  }
  const fallback = enabled.find(isLocaleCode)
  return fallback || 'ru'
}

export function isLocaleCode(code: string): code is LocaleCode {
  return SUPPORTED_LOCALE_CODES.includes(code as LocaleCode)
}

/** ISO 3166-1 alpha-2 flag for each UI locale */
export function localeFlagCode(locale: string): string | null {
  const map: Record<LocaleCode, string> = {
    ru: 'RU',
    en: 'GB',
    tr: 'TR',
    ky: 'KG',
  }
  return isLocaleCode(locale) ? map[locale] : null
}

export function resolveInitialLocale(
  config: { locales?: { code: string }[]; default_mode?: string; default_locale?: string },
): LocaleCode {
  const enabled = (config.locales ?? DEFAULT_LOCALES_PUBLIC.locales).map(l => l.code)
  if (!enabled.length) return 'ru'
  const stored = localStorage.getItem(STORAGE_KEY)
  if (stored && enabled.includes(stored) && isLocaleCode(stored)) {
    return stored
  }
  if (config.default_mode === 'auto') {
    return detectBrowserLocale(enabled)
  }
  const def = config.default_locale
  if (enabled.includes(def) && isLocaleCode(def)) {
    return def
  }
  return detectBrowserLocale(enabled)
}

export function createAppI18n(locale: LocaleCode) {
  return createI18n({
    legacy: false,
    locale,
    fallbackLocale: 'ru',
    messages,
  })
}

export function persistLocale(code: LocaleCode) {
  localStorage.setItem(STORAGE_KEY, code)
}

export { STORAGE_KEY }
