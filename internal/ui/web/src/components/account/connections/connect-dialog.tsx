import { ArrowSquareOut, X } from "@phosphor-icons/react"
import { useState, type ReactNode, type SyntheticEvent } from "react"

import { api, ApiError } from "@/api/client"
import type { ConnectionView } from "@/api/types"
import { FilePick } from "@/components/account/connections/file-pick"
import { gcpProblem } from "@/components/account/connections/model"
import { SecurityNote } from "@/components/account/connections/trust"
import { Alert, AlertDescription } from "@/components/cone-labs/alert"
import { Button } from "@/components/cone-labs/button"
import { Dialog, DialogClose, DialogFooter, DialogHeader, DialogPopup, DialogTitle } from "@/components/cone-labs/dialog"
import { Input } from "@/components/cone-labs/input"
import { Label } from "@/components/cone-labs/label"
import { Textarea } from "@/components/cone-labs/textarea"
import { CopyButton } from "@/components/ui-kit"
import { fieldFeedback, type FormIssue } from "@/lib/form-feedback"
import { cn } from "@/lib/utils"

/** agy writes its sign-in to ~/.gemini/antigravity-cli/antigravity-oauth-token only when no D-Bus session bus (and so
 * no keyring) is reachable; pointing the bus at nothing for one run makes a desktop sign-in land in that file. */
const agyFileCommand = "DBUS_SESSION_BUS_ADDRESS=unix:path=/nonexistent agy"

export type PastedKind = "agy" | "omp"

type Draft = { apiKey: string; anthropicKey: string; openaiKey: string; authJson: string; tokenFile: string; token: string; scopeFile: string; project: string; location: string }
const empty: Draft = { apiKey: "", anthropicKey: "", openaiKey: "", authJson: "", tokenFile: "", token: "", scopeFile: "", project: "", location: "" }

type AgyWay = "key" | "signin" | "project"
type ConnectField = "key" | "project" | "location" | "signin" | "credentials"
const errorId = "connect-dialog-error"

function Link({ href, children }: { href: string; children: ReactNode }) {
  return (
    <a href={href} target="_blank" rel="noopener noreferrer" className="text-foreground inline-flex items-center gap-1 underline underline-offset-4">
      {children} <ArrowSquareOut className="size-3" aria-hidden />
    </a>
  )
}

function Key({
  id,
  label,
  value,
  onChange,
  placeholder,
  help,
  invalid,
  errorId,
}: {
  id: string
  label: string
  value: string
  onChange: (v: string) => void
  placeholder: string
  help: ReactNode
  invalid?: boolean
  errorId?: string
}) {
  const helpId = `${id}-help`
  return (
    <div className="grid gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      <Input
        id={id}
        type="password"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        autoComplete="off"
        spellCheck={false}
        placeholder={placeholder}
        aria-invalid={invalid || undefined}
        aria-describedby={[helpId, invalid && errorId ? errorId : ""].filter(Boolean).join(" ")}
      />
      <p id={helpId} className="text-muted-foreground text-xs text-pretty">
        {help}
      </p>
    </div>
  )
}

