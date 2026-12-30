import { Link } from '@tanstack/react-router'
import { ExternalLinkIcon, XIcon } from 'lucide-react'
import { useEffect, useRef, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Tooltip } from '@/components/ui/tooltip'
import { cn } from '@/lib/utils'

/** The panel that slides over the calendar (a full-height sheet on phones). It takes focus when it opens. */
export function PanelFrame({ children }: { children: ReactNode }) {
  const ref = useRef<HTMLElement>(null)
  useEffect(() => {
    ref.current?.querySelector<HTMLElement>('#event-panel-title')?.focus({ preventScroll: true })
  }, [])
  return (
    <aside
      ref={ref}
      aria-labelledby="event-panel-title"
      className="wc-panel-enter fixed inset-y-0 end-0 z-50 flex w-full flex-col border-s-2 border-primary/50 bg-card text-card-foreground shadow-2xl md:w-(--panel-width)"
    >
      {children}
    </aside>
  )
}

export function PanelHeader({
  title,
  onClose,
  page,
  actions,
  above,
  below,
  tabbed,
}: {
  title: string
  onClose: () => void
  /** The run that opens as a page of its own. */
  page?: { id: string; occurrence: string | null }
  /** Shown before the buttons that every panel has. */
  actions?: ReactNode
  above?: ReactNode
  below?: ReactNode
  /** Tabs follow, which bring their own line. */
  tabbed?: boolean
}) {
  const { t } = useTranslation()
  return (
    <header className={cn('px-5 pt-6', tabbed ? 'pb-4' : 'pb-3')}>
      {above ? <div className="mb-3 pe-20">{above}</div> : null}
      <div className="flex items-start gap-1">
        <h2 id="event-panel-title" tabIndex={-1} className="min-w-0 flex-1 text-xl leading-snug font-bold break-words text-primary outline-none">
          {title}
        </h2>
        {actions}
        {page ? (
          <Tooltip content={t('event.openPage')} side="bottom">
            <Button asChild variant="ghost" size="icon-sm">
              <Link
                to="/events/$eventId"
                params={{ eventId: page.id }}
                search={{ occurrence: page.occurrence ?? undefined }}
                target="_blank"
                rel="noopener"
                aria-label={t('event.openPage')}
              >
                <ExternalLinkIcon />
              </Link>
            </Button>
          </Tooltip>
        ) : null}
        <Button variant="ghost" size="icon-sm" onClick={onClose} aria-label={t('event.closePanel')} aria-keyshortcuts="Escape">
          <XIcon />
        </Button>
      </div>
      {below}
      {tabbed ? null : <hr className="wc-rule mt-2" />}
    </header>
  )
}
