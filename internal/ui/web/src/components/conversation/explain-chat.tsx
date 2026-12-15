import { ArrowUp, Image as ImageIcon } from "@phosphor-icons/react"
import { useEffect, useId, useRef, useState, type FormEvent } from "react"

import { api, ApiError } from "@/api/client"
import { formatModelName } from "@/components/agent-tile"
import { BrandMark } from "@/components/brand"
import { ConnectGate, useCan } from "@/components/connect-gate"
import { DraftImageStrip, ImagePreviewDialog, type PreviewImage, useDraftImages } from "@/components/image-attachments"
import { Markdown } from "@/components/markdown"
import { Chat, ChatContent, ChatFooter, ChatTurn, ChatViewport } from "@/components/cone-labs/ai-elements/chat"
import { AIMessage, AIMessageActions, AIMessageContent, AIMessageCopyButton } from "@/components/cone-labs/ai-elements/message"
import { Button } from "@/components/cone-labs/button"
import { Label } from "@/components/cone-labs/label"
import { MessageAvatar } from "@/components/cone-labs/message"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/cone-labs/select"
import { Spinner } from "@/components/cone-labs/spinner"
import { Textarea } from "@/components/cone-labs/textarea"
import { Tip } from "@/components/cone-labs/tooltip"
import { buildTurnFormData, formatImageBytes, IMAGE_ACCEPT, IMAGE_MAX_PER_TURN } from "@/lib/image-attach"
import { cn } from "@/lib/utils"

type Turn = { role: "user" | "assistant"; content: string; model?: string; images?: PreviewImage[] }

const laneStarters = ["Why did it stop?", "What should I do?"]
const jobStarters = ["Why did this fail?", "What should I do?"]
const workspaceStarters = ["What can you help me with?", "How do I debug a failed run?"]

const maxQuestion = 2000

/** A cloud worker answers in about a minute, longer than one web request may last: the first reply carries a key and
 * the chat asks for the answer until it is there. The server gives up on a worker after five minutes. */
const explainPollMs = 2000
const explainMaxWaitMs = 5 * 60 * 1000

type ExplainReply = { answer?: string; pending?: string; model?: string }

function wait(ms: number): Promise<void> {
  const { promise, resolve } = Promise.withResolvers<void>()
  setTimeout(resolve, ms)
  return promise
}

const noAgent = "Connect Gemini, Claude or GPT under Your connections to ask the factory why."

type ExplainModelOption = {
  value: string
  label: string
  harness: string
  model: string
}

const EXPLAIN_MODEL_OPTIONS: readonly ExplainModelOption[] = [
  { value: "auto", label: "Auto (cheap)", harness: "", model: "" },
  { value: "agy:gemini-3.8-flash", label: formatModelName("gemini-3.8-flash"), harness: "agy", model: "gemini-3.8-flash" },
  { value: "agy:gemini-4-hydrogen", label: formatModelName("gemini-4-hydrogen"), harness: "agy", model: "gemini-4-hydrogen" },
  { value: "omp:anthropic/claude-haiku-4-5", label: formatModelName("anthropic/claude-haiku-4-5"), harness: "omp", model: "anthropic/claude-haiku-4-5" },
  { value: "omp:anthropic/claude-sonnet-4-5", label: formatModelName("anthropic/claude-sonnet-4-5"), harness: "omp", model: "anthropic/claude-sonnet-4-5" },
]

function ExplainAssistantAvatar() {
  return (
    <MessageAvatar className="size-6 min-w-6 self-start bg-transparent">
      <BrandMark className="h-3.5" />
    </MessageAvatar>
  )
}

