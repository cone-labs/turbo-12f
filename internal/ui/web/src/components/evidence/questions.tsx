import { CheckCircle, ChatsCircle, HandPalm, MagicWand, Star } from "@phosphor-icons/react"
import { useState } from "react"
import { Link } from "react-router"

import type { QuestionEntry } from "@/api/types"
import { useAnchor, proofPath, useCapped } from "@/components/evidence/anchor"
import { Brief, EvidenceHeadline, MoreButton, NoMatch, ProofLink, Row, Rows, Section } from "@/components/evidence/frame"
import { questionGroup, questionsByUrgency, questionsHeadline, type QuestionGroup } from "@/components/evidence/summary"
import { Button } from "@/components/cone-labs/button"
import { EmptyState } from "@/components/empty-state"
import { StepLabel } from "@/components/step-name"
import { Chips, ClampText, SearchInput } from "@/components/ui-kit"
import { matches } from "@/lib/format"
import { conversationPath } from "@/lib/request-tabs"
import { cn } from "@/lib/utils"
import { Tip } from "@/components/cone-labs/tooltip"

const groupText: Record<QuestionGroup, string> = {
  open: "Waiting for your answer",
  "own-words": "Answered in your own words",
  answered: "Answered",
  decided: "Left to the factory",
}

function GroupIcon({ group }: { group: QuestionGroup }) {
  if (group === "open") return <HandPalm className="text-warning size-4" weight="fill" aria-label={groupText.open} />
  if (group === "decided") return <MagicWand className="text-muted-foreground size-4" aria-label={groupText.decided} />
  return <CheckCircle className="text-success size-4" weight="fill" aria-label={groupText[group]} />
}

function answerText(q: QuestionEntry): string {
  const chosen = q.options.filter((o) => o.chosen).map((o) => o.label)
  return chosen.length > 0 ? chosen.join("; ") : q.answer
}

function QuestionLine({ q, conversation }: { q: QuestionEntry; conversation: string }) {
  const group = questionGroup(q)
  const answer = answerText(q)
  return (
    <Row
      icon={<GroupIcon group={group} />}
      edge={group === "open" ? "needs-you" : undefined}
      trailing={
        group === "decided" ? <ProofLink to={conversationPath(conversation, "evidence/decisions")}>Decision</ProofLink> : <ProofLink to={proofPath(conversation, "questions", `q-${q.id}`)} />
      }
    >
      <Brief text={q.text} className="text-sm leading-snug font-medium" />
      {group === "open" ? (
        <p className="text-warning mt-1 text-xs">Waiting for your answer</p>
      ) : group === "decided" ? (
        <p className="text-muted-foreground mt-1 text-xs">Left to the factory. Its choice is in Decisions.</p>
      ) : (
        answer && <Brief text={answer} className="text-muted-foreground mt-1 text-sm" />
      )}
    </Row>
  )
}

function NoQuestions({ conversation }: { conversation: string }) {
  return (
    <EmptyState
      icon={ChatsCircle}
      title="No questions yet"
      description="Questions the factory asks you, and your answers, are kept here."
      action={
        <Button render={<Link to={conversationPath(conversation, "")} />} variant="outline">
          Open the conversation
        </Button>
      }
    />
  )
}

export function QuestionsSimple({ conversation, questions }: { conversation: string; questions: QuestionEntry[] }) {
  const head = questionsHeadline(questions)
  const ordered = questionsByUrgency(questions)
  const open = questions.some((q) => q.status === "open")
  const { visible, hidden, open: expanded, toggle } = useCapped(ordered, 5)
  if (questions.length === 0) return <NoQuestions conversation={conversation} />
  return (
    <div className="mx-auto max-w-4xl space-y-4">
      <EvidenceHeadline
        {...head}
        action={
          open && (
            <Button render={<Link to={conversationPath(conversation, "")} />} size="lg">
              Answer in the conversation
            </Button>
          )
        }
      />
      <Rows label="Questions">
        {visible.map(({ q }) => (
          <QuestionLine key={q.id} q={q} conversation={conversation} />
        ))}
      </Rows>
      <MoreButton hidden={hidden} open={expanded} noun={hidden === 1 ? "question" : "questions"} onClick={toggle} />
    </div>
  )
}

type StatusFilter = "all" | QuestionGroup

