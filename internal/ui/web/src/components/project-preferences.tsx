import { Lock, MagnifyingGlass } from "@phosphor-icons/react"
import { useState, type ReactNode } from "react"

import type { PrefField, PrefsPage } from "@/api/types"
import { BusyBanner, FailedBanner, Notice } from "@/components/banners"
import { Confirm } from "@/components/confirm"
import { Button } from "@/components/cone-labs/button"
import { Label } from "@/components/cone-labs/label"
import { Tip } from "@/components/cone-labs/tooltip"
import { EmptyState } from "@/components/empty-state"
import { Loaded, PageSkeleton } from "@/components/page"
import { RoleModels } from "@/components/project-settings/role-models"
import { SettingCard } from "@/components/project-settings/setting-card"
import { fieldTip } from "@/components/project-settings/field-form"
import { matchesPref, prefControl, prefGroup, prefGroups, prefLabel, prefSummary, prefValueText, roleKey, type PrefGroup } from "@/components/project-settings/pref-labels"
import { useProjectRole } from "@/components/shell/project-role"
import { Chips, SearchInput, Tile } from "@/components/ui-kit"
import { useApp } from "@/lib/store"
import { useActions, type RunAction } from "@/lib/use-actions"
import { usePage } from "@/lib/use-page"
import { cn } from "@/lib/utils"

function Waiting({
  w,
  d,
  project,
  pending,
  run,
  self,
  operator,
}: {
  w: PrefsPage["waiting"][number]
  d: PrefsPage
  project: string
  pending: boolean
  run: RunAction
  self: string
  operator: boolean
}) {
  const [confirmed, setConfirmed] = useState(false)
  const needsSelfConfirm = d.soleOperator && w.by === self
  const confirmId = `confirm-${w.name}`
  const decide = (decision: "approve" | "reject") => async (why: string) => {
    return run(
      `/api/p/${encodeURIComponent(project)}/preferences/decide`,
      { proposal: w.name, decision, why, ...(confirmed ? { confirm: "1" } : {}) },
      decision === "approve" ? "Approved." : "Rejected.",
    )
  }
  const label = prefLabel(w.key)
  return (
    <li className="relative py-4 ps-5">
      {operator && <span className="kerb absolute inset-y-3 inset-s-0 w-1 rounded-full" aria-hidden />}
      <p className="text-sm text-pretty">
        <span className="font-medium">{label}</span> to <code className="bg-muted rounded px-1.5 py-0.5 font-mono text-[0.8125rem] [overflow-wrap:anywhere]">{w.value}</code>
        <span className="text-muted-foreground">
          . {w.by} asked: {w.why}
        </span>
      </p>
      {operator && (
        <div className="mt-3 flex flex-wrap items-center gap-3">
          {needsSelfConfirm && (
            <div className="flex items-center gap-2 text-sm">
              <input id={confirmId} type="checkbox" checked={confirmed} onChange={(e) => setConfirmed(e.target.checked)} className="size-4 accent-current" />
              <Label htmlFor={confirmId} className="font-normal">
                I am the only Admin and confirm my own change
              </Label>
            </div>
          )}
          <div className="flex gap-2 @xl/main:ms-auto">
            <Confirm
              trigger={
                <Button variant="outline" aria-busy={pending || undefined} disabled={pending}>
                  Reject
                </Button>
              }
              title="Reject this change?"
              description={`${label} stays as it is. ${w.by} is not asked again.`}
              confirmLabel="Reject"
              destructive
              field={{ label: "Why" }}
              onConfirm={decide("reject")}
            />
            <Confirm
              trigger={
                <Button aria-busy={pending || undefined} disabled={pending || (needsSelfConfirm && !confirmed)}>
                  Approve
                </Button>
              }
              title="Approve this change?"
              description={`${label} is set to ${w.value} on staging.`}
              confirmLabel="Approve"
              field={{ label: "Why" }}
              onConfirm={decide("approve")}
            />
          </div>
        </div>
      )}
    </li>
  )
}

function LockMark({ label, tip }: { label: string; tip: string }) {
  return (
    <Tip label={tip}>
      <span role="img" aria-label={label} className="text-muted-foreground grid size-6 place-items-center">
        <Lock className="size-4" aria-hidden />
      </span>
    </Tip>
  )
}

