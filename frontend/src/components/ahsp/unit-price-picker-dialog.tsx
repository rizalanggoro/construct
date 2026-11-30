import { useState, useMemo } from 'react'
import { useQuery } from '@tanstack/react-query'
import { listUnitPricesOptions } from '@/api/@tanstack/react-query.gen'
import type { UnitPriceDto } from '@/api/types.gen'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from '@/components/ui/dialog'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Badge } from '@/components/ui/badge'
import { Empty, EmptyHeader, EmptyTitle, EmptyDescription } from '@/components/ui/empty'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { formatRupiah } from '@/lib/utils'
import { Search } from 'lucide-react'

type Category = 'LABOR' | 'MATERIALS' | 'EQUIPMENT'

const categoryMeta: Record<Category, { title: string; label: string }> = {
  LABOR: { title: 'Pilih Tenaga Kerja', label: 'Tenaga Kerja' },
  MATERIALS: { title: 'Pilih Bahan', label: 'Bahan Material' },
  EQUIPMENT: { title: 'Pilih Peralatan', label: 'Peralatan' },
}

type Props = {
  open: boolean
  onOpenChange: (open: boolean) => void
  category: Category
  existingUnitPriceIds?: string[]
  onSelectItems: (items: UnitPriceDto[]) => void
}

export function UnitPricePickerDialog({
  open,
  onOpenChange,
  category,
  existingUnitPriceIds = [],
  onSelectItems,
}: Props) {
  const [search, setSearch] = useState('')
  const [selectedIds, setSelectedIds] = useState<string[]>([])

  const { data, isLoading } = useQuery({
    ...listUnitPricesOptions({
      query: { category, q: search.trim() || undefined },
    }),
    enabled: open,
  })
  const allUnitPrices = data?.data ?? []

  const meta = categoryMeta[category] || {
    title: 'Pilih Harga Satuan',
    label: 'Item',
  }

  const availablePrices = useMemo(
    () => allUnitPrices.filter((p) => !existingUnitPriceIds.includes(p.id)),
    [allUnitPrices, existingUnitPriceIds]
  )

  const isAllSelected =
    availablePrices.length > 0 &&
    availablePrices.every((p) => selectedIds.includes(p.id))

  const toggleSelect = (id: string) => {
    setSelectedIds((prev) =>
      prev.includes(id) ? prev.filter((it) => it !== id) : [...prev, id]
    )
  }

  const toggleSelectAll = () => {
    if (isAllSelected) {
      setSelectedIds([])
    } else {
      setSelectedIds(availablePrices.map((p) => p.id))
    }
  }

  const handleConfirm = () => {
    const selected = allUnitPrices.filter((p) => selectedIds.includes(p.id))
    if (selected.length > 0) {
      onSelectItems(selected)
      setSelectedIds([])
      onOpenChange(false)
    }
  }

  const handleOpenChange = (nextOpen: boolean) => {
    if (!nextOpen) {
      setSelectedIds([])
      setSearch('')
    }
    onOpenChange(nextOpen)
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{meta.title}</DialogTitle>
          <DialogDescription>
            Pilih item dari Master Harga Satuan (HSD) untuk dimasukkan ke rincian AHSP.
          </DialogDescription>
        </DialogHeader>

        <InputGroup>
          <InputGroupAddon>
            <Search data-icon="inline-start" />
          </InputGroupAddon>
          <InputGroupInput
            placeholder={`Cari kode atau nama ${meta.label.toLowerCase()}...`}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </InputGroup>

        <div className="rounded-md border max-h-80 overflow-y-auto">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>
                  <Checkbox
                    checked={isAllSelected}
                    onCheckedChange={toggleSelectAll}
                    disabled={availablePrices.length === 0}
                    aria-label="Pilih semua"
                  />
                </TableHead>
                <TableHead>Kode</TableHead>
                <TableHead>Uraian Pekerjaan / Item</TableHead>
                <TableHead>Satuan</TableHead>
                <TableHead>Harga Satuan</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {isLoading ? (
                <TableRow>
                  <TableCell colSpan={5}>
                    Memuat data master harga...
                  </TableCell>
                </TableRow>
              ) : allUnitPrices.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={5}>
                    <Empty>
                      <EmptyHeader>
                        <EmptyTitle>Tidak ada item</EmptyTitle>
                        <EmptyDescription>
                          {search
                            ? `Tidak ada ${meta.label.toLowerCase()} yang cocok dengan "${search}".`
                            : `Belum ada data master ${meta.label.toLowerCase()}.`}
                        </EmptyDescription>
                      </EmptyHeader>
                    </Empty>
                  </TableCell>
                </TableRow>
              ) : (
                allUnitPrices.map((p) => {
                  const isAlreadyInAhsp = existingUnitPriceIds.includes(p.id)
                  const isChecked = selectedIds.includes(p.id)

                  return (
                    <TableRow
                      key={p.id}
                      onClick={() => {
                        if (!isAlreadyInAhsp) toggleSelect(p.id)
                      }}
                    >
                      <TableCell
                        onClick={(e) => e.stopPropagation()}
                      >
                        <Checkbox
                          checked={isChecked || isAlreadyInAhsp}
                          disabled={isAlreadyInAhsp}
                          onCheckedChange={() => toggleSelect(p.id)}
                          aria-label={`Pilih ${p.work_item}`}
                        />
                      </TableCell>
                      <TableCell>
                        {p.code}
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center gap-2">
                          <span>{p.work_item}</span>
                          {isAlreadyInAhsp && (
                            <Badge variant="secondary">
                              Sudah ada
                            </Badge>
                          )}
                        </div>
                      </TableCell>
                      <TableCell>
                        {p.unit}
                      </TableCell>
                      <TableCell>
                        {formatRupiah(p.unit_price)}
                      </TableCell>
                    </TableRow>
                  )
                })
              )}
            </TableBody>
          </Table>
        </div>

        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            onClick={() => handleOpenChange(false)}
          >
            Batal
          </Button>
          <Button
            type="button"
            disabled={selectedIds.length === 0}
            onClick={handleConfirm}
          >
            Tambahkan ({selectedIds.length})
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