function QuestionProof({ q, n, active }: { q: QuestionEntry; n: number; active: boolean }) {
  const group = questionGroup(q)
  const custom = q.answer !== "" && !q.options.some((o) => o.chosen) && group !== "decided"
  return (
    <li id={`q-${q.id}`} className={cn("relative grid scroll-mt-4 gap-3 py-4 pe-5 ps-5", active && "bg-accent/50")}>
      {group === "open" && <span aria-hidden className="kerb absolute inset-y-0 inset-s-0 w-1" />}
      <div className="text-muted-foreground flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
        <span className="text-foreground font-medium tabular-nums">Question {n}</span>
        <StepLabel id={q.asker} className="text-xs" />
        {q.turn ? <span>Round {q.turn}</span> : null}
        {q.lane && <span className="font-mono">{q.lane}</span>}
        <span className="ms-auto inline-flex items-center gap-1.5">
          <GroupIcon group={group} />
          {groupText[group]}
        </span>
      </div>
      <ClampText text={q.text} title="Question" lines={4} className="text-sm leading-relaxed font-medium" />
      {q.why && <ClampText text={q.why} title="Why it was asked" lines={3} className="text-muted-foreground text-sm" />}
      {q.options.length > 0 && (
        <ul className="grid gap-1.5 @2xl/main:grid-cols-2" aria-label="Options">
          {q.options.map((o) => (
            <li
              key={o.label}
              aria-current={o.chosen ? "true" : undefined}
              className={cn("flex min-w-0 items-start gap-2 rounded-lg border px-3 py-2 text-sm", o.chosen ? "border-success/40 bg-success/5" : "text-muted-foreground border-dashed")}
            >
              {o.chosen ? <CheckCircle className="text-success mt-0.5 size-4 shrink-0" weight="fill" aria-hidden /> : <span aria-hidden className="border-muted-foreground/40 mt-0.5 size-4 shrink-0 rounded-full border" />}
              <span className="min-w-0 flex-1">
                <span className={cn("block break-words", o.chosen && "text-foreground font-medium")}>{o.label}</span>
                {o.description && <span className="text-muted-foreground block text-xs break-words">{o.description}</span>}
              </span>
              {o.recommended && (
                <Tip label="Suggested by the factory">
                  <span className="text-muted-foreground inline-flex shrink-0 items-center gap-1 text-xs">
                    <Star weight="fill" className="size-3" aria-hidden /> Suggested
                  </span>
                </Tip>
              )}
              {o.chosen && <span className="sr-only">Chosen</span>}
            </li>
          ))}
        </ul>
      )}
      {custom && (
        <div className="border-success/40 bg-success/5 rounded-lg border px-3 py-2">
          <p className="text-muted-foreground text-xs">{group === "own-words" ? "Your reply" : "Answer"}</p>
          <ClampText text={q.answer} title="Answer" lines={4} className="text-sm" />
        </div>
      )}
      {group === "decided" && (
        <p className="text-muted-foreground text-sm">
          The factory chose{q.recommended ? <>: <span className="text-foreground font-medium">{q.recommended}</span></> : "."} See Decisions for the reason.
        </p>
      )}
    </li>
  )
}

export function QuestionsDetailed({ conversation, questions }: { conversation: string; questions: QuestionEntry[] }) {
  const head = questionsHeadline(questions)
  const [text, setText] = useState("")
  const [status, setStatus] = useState<StatusFilter>("all")
  const active = useAnchor(true)
  const counts = { all: questions.length, open: 0, "own-words": 0, answered: 0, decided: 0 }
  for (const q of questions) counts[questionGroup(q)]++
  const rows = questions
    .map((q, i) => ({ q, n: i + 1 }))
    .filter(({ q }) => (status === "all" || questionGroup(q) === status) && matches(text, q.text, q.why ?? "", q.answer, ...q.options.map((o) => o.label)))
  const chips = [
    { value: "all", label: "All", count: counts.all },
    ...(["open", "own-words", "answered", "decided"] as const).filter((g) => counts[g] > 0).map((g) => ({ value: g, label: groupText[g], count: counts[g] })),
  ] satisfies { value: StatusFilter; label: string; count: number }[]
  if (questions.length === 0) return <NoQuestions conversation={conversation} />
  return (
    <div className="space-y-4">
      <EvidenceHeadline {...head} />
      <Section title="Every question" count={counts.all}>
        <div className="mb-3 flex flex-wrap items-center gap-3">
          <SearchInput value={text} onChange={setText} label="Search questions" placeholder="Search questions" className="w-full @2xl/main:w-72" />
          {chips.length > 2 && <Chips label="Question status" value={status} onChange={setStatus} options={chips} />}
        </div>
        {rows.length === 0 ? (
          <NoMatch
            noun="question"
            onClear={() => {
              setText("")
              setStatus("all")
            }}
          />
        ) : (
          <Rows label="Questions" className="divide-y">
            {rows.map(({ q, n }) => (
              <QuestionProof key={q.id} q={q} n={n} active={active === `q-${q.id}`} />
            ))}
          </Rows>
        )}
      </Section>
    </div>
  )
}
