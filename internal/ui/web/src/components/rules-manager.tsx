import { ListChecks, PencilSimple, Plus, Trash } from "@phosphor-icons/react"
import { useLayoutEffect, useRef, useState, type ChangeEvent, type ReactNode } from "react"
import { Link } from "react-router"

import { api } from "@/api/client"
import type { ScopedRule } from "@/api/types"
import { Alert, AlertDescription } from "@/components/optics/alert"
import { AlertDialog, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle } from "@/components/optics/alert-dialog"
import { Badge } from "@/components/optics/badge"
import { Button } from "@/components/optics/button"
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/optics/empty"
import { Input } from "@/components/optics/input"
import { Label } from "@/components/optics/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/optics/select"
import { Switch } from "@/components/optics/switch"
import { Textarea } from "@/components/optics/textarea"
import { Tile } from "@/components/ui-kit"
import { cn } from "@/lib/utils"

function RuleSummary({ rule }: { rule: ScopedRule }) {
  return (
    <div className={cn("min-w-0 space-y-1", !rule.enabled && "opacity-60")}>
      <div className="flex flex-wrap items-center gap-2">
        <span className="min-w-0 font-medium text-sm wrap-anywhere">{rule.title}</span>
        <Badge variant={rule.severity === "blocking" ? "destructive" : "secondary"} className="font-mono text-[0.6875rem] uppercase">
          {rule.severity}
        </Badge>
        {!rule.enabled && <Badge variant="outline" className="text-[0.6875rem]">Disabled</Badge>}
      </div>
      <p className="text-muted-foreground text-sm whitespace-pre-wrap wrap-anywhere">{rule.description}</p>
    </div>
  )
}

function RulesEmpty({ title, description, action }: { title: ReactNode; description: ReactNode; action?: ReactNode }) {
  return (
    <Empty className="py-8">
      <EmptyHeader>
        <EmptyMedia variant="icon"><ListChecks aria-hidden /></EmptyMedia>
        <EmptyTitle>{title}</EmptyTitle>
        <EmptyDescription>{description}</EmptyDescription>
      </EmptyHeader>
      {action && <EmptyContent>{action}</EmptyContent>}
    </Empty>
  )
}

type RuleValues = Pick<ScopedRule, "title" | "description" | "severity">
type Editor = { kind: "new" } | { kind: "edit"; rule: ScopedRule }

const severityOptions: { value: ScopedRule["severity"]; label: string }[] = [
  { value: "advisory", label: "Advisory" },
  { value: "blocking", label: "Blocking" },
]

