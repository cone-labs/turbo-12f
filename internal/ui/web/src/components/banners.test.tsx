import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { MemoryRouter } from "react-router"
import { afterEach, expect, test } from "vite-plus/test"

import { FailedBanner } from "@/components/banners"

afterEach(() => {
  cleanup()
})

test("FailedBanner renders What happened, Why it happened, What you can do right now, and collapses Technical details", () => {
  render(
    <MemoryRouter>
      <FailedBanner
        failed="exit status 1"
        phase="confirm"
        details={["Worker started: confirm (run 12)", "project-gate: FAIL TestCheckout"]}
      />
    </MemoryRouter>,
  )

  expect(screen.getByText("What happened")).toBeTruthy()
  expect(screen.getByText("Why it happened")).toBeTruthy()
  expect(screen.getByText("What you can do right now")).toBeTruthy()
  expect(screen.getByText("Setup and confirmation could not finish.")).toBeTruthy()
  expect(screen.getByText("The factory stopped unexpectedly before finishing this step.")).toBeTruthy()
  expect(screen.getByText(/Retry setup and confirmation/i)).toBeTruthy()
  expect(screen.queryByText(/project-gate: FAIL TestCheckout/)).toBeNull()

  fireEvent.click(screen.getByRole("button", { name: /Technical details/i }))
  const region = screen.getByRole("region", { name: "Technical error details" })
  expect(region.getAttribute("tabindex")).toBe("0")
  expect(region.querySelector("code")?.textContent).toContain("project-gate: FAIL TestCheckout")
  expect(screen.getByRole("button", { name: /^Copy$/i })).toBeTruthy()
})

test("FailedBanner keeps zero-output diagnostic note inside Technical details and plain copy in the user tier", () => {
  render(
    <MemoryRouter>
      <FailedBanner failed="exit status 1" phase="ask" details={[]} />
    </MemoryRouter>,
  )

  expect(screen.queryByText(/No command output was captured/i)).toBeNull()
  expect(screen.getByText(/Retry your last message/i)).toBeTruthy()
  fireEvent.click(screen.getByRole("button", { name: /Technical details/i }))
  const region = screen.getByRole("region", { name: "Technical error details" })
  expect(region.textContent).toContain("No command output was captured before the process exited.")
})

test("FailedBanner tails large captured logs cleanly to 40 lines", () => {
  const lines = Array.from({ length: 80 }, (_, i) => `log-line-${i + 1}`)
  render(
    <MemoryRouter>
      <FailedBanner failed="exit status 1" phase="build" details={lines} />
    </MemoryRouter>,
  )

  fireEvent.click(screen.getByRole("button", { name: /Technical details/i }))
  const text = screen.getByRole("region", { name: "Technical error details" }).textContent ?? ""
  expect(text).not.toContain("log-line-1\n")
  expect(text).toContain("log-line-41")
  expect(text).toContain("log-line-80")
})

test("FailedBanner disambiguates region label with lead and preserves log indentation", () => {
  render(
    <MemoryRouter>
      <FailedBanner
        failed="exit status 1"
        lead="The build stopped with an error"
        phase="build"
        details={["FAIL TestCheckout", "    expected 200, got 500"]}
      />
    </MemoryRouter>,
  )

  fireEvent.click(screen.getByRole("button", { name: /Technical details/i }))
  const region = screen.getByRole("region", { name: "The build stopped with an error — technical error details" })
  expect(region.querySelector("code")?.textContent).toContain("    expected 200, got 500")
})
