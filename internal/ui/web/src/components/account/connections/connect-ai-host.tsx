import { useEffect, useState } from "react"

import { api, ApiError } from "@/api/client"
import type { ConnectionView, ConnectionsPage } from "@/api/types"
import { AiConnectDialog } from "@/components/account/connections/ai-connect-dialog"
import { ConnectDialog, type PastedKind } from "@/components/account/connections/connect-dialog"
import { toast } from "@/components/cone-labs/sonner"
import { closeConnectAI, notifyConnectionsChanged, useConnectAI } from "@/lib/connect-ai"
import { useApp } from "@/lib/store"

export function ConnectAIHost() {
  const { open, provider } = useConnectAI()
  const [connections, setConnections] = useState<ConnectionView[] | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [advanced, setAdvanced] = useState<PastedKind | null>(null)

  useEffect(() => {
    if (!open) {
      setAdvanced(null)
      setConnections(null)
      setLoadError(null)
      return
    }
    const ctl = new AbortController()
    api
      .get<ConnectionsPage>("/api/connections", ctl.signal)
      .then((page) => {
        if (!ctl.signal.aborted) setConnections(page.connections ?? [])
      })
      .catch((err: unknown) => {
        if (!ctl.signal.aborted) setLoadError(err instanceof ApiError ? err.message : "Could not load your connections. Close this and try again.")
      })
    return () => ctl.abort()
  }, [open])

  const done = (notice: string) => {
    toast.success(notice)
    setAdvanced(null)
    closeConnectAI()
    notifyConnectionsChanged()
    void api.session().then((s) => useApp.getState().setSession(s)).catch(() => undefined)
  }

  if (!open) return null
  const advancedConnection = advanced ? connections?.find((c) => c.kind === advanced) : undefined
  if (advanced && advancedConnection) {
    return (
      <ConnectDialog
        connection={advancedConnection}
        kind={advanced}
        onOpenChange={(next) => {
          if (!next) {
            setAdvanced(null)
            closeConnectAI()
          }
        }}
        onChanged={done}
      />
    )
  }
  return (
    <AiConnectDialog
      key={provider ?? "all"}
      connections={connections}
      loadError={loadError}
      initial={provider}
      onOpenChange={(next) => {
        if (!next) {
          setAdvanced(null)
          closeConnectAI()
        }
      }}
      onConnected={done}
      onAdvanced={setAdvanced}
    />
  )
}
