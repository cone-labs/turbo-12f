import { X, type Icon } from "@phosphor-icons/react"
import { useReducedMotion } from "motion/react"
import { useCallback, useEffect, useRef, useState, type ReactNode } from "react"
import { createPortal } from "react-dom"

import { BubbleDrawer } from "@/components/conversation/bubble-drawer"
import {
  setDrawerLeaving,
  setRailDrawerOpen,
  useAnyDrawerLeaving,
  useChoicesDrawerOpen,
  useObserverDock,
  useObserverDrawerOpen,
  useRailDrawer,
  type RailId,
} from "@/components/conversation/observer-slot"
import { newContent, readSeen, writeSeen, type Baseline, type Seen } from "@/components/conversation/rail-seen"
import { Sheet, SheetDescription, SheetPopup, SheetTitle } from "@/components/cone-labs/sheet"
import { useIsMobile } from "@/hooks/use-mobile"
import { useExplainDrawer } from "@/lib/explain-chat-store"
import { springCss } from "@/lib/motion"
import { dismissOverlays, useOverlayDismiss } from "@/lib/overlays"

const OVERLAY = '[role="dialog"],[role="alertdialog"],[role="menu"],[role="listbox"],[role="combobox"][aria-expanded="true"]'
const ENTER_MS = springCss("spatial-default").duration
const EXIT_MS = springCss("spatial-fast").duration

export type RailPanel = {
  id: RailId
  title: string
  /** One short status word or count under the title on the dock button. */
  sub: string
  icon: Icon
  /** What the sheet says to a screen reader about this panel. */
  description: string
  /** Names the newest content worth announcing, or `null` when nothing is waiting. A new name opens the panel once. */
  fresh: string | null
  /** `false` while the panel's data is still the saved copy from the last visit, so the update is not mistaken for something new. */
  ready?: boolean
  /** `false` keeps the panel's content in the baseline without offering a button, e.g. while it has nothing to show. */
  show?: boolean
  children: ReactNode
}

function Header({ title, onClose, sheetTitle = false }: { title: string; onClose?: () => void; sheetTitle?: boolean }) {
  return (
    <div className="flex shrink-0 items-center justify-between gap-2 border-b px-4 py-3">
      {sheetTitle ? <SheetTitle className="text-base font-semibold">{title}</SheetTitle> : <h2 className="text-base font-semibold">{title}</h2>}
      {onClose ? (
        <button
          type="button"
          onClick={onClose}
          aria-label={`Close ${title}`}
          className="text-muted-foreground hover:text-foreground hover:bg-accent focus-visible:outline-ring grid size-7 place-items-center rounded-md outline-none focus-visible:outline-2 focus-visible:outline-offset-2"
        >
          <X className="size-4" aria-hidden />
        </button>
      ) : (
        <span aria-hidden className="w-7" />
      )}
    </div>
  )
}

function Body({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div role="region" aria-label={title} tabIndex={0} className="min-h-0 flex-1 overflow-auto px-4 py-3">
      {children}
    </div>
  )
}

const buttonClass =
  "text-muted-foreground hover:text-foreground hover:bg-accent focus-visible:outline-ring flex items-center gap-3 rounded-xl border p-2 text-start @4xl:pe-3 outline-none transition-[color,background-color,opacity] spring-effects-default starting:opacity-0 focus-visible:outline-2 focus-visible:outline-offset-2 @4xl:w-full"

/**
 * The conversation's own side panels (Project, Mock UI, Plan, Decisions) in the dock beside the transcript, next to
 * Observer, Ask why and Choices. One drawer is open at a time. A panel opens by itself, once, when new content for it
 * arrives while the page is open and nothing else is in the way; otherwise its button carries a dot until it is opened.
 */
