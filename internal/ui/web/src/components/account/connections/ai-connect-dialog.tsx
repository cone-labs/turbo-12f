import { ArrowLeft, ArrowSquareOut, CheckCircle, Sparkle } from "@phosphor-icons/react"
import { useState, type SyntheticEvent } from "react"

import { api, ApiError } from "@/api/client"
import type { ConnectionView } from "@/api/types"
import { SecurityNote } from "@/components/account/connections/trust"
import { Alert, AlertDescription } from "@/components/cone-labs/alert"
import { Button } from "@/components/cone-labs/button"
import { Dialog, DialogClose, DialogFooter, DialogHeader, DialogPopup, DialogTitle } from "@/components/cone-labs/dialog"
import { Input } from "@/components/cone-labs/input"
import { Label } from "@/components/cone-labs/label"
import { AI_PROVIDERS, aiProvider, guessProvider, providerHeld, type AiProviderId } from "@/lib/ai-providers"
import { cn } from "@/lib/utils"

const errorId = "connect-ai-error"

/**
 * Connect Gemini, Claude or GPT without a terminal: pick the AI, open the provider's key page, paste the key. The
 * server asks the provider whether the key works before it keeps it, so a typo is caught here, not in a failed run.
 */
export function AiConnectDialog({
  connections,
  initial,
  onOpenChange,
  onConnected,
  onAdvanced,
}: {
  connections: readonly ConnectionView[]
  initial: AiProviderId | null
  onOpenChange: (open: boolean) => void
  onConnected: (notice: string) => void
  /** The sign-in file and Google Cloud project ways, for people who already have one. */
  onAdvanced: (kind: "agy" | "omp") => void
}) {
  const [choice, setChoice] = useState<AiProviderId | null>(initial)
  const [key, setKey] = useState("")
  const [working, setWorking] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const provider = choice ? aiProvider(choice) : null
  const looksLike = provider && key.trim() !== "" ? guessProvider(key) : null
  const wrongAi = looksLike && looksLike.id !== provider?.id ? looksLike : null

  const close = (next: boolean) => {
    if (working) return
    onOpenChange(next)
  }

  const choose = (id: AiProviderId | null) => {
    setChoice(id)
    setKey("")
    setError(null)
  }

  const submit = async (e: SyntheticEvent<HTMLFormElement>) => {
    e.preventDefault()
    if (!provider) return
    if (key.trim() === "") {
      setError(`Paste your ${provider.name} key first.`)
      return
    }
    setWorking(true)
    setError(null)
    try {
      const res = await api.post<{ notice?: string }>(`/api/connections/${provider.kind}`, { [provider.field]: key.trim(), check: "1" })
      onConnected(res.notice ?? `${provider.name} is connected.`)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "That did not save. Try again.")
      setWorking(false)
    }
  }

  return (
    <Dialog open onOpenChange={close}>
      <DialogPopup className="sm:max-w-lg" containerClassName="sm:max-w-lg gap-5" showCloseButton={false}>
        <form onSubmit={submit} className="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-4" autoComplete="off">
          <DialogHeader>
            <DialogTitle>{provider ? `Connect ${provider.name}` : "Connect an AI"}</DialogTitle>
          </DialogHeader>

          {!provider ? (
            <div className="grid gap-3 transition-opacity spring-effects-default starting:opacity-0">
              <p className="text-muted-foreground text-sm text-pretty">Pick the AI you want to use. You pay the company for what you use; nothing runs on a shared account.</p>
              <div role="group" aria-label="Choose an AI" className="grid gap-2">
                {AI_PROVIDERS.map((p) => {
                  const held = providerHeld(p, connections)
                  return (
                    <button
                      key={p.id}
                      type="button"
                      onClick={() => choose(p.id)}
                      className="hover:bg-accent focus-visible:outline-ring flex items-center gap-3 rounded-xl border p-3 text-start transition-colors spring-effects-default outline-none focus-visible:outline-2 focus-visible:outline-offset-2"
                    >
                      <span className="bg-muted grid size-9 shrink-0 place-items-center rounded-full" aria-hidden>
                        <Sparkle className="size-5" />
                      </span>
                      <span className="grid min-w-0 flex-1 leading-tight">
                        <span className="text-sm font-medium">{p.name}</span>
                        <span className="text-muted-foreground text-xs">by {p.by}</span>
                      </span>
                      {held && (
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
            <div className="grid min-w-0 gap-4 transition-opacity spring-effects-default starting:opacity-0">
              <Button type="button" variant="ghost" size="sm" className="-ms-2 w-fit" disabled={working} onClick={() => choose(null)}>
                <ArrowLeft aria-hidden /> All AIs
              </Button>
              <ol className="grid gap-4 text-sm">
                <li className="grid gap-2">
                  <span className="font-medium">1. Get a key from {provider.by}</span>
                  <span className="text-muted-foreground text-pretty">{provider.steps[0]}</span>
                  <Button render={<a href={provider.keyPage.href} target="_blank" rel="noopener noreferrer" />} nativeButton={false} variant="outline" size="sm" className="w-fit">
                    {provider.keyPage.label} <ArrowSquareOut aria-hidden />
                  </Button>
                </li>
                <li className="grid gap-1">
                  <span className="font-medium">2. Copy the key</span>
                  <span className="text-muted-foreground text-pretty">{provider.steps[1]}</span>
                </li>
                <li className="grid gap-2">
                  <Label htmlFor="connect-ai-key" className="font-medium">
                    3. Paste it here
                  </Label>
                  <Input
                    id="connect-ai-key"
                    type="password"
                    value={key}
                    onChange={(e) => {
                      setKey(e.target.value)
                      setError(null)
                    }}
                    autoFocus
                    autoComplete="off"
                    spellCheck={false}
                    placeholder={provider.placeholder}
                    aria-label={provider.keyLabel}
                    aria-invalid={Boolean(error) || undefined}
                    aria-describedby={error ? errorId : undefined}
                  />
                  {wrongAi && (
                    <p role="status" className="text-warning flex flex-wrap items-center gap-x-2 text-xs">
                      This looks like a {wrongAi.name} key.
                      <button type="button" className="text-foreground underline underline-offset-4" onClick={() => choose(wrongAi.id)}>
                        Connect {wrongAi.name} instead
                      </button>
                    </p>
                  )}
                </li>
              </ol>
              <SecurityNote />
            </div>
          )}

          {error && (
            <Alert id={errorId} variant="destructive" role="alert">
              <AlertDescription>{error}</AlertDescription>
            </Alert>
          )}
          <DialogFooter className={cn(provider && "sm:justify-between")}>
            {provider && (
              <Button type="button" variant="ghost" size="sm" disabled={working} className="sm:me-auto" onClick={() => onAdvanced(provider.kind)}>
                I have a sign-in file
              </Button>
            )}
            <DialogClose render={<Button type="button" variant="outline" disabled={working} />}>Cancel</DialogClose>
            {provider && (
              <Button type="submit" aria-busy={working || undefined} disabled={working}>
                {working ? `Checking with ${provider.by}…` : `Connect ${provider.name}`}
              </Button>
            )}
          </DialogFooter>
        </form>
      </DialogPopup>
    </Dialog>
  )
}
