import { ArrowClockwise, Check, FolderPlus, GithubLogo, Lock, MagnifyingGlass, SpinnerGap, WarningCircle } from "@phosphor-icons/react"
import { useCallback, useEffect, useMemo, useRef, useState, type FormEvent, type RefObject } from "react"

import { api } from "@/api/client"
import type { CreateProjectResponse, GitHubRepo, GitHubReposResponse } from "@/api/types"
import { Alert, AlertDescription } from "@/components/cone-labs/alert"
import { Badge } from "@/components/cone-labs/badge"
import { ConnectGate, GITHUB_NOT_CONNECTED, isGitHubNotConnected, useCan } from "@/components/connect-gate"
import { Button } from "@/components/cone-labs/button"
import { EmptyState } from "@/components/empty-state"
import { Dialog, DialogClose, DialogFooter, DialogHeader, DialogPopup, DialogTitle } from "@/components/cone-labs/dialog"
import { Input } from "@/components/cone-labs/input"
import { Label } from "@/components/cone-labs/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/cone-labs/select"
import { toast } from "@/components/cone-labs/sonner"
import { Tabs, TabsList, TabsPanel, TabsTab } from "@/components/cone-labs/tabs"
import { readCache, writeCache } from "@/lib/cache"
import { parseGitHubRepoRef } from "@/lib/github-repo"
import { refreshProjects } from "@/lib/projects"
import { useApp } from "@/lib/store"
import { cn } from "@/lib/utils"

type ConnectMode = "github" | "init"

const initTypeOptions = [
  { value: "web-app", label: "Web application (React + Vite)" },
  { value: "web-blog", label: "Web blog (React + Vite)" },
]

const connectTypeOptions = [
  { value: "auto", label: "Auto-detect" },
  ...initTypeOptions,
]

