export function flagUrl(countryCode?: string): string | null {
  if (!countryCode || countryCode.length !== 2) return null
  const code = countryCode.toUpperCase()
  return `/icons/flags/${code}.svg`
}

export function countryCodeFromName(name?: string): string | null {
  if (!name) return null
  const map: Record<string, string> = {
    'россия': 'RU', 'russia': 'RU',
    'сша': 'US', 'usa': 'US', 'united states': 'US',
    'украина': 'UA', 'ukraine': 'UA',
    'германия': 'DE', 'germany': 'DE',
    'франция': 'FR', 'france': 'FR',
    'великобритания': 'GB', 'united kingdom': 'GB',
    'китай': 'CN', 'china': 'CN',
    'япония': 'JP', 'japan': 'JP',
    'казахстан': 'KZ', 'kazakhstan': 'KZ',
    'беларусь': 'BY', 'belarus': 'BY',
  }
  return map[name.toLowerCase()] || null
}
