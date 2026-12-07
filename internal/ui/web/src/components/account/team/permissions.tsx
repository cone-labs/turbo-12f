import { Check, LockSimple } from "@phosphor-icons/react"
import { Link } from "react-router"

import type { TeamPage, TeamRole } from "@/api/types"
import { Alert, AlertDescription } from "@/components/cone-labs/alert"
import { buttonVariants } from "@/components/cone-labs/button"
import { ScrollRegion } from "@/components/scroll-region"
import { Tile } from "@/components/ui-kit"
import { roleLabel, teamRoleOptions } from "@/lib/roles"

type Capability = { key: string; label: string; roles: TeamRole[] }

const capabilities: Capability[] = [
  { key: "view", label: "View projects & test sites", roles: ["admin", "pm", "ba", "developer", "client"] },
  { key: "run", label: "Run the factory", roles: ["admin", "developer"] },
  { key: "answer", label: "Answer & confirm plans", roles: ["admin", "pm", "ba", "developer"] },
  { key: "notes", label: "Add notes & comments", roles: ["admin", "pm", "ba", "developer"] },
  { key: "signOff", label: "Sign off & release", roles: ["admin", "pm", "ba"] },
  { key: "manage", label: "Manage people, roles & settings", roles: ["admin"] },
]

export function TeamPermissions({ d }: { d: TeamPage }) {
  const counts = new Map<string, number>()
  for (const m of d.members) counts.set(m.role, (counts.get(m.role) ?? 0) + 1)

  return (
    <div className="grid min-w-0 gap-6">
      {!d.canManage && (
        <Alert>
          <LockSimple aria-hidden />
          <AlertDescription>
            Your role is <span className="font-medium">{roleLabel(d.role)}</span>. Only team admins can change member roles or manage team settings.
          </AlertDescription>
        </Alert>
      )}

      <Tile
        id="team-roles"
        title="Roles"
        meta={teamRoleOptions.length}
        action={
          d.canManage ? (
            <Link to={`/t/${encodeURIComponent(d.slug)}/people`} className={buttonVariants({ size: "sm", variant: "outline" })}>
              Manage people
            </Link>
          ) : undefined
        }
      >
        <dl aria-label="What each role can do" className="-mx-4 -mb-4 divide-y border-t">
          {teamRoleOptions.map((r) => {
            const count = counts.get(r.value) ?? 0
            return (
              <div key={r.value} className="flex items-start justify-between gap-4 px-4 py-3">
                <div className="grid min-w-0 gap-0.5">
                  <dt className="text-sm font-medium">{r.label}</dt>
                  <dd className="text-muted-foreground text-xs text-pretty">{r.hint}</dd>
                </div>
                <span className="text-muted-foreground shrink-0 pt-0.5 text-xs tabular-nums">
                  {count === 0 ? "–" : `${count} ${count === 1 ? "member" : "members"}`}
                </span>
              </div>
            )
          })}
        </dl>
      </Tile>

      <Tile id="team-capabilities" title="Permissions">
        <ScrollRegion label="Role permissions" className="-mx-4 -mb-4 border-t">
          <table className="w-full text-sm">
            <thead>
              <tr className="bg-muted/50 text-muted-foreground text-start text-xs">
                <th scope="col" className="px-3.5 py-2 font-medium">Capability</th>
                {teamRoleOptions.map((r) => (
                  <th key={r.value} scope="col" className="px-3 py-2 text-center font-medium">
                    {r.label}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y">
              {capabilities.map((cap) => (
                <tr key={cap.key} className="hover:bg-muted/40 transition-colors">
                  <th scope="row" className="px-3.5 py-2.5 text-start font-normal">
                    {cap.label}
                  </th>
                  {teamRoleOptions.map((r) => {
                    const allowed = cap.roles.includes(r.value)
                    return (
                      <td key={r.value} className="px-3 py-2.5 text-center">
                        {allowed ? (
                          <span className="text-success inline-flex items-center justify-center">
                            <Check className="size-4" weight="bold" aria-hidden />
                            <span className="sr-only">Allowed</span>
                          </span>
                        ) : (
                          <span className="text-muted-foreground">
                            <span aria-hidden="true">–</span>
                            <span className="sr-only">Not allowed</span>
                          </span>
                        )}
                      </td>
                    )
                  })}
                </tr>
              ))}
            </tbody>
          </table>
        </ScrollRegion>
      </Tile>
    </div>
  )
}
