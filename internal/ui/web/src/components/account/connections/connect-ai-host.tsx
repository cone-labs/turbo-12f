import { useEffect, useState } from "react"

import { api, ApiError } from "@/api/client"
import type { ConnectionView, ConnectionsPage } from "@/api/types"
import { AiConnectDialog } from "@/components/account/connections/ai-connect-dialog"
import { toast } from "@/components/cone-labs/sonner"
import { closeConnectAI, notifyConnectionsChanged, useConnectAI } from "@/lib/connect-ai"
import { useApp } from "@/lib/store"

export function ConnectAIHost() {
  const { open, provider } = useConnectAI()
  const [connections, setConnections] = useState<ConnectionView[] | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [reloadGen, setReloadGen] = useState(0)

  useEffect(() => {
    if (!open) {
      setConnections(null)
      setLoadError(null)
      return
    }
    const ctl = new AbortController()
    api
      .get<ConnectionsPage>("/api/connections", ctl.signal)
      .then((page) => {
        if (ctl.signal.aborted) return
        setConnections(page.connections ?? [])
        setLoadError(null)
      })
      .catch((err: unknown) => {
        if (!ctl.signal.aborted) setLoadError(err instanceof ApiError ? err.message : "Could not load your connections. Close this and try again.")
      })
    return () => ctl.abort()
  }, [open, reloadGen])

  const changed = (notice: string) => {
    toast.success(notice)
    notifyConnectionsChanged()
    void api.session().then((s) => useApp.getState().setSession(s)).catch(() => undefined)
  }

  if (!open) return null
  return (
    <AiConnectDialog
      key={provider ?? "all"}
      connections={connections}
      loadError={loadError}
      initial={provider}
      onOpenChange={(next) => {
        if (!next) closeConnectAI()
      }}
      onConnected={(notice) => {
        changed(notice)
        closeConnectAI()
      }}
      onChanged={(notice) => {
        changed(notice)
        setReloadGen((n) => n + 1)
      }}
    />
  )
}
