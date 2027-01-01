import '@fontsource/philosopher/latin-400.css'
import '@fontsource/philosopher/latin-700.css'
import { ExternalLinkIcon, ScrollTextIcon, StarIcon, SwordsIcon } from 'lucide-react'
import { Tooltip } from 'radix-ui'
import { useState, type CSSProperties, type PointerEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { ScrollText } from '@/components/ui/scroll-text'
import '@/lib/gameFont'
import './drops.css'
import { iconUrl, isChase, itemUrl, tooltip, type Drop } from '@/lib/raidLoot'
import { useMediaQuery } from '@/lib/useMediaQuery'
import { cn } from '@/lib/utils'

/** The game's item quality colors, which run types wear too. */
const QUALITY: Record<string, string> = { epic: 'var(--run-raid-20)', rare: 'var(--run-raid-10)', uncommon: 'var(--run-dungeon-5)' }
const color = (drop: Drop) => QUALITY[drop.quality ?? '']

/**
 * One item. Its card shows on hover and links to Wowhead; without a mouse, a
 * tap opens the card first, which has the link.
 */
export function DropRow({ drop }: { drop: Drop }) {
  const touch = useMediaQuery('(hover: none)')
  const url = itemUrl(drop.id)
  const chase = isChase(drop)
  const [left, right] = drop.slot ? [drop.slot, drop.type] : [drop.type]
  const about = [left, useClasses(drop)].filter(Boolean).join(' · ')
  const [place, setPlace] = useState<Place>(BESIDE)
  const row = (
    <>
      {chase ? <Shine id={drop.id} /> : null}
      <ItemIcon drop={drop} />
      <span className="min-w-0 flex-1">
        <span className="flex items-baseline justify-between gap-3">
          <ScrollText color={color(drop)} className="text-base leading-5 font-bold underline-offset-2 group-hover:underline">
            {drop.name}
          </ScrollText>
          {drop.itemLevel ? <ItemLevel level={drop.itemLevel} chase={chase} /> : null}
        </span>
        <span className="flex justify-between gap-3 text-sm leading-4 text-muted-foreground">
          <span>{about}</span>
          {right ? <span className="shrink-0">{right}</span> : null}
        </span>
      </span>
    </>
  )
  const box = cn(
    'scroll-row group flex w-full items-center gap-2.5 text-start font-game',
    // As wide as the others, with the highlight sticking out.
    chase && 'chase-row relative -mx-2 -my-1 w-[calc(100%+1rem)] rounded-md bg-linear-to-r from-primary/20 to-primary/5 px-2 py-1',
  )
  return (
    <li className="border-t border-border/60 py-1.5">
      {touch ? (
        <Popover>
          <PopoverTrigger className={box}>{row}</PopoverTrigger>
          <PopoverContent collisionPadding={12} aria-label={drop.name} className={cn(chase && 'border-primary/70')}>
            <ItemCard drop={drop} link={url} />
          </PopoverContent>
        </Popover>
      ) : (
        <Tooltip.Root delayDuration={100} disableHoverableContent>
          <Tooltip.Trigger asChild>
            <a
              href={url}
              target="_blank"
              rel="noopener noreferrer"
              className={box}
              onPointerMove={(e) => setPlace(byMouse(e))}
              onPointerLeave={() => setPlace(BESIDE)}
            >
              {row}
            </a>
          </Tooltip.Trigger>
          <Tooltip.Portal>
            <Tooltip.Content
              {...place}
              align="start"
              collisionPadding={12}
              className={cn(
                'pointer-events-none z-50 w-72 rounded-lg border bg-popover p-4 text-popover-foreground shadow-lg',
                chase ? 'border-primary/70' : 'border-border',
              )}
            >
              <ItemCard drop={drop} />
            </Tooltip.Content>
          </Tooltip.Portal>
        </Tooltip.Root>
      )}
    </li>
  )
}

/** Around the edge of the row: from the left, from the top, and when. */
const SPARKLES = [
  ['4%', '0%', 0],
  ['27%', '100%', 0.5],
  ['52%', '-4%', 0.9],
  ['76%', '102%', 0.25],
  ['97%', '10%', 0.7],
] as const

/** What sets a chase item apart: a glint now and then, not all at once, and sparkles when pointed at. */
function Shine({ id }: { id: number }) {
  return (
    <>
      <span className="chase-glint" style={{ '--delay': `${-(id % 7)}s` } as CSSProperties} aria-hidden />
      {SPARKLES.map(([left, top, delay]) => (
        <span key={left} className="chase-sparkle" style={{ left, top, '--delay': `${delay}s` } as CSSProperties} aria-hidden />
      ))}
    </>
  )
}

type Place = { side: 'left' | 'right'; sideOffset: number; alignOffset: number }

/** Where the card goes for the keyboard: next to the row. */
const BESIDE: Place = { side: 'right', sideOffset: 8, alignOffset: 0 }
const CARD = 288 // w-72
const GAP = 14

/** Next to the mouse, on whichever side has room. */
function byMouse(e: PointerEvent): Place {
  const row = e.currentTarget.getBoundingClientRect()
  const alignOffset = e.clientY - row.top + GAP
  return e.clientX + GAP + CARD + 12 < window.innerWidth
    ? { side: 'right', sideOffset: e.clientX + GAP - row.right, alignOffset }
    : { side: 'left', sideOffset: row.left - e.clientX + GAP, alignOffset }
}

function useClasses(drop: Drop) {
  const { t } = useTranslation()
  return drop.classes?.map((c) => t(`game.classes.${c}`)).join(', ')
}

function ItemLevel({ level, chase }: { level: number; chase: boolean }) {
  const { t } = useTranslation()
  const text = [t('raid.itemLevel', { level }), chase && t('raid.chase')].filter(Boolean).join(', ')
  return (
    <span className="shrink-0 text-sm leading-4 text-primary tabular-nums" title={text}>
      <span className="sr-only">{text}</span>
      {chase ? (
        <span aria-hidden>
          <Star />
          <span className="me-1.5 text-muted-foreground">·</span>
        </span>
      ) : null}
      <span aria-hidden>{t('raid.itemLevelShort', { level })}</span>
    </span>
  )
}

const Star = () => <StarIcon className="me-1 inline size-3 fill-current align-[-1px]" aria-hidden />

function ItemIcon({ drop }: { drop: Drop }) {
  const src = iconUrl(drop.icon)
  const Plain = drop.type === 'Recipe' || drop.type === 'Spell book' ? ScrollTextIcon : SwordsIcon
  return (
    <span className="grid size-9 shrink-0 place-items-center overflow-hidden rounded border bg-muted" style={{ borderColor: color(drop) }}>
      {src ? (
        <img src={src} alt="" width={36} height={36} decoding="async" fetchPriority="low" className="size-full" />
      ) : (
        <Plain className="size-4 text-muted-foreground" aria-hidden />
      )}
    </span>
  )
}

/** What the game's own tooltip says about an item, in its order. */
export function ItemCard({ drop, link }: { drop: Drop; link?: string }) {
  const { t } = useTranslation()
  return (
    <div className="grid gap-2 font-game text-base leading-5" data-testid="item-card">
      <ItemText drop={drop} />
      {drop.creates ? (
        <div className="grid gap-2 border-t border-border/60 pt-2">
          <ItemText drop={drop.creates} />
        </div>
      ) : null}
      {drop.reagents ? (
        <p className="border-t border-border/60 pt-2">{t('raid.tooltip.reagents', { list: drop.reagents.map((r) => `${r.name} (${r.count})`).join(', ') })}</p>
      ) : null}
      {drop.dropChance ? <p>{t('raid.tooltip.dropChance', { value: drop.dropChance })}</p> : null}
      {link ? (
        <a
          href={link}
          target="_blank"
          rel="noopener noreferrer"
          className="mt-1 inline-flex items-center gap-1 font-bold text-primary underline-offset-2 hover:underline"
        >
          {t('raid.openWowhead')}
          <ExternalLinkIcon className="size-3" aria-hidden />
        </a>
      ) : null}
    </div>
  )
}

/** An item's name and lines, for the item itself and for what a recipe makes. */
function ItemText({ drop }: { drop: Drop }) {
  const { t } = useTranslation()
  const classes = useClasses(drop)
  const { lines, effects } = tooltip(drop, t)
  return (
    <>
      <div className="flex items-start gap-2.5">
        <ItemIcon drop={drop} />
        <div>
          <p className="text-lg leading-tight font-bold" style={{ color: color(drop) }}>
            {drop.name}
          </p>
          {drop.itemLevel ? (
            <p className="flex flex-wrap gap-x-3 text-sm text-primary">
              {t('raid.itemLevel', { level: drop.itemLevel })}
              {isChase(drop) ? (
                <span>
                  <Star />
                  {t('raid.chase')}
                </span>
              ) : null}
            </p>
          ) : null}
        </div>
      </div>
      <ul>
        {lines.map(([left, right, look]) => (
          <li key={left} className="flex justify-between gap-4">
            <span className={look?.blue ? 'text-(--run-raid-10)' : undefined}>
              {left}
              {look?.note ? <span className="text-muted-foreground"> {look.note}</span> : null}
            </span>
            {right ? <span className="shrink-0">{right}</span> : null}
          </li>
        ))}
        {classes ? <li>{t('raid.classes', { classes })}</li> : null}
      </ul>
      {effects.length ? (
        <ul className="grid gap-1 text-(--run-dungeon-5)">
          {effects.map((e) => (
            <li key={e}>{e}</li>
          ))}
        </ul>
      ) : null}
      {drop.flavor ? <p className="text-primary italic">“{drop.flavor}”</p> : null}
    </>
  )
}
