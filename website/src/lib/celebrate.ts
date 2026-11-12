import { createContext, useContext } from 'react'

export interface Burst {
    /** Number of coins in the fountain. */
    coins: number
    /** Seconds over which the coins are launched. Big bets come in waves. */
    spread: number
    /** Multiplier for launch speed, big bets shoot higher. */
    power: number
}

export const MIN_COINS = 10
export const MAX_COINS = 500

/**
 * Bigger bets, bigger fountain. The count grows sub-linearly: 10 Copium is a
 * small sprinkle (~24 coins), 100 (~80) and 1000 (~270) clearly feel bigger.
 * Going all in always gets the maximum.
 */
export function burstFor(amount: number, allIn: boolean): Burst {
    if (allIn) return { coins: MAX_COINS, spread: 2, power: 1.25 }
    const coins = Math.round(7 * Math.pow(Math.max(amount, 1), 0.53))
    const clamped = Math.min(MAX_COINS, Math.max(MIN_COINS, coins))
    return {
        coins: clamped,
        spread: Math.min(1.5, clamped / 300),
        power: 1 + Math.min(0.2, clamped / 2500),
    }
}

/** Celebrates a placed bet with a coin fountain sized to the bet. */
export const CelebrateContext = createContext<(amount: number, allIn: boolean) => void>(
    () => undefined,
)

export function useCelebrate() {
    return useContext(CelebrateContext)
}

export function prefersReducedMotion() {
    return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}
