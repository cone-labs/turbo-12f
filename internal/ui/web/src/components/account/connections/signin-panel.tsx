import { ArrowSquareOut, CaretDown } from "@phosphor-icons/react"

import { FilePick } from "@/components/account/connections/file-pick"
import type { ConnectField } from "@/components/account/connections/model"
import { CommandBox, StepTitle } from "@/components/account/connections/steps"
import { Button } from "@/components/cone-labs/button"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/cone-labs/collapsible"
import { Input } from "@/components/cone-labs/input"
import { Label } from "@/components/cone-labs/label"
import { Textarea } from "@/components/cone-labs/textarea"
import type { AiProvider } from "@/lib/ai-providers"
import { fieldFeedback, type FormIssue } from "@/lib/form-feedback"

export type SignInDraft = { file: string; paste: string; scope: string; project: string; location: string }

function Link({ href, children }: { href: string; children: string }) {
  return (
    <a href={href} target="_blank" rel="noopener noreferrer" className="text-foreground inline-flex items-center gap-1 underline underline-offset-4">
      {children} <ArrowSquareOut className="size-3" aria-hidden />
    </a>
  )
}

export function SignInPanel({
  provider,
  draft,
  onDraft,
  pasting,
  onPasting,
  more,
  onMore,
  holdsSignIn,
  error,
  errorId,
}: {
  provider: AiProvider
  draft: SignInDraft
  onDraft: (patch: Partial<SignInDraft>) => void
  pasting: boolean
  onPasting: (pasting: boolean) => void
  more: boolean
  onMore: (open: boolean) => void
  holdsSignIn: boolean
  error: FormIssue<ConnectField> | null
  errorId: string
}) {
  const { signIn } = provider
  return (
    <div className="grid gap-4">
      <ol className="grid gap-4 text-sm">
        <li className="grid gap-2">
          <StepTitle n={1}>Sign in on your computer</StepTitle>
          <span className="text-muted-foreground text-pretty">{signIn.how}</span>
          <CommandBox text={signIn.command} label="Copy the sign-in command" />
        </li>
        <li className="grid gap-2">
          {pasting ? (
            <div className="grid gap-1.5">
              <StepTitle n={2} htmlFor="connect-ai-paste">
                Paste the sign-in file
              </StepTitle>
              <Textarea
                id="connect-ai-paste"
                value={draft.paste}
                onChange={(e) => onDraft({ paste: e.target.value })}
                rows={4}
                spellCheck={false}
                className="field-sizing-fixed font-mono text-xs break-all"
                {...fieldFeedback(error, "signin", errorId)}
              />
            </div>
          ) : (
            <FilePick id="connect-ai-file" n={2} label="Choose the sign-in file" as={signIn.file.as} path={signIn.file.path} hint={signIn.file.hint} onValue={(file) => onDraft({ file })} errorId={error?.field === "signin" ? errorId : undefined} />
          )}
          {holdsSignIn && <p className="text-muted-foreground text-xs text-pretty">A sign-in is connected already. Choose a file only to replace it.</p>}
          <button type="button" className="text-muted-foreground focus-visible:outline-ring w-fit rounded-sm text-xs underline underline-offset-4 outline-none focus-visible:outline-2 focus-visible:outline-offset-2" onClick={() => onPasting(!pasting)}>
            {pasting ? "Choose the file instead" : "Paste its contents instead"}
          </button>
        </li>
      </ol>
      {signIn.cloudProject && (
        <Collapsible open={more} onOpenChange={onMore}>
          <CollapsibleTrigger render={<Button type="button" variant="ghost" size="sm" className="-ms-2 w-fit" />}>
            More options <CaretDown className="transition-transform spring-spatial-fast group-data-[panel-open]/button:rotate-180" aria-hidden />
          </CollapsibleTrigger>
          <CollapsibleContent forceMount className="grid gap-4 pt-3 text-sm">
            <fieldset className="grid min-w-0 gap-3">
              <legend className="mb-2 font-medium">Run under a Google Cloud project</legend>
              <p className="text-muted-foreground text-pretty">Use your project's licence instead of your personal Google account. Leave empty to keep your account.</p>
              <div className="grid gap-1.5">
                <Label htmlFor="connect-ai-project" className="text-sm font-medium">
                  Google Cloud project ID
                </Label>
                <Input
                  id="connect-ai-project"
                  value={draft.project}
                  onChange={(e) => onDraft({ project: e.target.value })}
                  autoComplete="off"
                  spellCheck={false}
                  autoCapitalize="none"
                  placeholder="my-project-123"
                  {...fieldFeedback(error, "project", errorId, "connect-ai-project-help")}
                />
                <p id="connect-ai-project-help" className="text-muted-foreground text-xs text-pretty">
                  Not its name or number. Find it in the <Link href="https://console.cloud.google.com/projectselector2/home/dashboard">Google Cloud console</Link>.
                </p>
              </div>
              <div className="grid gap-1.5">
                <Label htmlFor="connect-ai-location" className="text-sm font-medium">
                  Location (optional)
                </Label>
                <Input
                  id="connect-ai-location"
                  value={draft.location}
                  onChange={(e) => onDraft({ location: e.target.value })}
                  autoComplete="off"
                  spellCheck={false}
                  autoCapitalize="none"
                  placeholder="global"
                  {...fieldFeedback(error, "location", errorId, "connect-ai-location-help")}
                />
                <p id="connect-ai-location-help" className="text-muted-foreground text-xs text-pretty">
                  Empty means global.
                </p>
              </div>
            </fieldset>
            <FilePick id="connect-ai-scope" label="Credential scope file" as="base64" path="~/.config/antigravity/credential-user-scope" hint="Only if the Gemini sign-in made one." onValue={(scope) => onDraft({ scope })} />
          </CollapsibleContent>
        </Collapsible>
      )}
    </div>
  )
}
