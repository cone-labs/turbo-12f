import type { Icon } from "@phosphor-icons/react"
import type { ReactNode } from "react"

import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/cone-labs/empty"
import { Tip } from "@/components/cone-labs/tooltip"
import { toneClasses, type Tone } from "@/components/status"
import { cn } from "@/lib/utils"

type Props = {
  icon: Icon
  title: string
  description?: ReactNode
  action?: ReactNode
  variant?: "page" | "card" | "inline"
  tone?: Tone
  tip?: ReactNode
  level?: 1 | 2 | 3
  className?: string
}

export function EmptyState({ icon: Glyph, title, description, action, variant = "page", tone = "neutral", tip, level, className }: Props) {
  if (variant === "inline") {
    const line = (
      <div data-slot="empty-inline" tabIndex={tip ? 0 : undefined} className={cn("text-muted-foreground flex min-h-8 items-center gap-2 text-sm", className)}>
        <Glyph className={cn("size-4 shrink-0", tone !== "neutral" && toneClasses[tone].text)} aria-hidden />
        <span className="min-w-0 text-pretty">{title}</span>
        {action && <span className="ms-auto shrink-0">{action}</span>}
      </div>
    )
    return tip ? <Tip label={tip}>{line}</Tip> : line
  }
  const depth = level ?? (variant === "page" ? 2 : 3)
  const heading = depth === 1 ? <h1 /> : depth === 2 ? <h2 /> : <h3 />
  return (
    <Empty className={cn(variant === "page" ? "min-h-[min(26rem,60dvh)] border" : "border-0 py-8", className)}>
      <EmptyHeader className={cn(variant === "page" && "max-w-md")}>
        <EmptyMedia variant="icon" className={cn(tone !== "neutral" && toneClasses[tone].text)}>
          <Glyph aria-hidden />
        </EmptyMedia>
        <EmptyTitle render={heading}>{title}</EmptyTitle>
        {description && <EmptyDescription>{description}</EmptyDescription>}
      </EmptyHeader>
      {action && <EmptyContent>{action}</EmptyContent>}
    </Empty>
  )
}
