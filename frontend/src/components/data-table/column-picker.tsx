import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  isLockedColumn,
  useTableColumnsStore,
  useVisibleColumns,
} from "@/stores/table-columns-store";
import { Columns3Cog } from "lucide-react";

export interface TableColumnOption {
  key: string;
  label: string;
}

export interface DataTableColumnPickerProps {
  tableId: string;
  columns: TableColumnOption[];
}

export function DataTableColumnPicker({
  tableId,
  columns,
}: DataTableColumnPickerProps) {
  const setColumns = useTableColumnsStore((state) => state.setColumns);
  const resetColumns = useTableColumnsStore((state) => state.resetColumns);
  const selectableColumns = columns.filter(
    (column) => !isLockedColumn(column.key),
  );
  const { visibleColumns } = useVisibleColumns(
    tableId,
    columns.map((column) => column.key),
  );

  const toggleColumn = (key: string, checked: boolean) => {
    const next = columns
      .map((column) => column.key)
      .filter((current) =>
        current === key ? checked : visibleColumns.includes(current),
      );
    setColumns(tableId, next);
  };

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={<Button variant="outline" size="icon" />}
      >
        <Columns3Cog data-icon="inline-start" />
        <span className="sr-only">Pilih kolom</span>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-auto">
        <DropdownMenuGroup>
          <DropdownMenuLabel>Kolom</DropdownMenuLabel>
          {selectableColumns.map((column) => (
            <DropdownMenuCheckboxItem
              key={column.key}
              className="whitespace-nowrap"
              checked={visibleColumns.includes(column.key)}
              onCheckedChange={(checked) => toggleColumn(column.key, checked)}
            >
              {column.label}
            </DropdownMenuCheckboxItem>
          ))}
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuGroup>
          <DropdownMenuItem
            className="whitespace-nowrap"
            onClick={() => resetColumns(tableId)}
          >
            Tampilkan semua
          </DropdownMenuItem>
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
