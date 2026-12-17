import { PaperPlaneTilt } from "@phosphor-icons/react"
import { useId, useState, type FormEvent } from "react"

import type { ConversationPage } from "@/api/types"
import { CONTEXT_MODE_LOCKED, ContextModeSelect } from "@/components/context-mode-select"
import { InteractiveQuestionCard } from "@/components/interactive-question-card"
import { Button } from "@/components/cone-labs/button"
import { Label } from "@/components/cone-labs/label"
import { Textarea } from "@/components/cone-labs/textarea"
import { useAnswer } from "@/components/overview/actions/use-answer"
import { contextModeOf, type ContextMode } from "@/lib/context-mode"
import { buildTurnFormData } from "@/lib/image-attach"
import type { RunAction } from "@/lib/use-actions"

type Props = { id: string; conv: ConversationPage; pendingPath: string | null; run: RunAction }

function ReplyBox({ id, conv, pendingPath, run }: Props) {
  const [text, setText] = useState("")
  const [mode, setMode] = useState<ContextMode | null>(null)
  const field = useId()
  const current = mode ?? contextModeOf(conv.mode)
  const send = async (e: FormEvent) => {
    e.preventDefault()
    const clean = text.trim()
    if (!clean) return
    if (await run(`/api/c/${id}/answer`, buildTurnFormData({ text: clean, mode: current }, []), "Sent.")) setText("")
  }
  const busy = pendingPath !== null || conv.busy
  return (
    <form onSubmit={(e) => void send(e)} className="grid gap-2">
      <Label htmlFor={field}>Your message to the factory</Label>
      <Textarea id={field} rows={3} value={text} disabled={busy} onChange={(e) => setText(e.target.value)} placeholder="Describe what you want built or changed." />
      <div className="flex flex-wrap items-center justify-between gap-2">
        <ContextModeSelect value={current} onChange={setMode} disabled={busy} lockedReason={conv.confirmed ? CONTEXT_MODE_LOCKED : undefined} />
        <Button type="submit" size="sm" disabled={busy || !text.trim()}>
          <PaperPlaneTilt aria-hidden /> Send
        </Button>
      </div>
    </form>
  )
}

export function AskPanel(props: Props) {
  const { id, conv, pendingPath, run } = props
  const blocked = pendingPath !== null || conv.busy
  const send = useAnswer(id, run, blocked)
  const questions = conv.questions ?? []
  if (questions.length === 0 || conv.plain) return <ReplyBox {...props} />
  return (
    <InteractiveQuestionCard
      key={`${conv.messages.length}-${questions.map((q) => q.id ?? q.text).join("|")}`}
      questions={questions}
      canDecide={conv.canDecide}
      hasSuggestions={conv.hasSuggestions}
      disabled={blocked}
      sending={pendingPath === `/api/c/${id}/answer`}
      onSubmitAnswer={(text) => send({ text }, "Answer sent.")}
      onDecideForMe={() => send({ text: "", decide: "1" }, "The factory will decide.")}
      mode={conv.mode}
      onAcceptAll={(text) => send({ text }, "Sent.")}
    />
  )
}
