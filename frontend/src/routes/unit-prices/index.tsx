import {
  listUnitPriceCategoriesOptions,
  listUnitPricesOptions,
} from "@/api/@tanstack/react-query.gen";
import type { UnitPriceDto } from "@/api/types.gen";
import { DataTableColumnPicker } from "@/components/data-table";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/ui/empty";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from "@/components/ui/input-group";
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationLink,
  PaginationNext,
  PaginationPrevious,
} from "@/components/ui/pagination";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  DeleteUnitPriceDialog,
  UpsertUnitPriceDialog,
} from "@/components/unit-prices";
import { ALL_UNIT_PRICE_CATEGORY } from "@/components/unit-prices/constants";
import { cn, formatRupiah } from "@/lib/utils";
import { useAuth, useVisibleColumns } from "@/stores";
import { useQuery } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import {
  EllipsisVertical,
  Filter,
  Pencil,
  Plus,
  Search,
  Trash2,
} from "lucide-react";
import { Fragment, useState } from "react";
import { z } from "zod";

const unitPriceSearchSchema = z.object({
  q: z.string().optional(),
  category: z.string().optional(),
  page: z.coerce.number().int().min(1).default(1),
});

export const Route = createFileRoute("/unit-prices/")({
  component: UnitPricesPage,
  validateSearch: unitPriceSearchSchema,
});

