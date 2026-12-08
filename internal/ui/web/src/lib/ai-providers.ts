import type { ConnectionKind, ConnectionView } from "@/api/types"

export type AiProviderId = "gemini" | "claude" | "gpt"

/** The sign-in route: a command that writes a file on the person's computer, and the file the factory takes. */
export type AiSignIn = {
  /** What to run in a terminal to sign in and leave the file behind. */
  command: string
  how: string
  /** The connection part this file becomes. */
  part: "oauth_token" | "auth_json"
  file: {
    path: string
    as: "base64" | "text"
    field: "tokenFile" | "authJson"
    pasteField: "token" | "authJson"
    hint?: string
  }
  /** Gemini only: the optional Google Cloud project licence and credential scope file. */
  cloudProject: boolean
}

export type AiProvider = {
  id: AiProviderId
  name: string
  by: string
  kind: Extract<ConnectionKind, "agy" | "omp">
  field: "apiKey" | "anthropicKey" | "openaiKey"
  held: readonly string[]
  placeholder: string
  shape: RegExp
  usedFor: string
  keyPage: { label: string; href: string }
  steps: readonly [string, string]
  signIn: AiSignIn
}

/** agy writes its sign-in to ~/.gemini/antigravity-cli/antigravity-oauth-token only when no D-Bus session bus (and so
 * no keyring) is reachable; pointing the bus at nothing for one run makes a desktop sign-in land in that file. */
const agyFileCommand = "DBUS_SESSION_BUS_ADDRESS=unix:path=/nonexistent agy"
const ompCommand = "omp --profile t12-worker"
const ompFile = { path: "~/.omp/profiles/t12-worker/auth.json", as: "text", field: "authJson", pasteField: "authJson", hint: "One file signs in both Claude and GPT." } as const

export const AI_PROVIDERS: readonly AiProvider[] = [
  {
    id: "gemini",
    name: "Gemini",
    by: "Google",
    kind: "agy",
    field: "apiKey",
    held: ["gemini_api_key", "oauth_token", "gcp_project"],
    placeholder: "AIza…",
    shape: /^AIza/,
    usedFor: "Runs Gemini models",
    keyPage: { label: "Open Google AI Studio", href: "https://aistudio.google.com/apikey" },
    steps: ["Sign in with your Google account.", "Choose Create API key, then Copy."],
    signIn: {
      command: agyFileCommand,
      how: "Run it, type /login, finish in the browser, then quit. The first part makes agy save a file instead of using your keyring.",
      part: "oauth_token",
      file: { path: "~/.gemini/antigravity-cli/antigravity-oauth-token", as: "base64", field: "tokenFile", pasteField: "token" },
      cloudProject: true,
    },
  },
  {
    id: "claude",
    name: "Claude",
    by: "Anthropic",
    kind: "omp",
    field: "anthropicKey",
    held: ["anthropic_api_key", "auth_json"],
    placeholder: "sk-ant-…",
    shape: /^sk-ant-/,
    usedFor: "Runs Claude models",
    keyPage: { label: "Open the Anthropic console", href: "https://console.anthropic.com/settings/keys" },
    steps: ["Sign in or create an account.", "Choose Create Key, give it any name, then Copy."],
    signIn: {
      command: ompCommand,
      how: "Run it, type /login, choose Anthropic, finish in the browser, then quit.",
      part: "auth_json",
      file: ompFile,
      cloudProject: false,
    },
  },
  {
    id: "gpt",
    name: "GPT",
    by: "OpenAI",
    kind: "omp",
    field: "openaiKey",
    held: ["openai_api_key", "auth_json"],
    placeholder: "sk-…",
    shape: /^sk-(?!ant-)/,
    usedFor: "Runs GPT models",
    keyPage: { label: "Open OpenAI's key page", href: "https://platform.openai.com/api-keys" },
    steps: ["Sign in or create an account.", "Choose Create new secret key, then Copy."],
    signIn: {
      command: ompCommand,
      how: "Run it, type /login, choose OpenAI, finish in the browser, then quit.",
      part: "auth_json",
      file: ompFile,
      cloudProject: false,
    },
  },
]

export function aiProvider(id: AiProviderId): AiProvider {
  return AI_PROVIDERS.find((p) => p.id === id) ?? AI_PROVIDERS[0]!
}

export function isAiProviderId(value: string | null | undefined): value is AiProviderId {
  return AI_PROVIDERS.some((p) => p.id === value)
}

export function providerHeld(provider: AiProvider, connections: readonly ConnectionView[]): boolean {
  const c = connections.find((x) => x.kind === provider.kind)
  return Boolean(c?.connected && (c.provides ?? []).some((part) => provider.held.includes(part.field)))
}

export function guessProvider(key: string): AiProvider | null {
  const trimmed = key.trim()
  if (trimmed === "") return null
  return AI_PROVIDERS.find((p) => p.shape.test(trimmed)) ?? null
}
