import { ArrowsClockwise, CheckCircle, WarningCircle } from "@phosphor-icons/react"
import { useState, type ReactNode } from "react"
import { Link } from "react-router"

import { JsonBody } from "@/api/client"
import type { ClosureItem, ClosureReport, MetricGroup, OverviewPage, TimelinePage, TimelineSpan } from "@/api/types"
import { ActivityLog } from "@/components/activity-log"
import { Confirm } from "@/components/confirm"
import { FactoryDiagram } from "@/components/factory-diagram"
import { Button } from "@/components/optics/button"
import { groupFindings } from "@/components/conversation/blocker"
import { FindingGroupList } from "@/components/conversation/technical-details"
import { isMerged, LaneGrid, ModelUseTable } from "@/components/lane-grid"
import { barTone, RankRow } from "@/components/rank-row"
import { toneClasses, type Tone } from "@/components/status"
import { plainReasons } from "@/components/signoff/verdict"
import { StepLabel } from "@/components/step-name"
import { MetricCell, MetricRow, Tile } from "@/components/ui-kit"
import { failingSpans, failureRate } from "@/components/views/factory-panels"
import { formatNumber, formatPercent } from "@/lib/format"
import { failedExit } from "@/lib/gantt"
import { ownerOf } from "@/lib/owners"
import { conversationPath } from "@/lib/request-tabs"
import { stepLabel } from "@/lib/steps"
import type { RunAction } from "@/lib/use-actions"
import { usePage, type Page } from "@/lib/use-page"
import { cn } from "@/lib/utils"

const plural = (n: number, one: string, many = `${one}s`) => `${formatNumber(n)} ${n === 1 ? one : many}`

export function PartsTile({ d }: { d: OverviewPage }) {
  const ready = d.lanes.filter(isMerged).length
  const meta = [`${formatNumber(ready)}/${formatNumber(d.lanes.length)} merged`, d.extraTries > 0 ? plural(d.extraTries, "extra try", "extra tries") : ""].filter(Boolean).join(" · ")
  return (
    <Tile id="grid" title="Parts" meta={meta}>
      <LaneGrid steps={d.steps} lanes={d.lanes} />
    </Tile>
  )
}

const release: Record<OverviewPage["release"]["state"], { word: string; tone: Tone }> = {
  none: { word: "Nothing to release yet", tone: "neutral" },
  red: { word: "Not ready", tone: "warn" },
  green: { word: "Ready to release", tone: "success" },
  delivered: { word: "Released", tone: "success" },
}

const sentence = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)

export function ReleaseTile({ id, d, detailed }: { id: string; d: OverviewPage; detailed: boolean }) {
  const look = release[d.release.state]
  const word = d.release.state === "red" && d.release.standing ? sentence(d.release.standing) : look.word
  const reasons = d.release.state === "red" ? plainReasons(d.release.reasons, id) : []
  const o = d.outcomes
  const bb = d.bugbash
  const rate = d.quality.catchRate
  const page = (p: string) => conversationPath(id, p, detailed)
  return (
    <Tile id="release" title="Release" to={page("signoff")}>
      <div className="space-y-1">
        <p className="flex items-center gap-2 text-sm font-medium">
          <span aria-hidden className={cn("size-2 rounded-full", toneClasses[look.tone].dot)} />
          {word}
        </p>
        {reasons.length > 0 && (
          <ul className="text-muted-foreground space-y-0.5 pl-4 text-xs">
            {reasons.map((r) => (
              <li key={r} className="text-pretty">
                {r}
              </li>
            ))}
          </ul>
        )}
      </div>
      <MetricRow label="Release checks" className="mt-auto -mb-4 border-b-0 @4xl/main:grid-cols-4 [&>*]:border-b-0">
        <MetricCell
          label="Requirements"
          value={o.criteriaTotal > 0 ? `${formatNumber(o.criteriaMet)}/${formatNumber(o.criteriaTotal)}` : "–"}
          hint={o.criteriaTotal > 0 && o.criteriaMet === o.criteriaTotal ? "All met" : o.criteriaTotal > 0 ? `${formatNumber(o.criteriaTotal - o.criteriaMet)} open` : "None written"}
          to={page("signoff?section=checks")}
        />
        <MetricCell
          label="Caught"
          value={rate === null ? "–" : `${Math.round(rate * 100)}%`}
          hint={`${formatNumber(d.quality.found)} found, ${formatNumber(d.quality.escaped)} got through`}
          tone={d.quality.escaped > 0 ? toneClasses.warn.text : undefined}
          to={page("signoff?section=quality")}
        />
        <MetricCell
          label="Bug bash"
          value={bb ? `${formatNumber(bb.tried)}/${formatNumber(bb.total)}` : "–"}
          hint={bb ? (bb.fail > 0 ? `${formatNumber(bb.fail)} failed` : bb.tried === 0 ? "Not started" : `${formatNumber(bb.pass)} passed`) : "None yet"}
          tone={bb && bb.fail > 0 ? toneClasses.danger.text : undefined}
          to={page("signoff?section=bugbash")}
        />
        <MetricCell
          label="Chosen for you"
          value={`${formatNumber(d.decisions.chosen)}/${formatNumber(d.decisions.total)}`}
          hint="decisions"
          to={page("evidence/decisions")}
        />
      </MetricRow>
    </Tile>
  )
}

