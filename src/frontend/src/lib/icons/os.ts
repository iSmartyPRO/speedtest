import { OS_CODES } from './os-codes'

const OS_ALIASES: Record<string, string> = {
  windows: 'windows11',
  macos: 'apple',
  ios: 'apple',
  chromeos: 'chrome',
}

export function osIconUrl(key?: string): string | null {
  if (!key) return '/icons/os/unknown.svg'
  const normalized = key.toLowerCase()
  const slug = OS_ALIASES[normalized] || normalized
  if ((OS_CODES as readonly string[]).includes(slug)) {
    return `/icons/os/${slug}.svg`
  }
  return '/icons/os/unknown.svg'
}

export function getOsIcon(key?: string) {
  return { url: osIconUrl(key) }
}

export const osList = [...OS_CODES].filter((k) => k !== 'unknown')
