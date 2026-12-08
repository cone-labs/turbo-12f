import type { PrefField } from "@/api/types"
import { formatDuration } from "@/lib/format"
import { formatReasoning } from "@/lib/reasoning"

export type PrefGroup = "team" | "flow" | "spend" | "speed" | "waiting" | "safety" | "checks" | "other" | "facts"

export const prefGroups: { id: PrefGroup; title: string }[] = [
  { id: "team", title: "Who does the work" },
  { id: "flow", title: "How it flows" },
  { id: "spend", title: "Spend and retries" },
  { id: "speed", title: "Speed and parallelism" },
  { id: "waiting", title: "Waiting and pauses" },
  { id: "safety", title: "Safety" },
  { id: "checks", title: "Checks and tools" },
  { id: "other", title: "Other" },
  { id: "facts", title: "Project configuration" },
]

const groupRules: [RegExp, PrefGroup][] = [
  [/^roles\./, "team"],
  [/(_s|_hours)$/, "waiting"],
  [/^(flow|autonomy|strategist|decisions)(\.|$)/, "flow"],
  [/^(budgets|context)\./, "spend"],
  [/^capacity\./, "speed"],
  [/^(merge_policy|deslop)\./, "safety"],
  [/^(tools|qc|commands|globs)\./, "checks"],
]

const roleNames: Record<string, string> = {
  default: "Every step",
  review: "Review steps",
  judge: "Spec judge",
  explorer: "QC explorer",
  observer: "Observer",
}
const roleParts: Record<string, string> = { harness: "agent", model: "model", thinking: "reasoning effort" }

const labels: Record<string, string> = {
  "budgets.retry_tokens_per_task": "Extra tries",
  "budgets.fix_attempts_per_lane": "Fix attempts per part",
  "budgets.diff_cap_lines": "Largest change",
  "budgets.wait_hours": "Pause after waiting",
  "capacity.agent_slots": "Agents at once",
  "capacity.check_slots": "Checks at once",
  "capacity.overlap": "Parts on the same files",
  "capacity.quiet_window_s": "Quiet before deploy",
  "merge_policy.mode": "Merge rules",
  "merge_policy.rules": "Rules that apply",
  "merge_policy.approvers": "Who approves",
  "autonomy.level": "Autonomy",
  "autonomy.auto_resolve_technical": "Auto-resolve technical questions",
  "strategist.rules": "Routing rules",
  flow: "Flow",
  "tools.docs": "Library docs lookup",
  "qc.explorer": "Explore like a user",
  "qc.unit_timeout_s": "Unit test limit",
  "decisions.assignees": "Who gets questions",
  "context.max_issue_inputs": "Issues per conversation",
  name: "Name",
  type: "Project type",
  stack: "Technology",
  repository: "GitHub repository",
  cage_image: "Sandbox image",
  "branches.staging": "Test branch",
  "branches.main": "Live branch",
  "delivery.target": "Deploys to",
  serve_url: "Address while testing",
  "globs.test": "Test files",
  "globs.source": "Source files",
  "deslop.exclude_paths": "Generated files to skip",
  schema: "File layout version",
}

type NumberUnit = { unit: [string, string]; special?: Record<string, string> }

const numberUnits: Record<string, NumberUnit> = {
  "budgets.retry_tokens_per_task": { unit: ["try", "tries"] },
  "budgets.fix_attempts_per_lane": { unit: ["attempt", "attempts"] },
  "budgets.diff_cap_lines": { unit: ["line", "lines"], special: { "0": "No cap" } },
  "budgets.wait_hours": { unit: ["h", "h"], special: { "-1": "Never pauses", "0": "24 h" } },
  "capacity.agent_slots": { unit: ["at once", "at once"] },
  "capacity.check_slots": { unit: ["at once", "at once"], special: { "0": "Auto" } },
  "context.max_issue_inputs": { unit: ["issue", "issues"] },
  "qc.unit_timeout_s": { unit: ["s", "s"], special: { "0": "No cap" } },
}

const seconds: NumberUnit = { unit: ["s", "s"] }

const switchPairs: [string, string][] = [
  ["on", "off"],
  ["true", "false"],
  ["yes", "no"],
  ["enabled", "disabled"],
]

export type PrefControl = "stepper" | "digits" | "switch" | "segments" | "select" | "text"

export function prefLabel(key: string): string {
  const known = labels[key]
  if (known) return known
  const role = roleKey(key)
  if (role) return `${roleNames[role.role] ?? role.role}: ${roleParts[role.part]}`
  const command = /^commands\.(.+)$/.exec(key)
  if (command) return `Command: ${command[1]!.replace(/_/g, " ")}`
  const flat = key.replace(/[._]/g, " ")
  return flat.charAt(0).toUpperCase() + flat.slice(1)
}

export function prefGroup(f: PrefField, editableFile: string): PrefGroup {
  if (f.file !== editableFile) return "facts"
  return groupRules.find(([re]) => re.test(f.key))?.[1] ?? "other"
}

