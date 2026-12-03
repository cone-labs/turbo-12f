import { expect, test } from "vite-plus/test"

import { classifyError } from "@/lib/error-guidance"

test("classifyError classifies project gate and bootstrap errors with actionable steps", () => {
  const g = classifyError("project gate did not pass (unit): unit exited 1: assertion failed", { phase: "confirm" })
  expect(g.category).toBe("project-gate")
  expect(g.title).toContain("Project setup")
  expect(g.steps.length).toBeGreaterThanOrEqual(2)
  expect(g.canRetry).toBe(true)
})

test("classifyError classifies AI provider errors differently for operators vs members", () => {
  const op = classifyError("agy session ended failed: quota exceeded", { isOperator: true })
  expect(op.category).toBe("ai-provider")
  expect(op.suggestedLink).toEqual({ label: "Open Connections", to: "/connections" })

  const member = classifyError("agy session ended failed: quota exceeded", { isOperator: false })
  expect(member.category).toBe("ai-provider")
  expect(member.suggestedLink).toBeUndefined()
  expect(member.steps[0]).toMatch(/Operator/i)
})

test("classifyError classifies container runtime, github, network, auth, csrf, conflict, timeout, and fallback errors", () => {
  expect(classifyError("colima daemon is not running").category).toBe("container-runtime")
  expect(classifyError("gh auth token missing for GitHub").category).toBe("github")
  expect(classifyError("GitHub Actions job ended with failure").category).toBe("cloud-worker")
  expect(
    classifyError(
      'GitHub Actions worker job failed at step "Build factory binaries" (https://github.com/cone-labs/turbo-12f/actions/runs/46132321500)',
      { isOperator: true },
    ).category,
  ).toBe("cloud-worker")
  expect(classifyError("The factory could not be reached.", { status: 0 }).category).toBe("network")
  expect(classifyError("sign in", { status: 401 }).suggestedLink?.to).toBe("/signin")
  expect(classifyError("this page is out of date; reload it", { status: 403 }).canReload).toBe(true)
  expect(classifyError("not found", { status: 404 }).suggestedLink?.to).toBe("/")
  expect(classifyError("the factory is still working on the last action", { status: 409 }).category).toBe("busy")
  expect(classifyError("timed out waiting", { status: 504 }).category).toBe("timeout")

  const unknown = classifyError("unexpected glitch", { phase: "build" })
  expect(unknown.category).toBe("unknown")
  expect(unknown.title).toBe("The build stopped with an error")
  expect(unknown.canRetry).toBe(true)
})

test("a bare exit status explains what happened and gives plain user next steps without pointing to Technical details", () => {
  const ask = classifyError("exit status 1", { phase: "ask" })
  expect(ask.category).toBe("run-stopped")
  expect(ask.title).toBe("Your message could not be processed")
  expect(ask.summary).toBe("The run stopped before it finished.")
  expect(ask.steps.join(" ")).not.toMatch(/Technical details/i)
  expect(ask.steps[0]).toMatch(/Retry your last message/i)

  const confirm = classifyError("exit status 2", { phase: "confirm" })
  expect(confirm.category).toBe("run-stopped")
  expect(confirm.title).toBe("Setup and confirmation could not finish")
  expect(confirm.summary).toBe("The run stopped before it finished.")
  expect(confirm.steps.join(" ")).not.toMatch(/Technical details/i)
  expect(confirm.steps[0]).toMatch(/Retry setup and confirmation/i)
})

test("user-facing next steps never instruct users to open Technical details", () => {
  const samples = [
    classifyError("exit status 1", { phase: "ask" }),
    classifyError("project gate did not pass", { phase: "confirm" }),
    classifyError("colima daemon is not running", { phase: "build" }),
    classifyError("GitHub Actions worker job failed", { phase: "build" }),
    classifyError("port 5173 is busy", { phase: "preview" }),
    classifyError("timed out waiting", { status: 504, phase: "ask" }),
    classifyError("unexpected glitch", { phase: "ask" }),
  ]
  for (const g of samples) {
    expect(g.steps.join(" ")).not.toMatch(/Technical details/i)
  }
})

test("a bare exit status with no captured output does not tell the user to read nonexistent output", () => {
  const g = classifyError("exit status 1", { phase: "ask", hasDetails: false })
  expect(g.category).toBe("run-stopped")
  expect(g.steps[0]).toMatch(/No command output was captured/i)
  expect(g.steps.join(" ")).not.toMatch(/Open Technical details/i)
})

test("a preview failure shows its own message and can be retried", () => {
  const other = classifyError("port 5173 is busy", { phase: "preview" })
  expect(other.category).toBe("preview")
  expect(other.summary).toBe("port 5173 is busy")
  expect(other.canRetry).toBe(true)
})
