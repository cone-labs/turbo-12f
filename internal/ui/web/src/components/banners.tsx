import { ArrowClockwise, CaretRight, ChatCircleDots, Check, Copy } from "@phosphor-icons/react"
import { useId, useState, type ReactNode } from "react"
import { Link } from "react-router"

import { ExplainChat } from "@/components/conversation/explain-chat"
import { ReportProblemLink } from "@/components/feedback/feedback-dialog"
import { Alert, AlertDescription } from "@/components/optics/alert"
import { Button } from "@/components/optics/button"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/optics/collapsible"
import { Spinner } from "@/components/optics/spinner"
import { classifyError, type ErrorPhase } from "@/lib/error-guidance"
import { closeExplainDrawer, hasExplainHost, openExplainDrawer, useExplainDrawer } from "@/lib/explain-chat-store"
import { useApp } from "@/lib/store"
import { cn } from "@/lib/utils"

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
  const [detailsOpen, setDetailsOpen] = useState(false)
  const [copied, setCopied] = useState(false)
  const [openKey, setOpenKey] = useState<string | null>(null)
  const explainPanelId = useId()
  if (!failed) return null
  const cleanDetails = (details ?? []).filter((line) => line.trim() !== "").slice(-MAX_DETAIL_LINES)
  const hasDetails = cleanDetails.length > 0
  const guidance = classifyError(failed, { phase, isOperator: operator, hasDetails })
  const title = lead ?? guidance.title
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
      else openExplainDrawer({ conversationId, lane: "", title, failed })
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

  const copyDetails = () => {
    void navigator.clipboard?.writeText(rawBlock).then(
      () => {
        setCopied(true)
        setTimeout(() => setCopied(false), 1800)
      },
      () => undefined,
    )
  }

  return (
    <div role="alert" className="bg-card relative mb-4 overflow-hidden rounded-xl border shadow-xs">
      <span aria-hidden className="kerb-danger absolute inset-y-0 left-0 w-1" />
      <div className="grid gap-3.5 py-4 pr-5 pl-6">
        <div className="space-y-1">
          <p className="text-foreground text-base leading-snug font-medium text-pretty">{title}</p>
          <p className="text-muted-foreground text-sm leading-relaxed text-pretty">{guidance.summary}</p>
        </div>
        {guidance.steps.length > 0 && (
          <div className="bg-background/80 rounded-md border px-3 py-2 text-xs">
            <p className="text-foreground font-medium">What to do next</p>
            <ol className="text-muted-foreground mt-1 list-decimal space-y-1 pl-4">
              {guidance.steps.map((step, idx) => (
                <li key={idx} className="text-pretty">
                  {step}
                </li>
              ))}
            </ol>
          </div>
        )}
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
            <ExplainChat key={currentKey} id={conversationId} lane="" laneTitle={title} />
          </div>
        )}
        <Collapsible open={detailsOpen} onOpenChange={setDetailsOpen}>
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 border-t pt-3">
            <CollapsibleTrigger className="text-muted-foreground hover:text-foreground focus-visible:ring-ring/50 -ml-1 inline-flex items-center gap-1 rounded-md px-1 py-0.5 text-xs font-medium outline-none focus-visible:ring-2">
              <CaretRight className={cn("size-3.5 transition-transform", detailsOpen && "rotate-90")} aria-hidden />
              Technical details
            </CollapsibleTrigger>
            <ReportProblemLink
              detail={`${title}: ${rawBlock}`}
              className="text-muted-foreground hover:text-foreground h-auto px-1.5 py-0.5 text-xs"
            />
          </div>
          <CollapsibleContent>
            <div className="mt-2.5 space-y-1.5">
              <pre
                role="region"
                aria-label={regionLabel}
                tabIndex={0}
                className="bg-muted/40 text-foreground max-h-48 overflow-auto rounded-lg border p-2.5 font-mono text-xs whitespace-pre-wrap break-words"
              >
                <code>{rawBlock}</code>
              </pre>
              <Button type="button" size="xs" variant="ghost" onClick={copyDetails}>
                {copied ? <Check aria-hidden /> : <Copy aria-hidden />}
                {copied ? "Copied" : "Copy error details"}
              </Button>
            </div>
          </CollapsibleContent>
        </Collapsible>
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
