import { Question } from "@phosphor-icons/react"
import { cleanup, render, screen } from "@testing-library/react"
import { afterEach, expect, test } from "vite-plus/test"

import { EmptyState } from "@/components/empty-state"

afterEach(cleanup)

const props = { icon: Question, title: "No questions yet", description: "They are kept here.", action: <button type="button">Open the conversation</button> }

test("a page empty state says what is missing, what will appear and offers the next step under a heading", () => {
  render(<EmptyState {...props} />)
  expect(screen.getByRole("heading", { level: 2, name: "No questions yet" })).toBeTruthy()
  expect(screen.getByText("They are kept here.")).toBeTruthy()
  expect(screen.getByRole("button", { name: "Open the conversation" })).toBeTruthy()
})

test("a card empty state keeps the same content one heading level down", () => {
  render(<EmptyState {...props} variant="card" />)
  expect(screen.getByRole("heading", { level: 3, name: "No questions yet" })).toBeTruthy()
  expect(screen.getByText("They are kept here.")).toBeTruthy()
  expect(screen.getByRole("button", { name: "Open the conversation" })).toBeTruthy()
})

test("a standalone page can make its empty state the page heading", () => {
  render(<EmptyState {...props} level={1} />)
  expect(screen.getByRole("heading", { level: 1, name: "No questions yet" })).toBeTruthy()
})

test("an inline empty state is one line with the title and the action, and no heading", () => {
  render(<EmptyState {...props} variant="inline" />)
  expect(screen.getByText("No questions yet")).toBeTruthy()
  expect(screen.getByRole("button", { name: "Open the conversation" })).toBeTruthy()
  expect(screen.queryByRole("heading")).toBeNull()
  expect(screen.queryByText("They are kept here.")).toBeNull()
})
