import { create } from "zustand";
import { persist } from "zustand/middleware";

export const LOCKED_COLUMN_KEYS = ["no", "aksi"] as const;

const LOCKED = new Set<string>(LOCKED_COLUMN_KEYS);

function sanitize(keys: string[] | undefined): string[] {
  const result = [...LOCKED];
  for (const key of keys ?? []) {
    if (!result.includes(key)) result.push(key);
  }
  return result;
}

interface TableColumnsState {
  columnsByTable: Record<string, string[]>;
  setColumns: (tableId: string, keys: string[]) => void;
  resetColumns: (tableId: string) => void;
}

export const useTableColumnsStore = create<TableColumnsState>()(
  persist(
    (set) => ({
      columnsByTable: {},
      setColumns: (tableId, keys) =>
        set((state) => ({
          columnsByTable: {
            ...state.columnsByTable,
            [tableId]: sanitize(keys),
          },
        })),
      resetColumns: (tableId) =>
        set((state) => {
          const columnsByTable = { ...state.columnsByTable };
          delete columnsByTable[tableId];
          return { columnsByTable };
        }),
    }),
    {
      name: "construct-table-columns",
      version: 1,
      partialize: (state) => ({ columnsByTable: state.columnsByTable }),
      migrate: () => ({
        columnsByTable: {},
        setColumns: () => {},
        resetColumns: () => {},
      }),
    },
  ),
);

export function isLockedColumn(key: string): boolean {
  return LOCKED.has(key);
}

export function useVisibleColumns(tableId: string, allKeys: string[]) {
  const stored = useTableColumnsStore((state) => state.columnsByTable[tableId]);
  const visibleKeys = stored ? sanitize(stored) : allKeys;

  const visibleColumns = allKeys.filter((key) => visibleKeys.includes(key));
  const isVisible = (key: string) => visibleColumns.includes(key);

  return { visibleColumns, isVisible };
}
