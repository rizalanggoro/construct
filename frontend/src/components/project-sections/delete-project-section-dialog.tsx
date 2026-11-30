import {
  deleteProjectSectionMutation,
  listProjectSectionsOptions,
} from "@/api/@tanstack/react-query.gen";
import type { ProjectSectionDto } from "@/api/types.gen";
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
  const [errorMessage, setErrorMessage] = useState("");
  const deleteMut = useMutation(deleteProjectSectionMutation());

  const handleDelete = async () => {
    if (!item) return;
    setErrorMessage("");
    try {
      await deleteMut.mutateAsync({ path: { id: item.id } });
      await queryClient.invalidateQueries({
        queryKey: listProjectSectionsOptions().queryKey,
      });
      onOpenChange(false);
    } catch (err: any) {
      setErrorMessage(err?.message || "Gagal menghapus bagian proyek.");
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
          <AlertDialogTitle>Hapus bagian proyek?</AlertDialogTitle>
          <AlertDialogDescription>
            Bagian &quot;{item?.name ?? ""}&quot; akan dihapus.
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