function ConnectProjectDialogForm({
  onClose,
  inFlightRef,
  connectedProjects,
  onCreated,
  initialMode = "github",
  defaultTeam,
}: {
  onClose: () => void
  inFlightRef: RefObject<boolean>
  connectedProjects: string[]
  onCreated?: (projectName: string) => void
  initialMode?: ConnectMode
  defaultTeam?: string
}) {
  const teamsRaw = useApp((s) => s.home?.teams)
  const teams = useMemo(() => (teamsRaw ?? []).filter((t) => t.caps?.run ?? (t.role === "admin" || t.role === "developer")), [teamsRaw])
  const [chosenTeam, setChosenTeam] = useState(defaultTeam ?? "")
  const selectedTeam = teams.some((t) => t.slug === chosenTeam) ? chosenTeam : (teams[0]?.slug ?? "")
  const [mode, setMode] = useState<ConnectMode>(initialMode)
  const [repoInput, setRepoInput] = useState("")
  const [repoSearch, setRepoSearch] = useState("")
  const [customSlug, setCustomSlug] = useState("")
  const [initSlug, setInitSlug] = useState("")
  const [initType, setInitType] = useState("web-app")
  const [connectType, setConnectType] = useState("auto")
  const initialReposCache = readCache<GitHubReposResponse>("/api/github/repos")
  const [repos, setRepos] = useState<GitHubRepo[]>(() => (initialReposCache?.authenticated ? (initialReposCache.repos ?? []) : []))
  const [authNotice, setAuthNotice] = useState<string | null>(() =>
    initialReposCache && !initialReposCache.authenticated ? initialReposCache.error || GITHUB_NOT_CONNECTED : null,
  )
  const [fetchError, setFetchError] = useState<string | null>(null)
  const [loadingRepos, setLoadingRepos] = useState(() => initialReposCache === null)
  const can = useCan().createProject
  const gate = authNotice ?? (can.allowed ? null : GITHUB_NOT_CONNECTED)
  const [submitting, setSubmitting] = useState(false)
  const [submitError, setSubmitError] = useState<string | null>(null)
  const abortRef = useRef<AbortController | null>(null)
  const reqSeq = useRef(0)

  const applyReposResponse = useCallback((res: GitHubReposResponse) => {
    writeCache("/api/github/repos", res)
    if (!res.authenticated) {
      setRepos([])
      setFetchError(null)
      setAuthNotice(res.error || GITHUB_NOT_CONNECTED)
    } else {
      setAuthNotice(null)
      setFetchError(null)
      setRepos(res.repos ?? [])
    }
  }, [])

  const applyReposError = useCallback((err: unknown) => {
    setRepos([])
    if (isGitHubNotConnected(err)) {
      setFetchError(null)
      setAuthNotice(GITHUB_NOT_CONNECTED)
      return
    }
    setAuthNotice(null)
    setFetchError(err instanceof Error ? err.message : "Could not load GitHub repositories.")
  }, [])

  const loadRepos = useCallback(async () => {
    abortRef.current?.abort()
    const ctl = new AbortController()
    abortRef.current = ctl
    const seq = ++reqSeq.current
    setLoadingRepos(true)
    setAuthNotice(null)
    setFetchError(null)
    try {
      const res = await api.get<GitHubReposResponse>("/api/github/repos", ctl.signal)
      if (seq !== reqSeq.current) return
      applyReposResponse(res)
    } catch (err) {
      if (err instanceof DOMException && err.name === "AbortError") return
      if (seq !== reqSeq.current) return
      applyReposError(err)
    } finally {
      if (seq === reqSeq.current) {
        setLoadingRepos(false)
      }
    }
  }, [applyReposError, applyReposResponse])

  useEffect(() => {
    const ctl = new AbortController()
    abortRef.current = ctl
    const seq = ++reqSeq.current
    api.get<GitHubReposResponse>("/api/github/repos", ctl.signal).then(
      (res) => {
        if (ctl.signal.aborted || seq !== reqSeq.current) return
        applyReposResponse(res)
        setLoadingRepos(false)
      },
      (err: unknown) => {
        if (ctl.signal.aborted || seq !== reqSeq.current) return
        applyReposError(err)
        setLoadingRepos(false)
      },
    )
    return () => {
      ctl.abort()
    }
  }, [applyReposError, applyReposResponse])

  const switchMode = (next: ConnectMode) => {
    setMode(next)
    setSubmitError(null)
    if (next === "github") {
      void loadRepos()
    }
  }

  const connectedSet = new Set(connectedProjects)
  const q = repoSearch.trim().toLowerCase()
  const availableRepos = repos.filter((r) => {
    if (r.connectedProject && connectedSet.has(r.connectedProject)) return false
    if (!q) return true
    return `${r.fullName} ${r.description ?? ""} ${r.language ?? ""}`.toLowerCase().includes(q)
  })

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (inFlightRef.current) return
    setSubmitError(null)

    const fields: Record<string, string> = {}
    if (mode === "github") {
      const trimmedRepo = repoInput.trim()
      if (!trimmedRepo) {
        setSubmitError("Select a GitHub repository or enter owner/repo.")
        return
      }
      try {
        fields.repo = parseGitHubRepoRef(trimmedRepo).slug
      } catch (err) {
        setSubmitError(err instanceof Error ? err.message : "Enter a valid GitHub repository.")
        return
      }
      if (customSlug.trim()) fields.name = customSlug.trim()
      if (connectType !== "auto") fields.type = connectType
    } else {
      const slug = initSlug.trim()
      if (!slug) {
        setSubmitError("Enter a project name using lowercase letters, digits, and dashes.")
        return
      }
      fields.name = slug
      fields.type = initType
    }
    if (selectedTeam.trim()) {
      fields.team = selectedTeam.trim()
    }

    inFlightRef.current = true
    setSubmitting(true)
    try {
      const res = await api.post<CreateProjectResponse>("/api/projects", fields)
      await refreshProjects()
      toast.success(
        res.project.created
          ? `Initialized repository for ${res.project.name}.`
          : `Connected project ${res.project.name}.`,
      )
      onClose()
      onCreated?.(res.project.name)
    } catch (err) {
      setSubmitError(err instanceof Error ? err.message : "Could not set up the project repository.")
    } finally {
      inFlightRef.current = false
      setSubmitting(false)
    }
  }

  return (
    <Tabs
      value={mode}
      onValueChange={(next) => switchMode(next as ConnectMode)}
      render={<form onSubmit={(e) => void submit(e)} />}
      className="grid gap-4"
    >
      <DialogHeader>
        <DialogTitle>Add project</DialogTitle>
      </DialogHeader>

      <TabsList aria-label="Project source" className="w-full">
        <TabsTab value="github" disabled={submitting} className="text-xs">
          <GithubLogo className="size-3.5 shrink-0" aria-hidden />
          <span>Connect GitHub repo</span>
        </TabsTab>
        <TabsTab value="init" disabled={submitting} className="text-xs">
          <FolderPlus className="size-3.5 shrink-0" aria-hidden />
          <span>Create new project</span>
        </TabsTab>
      </TabsList>

      {submitError && (
        <Alert variant="destructive" role="alert">
          <WarningCircle aria-hidden />
          <AlertDescription>{submitError}</AlertDescription>
        </Alert>
      )}

      <TabsPanel value="github" className="grid gap-3">
        <div className="grid gap-1.5">
          <Label htmlFor="connect-repo-ref">GitHub repository</Label>
          <Input
            id="connect-repo-ref"
            value={repoInput}
            disabled={submitting}
            onChange={(e) => {
              setRepoInput(e.target.value)
              setSubmitError(null)
            }}
            placeholder="owner/repo or https://github.com/owner/repo"
            autoComplete="off"
            className="font-mono text-xs"
          />
        </div>

        {loadingRepos && (
          <div className="text-muted-foreground flex items-center gap-2 rounded-lg border px-3 py-2 text-xs">
            <SpinnerGap className="size-3.5 motion-safe:animate-spin motion-reduce:animate-pulse" aria-hidden />
            <span>Loading GitHub repositories…</span>
          </div>
        )}

        {fetchError && (
          <div className="bg-danger/10 text-danger flex items-center justify-between gap-2 rounded-lg border px-3 py-2 text-xs">
            <span>{fetchError}</span>
            <button
              type="button"
              disabled={loadingRepos}
              onClick={() => void loadRepos()}
              className="inline-flex items-center gap-1 font-medium underline"
            >
              <ArrowClockwise className="size-3" aria-hidden /> Retry
            </button>
          </div>
        )}

        {!loadingRepos && !authNotice && !fetchError && repos.length > 0 && (
          <div className="grid gap-1.5">
            <div className="flex items-center justify-between gap-2">
              <div className="relative flex-1">
                <MagnifyingGlass aria-hidden className="text-muted-foreground pointer-events-none absolute top-1/2 start-2.5 size-3.5 -translate-y-1/2" />
                <Input
                  aria-label="Filter repositories"
                  value={repoSearch}
                  onChange={(e) => setRepoSearch(e.target.value)}
                  placeholder="Filter your repositories…"
                  className="h-8 ps-8 text-xs"
                />
              </div>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                disabled={loadingRepos}
                onClick={() => void loadRepos()}
              >
                <ArrowClockwise className="size-3.5" aria-hidden /> Refresh
              </Button>
            </div>
            <div className="max-h-44 overflow-y-auto rounded-lg border divide-y">
              {availableRepos.length === 0 ? (
                <EmptyState variant="inline" icon={GithubLogo} title="No unconnected repository matches" className="justify-center px-3 py-4" />
              ) : (
                availableRepos.map((r) => {
                  const selected = repoInput.trim().toLowerCase() === r.fullName.toLowerCase()
                  return (
                    <button
                      key={r.fullName}
                      type="button"
                      disabled={submitting}
                      onClick={() => {
                        setRepoInput(r.fullName)
                        setSubmitError(null)
                      }}
                      className={cn(
                        "hover:bg-muted/60 flex w-full items-start gap-2 px-3 py-2 text-start transition-colors",
                        selected && "bg-muted",
                      )}
                    >
                      <Check className={cn("mt-0.5 size-3.5 shrink-0", selected ? "opacity-100" : "opacity-0")} aria-hidden />
                      <div className="min-w-0 flex-1">
                        <div className="flex items-center gap-1.5">
                          <span className="truncate font-mono text-xs font-medium">{r.fullName}</span>
                          {r.private && <Lock className="text-muted-foreground size-3 shrink-0" aria-label="Private" />}
                          {r.language && <Badge variant="outline" className="px-1 py-0 text-xs">{r.language}</Badge>}
                        </div>
                        {r.description && <p className="text-muted-foreground truncate text-xs">{r.description}</p>}
                      </div>
                    </button>
                  )
                })
              )}
            </div>
          </div>
        )}

        <div className="grid gap-3 sm:grid-cols-2">
          <div className="grid gap-1.5">
            <Label htmlFor="connect-repo-slug">Name (optional)</Label>
            <Input
              id="connect-repo-slug"
              value={customSlug}
              disabled={submitting}
              onChange={(e) => setCustomSlug(e.target.value)}
              placeholder="From repository"
              autoComplete="off"
              className="font-mono text-xs"
            />
          </div>
          <div className="grid gap-1.5">
            <Label id="connect-repo-type-label">Type</Label>
            <Select value={connectType} onValueChange={(v) => setConnectType(String(v))} items={connectTypeOptions}>
              <SelectTrigger aria-labelledby="connect-repo-type-label" className="w-full text-xs">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {connectTypeOptions.map((o) => (
                  <SelectItem key={o.value} value={o.value}>
                    {o.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </div>
      </TabsPanel>
      <TabsPanel value="init" className="grid gap-3">
        <div className="grid gap-1.5">
          <Label htmlFor="init-project-slug">Name</Label>
          <Input
            id="init-project-slug"
            value={initSlug}
            disabled={submitting}
            onChange={(e) => {
              setInitSlug(e.target.value)
              setSubmitError(null)
            }}
            placeholder="bakery-blog"
            autoComplete="off"
            className="font-mono text-xs"
          />
        </div>
        <div className="grid gap-1.5">
          <Label id="init-project-type-label">Template</Label>
          <Select value={initType} onValueChange={(v) => setInitType(String(v))} items={initTypeOptions}>
            <SelectTrigger aria-labelledby="init-project-type-label" className="w-full text-xs">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {initTypeOptions.map((o) => (
                <SelectItem key={o.value} value={o.value}>
                  {o.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      </TabsPanel>

      {teams.length > 0 && (
        <div className="grid gap-1.5">
          <Label id="connect-team-label">Team</Label>
          <Select value={selectedTeam} onValueChange={(v) => setChosenTeam(String(v ?? ""))}>
            <SelectTrigger aria-labelledby="connect-team-label" className="w-full text-xs">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {teams.map((t) => (
                <SelectItem key={t.slug} value={t.slug}>
                  {t.name} ({t.slug})
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      )}

      {gate && <ConnectGate reason={gate} action="Connect" onNavigate={onClose} />}
      <DialogFooter>
        <DialogClose render={<Button type="button" variant="outline" disabled={submitting} />}>Cancel</DialogClose>
        <Button type="submit" disabled={submitting || !can.allowed} aria-busy={submitting}>
          {submitting ? (
            <>
              <SpinnerGap className="size-4 motion-safe:animate-spin motion-reduce:animate-pulse" aria-hidden />
              {mode === "github" ? "Connecting…" : "Creating…"}
            </>
          ) : mode === "github" ? (
            "Connect repository"
          ) : (
            "Create repository"
          )}
        </Button>
      </DialogFooter>
    </Tabs>
  )
}

export function ConnectProjectDialog({
  open,
  onOpenChange,
  connectedProjects,
  onCreated,
  initialMode = "github",
  defaultTeam,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  connectedProjects: string[]
  onCreated?: (projectName: string) => void
  initialMode?: ConnectMode
  defaultTeam?: string
}) {
  const inFlightRef = useRef(false)
  return (
    <Dialog open={open} onOpenChange={(next) => { if (!inFlightRef.current) onOpenChange(next) }}>
      <DialogPopup containerClassName="max-w-xl gap-5 pb-0">
        {open && (
          <ConnectProjectDialogForm
            onClose={() => onOpenChange(false)}
            inFlightRef={inFlightRef}
            connectedProjects={connectedProjects}
            onCreated={onCreated}
            initialMode={initialMode}
            defaultTeam={defaultTeam}
          />
        )}
      </DialogPopup>
    </Dialog>
  )
}
