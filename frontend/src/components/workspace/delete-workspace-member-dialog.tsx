import { removeWorkspaceMemberMutation } from "@/api/@tanstack/react-query.gen";
import type { MemberItem } from "@/api/types.gen";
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
  const [errorMessage, setErrorMessage] = useState("");
  const deleteMut = useMutation(removeWorkspaceMemberMutation());

  const handleDelete = async () => {
    if (!item) return;
    setErrorMessage("");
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
      setErrorMessage(err?.message || "Gagal menghapus anggota.");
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
          <AlertDialogTitle>Hapus anggota workspace?</AlertDialogTitle>
          <AlertDialogDescription>
            Anggota &quot;{item?.user_name ?? ""}&quot; akan dihapus dari workspace ini.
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
