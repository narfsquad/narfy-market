import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'

import type { Market, Position } from '@/api/types'
import { mockFetch, renderWithQuery } from '@/test/utils'

import { BetPanel } from './BetPanel'

const market: Market = {
  id: 7,
  kind: 'binary',
  status: 'open',
  title: 'Will it snow?',
  description: '',
  unit: null,
  tolerance: null,
  closesAt: '2030-01-01T00:00:00Z',
  resolvedOutcome: null,
  resolvedValue: null,
  resolvedOptionId: null,
  resolutionNote: null,
  resolvedAt: null,
  createdAt: '2029-01-01T00:00:00Z',
  creator: { id: 1, displayName: 'Alice', avatarUrl: null },
  pool: { total: 0, yes: 0, no: 0, yesProbability: 0.5, participants: 0 },
  freeStake: 0,
  myStake: 0,
  tags: [],
  options: [],
}
const noPositions: Position[] = []

const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status })

/** Serves /me and the bets, returns a function listing the bets sent so far. */
function mockApi(placeWager: () => Response, balance = 500) {
  const fetch = mockFetch((url) => (url === '/api/v1/me' ? json({ balance }) : placeWager()))
  return () =>
    fetch.mock.calls
      .filter(([url]) => url === '/api/v1/markets/7/wagers')
      .map(([, init]) => ({
        body: init?.body,
        key: new Headers(init?.headers).get('Idempotency-Key'),
      }))
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('BetPanel', () => {
  it('reuses the idempotency key for a retry and takes a new one for the next bet', async () => {
    let failures = 1
    const bets = mockApi(() =>
      failures-- > 0
        ? new Response('', { status: 502 })
        : json({ wagerId: 1, balance: 490, replayed: false }, 201),
    )
    renderWithQuery(<BetPanel market={market} myPositions={noPositions} />)
    const amount = screen.getByRole('spinbutton', { name: /amount/i })
    await userEvent.click(screen.getByRole('button', { name: /^no/i }))
    await userEvent.type(amount, '10')
    const submit = await screen.findByRole('button', { name: 'Place bet' })

    await userEvent.click(submit)
    await waitFor(() => expect(submit).toBeEnabled())
    expect(bets()).toHaveLength(1)
    await userEvent.click(submit)
    await waitFor(() => expect(amount).toHaveValue(null))

    await userEvent.type(amount, '10')
    await userEvent.click(submit)
    await waitFor(() => expect(bets()).toHaveLength(3))

    const [first, retry, next] = bets()
    expect(first?.body).toBe('{"amount":10,"side":"no"}')
    expect(first?.key).toBeTruthy()
    expect(retry).toEqual(first)
    expect(next?.key).not.toBe(first?.key)
  })

  it('does not allow betting more than the balance', async () => {
    mockApi(() => json({}))
    renderWithQuery(<BetPanel market={market} myPositions={noPositions} />)
    // The button only offers a bet once the balance of 500 has loaded.
    await userEvent.type(screen.getByRole('spinbutton', { name: /amount/i }), '500')
    expect(await screen.findByRole('button', { name: 'Place bet' })).toBeEnabled()
    await userEvent.type(screen.getByRole('spinbutton', { name: /amount/i }), '1')
    expect(screen.getByRole('button', { name: 'Not enough Copium' })).toBeDisabled()
  })

  it('lets a broke user bet the free stake, but not more', async () => {
    const bets = mockApi(() => json({ wagerId: 1, balance: 0, replayed: false }, 201), 0)
    renderWithQuery(<BetPanel market={{ ...market, freeStake: 50 }} myPositions={noPositions} />)
    const amount = screen.getByRole('spinbutton', { name: /amount/i })
    await userEvent.type(amount, '51')
    expect(screen.getByRole('button', { name: 'Not enough Copium' })).toBeDisabled()

    await userEvent.click(screen.getByRole('button', { name: 'Free 50' }))
    await userEvent.click(screen.getByRole('button', { name: 'Place bet' }))
    await waitFor(() => expect(bets()).toHaveLength(1))
    expect(bets()[0]?.body).toBe('{"amount":50,"side":"yes"}')
  })

  it('shows no form once the market is closed', () => {
    mockApi(() => json({}))
    renderWithQuery(<BetPanel market={{ ...market, status: 'closed' }} myPositions={noPositions} />)
    expect(screen.getByText('Betting is closed')).toBeInTheDocument()
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })
})
