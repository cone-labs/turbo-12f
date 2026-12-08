import type { ConnectionKind, ConnectionView } from "@/api/types"

/** The AIs a person can connect, named for what they are, not for the agent program that runs them. */
export type AiProviderId = "gemini" | "claude" | "gpt"

export type AiProvider = {
  id: AiProviderId
  name: string
  by: string
  /** The connection that holds this AI's credentials. Claude and GPT share one. */
  kind: Extract<ConnectionKind, "agy" | "omp">
  /** The form field the connection takes this AI's key in. */
  field: "apiKey" | "anthropicKey" | "openaiKey"
  /** The credential parts of the connection that make this AI usable. */
  held: readonly string[]
  keyLabel: string
  placeholder: string
  shape: RegExp
  usedFor: string
  keyPage: { label: string; href: string }
  steps: readonly [string, string]
}

export const AI_PROVIDERS: readonly AiProvider[] = [
  {
    id: "gemini",
    name: "Gemini",
    by: "Google",
    kind: "agy",
    field: "apiKey",
    held: ["gemini_api_key", "oauth_token", "gcp_project"],
    keyLabel: "Gemini key",
    placeholder: "AIza…",
    shape: /^AIza/,
    usedFor: "Runs Gemini models",
    keyPage: { label: "Open Google AI Studio", href: "https://aistudio.google.com/apikey" },
    steps: ["Sign in with your Google account.", "Choose Create API key, then Copy."],
  },
  {
    id: "claude",
    name: "Claude",
    by: "Anthropic",
    kind: "omp",
    field: "anthropicKey",
    held: ["anthropic_api_key", "auth_json"],
    keyLabel: "Claude key",
    placeholder: "sk-ant-…",
    shape: /^sk-ant-/,
    usedFor: "Runs Claude models",
    keyPage: { label: "Open the Anthropic console", href: "https://console.anthropic.com/settings/keys" },
    steps: ["Sign in or create an account.", "Choose Create Key, give it any name, then Copy."],
  },
  {
    id: "gpt",
    name: "GPT",
    by: "OpenAI",
    kind: "omp",
    field: "openaiKey",
    held: ["openai_api_key", "auth_json"],
    keyLabel: "GPT key",
    placeholder: "sk-…",
    shape: /^sk-(?!ant-)/,
    usedFor: "Runs GPT models",
    keyPage: { label: "Open OpenAI's key page", href: "https://platform.openai.com/api-keys" },
    steps: ["Sign in or create an account.", "Choose Create new secret key, then Copy."],
  },
]

export function aiProvider(id: AiProviderId): AiProvider {
  return AI_PROVIDERS.find((p) => p.id === id) ?? AI_PROVIDERS[0]!
}

export function isAiProviderId(value: string | null | undefined): value is AiProviderId {
  return AI_PROVIDERS.some((p) => p.id === value)
}

/** Whether a person already holds credentials this AI can run on. */
export function providerHeld(provider: AiProvider, connections: readonly ConnectionView[]): boolean {
  const c = connections.find((x) => x.kind === provider.kind)
  return Boolean(c?.connected && (c.provides ?? []).some((part) => provider.held.includes(part.field)))
}

/** Which AI a pasted key belongs to, judged by its look, or null when it looks like none of them. */
export function guessProvider(key: string): AiProvider | null {
  const trimmed = key.trim()
  if (trimmed === "") return null
  return AI_PROVIDERS.find((p) => p.shape.test(trimmed)) ?? null
}
