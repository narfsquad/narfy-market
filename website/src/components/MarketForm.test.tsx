import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'

import type { MarketDraft } from '@/api/types'

import { MarketForm } from './MarketForm'

function setup(tags: string[] = []) {
  const onSubmit = vi.fn<(draft: MarketDraft) => void>()
  render(
    <MarketForm initial={{ title: 'Old title', tags }} submitLabel="Save" onSubmit={onSubmit} />,
  )
  return {
    input: screen.getByLabelText('Tags'),
    onSubmit,
    submittedTags: async () => {
      await userEvent.click(screen.getByRole('button', { name: 'Save' }))
      return onSubmit.mock.calls[0]?.[0].tags
    },
  }
}

const pills = () =>
  screen
    .queryAllByRole('button', { name: /^Remove tag/ })
    .map((b) => b.getAttribute('aria-label')?.replace('Remove tag ', ''))

describe('MarketForm tags', () => {
  it('turns text into pills on comma and enter, without submitting', async () => {
    const { input, onSubmit } = setup()
    await userEvent.type(input, '#Gaming,lan party{Enter}gaming,')
    expect(pills()).toEqual(['gaming', 'lan party'])
    expect(input).toHaveValue('')
    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('submits text that is no pill yet', async () => {
    const { input, submittedTags } = setup(['gaming'])
    await userEvent.type(input, 'lan party')
    expect(await submittedTags()).toEqual(['gaming', 'lan party'])
  })

  it('removes tags by button and backspace', async () => {
    const { input, submittedTags } = setup(['a', 'b', 'c'])
    await userEvent.click(screen.getByRole('button', { name: 'Remove tag a' }))
    expect(input).toHaveFocus()
    await userEvent.keyboard('{Backspace}')
    expect(await submittedTags()).toEqual(['b'])
  })

  it('splits pasted lists and stops at five tags', async () => {
    const { input } = setup()
    await userEvent.click(input)
    await userEvent.paste('a, b, c, d, e, f, g')
    expect(pills()).toEqual(['a', 'b', 'c', 'd', 'e'])
    expect(input).toHaveAttribute('readonly')
  })
})
