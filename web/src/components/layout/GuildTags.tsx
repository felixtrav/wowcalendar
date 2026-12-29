import { useTranslation } from 'react-i18next'
import { useInfo } from '@/api/queries'
import { cn } from '@/lib/utils'

/** Where the guild plays: region, ruleset and faction. Plain labels, never buttons. */
export function GuildTags({ className }: { className?: string }) {
  const { t } = useTranslation()
  const { region, ruleset, faction } = useInfo().instance
  const tag = 'rounded-sm bg-muted px-1.5 text-muted-foreground'
  return (
    <ul
      aria-label={t('guild.about')}
      className={cn('flex min-w-0 gap-1 text-[0.625rem]/4 font-semibold tracking-wide whitespace-nowrap uppercase select-none', className)}
    >
      <li className={tag}>
        <span aria-hidden>{region}</span>
        <span className="sr-only">{t(`guild.regions.${region}`)}</span>
      </li>
      {ruleset ? <li className={tag}>{t(`guild.rulesets.${ruleset}`)}</li> : null}
      {faction ? <li className={cn('rounded-sm px-1.5', `wc-faction-${faction}`)}>{t(`guild.factions.${faction}`)}</li> : null}
    </ul>
  )
}
