import { Link, useParams } from '@tanstack/react-router'
import { ArrowLeftIcon, ChevronDownIcon, ExternalLinkIcon, KeyRoundIcon } from 'lucide-react'
import { useDeferredValue, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useCatalog } from '@/api/queries'
import { BossKey, BossKeyLegend } from '@/components/game/BossList'
import { PlanLink } from '@/components/game/PlanLink'
import { NotFound } from '@/components/layout/NotFound'
import { Page, PageHeader } from '@/components/layout/PageHeader'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { addStrings } from '@/i18n'
import strings from '@/i18n/raid.json'
import { cn } from '@/lib/utils'
import { itemUrl, npcUrl, pageUrl, raidGuide, searchDrops, type Drop } from '@/lib/raidLoot'
import { useViewer } from '@/lib/useViewer'

addStrings(strings)

/** The game's item quality colors, which run types wear too. */
const QUALITY: Record<string, string> = { epic: 'var(--run-raid-20)', rare: 'var(--run-raid-10)', uncommon: 'var(--run-dungeon-5)' }

/** Everything to know about one raid: its bosses, what they and the trash drop, and where to read more. */
export function RaidPage() {
  const { t } = useTranslation()
  const { raidId } = useParams({ from: '/raids/$raidId' })
  const raid = useCatalog().instance(raidId)
  const canPlan = !!useViewer().me?.permissions.createEvent
  const [search, setSearch] = useState('')
  const searching = !!search.trim()
  // A search opens what it finds; what was opened by hand stays open afterwards.
  const [opened, setOpened] = useState<string[]>([])
  const [closedInSearch, setClosedInSearch] = useState<string[]>([])
  const isOpen = (id: string) => (searching ? !closedInSearch.includes(id) : opened.includes(id))
  const toggle = (id: string) => {
    const flip = (l: string[]) => (l.includes(id) ? l.filter((x) => x !== id) : [...l, id])
    if (searching) setClosedInSearch(flip)
    else setOpened(flip)
  }
  const find = (text: string) => {
    setSearch(text)
    setClosedInSearch([])
  }
  // Closed cards get their drops right after the page shows, so that they open at once.
  const ready = useDeferredValue(true, false)
  const guide = raidGuide(raidId)
  if (!raid || !guide) return <NotFound />

  const all = [...raid.bosses.flatMap((b) => guide.bosses[b.id]?.drops ?? []), ...guide.trash]
  const sources = [
    ...raid.bosses.map((boss) => ({ id: boss.id, name: boss.name, boss, npcs: guide.bosses[boss.id]?.npcs ?? [], drops: guide.bosses[boss.id]?.drops ?? [] })),
    ...(guide.trash.length ? [{ id: 'trash', name: t('raid.trash'), boss: null, npcs: [], drops: guide.trash }] : []),
  ].map((s) => ({ ...s, drops: searchDrops(s.drops, search) }))
  const shown = sources.filter((s) => s.drops.length)
  return (
    <Page wide>
      <Link to="/raids" className="mb-4 inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground">
        <ArrowLeftIcon className="size-4" aria-hidden />
        {t('raid.back')}
      </Link>
      <PageHeader
        title={raid.name}
        description={`${t('raids.players', { sizes: raid.sizes.join(' / ') })} · ${t('game.level', { level: raid.maxLevel })} · ${raid.zone}`}
        actions={canPlan ? <PlanLink instance={raid} /> : null}
      />
      <div className="grid items-start gap-6 lg:grid-cols-[1fr_16rem]">
        <aside className="grid gap-6 text-sm lg:sticky lg:top-6 lg:order-2">
          {raid.attunement ? (
            <p className="flex items-start gap-1.5">
              <KeyRoundIcon className="mt-0.5 size-3.5 shrink-0 text-primary" aria-hidden />
              {raid.attunement}
            </p>
          ) : null}
          <nav aria-labelledby="raid-links">
            <h2 id="raid-links" className="mb-2 font-bold">
              {t('raid.links')}
            </h2>
            <ul className="grid gap-1.5">
              {guide.links.map((l) => (
                <li key={l.path}>
                  <Wowhead href={pageUrl(l.path)}>{l.label}</Wowhead>
                </li>
              ))}
            </ul>
          </nav>
          {sources.length > 1 ? (
            <nav aria-labelledby="raid-bosses" className="max-lg:hidden">
              <h2 id="raid-bosses" className="mb-2 font-bold">
                {t('raid.jump')}
              </h2>
              <ol className="grid gap-1.5">
                {sources.map((s) => (
                  <li key={s.id}>
                    {s.drops.length ? (
                      <a href={`#${s.id}`} onClick={() => (isOpen(s.id) ? undefined : toggle(s.id))} className="underline-offset-2 hover:underline">
                        {s.name}
                      </a>
                    ) : (
                      <span className="text-muted-foreground/60">{s.name}</span>
                    )}
                  </li>
                ))}
              </ol>
            </nav>
          ) : null}
        </aside>

        <div className="min-w-0">
          <div role="search" className="mb-4 flex flex-wrap items-center gap-x-4 gap-y-2 text-sm">
            <h2 className="text-xl font-bold">{t('raid.drops')}</h2>
            <Input
              type="search"
              value={search}
              onChange={(e) => find(e.target.value)}
              placeholder={t('raid.findPlaceholder')}
              aria-label={t('raid.find')}
              className="w-full sm:w-72"
            />
            <p role="status" className="text-muted-foreground tabular-nums sm:ms-auto">
              {t('raid.count', { shown: shown.reduce((n, s) => n + s.drops.length, 0), total: all.length })}
            </p>
          </div>
          {shown.length ? (
            <div className="grid gap-4">
              {shown.map((s) => (
                <section key={s.id} id={s.id} aria-labelledby={`${s.id}-h`} className="relative scroll-mt-4 rounded-lg border border-border bg-card px-5 py-4">
                  <header className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
                    <h3 id={`${s.id}-h`} className="text-lg font-bold text-primary">
                      {/* Clickable all over the header; links lie on top. */}
                      <button
                        type="button"
                        aria-expanded={isOpen(s.id)}
                        aria-controls={`${s.id}-drops`}
                        onClick={() => toggle(s.id)}
                        className="inline-flex cursor-pointer items-center gap-2 text-start after:absolute after:inset-x-0 after:top-0 after:h-15"
                      >
                        <ChevronDownIcon className={cn('size-4 shrink-0 transition-transform', !isOpen(s.id) && '-rotate-90')} aria-hidden />
                        {s.name}
                      </button>
                      {s.boss?.optional ? <span className="font-sans text-xs font-normal text-muted-foreground"> {t('raids.secret')}</span> : null}
                      {s.boss?.key ? <BossKey name={s.boss.key} /> : null}
                    </h3>
                    {s.npcs.length ? (
                      <p className="relative z-10 flex flex-wrap gap-x-3 text-sm font-bold">
                        {s.npcs.map((n) => (
                          <Wowhead key={n.id} href={npcUrl(n.id)} label={t('raid.onWowhead', { name: n.name ?? s.name })}>
                            {n.name ?? t('raid.links')}
                          </Wowhead>
                        ))}
                      </p>
                    ) : (
                      <p className="text-sm text-muted-foreground">{t('raid.trashHint')}</p>
                    )}
                  </header>
                  <div id={`${s.id}-drops`} hidden={!isOpen(s.id)}>
                    <ul className="mt-3 grid gap-x-8 text-sm sm:grid-cols-2">
                      {ready || isOpen(s.id) ? s.drops.map((d) => <DropRow key={d.id} drop={d} />) : null}
                    </ul>
                  </div>
                </section>
              ))}
              <BossKeyLegend instance={raid} />
              <p className="text-xs text-muted-foreground">{t('raid.source')}</p>
            </div>
          ) : (
            <div className="grid justify-items-center gap-3 rounded-xl border border-border bg-card px-4 py-10 text-sm text-muted-foreground">
              {t('raid.none')}
              <Button variant="outline" size="sm" onClick={() => find('')}>
                {t('raid.clear')}
              </Button>
            </div>
          )}
        </div>
      </div>
    </Page>
  )
}

