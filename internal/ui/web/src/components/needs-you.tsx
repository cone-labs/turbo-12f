import { ChatCircleDots, Check, Hammer, HandWaving, PauseCircle } from "@phosphor-icons/react"
import { useId, useState, type ReactNode } from "react"
import { AnimatePresence, motion, useIsPresent, useReducedMotion } from "motion/react"

import { refreshLive, useLive } from "@/api/live"
import { useApprovals } from "@/api/observer"
import type { Approval, OpenFinding, QuestionEntry, QuestionsPage, ReqAccess, Task } from "@/api/types"
import { CommandApprovals } from "@/components/command-approvals"
import { Confirm } from "@/components/confirm"
import { ExplainChat } from "@/components/conversation/explain-chat"
import { TechnicalDetails } from "@/components/conversation/technical-details"
import { ReportProblemLink } from "@/components/feedback/feedback-dialog"
import { Button } from "@/components/cone-labs/button"
import { Badge } from "@/components/cone-labs/badge"
import { Label } from "@/components/cone-labs/label"
import { Textarea } from "@/components/cone-labs/textarea"
import { optionLetter } from "@/components/qa-history"
import { stateInfo, toneClasses } from "@/components/status"
import { STUCK, YOUR_OK } from "@/components/overview/stage"
import type { RunAction } from "@/lib/use-actions"
import { roleLabel } from "@/lib/roles"
import { spring } from "@/lib/motion"
import { cn } from "@/lib/utils"
import { StuckPart } from "@/components/conversation/stuck-part"
import { Tip } from "@/components/cone-labs/tooltip"

type Props = { id: string; lanes: Task[]; access: ReqAccess; working: boolean; pending: boolean; run: RunAction; paused: string; findings?: OpenFinding[] }

export function useNeeds(id: string, lanes: Task[]): { parts: Task[]; commands: Approval[] } {
  const rawPending = useApprovals().data?.pending
  return {
    parts: lanes.filter((l) => l.state === STUCK || l.state === YOUR_OK),
    commands: Array.isArray(rawPending) ? rawPending.filter((a) => a.request === id) : [],
  }
}

const questionsPath = (id: string) => `/api/c/${id}/questions`

export function useLaneQuestions(id: string, paused: boolean): QuestionEntry[] {
  const rows = useLive<QuestionsPage>(questionsPath(id), paused ? 0 : 5000).data?.questions
  return Array.isArray(rows) ? rows.filter((q) => Boolean(q.lane) && q.status === "open" && Array.isArray(q.options)) : []
}

export function laneQuestion(questions: QuestionEntry[], lane: string): QuestionEntry | undefined {
  return questions.filter((q) => q.lane === lane).at(-1)
}

function Hint({ children }: { children: string }) {
  return <p className="text-muted-foreground max-w-xs text-xs text-pretty">{children}</p>
}

function LaneQuestion({ id, lane, question, pending, run }: { id: string; lane: Task; question: QuestionEntry; pending: boolean; run: RunAction }) {
  const [picked, setPicked] = useState("")
  const [text, setText] = useState("")
  const [asking, setAsking] = useState(false)
  const fieldId = useId()
  const askPanelId = useId()
  const answer = text.trim() || picked
  const hasOptions = question.options.length > 0
  return (
    <div className="grid w-full min-w-0 gap-4">
      <div className="grid gap-2">
        <p className="text-sm leading-relaxed font-medium text-pretty break-words">{question.text}</p>
        {question.technical && <TechnicalDetails rawText={question.technical} />}
      </div>
      {hasOptions && (
        <div role="group" aria-label="Options" className="grid gap-2.5 sm:grid-cols-2">
          {question.options.map((option, i) => {
            const chosen = picked === option.label && !text.trim()
            return (
              <button
                key={`${i}-${option.label}`}
                type="button"
                disabled={pending}
                aria-pressed={chosen}
                onClick={() => {
                  setPicked(option.label)
                  setText("")
                }}
                className={cn(
                  "focus-visible:outline-ring flex items-start gap-2.5 rounded-xl border p-3 text-start transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 disabled:opacity-60",
                  chosen ? "border-foreground/60 bg-secondary" : "bg-muted/25 hover:bg-accent/60 hover:border-foreground/30",
                )}
              >
                <span className={cn("grid size-6 shrink-0 place-items-center rounded-md text-xs font-semibold", chosen ? "bg-foreground text-background" : "bg-muted text-muted-foreground")}>
                  {chosen ? <Check className="size-3.5" weight="bold" aria-hidden /> : optionLetter(i)}
                </span>
                <span className="grid min-w-0 flex-1 gap-1">
                  <span className="flex flex-wrap items-center gap-1.5">
                    <span className="text-sm font-semibold break-words">{option.label}</span>
                    {option.recommended && (
                      <Badge variant="secondary" className="text-xs">
                        Recommended
                      </Badge>
                    )}
                  </span>
                  {option.description && <small className="text-muted-foreground text-xs leading-relaxed text-pretty break-words">{option.description}</small>}
                </span>
              </button>
            )
          })}
        </div>
      )}
      <div className="grid gap-2">
        <Label htmlFor={fieldId} className="text-muted-foreground text-xs font-medium">
          {hasOptions ? "Or answer in your own words" : "Your answer"}
        </Label>
        <Textarea id={fieldId} value={text} onChange={(e) => setText(e.target.value)} rows={3} disabled={pending} />
      </div>
      <div className="flex flex-wrap items-center gap-2">
        <Button
          size="sm"
          disabled={pending || !answer}
          onClick={() =>
            void run(
              `/api/c/${id}/build`,
              { text: answer, lane: question.lane ?? lane.lane },
              "Answer sent. The factory is going on.",
            ).then((ok) => {
              if (ok) {
                setPicked("")
                setText("")
                refreshLive(questionsPath(id))
              }
            })
          }
        >
          <Hammer aria-hidden /> Send answer and go on
        </Button>
        <Button size="sm" variant="ghost" aria-expanded={asking} aria-controls={askPanelId} onClick={() => setAsking((v) => !v)}>
          <ChatCircleDots aria-hidden /> Ask why
        </Button>
        <ReportProblemLink detail={`${lane.title}: ${question.text}`} className="text-muted-foreground ms-auto" />
      </div>
      <div id={askPanelId} hidden={!asking}>
        {asking && <ExplainChat id={id} lane={lane.lane} laneTitle={lane.title} />}
      </div>
    </div>
  )
}

