import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  listAhspsOptions,
  deleteAhspMutation,
} from '@/api/@tanstack/react-query.gen'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Button } from '@/components/ui/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Empty, EmptyHeader, EmptyTitle, EmptyDescription } from '@/components/ui/empty'
import { cn, formatRupiah } from '@/lib/utils'
import { useAuth } from '@/lib/auth'
import { EllipsisVertical, Pencil, Plus, Search, Trash2 } from 'lucide-react'

export const Route = createFileRoute('/ahsp/')({
  component: AhspPage,
  validateSearch: (search: Record<string, unknown>): { q?: string } => ({
    q: (search.q as string) || undefined,
  }),
})

const columnLabels = [
  'No',
  'Kode',
  'Item Pekerjaan',
  'Satuan',
  'Harga Satuan',
  'Catatan',
] as const

const columnWidths = [
  'w-12',
  'w-32',
  'w-64',
  'w-24',
  'w-32',
  'w-48',
] as const

function AhspPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const { q } = Route.useSearch()
  const { isAdmin, user, openLoginModal } = useAuth()

  const { data: ahsps = [], isLoading } = useQuery({
    ...listAhspsOptions({ query: { q: q || undefined } }),
  })

  const deleteMut = useMutation(deleteAhspMutation())

  const handleOpenAdd = () => {
    if (!user) {
      openLoginModal()
      return
    }
    navigate({ to: '/ahsp/new' })
  }

  const handleDelete = async (id: string, code: string) => {
    if (!confirm(`Hapus AHSP ${code}?`)) return
    try {
      await deleteMut.mutateAsync({ path: { id } })
      await queryClient.invalidateQueries()
    } catch (err: any) {
      alert(err?.message || 'Gagal menghapus AHSP.')
    }
  }

  return (
    <div className="flex flex-col gap-6 min-w-0">
      <div className="flex flex-col gap-4">
        <div className="flex flex-col gap-2">
          <h1 className="text-2xl font-bold tracking-tight text-foreground">
            AHSP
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
                value={q || ''}
                onChange={(e) =>
                  navigate({
                    search: ((prev: any) => ({
                      ...prev,
                      q: e.target.value || undefined,
                    })) as any,
                    replace: true,
                  })
                }
              />
            </InputGroup>
          </div>
          <div className="flex items-center gap-2">
            <Button onClick={handleOpenAdd}>
              <Plus data-icon="inline-start" />
              AHSP
            </Button>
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
      ) : ahsps.length === 0 ? (
        <Card>
          <CardContent>
            <Empty>
              <EmptyHeader>
                <EmptyTitle>Belum ada data AHSP</EmptyTitle>
                <EmptyDescription>
                  {q ? `Tidak ada AHSP yang cocok dengan "${q}".` : 'Mulai menyusun analisa harga satuan pekerjaan baru.'}
                </EmptyDescription>
              </EmptyHeader>
            </Empty>
          </CardContent>
        </Card>
      ) : (
        <Card className="min-w-full gap-0 py-0">
          <CardContent className="px-0">
            <div className="overflow-x-auto">
              <div className="min-w-full w-max">
                <Table>
                  <TableHeader>
                    <TableRow>
                      {columnLabels.map((label, i) => (
                        <TableHead
                          key={label}
                          className={cn(
                            columnWidths[i],
                            i === 0 && 'pl-(--card-spacing)',
                            i === 4 && 'text-right',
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
                    {ahsps.map((a, idx) => (
                      <TableRow
                        key={a.id}
                        tabIndex={0}
                        onClick={() => navigate({ to: '/ahsp/$id', params: { id: a.id } })}
                        onKeyDown={(e) => {
                          if (e.key === 'Enter') {
                            navigate({ to: '/ahsp/$id', params: { id: a.id } })
                          }
                        }}
                      >
                        <TableCell className="w-12 pl-(--card-spacing)">{idx + 1}</TableCell>
                        <TableCell>{a.code}</TableCell>
                        <TableCell>{a.work_item}</TableCell>
                        <TableCell>{a.unit}</TableCell>
                        <TableCell className="text-right">
                          {formatRupiah(a.unit_price_of_work)}
                        </TableCell>
                        <TableCell className={cn(!isAdmin && 'pr-(--card-spacing)')}>
                          {a.note || '-'}
                        </TableCell>
                        {isAdmin && (
                          <TableCell
                            className="w-14 pr-(--card-spacing)"
                            onClick={(e) => e.stopPropagation()}
                            onKeyDown={(e) => e.stopPropagation()}
                          >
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
                                  <DropdownMenuItem
                                    onClick={() =>
                                      navigate({
                                        to: '/ahsp/$id/edit',
                                        params: { id: a.id },
                                      })
                                    }
                                  >
                                    <Pencil />
                                    <span>Ubah</span>
                                  </DropdownMenuItem>
                                  <DropdownMenuItem
                                    variant="destructive"
                                    onClick={() => handleDelete(a.id, a.code)}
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
    </div>
  )
}
