import { cleanup, render, screen, within } from "@testing-library/react"
import { afterEach, expect, test } from "vite-plus/test"

import type { ConversationPlan, PlanChoice } from "@/api/types"
import { PlanOverview } from "@/components/plan-overview"

afterEach(cleanup)

const plan = (choices: PlanChoice[]): ConversationPlan => ({ title: "Tap game", summary: "A small game.", scope: [], steps: [], risks: [], assumptions: [], acceptance: [], choices })

const chose: PlanChoice = {
  key: "core_journey",
  label: "Core journey",
  summary: "A person plays the tap game",
  basis: "chose",
  chose: "A grid of squares lights up",
  others: [{ label: "Word puzzle", tradeoff: "Calm, but needs reading" }],
  product: true,
}
const said: PlanChoice = { key: "look", label: "How it looks", summary: "Bright and bold", basis: "said", product: true }
const defaulted: PlanChoice = { key: "pages", label: "Pages and what each shows", summary: "Home and scores", basis: "defaulted", product: true }

test("each choice says how it was made, in plain words", () => {
  render(<PlanOverview plan={plan([chose, said, defaulted])} />)
  expect(screen.getByText("Chose: A grid of squares lights up (other options: Word puzzle - Calm, but needs reading)")).toBeTruthy()
  expect(screen.getByText("Said: in your own words")).toBeTruthy()
  expect(screen.getAllByText("Defaulted: nobody weighed this")).toHaveLength(1)
})

test("defaulted product-defining choices are listed in a visible block", () => {
  render(<PlanOverview plan={plan([chose, defaulted])} />)
  const block = screen.getByRole("region", { name: "Nobody weighed these" })
  expect(within(block).getByText(/Home and scores/)).toBeTruthy()
  expect(within(block).queryByText(/tap game/)).toBeNull()
})

test("a defaulted choice that does not shape the product is not flagged in the block", () => {
  render(<PlanOverview plan={plan([{ ...defaulted, key: "users", label: "Users", product: false }])} />)
  expect(screen.queryByRole("region", { name: "Nobody weighed these" })).toBeNull()
})

test("a plan without recorded choices shows no choices section", () => {
  render(<PlanOverview plan={plan([])} />)
  expect(screen.queryByText("How each choice was made")).toBeNull()
  expect(screen.queryByRole("region", { name: "Nobody weighed these" })).toBeNull()
})
