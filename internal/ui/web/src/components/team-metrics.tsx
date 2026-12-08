import { Trophy, UsersThree } from "@phosphor-icons/react"
import { useState } from "react"
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip as ChartTooltip, XAxis, YAxis } from "recharts"

import type { ContributorStat, MilestoneStat, TeamRoleStat } from "@/api/types"
import { chartColors, compactNumber } from "@/components/charts"
import { Badge } from "@/components/cone-labs/badge"
import { Tip } from "@/components/cone-labs/tooltip"
import { Card } from "@/components/cone-labs/card"
import { EmptyState } from "@/components/empty-state"
import { ScrollRegion } from "@/components/scroll-region"
import { Meter, MetricCell, MetricRow, Tile } from "@/components/ui-kit"
import { formatDuration, formatNumber, formatPercent, formatUsd } from "@/lib/format"
import { cn } from "@/lib/utils"

const chartAxis = { fill: "var(--muted-foreground)", fontSize: 12 }
const chartTip = { background: "var(--popover)", border: "1px solid var(--border)", borderRadius: 10, color: "var(--popover-foreground)", fontSize: 12 }

type ContributorMetric = "score" | "tokens" | "spend" | "released"

function contributorCost(c: ContributorStat): number {
  return c.usd > 0 ? c.usd : (c.estimatedUsd ?? 0)
}

function shortActor(actor: string): string {
  const at = actor.indexOf("@")
  const base = at > 0 ? actor.slice(0, at) : actor
  return base.length > 16 ? `${base.slice(0, 15)}…` : base
}

function metricValue(c: ContributorStat, metric: ContributorMetric): number {
  switch (metric) {
    case "score":
      return c.score
    case "tokens":
      return c.tokens
    case "spend":
      return contributorCost(c)
    case "released":
      return c.released
  }
}

const contributorMeasures: Record<ContributorMetric, { label: string; color: string; fmt: (n: number) => string; tick: (n: number) => string }> = {
  score: { label: "Score", color: "var(--primary)", fmt: formatNumber, tick: compactNumber },
  tokens: { label: "Tokens", color: chartColors.violet, fmt: formatNumber, tick: compactNumber },
  spend: { label: "Spend", color: chartColors.pass, fmt: formatUsd, tick: (n) => formatUsd(n).replace(/\.00$/, "") },
  released: { label: "Released", color: chartColors.blue, fmt: formatNumber, tick: compactNumber },
}

const tableClass = "w-full text-sm tabular-nums @max-2xl/main:block"
const headClass = "@max-2xl/main:hidden"
const bodyClass = "divide-y @max-2xl/main:block"
const rowClass = "hover:bg-muted/40 transition-colors @max-2xl/main:flex @max-2xl/main:flex-wrap @max-2xl/main:items-start @max-2xl/main:px-3.5 @max-2xl/main:py-3"
const nameCell = "@max-2xl/main:block @max-2xl/main:w-[calc(100%-6rem)] @max-2xl/main:p-0"
const scoreCell = "@max-2xl/main:block @max-2xl/main:w-24 @max-2xl/main:p-0"
const pairCell =
  "@max-2xl/main:inline-flex @max-2xl/main:gap-1 @max-2xl/main:p-0 @max-2xl/main:pt-1.5 @max-2xl/main:pe-4 @max-2xl/main:text-xs @max-2xl/main:before:text-muted-foreground @max-2xl/main:before:content-[attr(data-label)]"

function scoreTone(score: number): string {
  if (score >= 80) return "bg-success/15 text-success border-success/30"
  if (score >= 55) return "bg-warning/15 text-warning border-warning/30"
  return "bg-muted text-muted-foreground border-border"
}

