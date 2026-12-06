import { turboTokens } from "../../../../../design/tokens/tokens"

/** Motion tokens for JS-driven animation (Motion, WAAPI). CSS uses the matching --motion-* variables. */
export const motionTokens = turboTokens.motion

/** A token curve as a CSS/WAAPI easing string. */
export const cssEase = (curve: readonly [number, number, number, number]) => `cubic-bezier(${curve.join(", ")})`
