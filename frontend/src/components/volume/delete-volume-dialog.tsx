import { deleteVolumeMutation } from "@/api/@tanstack/react-query.gen";
import type { VolumeRowDto } from "@/api/types.gen";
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

export interface DeleteVolumeDialogProps {
  row: VolumeRowDto | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function DeleteVolumeDialog({
  row,
  open,
  onOpenChange,
}: DeleteVolumeDialogProps) {
  const queryClient = useQueryClient();
  const deleteMut = useMutation(deleteVolumeMutation());

  const handleDelete = async () => {
    if (!row) return;
    try {
      await deleteMut.mutateAsync({ path: { id: row.id } });
      await queryClient.invalidateQueries();
      onOpenChange(false);
    } catch (err: any) {
      toastError("Gagal menghapus volume", err, "Gagal menghapus volume.");
    }
  };

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Hapus take-off volume?</AlertDialogTitle>
          <AlertDialogDescription>
            Item &quot;{row?.work_item ?? ""}&quot; akan dihapus. Tindakan ini
            tidak dapat dibatalkan.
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
