import { expect, test } from "vite-plus/test"

import type { PrefField } from "@/api/types"
import { numberText, prefControl, prefGroup, prefSummary } from "@/components/project-settings/pref-labels"

const file = ".t12/preferences.json"

function field(key: string, patch: Partial<PrefField> = {}): PrefField {
  return { key, file, kind: "text", help: "", enum: null, min: 0, max: 0, safety: false, required: false, value: "", set: false, ...patch }
}

test("settings fall into themed groups by what their key says, and unknown keys land in Other", () => {
  const group = (key: string) => prefGroup(field(key), file)
  expect(group("roles.review.model")).toBe("team")
  expect(group("autonomy.level")).toBe("flow")
  expect(group("budgets.retry_tokens_per_task")).toBe("spend")
  expect(group("capacity.agent_slots")).toBe("speed")
  expect(group("capacity.quiet_window_s")).toBe("waiting")
  expect(group("budgets.wait_hours")).toBe("waiting")
  expect(group("merge_policy.mode")).toBe("safety")
  expect(group("tools.docs")).toBe("checks")
  expect(group("something.new")).toBe("other")
  expect(prefGroup(field("commands.unit", { file: ".t12/config.json" }), file)).toBe("facts")
})

test("a setting picks the control that fits its shape", () => {
  expect(prefControl(field("budgets.retry_tokens_per_task", { kind: "number", min: 0, max: 5 }))).toBe("digits")
  expect(prefControl(field("budgets.diff_cap_lines", { kind: "number", min: 0, max: 10000 }))).toBe("stepper")
  expect(prefControl(field("qc.explorer", { kind: "choice", enum: ["false", "true"] }))).toBe("switch")
  expect(prefControl(field("autonomy.level", { kind: "choice", enum: ["review", "default", "auto", "turbo"] }))).toBe("segments")
  expect(prefControl(field("roles.default.thinking", { kind: "choice", enum: ["default", "off", "low", "medium", "high"] }))).toBe("select")
  expect(prefControl(field("roles.default.model"))).toBe("text")
})

test("numbers read with their unit, and special values say what they mean", () => {
  expect(numberText("budgets.retry_tokens_per_task", "3")).toBe("3 tries")
  expect(numberText("budgets.retry_tokens_per_task", "1")).toBe("1 try")
  expect(numberText("budgets.diff_cap_lines", "0")).toBe("No cap")
  expect(numberText("budgets.wait_hours", "-1")).toBe("Never pauses")
  expect(numberText("capacity.quiet_window_s", "120")).toBe("2 min")
})

test("a group summary lists values with their units before any choice", () => {
  const summary = prefSummary([
    field("budgets.retry_tokens_per_task", { kind: "number", min: 0, max: 5, value: "2" }),
    field("budgets.diff_cap_lines", { kind: "number", min: 0, max: 10000, value: "800" }),
    field("autonomy.level", { kind: "choice", enum: ["review", "default", "auto"], value: '"auto"' }),
  ])
  expect(summary).toBe("2 tries · 800 lines")
})
