import { BROWSER_CODES } from './browser-codes'

const BROWSER_ALIASES: Record<string, string> = {
  samsung: 'samsung-internet',
  ie: 'ie',
  yandex: 'yandex',
}

export function browserIconUrl(key?: string): string | null {
  if (!key) return '/icons/browsers/unknown.svg'
  const normalized = key.toLowerCase()
  const slug = BROWSER_ALIASES[normalized] || normalized
  if ((BROWSER_CODES as readonly string[]).includes(slug)) {
    return `/icons/browsers/${slug}.svg`
  }
  return '/icons/browsers/unknown.svg'
}

export function getBrowserIcon(key?: string) {
  return { url: browserIconUrl(key) }
}

export const browserList = [...BROWSER_CODES].filter((k) => k !== 'unknown')
