import { listProjectsOptions } from "@/api/@tanstack/react-query.gen";
import type { Project } from "@/api/types.gen";
import { DataTableColumnPicker } from "@/components/data-table";
import {
  DeleteProjectDialog,
  PROGRESS_STAGES,
  ProjectDetailDialog,
} from "@/components/projects";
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
import { downloadExport, type ExportKind } from "@/lib/download-export";
import { formatRupiah } from "@/lib/utils";
import {
  useActiveProject,
  useActiveProjectStore,
  useAuth,
  useVisibleColumns,
} from "@/stores";
import { useQuery } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import {
  Check,
  EllipsisVertical,
  FileSpreadsheet,
  FileText,
  Pencil,
  Plus,
  Search,
  Trash2,
} from "lucide-react";
import { Fragment, useEffect, useState } from "react";
import { useIntl } from "react-intl";
import { z } from "zod";

const projectSearchSchema = z.object({
  keyword: z.string().optional(),
  page: z.coerce.number().int().min(1).default(1),
});

export const Route = createFileRoute("/projects/")({
  component: ProjectsPage,
  validateSearch: projectSearchSchema,
});

function ProjectsPage() {
  const navigate = useNavigate();
  const intl = useIntl();
  const { keyword, page } = Route.useSearch();
  const { canManage, user, openLoginModal } = useAuth();
  const activeProject = useActiveProject();
  const setActiveProject = useActiveProjectStore(
    (state) => state.setActiveProject,
  );

  const [keywordInput, setKeywordInput] = useState(keyword ?? "");
  const [selectedProject, setSelectedProject] = useState<Project | null>(null);
  const [deletingProject, setDeletingProject] = useState<Project | null>(null);
  const [exportError, setExportError] = useState("");

  const { data, isLoading } = useQuery({
    ...listProjectsOptions({
      query: { keyword: keyword || undefined, page, page_size: 25 },
    }),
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
          page: 1,
        })) as any,
        replace: true,
      });
    }, 300);
    return () => clearTimeout(timer);
  }, [keywordInput, keyword, navigate]);

  const handleOpenAdd = () => {
    if (!user) {
      openLoginModal();
      return;
    }
    navigate({ to: "/projects/new" });
  };

  const handleOpenEdit = (p: Project) => {
    if (!user) {
      openLoginModal();
      return;
    }
    navigate({ to: "/projects/$id/edit", params: { id: String(p.id) } });
  };

  const projects = data?.data ?? [];
  const columns = [
    { key: "no", label: "No" },
    { key: "project", label: "Proyek" },
    { key: "section", label: "Bagian" },
    { key: "plant", label: "Plant" },
    { key: "implementation_plan", label: "Tanggal Rencana" },
    { key: "budget", label: "Anggaran" },
    { key: "progress", label: "Progres" },
    { key: "aksi", label: "Aksi" },
  ];
  const { isVisible } = useVisibleColumns(
    "projects",
    columns.map((column) => column.key),
  );
  const pageSize = data?.page_size ?? 25;
  const totalPages = Math.max(1, Math.ceil((data?.total ?? 0) / pageSize));
  const visiblePages = Array.from({ length: totalPages }, (_, i) => i + 1).filter(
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

  const formatMonthYear = (value: string) => {
    if (!value) return "-";
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return value;
    return intl.formatDate(date, { month: "long", year: "numeric" });
  };

  const handleExport = async (kind: ExportKind, projectId: string) => {
    setExportError("");
    try {
      await downloadExport(kind, projectId);
    } catch {
      setExportError("Gagal mengekspor proyek.");
    }
  };

  return (
    <div className="flex flex-col gap-6 min-w-0">
      <div className="flex flex-col gap-4">
        <div className="flex flex-col gap-2">
          <h1 className="text-2xl font-bold tracking-tight text-foreground">
            Proyek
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
            <DataTableColumnPicker tableId="projects" columns={columns} />
          </div>
          <div className="flex items-center gap-2">
            <Button onClick={handleOpenAdd}>
              <Plus data-icon="inline-start" />
              Proyek
            </Button>
          </div>
        </div>
      </div>

      {exportError && (
        <p className="text-sm text-muted-foreground">{exportError}</p>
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
      ) : projects.length === 0 ? (
        <Card>
          <CardContent>
            <Empty>
              <EmptyHeader>
                <EmptyTitle>Belum ada proyek</EmptyTitle>
                <EmptyDescription>
                  {keyword
                    ? `Tidak ada proyek yang cocok dengan "${keyword}".`
                    : "Mulai dengan menambahkan proyek baru."}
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
                      {isVisible("project") && <TableHead>Proyek</TableHead>}
                      {isVisible("section") && <TableHead>Bagian</TableHead>}
                      {isVisible("plant") && <TableHead>Plant</TableHead>}
                      {isVisible("implementation_plan") && (
                        <TableHead>Tanggal Rencana</TableHead>
                      )}
                      {isVisible("budget") && (
                        <TableHead className="text-right">Anggaran</TableHead>
                      )}
                      {isVisible("progress") && <TableHead>Progres</TableHead>}
                      {isVisible("aksi") && (
                        <TableHead className="w-14 pr-(--card-spacing)">
                          Aksi
                        </TableHead>
                      )}
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {projects.map((p, idx) => {
                      const doneStages = PROGRESS_STAGES.filter(
                        (s) => Boolean((p as any)[s.key]),
                      );

                      return (
                        <TableRow
                          key={p.id}
                          onClick={() => setSelectedProject(p)}
                        >
                          {isVisible("no") && (
                            <TableCell className="w-12 pl-(--card-spacing)">
                              {(page - 1) * pageSize + idx + 1}
                            </TableCell>
                          )}
                          {isVisible("project") && (
                            <TableCell>
                              <div className="flex items-center gap-2">
                                {p.name}
                                {activeProject?.id === String(p.id) && (
                                  <Badge variant="secondary">Aktif</Badge>
                                )}
                              </div>
                            </TableCell>
                          )}
                          {isVisible("section") && (
                            <TableCell>{p.section || "-"}</TableCell>
                          )}
                          {isVisible("plant") && (
                            <TableCell>{p.plant || "-"}</TableCell>
                          )}
                          {isVisible("implementation_plan") && (
                            <TableCell>
                              {formatMonthYear(p.implementation_plan)}
                            </TableCell>
                          )}
                          {isVisible("budget") && (
                            <TableCell className="text-right">
                              {formatRupiah(p.budget)}
                            </TableCell>
                          )}
                          {isVisible("progress") && (
                            <TableCell>
                              {doneStages.length}/{PROGRESS_STAGES.length}
                            </TableCell>
                          )}
                          {isVisible("aksi") && (
                            <TableCell
                              className="w-14 pr-(--card-spacing)"
                              onClick={(e) => e.stopPropagation()}
                            >
                            <DropdownMenu>
                              <DropdownMenuTrigger
                                render={<Button variant="ghost" size="icon" />}
                              >
                                <EllipsisVertical />
                                <span className="sr-only">Aksi</span>
                              </DropdownMenuTrigger>
                              <DropdownMenuContent
                                align="end"
                                className="w-auto whitespace-nowrap"
                              >
                                <DropdownMenuGroup>
                                  <DropdownMenuItem
                                    disabled={activeProject?.id === String(p.id)}
                                    onClick={() =>
                                      setActiveProject({
                                        id: String(p.id),
                                        name: p.name,
                                        section: p.section,
                                        plant: p.plant,
                                      })
                                    }
                                  >
                                    <Check />
                                    <span>Jadikan Aktif</span>
                                  </DropdownMenuItem>
                                  <DropdownMenuItem
                                    onClick={() =>
                                      void handleExport(
                                        "volume-xlsx",
                                        String(p.id),
                                      )
                                    }
                                  >
                                    <FileSpreadsheet />
                                    <span>Export Volume Excel</span>
                                  </DropdownMenuItem>
                                  <DropdownMenuItem
                                    onClick={() =>
                                      void handleExport("rab-xlsx", String(p.id))
                                    }
                                  >
                                    <FileSpreadsheet />
                                    <span>Export RAB Excel</span>
                                  </DropdownMenuItem>
                                  <DropdownMenuItem
                                    onClick={() =>
                                      void handleExport("rab-pdf", String(p.id))
                                    }
                                  >
                                    <FileText />
                                    <span>Export RAB PDF</span>
                                  </DropdownMenuItem>
                                  {canManage && (
                                    <>
                                      <DropdownMenuItem
                                        onClick={() => handleOpenEdit(p)}
                                      >
                                        <Pencil />
                                        <span>Ubah</span>
                                      </DropdownMenuItem>
                                      <DropdownMenuItem
                                        variant="destructive"
                                        onClick={() => setDeletingProject(p)}
                                      >
                                        <Trash2 />
                                        <span>Hapus</span>
                                      </DropdownMenuItem>
                                    </>
                                  )}
                                </DropdownMenuGroup>
                              </DropdownMenuContent>
                            </DropdownMenu>
                            </TableCell>
                          )}
                        </TableRow>
                      );
                    })}
                  </TableBody>
                </Table>
              </div>
            </div>
          </CardContent>
        </Card>
      )}

      <Pagination className="justify-end">
        <PaginationContent>
          <PaginationItem>
            <PaginationPrevious
              href="#"
              aria-disabled={page <= 1}
              className={page <= 1 ? "pointer-events-none opacity-50" : undefined}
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
                page >= totalPages ? "pointer-events-none opacity-50" : undefined
              }
              onClick={(e) => {
                e.preventDefault();
                goToPage(Math.min(totalPages, page + 1));
              }}
            />
          </PaginationItem>
        </PaginationContent>
      </Pagination>

      <DeleteProjectDialog
        project={deletingProject}
        open={Boolean(deletingProject)}
        onOpenChange={(open) => {
          if (!open) setDeletingProject(null);
        }}
      />

      {selectedProject && (
        <ProjectDetailDialog
          projectId={String(selectedProject.id)}
          open={Boolean(selectedProject)}
          onClose={() => setSelectedProject(null)}
        />
      )}
    </div>
  );
}