function PrefSection({ id, title, summary, changed, aside, children }: { id: string; title: string; summary?: string; changed: number; aside?: ReactNode; children: ReactNode }) {
  return (
    <section id={`pref-${id}`} aria-labelledby={`pref-${id}-title`}>
      <div className="mb-2 flex min-h-8 flex-wrap items-center gap-x-3 gap-y-0.5">
        <h2 id={`pref-${id}-title`} className="text-base font-semibold">
          {title}
        </h2>
        {summary && <p className="text-muted-foreground min-w-0 truncate text-sm">{summary}</p>}
        <div className="ms-auto flex items-center gap-2">
          {changed > 0 && (
            <span className="text-muted-foreground inline-flex items-center gap-1.5 text-xs">
              <span className="bg-primary size-2 rounded-full" aria-hidden />
              {changed} customised
            </span>
          )}
          {aside}
        </div>
      </div>
      {children}
    </section>
  )
}

function FactRow({ f, detailed }: { f: PrefField; detailed: boolean }) {
  const text = prefValueText(f)
  return (
    <li className="flex min-h-10 flex-col justify-center gap-0.5 border-b py-2 @xl/main:flex-row @xl/main:items-baseline @xl/main:justify-between @xl/main:gap-6">
      <Tip label={fieldTip(f, detailed)}>
        <span className="text-sm font-medium @xl/main:shrink-0">{prefLabel(f.key)}</span>
      </Tip>
      <span className={cn("min-w-0 text-sm [overflow-wrap:anywhere] @xl/main:max-w-[65%] @xl/main:text-end", text ? "font-mono text-[0.8125rem]" : "text-muted-foreground")}>{text || "Default"}</span>
    </li>
  )
}

function PrefBlock({
  d,
  g,
  fields,
  operator,
  pending,
  run,
}: {
  d: PrefsPage
  g: { id: PrefGroup; title: string }
  fields: PrefField[]
  operator: boolean
  pending: boolean
  run: RunAction
}) {
  const roles = fields.filter((f) => roleKey(f.key))
  const rows = fields.filter((f) => !roleKey(f.key)).sort((a, b) => Number(prefControl(a) === "text") - Number(prefControl(b) === "text"))
  const facts = g.id === "facts"
  const summaryFields = g.id === "team" ? roles.filter((f) => roleKey(f.key)!.role === "default") : fields
  return (
    <PrefSection
      id={g.id}
      title={g.title}
      summary={facts ? undefined : prefSummary(summaryFields)}
      changed={facts ? 0 : fields.filter((f) => f.set).length}
      aside={facts && <LockMark label="Set by DevOps in the repository" tip="DevOps sets these in the project's repository." />}
    >
      <div className="space-y-3">
        {roles.length > 0 && <RoleModels fields={roles} d={d} operator={operator} pending={pending} run={run} />}
        {rows.length > 0 && facts && (
          <ul className="bg-card grid rounded-lg border px-3 @3xl/main:grid-cols-2 @3xl/main:gap-x-8 [&>li:last-child]:border-b-0">
            {rows.map((f) => (
              <FactRow key={`${f.file}:${f.key}`} f={f} detailed={d.detailed} />
            ))}
          </ul>
        )}
        {rows.length > 0 && !facts && (
          <ul className="grid gap-3">
            {rows.map((f) => (
              <SettingCard
                key={`${f.file}:${f.key}:${f.value}`}
                f={f}
                project={d.project}
                detailed={d.detailed}
                editable={operator && f.file === d.editableFile}
                tracked={f.file === d.editableFile}
                pending={pending}
                run={run}
              />
            ))}
          </ul>
        )}
      </div>
    </PrefSection>
  )
}

