import { Buildings, LockKey } from "@phosphor-icons/react"
import { useCallback, useEffect, useState } from "react"
import { Link, useSearchParams } from "react-router"

import { ApiError, api } from "@/api/client"
import type { ConnectionKind, ConnectionTestResult, ConnectionView, ConnectionsPage } from "@/api/types"
import { ConnectDialog, type PastedKind } from "@/components/account/connections/connect-dialog"
import { DeployDialog, type DeployProvider } from "@/components/account/connections/deploy-dialog"
import { isDeployKind } from "@/components/account/connections/model"
import { connectionItemClass, connectionListClass, ConnectionRow, TestOutcome } from "@/components/account/connections/row"
import { SecurityNote } from "@/components/account/connections/trust"
import { GitHubAppCheck } from "@/components/github-owners"
import { Alert, AlertDescription, AlertTitle } from "@/components/cone-labs/alert"
import { Button } from "@/components/cone-labs/button"
import { toast } from "@/components/cone-labs/sonner"
import { Tip } from "@/components/cone-labs/tooltip"
import { ErrorState, PageBody, PageHeader, PageSkeleton } from "@/components/page"
import { StatusDot } from "@/components/status"
import { Tile } from "@/components/ui-kit"
import { useDetailed, useTopBarViewSwitch } from "@/components/view-switch"
import { readCache, writeCache } from "@/lib/cache"
import { githubLinkUrl, githubOutcome } from "@/lib/github-signin"
import { useApp } from "@/lib/store"
import { AI_PROVIDERS, isAiProviderId, providerHeld, type AiProvider } from "@/lib/ai-providers"
import { openConnectAI, useOnConnectionsChanged } from "@/lib/connect-ai"

const path = "/api/connections"

const githubConnectUrl = `${githubLinkUrl}&return=connections`

