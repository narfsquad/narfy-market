import type { Problem } from '@/api/types'

import { apiErrorsDe, apiFieldsDe } from './de'
import { currentLanguage, i18n } from './index'

const withFields = (message: string, fields: string[]) =>
  fields.length > 0 ? `${message}: ${fields.join(', ')}` : message

/** Message for a failed request in the current language, including invalid fields. */
export function describeProblem(status: number, problem: Problem | null): string {
  if (!problem) return i18n.t('common.requestFailed', { status })
  const { code, detail, errors = [] } = problem
  if (currentLanguage() === 'de') {
    // The API explains field errors in English only, so just name the fields.
    // "tags[0]" is the first tag.
    const names = errors.map(({ field }) => apiFieldsDe[field.replace(/\[.*/, '')] ?? field)
    return withFields(apiErrorsDe[code] ?? detail, [...new Set(names)])
  }
  return withFields(
    detail,
    errors.map((e) => `${e.field} ${e.message}`),
  )
}
