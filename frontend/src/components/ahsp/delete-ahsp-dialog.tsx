import { deleteAhspMutation } from '@/api/@tanstack/react-query.gen'
import type { AhspDto } from '@/api/types.gen'
import { Alert, AlertDescription } from '@/components/ui/alert'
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
import { useState } from 'react'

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
  const [errorMessage, setErrorMessage] = useState('')
  const deleteMut = useMutation(deleteAhspMutation())

  const handleDelete = async () => {
    if (!ahsp) return
    setErrorMessage('')
    try {
      await deleteMut.mutateAsync({ path: { id: ahsp.id } })
      await queryClient.invalidateQueries()
      onOpenChange(false)
    } catch (err: any) {
      setErrorMessage(err?.message || 'Gagal menghapus AHSP.')
    }
  }

  return (
    <AlertDialog
      open={open}
      onOpenChange={(value) => {
        if (value) setErrorMessage('')
        onOpenChange(value)
      }}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Hapus AHSP?</AlertDialogTitle>
          <AlertDialogDescription>
            AHSP &quot;{ahsp?.code ?? ''}&quot; akan dihapus. Tindakan ini tidak
            dapat dibatalkan.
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
  )
}
