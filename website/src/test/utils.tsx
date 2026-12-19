import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render } from '@testing-library/react'
import type { ReactNode } from 'react'

/** Renders with a fresh query client, so tests never share cached data. */
export function renderWithQuery(ui: ReactNode) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(<QueryClientProvider client={qc}>{ui}</QueryClientProvider>)
}

/** Replaces fetch. Call vi.unstubAllGlobals() after each test. */
export function mockFetch(handler: (url: string, init?: RequestInit) => Response) {
  const fn = vi.fn<(input: RequestInfo | URL, init?: RequestInit) => Promise<Response>>(
    (input, init) => {
      const url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url
      return Promise.resolve(handler(url, init))
    },
  )
  vi.stubGlobal('fetch', fn)
  return fn
}
