import { evenTicks } from './ticks'

describe('evenTicks', () => {
  it('spreads ticks evenly including both ends', () => {
    expect(evenTicks(0, 100)).toEqual([0, 25, 50, 75, 100])
  })

  it('never repeats a tick on tiny or empty ranges', () => {
    expect(evenTicks(1000, 1002)).toEqual([1000, 1001, 1002])
    expect(evenTicks(1000, 1000)).toEqual([1000])
  })
})
