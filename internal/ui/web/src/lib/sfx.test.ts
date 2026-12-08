import { act, cleanup, renderHook } from "@testing-library/react"
import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test"

import * as loaded from "@/lib/sfx"

type Log = { contexts: number; started: number; pitches: number[] }

function stubAudio(): Log {
  const log: Log = { contexts: 0, started: 0, pitches: [] }
  const param = (record?: number[]) => ({
    setValueAtTime: (v: number) => void record?.push(v),
    exponentialRampToValueAtTime: () => undefined,
  })
  class FakeAudioContext {
    currentTime = 0
    sampleRate = 8000
    state = "running"
    destination = {}
    constructor() {
      log.contexts++
    }
    resume = () => Promise.resolve()
    createOscillator = () => {
      const pitches: number[] = []
      const node = {
        type: "sine",
        frequency: param(pitches),
        connect: (to: unknown) => to,
        start: () => {
          log.started++
          log.pitches.push(pitches[0] ?? 0)
        },
        stop: () => undefined,
      }
      return node
    }
    createGain = () => ({ gain: param(), connect: (to: unknown) => to })
    createBiquadFilter = () => ({ type: "bandpass", frequency: param(), connect: (to: unknown) => to })
    createBuffer = (_channels: number, length: number, sampleRate: number) => ({ sampleRate, getChannelData: () => new Float32Array(length) })
    createBufferSource = () => ({ buffer: null, connect: (to: unknown) => to, start: () => void log.started++, stop: () => undefined })
  }
  vi.stubGlobal("AudioContext", FakeAudioContext)
  return log
}

async function freshSfx() {
  vi.resetModules()
  return import("@/lib/sfx")
}

beforeEach(() => {
  window.localStorage.clear()
  vi.stubGlobal("AudioContext", undefined)
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

test("sound is on until someone mutes it, and the choice survives a reload", async () => {
  const sfx = await freshSfx()
  expect(sfx.isMuted()).toBe(false)
  sfx.setMuted(true)
  expect(sfx.isMuted()).toBe(true)
  expect((await freshSfx()).isMuted()).toBe(true)
  sfx.setMuted(false)
  expect((await freshSfx()).isMuted()).toBe(false)
})

test("a muted player never even creates the audio context", async () => {
  const log = stubAudio()
  const sfx = await freshSfx()
  sfx.setMuted(true)
  sfx.play("pop")
  sfx.play("pump", 3)
  expect(log.contexts).toBe(0)
  expect(log.started).toBe(0)
})

test("playing is silent and harmless when the browser has no audio or cannot start it", async () => {
  const sfx = await freshSfx()
  expect(() => (["pump", "collect", "pop", "next", "done"] as const).forEach((n) => sfx.play(n))).not.toThrow()

  vi.stubGlobal("AudioContext", function Refusing() {
    throw new Error("not allowed")
  })
  expect(() => sfx.play("pop")).not.toThrow()
})

test("every sound makes noise on one shared context, and each pump is higher than the last", async () => {
  const log = stubAudio()
  const sfx = await freshSfx()
  for (const name of ["pump", "collect", "pop", "next", "done"] as const) {
    const before = log.started
    sfx.play(name)
    expect(log.started, name).toBeGreaterThan(before)
  }
  expect(log.contexts).toBe(1)

  log.pitches.length = 0
  sfx.play("pump", 1)
  sfx.play("pump", 8)
  const [low, high] = log.pitches
  expect(high).toBeGreaterThan(low ?? Infinity)
})

test("a store that refuses to save still lets the player mute for this visit", async () => {
  vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
    throw new Error("denied")
  })
  vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
    throw new Error("full")
  })
  const sfx = await freshSfx()
  expect(sfx.isMuted()).toBe(false)
  sfx.setMuted(true)
  expect(sfx.isMuted()).toBe(true)
})

test("useMuted follows setMuted", () => {
  const { result } = renderHook(() => loaded.useMuted())
  expect(result.current).toBe(false)
  act(() => loaded.setMuted(true))
  expect(result.current).toBe(true)
})

test("when storage refuses the write, the mute choice still holds for this tab", async () => {
  window.localStorage.setItem("t12.sfx-muted", "0")
  const sfx = await freshSfx()
  vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
    throw new Error("quota")
  })
  sfx.setMuted(true)
  expect(sfx.isMuted()).toBe(true)
})
