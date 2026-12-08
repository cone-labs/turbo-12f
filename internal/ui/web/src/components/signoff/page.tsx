import { Rocket } from "@phosphor-icons/react"
import { Link } from "react-router"

import type { AcceptancePage, BugbashPage, ReleasePage, ReportPage, SettingsPage } from "@/api/types"
import { BusyBanner, FailedBanner } from "@/components/banners"
import { Button } from "@/components/cone-labs/button"
import { EmptyState } from "@/components/empty-state"
import { DotWord } from "@/components/project/standing"
import { BugbashTile } from "@/pages/bugbash"
import { ChecksSection } from "@/pages/acceptance"
import { QualitySection } from "@/pages/quality"
import { ReportSection } from "@/pages/report"
import { conversationPath } from "@/lib/request-tabs"
import type { RunAction } from "@/lib/use-actions"
import type { Page } from "@/lib/use-page"
import { formatNumber } from "@/lib/format"
import { Checklist } from "./checklist"
import { Fold, useFolds } from "./fold"
import { GateBody } from "./gate-details"
import { Gallery } from "./gallery"
import { NumbersRow, ReviewBody, reviewSummary } from "./review"
import { JumpList, PairRow, scrollToSection, SignoffSection } from "./section"
import { plainReason, verdictOf } from "./verdict"
import { VerdictCard } from "./verdict-card"

export type SignoffPages = {
  bugbash: Page<BugbashPage>
  checks: Page<AcceptancePage>
  report: Page<ReportPage>
  quality: boolean
  settings: SettingsPage | null
}

export function SignoffPage({ d, id, fresh, detailed, pages, pending, run }: { d: ReleasePage; id: string; fresh: boolean; detailed: boolean; pages: SignoffPages; pending: boolean; run: RunAction }) {
  const folds = useFolds(detailed)
  const openReview = () => {
    folds.set("review", true)
    requestAnimationFrame(() => scrollToSection("review"))
  }
  const g = d.gateInfo
  const review = d.review
  const ready = !d.notYet && g !== null
  const checklistShown = ready && !d.delivered

  const jumps = [
    ...(checklistShown ? [{ id: "checklist", label: "Checklist" }] : []),
    { id: "bugbash", label: "Bug bash" },
    { id: "checks", label: "Checks" },
    { id: "report", label: "Report" },
    ...(pages.quality ? [{ id: "quality", label: "Quality" }] : []),
    ...(ready && review ? [{ id: "review", label: "Review" }] : []),
    ...(ready && d.pairs.length > 0 ? [{ id: "screens", label: "Screens" }] : []),
    ...(ready && detailed ? [{ id: "gate", label: "Release gate" }] : []),
    ...(ready && detailed && review ? [{ id: "numbers", label: "Numbers" }] : []),
  ]

  return (
    <div className="space-y-4">
      {d.busy && <BusyBanner>The factory is working on this. This page refreshes by itself.</BusyBanner>}
      <FailedBanner conversationId={id} failed={d.failed} phase="release" details={d.failedLines} />

      {ready ? (
        <VerdictCard verdict={verdictOf(d, g)} d={d} id={id} fresh={fresh} pending={pending} run={run} />
      ) : (
        <EmptyState
          variant="card"
          icon={Rocket}
          title="Nothing to release yet"
          description={plainReason(d.notYet, id)}
          className="bg-card rounded-xl border"
          action={
            <Button variant="outline" render={<Link to={conversationPath(id, "overview", detailed)} />}>
              See progress
            </Button>
          }
        />
      )}

      <JumpList items={jumps} />

      {checklistShown && <Checklist d={d} id={id} detailed={detailed} bugbash={pages.bugbash.data} checks={pages.checks.data} settings={pages.settings} pending={pending} run={run} onOpenReview={openReview} />}

      <PairRow detailed={detailed}>
        <BugbashTile
          id={id}
          detailed={detailed}
          page={pages.bugbash}
          emptyAction={
            <Button variant="outline" render={<Link to={conversationPath(id, "", detailed)} />}>
              Open the conversation
            </Button>
          }
        />
        <ChecksSection id={id} detailed={detailed} page={pages.checks} />
      </PairRow>

      <PairRow detailed={detailed}>
        <ReportSection id={id} detailed={detailed} page={pages.report} qualityShown={pages.quality} />
        {pages.quality && <QualitySection id={id} detailed={detailed} />}
      </PairRow>

      {ready && (
        <div className="space-y-4">
          {review && (
            <Fold id="review" title="Review" summary={reviewSummary(review)} open={folds.isOpen("review")} onOpenChange={(o) => folds.set("review", o)}>
              <ReviewBody review={review} detailed={detailed} />
            </Fold>
          )}
          {d.pairs.length > 0 && (
            <Fold id="screens" title="Screens" summary={`${formatNumber(d.pairs.length)} changed`} open={folds.isOpen("screens")} onOpenChange={(o) => folds.set("screens", o)}>
              <Gallery id={id} project={d.project} pairs={d.pairs} detailed={detailed} />
            </Fold>
          )}
          {detailed && (
            <Fold
              id="gate"
              title="Release gate"
              summary={
                <DotWord tone={g.green ? "success" : "warn"} className="text-xs">
                  {g.green ? "Passing" : "Not passing"}
                </DotWord>
              }
              open={folds.isOpen("gate")}
              onOpenChange={(o) => folds.set("gate", o)}
            >
              <GateBody g={g} />
            </Fold>
          )}
          {detailed && review && (
            <SignoffSection anchor="numbers" title="Numbers">
              <NumbersRow review={review} />
            </SignoffSection>
          )}
        </div>
      )}

      {review?.authorship && <p className="text-muted-foreground px-1 text-xs text-pretty">{review.authorship}</p>}
    </div>
  )
}
