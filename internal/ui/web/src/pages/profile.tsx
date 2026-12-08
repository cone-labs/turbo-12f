import { ArrowLeft, ArrowRight, Check } from "@phosphor-icons/react"
import { useState, type ReactNode } from "react"
import { Navigate, useNavigate } from "react-router"

import { refreshLive } from "@/api/live"
import { api } from "@/api/client"
import { paths, useObserverTaste } from "@/api/observer"
import { ThemeSwitch } from "@/components/app-shell"
import { Brand } from "@/components/brand"
import { WarmUpInline } from "@/components/observer/warm-up/warm-up-dialog"
import { StepsTrack } from "@/components/onboarding/steps-track"
import { Button } from "@/components/cone-labs/button"
import { Toaster, toast } from "@/components/cone-labs/sonner"
import { PageSkeleton } from "@/components/page"
import { TeamSetupPanel } from "@/components/team-setup-panel"
import { fetchHome } from "@/lib/home"
import { useApp } from "@/lib/store"
import { ConnectionsPanel } from "@/pages/setup"

type Phase = "connections" | "warmups" | "team"

const copy: Record<Phase, { title: string; description: string }> = {
  connections: {
    title: "Connect your tools",
    description: "Runs need at least one agent connection. Connect your own GitHub and an agent now, or skip this and do it later from Your connections.",
  },
  warmups: {
    title: "Your preferences",
    description: "Short games teach the Observer how you decide. Play what you like, skip the rest, and change anything later on the Observer page.",
  },
  team: {
    title: "Set up your team",
    description: "Your account is ready. A team keeps your projects and the people who work on them together. Skip it and set one up later from the team switcher.",
  },
}

function Frame({ phase, rail, actions, children }: { phase: Phase; rail?: ReactNode; actions?: ReactNode; children: ReactNode }) {
  return (
    <main id="main" className="mx-auto flex min-h-0 w-full max-w-[96rem] flex-1 flex-col gap-4 px-4 py-4 sm:px-6 lg:flex-row lg:gap-12 lg:px-8 lg:py-6 short:py-3 short:lg:py-3">
      <div className="shrink-0 space-y-4 lg:w-60 lg:space-y-6">
        <div className="space-y-2">
          <h1 className="text-2xl leading-[1.1] font-semibold lg:text-3xl">{copy[phase].title}</h1>
          <p className="text-muted-foreground hidden text-sm text-pretty sm:block">{copy[phase].description}</p>
        </div>
        {rail}
      </div>
      <div className="flex min-h-0 min-w-0 flex-1 flex-col gap-4">
        <div className="-mx-1 min-h-0 flex-1 overflow-y-auto px-1">{children}</div>
        {actions && <div className="flex shrink-0 flex-wrap items-center justify-between gap-3 border-t pt-4">{actions}</div>}
      </div>
    </main>
  )
}

export function OnboardingPage() {
  const navigate = useNavigate()
  const setSession = useApp((s) => s.setSession)
  const setActiveTeam = useApp((s) => s.setActiveTeam)
  const feed = useObserverTaste()
  const games = feed.data?.games ?? []
  const [activePhase, setPhase] = useState<Phase>("connections")
  const [at, setAt] = useState(0)
  const [skipping, setSkipping] = useState(false)
  const game = games[at]
  const isLast = at >= games.length - 1

  const goToTeamStep = async () => {
    const home = await fetchHome().catch(() => null)
    if (home && (home.teams?.length ?? 0) === 0) setPhase("team")
    else navigate("/", { replace: true })
  }

  const completeOnboarding = async (toastMsg: string) => {
    setSkipping(true)
    try {
      await api.post("/api/account/onboarding/skip")
      setSession(await api.session())
      toast.success(toastMsg)
      await goToTeamStep()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Could not finish onboarding.")
    } finally {
      setSkipping(false)
    }
  }

  const finish = () => void completeOnboarding("Workspace setup finished.")
  const skipOne = () => (isLast ? finish() : setAt(at + 1))
  const back = () => (at > 0 ? setAt(at - 1) : setPhase("connections"))
  const steps = [{ id: "connections", title: "Connect your tools" }, ...(games.length > 0 ? games.map((g) => ({ id: g.id, title: g.title })) : [{ id: "warmups", title: "Your preferences" }])]

  const rail =
    activePhase === "team" ? undefined : (
      <StepsTrack
        label="Sign-up setup steps"
        steps={steps}
        current={activePhase === "warmups" ? 1 + Math.min(at, Math.max(games.length - 1, 0)) : 0}
        onSelect={(i) => {
          if (i === 0) {
            setPhase("connections")
            return
          }
          setAt(i - 1)
          setPhase("warmups")
        }}
      />
    )

  return (
    <div className="bg-background flex h-dvh min-h-0 w-full flex-col">
      <header className="flex shrink-0 items-center justify-between gap-4 px-4 py-3 sm:px-8 short:py-2">
        <Brand />
        <div className="flex items-center gap-2">
          {activePhase !== "team" && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              disabled={skipping}
              onClick={() => void completeOnboarding("Skipped for now. Complete setup anytime from Connections or the Observer page.")}
            >
              Skip for now
            </Button>
          )}
          <ThemeSwitch />
        </div>
      </header>
      <div className="turbo-plum-divider shrink-0" aria-hidden />
      {activePhase === "team" ? (
        <Frame phase="team">
          <TeamSetupPanel
            onDone={(slug) => {
              if (slug) setActiveTeam(slug)
              navigate(slug ? `/t/${encodeURIComponent(slug)}/people` : "/", { replace: true })
            }}
          />
        </Frame>
      ) : activePhase === "connections" ? (
        <Frame
          phase="connections"
          rail={rail}
          actions={
            <>
              <Button type="button" variant="outline" disabled={skipping} onClick={finish}>
                <Check aria-hidden /> Finish setup
              </Button>
              <Button type="button" disabled={skipping} onClick={() => setPhase("warmups")}>
                Next: Your preferences <ArrowRight aria-hidden />
              </Button>
            </>
          }
        >
          <ConnectionsPanel compact />
        </Frame>
      ) : (
        <Frame
          phase="warmups"
          rail={rail}
          actions={
            <>
              <Button type="button" variant="outline" disabled={skipping} onClick={back}>
                <ArrowLeft aria-hidden /> Back
              </Button>
              <Button type="button" variant="ghost" disabled={skipping} onClick={skipOne}>
                {isLast ? "Finish setup" : "Skip this one"}
              </Button>
            </>
          }
        >
          {game ? (
            <WarmUpInline game={game} step={{ at, of: games.length, next: games[at + 1], onNext: () => setAt(at + 1) }} onClose={finish} />
          ) : feed.error ? (
            <div role="alert" className="grid gap-3">
              <p className="text-sm text-pretty">The warm-ups did not load: {feed.error.message}</p>
              <div>
                <Button type="button" variant="outline" onClick={() => void refreshLive(paths.taste)}>
                  Try again
                </Button>
              </div>
            </div>
          ) : (
            <PageSkeleton rows={3} />
          )}
        </Frame>
      )}
      <footer aria-hidden className="bg-plum-rule h-2.5 w-full shrink-0" />
      <Toaster />
    </div>
  )
}

export function ProfilePageView() {
  return <Navigate to="/observer" replace />
}
