import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react"
import { MemoryRouter } from "react-router"
import { afterEach, expect, test, vi } from "vite-plus/test"

import { api } from "@/api/client"
import { resetAppStore } from "@/lib/store"
import { operatorUser } from "@/lib/test-utils"
import type { ObserverEntry, ObserverTaste, TasteGame, TastePlayResult } from "@/api/types"
import { ObserverEntryCard } from "@/components/observer-shared"
import { Portrait } from "@/components/observer/portrait"
import { WarmUps } from "@/components/observer/warm-up/warm-ups"

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

const duel: TasteGame = {
  id: "this-or-that",
  kind: "duel",
  title: "This or that",
  blurb: "Quick duels.",
  seconds: 30,
  rounds: [
    { id: "calm", prompt: "Which would you rather open?", options: [{ id: "a", title: "Quiet", style: { bg: "#fff", ink: "#000", accent: "#000", radius: "4", density: "airy" } }, { id: "b", title: "Lively" }] },
    { id: "light", prompt: "Late at night, you want:", options: [{ id: "a", title: "Dark" }, { id: "b", title: "Light" }] },
  ],
}

const matters: TasteGame = {
  id: "what-matters",
  kind: "pick",
  title: "What matters",
  blurb: "Pick three.",
  seconds: 20,
  pick: 3,
  rounds: [
    {
      id: "values",
      prompt: "Pick three",
      options: ["speed", "quality", "safety", "order"].map((id) => ({ id, title: id[0]!.toUpperCase() + id.slice(1), hint: `${id} hint` })),
    },
  ],
}

const fourWays: TasteGame = {
  id: "ship-it",
  kind: "scenario",
  title: "Ship it?",
  blurb: "Dilemmas.",
  seconds: 60,
  rounds: [{ id: "typo", prompt: "Friday, 5pm.", options: ["a", "b", "c", "d"].map((id) => ({ id, title: `Way ${id}` })) }],
}

const balloons: TasteGame = { id: "balloons", kind: "balloons", title: "Balloons", blurb: "Pump to earn.", seconds: 30, rounds: [] }

const taste = (over: Partial<ObserverTaste> = {}): ObserverTaste => ({
  traits: [{ id: "risk", label: "Risk", low: "Careful", high: "Bold", score: 0.42, confidence: 0.57, signals: 4, lean: "high", sentence: "You would rather move and fix forward than wait for certainty.", said: "", why: [{ note: "Ship it?: Let it run", source: "game", value: 0.7 }], sources: [{ source: "game", value: 0.54, weight: 4 }] }],
  portrait: ["You would rather move and fix forward than wait for certainty."],
  known: 0.25,
  games: [duel, balloons, matters, fourWays],
  plays: {},
  ...over,
})

const quietGuess = { axis: "look", high: false, text: "You like it quiet, clear and uncluttered." }
const played = (): TastePlayResult => ({ noticed: [quietGuess.text, "I will remember what you like: airy layouts."], guesses: [quietGuess], stats: [] })

test("a duel sends one pick per round and then shows what the Observer noticed", async () => {
  const post = vi.spyOn(api, "post").mockResolvedValue(played())
  render(<WarmUps taste={taste()} />)

  fireEvent.click(screen.getAllByRole("button", { name: "Play" })[0]!)
  const dialog = await screen.findByRole("dialog")
  fireEvent.click(within(dialog).getByRole("button", { name: /Quiet/ }))
  fireEvent.click(await within(dialog).findByRole("button", { name: "Light" }))

  expect(await within(dialog).findByText("You like it quiet, clear and uncluttered.")).toBeTruthy()
  expect(post).toHaveBeenCalledWith("/api/observer/taste/play", { game: "this-or-that", pick: ["calm:a", "light:b"], sample: "" })
})

test("balloons send what was pumped and what popped, five balloons in all", async () => {
  vi.spyOn(crypto, "getRandomValues").mockImplementation(((a: Uint32Array) => {
    a[0] = 15
    return a
  }) as typeof crypto.getRandomValues)
  const post = vi.spyOn(api, "post").mockResolvedValue({ noticed: ["You took the coins early."], guesses: [], stats: [{ label: "Popped", value: "0 of 5" }] })
  render(<WarmUps taste={taste()} />)

  fireEvent.click(screen.getAllByRole("button", { name: "Play" })[1]!)
  const dialog = await screen.findByRole("dialog")
  for (let i = 0; i < 5; i++) {
    fireEvent.click(await within(dialog).findByRole("button", { name: "Pump" }))
    fireEvent.click(within(dialog).getByRole("button", { name: "Pump" }))
    fireEvent.click(within(dialog).getByRole("button", { name: "Collect" }))
  }
  await waitFor(() => expect(post).toHaveBeenCalled())
  expect(post).toHaveBeenCalledWith("/api/observer/taste/play", { game: "balloons", pump: ["2", "2", "2", "2", "2"], popped: ["0", "0", "0", "0", "0"] })
})

