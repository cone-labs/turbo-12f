import { ArrowSquareOut, ArrowsClockwise, GitPullRequest, GithubLogo, ListChecks } from "@phosphor-icons/react"

import { Button } from "@/components/cone-labs/button"
import { Tip } from "@/components/cone-labs/tooltip"
import { DotWord } from "@/components/project/standing"
import type { Tone } from "@/components/status"
import { githubUnreadable, safeGitHubURL } from "@/lib/board"
import { formatAgo } from "@/lib/format"
import { cn } from "@/lib/utils"

type Sync = {
  syncing: boolean
  warnings: string[]
  failure: string
  retryAfter?: number
  syncError?: string
  lastSyncedAt?: number
  behind: number
}

function syncStatus({ syncing, warnings, failure, retryAfter, syncError, lastSyncedAt, behind }: Sync): { tone: Tone; word: string; count?: number; tip?: string } {
  if (syncing) return { tone: "info", word: "Syncing…" }
  if (githubUnreadable(warnings)) return { tone: "warn", word: "GitHub not read", tip: warnings.join(" ") }
  if (failure) return { tone: "warn", word: "Sync failed", tip: failure }
  if (retryAfter) return { tone: "warn", word: `Paused until ${new Date(retryAfter * 1000).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}`, tip: "GitHub asked us to wait before the next sync." }
  if (warnings.length > 0) return { tone: "warn", word: "Sync warning", tip: warnings.join(" ") }
  if (syncError) return { tone: "warn", word: "Sync problem", tip: syncError }
  if (behind > 0) return { tone: "warn", word: "GitHub behind", count: behind, tip: "These cards carry a change GitHub has not taken yet. The board retries on the next sync." }
  if (lastSyncedAt) return { tone: "neutral", word: `Synced ${formatAgo(lastSyncedAt)}` }
  return { tone: "neutral", word: "Not synced yet" }
}

export function BoardRepository({ repository, url, onSync, ...sync }: { repository: string; url?: string; onSync: () => void } & Sync) {
  if (!repository) return null
  const href = safeGitHubURL(url)?.replace(/\/+$/, "")
  const status = syncStatus(sync)
  return (
    <div className="mb-3 flex flex-wrap items-center gap-x-4 gap-y-1">
      <div role="group" aria-label="GitHub repository" className="flex min-w-0 flex-wrap items-center gap-x-4 gap-y-1">
        <p className="flex min-w-0 items-center gap-2 text-sm">
          <GithubLogo className="size-4 shrink-0" weight="fill" aria-hidden />
          {href ? (
            <a href={href} target="_blank" rel="noopener noreferrer" className="text-muted-foreground hover:text-foreground inline-flex min-h-8 min-w-0 items-center gap-1 font-mono text-[0.8125rem] underline-offset-2 hover:underline">
              <span className="truncate">{repository}</span>
              <ArrowSquareOut className="size-3 shrink-0" aria-hidden />
            </a>
          ) : (
            <span className="truncate font-mono text-[0.8125rem]">{repository}</span>
          )}
        </p>
        {href && (
          <div className="flex flex-wrap items-center gap-1">
            <Button render={<a href={`${href}/issues`} target="_blank" rel="noopener noreferrer" />} nativeButton={false} variant="ghost">
              <ListChecks aria-hidden /> Issues on GitHub
            </Button>
            <Button render={<a href={`${href}/pulls`} target="_blank" rel="noopener noreferrer" />} nativeButton={false} variant="ghost">
              <GitPullRequest aria-hidden /> Pull requests
            </Button>
          </div>
        )}
      </div>
      <div role="status" className="ms-auto flex items-center gap-1 text-sm">
        <DotWord tone={status.tone} tip={status.tip}>
          {status.word}
          {status.count !== undefined && <span className="text-muted-foreground tabular-nums">{status.count}</span>}
        </DotWord>
        <Tip label="Sync with GitHub now">
          <Button type="button" variant="ghost" size="icon" aria-label="Sync with GitHub now" aria-busy={sync.syncing || undefined} disabled={sync.syncing} onClick={onSync}>
            <ArrowsClockwise className={cn(sync.syncing && "motion-safe:animate-spin motion-reduce:animate-pulse")} aria-hidden />
          </Button>
        </Tip>
      </div>
    </div>
  )
}
