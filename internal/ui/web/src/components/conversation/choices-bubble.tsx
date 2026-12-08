import { At, ListChecks, X } from "@phosphor-icons/react"
import { useReducedMotion } from "motion/react"
import { useCallback, useEffect, useRef, useState } from "react"
import { createPortal } from "react-dom"

import type { ConversationPage } from "@/api/types"
import {
  setChoicesDrawerOpen,
  setDrawerLeaving,
  useAnyDrawerLeaving,
  useChoicesDrawerOpen,
  useObserverDock,
  useObserverDrawerOpen,
} from "@/components/conversation/observer-slot"
import { Sheet, SheetDescription, SheetPopup, SheetTitle } from "@/components/cone-labs/sheet"
import { Tip } from "@/components/cone-labs/tooltip"
import { useIsMobile } from "@/hooks/use-mobile"
import { useExplainDrawer } from "@/lib/explain-chat-store"
import { springCss } from "@/lib/motion"
import { dismissOverlays, useOverlayDismiss } from "@/lib/overlays"
import { cn } from "@/lib/utils"

const OVERLAY = '[role="dialog"],[role="alertdialog"],[role="menu"],[role="listbox"],[role="combobox"][aria-expanded="true"]'
const ENTER_MS = springCss("spatial-default").duration
const EXIT_MS = springCss("spatial-fast").duration

type Choice = NonNullable<ConversationPage["mustHaves"]>[number]

