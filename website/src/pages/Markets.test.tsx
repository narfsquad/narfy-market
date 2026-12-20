import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'

import type { Market } from '@/api/types'
import { baseMarket } from '@/test/fixtures'
import { mockFetch, renderWithQuery } from '@/test/utils'

import { Markets } from './Markets'

const markets: Market[] = [
  { ...baseMarket, id: 1, title: 'Already bet', hasBet: true, tags: ['gaming'] },
  { ...baseMarket, id: 2, title: 'Not bet yet' },
  { ...baseMarket, id: 3, title: 'Waiting', status: 'closed' },
  { ...baseMarket, id: 4, title: 'Old', status: 'resolved', resolvedAt: '2029-02-01T00:00:00Z' },
  {
    ...baseMarket,
    id: 5,
    title: 'Recent',
    status: 'cancelled',
    resolvedAt: '2029-03-01T00:00:00Z',
  },
]

const titles = (container: HTMLElement) =>
  within(container)
    .queryAllByRole('heading', { level: 3 })
    .map((h) => h.textContent)

function setup() {
  mockFetch((url) => {
    if (url === '/api/v1/markets') return Response.json({ items: markets })
    if (url === '/api/v1/me') return Response.json({ id: 1, displayName: 'Max', balance: 0 })
    return Response.json({ items: [] })
  })
  renderWithQuery(
    <MemoryRouter>
      <Markets />
    </MemoryRouter>,
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('Markets', () => {
  it('lists open markets without a bet first and waiting ones in their own section', async () => {
    setup()
    expect(titles(await screen.findByRole('region', { name: 'Open' }))).toEqual([
      'Not bet yet',
      'Already bet',
    ])
    expect(titles(screen.getByRole('region', { name: 'Awaiting result' }))).toEqual(['Waiting'])
    expect(screen.queryByText('Old')).not.toBeInTheDocument()
  })

  it('shows settled markets in the history, latest first', async () => {
    setup()
    await screen.findByText('Waiting')
    await userEvent.click(screen.getByRole('button', { name: 'History' }))
    expect(titles(document.body)).toEqual(['Recent', 'Old'])
    await userEvent.click(screen.getByRole('button', { name: 'Back to open markets' }))
    expect(screen.getByText('Waiting')).toBeInTheDocument()
  })

  it('filters by tag', async () => {
    setup()
    const tag = await screen.findByRole('button', { name: '#gaming' })
    await userEvent.click(tag)
    expect(titles(document.body)).toEqual(['Already bet'])
    await userEvent.click(tag)
    expect(titles(document.body)).toHaveLength(3)
  })
})
