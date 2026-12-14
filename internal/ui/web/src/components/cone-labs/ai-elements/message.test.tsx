import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { afterEach, expect, test, vi } from "vite-plus/test"

import { AIMessageCopyButton } from "@/components/cone-labs/ai-elements/message"

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  Reflect.deleteProperty(document, "execCommand")
})

function stubClipboard(writeText: (text: string) => Promise<void>) {
  Object.defineProperty(navigator, "clipboard", { configurable: true, value: { writeText } })
}

function stubExecCommand(result: boolean) {
  const execCommand = vi.fn(() => result)
  Object.defineProperty(document, "execCommand", { configurable: true, value: execCommand })
  return execCommand
}

test("copying uses the clipboard API and leaves the textarea fallback alone when it works", async () => {
  const writeText = vi.fn(() => Promise.resolve())
  stubClipboard(writeText)
  const execCommand = stubExecCommand(true)
  const onCopy = vi.fn()
  render(<AIMessageCopyButton value="hello" onCopy={onCopy} />)

  fireEvent.click(screen.getByRole("button"))
  await waitFor(() => expect(onCopy).toHaveBeenCalled())
  expect(writeText).toHaveBeenCalledWith("hello")
  expect(execCommand).not.toHaveBeenCalled()
})

test("when the clipboard API rejects, the text is copied from a selected textarea and the textarea is removed", async () => {
  stubClipboard(() => Promise.reject(new Error("denied")))
  let copied: string | undefined
  const execCommand = vi.fn(() => {
    copied = document.querySelector("textarea")?.value
    return true
  })
  Object.defineProperty(document, "execCommand", { configurable: true, value: execCommand })
  const onCopy = vi.fn()
  const onError = vi.fn()
  render(<AIMessageCopyButton value="hello" onCopy={onCopy} onError={onError} />)

  fireEvent.click(screen.getByRole("button"))
  await waitFor(() => expect(onCopy).toHaveBeenCalled())
  expect(execCommand).toHaveBeenCalledWith("copy")
  expect(copied).toBe("hello")
  expect(document.querySelector("textarea")).toBeNull()
  expect(onError).not.toHaveBeenCalled()
})

test("when both ways fail, the error reaches onError", async () => {
  stubClipboard(() => Promise.reject(new Error("denied")))
  stubExecCommand(false)
  const onError = vi.fn()
  render(<AIMessageCopyButton value="hello" onError={onError} />)

  fireEvent.click(screen.getByRole("button"))
  await waitFor(() => expect(onError).toHaveBeenCalledWith(new Error("Unable to copy")))
})
