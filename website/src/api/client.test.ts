import { mockFetch } from '@/test/utils'

import { ApiError, api } from './client'

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('api client', () => {
  it('throws ApiError with the problem details', async () => {
    mockFetch(
      () =>
        new Response(
          JSON.stringify({
            status: 400,
            code: 'validation_failed',
            detail: 'some fields are invalid',
            errors: [{ field: 'title', message: 'is required' }],
          }),
          { status: 400, headers: { 'Content-Type': 'application/problem+json' } },
        ),
    )
    const err = await api('/market-requests', { method: 'POST', body: {} }).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    if (!(err instanceof ApiError)) return
    expect(err.problem?.code).toBe('validation_failed')
    expect(err.description).toBe('some fields are invalid: title is required')
  })

  it('handles errors that are not problem responses', async () => {
    mockFetch(() => new Response('<h1>Bad Gateway</h1>', { status: 502 }))
    await expect(api('/markets')).rejects.toMatchObject({ status: 502, problem: null })
  })

  it('sends JSON with the session cookie', async () => {
    const fetch = mockFetch(() => new Response(JSON.stringify({ ok: true }), { status: 200 }))
    await api('/market-requests', { method: 'POST', body: { title: 'x' } })
    const [url, init] = fetch.mock.calls[0] ?? []
    expect(url).toBe('/api/v1/market-requests')
    expect(init?.credentials).toBe('same-origin')
    expect(new Headers(init?.headers).get('Content-Type')).toBe('application/json')
  })
})