export function ConnectionsPanel({ compact = false }: { compact?: boolean }) {
  const detailed = useDetailed() && !compact
  const [params, setParams] = useSearchParams()
  const [page, setPage] = useState<ConnectionsPage | null>(() => readCache<ConnectionsPage>(path))
  const [loadError, setLoadError] = useState<ApiError | null>(null)
  const [reloadGen, setReloadGen] = useState(0)
  const [editing, setEditing] = useState<PastedKind | null>(null)
  const [tests, setTests] = useState<Partial<Record<ConnectionKind, ConnectionTestResult[] | "testing">>>({})
  const returned = githubOutcome(params.get("github"))

  const [deploying, setDeploying] = useState<DeployProvider | null>(null)
  useEffect(() => {
    const ctl = new AbortController()
    api
      .get<ConnectionsPage>(path, ctl.signal)
      .then((next) => {
        if (ctl.signal.aborted) return
        writeCache(path, next)
        setPage(next)
        setLoadError(null)
        void api.session().then((s) => useApp.getState().setSession(s)).catch(() => undefined)
      })
      .catch((err: unknown) => {
        if (ctl.signal.aborted) return
        setLoadError(err instanceof ApiError ? err : new ApiError(0, "Could not load your connections."))
      })
    return () => ctl.abort()
  }, [reloadGen])

  useOnConnectionsChanged(useCallback(() => setReloadGen((n) => n + 1), []))

  const wanted = params.get("connect")
  useEffect(() => {
    if (wanted === null) return
    if (wanted === "ai" || isAiProviderId(wanted)) openConnectAI(isAiProviderId(wanted) ? wanted : null)
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev)
        next.delete("connect")
        return next
      },
      { replace: true },
    )
  }, [wanted, setParams])

  if (!page && loadError) return <ErrorState error={loadError} onRetry={() => setReloadGen((n) => n + 1)} />
  if (!page) return <PageSkeleton rows={3} />
  const list = page.connections ?? []
  const own = list.filter((c) => !isDeployKind(c.kind))
  const deploy = list.filter((c) => isDeployKind(c.kind))
  const deployingTo = deploying ? deploy.find((c) => c.kind === deploying) : undefined

  const pasted = editing ? list.find((c) => c.kind === editing) : undefined
  const test = async (kind: ConnectionKind) => {
    setTests((t) => ({ ...t, [kind]: "testing" }))
    try {
      const res = await api.post<{ results: ConnectionTestResult[] }>(`/api/connections/${kind}/test`)
      setTests((t) => ({ ...t, [kind]: res.results }))
    } catch (err) {
      setTests((t) => ({ ...t, [kind]: [{ field: kind, title: "Test", ok: false, verified: false, message: err instanceof Error ? err.message : "The test did not run." }] }))
    }
  }
  const dismissReturn = () => {
    const next = new URLSearchParams(params)
    next.delete("github")
    setParams(next, { replace: true })
  }

  const sealTip = "Set T12_PROJECT_ENV_KEY on the server before saving connections."
  const actionOf = (c: ConnectionView) => {
    const testing = tests[c.kind] === "testing"
    const check = c.connected && !c.reconnect && (
      <Button
        type="button"
        variant="ghost"
        size="sm"
        aria-busy={testing || undefined}
        disabled={testing}
        onClick={() => void test(c.kind)}
        aria-label={`Test ${c.name} connection`}
      >
        Test
      </Button>
    )
    if (c.kind === "github") {
      if (!page.githubSignIn) return null
      return (
        <>
          {check}
          <Button render={<a href={githubConnectUrl} />} nativeButton={false} variant={c.connected && !c.reconnect ? "outline" : "default"} size="sm">
            {c.reconnect ? "Sign in again" : c.connected ? "Reconnect" : "Connect GitHub"}
          </Button>
        </>
      )
    }
    const manageButton = isDeployKind(c.kind) ? (
      <Button
        type="button"
        variant={c.connected ? "outline" : "default"}
        size="sm"
        focusableWhenDisabled
        disabled={!page.sealing}
        onClick={() => setDeploying(c.kind as DeployProvider)}
        aria-label={`${c.connected ? "Manage" : "Connect"} ${c.name}`}
      >
        {c.connected ? "Manage" : "Connect"}
      </Button>
    ) : (
      <Button
        type="button"
        variant={c.connected ? "outline" : "default"}
        size="sm"
        focusableWhenDisabled
        disabled={!page.sealing}
        onClick={() => setEditing(c.kind as PastedKind)}
        aria-label={`${c.connected ? "Manage" : "Connect"} ${c.name}`}
      >
        {c.connected ? "Manage" : "Connect"}
      </Button>
    )
    return (
      <>
        {check}
        {!page.sealing ? <Tip label={sealTip}>{manageButton}</Tip> : manageButton}
      </>
    )
  }

  const github = own.filter((c) => c.kind === "github")
  const providerAction = (p: AiProvider, held: boolean) => {
    const testing = tests[p.kind] === "testing"
    if (!held) {
      const connect = (
        <Button type="button" size="sm" focusableWhenDisabled disabled={!page.sealing} onClick={() => openConnectAI(p.id)} aria-label={`Connect ${p.name}`}>
          Connect
        </Button>
      )
      return !page.sealing ? <Tip label={sealTip}>{connect}</Tip> : connect
    }
    return (
      <>
        <Button type="button" variant="ghost" size="sm" aria-busy={testing || undefined} disabled={testing} onClick={() => void test(p.kind)} aria-label={`Test ${p.name} connection`}>
          Test
        </Button>
        <Button type="button" variant="outline" size="sm" focusableWhenDisabled disabled={!page.sealing} onClick={() => setEditing(p.kind as PastedKind)} aria-label={`Manage ${p.name}`}>
          Manage
        </Button>
      </>
    )
  }
  const providerRows = AI_PROVIDERS.flatMap((p) => {
    const conn = list.find((c) => c.kind === p.kind)
    if (!conn) return []
    const held = providerHeld(p, list)
    const mine = held ? (conn.provides ?? []).filter((part) => p.held.includes(part.field)) : []
    const tested = tests[p.kind]
    const results = held && Array.isArray(tested) ? tested.filter((r) => p.id === "gemini" || p.held.includes(r.field)) : undefined
    return [{ p, held, view: { ...conn, name: p.name, connected: held, provides: mine, licence: p.id === "gemini" ? conn.licence : undefined } satisfies ConnectionView, results, testing: held && tested === "testing" }]
  })
  const ownCount = github.length + providerRows.length
  const ownConnected = github.filter((c) => c.connected && !c.reconnect).length + providerRows.filter((r) => r.held).length

  const ownList = (
    <ul aria-label="Your connections" className={connectionListClass}>
      {github.map((c) => (
        <ConnectionRow
          key={c.kind}
          connection={c}
          unavailable={!page.githubSignIn}
          detailed={detailed}
          action={actionOf(c)}
          outcome={<TestOutcome results={Array.isArray(tests[c.kind]) ? (tests[c.kind] as ConnectionTestResult[]) : undefined} testing={tests[c.kind] === "testing"} />}
        />
      ))}
      {providerRows.map(({ p, held, view, results, testing }) => (
        <ConnectionRow key={p.id} connection={view} detailed={detailed} description={p.usedFor} action={providerAction(p, held)} outcome={<TestOutcome results={results} testing={testing} />} />
      ))}
    </ul>
  )

  return (
    <div className="space-y-6">
      {returned && (
        <Alert variant={returned.ok ? "default" : "destructive"} role={returned.ok ? "status" : "alert"}>
          <AlertDescription className="flex flex-wrap items-center justify-between gap-2">
            <span>{returned.ok ? "GitHub is connected." : returned.message}</span>
            <Button type="button" variant="ghost" size="sm" onClick={dismissReturn}>
              Dismiss
            </Button>
          </AlertDescription>
        </Alert>
      )}
      {!page.sealing && (
        <Alert variant="destructive">
          <LockKey aria-hidden />
          <AlertTitle>Connections cannot be saved yet</AlertTitle>
          <AlertDescription>The Operator sets T12_PROJECT_ENV_KEY, then you can connect.</AlertDescription>
        </Alert>
      )}
      {compact ? (
        ownList
      ) : (
        <Tile id="connections-own" title="Your connections" meta={`${ownConnected}/${ownCount}`}>
          {ownList}
        </Tile>
      )}
      {!compact && page.canDeploy && deploy.length > 0 && (
        <Tile id="connections-deploy" title="Deploy" meta={`${deploy.filter((c) => c.connected).length}/${deploy.length}`}>
          <p className="text-muted-foreground text-xs text-pretty">Put a released project on your own account and your own domain, with no limits from the factory. With none connected, a release stays a dry run.</p>
          <ul aria-label="Deploy" className={connectionListClass}>
            {deploy.map((c) => (
              <ConnectionRow
                key={c.kind}
                connection={c}
                detailed={detailed}
                action={actionOf(c)}
                outcome={<TestOutcome results={Array.isArray(tests[c.kind]) ? (tests[c.kind] as ConnectionTestResult[]) : undefined} testing={tests[c.kind] === "testing"} />}
              />
            ))}
          </ul>
        </Tile>
      )}
      <GitHubAppCheck active={list.some((c) => c.kind === "github" && c.connected && !c.reconnect)} />
      {!compact && (
        <div className="space-y-1">
          <SecurityNote />
          {page.shared && <p className="text-muted-foreground text-xs text-pretty">As an Operator, your runs fall back to the factory's GitHub account when yours is missing. Gemini, Claude and GPT always run on your own.</p>}
        </div>
      )}
      {pasted && editing && (
        <ConnectDialog
          connection={pasted}
          kind={editing}
          onOpenChange={(open) => {
            if (!open) setEditing(null)
          }}
          onChanged={(notice) => {
            toast.success(notice)
            setTests({})
            setReloadGen((n) => n + 1)
          }}
        />
      )}
      {deployingTo && deploying && (
        <DeployDialog
          connection={deployingTo}
          provider={deploying}
          onOpenChange={(open) => {
            if (!open) setDeploying(null)
          }}
          onChanged={(notice) => {
            toast.success(notice)
            setTests({})
            setReloadGen((n) => n + 1)
          }}
        />
      )}
    </div>
  )
}