export function roleKey(key: string): { role: string; part: "harness" | "model" | "thinking" } | null {
  const m = /^roles\.([^.]+)\.(harness|model|thinking)$/.exec(key)
  return m ? { role: m[1]!, part: m[2] as "harness" | "model" | "thinking" } : null
}

export function sentence(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1)
}

export function unquote(v: string): string {
  return v.length >= 2 && v.startsWith('"') && v.endsWith('"') ? v.slice(1, -1) : v
}

export function isLocked(f: PrefField): boolean {
  return f.key === "schema" || (f.kind === "choice" && f.enum !== null && f.enum.length === 1)
}

export function choiceLabel(key: string, v: string): string {
  if (key.endsWith(".thinking")) return v === "default" ? "Harness default" : formatReasoning(v)
  return sentence(v)
}

export function switchValues(f: PrefField): { on: string; off: string } | null {
  const enums = f.enum ?? []
  if (f.kind !== "choice" || enums.length !== 2) return null
  const pair = switchPairs.find(([on, off]) => enums.includes(on) && enums.includes(off))
  return pair ? { on: pair[0], off: pair[1] } : null
}

export function prefControl(f: PrefField): PrefControl {
  if (f.kind === "number") return f.max > f.min && f.max - f.min < 6 ? "digits" : "stepper"
  const options = f.enum ?? []
  if (f.kind !== "choice" || options.length === 0) return "text"
  if (switchValues(f)) return "switch"
  return options.length <= 4 ? "segments" : "select"
}

export function numberBounds(f: PrefField): { lo: number; hi: number } {
  return { lo: f.min, hi: f.max > f.min ? f.max : Number.POSITIVE_INFINITY }
}

export function numberStep(f: PrefField): number {
  const span = f.max - f.min
  if (!(span > 100)) return 1
  return Math.min(100, 10 ** (Math.floor(Math.log10(span)) - 1))
}

function unitOf(key: string): NumberUnit | undefined {
  return numberUnits[key] ?? (key.endsWith("_s") ? seconds : undefined)
}

export function numberSuffix(key: string, value: string): string {
  const spec = unitOf(key)
  if (!spec) return ""
  const special = spec.special?.[value.trim()]
  if (special) return special
  return Number(value) === 1 ? spec.unit[0] : spec.unit[1]
}

export function numberIsSpecial(key: string, value: string): boolean {
  return Boolean(unitOf(key)?.special?.[value.trim()])
}

export function numberText(key: string, value: string): string {
  const n = value.trim()
  if (n === "") return ""
  const spec = unitOf(key)
  const special = spec?.special?.[n]
  if (special) return special
  if (key.endsWith("_s") && Number.isFinite(Number(n))) return formatDuration(Number(n))
  const suffix = numberSuffix(key, n)
  return suffix ? `${n} ${suffix}` : n
}

export function prefValueText(f: PrefField): string {
  const raw = f.value.trim()
  if (raw === "") return ""
  if (raw.startsWith("[")) {
    try {
      const list: unknown = JSON.parse(raw)
      if (Array.isArray(list)) return list.map(String).join(f.kind === "command" ? " " : ", ")
    } catch {
      return raw
    }
  }
  const v = unquote(raw)
  return f.key.endsWith(".thinking") ? formatReasoning(v) : v
}

export function prefListItems(f: PrefField): string[] {
  const raw = f.value.trim()
  if (!raw.startsWith("[")) return []
  try {
    const list: unknown = JSON.parse(raw)
    return Array.isArray(list) ? list.map(String) : []
  } catch {
    return []
  }
}

function shortValue(f: PrefField): { text: string; plain: boolean } {
  const raw = unquote(f.value.trim())
  const role = roleKey(f.key)
  if (raw === "") return { text: "", plain: true }
  if (role) return { text: role.part === "thinking" ? formatReasoning(raw) : raw, plain: true }
  switch (prefControl(f)) {
    case "stepper":
    case "digits":
      return { text: numberText(f.key, raw), plain: true }
    case "segments":
    case "select":
      return { text: `${prefLabel(f.key)}: ${choiceLabel(f.key, raw)}`, plain: false }
    default:
      return { text: "", plain: true }
  }
}

export function prefSummary(fields: PrefField[], max = 3): string {
  const all = fields.map(shortValue).filter((v) => v.text)
  const plain = all.filter((v) => v.plain).map((v) => v.text)
  const parts = plain.length > 0 ? plain : all.map((v) => v.text).slice(0, 1)
  const total = plain.length > 0 ? plain.length : all.length
  const shown = parts.slice(0, max).join(" · ")
  return total > Math.min(parts.length, max) ? `${shown} · +${total - Math.min(parts.length, max)}` : shown
}

export function matchesPref(f: PrefField, query: string): boolean {
  const q = query.trim().toLowerCase()
  if (!q) return true
  return [prefLabel(f.key), f.key, f.help].some((s) => s.toLowerCase().includes(q))
}
