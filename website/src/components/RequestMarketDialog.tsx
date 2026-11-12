import { Lightbulb } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { ApiError } from '@/api/client'
import { useCreateMarketRequest } from '@/api/hooks'

import { MarketForm } from './MarketForm'
import { Button, Modal } from './ui'

export function RequestMarketButton() {
    const [open, setOpen] = useState(false)
    const [formKey, setFormKey] = useState(0)
    const create = useCreateMarketRequest()

    return (
        <>
            <Button variant="secondary" onClick={() => setOpen(true)}>
                <Lightbulb className="size-4 text-copium" />
                Suggest a prediction
            </Button>
            <Modal open={open} onClose={() => setOpen(false)} title="Suggest a prediction">
                <p className="mb-4 text-sm text-zinc-400">
                    Got a hot take about the next year? Submit it and an admin will review it before
                    it goes live.
                </p>
                <MarketForm
                    key={formKey}
                    submitLabel="Submit for review"
                    loading={create.isPending}
                    onSubmit={(draft) =>
                        create.mutate(draft, {
                            onSuccess: () => {
                                toast.success('Suggestion submitted! The admins will take a look.')
                                setOpen(false)
                                setFormKey((k) => k + 1)
                            },
                            onError: (err) =>
                                toast.error(
                                    err instanceof ApiError ? err.description : 'Could not submit',
                                ),
                        })
                    }
                />
            </Modal>
        </>
    )
}
