import { createVolumeMutation, listGroupsOptions } from '@/api/@tanstack/react-query.gen'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Separator } from '@/components/ui/separator'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { formatDecimal } from '@/lib/utils'
import {
  FORMULA_CONFIGS,
  computeVolume,
  detectFormula,
  type FormulaType,
} from '@/lib/volume'
import { useActiveProject } from '@/stores'
import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Save } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { Controller, useForm } from 'react-hook-form'
import { z } from 'zod'

const volumeFormSchema = z.object({
  group: z.string().min(1, 'Pilih grup pekerjaan'),
  workItem: z.string().min(1, 'Nama pekerjaan wajib diisi'),
  unit: z.string().min(1, 'Satuan wajib diisi'),
  formula: z.enum([
    'box',
    'cylinder',
    'area_pl',
    'area_pt',
    'area_lt',
    'area_circle',
    'linear_p',
    'linear_t',
    'weight_rebar',
    'unit_only',
    'custom',
  ]),
  plannedVolume: z.string(),
  date: z.string(),
  length: z.string(),
  width: z.string(),
  height: z.string(),
  unitWeight: z.string().min(1, 'Satuan / pengali wajib diisi'),
  description: z.string(),
})

type VolumeFormValues = z.infer<typeof volumeFormSchema>

const defaults = (): VolumeFormValues => ({
  group: '',
  workItem: '',
  unit: '',
  formula: 'box',
  plannedVolume: '0',
  date: new Date().toISOString().slice(0, 10),
  length: '',
  width: '',
  height: '',
  unitWeight: '1',
  description: '',
})

export interface UpsertVolumeDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function UpsertVolumeDialog({ open, onOpenChange }: UpsertVolumeDialogProps) {
  const queryClient = useQueryClient()
  const activeProjectId = useActiveProject()?.id || ''
  const [showScrollHint, setShowScrollHint] = useState(true)
  const [showTopHint, setShowTopHint] = useState(false)

  const { data: groups = [] } = useQuery({
    ...listGroupsOptions(),
    enabled: open,
  })

