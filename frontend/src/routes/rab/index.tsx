import type { RabItemDto } from "@/api";
import {
  deleteRabItemMutation,
  getProjectRabOptions,
  listGroupsOptions,
  updateRabItemMutation,
} from "@/api/@tanstack/react-query.gen";
import { DataTableColumnPicker } from "@/components/data-table";
import { UpsertRabItemDialog } from "@/components/rab";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuPortal,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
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
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableFooter,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useActiveProject, useAuth, useVisibleColumns } from "@/stores";
import { cn, formatDecimal, formatRupiah } from "@/lib/utils";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import {
  AlertCircle,
  EllipsisVertical,
  FileSpreadsheet,
  FileText,
  Pencil,
  Plus,
  Search,
  Tags,
  Trash2,
} from "lucide-react";
import { Fragment, useState } from "react";

export const Route = createFileRoute("/rab/")({
  component: RabPage,
  validateSearch: (
    search: Record<string, unknown>,
  ): { projectId?: string; q?: string } => ({
    projectId: (search.projectId as string) || undefined,
    q: (search.q as string) || undefined,
  }),
});

function RabPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { projectId, q } = Route.useSearch();
  const { isAdmin, user, openLoginModal } = useAuth();
  const activeProject = useActiveProject();

  const [isAddOpen, setIsAddOpen] = useState(false);
  const [editingItem, setEditingItem] = useState<RabItemDto | null>(null);

  const { data: groups = [] } = useQuery({
    ...listGroupsOptions(),
  });
  const activeProjectId = projectId || activeProject?.id || "";

  // Fetch RAB items & total
  const { data: rabData, isLoading } = useQuery({
    ...getProjectRabOptions({
      path: { id: activeProjectId },
      query: { q: q || undefined },
    }),
    enabled: !!activeProjectId,
  });

  const updateMut = useMutation(updateRabItemMutation());
  const deleteMut = useMutation(deleteRabItemMutation());

  const handleOpenAdd = () => {
    if (!user) {
      openLoginModal();
      return;
    }
    if (!activeProjectId) {
      alert("Pilih proyek terlebih dahulu.");
      return;
    }
    setEditingItem(null);
    setIsAddOpen(true);
  };

  const handleOpenEdit = (item: RabItemDto) => {
    if (!user) {
      openLoginModal();
      return;
    }
    setEditingItem(item);
    setIsAddOpen(true);
  };

  const handleDelete = async (id: string) => {
    if (!confirm("Hapus baris RAB ini?")) return;
    try {
      await deleteMut.mutateAsync({ path: { id } });
      await queryClient.invalidateQueries();
    } catch (err: any) {
      alert(err?.message || "Gagal menghapus baris RAB.");
    }
  };

  const handleUpdateGroup = async (id: string, nextGroup: string) => {
    try {
      await updateMut.mutateAsync({ path: { id }, body: { group: nextGroup } });
      await queryClient.invalidateQueries();
    } catch (err: any) {
      alert(err?.message || "Gagal mengubah grup RAB.");
    }
  };

  const items = rabData?.items ?? [];
  const hasZeroPrice = items.some((it) => it.unit_price === "0");

  const groupedItems = items.reduce<Record<string, typeof items>>(
    (acc, item) => {
      const key = item.group || "-";
      if (!acc[key]) acc[key] = [];
      acc[key].push(item);
      return acc;
    },
    {},
  );
  const groupKeys = Object.keys(groupedItems);
  const groupItems = groups.map((g) => ({
    value: g.code,
    label: `${g.code} — ${g.name}`,
  }));
  const groupLabel = (key: string) =>
    groupItems.find((g) => g.value === key)?.label || key;

  const columns = [
    { key: "no", label: "No" },
    { key: "item", label: "Item Pekerjaan" },
    { key: "volume", label: "Volume" },
    { key: "unit", label: "Satuan" },
    { key: "unit_price", label: "Harga Satuan" },
    { key: "total", label: "Total Biaya" },
    ...(isAdmin ? [{ key: "aksi", label: "Aksi" }] : []),
  ];
  const { isVisible } = useVisibleColumns(
    "rab",
    columns.map((column) => column.key),
  );
  const visibleColumnCount = columns.filter((column) =>
    isVisible(column.key),
  ).length;
  const dataColumns = columns.filter(
    (column) =>
      !["no", "aksi", "total"].includes(column.key) && isVisible(column.key),
  );
  const subtotalColSpan =
    1 + dataColumns.length + (isVisible("total") ? 0 : 1);

  return (
    <div className="flex flex-col gap-6 min-w-0">
      <div className="flex flex-col gap-4">
        <div className="flex flex-col gap-2">
          <h1 className="text-2xl font-bold tracking-tight text-foreground">
            RAB (Rencana Anggaran Biaya)
          </h1>
        </div>
        <div className="flex flex-wrap items-center justify-between gap-4">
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
                    })) as any,
                    replace: true,
                  })
                }
              />
            </InputGroup>
            <DataTableColumnPicker tableId="rab" columns={columns} />
          </div>
          <div className="flex items-center gap-2">
            <DropdownMenu>
              <DropdownMenuTrigger
                render={<Button variant="outline" size="icon" />}
              >
                <EllipsisVertical />
                <span className="sr-only">Aksi</span>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuGroup>
                  <DropdownMenuItem
                    render={
                      <a
                        href={`/api/v1/projects/${activeProjectId}/exports/rab.xlsx`}
                        download
                      />
                    }
                    disabled={!activeProjectId}
                  >
                    <FileSpreadsheet />
                    <span>Ekspor Excel</span>
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    render={
                      <a
                        href={`/api/v1/projects/${activeProjectId}/exports/rab.pdf`}
                        target="_blank"
                        rel="noreferrer"
                      />
                    }
                    disabled={!activeProjectId}
                  >
                    <FileText />
                    <span>Ekspor PDF</span>
                  </DropdownMenuItem>
                </DropdownMenuGroup>
              </DropdownMenuContent>
            </DropdownMenu>
            <Button onClick={handleOpenAdd}>
              <Plus data-icon="inline-start" />
              Item RAB
            </Button>
          </div>
        </div>
      </div>

      {/* Warning banner using Alert */}
      {hasZeroPrice && (
        <Alert>
          <AlertCircle />
          <AlertTitle>Perhatian</AlertTitle>
          <AlertDescription>
            Terdapat item pekerjaan yang belum memiliki harga (Rp0).
          </AlertDescription>
        </Alert>
      )}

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
                <EmptyTitle>Belum ada data RAB</EmptyTitle>
                <EmptyDescription>
                  {q
                    ? `Tidak ada item yang cocok dengan "${q}".`
                    : "Belum ada data RAB untuk proyek ini."}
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
                      {isVisible("item") && (
                        <TableHead>Item Pekerjaan</TableHead>
                      )}
                      {isVisible("volume") && <TableHead>Volume</TableHead>}
                      {isVisible("unit") && <TableHead>Satuan</TableHead>}
                      {isVisible("unit_price") && (
                        <TableHead className="text-right">
                          Harga Satuan
                        </TableHead>
                      )}
                      {isVisible("total") && (
                        <TableHead
                          className={cn(
                            "text-right",
                            !isAdmin && "pr-(--card-spacing)",
                          )}
                        >
                          Total Biaya
                        </TableHead>
                      )}
                      {isAdmin && isVisible("aksi") && (
                        <TableHead className="w-14 pr-(--card-spacing)">
                          Aksi
                        </TableHead>
                      )}
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {groupKeys.flatMap((key) => {
                      const rows = groupedItems[key];
                      const subtotal = rows.reduce(
                        (sum, it) => sum + Number(it.total_cost),
                        0,
                      );
                      return [
                        <Fragment key={key}>
                          <TableRow>
                            <TableCell
                              colSpan={visibleColumnCount}
                              className="pl-(--card-spacing)"
                            >
                              {groupLabel(key)}
                            </TableCell>
                          </TableRow>
                          {rows.map((item, idx) => (
                            <TableRow key={item.id}>
                              {isVisible("no") && (
                                <TableCell className="w-12 pl-(--card-spacing)">
                                  {idx + 1}
                                </TableCell>
                              )}
                              {isVisible("item") && (
                                <TableCell>{item.work_item}</TableCell>
                              )}
                              {isVisible("volume") && (
                                <TableCell>
                                  {formatDecimal(item.volume)}
                                </TableCell>
                              )}
                              {isVisible("unit") && (
                                <TableCell>{item.unit}</TableCell>
                              )}
                              {isVisible("unit_price") && (
                                <TableCell className="text-right">
                                  {item.unit_price === "0" ? (
                                    <span className="text-amber-600 text-xs font-normal">
                                      Belum ada harga
                                    </span>
                                  ) : (
                                    formatRupiah(item.unit_price)
                                  )}
                                </TableCell>
                              )}
                              {isVisible("total") && (
                                <TableCell
                                  className={cn(
                                    "text-right",
                                    !isAdmin && "pr-(--card-spacing)",
                                  )}
                                >
                                  {formatRupiah(item.total_cost)}
                                </TableCell>
                              )}
                              {isAdmin && isVisible("aksi") && (
                                <TableCell className="w-14 pr-(--card-spacing)">
                                  <DropdownMenu>
                                    <DropdownMenuTrigger
                                      render={
                                        <Button variant="ghost" size="icon" />
                                      }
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
                                        <DropdownMenuSub>
                                          <DropdownMenuSubTrigger>
                                            <Tags />
                                            <span>Ubah grup</span>
                                          </DropdownMenuSubTrigger>
                                          <DropdownMenuPortal>
                                            <DropdownMenuSubContent>
                                              <DropdownMenuGroup>
                                                <DropdownMenuRadioGroup
                                                  value={
                                                    item.group || undefined
                                                  }
                                                  onValueChange={(value) => {
                                                    if (
                                                      value &&
                                                      value !== item.group
                                                    ) {
                                                      handleUpdateGroup(
                                                        item.id,
                                                        value,
                                                      );
                                                    }
                                                  }}
                                                >
                                                  {groupItems.map((g) => (
                                                    <DropdownMenuRadioItem
                                                      key={g.value}
                                                      value={g.value}
                                                    >
                                                      {g.label}
                                                    </DropdownMenuRadioItem>
                                                  ))}
                                                </DropdownMenuRadioGroup>
                                              </DropdownMenuGroup>
                                            </DropdownMenuSubContent>
                                          </DropdownMenuPortal>
                                        </DropdownMenuSub>
                                        <DropdownMenuItem
                                          variant="destructive"
                                          onClick={() => handleDelete(item.id)}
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
                          <TableRow>
                            <TableCell
                              colSpan={subtotalColSpan}
                              className="pl-(--card-spacing)"
                            >
                              Total {groupLabel(key)}
                              {!isVisible("total") && (
                                <span className="font-mono font-semibold">
                                  {" "}
                                  {formatRupiah(String(subtotal))}
                                </span>
                              )}
                            </TableCell>
                            {isVisible("total") && (
                              <TableCell
                                className={cn(
                                  "text-right",
                                  !isAdmin && "pr-(--card-spacing)",
                                )}
                              >
                                {formatRupiah(String(subtotal))}
                              </TableCell>
                            )}
                            {isAdmin && isVisible("aksi") && (
                              <TableCell className="pr-(--card-spacing)" />
                            )}
                          </TableRow>
                        </Fragment>,
                      ];
                    })}
                  </TableBody>
                  {items.length > 0 && (
                    <TableFooter>
                      <TableRow>
                        <TableCell
                          colSpan={subtotalColSpan}
                          className="pl-(--card-spacing)"
                        >
                          TOTAL BIAYA KESELURUHAN (RAB):
                          {!isVisible("total") && (
                            <span className="font-mono font-semibold">
                              {" "}
                              {formatRupiah(rabData?.total_rab || "0")}
                            </span>
                          )}
                        </TableCell>
                        {isVisible("total") && (
                          <TableCell
                            className={cn(
                              "text-right",
                              !isAdmin && "pr-(--card-spacing)",
                            )}
                          >
                            {formatRupiah(rabData?.total_rab || "0")}
                          </TableCell>
                        )}
                        {isAdmin && isVisible("aksi") && (
                          <TableCell className="pr-(--card-spacing)" />
                        )}
                      </TableRow>
                    </TableFooter>
                  )}
                </Table>
              </div>
            </div>
          </CardContent>
        </Card>
      )}

      <UpsertRabItemDialog
        open={isAddOpen}
        onOpenChange={(v) => {
          setIsAddOpen(v);
          if (!v) setEditingItem(null);
        }}
        item={editingItem ?? undefined}
      />
    </div>
  );
}