function ExplainTurns({
  turns,
  pending,
  endRef,
  inScroller,
  onPreview,
}: {
  turns: Turn[]
  pending: boolean
  endRef: React.RefObject<HTMLDivElement | null>
  inScroller: boolean
  onPreview: (img: PreviewImage) => void
}) {
  const wrap = (key: string | number, node: React.ReactNode, scrollAnchor = false) =>
    inScroller ? (
      <ChatTurn key={key} scrollAnchor={scrollAnchor}>
        {node}
      </ChatTurn>
    ) : (
      <div key={key}>{node}</div>
    )

  return (
    <>
      {turns.map((t, i) =>
        t.role === "user"
          ? wrap(
              i,
              <AIMessage from="user">
                <AIMessageContent bubbleVariant="muted" className="min-w-0 max-w-full *:data-[slot=bubble]:max-w-[88%]">
                  {t.content && <p className="text-sm leading-relaxed text-pretty break-words whitespace-pre-wrap">{t.content}</p>}
                  {t.images && t.images.length > 0 && (
                    <div className={cn("flex max-w-full flex-wrap gap-2 overflow-hidden", Boolean(t.content) && "mt-2")}>
                      {t.images.map((im) => (
                        <button
                          key={im.url || im.name}
                          type="button"
                          onClick={() => onPreview(im)}
                          aria-label={`View ${im.name} full size`}
                          className="focus-visible:ring-ring block max-w-full overflow-hidden rounded-lg border bg-background/60 focus-visible:ring-2 focus-visible:outline-none"
                        >
                          <img src={im.url} alt={im.name} className="block h-auto max-h-40 w-auto max-w-full object-contain" />
                        </button>
                      ))}
                    </div>
                  )}
                </AIMessageContent>
              </AIMessage>,
              true,
            )
          : wrap(
              i,
              <AIMessage from="assistant" className="group/message">
                <ExplainAssistantAvatar />
                <AIMessageContent
                  className="min-w-0 max-w-full"
                  header={t.model ? <span>{formatModelName(t.model)}</span> : undefined}
                >
                  <Markdown className="text-sm [&_p]:my-2 [&_p]:leading-6 [&_li]:leading-6 [&_p:first-child]:mt-0 [&_p:last-child]:mb-0">
                    {t.content}
                  </Markdown>
                  <AIMessageActions className="opacity-0 transition-opacity group-hover/message:opacity-100 group-focus-within/message:opacity-100 [@media(hover:none)]:opacity-100">
                    <AIMessageCopyButton value={t.content} tooltip="Copy answer" />
                  </AIMessageActions>
                </AIMessageContent>
              </AIMessage>,
            ),
      )}
      {pending &&
        wrap(
          "pending",
          <AIMessage from="assistant">
            <ExplainAssistantAvatar />
            <AIMessageContent>
              <div role="status" className="text-muted-foreground flex items-center gap-2 py-1 text-xs">
                <Spinner size="size-3.5" aria-hidden /> Reading the record
              </div>
            </AIMessageContent>
          </AIMessage>,
        )}
      <div ref={endRef} />
    </>
  )
}