  const {
    register,
    control,
    handleSubmit,
    watch,
    setValue,
    setError,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<VolumeFormValues>({
    resolver: zodResolver(volumeFormSchema) as any,
    defaultValues: defaults(),
  })

  useEffect(() => {
    if (open) {
      reset(defaults())
      setShowScrollHint(true)
      setShowTopHint(false)
    }
  }, [open, reset])

  const formula = watch('formula')
  const unit = watch('unit')
  const length = watch('length')
  const width = watch('width')
  const height = watch('height')
  const unitWeight = watch('unitWeight')
  const plannedVolume = watch('plannedVolume')

  const formulaSelectItems = useMemo(
    () =>
      Object.values(FORMULA_CONFIGS).map((cfg) => ({
        value: cfg.id,
        label: cfg.label,
      })),
    []
  )
  const groupItems = groups.map((g) => ({
    value: g.code,
    label: `${g.code} — ${g.name}`,
  }))

  const createMut = useMutation(createVolumeMutation())

  const handleUnitChange = (newUnit: string) => {
    setValue('unit', newUnit)
    if (newUnit.trim()) setValue('formula', detectFormula(newUnit))
  }

  const currentFormulaConfig = FORMULA_CONFIGS[formula] || FORMULA_CONFIGS.box

  const preview = useMemo(
    () => computeVolume(formula, length, width, height, unitWeight, plannedVolume),
    [formula, length, width, height, unitWeight, plannedVolume]
  )

  const onSubmit = async (values: VolumeFormValues) => {
    if (!activeProjectId) {
      setError('root', { message: 'Pilih proyek aktif terlebih dahulu.' })
      return
    }

    try {
      await createMut.mutateAsync({
        path: { id: activeProjectId },
        body: {
          group: values.group || undefined,
          work_item: values.workItem.trim(),
          unit: values.unit.trim(),
          planned_volume: values.plannedVolume || '0',
          date: values.date || undefined,
          length: currentFormulaConfig.fields.length ? values.length || undefined : undefined,
          width: currentFormulaConfig.fields.width ? values.width || undefined : undefined,
          height: currentFormulaConfig.fields.height ? values.height || undefined : undefined,
          formula: values.formula,
          quantity: preview.qty.toFixed(4),
          unit_weight: values.unitWeight || '1',
          description: values.description.trim(),
        },
      })
      await queryClient.invalidateQueries()
      onOpenChange(false)
    } catch (err: any) {
      setError('root', {
        message: err?.message || 'Gagal menyimpan data volume take-off.',
      })
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Tambah Volume Take-off</DialogTitle>
          <DialogDescription>
            Isi detail pekerjaan dan metode pengukuran proyek aktif.
          </DialogDescription>
        </DialogHeader>

        {errors.root?.message && (
          <Alert variant="destructive">
            <AlertDescription>{errors.root.message}</AlertDescription>
          </Alert>
        )}

        <div className="relative">
          {showTopHint && (
            <div className="pointer-events-none absolute inset-x-0 top-0 z-10 h-8 bg-linear-to-b from-popover to-transparent" />
          )}
          <div
            className="max-h-[60vh] overflow-y-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
            onScroll={(e) => {
              const el = e.currentTarget
              setShowScrollHint(
                el.scrollHeight - el.scrollTop - el.clientHeight > 8,
              )
              setShowTopHint(el.scrollTop > 8)
            }}
          >
          <form id="volume-form" onSubmit={handleSubmit(onSubmit)}>
          <div className="flex flex-col gap-4">
          <FieldGroup>
            <Field data-invalid={!!errors.group}>
              <FieldLabel htmlFor="volume-group">Grup Pekerjaan</FieldLabel>
              <Controller
                name="group"
                control={control}
                render={({ field }) => (
                  <Select
                    items={groupItems}
                    value={field.value}
                    onValueChange={(val) => { if (val) field.onChange(val) }}
                  >
                    <SelectTrigger id="volume-group">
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
                )}
              />
              {errors.group && <FieldError>{errors.group.message}</FieldError>}
            </Field>

            <Field data-invalid={!!errors.workItem}>
              <FieldLabel htmlFor="volume-workitem">Nama Pekerjaan</FieldLabel>
              <Input
                id="volume-workitem"
                {...register('workItem')}
                placeholder="Contoh: Pengecoran Bore Pile D40 cm..."
                aria-invalid={!!errors.workItem}
              />
              {errors.workItem && <FieldError>{errors.workItem.message}</FieldError>}
            </Field>

            <Field data-invalid={!!errors.unit}>
              <FieldLabel htmlFor="volume-unit">Satuan</FieldLabel>
              <Input
                id="volume-unit"
                value={unit}
                onChange={(e) => handleUnitChange(e.target.value)}
                placeholder="m3, m2, m', kg, lot..."
                aria-invalid={!!errors.unit}
              />
              {errors.unit && <FieldError>{errors.unit.message}</FieldError>}
            </Field>

            <Field>
              <FieldLabel htmlFor="volume-planned">
                Target Volume (Volume Rencana)
              </FieldLabel>
              <Input
                id="volume-planned"
                type="number"
                step="0.0001"
                {...register('plannedVolume')}
              />
            </Field>

            <Field>
              <FieldLabel htmlFor="volume-date">Tanggal Pengukuran</FieldLabel>
              <Input id="volume-date" type="date" {...register('date')} />
            </Field>
          </FieldGroup>

          <Separator />

          <Field data-invalid={!!errors.formula}>
            <div className="flex items-center justify-between gap-4">
              <FieldLabel htmlFor="volume-formula">
                Pilihan Rumus Perhitungan
              </FieldLabel>
              <Badge variant="outline">
                Kategori: {currentFormulaConfig.category}
              </Badge>
            </div>
            <Controller
              name="formula"
              control={control}
              render={({ field }) => (
                <Select
                  items={formulaSelectItems}
                  value={field.value}
                  onValueChange={(val) => {
                    if (val) field.onChange(val as FormulaType)
                  }}
                >
                  <SelectTrigger id="volume-formula">
                    <SelectValue placeholder="Pilih Rumus" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      {formulaSelectItems.map((cfg) => (
                        <SelectItem key={cfg.value} value={cfg.value}>
                          {cfg.label}
                        </SelectItem>
                      ))}
                    </SelectGroup>
                  </SelectContent>
                </Select>
              )}
            />
            <p className="text-xs text-muted-foreground">
              {currentFormulaConfig.description}
            </p>
          </Field>

          <div className="flex flex-col gap-4 rounded-lg border bg-muted/20 p-4">
            {currentFormulaConfig.fields.length && (
              <Field>
                <FieldLabel htmlFor="volume-l">
                  {currentFormulaConfig.fields.length}
                </FieldLabel>
                <Input
                  id="volume-l"
                  type="number"
                  step="0.0001"
                  {...register('length')}
                  placeholder="0.0000"
                />
              </Field>
            )}
            {currentFormulaConfig.fields.width && (
              <Field>
                <FieldLabel htmlFor="volume-w">
                  {currentFormulaConfig.fields.width}
                </FieldLabel>
                <Input
                  id="volume-w"
                  type="number"
                  step="0.0001"
                  {...register('width')}
                  placeholder="0.0000"
                />
              </Field>
            )}
            {currentFormulaConfig.fields.height && (
              <Field>
                <FieldLabel htmlFor="volume-h">
                  {currentFormulaConfig.fields.height}
                </FieldLabel>
                <Input
                  id="volume-h"
                  type="number"
                  step="0.0001"
                  {...register('height')}
                  placeholder="0.0000"
                />
              </Field>
            )}
            <Field data-invalid={!!errors.unitWeight}>
              <FieldLabel htmlFor="volume-uw">
                {currentFormulaConfig.fields.weight}
              </FieldLabel>
              <Input
                id="volume-uw"
                type="number"
                step="0.0001"
                {...register('unitWeight')}
                placeholder="1"
                aria-invalid={!!errors.unitWeight}
              />
              {errors.unitWeight && <FieldError>{errors.unitWeight.message}</FieldError>}
            </Field>
          </div>

          <Field>
            <FieldLabel htmlFor="volume-desc">
              Keterangan / Catatan Lokasi Pengukuran
            </FieldLabel>
            <Textarea
              id="volume-desc"
              {...register('description')}
              placeholder="Contoh: Titik Bore Pile P-01 s/d P-12 Sisi Timur Bak IPAL..."
            />
          </Field>
          </div>
        </form>

          <div className="flex items-center justify-between gap-4 rounded-md border bg-muted/50 px-3 py-2 text-xs">
            <span className="text-muted-foreground">{preview.expression || '-'}</span>
            <span className="font-mono font-semibold text-foreground">
              {formatDecimal(preview.totalQty)} {unit || ''}
            </span>
          </div>
          {showScrollHint && (
            <div className="pointer-events-none absolute inset-x-0 bottom-0 h-8 bg-linear-to-t from-popover to-transparent" />
          )}
        </div>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Batal
          </Button>
          <Button
            type="submit"
            form="volume-form"
            disabled={isSubmitting || createMut.isPending}
          >
            <Save data-icon="inline-start" />
            {isSubmitting || createMut.isPending ? 'Menyimpan...' : 'Simpan'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
