import type { UnitPriceCategoryDto } from "@/api/types.gen";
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
import { EllipsisVertical, Pencil, Trash2 } from "lucide-react";

export interface UnitPriceCategoryTableProps {
  items: UnitPriceCategoryDto[];
  isLoading?: boolean;
  isAdmin?: boolean;
  onEdit?: (item: UnitPriceCategoryDto) => void;
  onDelete?: (item: UnitPriceCategoryDto) => void;
}

const columnLabels = [
  "No",
  "Kode",
  "Nama",
  "Prefix",
  "Urutan",
  "Status",
] as const;

const columnWidths = [
  "w-12",
  "w-32",
  "w-auto",
  "w-32",
  "w-24",
  "w-32",
] as const;

export function UnitPriceCategoryTable({
  items,
  isLoading = false,
  isAdmin = false,
  onEdit,
  onDelete,
}: UnitPriceCategoryTableProps) {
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
                      {columnLabels.map((label, i) => (
                        <TableHead
                          key={label}
                          className={cn(
                            columnWidths[i],
                            i === 0 && "pl-(--card-spacing)",
                            i === columnLabels.length - 1 &&
                              !isAdmin &&
                              "pr-(--card-spacing)",
                          )}
                        >
                          {label}
                        </TableHead>
                      ))}
                      {isAdmin && (
                        <TableHead className="w-14 pr-(--card-spacing)">
                          Aksi
                        </TableHead>
                      )}
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {items.map((item, idx) => (
                      <TableRow key={item.id}>
                        <TableCell className="w-12 pl-(--card-spacing)">
                          {idx + 1}
                        </TableCell>
                        <TableCell>{item.code}</TableCell>
                        <TableCell>{item.name}</TableCell>
                        <TableCell>
                          <Badge variant="outline">{item.code_prefix}</Badge>
                        </TableCell>
                        <TableCell>{item.sort_order}</TableCell>
                        <TableCell
                          className={cn(!isAdmin && "pr-(--card-spacing)")}
                        >
                          <Badge
                            variant={item.is_active ? "secondary" : "outline"}
                          >
                            {item.is_active ? "Aktif" : "Nonaktif"}
                          </Badge>
                        </TableCell>
                        {isAdmin && (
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