export function ExplainChat({
  id,
  lane,
  laneTitle,
  project,
  pagePath,
  errorSummary,
  variant = "inline",
  surface = "card",
}: {
  id?: string
  lane: string
  laneTitle: string
  project?: string
  pagePath?: string
  errorSummary?: string
  variant?: "inline" | "drawer"
  surface?: "card" | "background"
}) {
  const can = useCan().startConversation
  const [turns, setTurns] = useState<Turn[]>([])
  const [text, setText] = useState("")
  const [selectedModel, setSelectedModel] = useState("auto")
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<ApiError | null>(null)
  const [preview, setPreview] = useState<PreviewImage | null>(null)
  const draft = useDraftImages(pending)
  const fieldId = useId()
  const end = useRef<HTMLDivElement>(null)
  const imageInputRef = useRef<HTMLInputElement>(null)
  const sentUrlsRef = useRef<string[]>([])
  const alive = useRef(true)
  const starters = id ? (lane ? laneStarters : jobStarters) : workspaceStarters
  const isDrawer = variant === "drawer"

  useEffect(() => {
    end.current?.scrollIntoView?.({ block: "nearest" })
  }, [turns, pending])

  useEffect(() => {
    alive.current = true
    return () => {
      alive.current = false
    }
  }, [])

  useEffect(
    () => () => {
      if (typeof URL.revokeObjectURL !== "function") return
      for (const url of sentUrlsRef.current) URL.revokeObjectURL(url)
    },
    [],
  )

  if (!can.allowed) {
    return (
      <div className={isDrawer ? "p-4" : undefined}>
        <ConnectGate reason={can.reason ?? noAgent} action="Connect an AI" ai />
      </div>
    )
  }

  async function ask(question: string, includeDraft = false) {
    const q = question.trim()
    const attached = includeDraft ? draft.images : []
    if ((q === "" && attached.length === 0) || pending) return
    const history = turns.slice(-6).map(({ role, content }) => ({ role, content: content || "[Attached image]" }))
    const sentImages: PreviewImage[] = attached.map((img) => {
      const url = typeof URL.createObjectURL === "function" ? URL.createObjectURL(img.file) : ""
      if (url) sentUrlsRef.current.push(url)
      return { name: img.name, url, detail: formatImageBytes(img.size) }
    })
    setTurns((t) => [...t, { role: "user", content: q, images: sentImages.length > 0 ? sentImages : undefined }])
    setText("")
    if (includeDraft) draft.clearImages()
    setError(null)
    setPending(true)
    try {
      const endpoint = id ? `/api/c/${id}/explain` : "/api/explain"
      const picked = EXPLAIN_MODEL_OPTIONS.find((o) => o.value === selectedModel)
      const modelFields: Record<string, string> = picked && picked.harness ? { harness: picked.harness, model: picked.model } : {}
      const fields: Record<string, string> = id
        ? { lane, question: q, history: JSON.stringify(history), ...modelFields }
        : {
            question: q,
            history: JSON.stringify(history),
            ...modelFields,
            ...(project ? { project } : {}),
            ...(pagePath ? { page: pagePath } : {}),
            ...(errorSummary ? { error: errorSummary } : {}),
          }
      const payload = buildTurnFormData(fields, attached)
      let reply = await api.post<ExplainReply>(endpoint, payload)
      const startedAt = Date.now()
      while (reply.pending) {
        if (Date.now() - startedAt > explainMaxWaitMs) throw new ApiError(0, "Your agent is taking too long to answer. Try again in a moment.")
        await wait(explainPollMs)
        if (!alive.current) return
        reply = await api.get<ExplainReply>(`/api/explain/${encodeURIComponent(reply.pending)}`)
      }
      setTurns((t) => [...t, { role: "assistant", content: reply.answer ?? "", model: reply.model }])
    } catch (err) {
      setError(err instanceof ApiError ? err : new ApiError(0, "Something went wrong. Try again."))
    } finally {
      setPending(false)
    }
  }

  function submit(e: FormEvent) {
    e.preventDefault()
    void ask(text, true)
  }

  const needsAgent = error?.status === 409
  const canSend = (text.trim() !== "" || draft.images.length > 0) && !pending
  const atImageCap = draft.images.length >= IMAGE_MAX_PER_TURN
  const composerSurface = surface === "card" ? "bg-background" : "bg-card"

  const composer = (
    <form onSubmit={submit} className="grid gap-2">
      <input
        ref={imageInputRef}
        type="file"
        multiple
        accept={IMAGE_ACCEPT}
        aria-label="Choose image files"
        className="sr-only"
        tabIndex={-1}
        onChange={(e) => {
          const files = Array.from(e.target.files ?? [])
          e.target.value = ""
          if (files.length > 0) draft.addFiles(files)
        }}
      />
      {error && (
        needsAgent ? (
          <ConnectGate reason={error.message} action="Connect an AI" ai />
        ) : (
          <p role="alert" className="text-danger px-1 text-xs text-pretty">
            {error.message}
          </p>
        )
      )}
      <div
        data-slot="explain-composer"
        {...draft.dropProps}
        className={cn(
          composerSurface,
          "focus-within:ring-ring rounded-2xl border p-2.5 shadow-xs transition-shadow focus-within:ring-2",
          draft.dragging && "ring-ring ring-2",
        )}
      >
        {draft.images.length > 0 && (
          <div className="mb-2">
            <DraftImageStrip images={draft.images} disabled={pending} onRemove={draft.removeImage} onPreview={setPreview} />
          </div>
        )}
        <Label htmlFor={fieldId} className="sr-only">
          {id ? (lane ? "Ask about this part" : "Ask about this error") : "Ask about this workspace"}
        </Label>
        <Textarea
          id={fieldId}
          value={text}
          maxLength={maxQuestion}
          rows={2}
          disabled={pending}
          placeholder={turns.length > 0 ? "Ask a follow-up…" : id ? "Ask why this stopped…" : "Ask about a failed run…"}
          onChange={(e) => setText(e.target.value)}
          onPaste={draft.onPaste}
          onKeyDown={(e) => {
            if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
              e.preventDefault()
              void ask(text, true)
            }
          }}
          className="max-h-64 min-h-14 resize-none border-0 bg-transparent px-1 py-1 text-sm shadow-none ring-0 focus-visible:ring-0 dark:bg-transparent"
        />
        <div className="flex items-center justify-between gap-2 pt-1.5">
          <div className="flex min-w-0 items-center gap-1.5">
            <Tip label={atImageCap ? `Maximum ${IMAGE_MAX_PER_TURN} images per turn` : "Attach images (paste or drop)"}>
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                disabled={pending || atImageCap}
                aria-label="Attach images"
                className="rounded-full"
                onClick={() => imageInputRef.current?.click()}
              >
                <ImageIcon className="size-4" aria-hidden />
              </Button>
            </Tip>
            <Select
              value={selectedModel}
              onValueChange={(v) => setSelectedModel(String(v || "auto"))}
              items={EXPLAIN_MODEL_OPTIONS.map((o) => ({ value: o.value, label: o.label }))}
              disabled={pending}
            >
              <SelectTrigger
                aria-label="Model"
                size="sm"
                className="min-h-7 max-w-48 gap-1 border-transparent bg-transparent px-2 py-1 text-xs text-muted-foreground shadow-none hover:bg-muted/60 hover:text-foreground dark:bg-transparent dark:hover:bg-muted/60"
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent align="start" className="min-w-56">
                {EXPLAIN_MODEL_OPTIONS.map((o) => (
                  <SelectItem key={o.value} value={o.value} className="text-xs">
                    {o.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <Tip label="Send (Ctrl+Enter)">
            <Button
              type="submit"
              size="icon"
              disabled={!canSend}
              aria-busy={pending}
              aria-label="Send question"
              className="size-9 shrink-0 rounded-full"
            >
              {pending ? <Spinner size="size-4" aria-hidden /> : <ArrowUp className="size-4" weight="bold" aria-hidden />}
            </Button>
          </Tip>
        </div>
      </div>
    </form>
  )

  if (isDrawer) {
    return (
      <>
        <Chat className="min-h-0 flex-1" role="group" aria-label={`Ask why about ${laneTitle}`}>
          <ChatViewport aria-label="Ask why messages" className="[scrollbar-color:var(--scrollbar-thumb)_transparent] [scrollbar-gutter:stable]">
            <ChatContent className="flex min-h-full flex-col gap-4 px-4 py-4">
              {turns.length === 0 ? (
                <div className="my-auto flex flex-col items-center gap-4 py-6 text-center">
                  <BrandMark className="h-5" />
                  <p className="text-muted-foreground max-w-[26ch] text-sm text-pretty">
                    {id ? "Ask why this stopped." : "Ask about a failed run."}
                  </p>
                  <div className="flex flex-wrap justify-center gap-2">
                    {starters.map((s) => (
                      <Button key={s} variant="outline" size="sm" disabled={pending} onClick={() => void ask(s)} className="rounded-full">
                        {s}
                      </Button>
                    ))}
                  </div>
                </div>
              ) : (
                <div role="log" aria-live="polite" className="grid gap-4">
                  <ExplainTurns turns={turns} pending={pending} endRef={end} inScroller onPreview={setPreview} />
                </div>
              )}
            </ChatContent>
          </ChatViewport>
          <ChatFooter className="px-4 pt-2 pb-3">{composer}</ChatFooter>
        </Chat>
        <ImagePreviewDialog image={preview} onClose={() => setPreview(null)} />
      </>
    )
  }

  return (
    <>
      <div className="bg-muted/25 grid gap-3 rounded-xl border p-3" role="group" aria-label={`Ask why about ${laneTitle}`}>
        {turns.length > 0 ? (
          <div role="log" aria-live="polite" className="grid max-h-80 gap-3 overflow-y-auto pe-1">
            <ExplainTurns turns={turns} pending={pending} endRef={end} inScroller={false} onPreview={setPreview} />
          </div>
        ) : (
          <div className="flex flex-wrap gap-1.5">
            {starters.map((s) => (
              <Button key={s} variant="outline" size="sm" disabled={pending} onClick={() => void ask(s)} className="rounded-full">
                {s}
              </Button>
            ))}
          </div>
        )}
        {composer}
      </div>
      <ImagePreviewDialog image={preview} onClose={() => setPreview(null)} />
    </>
  )
}
