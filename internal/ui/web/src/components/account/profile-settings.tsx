import { useEffect, useState, type FormEvent } from "react"

import { api, ApiError } from "@/api/client"
import type { AccountSettingsPage, HandleCheck } from "@/api/types"
import { PictureEditor } from "@/components/account/avatar-editor"
import { SettingsGroup } from "@/components/account/settings-group"
import { Avatar } from "@/components/avatar"
import { Button } from "@/components/cone-labs/button"
import { Input } from "@/components/cone-labs/input"
import { Label } from "@/components/cone-labs/label"
import { toast } from "@/components/cone-labs/sonner"
import { StatusDot } from "@/components/status"
import { fieldFeedback, type FormIssue } from "@/lib/form-feedback"
import { useApp } from "@/lib/store"

export function ProfileSettings({ d, refetch }: { d: AccountSettingsPage; refetch: () => void }) {
  const setSession = useApp((s) => s.setSession)
  const [name, setName] = useState(d.displayName ?? "")
  const [handle, setHandle] = useState(d.handle ?? "")
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<FormIssue<"displayName" | "handle"> | null>(null)
  const errorId = "settings-profile-error"

  const cleanHandle = handle.trim().replace(/^@/, "").toLowerCase()
  const handleChanged = cleanHandle !== (d.handle ?? "")
  const dirty = name.trim() !== (d.displayName ?? "") || handleChanged
  const [check, setCheck] = useState<HandleCheck | null>(null)

  useEffect(() => {
    if (!handleChanged || cleanHandle === "") {
      setCheck(null)
      return
    }
    const ctl = new AbortController()
    const timer = setTimeout(() => {
      api.get<HandleCheck>(`/api/account/handle-check?handle=${encodeURIComponent(cleanHandle)}`, ctl.signal).then(setCheck, () => undefined)
    }, 300)
    return () => {
      clearTimeout(timer)
      ctl.abort()
    }
  }, [cleanHandle, handleChanged])

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setSaving(true)
    setError(null)
    try {
      const res = await api.post<{ notice: string; displayName: string; handle: string }>("/api/account/general", { displayName: name.trim(), handle: cleanHandle })
      toast.success(res.notice)
      setName(res.displayName)
      setHandle(res.handle)
      setSession(await api.session())
      refetch()
    } catch (err) {
      const fields = err instanceof ApiError ? err.fields : undefined
      if (fields?.displayName) setError({ field: "displayName", message: fields.displayName })
      else if (fields?.handle) setError({ field: "handle", message: fields.handle })
      else setError({ message: err instanceof Error ? err.message : "Could not save your details." })
    } finally {
      setSaving(false)
    }
  }

  return (
    <SettingsGroup id="you" title="You">
      <div className="grid gap-6 @3xl/main:grid-cols-[minmax(0,15rem)_minmax(0,1fr)] @3xl/main:gap-12">
        <div className="flex flex-wrap items-center gap-3 @3xl/main:flex-col @3xl/main:items-start @3xl/main:gap-4">
          <Avatar descriptor={d.avatar} label={d.displayName || d.email} className="size-14 text-lg @3xl/main:size-20 @3xl/main:text-2xl" />
          <div className="min-w-0 @3xl/main:max-w-full">
            <p className="truncate text-sm font-medium">{d.displayName || d.email}</p>
            <p className="text-muted-foreground text-sm">Member since {new Date(d.created * 1000).toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric" })}</p>
          </div>
          <PictureEditor
            path="/api/account/avatar"
            current={d.avatar}
            label={d.displayName || d.email}
            noun="avatar"
            onSaved={() => {
              void api.session().then(setSession)
              refetch()
            }}
          />
        </div>
        <form onSubmit={(e) => void submit(e)} className="grid content-start gap-4 @3xl/main:grid-cols-2 @3xl/main:items-start" aria-labelledby="you-title">
          <div className="grid gap-1.5">
            <Label htmlFor="settings-name">Name</Label>
            <Input
              id="settings-name"
              value={name}
              onChange={(e) => {
                setName(e.target.value)
                if (error?.field !== "handle") setError(null)
              }}
              placeholder="Your name"
              maxLength={120}
              autoComplete="name"
              {...fieldFeedback(error, "displayName", errorId)}
            />
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="settings-handle">Handle</Label>
            <div className="relative">
              <span aria-hidden className="text-muted-foreground pointer-events-none absolute top-1/2 inset-s-3 -translate-y-1/2 font-mono text-sm">
                @
              </span>
              <Input
                id="settings-handle"
                value={handle.replace(/^@/, "")}
                onChange={(e) => {
                  setHandle(e.target.value)
                  if (error?.field !== "displayName") setError(null)
                }}
                placeholder="your-handle"
                className="ps-7 font-mono"
                maxLength={30}
                autoComplete="username"
                autoCorrect="off"
                autoCapitalize="none"
                spellCheck={false}
                {...fieldFeedback(error, "handle", errorId, handleChanged && check && cleanHandle !== "" ? "settings-handle-status" : undefined)}
                aria-invalid={(handleChanged && cleanHandle !== "" && check?.ok === false) || error?.field === "handle" || undefined}
              />
            </div>
            <div className="min-h-5">
              {handleChanged && check && cleanHandle !== "" && (
                <p id="settings-handle-status" role="status" className={check.ok ? "text-muted-foreground flex items-center gap-1.5 text-xs" : "text-danger text-sm"}>
                  {check.ok ? (
                    <>
                      <StatusDot tone="success" /> Free
                    </>
                  ) : (
                    check.reason
                  )}{" "}
                  {!check.ok && check.suggestion && (
                    <button type="button" className="text-foreground underline underline-offset-4" onClick={() => setHandle(check.suggestion ?? "")}>
                      Use @{check.suggestion}
                    </button>
                  )}
                </p>
              )}
            </div>
          </div>
          <div className="grid gap-1.5 @3xl/main:col-span-2">
            <Label htmlFor="settings-email">Email</Label>
            <Input id="settings-email" value={d.email} readOnly disabled />
          </div>
          {error && (
            <p id={errorId} role="alert" className="text-danger text-sm @3xl/main:col-span-2">
              {error.message}
            </p>
          )}
          <div className="@3xl/main:col-span-2">
            <Button type="submit" aria-busy={saving || undefined} disabled={saving || !dirty || (handleChanged && cleanHandle !== "" && check?.ok === false)}>
              {saving ? "Saving…" : "Save changes"}
            </Button>
          </div>
        </form>
      </div>
    </SettingsGroup>
  )
}
