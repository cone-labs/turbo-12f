import { ArrowLeft, CheckCircle, X } from "@phosphor-icons/react"
import { useState, type SyntheticEvent } from "react"

import { api, ApiError } from "@/api/client"
import type { ConnectionView } from "@/api/types"
import { gcpProblem, type ConnectField } from "@/components/account/connections/model"
import { KeyPanel } from "@/components/account/connections/key-panel"
import { SignInPanel, type SignInDraft } from "@/components/account/connections/signin-panel"
import { MethodSwitch } from "@/components/account/connections/steps"
import { SecurityNote } from "@/components/account/connections/trust"
import { Alert, AlertDescription } from "@/components/cone-labs/alert"
import { Button } from "@/components/cone-labs/button"
import { Dialog, DialogClose, DialogFooter, DialogHeader, DialogPopup, DialogTitle } from "@/components/cone-labs/dialog"
import { AI_ICONS } from "@/components/brand-icons"
import { AI_PROVIDERS, aiProvider, guessProvider, providerHeld, type AiProviderId } from "@/lib/ai-providers"
import type { FormIssue } from "@/lib/form-feedback"
import { cn } from "@/lib/utils"

const errorId = "connect-ai-error"

type Method = "key" | "signin"

const methods = [
  { value: "key", label: "API key", note: "Recommended" },
  { value: "signin", label: "Sign-in" },
] as const

const emptySignIn: SignInDraft = { file: "", paste: "", scope: "", project: "", location: "" }

