import { useParams } from "react-router"

import { useDetailed } from "@/components/view-switch"
import { apiPath, type ApiSlug } from "@/lib/request-tabs"
import { usePage, type Page } from "@/lib/use-page"

export function useRequestPage<T extends object>(tab: ApiSlug): { id: string; detailed: boolean; page: Page<T> } {
  const { id = "" } = useParams()
  const detailed = useDetailed()
  const pollMs = tab === "" || tab === "conversation" ? 2000 : tab === "overview" ? 10000 : 5000
  const page = usePage<T>(apiPath(id, tab, detailed), pollMs)
  return { id, detailed, page }
}
