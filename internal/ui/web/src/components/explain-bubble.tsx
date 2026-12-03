import { ChatCircleDots, WarningCircle, X } from "@phosphor-icons/react"
import { useReducedMotion } from "motion/react"
import { useCallback, useEffect, useRef, useState } from "react"
import { createPortal } from "react-dom"
import { useLocation } from "react-router"

import { ExplainChat } from "@/components/conversation/explain-chat"
import { useObserverDock, useObserverDrawerOpen } from "@/components/conversation/observer-slot"
import { Badge } from "@/components/optics/badge"
import { Sheet, SheetDescription, SheetPopup, SheetTitle } from "@/components/optics/sheet"
import { Tip } from "@/components/optics/tooltip"
import { useIsMobile } from "@/hooks/use-mobile"
import { closeExplainDrawer, openExplainDrawer, registerExplainHost, useExplainDrawer } from "@/lib/explain-chat-store"
import { useOverlayDismiss } from "@/lib/overlays"
import { cn } from "@/lib/utils"

function decodeSegment(segment: string): string {
  try {
    return decodeURIComponent(segment)
  } catch {
    return segment
  }
}

const OVERLAY = '[role="dialog"],[role="alertdialog"],[role="menu"],[role="listbox"],[role="combobox"][aria-expanded="true"]'
const SLIDE_MS = 200

function ExplainDrawerHeader({
  title,
  subtitle,
  onClose,
  sheetTitle = false,
}: {
  title: string
  subtitle?: string
  onClose?: () => void
  sheetTitle?: boolean
}) {
  return (
    <div className="flex shrink-0 items-start justify-between gap-2 border-b px-4 py-3">
      <div className="min-w-0 space-y-1">
        <div className="flex flex-wrap items-center gap-2">
          {sheetTitle ? <SheetTitle className="text-base font-semibold">{title}</SheetTitle> : <h2 className="text-base font-semibold">{title}</h2>}
          <Badge variant="secondary" className="font-mono text-[0.6875rem]">
            Sonnet / Luna / Hydrogen
          </Badge>
        </div>
        {subtitle && <p className="text-muted-foreground truncate text-xs">{subtitle}</p>}
      </div>
      {onClose ? (
        <button
          type="button"
          onClick={onClose}
          aria-label="Close Ask why"
          className="text-muted-foreground hover:text-foreground hover:bg-accent focus-visible:ring-ring/50 grid size-7 shrink-0 place-items-center rounded-md outline-none focus-visible:ring-2"
        >
          <X className="size-4" aria-hidden />
        </button>
      ) : (
        <span aria-hidden className="w-7 shrink-0" />
      )}
    </div>
  )
}

function ExplainDrawerBody({
  conversationId,
  project,
  pagePath,
  lane,
  title,
  failed,
  sessionKey,
}: {
  conversationId?: string
  project?: string
  pagePath: string
  lane: string
  title: string
  failed?: string
  sessionKey: number
}) {
  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-hidden">
      {failed && (
        <div className="border-b bg-danger/10 px-4 py-2.5 text-xs">
          <p className="text-foreground flex items-start gap-2">
            <WarningCircle className="text-danger mt-0.5 size-3.5 shrink-0" aria-hidden />
            <span className="line-clamp-3 break-words">{failed}</span>
          </p>
        </div>
      )}
      <ExplainChat
        key={`${sessionKey}:${conversationId ?? ""}:${lane}:${failed ?? ""}`}
        id={conversationId}
        lane={lane}
        laneTitle={title}
        project={project}
        pagePath={pagePath}
        errorSummary={failed}
        variant="drawer"
      />
    </div>
  )
}