export function AiConnectDialog({
  connections,
  loadError,
  initial,
  onOpenChange,
  onConnected,
  onChanged,
}: {
  connections: readonly ConnectionView[] | null
  loadError: string | null
  initial: AiProviderId | null
  onOpenChange: (open: boolean) => void
  /** Saved or disconnected: the dialog is done. */
  onConnected: (notice: string) => void
  /** One part removed: the dialog stays and shows what is left. */
  onChanged: (notice: string) => void
}) {
  const [choice, setChoice] = useState<AiProviderId | null>(initial)
  const [method, setMethod] = useState<Method>("key")
  const [key, setKey] = useState("")
  const [signIn, setSignIn] = useState<SignInDraft>(emptySignIn)
  const [pasting, setPasting] = useState(false)
  const [more, setMore] = useState<boolean | null>(null)
  const [working, setWorking] = useState(false)
  const [error, setError] = useState<FormIssue<ConnectField> | null>(null)

  const provider = choice ? aiProvider(choice) : null
  const connection = provider ? connections?.find((c) => c.kind === provider.kind) : undefined
  const parts = connection?.provides ?? []
  const held = provider !== null && connections !== null && providerHeld(provider, connections)
  const holdsSignIn = provider !== null && parts.some((p) => p.field === provider.signIn.part)
  const holdsProject = parts.some((p) => p.field === "gcp_project")
  const looksLike = provider && key.trim() !== "" ? guessProvider(key) : null
  const wrongAi = looksLike && looksLike.id !== provider?.id ? looksLike : null

  const close = (next: boolean) => {
    if (working) return
    onOpenChange(next)
  }

  const choose = (id: AiProviderId | null) => {
    setChoice(id)
    setMethod("key")
    setKey("")
    setSignIn(emptySignIn)
    setPasting(false)
    setMore(null)
    setError(null)
  }

  const patchSignIn = (patch: Partial<SignInDraft>) => {
    setSignIn((d) => ({ ...d, ...patch }))
    setError(null)
  }

  const fail = (issue: FormIssue<ConnectField>) => {
    if (issue.field === "project" || issue.field === "location") setMore(true)
    setError(issue)
  }

  const send = async (path: string, body: Record<string, string>, done: (notice: string) => void, notice: string, field?: ConnectField) => {
    setWorking(true)
    setError(null)
    try {
      const res = await api.post<{ notice?: string }>(path, body)
      done(res.notice ?? notice)
    } catch (err) {
      setError({ field, message: err instanceof ApiError ? err.message : "That did not save. Try again." })
    } finally {
      setWorking(false)
    }
  }

  const submit = (e: SyntheticEvent<HTMLFormElement>) => {
    e.preventDefault()
    if (!provider) return
    const path = `/api/connections/${provider.kind}`
    const saved = `${provider.name} is connected.`
    if (method === "key") {
      if (key.trim() === "") return fail({ field: "key", message: `Paste your ${provider.name} key first.` })
      void send(path, { [provider.field]: key.trim(), check: "1" }, onConnected, saved, "key")
      return
    }
    const { file } = provider.signIn
    const body: Record<string, string> = {}
    const value = pasting ? signIn.paste.trim() : signIn.file
    if (value !== "") body[pasting ? file.pasteField : file.field] = value
    if (provider.signIn.cloudProject) {
      if (signIn.scope !== "") body.scopeFile = signIn.scope
      if (signIn.project.trim() !== "" || signIn.location.trim() !== "") {
        const problem = gcpProblem(signIn.project, signIn.location)
        if (problem) return fail(problem)
        body.gcpProject = signIn.project.trim()
        if (signIn.location.trim() !== "") body.gcpLocation = signIn.location.trim()
      }
    }
    if (value !== "" && holdsProject && !body.gcpProject) {
      return fail({ field: "project", message: "Enter your Google Cloud project ID again: a new sign-in file replaces it." })
    }
    if (value === "" && !holdsSignIn) {
      return fail({ field: "signin", message: body.gcpProject ? "Choose your Google sign-in file as well: the project is the licence it runs under." : "Choose your sign-in file first." })
    }
    if (value === "" && !body.gcpProject) {
      return fail({ field: "signin", message: provider.signIn.cloudProject ? "Choose a new sign-in file, or add a project under More options." : "Choose a new sign-in file to replace the one you have." })
    }
    void send(path, body, onConnected, saved, "signin")
  }

  const remove = (body: Record<string, string>, closeAfter: boolean) => {
    if (!provider) return
    void send(`/api/connections/${provider.kind}/remove`, body, closeAfter ? onConnected : onChanged, `${provider.name} is updated.`)
  }

  const Mark = provider ? AI_ICONS[provider.id] : null
  const shownError = error?.message ?? loadError

  return (
    <Dialog open onOpenChange={close}>
      <DialogPopup className="sm:max-w-lg" containerClassName="sm:max-w-lg gap-5" showCloseButton={false}>
        <form onSubmit={submit} className="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-4" autoComplete="off">
          <DialogHeader className={cn(provider && "flex-row items-center gap-3 text-start")}>
            {provider && Mark && (
              <span className="bg-muted grid size-9 shrink-0 place-items-center rounded-full" aria-hidden>
                <Mark className="size-5" />
              </span>
            )}
            <div className="grid min-w-0 gap-1">
              <DialogTitle>{provider ? `${held ? "Manage" : "Connect"} ${provider.name}` : "Connect an AI"}</DialogTitle>
              {provider && <p className="text-muted-foreground text-xs">by {provider.by}</p>}
            </div>
          </DialogHeader>

          {!provider ? (
            <div className="grid gap-3 transition-opacity spring-effects-default starting:opacity-0">
              <p className="text-muted-foreground text-sm text-pretty">Pick the AI you want to use. You pay the company for what you use; nothing runs on a shared account.</p>
              <div role="group" aria-label="Choose an AI" className="grid gap-2">
                {AI_PROVIDERS.map((p) => {
                  const isHeld = providerHeld(p, connections ?? [])
                  const Icon = AI_ICONS[p.id]
                  return (
                    <button
                      key={p.id}
                      type="button"
                      onClick={() => choose(p.id)}
                      className="hover:bg-accent focus-visible:outline-ring flex items-center gap-3 rounded-xl border p-3 text-start transition-colors spring-effects-default outline-none focus-visible:outline-2 focus-visible:outline-offset-2"
                    >
                      <span className="bg-muted grid size-9 shrink-0 place-items-center rounded-full" aria-hidden>
                        <Icon className="size-5" />
                      </span>
                      <span className="grid min-w-0 flex-1 leading-tight">
                        <span className="text-sm font-medium">{p.name}</span>
                        <span className="text-muted-foreground text-xs">by {p.by}</span>
                      </span>
                      {isHeld && (
                        <span className="text-success inline-flex items-center gap-1 text-xs">
                          <CheckCircle className="size-3.5" weight="fill" aria-hidden /> Connected
                        </span>
                      )}
                    </button>
                  )
                })}
              </div>
            </div>
          ) : (
            <div className="scroll-fade-y -mx-1 grid max-h-[max(12rem,calc(100dvh-17rem))] min-w-0 gap-4 overflow-y-auto px-1 py-1 transition-opacity spring-effects-default starting:opacity-0">
              <Button type="button" variant="ghost" size="sm" className="-ms-2 w-fit" disabled={working} onClick={() => choose(null)}>
                <ArrowLeft aria-hidden /> All AIs
              </Button>

              {held && parts.length > 0 && (
                <div className="grid gap-1.5">
                  <span className="text-sm font-medium">Connected now</span>
                  <ul className="flex flex-wrap gap-2" aria-label="What is connected">
                    {parts.map((p) => (
                      <li key={p.field} className="bg-muted/50 inline-flex items-center gap-1 rounded-full border py-0.5 pe-1 ps-3 text-xs">
                        {p.title}
                        <Button type="button" variant="ghost" size="icon-sm" disabled={working} aria-label={`Remove ${p.title}`} onClick={() => remove({ part: p.field }, parts.length === 1)}>
                          <X className="size-3" aria-hidden />
                        </Button>
                      </li>
                    ))}
                  </ul>
                  {provider.kind === "omp" && <p className="text-muted-foreground text-xs">Claude and GPT share one connection.</p>}
                </div>
              )}

              <div className="grid gap-2">
                <MethodSwitch
                  name="connect-ai-method"
                  legend={`How to connect ${provider.name}`}
                  value={method}
                  options={methods}
                  disabled={working}
                  onChange={(next) => {
                    setMethod(next)
                    setSignIn(emptySignIn)
                    setPasting(false)
                    setError(null)
                  }}
                />
                {held && provider.kind === "agy" && <p className="text-muted-foreground text-xs text-pretty">Gemini uses a key or a sign-in, not both. Saving one replaces the other.</p>}
              </div>

              {method === "key" ? (
                <KeyPanel
                  provider={provider}
                  value={key}
                  onChange={(v) => {
                    setKey(v)
                    setError(null)
                  }}
                  error={error}
                  errorId={errorId}
                  wrongAi={wrongAi}
                  onSwitch={choose}
                />
              ) : (
                <SignInPanel
                  provider={provider}
                  draft={signIn}
                  onDraft={patchSignIn}
                  pasting={pasting}
                  onPasting={(next) => {
                    setPasting(next)
                    patchSignIn({ file: "", paste: "" })
                  }}
                  more={more ?? holdsProject}
                  onMore={setMore}
                  holdsSignIn={holdsSignIn}
                  error={error}
                  errorId={errorId}
                />
              )}
              <SecurityNote />
            </div>
          )}

          {shownError && (
            <Alert id={errorId} variant="destructive" role="alert">
              <AlertDescription>{shownError}</AlertDescription>
            </Alert>
          )}
          <DialogFooter>
            {held && connection && (
              <Button type="button" variant="ghost" className="text-danger sm:me-auto" aria-busy={working || undefined} disabled={working} onClick={() => remove({}, true)}>
                Disconnect {connection.name}
              </Button>
            )}
            <DialogClose render={<Button type="button" variant="outline" disabled={working} />}>Cancel</DialogClose>
            {provider && (
              <Button type="submit" aria-busy={working || undefined} disabled={working}>
                {working ? (method === "key" ? `Checking with ${provider.by}…` : "Saving…") : held ? "Save changes" : `Connect ${provider.name}`}
              </Button>
            )}
          </DialogFooter>
        </form>
      </DialogPopup>
    </Dialog>
  )
}
