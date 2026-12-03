import { listWorkspaceMembers } from "@/api/sdk.gen";
import type { MemberItem } from "@/api/types.gen";
import { DataTableColumnPicker } from "@/components/data-table";
import {
  DeleteWorkspaceMemberDialog,
  UpsertWorkspaceMemberDialog,
} from "@/components/workspace";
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
import { useVisibleColumns } from "@/stores";
import { useQuery } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { EllipsisVertical, Pencil, Plus, Search, Trash2 } from "lucide-react";
import { useEffect, useState } from "react";
import { z } from "zod";

const memberSearchSchema = z.object({
  keyword: z.string().optional(),
});

export const Route = createFileRoute("/workspaces/$id/members/")({
  component: WorkspaceMembersPage,
  validateSearch: memberSearchSchema,
});

function WorkspaceMembersPage() {
  const navigate = useNavigate();
  const { keyword } = Route.useSearch();
  const { id: workspaceId } = Route.useParams();
  const [searchInput, setSearchInput] = useState(keyword ?? "");
  const [message, setMessage] = useState("");
  const [isOpen, setIsOpen] = useState(false);
  const [editing, setEditing] = useState<MemberItem | null>(null);
  const [deleting, setDeleting] = useState<MemberItem | null>(null);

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
    { key: "email", label: "Email" },
    { key: "role", label: "Peran" },
    { key: "aksi", label: "Aksi" },
  ];
  const { isVisible } = useVisibleColumns(
    "workspace-members",
    columns.map((column) => column.key),
  );

  const members = useQuery({
    queryKey: ["workspace-members", workspaceId],
    queryFn: async () => {
      const { data } = await listWorkspaceMembers({ path: { id: workspaceId } });
      return data?.data ?? [];
    },
  });

  const keywordValue = (keyword ?? "").trim().toLowerCase();
  const items = (members.data ?? []).filter((m) =>
    [m.user_name, m.user_email, m.role].some((value) =>
      value?.toLowerCase().includes(keywordValue),
    ),
  );

  return (
    <div className="flex flex-col gap-6 min-w-0">
      <div className="flex flex-col gap-4">
        <div className="flex flex-col gap-2">
          <h1 className="text-2xl font-bold tracking-tight text-foreground">
            Anggota Workspace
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
                value={searchInput}
                onChange={(event) => setSearchInput(event.target.value)}
              />
            </InputGroup>
            <DataTableColumnPicker tableId="workspace-members" columns={columns} />
          </div>
          <Button
            onClick={() => {
              setEditing(null);
              setIsOpen(true);
            }}
          >
            <Plus data-icon="inline-start" />
            Tambah Anggota
          </Button>
        </div>
      </div>

      {message && <p className="text-sm text-muted-foreground">{message}</p>}

      {members.isLoading ? (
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
                <EmptyTitle>Belum ada anggota workspace.</EmptyTitle>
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
                      {isVisible("email") && <TableHead>Email</TableHead>}
                      {isVisible("role") && <TableHead>Peran</TableHead>}
                      {isVisible("aksi") && (
                        <TableHead className="w-14 pr-(--card-spacing)">
                          Aksi
                        </TableHead>
                      )}
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {items.map((m, index) => (
                      <TableRow key={m.id}>
                        {isVisible("no") && (
                          <TableCell className="w-12 pl-(--card-spacing)">
                            {index + 1}
                          </TableCell>
                        )}
                        {isVisible("name") && (
                          <TableCell>{m.user_name || "-"}</TableCell>
                        )}
                        {isVisible("email") && (
                          <TableCell>{m.user_email}</TableCell>
                        )}
                        {isVisible("role") && <TableCell>{m.role}</TableCell>}
                        {isVisible("aksi") && (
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
                                    onClick={() => {
                                      setEditing(m);
                                      setIsOpen(true);
                                    }}
                                  >
                                    <Pencil />
                                    <span>Ubah</span>
                                  </DropdownMenuItem>
                                  <DropdownMenuItem
                                    variant="destructive"
                                    onClick={() => setDeleting(m)}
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

      <UpsertWorkspaceMemberDialog
        open={isOpen}
        onOpenChange={setIsOpen}
        workspaceId={workspaceId}
        item={editing}
        onSuccess={() =>
          setMessage(editing ? "Anggota diperbarui." : "Anggota ditambahkan.")
        }
      />
      <DeleteWorkspaceMemberDialog
        item={deleting}
        open={Boolean(deleting)}
        onOpenChange={(open) => {
          if (!open) setDeleting(null);
        }}
        workspaceId={workspaceId}
        onDeleted={() => setMessage("Anggota dihapus.")}
      />
    </div>
  );
}
