import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react"
import { MemoryRouter } from "react-router"
import { afterEach, expect, test, vi } from "vite-plus/test"

import { api, ApiError } from "@/api/client"
import type { ConnectionsPage, ConnectionView } from "@/api/types"
import { resetAppStore, useApp } from "@/lib/store"
import { emptyHome, viewerUser } from "@/lib/test-utils"
import { ConnectAIHost } from "@/components/account/connections/connect-ai-host"
import { closeConnectAI } from "@/lib/connect-ai"
import { ConnectionsPageView } from "@/pages/setup"

afterEach(() => {
  cleanup()
  closeConnectAI()
  vi.restoreAllMocks()
  resetAppStore()
})

const idle = (kind: ConnectionView["kind"], name: string): ConnectionView => ({ kind, name, connected: false })

const none: ConnectionsPage = {
  githubSignIn: true,
  sealing: true,
  shared: false,
  canDeploy: false,
  connections: [idle("github", "GitHub"), idle("agy", "Gemini"), idle("omp", "Claude and GPT"), idle("cloudflare", "Cloudflare"), idle("vercel", "Vercel")],
}

const editor: ConnectionsPage = { ...none, canDeploy: true }

function renderPage(page: ConnectionsPage, url = "/connections", owners?: () => unknown) {
  vi.spyOn(api, "get").mockImplementation(async (path: string) => {
    if (path === "/api/connections") return structuredClone(page) as never
    if (path === "/api/github/owners" && owners) return owners() as never
    throw new Error("unexpected " + path)
  })
  return render(
    <MemoryRouter initialEntries={[url]}>
      <ConnectionsPageView />
      <ConnectAIHost />
    </MemoryRouter>,
  )
}

async function openGemini() {
  fireEvent.click(await screen.findByRole("button", { name: "Connect Gemini" }))
  return within(await screen.findByRole("dialog"))
}

test("every signed-in person sees their own connections, not an Operator gate", async () => {
  resetAppStore(viewerUser)
  renderPage(none)
  expect(await screen.findByRole("heading", { level: 1, name: "Connections" })).toBeTruthy()
  expect(screen.getAllByRole("heading", { level: 2 }).map((h) => h.textContent)).toEqual(["Your connections"])
  expect(screen.queryByText("Operator access required")).toBeNull()
  const list = screen.getByRole("list", { name: "Your connections" })
  const headings = within(list).getAllByRole("heading", { level: 3 })
  expect(headings.map((h) => h.textContent)).toEqual(["GitHub", "Gemini", "Claude", "GPT"])
  for (const h of headings) expect(h.getAttribute("tabindex")).toBeNull()
  expect(within(list).getAllByText("Not connected")).toHaveLength(4)
  const github = screen.getByText("Connect GitHub").closest("a")
  expect(github?.getAttribute("href")).toBe("/api/signin/github?intent=link&return=connections")
})

test("a connected GitHub whose own account lacks the App says GitHub will refuse a repository there, until installed", async () => {
  resetAppStore(viewerUser)
  let installed = false
  const page: ConnectionsPage = { ...none, connections: [{ kind: "github", name: "GitHub", connected: true, label: "huyhuyhuy8s" }, idle("agy", "Gemini"), idle("omp", "Claude and GPT")] }
  renderPage(page, "/connections", () => ({
    login: "huyhuyhuy8s",
    login_ready: installed,
    install_url: "https://github.com/apps/turbo-12f/installations/new",
    orgs: ["cone-labs"],
  }))
  const notice = await screen.findByRole("alert")
  expect(notice.textContent).toContain("GitHub will refuse a new repository in huyhuyhuy8s")
  expect(within(notice).getByRole("link", { name: "Install the App on huyhuyhuy8s" }).getAttribute("href")).toBe(
    "https://github.com/apps/turbo-12f/installations/new",
  )
  installed = true
  fireEvent.click(within(notice).getByRole("button", { name: "I installed it, check again" }))
  await waitFor(() => expect(screen.queryByText(/GitHub will refuse a new repository/)).toBeNull())
})

