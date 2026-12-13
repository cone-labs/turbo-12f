import { describe, expect, it } from "vite-plus/test"
import indexHtml from "../../index.html?raw"
import motionInit from "../../public/motion-init.js?raw"
import { motionPauseScript, spring, springCss } from "@/lib/motion"

describe("motion", () => {
  it("applies the saved pause choice before paint with the same code as motionPauseScript", () => {
    expect(motionInit).toContain(motionPauseScript)
  })

  it("swaps a spatial spring for the effects spring of its speed under reduced motion", () => {
    expect(springCss("spatial-default", true)).toEqual(springCss("effects-default"))
    expect(spring("spatial-fast", true)).toEqual(spring("effects-fast"))
    expect(springCss("spatial-default").duration).toBe(435)
    expect(springCss("effects-fast").easing).toMatch(/^linear\(/)
  })

  it("loads the theme and motion init scripts as external files before the module entry, with no inline script", () => {
    const scripts = [...indexHtml.matchAll(/<script\b([^>]*)>([^<]*)<\/script>/g)].map(([, attrs, body]) => ({
      src: /\bsrc="([^"]+)"/.exec(attrs ?? "")?.[1],
      module: /\btype="module"/.test(attrs ?? ""),
      body: (body ?? "").trim(),
    }))
    expect(scripts.map((script) => script.src)).toEqual(["/theme-init.js", "/motion-init.js", "/src/main.tsx"])
    expect(scripts.map((script) => script.module)).toEqual([false, false, true])
    expect(scripts.every((script) => script.body === "")).toBe(true)
  })
})
