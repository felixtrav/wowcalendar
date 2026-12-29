import { useInfo } from '@/api/queries'
import { cn } from '@/lib/utils'

/** The guild's logo, or crossed swords on a shield until an officer uploads one. */
export function Emblem({ className }: { className?: string }) {
  const { instance } = useInfo()
  if (instance.hasLogo && instance.logoUrl) return <img src={instance.logoUrl} alt="" className={cn('size-8 shrink-0 object-contain', className)} />
  return (
    <svg viewBox="0 0 32 32" className={cn('size-8 shrink-0 text-primary', className)} aria-hidden>
      <path
        d="M16 2 28.5 5.8v9.7c0 7.3-5 12-12.5 14.5C8.5 27.5 3.5 22.8 3.5 15.5V5.8z"
        fill="var(--card)"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinejoin="round"
      />
      <g fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round">
        <path d="M10.5 9.5 20.5 20M21.5 9.5 11.5 20" />
        <path d="m18 22 4.5-4.5M9.5 17.5 14 22" />
      </g>
    </svg>
  )
}
