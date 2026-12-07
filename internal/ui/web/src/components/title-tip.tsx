import { cloneElement, type ReactElement, type ReactNode } from "react"

import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/cone-labs/tooltip"
import { plainTitle } from "@/lib/text"
import { cn } from "@/lib/utils"

export function TitleTip({
  shown,
  full,
  render,
  focusable = true,
  clamped = false,
  className,
  children,
}: {
  shown: string
  full?: string
  render?: ReactElement<{ className?: string; children?: ReactNode }>
  focusable?: boolean
  clamped?: boolean
  className?: string
  children: ReactNode
}) {
  const same = !full || plainTitle(full) === plainTitle(shown)
  if (same && !clamped) return render ? cloneElement(render, { className: cn(render.props.className, className) }, children) : <span className={className}>{children}</span>
  const trigger = render ? (
    cloneElement(render, { className: cn(render.props.className, className) })
  ) : (
    <span tabIndex={focusable ? 0 : undefined} className={cn("rounded outline-none", className)} />
  )
  return (
    <Tooltip>
      <TooltipTrigger render={trigger}>{children}</TooltipTrigger>
      <TooltipContent aria-hidden={same || undefined} className="text-pretty">{same ? shown : full}</TooltipContent>
    </Tooltip>
  )
}
