import { expect, test } from "vite-plus/test"

import type { OpenFinding } from "@/api/types"
import { blockerDiagnostics, findingsFromReason, groupFindings, plainBlocker, technicalText } from "@/components/conversation/blocker"

const shot = (screen: string, viewport: string, after = "the page opens"): OpenFinding => ({
  lane: "t4",
  laneTitle: "Telemetry drawer",
  role: "qc",
  step: "qa",
  severity: "blocking",
  rule: "qc-ui-capture",
  message: `shots of ${screen} at ${viewport} after "${after}" were still not byte-identical after 5 s: the page is not deterministic`,
})

test("the same screen and step on three viewports is one row with three viewport chips", () => {
  const groups = groupFindings([shot("office", "375x812"), shot("office", "768x1024"), shot("office", "1440x900"), shot("office", "375x812")])
  expect(groups).toHaveLength(1)
  expect(groups[0]).toMatchObject({ screen: "office", after: "the page opens", rule: "qc-ui-capture", step: "qa", viewports: ["375x812", "768x1024", "1440x900"] })
  expect(groups[0]!.message).toContain("at 375x812, 768x1024, 1440x900 after")
})

test("another screen or another step is its own row", () => {
  const groups = groupFindings([shot("office", "375x812"), shot("drawer", "375x812"), shot("office", "375x812", "the drawer opens")])
  expect(groups.map((g) => [g.screen, g.after])).toEqual([
    ["office", "the page opens"],
    ["drawer", "the page opens"],
    ["office", "the drawer opens"],
  ])
})

test("a finding with a rule and a place keeps both and is not merged into a different message", () => {
  const groups = groupFindings([
    { lane: "t1", laneTitle: "A", role: "qc", step: "lint", severity: "blocking", rule: "no-unused", path: "src/a.ts", line: 7, message: "unused import" },
    { lane: "t1", laneTitle: "A", role: "qc", step: "lint", severity: "blocking", rule: "no-unused", path: "src/b.ts", line: 2, message: "unused variable" },
  ])
  expect(groups).toHaveLength(2)
  expect(groups[0]).toMatchObject({ path: "src/a.ts", line: 7, viewports: [] })
})

test("the lines of a reason become findings without the list marker or severity tag", () => {
  const found = findingsFromReason("- [blocking] first problem\n- [should-fix] second\n\n  plain third", "t1", "A")
  expect(found.map((f) => f.message)).toEqual(["first problem", "second", "plain third"])
})

test("unstable shots are explained in plain what, why, and nextAction without internal screen slugs", () => {
  const plain = plainBlocker("Drawer", groupFindings([shot("telemetry-drawer", "375x812")]), "")
  expect(plain.what).toBe("“Drawer” could not finish its visual check.")
  expect(plain.why).toMatch(/Telemetry drawer screen kept changing/i)
  expect(`${plain.what} ${plain.why} ${plain.nextAction}`).not.toMatch(/telemetry-drawer|qc-ui-capture|byte-identical/i)
  expect(plain.suggestedNote).toMatch(/pause animations and freeze live updates/)
})

test("an unstable capture does not hide another blocking check or offer a visual-only retry", () => {
  const capture = shot("pickup", "390x844")
  const safety = { ...capture, screen: undefined, rule: "red-team", step: "security", message: "An unsafe dependency was found" }
  const reason = `- [blocking] ${capture.message}\n- [blocking] ${safety.message}`
  for (const findings of [[capture, safety], [safety, capture], []]) {
    const { groups } = blockerDiagnostics(findings, reason, "t4", "Pickup")
    const plain = plainBlocker("Pickup", groups, reason)
    expect(plain.what).toContain("safety check")
    expect(plain.why).toContain("kept changing")
    expect(plain.nextAction).toContain("fix the safety issue")
    expect(plain.suggestedNote).toBeUndefined()
  }
})

test("a part with only a raw reason returns plain what, why, and nextAction without quoting raw logs", () => {
  const raw = "- [blocking] something very long and technical".repeat(5)
  const plain = plainBlocker("Drawer", groupFindings(findingsFromReason(raw, "t1", "Drawer")), raw)
  expect(plain.what).toBe("“Drawer” stopped before finishing.")
  expect(plain.why).toBeTruthy()
  expect(plain.nextAction).toBeTruthy()
  expect(`${plain.what} ${plain.why} ${plain.nextAction}`).not.toContain("something very long")
})

test.each([
  ["qa", "e2e tests failed", "tests", /what should happen instead/],
  ["static", "TS2352 at src/shop.ts", "code check", /correct the issue/],
  ["qc", "build failed", "built for testing", /check that the app starts/],
  ["red-team", "An unsafe dependency was found", "safety check", /fix the safety issue/],
  ["code-review", "changes requested", "review", /what the reviewer found/],
  ["merge-policy", "not approved", "test site", /find out what needs to change/],
])("translates a %s blocker without quoting the diagnosis", (step, message, what, action) => {
  const plain = plainBlocker("Pickup", groupFindings([{ ...shot("pickup", "390x844"), rule: "", step, message }]), "")
  expect(plain.what).toContain(what)
  expect(plain.nextAction).toMatch(action)
  expect(`${plain.what} ${plain.why} ${plain.nextAction}`).not.toContain(message)
})

test("unmatched diagnostic lines retain indentation while structured viewport output is shown once", () => {
  const findings = ["375x812", "768x1024", "1440x900"].map((v) => shot("telemetry-drawer", v))
  const log = "Worker exited unexpectedly\n    retry budget exhausted"
  const raw = `${findings.map((f) => `- [blocking] ${f.message}`).join("\n")}\n${log}`
  const structured = blockerDiagnostics(findings, raw, "t4", "Telemetry drawer")
  expect(structured.groups).toHaveLength(1)
  expect(structured.otherNotes).toBe(log)
  const onlyRaw = blockerDiagnostics([], log, "t4", "Telemetry drawer")
  expect(onlyRaw.groups).toEqual([])
  expect(onlyRaw.otherNotes).toBe(log)
})

test("the copied text names the part, the reason and every row once", () => {
  const text = technicalText("Telemetry drawer", "t4", groupFindings([shot("office", "375x812"), shot("office", "768x1024")]), "qa blocked 3 times")
  expect(text.split("\n")[0]).toBe("Part: Telemetry drawer (t4)")
  expect(text).toContain("Reason: qa blocked 3 times")
  expect(text).toContain('1. screen=office viewports=375x812,768x1024 step="the page opens" check=qa rule=qc-ui-capture')
  expect(text.match(/^\d+\. /gm)).toHaveLength(1)
})