function UnitPricesPage() {
  const navigate = useNavigate();
  const { q, category, page } = Route.useSearch();
  const { isAdmin, user, openLoginModal } = useAuth();

  const currentCategory = category || ALL_UNIT_PRICE_CATEGORY;
  const [isDialogOpen, setIsDialogOpen] = useState(false);
  const [editingItem, setEditingItem] = useState<UnitPriceDto | null>(null);
  const [deletingItem, setDeletingItem] = useState<UnitPriceDto | null>(null);
  const [detailItem, setDetailItem] = useState<UnitPriceDto | null>(null);

  const { data, isLoading } = useQuery({
    ...listUnitPricesOptions({
      query: {
        q: q || undefined,
        category:
          currentCategory === ALL_UNIT_PRICE_CATEGORY
            ? undefined
            : currentCategory,
        page,
        page_size: 25,
      },
    }),
  });

  const { data: categories = [] } = useQuery(listUnitPriceCategoriesOptions());
  const filterCategories = [
    ALL_UNIT_PRICE_CATEGORY,
    ...categories.map((c) => c.code),
  ];

  const items = data?.data ?? [];
  const columns = [
    { key: "no", label: "No" },
    { key: "code", label: "Kode" },
    { key: "category", label: "Kategori" },
    { key: "work_item", label: "Item Pekerjaan" },
    { key: "unit", label: "Satuan" },
    { key: "unit_price", label: "Harga Satuan" },
    ...(isAdmin ? [{ key: "aksi", label: "Aksi" }] : []),
  ];
  const { isVisible } = useVisibleColumns(
    "unit-prices",
    columns.map((column) => column.key),
  );
  const pageSize = data?.page_size ?? 25;
  const totalPages = Math.max(1, Math.ceil((data?.total ?? 0) / pageSize));
  const visiblePages = Array.from(
    { length: totalPages },
    (_, i) => i + 1,
  ).filter(
    (value) =>
      totalPages <= 7 ||
      value === 1 ||
      value === totalPages ||
      Math.abs(value - page) <= 1,
  );

  const goToPage = (nextPage: number) => {
    navigate({
      search: ((prev: any) => ({ ...prev, page: nextPage })) as any,
      replace: true,
    });
  };

  const handleOpenAdd = () => {
    if (!user) {
      openLoginModal();
      return;
    }
    setEditingItem(null);
    setIsDialogOpen(true);
  };

  const handleOpenEdit = (item: UnitPriceDto) => {
    if (!user) {
      openLoginModal();
      return;
    }
    setEditingItem(item);
    setIsDialogOpen(true);
  };

  return (
    <div className="flex flex-col gap-4 min-w-0">
      <div className="flex flex-col gap-4">
        <h1 className="text-2xl font-bold tracking-tight text-foreground">
          Harga Satuan
        </h1>
        <div className="flex items-center justify-between gap-4">
          <div className="flex items-center gap-2">
            <InputGroup className="w-80">
              <InputGroupAddon>
                <Search data-icon="inline-start" />
              </InputGroupAddon>
              <InputGroupInput
                placeholder="Cari..."
                value={q || ""}
                onChange={(e) =>
                  navigate({
                    search: ((prev: any) => ({
                      ...prev,
                      q: e.target.value || undefined,
                      page: 1,
                    })) as any,
                    replace: true,
                  })
                }
              />
            </InputGroup>
            <DropdownMenu>
              <DropdownMenuTrigger
                render={<Button variant="outline" size="icon" />}
              >
                <Filter data-icon="inline-start" />
                <span className="sr-only">Filter Kategori</span>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="start">
                <DropdownMenuGroup>
                  <DropdownMenuLabel>Kategori</DropdownMenuLabel>
                  <DropdownMenuRadioGroup
                    value={currentCategory}
                    onValueChange={(val) =>
                      navigate({
                        search: ((prev: any) => ({
                          ...prev,
                          category:
                            val === ALL_UNIT_PRICE_CATEGORY ? undefined : val,
                          page: 1,
                        })) as any,
                        replace: true,
                      })
                    }
                  >
                    {filterCategories.map((cat) => (
                      <DropdownMenuRadioItem key={cat} value={cat}>
                        {cat}
                      </DropdownMenuRadioItem>
                    ))}
                  </DropdownMenuRadioGroup>
                </DropdownMenuGroup>
              </DropdownMenuContent>
            </DropdownMenu>
            <DataTableColumnPicker tableId="unit-prices" columns={columns} />
          </div>
          <div className="flex items-center gap-2">
            <Button onClick={handleOpenAdd}>
              <Plus data-icon="inline-start" />
              Tambah Harga Satuan
            </Button>
          </div>
        </div>
      </div>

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
                  {q
                    ? `Tidak ada item yang cocok dengan "${q}".`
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
                <Table>
                  <TableHeader>
                    <TableRow>
                      {isVisible("no") && (
                        <TableHead className="w-12 pl-(--card-spacing)">
                          No
                        </TableHead>
                      )}
                      {isVisible("code") && <TableHead>Kode</TableHead>}
                      {isVisible("category") && <TableHead>Kategori</TableHead>}
                      {isVisible("work_item") && (
                        <TableHead>Item Pekerjaan</TableHead>
                      )}
                      {isVisible("unit") && <TableHead>Satuan</TableHead>}
                      {isVisible("unit_price") && (
                        <TableHead
                          className={cn(
                            "text-right",
                            !isAdmin && "pr-(--card-spacing)",
                          )}
                        >
                          Harga Satuan
                        </TableHead>
                      )}
                      {isAdmin && isVisible("aksi") && (
                        <TableHead className="w-14 px-1 pr-(--card-spacing)">
                          Aksi
                        </TableHead>
                      )}
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {items.map((item, idx) => (
                      <TableRow
                        key={item.id}
                        className="cursor-pointer"
                        onClick={() => setDetailItem(item)}
                      >
                        {isVisible("no") && (
                          <TableCell className="w-12 pl-(--card-spacing)">
                            {(page - 1) * pageSize + idx + 1}
                          </TableCell>
                        )}
                        {isVisible("code") && <TableCell>{item.code}</TableCell>}
                        {isVisible("category") && (
                          <TableCell>
                            <Badge variant="outline">{item.category}</Badge>
                          </TableCell>
                        )}
                        {isVisible("work_item") && (
                          <TableCell>{item.work_item}</TableCell>
                        )}
                        {isVisible("unit") && <TableCell>{item.unit}</TableCell>}
                        {isVisible("unit_price") && (
                          <TableCell
                            className={cn(
                              "text-right",
                              !isAdmin && "pr-(--card-spacing)",
                            )}
                          >
                            {formatRupiah(item.unit_price)}
                          </TableCell>
                        )}
                        {isAdmin && isVisible("aksi") && (
                          <TableCell
                            className="w-14 px-1 pr-(--card-spacing)"
                            onClick={(e) => e.stopPropagation()}
                          >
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
                                    onClick={() => handleOpenEdit(item)}
                                  >
                                    <Pencil />
                                    <span>Ubah</span>
                                  </DropdownMenuItem>
                                  <DropdownMenuItem
                                    variant="destructive"
                                    onClick={() => setDeletingItem(item)}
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

      <Dialog
        open={Boolean(detailItem)}
        onOpenChange={(open) => {
          if (!open) setDetailItem(null);
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {detailItem?.work_item || "Detail Harga Satuan"}
            </DialogTitle>
            <DialogDescription>
              Kode {detailItem?.code || "-"} · Kategori{" "}
              {detailItem?.category || "-"}
            </DialogDescription>
          </DialogHeader>

          <div className="flex flex-col divide-y divide-border/60 rounded-lg border bg-muted/20 text-sm">
            <div className="flex items-center justify-between gap-4 px-4 py-2.5">
              <span className="text-muted-foreground">Kode</span>
              <span className="font-medium text-foreground">
                {detailItem?.code || "-"}
              </span>
            </div>
            <div className="flex items-center justify-between gap-4 px-4 py-2.5">
              <span className="text-muted-foreground">Kategori</span>
              <Badge variant="outline">{detailItem?.category || "-"}</Badge>
            </div>
            <div className="flex items-center justify-between gap-4 px-4 py-2.5">
              <span className="text-muted-foreground">Item Pekerjaan</span>
              <span className="text-foreground">
                {detailItem?.work_item || "-"}
              </span>
            </div>
            <div className="flex items-center justify-between gap-4 px-4 py-2.5">
              <span className="text-muted-foreground">Satuan</span>
              <span className="text-foreground">{detailItem?.unit || "-"}</span>
            </div>
            <div className="flex items-center justify-between gap-4 px-4 py-2.5">
              <span className="text-muted-foreground">Harga Satuan</span>
              <span className="font-semibold text-foreground">
                {formatRupiah(detailItem?.unit_price)}
              </span>
            </div>
            <div className="flex items-center justify-between gap-4 px-4 py-2.5">
              <span className="text-muted-foreground">Catatan</span>
              <span className="text-foreground">{detailItem?.note || "-"}</span>
            </div>
          </div>

          <DialogFooter>
            <Button
              variant="outline"
              size="sm"
              onClick={() => setDetailItem(null)}
            >
              Tutup
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Pagination className="justify-end">
        <PaginationContent>
          <PaginationItem>
            <PaginationPrevious
              href="#"
              aria-disabled={page <= 1}
              className={
                page <= 1 ? "pointer-events-none opacity-50" : undefined
              }
              onClick={(e) => {
                e.preventDefault();
                goToPage(Math.max(1, page - 1));
              }}
            />
          </PaginationItem>
          {visiblePages.map((value, idx) => (
            <Fragment key={value}>
              {idx > 0 && value - visiblePages[idx - 1] > 1 && (
                <PaginationItem>
                  <PaginationEllipsis />
                </PaginationItem>
              )}
              <PaginationItem>
                <PaginationLink
                  href="#"
                  isActive={value === page}
                  onClick={(e) => {
                    e.preventDefault();
                    goToPage(value);
                  }}
                >
                  {value}
                </PaginationLink>
              </PaginationItem>
            </Fragment>
          ))}
          <PaginationItem>
            <PaginationNext
              href="#"
              aria-disabled={page >= totalPages}
              className={
                page >= totalPages
                  ? "pointer-events-none opacity-50"
                  : undefined
              }
              onClick={(e) => {
                e.preventDefault();
                goToPage(Math.min(totalPages, page + 1));
              }}
            />
          </PaginationItem>
        </PaginationContent>
      </Pagination>

      <UpsertUnitPriceDialog
        open={isDialogOpen}
        onOpenChange={(open) => {
          setIsDialogOpen(open);
          if (!open) setEditingItem(null);
        }}
        item={editingItem}
      />

      <DeleteUnitPriceDialog
        item={deletingItem}
        open={Boolean(deletingItem)}
        onOpenChange={(open) => {
          if (!open) setDeletingItem(null);
        }}
      />
    </div>
  );
}
