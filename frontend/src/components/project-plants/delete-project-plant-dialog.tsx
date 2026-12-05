import {
  deleteProjectPlantMutation,
  listProjectPlantsOptions,
} from "@/api/@tanstack/react-query.gen";
import type { ProjectPlantDto } from "@/api/types.gen";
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

export interface DeleteProjectPlantDialogProps {
  item: ProjectPlantDto | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function DeleteProjectPlantDialog({
  item,
  open,
  onOpenChange,
}: DeleteProjectPlantDialogProps) {
  const queryClient = useQueryClient();
  const deleteMut = useMutation(deleteProjectPlantMutation());

  const handleDelete = async () => {
    if (!item) return;
    try {
      await deleteMut.mutateAsync({ path: { id: item.id } });
      await queryClient.invalidateQueries({
        queryKey: listProjectPlantsOptions().queryKey,
      });
      onOpenChange(false);
    } catch (err: any) {
      toastError(
        "Gagal menghapus plant proyek",
        err,
        "Gagal menghapus plant proyek.",
      );
    }
  };

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Hapus plant proyek?</AlertDialogTitle>
          <AlertDialogDescription>
            Plant &quot;{item?.name ?? ""}&quot; akan dihapus.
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
