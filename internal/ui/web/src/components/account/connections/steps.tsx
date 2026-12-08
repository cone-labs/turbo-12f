import type { ReactNode } from "react"

import { Label } from "@/components/cone-labs/label"
import { CopyButton } from "@/components/ui-kit"
import { cn } from "@/lib/utils"

/** One step's heading. The number sits beside the text, outside its accessible name: the list already says the order.
 * With `htmlFor` the text is the label of that control. */
export function StepTitle({ n, htmlFor, children }: { n: number; htmlFor?: string; children: ReactNode }) {
  return (
    <div className="flex gap-1.5 text-sm font-medium">
      <span aria-hidden>{n}.</span>
      {htmlFor ? (
        <Label htmlFor={htmlFor} className="text-sm font-medium">
          {children}
        </Label>
      ) : (
        <span>{children}</span>
      )}
    </div>
  )
}

export function CommandBox({ text, label }: { text: string; label: string }) {
  return (
    <div className="bg-muted/40 flex items-center gap-2 rounded-md border px-3 py-2">
      <code className="min-w-0 flex-1 font-mono text-xs break-all">{text}</code>
      <CopyButton text={text} label={label} />
    </div>
  )
}

/** Two or more ways to connect, as one native radio group: arrow keys move and select, every segment is one size. */
export function MethodSwitch<T extends string>({
  name,
  legend,
  value,
  options,
  disabled,
  onChange,
}: {
  name: string
  legend: string
  value: T
  options: readonly { value: T; label: string; note?: string }[]
  disabled?: boolean
  onChange: (value: T) => void
}) {
  return (
    <fieldset disabled={disabled} className="bg-muted/60 grid min-w-0 grid-cols-[repeat(auto-fit,minmax(0,1fr))] gap-1 rounded-lg border p-1">
      <legend className="sr-only">{legend}</legend>
      {options.map((o) => (
        <label key={o.value} className="flex min-w-0">
          <input type="radio" name={name} value={o.value} checked={value === o.value} className="peer sr-only" onChange={() => onChange(o.value)} />
          <span
            className={cn(
              "peer-focus-visible:outline-ring flex min-h-11 w-full flex-col items-center justify-center gap-0.5 rounded-md px-2.5 py-1.5 text-center text-sm font-medium transition-colors spring-effects-fast peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2",
              value === o.value ? "bg-background text-foreground shadow-sm" : "text-muted-foreground hover:text-foreground",
            )}
          >
            <span className="leading-tight">{o.label}</span>
            {o.note && <span className="text-muted-foreground text-xs leading-none font-normal">{o.note}</span>}
          </span>
        </label>
      ))}
    </fieldset>
  )
}
