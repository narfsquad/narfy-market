import { screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'

import { mockFetch, renderWithQuery } from '@/test/utils'

import { Layout } from './Layout'

const pendingUrl = '/api/v1/admin/market-requests?status=pending'

function setup({ isAdmin = true, pending = 0 }) {
  const fetch = mockFetch((url) => {
    if (url === '/api/v1/me')
      return Response.json({ id: 1, displayName: 'Max', avatarUrl: null, balance: 0, isAdmin })
    return Response.json({ items: Array.from({ length: pending }, (_, id) => ({ id })) })
  })
  renderWithQuery(
    <MemoryRouter>
      <Layout />
    </MemoryRouter>,
  )
  return fetch
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('Layout', () => {
  it('shows the number of pending suggestions on the admin link', async () => {
    setup({ pending: 3 })
    const link = await screen.findByRole('link', { name: 'Admin, 3 pending suggestions' })
    expect(link).toHaveTextContent('3')
  })

  it('caps the badge at 9+ but keeps the exact count in the label', async () => {
    setup({ pending: 12 })
    const link = await screen.findByRole('link', { name: 'Admin, 12 pending suggestions' })
    expect(link).toHaveTextContent('9+')
  })

  it('shows no badge without pending suggestions', async () => {
    const fetch = setup({ pending: 0 })
    const link = await screen.findByRole('link', { name: 'Admin' })
    await waitFor(() => expect(fetch.mock.calls.map(([url]) => url)).toContain(pendingUrl))
    expect(link).toHaveTextContent(/^Admin$/)
  })

  it('does not load suggestions for other users', async () => {
    const fetch = setup({ isAdmin: false, pending: 3 })
    await screen.findByRole('link', { name: 'Your portfolio' })
    expect(screen.queryByRole('link', { name: /Admin/ })).not.toBeInTheDocument()
    expect(fetch.mock.calls.map(([url]) => url)).not.toContain(pendingUrl)
  })
})
