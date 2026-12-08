import { ArrowSquareOut } from "@phosphor-icons/react"

import { StepTitle } from "@/components/account/connections/steps"
import type { ConnectField } from "@/components/account/connections/model"
import { Button } from "@/components/cone-labs/button"
import { Input } from "@/components/cone-labs/input"
import { Label } from "@/components/cone-labs/label"
import type { AiProvider, AiProviderId } from "@/lib/ai-providers"
import { fieldFeedback, type FormIssue } from "@/lib/form-feedback"

export const keyInputId = "connect-ai-key"

export function KeyPanel({
  provider,
  value,
  onChange,
  error,
  errorId,
  wrongAi,
  onSwitch,
}: {
  provider: AiProvider
  value: string
  onChange: (value: string) => void
  error: FormIssue<ConnectField> | null
  errorId: string
  wrongAi: AiProvider | null
  onSwitch: (id: AiProviderId) => void
}) {
  return (
    <ol className="grid gap-4 text-sm">
      <li className="grid gap-2">
        <StepTitle n={1}>Get a key from {provider.by}</StepTitle>
        <span className="text-muted-foreground text-pretty">{provider.steps[0]}</span>
        <Button render={<a href={provider.keyPage.href} target="_blank" rel="noopener noreferrer" />} nativeButton={false} variant="outline" size="sm" className="w-fit">
          {provider.keyPage.label} <ArrowSquareOut aria-hidden />
        </Button>
      </li>
      <li className="grid gap-1">
        <StepTitle n={2}>Copy the key</StepTitle>
        <span className="text-muted-foreground text-pretty">{provider.steps[1]}</span>
      </li>
      <li className="grid gap-2">
        <StepTitle n={3} htmlFor={keyInputId}>
          Paste your {provider.name} key
        </StepTitle>
        <Input
          id={keyInputId}
          type="password"
          value={value}
          onChange={(e) => onChange(e.target.value)}
          autoFocus
          autoComplete="off"
          spellCheck={false}
          placeholder={provider.placeholder}
          {...fieldFeedback(error, "key", errorId)}
        />
        {wrongAi && (
          <p role="status" className="text-warning flex flex-wrap items-center gap-x-2 text-xs">
            This looks like a {wrongAi.name} key.
            <button type="button" className="text-foreground focus-visible:outline-ring rounded-sm underline underline-offset-4 outline-none focus-visible:outline-2 focus-visible:outline-offset-2" onClick={() => onSwitch(wrongAi.id)}>
              Connect {wrongAi.name} instead
            </button>
          </p>
        )}
      </li>
    </ol>
  )
}
