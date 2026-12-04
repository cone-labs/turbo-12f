export type FormIssue<Field extends string> = { message: string; field?: Field }

export function fieldFeedback<Field extends string>(issue: FormIssue<Field> | null, field: NoInfer<Field>, errorId: string, helpId?: string) {
  const invalid = issue?.field === field
  return {
    "aria-invalid": invalid || undefined,
    "aria-describedby": invalid ? (helpId ? `${helpId} ${errorId}` : errorId) : helpId,
  }
}
