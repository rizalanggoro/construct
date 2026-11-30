import { listProjectSectionsOptions } from "@/api/@tanstack/react-query.gen";
import type { ProjectSectionDto } from "@/api/types.gen";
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
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useAuth } from "@/lib/auth";
import { cn } from "@/lib/utils";
import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { EllipsisVertical, Pencil, Plus, Trash2 } from "lucide-react";
import { useState } from "react";

export const Route = createFileRoute("/project-sections/")({
  component: ProjectSectionsPage,
});

function ProjectSectionsPage() {
  const { isAdmin } = useAuth();

  const { data: items = [], isLoading } = useQuery({
    ...listProjectSectionsOptions(),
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
        <div className="flex items-center justify-end gap-4">
          {isAdmin && (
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
                      <TableHead className="w-12 pl-(--card-spacing)">
                        No
                      </TableHead>
                      <TableHead>Kode</TableHead>
                      <TableHead
                        className={cn(!isAdmin && "pr-(--card-spacing)")}
                      >
                        Nama
                      </TableHead>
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
                        <TableCell
                          className={cn(!isAdmin && "pr-(--card-spacing)")}
                        >
                          {item.name}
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
