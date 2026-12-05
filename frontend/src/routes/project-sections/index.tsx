import { listProjectSectionsOptions } from "@/api/@tanstack/react-query.gen";
import type { ProjectSectionDto } from "@/api/types.gen";
import { DataTableColumnPicker } from "@/components/data-table";
import {
  DeleteProjectSectionDialog,
  UpsertProjectSectionDialog,
} from "@/components/project-sections";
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
import { useAuth, useVisibleColumns } from "@/stores";
import { cn } from "@/lib/utils";
import { useQuery } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { EllipsisVertical, Pencil, Plus, Search, Trash2 } from "lucide-react";
import { useEffect, useState } from "react";
import { z } from "zod";

const projectSectionSearchSchema = z.object({
  keyword: z.string().optional(),
});

export const Route = createFileRoute("/project-sections/")({
  component: ProjectSectionsPage,
  validateSearch: projectSectionSearchSchema,
});

function ProjectSectionsPage() {
  const navigate = useNavigate();
  const { keyword } = Route.useSearch();
  const { canManage } = useAuth();
  const [searchInput, setSearchInput] = useState(keyword ?? "");

  useEffect(() => {
    setSearchInput(keyword ?? "");
  }, [keyword]);

  useEffect(() => {
    if (searchInput === (keyword ?? "")) return;
    const timer = setTimeout(() => {
      navigate({
        search: ((prev: any) => ({
          ...prev,
          keyword: searchInput || undefined,
        })) as any,
        replace: true,
      });
    }, 300);
    return () => clearTimeout(timer);
  }, [searchInput, keyword, navigate]);
  const columns = [
    { key: "no", label: "No" },
    { key: "code", label: "Kode" },
    { key: "name", label: "Nama" },
    ...(canManage ? [{ key: "aksi", label: "Aksi" }] : []),
  ];
  const { isVisible } = useVisibleColumns(
    "project-sections",
    columns.map((column) => column.key),
  );

  const { data: items = [], isLoading } = useQuery({
    ...listProjectSectionsOptions({ query: { keyword: keyword || undefined } }),
  });

  const [isOpen, setIsOpen] = useState(false);
  const [editing, setEditing] = useState<ProjectSectionDto | null>(null);
  const [deleting, setDeleting] = useState<ProjectSectionDto | null>(null);

  const openCreate = () => {
    setEditing(null);
    setIsOpen(true);
  };

  const openEdit = (item: ProjectSectionDto) => {
    setEditing(item);
    setIsOpen(true);
  };

  return (
    <div className="flex flex-col gap-6 min-w-0">
      <div className="flex flex-col gap-4">
        <h1 className="text-2xl font-bold tracking-tight text-foreground">
          Bagian Proyek
        </h1>
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-2">
            <InputGroup className="w-80">
              <InputGroupAddon>
                <Search data-icon="inline-start" />
              </InputGroupAddon>
              <InputGroupInput
                placeholder="Cari..."
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
              />
            </InputGroup>
            <DataTableColumnPicker tableId="project-sections" columns={columns} />
          </div>
          {canManage && (
            <Button onClick={openCreate}>
              <Plus data-icon="inline-start" />
              Bagian Proyek
            </Button>
          )}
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
                <EmptyTitle>Belum ada bagian proyek.</EmptyTitle>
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
                      {isVisible("name") && (
                        <TableHead
                          className={cn(!canManage && "pr-(--card-spacing)")}
                        >
                          Nama
                        </TableHead>
                      )}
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
                        {isVisible("code") && (
                          <TableCell>{item.code}</TableCell>
                        )}
                        {isVisible("name") && (
                          <TableCell
                            className={cn(!canManage && "pr-(--card-spacing)")}
                          >
                            {item.name}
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
                                    onClick={() => openEdit(item)}
                                  >
                                    <Pencil />
                                    <span>Ubah</span>
                                  </DropdownMenuItem>
                                  <DropdownMenuItem
                                    variant="destructive"
                                    onClick={() => setDeleting(item)}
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

      <UpsertProjectSectionDialog
        open={isOpen}
        onOpenChange={setIsOpen}
        item={editing}
      />

      <DeleteProjectSectionDialog
        item={deleting}
        open={Boolean(deleting)}
        onOpenChange={(open) => {
          if (!open) setDeleting(null);
        }}
      />
    </div>
  );
}
