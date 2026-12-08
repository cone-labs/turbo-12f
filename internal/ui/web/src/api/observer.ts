import { api } from "@/api/client"
import { refreshLive, subscribeLive, useLive, type Live } from "@/api/live"
import type { ApprovalsPage, CommandDecision, ModeId, ModePage, ObserverPage, ObserverTaste, TastePlayResult } from "@/api/types"

export const paths = { mode: "/api/mode", approvals: "/api/approvals", observer: "/api/observer", taste: "/api/observer/taste" } as const

const pollMs = 10000
const modePollMs = 15000
const tastePollMs = 60000

export const useMode = (): Live<ModePage> => useLive<ModePage>(paths.mode, modePollMs)
export const useApprovals = (): Live<ApprovalsPage> => useLive<ApprovalsPage>(paths.approvals, pollMs)
export const useObserver = (): Live<ObserverPage> => useLive<ObserverPage>(paths.observer, pollMs)
export const useObserverTaste = (): Live<ObserverTaste> => useLive<ObserverTaste>(paths.taste, tastePollMs)
export const subscribeObserver = (onUpdate: (snap: Live<ObserverPage>) => void): (() => void) => subscribeLive<ObserverPage>(paths.observer, pollMs, onUpdate)

export async function setMode(mode: ModeId) {
  try {
    await api.post(paths.mode, { mode })
  } finally {
    refreshLive(paths.mode)
  }
}

export async function decideCommand(id: string, decision: CommandDecision, reason: string) {
  try {
    await api.post(`${paths.approvals}/${encodeURIComponent(id)}`, { decision, reason })
  } finally {
    refreshLive(paths.approvals)
  }
}

export type ObserverScope = {
  projects?: string[]
  conversations?: string[]
}

export async function setObserver(on: boolean, scope?: ObserverScope) {
  try {
    const form: Record<string, string | string[]> = { on: String(on) }
    if (on && scope) {
      if (scope.projects && scope.projects.length > 0) form.projects = scope.projects
      if (scope.conversations && scope.conversations.length > 0) form.conversations = scope.conversations
    }
    await api.post(paths.observer, form)
  } finally {
    refreshLive(paths.observer)
  }
}

export async function playWarmUp(game: string, form: Record<string, string | string[]>): Promise<TastePlayResult> {
  try {
    return await api.post<TastePlayResult>(`${paths.taste}/play`, { game, ...form })
  } finally {
    refreshLive(paths.taste)
    refreshLive(paths.observer)
  }
}

export async function setSelf(axis: string, is: "low" | "high" | "middle") {
  try {
    await api.post(`${paths.taste}/self`, { axis, is })
  } finally {
    refreshLive(paths.taste)
  }
}

export async function answerGuess(guess: { axis: string; high: boolean }, thatsMe: boolean) {
  try {
    await api.post(`${paths.taste}/guess`, { axis: guess.axis, high: String(guess.high), answer: thatsMe ? "yes" : "no" })
  } finally {
    refreshLive(paths.taste)
  }
}

export async function sendVerdict(id: number, verdict: "right" | "wrong") {
  try {
    await api.post("/api/observer/verdict", { id: String(id), verdict })
  } finally {
    refreshLive(paths.observer)
    refreshLive(paths.taste)
  }
}
