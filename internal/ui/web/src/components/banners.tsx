import { ArrowClockwise, ChatCircleDots } from "@phosphor-icons/react"
import { useId, useState, type ReactNode } from "react"
import { Link } from "react-router"

import { ExplainChat } from "@/components/conversation/explain-chat"
import { ProblemSummaryList, TechnicalDetails } from "@/components/conversation/technical-details"
import { ReportProblemLink } from "@/components/feedback/feedback-dialog"
import { Alert, AlertDescription } from "@/components/optics/alert"
import { Button } from "@/components/optics/button"
import { Spinner } from "@/components/optics/spinner"
import { classifyError, type ErrorPhase } from "@/lib/error-guidance"
import { closeExplainDrawer, hasExplainHost, openExplainDrawer, useExplainDrawer } from "@/lib/explain-chat-store"
import { useApp } from "@/lib/store"

export function BusyBanner({ children }: { children: ReactNode }) {
  return (
    <div role="status" className="bg-card text-card-foreground mb-4 flex items-center gap-3 rounded-lg border border-dashed px-3.5 py-3 text-sm">
      <Spinner size="size-4" className="shrink-0" aria-hidden />
      <span className="text-pretty">{children}</span>
    </div>
  )
}

const BARE_EXIT = /^exit status \d+$/i
const MAX_DETAIL_LINES = 40

export function FailedBanner({
  failed,
  lead,
  phase,
  conversationId,
  onRetry,
  retryLabel = "Try again",
  retryDisabled = false,
  details,
}: {
  failed: string
  lead?: string
  phase?: ErrorPhase
  conversationId?: string
  onRetry?: () => void
  retryLabel?: string
  retryDisabled?: boolean
  details?: string[]
}) {
  const operator = useApp((s) => s.session?.signedIn === true && s.session.operator)
  const explainDrawer = useExplainDrawer()
  const [openKey, setOpenKey] = useState<string | null>(null)
  const explainPanelId = useId()
  if (!failed) return null
  const cleanDetails = (details ?? []).filter((line) => line.trim() !== "").slice(-MAX_DETAIL_LINES)
  const hasDetails = cleanDetails.length > 0
  const guidance = classifyError(failed, { phase, isOperator: operator, hasDetails })
  const what = lead ?? guidance.what
  const currentKey = conversationId ? `${conversationId}:${failed}` : null
  const canAskWhy = currentKey !== null
  const escalatedOpen =
    canAskWhy &&
    explainDrawer.open &&
    explainDrawer.context?.conversationId === conversationId &&
    explainDrawer.context?.failed === failed
  const inlineAsking = canAskWhy && openKey === currentKey
  const asking = escalatedOpen || inlineAsking
  const toggleAskWhy = () => {
    if (!conversationId || !currentKey) return
    if (hasExplainHost()) {
      if (escalatedOpen) closeExplainDrawer()
      else openExplainDrawer({ conversationId, lane: "", title: what, failed })
      return
    }
    setOpenKey(inlineAsking ? null : currentKey)
  }
  const regionLabel = lead ? `${lead} — technical error details` : "Technical error details"
  const rawBlock = hasDetails
    ? `${failed}\n\nRecent output:\n${cleanDetails.join("\n")}`
    : BARE_EXIT.test(failed.trim())
      ? `${failed}\n\nNo command output was captured before the process exited.`
      : failed

  return (
    <div role="alert" className="bg-card relative mb-4 overflow-hidden rounded-xl border shadow-xs">
      <span aria-hidden className="kerb-danger absolute inset-y-0 left-0 w-1" />
      <div className="grid gap-3.5 py-4 pr-5 pl-6">
        <ProblemSummaryList what={what} why={guidance.why} nextAction={guidance.nextAction} />
        {(onRetry || canAskWhy || guidance.suggestedLink || guidance.canReload) && (
          <div className="flex flex-wrap items-center gap-2 pt-0.5">
            {onRetry && (
              <Button type="button" size="sm" variant="outline" disabled={retryDisabled} onClick={onRetry}>
                <ArrowClockwise aria-hidden /> {retryLabel}
              </Button>
            )}
            {canAskWhy && (
              <Button type="button" size="sm" variant="outline" aria-expanded={asking} aria-controls={inlineAsking ? explainPanelId : undefined} onClick={toggleAskWhy}>
                <ChatCircleDots aria-hidden /> Ask why
              </Button>
            )}
            {guidance.suggestedLink && (
              <Button render={<Link to={guidance.suggestedLink.to} />} size="sm" variant="outline">
                {guidance.suggestedLink.label}
              </Button>
            )}
            {guidance.canReload && (
              <Button type="button" size="sm" variant="ghost" onClick={() => location.reload()}>
                Reload page
              </Button>
            )}
          </div>
        )}
        {inlineAsking && conversationId && currentKey && (
          <div id={explainPanelId} className="text-foreground">
            <ExplainChat key={currentKey} id={conversationId} lane="" laneTitle={what} />
          </div>
        )}
        <TechnicalDetails
          rawText={rawBlock}
          regionLabel={regionLabel}
          aside={
            <ReportProblemLink
              detail={`${what}: ${rawBlock}`}
              className="text-muted-foreground hover:text-foreground h-auto px-1.5 py-0.5 text-xs"
            />
          }
        />
      </div>
    </div>
  )
}

export function Notice({ children, tone = "default" }: { children: ReactNode; tone?: "default" | "success" }) {
  return (
    <Alert role="status" className={tone === "success" ? "mb-4 border-success/30 bg-success/5" : "mb-4"}>
      <AlertDescription className="text-foreground">{children}</AlertDescription>
    </Alert>
  )
}