type PromoteKind = "project_rule" | "factory_lesson"

function ClosureGroup({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="space-y-1.5">
      <h3 className="text-muted-foreground text-xs font-medium">{title}</h3>
      {children}
    </div>
  )
}

// ClosureTile is the retro the factory writes after the release: what went well, what failed and how it was overcome, and the rules it learned.
export function ClosureTile({ id, pending, run }: { id: string; pending: boolean; run: RunAction }) {
  const { data: r } = usePage<ClosureReport>(`/api/c/${id}/closure`)
  const [saved, setSaved] = useState<ReadonlySet<string>>(new Set())
  if (!r) return null
  const wentWell = r.went_well ?? []
  const failures = r.failures ?? []
  const improvements = r.improvements ?? []
  const rules = (kind: PromoteKind, title: string, items: ClosureItem[]) =>
    items.length > 0 && (
      <ClosureGroup title={title}>
        <ul className="divide-y">
          {items.map((item, index) => {
            const key = `${kind}:${index}`
            return (
              <li key={key} className="flex items-start justify-between gap-3 py-2 first:pt-0 last:pb-0">
                <div className="min-w-0">
                  <p className="text-sm font-medium text-pretty">{item.title}</p>
                  {item.description && <p className="text-muted-foreground text-xs text-pretty">{item.description}</p>}
                </div>
                {r.can_promote &&
                  (saved.has(key) ? (
                    <span className="text-muted-foreground inline-flex shrink-0 items-center gap-1.5 text-xs">
                      <CheckCircle className="text-success size-4" weight="fill" aria-hidden /> Saved for team
                    </span>
                  ) : (
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      className="shrink-0"
                      disabled={pending}
                      aria-label={`Save for team: ${item.title}`}
                      onClick={() =>
                        void run(`/api/c/${id}/closure/promote`, new JsonBody({ kind, title: item.title }), "Saved as a team rule.", () => {
                          setSaved((s) => new Set(s).add(key))
                        })
                      }
                    >
                      Save for team
                    </Button>
                  ))}
              </li>
            )
          })}
        </ul>
      </ClosureGroup>
    )
  return (
    <Tile id="closure" title="Closure">
      {r.summary && <p className="text-sm text-pretty">{r.summary}</p>}
      {wentWell.length > 0 && (
        <ClosureGroup title="Went well">
          <ul className="list-disc space-y-0.5 pl-4 text-sm">
            {wentWell.map((w) => (
              <li key={w} className="text-pretty">
                {w}
              </li>
            ))}
          </ul>
        </ClosureGroup>
      )}
      {failures.length > 0 && (
        <ClosureGroup title="Failures">
          <ul className="space-y-1.5">
            {failures.map((f) => (
              <li key={f.what} className="text-sm text-pretty">
                <p>{f.what}</p>
                {f.how_overcome && <p className="text-muted-foreground text-xs">Overcome: {f.how_overcome}</p>}
              </li>
            ))}
          </ul>
        </ClosureGroup>
      )}
      {improvements.length > 0 && (
        <ClosureGroup title="Improvements">
          <ul className="list-disc space-y-0.5 pl-4 text-sm">
            {improvements.map((w) => (
              <li key={w} className="text-pretty">
                {w}
              </li>
            ))}
          </ul>
        </ClosureGroup>
      )}
      {rules("project_rule", "Project rules saved", r.project_rules ?? [])}
      {rules("factory_lesson", "Factory lessons", r.factory_lessons ?? [])}
    </Tile>
  )
}