test("an API key is pasted once, checked with its company, sealed, and never shown back", async () => {
  resetAppStore(viewerUser)
  renderPage(none)
  const post = vi.spyOn(api, "post").mockResolvedValue({ ok: true, notice: "Claude and GPT is connected to your account." } as never)
  fireEvent.click(await screen.findByRole("button", { name: "Connect Claude" }))
  const dialog = await screen.findByRole("dialog")
  expect(within(dialog).getByRole("heading", { name: "Connect Claude" })).toBeTruthy()
  expect(within(dialog).getByText(/Open the Anthropic console/).closest("a")?.getAttribute("href")).toBe("https://console.anthropic.com/settings/keys")
  expect(within(dialog).getByText(/Sealed on the server/)).toBeTruthy()
  const key = within(dialog).getByLabelText("Paste your Claude key") as HTMLInputElement
  expect(key.type).toBe("password")
  fireEvent.change(key, { target: { value: "sk-ant-test-key-0123456789" } })
  fireEvent.click(within(dialog).getByRole("button", { name: "Connect Claude" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/connections/omp", { anthropicKey: "sk-ant-test-key-0123456789", check: "1" }))
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull())
  expect(document.body.textContent).not.toContain("sk-ant-test-key-0123456789")
})

test("the guided dialog starts at the choice of AI, notices a key for another AI, and says plainly when a key is refused", async () => {
  resetAppStore(viewerUser)
  renderPage({ ...none, connections: [idle("github", "GitHub"), { kind: "agy", name: "Gemini", connected: true, provides: [{ field: "gemini_api_key", title: "Gemini API key" }] }, idle("omp", "Claude and GPT")] })
  const post = vi.spyOn(api, "post").mockRejectedValue(new ApiError(400, "OpenAI did not accept this key. Check that you copied all of it, or create a new one."))
  fireEvent.click(await screen.findByRole("button", { name: "Connect GPT" }))
  const dialog = await screen.findByRole("dialog")
  const key = within(dialog).getByLabelText("Paste your GPT key")
  fireEvent.change(key, { target: { value: "sk-ant-pasted-the-wrong-one" } })
  expect(within(dialog).getByText(/This looks like a Claude key/)).toBeTruthy()
  fireEvent.click(within(dialog).getByRole("button", { name: "Connect Claude instead" }))
  expect(within(dialog).getByRole("heading", { name: "Connect Claude" })).toBeTruthy()
  fireEvent.click(within(dialog).getByRole("button", { name: "All AIs" }))
  const choices = within(dialog).getByRole("group", { name: "Choose an AI" })
  expect(within(choices).getAllByRole("button").map((b) => b.textContent)).toEqual(["Geminiby Google Connected", "Claudeby Anthropic", "GPTby OpenAI"])
  fireEvent.click(within(choices).getByRole("button", { name: /GPT/ }))
  fireEvent.change(within(dialog).getByLabelText("Paste your GPT key"), { target: { value: "sk-typo" } })
  fireEvent.click(within(dialog).getByRole("button", { name: "Connect GPT" }))
  expect(await within(dialog).findByRole("alert")).toBeTruthy()
  expect(within(dialog).getByRole("alert").textContent).toContain("OpenAI did not accept this key")
  expect(post).toHaveBeenCalledWith("/api/connections/omp", { openaiKey: "sk-typo", check: "1" })
  expect(screen.queryByRole("dialog")).not.toBeNull()
})

test("Gemini offers an API key first and a sign-in file chosen from disk, not pasted base64", async () => {
  resetAppStore(viewerUser)
  renderPage(none)
  const post = vi.spyOn(api, "post").mockResolvedValue({ ok: true } as never)
  const dialog = await openGemini()
  expect(dialog.getByRole<HTMLInputElement>("radio", { name: /API key/ }).checked).toBe(true)
  expect(dialog.getByLabelText("Paste your Gemini key")).toBeTruthy()
  expect(document.body.textContent).not.toContain("base64")
  fireEvent.click(dialog.getByRole("radio", { name: /Sign-in/ }))
  expect(dialog.getByText("DBUS_SESSION_BUS_ADDRESS=unix:path=/nonexistent agy")).toBeTruthy()
  const file = dialog.getByLabelText("Choose the sign-in file") as HTMLInputElement
  const token = new File([new Uint8Array([123, 34, 116, 34, 58, 49, 125])], "antigravity-oauth-token")
  fireEvent.change(file, { target: { files: [token] } })
  expect(await dialog.findByText(/ready to seal/)).toBeTruthy()
  fireEvent.click(dialog.getByRole("button", { name: "Connect Gemini" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/connections/agy", { tokenFile: btoa('{"t":1}') }))
})

test("a new Gemini sign-in file asks for the Google Cloud project again, and a file left behind is not sent", async () => {
  resetAppStore(viewerUser)
  const held: ConnectionView = { kind: "agy", name: "Gemini", connected: true, provides: [{ field: "oauth_token", title: "Google sign-in" }, { field: "gcp_project", title: "Google Cloud project my-proj" }] }
  renderPage({ ...none, connections: [idle("github", "GitHub"), held, idle("omp", "Claude and GPT")] })
  const post = vi.spyOn(api, "post").mockResolvedValue({ ok: true } as never)
  fireEvent.click(await screen.findByRole("button", { name: "Manage Gemini" }))
  const dialog = within(await screen.findByRole("dialog"))
  fireEvent.click(dialog.getByRole("radio", { name: /Sign-in/ }))
  const pick = () => fireEvent.change(dialog.getByLabelText("Choose the sign-in file"), { target: { files: [new File(["x"], "antigravity-oauth-token")] } })
  pick()
  await dialog.findByText(/ready to seal/)
  fireEvent.click(dialog.getByRole("button", { name: "Save changes" }))
  expect((await dialog.findByRole("alert")).textContent).toContain("Enter your Google Cloud project ID again")
  expect(post).not.toHaveBeenCalled()

  fireEvent.click(dialog.getByRole("radio", { name: /API key/ }))
  fireEvent.click(dialog.getByRole("radio", { name: /Sign-in/ }))
  fireEvent.click(dialog.getByRole("button", { name: "Save changes" }))
  expect((await dialog.findByRole("alert")).textContent).toContain("Choose a new sign-in file")
  expect(post).not.toHaveBeenCalled()
})

test("the method switch is one radio group that shows one method at a time and clears feedback when switching", async () => {
  resetAppStore(viewerUser)
  renderPage(none)
  const dialog = await openGemini()
  const radios = dialog.getAllByRole<HTMLInputElement>("radio")
  expect(radios.map((radio) => [radio.type, radio.name, radio.checked])).toEqual([
    ["radio", "connect-ai-method", true],
    ["radio", "connect-ai-method", false],
  ])
  const key = dialog.getByLabelText("Paste your Gemini key")
  expect(dialog.queryByLabelText("Choose the sign-in file")).toBeNull()
  fireEvent.click(dialog.getByRole("button", { name: "Connect Gemini" }))
  expect((await dialog.findByRole("alert")).textContent).toBe("Paste your Gemini key first.")
  expect(key.getAttribute("aria-invalid")).toBe("true")
  fireEvent.click(dialog.getByRole("radio", { name: /Sign-in/ }))
  expect(dialog.queryByRole("alert")).toBeNull()
  expect(dialog.queryByLabelText("Paste your Gemini key")).toBeNull()
  expect(dialog.getByLabelText("Choose the sign-in file")).toBeTruthy()
  fireEvent.click(dialog.getByRole("button", { name: "Connect Gemini" }))
  expect((await dialog.findByRole("alert")).textContent).toBe("Choose your sign-in file first.")
  expect(dialog.getByLabelText("Choose the sign-in file").getAttribute("aria-invalid")).toBe("true")
})

test("Claude and GPT share one sign-in file, and a pasted file is sent as text", async () => {
  resetAppStore(viewerUser)
  renderPage(none)
  const post = vi.spyOn(api, "post").mockResolvedValue({ ok: true } as never)
  fireEvent.click(await screen.findByRole("button", { name: "Connect Claude" }))
  const dialog = within(await screen.findByRole("dialog"))
  fireEvent.click(dialog.getByRole("radio", { name: /Sign-in/ }))
  expect(dialog.getByText("omp --profile t12-worker")).toBeTruthy()
  expect(dialog.getByText("One file signs in both Claude and GPT.")).toBeTruthy()
  expect(dialog.queryByRole("button", { name: "More options" })).toBeNull()
  fireEvent.click(dialog.getByRole("button", { name: "Connect Claude" }))
  expect((await dialog.findByRole("alert")).textContent).toBe("Choose your sign-in file first.")
  fireEvent.click(dialog.getByRole("button", { name: "Paste its contents instead" }))
  fireEvent.change(dialog.getByLabelText("Paste the sign-in file"), { target: { value: ' {"anthropic":{"key":1}} ' } })
  fireEvent.click(dialog.getByRole("button", { name: "Connect Claude" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/connections/omp", { authJson: '{"anthropic":{"key":1}}' }))
})

test("a connected AI opens as Manage with what it holds, and offers both methods", async () => {
  resetAppStore(viewerUser)
  renderPage({ ...none, connections: [idle("github", "GitHub"), idle("agy", "Gemini"), { kind: "omp", name: "Claude and GPT", connected: true, provides: [{ field: "anthropic_api_key", title: "Anthropic API key" }] }] })
  fireEvent.click(await screen.findByRole("button", { name: "Manage Claude" }))
  const dialog = within(await screen.findByRole("dialog"))
  expect(await dialog.findByRole("heading", { name: "Manage Claude" })).toBeTruthy()
  expect(dialog.getByRole("list", { name: "What is connected" }).textContent).toContain("Anthropic API key")
  expect(dialog.getByRole("radio", { name: /API key/ })).toBeTruthy()
  expect(dialog.getByRole("radio", { name: /Sign-in/ })).toBeTruthy()
  expect(dialog.getByRole("button", { name: "Save changes" })).toBeTruthy()
})

test("every way in opens the one dialog: Connect, a deep link to one AI and a deep link to the choice", async () => {
  resetAppStore(viewerUser)
  renderPage(none, "/connections?connect=gemini")
  expect(await within(await screen.findByRole("dialog")).findByRole("heading", { name: "Connect Gemini" })).toBeTruthy()
  cleanup()
  closeConnectAI()
  renderPage(none, "/connections?connect=ai")
  expect(await within(await screen.findByRole("dialog")).findByRole("heading", { name: "Connect an AI" })).toBeTruthy()
})

test("Cloudflare describes each validation error on only the offending field", async () => {
  resetAppStore(viewerUser)
  renderPage(editor)
  fireEvent.click(await screen.findByRole("button", { name: "Connect Cloudflare" }))
  const dialog = within(await screen.findByRole("dialog"))
  const token = dialog.getByLabelText("Cloudflare API token")
  const account = dialog.getByLabelText("Account id")
  const connect = dialog.getByRole("button", { name: "Connect" })
  fireEvent.click(connect)
  const alert = await dialog.findByRole("alert")
  expect(token.getAttribute("aria-describedby")?.split(" ")).toContain(alert.id)
  expect(token.getAttribute("aria-invalid")).toBe("true")
  expect(account.getAttribute("aria-invalid")).toBeNull()
  fireEvent.change(token, { target: { value: "test-token" } })
  expect(token.getAttribute("aria-invalid")).toBeNull()
  fireEvent.click(connect)
  expect(account.getAttribute("aria-invalid")).toBe("true")
  expect(token.getAttribute("aria-invalid")).toBeNull()
})

test("Gemini can run under a Google Cloud project's licence, an optional extra of the sign-in", async () => {
  resetAppStore(viewerUser)
  renderPage(none)
  const post = vi.spyOn(api, "post").mockResolvedValue({ ok: true } as never)
  const dialog = await openGemini()
  fireEvent.click(dialog.getByRole("radio", { name: /Sign-in/ }))
  fireEvent.click(dialog.getByRole("button", { name: "More options" }))
  fireEvent.change(dialog.getByLabelText("Google Cloud project ID"), { target: { value: "my-project-123" } })
  fireEvent.click(dialog.getByRole("button", { name: "Connect Gemini" }))
  expect(await dialog.findByText(/Choose your Google sign-in file as well/)).toBeTruthy()
  expect(dialog.getByLabelText("Google Cloud project ID").getAttribute("aria-invalid")).toBeNull()
  expect(dialog.getByLabelText("Choose the sign-in file").getAttribute("aria-invalid")).toBe("true")
  expect(post).not.toHaveBeenCalled()

  const token = new File([new Uint8Array([123, 34, 116, 34, 58, 49, 125])], "antigravity-oauth-token")
  fireEvent.change(dialog.getByLabelText("Choose the sign-in file"), { target: { files: [token] } })
  expect(await dialog.findByText(/ready to seal/)).toBeTruthy()
  fireEvent.change(dialog.getByLabelText("Google Cloud project ID"), { target: { value: "My Project" } })
  fireEvent.click(dialog.getByRole("button", { name: "Connect Gemini" }))
  expect(await dialog.findByText(/Enter the Google Cloud project ID/)).toBeTruthy()
  expect(dialog.getByLabelText("Google Cloud project ID").getAttribute("aria-invalid")).toBe("true")
  expect(post).not.toHaveBeenCalled()

  fireEvent.change(dialog.getByLabelText("Google Cloud project ID"), { target: { value: "my-project-123" } })
  fireEvent.change(dialog.getByLabelText("Location (optional)"), { target: { value: "europe-west4" } })
  fireEvent.click(dialog.getByRole("button", { name: "Connect Gemini" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/connections/agy", { tokenFile: btoa('{"t":1}'), gcpProject: "my-project-123", gcpLocation: "europe-west4" }))
})

test("a connected Gemini sign-in is kept when only the project changes, and says so", async () => {
  resetAppStore(viewerUser)
  renderPage({
    ...none,
    connections: [idle("github", "GitHub"), { kind: "agy", name: "Gemini", connected: true, licence: "Personal Google account", provides: [{ field: "oauth_token", title: "Google sign-in" }] }, idle("omp", "Claude and GPT")],
  })
  const post = vi.spyOn(api, "post").mockResolvedValue({ ok: true } as never)
  expect(await screen.findByText(/Licence: Personal Google account/)).toBeTruthy()
  fireEvent.click(screen.getByRole("button", { name: "Manage Gemini" }))
  const dialog = within(await screen.findByRole("dialog"))
  expect(await dialog.findByRole("heading", { name: "Manage Gemini" })).toBeTruthy()
  expect(dialog.getByRole("button", { name: "Remove Google sign-in" })).toBeTruthy()
  fireEvent.click(dialog.getByRole("radio", { name: /Sign-in/ }))
  expect(dialog.getByText(/A sign-in is connected already/)).toBeTruthy()
  fireEvent.click(dialog.getByRole("button", { name: "Save changes" }))
  expect(await dialog.findByText(/Choose a new sign-in file, or add a project/)).toBeTruthy()
  expect(post).not.toHaveBeenCalled()
  fireEvent.click(dialog.getByRole("button", { name: "More options" }))
  fireEvent.change(dialog.getByLabelText("Google Cloud project ID"), { target: { value: "my-project-123" } })
  fireEvent.click(dialog.getByRole("button", { name: "Save changes" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/connections/agy", { gcpProject: "my-project-123" }))
})

test("a connected tool shows what it holds and when a run used it, and a single key can be removed or the whole connection dropped", async () => {
  resetAppStore(viewerUser)
  renderPage({
    ...none,
    connections: [
      { kind: "github", name: "GitHub", connected: true, label: "lan-dev", updatedAt: "2026-11-30T08:00:00Z", expiresAt: "2026-11-30T16:00:00Z" },
      idle("agy", "Gemini"),
      {
        kind: "omp",
        name: "Claude and GPT",
        connected: true,
        updatedAt: "2026-11-30T08:00:00Z",
        lastUsedAt: new Date(Date.now() - 3 * 3600 * 1000).toISOString(),
        provides: [
          { field: "anthropic_api_key", title: "Anthropic API key" },
          { field: "openai_api_key", title: "OpenAI API key" },
        ],
      },
    ],
  })
  expect(await screen.findByText("@lan-dev")).toBeTruthy()
  expect(screen.getAllByText("Connected")).toHaveLength(3)
  expect(screen.getAllByText("Last used 3 hours ago")).toHaveLength(2)
  expect(screen.getByText("Anthropic API key")).toBeTruthy()
  expect(screen.getByText("OpenAI API key")).toBeTruthy()
  const post = vi.spyOn(api, "post").mockResolvedValue({ ok: true, notice: "done" } as never)
  fireEvent.click(screen.getByRole("button", { name: "Manage Claude" }))
  const dialog = await screen.findByRole("dialog")
  fireEvent.click(await within(dialog).findByRole("button", { name: "Remove OpenAI API key" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/connections/omp/remove", { part: "openai_api_key" }))
  expect(screen.queryByRole("dialog")).not.toBeNull()
  const disconnect = within(dialog).getByRole("button", { name: "Disconnect Claude and GPT" })
  await waitFor(() => expect((disconnect as HTMLButtonElement).disabled).toBe(false))
  fireEvent.click(disconnect)
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/connections/omp/remove", {}))
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull())
})

test("Test connection asks the provider and says what it found, in words", async () => {
  resetAppStore(viewerUser)
  renderPage({ ...none, connections: [idle("github", "GitHub"), idle("agy", "Gemini"), { kind: "omp", name: "Claude and GPT", connected: true, provides: [{ field: "anthropic_api_key", title: "Anthropic API key" }] }] })
  const post = vi.spyOn(api, "post").mockResolvedValue({
    results: [
      { field: "anthropic_api_key", title: "Anthropic API key", ok: false, verified: true, message: "Anthropic refused it. Replace it with a working one." },
      { field: "auth_json", title: "omp sign-in", ok: true, verified: false, message: "The file looks complete." },
    ],
  } as never)
  fireEvent.click(await screen.findByRole("button", { name: "Test Claude connection" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/connections/omp/test"))
  const results = await screen.findByRole("list", { name: "Test results" })
  expect(within(results).getByText(/Anthropic refused it/)).toBeTruthy()
  expect(within(results).getByText(/looks complete/)).toBeTruthy()
})

test("an expired GitHub sign-in is called out with the way to fix it", async () => {
  resetAppStore(viewerUser)
  renderPage({ ...none, connections: [{ kind: "github", name: "GitHub", connected: true, reconnect: true }, idle("agy", "Gemini"), idle("omp", "Claude and GPT")] })
  expect(await screen.findByText("Expired")).toBeTruthy()
  expect(screen.getByText("Sign in again", { selector: "a" })).toBeTruthy()
})

test("a factory without a sealing key says so and keeps the paste buttons off", async () => {
  resetAppStore(viewerUser)
  renderPage({ ...none, sealing: false })
  expect(await screen.findByText("Connections cannot be saved yet")).toBeTruthy()
  const btn = screen.getByRole("button", { name: "Connect Claude" })
  expect(btn.getAttribute("aria-disabled")).toBe("true")
})

test("the way back from GitHub is announced and the security note is said once", async () => {
  resetAppStore(viewerUser)
  renderPage(none, "/connections?view=detailed&github=denied")
  expect(await screen.findByText("You cancelled the GitHub sign-in, so nothing changed.")).toBeTruthy()
  expect(screen.getAllByText(/Sealed on the server/)).toHaveLength(1)
  expect(screen.queryByText(/How your credentials are protected/)).toBeNull()
  expect(screen.queryByText(/Used for/)).toBeNull()
  expect(screen.queryByText(/Runs fall back to the factory/)).toBeNull()
})

test("on a factory that lends its GitHub account, a person is told exactly what falls back", async () => {
  resetAppStore(viewerUser)
  renderPage({ ...none, shared: true })
  expect(await screen.findByText(/Your runs fall back to the factory's GitHub account when yours is missing\. Gemini, Claude and GPT always run on your own/)).toBeTruthy()
})

test("the team prompt sits on the same card padding as the connection rows", async () => {
  resetAppStore(viewerUser)
  useApp.getState().setHome({ ...emptyHome, teams: [] })
  renderPage(none)
  const prompt = await screen.findByRole("heading", { name: "Team" })
  const promptRow = prompt.closest("li") as HTMLElement
  const connectionRow = screen.getByRole("heading", { name: "GitHub" }).closest("li") as HTMLElement
  expect(promptRow.className).toBe(connectionRow.className)
  expect(promptRow.parentElement?.className).toBe(connectionRow.parentElement?.className)
  expect(screen.getByText("Set up a team").closest("a")?.getAttribute("href")).toBe("/welcome/team")
})

test("a person who edits no project is not offered hosting accounts", async () => {
  resetAppStore(viewerUser)
  renderPage(none)
  await screen.findByRole("list", { name: "Your connections" })
  expect(screen.queryByRole("list", { name: "Deploy" })).toBeNull()
  expect(screen.queryByRole("heading", { name: "Deploy" })).toBeNull()
})

test("an Editor sees a Deploy section with a Cloudflare and a Vercel card, apart from the credentials runs use", async () => {
  resetAppStore(viewerUser)
  renderPage(editor)
  expect(await screen.findByRole("heading", { level: 2, name: "Deploy" })).toBeTruthy()
  const own = screen.getByRole("list", { name: "Your connections" })
  expect(within(own).getAllByRole("heading", { level: 3 }).map((h) => h.textContent)).toEqual(["GitHub", "Gemini", "Claude", "GPT"])
  const deploy = screen.getByRole("list", { name: "Deploy" })
  expect(within(deploy).getAllByRole("heading", { level: 3 }).map((h) => h.textContent)).toEqual(["Cloudflare", "Vercel"])
  expect(within(deploy).getAllByText("Not connected")).toHaveLength(2)
  expect(screen.queryByText(/no limits from the factory/)).toBeNull()
  expect(screen.getByText("0/2")).toBeTruthy()
})

test("Gemini, Claude and GPT each show their own mark in the connection list", async () => {
  resetAppStore(viewerUser)
  renderPage(none)
  const own = await screen.findByRole("list", { name: "Your connections" })
  const mark = (name: string) => within(own).getByRole("heading", { name }).closest("li")?.querySelector("svg path")?.getAttribute("d")
  const marks = ["Gemini", "Claude", "GPT"].map(mark)
  expect(new Set(marks).size).toBe(3)
  expect(marks.every((d) => d && d.length > 100)).toBe(true)
})

test("Cloudflare: the guide says the factory cannot sign you up, links the account and the token, and names the least a token needs", async () => {
  resetAppStore(viewerUser)
  renderPage(editor)
  const post = vi.spyOn(api, "post").mockResolvedValue({ ok: true, notice: "Cloudflare is connected to your account." } as never)
  fireEvent.click(await screen.findByRole("button", { name: "Connect Cloudflare" }))
  const dialog = await screen.findByRole("dialog")
  expect(within(dialog).getByText(/The factory cannot open a Cloudflare account for you/)).toBeTruthy()
  expect(within(dialog).getByRole("link", { name: /Create a Cloudflare account/ }).getAttribute("href")).toBe("https://dash.cloudflare.com/sign-up")
  expect(within(dialog).getByRole("link", { name: /Create a custom API token/ }).getAttribute("href")).toBe("https://dash.cloudflare.com/profile/api-tokens")
  for (const scope of [/Workers Scripts · Edit/, /D1 · Edit/, /Account Settings · Read/]) expect(dialog.textContent).toMatch(scope)

  const token = within(dialog).getByLabelText("Cloudflare API token") as HTMLInputElement
  expect(token.type).toBe("password")
  fireEvent.click(within(dialog).getByRole("button", { name: "Connect" }))
  expect(await within(dialog).findByText("Paste your Cloudflare API token first.")).toBeTruthy()
  fireEvent.change(token, { target: { value: "cf-token-0123456789-abcdef" } })
  fireEvent.click(within(dialog).getByRole("button", { name: "Connect" }))
  expect(await within(dialog).findByText("Paste your Cloudflare account id too.")).toBeTruthy()
  fireEvent.change(within(dialog).getByLabelText("Account id"), { target: { value: "my-account" } })
  fireEvent.click(within(dialog).getByRole("button", { name: "Connect" }))
  expect(await within(dialog).findByText(/32 letters and digits/)).toBeTruthy()
  expect(post).not.toHaveBeenCalled()

  fireEvent.change(within(dialog).getByLabelText("Account id"), { target: { value: "0123456789abcdef0123456789abcdef" } })
  fireEvent.click(within(dialog).getByRole("button", { name: "Connect" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/connections/cloudflare", { cloudflareToken: "cf-token-0123456789-abcdef", cloudflareAccount: "0123456789abcdef0123456789abcdef" }))
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull())
  expect(document.body.textContent).not.toContain("cf-token-0123456789-abcdef")
})

test("Vercel: a token scoped to the team, with the team's short name optional", async () => {
  resetAppStore(viewerUser)
  renderPage(editor)
  const post = vi.spyOn(api, "post").mockResolvedValue({ ok: true } as never)
  fireEvent.click(await screen.findByRole("button", { name: "Connect Vercel" }))
  const dialog = await screen.findByRole("dialog")
  expect(within(dialog).getByRole("link", { name: /Create a Vercel account/ }).getAttribute("href")).toBe("https://vercel.com/signup")
  expect(within(dialog).getByRole("link", { name: /Create a token/ }).getAttribute("href")).toBe("https://vercel.com/account/tokens")
  expect(dialog.textContent).toMatch(/scope it to your team/)
  fireEvent.click(within(dialog).getByRole("button", { name: "Connect" }))
  expect(await within(dialog).findByText("Paste your Vercel token first.")).toBeTruthy()
  fireEvent.change(within(dialog).getByLabelText("Vercel token"), { target: { value: "vercel-token-0123456789" } })
  fireEvent.click(within(dialog).getByRole("button", { name: "Connect" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/connections/vercel", { vercelToken: "vercel-token-0123456789" }))

  cleanup()
  post.mockClear()
  renderPage(editor)
  fireEvent.click(await screen.findByRole("button", { name: "Connect Vercel" }))
  const again = await screen.findByRole("dialog")
  fireEvent.change(within(again).getByLabelText("Vercel token"), { target: { value: "vercel-token-0123456789" } })
  fireEvent.change(within(again).getByLabelText("Team (optional)"), { target: { value: "cone-labs" } })
  fireEvent.click(within(again).getByRole("button", { name: "Connect" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/connections/vercel", { vercelToken: "vercel-token-0123456789", vercelTeam: "cone-labs" }))
})

test("a connected hosting account keeps its token when only the team changes, and can drop the team on its own", async () => {
  resetAppStore(viewerUser)
  const connected: ConnectionsPage = {
    ...editor,
    connections: [
      ...editor.connections.filter((c) => c.kind !== "vercel"),
      { kind: "vercel", name: "Vercel", connected: true, provides: [{ field: "vercel_token", title: "Vercel token" }, { field: "vercel_team", title: "Vercel team" }] },
    ],
  }
  renderPage(connected)
  const post = vi.spyOn(api, "post").mockResolvedValue({ ok: true } as never)
  fireEvent.click(await screen.findByRole("button", { name: "Manage Vercel" }))
  const dialog = await screen.findByRole("dialog")
  expect(within(dialog).queryByRole("button", { name: "Remove Vercel token" })).toBeNull()
  fireEvent.change(within(dialog).getByLabelText("Team (optional)"), { target: { value: "other-team" } })
  fireEvent.click(within(dialog).getByRole("button", { name: "Save changes" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/connections/vercel", { vercelTeam: "other-team" }))
  cleanup()
  renderPage(connected)
  fireEvent.click(await screen.findByRole("button", { name: "Manage Vercel" }))
  fireEvent.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Remove Vercel team" }))
  await waitFor(() => expect(post).toHaveBeenCalledWith("/api/connections/vercel/remove", { part: "vercel_team" }))
})
