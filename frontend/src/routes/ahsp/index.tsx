import { listAhspsOptions } from '@/api/@tanstack/react-query.gen'
import type { AhspDto } from '@/api/types.gen'
import { DeleteAhspDialog } from '@/components/ahsp'
import { DataTableColumnPicker } from '@/components/data-table'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Empty, EmptyHeader, EmptyTitle, EmptyDescription } from '@/components/ui/empty'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationLink,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { cn, formatRupiah } from '@/lib/utils'
import { useAuth, useVisibleColumns } from '@/stores'
import { useQuery } from '@tanstack/react-query'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { EllipsisVertical, Pencil, Plus, Search, Trash2 } from 'lucide-react'
import { Fragment, useState } from 'react'
import { z } from 'zod'

const ahspSearchSchema = z.object({
  keyword: z.string().optional(),
  page: z.coerce.number().int().min(1).default(1),
})

export const Route = createFileRoute('/ahsp/')({
  component: AhspPage,
  validateSearch: ahspSearchSchema,
})

function AhspPage() {
  const navigate = useNavigate()
  const { keyword, page } = Route.useSearch()
  const { canManage, user, openLoginModal } = useAuth()
  const columns = [
    { key: 'no', label: 'No' },
    { key: 'code', label: 'Kode' },
    { key: 'work_item', label: 'Item Pekerjaan' },
    { key: 'unit', label: 'Satuan' },
    { key: 'unit_price', label: 'Harga Satuan' },
    ...(canManage ? [{ key: 'aksi', label: 'Aksi' }] : []),
  ]
  const { isVisible } = useVisibleColumns(
    'ahsp',
    columns.map((column) => column.key),
  )

  const [deletingAhsp, setDeletingAhsp] = useState<AhspDto | null>(null)

  const { data, isLoading } = useQuery({
    ...listAhspsOptions({
      query: { keyword: keyword || undefined, page, page_size: 25 },
    }),
  })

  const ahsps = data?.data ?? []
  const pageSize = data?.page_size ?? 25
  const totalPages = Math.max(1, Math.ceil((data?.total ?? 0) / pageSize))
  const visiblePages = Array.from({ length: totalPages }, (_, i) => i + 1).filter(
    (value) =>
      totalPages <= 7 ||
      value === 1 ||
      value === totalPages ||
      Math.abs(value - page) <= 1,
  )

  const goToPage = (nextPage: number) => {
    navigate({
      search: ((prev: any) => ({ ...prev, page: nextPage })) as any,
      replace: true,
    })
  }

  const handleOpenAdd = () => {
    if (!user) {
      openLoginModal()
      return
    }
    navigate({ to: '/ahsp/new' })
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
                value={keyword || ''}
                onChange={(e) =>
                  navigate({
                    search: ((prev: any) => ({
                      ...prev,
                      keyword: e.target.value || undefined,
                      page: 1,
                    })) as any,
                    replace: true,
                  })
                }
              />
            </InputGroup>
            <DataTableColumnPicker tableId="ahsp" columns={columns} />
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
                  {keyword ? `Tidak ada AHSP yang cocok dengan "${keyword}".` : 'Mulai menyusun analisa harga satuan pekerjaan baru.'}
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
                      {isVisible('no') && (
                        <TableHead className="w-12 pl-(--card-spacing)">
                          No
                        </TableHead>
                      )}
                      {isVisible('code') && <TableHead>Kode</TableHead>}
                      {isVisible('work_item') && (
                        <TableHead>Item Pekerjaan</TableHead>
                      )}
                      {isVisible('unit') && <TableHead>Satuan</TableHead>}
                      {isVisible('unit_price') && (
                        <TableHead
                          className={cn(
                            'text-right',
                            !canManage && 'pr-(--card-spacing)',
                          )}
                        >
                          Harga Satuan
                        </TableHead>
                      )}
                      {canManage && isVisible('aksi') && (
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
                        onClick={() =>
                          navigate({ to: '/ahsp/$id', params: { id: a.id } })
                        }
                        onKeyDown={(e) => {
                          if (e.key === 'Enter') {
                            navigate({ to: '/ahsp/$id', params: { id: a.id } })
                          }
                        }}
                      >
                        {isVisible('no') && (
                          <TableCell className="w-12 pl-(--card-spacing)">
                            {(page - 1) * pageSize + idx + 1}
                          </TableCell>
                        )}
                        {isVisible('code') && <TableCell>{a.code}</TableCell>}
                        {isVisible('work_item') && (
                          <TableCell>{a.work_item}</TableCell>
                        )}
                        {isVisible('unit') && <TableCell>{a.unit}</TableCell>}
                        {isVisible('unit_price') && (
                          <TableCell
                            className={cn(
                              'text-right',
                              !canManage && 'pr-(--card-spacing)',
                            )}
                          >
                            {formatRupiah(a.unit_price_of_work)}
                          </TableCell>
                        )}
                        {canManage && isVisible('aksi') && (
                          <TableCell
                            className="w-14 pr-(--card-spacing)"
                            onClick={(e) => e.stopPropagation()}
                            onKeyDown={(e) => e.stopPropagation()}
                          >
                            <DropdownMenu>
                              <DropdownMenuTrigger
                                render={<Button variant="ghost" size="icon" />}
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
                                    onClick={() => setDeletingAhsp(a)}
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

      <Pagination className="justify-end">
        <PaginationContent>
          <PaginationItem>
            <PaginationPrevious
              href="#"
              aria-disabled={page <= 1}
              className={page <= 1 ? 'pointer-events-none opacity-50' : undefined}
              onClick={(e) => {
                e.preventDefault()
                goToPage(Math.max(1, page - 1))
              }}
            />
          </PaginationItem>
          {visiblePages.map((value, idx) => (
            <Fragment key={value}>
              {idx > 0 && value - visiblePages[idx - 1] > 1 && (
                <PaginationItem>
                  <PaginationEllipsis />
                </PaginationItem>
              )}
              <PaginationItem>
                <PaginationLink
                  href="#"
                  isActive={value === page}
                  onClick={(e) => {
                    e.preventDefault()
                    goToPage(value)
                  }}
                >
                  {value}
                </PaginationLink>
              </PaginationItem>
            </Fragment>
          ))}
          <PaginationItem>
            <PaginationNext
              href="#"
              aria-disabled={page >= totalPages}
              className={
                page >= totalPages ? 'pointer-events-none opacity-50' : undefined
              }
              onClick={(e) => {
                e.preventDefault()
                goToPage(Math.min(totalPages, page + 1))
              }}
            />
          </PaginationItem>
        </PaginationContent>
      </Pagination>

      <DeleteAhspDialog
        ahsp={deletingAhsp}
        open={Boolean(deletingAhsp)}
        onOpenChange={(open) => {
          if (!open) setDeletingAhsp(null)
        }}
      />
    </div>
  )
}
