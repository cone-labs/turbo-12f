import { useLayoutEffect, useMemo, useRef, type ComponentProps, type KeyboardEvent } from "react"

import { Textarea } from "@/components/cone-labs/textarea"
import { deleteMention, mentionRanges, mentionSegments, snapOutOfMention, stepOverMention } from "@/lib/mentions"
import { cn } from "@/lib/utils"

type Props = Omit<ComponentProps<typeof Textarea>, "value" | "onChange"> & {
  value: string
  onValueChange: (next: string) => void
  /** Labels that may be mentioned with `@label`; each mention is one block to edit. */
  mentions: readonly string[]
}

// The text sits in the textarea; a copy behind it paints the blocks. Both must wrap the same way.
const TEXT = "px-1 py-1 text-base md:text-base/relaxed [scrollbar-gutter:stable]"

export function MentionTextarea({ value, onValueChange, mentions, className, onKeyDown, onScroll, onSelect, ...rest }: Props) {
  const field = useRef<HTMLTextAreaElement | null>(null)
  const backdrop = useRef<HTMLDivElement>(null)
  const caret = useRef<number | null>(null)
  const ranges = useMemo(() => mentionRanges(value, mentions), [value, mentions])
  const segments = useMemo(() => mentionSegments(value, ranges), [value, ranges])

  useLayoutEffect(() => {
    if (caret.current === null) return
    field.current?.setSelectionRange(caret.current, caret.current)
    caret.current = null
  })

  const place = (target: HTMLTextAreaElement, to: number) => target.setSelectionRange(to, to)

  const onKey = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    onKeyDown?.(e)
    if (e.defaultPrevented || e.nativeEvent.isComposing || e.shiftKey || e.altKey || e.metaKey || e.ctrlKey) return
    const target = e.currentTarget
    if (target.selectionStart !== target.selectionEnd) return
    const at = target.selectionStart
    if (e.key === "Backspace" || e.key === "Delete") {
      const next = deleteMention(value, at, e.key, ranges)
      if (!next) return
      e.preventDefault()
      caret.current = next.caret
      onValueChange(next.text)
      return
    }
    if (e.key === "ArrowLeft" || e.key === "ArrowRight") {
      const to = stepOverMention(at, e.key === "ArrowLeft" ? "left" : "right", ranges)
      if (to === null) return
      e.preventDefault()
      place(target, to)
    }
  }

  return (
    <div className="relative">
      <div ref={backdrop} aria-hidden className={cn("pointer-events-none absolute inset-0 overflow-hidden break-words whitespace-pre-wrap text-transparent", TEXT)}>
        {segments.map((segment, i) =>
          segment.mention ? (
            <mark key={i} className="bg-primary/20 rounded-sm text-transparent">
              {segment.text}
            </mark>
          ) : (
            segment.text
          ),
        )}
      </div>
      <Textarea
        {...rest}
        data-focus-contained
        ref={field}
        value={value}
        onChange={(e) => onValueChange(e.target.value)}
        onKeyDown={onKey}
        onScroll={(e) => {
          onScroll?.(e)
          if (backdrop.current) backdrop.current.scrollTop = e.currentTarget.scrollTop
        }}
        onSelect={(e) => {
          onSelect?.(e)
          const target = e.currentTarget
          if (target.selectionStart !== target.selectionEnd) return
          const to = snapOutOfMention(target.selectionStart, ranges)
          if (to !== null) place(target, to)
        }}
        className={cn("relative", TEXT, className)}
      />
    </div>
  )
}
