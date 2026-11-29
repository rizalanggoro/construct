import { useState } from 'react'
import { createFileRoute } from '@tanstack/react-router'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  listGroupsOptions,
  createGroupMutation,
  updateGroupMutation,
  deleteGroupMutation,
} from '@/api/@tanstack/react-query.gen'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { FieldGroup, Field, FieldLabel } from '@/components/ui/field'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Empty, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAuth } from '@/lib/auth'
import { cn } from '@/lib/utils'
import { EllipsisVertical, Pencil, Plus, Trash2 } from 'lucide-react'

export const Route = createFileRoute('/groups/')({
  component: GroupsPage,
})

const columnLabels = ['No', 'Kode', 'Nama Grup'] as const

// Same widths on every screen so columns line up consistently.
const columnWidths = ['w-12', 'w-32', 'w-auto'] as const

function GroupsPage() {
  const queryClient = useQueryClient()
  const { isAdmin } = useAuth()

  const [isOpen, setIsOpen] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [code, setCode] = useState('')
  const [name, setName] = useState('')
  const [errorMessage, setErrorMessage] = useState('')

  const { data: groups = [], isLoading } = useQuery({
    ...listGroupsOptions(),
  })

  const createMut = useMutation(createGroupMutation())
  const updateMut = useMutation(updateGroupMutation())
  const deleteMut = useMutation(deleteGroupMutation())

  const openAdd = () => {
    setEditingId(null)
    setCode('')
    setName('')
    setErrorMessage('')
    setIsOpen(true)
  }

  const openEdit = (group: { id: string; code: string; name: string }) => {
    setEditingId(group.id)
    setCode(group.code)
    setName(group.name)
    setErrorMessage('')
    setIsOpen(true)
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setErrorMessage('')
    try {
      if (editingId) {
        await updateMut.mutateAsync({ path: { id: editingId }, body: { code, name } })
      } else {
        await createMut.mutateAsync({ body: { code, name } })
      }
      await queryClient.invalidateQueries()
      setIsOpen(false)
    } catch (err: any) {
      setErrorMessage(err?.message || 'Gagal menyimpan grup.')
    }
  }

  const handleDelete = async (id: string, groupCode: string) => {
    if (!confirm(`Hapus grup ${groupCode}?`)) return
    try {
      await deleteMut.mutateAsync({ path: { id } })
      await queryClient.invalidateQueries()
    } catch (err: any) {
      alert(err?.message || 'Gagal menghapus grup.')
    }
  }

  return (
    <div className="flex flex-col gap-6 min-w-0">
      <div className="flex flex-col gap-4">
        <div className="flex flex-col gap-2">
          <h1 className="text-2xl font-bold tracking-tight text-foreground">
            Grup Pekerjaan
          </h1>
        </div>
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-2" />
          <div className="flex items-center gap-2">
            {isAdmin && (
              <Button onClick={openAdd}>
                <Plus data-icon="inline-start" />
                Grup
              </Button>
            )}
          </div>
        </div>
      </div>

      {isLoading ? (
        <Card>
          <CardContent className="flex flex-col gap-3">
            <Skeleton className="h-5 w-48" />
            <Skeleton className="h-8 w-full" />
            <Skeleton className="h-8 w-full" />
            <Skeleton className="h-8 w-full" />
          </CardContent>
        </Card>
      ) : groups.length === 0 ? (
        <Card>
          <CardContent>
            <Empty>
              <EmptyHeader>
                <EmptyTitle>Belum ada grup pekerjaan</EmptyTitle>
              </EmptyHeader>
            </Empty>
          </CardContent>
        </Card>
      ) : (
        <Card className="min-w-full gap-0 py-0">
          <CardContent className="px-0">
            <div className="overflow-x-auto">
              <div className="w-full">
                <Table className="table-fixed">
                  <TableHeader>
                    <TableRow>
                      {columnLabels.map((label, i) => (
                        <TableHead
                          key={label}
                          className={cn(
                            columnWidths[i],
                            i === 0 && 'pl-(--card-spacing)',
                            i === columnLabels.length - 1 &&
                              !isAdmin &&
                              'pr-(--card-spacing)',
                          )}
                        >
                          {label}
                        </TableHead>
                      ))}
                      {isAdmin && (
                        <TableHead className="w-14 pr-(--card-spacing)">
                          Aksi
                        </TableHead>
                      )}
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {groups.map((g, idx) => (
                      <TableRow key={g.id}>
                        <TableCell className="w-12 pl-(--card-spacing)">
                          {idx + 1}
                        </TableCell>
                        <TableCell>{g.code}</TableCell>
                        <TableCell
                          className={cn(!isAdmin && 'pr-(--card-spacing)')}
                        >
                          {g.name}
                        </TableCell>
                        {isAdmin && (
                          <TableCell className="w-14 pr-(--card-spacing)">
                            <DropdownMenu>
                              <DropdownMenuTrigger
                                render={
                                  <Button
                                    variant="ghost"
                                    size="icon"
                                  />
                                }
                              >
                                <EllipsisVertical />
                                <span className="sr-only">Aksi</span>
                              </DropdownMenuTrigger>
                              <DropdownMenuContent align="end">
                                <DropdownMenuGroup>
                                  <DropdownMenuItem onClick={() => openEdit(g)}>
                                    <Pencil />
                                    <span>Ubah</span>
                                  </DropdownMenuItem>
                                  <DropdownMenuItem
                                    variant="destructive"
                                    onClick={() => handleDelete(g.id, g.code)}
                                  >
                                    <Trash2 />
                                    <span>Hapus</span>
                                  </DropdownMenuItem>
                                </DropdownMenuGroup>
                              </DropdownMenuContent>
                            </DropdownMenu>
                          </TableCell>
                        )}
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            </div>
          </CardContent>
        </Card>
      )}

      <Dialog open={isOpen} onOpenChange={setIsOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{editingId ? 'Ubah Grup' : 'Tambah Grup'}</DialogTitle>
            <DialogDescription>Atur kode dan nama grup pekerjaan.</DialogDescription>
          </DialogHeader>
          {errorMessage && (
            <Alert variant="destructive">
              <AlertDescription>{errorMessage}</AlertDescription>
            </Alert>
          )}
          <form onSubmit={handleSubmit} className="flex flex-col gap-4">
            <FieldGroup>
              <Field>
                <FieldLabel htmlFor="group-code">Kode</FieldLabel>
                <Input
                  id="group-code"
                  value={code}
                  onChange={(e) => setCode(e.target.value)}
                  placeholder="C"
                  required
                />
              </Field>
              <Field>
                <FieldLabel htmlFor="group-name">Nama Grup</FieldLabel>
                <Input
                  id="group-name"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="Pekerjaan Finishing"
                  required
                />
              </Field>
            </FieldGroup>
            <div className="flex justify-end gap-2">
              <Button type="button" variant="outline" onClick={() => setIsOpen(false)}>Batal</Button>
              <Button type="submit">Simpan</Button>
            </div>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  )
}
