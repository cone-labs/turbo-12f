import { FloppyDisk, ShieldWarning } from "@phosphor-icons/react"
import { useState, type ReactNode } from "react"

import { ApiError } from "@/api/client"
import type { PrefField } from "@/api/types"
import { Button } from "@/components/cone-labs/button"
import { Input } from "@/components/cone-labs/input"
import { Label } from "@/components/cone-labs/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/cone-labs/select"
import { choiceLabel, sentence, unquote } from "@/components/project-settings/pref-labels"
import type { RunAction } from "@/lib/use-actions"

export const approvalNote = "An Admin approves a change first"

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

export type FieldSaver = {
  valueError: string | undefined
  whyError: string | undefined
  otherError: string | undefined
  clear: () => void
  save: (value: string, why: string) => void
}

export function useSaveField(f: PrefField, project: string, run: RunAction, onDone: () => void): FieldSaver {
  const [error, setError] = useState<Error | null>(null)
  const fields = error instanceof ApiError ? error.fields : undefined
  return {
    valueError: fields?.value,
    whyError: fields?.why,
    otherError: error && !fields?.value && !fields?.why ? error.message : undefined,
    clear: () => setError(null),
    save: (value: string, why: string) => {
      setError(null)
      void run(`/api/p/${encodeURIComponent(project)}/preferences`, { key: f.key, value, why: why.trim() }, f.safety ? "Saved. It waits for approval." : "Saved.", undefined, setError).then(
        (ok) => ok && onDone(),
      )
    },
  }
}

function ApprovalNote({ f }: { f: PrefField }) {
  if (!f.safety) return null
  return (
    <p className="text-warning flex items-center gap-1.5 text-xs">
      <ShieldWarning className="size-4 shrink-0" aria-hidden /> {approvalNote}
    </p>
  )
}

export function ReasonBar({ f, id, value, pending, saver, onCancel }: { f: PrefField; id: string; value: string; pending: boolean; saver: FieldSaver; onCancel: () => void }) {
  const [why, setWhy] = useState("")
  return (
    <form
      className="grid gap-2 border-t pt-3"
      onSubmit={(e) => {
        e.preventDefault()
        saver.save(value, why)
      }}
    >
      <div className="flex flex-wrap items-center gap-2">
        <Input
          id={`${id}-why`}
          aria-label="Why"
          placeholder="Why change it?"
          value={why}
          onChange={(e) => {
            setWhy(e.target.value)
            saver.clear()
          }}
          required
          autoComplete="off"
          aria-invalid={Boolean(saver.whyError) || undefined}
          aria-describedby={saver.whyError ? `${id}-why-error` : undefined}
          className="min-w-40 flex-1"
        />
        <Button type="submit" aria-busy={pending || undefined} disabled={pending}>
          <FloppyDisk aria-hidden /> Save
        </Button>
        <Button type="button" variant="ghost" onClick={onCancel}>
          Cancel
        </Button>
      </div>
      {saver.whyError && (
        <p id={`${id}-why-error`} role="alert" className="text-danger text-xs">
          {saver.whyError}
        </p>
      )}
      {saver.otherError && (
        <p role="alert" className="text-danger text-sm">
          {saver.otherError}
        </p>
      )}
      <ApprovalNote f={f} />
    </form>
  )
}

export function FieldForm({ f, project, pending, run, onDone }: { f: PrefField; project: string; pending: boolean; run: RunAction; onDone: () => void }) {
  const raw = unquote(f.value)
  const choices = (f.enum ?? []).map((v) => ({ value: v, label: choiceLabel(f.key, v) }))
  const [value, setValue] = useState(f.kind === "choice" && raw === "" ? (choices[0]?.value ?? "") : raw)
  const [why, setWhy] = useState("")
  const saver = useSaveField(f, project, run, onDone)
  const id = `pref-${f.key}`
  const valueDescription = saver.valueError ? `${id}-error` : undefined
  const updateValue = (next: string) => {
    setValue(next)
    saver.clear()
  }
  return (
    <form
      className="grid gap-3"
      onSubmit={(e) => {
        e.preventDefault()
        saver.save(value, why)
      }}
    >
      <div className="grid gap-1.5">
        <Label htmlFor={id} id={`${id}-label`}>
          New value
        </Label>
        {f.kind === "choice" ? (
          <Select value={value} onValueChange={(v) => updateValue(String(v))} items={choices}>
            <SelectTrigger id={id} aria-labelledby={`${id}-label`} aria-invalid={Boolean(saver.valueError) || undefined} aria-describedby={valueDescription} className="min-h-9 w-full py-1.5 text-sm">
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
        ) : (
          <Input id={id} value={value} onChange={(e) => updateValue(e.target.value)} placeholder={f.kind} required aria-invalid={Boolean(saver.valueError) || undefined} aria-describedby={valueDescription} className="font-mono text-sm" />
        )}
        {saver.valueError && (
          <p id={`${id}-error`} role="alert" className="text-danger text-xs">
            {saver.valueError}
          </p>
        )}
      </div>
      <div className="grid gap-1.5">
        <Label htmlFor={`${id}-why`}>Why</Label>
        <Input
          id={`${id}-why`}
          value={why}
          onChange={(e) => {
            setWhy(e.target.value)
            saver.clear()
          }}
          required
          autoComplete="off"
          aria-invalid={Boolean(saver.whyError) || undefined}
          aria-describedby={saver.whyError ? `${id}-why-error` : undefined}
          className="text-sm"
        />
        {saver.whyError && (
          <p id={`${id}-why-error`} role="alert" className="text-danger text-xs">
            {saver.whyError}
          </p>
        )}
      </div>
      {saver.otherError && (
        <p role="alert" className="text-danger text-sm">
          {saver.otherError}
        </p>
      )}
      <ApprovalNote f={f} />
      <div className="flex gap-2">
        <Button type="submit" aria-busy={pending || undefined} disabled={pending}>
          <FloppyDisk aria-hidden /> Save
        </Button>
        <Button type="button" variant="ghost" onClick={onDone}>
          Cancel
        </Button>
      </div>
    </form>
  )
}
