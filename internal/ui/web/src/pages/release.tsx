import type { AcceptancePage, BugbashPage, ReleasePage, ReportPage, SettingsPage } from "@/api/types"
import { Loaded, PageSkeleton } from "@/components/page"
import { RequestFrame } from "@/components/request-frame"
import { SignoffPage } from "@/components/signoff/page"
import { useScrollToSection } from "@/components/signoff/section"
import { apiPath } from "@/lib/request-tabs"
import { useActions } from "@/lib/use-actions"
import { usePage, type Page } from "@/lib/use-page"
import { useRequestPage } from "@/lib/use-request"

const settled = (p: Page<object>) => p.data !== null || p.error !== null

export function SignoffTab() {
  const { id, detailed, page } = useRequestPage<ReleasePage>("release")
  const bugbash = usePage<BugbashPage>(apiPath(id, "bugbash", detailed), 5000)
  const checks = usePage<AcceptancePage>(apiPath(id, "acceptance", detailed), 10000)
  const report = usePage<ReportPage>(apiPath(id, "report", detailed), 5000)
  const settings = usePage<SettingsPage>(apiPath(id, "settings", detailed), 10000)
  const { pending, run } = useActions(() => {
    page.refetch()
    settings.refetch()
  })
  const canSeeQuality = Boolean(page.data && page.data.access.role !== "client")
  useScrollToSection(page.data !== null && [bugbash, checks, report].every(settled))

  return (
    <RequestFrame id={id} page={page}>
      <Loaded page={page} skeleton={<PageSkeleton rows={3} />}>
        {(d) => (
          <SignoffPage
            key={detailed ? "detailed" : "simple"}
            d={d}
            id={id}
            fresh={page.fresh}
            detailed={detailed}
            pages={{ bugbash, checks, report, quality: canSeeQuality, settings: settings.data }}
            pending={pending}
            run={run}
          />
        )}
      </Loaded>
    </RequestFrame>
  )
}
