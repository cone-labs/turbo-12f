import type { ConnectionKind } from "@/api/types"
import type { FormIssue } from "@/lib/form-feedback"

/** The fields of the AI connect dialog an error can point at. */
export type ConnectField = "key" | "signin" | "project" | "location"

export const usedFor: Record<ConnectionKind, string> = {
  github: "Creating repositories, pushing branches, opening pull requests and issues",
  agy: "Runs Gemini models",
  omp: "Runs Claude and GPT models, and direct conversation turns",
  cloudflare: "Putting your project online on your own Cloudflare account when you release it",
  vercel: "Putting your project online on your own Vercel account when you release it",
}

export const deployKinds: readonly ConnectionKind[] = ["cloudflare", "vercel"]
export const isDeployKind = (kind: ConnectionKind): boolean => deployKinds.includes(kind)

const accountId = /^[0-9a-fA-F]{32}$/

export function cloudflareProblem(token: string, account: string, connected: boolean): FormIssue<"token" | "account"> | null {
  if (!connected && token.trim() === "") return { field: "token", message: "Paste your Cloudflare API token first." }
  if (!connected && account.trim() === "") return { field: "account", message: "Paste your Cloudflare account id too." }
  if (account.trim() !== "" && !accountId.test(account.trim())) return { field: "account", message: "A Cloudflare account id is 32 letters and digits. Copy it from your dashboard." }
  return null
}

const projectId = /^[a-z][a-z0-9-]{4,28}[a-z0-9]$/
const location = /^[a-z]+(?:-[a-z]+[0-9]+)?$/

export function gcpProblem(project: string, loc: string): FormIssue<"project" | "location"> | null {
  if (!projectId.test(project.trim())) return { field: "project", message: "Enter the Google Cloud project ID: 6 to 30 lowercase letters, digits and hyphens. It is not the project's name or number." }
  if (loc.trim() !== "" && (loc.trim().length > 40 || !location.test(loc.trim()))) return { field: "location", message: "The location is global, a multi-region such as us or eu, or a region such as europe-west4." }
  return null
}

export function when(iso?: string): string {
  if (!iso) return "—"
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? "—" : d.toLocaleString("en-US", { dateStyle: "medium", timeStyle: "short" })
}

export function ago(iso: string | undefined, now = Date.now()): string {
  if (!iso) return ""
  const t = new Date(iso).getTime()
  if (Number.isNaN(t)) return ""
  const s = Math.max(0, Math.round((now - t) / 1000))
  if (s < 60) return "just now"
  const units: [number, string][] = [
    [86400, "day"],
    [3600, "hour"],
    [60, "minute"],
  ]
  for (const [size, unit] of units) {
    if (s >= size) {
      const n = Math.floor(s / size)
      return `${n.toLocaleString("en-US")} ${unit}${n === 1 ? "" : "s"} ago`
    }
  }
  return "just now"
}
