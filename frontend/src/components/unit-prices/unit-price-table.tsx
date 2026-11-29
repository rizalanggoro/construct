import type { UnitPriceDto } from "@/api/types.gen";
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
import { cn, formatRupiah } from "@/lib/utils";
import { EllipsisVertical, Pencil, Trash2 } from "lucide-react";

export interface UnitPriceTableProps {
  items: UnitPriceDto[];
  isLoading?: boolean;
  isAdmin?: boolean;
  search?: string;
  onEdit?: (item: UnitPriceDto) => void;
  onDelete?: (item: UnitPriceDto) => void;
}

const columnLabels = [
  "No",
  "Kode",
  "Kategori",
  "Item Pekerjaan",
  "Satuan",
  "Harga Satuan",
  "Catatan",
] as const;

const columnWidths = [
  "w-12",
  "w-32",
  "w-40",
  "w-auto",
  "w-24",
  "w-40",
  "w-48",
] as const;

export function UnitPriceTable({
  items,
  isLoading = false,
  isAdmin = false,
  search = "",
  onEdit,
  onDelete,
}: UnitPriceTableProps) {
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
                <EmptyTitle>Tidak ada harga satuan</EmptyTitle>
                <EmptyDescription>
                  {search
                    ? `Tidak ada item yang cocok dengan "${search}".`
                    : "Mulai tambahkan daftar harga satuan baru."}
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
                <Table className="table-fixed">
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
                        <TableCell>
                          <Badge variant="outline">{item.category}</Badge>
                        </TableCell>
                        <TableCell>{item.work_item}</TableCell>
                        <TableCell>{item.unit}</TableCell>
                        <TableCell>{formatRupiah(item.unit_price)}</TableCell>
                        <TableCell
                          className={cn(!isAdmin && "pr-(--card-spacing)")}
                        >
                          {item.note || "-"}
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
                                  {onEdit && (
                                    <DropdownMenuItem
                                      onClick={() => onEdit(item)}
                                    >
                                      <Pencil />
                                      <span>Ubah</span>
                                    </DropdownMenuItem>
                                  )}
                                  {onDelete && (
                                    <DropdownMenuItem
                                      variant="destructive"
                                      onClick={() => onDelete(item)}
                                    >
                                      <Trash2 />
                                      <span>Hapus</span>
                                    </DropdownMenuItem>
                                  )}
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
