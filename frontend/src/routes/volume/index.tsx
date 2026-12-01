import {
  listGroupsOptions,
  listVolumesOptions,
  updateVolumeMutation,
} from "@/api/@tanstack/react-query.gen";
import type { VolumeRowDto } from "@/api/types.gen";
import { DataTableColumnPicker } from "@/components/data-table";
import { FormulaBadge } from "@/components/formula-badge";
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
import {
  DeleteVolumeDialog,
  UpsertVolumeDialog,
  VolumeDetailDialog,
} from "@/components/volume";
import { cn, formatDecimal } from "@/lib/utils";
import { renderDimensions } from "@/lib/volume";
import { useActiveProject, useAuth, useVisibleColumns } from "@/stores";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import {
  EllipsisVertical,
  FileSpreadsheet,
  Plus,
  Search,
  Tags,
  Trash2,
} from "lucide-react";
import { Fragment, useEffect, useState } from "react";
import { z } from "zod";

const volumeSearchSchema = z.object({
  projectId: z.string().optional(),
  keyword: z.string().optional(),
});

export const Route = createFileRoute("/volume/")({
  component: VolumePage,
  validateSearch: volumeSearchSchema,
});

function VolumePage() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const { projectId, keyword } = Route.useSearch();
  const { isAdmin, user, openLoginModal } = useAuth();
  const storedProject = useActiveProject();

  const [keywordInput, setKeywordInput] = useState(keyword ?? "");
  const [isUpsertOpen, setIsUpsertOpen] = useState(false);
  const [deletingRow, setDeletingRow] = useState<VolumeRowDto | null>(null);
  const [detailRow, setDetailRow] = useState<VolumeRowDto | null>(null);

  const { data: groups = [] } = useQuery({
    ...listGroupsOptions(),
  });

  const activeProjectId = projectId || storedProject?.id || "";

  // Fetch volume rows for active project
  const { data: volumeRows = [], isLoading } = useQuery({
    ...listVolumesOptions({
      path: { id: activeProjectId },
      query: { q: keyword || undefined },
    }),
    enabled: !!activeProjectId,
  });

  useEffect(() => {
    setKeywordInput(keyword ?? "");
  }, [keyword]);

  useEffect(() => {
    if (keywordInput === (keyword ?? "")) return;
    const timer = setTimeout(() => {
      navigate({
        search: ((prev: any) => ({
          ...prev,
          keyword: keywordInput || undefined,
        })) as any,
        replace: true,
      });
    }, 300);
    return () => clearTimeout(timer);
  }, [keywordInput, keyword, navigate]);

  const updateMut = useMutation(updateVolumeMutation());

  const handleOpenAdd = () => {
    if (!user) {
      openLoginModal();
      return;
    }
    if (!activeProjectId) {
      alert("Pilih proyek terlebih dahulu.");
      return;
    }
    setIsUpsertOpen(true);
  };

  const handleUpdateGroup = async (id: string, nextGroup: string) => {
    try {
      await updateMut.mutateAsync({ path: { id }, body: { group: nextGroup } });
      await queryClient.invalidateQueries();
    } catch (err: any) {
      alert(err?.message || "Gagal mengubah grup volume.");
    }
  };

  const groupedRows = volumeRows.reduce<Record<string, typeof volumeRows>>(
    (acc, r) => {
      const key = r.group || "-";
      if (!acc[key]) acc[key] = [];
      acc[key].push(r);
      return acc;
    },
    {},
  );
  const groupKeys = Object.keys(groupedRows);
  const rowNumbers = new Map<string, number>();
  volumeRows.forEach((r, i) => rowNumbers.set(r.id, i + 1));
  const grandTotal = volumeRows.reduce(
    (sum, r) => sum + Number(r.total_quantity),
    0,
  );
  const groupItems = groups.map((g) => ({
    value: g.code,
    label: `${g.code} — ${g.name}`,
  }));
  const groupLabel = (key: string) =>
    groupItems.find((g) => g.value === key)?.label || key;

  const columns = [
    { key: "no", label: "No" },
    { key: "group", label: "Grup" },
    { key: "work_item", label: "Item Pekerjaan" },
    { key: "formula", label: "Metode / Rumus" },
    { key: "planned_volume", label: "Vol Rencana" },
    { key: "unit", label: "Satuan" },
    { key: "date", label: "Tanggal" },
    { key: "dimensions", label: "Dimensi Pengukuran" },
    { key: "quantity", label: "Kuantitas" },
    { key: "unit_weight", label: "Satuan / Berat" },
    { key: "total", label: "Total Kuantitas" },
    ...(isAdmin ? [{ key: "aksi", label: "Aksi" }] : []),
  ];
  const { isVisible } = useVisibleColumns(
    "volume",
    columns.map((column) => column.key),
  );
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
            Volume Take-off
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
                value={keywordInput}
                onChange={(e) => setKeywordInput(e.target.value)}
              />
            </InputGroup>
            <DataTableColumnPicker tableId="volume" columns={columns} />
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
                        href={`/api/v1/projects/${activeProjectId}/exports/volume.xlsx`}
                        download
                      />
                    }
                    disabled={!activeProjectId}
                  >
                    <FileSpreadsheet />
                    <span>Ekspor Excel</span>
                  </DropdownMenuItem>
                </DropdownMenuGroup>
              </DropdownMenuContent>
            </DropdownMenu>
            <Button onClick={handleOpenAdd}>
              <Plus data-icon="inline-start" />
              Tambah Take-off
            </Button>
          </div>
        </div>
      </div>

      {/* Table Data Take-off per group */}
      {isLoading ? (
        <Card>
          <CardContent className="flex flex-col gap-3">
            <Skeleton className="h-5 w-48" />
            <Skeleton className="h-8 w-full" />
            <Skeleton className="h-8 w-full" />
            <Skeleton className="h-8 w-full" />
          </CardContent>
        </Card>
      ) : volumeRows.length === 0 ? (
        <Card>
          <CardContent>
            <Empty>
              <EmptyHeader>
                <EmptyTitle>Tidak ada data take-off volume</EmptyTitle>
                <EmptyDescription>
                  {keyword
                    ? `Tidak ada data cocok dengan "${keyword}".`
                    : "Mulai tambahkan perhitungan volume take-off untuk proyek ini."}
                </EmptyDescription>
              </EmptyHeader>
            </Empty>
          </CardContent>
        </Card>
      ) : (
        <Card className="min-w-full gap-0 py-0">
          <CardContent className="px-0">
            <div className="overflow-x-auto">
              <div className="min-w-full w-max">
                <Table>
                  <TableHeader>
                    <TableRow>
                      {isVisible("no") && (
                        <TableHead className="w-12 pl-(--card-spacing)">
                          No
                        </TableHead>
                      )}
                      {isVisible("group") && <TableHead>Grup</TableHead>}
                      {isVisible("work_item") && (
                        <TableHead>Item Pekerjaan</TableHead>
                      )}
                      {isVisible("formula") && (
                        <TableHead>Metode / Rumus</TableHead>
                      )}
                      {isVisible("planned_volume") && (
                        <TableHead>Vol Rencana</TableHead>
                      )}
                      {isVisible("unit") && <TableHead>Satuan</TableHead>}
                      {isVisible("date") && <TableHead>Tanggal</TableHead>}
                      {isVisible("dimensions") && (
                        <TableHead>Dimensi Pengukuran</TableHead>
                      )}
                      {isVisible("quantity") && <TableHead>Kuantitas</TableHead>}
                      {isVisible("unit_weight") && (
                        <TableHead>Satuan / Berat</TableHead>
                      )}
                      {isVisible("total") && (
                        <TableHead
                          className={cn(
                            "text-right",
                            !isAdmin && "pr-(--card-spacing)",
                          )}
                        >
                          Total Kuantitas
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
                    {groupKeys.map((key) => {
                      const rows = groupedRows[key];
                      const subtotal = rows.reduce(
                        (sum, r) => sum + Number(r.total_quantity),
                        0,
                      );

                      return (
                        <Fragment key={key}>
                          {rows.map((r) => (
                            <TableRow
                              key={r.id}
                              className="cursor-pointer"
                              onClick={() => setDetailRow(r)}
                            >
                              {isVisible("no") && (
                                <TableCell className="w-12 pl-(--card-spacing)">
                                  {rowNumbers.get(r.id)}
                                </TableCell>
                              )}
                              {isVisible("group") && (
                                <TableCell>
                                  {groupLabel(r.group || "-")}
                                </TableCell>
                              )}
                              {isVisible("work_item") && (
                                <TableCell>{r.work_item}</TableCell>
                              )}
                              {isVisible("formula") && (
                                <TableCell>
                                  <FormulaBadge formula={r.formula} />
                                </TableCell>
                              )}
                              {isVisible("planned_volume") && (
                                <TableCell>
                                  {formatDecimal(r.planned_volume)}
                                </TableCell>
                              )}
                              {isVisible("unit") && (
                                <TableCell>{r.unit}</TableCell>
                              )}
                              {isVisible("date") && (
                                <TableCell>{r.date || "-"}</TableCell>
                              )}
                              {isVisible("dimensions") && (
                                <TableCell>{renderDimensions(r)}</TableCell>
                              )}
                              {isVisible("quantity") && (
                                <TableCell>
                                  {formatDecimal(r.quantity)}
                                </TableCell>
                              )}
                              {isVisible("unit_weight") && (
                                <TableCell>
                                  {formatDecimal(r.unit_weight)}
                                </TableCell>
                              )}
                              {isVisible("total") && (
                                <TableCell
                                  className={cn(
                                    "text-right",
                                    !isAdmin && "pr-(--card-spacing)",
                                  )}
                                >
                                  {formatDecimal(r.total_quantity)}
                                </TableCell>
                              )}
                              {isAdmin && isVisible("aksi") && (
                                <TableCell
                                  className="w-14 pr-(--card-spacing)"
                                  onClick={(e) => e.stopPropagation()}
                                >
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
                                        <DropdownMenuSub>
                                          <DropdownMenuSubTrigger>
                                            <Tags />
                                            <span className="whitespace-nowrap">
                                              Ubah grup
                                            </span>
                                          </DropdownMenuSubTrigger>
                                          <DropdownMenuPortal>
                                            <DropdownMenuSubContent>
                                              <DropdownMenuGroup>
                                                <DropdownMenuRadioGroup
                                                  value={r.group || undefined}
                                                  onValueChange={(value) => {
                                                    if (
                                                      value &&
                                                      value !== r.group
                                                    ) {
                                                      handleUpdateGroup(
                                                        r.id,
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
                                          onClick={() => setDeletingRow(r)}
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
                          <TableRow className="bg-muted/40">
                            <TableCell
                              colSpan={subtotalColSpan}
                              className="pl-(--card-spacing) font-medium"
                            >
                              Total {groupLabel(key)}
                              {!isVisible("total") && (
                                <span className="font-mono font-semibold">
                                  {" "}
                                  {formatDecimal(String(subtotal))}
                                </span>
                              )}
                            </TableCell>
                            {isVisible("total") && (
                              <TableCell
                                className={cn(
                                  "text-right font-medium",
                                  !isAdmin && "pr-(--card-spacing)",
                                )}
                              >
                                {formatDecimal(String(subtotal))}
                              </TableCell>
                            )}
                            {isAdmin && isVisible("aksi") && (
                              <TableCell className="pr-(--card-spacing)" />
                            )}
                          </TableRow>
                        </Fragment>
                      );
                    })}
                  </TableBody>
                  <TableFooter>
                    <TableRow>
                      <TableCell
                        colSpan={subtotalColSpan}
                        className="pl-(--card-spacing) font-semibold"
                      >
                        Total keseluruhan
                        {!isVisible("total") && (
                          <span className="font-mono font-semibold">
                            {" "}
                            {formatDecimal(String(grandTotal))}
                          </span>
                        )}
                      </TableCell>
                      {isVisible("total") && (
                        <TableCell
                          className={cn(
                            "text-right font-semibold",
                            !isAdmin && "pr-(--card-spacing)",
                          )}
                        >
                          {formatDecimal(String(grandTotal))}
                        </TableCell>
                      )}
                      {isAdmin && isVisible("aksi") && (
                        <TableCell className="pr-(--card-spacing)" />
                      )}
                    </TableRow>
                  </TableFooter>
                </Table>
              </div>
            </div>
          </CardContent>
        </Card>
      )}

      <VolumeDetailDialog
        row={detailRow}
        open={Boolean(detailRow)}
        onOpenChange={(open) => {
          if (!open) setDetailRow(null);
        }}
        groupLabel={detailRow ? groupLabel(detailRow.group || "-") : undefined}
      />

      <UpsertVolumeDialog
        open={isUpsertOpen}
        onOpenChange={setIsUpsertOpen}
      />

      <DeleteVolumeDialog
        row={deletingRow}
        open={Boolean(deletingRow)}
        onOpenChange={(open) => {
          if (!open) setDeletingRow(null);
        }}
      />
    </div>
  );
}
