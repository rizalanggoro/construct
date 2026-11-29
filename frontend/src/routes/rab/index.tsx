import { Fragment, useState } from 'react'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  listProjectsOptions,
  listGroupsOptions,
  getProjectRabOptions,
  createRabItemMutation,
  updateRabItemMutation,
  deleteRabItemMutation,
  getProjectBoqOptions,
  listAhspsOptions,
} from '@/api/@tanstack/react-query.gen'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow, TableFooter } from '@/components/ui/table'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter, DialogDescription } from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Input } from '@/components/ui/input'
import { FieldGroup, Field, FieldLabel } from '@/components/ui/field'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Empty, EmptyHeader, EmptyTitle, EmptyDescription } from '@/components/ui/empty'
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuPortal,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { cn, formatRupiah, formatDecimal } from '@/lib/utils'
import { useAuth } from '@/lib/auth'
import { AlertCircle, Download, EllipsisVertical, Plus, Search, Tags, Trash2 } from 'lucide-react'

export const Route = createFileRoute('/rab/')({
  component: RabPage,
  validateSearch: (search: Record<string, unknown>): { projectId?: string; q?: string } => ({
    projectId: (search.projectId as string) || undefined,
    q: (search.q as string) || undefined,
  }),
})

const columnLabels = [
  'No',
  'Item Pekerjaan',
  'Volume',
  'Satuan',
  'Harga Satuan',
  'Total Biaya',
] as const

const columnWidths = [
  'w-12',
  'w-auto',
  'w-24',
  'w-20',
  'w-32',
  'w-32',
] as const

function RabPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const { projectId, q } = Route.useSearch()
  const { isAdmin, user, openLoginModal } = useAuth()

  const [isAddOpen, setIsAddOpen] = useState(false)
  const [errorMessage, setErrorMessage] = useState('')

  // Form state
  const [selectedBoqId, setSelectedBoqId] = useState('')
  const [group, setGroup] = useState('')
  const [workItem, setWorkItem] = useState('')
  const [unit, setUnit] = useState('')
  const [volume, setVolume] = useState('0')
  const [unitPrice, setUnitPrice] = useState('0')

  // Fetch projects
  const { data: projectsData } = useQuery({
    ...listProjectsOptions({ query: { page_size: 100 } }),
  })
  const projects = projectsData?.data ?? []

  const { data: groups = [] } = useQuery({
    ...listGroupsOptions(),
  })
  const projectItems = projects.map((p) => ({
    value: p.id,
    label: `${p.name} ${p.section ? `(${p.section})` : ''}`,
  }))
  const activeProjectId = projectId || (projects.length > 0 ? projects[0].id : '')

  // Fetch RAB items & total
  const { data: rabData, isLoading } = useQuery({
    ...getProjectRabOptions({
      path: { id: activeProjectId },
      query: { q: q || undefined },
    }),
    enabled: !!activeProjectId,
  })

  // Fetch BOQ items for project to populate Add options
  const { data: boqItems = [] } = useQuery({
    ...getProjectBoqOptions({ path: { id: activeProjectId } }),
    enabled: isAddOpen && !!activeProjectId,
  })

  // Fetch AHSPs for price lookups
  const { data: ahsps = [] } = useQuery({
    ...listAhspsOptions({}),
    enabled: isAddOpen,
  })

  const createMut = useMutation(createRabItemMutation())
  const updateMut = useMutation(updateRabItemMutation())
  const deleteMut = useMutation(deleteRabItemMutation())

  const handleOpenAdd = () => {
    if (!user) {
      openLoginModal()
      return
    }
    if (!activeProjectId) {
      alert('Pilih proyek terlebih dahulu.')
      return
    }
    setSelectedBoqId('')
    setGroup('')
    setWorkItem('')
    setUnit('')
    setVolume('1')
    setUnitPrice('0')
    setErrorMessage('')
    setIsAddOpen(true)
  }

  const handleSelectBoqItem = (boqId: string) => {
    setSelectedBoqId(boqId)
    const boq = boqItems.find((b) => b.id === boqId)
    if (boq) {
      setGroup(boq.group || '')
      setWorkItem(boq.work_item)
      setUnit(boq.unit)
      setVolume(boq.planned_volume)

      if (boq.ahsp_id) {
        const ahsp = ahsps.find((a) => a.id === boq.ahsp_id)
        if (ahsp) {
          setUnitPrice(ahsp.unit_price_of_work)
        }
      }
    }
  }

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault()
    setErrorMessage('')
    if (!workItem.trim() || !unit.trim()) {
      setErrorMessage('Nama item pekerjaan dan unit wajib diisi.')
      return
    }

    try {
      await createMut.mutateAsync({
        path: { id: activeProjectId },
        body: {
          boq_item_id: selectedBoqId || undefined,
          group: group || undefined,
          work_item: workItem.trim(),
          unit: unit.trim(),
          volume: volume || '0',
          unit_price: unitPrice.replace(/\D/g, '') || '0',
        },
      })
      await queryClient.invalidateQueries()
      setIsAddOpen(false)
    } catch (err: any) {
      setErrorMessage(err?.message || 'Gagal menambahkan baris RAB.')
    }
  }

  const handleDelete = async (id: string) => {
    if (!confirm('Hapus baris RAB ini?')) return
    try {
      await deleteMut.mutateAsync({ path: { id } })
      await queryClient.invalidateQueries()
    } catch (err: any) {
      alert(err?.message || 'Gagal menghapus baris RAB.')
    }
  }

  const handleUpdateGroup = async (id: string, nextGroup: string) => {
    try {
      await updateMut.mutateAsync({ path: { id }, body: { group: nextGroup } })
      await queryClient.invalidateQueries()
    } catch (err: any) {
      alert(err?.message || 'Gagal mengubah grup RAB.')
    }
  }

  const items = rabData?.items ?? []
  const hasZeroPrice = items.some((it) => it.unit_price === '0')

  const groupedItems = items.reduce<Record<string, typeof items>>((acc, item) => {
    const key = item.group || '-'
    if (!acc[key]) acc[key] = []
    acc[key].push(item)
    return acc
  }, {})
  const groupKeys = Object.keys(groupedItems)
  const groupItems = groups.map((g) => ({ value: g.code, label: `${g.code} — ${g.name}` }))
  const groupLabel = (key: string) =>
    groupItems.find((g) => g.value === key)?.label || key

  return (
    <div className="flex flex-col gap-6 min-w-0">
      <div className="flex flex-col gap-4">
        <div className="flex flex-col gap-2">
          <h1 className="text-2xl font-bold tracking-tight text-foreground">
            RAB (Rencana Anggaran Biaya)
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
              Item RAB
            </Button>
          </div>
        </div>
      </div>

      {/* Project Selector Bar */}
      <div className="flex flex-wrap items-center justify-between gap-4 rounded-lg border bg-card p-3">
        <div className="flex items-center gap-3">
          <span className="text-sm font-medium text-muted-foreground whitespace-nowrap">Proyek:</span>
          <div className="w-80">
            <Select
              items={projectItems}
              value={activeProjectId}
              onValueChange={(val) => {
                if (val) {
                  navigate({
                    search: ((prev: any) => ({ ...prev, projectId: val })) as any,
                    replace: true,
                  })
                }
              }}
            >
              <SelectTrigger>
                <SelectValue placeholder="Pilih Proyek..." />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  {projectItems.map((p) => (
                    <SelectItem key={p.value} value={p.value}>
                      {p.label}
                    </SelectItem>
                  ))}
                </SelectGroup>
              </SelectContent>
            </Select>
          </div>
        </div>

        {activeProjectId && (
          <div className="flex items-center gap-2">
            <Button
              size="sm"
              variant="outline"
              render={<a href={`/api/v1/projects/${activeProjectId}/exports/rab.xlsx`} download />}
              nativeButton={false}
            >
              <Download data-icon="inline-start" />
              Excel
            </Button>
            <Button
              size="sm"
              variant="outline"
              render={<a href={`/api/v1/projects/${activeProjectId}/exports/rab.pdf`} target="_blank" rel="noreferrer" />}
              nativeButton={false}
            >
              <Download data-icon="inline-start" />
              PDF
            </Button>
          </div>
        )}
      </div>

      {/* Warning banner using Alert */}
      {hasZeroPrice && (
        <Alert>
          <AlertCircle />
          <AlertTitle>Perhatian</AlertTitle>
          <AlertDescription>Terdapat item pekerjaan yang belum memiliki harga (Rp0).</AlertDescription>
        </Alert>
      )}

      {isLoading ? (
        <Card>
          <CardContent className="flex flex-col gap-3">
            <Skeleton className="h-5 w-48" />
            <Skeleton className="h-8 w-full" />
            <Skeleton className="h-8 w-full" />
            <Skeleton className="h-8 w-full" />
          </CardContent>
        </Card>
      ) : items.length === 0 ? (
        <Card>
          <CardContent>
            <Empty>
              <EmptyHeader>
                <EmptyTitle>Belum ada data RAB</EmptyTitle>
                <EmptyDescription>
                  {q ? `Tidak ada item yang cocok dengan "${q}".` : 'Belum ada data RAB untuk proyek ini.'}
                </EmptyDescription>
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
                    {groupKeys.flatMap((key) => {
                      const rows = groupedItems[key]
                      const subtotal = rows.reduce((sum, it) => sum + Number(it.total_cost), 0)
                      return [
                        <Fragment key={key}>
                          <TableRow>
                            <TableCell colSpan={isAdmin ? 7 : 6} className="pl-(--card-spacing)">
                              {groupLabel(key)}
                            </TableCell>
                          </TableRow>
                          {rows.map((item, idx) => (
                            <TableRow key={item.id}>
                              <TableCell className="w-12 pl-(--card-spacing)">{idx + 1}</TableCell>
                              <TableCell>{item.work_item}</TableCell>
                              <TableCell>{formatDecimal(item.volume)}</TableCell>
                              <TableCell>{item.unit}</TableCell>
                              <TableCell>
                                {item.unit_price === '0' ? (
                                  <span className="text-amber-600 text-xs font-normal">Belum ada harga</span>
                                ) : (
                                  formatRupiah(item.unit_price)
                                )}
                              </TableCell>
                              <TableCell className={cn(!isAdmin && 'pr-(--card-spacing)')}>
                                {formatRupiah(item.total_cost)}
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
                                        <DropdownMenuSub>
                                          <DropdownMenuSubTrigger>
                                            <Tags />
                                            <span>Ubah grup</span>
                                          </DropdownMenuSubTrigger>
                                          <DropdownMenuPortal>
                                            <DropdownMenuSubContent>
                                              <DropdownMenuGroup>
                                                <DropdownMenuRadioGroup
                                                  value={item.group || undefined}
                                                  onValueChange={(value) => {
                                                    if (value && value !== item.group) {
                                                      handleUpdateGroup(item.id, value)
                                                    }
                                                  }}
                                                >
                                                  {groupItems.map((g) => (
                                                    <DropdownMenuRadioItem
                                                      key={g.value}
                                                      value={g.value}
                                                    >
                                                      {g.label}
                                                    </DropdownMenuRadioItem>
                                                  ))}
                                                </DropdownMenuRadioGroup>
                                              </DropdownMenuGroup>
                                            </DropdownMenuSubContent>
                                          </DropdownMenuPortal>
                                        </DropdownMenuSub>
                                        <DropdownMenuItem
                                          variant="destructive"
                                          onClick={() => handleDelete(item.id)}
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
                          <TableRow>
                            <TableCell colSpan={5} className="pl-(--card-spacing)">
                              Total {groupLabel(key)}
                            </TableCell>
                            <TableCell className={cn(!isAdmin && 'pr-(--card-spacing)')}>
                              {formatRupiah(String(subtotal))}
                            </TableCell>
                            {isAdmin && <TableCell className="pr-(--card-spacing)" />}
                          </TableRow>
                        </Fragment>,
                      ]
                    })}
                  </TableBody>
                  {items.length > 0 && (
                    <TableFooter>
                      <TableRow>
                        <TableCell colSpan={5} className="pl-(--card-spacing)">
                          TOTAL BIAYA KESELURUHAN (RAB):
                        </TableCell>
                        <TableCell className={cn(!isAdmin && 'pr-(--card-spacing)')}>
                          {formatRupiah(rabData?.total_rab || '0')}
                        </TableCell>
                        {isAdmin && <TableCell className="pr-(--card-spacing)" />}
                      </TableRow>
                    </TableFooter>
                  )}
                </Table>
              </div>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Modal Add RAB Item */}
      <Dialog open={isAddOpen} onOpenChange={setIsAddOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Tambah Item RAB</DialogTitle>
            <DialogDescription>Tambahkan baris rencana anggaran biaya proyek.</DialogDescription>
          </DialogHeader>

          {errorMessage && (
            <Alert variant="destructive">
              <AlertDescription>{errorMessage}</AlertDescription>
            </Alert>
          )}

          <form onSubmit={handleCreate} className="flex flex-col gap-4">
            <FieldGroup>
              {boqItems.length > 0 && (
                <Field>
                  <FieldLabel htmlFor="rab-boq">Pilih dari BOQ (Opsional)</FieldLabel>
                  <Select
                    items={boqItems.map((b) => ({
                      value: b.id,
                      label: `${b.work_item} (${b.planned_volume} ${b.unit})`,
                    }))}
                    value={selectedBoqId}
                    onValueChange={(val) => {
                      if (val) handleSelectBoqItem(val)
                    }}
                  >
                    <SelectTrigger id="rab-boq">
                      <SelectValue placeholder="-- Pilih Item BOQ --" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        {boqItems.map((b) => (
                          <SelectItem key={b.id} value={b.id}>
                            {b.work_item} ({b.planned_volume} {b.unit})
                          </SelectItem>
                        ))}
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                </Field>
              )}

              <Field>
                <FieldLabel htmlFor="rab-group">Grup Pekerjaan</FieldLabel>
                <Select
                  items={groupItems}
                  value={group}
                  onValueChange={(val) => { if (val) setGroup(val) }}
                >
                  <SelectTrigger id="rab-group">
                    <SelectValue placeholder="-- Pilih Grup --" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      {groupItems.map((g) => (
                        <SelectItem key={g.value} value={g.value}>
                          {g.label}
                        </SelectItem>
                      ))}
                    </SelectGroup>
                  </SelectContent>
                </Select>
              </Field>

              <Field>
                <FieldLabel htmlFor="rab-item">Item Pekerjaan</FieldLabel>
                <Input
                  id="rab-item"
                  value={workItem}
                  onChange={(e) => setWorkItem(e.target.value)}
                  placeholder="Uraian pekerjaan..."
                  required
                />
              </Field>

              <div className="grid grid-cols-2 gap-4">
                <Field>
                  <FieldLabel htmlFor="rab-unit">Satuan</FieldLabel>
                  <Input
                    id="rab-unit"
                    value={unit}
                    onChange={(e) => setUnit(e.target.value)}
                    placeholder="m3, ls, unit..."
                    required
                  />
                </Field>
                <Field>
                  <FieldLabel htmlFor="rab-vol">Volume</FieldLabel>
                  <Input
                    id="rab-vol"
                    type="number"
                    step="0.0001"
                    value={volume}
                    onChange={(e) => setVolume(e.target.value)}
                    required
                  />
                </Field>
              </div>

              <Field>
                <FieldLabel htmlFor="rab-price">Harga Satuan (Rp)</FieldLabel>
                <Input
                  id="rab-price"
                  value={unitPrice}
                  onChange={(e) => setUnitPrice(e.target.value)}
                  placeholder="Harga satuan..."
                  required
                />
              </Field>

              {/* Live Subtotal Card */}
              <Card>
                <CardContent>
                  <div className="flex items-center justify-between text-xs text-muted-foreground">
                    <span>Estimasi Total:</span>
                    <strong className="text-sm font-bold text-foreground">
                      {formatRupiah(Math.round(parseFloat(volume || '0') * parseInt(unitPrice.replace(/\D/g, '') || '0', 10)))}
                    </strong>
                  </div>
                </CardContent>
              </Card>
            </FieldGroup>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setIsAddOpen(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={createMut.isPending}>
                {createMut.isPending ? 'Menyimpan...' : 'Simpan Item'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  )
}
