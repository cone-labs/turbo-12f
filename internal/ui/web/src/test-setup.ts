import { MotionGlobalConfig } from "motion/react"

MotionGlobalConfig.skipAnimations = true

window.matchMedia = (query: string) =>
  ({
    matches: false,
    media: query,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }) as unknown as MediaQueryList
