import { listWorkspacesOptions } from "@/api/@tanstack/react-query.gen";
import type { Workspace } from "@/api/types.gen";
import { DataTableColumnPicker } from "@/components/data-table";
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
import { Empty, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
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
import {
  DeleteWorkspaceDialog,
  UpsertWorkspaceDialog,
} from "@/components/workspaces";
import { useAuthStore, useVisibleColumns } from "@/stores";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import {
  Check,
  EllipsisVertical,
  Pencil,
  Plus,
  Search,
  Trash2,
} from "lucide-react";
import { useEffect, useState } from "react";
import { z } from "zod";

const workspaceSearchSchema = z.object({
  keyword: z.string().optional(),
});

export const Route = createFileRoute("/workspaces/")({
  component: WorkspacesPage,
  validateSearch: workspaceSearchSchema,
});

function WorkspacesPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const workspaceId = useAuthStore((state) => state.workspaceId);
  const setActiveWorkspace = useAuthStore((state) => state.setActiveWorkspace);
  const isAdmin = useAuthStore((state) => state.isAdmin);
  const { keyword } = Route.useSearch();
  const [searchInput, setSearchInput] = useState(keyword ?? "");
  const [isOpen, setIsOpen] = useState(false);
  const [editing, setEditing] = useState<Workspace | null>(null);
  const [deleting, setDeleting] = useState<Workspace | null>(null);
  const [message, setMessage] = useState("");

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
    { key: "name", label: "Nama" },
    ...(isAdmin ? [{ key: "aksi", label: "Aksi" }] : []),
  ];
  const { isVisible } = useVisibleColumns(
    "workspaces",
    columns.map((column) => column.key),
  );

  const workspaces = useQuery({
    ...listWorkspacesOptions(),
  });

  useEffect(() => {
    if (!workspaces.data) return;
    useAuthStore.getState().setWorkspaces(
      workspaces.data.data.map((workspace) => ({
        id: String(workspace.id),
        name: workspace.name,
        role: workspace.role as "manager" | "member",
      })),
    );
  }, [workspaces.data]);

  const keywordValue = (keyword ?? "").trim().toLowerCase();
  const items = (workspaces.data?.data ?? []).filter((w) =>
    w.name.toLowerCase().includes(keywordValue),
  );

  const openCreate = () => {
    setEditing(null);
    setIsOpen(true);
  };

  const openEdit = (workspace: Workspace) => {
    setEditing(workspace);
    setIsOpen(true);
  };

  const handleSetActive = (workspace: Workspace) => {
    setActiveWorkspace(String(workspace.id));
    void queryClient.invalidateQueries();
  };

  return (
    <div className="flex flex-col gap-6 min-w-0">
      <div className="flex flex-col gap-4">
        <h1 className="text-2xl font-bold tracking-tight text-foreground">
          Workspace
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
                onChange={(event) => setSearchInput(event.target.value)}
              />
            </InputGroup>
            <DataTableColumnPicker tableId="workspaces" columns={columns} />
          </div>
          {isAdmin && (
            <Button onClick={openCreate}>
              <Plus data-icon="inline-start" />
              Workspace
            </Button>
          )}
        </div>
      </div>

      {workspaces.isLoading ? (
        <Card>
          <CardContent className="flex flex-col gap-3">
            <Skeleton className="h-5 w-48" />
            <Skeleton className="h-8 w-full" />
            <Skeleton className="h-8 w-full" />
          </CardContent>
        </Card>
      ) : items.length === 0 ? (
        <Card>
          <CardContent>
            <Empty>
              <EmptyHeader>
                <EmptyTitle>Belum ada workspace.</EmptyTitle>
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
                      {isVisible("name") && <TableHead>Nama</TableHead>}
                      {isVisible("aksi") && isAdmin && (
                        <TableHead className="w-14 pr-(--card-spacing)">
                          Aksi
                        </TableHead>
                      )}
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {items.map((workspace, index) => (
                      <TableRow
                        key={workspace.id}
                        className="cursor-pointer"
                        onClick={() =>
                          navigate({
                            to: "/workspaces/$id/members",
                            params: { id: String(workspace.id) },
                          })
                        }
                      >
                        {isVisible("no") && (
                          <TableCell className="w-12 pl-(--card-spacing)">
                            {index + 1}
                          </TableCell>
                        )}
                        {isVisible("name") && (
                          <TableCell>
                            <div className="flex items-center gap-2">
                              {workspace.name}
                              {isAdmin &&
                                workspaceId === String(workspace.id) && (
                                  <Badge variant="secondary">Aktif</Badge>
                                )}
                            </div>
                          </TableCell>
                        )}
                        {isVisible("aksi") && isAdmin && (
                          <TableCell
                            className="w-14 pr-(--card-spacing)"
                            onClick={(event) => event.stopPropagation()}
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
                                    disabled={
                                      workspaceId === String(workspace.id)
                                    }
                                    onClick={() => handleSetActive(workspace)}
                                  >
                                    <Check />
                                    <span>Jadikan Aktif</span>
                                  </DropdownMenuItem>
                                  <DropdownMenuItem
                                    onClick={() => openEdit(workspace)}
                                  >
                                    <Pencil />
                                    <span>Ubah</span>
                                  </DropdownMenuItem>
                                  <DropdownMenuItem
                                    variant="destructive"
                                    onClick={() => setDeleting(workspace)}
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

      {message && <p className="text-sm text-muted-foreground">{message}</p>}

      <UpsertWorkspaceDialog
        open={isOpen}
        onOpenChange={setIsOpen}
        item={editing}
      />
      <DeleteWorkspaceDialog
        item={deleting}
        open={Boolean(deleting)}
        onOpenChange={(open) => {
          if (!open) setDeleting(null);
        }}
        onDeleted={() => setMessage("Workspace dihapus.")}
      />
    </div>
  );
}
