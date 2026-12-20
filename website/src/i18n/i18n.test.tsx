import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'

import { ApiError } from '@/api/client'
import type { Problem } from '@/api/types'
import { LanguageSwitch } from '@/components/LanguageSwitch'
import { OptionBars } from '@/components/OptionBars'
import { ProbabilityBar } from '@/components/ProbabilityBar'
import { formatMultiplier, formatRelative } from '@/lib/format'

import { de } from './de'
import { en } from './en'
import { setLanguage } from './index'

/** All texts by their full key. */
function flatten(node: object, prefix = ''): [string, string][] {
  return Object.entries(node).flatMap(([key, value]: [string, unknown]) =>
    typeof value === 'object' && value !== null
      ? flatten(value, `${prefix}${key}.`)
      : [[prefix + key, String(value)] satisfies [string, string]],
  )
}

/** Interpolated values and tags like {{name}} and <copium>. */
const slots = (text: string) => (text.match(/\{\{\w+\}\}|<\/?\w+\/?>/g) ?? []).toSorted()

const describeError = (code: string, errors?: Problem['errors']) =>
  new ApiError(400, {
    type: '',
    title: '',
    status: 400,
    instance: '',
    detail: 'english text',
    code,
    errors,
  }).description

afterEach(async () => {
  await act(() => setLanguage('en'))
  window.localStorage.clear()
})

describe('i18n', () => {
  it('uses the same values in both languages', () => {
    const german = new Map(flatten(de))
    const different = flatten(en)
      .filter(([key, text]) => slots(german.get(key) ?? '').join() !== slots(text).join())
      .map(([key]) => key)
    expect(different).toEqual([])
  })

  it('switches texts and number formats, and remembers the choice', async () => {
    render(
      <>
        <LanguageSwitch />
        <ProbabilityBar probability={0.73} />
        <OptionBars
          limit={1}
          options={[
            { id: 1, label: 'A', pool: 2, probability: 1 },
            { id: 2, label: 'B', pool: 0, probability: 0 },
          ]}
        />
      </>,
    )
    expect(screen.getByText('YES 73%')).toBeInTheDocument()
    expect(screen.getByText('+1 more answer')).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Auf Deutsch wechseln' }))
    expect(screen.getByText('JA 73 %')).toBeInTheDocument()
    expect(screen.getByText('+1 weitere Antwort')).toBeInTheDocument()
    expect(formatMultiplier(2.5)).toBe('2,50×')
    expect(formatRelative('2030-01-04T00:00:00Z', Date.parse('2030-01-01T00:00:00Z'))).toBe(
      'in 3 Tagen',
    )
    expect(document.documentElement.lang).toBe('de')
    expect(window.localStorage.getItem('language')).toBe('de')
  })

  it('translates API errors by code and falls back to the message of the API', async () => {
    await act(() => setLanguage('de'))
    expect(describeError('insufficient_funds')).toBe('Du hast nicht genug Copium')
    expect(describeError('brand_new_code')).toBe('english text')
    expect(
      describeError('validation_failed', [
        { field: 'title', message: 'is required' },
        { field: 'tags[0]', message: 'is invalid' },
        { field: 'tags[1]', message: 'is invalid' },
      ]),
    ).toBe('Einige Angaben sind ungültig: Frage, Tags')
    expect(new ApiError(502, null).description).toBe('Anfrage fehlgeschlagen (Status 502)')
  })
})
