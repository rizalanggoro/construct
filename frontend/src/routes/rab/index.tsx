import {
  deleteRabItemMutation,
  getProjectRabOptions,
  listGroupsOptions,
  listProjectsOptions,
  updateRabItemMutation,
} from "@/api/@tanstack/react-query.gen";
import { AddRabItemDialog } from "@/components/rab";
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
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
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
import { useAuth } from "@/lib/auth";
import { cn, formatDecimal, formatRupiah } from "@/lib/utils";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import {
  AlertCircle,
  Download,
  EllipsisVertical,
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

  const [isAddOpen, setIsAddOpen] = useState(false);

  // Fetch projects
  const { data: projectsData } = useQuery({
    ...listProjectsOptions({ query: { page_size: 100 } }),
  });
  const projects = projectsData?.data ?? [];

  const { data: groups = [] } = useQuery({
    ...listGroupsOptions(),
  });
  const projectItems = projects.map((p) => ({
    value: String(p.id),
    label: `${p.name} ${p.section ? `(${p.section})` : ""}`,
  }));
  const activeProjectId =
    projectId || (projects.length > 0 ? String(projects[0].id) : "");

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
          </div>
          <div className="flex items-center gap-2">
            <Button onClick={handleOpenAdd}>
              <Plus data-icon="inline-start" />
              Item RAB
            </Button>
          </div>
        </div>
      </div>

      {/* Project Selector Bar */}
      <div className="flex flex-wrap items-center justify-between gap-4 rounded-lg border bg-card p-3">
        <div className="flex items-center gap-3">
          <span className="text-sm font-medium text-muted-foreground whitespace-nowrap">
            Proyek:
          </span>
          <div className="w-80">
            <Select
              items={projectItems}
              value={activeProjectId}
              onValueChange={(val) => {
                if (val) {
                  navigate({
                    search: ((prev: any) => ({
                      ...prev,
                      projectId: val,
                    })) as any,
                    replace: true,
                  });
                }
              }}
            >
              <SelectTrigger>
                <SelectValue placeholder="Pilih Proyek..." />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  {projectItems.map((p) => (
                    <SelectItem key={p.value} value={p.value}>
                      {p.label}
                    </SelectItem>
                  ))}
                </SelectGroup>
              </SelectContent>
            </Select>
          </div>
        </div>

        {activeProjectId && (
          <div className="flex items-center gap-2">
            <Button
              size="sm"
              variant="outline"
              render={
                <a
                  href={`/api/v1/projects/${activeProjectId}/exports/rab.xlsx`}
                  download
                />
              }
              nativeButton={false}
            >
              <Download data-icon="inline-start" />
              Excel
            </Button>
            <Button
              size="sm"
              variant="outline"
              render={
                <a
                  href={`/api/v1/projects/${activeProjectId}/exports/rab.pdf`}
                  target="_blank"
                  rel="noreferrer"
                />
              }
              nativeButton={false}
            >
              <Download data-icon="inline-start" />
              PDF
            </Button>
          </div>
        )}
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
                      <TableHead className="w-12 pl-(--card-spacing)">
                        No
                      </TableHead>
                      <TableHead>Item Pekerjaan</TableHead>
                      <TableHead>Volume</TableHead>
                      <TableHead>Satuan</TableHead>
                      <TableHead className="text-right">Harga Satuan</TableHead>
                      <TableHead
                        className={cn(
                          "text-right",
                          !isAdmin && "pr-(--card-spacing)",
                        )}
                      >
                        Total Biaya
                      </TableHead>
                      {isAdmin && (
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
                              colSpan={isAdmin ? 7 : 6}
                              className="pl-(--card-spacing)"
                            >
                              {groupLabel(key)}
                            </TableCell>
                          </TableRow>
                          {rows.map((item, idx) => (
                            <TableRow key={item.id}>
                              <TableCell className="w-12 pl-(--card-spacing)">
                                {idx + 1}
                              </TableCell>
                              <TableCell>{item.work_item}</TableCell>
                              <TableCell>
                                {formatDecimal(item.volume)}
                              </TableCell>
                              <TableCell>{item.unit}</TableCell>
                              <TableCell className="text-right">
                                {item.unit_price === "0" ? (
                                  <span className="text-amber-600 text-xs font-normal">
                                    Belum ada harga
                                  </span>
                                ) : (
                                  formatRupiah(item.unit_price)
                                )}
                              </TableCell>
                              <TableCell
                                className={cn(
                                  "text-right",
                                  !isAdmin && "pr-(--card-spacing)",
                                )}
                              >
                                {formatRupiah(item.total_cost)}
                              </TableCell>
                              {isAdmin && (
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
                              colSpan={5}
                              className="pl-(--card-spacing)"
                            >
                              Total {groupLabel(key)}
                            </TableCell>
                            <TableCell
                              className={cn(
                                "text-right",
                                !isAdmin && "pr-(--card-spacing)",
                              )}
                            >
                              {formatRupiah(String(subtotal))}
                            </TableCell>
                            {isAdmin && (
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
                        <TableCell colSpan={5} className="pl-(--card-spacing)">
                          TOTAL BIAYA KESELURUHAN (RAB):
                        </TableCell>
                        <TableCell
                          className={cn(
                            "text-right",
                            !isAdmin && "pr-(--card-spacing)",
                          )}
                        >
                          {formatRupiah(rabData?.total_rab || "0")}
                        </TableCell>
                        {isAdmin && (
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

      <AddRabItemDialog
        open={isAddOpen}
        onOpenChange={setIsAddOpen}
        projectId={activeProjectId}
        groups={groupItems}
      />
    </div>
  );
}
