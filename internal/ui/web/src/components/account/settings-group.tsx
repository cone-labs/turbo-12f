import type { ReactNode } from "react"

import { StatusDot } from "@/components/status"
import { InfoTip, Tile } from "@/components/ui-kit"
import { cn } from "@/lib/utils"

export function SettingsGroup({
  id,
  title,
  meta,
  action,
  tone = "default",
  children,
}: {
  id: string
  title: string
  meta?: ReactNode
  action?: ReactNode
  tone?: "default" | "danger"
  children: ReactNode
}) {
  return (
    <Tile
      id={id}
      title={title}
      meta={meta}
      action={action}
      className={cn(tone === "danger" && "border-danger/40 relative overflow-hidden ps-5")}
    >
      {tone === "danger" && <span className="kerb-danger absolute inset-y-0 inset-s-0 w-1" aria-hidden />}
      <div className="min-w-0">{children}</div>
    </Tile>
  )
}

export function SettingsRows({ label, children }: { label: string; children: ReactNode }) {
  return (
    <ul aria-label={label} className="divide-y border-t">
      {children}
    </ul>
  )
}

export function SettingsRow({
  title,
  status,
  detail,
  hint,
  action,
  below,
}: {
  title: ReactNode
  status?: ReactNode
  detail?: ReactNode
  hint?: ReactNode
  action?: ReactNode
  below?: ReactNode
}) {
  return (
    <li className="grid gap-3 py-4">
      <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-2">
        <div className="min-w-0 flex-1 basis-60">
          <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1">
            <h3 className="text-sm font-medium">{title}</h3>
            {hint && <InfoTip label={typeof title === "string" ? title : "Details"}>{hint}</InfoTip>}
            {status}
          </div>
          {detail && <p className="text-muted-foreground mt-0.5 text-sm text-pretty">{detail}</p>}
        </div>
        {action && <div className="flex shrink-0 flex-wrap items-center gap-2">{action}</div>}
      </div>
      {below}
    </li>
  )
}

export function StateWord({ on, children }: { on: boolean; children: ReactNode }) {
  return (
    <span className="text-muted-foreground inline-flex items-center gap-1.5 text-xs">
      <StatusDot tone={on ? "success" : "neutral"} />
      {children}
    </span>
  )
}
