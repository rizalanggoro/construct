import { create } from "zustand";
import { persist } from "zustand/middleware";

export interface UnitPriceDraftValues {
  code: string;
  category: string;
  work_item: string;
  unit: string;
  unit_price: string;
  note: string;
}

interface UnitPriceDraft {
  values: UnitPriceDraftValues;
  updatedAt: number;
}

interface UnitPriceDraftState {
  draft: UnitPriceDraft | null;
  saveDraft: (draft: Omit<UnitPriceDraft, "updatedAt">) => void;
  clearDraft: () => void;
}

export const useUnitPriceDraftStore = create<UnitPriceDraftState>()(
  persist(
    (set) => ({
      draft: null,
      saveDraft: (draft) =>
        set({ draft: { ...draft, updatedAt: Date.now() } }),
      clearDraft: () => set({ draft: null }),
    }),
    {
      name: "construct-unit-price-draft",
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
