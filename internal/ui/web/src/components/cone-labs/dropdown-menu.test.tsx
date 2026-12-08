import { cleanup, render, screen } from "@testing-library/react"
import { afterEach, expect, test } from "vite-plus/test"

import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuTrigger } from "@/components/cone-labs/dropdown-menu"

afterEach(cleanup)

// React writes `data-inset="false"` for a plain item, so the indent utility must key on the value: `data-[inset]`
// matches the bare attribute and pushed every item's content 2rem from the start edge, against 0.5rem at the end.
test("only an inset item or label asks for the extra start indent", () => {
  render(
    <DropdownMenu defaultOpen>
      <DropdownMenuTrigger>Open</DropdownMenuTrigger>
      <DropdownMenuContent>
        <DropdownMenuLabel>Plain label</DropdownMenuLabel>
        <DropdownMenuItem>Plain</DropdownMenuItem>
        <DropdownMenuItem inset>Indented</DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>,
  )
  const indent = (text: string) => {
    const el = screen.getByText(text)
    return { asked: el.getAttribute("data-inset") === "true", bare: el.className.split(" ").includes("data-[inset]:ps-8") }
  }
  expect(indent("Plain")).toEqual({ asked: false, bare: false })
  expect(indent("Plain label")).toEqual({ asked: false, bare: false })
  expect(indent("Indented")).toEqual({ asked: true, bare: false })
})