export function BlockersTile({ id, d, detailed }: { id: string; d: OverviewPage; detailed: boolean }) {
  const groups = groupFindings(d.openFindings.filter((f) => f.severity === "blocking"))
  const advisory = d.outcomes.advisorySlopCount
  return (
    <Tile id="findings" title="Blockers" meta={formatNumber(groups.length)} to={conversationPath(id, "evidence/factory", detailed)}>
      {groups.length === 0 ? (
        <p className="text-muted-foreground flex items-center gap-2 text-sm">
          <CheckCircle className="text-success size-4" weight="fill" aria-hidden /> Nothing is blocking.
        </p>
      ) : (
        <FindingGroupList groups={groups.slice(0, 4)} />
      )}
      {(groups.length > 4 || advisory > 0) && (
        <p className="text-muted-foreground text-xs">
          {[groups.length > 4 ? `${formatNumber(groups.length - 4)} more` : "", advisory > 0 ? `${plural(advisory, "advisory finding")}, not blocking` : ""].filter(Boolean).join(" · ")}
        </p>
      )}
    </Tile>
  )
}

export function ActivityTile({ id, d, detailed }: { id: string; d: OverviewPage; detailed: boolean }) {
  return (
    <Tile id="recent" title="Activity" to={conversationPath(id, "evidence/logs", detailed)}>
      {d.recent.length === 0 ? <p className="text-muted-foreground text-sm">Nothing yet.</p> : <ActivityLog events={d.recent} filters={false} pageSize={8} />}
    </Tile>
  )
}

export function groupSpans(spans: TimelineSpan[], key: (s: TimelineSpan) => string, now: number): MetricGroup[] {
  const by: Record<string, MetricGroup> = {}
  for (const s of spans) {
    const k = key(s)
    const g = (by[k] ??= { key: k, spans: 0, seconds: 0, tokens: 0, costUsd: 0, toolCalls: 0, toolFailures: 0 })
    g.spans++
    g.seconds += Math.max(0, ((s.endMs ?? now) - s.startMs) / 1000)
    g.tokens += s.tokensIn + s.tokensOut + s.cacheRead + s.cacheWrite
    g.costUsd += s.costUsd
    g.toolCalls += s.toolCalls
    g.toolFailures += s.toolFailures
  }
  return Object.values(by)
}

const slowsWork = (rate: number) => rate >= 0.1

const worstRunsShown = 3