function Wowhead({ href, label, children }: { href: string; label?: string; children: string }) {
  return (
    <a
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      aria-label={label}
      className="inline-flex items-center gap-1 text-primary underline-offset-2 hover:underline"
    >
      {children}
      <ExternalLinkIcon className="size-3 shrink-0" aria-hidden />
    </a>
  )
}

function DropRow({ drop }: { drop: Drop }) {
  const { t } = useTranslation()
  const about = [drop.kind, drop.classes?.map((c) => t(`game.classes.${c}`)).join(', ')].filter(Boolean).join(' · ')
  return (
    <li className="flex items-baseline justify-between gap-3 border-t border-border/60 py-1.5">
      <span className="min-w-0">
        <a
          href={itemUrl(drop.id)}
          target="_blank"
          rel="noopener noreferrer"
          className="font-medium underline-offset-2 hover:underline"
          style={{ color: QUALITY[drop.quality ?? ''] }}
        >
          {drop.name}
        </a>
        {about ? <span className="block text-xs text-muted-foreground">{about}</span> : null}
      </span>
      {drop.level ? (
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums" title={t('raid.itemLevel', { level: drop.level })}>
          <span className="sr-only">{t('raid.itemLevel', { level: drop.level })}</span>
          <span aria-hidden>{drop.level}</span>
        </span>
      ) : null}
    </li>
  )
}