function RuleForm({ id, rule, busy, onSubmit, onCancel }: {
  id: string
  rule?: ScopedRule
  busy: boolean
  onSubmit: (values: RuleValues) => void
  onCancel: () => void
}) {
  const [values, setValues] = useState<RuleValues>(() => ({
    title: rule?.title ?? "",
    description: rule?.description ?? "",
    severity: rule?.severity ?? "advisory",
  }))
  const [attempted, setAttempted] = useState(false)
  const titleField = useRef<HTMLInputElement>(null)
  useLayoutEffect(() => { titleField.current?.focus() }, [])

  function field(name: "title" | "description", label: string, hint: string) {
    const value = values[name]
    const fieldId = `${id}-${name}`
    const invalid = attempted && !value.trim()
    const props = {
      id: fieldId,
      value,
      disabled: busy,
      required: true,
      "aria-invalid": invalid,
      "aria-describedby": invalid ? `${fieldId}-error` : undefined,
      onChange(event: ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) {
        const next = event.currentTarget.value
        event.currentTarget.setCustomValidity(next !== "" && !next.trim() ? hint : "")
        setValues((prev) => ({ ...prev, [name]: next }))
      },
    }
    return (
      <div className="space-y-1.5">
        <Label htmlFor={fieldId}>{label} <span aria-hidden className="text-muted-foreground">(required)</span></Label>
        {name === "title" ? <Input ref={titleField} {...props} /> : <Textarea rows={3} {...props} />}
        {invalid && <p id={`${fieldId}-error`} className="text-danger text-sm">{hint}</p>}
      </div>
    )
  }

  return (
    <form
      id={id}
      onInvalid={() => setAttempted(true)}
      onSubmit={(event) => {
        event.preventDefault()
        onSubmit({ title: values.title.trim(), description: values.description.trim(), severity: values.severity })
      }}
      className="bg-muted/30 space-y-3 rounded-lg border p-3.5"
    >
      <div className="grid gap-3 @2xl/main:grid-cols-[minmax(0,1fr)_11rem]">
        {field("title", "Title", "Enter a title.")}
        <div className="space-y-1.5">
          <Label htmlFor={`${id}-severity`} id={`${id}-severity-label`}>Severity</Label>
          <Select<ScopedRule["severity"]>
            value={values.severity}
            onValueChange={(severity) => {
              if (severity === "advisory" || severity === "blocking") setValues((prev) => ({ ...prev, severity }))
            }}
            items={severityOptions}
            disabled={busy}
          >
            <SelectTrigger id={`${id}-severity`} aria-labelledby={`${id}-severity-label`} className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {severityOptions.map((option) => (
                <SelectItem key={option.value} value={option.value}>
                  {option.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      </div>
      {field("description", "Description", "Enter a description.")}
      <div className="flex flex-wrap items-center justify-end gap-2">
        <Button type="button" variant="outline" size="sm" onClick={onCancel} disabled={busy}>
          Cancel
        </Button>
        <Button type="submit" size="sm" disabled={busy} aria-busy={busy}>
          {busy ? "Saving…" : rule ? "Save" : "Create rule"}
        </Button>
      </div>
    </form>
  )
}

type RulesManagerProps = {
  scope: ScopedRule["scope"]
  basePath: string
  rules: ScopedRule[]
  canManage: boolean
  onChanged?: () => void
}

export function RulesManager({
  scope,
  basePath,
  rules: initialRules,
  canManage,
  onChanged,
}: RulesManagerProps) {
  const id = `${scope}-rules`
  const [override, setOverride] = useState<{ base: ScopedRule[]; rules: ScopedRule[] } | null>(null)
  const rules = override && override.base === initialRules ? override.rules : initialRules
  const updateRules = (fn: (prev: ScopedRule[]) => ScopedRule[]) => {
    setOverride((prev) => ({ base: initialRules, rules: fn(prev && prev.base === initialRules ? prev.rules : initialRules) }))
  }
  const [editor, setEditor] = useState<Editor | null>(null)
  const [deleting, setDeleting] = useState<{ rule: ScopedRule; confirmOnLeft: boolean } | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const editorTrigger = useRef<HTMLButtonElement | null>(null)
  const addButton = useRef<HTMLButtonElement>(null)
  const deleteTrigger = useRef<HTMLButtonElement | null>(null)
  const cancelDelete = useRef<HTMLButtonElement>(null)
  const controlsDisabled = busy || editor !== null

  useLayoutEffect(() => {
    if (editor === null) {
      editorTrigger.current?.focus()
      editorTrigger.current = null
    }
  }, [editor])

  function openEditor(next: Editor, trigger: HTMLButtonElement) {
    editorTrigger.current = trigger
    setError(null)
    setEditor(next)
  }

  function cancelEditor() {
    setError(null)
    setEditor(null)
  }

  async function change(action: () => Promise<void>) {
    setError(null)
    setBusy(true)
    try {
      await action()
    } catch (err) {
      setError(err instanceof Error && err.message ? err.message : "Could not save rule. Try again.")
    } finally {
      setBusy(false)
    }
  }

  const rulePath = (rule: ScopedRule) => `${basePath}/${encodeURIComponent(rule.id)}`
  async function patchRule(rule: ScopedRule, values: Partial<RuleValues & Pick<ScopedRule, "enabled">>) {
    const updated = await api.patch<ScopedRule>(rulePath(rule), values)
    updateRules((prev) => prev.map((item) => item.id === rule.id ? updated : item))
    onChanged?.()
  }

  function save(values: RuleValues) {
    if (!editor) return
    void change(async () => {
      if (editor.kind === "edit") {
        const { rule } = editor
        const patch: Partial<RuleValues> = {}
        if (values.title !== rule.title) patch.title = values.title
        if (values.description !== rule.description) patch.description = values.description
        if (values.severity !== rule.severity) patch.severity = values.severity
        if (Object.keys(patch).length) await patchRule(rule, patch)
      } else {
        const created = await api.postJson<ScopedRule>(basePath, values)
        updateRules((prev) => [...prev, created])
        onChanged?.()
      }
      setEditor(null)
    })
  }

  const alert = error && <Alert variant="destructive" role="alert"><AlertDescription>{error}</AlertDescription></Alert>
  const newFormId = `${id}-new`

  const showEmpty = rules.length === 0 && editor?.kind !== "new"
  const emptyDescription =
    scope === "team"
      ? canManage
        ? "Rules added here apply to every project in this team."
        : "Rules added by a team admin will apply to every project in this team."
      : canManage
        ? "Rules added here apply only to this project."
        : "Rules added by a team admin will apply to this project."

  return (
    <Tile
      id={id}
      title={scope === "team" ? "Team rules" : "Project rules"}
      meta={rules.length > 0 ? `${rules.length}` : undefined}
      action={
        canManage && !showEmpty ? (
          <Button
            ref={addButton}
            type="button"
            size="sm"
            aria-expanded={editor?.kind === "new"}
            aria-controls={editor?.kind === "new" ? newFormId : undefined}
            disabled={controlsDisabled}
            onClick={(event) => openEditor({ kind: "new" }, event.currentTarget)}
          >
            <Plus aria-hidden className="size-4" />
            Add rule
          </Button>
        ) : undefined
      }
    >
      <div className="space-y-4">
        {!canManage && rules.length > 0 && <p className="text-muted-foreground text-sm">Team admins manage {scope} rules.</p>}

        {!deleting && alert}
        {canManage && editor?.kind === "new" && (
          <RuleForm id={newFormId} busy={busy} onSubmit={save} onCancel={cancelEditor} />
        )}
        {showEmpty ? (
          <RulesEmpty
            title={`No ${scope} rules yet`}
            description={emptyDescription}
            action={
              canManage ? (
                <Button
                  ref={addButton}
                  type="button"
                  size="sm"
                  aria-expanded={false}
                  disabled={controlsDisabled}
                  onClick={(event) => openEditor({ kind: "new" }, event.currentTarget)}
                >
                  <Plus aria-hidden className="size-4" />
                  Add rule
                </Button>
              ) : undefined
            }
          />
        ) : rules.length > 0 ? (
          <ul className="divide-y">
            {rules.map((rule) => {
              const editing = editor?.kind === "edit" && editor.rule.id === rule.id
              const editFormId = `${id}-edit-${rule.id}`
              return (
                <li key={rule.id} className="space-y-2 py-3.5 first:pt-0 last:pb-0">
                  <div className="flex flex-col gap-2 @2xl/main:flex-row @2xl/main:items-start @2xl/main:justify-between">
                    <RuleSummary rule={rule} />
                    {canManage && (
                      <div className="flex shrink-0 flex-wrap items-center gap-2">
                        <Switch
                          aria-label={`Toggle ${rule.title}`}
                          checked={rule.enabled}
                          disabled={controlsDisabled}
                          onCheckedChange={(enabled) => void change(() => patchRule(rule, { enabled }))}
                        />
                        <Button
                          type="button"
                          variant="outline"
                          size="sm"
                          aria-label={`Edit ${rule.title}`}
                          aria-expanded={editing}
                          aria-controls={editing ? editFormId : undefined}
                          disabled={controlsDisabled}
                          onClick={(event) => openEditor({ kind: "edit", rule }, event.currentTarget)}
                        >
                          <PencilSimple aria-hidden className="size-3.5" />
                          Edit
                        </Button>
                        <Button
                          type="button"
                          variant="outline"
                          size="sm"
                          aria-label={`Delete ${rule.title}`}
                          aria-haspopup="dialog"
                          disabled={controlsDisabled}
                          onClick={(event) => {
                            deleteTrigger.current = event.currentTarget
                            setError(null)
                            setDeleting({ rule, confirmOnLeft: event.clientX >= window.innerWidth / 2 })
                          }}
                        >
                          <Trash aria-hidden className="size-3.5" />
                          Delete
                        </Button>
                      </div>
                    )}
                  </div>
                  {canManage && editing && (
                    <RuleForm id={editFormId} rule={rule} busy={busy} onSubmit={save} onCancel={cancelEditor} />
                  )}
                </li>
              )
            })}
          </ul>
        ) : null}
      </div>
      <AlertDialog open={deleting !== null} disablePointerDismissal onOpenChange={(open) => {
        if (!open && !busy) {
          setDeleting(null)
          setError(null)
        }
      }}>
        <AlertDialogContent
          role="alertdialog"
          initialFocus={cancelDelete}
          finalFocus={() => deleteTrigger.current?.isConnected ? deleteTrigger.current : addButton.current}
        >
          <AlertDialogHeader>
            <AlertDialogTitle className="wrap-anywhere">Delete {deleting?.rule.title}?</AlertDialogTitle>
            <AlertDialogDescription>This cannot be undone.</AlertDialogDescription>
          </AlertDialogHeader>
          {deleting && alert}
          <AlertDialogFooter className={cn("flex-row justify-between sm:justify-between", deleting?.confirmOnLeft && "flex-row-reverse sm:flex-row-reverse")}>
            <AlertDialogCancel ref={cancelDelete} disabled={busy}>Cancel</AlertDialogCancel>
            <Button
              variant="destructive"
              disabled={busy}
              aria-busy={busy}
              onClick={() => {
                if (!deleting) return
                const { rule } = deleting
                void change(async () => {
                  await api.del(rulePath(rule))
                  updateRules((prev) => prev.filter((item) => item.id !== rule.id))
                  onChanged?.()
                  setDeleting(null)
                })
              }}
            >
              {busy ? "Deleting…" : "Delete rule"}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Tile>
  )
}

export function InheritedTeamRules({
  teamSlug,
  teamName,
  rules,
}: {
  teamSlug: string
  teamName?: string
  rules: ScopedRule[]
}) {
  const label = teamName || teamSlug
  return (
    <Tile
      id="inherited-team-rules"
      title="Inherited from team"
      meta={rules.length > 0 ? `${rules.length}` : undefined}
      action={
        <Link
          to={`/t/${encodeURIComponent(teamSlug)}/rules`}
          className="text-muted-foreground hover:text-foreground text-xs underline underline-offset-4"
        >
          Manage in {label}
        </Link>
      }
    >
      {rules.length === 0 ? (
        <RulesEmpty
          title={`No team rules inherited from ${label}`}
          description={`Rules added in ${label} apply to this project automatically.`}
        />
      ) : (
        <ul className="divide-y">
          {rules.map((rule) => (
            <li key={rule.id} className="py-3 first:pt-0 last:pb-0">
              <RuleSummary rule={rule} />
            </li>
          ))}
        </ul>
      )}
    </Tile>
  )
}