export function TeamRolesTile({
  roles,
  className,
  id = "team-roles",
}: {
  roles: TeamRoleStat[]
  className?: string
  id?: string
}) {
  return (
    <Tile
      id={id}
      title="Roles in the factory team"
      info="Multi-role engineering team (Product Analyst, Tech Lead, Architect, Engineer, QA, Security, Reviewer, Release Manager) scored quantitatively by pass rate, reliability, and findings."
      icon={<UsersThree className="size-4" aria-hidden />}
      className={className}
    >
      {roles.length === 0 ? (
        <EmptyState variant="inline" icon={UsersThree} title="No role runs recorded yet" />
      ) : (
        <ScrollRegion label="Roles in the factory team" className="rounded-lg border">
          <table className={tableClass}>
            <thead className={headClass}>
              <tr className="bg-muted/50 text-muted-foreground text-start text-xs">
                <th scope="col" className="px-3.5 py-2 font-medium">Role</th>
                <th scope="col" className="px-3 py-2 text-end font-medium">Score</th>
                <th scope="col" className="px-3 py-2 text-end font-medium">Share</th>
                <th scope="col" className="px-3 py-2 text-end font-medium">Runs</th>
                <th scope="col" className="px-3 py-2 text-end font-medium">Pass rate</th>
                <th scope="col" className="px-3 py-2 text-end font-medium">Findings</th>
                <th scope="col" className="px-3 py-2 text-end font-medium">Time</th>
                <th scope="col" className="px-3.5 py-2 text-end font-medium">Cost</th>
              </tr>
            </thead>
            <tbody className={bodyClass}>
              {roles.map((r) => {
                const cost = r.usd > 0 ? r.usd : (r.estimatedUsd ?? 0)
                return (
                  <tr key={r.role} className={rowClass}>
                    <td className={cn("px-3.5 py-2.5 text-start", nameCell)}>
                      <div className="flex flex-wrap items-center gap-1.5">
                        <span className="font-medium">{r.title}</span>
                        <Badge variant="outline" className="font-mono text-xs">
                          {r.role}
                        </Badge>
                      </div>
                      <p className="text-muted-foreground line-clamp-1 text-xs @max-2xl/main:line-clamp-none">{r.responsibility}</p>
                    </td>
                    <td className={cn("px-3 py-2.5 text-end", scoreCell)}>
                      <span
                        className={cn(
                          "inline-flex items-center justify-center rounded-full border px-2 py-0.5 text-xs font-semibold",
                          scoreTone(r.effectiveness),
                        )}
                      >
                        {formatNumber(r.effectiveness)}/100
                      </span>
                    </td>
                    <td data-label="Share" className={cn("px-3 py-2.5 text-end", pairCell)}>{formatPercent(r.contributionShare)}</td>
                    <td data-label="Runs" className={cn("px-3 py-2.5 text-end", pairCell)}>
                      {formatNumber(r.runs)}
                      {r.failed > 0 && (
                        <span className="text-muted-foreground ms-1 text-xs">({formatNumber(r.failed)} fail)</span>
                      )}
                    </td>
                    <td data-label="Pass rate" className={cn("px-3 py-2.5 text-end", pairCell)}>{formatPercent(r.passRate)}</td>
                    <td data-label="Findings" className={cn("px-3 py-2.5 text-end", pairCell)}>{formatNumber(r.findings)}</td>
                    <td data-label="Time" className={cn("px-3 py-2.5 text-end whitespace-nowrap", pairCell)}>{formatDuration(r.seconds)}</td>
                    <td data-label="Cost" className={cn("px-3.5 py-2.5 text-end", pairCell)}>{cost > 0 ? formatUsd(cost) : "n/a"}</td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </ScrollRegion>
      )}
    </Tile>
  )
}

export function ContributorsTile({
  contributors,
  className,
  id = "contributors",
}: {
  contributors: ContributorStat[]
  className?: string
  id?: string
}) {
  const [metric, setMetric] = useState<ContributorMetric>("score")
  const spec = contributorMeasures[metric]
  const sorted = [...contributors].sort((a, b) => metricValue(b, metric) - metricValue(a, metric) || b.score - a.score || a.actor.localeCompare(b.actor))
  const topBy = (m: ContributorMetric) => [...contributors].sort((a, b) => metricValue(b, m) - metricValue(a, m))[0]
  const topScore = topBy("score")
  const topTokens = topBy("tokens")
  const topSpend = topBy("spend")
  const totalTokens = contributors.reduce((sum, c) => sum + c.tokens, 0)
  const totalSpend = contributors.reduce((sum, c) => sum + contributorCost(c), 0)
  const totalReleased = contributors.reduce((sum, c) => sum + c.released, 0)
  const totalConversations = contributors.reduce((sum, c) => sum + c.requestsOpened, 0)
  const chartData = sorted.slice(0, 10).map((c) => ({ actor: c.actor, short: shortActor(c.actor), value: metricValue(c, metric) }))
  const chartHeight = Math.max(120, Math.min(320, chartData.length * 40 + 32))

  return (
    <Tile
      id={id}
      title="Contributions by person"
      meta={contributors.length > 0 ? contributors.length : undefined}
      info="Quantitative evaluation of operators running the factory: score combines delivery output (45%), ship rate (35%), and review/decision activity (20%)."
      icon={<Trophy className="size-4" aria-hidden />}
      className={className}
    >
      {contributors.length === 0 ? (
        <EmptyState variant="inline" icon={Trophy} title="No operator activity recorded yet" />
      ) : (
        <div className="grid gap-4">
          <MetricRow tabs label="Compare contributors by" className="@4xl/main:grid-cols-4 @4xl/main:[&>*]:border-b-0 [&>*:nth-last-child(-n+2)]:border-b-0">
            <MetricCell
              label="Top score"
              value={formatNumber(topScore?.score ?? 0)}
              hint={topScore ? shortActor(topScore.actor) : "–"}
              selected={metric === "score"}
              onSelect={() => setMetric("score")}
            />
            <MetricCell
              label="Tokens"
              value={totalTokens > 0 ? compactNumber(totalTokens) : "–"}
              hint={topTokens && totalTokens > 0 ? `${shortActor(topTokens.actor)} · ${formatPercent(topTokens.tokens / totalTokens)}` : "–"}
              selected={metric === "tokens"}
              onSelect={() => setMetric("tokens")}
            />
            <MetricCell
              label="Spend"
              value={totalSpend > 0 ? formatUsd(totalSpend) : "–"}
              hint={topSpend && totalSpend > 0 ? `${shortActor(topSpend.actor)} · ${formatPercent(contributorCost(topSpend) / totalSpend)}` : "–"}
              selected={metric === "spend"}
              onSelect={() => setMetric("spend")}
            />
            <MetricCell
              label="Released"
              value={formatNumber(totalReleased)}
              hint={`${formatNumber(totalConversations)} conversations`}
              selected={metric === "released"}
              onSelect={() => setMetric("released")}
            />
          </MetricRow>

          <div
            role="img"
            aria-label={`Contributions by person comparison chart by ${spec.label}`}
            className="w-full"
            style={{ height: chartHeight }}
          >
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={chartData} layout="vertical" margin={{ left: 0, right: 16, top: 4, bottom: 4 }}>
                <CartesianGrid horizontal={false} stroke="var(--border)" strokeDasharray="2 4" />
                <XAxis type="number" tick={chartAxis} stroke="var(--border)" tickLine={false} tickFormatter={spec.tick} allowDecimals={metric === "spend"} />
                <YAxis type="category" dataKey="short" tick={chartAxis} stroke="none" width={116} tickLine={false} />
                <ChartTooltip
                  contentStyle={chartTip}
                  cursor={{ fill: "var(--muted)" }}
                  labelFormatter={(_, payload) => String(payload?.[0]?.payload?.actor ?? "")}
                  formatter={(v) => [spec.fmt(Number(v)), spec.label]}
                />
                <Bar dataKey="value" fill={spec.color} radius={[0, 4, 4, 0]} maxBarSize={24} isAnimationActive={false} />
              </BarChart>
            </ResponsiveContainer>
          </div>

          <ScrollRegion label="Contributions by person table" className="rounded-lg border">
            <table className={tableClass}>
              <thead className={headClass}>
                <tr className="bg-muted/50 text-muted-foreground text-start text-xs">
                  <th scope="col" className="px-3.5 py-2 font-medium">Person</th>
                  <th scope="col" className={cn("px-3 py-2 text-end font-medium", metric === "score" && "text-foreground")}>Score</th>
                  <th scope="col" className="px-3 py-2 text-end font-medium">Conversations</th>
                  <th scope="col" className={cn("px-3 py-2 text-end font-medium", metric === "released" && "text-foreground")}>Released</th>
                  <th scope="col" className="px-3 py-2 text-end font-medium">Ship rate</th>
                  <th scope="col" className="px-3 py-2 text-end font-medium">Criteria</th>
                  <th scope="col" className="px-3 py-2 text-end font-medium">Decisions</th>
                  <th scope="col" className="px-3 py-2 text-end font-medium">Actions</th>
                  <th scope="col" className={cn("px-3 py-2 text-end font-medium", metric === "tokens" && "text-foreground")}>Tokens</th>
                  <th scope="col" className={cn("px-3.5 py-2 text-end font-medium", metric === "spend" && "text-foreground")}>Spend</th>
                </tr>
              </thead>
              <tbody className={bodyClass}>
                {sorted.map((c) => {
                  const cost = contributorCost(c)
                  return (
                    <tr key={c.actor} className={rowClass}>
                      <td className={cn("px-3.5 py-2.5 text-start", nameCell)}>
                        <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5">
                          <span className="font-medium [overflow-wrap:anywhere]">{c.actor}</span>
                          {c.tags[0] && (
                            <Tip label={c.tags.length > 1 ? c.tags.join(" · ") : undefined}>
                              <span className="text-muted-foreground text-xs">{c.tags[0]}</span>
                            </Tip>
                          )}
                        </div>
                      </td>
                      <td data-label="Score" className={cn("px-3 py-2.5 text-end", scoreCell, "@max-2xl/main:inline-flex @max-2xl/main:justify-end @max-2xl/main:gap-1 @max-2xl/main:font-medium @max-2xl/main:before:text-muted-foreground @max-2xl/main:before:font-normal @max-2xl/main:before:content-[attr(data-label)]")}>
                        {formatNumber(c.score)}
                      </td>
                      <td data-label="Conversations" className={cn("px-3 py-2.5 text-end", pairCell)}>{formatNumber(c.requestsOpened)}</td>
                      <td data-label="Released" className={cn("px-3 py-2.5 text-end", pairCell)}>{formatNumber(c.released)}</td>
                      <td data-label="Ship rate" className={cn("px-3 py-2.5 text-end", pairCell)}>{c.requestsOpened > 0 ? formatPercent(c.shipRate) : "–"}</td>
                      <td data-label="Criteria" className={cn("px-3 py-2.5 text-end", pairCell)}>{formatNumber(c.criteriaShipped)}</td>
                      <td data-label="Decisions" className={cn("px-3 py-2.5 text-end", pairCell)}>{formatNumber(c.decisionsAnswered)}</td>
                      <td data-label="Actions" className={cn("px-3 py-2.5 text-end", pairCell)}>{formatNumber(c.actions)}</td>
                      <td data-label="Tokens" className={cn("px-3 py-2.5 text-end", pairCell)}>
                        {c.tokens > 0 ? (
                          <Tip label={`${formatNumber(c.tokens)} tokens`}>
                            <span>{compactNumber(c.tokens)}</span>
                          </Tip>
                        ) : (
                          "–"
                        )}
                      </td>
                      <td data-label="Spend" className={cn("px-3.5 py-2.5 text-end", pairCell)}>{cost > 0 ? formatUsd(cost) : "–"}</td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </ScrollRegion>
        </div>
      )}
    </Tile>
  )
}

export function MilestonesTile({
  milestones,
  className,
}: {
  milestones: MilestoneStat[]
  className?: string
}) {
  if (milestones.length === 0) return null
  return (
    <Tile
      id="milestones"
      title="Roadmap & sprint milestones"
      info="Progress across planned sprints and roadmap checkpoints for this project."
      className={className}
    >
      <div className="grid gap-3 @2xl/main:grid-cols-2 @4xl/main:grid-cols-3">
        {milestones.map((m) => (
          <Card key={m.name} className="gap-2.5 p-3.5">
            <div className="flex items-center justify-between gap-2">
              <span className="font-medium text-sm">{m.name}</span>
              <Badge variant={m.tasksDone === m.tasksTotal && m.tasksTotal > 0 ? "default" : "secondary"}>
                {formatNumber(m.tasksDone)} / {formatNumber(m.tasksTotal)} done
              </Badge>
            </div>
            <Meter value={m.tasksDone} max={Math.max(1, m.tasksTotal)} tone="bg-success" />
            <p className="text-muted-foreground text-xs tabular-nums">
              {formatNumber(m.tasksActive)} in progress · {formatNumber(m.tasksBlocked)} blocked ·{" "}
              {formatNumber(m.requests.length)} conversation{m.requests.length === 1 ? "" : "s"}
            </p>
          </Card>
        ))}
      </div>
    </Tile>
  )
}
