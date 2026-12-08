import { ChatCircleDots, Info, X } from "@phosphor-icons/react"
import { useReducedMotion } from "motion/react"
import { useCallback, useEffect, useRef, useState } from "react"
import { createPortal } from "react-dom"
import { useLocation } from "react-router"

import { ExplainChat } from "@/components/conversation/explain-chat"
import { setDrawerLeaving, useAnyDrawerLeaving, useChoicesDrawerOpen, useObserverDock, useObserverDrawerOpen } from "@/components/conversation/observer-slot"
import { Sheet, SheetDescription, SheetPopup, SheetTitle } from "@/components/cone-labs/sheet"
import { Tip } from "@/components/cone-labs/tooltip"
import { TitleTip } from "@/components/title-tip"
import { useIsMobile } from "@/hooks/use-mobile"
import { closeExplainDrawer, openExplainDrawer, registerExplainHost, useExplainDrawer } from "@/lib/explain-chat-store"
import { springCss } from "@/lib/motion"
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
// Timers wait out the drawer's CSS springs: spatial-default in, spatial-fast out.
const ENTER_MS = springCss("spatial-default").duration
const EXIT_MS = springCss("spatial-fast").duration
const MODEL_POLICY_TIP = "Uses your own AI token on a cheap model (Sonnet, Luna, or Gemini 4 Hydrogen). Read-only."

function ExplainDrawerHeader({
  scope,
  onClose,
  sheetTitle = false,
  docked = false,
}: {
  scope?: string
  onClose?: () => void
  sheetTitle?: boolean
  docked?: boolean
}) {
  return (
    <div className={cn("flex shrink-0 items-center justify-between gap-2 border-b py-3", docked ? "pe-0 ps-4" : "px-4")}>
      <div className="flex min-w-0 items-baseline gap-2">
        {sheetTitle ? (
          <SheetTitle className="text-base font-semibold text-balance">Ask why</SheetTitle>
        ) : (
          <h2 className="text-base font-semibold text-balance">Ask why</h2>
        )}
        {scope && <span className="text-muted-foreground truncate font-mono text-xs">{scope}</span>}
      </div>
      <div className="flex shrink-0 items-center gap-1">
        <Tip label={MODEL_POLICY_TIP}>
          <span
            tabIndex={0}
            aria-label="Model and token policy"
            className="text-muted-foreground hover:text-foreground focus-visible:outline-ring grid size-7 place-items-center rounded-md outline-none focus-visible:outline-2 focus-visible:outline-offset-2"
          >
            <Info className="size-4" aria-hidden />
          </span>
        </Tip>
        {onClose ? (
          <button
            type="button"
            onClick={onClose}
            aria-label="Close Ask why"
            className="text-muted-foreground hover:text-foreground hover:bg-accent focus-visible:outline-ring grid size-7 place-items-center rounded-md outline-none focus-visible:outline-2 focus-visible:outline-offset-2"
          >
            <X className="size-4" aria-hidden />
          </button>
        ) : (
          <span aria-hidden className="w-7" />
        )}
      </div>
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
  surface,
  docked = false,
}: {
  conversationId?: string
  project?: string
  pagePath: string
  lane: string
  title: string
  failed?: string
  sessionKey: number
  surface: "card" | "background"
  docked?: boolean
}) {
  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-hidden">
      {failed && (
        <div className={cn("bg-muted/40 relative flex shrink-0 items-center gap-2 border-b py-2 ps-4 text-xs", docked ? "pe-1" : "pe-4")}>
          <span aria-hidden className="kerb-danger border-danger/60 absolute inset-y-0 inset-s-0 w-1 border-e" />
          <span aria-hidden className="bg-danger size-1.5 shrink-0 rounded-full" />
          <TitleTip shown={failed} className="text-muted-foreground min-w-0 flex-1 truncate">
            {failed}
          </TitleTip>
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
        surface={surface}
        docked={docked}
      />
    </div>
  )
}

function DockedDrawer({
  phase,
  focusOnMount,
  onClose,
  scope,
  children,
}: {
  phase: "in" | "idle" | "out"
  focusOnMount: boolean
  onClose: () => void
  scope?: string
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
        // design-check: allow the spring is chosen by phase on the next line
        "bg-background text-foreground flex min-h-0 flex-1 flex-col overflow-hidden border-s outline-none transition-[opacity,translate] starting:opacity-0 motion-safe:starting:[translate:2rem_0]",
        phase === "out" ? "spring-spatial-fast opacity-0 motion-safe:translate-x-8 pointer-events-none" : "spring-spatial-default",
      )}
    >
      <ExplainDrawerHeader scope={scope} onClose={onClose} docked />
      {children}
    </div>
  )
}

