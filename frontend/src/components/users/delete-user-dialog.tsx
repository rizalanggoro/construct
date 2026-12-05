import {
  deleteUserMutation,
  listUsersOptions,
} from "@/api/@tanstack/react-query.gen";
import type { User } from "@/api/types.gen";
import { toastError } from "@/lib/toast";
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
  const deleteMut = useMutation(deleteUserMutation());

  const handleDelete = async () => {
    if (!item) return;
    try {
      await deleteMut.mutateAsync({ path: { id: String(item.id) } });
      await queryClient.invalidateQueries({
        queryKey: listUsersOptions().queryKey,
      });
      onOpenChange(false);
      onDeleted?.();
    } catch (err: any) {
      toastError("Gagal menghapus pengguna", err, "Gagal menghapus pengguna.");
    }
  };

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Hapus pengguna?</AlertDialogTitle>
          <AlertDialogDescription>
            Pengguna &quot;{item?.name ?? ""}&quot; akan dihapus.
          </AlertDialogDescription>
        </AlertDialogHeader>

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
