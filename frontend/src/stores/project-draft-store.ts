import { create } from "zustand";
import { persist } from "zustand/middleware";

export interface ProjectDraftValues {
  name: string;
  section: string;
  plant: string;
  planDate?: string;
  budget: string;
  note: string;
  stages: string[];
}

interface ProjectDraft {
  values: ProjectDraftValues;
  updatedAt: number;
}

interface ProjectDraftState {
  draft: ProjectDraft | null;
  saveDraft: (draft: Omit<ProjectDraft, "updatedAt">) => void;
  clearDraft: () => void;
}

export const useProjectDraftStore = create<ProjectDraftState>()(
  persist(
    (set) => ({
      draft: null,
      saveDraft: (draft) =>
        set({ draft: { ...draft, updatedAt: Date.now() } }),
      clearDraft: () => set({ draft: null }),
    }),
    {
      name: "construct-project-draft",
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
