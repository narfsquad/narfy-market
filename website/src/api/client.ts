import type { Problem } from './types'

/** Error thrown for every non-2xx response, carrying the RFC 9457 problem. */
export class ApiError extends Error {
    readonly status: number
    readonly problem: Problem | null

    constructor(status: number, problem: Problem | null) {
        super(problem?.detail ?? `Request failed with status ${status}`)
        this.name = 'ApiError'
        this.status = status
        this.problem = problem
    }

    /** Human readable message including field level validation errors. */
    get description(): string {
        const fields = this.problem?.errors?.map((e) => `${e.field} ${e.message}`).join(', ')
        if (fields) return `${this.message}: ${fields}`
        return this.message
    }
}

interface RequestOptions {
    method?: 'GET' | 'POST' | 'PATCH' | 'DELETE'
    body?: unknown
    headers?: Record<string, string>
    signal?: AbortSignal
}

export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
    const headers: Record<string, string> = { Accept: 'application/json', ...options.headers }
    if (options.body !== undefined) headers['Content-Type'] = 'application/json'

    const response = await fetch(`/api/v1${path}`, {
        method: options.method ?? 'GET',
        headers,
        body: options.body === undefined ? undefined : JSON.stringify(options.body),
        credentials: 'same-origin',
        signal: options.signal,
    })

    if (!response.ok) {
        const isProblem = response.headers.get('Content-Type')?.includes('problem+json') ?? false
        const problem = isProblem ? ((await response.json()) as Problem) : null
        throw new ApiError(response.status, problem)
    }
    if (response.status === 204) return undefined as T
    return (await response.json()) as T
}
