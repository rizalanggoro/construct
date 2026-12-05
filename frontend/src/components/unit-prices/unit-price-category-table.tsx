import type { UnitPriceCategoryDto } from "@/api/types.gen";
import type { TableColumnOption } from "@/components/data-table";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { cn } from "@/lib/utils";
import { useVisibleColumns } from "@/stores";
import { EllipsisVertical, Pencil, Trash2 } from "lucide-react";

export interface UnitPriceCategoryTableProps {
  items: UnitPriceCategoryDto[];
  isLoading?: boolean;
  canManage?: boolean;
  onEdit?: (item: UnitPriceCategoryDto) => void;
  onDelete?: (item: UnitPriceCategoryDto) => void;
}

export function unitPriceCategoryColumns(
  canManage: boolean,
): TableColumnOption[] {
  return [
    { key: "no", label: "No" },
    { key: "code", label: "Kode" },
    { key: "name", label: "Nama" },
    { key: "prefix", label: "Prefix" },
    ...(canManage ? [{ key: "aksi", label: "Aksi" }] : []),
  ];
}

export function UnitPriceCategoryTable({
  items,
  isLoading = false,
  canManage = false,
  onEdit,
  onDelete,
}: UnitPriceCategoryTableProps) {
  const columns = unitPriceCategoryColumns(canManage);
  const { isVisible } = useVisibleColumns(
    "unit-price-categories",
    columns.map((column) => column.key),
  );
  const dataColumns = columns.filter(
    (column) => column.key !== "aksi" && isVisible(column.key),
  );

  return (
    <>
      {isLoading ? (
        <Card>
          <CardContent className="flex flex-col gap-3">
            <Skeleton className="h-5 w-48" />
            <Skeleton className="h-8 w-full" />
            <Skeleton className="h-8 w-full" />
            <Skeleton className="h-8 w-full" />
          </CardContent>
        </Card>
      ) : items.length === 0 ? (
        <Card>
          <CardContent>
            <Empty>
              <EmptyHeader>
                <EmptyTitle>Belum ada kategori</EmptyTitle>
                <EmptyDescription>
                  Tambahkan kategori harga satuan baru.
                </EmptyDescription>
              </EmptyHeader>
            </Empty>
          </CardContent>
        </Card>
      ) : (
        <Card className="min-w-full gap-0 py-0">
          <CardContent className="px-0">
            <div className="overflow-x-auto">
              <div className="w-full">
                <Table>
                  <TableHeader>
                    <TableRow>
                      {dataColumns.map((column, i) => (
                        <TableHead
                          key={column.key}
                          className={cn(
                            i === 0 && "w-12 pl-(--card-spacing)",
                            i === dataColumns.length - 1 &&
                              !canManage &&
                              "pr-(--card-spacing)",
                          )}
                        >
                          {column.label}
                        </TableHead>
                      ))}
                      {canManage && isVisible("aksi") && (
                        <TableHead className="w-14 pr-(--card-spacing)">
                          Aksi
                        </TableHead>
                      )}
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {items.map((item, idx) => (
                      <TableRow key={item.id}>
                        {isVisible("no") && (
                          <TableCell className="w-12 pl-(--card-spacing)">
                            {idx + 1}
                          </TableCell>
                        )}
                        {isVisible("code") && <TableCell>{item.code}</TableCell>}
                        {isVisible("name") && <TableCell>{item.name}</TableCell>}
                        {isVisible("prefix") && (
                          <TableCell
                            className={cn(!canManage && "pr-(--card-spacing)")}
                          >
                            <Badge variant="outline">{item.code_prefix}</Badge>
                          </TableCell>
                        )}
                        {canManage && isVisible("aksi") && (
                          <TableCell className="w-14 pr-(--card-spacing)">
                            <DropdownMenu>
                              <DropdownMenuTrigger
                                render={<Button variant="ghost" size="icon" />}
                              >
                                <EllipsisVertical />
                                <span className="sr-only">Aksi</span>
                              </DropdownMenuTrigger>
                              <DropdownMenuContent align="end">
                                <DropdownMenuGroup>
                                  <DropdownMenuItem
                                    onClick={() => onEdit?.(item)}
                                  >
                                    <Pencil />
                                    <span>Ubah</span>
                                  </DropdownMenuItem>
                                  <DropdownMenuItem
                                    variant="destructive"
                                    onClick={() => onDelete?.(item)}
                                  >
                                    <Trash2 />
                                    <span>Hapus</span>
                                  </DropdownMenuItem>
                                </DropdownMenuGroup>
                              </DropdownMenuContent>
                            </DropdownMenu>
                          </TableCell>
                        )}
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            </div>
          </CardContent>
        </Card>
      )}
    </>
  );
}
