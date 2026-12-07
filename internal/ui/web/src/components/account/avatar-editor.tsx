import { Camera, Trash, UploadSimple } from "@phosphor-icons/react"
import { useRef, useState } from "react"

import { api } from "@/api/client"
import { Avatar } from "@/components/avatar"
import { Button } from "@/components/cone-labs/button"
import { Dialog, DialogClose, DialogFooter, DialogHeader, DialogPopup, DialogTitle, DialogTrigger } from "@/components/cone-labs/dialog"
import { toast } from "@/components/cone-labs/sonner"
import { Spinner } from "@/components/cone-labs/spinner"
import { ToggleGroup, ToggleGroupItem } from "@/components/cone-labs/toggle-group"
import { AVATAR_PRESETS, presetLabels } from "@/lib/avatar"
import { refreshPeople } from "@/lib/people"
import { cn } from "@/lib/utils"

const MAX_BYTES = 4 * 1024 * 1024

type BusyAction = null | "upload" | "remove" | `preset:${string}`

export function PictureEditor({
  path,
  current,
  label,
  square = false,
  noun,
  onSaved,
  trigger,
}: {
  path: string
  current: string | undefined
  label: string
  square?: boolean
  noun: "avatar" | "icon"
  onSaved: () => void
  trigger?: React.ReactElement
}) {
  const [open, setOpen] = useState(false)
  const [busyAction, setBusyAction] = useState<BusyAction>(null)
  const [error, setError] = useState("")
  const input = useRef<HTMLInputElement>(null)
  const busy = busyAction !== null
  const uploading = busyAction === "upload"
  const removing = busyAction === "remove"

  const save = async (form: FormData | Record<string, string>, action: Exclude<BusyAction, null>) => {
    if (busy) return
    setBusyAction(action)
    setError("")
    try {
      const res = await api.post<{ notice?: string }>(path, form)
      toast.success(res.notice ?? "Saved.")
      void refreshPeople()
      onSaved()
      setOpen(false)
    } catch (err) {
      setError(err instanceof Error ? err.message : "That did not go through.")
    } finally {
      setBusyAction(null)
    }
  }

  const pick = (file: File | undefined) => {
    if (input.current) input.current.value = ""
    if (busy || !file) return
    if (file.size > MAX_BYTES) {
      setError("That picture is too large; use one under 4 MB.")
      return
    }
    const form = new FormData()
    form.set("file", file)
    void save(form, "upload")
  }

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger
        render={
          trigger ?? (
            <Button type="button" variant="outline" size="sm">
              <Camera aria-hidden /> Change {noun}
            </Button>
          )
        }
      />
      <DialogPopup containerClassName="max-w-md gap-4">
        <DialogHeader>
          <DialogTitle>Change {noun}</DialogTitle>
        </DialogHeader>
        <div className="flex items-center gap-4">
          <Avatar descriptor={current} label={label} square={square} className="size-16 text-xl" />
          <div className="flex flex-wrap gap-2">
            <input ref={input} type="file" accept="image/png,image/jpeg,image/gif" disabled={busy} tabIndex={-1} className="sr-only" aria-label={`Upload ${noun === "icon" ? "an icon" : "an avatar"}`} onChange={(e) => pick(e.target.files?.[0])} />
            <Button type="button" disabled={busy} focusableWhenDisabled aria-busy={uploading} onClick={() => input.current?.click()}>
              {uploading ? <Spinner size="size-4" aria-hidden /> : <UploadSimple aria-hidden />}
              {uploading ? "Uploading…" : "Upload a picture"}
            </Button>
            {current && (
              <Button type="button" variant="ghost" disabled={busy} focusableWhenDisabled aria-busy={removing} onClick={() => void save({ clear: "1" }, "remove")}>
                {removing ? <Spinner size="size-4" aria-hidden /> : <Trash aria-hidden />}
                {removing ? "Saving…" : "Remove"}
              </Button>
            )}
          </div>
        </div>
        <div>
          <p className="text-muted-foreground mb-2 text-sm">Or choose one</p>
          <ToggleGroup
            aria-label={`Generated ${noun}s`}
            spacing={2}
            className="grid grid-cols-6"
            value={current?.startsWith("preset:") ? [current.slice("preset:".length)] : []}
            onValueChange={(next) => {
              const name = next[0]
              if (name) void save({ preset: name }, `preset:${name}`)
            }}
          >
            {AVATAR_PRESETS.map((name) => {
              const descriptor = `preset:${name}`
              const savingPreset = busyAction === `preset:${name}`
              return (
                <ToggleGroupItem
                  key={name}
                  value={name}
                  aria-label={presetLabels[name]}
                  aria-busy={savingPreset}
                  aria-disabled={busy || undefined}
                  className={cn(
                    "relative block size-auto min-h-0 min-w-0 rounded-full p-0 not-data-pressed:hover:bg-transparent data-pressed:bg-transparent data-pressed:hover:bg-transparent data-pressed:ring-primary data-pressed:ring-2 data-pressed:ring-offset-2 data-pressed:ring-offset-background aria-disabled:opacity-50",
                    square && "rounded-md",
                  )}
                >
                  <Avatar descriptor={descriptor} label={label} square={square} className={cn("size-10", savingPreset && "opacity-40")} />
                  {savingPreset && <Spinner size="size-4" className="absolute inset-0 m-auto" aria-hidden />}
                </ToggleGroupItem>
              )
            })}
          </ToggleGroup>
        </div>
        {error && (
          <p role="alert" className="text-danger text-sm">
            {error}
          </p>
        )}
        <DialogFooter>
          <DialogClose render={<Button type="button" variant="outline" />}>Done</DialogClose>
        </DialogFooter>
      </DialogPopup>
    </Dialog>
  )
}