export function ExplainBubble() {
  const isMobile = useIsMobile()
  const { pathname } = useLocation()
  const projectMatch = /^\/p\/([^/]+)/.exec(pathname)
  const convMatch = /^\/(?:c|r)\/([^/]+)/.exec(pathname)
  const routeProject = projectMatch?.[1] ? decodeSegment(projectMatch[1]) : undefined
  const routeConversation = convMatch?.[1] ? decodeSegment(convMatch[1]) : undefined
  const dock = useObserverDock()
  const observerOpen = useObserverDrawerOpen()
  const choicesOpen = useChoicesDrawerOpen()
  const { open, context, sessionKey } = useExplainDrawer()
  const anyLeaving = useAnyDrawerLeaving()
  const triggerSlot = dock.explainTrigger ?? dock.trigger
  const docked = triggerSlot !== null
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
      setDrawerLeaving("explain", !reduceMotion)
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
    const t = window.setTimeout(() => setEntering(false), ENTER_MS)
    return () => window.clearTimeout(t)
  }, [entering])

  useEffect(() => {
    if (!leaving) return
    const t = window.setTimeout(() => {
      setLeaving(false)
      setDrawerLeaving("explain", false)
    }, EXIT_MS)
    return () => window.clearTimeout(t)
  }, [leaving])

  useEffect(() => () => setDrawerLeaving("explain", false), [])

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
  const scope = conversationId || project

  const openFromTrigger = () => {
    if (beside) {
      setLeaving(false)
      setDrawerLeaving("explain", false)
      setEntering(true)
    }
    openExplainDrawer(
      conversationId || project
        ? {
            conversationId,
            project,
            lane: "",
            title: context?.conversationId === conversationId ? context?.title : undefined,
            failed: context?.conversationId === conversationId ? context?.failed : undefined,
          }
        : undefined,
    )
  }

  const icon = (
    <span className={cn("relative grid shrink-0 place-items-center rounded-full", docked ? "bg-muted size-9" : "size-full")}>
      <ChatCircleDots className="size-5" weight={open ? "fill" : "regular"} aria-hidden />
    </span>
  )

  const dockedClass =
    "text-muted-foreground hover:text-foreground hover:bg-accent focus-visible:outline-ring flex items-center gap-3 rounded-xl border p-2 text-start @4xl:pe-3 outline-none transition-[color,background-color,opacity] spring-effects-default starting:opacity-0 focus-visible:outline-2 focus-visible:outline-offset-2 @4xl:w-full"
  const dockedLabel = (
    <span className="hidden min-w-0 leading-tight @4xl:grid">
      <span className="text-foreground text-sm font-medium">Ask why</span>
      <span className="truncate text-xs">Read-only</span>
    </span>
  )

  if (beside) {
    return (
      <>
        {!mounted && !observerOpen && !choicesOpen && !anyLeaving && triggerSlot
          ? createPortal(
              <button ref={trigger} type="button" aria-label="Ask why" aria-expanded={false} onClick={openFromTrigger} className={dockedClass}>
                {icon}
                {dockedLabel}
              </button>,
              triggerSlot,
            )
          : null}
        {mounted && dock.drawer
          ? createPortal(
              <DockedDrawer phase={open ? (entering ? "in" : "idle") : "out"} focusOnMount={entering} onClose={() => closeDocked(true)} scope={scope}>
                <ExplainDrawerBody
                  conversationId={conversationId}
                  project={project}
                  pagePath={pathname}
                  lane={lane}
                  title={title}
                  failed={failed}
                  sessionKey={sessionKey}
                  surface="background"
                  docked
                />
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
          "focus-visible:outline-ring fixed inset-e-[4.25rem] bottom-5 z-40 grid size-11 place-items-center rounded-full border shadow-lg outline-none transition-[scale,background-color] spring-spatial-fast focus-visible:outline-2 focus-visible:outline-offset-2 active:scale-95 motion-reduce:transition-none",
          open ? "border-primary/50 bg-card text-primary hover:bg-primary/15" : "bg-background/95 text-muted-foreground hover:bg-accent hover:text-foreground backdrop-blur",
        )}
      >
        {icon}
      </button>
    </Tip>
  )

  return (
    <>
      {triggerSlot ? createPortal(triggerButton, triggerSlot) : triggerButton}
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
          <ExplainDrawerHeader scope={scope} sheetTitle />
          <ExplainDrawerBody
            conversationId={conversationId}
            project={project}
            pagePath={pathname}
            lane={lane}
            title={title}
            failed={failed}
            sessionKey={sessionKey}
            surface="background"
          />
        </SheetPopup>
      </Sheet>
    </>
  )
}
