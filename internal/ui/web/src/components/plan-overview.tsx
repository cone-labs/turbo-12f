import { CheckCircle, Circle, Flag, Lightbulb, ListChecks, Target, User, Warning } from "@phosphor-icons/react"
import type { ReactNode } from "react"

import type { ConversationPlan } from "@/api/types"
import { Badge } from "@/components/cone-labs/badge"
import { EmptyState } from "@/components/empty-state"
import { cn } from "@/lib/utils"

function Section({ icon: Icon, title, children, className }: { icon: typeof Target; title: string; children: ReactNode; className?: string }) {
  return (
    <section className={cn("grid content-start gap-2.5", className)}>
      <h3 className="text-muted-foreground flex items-center gap-1.5 text-xs font-medium">
        <Icon className="size-3.5" aria-hidden /> {title}
      </h3>
      {children}
    </section>
  )
}

export function PlanOverview({ plan }: { plan: ConversationPlan }) {
  const inScope = plan.scope.filter((r) => r.in)
  const outScope = plan.scope.filter((r) => !r.in)
  const choices = plan.choices
  const unweighed = choices.filter((c) => c.basis === "defaulted" && c.product)
  return (
    <div className="@container grid gap-6">
      <section aria-label="Summary" className="grid gap-1.5">
        {plan.title && <p className="text-lg leading-snug font-semibold text-balance">{plan.title}</p>}
        {plan.summary && <p className="text-muted-foreground text-sm leading-6 text-pretty">{plan.summary}</p>}
      </section>

      {unweighed.length > 0 && (
        <section aria-label="Nobody weighed these" className="border-warning/50 bg-warning/5 grid gap-2 rounded-xl border p-3">
          <h3 className="flex items-center gap-1.5 text-sm font-medium">
            <Warning className="text-warning size-4" aria-hidden /> Nobody weighed these
          </h3>
          <p className="text-muted-foreground text-xs text-pretty">These shape the whole product, and they were handed back instead of picked. Change them before you confirm, or confirm knowing they are a first guess.</p>
          <ul className="grid gap-1 text-sm">
            {unweighed.map((c) => (
              <li key={c.key}>
                <span className="font-medium">{c.label}:</span> {c.summary}
              </li>
            ))}
          </ul>
        </section>
      )}

      {choices.length > 0 && (
        <Section icon={Lightbulb} title="How each choice was made">
          <ul className="grid gap-2 text-sm">
            {choices.map((c) => (
              <li key={c.key} className="grid gap-0.5">
                <span className="text-muted-foreground text-xs">{c.label}</span>
                <span className="font-medium text-pretty">{c.summary}</span>
                {c.basis === "chose" && (
                  <span className="text-muted-foreground text-xs text-pretty">
                    Chose: {c.chose}
                    {c.others && c.others.length > 0 && ` (other options: ${c.others.map((o) => (o.tradeoff ? `${o.label} - ${o.tradeoff}` : o.label)).join("; ")})`}
                  </span>
                )}
                {c.basis === "said" && <span className="text-muted-foreground text-xs">Said: in your own words</span>}
                {c.basis === "defaulted" && <span className="text-muted-foreground text-xs">Defaulted: nobody weighed this</span>}
              </li>
            ))}
          </ul>
        </Section>
      )}

      <Section icon={Target} title="Scope">
        <div className="overflow-x-auto rounded-xl border">
          <table className="w-full text-start text-sm">
            <thead className="bg-muted/50 text-muted-foreground text-xs">
              <tr>
                <th scope="col" className="w-24 px-3 py-2 font-medium">
                  Scope
                </th>
                <th scope="col" className="px-3 py-2 font-medium">
                  What
                </th>
                <th scope="col" className="hidden px-3 py-2 font-medium @lg:table-cell">
                  Details
                </th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {inScope.map((r) => (
                <tr key={`in-${r.name}`}>
                  <td className="px-3 py-2 align-top">
                    <Badge variant="secondary" className="gap-1 text-xs">
                      <CheckCircle className="size-3 text-success" weight="fill" aria-hidden /> In
                    </Badge>
                  </td>
                  <th scope="row" className="px-3 py-2 text-start align-top font-medium">
                    {r.name}
                    {r.detail && <span className="text-muted-foreground mt-0.5 block text-xs font-normal @lg:hidden">{r.detail}</span>}
                  </th>
                  <td className="text-muted-foreground hidden px-3 py-2 align-top text-xs @lg:table-cell">{r.detail}</td>
                </tr>
              ))}
              {outScope.map((r) => (
                <tr key={`out-${r.name}`} className="bg-muted/20">
                  <td className="px-3 py-2 align-top">
                    <Badge variant="outline" className="text-muted-foreground gap-1 text-xs">
                      <Circle className="size-3" aria-hidden /> Out
                    </Badge>
                  </td>
                  <th scope="row" className="text-muted-foreground px-3 py-2 text-start align-top font-medium">
                    {r.name}
                  </th>
                  <td className="text-muted-foreground hidden px-3 py-2 align-top text-xs @lg:table-cell">Left out for now.</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Section>

      <Section icon={Flag} title="Steps and who does them">
        <ol className="grid gap-0" aria-label="Timeline">
          {plan.steps.map((s, i) => (
            <li key={`${i}-${s.title}`} className="relative grid grid-cols-[1.75rem_1fr] gap-x-3 pb-4 last:pb-0">
              {i < plan.steps.length - 1 && <span aria-hidden className="bg-border absolute top-7 bottom-0 inset-s-[0.8125rem] w-px" />}
              <span
                aria-hidden
                className={cn(
                  "z-10 grid size-7 place-items-center rounded-full border text-xs font-semibold tabular-nums",
                  s.owner === "You" ? "border-foreground bg-foreground text-background" : "bg-background text-muted-foreground",
                )}
              >
                {s.owner === "You" ? <User className="size-3.5" weight="bold" /> : i + 1}
              </span>
              <div className="grid min-w-0 gap-1 pt-0.5">
                <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                  <p className="text-sm font-medium text-pretty">{s.title}</p>
                  <Badge variant={s.owner === "You" ? "default" : "outline"} className="text-xs">
                    {s.owner}
                  </Badge>
                  <Badge variant="secondary" className="text-xs">
                    {s.role}
                  </Badge>
                </div>
                <p className="text-muted-foreground text-xs text-pretty">{s.detail}</p>
              </div>
            </li>
          ))}
        </ol>
      </Section>

      {(plan.risks.length > 0 || plan.assumptions.length > 0) && (
        <div className="grid gap-6 @2xl:grid-cols-2">
          <Section icon={Warning} title="Risks">
            {plan.risks.length > 0 ? (
              <ul className="grid gap-1.5 text-sm">
                {plan.risks.map((r) => (
                  <li key={r} className="flex gap-2 text-pretty">
                    <Warning className="mt-0.5 size-4 shrink-0 text-warning" aria-hidden /> <span>{r}</span>
                  </li>
                ))}
              </ul>
            ) : (
              <EmptyState variant="inline" icon={CheckCircle} tone="success" title="No special risks found" />
            )}
          </Section>
          <Section icon={Lightbulb} title="Assumptions we made for you">
            {plan.assumptions.length > 0 ? (
              <ul className="grid gap-2 text-sm">
                {plan.assumptions.map((a) => (
                  <li key={a.question} className="grid gap-0.5">
                    <span className="text-muted-foreground text-xs text-pretty">{a.question}</span>
                    <span className="font-medium text-pretty">{a.choice}</span>
                    {a.reason && <span className="text-muted-foreground text-xs text-pretty">{a.reason}</span>}
                  </li>
                ))}
              </ul>
            ) : (
              <p className="text-muted-foreground text-sm">Everything in this plan is something you said or agreed to.</p>
            )}
          </Section>
        </div>
      )}

      {plan.acceptance.length > 0 && (
        <Section icon={ListChecks} title="How we will know it is done">
          <div className="grid gap-4 @2xl:grid-cols-2">
            {plan.acceptance.map((g) => (
              <div key={g.name} className="grid content-start gap-1.5 rounded-xl border p-3">
                <p className="text-sm font-medium">{g.name}</p>
                <ul className="grid gap-1.5">
                  {g.items.map((it) => (
                    <li key={it.id} className="flex gap-2 text-sm">
                      <Circle className="text-muted-foreground mt-0.5 size-4 shrink-0" aria-hidden />
                      <span className="grid min-w-0 gap-0.5">
                        <span className="text-pretty">{it.text}</span>
                        {it.scenarios.length > 0 && <span className="text-muted-foreground text-xs text-pretty">Checked by: {it.scenarios.join("; ")}</span>}
                      </span>
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </Section>
      )}
    </div>
  )
}
