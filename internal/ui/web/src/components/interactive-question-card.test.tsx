import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, expect, test, vi } from "vite-plus/test"

import type { ContextMode, ContextQuestion } from "@/api/types"
import { InteractiveQuestionCard } from "@/components/interactive-question-card"

afterEach(cleanup)

const journey: ContextQuestion = {
  must_have: "core_journey",
  text: "What is the main thing a person does here?",
  kind: "single_choice",
  recommended: "A grid of squares lights up and you tap each one",
  options: [
    { label: "Quick game", value: "A grid of squares lights up and you tap each one", tradeoff: "Instant to learn, but over in a minute", recommended: true },
    { label: "Word puzzle", value: "A five-letter word to guess in six tries", tradeoff: "Calm and replayable, but it needs reading" },
    { label: "Streak tracker", value: "A daily checklist that counts your streak", tradeoff: "Useful every day, but nothing to play" },
  ],
}

const pages: ContextQuestion = {
  must_have: "pages",
  text: "Which pages should it have?",
  kind: "multi_select",
  recommended: "Home; Scores",
  options: [
    { label: "Home", value: "Home", tradeoff: "Simple, but nowhere to see scores", recommended: true },
    { label: "Scores", value: "Scores", tradeoff: "Shows progress, but one more page to keep" },
    { label: "Help", value: "Help", tradeoff: "Explains the rules, but adds reading" },
  ],
}

const users: ContextQuestion = { must_have: "users", text: "Who uses it?", kind: "single_choice", recommended: "Just me", options: [{ label: "Just me", value: "Just me", recommended: true }, { label: "My family", value: "My family" }] }

function setup(questions: ContextQuestion[], mode: ContextMode = "daily", hasSuggestions = true) {
  const submitted = vi.fn()
  const accepted = vi.fn()
  const decide = vi.fn()
  render(<InteractiveQuestionCard questions={questions} canDecide={false} hasSuggestions={hasSuggestions} disabled={false} sending={false} mode={mode} onSubmitAnswer={submitted} onDecideForMe={decide} onAcceptAll={accepted} />)
  return { submitted, accepted, decide }
}

test("a product-defining question in daily mode offers Help me choose instead of Not sure", () => {
  setup([journey])
  expect(screen.getByRole("button", { name: /Help me choose/ })).toBeTruthy()
  expect(screen.queryByRole("button", { name: /Not sure/ })).toBeNull()
})

test("Help me choose asks for an explanation without picking anything", () => {
  const { submitted } = setup([journey])
  fireEvent.click(screen.getByRole("button", { name: /Help me choose/ }))
  expect(submitted).toHaveBeenCalledWith(`1. ${journey.text}\nAnswer: Help me choose`)
})

test("Help me choose keeps the answers already given in the round", () => {
  const { submitted } = setup([users, journey])
  fireEvent.click(screen.getByRole("button", { name: /My family/ }))
  fireEvent.click(screen.getByRole("button", { name: /Help me choose/ }))
  expect(submitted).toHaveBeenCalledWith(`1. ${users.text}\nAnswer: My family\n\n2. ${journey.text}\nAnswer: Help me choose`)
})

test("a question that does not shape the product keeps Not sure, and it sends a plain hand-back", () => {
  const { submitted } = setup([users])
  expect(screen.queryByRole("button", { name: /Help me choose/ })).toBeNull()
  fireEvent.click(screen.getByRole("button", { name: /Not sure/ }))
  expect(submitted).toHaveBeenCalledWith(`1. ${users.text}\nAnswer: Not sure - pick best default`)
})

test("technical and business mode keep Not sure on a product-defining question", () => {
  for (const mode of ["technical", "business"] as const) {
    cleanup()
    setup([journey], mode)
    expect(screen.getByRole("button", { name: /Not sure/ })).toBeTruthy()
    expect(screen.queryByRole("button", { name: /Help me choose/ })).toBeNull()
  }
})

test("each option shows what the person gains and gives up", () => {
  setup([journey])
  expect(screen.getByText("Instant to learn, but over in a minute")).toBeTruthy()
  expect(screen.getByText("Useful every day, but nothing to play")).toBeTruthy()
})

test("picking an option sends that option's own text", () => {
  const { submitted } = setup([journey])
  fireEvent.click(screen.getByRole("button", { name: /Word puzzle/ }))
  expect(submitted).toHaveBeenCalledWith(`1. ${journey.text}\nAnswer: A five-letter word to guess in six tries`)
})

test("a product-defining multi-select starts with nothing picked, so sending needs a deliberate pick", () => {
  setup([pages])
  expect(screen.queryAllByRole("button", { pressed: true })).toHaveLength(0)
  expect(screen.getByRole("button", { name: "Send answer" }).hasAttribute("disabled")).toBe(true)
})

test("another multi-select keeps its recommended options picked", () => {
  setup([{ ...pages, must_have: "out_of_scope" }])
  expect(screen.getAllByRole("button", { pressed: true }).length).toBe(1)
})

test("Accept all suggestions in daily mode answers only the questions that do not shape the product", () => {
  const { accepted } = setup([users, journey, pages])
  fireEvent.click(screen.getByRole("button", { name: /Accept all suggestions/ }))
  expect(accepted).toHaveBeenCalledWith(`1. ${users.text}\nAnswer: Accept all suggestions`)
})

test("Accept all suggestions is not offered when only product-defining questions have suggestions", () => {
  setup([journey, pages])
  expect(screen.queryByRole("button", { name: /Accept all suggestions/ })).toBeNull()
})

test("Accept all suggestions in technical mode is a plain yes", () => {
  const { accepted } = setup([users, journey], "technical")
  fireEvent.click(screen.getByRole("button", { name: /Accept all suggestions/ }))
  expect(accepted).toHaveBeenCalledWith("yes")
})