export function ToolErrorsTile({ id, detailed, timeline }: { id: string; detailed: boolean; timeline: Page<TimelinePage> }) {
  const t = timeline.data
  if (!t) return null
  const now = t.endMs ?? Date.now()
  const calls = t.totals.toolCalls
  const failed = t.totals.toolFailures
  const rate = failureRate(calls, failed)
  const ranked = groupSpans(t.spans, (s) => s.role, now)
    .filter((g) => g.toolFailures > 0)
    .sort((a, b) => b.toolFailures - a.toolFailures || failureRate(b.toolCalls, b.toolFailures) - failureRate(a.toolCalls, a.toolFailures))
  const worst = ranked[0]
  const highest = Math.max(...ranked.map((g) => failureRate(g.toolCalls, g.toolFailures)))
  const ended = new Set(t.spans.filter((s) => failedExit(s) || s.error !== ""))
  const runs = [...ended, ...failingSpans(t.spans).filter((s) => !ended.has(s)).toSorted((a, b) => b.toolFailures - a.toolFailures)]
  const to = conversationPath(id, "evidence/factory", detailed)
  return (
    <Tile id="tool-errors" title="Tool errors" to={to}>
      {failed === 0 && ended.size === 0 ? (
        <p className="text-muted-foreground flex items-center gap-2 text-sm">
          <CheckCircle className="text-success size-4" weight="fill" aria-hidden /> No tool call failed.
        </p>
      ) : (
        <>
          <MetricRow label="Tool errors">
            <MetricCell label="Failed calls" value={formatNumber(failed)} hint={`of ${formatNumber(calls)}`} tone={slowsWork(rate) ? toneClasses.warn.text : undefined} />
            <MetricCell
              label="Failure rate"
              value={formatPercent(rate)}
              tone={slowsWork(rate) ? toneClasses.warn.text : undefined}
              tip="Failed tool calls as a share of all of them. The agent saw each failure and usually tried again."
            />
            <MetricCell label="Worst step" value={worst ? stepLabel(worst.key) : "–"} hint={worst ? `${formatNumber(worst.toolFailures)} failed` : undefined} tone="truncate" />
          </MetricRow>
          {ranked.length > 0 && (
            <div>
              <h3 className="text-muted-foreground mb-1 text-xs font-medium">By step</h3>
              <ul className="-mx-2 flex flex-col">
                {ranked.map((g) => {
                  const r = failureRate(g.toolCalls, g.toolFailures)
                  return (
                    <RankRow
                      key={g.key}
                      label={
                        <>
                          <span aria-hidden className={cn("size-2 shrink-0 rounded-full", ownerOf(g.key).bg)} />
                          {g.key ? <StepLabel id={g.key} /> : "Unknown"}
                        </>
                      }
                      extra={
                        <span className="text-muted-foreground text-xs">
                          {formatNumber(g.toolFailures)}/{formatNumber(g.toolCalls)}
                        </span>
                      }
                      value={<span className={slowsWork(r) ? toneClasses.warn.text : "text-muted-foreground"}>{formatPercent(r)}</span>}
                      width={highest > 0 ? (r / highest) * 100 : 0}
                      segments={[{ weight: 1, className: slowsWork(r) ? barTone.failed : barTone.share }]}
                    />
                  )
                })}
              </ul>
            </div>
          )}
          {runs.length > 0 && (
            <div>
              <h3 className="text-muted-foreground mb-1 text-xs font-medium">Worst runs</h3>
              <ul className="divide-y">
                {runs.slice(0, worstRunsShown).map((s) => {
                  const bad = ended.has(s)
                  return (
                    <li key={s.id} className="flex items-start gap-3 py-2 text-sm first:pt-0">
                      <WarningCircle className={cn("mt-0.5 size-4 shrink-0", bad ? toneClasses.warn.text : "text-muted-foreground")} weight={bad ? "fill" : "regular"} aria-hidden />
                      <div className="min-w-0 flex-1">
                        <p className="flex flex-wrap items-center gap-x-2">
                          <StepLabel id={s.role} />
                          <span className="text-muted-foreground text-xs">{s.lane || "Whole conversation"}</span>
                        </p>
                        {(s.error || bad) && <p className="text-muted-foreground line-clamp-2 text-xs text-pretty">{s.error || `Ended: ${s.exit}`}</p>}
                      </div>
                      <span className="text-muted-foreground shrink-0 text-xs tabular-nums">
                        {formatNumber(s.toolFailures)}/{formatNumber(s.toolCalls)}
                      </span>
                    </li>
                  )
                })}
              </ul>
              {runs.length > worstRunsShown && (
                <Link to={to} className="text-muted-foreground hover:text-foreground mt-1 inline-block rounded text-xs outline-none hover:underline">
                  {formatNumber(runs.length - worstRunsShown)} more in Evidence
                </Link>
              )}
            </div>
          )}
        </>
      )}
    </Tile>
  )
}

export function ModelsTile({ id, d, detailed }: { id: string; d: OverviewPage; detailed: boolean }) {
  return (
    <Tile id="models" title="Models" to={conversationPath(id, "evidence/factory", detailed)}>
      <ModelUseTable roles={d.roles} />
    </Tile>
  )
}

export type MapReplan = {
  busy: boolean
  pending: boolean
  merged: number
  unfinished: number
  onReplan: (note: string) => Promise<boolean>
}

export function MapTile({ id, detailed, refreshKey, onSeqAdvance, replan }: { id: string; detailed: boolean; refreshKey: string; onSeqAdvance: () => void; replan?: MapReplan }) {
  const action = replan ? (
    <Confirm
      trigger={
        <Button type="button" variant="outline" size="xs" disabled={replan.busy || replan.pending} focusableWhenDisabled={replan.busy}>
          <ArrowsClockwise aria-hidden />
          Re-plan lanes
        </Button>
      }
      triggerTip={replan.busy ? "Stop or wait for the current build to finish before re-planning." : undefined}
      disabled={replan.busy || replan.pending}
      title="Send back to Strategist?"
      description={
        replan.merged > 0
          ? `This replaces ${plural(replan.unfinished, "unfinished lane")} and keeps ${plural(replan.merged, "merged lane")} on staging. The factory will update the Map and wait for you to click Build it.`
          : `This replaces ${plural(replan.unfinished, "unfinished lane")}. The factory will update the Map and wait for you to click Build it.`
      }
      confirmLabel="Re-plan lanes"
      field={{ label: "What should the Strategist change?", placeholder: "Split API and UI into separate parallel lanes" }}
      onConfirm={replan.onReplan}
    />
  ) : undefined

  return (
    <Tile id="flow" title="Map" to={conversationPath(id, "evidence/factory", detailed)} action={action}>
      <FactoryDiagram id={id} detailed={false} variant="preview" refreshKey={refreshKey} onSeqAdvance={onSeqAdvance} />
    </Tile>
  )
}
