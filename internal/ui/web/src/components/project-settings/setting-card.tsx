import { Minus, PencilSimple, Plus, ShieldWarning } from "@phosphor-icons/react"
import { useState } from "react"

import type { PrefField } from "@/api/types"
import { Button } from "@/components/cone-labs/button"
import { Popover, PopoverContent, PopoverTitle, PopoverTrigger } from "@/components/cone-labs/popover"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/cone-labs/select"
import { Switch } from "@/components/cone-labs/switch"
import { ToggleGroup, ToggleGroupItem } from "@/components/cone-labs/toggle-group"
import { Tip } from "@/components/cone-labs/tooltip"
import { approvalNote, FieldForm, fieldTip, ReasonBar, useSaveField } from "@/components/project-settings/field-form"
import {
  choiceLabel,
  isLocked,
  numberBounds,
  numberIsSpecial,
  numberStep,
  numberSuffix,
  numberText,
  prefControl,
  prefLabel,
  prefListItems,
  prefValueText,
  sentence,
  switchValues,
  unquote,
} from "@/components/project-settings/pref-labels"
import { InfoTip } from "@/components/ui-kit"
import type { RunAction } from "@/lib/use-actions"
import { cn } from "@/lib/utils"

type ControlProps = {
  f: PrefField
  id: string
  label: string
  value: string
  onChange: (next: string) => void
  disabled: boolean
  invalid: boolean
  describedBy: string | undefined
}

function Stepper({ f, id, label, value, onChange, disabled, invalid, describedBy }: ControlProps) {
  const { lo, hi } = numberBounds(f)
  const step = numberStep(f)
  const n = Number(value)
  const valid = value.trim() !== "" && Number.isFinite(n)
  const bump = (dir: 1 | -1) => onChange(String(Math.min(hi, Math.max(lo, (valid ? n : lo) + dir * step))))
  const suffix = valid ? numberSuffix(f.key, value) : ""
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
      <div role="group" aria-label={label} className="bg-background focus-within:border-ring inline-flex items-center rounded-lg border">
        <Button type="button" variant="ghost" size="icon" className="rounded-e-none" aria-label={`Decrease ${label}`} disabled={disabled || (valid && n <= lo)} onClick={() => bump(-1)}>
          <Minus aria-hidden />
        </Button>
        <input
          id={id}
          type="number"
          inputMode="numeric"
          min={lo}
          max={Number.isFinite(hi) ? hi : undefined}
          step={step}
          value={value}
          placeholder="Default"
          disabled={disabled}
          aria-label={label}
          aria-invalid={invalid || undefined}
          aria-describedby={describedBy}
          onChange={(e) => onChange(e.target.value)}
          className="min-h-8 w-16 min-w-0 bg-transparent text-center text-sm tabular-nums outline-none [appearance:textfield] disabled:opacity-50 [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none"
        />
        <Button type="button" variant="ghost" size="icon" className="rounded-s-none" aria-label={`Increase ${label}`} disabled={disabled || (valid && n >= hi)} onClick={() => bump(1)}>
          <Plus aria-hidden />
        </Button>
      </div>
      {suffix && <span className={cn("text-sm", numberIsSpecial(f.key, value) ? "text-foreground" : "text-muted-foreground")}>{suffix}</span>}
    </div>
  )
}

function Digits({ f, label, value, onChange, disabled }: ControlProps) {
  const options = Array.from({ length: f.max - f.min + 1 }, (_, i) => String(f.min + i))
  const suffix = value.trim() !== "" ? numberSuffix(f.key, value) : ""
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
      <ToggleGroup aria-label={label} variant="outline" size="lg" value={value === "" ? [] : [value]} disabled={disabled} onValueChange={(next) => next[0] !== undefined && onChange(next[0])}>
        {options.map((o) => (
          <ToggleGroupItem key={o} value={o} className="min-w-9 tabular-nums">
            {o}
          </ToggleGroupItem>
        ))}
      </ToggleGroup>
      {suffix && <span className="text-muted-foreground text-sm">{suffix}</span>}
    </div>
  )
}

function Segments({ f, label, value, onChange, disabled }: ControlProps) {
  const options = (f.enum ?? []).map((v) => ({ value: v, label: choiceLabel(f.key, v) }))
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
      <ToggleGroup aria-label={label} variant="outline" size="lg" className="max-w-full" value={value === "" ? [] : [value]} disabled={disabled} onValueChange={(next) => next[0] !== undefined && onChange(next[0])}>
        {options.map((o) => (
          <ToggleGroupItem key={o.value} value={o.value} className="px-3">
            {o.label}
          </ToggleGroupItem>
        ))}
      </ToggleGroup>
      {value === "" && <span className="text-muted-foreground text-sm">Default</span>}
    </div>
  )
}

function Toggle({ f, id, label, value, onChange, disabled }: ControlProps) {
  const pair = switchValues(f)!
  const on = value === pair.on
  return (
    <div className="flex min-h-8 items-center gap-3">
      <Switch id={id} aria-label={label} checked={on} disabled={disabled} onCheckedChange={(next) => onChange(next ? pair.on : pair.off)} />
      <span className={cn("text-sm", !on && "text-muted-foreground")}>{on ? "On" : "Off"}</span>
    </div>
  )
}

