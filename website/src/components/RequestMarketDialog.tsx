import { Lightbulb } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ApiError } from '@/api/client'
import { useCreateMarketRequest } from '@/api/hooks'

import { MarketForm } from './MarketForm'
import { Button, Modal } from './ui'

export function RequestMarketButton() {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const [formKey, setFormKey] = useState(0)
  const create = useCreateMarketRequest()

  return (
    <>
      <Button variant="secondary" onClick={() => setOpen(true)}>
        <Lightbulb className="size-4 text-copium" />
        {t('suggest.title')}
      </Button>
      <Modal open={open} onClose={() => setOpen(false)} title={t('suggest.title')}>
        <p className="mb-4 text-sm text-zinc-400">{t('suggest.intro')}</p>
        <MarketForm
          key={formKey}
          submitLabel={t('suggest.submit')}
          loading={create.isPending}
          onSubmit={(draft) =>
            create.mutate(draft, {
              onSuccess: () => {
                toast.success(t('suggest.success'))
                setOpen(false)
                setFormKey((k) => k + 1)
              },
              onError: (err) =>
                toast.error(err instanceof ApiError ? err.description : t('suggest.failed')),
            })
          }
        />
      </Modal>
    </>
  )
}
