import { deleteUnitPriceMutation } from "@/api/@tanstack/react-query.gen";
import type { UnitPriceDto } from "@/api/types.gen";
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
  const [errorMessage, setErrorMessage] = useState("");
  const deleteMut = useMutation(deleteUnitPriceMutation());

  const handleDelete = async () => {
    if (!item) return;
    setErrorMessage("");
    try {
      await deleteMut.mutateAsync({ path: { id: item.id } });
      await queryClient.invalidateQueries();
      onOpenChange(false);
    } catch (err: any) {
      setErrorMessage(
        err?.message ||
          "Gagal menghapus: Item mungkin sedang digunakan pada AHSP.",
      );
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
          <AlertDialogTitle>Hapus harga satuan?</AlertDialogTitle>
          <AlertDialogDescription>
            Harga satuan &quot;{item?.code ?? ""}&quot; akan dihapus. Tindakan ini
            tidak dapat dibatalkan.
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
