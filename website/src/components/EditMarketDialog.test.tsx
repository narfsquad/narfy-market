import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'

import type { Market } from '@/api/types'
import { baseMarket } from '@/test/fixtures'
import { mockFetch, renderWithQuery } from '@/test/utils'

import { EditMarketDialog } from './EditMarketDialog'

const numeric: Market = {
  ...baseMarket,
  id: 7,
  kind: 'numeric',
  status: 'closed',
  title: 'Old title',
  unit: '€',
  tolerance: 500,
  closesAt: '2020-01-01T12:00:30Z',
  tags: ['gaming'],
}

function setup(market: Market) {
  const fetch = mockFetch(() => Response.json(market))
  const onClose = vi.fn<() => void>()
  renderWithQuery(<EditMarketDialog market={market} onClose={onClose} />)
  return { fetch, onClose }
}

// jsdom has no modal dialogs.
function showModal(this: HTMLDialogElement) {
  this.open = true
}

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = showModal
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('EditMarketDialog', () => {
  it('leaves out an untouched closing time, so closed markets stay editable', async () => {
    const { fetch, onClose } = setup(numeric)
    const title = screen.getByLabelText('Question')
    await userEvent.clear(title)
    await userEvent.type(title, 'New title')
    await userEvent.click(screen.getByRole('button', { name: 'Save changes' }))
    await waitFor(() => expect(onClose).toHaveBeenCalled())

    const [url, init] = fetch.mock.calls[0] ?? []
    expect(url).toBe('/api/v1/admin/markets/7')
    expect(init?.method).toBe('PATCH')
    expect(init?.body).toBe(
      JSON.stringify({ title: 'New title', description: '', tags: ['gaming'], unit: '€' }),
    )
  })

  it('locks the tolerance once somebody has bet', () => {
    setup({ ...numeric, pool: { ...numeric.pool, participants: 1 } })
    expect(screen.getByLabelText(/Tolerance/)).toBeDisabled()
  })
})
