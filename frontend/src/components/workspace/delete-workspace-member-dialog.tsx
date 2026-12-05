import { removeWorkspaceMemberMutation } from "@/api/@tanstack/react-query.gen";
import type { MemberItem } from "@/api/types.gen";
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

export interface DeleteWorkspaceMemberDialogProps {
  item: MemberItem | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  workspaceId?: string;
  onDeleted?: () => void;
}

export function DeleteWorkspaceMemberDialog({
  item,
  open,
  onOpenChange,
  workspaceId,
  onDeleted,
}: DeleteWorkspaceMemberDialogProps) {
  const queryClient = useQueryClient();
  const deleteMut = useMutation(removeWorkspaceMemberMutation());

  const handleDelete = async () => {
    if (!item) return;
    try {
      await deleteMut.mutateAsync({
        path: { id: workspaceId!, userID: String(item.user_id) },
      });
      await queryClient.invalidateQueries({
        queryKey: ["workspace-members", workspaceId],
      });
      onOpenChange(false);
      onDeleted?.();
    } catch (err: any) {
      toastError("Gagal menghapus anggota", err, "Gagal menghapus anggota.");
    }
  };

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Hapus anggota workspace?</AlertDialogTitle>
          <AlertDialogDescription>
            Anggota &quot;{item?.user_name ?? ""}&quot; akan dihapus dari workspace ini.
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
