import { render, screen } from '@testing-library/react'

import { ProbabilityBar } from './ProbabilityBar'

describe('ProbabilityBar', () => {
    it('shows both sides as percentages', () => {
        render(<ProbabilityBar probability={0.73} />)
        expect(screen.getByText('YES 73%')).toBeInTheDocument()
        expect(screen.getByText('27% NO')).toBeInTheDocument()
        expect(screen.getByRole('meter')).toHaveAttribute('aria-valuenow', '73')
    })
})