export function ProjectPreferencesPanel({ project, detailed, embedded = false, actions }: { project: string; detailed: boolean; embedded?: boolean; actions?: ReactNode }) {
  const page = usePage<PrefsPage>(`/api/p/${encodeURIComponent(project)}/preferences${detailed ? "?view=detailed" : ""}`)
  const { pending, run } = useActions(page.refetch)
  const session = useApp((s) => s.session)
  const storeRole = useProjectRole(project)
  const self = session?.signedIn ? session.email : ""
  const [query, setQuery] = useState("")
  const [show, setShow] = useState<"all" | "changed">("all")

  return (
    <Loaded
      page={page}
      skeleton={<PageSkeleton rows={embedded ? 2 : 4} />}
      errorTitle={embedded ? `Could not load preferences for ${project}` : undefined}
      refreshLabel={embedded ? "The preferences could not be refreshed" : undefined}
    >
      {(d) => {
        const canManage = d.canManage ?? storeRole === "admin"
        const base = d.fields.filter((f) => d.detailed || f.key !== "schema")
        const customisedHere = (f: (typeof base)[number]) => f.set && f.file === d.editableFile
        const customised = base.filter(customisedHere).length
        const passes = (f: (typeof base)[number]) => matchesPref(f, query) && (show === "all" || customisedHere(f))
        const roleHits = new Set(base.filter((f) => roleKey(f.key) && passes(f)).map((f) => roleKey(f.key)!.role))
        if (roleHits.size > 0) roleHits.add("default")
        const keep = (f: (typeof base)[number]) => {
          const role = roleKey(f.key)
          return role ? roleHits.has(role.role) : passes(f)
        }
        const sections = prefGroups
          .map((g) => ({ g, fields: base.filter((f) => prefGroup(f, d.editableFile) === g.id && keep(f)) }))
          .filter((s) => s.fields.length > 0)
        const filtering = query.trim() !== "" || show === "changed"
        return (
          <div className="space-y-6">
            {d.busy && <BusyBanner>The factory is committing your change on staging. This page refreshes by itself.</BusyBanner>}
            <FailedBanner failed={d.failed} details={d.failedLines} lead="The last change did not go through" />
            {!canManage && <Notice>Only a project Admin changes these settings; you see them as they are on staging.</Notice>}

            {d.waiting.length > 0 && (
              <Tile id="pref-waiting" title="Waiting for an Admin" meta={d.waiting.length}>
                <ul className="divide-y border-t">
                  {d.waiting.map((w) => (
                    <Waiting key={w.name} w={w} d={d} project={d.project} pending={pending} run={run} self={self} operator={canManage} />
                  ))}
                </ul>
              </Tile>
            )}

            {(base.length > 6 || customised > 0 || actions) && (
              <div className="flex flex-wrap items-center gap-2">
                {base.length > 6 && <SearchInput className="w-full @xl/main:w-72" label="Search preferences" placeholder="Search settings" value={query} onChange={setQuery} />}
                {customised > 0 && (
                  <Chips
                    label="Show"
                    value={show}
                    onChange={setShow}
                    options={[
                      { value: "all", label: "All" },
                      { value: "changed", label: "Customised only", count: customised },
                    ]}
                  />
                )}
                {actions && <div className="ms-auto">{actions}</div>}
              </div>
            )}

            {sections
              .filter((s) => s.g.id === "team")
              .map(({ g, fields }) => (
                <PrefBlock key={g.id} d={d} g={g} fields={fields} operator={canManage} pending={pending} run={run} />
              ))}

            {sections.some((s) => s.g.id !== "team" && s.g.id !== "facts") && (
              <div className="-mb-6 @3xl/main:columns-2 @3xl/main:gap-x-6">
                {sections
                  .filter((s) => s.g.id !== "team" && s.g.id !== "facts")
                  .map(({ g, fields }) => (
                    <div key={g.id} className="mb-6 break-inside-avoid">
                      <PrefBlock d={d} g={g} fields={fields} operator={canManage} pending={pending} run={run} />
                    </div>
                  ))}
              </div>
            )}

            {sections
              .filter((s) => s.g.id === "facts")
              .map(({ g, fields }) => (
                <PrefBlock key={g.id} d={d} g={g} fields={fields} operator={canManage} pending={pending} run={run} />
              ))}

            {sections.length === 0 && base.length > 0 && (
              <EmptyState
                icon={MagnifyingGlass}
                variant="card"
                title={query.trim() ? `No setting matches “${query.trim()}”` : "Nothing is customised yet"}
                action={
                  filtering && (
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => {
                        setQuery("")
                        setShow("all")
                      }}
                    >
                      Show all
                    </Button>
                  )
                }
              />
            )}

            {d.detailed && d.fixed.length > 0 && !filtering && (
              <PrefSection id="fixed" title="Fixed rules" changed={0} aside={<LockMark label="Built into the factory" tip="Built into the factory, so no setting turns them off." />}>
                <ul className="bg-card divide-y rounded-lg border px-3">
                  {d.fixed.map((r) => (
                    <li key={r} className="py-2.5 text-sm">
                      {r}
                    </li>
                  ))}
                </ul>
              </PrefSection>
            )}
          </div>
        )
      }}
    </Loaded>
  )
}
