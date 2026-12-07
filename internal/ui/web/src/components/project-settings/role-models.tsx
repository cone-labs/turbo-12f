import { PencilSimple } from "@phosphor-icons/react"

import type { PrefField, PrefsPage } from "@/api/types"
import { Button } from "@/components/cone-labs/button"
import { Tip } from "@/components/cone-labs/tooltip"
import { FieldForm, fieldTip } from "@/components/project-settings/field-form"
import { prefLabel, prefValueText, roleKey } from "@/components/project-settings/pref-labels"
import { ownerOf } from "@/lib/owners"
import type { RunAction } from "@/lib/use-actions"
import { cn } from "@/lib/utils"

type Part = "harness" | "model" | "thinking"

const columns: { part: Part; label: string; mono?: boolean; width?: string; align?: "right" }[] = [
  { part: "harness", label: "Agent", width: "@xl/main:w-36" },
  { part: "model", label: "Model", mono: true },
  { part: "thinking", label: "Reasoning", width: "@xl/main:w-40", align: "right" },
]

const roleRows: { role: string; label: string; owner: string }[] = [
  { role: "default", label: "Every step", owner: "factory" },
  { role: "review", label: "Review", owner: "code-review" },
  { role: "judge", label: "Spec judge", owner: "factory" },
  { role: "explorer", label: "QC explorer", owner: "qa" },
  { role: "observer", label: "Observer", owner: "factory" },
]

export function RoleModels({
  fields,
  d,
  operator,
  editing,
  setEditing,
  pending,
  run,
}: {
  fields: PrefField[]
  d: PrefsPage
  operator: boolean
  editing: string | null
  setEditing: (key: string | null) => void
  pending: boolean
  run: RunAction
}) {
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
  const open = editing ? [...cell.values()].find((f) => f.key === editing) : undefined

  return (
    <div className="border-t">
      <div role="region" aria-labelledby="role-models-caption" tabIndex={0} className="overflow-auto @xl/main:max-h-96">
        <table className="w-full text-sm @max-xl/main:block">
          <caption id="role-models-caption" className="sr-only">
            Model and reasoning settings by step
          </caption>
          <thead className="bg-card sticky top-0 z-1 @max-xl/main:hidden">
            <tr className="text-muted-foreground border-b text-start text-xs">
              <th scope="col" className="w-48 py-2.5 font-normal">
                Step
              </th>
              {activeColumns.map((c) => (
                <th key={c.part} scope="col" className={cn("py-2.5 font-normal", c.width, c.align === "right" && "@xl/main:pe-2.5 @xl/main:text-end")}>
                  {c.label}
                </th>
              ))}
            </tr>
          </thead>
          <tbody className="divide-y @max-xl/main:block">
            {rows.map((r) => {
              const owner = ownerOf(r.owner)
              const unset = r.role === "default" ? "Default" : "–"
              const inherits =
                r.role !== "default" &&
                activeColumns.every((c) => {
                  const f = cell.get(`${r.role}.${c.part}`)
                  return !f || !prefValueText(f)
                })
              return (
                <tr key={r.role} className="hover:bg-muted/25 transition-colors @max-xl/main:grid @max-xl/main:grid-cols-[6rem_minmax(0,1fr)] @max-xl/main:py-2.5">
                  <th scope="row" className="py-2.5 pe-3 text-start font-medium @max-xl/main:col-span-2 @max-xl/main:block @max-xl/main:py-0 @max-xl/main:pb-1">
                    <span className="flex items-center gap-2">
                      <span className={cn("size-2 shrink-0 rounded-full", owner.bg)} aria-hidden />
                      {r.label}
                    </span>
                  </th>
                  {inherits && (
                    <td className="text-muted-foreground mt-0.5 hidden flex-wrap items-center gap-x-1 ps-4 text-xs @max-xl/main:col-span-2 @max-xl/main:flex">
                      Same as every step
                      {operator &&
                        activeColumns.map((c) => {
                          const f = cell.get(`${r.role}.${c.part}`)
                          return f ? (
                            <Button key={c.part} type="button" variant="ghost" size="sm" disabled={pending} aria-label={`Set ${c.label.toLowerCase()} for ${r.label}`} onClick={() => setEditing(f.key)}>
                              {c.label}
                            </Button>
                          ) : null
                        })}
                    </td>
                  )}
                  {activeColumns.map((c) => {
                    const f = cell.get(`${r.role}.${c.part}`)
                    const right = c.align === "right"
                    if (!f) {
                      return (
                        <td
                          key={c.part}
                          data-label={c.label}
                          className={cn(
                            "text-muted-foreground py-2.5 @max-xl/main:col-span-2 @max-xl/main:grid @max-xl/main:grid-cols-subgrid @max-xl/main:items-center @max-xl/main:py-0.5 @max-xl/main:before:text-xs @max-xl/main:before:content-[attr(data-label)]",
                            right && "@xl/main:text-end",
                            inherits && "@max-xl/main:hidden",
                          )}
                        >
                          –
                        </td>
                      )
                    }
                    const text = prefValueText(f)
                    const value = (
                      <span className={cn("truncate", !text && "text-muted-foreground", text && c.mono && "font-mono text-[0.8125rem]")}>{text || unset}</span>
                    )
                    const tip = fieldTip(f, d.detailed, f.safety ? "An Operator approves a change first." : "")
                    const isEditing = editing === f.key
                    return (
                      <td
                        key={c.part}
                        data-label={c.label}
                        className={cn(
                          "max-w-0 py-2 @max-xl/main:col-span-2 @max-xl/main:grid @max-xl/main:max-w-none @max-xl/main:grid-cols-subgrid @max-xl/main:items-center @max-xl/main:py-0.5 @max-xl/main:before:text-muted-foreground @max-xl/main:before:text-xs @max-xl/main:before:content-[attr(data-label)]",
                          right && "@xl/main:text-end",
                          inherits && "@max-xl/main:hidden",
                        )}
                      >
                        {operator ? (
                          <Tip label={tip}>
                            <Button
                              type="button"
                              variant="ghost"
                              size="sm"
                              className={cn(
                                "group/cell max-w-full font-normal",
                                right ? "justify-end @max-xl/main:-ms-2.5 @max-xl/main:justify-start" : "-ms-2.5 justify-start",
                                isEditing && "bg-accent text-foreground",
                              )}
                              disabled={pending}
                              aria-label={`Change ${prefLabel(f.key)}`}
                              onClick={() => setEditing(isEditing ? null : f.key)}
                            >
                              {value}
                              <PencilSimple className="text-muted-foreground size-3.5 shrink-0 opacity-60 transition-opacity group-hover/cell:opacity-100" aria-hidden />
                            </Button>
                          </Tip>
                        ) : (
                          <Tip label={tip}>
                            <span tabIndex={0} className={cn("inline-flex rounded outline-none", right && "@xl/main:justify-end")}>{value}</span>
                          </Tip>
                        )}
                      </td>
                    )
                  })}
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
      {operator && open && (
        <div className="bg-muted/40 mt-3 rounded-lg border p-4">
          <p className="text-sm font-medium">{prefLabel(open.key)}</p>
          <FieldForm key={`${open.key}:${open.value}`} f={open} project={d.project} pending={pending} run={run} onDone={() => setEditing(null)} />
        </div>
      )}
    </div>
  )
}
