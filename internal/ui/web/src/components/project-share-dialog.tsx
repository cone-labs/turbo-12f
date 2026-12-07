import { Check, Copy, LinkSimple, SpinnerGap, UserMinus, UserPlus, UsersThree, WarningCircle, X } from "@phosphor-icons/react"
import { useCallback, useEffect, useId, useMemo, useRef, useState, type FormEvent } from "react"
import { Link, useNavigate } from "react-router"

import { api, ApiError } from "@/api/client"
import type {
  KnownContact,
  ProjectAccessPage,
  ProjectShareInviteResponse,
  ProjectVisibility,
  ProjectVisibilityStage,
  ShareRole,
  TeamRole,
} from "@/api/types"
import { PersonAvatar } from "@/components/avatar"
import { Confirm } from "@/components/confirm"
import { EmailCombobox, TailscaleCombobox } from "@/components/contact-combobox"
import { Alert, AlertDescription } from "@/components/cone-labs/alert"
import { Badge } from "@/components/cone-labs/badge"
import { Button } from "@/components/cone-labs/button"
import { Dialog, DialogDescription, DialogHeader, DialogPopup, DialogTitle } from "@/components/cone-labs/dialog"
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/cone-labs/empty"
import { Input } from "@/components/cone-labs/input"
import { Label } from "@/components/cone-labs/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/cone-labs/select"
import { Sheet, SheetDescription, SheetHeader, SheetPopup, SheetTitle } from "@/components/cone-labs/sheet"
import { toast } from "@/components/cone-labs/sonner"
import { Tip } from "@/components/cone-labs/tooltip"
import { PersonLink } from "@/components/person/person-link"
import { Tile } from "@/components/ui-kit"
import { useIsMobile } from "@/hooks/use-mobile"
import { usePerson } from "@/lib/people"
import { refreshProjects } from "@/lib/projects"
import { roleLabel } from "@/lib/roles"
import { useApp } from "@/lib/store"
import { cn } from "@/lib/utils"

const levels: { value: ShareRole; label: string; hint: string }[] = [
  { value: "developer", label: "Developer", hint: "Runs the factory on this project" },
  { value: "pm", label: "PM", hint: "Sees everything, answers and signs off" },
  { value: "ba", label: "BA", hint: "Sees everything, answers, adds notes and signs off" },
  { value: "client", label: "Client", hint: "Walk-through only" },
]

const visibilityStages: { key: ProjectVisibilityStage; label: string; hint: string }[] = [
  { key: "draft", label: "Draft", hint: "Asking and unconfirmed drafts" },
  { key: "building", label: "Building", hint: "Confirmed, building, and blocked" },
  { key: "done", label: "Review & Done", hint: "On staging, release PR, and released" },
]

const visibilityRoles: { value: TeamRole; label: string }[] = [
  { value: "admin", label: "Admin" },
  { value: "pm", label: "PM" },
  { value: "ba", label: "BA" },
  { value: "developer", label: "Developer" },
  { value: "client", label: "Client" },
]

const defaultVisibility: ProjectVisibility = {
  draft: ["admin", "pm", "ba"],
  building: ["admin", "pm", "ba", "developer", "client"],
  done: ["admin", "pm", "ba", "developer", "client"],
}

function MemberIdentity({ email, self }: { email: string; self: boolean }) {
  const person = usePerson(email)
  return (
    <div className="flex min-w-0 items-center gap-3">
      <PersonAvatar email={email} label={email} />
      <div className="min-w-0">
        <div className="flex min-w-0 flex-wrap items-center gap-2">
          <span className="truncate text-sm font-medium [overflow-wrap:anywhere]">
            <PersonLink email={email}>{email}</PersonLink>
          </span>
          {self && <Badge variant="outline">You</Badge>}
        </div>
        {person?.handle && <p className="text-muted-foreground font-mono text-xs">@{person.handle}</p>}
      </div>
    </div>
  )
}

