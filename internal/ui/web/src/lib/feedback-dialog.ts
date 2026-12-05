import { create } from "zustand"

type FeedbackDialogState = {
  open: boolean
  mounted: boolean
  detail: string
  show: (detail?: string) => void
  hide: () => void
  setMounted: (mounted: boolean) => void
}

export const useFeedbackDialog = create<FeedbackDialogState>((set) => ({
  open: false,
  mounted: false,
  detail: "",
  show: (detail = "") => set({ open: true, detail }),
  hide: () => set({ open: false }),
  setMounted: (mounted) => set({ mounted }),
}))
