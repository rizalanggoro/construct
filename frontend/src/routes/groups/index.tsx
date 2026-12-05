import { useEffect, useState } from 'react'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  listGroupsOptions,
  createGroupMutation,
  updateGroupMutation,
  deleteGroupMutation,
} from '@/api/@tanstack/react-query.gen'
import { DataTableColumnPicker } from '@/components/data-table'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { FieldGroup, Field, FieldLabel } from '@/components/ui/field'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Empty, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from '@/components/ui/input-group'
import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAuth, useVisibleColumns } from '@/stores'
import { cn } from '@/lib/utils'
import { EllipsisVertical, Pencil, Plus, Search, Trash2 } from 'lucide-react'
import { z } from 'zod'

const groupSearchSchema = z.object({
  keyword: z.string().optional(),
})

export const Route = createFileRoute('/groups/')({
  component: GroupsPage,
  validateSearch: groupSearchSchema,
})

function GroupsPage() {
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const { keyword } = Route.useSearch()
  const { canManage } = useAuth()
  const [searchInput, setSearchInput] = useState(keyword ?? '')

  useEffect(() => {
    setSearchInput(keyword ?? '')
  }, [keyword])

  useEffect(() => {
    if (searchInput === (keyword ?? '')) return
    const timer = setTimeout(() => {
      navigate({
        search: ((prev: any) => ({
          ...prev,
          keyword: searchInput || undefined,
        })) as any,
        replace: true,
      })
    }, 300)
    return () => clearTimeout(timer)
  }, [searchInput, keyword, navigate])
  const columns = [
    { key: 'no', label: 'No' },
    { key: 'code', label: 'Kode' },
    { key: 'name', label: 'Nama Grup' },
    ...(canManage ? [{ key: 'aksi', label: 'Aksi' }] : []),
  ]
  const { isVisible } = useVisibleColumns(
    'groups',
    columns.map((column) => column.key),
  )
  const dataColumns = columns.filter(
    (column) => column.key !== 'aksi' && isVisible(column.key),
  )

  const [isOpen, setIsOpen] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [code, setCode] = useState('')
  const [name, setName] = useState('')
  const [errorMessage, setErrorMessage] = useState('')

  const { data: groups = [], isLoading } = useQuery({
    ...listGroupsOptions({ query: { keyword: keyword || undefined } }),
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
          <div className="flex items-center gap-2">
            <InputGroup className="w-80">
              <InputGroupAddon>
                <Search data-icon="inline-start" />
              </InputGroupAddon>
              <InputGroupInput
                placeholder="Cari..."
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
              />
            </InputGroup>
            <DataTableColumnPicker tableId="groups" columns={columns} />
          </div>
          <div className="flex items-center gap-2">
            {canManage && (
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
                <Table>
                  <TableHeader>
                    <TableRow>
                      {dataColumns.map((column, i) => (
                        <TableHead
                          key={column.key}
                          className={cn(
                            i === 0 && 'w-12 pl-(--card-spacing)',
                            i === dataColumns.length - 1 &&
                              !canManage &&
                              'pr-(--card-spacing)',
                          )}
                        >
                          {column.label}
                        </TableHead>
                      ))}
                      {canManage && isVisible('aksi') && (
                        <TableHead className="w-14 pr-(--card-spacing)">
                          Aksi
                        </TableHead>
                      )}
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {groups.map((g, idx) => (
                      <TableRow key={g.id}>
                        {isVisible('no') && (
                          <TableCell className="w-12 pl-(--card-spacing)">
                            {idx + 1}
                          </TableCell>
                        )}
                        {isVisible('code') && <TableCell>{g.code}</TableCell>}
                        {isVisible('name') && (
                          <TableCell
                            className={cn(!canManage && 'pr-(--card-spacing)')}
                          >
                            {g.name}
                          </TableCell>
                        )}
                        {canManage && isVisible('aksi') && (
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
                <FieldLabel htmlFor="group-code">
                  Kode{" "}
                  <span className="text-xs font-normal text-muted-foreground">
                    (opsional)
                  </span>
                </FieldLabel>
                <Input
                  id="group-code"
                  value={code}
                  onChange={(e) => setCode(e.target.value)}
                  placeholder="Otomatis jika kosong"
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
