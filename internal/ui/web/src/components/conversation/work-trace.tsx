import { CheckCircle, CircleDashed, CircleNotch, WarningCircle } from "@phosphor-icons/react"
import { useId, useState } from "react"

import type { MessageTrace, TodoItem, TraceStep } from "@/api/types"
import { AIMessageCopyButton } from "@/components/cone-labs/ai-elements/message"
import {
  Trace,
  TraceCollapsible,
  TraceCollapsibleContent,
  TraceCollapsibleTrigger,
  TraceDescription,
  TraceIcon,
  TraceLine,
  TraceTitle,
} from "@/components/cone-labs/trace"
import { ScrollRegion } from "@/components/scroll-region"
import { formatTook } from "@/lib/format"
import { cn } from "@/lib/utils"

const todoWord: Record<TodoItem["status"], string> = { done: "Done", active: "In progress", pending: "Not started" }

function TodoMark({ status }: { status: TodoItem["status"] }) {
  if (status === "done") return <CheckCircle className="size-4" aria-hidden />
  if (status === "active") return <CircleNotch className="size-4 motion-safe:animate-spin motion-reduce:animate-pulse" aria-hidden />
  return <CircleDashed className="size-4" aria-hidden />
}

/** A noun, then its muted number: the design system's label and meta. */
function Label({ title, meta }: { title: string; meta?: string }) {
  return (
    <>
      <TraceTitle>{title}</TraceTitle>
      {meta && <TraceDescription>{meta}</TraceDescription>}
    </>
  )
}

function TodoList({ id, items }: { id: string; items: TodoItem[] }) {
  return (
    <ul id={id} aria-label="Steps" className="mt-2 grid gap-2 rounded-xl border p-3 text-sm">
      {items.map((item, i) => (
        <li key={`${i}-${item.text}`} className={cn("flex items-start gap-3", item.status === "active" ? "text-foreground" : "text-muted-foreground")}>
          <TraceIcon className="h-5">
            <TodoMark status={item.status} />
          </TraceIcon>
          <span className="min-w-0 text-pretty">
            {item.text}
            <span className="sr-only"> ({todoWord[item.status]})</span>
          </span>
        </li>
      ))}
    </ul>
  )
}

function Terminal({ command, output }: { command?: string; output?: string }) {
  return (
    <div className="bg-muted/40 text-foreground/90 rounded-lg border font-mono text-xs">
      {command && (
        <div className="flex items-start gap-2 p-3 pe-2">
          <ScrollRegion label="Command" className="min-w-0 flex-1">
            <pre className="break-all whitespace-pre-wrap">
              <span className="text-muted-foreground select-none">$ </span>
              {command}
            </pre>
          </ScrollRegion>
          <AIMessageCopyButton value={command} tooltip="Copy command" />
        </div>
      )}
      {output && (
        <ScrollRegion label="Output" className={cn("text-muted-foreground max-h-48 overflow-y-auto p-3", command && "border-t")}>
          <pre className="break-words whitespace-pre-wrap">{output}</pre>
        </ScrollRegion>
      )}
    </div>
  )
}

function Step({ step }: { step: TraceStep }) {
  if (step.kind === "thought") {
    return (
      <TraceCollapsible>
        <TraceCollapsibleTrigger>
          <TraceLine status={step.running ? "running" : undefined}>
            <Label title="Thinking" meta={step.seconds ? formatTook(step.seconds) : undefined} />
          </TraceLine>
        </TraceCollapsibleTrigger>
        {step.text && (
          <TraceCollapsibleContent>
            <p className="text-sm whitespace-pre-line text-pretty">{step.text}</p>
          </TraceCollapsibleContent>
        )}
      </TraceCollapsible>
    )
  }
  return (
    <TraceCollapsible>
      <TraceCollapsibleTrigger>
        <TraceLine
          status={step.running ? "running" : step.failed ? "error" : undefined}
          statusIcon={step.failed && !step.running ? <WarningCircle aria-hidden /> : undefined}
        >
          <Label title={step.title || "Command"} meta={step.failed ? "Failed" : undefined} />
        </TraceLine>
      </TraceCollapsibleTrigger>
      {(step.command || step.output) && (
        <TraceCollapsibleContent>
          <Terminal command={step.command} output={step.output} />
        </TraceCollapsibleContent>
      )}
    </TraceCollapsible>
  )
}

/** The steps of one session, each folded until asked for; one that is still running shows as running. */
export function TraceSteps({ steps }: { steps: TraceStep[] }) {
  return (
    <div className="grid gap-2">
      {steps.map((step, i) => (
        <Step key={`${i}-${step.kind}`} step={step} />
      ))}
    </div>
  )
}

/** What the factory did before a reply: the work, its thinking, the commands it ran and its checklist. */
export function WorkTrace({ trace }: { trace: MessageTrace }) {
  const [open, setOpen] = useState(false)
  const [todoOpen, setTodoOpen] = useState(false)
  const todoId = useId()
  const steps = trace.steps ?? []
  const todo = trace.todo ?? []
  if (steps.length === 0 && todo.length === 0 && !trace.worked) return null

  const done = todo.filter((t) => t.status === "done").length
  const work = <Label title={trace.worked ? "Worked for" : "Worked"} meta={trace.worked ? formatTook(trace.worked) : undefined} />

  return (
    <Trace data-slot="work-trace">
      <TraceCollapsible open={open} onOpenChange={setOpen}>
        <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
          {steps.length > 0 ? (
            <TraceCollapsibleTrigger>
              <TraceLine>{work}</TraceLine>
            </TraceCollapsibleTrigger>
          ) : (
            <TraceLine>{work}</TraceLine>
          )}
          {todo.length > 0 && (
            <button
              type="button"
              aria-expanded={todoOpen}
              aria-controls={todoId}
              onClick={() => setTodoOpen((v) => !v)}
              className="text-muted-foreground hover:text-foreground flex items-center gap-2 rounded-md text-sm transition-colors"
            >
              <TraceIcon>
                <TodoMark status={done === todo.length ? "done" : "pending"} />
              </TraceIcon>
              <span>Steps</span>
              <span className="tabular-nums">
                {done}/{todo.length}
              </span>
            </button>
          )}
        </div>
        {todo.length > 0 && todoOpen && <TodoList id={todoId} items={todo} />}
        {steps.length > 0 && (
          <TraceCollapsibleContent>
            <TraceSteps steps={steps} />
          </TraceCollapsibleContent>
        )}
      </TraceCollapsible>
    </Trace>
  )
}