export function ProjectAccessPanel({
  project,
  surface = "dialog",
  onClose,
  onChanged,
}: {
  project: string
  surface?: "page" | "dialog"
  onClose?: () => void
  onChanged?: () => void
}) {
  const session = useApp((s) => s.session)
  const isOperator = session?.signedIn ? session.operator : false
  const myEmail = session?.signedIn ? session.email.toLowerCase() : ""
  const navigate = useNavigate()
  const endpoint = `/api/p/${encodeURIComponent(project)}/access`

  const [data, setData] = useState<ProjectAccessPage | null>(null)
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [email, setEmail] = useState("")
  const [tailscale, setTailscale] = useState("")
  const [level, setLevel] = useState<ShareRole>("pm")
  const [busy, setBusy] = useState(false)
  const [actionError, setActionError] = useState<string | null>(null)
  const [emailError, setEmailError] = useState("")
  const [inviteLink, setInviteLink] = useState<string | null>(null)
  const [copied, setCopied] = useState(false)

  const emailId = useId()
  const tailscaleId = useId()
  const levelLabelId = useId()
  const linkId = useId()
  const errorId = useId()
  const abortRef = useRef<AbortController | null>(null)
  const reqSeq = useRef(0)

  const applyAccess = useCallback((next: ProjectAccessPage, seq: number) => {
    if (seq !== reqSeq.current) return
    setData(next)
    setLoadError(null)
    setLoading(false)
  }, [])

  const applyAccessError = useCallback((err: unknown, seq: number) => {
    if (err instanceof DOMException && err.name === "AbortError") return
    if (seq !== reqSeq.current) return
    setLoadError(err instanceof Error ? err.message : "Could not load project access.")
    setLoading(false)
  }, [])

  const reload = useCallback(async () => {
    abortRef.current?.abort()
    const ctl = new AbortController()
    abortRef.current = ctl
    const seq = ++reqSeq.current
    try {
      const next = await api.get<ProjectAccessPage>(endpoint, ctl.signal)
      applyAccess(next, seq)
    } catch (err) {
      applyAccessError(err, seq)
    }
  }, [applyAccess, applyAccessError, endpoint])

  useEffect(() => {
    const ctl = new AbortController()
    abortRef.current = ctl
    const seq = ++reqSeq.current
    api.get<ProjectAccessPage>(endpoint, ctl.signal).then(
      (next) => {
        if (!ctl.signal.aborted) applyAccess(next, seq)
      },
      (err: unknown) => {
        if (!ctl.signal.aborted) applyAccessError(err, seq)
      },
    )
    return () => {
      ctl.abort()
      abortRef.current?.abort()
    }
  }, [applyAccess, applyAccessError, endpoint])

  const contacts = useMemo<KnownContact[]>(() => {
    if (!data) return []
    if (data.knownContacts && data.knownContacts.length > 0) return data.knownContacts
    return (data.knownUsers ?? []).map((u) => ({ email: u }))
  }, [data])

  const runMutation = async (fn: () => Promise<string>, selfRemoved = false, inviting = false): Promise<boolean> => {
    setBusy(true)
    setActionError(null)
    try {
      const notice = await fn()
      toast.success(notice)
      await refreshProjects()
      if (selfRemoved) {
        onClose?.()
        navigate("/")
        return true
      }
      await reload()
      onChanged?.()
      return true
    } catch (err) {
      const emailIssue = inviting && err instanceof ApiError ? err.fields?.email : undefined
      if (emailIssue) setEmailError(emailIssue)
      else setActionError(err instanceof Error ? err.message : "Could not update project access.")
      return false
    } finally {
      setBusy(false)
    }
  }

  const invite = async (e: FormEvent) => {
    e.preventDefault()
    if (busy) return
    const cleanEmail = email.trim()
    if (!cleanEmail) {
      setEmailError("Enter an email address to invite.")
      return
    }
    setCopied(false)
    setEmailError("")
    await runMutation(async () => {
      const body: Record<string, string> = { email: cleanEmail, level }
      if (isOperator && tailscale.trim()) body.tailscale = tailscale.trim()
      const res = await api.post<ProjectShareInviteResponse>(`${endpoint}/invite`, body)
      setEmail("")
      setTailscale("")
      setInviteLink(res.inviteLink ?? null)
      return res.notice
    }, false, true)
  }

  const updateLevel = (memberEmail: string, nextLevel: string, hasInherited = false): Promise<boolean> => {
    const selfRemoved = nextLevel === "" && !isOperator && !hasInherited && Boolean(myEmail) && memberEmail.toLowerCase() === myEmail
    return runMutation(async () => {
      const res = await api.post<{ notice: string }>(`${endpoint}/level`, {
        email: memberEmail,
        level: nextLevel,
      })
      return res.notice
    }, selfRemoved)
  }

  const copyLink = async () => {
    if (!inviteLink) return
    if (!navigator.clipboard?.writeText) {
      setActionError("Clipboard access is unavailable on this page. Copy the link from the box manually.")
      return
    }
    try {
      await navigator.clipboard.writeText(inviteLink)
      setCopied(true)
    } catch {
      setActionError("Could not copy the invite link to the clipboard.")
    }
  }

  if (loading) {
    return (
      <div className="text-muted-foreground flex items-center gap-2 py-4 text-sm">
        <SpinnerGap className="size-4 motion-safe:animate-spin motion-reduce:animate-pulse" aria-hidden />
        <span>Loading project access…</span>
      </div>
    )
  }

  if (loadError) {
    return (
      <Alert variant="destructive" role="alert">
        <WarningCircle aria-hidden />
        <AlertDescription>{loadError}</AlertDescription>
      </Alert>
    )
  }

  if (!data) return null

  const directEmails = new Set(data.members.map((m) => m.email.trim().toLowerCase()))
  const rawInherited = data.teamMembers ?? []
  const inheritedByEmail = new Map(rawInherited.map((tm) => [tm.email.trim().toLowerCase(), tm.role] as const))
  const inherited = rawInherited.filter((tm) => !directEmails.has(tm.email.trim().toLowerCase()))
  const totalTeamMembers = data.team?.memberCount ?? rawInherited.length

  const isPage = surface === "page"

  const emailField = (
    <div className="grid min-w-0 gap-1.5">
      <Label htmlFor={emailId}>Email</Label>
      <EmailCombobox
        id={emailId}
        value={email}
        onChange={(next) => {
          setEmail(next)
          setEmailError("")
          setActionError(null)
        }}
        onSelectContact={(c) => {
          if (isOperator && c.tailscale && !tailscale.trim()) {
            setTailscale(c.tailscale)
          }
        }}
        contacts={contacts}
        disabled={busy}
        required
        errorId={emailError ? `${emailId}-error` : undefined}
      />
      {emailError && <p id={`${emailId}-error`} role="alert" className="text-danger text-xs">{emailError}</p>}
    </div>
  )

  const levelField = (
    <div className="grid gap-1.5">
      <Label id={levelLabelId}>Access level</Label>
      <Select<ShareRole> value={level} onValueChange={(v) => v && setLevel(v)} items={levels} disabled={busy}>
        <SelectTrigger aria-labelledby={levelLabelId} className={cn("min-h-9 w-full py-1.5 text-xs", !isPage && "@lg:w-36")}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent className="w-max min-w-(--anchor-width) max-w-80">
          {levels.map((l) => (
            <SelectItem key={l.value} value={l.value}>
              <span className="grid">
                <span className="font-medium">{l.label}</span>
                <span className="text-muted-foreground text-xs whitespace-normal">{l.hint}</span>
              </span>
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  )

  const tailscaleField = isOperator && (
    <div className="grid min-w-0 gap-1.5">
      <Label htmlFor={tailscaleId}>Tailscale login (optional)</Label>
      <TailscaleCombobox id={tailscaleId} value={tailscale} onChange={setTailscale} contacts={contacts} disabled={busy} />
    </div>
  )

  const inviteButton = (
    <Button type="submit" size={isPage ? "default" : "sm"} aria-busy={busy || undefined} disabled={busy}>
      <UserPlus aria-hidden /> {busy ? "Saving…" : "Invite"}
    </Button>
  )

  const mailHint = (
    <span className="text-muted-foreground text-xs text-pretty">
      {data.mail ? "Invite emails are sent automatically." : "No SMTP configured. New accounts receive a one-time sign-in link below."}
    </span>
  )

  const inviteForm = data.canManage && (
    <form
      onSubmit={(e) => void invite(e)}
      className="grid gap-3"
      aria-label="Invite someone"
      onInvalid={(e) => {
        if (e.target instanceof HTMLInputElement && e.target.id === emailId) {
          e.preventDefault()
          setEmailError(e.target.validationMessage)
          e.target.focus()
        }
      }}
    >
      {surface === "dialog" && <h3 className="text-base font-semibold">Invite someone</h3>}
      {isPage ? (
        <>
          <div className={cn("grid gap-3 @2xl/main:items-end", isOperator ? "@2xl/main:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)_9.5rem_auto]" : "@2xl/main:grid-cols-[minmax(0,1fr)_9.5rem_auto]")}>
            {emailField}
            {tailscaleField}
            {levelField}
            {inviteButton}
          </div>
          {mailHint}
        </>
      ) : (
        <>
          <div className="grid gap-3 @lg:grid-cols-[minmax(0,1fr)_auto]">
            {emailField}
            {levelField}
          </div>
          {tailscaleField}
          <div className="flex flex-wrap items-center justify-between gap-2">
            {mailHint}
            {inviteButton}
          </div>
        </>
      )}
    </form>
  )

  const teamContent = data.team && (
    inherited.length === 0 ? (
      <p className="text-muted-foreground border-t py-2.5 text-sm">
        {totalTeamMembers > 0 ? (
          "Every team member has a direct role below."
        ) : (
          <>
            No team members yet. Add members at{" "}
            <Link to={`/t/${encodeURIComponent(data.team.slug)}`} onClick={onClose} className="underline underline-offset-4">
              team settings
            </Link>
            .
          </>
        )}
      </p>
    ) : (
      <ul className="divide-y border-t">
        {inherited.map((tm) => (
          <li key={tm.email} className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm">
            {isPage ? <MemberIdentity email={tm.email} self={tm.email.toLowerCase() === myEmail} /> : <span className="min-w-0 font-medium [overflow-wrap:anywhere]">{tm.email}</span>}
            <div className="flex items-center gap-1.5">
              <Badge variant={tm.role === "admin" ? "default" : "secondary"}>{roleLabel(tm.role)}</Badge>
            </div>
          </li>
        ))}
      </ul>
    )
  )

  const membersContent =
    data.members.length === 0 ? (
      isPage ? (
        <p className="text-muted-foreground border-t pt-3 text-sm text-pretty">
          No project members yet. Invite someone above to give them a role on this project alone.
        </p>
      ) : (
        <Empty className="border border-dashed py-6">
          <EmptyHeader>
            <EmptyMedia variant="icon">
              <UsersThree />
            </EmptyMedia>
            <EmptyTitle>No project members yet</EmptyTitle>
            <EmptyDescription>Invite someone above to give them a role on this project alone.</EmptyDescription>
          </EmptyHeader>
        </Empty>
      )
    ) : (
      <ul className="divide-y border-t">
        {data.members.map((m) => {
          const effectiveInherited = m.inheritedRole ?? inheritedByEmail.get(m.email.trim().toLowerCase())
          return (
            <li key={m.email} className="flex flex-wrap items-center justify-between gap-3 py-3">
              <div className="flex min-w-0 flex-wrap items-center gap-2">
                {isPage ? <MemberIdentity email={m.email} self={m.email.toLowerCase() === myEmail} /> : <span className="min-w-0 text-sm [overflow-wrap:anywhere]">{m.email}</span>}
                {!data.canManage && <Badge variant="secondary">{roleLabel(m.level)}</Badge>}
                {effectiveInherited && effectiveInherited !== m.level && <Badge variant="outline">Team: {roleLabel(effectiveInherited)}</Badge>}
              </div>
              {data.canManage && (
                <div className="flex items-center gap-1.5">
                  <Select<ShareRole> value={m.level} onValueChange={(v) => v && v !== m.level && void updateLevel(m.email, v)} items={levels} disabled={busy}>
                    <SelectTrigger aria-label={`Role for ${m.email}`} className="min-h-8 w-28 py-1 text-xs">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent className="w-max min-w-(--anchor-width) max-w-80">
                      {levels.map((l) => (
                        <SelectItem key={l.value} value={l.value}>
                          <span className="grid">
                            <span className="font-medium">{l.label}</span>
                            <span className="text-muted-foreground text-xs whitespace-normal">{l.hint}</span>
                          </span>
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <Confirm
                    trigger={
                      <Button type="button" variant="outline" size="sm" className="text-danger" disabled={busy}>
                        <UserMinus aria-hidden /> Remove
                      </Button>
                    }
                    title={`Remove ${m.email}?`}
                    description={
                      effectiveInherited && data.team
                        ? `They will lose their direct project role and fall back to ${roleLabel(effectiveInherited)} via ${data.team.name}.`
                        : `They will immediately lose visibility and write access across ${project}.`
                    }
                    confirmLabel="Remove member"
                    destructive
                    disabled={busy}
                    onConfirm={() => updateLevel(m.email, "", Boolean(effectiveInherited))}
                  />
                </div>
              )}
            </li>
          )
        })}
      </ul>
    )

  const toggleVisibility = async (stage: ProjectVisibilityStage, role: TeamRole) => {
    if (!data?.canManage || role === "admin" || busy) return
    const cur: ProjectVisibility = {
      draft: data.visibility?.draft ?? defaultVisibility.draft,
      building: data.visibility?.building ?? defaultVisibility.building,
      done: data.visibility?.done ?? defaultVisibility.done,
    }
    const existing = cur[stage]
    const nextStage = existing.includes(role) ? existing.filter((r) => r !== role) : [...existing, role]
    const next: ProjectVisibility = { ...cur, [stage]: nextStage }
    await runMutation(async () => {
      const res = await api.post<{ notice?: string; visibility?: ProjectVisibility }>(`${endpoint}/visibility`, {
        draft: next.draft.join(","),
        building: next.building.join(","),
        done: next.done.join(","),
      })
      if (res.visibility) {
        setData((prev) => (prev ? { ...prev, visibility: res.visibility } : prev))
      }
      return res.notice ?? "Visibility updated."
    })
  }

  const vis = data?.visibility ?? defaultVisibility
  const visibilityContent = (
    <div className="-mx-4 -mb-4 divide-y border-t">
      {visibilityStages.map((st) => {
        const active = new Set<TeamRole>(vis[st.key] ?? defaultVisibility[st.key])
        active.add("admin")
        return (
          <div key={st.key} className="grid gap-2 px-4 py-3 @xl/main:grid-cols-[minmax(0,12rem)_minmax(0,1fr)] @xl/main:items-center">
            <div className="min-w-0">
              <div className="text-sm font-medium">{st.label}</div>
              <p className="text-muted-foreground text-xs text-pretty">{st.hint}</p>
            </div>
            <div className="flex flex-wrap gap-1.5" role="group" aria-label={`${st.label} visible roles`}>
              {visibilityRoles.map((r) => {
                const checked = active.has(r.value)
                const lockReason = r.value === "admin" ? "Admin always has access." : !data?.canManage ? "Only a project Admin can change visibility." : undefined
                const toggle = (
                  <Button
                    key={r.value}
                    type="button"
                    size="sm"
                    variant={checked ? "secondary" : "outline"}
                    aria-pressed={checked}
                    aria-label={`${st.label}: ${r.label}`}
                    focusableWhenDisabled
                    disabled={Boolean(lockReason) || busy}
                    aria-busy={busy || undefined}
                    onClick={() => void toggleVisibility(st.key, r.value)}
                    className={cn(
                      "min-h-7 gap-1 px-2.5 py-1 text-xs font-medium",
                      checked ? "border-primary/40 bg-primary/10 text-foreground" : "text-muted-foreground",
                    )}
                  >
                    {checked && <Check className="size-3 shrink-0" aria-hidden />}
                    {r.label}
                  </Button>
                )
                return lockReason ? (
                  <Tip key={r.value} label={lockReason}>
                    {toggle}
                  </Tip>
                ) : (
                  toggle
                )
              })}
            </div>
          </div>
        )
      })}
    </div>
  )

  const mainContent = (
    <div className={isPage ? "grid min-w-0 gap-4" : "@container grid gap-6"}>
      {inviteForm && (isPage ? <div className="bg-card rounded-xl border p-4 shadow-xs">{inviteForm}</div> : inviteForm)}

      {actionError && (
        <Alert id={errorId} variant="destructive" role="alert">
          <WarningCircle aria-hidden />
          <AlertDescription>{actionError}</AlertDescription>
        </Alert>
      )}

      {inviteLink && (
        <div className="bg-muted/40 grid gap-2 rounded-lg border p-3">
          <div className="flex items-center justify-between gap-2">
            <Label htmlFor={linkId} className="flex items-center gap-1.5 text-xs font-medium">
              <LinkSimple className="size-3.5" aria-hidden />
              One-time sign-in link (expires in 15 minutes)
            </Label>
            <Button type="button" variant="ghost" size="icon-sm" aria-label="Dismiss invite link" onClick={() => setInviteLink(null)}>
              <X className="size-3.5" aria-hidden />
            </Button>
          </div>
          <div className="flex items-center gap-2">
            <Input id={linkId} readOnly value={inviteLink} aria-label="One-time invite link" className="min-h-8 py-1 font-mono text-xs" />
            <Button type="button" variant="outline" size="sm" onClick={() => void copyLink()}>
              {copied ? (
                <>
                  <Check aria-hidden /> Copied
                </>
              ) : (
                <>
                  <Copy aria-hidden /> Copy link
                </>
              )}
            </Button>
          </div>
        </div>
      )}

      {isPage ? (
        <>
          <Tile id="access-visibility" title="Visibility by state" meta="Opener always sees own">
            {visibilityContent}
          </Tile>

          <Tile id="access-members" title="People" meta={`${data.members.length} ${data.members.length === 1 ? "member" : "members"}`}>
            {membersContent}
          </Tile>

          {data.team && (
            <Tile
              id="access-team"
              title={`Team · ${data.team.name}`}
              meta={`${inherited.length} ${inherited.length === 1 ? "member" : "members"}`}
              to={`/t/${encodeURIComponent(data.team.slug)}`}
            >
              {teamContent}
            </Tile>
          )}
        </>
      ) : (
        <>
          {data.team && (
            <div className="grid gap-2">
              <div className="flex items-center justify-between gap-2">
                <h3 className="text-base font-semibold">
                  Inherited from team{" "}
                  <Link to={`/t/${encodeURIComponent(data.team.slug)}`} onClick={onClose} className="text-foreground underline underline-offset-2">
                    {data.team.name}
                  </Link>
                </h3>
                <span className="text-muted-foreground text-sm tabular-nums">
                  {inherited.length} {inherited.length === 1 ? "member" : "members"}
                </span>
              </div>
              {teamContent}
            </div>
          )}

          <div className="grid gap-2">
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold">People with access</h3>
              <span className="text-muted-foreground text-sm tabular-nums">
                {data.members.length} {data.members.length === 1 ? "member" : "members"}
              </span>
            </div>
            {membersContent}
          </div>
        </>
      )}
    </div>
  )

  if (!isPage) return mainContent

  return (
    <div className="grid items-start gap-4 @4xl/main:grid-cols-[minmax(0,1fr)_18rem]">
      {mainContent}
      <Tile id="access-roles" title="Roles">
        <dl aria-label="What each role can do" className="-mx-4 -mb-4 divide-y border-t">
          {levels.map((l) => (
            <div key={l.value} className="grid gap-0.5 px-4 py-2.5">
              <dt className="text-sm font-medium">{l.label}</dt>
              <dd className="text-muted-foreground text-xs text-pretty">{l.hint}</dd>
            </div>
          ))}
        </dl>
      </Tile>
    </div>
  )
}

function ProjectShareContent({
  project,
  isMobile,
  onClose,
  onChanged,
}: {
  project: string
  isMobile: boolean
  onClose: () => void
  onChanged?: () => void
}) {
  const Title = isMobile ? SheetTitle : DialogTitle
  const Description = isMobile ? SheetDescription : DialogDescription
  const Header = isMobile ? SheetHeader : DialogHeader

  return (
    <div className={isMobile ? "flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-4 pb-6" : "grid gap-5 pb-6"}>
      <Header className={isMobile ? "p-0" : undefined}>
        <Title className="flex items-center gap-2">
          <UsersThree className="size-4 shrink-0" aria-hidden />
          <span>
            Share <span className="font-mono">{project}</span>
          </span>
        </Title>
        <Description>
          People invited here receive this role across every existing and new conversation on this project.
        </Description>
      </Header>

      <ProjectAccessPanel project={project} onClose={onClose} onChanged={onChanged} />
    </div>
  )
}

export function ProjectShareDialog({
  project,
  open,
  onOpenChange,
  onChanged,
}: {
  project: string
  open: boolean
  onOpenChange: (open: boolean) => void
  onChanged?: () => void
}) {
  const isMobile = useIsMobile()
  const close = () => onOpenChange(false)

  if (open && isMobile === null) {
    return null
  }

  if (isMobile) {
    return (
      <Sheet open={open} onOpenChange={onOpenChange}>
        <SheetPopup side="bottom" className="max-h-[85dvh] gap-0 rounded-t-2xl">
          {open && <ProjectShareContent project={project} isMobile onClose={close} onChanged={onChanged} />}
        </SheetPopup>
      </Sheet>
    )
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogPopup className="sm:max-w-xl" containerClassName="pb-0">
        {open && <ProjectShareContent project={project} isMobile={false} onClose={close} onChanged={onChanged} />}
      </DialogPopup>
    </Dialog>
  )
}
