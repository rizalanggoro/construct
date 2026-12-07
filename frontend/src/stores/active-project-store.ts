import { create } from "zustand";
import { persist } from "zustand/middleware";

export interface ActiveProject {
  id: string;
  name: string;
  section: string;
  plant: string;
}

interface ActiveProjectState {
  activeProject: ActiveProject | null;
  setActiveProject: (project: ActiveProject | null) => void;
  clearActiveProject: () => void;
}

export const useActiveProjectStore = create<ActiveProjectState>()(
  persist(
    (set) => ({
      activeProject: null,
      setActiveProject: (project) => set({ activeProject: project }),
      clearActiveProject: () => set({ activeProject: null }),
    }),
    {
      name: "construct-active-project",
      partialize: (state) => ({ activeProject: state.activeProject }),
    },
  ),
);

export function useActiveProject() {
  return useActiveProjectStore((state) => state.activeProject);
}
