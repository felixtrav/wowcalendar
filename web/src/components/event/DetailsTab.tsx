import { useState } from 'react'
import type { ScopeAsk } from './ScopeDialog'
import { useMeData } from '@/api/queries'
import type { EventDetail } from '@/api/types'
import type { FormatOptions } from '@/lib/time'
import { Attachments } from './Attachments'
import { EventForm } from './EventForm'
import { EventView } from './EventView'
import { RunActions } from './RunActions'
import { SignupCard } from './SignupCard'

export function DetailsTab({
  event,
  occurrence,
  fmt,
  onDirtyChange,
  onDeleted,
  scopePrompt,
  onOpenRoster,
}: {
  event: EventDetail
  occurrence: string | null
  fmt: FormatOptions
  onDirtyChange: (dirty: boolean) => void
  onDeleted: () => void
  scopePrompt: ScopeAsk
  onOpenRoster: () => void
}) {
  const me = useMeData()
  const [editing, setEditing] = useState(false)

  if (editing) {
    return (
      <div className="px-5 pt-4">
        <EventForm
          mode={{ kind: 'edit', event, occurrence }}
          fmt={fmt}
          scopePrompt={scopePrompt}
          onDirtyChange={onDirtyChange}
          onDone={() => {
            onDirtyChange(false)
            setEditing(false)
          }}
        />
      </div>
    )
  }

  return (
    <div className="flex min-h-full flex-col">
      <div className="grid flex-1 content-start gap-8 px-5 pt-6 pb-8">
        {event.rrule && !occurrence ? null : <SignupCard eventId={event.id} occurrence={occurrence} onOpen={onOpenRoster} />}
        <EventView event={event} fmt={fmt} canChangeOwner={me.permissions.admin && !event.deletedAt} />
        <Attachments event={event} />
      </div>
      <div className="sticky bottom-0 flex items-center gap-1.5 border-t border-border bg-card px-5 py-3">
        <RunActions event={event} occurrence={occurrence} scopePrompt={scopePrompt} onEdit={() => setEditing(true)} onDeleted={onDeleted} />
      </div>
    </div>
  )
}
