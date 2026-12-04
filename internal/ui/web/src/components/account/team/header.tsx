import type { TeamPage } from "@/api/types"
import { TeamIcon } from "@/components/avatar"
import { PageHeader } from "@/components/page"

export function TeamHeader({ d }: { d: TeamPage }) {
  return (
    <PageHeader
      title={
        <span className="flex items-center gap-3">
          <TeamIcon icon={d.icon} name={d.name} className="size-9 text-sm" />
          <span className="min-w-0 truncate">{d.name}</span>
        </span>
      }
      description={d.description}
    />
  )
}
