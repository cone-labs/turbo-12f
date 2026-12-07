import { describe, expect, it } from "vite-plus/test"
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
})
