import { listProjectsOptions } from "@/api/@tanstack/react-query.gen";
import type { Project } from "@/api/types.gen";
import {
  AddProjectDialog,
  DeleteProjectDialog,
  EditProjectDialog,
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
import {
  useActiveProject,
  useActiveProjectStore,
  useAuth,
} from "@/stores";
import { useQuery } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import {
  Check,
  EllipsisVertical,
  Pencil,
  Plus,
  Search,
  Trash2,
} from "lucide-react";
import { useState } from "react";

export const Route = createFileRoute("/projects/")({
  component: ProjectsPage,
  validateSearch: (search: Record<string, unknown>): { q?: string } => ({
    q: (search.q as string) || undefined,
  }),
});

const columnLabels = [
  "No",
  "Proyek",
  "Bagian",
  "Plant",
  "Tanggal Rencana",
  "Anggaran",
  "Progres",
] as const;

// Same widths on every screen so columns line up consistently.
const columnWidths = [
  "w-12",
  "w-64",
  "w-48",
  "w-40",
  "w-32",
  "w-40",
  "w-28",
] as const;

function ProjectsPage() {
  const navigate = useNavigate();
  const { q } = Route.useSearch();
  const { isAdmin, user, openLoginModal } = useAuth();
  const activeProject = useActiveProject();
  const setActiveProject = useActiveProjectStore(
    (state) => state.setActiveProject,
  );

  const [page] = useState(1);
  const [isAddOpen, setIsAddOpen] = useState(false);
  const [editingProject, setEditingProject] = useState<Project | null>(null);
  const [selectedProject, setSelectedProject] = useState<Project | null>(null);
  const [deletingProject, setDeletingProject] = useState<Project | null>(null);

  const { data, isLoading } = useQuery({
    ...listProjectsOptions({
      query: { keyword: q || undefined, page, page_size: 25 },
    }),
  });

  const handleOpenAdd = () => {
    if (!user) {
      openLoginModal();
      return;
    }
    setIsAddOpen(true);
  };

  const handleOpenEdit = (p: Project) => {
    if (!user) {
      openLoginModal();
      return;
    }
    setEditingProject(p);
  };

  const projects = data?.data ?? [];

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
              Proyek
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
      ) : projects.length === 0 ? (
        <Card>
          <CardContent>
            <Empty>
              <EmptyHeader>
                <EmptyTitle>Belum ada proyek</EmptyTitle>
                <EmptyDescription>
                  {q
                    ? `Tidak ada proyek yang cocok dengan "${q}".`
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
                      {columnLabels.map((label, i) => (
                        <TableHead
                          key={label}
                          className={cn(
                            columnWidths[i],
                            i === 0 && "pl-(--card-spacing)",
                            i === 5 && "text-right",
                          )}
                        >
                          {label}
                        </TableHead>
                      ))}
                      <TableHead className="w-14 pr-(--card-spacing)">
                        Aksi
                      </TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {projects.map((p, idx) => {
                      const doneStages = PROGRESS_STAGES.filter(
                        (s) => (p as any)[s.key] === "done",
                      );

                      return (
                        <TableRow
                          key={p.id}
                          onClick={() => setSelectedProject(p)}
                        >
                          <TableCell className="w-12 pl-(--card-spacing)">
                            {(page - 1) * 25 + idx + 1}
                          </TableCell>
                          <TableCell className="flex items-center gap-2">
                            {p.name}
                            {activeProject?.id === String(p.id) && (
                              <Badge variant="secondary">Aktif</Badge>
                            )}
                          </TableCell>
                          <TableCell>{p.section || "-"}</TableCell>
                          <TableCell>{p.plant || "-"}</TableCell>
                          <TableCell>
                            {p.implementation_plan || "-"}
                          </TableCell>
                          <TableCell className="text-right">
                            {formatRupiah(p.budget)}
                          </TableCell>
                          <TableCell>
                            {doneStages.length}/{PROGRESS_STAGES.length}
                          </TableCell>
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
                              <DropdownMenuContent align="end">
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
                                  {isAdmin && (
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

      <AddProjectDialog open={isAddOpen} onOpenChange={setIsAddOpen} />

      <DeleteProjectDialog
        project={deletingProject}
        open={Boolean(deletingProject)}
        onOpenChange={(open) => {
          if (!open) setDeletingProject(null);
        }}
      />

      <EditProjectDialog
        project={editingProject}
        open={Boolean(editingProject)}
        onOpenChange={(open) => {
          if (!open) setEditingProject(null);
        }}
      />

      {selectedProject && (
        <ProjectDetailDialog
          project={selectedProject}
          open={Boolean(selectedProject)}
          onClose={() => setSelectedProject(null)}
          onNavigate={(path) => {
            setSelectedProject(null);
            navigate({ to: path });
          }}
        />
      )}
    </div>
  );
}