function Actions({ id, lane, question, access, pending, run }: Omit<Props, "lanes" | "findings"> & { lane: Task; question?: QuestionEntry }) {
  if (question) return <LaneQuestion key={question.id} id={id} lane={lane} question={question} pending={pending} run={run} />
  if (!access.acceptor) return <Hint>{`Your role (${roleLabel(access.role)}) can't give this OK. Ask an admin for Developer.`}</Hint>
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Confirm
        trigger={
          <Button variant="outline" size="sm" disabled={pending}>
            Send back
          </Button>
        }
        title={`Send back “${lane.title}”`}
        description="This part goes back for another try with your note."
        confirmLabel="Send back"
        field={{ label: "What should change?" }}
        onConfirm={(note) => run(`/api/c/${id}/approve`, { lane: lane.lane, sendBack: note }, "Sent back with your note. Press Build it to continue.")}
      />
      <Button size="sm" disabled={pending} onClick={() => void run(`/api/c/${id}/approve`, { lane: lane.lane }, "Approved. Press Build it to continue.")}>
        Approve
      </Button>
    </div>
  )
}

// Rows fade in when a need arrives while the page is open (AnimatePresence `initial={false}` skips the first render, so a
// page load does not fade) and leave through Motion: opacity runs on the compositor while CSS closes the gap: grid rows
// 1fr -> 0fr plus padding and margin. Layout still changes each frame, but no JS runs per frame while the page
// re-renders the new data.
function CollapseOut({ as = "div", className, shellClassName, children }: { as?: "div" | "li"; className?: string; shellClassName?: string; children: ReactNode }) {
  const reduce = useReducedMotion() ?? false
  const present = useIsPresent()
  const leaving = !present && !reduce
  const enter = { opacity: 0 }
  const settle = { opacity: 1, transition: spring("effects-default", reduce) }
  const exit = { opacity: 0, transition: spring("effects-fast") }
  const shell = cn(
    "grid grid-rows-[1fr] transition-[grid-template-rows,padding,margin] spring-effects-fast",
    shellClassName,
    leaving && "grid-rows-[0fr] py-0! mb-0!",
  )
  const body = <div className={cn("min-h-0", leaving && "overflow-hidden", className)}>{children}</div>
  // A leaving row shows a resolved need: keep it out of the tab order, pointer hits and the accessibility tree.
  const inert = !present || undefined
  return as === "li" ? (
    <motion.li className={shell} initial={enter} animate={settle} exit={exit} inert={inert}>
      {body}
    </motion.li>
  ) : (
    <motion.div className={shell} initial={enter} animate={settle} exit={exit} inert={inert}>
      {body}
    </motion.div>
  )
}

