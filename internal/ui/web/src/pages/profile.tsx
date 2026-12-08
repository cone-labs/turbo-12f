import { ArrowLeft, ArrowRight, Check } from "@phosphor-icons/react"
import { useState } from "react"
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

export function OnboardingPage() {
  const navigate = useNavigate()
  const setSession = useApp((s) => s.setSession)
  const setActiveTeam = useApp((s) => s.setActiveTeam)
  const feed = useObserverTaste()
  const games = feed.data?.games ?? []
  const [activePhase, setPhase] = useState<"connections" | "warmups" | "team">("connections")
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

  return (
    <div className="bg-background flex min-h-screen w-full flex-col supports-[height:100dvh]:min-h-dvh">
      <header className="flex items-center justify-between gap-4 px-4 py-3 sm:px-8">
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
      <div className="turbo-plum-divider" aria-hidden />
      <main id="main" className="mx-auto w-full max-w-4xl flex-1 px-4 py-6 sm:px-6 sm:py-10">
        <div className="mb-8 space-y-2">
          <h1 className="text-3xl leading-[1.1] font-semibold sm:text-4xl">
            {activePhase === "team" ? "Set up your team" : activePhase === "connections" ? "Connect your tools" : "Your preferences"}
          </h1>
          <p className="text-muted-foreground text-sm text-pretty">
            {activePhase === "team"
              ? "Your account is ready. A team keeps your projects and the people who work on them together. Skip it and set one up later from the team switcher."
              : activePhase === "connections"
                ? "Runs need at least one agent connection. Connect your own GitHub and an agent now, or skip this and do it later from Your connections."
                : "Short games teach the Observer how you decide. Play what you like, skip the rest, and change anything later on the Observer page."}
          </p>
        </div>
        {activePhase !== "team" && (
          <div className="mb-8">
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
          </div>
        )}
        {activePhase === "team" ? (
          <TeamSetupPanel
            onDone={(slug) => {
              if (slug) setActiveTeam(slug)
              navigate(slug ? `/t/${encodeURIComponent(slug)}/people` : "/", { replace: true })
            }}
          />
        ) : activePhase === "connections" ? (
          <div className="space-y-5">
            <ConnectionsPanel compact />
            <div className="flex flex-wrap items-center justify-between gap-3 border-t pt-4">
              <Button type="button" variant="outline" disabled={skipping} onClick={finish}>
                <Check aria-hidden /> Finish setup
              </Button>
              <Button type="button" disabled={skipping} onClick={() => setPhase("warmups")}>
                Next: Your preferences <ArrowRight aria-hidden />
              </Button>
            </div>
          </div>
        ) : (
          <div className="space-y-6">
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
            <div className="flex flex-wrap items-center justify-between gap-3 border-t pt-4">
              <Button type="button" variant="outline" disabled={skipping} onClick={back}>
                <ArrowLeft aria-hidden /> Back
              </Button>
              <Button type="button" variant="ghost" disabled={skipping} onClick={skipOne}>
                {isLast ? "Finish setup" : "Skip this one"}
              </Button>
            </div>
          </div>
        )}
      </main>
      <footer aria-hidden className="bg-plum-rule h-2.5 w-full" />
      <Toaster />
    </div>
  )
}

export function ProfilePageView() {
  return <Navigate to="/observer" replace />
}
