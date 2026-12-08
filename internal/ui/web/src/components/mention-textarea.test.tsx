import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { useState } from "react"
import { afterEach, expect, test } from "vite-plus/test"

import { MentionTextarea } from "@/components/mention-textarea"

afterEach(cleanup)

const mentions = ["Users", "How it looks"]

function Box({ start }: { start: string }) {
  const [value, setValue] = useState(start)
  return <MentionTextarea aria-label="Answer" value={value} onValueChange={setValue} mentions={mentions} />
}

function press(box: HTMLTextAreaElement, key: string, caret: number) {
  box.setSelectionRange(caret, caret)
  fireEvent.keyDown(box, { key })
}

test("backspace removes a whole mention in one press", () => {
  render(<Box start="Please change @How it looks" />)
  const box = screen.getByRole("textbox", { name: "Answer" }) as HTMLTextAreaElement
  press(box, "Backspace", box.value.length)
  expect(box.value).toBe("Please change ")
})

test("delete before a mention removes the whole block and keeps the text after it", () => {
  render(<Box start="@Users first" />)
  const box = screen.getByRole("textbox", { name: "Answer" }) as HTMLTextAreaElement
  press(box, "Delete", 0)
  expect(box.value).toBe(" first")
})

test("backspace elsewhere is left to the browser", () => {
  render(<Box start="Hello @Users" />)
  const box = screen.getByRole("textbox", { name: "Answer" }) as HTMLTextAreaElement
  box.setSelectionRange(3, 3)
  const notHandled = fireEvent.keyDown(box, { key: "Backspace" })
  expect(notHandled).toBe(true)
  expect(box.value).toBe("Hello @Users")
})

test("an arrow next to a mention jumps over it, so the caret never rests inside", () => {
  render(<Box start="a @Users b" />)
  const box = screen.getByRole("textbox", { name: "Answer" }) as HTMLTextAreaElement
  press(box, "ArrowLeft", 8)
  expect(box.selectionStart).toBe(2)
})