export function ConnectDialog({ connection, kind, onOpenChange, onChanged }: { connection: ConnectionView; kind: PastedKind; onOpenChange: (open: boolean) => void; onChanged: (notice: string) => void }) {
  const [draft, setDraft] = useState<Draft>(empty)
  const [agyWay, setAgyWay] = useState<AgyWay>("key")
  const holds = connection.provides ?? []
  const holdsSignIn = holds.some((p) => p.field === "oauth_token")
  const [pasteInstead, setPasteInstead] = useState(false)
  const [working, setWorking] = useState(false)
  const [error, setError] = useState<FormIssue<ConnectField> | null>(null)
  const name = connection.name
  const set = (patch: Partial<Draft>, field?: ConnectField) => {
    setDraft((d) => ({ ...d, ...patch }))
    if (!error?.field || error.field === field) setError(null)
  }

  const close = (next: boolean) => {
    if (working) return
    if (!next) {
      setDraft(empty)
      setError(null)
    }
    onOpenChange(next)
  }

  const run = async (path: string, body: Record<string, string>, closeAfter: boolean) => {
    setWorking(true)
    setError(null)
    try {
      const res = await api.post<{ notice?: string }>(path, body)
      setDraft(empty)
      onChanged(res.notice ?? `${name} is connected.`)
      if (closeAfter) onOpenChange(false)
    } catch (err) {
      setError({ message: err instanceof ApiError ? err.message : "That did not save. Try again." })
    } finally {
      setWorking(false)
    }
  }

  const submit = (e: SyntheticEvent<HTMLFormElement>) => {
    e.preventDefault()
    const body: Record<string, string> = {}
    if (kind === "agy") {
      if (agyWay === "key") body.apiKey = draft.apiKey
      else {
        if (draft.tokenFile) body.tokenFile = draft.tokenFile
        else if (draft.token.trim()) body.token = draft.token
        if (draft.scopeFile) body.scopeFile = draft.scopeFile
        if (agyWay === "project") {
          const problem = gcpProblem(draft.project, draft.location)
          if (problem) {
            setError(problem)
            return
          }
          body.gcpProject = draft.project.trim()
          if (draft.location.trim()) body.gcpLocation = draft.location.trim()
        }
        if (!body.tokenFile && !body.token && !holdsSignIn) {
          setError({ field: "signin", message: agyWay === "project" ? "Choose your Google sign-in file as well: the project is the licence it runs under." : "Choose your Google sign-in file first." })
          return
        }
      }
    } else {
      if (draft.anthropicKey.trim()) body.anthropicKey = draft.anthropicKey
      if (draft.openaiKey.trim()) body.openaiKey = draft.openaiKey
      if (draft.authJson.trim()) body.authJson = draft.authJson
    }
    if (Object.keys(body).length === 0 || Object.values(body).every((v) => v.trim() === "")) {
      setError(kind === "omp" ? { field: "credentials", message: "Add a key or choose a sign-in file first." } : agyWay === "key" ? { field: "key", message: "Paste your Gemini API key first." } : { message: "Change something first." })
      return
    }
    void run(`/api/connections/${kind}`, body, true)
  }

  return (
    <Dialog open onOpenChange={close}>
      <DialogPopup className="sm:max-w-xl" containerClassName="sm:max-w-xl gap-5" showCloseButton={false}>
        <form onSubmit={submit} className="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-4" autoComplete="off">
          <DialogHeader>
            <DialogTitle>{connection.connected ? `Manage your ${name} connection` : `Connect ${name}`}</DialogTitle>
          </DialogHeader>

          <div className="grid max-h-[calc(100dvh-16rem)] min-w-0 grid-cols-[minmax(0,1fr)] gap-4 overflow-y-auto pe-1">
            <SecurityNote />

            {connection.connected && holds.length > 0 && (
              <div className="grid gap-1.5">
                <span className="text-sm font-medium">Connected now</span>
                <ul className="flex flex-wrap gap-2" aria-label="What is connected">
                  {holds.map((p) => (
                    <li key={p.field} className="bg-muted/50 inline-flex items-center gap-1 rounded-full border py-0.5 pe-1 ps-3 text-xs">
                      {p.title}
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon-sm"
                        disabled={working}
                        aria-label={`Remove ${p.title}`}
                        onClick={() => void run(`/api/connections/${kind}/remove`, { part: p.field }, holds.length === 1)}
                      >
                        <X className="size-3" aria-hidden />
                      </Button>
                    </li>
                  ))}
                </ul>
              </div>
            )}

            {kind === "agy" ? (
              <>
                <fieldset className="bg-muted/60 grid min-w-0 grid-cols-1 gap-1 rounded-lg border p-1 sm:grid-cols-3">
                  <legend className="sr-only">How to connect Gemini</legend>
                  {(
                    [
                      ["key", "Gemini API key", "Recommended"],
                      ["signin", "Google sign-in", undefined],
                      ["project", "Google Cloud project", undefined],
                    ] as const
                  ).map(([way, text, badge]) => (
                    <label key={way} className="flex min-w-0">
                      <input
                        type="radio"
                        name="agy-method"
                        value={way}
                        checked={agyWay === way}
                        className="peer sr-only"
                        onChange={() => {
                          setAgyWay(way)
                          setError(null)
                        }}
                      />
                      <span
                        className={cn(
                          "flex h-full w-full flex-col items-center justify-center gap-0.5 rounded-md px-2.5 py-2 text-center text-xs font-medium transition-colors peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-ring",
                          agyWay === way ? "bg-background text-foreground shadow-sm" : "text-muted-foreground hover:text-foreground",
                        )}
                      >
                        <span className="leading-tight">{text}</span>
                        {badge && <span className="text-muted-foreground text-xs leading-none font-normal">{badge}</span>}
                      </span>
                    </label>
                  ))}
                </fieldset>
                {agyWay === "key" ? (
                  <Key
                    id="connection-agy-key"
                    label="Gemini API key"
                    value={draft.apiKey}
                    onChange={(v) => set({ apiKey: v }, "key")}
                    placeholder="AIza…"
                    invalid={error?.field === "key"}
                    errorId={errorId}
                    help={
                      <>
                        Create one in <Link href="https://aistudio.google.com/apikey">Google AI Studio</Link>.
                      </>
                    }
                  />
                ) : (
                  <div className="grid gap-3">
                    {agyWay === "project" && (
                      <>
                        <div className="grid gap-1.5">
                          <Label htmlFor="connection-agy-project">Google Cloud project ID</Label>
                          <Input
                            id="connection-agy-project"
                            value={draft.project}
                            onChange={(e) => set({ project: e.target.value }, "project")}
                            autoComplete="off"
                            spellCheck={false}
                            autoCapitalize="none"
                            placeholder="my-project-123"
                            {...fieldFeedback(error, "project", errorId, "connection-agy-project-help")}
                          />
                          <p id="connection-agy-project-help" className="text-muted-foreground text-xs text-pretty">
                            Not its name or number. Find it in the <Link href="https://console.cloud.google.com/projectselector2/home/dashboard">Google Cloud console</Link>.
                          </p>
                        </div>
                        <div className="grid gap-1.5">
                          <Label htmlFor="connection-agy-location">Location (optional)</Label>
                          <Input
                            id="connection-agy-location"
                            value={draft.location}
                            onChange={(e) => set({ location: e.target.value }, "location")}
                            autoComplete="off"
                            spellCheck={false}
                            autoCapitalize="none"
                            placeholder="global"
                            {...fieldFeedback(error, "location", errorId, "connection-agy-location-help")}
                          />
                          <p id="connection-agy-location-help" className="text-muted-foreground text-xs text-pretty">
                            Empty means global.
                          </p>
                        </div>
                      </>
                    )}
                    {agyWay === "project" && holdsSignIn && !draft.tokenFile && !draft.token.trim() ? (
                      <p className="text-muted-foreground text-xs text-pretty">Your Google sign-in stays as it is unless you choose a file below.</p>
                    ) : null}
                    {pasteInstead ? (
                      <div className="grid gap-1.5">
                        <Label htmlFor="connection-agy-token">Gemini sign-in file contents</Label>
                        <Textarea id="connection-agy-token" value={draft.token} onChange={(e) => set({ token: e.target.value }, "signin")} {...fieldFeedback(error, "signin", errorId)} rows={4} spellCheck={false} className="field-sizing-fixed font-mono text-xs break-all" />
                      </div>
                    ) : (
                      <FilePick
                        id="connection-agy-file"
                        label="Gemini sign-in file"
                        as="base64"
                        path="~/.gemini/antigravity-cli/antigravity-oauth-token"
                        onValue={(v) => set({ tokenFile: v }, "signin")}
                        errorId={error?.field === "signin" ? errorId : undefined}
                      />
                    )}
                    {!pasteInstead && (
                      <div className="grid gap-1 rounded-md border px-3 py-2">
                        <p className="text-xs font-medium">No antigravity-oauth-token file?</p>
                        <div className="flex items-center gap-2">
                          <code className="min-w-0 flex-1 font-mono text-xs break-all">{agyFileCommand}</code>
                          <CopyButton text={agyFileCommand} label="Copy the sign-in command" />
                        </div>
                        <p className="text-muted-foreground text-xs text-pretty">Run it, type /login, finish in the browser, quit, then choose the file above.</p>
                      </div>
                    )}
                    <button type="button" className="text-muted-foreground w-fit text-xs underline underline-offset-4" onClick={() => setPasteInstead((p) => !p)}>
                      {pasteInstead ? "Choose the file instead" : "Paste its contents instead"}
                    </button>
                    <FilePick
                      id="connection-agy-scope"
                      label="Credential scope (only if the Gemini sign-in made one)"
                      as="base64"
                      path="~/.config/antigravity/credential-user-scope"
                      onValue={(v) => set({ scopeFile: v })}
                    />
                  </div>
                )}
              </>
            ) : (
              <fieldset className="grid min-w-0 gap-4" aria-describedby={error?.field === "credentials" ? errorId : undefined}>
                <legend className="sr-only">Claude and GPT credentials</legend>
                <Key
                  id="connection-omp-anthropic"
                  label="Anthropic API key"
                  value={draft.anthropicKey}
                  onChange={(v) => set({ anthropicKey: v }, "credentials")}
                  placeholder="sk-ant-…"
                  help={
                    <>
                      Create one in the <Link href="https://console.anthropic.com/settings/keys">Anthropic console</Link>.
                    </>
                  }
                />
                <Key
                  id="connection-omp-openai"
                  label="OpenAI API key"
                  value={draft.openaiKey}
                  onChange={(v) => set({ openaiKey: v }, "credentials")}
                  placeholder="sk-…"
                  help={
                    <>
                      Create one on <Link href="https://platform.openai.com/api-keys">OpenAI's API keys page</Link>.
                    </>
                  }
                />
                <FilePick
                  id="connection-omp-file"
                  label="Or the Claude and GPT sign-in file"
                  as="text"
                  path="~/.omp/profiles/t12-worker/auth.json"
                  hint="Saved by `omp --profile t12-worker` after /login."
                  onValue={(v) => set({ authJson: v }, "credentials")}
                />
              </fieldset>
            )}

          </div>
          {error && (
            <Alert id={errorId} variant="destructive" role="alert">
              <AlertDescription>{error.message}</AlertDescription>
            </Alert>
          )}
          <DialogFooter>
            {connection.connected && (
              <Button type="button" variant="ghost" className="text-danger sm:me-auto" aria-busy={working || undefined} disabled={working} onClick={() => void run(`/api/connections/${kind}/remove`, {}, true)}>
                Disconnect {name}
              </Button>
            )}
            <DialogClose render={<Button type="button" variant="outline" disabled={working} />}>Cancel</DialogClose>
            <Button type="submit" aria-busy={working || undefined} disabled={working}>
              {working ? "Sealing…" : connection.connected ? "Save changes" : "Connect"}
            </Button>
          </DialogFooter>
        </form>
      </DialogPopup>
    </Dialog>
  )
}