function Header({ onClose, sheetTitle = false }: { onClose?: () => void; sheetTitle?: boolean }) {
  return (
    <div className="flex shrink-0 items-center justify-between gap-2 border-b px-4 py-3">
      {sheetTitle ? <SheetTitle className="text-base font-semibold">Choices</SheetTitle> : <h2 className="text-base font-semibold">Choices</h2>}
      {onClose ? (
        <button
          type="button"
          onClick={onClose}
          aria-label="Close Choices"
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

function List({ choices, editable, onMention }: { choices: Choice[]; editable: boolean; onMention?: (label: string) => void }) {
  return (
    <div role="region" aria-label="Choices carried over" tabIndex={0} className="min-h-0 flex-1 overflow-auto px-4 py-3">
      <dl className="divide-y text-sm">
        {choices.map((choice) => (
          <div key={choice.key} className="grid gap-1 py-2 first:pt-0 [overflow-wrap:anywhere]">
            <dt className="flex items-center justify-between gap-2 font-medium">
              {choice.label}
              {onMention && (
                <Tip label={`Mention ${choice.label} in your answer`}>
                  <button
                    type="button"
                    onClick={() => onMention(choice.label)}
                    aria-label={`Mention ${choice.label}`}
                    className="text-muted-foreground hover:text-foreground hover:bg-accent focus-visible:outline-ring grid size-7 shrink-0 place-items-center rounded-md outline-none focus-visible:outline-2 focus-visible:outline-offset-2"
                  >
                    <At className="size-4" aria-hidden />
                  </button>
                </Tip>
              )}
            </dt>
            <dd className="text-muted-foreground">{choice.summary}</dd>
          </div>
        ))}
      </dl>
      {editable && <p className="text-muted-foreground pt-3 text-sm">Tell the factory in chat if you want to change any of these choices.</p>}
    </div>
  )
}

function Drawer({ phase, focusOnMount, onClose, children }: { phase: "in" | "idle" | "out"; focusOnMount: boolean; onClose: () => void; children: React.ReactNode }) {
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (focusOnMount) ref.current?.focus()
  }, [focusOnMount])
  return (
    <div
      ref={ref}
      tabIndex={-1}
      data-slot="choices-drawer"
      data-phase={phase}
      className={cn(
        // design-check: allow the spring is chosen by phase on the next line
        "bg-card flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border outline-none transition-[opacity,translate] starting:opacity-0 motion-safe:starting:[translate:2rem_0]",
        phase === "out" ? "spring-spatial-fast opacity-0 motion-safe:translate-x-8 pointer-events-none" : "spring-spatial-default",
      )}
    >
      <Header onClose={onClose} />
      {children}
    </div>
  )
}

/** The choices the last build carried into this conversation, kept beside the chat like the Observer and Ask why. */
export function ChoicesBubble({ choices, editable, onMention }: { choices: ConversationPage["mustHaves"]; editable: boolean; onMention?: (label: string) => void }) {
  const carried = choices?.filter((choice) => choice.inherited) ?? []
  const count = carried.length
  const isMobile = useIsMobile()
  const dock = useObserverDock()
  const open = useChoicesDrawerOpen()
  const observerOpen = useObserverDrawerOpen()
  const { open: explainOpen } = useExplainDrawer()
  const anyLeaving = useAnyDrawerLeaving()
  const triggerSlot = dock.choicesTrigger
  const beside = triggerSlot !== null && dock.room && dock.drawer !== null
  const reduceMotion = useReducedMotion() ?? false
  const [entering, setEntering] = useState(false)
  const [leaving, setLeaving] = useState(false)
  const trigger = useRef<HTMLButtonElement>(null)
  const returnFocus = useRef(false)
  const mentioned = useRef(false)
  const mounted = open || leaving

  const openDrawer = () => {
    mentioned.current = false
    dismissOverlays("choices")
    setLeaving(false)
    setDrawerLeaving("choices", false)
    setEntering(beside)
    setChoicesDrawerOpen(true)
  }
  const closeDrawer = useCallback(
    (focusButton: boolean) => {
      returnFocus.current = focusButton
      setEntering(false)
      setLeaving(!reduceMotion)
      setDrawerLeaving("choices", !reduceMotion)
      setChoicesDrawerOpen(false)
    },
    [reduceMotion],
  )

  useOverlayDismiss("choices", () => {
    if (!open) return
    returnFocus.current = false
    setEntering(false)
    setLeaving(false)
    setChoicesDrawerOpen(false)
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
      setDrawerLeaving("choices", false)
    }, EXIT_MS)
    return () => window.clearTimeout(t)
  }, [leaving])

  useEffect(
    () => () => {
      setChoicesDrawerOpen(false)
      setDrawerLeaving("choices", false)
    },
    [],
  )

  useEffect(() => {
    if (count === 0) setChoicesDrawerOpen(false)
  }, [count])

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
      closeDrawer(Boolean(target?.closest('[data-slot="choices-drawer"]')))
    }
    document.addEventListener("keydown", onKey)
    return () => document.removeEventListener("keydown", onKey)
  }, [beside, open, closeDrawer])

  if (count === 0 || !triggerSlot) return null

  const label = `Choices from the last build, ${count}`
  const buttonClass =
    "text-muted-foreground hover:text-foreground hover:bg-accent focus-visible:outline-ring flex items-center gap-3 rounded-xl border p-2 text-start @4xl:pe-3 outline-none transition-[color,background-color,opacity] spring-effects-default starting:opacity-0 focus-visible:outline-2 focus-visible:outline-offset-2 @4xl:w-full"
  const button = (
    <button ref={trigger} type="button" aria-label={label} aria-expanded={open} onClick={openDrawer} className={buttonClass}>
      <span className="bg-muted relative grid size-9 shrink-0 place-items-center rounded-full">
        <ListChecks className="size-5" weight={open ? "fill" : "regular"} aria-hidden />
      </span>
      <span className="hidden min-w-0 leading-tight @4xl:grid">
        <span className="text-foreground text-sm font-medium">Choices</span>
        <span className="flex items-center gap-2 text-xs">
          <span className="truncate">Last build</span>
          <span className="tabular-nums">{count}</span>
        </span>
      </span>
    </button>
  )

  if (beside) {
    return (
      <>
        {!mounted && !observerOpen && !explainOpen && !anyLeaving ? createPortal(button, triggerSlot) : null}
        {mounted && dock.drawer
          ? createPortal(
              <Drawer phase={open ? (entering ? "in" : "idle") : "out"} focusOnMount={entering} onClose={() => closeDrawer(true)}>
                <List choices={carried} editable={editable} onMention={onMention} />
              </Drawer>,
              dock.drawer,
            )
          : null}
      </>
    )
  }

  return (
    <>
      {createPortal(button, triggerSlot)}
      <Sheet overlayId="choices" open={open} onOpenChange={(next) => (next ? openDrawer() : setChoicesDrawerOpen(false))}>
        <SheetPopup
          side={isMobile ? "bottom" : "right"}
          className={isMobile ? "max-h-[85dvh] gap-0 rounded-t-2xl p-0" : "h-dvh w-full gap-0 p-0 sm:max-w-md"}
          finalFocus={() => (mentioned.current ? (document.getElementById("answer") ?? true) : true)}
        >
          <SheetDescription className="sr-only">The choices the last build carried into this conversation.</SheetDescription>
          <Header sheetTitle />
          <List
            choices={carried}
            editable={editable}
            onMention={
              onMention &&
              ((label) => {
                mentioned.current = true
                onMention(label)
                setChoicesDrawerOpen(false)
              })
            }
          />
        </SheetPopup>
      </Sheet>
    </>
  )
}
