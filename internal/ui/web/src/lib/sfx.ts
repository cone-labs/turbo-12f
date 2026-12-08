import { useSyncExternalStore } from "react"

export type SfxName = "pump" | "collect" | "pop" | "next" | "done"

const KEY = "t12.sfx-muted"
const LEVEL = 0.18

type AudioWindow = Window & { AudioContext?: typeof AudioContext; webkitAudioContext?: typeof AudioContext }

let context: AudioContext | null = null
let noise: AudioBuffer | null = null
let fallbackMuted = false
const listeners = new Set<() => void>()

export function isMuted(): boolean {
  try {
    const stored = window.localStorage.getItem(KEY)
    if (stored !== null) return stored === "1"
  } catch {
    return fallbackMuted
  }
  return fallbackMuted
}

export function setMuted(muted: boolean): void {
  fallbackMuted = muted
  try {
    window.localStorage.setItem(KEY, muted ? "1" : "0")
  } catch {
    try {
      window.localStorage.removeItem(KEY)
    } catch {
      return
    }
  } finally {
    listeners.forEach((l) => l())
  }
}

function subscribe(onChange: () => void): () => void {
  const onStorage = (e: StorageEvent) => {
    if (e.key === KEY || e.key === null) onChange()
  }
  listeners.add(onChange)
  window.addEventListener("storage", onStorage)
  return () => {
    listeners.delete(onChange)
    window.removeEventListener("storage", onStorage)
  }
}

export function useMuted(): boolean {
  return useSyncExternalStore(subscribe, isMuted, () => false)
}

function audio(): AudioContext | null {
  if (context === null) {
    const w = window as AudioWindow
    const Ctor = w.AudioContext ?? w.webkitAudioContext
    if (!Ctor) return null
    try {
      context = new Ctor()
    } catch {
      return null
    }
  }
  if (context.state === "suspended") void context.resume().catch(() => undefined)
  return context
}

function hiss(ctx: AudioContext): AudioBuffer {
  if (noise && noise.sampleRate === ctx.sampleRate) return noise
  const buffer = ctx.createBuffer(1, Math.ceil(ctx.sampleRate * 0.5), ctx.sampleRate)
  const data = buffer.getChannelData(0)
  for (let i = 0; i < data.length; i++) data[i] = Math.random() * 2 - 1
  noise = buffer
  return buffer
}

type Tone = { type: OscillatorType; from: number; to?: number; at: number; length: number; gain: number }

function tone(ctx: AudioContext, t: Tone): void {
  const start = ctx.currentTime + t.at
  const end = start + t.length
  const osc = ctx.createOscillator()
  const amp = ctx.createGain()
  osc.type = t.type
  osc.frequency.setValueAtTime(t.from, start)
  if (t.to !== undefined) osc.frequency.exponentialRampToValueAtTime(t.to, end)
  amp.gain.setValueAtTime(0.0001, start)
  amp.gain.exponentialRampToValueAtTime(t.gain * LEVEL, start + Math.min(0.01, t.length / 4))
  amp.gain.exponentialRampToValueAtTime(0.0001, end)
  osc.connect(amp).connect(ctx.destination)
  osc.start(start)
  osc.stop(end + 0.02)
}

type Hiss = { filter: BiquadFilterType; from: number; to?: number; at: number; length: number; gain: number; peak?: number }

function puff(ctx: AudioContext, h: Hiss): void {
  const start = ctx.currentTime + h.at
  const end = start + h.length
  const src = ctx.createBufferSource()
  const filter = ctx.createBiquadFilter()
  const amp = ctx.createGain()
  src.buffer = hiss(ctx)
  filter.type = h.filter
  filter.frequency.setValueAtTime(h.from, start)
  if (h.to !== undefined) filter.frequency.exponentialRampToValueAtTime(h.to, end)
  amp.gain.setValueAtTime(0.0001, start)
  amp.gain.exponentialRampToValueAtTime(h.gain * LEVEL, start + h.length * (h.peak ?? 0.05))
  amp.gain.exponentialRampToValueAtTime(0.0001, end)
  src.connect(filter).connect(amp).connect(ctx.destination)
  src.start(start)
  src.stop(end + 0.02)
}

const ARPEGGIO = [523.25, 659.25, 783.99, 1046.5]

const voices: Record<SfxName, (ctx: AudioContext, level: number) => void> = {
  pump: (ctx, level) => {
    const base = 196 * 2 ** (Math.min(level, 24) / 12)
    tone(ctx, { type: "triangle", from: base, to: base * 1.3, at: 0, length: 0.11, gain: 1 })
    puff(ctx, { filter: "bandpass", from: 2400, to: 1400, at: 0, length: 0.09, gain: 0.5 })
  },
  collect: (ctx) => {
    tone(ctx, { type: "sine", from: 987.77, at: 0, length: 0.12, gain: 1 })
    tone(ctx, { type: "sine", from: 1318.51, at: 0.07, length: 0.35, gain: 1 })
    tone(ctx, { type: "triangle", from: 2637, at: 0.07, length: 0.2, gain: 0.25 })
  },
  pop: (ctx) => {
    puff(ctx, { filter: "highpass", from: 1200, at: 0, length: 0.16, gain: 2.4, peak: 0.02 })
    tone(ctx, { type: "sine", from: 170, to: 38, at: 0, length: 0.24, gain: 2.4 })
  },
  next: (ctx) => {
    puff(ctx, { filter: "bandpass", from: 300, to: 1800, at: 0, length: 0.28, gain: 0.7, peak: 0.5 })
  },
  done: (ctx) => {
    ARPEGGIO.forEach((from, i) => tone(ctx, { type: "triangle", from, at: i * 0.09, length: i === ARPEGGIO.length - 1 ? 0.5 : 0.16, gain: 1 }))
  },
}

export function play(name: SfxName, level = 0): void {
  if (isMuted()) return
  const ctx = audio()
  if (!ctx) return
  try {
    voices[name](ctx, level)
  } catch {
    return
  }
}
