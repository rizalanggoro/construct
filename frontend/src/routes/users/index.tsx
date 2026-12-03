import { listUsersOptions } from "@/api/@tanstack/react-query.gen";
import type { User } from "@/api/types.gen";
import { DataTableColumnPicker } from "@/components/data-table";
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
import { DeleteUserDialog, UpsertUserDialog } from "@/components/users";
import { useVisibleColumns } from "@/stores";
import { useQuery } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { EllipsisVertical, Pencil, Plus, Search, Trash2 } from "lucide-react";
import { useEffect, useState } from "react";
import { z } from "zod";

const userSearchSchema = z.object({
  keyword: z.string().optional(),
});

export const Route = createFileRoute("/users/")({
  component: UsersPage,
  validateSearch: userSearchSchema,
});

function UsersPage() {
  const navigate = useNavigate();
  const { keyword } = Route.useSearch();
  const [searchInput, setSearchInput] = useState(keyword ?? "");
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState<User | null>(null);
  const [deleting, setDeleting] = useState<User | null>(null);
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
    { key: "email", label: "Email" },
    { key: "workspace", label: "Workspace" },
    { key: "role", label: "Peran" },
    { key: "aksi", label: "Aksi" },
  ];
  const { isVisible } = useVisibleColumns(
    "users",
    columns.map((column) => column.key),
  );

  const users = useQuery({
    ...listUsersOptions({
      query: { includes: ["workspace"], keyword: keyword || undefined },
    }),
  });

  const items = users.data?.data ?? [];

  return (
    <div className="flex flex-col gap-6 min-w-0">
      <div className="flex flex-col gap-4">
        <h1 className="text-2xl font-bold tracking-tight text-foreground">
          Pengguna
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
            <DataTableColumnPicker tableId="users" columns={columns} />
          </div>
          <Button
            onClick={() => {
              setEditing(null);
              setDialogOpen(true);
            }}
          >
            <Plus data-icon="inline-start" />
            Tambah Pengguna
          </Button>
        </div>
      </div>

      {message && <p className="text-sm text-muted-foreground">{message}</p>}

      {users.isLoading ? (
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
                <EmptyTitle>Belum ada pengguna.</EmptyTitle>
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
                      {isVisible("workspace") && (
                        <TableHead>Workspace</TableHead>
                      )}
                      {isVisible("role") && <TableHead>Peran</TableHead>}
                      {isVisible("aksi") && (
                        <TableHead className="w-14 pr-(--card-spacing)">
                          Aksi
                        </TableHead>
                      )}
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {items.map((u, index) => (
                      <TableRow key={u.id}>
                        {isVisible("no") && (
                          <TableCell className="w-12 pl-(--card-spacing)">
                            {index + 1}
                          </TableCell>
                        )}
                        {isVisible("name") && <TableCell>{u.name}</TableCell>}
                        {isVisible("email") && <TableCell>{u.email}</TableCell>}
                        {isVisible("workspace") && (
                          <TableCell>{u.workspace?.name ?? "-"}</TableCell>
                        )}
                        {isVisible("role") && <TableCell>{u.role}</TableCell>}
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
                                      setEditing(u);
                                      setDialogOpen(true);
                                    }}
                                  >
                                    <Pencil />
                                    <span>Ubah</span>
                                  </DropdownMenuItem>
                                  <DropdownMenuItem
                                    variant="destructive"
                                    onClick={() => setDeleting(u)}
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

      <UpsertUserDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        item={editing}
        onSuccess={() =>
          setMessage(editing ? "Pengguna diperbarui." : "Pengguna dibuat.")
        }
      />
      <DeleteUserDialog
        item={deleting}
        open={Boolean(deleting)}
        onOpenChange={(open) => {
          if (!open) setDeleting(null);
        }}
        onDeleted={() => setMessage("Pengguna dihapus.")}
      />
    </div>
  );
}
