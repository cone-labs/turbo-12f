import { FloppyDisk } from "@phosphor-icons/react"
import { useState, type ReactNode } from "react"

import { ApiError } from "@/api/client"
import type { PrefField } from "@/api/types"
import { Button } from "@/components/cone-labs/button"
import { Input } from "@/components/cone-labs/input"
import { Label } from "@/components/cone-labs/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/cone-labs/select"
import { sentence, unquote } from "@/components/project-settings/pref-labels"
import { formatReasoning } from "@/lib/reasoning"
import type { RunAction } from "@/lib/use-actions"

function choiceLabel(key: string, v: string): string {
  if (!key.endsWith(".thinking")) return v
  return v === "default" ? "Harness default" : formatReasoning(v)
}

export function fieldTip(f: PrefField, detailed: boolean, extra?: string): ReactNode {
  const range = f.kind === "number" && f.max > 0 ? `Between ${f.min} and ${f.max}.` : ""
  const lines = [sentence(f.help), range, extra ?? ""].filter(Boolean).join(" ")
  return (
    <>
      {lines}
      {detailed && <span className="mt-1 block font-mono text-xs">{f.key + " · " + f.file}</span>}
    </>
  )
}

export function FieldForm({ f, project, pending, run, onDone }: { f: PrefField; project: string; pending: boolean; run: RunAction; onDone: () => void }) {
  const raw = unquote(f.value)
  const choices = (f.enum ?? []).map((v) => ({ value: v, label: choiceLabel(f.key, v) }))
  const [value, setValue] = useState(f.kind === "choice" && raw === "" ? (choices[0]?.value ?? "") : raw)
  const [why, setWhy] = useState("")
  const [error, setError] = useState<Error | null>(null)
  const id = `pref-${f.key}`
  const rangeHint = f.kind === "number" && f.max > 0 ? `Between ${f.min} and ${f.max}.` : ""
  const fields = error instanceof ApiError ? error.fields : undefined
  const valueError = fields?.value
  const whyError = fields?.why
  const valueDescription = [rangeHint && `${id}-hint`, valueError && `${id}-error`].filter(Boolean).join(" ") || undefined
  const updateValue = (next: string) => {
    setValue(next)
    setError(null)
  }
  return (
    <form
      className="grid gap-3 pt-3 @xl/main:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] @xl/main:items-end"
      onSubmit={(e) => {
        e.preventDefault()
        setError(null)
        void run(`/api/p/${encodeURIComponent(project)}/preferences`, { key: f.key, value, why: why.trim() }, f.safety ? "Saved. It waits for an Operator to approve it." : "Saved.", undefined, setError).then(
          (ok) => ok && onDone(),
        )
      }}
    >
      <div className="grid gap-1.5">
        <Label htmlFor={id} id={`${id}-label`}>
          New value
        </Label>
        {f.kind === "choice" ? (
          <Select value={value} onValueChange={(v) => updateValue(String(v))} items={choices}>
            <SelectTrigger id={id} aria-labelledby={`${id}-label`} aria-invalid={Boolean(valueError) || undefined} aria-describedby={valueDescription} className="min-h-9 w-full py-1.5 text-sm">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {choices.map((c) => (
                <SelectItem key={c.value} value={c.value}>
                  {c.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        ) : f.kind === "number" ? (
          <Input
            id={id}
            type="number"
            min={f.min}
            max={f.max}
            value={value}
            onChange={(e) => updateValue(e.target.value)}
            required
            aria-invalid={Boolean(valueError) || undefined}
            aria-describedby={valueDescription}
            className="min-h-9 py-1.5 font-mono text-sm"
          />
        ) : (
          <Input id={id} value={value} onChange={(e) => updateValue(e.target.value)} placeholder={f.kind} required aria-invalid={Boolean(valueError) || undefined} aria-describedby={valueDescription} className="min-h-9 py-1.5 font-mono text-sm" />
        )}
        {rangeHint && (
          <p id={`${id}-hint`} className="text-muted-foreground text-xs">
            {rangeHint}
          </p>
        )}
        {valueError && <p id={`${id}-error`} role="alert" className="text-danger text-xs">{valueError}</p>}
      </div>
      <div className="grid gap-1.5">
        <Label htmlFor={`${id}-why`}>Why</Label>
        <Input id={`${id}-why`} value={why} onChange={(e) => { setWhy(e.target.value); setError(null) }} required autoComplete="off" aria-invalid={Boolean(whyError) || undefined} aria-describedby={whyError ? `${id}-why-error` : undefined} className="min-h-9 py-1.5 text-sm" />
        {whyError && <p id={`${id}-why-error`} role="alert" className="text-danger text-xs">{whyError}</p>}
      </div>
      {error && !valueError && !whyError && <p role="alert" className="text-danger text-sm @xl/main:col-span-full">{error.message}</p>}
      <div className="flex gap-2">
        <Button type="submit" className="min-h-9 py-1.5" aria-busy={pending || undefined} disabled={pending}>
          <FloppyDisk aria-hidden /> Save
        </Button>
        <Button type="button" variant="ghost" className="min-h-9 py-1.5" onClick={onDone}>
          Cancel
        </Button>
      </div>
    </form>
  )
}
