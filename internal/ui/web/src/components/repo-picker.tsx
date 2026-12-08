import { ArrowClockwise, CaretDown, CaretUpDown, Check, Folder, GithubLogo, Lock, Plus, X } from "@phosphor-icons/react"
import { useCallback, useEffect, useRef, useState } from "react"

import { api } from "@/api/client"
import type { GitHubRepo, GitHubReposResponse } from "@/api/types"
import { Badge } from "@/components/cone-labs/badge"
import { Button } from "@/components/cone-labs/button"
import { ConnectGate, GITHUB_NOT_CONNECTED, isGitHubNotConnected } from "@/components/connect-gate"
import { Command, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from "@/components/cone-labs/command"
import { Label } from "@/components/cone-labs/label"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/cone-labs/popover"
import { readCache, writeCache } from "@/lib/cache"
import { LanguageBar, LanguageMark, repoLanguages } from "@/components/language-mark"
import { parseGitHubRepoRef } from "@/lib/github-repo"
import { cn } from "@/lib/utils"
import { Tip } from "@/components/cone-labs/tooltip"
import { ProblemSummaryList } from "@/components/conversation/technical-details"
import { classifyError } from "@/lib/error-guidance"
import { useApp } from "@/lib/store"

export type RepoTarget =
  | { kind: "none" }
  | { kind: "project"; project: string; repo?: string }
  | { kind: "repo"; repo: string; project?: string }

export function repoTargetLabel(target: RepoTarget): string {
  switch (target.kind) {
    case "none":
      return "New project"
    case "repo":
      return target.repo
    case "project":
      return target.project || "Select project"
  }
}

/** What a row says about its repository at the right edge: private, archived, and what it is written in. */
function RepoTail({ repo }: { repo?: GitHubRepo }) {
  if (!repo) return null
  const languages = repoLanguages(repo)
  return (
    <div className="flex shrink-0 items-center gap-2">
      {repo.private && <Lock className="text-muted-foreground size-3" aria-label="Private" />}
      {repo.archived && <span className="text-muted-foreground text-xs">archived</span>}
      {languages.length > 0 && (
        <div className="flex items-center gap-1.5" data-testid="repo-languages">
          <div className="flex items-center gap-0.5">
            {languages.map((l) => (
              <LanguageMark key={l.name} language={l} className="size-3.5" />
            ))}
          </div>
          <LanguageBar languages={languages} className="w-10" />
        </div>
      )}
    </div>
  )
}

const LINK_LIKE = /:\/\/|github\.com|^git@/i

/** What the search box holds when it is a repository: its slug, a message when it is a broken link, or nothing when it is a plain search. */
function repoRefOf(text: string): { slug: string; error?: undefined } | { slug?: undefined; error: string } | null {
  try {
    return { slug: parseGitHubRepoRef(text).slug }
  } catch (err) {
    return LINK_LIKE.test(text) ? { error: err instanceof Error ? err.message : "Enter a valid GitHub repository." } : null
  }
}

/** GitHub could not be listed: say what happened and what to do in the factory's words, never the raw transport error. */
function RepoLoadError({ message, loading, onRetry }: { message: string; loading: boolean; onRetry: () => void }) {
  const operator = useApp((s) => s.session?.signedIn === true && s.session.operator)
  const guidance = classifyError(message, { phase: "load", isOperator: operator })
  return (
    <div role="alert" className="bg-card relative m-1 overflow-hidden rounded-lg border">
      <span aria-hidden className="kerb-danger absolute inset-y-0 inset-s-0 w-1" />
      <div className="grid justify-items-start gap-2 py-2.5 pe-3 ps-4">
        <ProblemSummaryList what={guidance.what} why={guidance.why} nextAction={guidance.nextAction} className="text-xs" />
        <Button type="button" size="xs" variant="outline" disabled={loading} onClick={onRetry}>
          <ArrowClockwise aria-hidden /> Retry
        </Button>
      </div>
    </div>
  )
}

export function RepoPicker({
  target,
  onChange,
  projects,
  projectRepos,
  canConnect,
  disabled = false,
  variant = "field",
  onConnectProject,
  onCreateProject,
}: {
  target: RepoTarget
  onChange: (next: RepoTarget) => void
  projects: string[]
  projectRepos?: Record<string, string>
  canConnect: boolean
  disabled?: boolean
  variant?: "field" | "inline"
  onConnectProject?: () => void
  onCreateProject?: () => void
}) {
  const [open, setOpen] = useState(false)
  const initialCache = canConnect ? readCache<GitHubReposResponse>("/api/github/repos") : null
  const [repos, setRepos] = useState<GitHubRepo[]>(() => (initialCache?.authenticated ? (initialCache.repos ?? []) : []))
  const [loaded, setLoaded] = useState(() => initialCache !== null)
  const [loading, setLoading] = useState(false)
  const [authNotice, setAuthNotice] = useState<string | null>(() =>
    initialCache && !initialCache.authenticated ? initialCache.error || GITHUB_NOT_CONNECTED : null,
  )
  const [fetchError, setFetchError] = useState<string | null>(null)
  const [search, setSearch] = useState("")
  const reqSeq = useRef(0)
  const abortRef = useRef<AbortController | null>(null)

  useEffect(
    () => () => {
      abortRef.current?.abort()
    },
    [],
  )

  const applyReposResult = useCallback((res: GitHubReposResponse) => {
    setLoaded(true)
    if (!res.authenticated) {
      setRepos([])
      setAuthNotice(res.error || GITHUB_NOT_CONNECTED)
    } else {
      setAuthNotice(null)
      setRepos(res.repos ?? [])
    }
  }, [])

  const loadRepos = useCallback(
    async (background = false) => {
      if (!canConnect) return
      const cached = readCache<GitHubReposResponse>("/api/github/repos")
      if (cached) {
        applyReposResult(cached)
      }
      abortRef.current?.abort()
      const controller = new AbortController()
      abortRef.current = controller
      const seq = ++reqSeq.current
      if (!background || !cached) setLoading(true)
      setFetchError(null)
      try {
        const res = await api.get<GitHubReposResponse>("/api/github/repos", controller.signal)
        if (seq !== reqSeq.current) return
        writeCache("/api/github/repos", res)
        applyReposResult(res)
      } catch (err) {
        if (err instanceof DOMException && err.name === "AbortError") return
        if (seq !== reqSeq.current) return
        setLoaded(true)
        if (isGitHubNotConnected(err)) {
          setRepos([])
          setAuthNotice(GITHUB_NOT_CONNECTED)
        } else if (!cached) {
          setAuthNotice(null)
          setFetchError(err instanceof Error ? err.message : "Could not load GitHub repositories.")
        }
      } finally {
        if (seq === reqSeq.current) {
          setLoading(false)
        }
      }
    },
    [applyReposResult, canConnect],
  )

  const handleOpenChange = (nextOpen: boolean) => {
    setOpen(nextOpen)
    setSearch("")
    if (nextOpen && canConnect && !loading) {
      void loadRepos(loaded)
    }
  }

  const fallbackTarget = (): RepoTarget => {
    const first = projects[0]
    if (first) return { kind: "project", project: first, repo: projectRepos?.[first] }
    return { kind: "none" }
  }

  const findConnectedProject = (slug: string): string | undefined => {
    const lower = slug.toLowerCase()
    for (const name of projects) {
      if (projectRepos?.[name]?.toLowerCase() === lower) return name
    }
    return undefined
  }

  const applyRepo = (raw: string) => {
    const parsed = parseGitHubRepoRef(raw)
    onChange({ kind: "repo", repo: parsed.slug, project: findConnectedProject(parsed.slug) })
    setOpen(false)
  }

  const connectedSet = new Set(projects)
  const projectSlugs = new Set(projects.flatMap((p) => (projectRepos?.[p] ? [projectRepos[p].toLowerCase()] : [])))
  const repoOfProject = (p: string): GitHubRepo | undefined => {
    const slug = projectRepos?.[p]?.toLowerCase()
    return repos.find((r) => r.connectedProject === p || (slug !== undefined && r.fullName.toLowerCase() === slug))
  }
  const visibleGitHubRepos = canConnect
    ? repos.filter((r) => !(r.connectedProject && connectedSet.has(r.connectedProject)) && !projectSlugs.has(r.fullName.toLowerCase()))
    : []

  const targetHasGitHub = target.kind === "repo" || (target.kind === "project" && Boolean(target.repo))

  const inline = variant === "inline"
  const query = search.trim()
  const pasted = canConnect && query ? repoRefOf(query) : null

  const popover = (
    <Popover open={open} onOpenChange={handleOpenChange}>
      <PopoverTrigger
        render={
          inline ? (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              role="combobox"
              aria-expanded={open}
              aria-label="Project"
              disabled={disabled}
              className="text-foreground hover:bg-muted/80 min-h-7 max-w-44 justify-start gap-1.5 rounded-md px-2 py-1 font-mono text-xs font-medium @xl/main:max-w-60"
            />
          ) : (
            <Button
              type="button"
              variant="outline"
              role="combobox"
              aria-expanded={open}
              aria-labelledby="project-label"
              disabled={disabled}
              className="w-full justify-between font-mono text-xs sm:w-64 sm:text-sm"
            />
          )
        }
      >
        {inline ? (
          <>
            {target.kind === "repo" ? (
              <GithubLogo className="size-3.5 shrink-0" aria-hidden />
            ) : (
              <Folder className="size-3.5 shrink-0" aria-hidden />
            )}
            <span className="min-w-0 truncate">{repoTargetLabel(target)}</span>
            <CaretDown className="text-muted-foreground size-3 shrink-0 opacity-70" aria-hidden />
          </>
        ) : (
          <>
            <span className="flex min-w-0 items-center gap-1.5 truncate">
              {targetHasGitHub && <GithubLogo className="size-3.5 shrink-0" aria-hidden />}
              <span className="truncate">{repoTargetLabel(target)}</span>
            </span>
            <CaretUpDown className="text-muted-foreground ms-2 size-3.5 shrink-0" aria-hidden />
          </>
        )}
      </PopoverTrigger>
      <PopoverContent
        align="start"
        side="bottom"
        sideOffset={6}
        collisionAvoidance={{ side: "none" }}
        className="w-[min(24rem,calc(100vw-2rem))] max-h-[min(28rem,var(--available-height,28rem))] overflow-hidden p-0"
      >
        <Command className="rounded-lg [&_[data-slot=command-input-wrapper]]:p-1">
          <CommandInput
            aria-label="Search projects or repos"
            placeholder={canConnect ? "Search projects, or paste a GitHub link…" : "Search projects…"}
            value={search}
            onValueChange={setSearch}
            aria-invalid={Boolean(pasted?.error)}
            onPaste={(e) => {
              const text = e.clipboardData.getData("text").trim()
              if (!canConnect || !repoRefOf(text)?.slug) return
              e.preventDefault()
              applyRepo(text)
            }}
            endAdornment={
              canConnect && (
                <Tip label="Refresh GitHub repositories">
                  <button
                    type="button"
                    disabled={loading}
                    aria-label="Refresh repositories"
                    aria-busy={loading}
                    onClick={() => void loadRepos(false)}
                    className="text-muted-foreground hover:text-foreground hover:bg-muted grid size-7 shrink-0 place-items-center rounded-md transition-colors disabled:opacity-50"
                  >
                    <ArrowClockwise className={cn("size-3.5", loading && "motion-safe:animate-spin motion-reduce:animate-pulse")} aria-hidden />
                  </button>
                </Tip>
              )
            }
          />
          {pasted?.error && (
            <p role="alert" className="text-danger border-b px-3 py-1.5 text-xs text-pretty">
              {pasted.error}
            </p>
          )}
          <CommandList className="max-h-56">
            {authNotice && <ConnectGate reason={authNotice} action="Connect" onNavigate={() => setOpen(false)} className="px-3 py-2 text-xs" />}
            {fetchError && <RepoLoadError message={fetchError} loading={loading} onRetry={() => void loadRepos(false)} />}
            {!loading && !authNotice && !fetchError && <CommandEmpty>No matching project or repository.</CommandEmpty>}
            <CommandGroup>
              {pasted?.slug && (
                <CommandItem value={`${query} use repo`} className="gap-2 py-1" onSelect={() => applyRepo(query)}>
                  <GithubLogo className="size-3.5 shrink-0" aria-hidden />
                  <span className="min-w-0 truncate font-mono text-xs">Use {pasted.slug}</span>
                </CommandItem>
              )}
              <CommandItem
                value="new project auto suggested name"
                className="gap-2 py-1"
                onSelect={() => {
                  onChange({ kind: "none" })
                  setOpen(false)
                }}
              >
                <Check className={cn("size-3.5 shrink-0", target.kind === "none" ? "opacity-100" : "opacity-0")} aria-hidden />
                <span className="truncate text-xs font-medium">New project</span>
              </CommandItem>
              {projects.map((p) => {
                const repoSlug = projectRepos?.[p]
                const repo = repoOfProject(p)
                const selected = target.kind === "project" && target.project === p
                const [owner, repoName] = repoSlug?.split("/") ?? []
                return (
                  <CommandItem
                    key={`prod:${p}`}
                    value={`project ${p} ${repoSlug ?? ""} ${repo ? repoLanguages(repo).map((l) => l.name).join(" ") : ""}`}
                    className="gap-2 py-1"
                    onSelect={() => {
                      onChange({ kind: "project", project: p, repo: repoSlug })
                      setOpen(false)
                    }}
                  >
                    <Check className={cn("size-3.5 shrink-0", selected ? "opacity-100" : "opacity-0")} aria-hidden />
                    <div className="flex min-w-0 flex-1 items-baseline gap-1.5 font-mono text-xs">
                      {owner && repoName === p ? (
                        <span className="min-w-0 truncate">
                          <span className="text-muted-foreground">{owner}/</span>
                          <span className="font-medium">{p}</span>
                        </span>
                      ) : (
                        <>
                          <span className="truncate font-medium">{p}</span>
                          {repoSlug && <span className="text-muted-foreground truncate">{repoSlug}</span>}
                        </>
                      )}
                    </div>
                    <RepoTail repo={repo} />
                  </CommandItem>
                )
              })}
              {visibleGitHubRepos.map((r) => {
                const selected = target.kind === "repo" && target.repo.toLowerCase() === r.fullName.toLowerCase()
                return (
                  <CommandItem
                    key={`repo:${r.fullName}`}
                    value={`repo ${r.fullName} ${r.description ?? ""} ${repoLanguages(r).map((l) => l.name).join(" ")}`}
                    className="gap-2 py-1"
                    onSelect={() => {
                      onChange({ kind: "repo", repo: r.fullName, project: r.connectedProject })
                      setOpen(false)
                    }}
                  >
                    <Check className={cn("size-3.5 shrink-0", selected ? "opacity-100" : "opacity-0")} aria-hidden />
                    <span className="min-w-0 flex-1 truncate font-mono text-xs">
                      <span className="text-muted-foreground">{r.owner}/</span>
                      <span className="font-medium">{r.name}</span>
                    </span>
                    <RepoTail repo={r} />
                  </CommandItem>
                )
              })}
            </CommandGroup>
            {canConnect && loading && repos.length === 0 && !authNotice && !fetchError && (
              <div className="space-y-1 px-3 py-2" aria-busy="true" aria-label="Loading GitHub repositories">
                <div className="bg-muted h-5 animate-pulse rounded-md" />
                <div className="bg-muted h-5 animate-pulse rounded-md opacity-70" />
              </div>
            )}
          </CommandList>
        </Command>
        {canConnect && (onCreateProject || onConnectProject) && (
          <div className="flex items-center gap-1 border-t p-1.5">
            {onCreateProject && (
              <Button
                type="button"
                variant="ghost"
                size="xs"
                className="gap-1.5"
                onClick={() => {
                  setOpen(false)
                  onCreateProject()
                }}
              >
                <Plus className="size-3.5" aria-hidden />
                Create new project
              </Button>
            )}
            {onConnectProject && (
              <Button
                type="button"
                variant="ghost"
                size="xs"
                className="gap-1.5"
                onClick={() => {
                  setOpen(false)
                  onConnectProject()
                }}
              >
                <GithubLogo className="size-3.5" aria-hidden />
                Connect repo
              </Button>
            )}
          </div>
        )}
      </PopoverContent>
    </Popover>
  )

  if (inline) {
    return popover
  }

  return (
    <div className="grid w-full gap-2">
      <div className="flex flex-wrap items-end gap-2">
        <div className="grid w-full gap-1.5 sm:w-auto">
          <Label id="project-label">On</Label>
          {popover}
        </div>
      </div>

      {target.kind === "repo" && (
        <div className="text-muted-foreground flex flex-wrap items-center gap-2 text-xs">
          <Badge variant="outline" className="gap-1.5 font-mono">
            <GithubLogo className="size-3" aria-hidden />
            <span>{target.repo}</span>
            {target.project && <span className="text-muted-foreground">({target.project})</span>}
          </Badge>
          <button
            type="button"
            aria-label="Clear selected repository"
            disabled={disabled}
            onClick={() => onChange(fallbackTarget())}
            className="hover:text-foreground inline-flex items-center gap-0.5 underline underline-offset-2"
          >
            <X className="size-3" aria-hidden /> Clear
          </button>
        </div>
      )}
    </div>
  )
}
