import type { OrderItem } from '../types/order'

const NBSP = '\u00A0'

/**
 * Sums lineTotalKopecks strictly in integer kopecks for matched items only.
 * Pending items are excluded and never treated as 0 RUB offers.
 */
export function sumMatchedKopecks(items: readonly OrderItem[]): number {
  let total = 0
  for (const item of items) {
    if (item.status === 'matched' && item.lineTotalKopecks !== null) {
      total += item.lineTotalKopecks
    }
  }
  return total
}

/**
 * Formats integer kopecks into Russian ruble string with non-breaking spaces.
 * Whole rubles omit ",00" unless alwaysShowKopecks is true.
 */
export function formatRubles(
  kopecks: number,
  options: { alwaysShowKopecks?: boolean } = {},
): string {
  const isNegative = kopecks < 0
  const abs = Math.abs(Math.trunc(kopecks))
  const rubles = Math.floor(abs / 100)
  const kop = abs % 100

  const rubGrouped = rubles
    .toString()
    .replace(/\B(?=(\d{3})+(?!\d))/g, NBSP)

  const sign = isNegative ? '−' : ''
  if (kop === 0 && !options.alwaysShowKopecks) {
    return `${sign}${rubGrouped}${NBSP}₽`
  }
  const kopStr = kop.toString().padStart(2, '0')
  return `${sign}${rubGrouped},${kopStr}${NBSP}₽`
}

/**
 * Resolves a static asset path safely under Vite's BASE_URL (works in dev and GitHub Pages).
 */
export function resolveAssetUrl(relativePath: string, baseUrl: string = import.meta.env.BASE_URL): string {
  const cleanBase = baseUrl.endsWith('/') ? baseUrl : `${baseUrl}/`
  const cleanPath = relativePath.replace(/^\/+/, '')
  return `${cleanBase}${cleanPath}`
}
