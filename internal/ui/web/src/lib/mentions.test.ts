import { expect, test } from "vite-plus/test"

import { deleteMention, mentionRanges, mentionSegments, snapOutOfMention, stepOverMention } from "@/lib/mentions"

const labels = ["Users", "Pages and what each shows", "Pages"]

test("a mention is found as one block, longest label first, and only as a whole word", () => {
  const text = "Change @Pages and what each shows and @Users, not me@Users.com or @Usersx"
  const found = mentionRanges(text, labels).map(([s, e]) => text.slice(s, e))
  expect(found).toEqual(["@Pages and what each shows", "@Users"])
})

test("backspace next to a mention removes the whole block and nothing before it", () => {
  const text = "Change @Users"
  const ranges = mentionRanges(text, labels)
  expect(deleteMention(text, text.length, "Backspace", ranges)).toEqual({ text: "Change ", caret: 7 })
  expect(deleteMention(text, 7, "Delete", ranges)).toEqual({ text: "Change ", caret: 7 })
  expect(deleteMention(text, 3, "Backspace", ranges)).toBeNull()
  expect(deleteMention(text, text.length, "Delete", ranges)).toBeNull()
})

test("arrows step over a mention and a caret inside one moves to the nearer edge", () => {
  const text = "a @Users b"
  const ranges = mentionRanges(text, labels)
  expect(stepOverMention(8, "left", ranges)).toBe(2)
  expect(stepOverMention(2, "right", ranges)).toBe(8)
  expect(stepOverMention(5, "left", ranges)).toBeNull()
  expect(snapOutOfMention(3, ranges)).toBe(2)
  expect(snapOutOfMention(7, ranges)).toBe(8)
  expect(snapOutOfMention(8, ranges)).toBeNull()
})

test("segments cover the whole text in order", () => {
  const text = "a @Users b"
  expect(mentionSegments(text, mentionRanges(text, labels))).toEqual([
    { text: "a ", mention: false },
    { text: "@Users", mention: true },
    { text: " b", mention: false },
  ])
})