function TeamPrompt() {
  const home = useApp((s) => s.home)
  if (!home || (home.teams?.length ?? 0) > 0) return null
  return (
    <div className="mt-6">
      <Tile id="connections-team" title="Next step">
        <ul aria-label="Next step" className={connectionListClass}>
          <li className={connectionItemClass}>
            <span className="text-muted-foreground mt-0.5 shrink-0" aria-hidden>
              <Buildings className="size-5" aria-hidden />
            </span>
            <div className="flex min-w-0 flex-1 flex-wrap items-center justify-between gap-x-4 gap-y-3">
              <div className="flex flex-wrap items-center gap-x-2.5 gap-y-0.5">
                <h3 className="text-sm font-medium">Team</h3>
                <span className="text-muted-foreground inline-flex items-center gap-1.5 text-xs">
                  <StatusDot tone="neutral" />
                  None yet
                </span>
              </div>
              <Button render={<Link to="/welcome/team" />} nativeButton={false} variant="outline" size="sm">
                Set up a team
              </Button>
            </div>
          </li>
        </ul>
      </Tile>
    </div>
  )
}

export function ConnectionsPageView() {
  useTopBarViewSwitch()
  return (
    <PageBody>
      <PageHeader title="Connections" />
      <ConnectionsPanel />
      <TeamPrompt />
    </PageBody>
  )
}
