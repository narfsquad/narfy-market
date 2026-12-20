import { currentLanguage } from '@/i18n'

const createFormats = (locale: string, dateLocale: string) => ({
  compact: new Intl.NumberFormat(locale, { notation: 'compact', maximumFractionDigits: 1 }),
  whole: new Intl.NumberFormat(locale),
  percent: new Intl.NumberFormat(locale, { style: 'percent', maximumFractionDigits: 0 }),
  decimal: new Intl.NumberFormat(locale, { maximumFractionDigits: 2 }),
  fixed: new Intl.NumberFormat(locale, { minimumFractionDigits: 2, maximumFractionDigits: 2 }),
  dateTime: new Intl.DateTimeFormat(dateLocale, { dateStyle: 'medium', timeStyle: 'short' }),
  tick: new Intl.DateTimeFormat(dateLocale, {
    day: '2-digit',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  }),
  relative: new Intl.RelativeTimeFormat(locale, { numeric: 'auto' }),
})

const formats = { en: createFormats('en', 'en-GB'), de: createFormats('de', 'de') }

// Components using these have to call useTranslation, so that they render
// again when the language changes.
const current = () => formats[currentLanguage()]

export const formatCopium = (n: number) =>
  (Math.abs(n) >= 100_000 ? current().compact : current().whole).format(n)
export const formatPercent = (n: number) => current().percent.format(n)
export const formatNumber = (n: number) => current().decimal.format(n)
export const formatMultiplier = (n: number) => `${current().fixed.format(n)}×`
export const formatDate = (iso: string) => current().dateTime.format(new Date(iso))
/** Short date and time for chart axes. */
export const formatTick = (t: number) => current().tick.format(t)

const units: [Intl.RelativeTimeFormatUnit, number][] = [
  ['year', 365 * 24 * 3600],
  ['month', 30 * 24 * 3600],
  ['week', 7 * 24 * 3600],
  ['day', 24 * 3600],
  ['hour', 3600],
  ['minute', 60],
]

/** "in 3 days", "2 hours ago", ... */
export function formatRelative(iso: string, now = Date.now()) {
  const { relative } = current()
  const seconds = (new Date(iso).getTime() - now) / 1000
  for (const [unit, size] of units) {
    if (Math.abs(seconds) >= size) return relative.format(Math.round(seconds / size), unit)
  }
  return relative.format(Math.round(seconds), 'second')
}

export function formatValue(value: number, unit: string | null) {
  if (!unit) return formatNumber(value)
  return `${formatNumber(value)} ${unit}`
}
