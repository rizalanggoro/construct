import type { CreateAhspItemInput } from "@/api/types.gen";
import { create } from "zustand";
import { persist } from "zustand/middleware";

export interface AhspDraftValues {
  code: string;
  work_item: string;
  unit: string;
  overhead_profit_pct: string;
  note: string;
}

export type AhspDraftItem = CreateAhspItemInput & { id: string };

interface AhspDraft {
  values: AhspDraftValues;
  items: AhspDraftItem[];
  updatedAt: number;
}

interface AhspDraftState {
  draft: AhspDraft | null;
  saveDraft: (draft: Omit<AhspDraft, "updatedAt">) => void;
  clearDraft: () => void;
}

export const useAhspDraftStore = create<AhspDraftState>()(
  persist(
    (set) => ({
      draft: null,
      saveDraft: (draft) =>
        set({ draft: { ...draft, updatedAt: Date.now() } }),
      clearDraft: () => set({ draft: null }),
    }),
    {
      name: "construct-ahsp-draft",
      version: 1,
      partialize: (state) => ({ draft: state.draft }),
      migrate: () => ({
        draft: null,
        saveDraft: () => {},
        clearDraft: () => {},
      }),
    },
  ),
);
