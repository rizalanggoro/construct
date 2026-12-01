import type { FormulaType } from "@/lib/volume";
import { create } from "zustand";
import { persist } from "zustand/middleware";

export interface VolumeDraftValues {
  group: string;
  workItem: string;
  unit: string;
  formula: FormulaType;
  plannedVolume: string;
  date: string;
  length: string;
  width: string;
  height: string;
  unitWeight: string;
  description: string;
}

interface VolumeDraft {
  values: VolumeDraftValues;
  updatedAt: number;
}

interface VolumeDraftState {
  draft: VolumeDraft | null;
  saveDraft: (draft: Omit<VolumeDraft, "updatedAt">) => void;
  clearDraft: () => void;
}

export const useVolumeDraftStore = create<VolumeDraftState>()(
  persist(
    (set) => ({
      draft: null,
      saveDraft: (draft) => set({ draft: { ...draft, updatedAt: Date.now() } }),
      clearDraft: () => set({ draft: null }),
    }),
    {
      name: "musashi-volume-draft",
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