export function ConversationRail({ conversation, live, panels: offered }: { conversation: string; live: boolean; panels: RailPanel[] }) {
  const panels = offered.filter((p) => p.show !== false)
  const dock = useObserverDock()
  const open = useRailDrawer()
  const observerOpen = useObserverDrawerOpen()
  const { open: explainOpen } = useExplainDrawer()
  const choicesOpen = useChoicesDrawerOpen()
  const anyLeaving = useAnyDrawerLeaving()
  const isMobile = useIsMobile()
  const reduceMotion = useReducedMotion() ?? false
  const slot = dock.railTrigger
  const beside = slot !== null && dock.room && dock.drawer !== null
  const [entering, setEntering] = useState(false)
  const [leaving, setLeaving] = useState<RailId | null>(null)
  const [seen, setSeen] = useState<Seen>(() => readSeen(conversation))
  const seenRef = useRef(seen)
  const panelsRef = useRef(panels)
  panelsRef.current = panels
  const baseline = useRef<Baseline | null>(null)
  const armed = useRef(false)
  const automatic = useRef(false)
  const triggers = useRef(new Map<RailId, HTMLButtonElement>())
  const returnFocus = useRef<RailId | null>(null)
  const lastShown = useRef<RailId | null>(null)
  const mounted = open ?? leaving
  if (open) lastShown.current = open

  const markSeen = useCallback(
    (id: RailId) => {
      const token = panelsRef.current.find((p) => p.id === id)?.fresh
      if (!token || seenRef.current[id] === token) return
      seenRef.current = { ...seenRef.current, [id]: token }
      writeSeen(conversation, seenRef.current)
      setSeen(seenRef.current)
    },
    [conversation],
  )

  const openPanel = (id: RailId, byItself: boolean) => {
    if (!byItself) dismissOverlays("rail")
    automatic.current = byItself
    setLeaving(null)
    setDrawerLeaving("rail", false)
    setEntering(beside)
    markSeen(id)
    setRailDrawerOpen(id)
  }

  const closePanel = useCallback(
    (focusButton: boolean) => {
      returnFocus.current = focusButton ? open : null
      setEntering(false)
      setLeaving(reduceMotion ? null : open)
      setDrawerLeaving("rail", !reduceMotion)
      setRailDrawerOpen(null)
    },
    [open, reduceMotion],
  )

  useOverlayDismiss("rail", () => {
    if (open === null) return
    returnFocus.current = null
    setEntering(false)
    setLeaving(null)
    setRailDrawerOpen(null)
  })

  const shownPanel = open !== null ? panels.find((p) => p.id === open) : undefined
  const shownToken = shownPanel?.fresh
  useEffect(() => {
    if (open !== null && shownToken) markSeen(open)
  }, [open, shownToken, markSeen])

  useEffect(() => {
    if (open !== null && !panelsRef.current.some((p) => p.id === open)) {
      setEntering(false)
      setRailDrawerOpen(null)
    }
  }, [open, panels])

  useEffect(() => {
    const first = !armed.current
    armed.current = live
    baseline.current ??= new Map()
    const id = newContent(
      baseline.current,
      offered.map((p) => ({ id: p.id, fresh: p.fresh, ready: p.ready ?? true })),
      seenRef.current,
      first,
    )
    if (id === null || !beside) return
    if (observerOpen || explainOpen || choicesOpen || anyLeaving || leaving !== null) return
    if (open !== null && shownPanel?.fresh !== null) return
    // Opening swaps the dock buttons out, so a person standing on one (or inside a panel) would lose their place.
    if (dock.drawer?.closest("aside")?.contains(document.activeElement)) return
    if (document.querySelector(OVERLAY)) return
    openPanel(id, true)
    // Only a change in what the panels offer may open one; the other values are read as they stand now.
  }, [offered])

  useEffect(() => {
    if (!entering) return
    const t = window.setTimeout(() => setEntering(false), ENTER_MS)
    return () => window.clearTimeout(t)
  }, [entering])

  useEffect(() => {
    if (leaving === null) return
    const t = window.setTimeout(() => {
      setLeaving(null)
      setDrawerLeaving("rail", false)
    }, EXIT_MS)
    return () => window.clearTimeout(t)
  }, [leaving])

  useEffect(
    () => () => {
      setRailDrawerOpen(null)
      setDrawerLeaving("rail", false)
    },
    [],
  )

  useEffect(() => {
    if (!beside || mounted) return
    if (returnFocus.current) triggers.current.get(returnFocus.current)?.focus()
    returnFocus.current = null
  }, [beside, mounted])

  useEffect(() => {
    if (!beside || open === null) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || e.defaultPrevented || e.isComposing) return
      const target = e.target instanceof Element ? e.target : null
      if (target?.closest(OVERLAY)) return
      closePanel(Boolean(target?.closest('[data-slot="rail-drawer"]')))
    }
    document.addEventListener("keydown", onKey)
    return () => document.removeEventListener("keydown", onKey)
  }, [beside, open, closePanel])

  if (!slot || panels.length === 0) return null

  const buttons = panels.map((p) => {
    const unseen = p.fresh !== null && seen[p.id] !== p.fresh
    const Glyph = p.icon
    return (
      <button
        key={p.id}
        ref={(el) => {
          if (el) triggers.current.set(p.id, el)
          else triggers.current.delete(p.id)
        }}
        type="button"
        aria-label={`${p.title}, ${p.sub}${unseen ? ", new" : ""}`}
        aria-expanded={open === p.id}
        onClick={() => openPanel(p.id, false)}
        className={buttonClass}
      >
        <span className="bg-muted relative grid size-9 shrink-0 place-items-center rounded-full">
          <Glyph className="size-5" weight={open === p.id ? "fill" : "regular"} aria-hidden />
          {unseen && <span aria-hidden data-slot="rail-dot" className="bg-primary ring-background absolute -inset-e-0.5 -top-0.5 size-3 rounded-full ring-2" />}
        </span>
        <span className="hidden min-w-0 leading-tight @4xl:grid">
          <span className="text-foreground text-sm font-medium">{p.title}</span>
          <span className="truncate text-xs">{p.sub}</span>
        </span>
      </button>
    )
  })

  if (beside) {
    const drawerPanel = mounted ? panels.find((p) => p.id === mounted) : undefined
    const showButtons = mounted === null && !observerOpen && !explainOpen && !choicesOpen && !anyLeaving
    return (
      <>
        {showButtons ? createPortal(buttons, slot) : null}
        {drawerPanel && dock.drawer
          ? createPortal(
              <BubbleDrawer
                key={drawerPanel.id}
                slot="rail-drawer"
                phase={open !== null ? (entering ? "in" : "idle") : "out"}
                focusOnMount={entering && !automatic.current}
              >
                <Header title={drawerPanel.title} onClose={() => closePanel(true)} />
                <Body title={drawerPanel.title}>{drawerPanel.children}</Body>
              </BubbleDrawer>,
              dock.drawer,
            )
          : null}
      </>
    )
  }

  const sheetPanel = panels.find((p) => p.id === (open ?? lastShown.current))
  return (
    <>
      {createPortal(buttons, slot)}
      <Sheet overlayId="rail" open={open !== null} onOpenChange={(next) => (next ? undefined : setRailDrawerOpen(null))}>
        <SheetPopup
          side={isMobile ? "bottom" : "right"}
          className={isMobile ? "max-h-[85dvh] gap-0 rounded-t-2xl p-0" : "h-dvh w-full gap-0 p-0 sm:max-w-md"}
        >
          {sheetPanel && (
            <>
              <SheetDescription className="sr-only">{sheetPanel.description}</SheetDescription>
              <Header title={sheetPanel.title} sheetTitle />
              <Body title={sheetPanel.title}>{sheetPanel.children}</Body>
            </>
          )}
        </SheetPopup>
      </Sheet>
    </>
  )
}