function PartNeed({ lane, findings = [], ...props }: Omit<Props, "lanes"> & { lane: Task }) {
  const questions = useLaneQuestions(props.id, props.paused !== "")
  const paused = props.paused !== ""
  const question = lane.state === STUCK && props.access.run && lane.resumable ? laneQuestion(questions, lane.lane) : undefined
  const info = paused ? { tone: "neutral" as const, icon: PauseCircle } : stateInfo(question ? YOUR_OK : lane.state)
  const asking = question !== undefined
  if (lane.state === STUCK && !asking)
    return (
      <CollapseOut as="li">
        <StuckPart {...props} lane={lane} findings={findings} />
      </CollapseOut>
    )
  return (
    <CollapseOut as="li" className={cn(asking ? "grid gap-3" : "flex flex-wrap items-start justify-between gap-x-6 gap-y-3")}>
      <div className="flex min-w-0 flex-1 basis-64 items-start gap-3">
        <span className={cn("mt-0.5 grid size-8 shrink-0 place-items-center rounded-full", toneClasses[info.tone].chip)}>
          <info.icon className="size-4.5" weight="bold" aria-hidden />
        </span>
        <div className="min-w-0">
          <Tip label={lane.title}>
            <p className="line-clamp-2 text-sm leading-snug font-medium break-words">{lane.title}</p>
          </Tip>
          <p className={cn("text-xs font-medium", toneClasses[info.tone].text)}>{asking ? "Waiting for your answer" : paused ? "Paused" : lane.state}</p>
          {lane.reason && !asking && (
            <Tip label={lane.reason}>
              <p className="text-muted-foreground mt-1 line-clamp-2 text-xs break-words">{lane.reason}</p>
            </Tip>
          )}
        </div>
      </div>
      <div className="min-w-0">
        <Actions {...props} lane={lane} question={question} />
      </div>
    </CollapseOut>
  )
}

export function PartNeeds({ parts, ...props }: Omit<Props, "lanes"> & { parts: Task[] }) {
  return (
    <AnimatePresence initial={false}>
      {parts.map((lane) => (
        <PartNeed key={lane.lane} lane={lane} {...props} />
      ))}
    </AnimatePresence>
  )
}

export function NeedsFrame({ label, danger = false, quiet = false, children }: { label: string; danger?: boolean; quiet?: boolean; children: ReactNode }) {
  return (
    <section aria-label={label} className="bg-card relative overflow-hidden rounded-xl border shadow-xs">
      {!quiet && <span aria-hidden className={cn("absolute inset-y-0 inset-s-0 w-1", danger ? "kerb-danger" : "kerb")} />}
      <div className="grid min-w-0 gap-4 py-4 pe-4 ps-5 @3xl/main:p-5 @3xl/main:ps-7">{children}</div>
    </section>
  )
}

export function NeedsYou(props: Props) {
  const { parts, commands } = useNeeds(props.id, props.lanes)
  const questions = useLaneQuestions(props.id, props.paused !== "")
  const failing = props.paused === "" && parts.some((p) => p.state === STUCK && !laneQuestion(questions, p.lane))
  const label = props.paused ? "Paused" : "We need you"
  const total = commands.length + parts.length
  return (
    <AnimatePresence initial={false}>
      {(parts.length > 0 || commands.length > 0) && (
        <CollapseOut key="needs-you" shellClassName="mb-4">
          <NeedsFrame label={label} danger={failing} quiet={props.paused !== ""}>
            <div className="grid gap-1.5">
              <h2 className="flex items-center gap-2 text-base font-medium text-balance">
                {props.paused ? <PauseCircle className="size-5" aria-hidden /> : <HandWaving className="size-5" aria-hidden />}
                <span>{label}</span>
                {total > 1 && <span className="text-muted-foreground text-xs font-normal tabular-nums">{total}</span>}
              </h2>
              {props.paused && <p className="text-muted-foreground max-w-[65ch] text-sm leading-relaxed text-pretty">{props.paused}</p>}
            </div>
            {/* Always mounted, hidden while empty: its AnimatePresence must already be there when a part arrives next to commands, or the part skips its fade. */}
            <ul className="min-w-0 divide-y empty:hidden [&>li]:py-4 [&>li:first-child]:pt-0 [&>li:last-child]:pb-0">
              <PartNeeds {...props} parts={parts} />
            </ul>
            {commands.length > 0 && (
              <section aria-labelledby="needs-you-commands" className={cn("grid min-w-0 gap-3", parts.length > 0 && "border-t pt-4")}>
                <h3 id="needs-you-commands" className="text-muted-foreground flex items-center gap-2 text-xs font-medium">
                  <span>Commands waiting for an OK</span>
                  {commands.length > 1 && <span className="tabular-nums">{commands.length}</span>}
                </h3>
                <CommandApprovals items={commands} compact />
              </section>
            )}
          </NeedsFrame>
        </CollapseOut>
      )}
    </AnimatePresence>
  )
}
