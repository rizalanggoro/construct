import { create } from "zustand";
import { persist } from "zustand/middleware";

export interface RabDraftValues {
  ahsp_id: string;
  volume_id: string;
}

interface RabDraft {
  values: RabDraftValues;
  updatedAt: number;
}

interface RabDraftState {
  draft: RabDraft | null;
  saveDraft: (draft: Omit<RabDraft, "updatedAt">) => void;
  clearDraft: () => void;
}

export const useRabDraftStore = create<RabDraftState>()(
  persist(
    (set) => ({
      draft: null,
      saveDraft: (draft) => set({ draft: { ...draft, updatedAt: Date.now() } }),
      clearDraft: () => set({ draft: null }),
    }),
    {
      name: "construct-rab-draft",
      version: 2,
      partialize: (state) => ({ draft: state.draft }),
      migrate: () => ({
        draft: null,
        saveDraft: () => {},
        clearDraft: () => {},
      }),
    },
  ),
);