test("a balloon that pops cannot be collected and counts as popped", async () => {
  vi.spyOn(crypto, "getRandomValues").mockImplementation(((a: Uint32Array) => {
    a[0] = 0
    return a
  }) as typeof crypto.getRandomValues)
  const post = vi.spyOn(api, "post").mockResolvedValue(played())
  render(<WarmUps taste={taste()} />)

  fireEvent.click(screen.getAllByRole("button", { name: "Play" })[1]!)
  const dialog = await screen.findByRole("dialog")
  for (let i = 0; i < 5; i++) {
    fireEvent.click(await within(dialog).findByRole("button", { name: "Pump" }))
    expect(within(dialog).queryByRole("button", { name: "Collect" })).toBeNull()
    fireEvent.click(within(dialog).getByRole("button", { name: "Next balloon" }))
  }
  await waitFor(() => expect(post).toHaveBeenCalled())
  expect(post).toHaveBeenCalledWith("/api/observer/taste/play", { game: "balloons", pump: ["1", "1", "1", "1", "1"], popped: ["1", "1", "1", "1", "1"] })
})

test("the portrait says it in sentences and lets the person say 'I am more' on a trait", async () => {
  const post = vi.spyOn(api, "post").mockResolvedValue({ ok: true })
  render(<Portrait taste={taste()} />)

  expect(screen.getAllByText("You would rather move and fix forward than wait for certainty.").length).toBeGreaterThan(0)
  fireEvent.click(screen.getByRole("button", { name: /Risk/ }))
  expect(screen.getByText("From a warm-up")).toBeTruthy()
  fireEvent.click(screen.getByRole("button", { name: "Careful" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/observer/taste/self", { axis: "risk", is: "low" }))
})

const entry: ObserverEntry = {
  id: 7,
  at: new Date().toISOString(),
  request: "r1",
  kind: "command",
  item: "cmd-1",
  question: "Run npm install express-rate-limit?",
  options: ["allow", "deny"],
  chosen: "allow",
  text: "",
  reason: "Routine install, and you tend to let routine things run.",
  leaned_on: ["risk", "motion", "tempo"],
  evidence: [],
  result: "done",
  error: "",
  by: "observer",
  for: "lan@example.com",
  enabled_by: "lan@example.com",
}

test("a decision shows its question, what it leaned on by the server's names, and takes a one-tap verdict", async () => {
  const post = vi.spyOn(api, "post").mockResolvedValue({ ok: true })
  vi.spyOn(api, "get").mockResolvedValue(
    taste({
      traits: [
        { ...taste().traits[0]!, id: "risk", label: "Risk" },
        { ...taste().traits[0]!, id: "motion", label: "Motion" },
        { ...taste().traits[0]!, id: "tempo", label: "Pace of motion" },
      ],
    }),
  )
  resetAppStore({ ...operatorUser, email: entry.for })
  render(
    <MemoryRouter>
      <ul>
        <ObserverEntryCard entry={entry} />
      </ul>
    </MemoryRouter>,
  )

  expect(screen.getByText("Run npm install express-rate-limit?")).toBeTruthy()
  expect(await screen.findByText("Risk")).toBeTruthy()
  expect(screen.getByText("Motion")).toBeTruthy()
  expect(screen.getByText("Pace of motion")).toBeTruthy()
  fireEvent.click(screen.getByRole("button", { name: "Not me" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/observer/verdict", { id: "7", verdict: "wrong" }))
  expect(screen.getByRole("button", { name: "Not me" }).getAttribute("aria-pressed")).toBe("true")
})

test("a round can offer four ways and the one tapped is sent by its id", async () => {
  const post = vi.spyOn(api, "post").mockResolvedValue(played())
  render(<WarmUps taste={taste()} />)

  fireEvent.click(screen.getAllByRole("button", { name: "Play" })[3]!)
  const dialog = await screen.findByRole("dialog")
  expect(within(dialog).getAllByRole("button", { name: /^Way / })).toHaveLength(4)
  fireEvent.click(within(dialog).getByRole("button", { name: "Way c" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/observer/taste/play", { game: "ship-it", pick: ["typo:c"], sample: "" }), { timeout: 3000 })
})

test("Ship it deals one card at a time and a key picks the way in that position", async () => {
  const post = vi.spyOn(api, "post").mockResolvedValue(played())
  const ways = (prefix: string) => ["a", "b", "c", "d"].map((id) => ({ id, title: `${prefix} ${id}` }))
  const two: TasteGame = {
    ...fourWays,
    rounds: [
      { id: "typo", prompt: "Friday, 5pm.", options: ways("Way") },
      { id: "package", prompt: "An unknown package.", options: ways("Route") },
    ],
  }
  render(<WarmUps taste={taste({ games: [two] })} />)

  fireEvent.click(screen.getByRole("button", { name: "Play" }))
  const dialog = await screen.findByRole("dialog")
  expect(within(dialog).getByText("Card 1 of 2")).toBeTruthy()
  expect(within(dialog).getByText("Friday, 5pm.")).toBeTruthy()
  const idAt = (prefix: string, position: number) => within(dialog).getAllByRole("button", { name: new RegExp(`^${prefix} `) })[position]!.textContent!.slice(-1)

  const first = idAt("Way", 1)
  fireEvent.keyDown(document, { key: "2" })
  expect(await within(dialog).findByText("Card 2 of 2", {}, { timeout: 3000 })).toBeTruthy()
  expect(post).not.toHaveBeenCalled()
  expect(within(dialog).getByText("An unknown package.")).toBeTruthy()
  const second = idAt("Route", 3)
  fireEvent.keyDown(document, { key: "D" })
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/observer/taste/play", { game: "ship-it", pick: [`typo:${first}`, `package:${second}`], sample: "" }), { timeout: 3000 })
})

const feelIt: TasteGame = {
  id: "feel-it",
  kind: "duel",
  title: "Feel it",
  blurb: "Ways to move.",
  seconds: 60,
  rounds: [{ id: "menu", prompt: "A menu opens", options: ["grow", "fade", "none"].map((move, i) => ({ id: "abc"[i]!, title: `Menu ${move}`, hint: `${move} hint`, style: { layout: "motion", scene: "menu", move } })) }],
}

test("Feel it moves can be paused and played one by one or all at once", async () => {
  const post = vi.spyOn(api, "post").mockResolvedValue(played())
  render(<WarmUps taste={taste({ games: [feelIt] })} />)

  fireEvent.click(screen.getByRole("button", { name: "Play" }))
  const dialog = await screen.findByRole("dialog")
  const frozen = () => dialog.querySelectorAll(".feel-paused").length
  expect(frozen()).toBe(0)

  fireEvent.click(within(dialog).getByRole("button", { name: "Pause Menu grow" }))
  expect(frozen()).toBe(1)
  expect(within(dialog).queryByRole("button", { name: "Pause Menu grow" })).toBeNull()
  fireEvent.click(within(dialog).getByRole("button", { name: "Play Menu grow" }))
  expect(frozen()).toBe(0)

  fireEvent.click(within(dialog).getByRole("button", { name: "Pause all" }))
  expect(frozen()).toBe(3)
  fireEvent.click(within(dialog).getByRole("button", { name: "Play all" }))
  expect(frozen()).toBe(0)

  fireEvent.click(within(dialog).getByRole("button", { name: "Pause all" }))
  fireEvent.click(within(dialog).getByRole("button", { name: "Replay all" }))
  expect(frozen()).toBe(0)
  expect(dialog.querySelectorAll(".feel-now")).toHaveLength(3)
  expect(post).not.toHaveBeenCalled()
})

test("with animations paused nothing moves until Play or Replay is pressed", async () => {
  document.documentElement.dataset.motion = "paused"
  try {
    render(<WarmUps taste={taste({ games: [feelIt] })} />)
    fireEvent.click(screen.getByRole("button", { name: "Play" }))
    const dialog = await screen.findByRole("dialog")
    expect(within(dialog).getByText("These only move when you press Play or Replay.")).toBeTruthy()
    expect(dialog.querySelectorAll(".feel-now")).toHaveLength(0)
    fireEvent.click(within(dialog).getByRole("button", { name: "Play Menu fade" }))
    expect(dialog.querySelectorAll(".feel-now")).toHaveLength(1)
    expect(within(dialog).getByRole("button", { name: "Pause Menu fade" })).toBeTruthy()
  } finally {
    delete document.documentElement.dataset.motion
  }
})

test("Play all walks through every warm-up in order and the last one ends with Done", async () => {
  const post = vi.spyOn(api, "post").mockResolvedValue(played())
  render(<WarmUps taste={taste({ games: [duel, matters] })} />)

  expect(screen.getByText("2 games, about 1 min")).toBeTruthy()
  fireEvent.click(screen.getByRole("button", { name: "Play all" }))
  const dialog = await screen.findByRole("dialog")
  expect(within(dialog).getByText("Warm-up 1 of 2")).toBeTruthy()
  expect(within(dialog).getByRole("heading", { name: "This or that" })).toBeTruthy()
  fireEvent.click(within(dialog).getByRole("button", { name: /Quiet/ }))
  fireEvent.click(await within(dialog).findByRole("button", { name: "Light" }))

  await within(dialog).findByText(quietGuess.text)
  expect(within(dialog).queryByRole("button", { name: "Done" })).toBeNull()
  fireEvent.click(within(dialog).getByRole("button", { name: "Next: What matters" }))
  expect(await within(dialog).findByText("Warm-up 2 of 2")).toBeTruthy()
  expect(within(dialog).getByRole("heading", { name: "What matters" })).toBeTruthy()
  for (const name of [/^Speed/, /^Safety/, /^Order/]) fireEvent.click(within(dialog).getByRole("button", { name }))
  fireEvent.click(within(dialog).getByRole("button", { name: "Done" }))

  await within(dialog).findByText(quietGuess.text)
  expect(within(dialog).queryByRole("button", { name: /^Next/ })).toBeNull()
  expect(within(dialog).getByRole("button", { name: "Done" })).toBeTruthy()
  expect(post).toHaveBeenCalledTimes(2)
  expect(post).toHaveBeenNthCalledWith(1, "/api/observer/taste/play", { game: "this-or-that", pick: ["calm:a", "light:b"], sample: "" })
  expect(post).toHaveBeenNthCalledWith(2, "/api/observer/taste/play", { game: "what-matters", pick: ["values:speed,safety,order"] })
})

test("picking three of many needs exactly three and sends them together", async () => {
  const post = vi.spyOn(api, "post").mockResolvedValue(played())
  render(<WarmUps taste={taste()} />)

  fireEvent.click(screen.getAllByRole("button", { name: "Play" })[2]!)
  const dialog = await screen.findByRole("dialog")
  const done = within(dialog).getByRole("button", { name: "Done" }) as HTMLButtonElement
  expect(done.disabled).toBe(true)
  expect(within(dialog).getByText("Pick three to finish")).toBeTruthy()
  for (const name of [/^Speed/, /^Safety/, /^Order/, /^Quality/]) fireEvent.click(within(dialog).getByRole("button", { name }))
  expect(within(dialog).getAllByRole("button", { pressed: true })).toHaveLength(3)
  expect((within(dialog).getByRole("button", { name: /^Speed/ })).getAttribute("aria-pressed")).toBe("false")
  expect(done.disabled).toBe(false)
  fireEvent.click(done)
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/observer/taste/play", { game: "what-matters", pick: ["values:safety,order,quality"] }))
})

test("the portrait draws the person as a shape and shows where each reading comes from", () => {
  render(<Portrait taste={taste()} />)

  expect(screen.getByRole("img", { name: "What stands out: Bold" })).toBeTruthy()
  const table = screen.getByRole("table")
  expect(within(table).getByRole("rowheader", { name: /^Risk/ })).toHaveProperty("textContent", expect.stringContaining("Careful – Bold"))
  expect(table.querySelectorAll("[tabindex]")).toHaveLength(0)
  expect(within(table).getByRole("columnheader", { name: "Warm-ups" })).toBeTruthy()
  expect(within(table).getByText("Bold, strongly")).toBeTruthy()
})

test("a failed save keeps the answers and sends them again on Try again", async () => {
  const post = vi.spyOn(api, "post").mockRejectedValueOnce(new Error("offline")).mockResolvedValue(played())
  render(<WarmUps taste={taste()} />)

  fireEvent.click(screen.getAllByRole("button", { name: "Play" })[0]!)
  const dialog = await screen.findByRole("dialog")
  fireEvent.click(within(dialog).getByRole("button", { name: /Quiet/ }))
  fireEvent.click(await within(dialog).findByRole("button", { name: "Light" }))

  expect(await within(dialog).findByRole("alert")).toHaveProperty("textContent", expect.stringContaining("Couldn't save your answers"))
  fireEvent.click(within(dialog).getByRole("button", { name: "Try again" }))
  expect(await within(dialog).findByText("You like it quiet, clear and uncluttered.")).toBeTruthy()
  expect(post).toHaveBeenCalledTimes(2)
  expect(post.mock.calls[1]).toEqual(post.mock.calls[0])
})

test("Say it your way gives every reply a name a screen reader can read", async () => {
  const say: TasteGame = {
    id: "say-it",
    kind: "voice",
    title: "Say it your way",
    blurb: "Replies.",
    seconds: 60,
    rounds: [{ id: "ready", prompt: "Is it ready?", options: ["Yep, ship it.", "It looks good to me.", "Looks great!"].map((title, i) => ({ id: "abc"[i]!, title, style: { layout: "chat" } })) }],
  }
  render(<WarmUps taste={taste({ games: [say] })} />)

  fireEvent.click(screen.getByRole("button", { name: "Play" }))
  const dialog = await screen.findByRole("dialog")
  expect(within(dialog).getByRole("button", { name: /Yep, ship it\./ })).toBeTruthy()
  expect(within(dialog).getByRole("button", { name: /It looks good to me\./ })).toBeTruthy()
})

test("Feel it offers Replay beside every moving card, outside the button that picks it", async () => {
  const feel: TasteGame = {
    id: "feel-it",
    kind: "duel",
    title: "Feel it",
    blurb: "Ways to move.",
    seconds: 60,
    rounds: [{ id: "menu", prompt: "A menu opens", options: ["grow", "fade", "none"].map((move, i) => ({ id: "abc"[i]!, title: `Menu ${move}`, hint: `${move} hint`, style: { layout: "motion", scene: "menu", move } })) }],
  }
  const post = vi.spyOn(api, "post").mockResolvedValue(played())
  render(<WarmUps taste={taste({ games: [feel] })} />)

  fireEvent.click(screen.getByRole("button", { name: "Play" }))
  const dialog = await screen.findByRole("dialog")
  const replay = within(dialog).getByRole("button", { name: "Replay Menu grow" })
  expect(replay.closest("button:not([aria-label])")).toBeNull()
  const before = dialog.querySelectorAll(".feel-now").length
  fireEvent.click(replay)
  expect(dialog.querySelectorAll(".feel-now").length).toBe(before + 1)
  expect(post).not.toHaveBeenCalled()
})

test("each guess in the reflection can be answered, and the answer is sent with the end it named", async () => {
  const post = vi.spyOn(api, "post").mockResolvedValueOnce(played()).mockResolvedValue({ ok: true })
  render(<WarmUps taste={taste()} />)

  fireEvent.click(screen.getAllByRole("button", { name: "Play" })[0]!)
  const dialog = await screen.findByRole("dialog")
  fireEvent.click(within(dialog).getByRole("button", { name: /Quiet/ }))
  fireEvent.click(await within(dialog).findByRole("button", { name: "Light" }))

  await within(dialog).findByText(quietGuess.text)
  expect(within(dialog).getAllByRole("button", { name: "That's me" })).toHaveLength(1)
  fireEvent.click(within(dialog).getByRole("button", { name: "Not really" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/observer/taste/guess", { axis: "look", high: "false", answer: "no" }))
  expect(within(dialog).getByRole("button", { name: "Not really" }).getAttribute("aria-pressed")).toBe("true")
  expect(within(dialog).getByText("Noted. I will lean the other way.")).toBeTruthy()
  fireEvent.click(within(dialog).getByRole("button", { name: "That's me" }))
  await waitFor(() => expect(post).toHaveBeenLastCalledWith("/api/observer/taste/guess", { axis: "look", high: "false", answer: "yes" }))
  expect(within(dialog).getByRole("button", { name: "That's me" }).getAttribute("aria-pressed")).toBe("true")
})

test("after the last round the reflection heading takes focus, so it is announced", async () => {
  vi.spyOn(api, "post").mockResolvedValue(played())
  render(<WarmUps taste={taste()} />)

  fireEvent.click(screen.getAllByRole("button", { name: "Play" })[0]!)
  const dialog = await screen.findByRole("dialog")
  fireEvent.click(within(dialog).getByRole("button", { name: /Quiet/ }))
  fireEvent.click(await within(dialog).findByRole("button", { name: "Light" }))

  const heading = await within(dialog).findByRole("heading", { name: "What I noticed" })
  expect(document.activeElement).toBe(heading)
})
