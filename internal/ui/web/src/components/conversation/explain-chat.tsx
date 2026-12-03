import { PaperPlaneRight } from "@phosphor-icons/react"
import { useEffect, useId, useRef, useState, type FormEvent } from "react"

import { api, ApiError } from "@/api/client"
import { ConnectGate, useCan } from "@/components/connect-gate"
import { Button } from "@/components/optics/button"
import { Label } from "@/components/optics/label"
import { Spinner } from "@/components/optics/spinner"
import { Textarea } from "@/components/optics/textarea"
import { cn } from "@/lib/utils"

type Turn = { role: "user" | "assistant"; content: string; model?: string }

const laneStarters = ["Why did it stop?", "What should I do?"]
const jobStarters = ["Why did this fail?", "What should I do?"]
const workspaceStarters = ["What can you help me with?", "How do I debug a failed run?"]

const maxQuestion = 2000

const noAgent = "Connect agy or omp under Your connections to ask the factory why."

/** "Ask why": questions about a failed job, stopped part, or workspace error, answered by the person's own agent on a cheap model. Read-only. */
export function ExplainChat({
  id,
  lane,
  laneTitle,
  project,
  pagePath,
  errorSummary,
  variant = "inline",
}: {
  id?: string
  lane: string
  laneTitle: string
  project?: string
  pagePath?: string
  errorSummary?: string
  variant?: "inline" | "drawer"
}) {
  const can = useCan().startConversation
  const [turns, setTurns] = useState<Turn[]>([])
  const [text, setText] = useState("")
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<ApiError | null>(null)
  const fieldId = useId()
  const end = useRef<HTMLDivElement>(null)
  const starters = id ? (lane ? laneStarters : jobStarters) : workspaceStarters
  const isDrawer = variant === "drawer"

  useEffect(() => {
    end.current?.scrollIntoView?.({ block: "nearest" })
  }, [turns, pending])

  if (!can.allowed) {
    return (
      <div className={isDrawer ? "p-4" : undefined}>
        <ConnectGate reason={can.reason ?? noAgent} action="Connect an AI" />
      </div>
    )
  }

  async function ask(question: string) {
    const q = question.trim()
    if (q === "" || pending) return
    const history = turns.slice(-6).map(({ role, content }) => ({ role, content }))
    setTurns((t) => [...t, { role: "user", content: q }])
    setText("")
    setError(null)
    setPending(true)
    try {
      const endpoint = id ? `/api/c/${id}/explain` : "/api/explain"
      const payload: Record<string, string> = id
        ? { lane, question: q, history: JSON.stringify(history) }
        : {
            question: q,
            history: JSON.stringify(history),
            ...(project ? { project } : {}),
            ...(pagePath ? { page: pagePath } : {}),
            ...(errorSummary ? { error: errorSummary } : {}),
          }
      const reply = await api.post<{ answer: string; model?: string }>(endpoint, payload)
      setTurns((t) => [...t, { role: "assistant", content: reply.answer, model: reply.model }])
    } catch (err) {
      setError(err instanceof ApiError ? err : new ApiError(0, "Something went wrong. Try again."))
    } finally {
      setPending(false)
    }
  }

  function submit(e: FormEvent) {
    e.preventDefault()
    void ask(text)
  }

  const needsAgent = error?.status === 409

  const body = (
    <>
      {turns.length > 0 && (
        <div role="log" aria-live="polite" className={cn("grid gap-2 overflow-y-auto pr-1", isDrawer ? "min-h-0 flex-1 content-start" : "max-h-80")}>
          {turns.map((t, i) => (
            <div key={i} className={cn("grid max-w-[92%] gap-1", t.role === "user" ? "justify-self-end" : "justify-self-start")}>
              <p className={cn("rounded-lg px-3 py-2 text-sm text-pretty break-words whitespace-pre-wrap", t.role === "user" ? "bg-secondary" : "bg-card border")}>
                {t.content}
              </p>
              {t.role === "assistant" && t.model && (
                <span className="text-muted-foreground px-1 font-mono text-[0.6875rem]">{t.model}</span>
              )}
            </div>
          ))}
          {pending && (
            <div className="text-muted-foreground flex items-center gap-2 text-xs">
              <Spinner size="size-3.5" aria-hidden /> Reading what the factory recorded
            </div>
          )}
          <div ref={end} />
        </div>
      )}
      {turns.length === 0 && (
        <div className={cn("flex flex-wrap content-start gap-1.5", isDrawer && "flex-1")}>
          {starters.map((s) => (
            <Button key={s} variant="outline" size="sm" disabled={pending} onClick={() => void ask(s)}>
              {s}
            </Button>
          ))}
        </div>
      )}
      {error && (needsAgent ? <ConnectGate reason={error.message} action="Connect an AI" /> : <p role="alert" className="text-danger text-xs text-pretty">{error.message}</p>)}
    </>
  )

  const form = (
    <form onSubmit={submit} className={cn("grid gap-1.5", isDrawer && "shrink-0 border-t px-4 py-3")}>
      <Label htmlFor={fieldId} className="text-muted-foreground text-xs font-normal">
        {id ? (lane ? "Ask about this part." : "Ask about this error.") : "Ask about this workspace."} Runs on your token with a cheap model; read-only.
      </Label>
      <div className="flex items-end gap-2">
        <Textarea
          id={fieldId}
          value={text}
          maxLength={maxQuestion}
          rows={2}
          disabled={pending}
          placeholder="For example: is this a problem with my project or with the factory?"
          onChange={(e) => setText(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) submit(e)
          }}
          className="min-h-0 flex-1"
        />
        <Button type="submit" size="icon" aria-label="Send question" disabled={pending || text.trim() === ""}>
          <PaperPlaneRight aria-hidden />
        </Button>
      </div>
    </form>
  )

  if (isDrawer) {
    return (
      <div className="flex min-h-0 flex-1 flex-col" role="group" aria-label={`Ask why about ${laneTitle}`}>
        <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-hidden px-4 py-3">{body}</div>
        {form}
      </div>
    )
  }

  return (
    <div className="bg-muted/25 grid gap-3 rounded-lg border p-3" role="group" aria-label={`Ask why about ${laneTitle}`}>
      {body}
      {form}
    </div>
  )
}
