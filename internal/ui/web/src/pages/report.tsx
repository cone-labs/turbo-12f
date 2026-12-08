import NumberFlow from "@number-flow/react"
import { CheckCircle, ListBullets } from "@phosphor-icons/react"
import { useState, type ReactNode } from "react"
import { Link } from "react-router"

import type { ReportPage } from "@/api/types"
import { Loaded, PageSkeleton } from "@/components/page"
import { Badge } from "@/components/cone-labs/badge"
import { Button } from "@/components/cone-labs/button"
import { Tip } from "@/components/cone-labs/tooltip"
import { EmptyState } from "@/components/empty-state"
import { ScrollRegion } from "@/components/scroll-region"
import { SectorBar, type Sector } from "@/components/signoff/sector-bar"
import { Limited, SignoffSection } from "@/components/signoff/section"
import { StepLabel } from "@/components/step-name"
import { StateChip, StatusDot, VerdictBadge, VerdictIcon, stateInfo, type Tone } from "@/components/status"
import { ClampText } from "@/components/ui-kit"
import { formatNumber, formatPercent } from "@/lib/format"
import { conversationPath } from "@/lib/request-tabs"
import { stepLabel } from "@/lib/steps"
import { useApp } from "@/lib/store"
import { plainTitle } from "@/lib/text"
import type { Page } from "@/lib/use-page"

const READY = new Set(["Ready to try on the test site", "Live"])
const NEEDS_PERSON = new Set(["Stuck: needs you", "Waiting for your OK"])
const sectorOf = (state: string): Sector => (READY.has(state) ? "pass" : state === "Stuck: needs you" ? "fail" : "todo")

function Block({ id, title, children }: { id: string; title: string; children: ReactNode }) {
  return (
    <section aria-labelledby={`${id}-title`} className="space-y-3">
      <h3 id={`${id}-title`} className="text-sm font-medium">
        {title}
      </h3>
      {children}
    </section>
  )
}

function Part({ title, lane, state, reason }: { title: string; lane: string; state: string; reason?: string }) {
  return (
    <li className="flex min-w-0 flex-col gap-1 py-2.5 first:pt-0 last:pb-0">
      <div className="flex items-center gap-3">
        <div className="min-w-0 flex-1">
          <Tip label={title}>
            <p className="line-clamp-2 text-sm leading-snug font-medium break-words">{title}</p>
          </Tip>
          <p className="text-muted-foreground mt-0.5 font-mono text-xs">{lane}</p>
        </div>
        {NEEDS_PERSON.has(state) ? (
          <StateChip state={state} className="shrink-0" />
        ) : (
          <span className="text-muted-foreground inline-flex shrink-0 items-center gap-1.5 text-xs whitespace-nowrap">
            <StatusDot tone={stateInfo(state).tone} />
            {state}
          </span>
        )}
      </div>
      {reason && state === "Stuck: needs you" && (
        <Tip label={reason}>
          <p className="text-muted-foreground line-clamp-3 text-xs break-words">{reason}</p>
        </Tip>
      )}
    </li>
  )
}

function standing(d: ReportPage | null): { count?: string; tone: Tone; word: string } {
  if (!d || d.tasks.length === 0) return { tone: "neutral", word: "No parts yet" }
  const count = `${formatNumber(d.ready)}/${formatNumber(d.tasks.length)}`
  const stuck = d.tasks.filter((t) => t.state === "Stuck: needs you").length
  const waiting = d.tasks.filter((t) => t.state === "Waiting for your OK").length
  const open = d.tasks.filter((t) => !READY.has(t.state)).length
  if (stuck > 0) return { count, tone: "danger", word: `${formatNumber(stuck)} stuck` }
  if (waiting > 0) return { count, tone: "warn", word: `${formatNumber(waiting)} wait for you` }
  if (open > 0) return { count, tone: "info", word: `${formatNumber(open)} in progress` }
  return { count, tone: "success", word: "All ready" }
}

function Summary({ id, d, detailed }: { id: string; d: ReportPage; detailed: boolean }) {
  const [showReady, setShowReady] = useState(false)
  const ready = d.tasks.filter((t) => READY.has(t.state))
  const open = d.tasks.filter((t) => !READY.has(t.state))
  const visible = detailed || showReady ? d.tasks : open
  return (
    <>
      {d.asked.length > 0 && (
        <Block id="report-asked" title="Request">
          <Limited items={d.asked} noun="requests" limit={1}>
            {(rows) =>
              rows.map((a, i) => (
                <blockquote key={i} className="border-s-2 ps-4 text-base leading-snug text-balance">
                  <ClampText text={plainTitle(a)} title="Request" lines={3} />
                </blockquote>
              ))
            }
          </Limited>
        </Block>
      )}

      <Block id="report-parts" title="Parts">
        {d.tasks.length === 0 ? (
          <EmptyState
            variant="inline"
            icon={ListBullets}
            title="No parts yet"
            action={
              <Button variant="ghost" render={<Link to={conversationPath(id, "overview", detailed)} />}>
                See progress
              </Button>
            }
          />
        ) : (
          <>
            <div className="space-y-2">
              <p className="text-muted-foreground flex items-baseline gap-1.5 text-xs">
                Ready to try
                <span className="text-foreground text-sm font-medium tabular-nums">
                  <NumberFlow value={d.ready} locales="en-US" />/<NumberFlow value={d.tasks.length} locales="en-US" />
                </span>
              </p>
              <SectorBar sectors={d.tasks.map((t) => sectorOf(t.state))} label={`${d.ready}/${d.tasks.length} ready to try`} />
            </div>
            {visible.length === 0 ? (
              <EmptyState variant="inline" icon={CheckCircle} title="Every part is ready to try" />
            ) : (
              <Limited items={visible} noun="parts">
                {(rows) => (
                  <ul className="divide-y">
                    {rows.map((t) => (
                      <Part key={t.lane} title={t.title} lane={t.lane} state={t.state} reason={t.reason} />
                    ))}
                  </ul>
                )}
              </Limited>
            )}
            {!detailed && !showReady && ready.length > 0 && (
              <Button variant="ghost" className="-ms-3 self-start" onClick={() => setShowReady(true)}>
                Show the {formatNumber(ready.length)} ready {ready.length === 1 ? "part" : "parts"}
              </Button>
            )}
          </>
        )}
      </Block>
    </>
  )
}

