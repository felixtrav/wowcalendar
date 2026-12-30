import { useQueryClient } from '@tanstack/react-query'
import { PencilIcon, Trash2Icon } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import type { EditScope, EventDetail } from '@/api/types'
import { ConfirmDialog } from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Tooltip } from '@/components/ui/tooltip'
import { CancelRun } from './CancelRun'
import { deleteEventWithUndo } from './deleteEvent'
import type { ScopeAsk } from './ScopeDialog'
import { WatchButton } from './WatchButton'

/** What you can do with a run as a whole: follow, edit or delete it. */
export function RunActions({
  event,
  occurrence,
  scopePrompt,
  start,
  onEdit,
  onDeleted,
}: {
  event: EventDetail
  occurrence: string | null
  scopePrompt: ScopeAsk
  /** The button that starts the run, where it belongs with these; following then comes first. */
  start?: ReactNode
  onEdit: () => void
  onDeleted: () => void
}) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const [confirmDelete, setConfirmDelete] = useState(false)
  const p = event.permissions
  const recurring = !!(event.rrule || occurrence)

  const doDelete = async () => {
    let scope: EditScope | undefined
    if (recurring) {
      const s = await scopePrompt('delete')
      if (!s) return
      scope = s
    }
    if (await deleteEventWithUndo({ qc, ev: event, t, scope, occurrence })) onDeleted()
  }

  const watch = <WatchButton eventId={event.id} watching={event.watching} />

  return (
    <>
      {start ? watch : null}
      {p.edit ? (
        <Button size="sm" onClick={onEdit}>
          <PencilIcon aria-hidden />
          {t('common.edit')}
        </Button>
      ) : null}
      {start ?? watch}
      <div className="ms-auto flex items-center gap-1.5 empty:hidden">
        {p.delete ? (
          <Tooltip content={t('common.delete')}>
            <Button
              size="icon-sm"
              variant="ghost"
              className="text-muted-foreground hover:text-destructive"
              aria-label={t('common.delete')}
              onClick={() => (recurring ? void doDelete() : setConfirmDelete(true))}
            >
              <Trash2Icon aria-hidden />
            </Button>
          </Tooltip>
        ) : null}
        {p.edit && (occurrence || !event.rrule) ? <CancelRun eventId={event.id} occurrence={occurrence} title={event.title} /> : null}
      </div>
      <ConfirmDialog
        open={confirmDelete}
        onOpenChange={setConfirmDelete}
        title={t('event.deleteConfirmTitle', { title: event.title })}
        description={t('event.deleteConfirmBody')}
        confirmLabel={t('common.delete')}
        destructive
        onConfirm={() => void doDelete()}
      />
    </>
  )
}
