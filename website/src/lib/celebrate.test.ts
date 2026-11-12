import { burstFor, MAX_COINS, MIN_COINS } from './celebrate'

describe('burstFor', () => {
    it('grows with the amount', () => {
        const amounts = [1, 10, 100, 1000, 3000]
        const coins = amounts.map((a) => burstFor(a, false).coins)
        expect(coins).toEqual(coins.toSorted((a, b) => a - b))
        expect(new Set(coins).size).toBe(coins.length)
    })

    it('stays within bounds', () => {
        expect(burstFor(0, false).coins).toBeGreaterThanOrEqual(MIN_COINS)
        expect(burstFor(1_000_000, false).coins).toBe(MAX_COINS)
    })

    it('goes all out for all-in bets', () => {
        const allIn = burstFor(5, true)
        expect(allIn.coins).toBe(MAX_COINS)
        expect(allIn.spread).toBeGreaterThan(burstFor(1_000_000, false).spread)
    })
})
