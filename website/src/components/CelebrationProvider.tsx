import { lazy, Suspense, useCallback, useRef, useState, type ReactNode } from 'react'

import { burstFor, CelebrateContext, prefersReducedMotion, type Burst } from '@/lib/celebrate'

const CoinRain = lazy(() => import('@/three/CoinRain'))

// Time for the last launched coin to fly up and fall out of view.
const FLIGHT_MS = 2800

export function CelebrationProvider({ children }: { children: ReactNode }) {
    const [burst, setBurst] = useState<{ id: number; burst: Burst } | null>(null)
    const timer = useRef<number | undefined>(undefined)

    const celebrate = useCallback((amount: number, allIn: boolean) => {
        if (prefersReducedMotion()) return
        const next = burstFor(amount, allIn)
        window.clearTimeout(timer.current)
        setBurst((current) => ({ id: (current?.id ?? 0) + 1, burst: next }))
        timer.current = window.setTimeout(() => setBurst(null), FLIGHT_MS + next.spread * 1000)
    }, [])

    return (
        <CelebrateContext value={celebrate}>
            {children}
            {burst && (
                <Suspense fallback={null}>
                    <CoinRain key={burst.id} burst={burst.burst} />
                </Suspense>
            )}
        </CelebrateContext>
    )
}
