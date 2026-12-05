import { deleteUnitPriceMutation } from "@/api/@tanstack/react-query.gen";
import type { UnitPriceDto } from "@/api/types.gen";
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

export interface DeleteUnitPriceDialogProps {
  item: UnitPriceDto | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function DeleteUnitPriceDialog({
  item,
  open,
  onOpenChange,
}: DeleteUnitPriceDialogProps) {
  const queryClient = useQueryClient();
  const deleteMut = useMutation(deleteUnitPriceMutation());

  const handleDelete = async () => {
    if (!item) return;
    try {
      await deleteMut.mutateAsync({ path: { id: item.id } });
      await queryClient.invalidateQueries();
      onOpenChange(false);
    } catch (err: any) {
      toastError(
        "Gagal menghapus harga satuan",
        err,
        "Gagal menghapus: item mungkin sedang digunakan pada AHSP.",
      );
    }
  };

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Hapus harga satuan?</AlertDialogTitle>
          <AlertDialogDescription>
            Harga satuan &quot;{item?.code ?? ""}&quot; akan dihapus. Tindakan ini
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
