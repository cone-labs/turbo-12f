import { ArrowsOut, CheckCircle, ChatCircleDots, Sparkle } from "@phosphor-icons/react"
import { useState } from "react"

import type { Form } from "@/api/client"
import type { MockUI } from "@/api/types"
import { Badge } from "@/components/cone-labs/badge"
import { Button } from "@/components/cone-labs/button"
import { Card } from "@/components/cone-labs/card"
import { WIREFRAME_IMAGE_NOTE } from "@/components/mock/comments-panel"
import { readMockDesign } from "@/components/mock/designs"
import { cn } from "@/lib/utils"
import { MockUIViewer, approvalTokens, approvedNotice, mockFrameUrl, mockTemplateLabels } from "@/components/mock-ui-viewer"

const THUMB_W = 1280
const THUMB_SCALE = 0.15
const THUMB_H = Math.round(112 / THUMB_SCALE)

export function MockUIStudio({
  id,
  mockUI,
  canApprove,
  earlyPreview = false,
  framed = true,
  disabled,
  run,
  onSendFeedback,
  onSkipToPlan,
}: {
  id: string
  mockUI: MockUI
  repoSlug?: string
  canApprove: boolean
  earlyPreview?: boolean
  /** `false` drops the card chrome and stacks the preview above the text, for the side panel that already frames it. */
  framed?: boolean
  disabled: boolean
  run: (path: string, form?: Form, notice?: string) => Promise<boolean>
  onSendFeedback: (text: string) => void
  onSkipToPlan: () => void
}) {
  const [open, setOpen] = useState(false)
  const first = mockUI.screens[0]?.id ?? "home"
  // design-check: allow fallback palette of the user's mock design (content, not chrome)
  const [bg = "#e2e8f0", primary = "#6366f1", secondary = "#ec4899"] = mockUI.palette ?? []
  const waiting = mockUI.comments.filter((c) => !c.resolved && !c.submitted).length
  const title = mockUI.brand || mockUI.title

  return (
    <>
      <Card className={cn(framed ? "flex-row items-stretch gap-4 p-3 sm:p-4" : "gap-3 rounded-none border-0 bg-transparent p-0 shadow-none ring-0")} aria-label="Mock UI">
        <div
          aria-hidden
          className={cn("relative h-28 w-48 shrink-0 overflow-hidden rounded-lg border shadow-sm", framed && "hidden sm:block")}
          style={{ background: `linear-gradient(135deg, ${primary}, ${secondary})`, borderColor: bg }}
        >
          <iframe
            title={`${title} preview`}
            src={mockFrameUrl(id, first, "desktop", mockUI.rev, readMockDesign(id))}
            sandbox="allow-scripts"
            tabIndex={-1}
            // design-check: allow scaled from its top-left origin; the white is the mock page's own canvas
            className="pointer-events-none absolute top-0 left-0 origin-top-left border-0 bg-white"
            style={{ width: THUMB_W, height: THUMB_H, transform: `scale(${THUMB_SCALE})` }}
          />
        </div>

        <div className="flex min-w-0 flex-1 flex-col justify-between gap-3">
          <div className="min-w-0 space-y-1.5">
            <div className="flex min-w-0 items-center gap-2">
              <Sparkle className="size-4 shrink-0" aria-hidden />
              <h2 className="truncate text-sm font-semibold">
                {earlyPreview ? "Early mock" : "Mock UI"}: {title}
              </h2>
              {mockUI.approved && (
                <Badge className="gap-1">
                  <CheckCircle className="size-3" weight="fill" aria-hidden /> Approved
                </Badge>
              )}
            </div>
            <div className="flex flex-wrap items-center gap-1.5">
              <Badge variant="secondary">{mockTemplateLabels[mockUI.template] ?? "Mock UI"}</Badge>
              {mockUI.styleLabel && <Badge variant="outline">{mockUI.styleLabel}</Badge>}
              <Badge variant="outline">
                {mockUI.screens.length} {mockUI.screens.length === 1 ? "screen" : "screens"}
              </Badge>
              {mockUI.comments.length > 0 && (
                <Badge variant="outline" className="gap-1">
                  <ChatCircleDots aria-hidden /> {mockUI.comments.length} {mockUI.comments.length === 1 ? "comment" : "comments"}
                  {waiting > 0 && ` · ${waiting} to send`}
                </Badge>
              )}
            </div>
            {!mockUI.approved && <p className="text-muted-foreground text-xs text-pretty">{WIREFRAME_IMAGE_NOTE}</p>}
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <Button type="button" size="sm" onClick={() => setOpen(true)}>
              <ArrowsOut aria-hidden /> Open mock viewer
            </Button>
            {canApprove && !mockUI.approved && !earlyPreview && (
              <Button
                type="button"
                size="sm"
                variant="outline"
                disabled={disabled}
                onClick={() => void run(`/api/c/${id}/mock-ui/approve`, { tokens: approvalTokens(mockUI) }, approvedNotice)}
              >
                <CheckCircle aria-hidden /> Approve
              </Button>
            )}
            {!mockUI.approved && !earlyPreview && (
              <Button type="button" size="sm" variant="ghost" disabled={disabled} onClick={onSkipToPlan}>
                Skip to plan &amp; confirm
              </Button>
            )}
          </div>
        </div>
      </Card>

      {open && (
        <MockUIViewer
          id={id}
          mockUI={mockUI}
          disabled={disabled}
          canApprove={canApprove && !earlyPreview}
          run={run}
          onSendFeedback={onSendFeedback}
          onClose={() => setOpen(false)}
        />
      )}
    </>
  )
}