function Choose({ f, id, label, value, onChange, disabled, invalid, describedBy }: ControlProps) {
  const options = (f.enum ?? []).map((v) => ({ value: v, label: choiceLabel(f.key, v) }))
  return (
    <Select value={value} onValueChange={(next) => onChange(String(next))} items={options} disabled={disabled}>
      <SelectTrigger id={id} aria-label={label} aria-invalid={invalid || undefined} aria-describedby={describedBy} className="min-h-8 w-full text-sm">
        <SelectValue placeholder="Default" />
      </SelectTrigger>
      <SelectContent>
        {options.map((o) => (
          <SelectItem key={o.value} value={o.value}>
            {o.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}

function ValueChip({ f, project, pending, run }: { f: PrefField; project: string; pending: boolean; run: RunAction }) {
  const [open, setOpen] = useState(false)
  const items = prefListItems(f)
  const text = prefValueText(f)
  const label = prefLabel(f.key)
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger render={<Button type="button" variant="outline" disabled={pending} aria-label={`Change ${label}`} className="max-w-full justify-start gap-2 font-normal" />}>
        {items.length > 0 ? (
          <span className="flex min-w-0 items-center gap-1.5">
            {items.slice(0, 3).map((item) => (
              <span key={item} className="bg-muted max-w-40 truncate rounded px-1.5 py-0.5 font-mono text-xs">
                {item}
              </span>
            ))}
            {items.length > 3 && <span className="text-muted-foreground shrink-0 text-xs">+{items.length - 3}</span>}
          </span>
        ) : (
          <span className={cn("truncate font-mono text-[0.8125rem]", !text && "text-muted-foreground font-sans text-sm")}>{text || "Default"}</span>
        )}
        <PencilSimple className="text-muted-foreground size-3.5" aria-hidden />
      </PopoverTrigger>
      <PopoverContent align="start" className="w-80 gap-3 p-3">
        <PopoverTitle>{label}</PopoverTitle>
        <FieldForm key={`${f.key}:${f.value}`} f={f} project={project} pending={pending} run={run} onDone={() => setOpen(false)} />
      </PopoverContent>
    </Popover>
  )
}

function ReadValue({ f }: { f: PrefField }) {
  const control = prefControl(f)
  const raw = unquote(f.value)
  let text = prefValueText(f)
  if (control === "stepper" || control === "digits") text = numberText(f.key, raw)
  else if (control === "segments" || control === "select") text = raw === "" ? "" : choiceLabel(f.key, raw)
  else if (control === "switch") text = raw === switchValues(f)?.on ? "On" : "Off"
  return <p className={cn("flex min-h-8 items-center text-sm [overflow-wrap:anywhere]", !text && "text-muted-foreground", text && control === "text" && "font-mono text-[0.8125rem]")}>{text || "Default"}</p>
}

const editors = { stepper: Stepper, digits: Digits, switch: Toggle, segments: Segments, select: Choose }

export function SettingCard({
  f,
  project,
  detailed,
  editable,
  tracked,
  pending,
  run,
}: {
  f: PrefField
  project: string
  detailed: boolean
  editable: boolean
  tracked: boolean
  pending: boolean
  run: RunAction
}) {
  const control = prefControl(f)
  const raw = unquote(f.value)
  const [draft, setDraft] = useState<string | null>(null)
  const saver = useSaveField(f, project, run, () => setDraft(null))
  const id = `pref-${f.key}`
  const label = prefLabel(f.key)
  const value = draft ?? raw
  const changed = draft !== null && draft !== raw
  const { lo, hi } = numberBounds(f)
  const n = Number(value)
  const malformed = f.kind === "number" && changed && !(value.trim() !== "" && Number.isInteger(n) && n >= lo && n <= hi)
  const canEdit = editable && !isLocked(f)
  const Editor = control === "text" ? null : editors[control]
  const describedBy = [`${id}-help`, saver.valueError && `${id}-error`].filter(Boolean).join(" ")
  const update = (next: string) => {
    setDraft(next)
    saver.clear()
  }
  return (
    <li className={cn("bg-card flex min-w-0 flex-col gap-1.5 rounded-lg border p-3", control === "text" && "@3xl/main:col-span-full")}>
      <div className="flex min-h-8 items-center gap-2">
        <h3 className="flex min-w-0 items-center gap-2 text-sm font-medium">
          <span className="min-w-0 text-pretty">{label}</span>
          {f.set && tracked && (
            <Tip label="Changed from the default">
              <span role="img" aria-label="Changed from the default" className="grid size-3 shrink-0 place-items-center">
                <span className="bg-primary size-2 rounded-full" />
              </span>
            </Tip>
          )}
          {f.safety && (
            <Tip label={approvalNote}>
              <span role="img" aria-label={approvalNote} className="text-warning grid size-5 shrink-0 place-items-center">
                <ShieldWarning className="size-4" aria-hidden />
              </span>
            </Tip>
          )}
        </h3>
        <InfoTip label={label} className="ms-auto -me-1.5 size-8">
          {fieldTip(f, detailed)}
        </InfoTip>
      </div>
      <span id={`${id}-help`} className="sr-only">
        {sentence(f.help)}
      </span>
      {!canEdit ? (
        <ReadValue f={f} />
      ) : Editor ? (
        <>
          <Editor f={f} id={id} label={label} value={value} onChange={update} disabled={pending} invalid={malformed || Boolean(saver.valueError)} describedBy={describedBy} />
          {saver.valueError && (
            <p id={`${id}-error`} role="alert" className="text-danger text-xs">
              {saver.valueError}
            </p>
          )}
        </>
      ) : (
        <ValueChip f={f} project={project} pending={pending} run={run} />
      )}
      {canEdit && changed && !malformed && (
        <ReasonBar
          key={id}
          f={f}
          id={id}
          value={value}
          pending={pending}
          saver={saver}
          onCancel={() => {
            setDraft(null)
            saver.clear()
          }}
        />
      )}
    </li>
  )
}
