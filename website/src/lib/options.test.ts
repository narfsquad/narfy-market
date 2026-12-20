import { describe, expect, it } from 'vitest'

import { optionColor } from './options'

describe('optionColor', () => {
  it('gives each of the 25 possible answers its own colour', () => {
    const colors = Array.from({ length: 25 }, (_, index) => optionColor(index))
    expect(new Set(colors).size).toBe(25)
  })
})
