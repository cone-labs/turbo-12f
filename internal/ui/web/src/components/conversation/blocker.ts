import type { OpenFinding } from "@/api/types"
import { stepLabel } from "@/lib/steps"

/** One row of a blocker's technical details: the same finding on several viewports is one row with a chip per viewport. */
export type FindingGroup = {
  key: string
  lane: string
  laneTitle: string
  step: string
  rule: string
  screen: string
  after: string
  viewports: string[]
  message: string
  path: string
  line: number
}

const shot = /shots? of (\S+) at (\d{2,5}x\d{2,5})(?: after "([^"]*)")?/
const viewportToken = /\b\d{2,5}x\d{2,5}\b/
const afterStep = /after "([^"]*)"/

const unstableShot = /not byte-identical|not deterministic/i

export const isUnstableShot = (g: Pick<FindingGroup, "rule" | "message">) =>
  (g.rule === "qc-ui-capture" || (g.rule === "" && shot.test(g.message))) && unstableShot.test(g.message)

function readFinding(f: OpenFinding) {
  const m = shot.exec(f.message)
  const viewport = m?.[2] ?? viewportToken.exec(f.message)?.[0] ?? ""
  return {
    screen: f.screen || m?.[1] || "",
    viewport,
    after: m?.[3] ?? afterStep.exec(f.message)?.[1] ?? "",
  }
}

export function groupFindings(findings: OpenFinding[]): FindingGroup[] {
  const groups = new Map<string, FindingGroup>()
  for (const f of findings) {
    const { screen, viewport, after } = readFinding(f)
    const step = f.step || f.role
    const rule = f.rule ?? ""
    const shape = viewport ? f.message.replace(viewport, "{viewport}") : f.message
    const key = [f.lane, step, rule, screen, after, f.path, f.line, shape].join("\u0000")
    const seen = groups.get(key)
    if (seen) {
      if (viewport && !seen.viewports.includes(viewport)) seen.viewports.push(viewport)
      continue
    }
    groups.set(key, { key, lane: f.lane, laneTitle: f.laneTitle, step, rule, screen, after, viewports: viewport ? [viewport] : [], message: f.message, path: f.path ?? "", line: f.line ?? 0 })
  }
  return [...groups.values()].map((g) => {
    if (g.viewports.length < 2) return g
    const viewports = [...g.viewports].sort((a, b) => parseInt(a) - parseInt(b))
    return { ...g, viewports, message: g.message.replace(g.viewports[0]!, viewports.join(", ")) }
  })
}

const prefix = /^\s*(?:[-*]\s*)?(?:\[(blocking|should-fix|note)\]\s*)?/
const findingLine = /^\s*[-*]\s+\[(?:blocking|should-fix|note)\]\s+/

export function blockerDiagnostics(findings: OpenFinding[], reason: string, lane: string, title: string) {
  const lines = reason.split("\n")
  const recorded = findings.length > 0 ? findings : findingsFromReason(lines.filter((line) => findingLine.test(line)).join("\n"), lane, title)
  const messages = new Set(recorded.map((f) => f.message.trim()))
  const otherNotes = lines.filter((line) => !messages.has(line.replace(prefix, "").trim())).join("\n")
  return { groups: groupFindings(recorded), otherNotes }
}

/** The findings a stuck part's reason lists, for a page that has no structured findings (one per line, "- [blocking] …"). */
export function findingsFromReason(reason: string, lane: string, laneTitle: string): OpenFinding[] {
  return reason
    .split("\n")
    .map((line) => line.replace(prefix, "").trim())
    .filter(Boolean)
    .map((message) => ({ lane, laneTitle, role: "", step: "", severity: "blocking", message }))
}

export type PlainBlocker = {
  what: string
  why: string
  nextAction: string
  suggestedNote?: string
}

const checkCopy = {
  security: {
    what: "did not pass a safety check",
    why: "The factory found a risk to the app or the people using it.",
    nextAction: "Ask the factory to fix the safety issue before trying again.",
  },
  policy: {
    what: "could not move to the test site",
    why: "The change did not meet a rule that must be followed before it can be shared.",
    nextAction: "Ask why to find out what needs to change, then tell the factory to try again.",
  },
  review: {
    what: "did not pass review",
    why: "The reviewer found something the factory needs to correct before this part is ready.",
    nextAction: "Ask why to see what the reviewer found, then tell the factory what the app should do.",
  },
  visual: {
    what: "could not finish its visual check",
    why: "The factory could not confirm how the app looks.",
    nextAction: "Ask the factory to open the affected screen again and check that it looks as expected.",
  },
  tests: {
    what: "did not pass its tests",
    why: "One or more checks of how the app should work did not pass.",
    nextAction: "Ask why to find out what did not work, then tell the factory what should happen instead.",
  },
  build: {
    what: "could not be built for testing",
    why: "An error prevented the factory from getting the app ready to run.",
    nextAction: "Tell the factory to fix the build and check that the app starts before trying again.",
  },
  static: {
    what: "did not pass a code check",
    why: "A check found code that needs to be corrected before the change can proceed.",
    nextAction: "Tell the factory to correct the issue and rerun the checks without changing how the app should work.",
  },
}