function Detail({ d, detail, operator, qualityShown }: { d: ReportPage; detail: NonNullable<ReportPage["detail"]>; operator: boolean; qualityShown: boolean }) {
  return (
    <div className="space-y-6 border-t pt-4">
      {d.checks.length > 0 && (
        <Block id="report-checked" title="How we checked it">
          <Limited items={d.checks} noun="checks">
            {(rows) => (
              <ul className="divide-y">
                {rows.map((c, i) => (
                  <li key={i} className="flex items-start gap-3 py-2.5 first:pt-0 last:pb-0">
                    <VerdictIcon verdict={c.verdict} className="mt-0.5" />
                    <div className="min-w-0 text-sm">
                      <p className="text-pretty">{c.text}</p>
                      {c.result && <p className="text-muted-foreground text-xs">{c.result}</p>}
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </Limited>
        </Block>
      )}

      {!operator && !qualityShown && d.catchRate !== null && (
        <Block id="report-quality" title="Quality">
          <div>
            <p className="text-muted-foreground text-xs">Caught before release</p>
            <p className="text-3xl leading-tight font-semibold tabular-nums">{formatPercent(d.catchRate)}</p>
            <p className="text-muted-foreground mt-0.5 text-xs tabular-nums">
              {formatNumber(d.found)} found · {formatNumber(d.escaped)} escaped · {formatNumber(d.questions)} questions after confirm
            </p>
          </div>
        </Block>
      )}

      <Block id="report-roles" title="Role results">
        <Limited items={detail.roleResults} noun="results">
          {(rows) => (
            <ScrollRegion label="Role results" className="rounded-lg border">
              <table className="w-full text-sm">
                <thead>
                  <tr className="bg-muted/50 text-muted-foreground text-start text-xs">
                    <th scope="col" className="px-3 py-2 font-medium">Role</th>
                    <th scope="col" className="px-3 py-2 font-medium">Step</th>
                    <th scope="col" className="px-3 py-2 font-medium">Verdict</th>
                    <th scope="col" className="px-3 py-2 text-end font-medium">Findings</th>
                  </tr>
                </thead>
                <tbody>
                  {rows.map((r, i) => (
                    <tr key={`${r.role}-${r.step}-${i}`} className="border-t">
                      <td className="px-3 py-2"><StepLabel id={r.role} /></td>
                      <td className="text-muted-foreground px-3 py-2"><StepLabel id={r.step} /></td>
                      <td className="px-3 py-2">
                        <VerdictBadge verdict={r.verdict} />
                        {r.stub && <Badge variant="outline" className="ms-2">stub</Badge>}
                      </td>
                      <td className="px-3 py-2 text-end tabular-nums">{formatNumber(r.findings)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </ScrollRegion>
          )}
        </Limited>
      </Block>

      {detail.needsOk.length > 0 && (
        <Block id="report-needsok" title="Waiting for a person">
          <Limited items={detail.needsOk} noun="items">
            {(rows) => (
              <ul className="divide-y">
                {rows.map((n) => (
                  <li key={`${n.lane}-${n.rule}`} className="py-2.5 first:pt-0 last:pb-0">
                    <p className="text-sm">
                      <span className="font-mono text-xs">{n.lane}</span> <span className="text-muted-foreground font-mono text-xs">{n.rule}</span>
                    </p>
                    <ClampText text={n.text} title={n.rule} lines={2} className="text-muted-foreground text-sm" />
                  </li>
                ))}
              </ul>
            )}
          </Limited>
        </Block>
      )}

      {detail.notDoneByRole.length > 0 && (
        <Block id="report-notdonerole" title="Left undone, by role">
          <Limited items={detail.notDoneByRole} noun="items">
            {(rows) => (
              <ul className="divide-y">
                {rows.map((n, i) => (
                  <li key={i} className="py-2.5 first:pt-0 last:pb-0">
                    <StepLabel id={n.role} className="text-xs" />
                    <ClampText text={n.text} title={stepLabel(n.role)} lines={2} className="text-sm" />
                  </li>
                ))}
              </ul>
            )}
          </Limited>
        </Block>
      )}
    </div>
  )
}

export function ReportSection({ id, detailed, page, qualityShown }: { id: string; detailed: boolean; page: Page<ReportPage>; qualityShown: boolean }) {
  const operator = useApp((s) => s.session?.signedIn === true && s.session.operator)
  const st = standing(page.data)

  return (
    <SignoffSection anchor="report" title="Report" count={st.count} tone={st.tone} word={st.word}>
      <Loaded page={page} skeleton={<PageSkeleton rows={1} />}>
        {(d) => (
          <>
            <Summary id={id} d={d} detailed={detailed} />
            {d.detail && <Detail d={d} detail={d.detail} operator={operator} qualityShown={qualityShown} />}
          </>
        )}
      </Loaded>
    </SignoffSection>
  )
}
