import { deleteAhspMutation } from '@/api/@tanstack/react-query.gen'
import type { AhspDto } from '@/api/types.gen'
import { toastError } from '@/lib/toast'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Spinner } from '@/components/ui/spinner'
import { useMutation, useQueryClient } from '@tanstack/react-query'

export interface DeleteAhspDialogProps {
  ahsp: AhspDto | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function DeleteAhspDialog({
  ahsp,
  open,
  onOpenChange,
}: DeleteAhspDialogProps) {
  const queryClient = useQueryClient()
  const deleteMut = useMutation(deleteAhspMutation())

  const handleDelete = async () => {
    if (!ahsp) return
    try {
      await deleteMut.mutateAsync({ path: { id: ahsp.id } })
      await queryClient.invalidateQueries()
      onOpenChange(false)
    } catch (err: any) {
      toastError('Gagal menghapus AHSP', err, 'Gagal menghapus AHSP.')
    }
  }

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Hapus AHSP?</AlertDialogTitle>
          <AlertDialogDescription>
            AHSP &quot;{ahsp?.code ?? ''}&quot; akan dihapus. Tindakan ini tidak
            dapat dibatalkan.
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
  )
}
