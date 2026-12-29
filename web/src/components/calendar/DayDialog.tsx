import { Link } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { dayRange, type SpecialDay } from '@/lib/days'
import { DayIcon } from './DayIcon'

/** What an in-game event or guild day is about. */
export function DayDialog({ day, canEdit, onClose }: { day: SpecialDay; canEdit: boolean; onClose: () => void }) {
  const { t } = useTranslation()
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="max-w-md">
        <DialogHeader>
          <span
            className={`wc-day wc-day-${day.kind} inline-flex items-center gap-1.5 justify-self-start self-start border px-2 py-0.5 text-xs font-medium ${day.kind === 'world' ? 'rounded-full' : 'rounded-sm'}`}
          >
            <DayIcon kind={day.kind} className="wc-day-icon size-3.5" />
            {t(`days.kind.${day.kind}`)}
          </span>
          <DialogTitle>{day.title}</DialogTitle>
          <DialogDescription>
            {dayRange(day)}
            {day.repeats ? ` · ${t(day.repeats === 'week' ? 'days.everyWeek' : 'days.everyYear')}` : null}
          </DialogDescription>
        </DialogHeader>
        {day.note ? <p className="text-sm break-words whitespace-pre-wrap">{day.note}</p> : null}
        {day.kind === 'world' ? <p className="text-xs text-muted-foreground">{t('days.worldNote')}</p> : null}
        {day.kind === 'guild' && canEdit ? (
          <DialogFooter>
            <Button asChild variant="outline" size="sm">
              <Link to="/admin/days">{t('days.manage')}</Link>
            </Button>
          </DialogFooter>
        ) : null}
      </DialogContent>
    </Dialog>
  )
}
