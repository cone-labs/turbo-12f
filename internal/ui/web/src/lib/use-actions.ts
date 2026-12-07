import { useCallback, useRef, useState } from "react"

import { api, ApiError, JsonBody, type Form } from "@/api/client"
import { toast } from "@/components/cone-labs/sonner"
import { invalidateCache } from "@/lib/cache"
import { classifyError } from "@/lib/error-guidance"
import { useApp } from "@/lib/store"

export type ActionResult = { notice?: string; new_request?: string }

export type RunAction = (
  path: string,
  form?: Form | FormData | JsonBody,
  success?: string,
  onSuccess?: (res: ActionResult) => boolean | void,
  onError?: (error: Error) => void,
) => Promise<boolean>

export function useActions(refetch: () => void): { pending: boolean; pendingPath: string | null; run: RunAction } {
  const inFlight = useRef(false)
  const [pendingPath, setPendingPath] = useState<string | null>(null)

  const run = useCallback<RunAction>(
    async (path, form = {}, success, onSuccess, onError) => {
      if (inFlight.current) return false
      inFlight.current = true
      setPendingPath(path)
      try {
        const res = form instanceof JsonBody ? await api.postJson<ActionResult>(path, form.value) : await api.post<ActionResult>(path, form)
        invalidateCache()
        const message = res.notice || success
        if (message) toast.success(message)
        if (onSuccess?.(res) !== false) refetch()
        return true
      } catch (err) {
        const status = err instanceof ApiError ? err.status : 0
        const error = err instanceof Error ? err : new Error("The action did not go through.")
        if (onError) onError(error)
        else if (status !== 401) {
          const msg = error.message
          const session = useApp.getState().session
          const isOperator = session?.signedIn === true && session.operator
          const guidance = classifyError(msg, { status, isOperator })
          if (guidance.category === "unknown") {
            toast.error(msg, guidance.steps[0])
          } else {
            toast.error(guidance.title, guidance.steps[0] || guidance.summary)
          }
        }
        if (status === 409) refetch()
        return false
      } finally {
        inFlight.current = false
        setPendingPath(null)
      }
    },
    [refetch],
  )

  return { pending: pendingPath !== null, pendingPath, run }
}
