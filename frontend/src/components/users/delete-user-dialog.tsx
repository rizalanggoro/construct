import {
  deleteUserMutation,
  listUsersOptions,
} from "@/api/@tanstack/react-query.gen";
import type { User } from "@/api/types.gen";
import { Alert, AlertDescription } from "@/components/ui/alert";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Spinner } from "@/components/ui/spinner";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

export interface DeleteUserDialogProps {
  item: User | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onDeleted?: () => void;
}

export function DeleteUserDialog({
  item,
  open,
  onOpenChange,
  onDeleted,
}: DeleteUserDialogProps) {
  const queryClient = useQueryClient();
  const [errorMessage, setErrorMessage] = useState("");
  const deleteMut = useMutation(deleteUserMutation());

  const handleDelete = async () => {
    if (!item) return;
    setErrorMessage("");
    try {
      await deleteMut.mutateAsync({ path: { id: String(item.id) } });
      await queryClient.invalidateQueries({
        queryKey: listUsersOptions().queryKey,
      });
      onOpenChange(false);
      onDeleted?.();
    } catch (err: any) {
      setErrorMessage(err?.message || "Gagal menghapus pengguna.");
    }
  };

  return (
    <AlertDialog
      open={open}
      onOpenChange={(value) => {
        if (value) setErrorMessage("");
        onOpenChange(value);
      }}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Hapus pengguna?</AlertDialogTitle>
          <AlertDialogDescription>
            Pengguna &quot;{item?.name ?? ""}&quot; akan dihapus.
          </AlertDialogDescription>
        </AlertDialogHeader>

        {errorMessage && (
          <Alert variant="destructive">
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        )}

        <AlertDialogFooter>
          <AlertDialogCancel variant="ghost" disabled={deleteMut.isPending}>
            Batal
          </AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            disabled={deleteMut.isPending}
            onClick={() => void handleDelete()}
          >
            {deleteMut.isPending && <Spinner data-icon="inline-start" />}
            Hapus
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