function DockedDrawer({
  phase,
  focusOnMount,
  onClose,
  subtitle,
  children,
}: {
  phase: "in" | "idle" | "out"
  focusOnMount: boolean
  onClose: () => void
  subtitle?: string
  children: React.ReactNode
}) {
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (focusOnMount) ref.current?.focus()
  }, [focusOnMount])
  return (
    <div
      ref={ref}
      tabIndex={-1}
      data-slot="explain-drawer"
      data-phase={phase}
      className={cn(
        "bg-card text-foreground flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border outline-none duration-200 ease-out motion-reduce:animate-none",
        phase === "in" && "animate-in fade-in slide-in-from-right-8",
        phase === "out" && "animate-out fade-out slide-out-to-right-8 fill-mode-forwards pointer-events-none",
      )}
    >
      <ExplainDrawerHeader title="Ask why" subtitle={subtitle} onClose={onClose} />
      {children}
    </div>
  )
}

/** Floating and docked Ask why chatbot sitting beside the Observer. Opening it closes Observer and every other open drawer or popover. */
export function ExplainBubble() {
  const isMobile = useIsMobile()
  const { pathname } = useLocation()
  const projectMatch = /^\/p\/([^/]+)/.exec(pathname)
  const convMatch = /^\/(?:c|r)\/([^/]+)/.exec(pathname)
  const routeProject = projectMatch?.[1] ? decodeSegment(projectMatch[1]) : undefined
  const routeConversation = convMatch?.[1] ? decodeSegment(convMatch[1]) : undefined
  const dock = useObserverDock()
  const observerOpen = useObserverDrawerOpen()
  const { open, context, sessionKey } = useExplainDrawer()
  const docked = dock.trigger !== null
  const beside = docked && dock.room && dock.drawer !== null
  const reduceMotion = useReducedMotion() ?? false
  const [entering, setEntering] = useState(false)
  const [leaving, setLeaving] = useState(false)
  const trigger = useRef<HTMLButtonElement>(null)
  const returnFocus = useRef(false)
  const mounted = open || leaving

  useEffect(() => registerExplainHost(), [])

  const closeDocked = useCallback(
    (focusButton: boolean) => {
      returnFocus.current = focusButton
      setEntering(false)
      setLeaving(!reduceMotion)
      closeExplainDrawer()
    },
    [reduceMotion],
  )

  useOverlayDismiss("explain-chat", () => {
    if (!open) return
    returnFocus.current = false
    setEntering(false)
    setLeaving(false)
    closeExplainDrawer()
  })

  useEffect(() => {
    if (!entering) return
    const t = window.setTimeout(() => setEntering(false), SLIDE_MS)
    return () => window.clearTimeout(t)
  }, [entering])

  useEffect(() => {
    if (!leaving) return
    const t = window.setTimeout(() => setLeaving(false), SLIDE_MS)
    return () => window.clearTimeout(t)
  }, [leaving])

  useEffect(() => {
    if (!beside || mounted) return
    if (returnFocus.current) trigger.current?.focus()
    returnFocus.current = false
  }, [beside, mounted])

  useEffect(() => {
    if (!beside || !open) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || e.defaultPrevented || e.isComposing) return
      const target = e.target instanceof Element ? e.target : null
      if (target?.closest(OVERLAY)) return
      closeDocked(Boolean(target?.closest('[data-slot="explain-drawer"]')))
    }
    document.addEventListener("keydown", onKey)
    return () => document.removeEventListener("keydown", onKey)
  }, [beside, open, closeDocked])

  const conversationId = context?.conversationId || routeConversation
  const project = context?.project || routeProject
  const lane = context?.lane ?? ""
  const title = context?.title || (conversationId ? `conversation ${conversationId}` : project ? `project ${project}` : "this workspace")
  const failed = context?.failed
  const subtitle = context?.title
    ? `${context.title}${conversationId ? ` · ${conversationId}` : ""}`
    : conversationId
      ? `Conversation ${conversationId} · uses your AI token`
      : project
        ? `Project ${project} · uses your AI token`
        : "Uses your AI token · read-only"

  const openFromTrigger = () => {
    if (beside) {
      setLeaving(false)
      setEntering(true)
    }
    openExplainDrawer(
      conversationId || project
        ? { conversationId, project, lane: "", title: context?.conversationId === conversationId ? context?.title : undefined, failed: context?.conversationId === conversationId ? context?.failed : undefined }
        : undefined,
    )
  }

  const icon = (
    <span className={cn("relative grid shrink-0 place-items-center rounded-full", docked ? "bg-muted size-9" : "size-full")}>
      <ChatCircleDots className="size-5" weight={open ? "fill" : "regular"} aria-hidden />
    </span>
  )

  const dockedClass =
    "text-muted-foreground hover:text-foreground hover:bg-accent focus-visible:ring-ring/50 flex items-center gap-2.5 rounded-xl border p-1.5 text-left @4xl:pr-3 outline-none transition-colors focus-visible:ring-2 @4xl:w-full"
  const dockedLabel = (
    <span className="hidden min-w-0 leading-tight @4xl:grid">
      <span className="text-foreground text-sm font-medium">Ask why</span>
      <span className="truncate text-xs">Quick assistant</span>
    </span>
  )

  const drawerBody = (
    <ExplainDrawerBody
      conversationId={conversationId}
      project={project}
      pagePath={pathname}
      lane={lane}
      title={title}
      failed={failed}
      sessionKey={sessionKey}
    />
  )

  if (beside) {
    return (
      <>
        {!mounted && !observerOpen && dock.trigger
          ? createPortal(
              <button ref={trigger} type="button" aria-label="Ask why" aria-expanded={false} onClick={openFromTrigger} className={dockedClass}>
                {icon}
                {dockedLabel}
              </button>,
              dock.trigger,
            )
          : null}
        {mounted && dock.drawer
          ? createPortal(
              <DockedDrawer phase={open ? (entering ? "in" : "idle") : "out"} focusOnMount={entering} onClose={() => closeDocked(true)} subtitle={subtitle}>
                {drawerBody}
              </DockedDrawer>,
              dock.drawer,
            )
          : null}
      </>
    )
  }

  const triggerButton = docked ? (
    <button ref={trigger} type="button" aria-label="Ask why" aria-expanded={open} onClick={openFromTrigger} className={dockedClass}>
      {icon}
      {dockedLabel}
    </button>
  ) : (
    <Tip label="Ask why">
      <button
        ref={trigger}
        type="button"
        aria-label="Ask why"
        aria-expanded={open}
        onClick={openFromTrigger}
        className={cn(
          "focus-visible:ring-ring/50 fixed right-[4.25rem] bottom-5 z-40 grid size-11 place-items-center rounded-full border shadow-lg outline-none transition-[transform,background-color] focus-visible:ring-4 active:scale-95 motion-reduce:transition-none",
          open ? "border-primary/50 bg-card text-primary hover:bg-primary/15" : "bg-background/95 text-muted-foreground hover:bg-accent hover:text-foreground backdrop-blur",
        )}
      >
        {icon}
      </button>
    </Tip>
  )

  return (
    <>
      {dock.trigger ? createPortal(triggerButton, dock.trigger) : triggerButton}
      <Sheet
        overlayId="explain-chat"
        open={open}
        onOpenChange={(next) => {
          if (next) openFromTrigger()
          else closeExplainDrawer()
        }}
      >
        <SheetPopup side={isMobile ? "bottom" : "right"} className={isMobile ? "max-h-[85dvh] gap-0 rounded-t-2xl p-0" : "h-dvh w-full gap-0 p-0 sm:max-w-md"}>
          <SheetDescription className="sr-only">Ask why using your own AI token and a cheap model.</SheetDescription>
          <ExplainDrawerHeader title="Ask why" subtitle={subtitle} sheetTitle />
          {drawerBody}
        </SheetPopup>
      </Sheet>
    </>
  )
}
