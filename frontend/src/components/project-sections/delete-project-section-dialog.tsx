import {
  deleteProjectSectionMutation,
  listProjectSectionsOptions,
} from "@/api/@tanstack/react-query.gen";
import type { ProjectSectionDto } from "@/api/types.gen";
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

export interface DeleteProjectSectionDialogProps {
  item: ProjectSectionDto | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function DeleteProjectSectionDialog({
  item,
  open,
  onOpenChange,
}: DeleteProjectSectionDialogProps) {
  const queryClient = useQueryClient();
  const deleteMut = useMutation(deleteProjectSectionMutation());

  const handleDelete = async () => {
    if (!item) return;
    try {
      await deleteMut.mutateAsync({ path: { id: item.id } });
      await queryClient.invalidateQueries({
        queryKey: listProjectSectionsOptions().queryKey,
      });
      onOpenChange(false);
    } catch (err: any) {
      toastError(
        "Gagal menghapus bagian proyek",
        err,
        "Gagal menghapus bagian proyek.",
      );
    }
  };

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Hapus bagian proyek?</AlertDialogTitle>
          <AlertDialogDescription>
            Bagian &quot;{item?.name ?? ""}&quot; akan dihapus.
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
