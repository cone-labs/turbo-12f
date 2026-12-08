import { ArrowBendDownRight } from "@phosphor-icons/react"
import { useState } from "react"

import type { PrefField, PrefsPage } from "@/api/types"
import { Popover, PopoverContent, PopoverDescription, PopoverTitle, PopoverTrigger } from "@/components/cone-labs/popover"
import { Tip } from "@/components/cone-labs/tooltip"
import { approvalNote, FieldForm, fieldTip } from "@/components/project-settings/field-form"
import { BrandMark } from "@/components/project-settings/model-mark"
import { prefLabel, prefValueText, roleKey, sentence } from "@/components/project-settings/pref-labels"
import { ownerOf } from "@/lib/owners"
import type { RunAction } from "@/lib/use-actions"
import { cn } from "@/lib/utils"

type Part = "harness" | "model" | "thinking"

const columns: { part: Part; label: string; mono?: boolean }[] = [
  { part: "harness", label: "Agent" },
  { part: "model", label: "Model", mono: true },
  { part: "thinking", label: "Reasoning" },
]

const roleRows: { role: string; label: string; owner: string }[] = [
  { role: "default", label: "Every step", owner: "factory" },
  { role: "review", label: "Review", owner: "code-review" },
  { role: "judge", label: "Spec judge", owner: "factory" },
  { role: "explorer", label: "QC explorer", owner: "qa" },
  { role: "observer", label: "Observer", owner: "factory" },
]

const chipBase = "inline-flex min-h-8 max-w-full items-center gap-1.5 rounded-lg border px-2.5 py-1 text-sm outline-none"

function Chip({
  f,
  text,
  inherited,
  placeholder,
  mono,
  harness,
  operator,
  detailed,
  project,
  pending,
  run,
}: {
  f: PrefField
  text: string
  inherited: boolean
  placeholder: string
  mono: boolean
  harness: string
  operator: boolean
  detailed: boolean
  project: string
  pending: boolean
  run: RunAction
}) {
  const [open, setOpen] = useState(false)
  const part = roleKey(f.key)!.part
  const shown = text || placeholder
  const body = (
    <>
      {inherited && <ArrowBendDownRight className="size-3.5 shrink-0" aria-hidden />}
      {text && part === "model" && <BrandMark model={text} harness={harness} />}
      {text && part === "harness" && <BrandMark harness={text} />}
      <span className={cn("truncate", mono && text && "font-mono text-[0.8125rem]")}>{shown}</span>
    </>
  )
  const tone = text && !inherited ? "bg-background" : "text-muted-foreground border-dashed"
  if (!operator) {
    return (
      <Tip label={fieldTip(f, detailed, inherited ? "Same as every step." : "")}>
        <span tabIndex={0} className={cn(chipBase, tone, "border-transparent bg-transparent px-0")}>
          {body}
        </span>
      </Tip>
    )
  }
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger
        render={
          <button
            type="button"
            disabled={pending}
            aria-label={`Change ${prefLabel(f.key)}`}
            aria-description={inherited ? "Same as every step" : undefined}
            className={cn(chipBase, tone, "hover:bg-accent focus-visible:border-ring aria-expanded:bg-accent disabled:opacity-50")}
          />
        }
      >
        {body}
      </PopoverTrigger>
      <PopoverContent align="start" className="w-80 gap-3 p-3">
        <div className="grid gap-1">
          <PopoverTitle>{prefLabel(f.key)}</PopoverTitle>
          <PopoverDescription className="text-muted-foreground text-xs text-pretty">
            {sentence(f.help)}
            {f.safety && ` ${approvalNote}.`}
          </PopoverDescription>
        </div>
        <FieldForm key={`${f.key}:${f.value}`} f={f} project={project} pending={pending} run={run} onDone={() => setOpen(false)} />
      </PopoverContent>
    </Popover>
  )
}

export function RoleModels({ fields, d, operator, pending, run }: { fields: PrefField[]; d: PrefsPage; operator: boolean; pending: boolean; run: RunAction }) {
  const cell = new Map<string, PrefField>()
  const extraRoles: string[] = []
  for (const f of fields) {
    const k = roleKey(f.key)
    if (!k) continue
    cell.set(`${k.role}.${k.part}`, f)
    if (!roleRows.some((r) => r.role === k.role) && !extraRoles.includes(k.role)) extraRoles.push(k.role)
  }
  const rows = [...roleRows, ...extraRoles.map((role) => ({ role, label: role.charAt(0).toUpperCase() + role.slice(1), owner: "factory" }))].filter((r) =>
    columns.some((c) => cell.has(`${r.role}.${c.part}`)),
  )
  const activeColumns = columns.filter((c) => rows.some((r) => cell.has(`${r.role}.${c.part}`)))
  if (rows.length === 0 || activeColumns.length === 0) return null
  const valueOf = (role: string, part: Part) => {
    const f = cell.get(`${role}.${part}`)
    return f ? prefValueText(f) : ""
  }

  return (
    <div role="region" aria-labelledby="role-models-caption" tabIndex={0} className="bg-card overflow-x-auto rounded-lg border">
      <table className="w-full text-sm @max-xl/main:block @xl/main:table-fixed">
        <caption id="role-models-caption" className="sr-only">
          Model and reasoning settings by step
        </caption>
        <thead className="@max-xl/main:hidden">
          <tr className="text-muted-foreground border-b text-start text-xs">
            <th scope="col" className="w-44 px-3 py-2 text-start font-normal">
              Step
            </th>
            {activeColumns.map((c) => (
              <th key={c.part} scope="col" className="px-3 py-2 text-start font-normal">
                {c.label}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y @max-xl/main:block">
          {rows.map((r) => {
            const owner = ownerOf(r.owner)
            const harness = valueOf(r.role, "harness") || valueOf("default", "harness")
            return (
              <tr key={r.role} className="@max-xl/main:grid @max-xl/main:gap-1.5 @max-xl/main:p-3">
                <th scope="row" className="px-3 py-2 text-start font-medium @max-xl/main:block @max-xl/main:p-0">
                  <span className="flex min-h-8 items-center gap-2">
                    <span className={cn("size-2 shrink-0 rounded-full", owner.bg)} aria-hidden />
                    {r.label}
                  </span>
                </th>
                {activeColumns.map((c) => {
                  const f = cell.get(`${r.role}.${c.part}`)
                  const label = c.label
                  const cellClass = "px-3 py-1.5 @max-xl/main:flex @max-xl/main:items-center @max-xl/main:gap-3 @max-xl/main:p-0 @max-xl/main:before:w-20 @max-xl/main:before:shrink-0 @max-xl/main:before:text-xs @max-xl/main:before:text-muted-foreground @max-xl/main:before:content-[attr(data-label)]"
                  if (!f) {
                    return (
                      <td key={c.part} data-label={label} className={cn(cellClass, "text-muted-foreground")}>
                        –
                      </td>
                    )
                  }
                  const text = prefValueText(f)
                  const inheritedText = !text && r.role !== "default" ? valueOf("default", c.part) : ""
                  return (
                    <td key={c.part} data-label={label} className={cellClass}>
                      <Chip
                        f={f}
                        text={text || inheritedText}
                        inherited={Boolean(inheritedText)}
                        placeholder={c.part === "thinking" ? "Harness default" : "Default"}
                        mono={Boolean(c.mono)}
                        harness={harness}
                        operator={operator}
                        detailed={d.detailed}
                        project={d.project}
                        pending={pending}
                        run={run}
                      />
                    </td>
                  )
                })}
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}
