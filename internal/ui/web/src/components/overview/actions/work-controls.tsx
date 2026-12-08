import { Pause, Play, Stop } from "@phosphor-icons/react"

import type { ConversationPage } from "@/api/types"
import { useConversation } from "@/components/overview/actions/use-conversation"
import { Confirm } from "@/components/confirm"
import { Button } from "@/components/cone-labs/button"
import { Tip } from "@/components/cone-labs/tooltip"
import { Spinner } from "@/components/cone-labs/spinner"
import { formatTime } from "@/lib/format"
import { useApp } from "@/lib/store"
import { useActions, type RunAction } from "@/lib/use-actions"

type Props = {
  d: ConversationPage
  id: string
  interrupted: boolean
  pendingPath: string | null
  run: RunAction
}

export function JobButtons({ d, id, pendingPath, run }: Omit<Props, "interrupted">) {
  const pending = pendingPath !== null
  const pausing = pendingPath === `/api/c/${id}/pause`
  if (!d.job) return null
  const allowed = d.job === "run" ? d.access.run : d.access.editor
  if (!allowed) return null
  return (
    <div className="flex gap-2">
      <Button
        type="button"
        variant="outline"
        size="sm"
        disabled={pending}
        aria-busy={pausing}
        onClick={() => void run(`/api/c/${id}/pause`, {}, "Paused. Resume goes on from here.")}
      >
        {pausing ? <Spinner size="size-4" aria-hidden /> : <Pause aria-hidden />} Pause
      </Button>
      <Confirm
        trigger={
          <Button type="button" variant="outline" size="sm" disabled={pending}>
            <Stop aria-hidden /> Stop
          </Button>
        }
        title={d.job === "run" ? "Stop the build?" : "Stop this answer?"}
        description={
          d.job === "run"
            ? "The build ends now and cannot be resumed. Press Build it again later to start it from where the lanes stand."
            : "The factory stops writing this reply. You can send a new message afterwards."
        }
        confirmLabel="Stop"
        destructive
        disabled={pending}
        onConfirm={() => run(`/api/c/${id}/stop`, {}, "Stopped.")}
      />
    </div>
  )
}

export function HeaderControls({ d, id, interrupted, pendingPath, run }: Props) {
  if (d.job) return <JobButtons d={d} id={id} pendingPath={pendingPath} run={run} />
  const allowed = d.paused ? (d.paused.job === "run" ? d.access.run : d.access.editor) : interrupted && d.access.editor
  if (!allowed) {
    if (!d.access.run && !d.access.editor) return null
    const why = d.paused
      ? `${d.paused.job === "run" ? "The build" : "The answer"} is paused${d.paused.by ? ` by ${d.paused.by}` : ""}. Someone who can ${d.paused.job === "run" ? "run builds" : "send messages"} can resume it.`
      : "Nothing is running right now."
    return (
      <div className="flex gap-2">
        <Tip label={why}>
          <Button type="button" variant="outline" size="sm" disabled focusableWhenDisabled>
            <Pause aria-hidden /> Pause
          </Button>
        </Tip>
        <Tip label={why}>
          <Button type="button" variant="outline" size="sm" disabled focusableWhenDisabled>
            <Stop aria-hidden /> Stop
          </Button>
        </Tip>
      </div>
    )
  }
  const resuming = pendingPath === `/api/c/${id}/resume`
  const ending = Boolean(d.paused) && d.working
  return (
    <Button type="button" size="sm" disabled={pendingPath !== null || ending} aria-busy={resuming} onClick={() => void run(`/api/c/${id}/resume`, {}, "Resumed.")}>
      {resuming ? <Spinner size="size-4" aria-hidden /> : <Play aria-hidden />} {ending ? "Pausing…" : "Resume"}
    </Button>
  )
}

export function WorkStatus({ d, id, interrupted, pendingPath, run, showResume = true }: Props & { showResume?: boolean }) {
  const pending = pendingPath !== null
  const resuming = pendingPath === `/api/c/${id}/resume`
  const me = useApp((s) => (s.session?.signedIn ? s.session.email : ""))
  const who = (by: string) => (by === me ? "you" : by)
  if (d.job) return null
  if (d.paused) {
    const allowed = d.paused.job === "run" ? d.access.run : d.access.editor
    const ending = d.working
    return (
      <div role="status" className="bg-card mb-2 flex flex-wrap items-center gap-2 rounded-xl border border-dashed px-3 py-2 text-sm">
        <Pause className="size-4 shrink-0" aria-hidden />
        <span className="flex-1 text-pretty">
          {d.paused.job === "run" ? "The build" : "The answer"} was paused by {who(d.paused.by)} at {formatTime(d.paused.at)}.
        </span>
        {allowed && showResume && (
          <Button type="button" size="sm" disabled={pending || ending} aria-busy={resuming} onClick={() => void run(`/api/c/${id}/resume`, {}, "Resumed.")}>
            {resuming ? <Spinner size="size-4" aria-hidden /> : <Play aria-hidden />} {ending ? "Pausing…" : "Resume"}
          </Button>
        )}
      </div>
    )
  }
  if (d.stopped) {
    return (
      <div role="status" className="text-muted-foreground mb-2 flex items-center gap-2 px-1 text-sm">
        <Stop className="size-4 shrink-0" aria-hidden />
        <span className="text-pretty">
          {d.stopped.job === "run" ? "The build was stopped" : "The answer was stopped"} by {who(d.stopped.by)} at {formatTime(d.stopped.at)}.
          {d.stopped.job === "run" ? " Press Build it to start it again." : " Send a new message to go on."}
        </span>
      </div>
    )
  }
  if (interrupted) {
    return (
      <div role="status" className="bg-card mb-2 flex flex-wrap items-center gap-2 rounded-xl border border-dashed px-3 py-2 text-sm">
        <Stop className="size-4 shrink-0" aria-hidden />
        <span className="flex-1 text-pretty">The factory stopped before it answered.</span>
        {d.access.editor && showResume && (
          <Button type="button" size="sm" disabled={pending} aria-busy={resuming} onClick={() => void run(`/api/c/${id}/resume`, {}, "Resumed.")}>
            {resuming ? <Spinner size="size-4" aria-hidden /> : <Play aria-hidden />} Resume
          </Button>
        )}
      </div>
    )
  }
  return null
}

export function isInterrupted(d: ConversationPage): boolean {
  return d.pending && !d.busy && d.job === "" && !d.paused && !d.stopped
}

export function ConversationControls({ id }: { id: string }) {
  const conv = useConversation(id)
  const { pendingPath, run } = useActions(conv.refetch)
  if (!conv.data) return null
  return <HeaderControls d={conv.data} id={id} interrupted={isInterrupted(conv.data)} pendingPath={pendingPath} run={run} />
}