function checkCategory(context: string): keyof typeof checkCopy | undefined {
  if (/red[- ]team|\bsecurity\b|vulnerabilit|unsafe dependenc|rate.limit|throttl/i.test(context)) return "security"
  if (/\bpolicy\b|branch protection|required approval/i.test(context)) return "policy"
  if (/code[- ]review|\breviewer\b|review (?:failed|rejected)/i.test(context)) return "review"
  if (/qc-ui-capture|ui-check|visual check|screenshots?/i.test(context)) return "visual"
  if (/\b(?:eslint|lint|type.?check|static)\b|\bTS\d{4}\b/i.test(context)) return "static"
  if (/\b(?:build|compil(?:e|ation)) (?:failed|error)|failed to (?:build|compile)|\bqc-build\b/i.test(context)) return "build"
  if (/\b(?:tests?|unit|e2e|playwright|vitest|jest|qc)\b/i.test(context)) return "tests"
}

function screenLabel(screen: string) {
  return screen.replace(/[-_]+/g, " ").replace(/^./, (letter) => letter.toUpperCase())
}

export function plainBlocker(title: string, groups: FindingGroup[], reason: string): PlainBlocker {
  const unstable = groups.find(isUnstableShot)
  const otherGroups = unstable ? groups.filter((g) => !isUnstableShot(g)) : groups
  const lines = reason.split("\n")
  const isRawShot = (line: string) => shot.test(line) && unstableShot.test(line)
  const shotLine = lines.find(isRawShot)
  const screen = unstable?.screen || (shotLine && shot.exec(shotLine)?.[1])
  const changing = unstable !== undefined || shotLine !== undefined
  const place = screen ? `The ${screenLabel(screen)} screen` : "The screen"
  const otherReason = shotLine ? lines.filter((line) => !isRawShot(line)).join("\n") : reason
  const category = otherGroups.map((g) => checkCategory(`${g.rule} ${g.message}`)).find(Boolean)
    ?? checkCategory(otherReason)
    ?? otherGroups.map((g) => checkCategory(g.step)).find(Boolean)
  if (changing && otherGroups.length === 0 && !category) {
    return {
      what: `“${title}” could not finish its visual check.`,
      why: `${place} kept changing while the factory was checking how it looks.`,
      nextAction: "Use the suggested note to ask the factory to pause movement and live updates during the check.",
      suggestedNote: `Keep ${screen ? `the ${screenLabel(screen)} screen` : "the affected screen"} still during visual checks: pause animations and freeze live updates until the check finishes, without changing what people see when they use the app.`,
    }
  }
  const visualWhy = `${place} also kept changing during a visual check.`
  if (category) {
    const copy = checkCopy[category]
    return { what: `“${title}” ${copy.what}.`, why: changing ? `${copy.why} ${visualWhy}` : copy.why, nextAction: copy.nextAction }
  }
  return {
    what: `“${title}” stopped before finishing.`,
    why: changing ? `The factory couldn’t explain one of the issues. ${visualWhy}` : "The factory couldn’t tell why this part stopped.",
    nextAction: "Try again, or use Ask why to get help deciding what to do.",
  }
}

/** The short headline of one finding row in the Blockers tile. */
export function findingHeadline(g: FindingGroup): string {
  if (isUnstableShot(g)) return g.screen ? `${screenLabel(g.screen)} kept changing during the visual check` : "The screen kept changing during the visual check"
  const category = checkCategory(`${g.rule} ${g.message}`) ?? checkCategory(g.step)
  return category ? `This part ${checkCopy[category].what}` : "This part stopped before finishing"
}

export const stepName = (g: Pick<FindingGroup, "step">) => (g.step ? stepLabel(g.step) : "")

/** The details as one block of text to paste into a ticket or a chat. */
export function technicalText(title: string, lane: string, groups: FindingGroup[], reason: string): string {
  const out = [`Part: ${title} (${lane})`]
  if (reason.trim() !== "") out.push(`Reason: ${reason.trim()}`)
  groups.forEach((g, i) => {
    const facts = [
      g.screen && `screen=${g.screen}`,
      g.viewports.length > 0 && `viewports=${g.viewports.join(",")}`,
      g.after && `step="${g.after}"`,
      g.step && `check=${g.step}`,
      g.rule && `rule=${g.rule}`,
      g.path && `at=${g.path}${g.line ? `:${g.line}` : ""}`,
    ].filter(Boolean)
    out.push(`${i + 1}. ${facts.join(" ")}`, `   ${g.message}`)
  })
  return out.join("\n")
}
