import { listUnitPriceCategoriesOptions } from '@/api/@tanstack/react-query.gen'
import type { AhspDetailDto, AhspItemDto } from '@/api/types.gen'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Empty, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { formatDecimal, formatRupiah } from '@/lib/utils'
import { useQuery } from '@tanstack/react-query'

type Group = {
  key: AhspItemDto['category']
  label: string
  total: string
}

function ComponentTable({ group, items }: { group: Group; items: AhspItemDto[] }) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>{group.label}</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="rounded-md border overflow-x-auto">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-12">No</TableHead>
                <TableHead>Uraian</TableHead>
                <TableHead>Kode</TableHead>
                <TableHead>Satuan</TableHead>
                <TableHead>Koefisien</TableHead>
                <TableHead>Harga Satuan</TableHead>
                <TableHead>Jumlah Biaya</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {items.map((item, idx) => (
                <TableRow key={item.id}>
                  <TableCell className="w-12">{idx + 1}</TableCell>
                  <TableCell>{item.description}</TableCell>
                  <TableCell>{item.code || '-'}</TableCell>
                  <TableCell>{item.unit}</TableCell>
                  <TableCell>{formatDecimal(item.coefficient, 4)}</TableCell>
                  <TableCell>{formatRupiah(item.unit_price)}</TableCell>
                  <TableCell>{formatRupiah(item.cost)}</TableCell>
                </TableRow>
              ))}
              <TableRow>
                <TableCell colSpan={6}>
                  Jumlah {group.label}
                </TableCell>
                <TableCell>{formatRupiah(group.total)}</TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </CardContent>
    </Card>
  )
}

export function AhspDetail({ ahsp }: { ahsp: AhspDetailDto }) {
  const { data: categories = [] } = useQuery({
    ...listUnitPriceCategoriesOptions(),
  })

  const categoryCodes = [
    ...categories.map((category) => category.code),
    ...ahsp.items.map((item) => item.category),
  ]
  const groups: Group[] = Array.from(new Set(categoryCodes)).map((code) => {
    const items = ahsp.items.filter((item) => item.category === code)
    const total = items.reduce((sum, item) => sum + Number(item.cost || 0), 0)
    return {
      key: code,
      label:
        categories.find((category) => category.code === code)?.name ?? code,
      total: formatRupiah(String(total)),
    }
  })

  return (
    <div className="flex flex-col gap-6">
      <Card>
        <CardHeader>
          <CardTitle>{ahsp.work_item}</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid gap-4 text-sm sm:grid-cols-3">
            <div>
              <p className="text-xs text-muted-foreground">Kode</p>
              <p className="font-mono font-semibold">{ahsp.code}</p>
            </div>
            <div>
              <p className="text-xs text-muted-foreground">Satuan</p>
              <p className="font-semibold">{ahsp.unit}</p>
            </div>
            <div>
              <p className="text-xs text-muted-foreground">Catatan</p>
              <p className="text-muted-foreground">{ahsp.note || '-'}</p>
            </div>
          </div>
        </CardContent>
      </Card>

      {ahsp.items.length === 0 ? (
        <Card>
          <CardContent>
            <Empty>
              <EmptyHeader>
                <EmptyTitle>Belum ada komponen biaya</EmptyTitle>
              </EmptyHeader>
            </Empty>
          </CardContent>
        </Card>
      ) : (
        <div className="flex flex-col gap-6">
          {groups.map((group) => {
            const items = ahsp.items.filter((item) => item.category === group.key)
            if (items.length === 0) return null
            return <ComponentTable key={group.key} group={group} items={items} />
          })}
        </div>
      )}

      <div className="grid gap-4 md:grid-cols-3">
        <Card>
          <CardHeader>
            <CardTitle>Total Biaya Langsung</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-xl font-bold font-mono">{formatRupiah(ahsp.total_cost)}</p>
          </CardContent>
        </Card>
        <Card>
          <CardHeader>
            <CardTitle>
              Biaya Umum & Keuntungan ({formatDecimal(ahsp.overhead_profit_pct, 2)}%)
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-xl font-bold font-mono">
              {formatRupiah(String(Number(ahsp.unit_price_of_work) - Number(ahsp.total_cost)))}
            </p>
          </CardContent>
        </Card>
        <Card>
          <CardHeader>
            <CardTitle>Harga Satuan Pekerjaan</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-xl font-extrabold font-mono text-primary">
              {formatRupiah(ahsp.unit_price_of_work)}
            </p>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
