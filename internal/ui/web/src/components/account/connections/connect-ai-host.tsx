import { useEffect, useState } from "react"

import { api } from "@/api/client"
import type { ConnectionView, ConnectionsPage } from "@/api/types"
import { AiConnectDialog } from "@/components/account/connections/ai-connect-dialog"
import { ConnectDialog, type PastedKind } from "@/components/account/connections/connect-dialog"
import { toast } from "@/components/cone-labs/sonner"
import { closeConnectAI, notifyConnectionsChanged, useConnectAI } from "@/lib/connect-ai"
import { useApp } from "@/lib/store"

/**
 * The one Connect an AI dialog. Any Connect button opens it where the person is, so nothing they typed is lost, and
 * when a key is kept the capabilities that gate starting a conversation are read again.
 */
export function ConnectAIHost() {
  const { open, provider } = useConnectAI()
  const [connections, setConnections] = useState<ConnectionView[]>([])
  const [advanced, setAdvanced] = useState<PastedKind | null>(null)

  useEffect(() => {
    if (!open) return
    const ctl = new AbortController()
    api
      .get<ConnectionsPage>("/api/connections", ctl.signal)
      .then((page) => {
        if (!ctl.signal.aborted) setConnections(page.connections ?? [])
      })
      .catch(() => undefined)
    return () => ctl.abort()
  }, [open])

  const done = (notice: string) => {
    toast.success(notice)
    setAdvanced(null)
    closeConnectAI()
    notifyConnectionsChanged()
    void api.session().then((s) => useApp.getState().setSession(s)).catch(() => undefined)
  }

  const advancedConnection = advanced ? connections.find((c) => c.kind === advanced) : undefined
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
  if (!open) return null
  return (
    <AiConnectDialog
      key={provider ?? "all"}
      connections={connections}
      initial={provider}
      onOpenChange={(next) => {
        if (!next) closeConnectAI()
      }}
      onConnected={done}
      onAdvanced={setAdvanced}
    />
  )
}
