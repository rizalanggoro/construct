import {
  createVolumeMutation,
  listGroupsOptions,
  listVolumesOptions,
  updateVolumeMutation,
} from "@/api/@tanstack/react-query.gen";
import type { VolumeRowDto } from "@/api/types.gen";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Calendar } from "@/components/ui/calendar";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { Separator } from "@/components/ui/separator";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import { formatDecimal } from "@/lib/utils";
import {
  FORMULA_CONFIGS,
  computeVolume,
  detectFormula,
  type FormulaType,
} from "@/lib/volume";
import { useActiveProject, useVolumeDraftStore } from "@/stores";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { format, parseISO } from "date-fns";
import { id as idLocale } from "date-fns/locale";
import { ChevronDownIcon, Save } from "lucide-react";
import { useEffect, useMemo, useRef } from "react";
import { Controller, useForm, type Control } from "react-hook-form";
import { z } from "zod";

const volumeFormSchema = z.object({
  group: z.string().min(1, "Pilih grup pekerjaan"),
  workItem: z.string().min(1, "Nama pekerjaan wajib diisi"),
  unit: z.string().min(1, "Satuan wajib diisi"),
  formula: z.enum([
    "box",
    "cylinder",
    "area_pl",
    "area_pt",
    "area_lt",
    "area_circle",
    "linear_p",
    "linear_t",
    "weight_rebar",
    "unit_only",
    "custom",
  ]),
  plannedVolume: z.string(),
  date: z.string(),
  length: z.string(),
  width: z.string(),
  height: z.string(),
  unitWeight: z.string().min(1, "Satuan / pengali wajib diisi"),
  description: z.string(),
});

type VolumeFormValues = z.infer<typeof volumeFormSchema>;

const defaults = (): VolumeFormValues => ({
  group: "",
  workItem: "",
  unit: "",
  formula: "box",
  plannedVolume: "0",
  date: new Date().toISOString().slice(0, 10),
  length: "",
  width: "",
  height: "",
  unitWeight: "1",
  description: "",
});

const numberFormatter = new Intl.NumberFormat("id", {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

function formatNumberInput(value: string) {
  if (!value) return "";
  const parsed = Number(value.replace(",", "."));
  return Number.isFinite(parsed) ? numberFormatter.format(parsed) : value;
}

function parseNumberInput(value: string) {
  return value
    .replace(/\./g, "")
    .replace(",", ".")
    .replace(/[^0-9.]/g, "");
}

type NumberFieldName = "length" | "width" | "height" | "unitWeight";

function NumberField({
  control,
  name,
  id,
  label,
  invalid,
  errorMessage,
}: {
  control: Control<VolumeFormValues>;
  name: NumberFieldName;
  id: string;
  label: string;
  invalid?: boolean;
  errorMessage?: string;
}) {
  return (
    <Field data-invalid={invalid}>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <Controller
        name={name}
        control={control}
        render={({ field }) => (
          <Input
            {...field}
            id={id}
            type="text"
            inputMode="decimal"
            value={formatNumberInput(field.value)}
            onChange={(event) =>
              field.onChange(parseNumberInput(event.target.value))
            }
            placeholder="0"
            aria-invalid={invalid}
          />
        )}
      />
      {invalid && errorMessage && <FieldError>{errorMessage}</FieldError>}
    </Field>
  );
}

function fromRowValues(row: VolumeRowDto): VolumeFormValues {
  return {
    group: row.group ?? "",
    workItem: row.work_item ?? "",
    unit: row.unit ?? "",
    formula: FORMULA_CONFIGS[row.formula as FormulaType]
      ? (row.formula as FormulaType)
      : "box",
    plannedVolume: row.planned_volume ?? "0",
    date: row.date ?? "",
    length: row.length ?? "",
    width: row.width ?? "",
    height: row.height ?? "",
    unitWeight: row.unit_weight ?? "1",
    description: row.description ?? "",
  };
}

export interface VolumeFormProps {
  id?: string;
  projectId?: string;
  keyword?: string;
}

export function VolumeForm({ id, projectId, keyword }: VolumeFormProps) {
  const isEdit = Boolean(id);
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const storedProject = useActiveProject();
  const activeProjectId = projectId || storedProject?.id || "";
  const savedDraft = !isEdit ? useVolumeDraftStore.getState().draft : null;
  const skipDraftSave = useRef(false);

  const { data: groups = [] } = useQuery({
    ...listGroupsOptions(),
  });

  const { data: rows = [], isLoading: isLoadingRow } = useQuery({
    ...listVolumesOptions({
      path: { id: activeProjectId },
    }),
    enabled: isEdit && Boolean(activeProjectId),
  });
  const row = rows.find((entry) => entry.id === id);

  const form = useForm<VolumeFormValues>({
    resolver: zodResolver(volumeFormSchema) as any,
    defaultValues: savedDraft?.values ?? defaults(),
  });

  const {
    register,
    control,
    handleSubmit,
    watch,
    setValue,
    setError,
    reset,
    formState: { errors, isSubmitting },
  } = form;

  const formula = watch("formula");
  const unit = watch("unit");
  const length = watch("length");
  const width = watch("width");
  const height = watch("height");
  const unitWeight = watch("unitWeight");
  const plannedVolume = watch("plannedVolume");

  useEffect(() => {
    if (row) reset(fromRowValues(row));
  }, [row, reset]);

  useEffect(() => {
    if (isEdit) return;

    let timer: ReturnType<typeof setTimeout> | undefined;
    const schedule = (values: VolumeFormValues) => {
      if (skipDraftSave.current) return;
      if (timer) clearTimeout(timer);
      timer = setTimeout(() => {
        useVolumeDraftStore.getState().saveDraft({ values });
      }, 300);
    };

    const subscription = form.watch((values) =>
      schedule(values as VolumeFormValues),
    );
    schedule(form.getValues());

    return () => {
      subscription.unsubscribe();
      if (timer) clearTimeout(timer);
    };
  }, [form, isEdit]);

  const formulaSelectItems = useMemo(
    () =>
      Object.values(FORMULA_CONFIGS).map((cfg) => ({
        value: cfg.id,
        label: cfg.label,
      })),
    [],
  );
  const groupItems = groups.map((g) => ({
    value: g.code,
    label: `${g.code} — ${g.name}`,
  }));

  const createMut = useMutation(createVolumeMutation());
  const updateMut = useMutation(updateVolumeMutation());
  const isPending =
    isSubmitting || (isEdit ? updateMut.isPending : createMut.isPending);

  const handleUnitChange = (newUnit: string) => {
    setValue("unit", newUnit);
    if (newUnit.trim()) setValue("formula", detectFormula(newUnit));
  };

  const currentFormulaConfig = FORMULA_CONFIGS[formula] || FORMULA_CONFIGS.box;

  const preview = useMemo(
    () =>
      computeVolume(formula, length, width, height, unitWeight, plannedVolume),
    [formula, length, width, height, unitWeight, plannedVolume],
  );

  const goBack = () =>
    navigate({
      to: "/volume",
      search: {
        projectId: activeProjectId || undefined,
        keyword,
      },
    });

  const handleCancel = () => {
    if (!isEdit) {
      skipDraftSave.current = true;
      useVolumeDraftStore.getState().clearDraft();
    }
    goBack();
  };

  const onSubmit = async (values: VolumeFormValues) => {
    skipDraftSave.current = true;

    if (!activeProjectId) {
      skipDraftSave.current = false;
      setError("root", { message: "Pilih proyek aktif terlebih dahulu." });
      return;
    }

    const body = {
      group: values.group || undefined,
      work_item: values.workItem.trim(),
      unit: values.unit.trim(),
      planned_volume: values.plannedVolume || "0",
      date: values.date || undefined,
      length: currentFormulaConfig.fields.length
        ? values.length || undefined
        : undefined,
      width: currentFormulaConfig.fields.width
        ? values.width || undefined
        : undefined,
      height: currentFormulaConfig.fields.height
        ? values.height || undefined
        : undefined,
      formula: values.formula,
      quantity: preview.qty.toFixed(4),
      unit_weight: values.unitWeight || "1",
      description: values.description.trim(),
    };

    try {
      if (isEdit) {
        await updateMut.mutateAsync({ path: { id: id! }, body });
      } else {
        await createMut.mutateAsync({ path: { id: activeProjectId }, body });
      }
      if (!isEdit) useVolumeDraftStore.getState().clearDraft();
      await queryClient.invalidateQueries();
      goBack();
    } catch (err: any) {
      if (!isEdit) {
        skipDraftSave.current = false;
        useVolumeDraftStore.getState().saveDraft({ values });
      }
      setError("root", {
        message:
          err?.message ||
          (isEdit
            ? "Gagal mengubah data volume take-off."
            : "Gagal menyimpan data volume take-off."),
      });
    }
  };

  if (isEdit && isLoadingRow) {
    return (
      <div className="flex h-64 flex-col items-center justify-center gap-3">
        <Spinner className="size-8" />
        <p className="text-sm text-muted-foreground">
          Memuat data volume take-off...
        </p>
      </div>
    );
  }

  if (isEdit && !row) {
    return (
      <div className="mx-auto flex w-full max-w-xl flex-col gap-4 pb-16">
        <Alert variant="destructive">
          <AlertDescription>
            Data volume take-off tidak ditemukan.
          </AlertDescription>
        </Alert>
        <Button
          type="button"
          variant="outline"
          className="self-start"
          onClick={goBack}
        >
          Kembali
        </Button>
      </div>
    );
  }

  return (
    <div className="mx-auto flex w-full flex-col gap-6 pb-16">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-foreground">
          {isEdit ? "Ubah Volume Take-off" : "Tambah Volume Take-off"}
        </h1>
        <p className="text-xs text-muted-foreground">
          {isEdit
            ? "Perbarui detail pekerjaan dan metode pengukuran."
            : "Isi detail pekerjaan dan metode pengukuran proyek aktif."}
        </p>
      </div>

      {errors.root?.message && (
        <Alert variant="destructive">
          <AlertDescription>{errors.root.message}</AlertDescription>
        </Alert>
      )}

      <div className="flex w-full max-w-xl flex-col gap-6">
        <Card>
          <CardContent>
            <form
              id="volume-form"
              onSubmit={handleSubmit(onSubmit)}
              className="flex flex-col gap-4"
            >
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
                        onValueChange={(val) => {
                          if (val) field.onChange(val);
                        }}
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
                  {errors.group && (
                    <FieldError>{errors.group.message}</FieldError>
                  )}
                </Field>

                <Field data-invalid={!!errors.workItem}>
                  <FieldLabel htmlFor="volume-workitem">
                    Nama Pekerjaan
                  </FieldLabel>
                  <Input
                    id="volume-workitem"
                    {...register("workItem")}
                    placeholder="Contoh: Pengecoran Bore Pile D40 cm..."
                    aria-invalid={!!errors.workItem}
                  />
                  {errors.workItem && (
                    <FieldError>{errors.workItem.message}</FieldError>
                  )}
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
                  {errors.unit && (
                    <FieldError>{errors.unit.message}</FieldError>
                  )}
                </Field>

                <Field>
                  <FieldLabel htmlFor="volume-planned">
                    Target Volume (Volume Rencana)
                  </FieldLabel>
                  <Input
                    id="volume-planned"
                    type="number"
                    step="0.0001"
                    {...register("plannedVolume")}
                  />
                </Field>

                <Field>
                  <FieldLabel htmlFor="volume-date">
                    Tanggal Pengukuran
                  </FieldLabel>
                  <Controller
                    name="date"
                    control={control}
                    render={({ field }) => {
                      const selected = field.value
                        ? parseISO(field.value)
                        : undefined;
                      return (
                        <Popover>
                          <PopoverTrigger
                            render={
                              <Button
                                id="volume-date"
                                variant="outline"
                                data-empty={!field.value}
                              >
                                {selected ? (
                                  format(selected, "PPP", { locale: idLocale })
                                ) : (
                                  <span>Pilih tanggal</span>
                                )}
                                <ChevronDownIcon data-icon="inline-end" />
                              </Button>
                            }
                          />
                          <PopoverContent>
                            <Calendar
                              mode="single"
                              selected={selected}
                              onSelect={(date) =>
                                field.onChange(
                                  date ? format(date, "yyyy-MM-dd") : "",
                                )
                              }
                              defaultMonth={selected}
                              locale={idLocale}
                              showOutsideDays={false}
                            />
                          </PopoverContent>
                        </Popover>
                      );
                    }}
                  />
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
                        if (val) field.onChange(val as FormulaType);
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
                  <NumberField
                    control={control}
                    name="length"
                    id="volume-l"
                    label={currentFormulaConfig.fields.length}
                  />
                )}
                {currentFormulaConfig.fields.width && (
                  <NumberField
                    control={control}
                    name="width"
                    id="volume-w"
                    label={currentFormulaConfig.fields.width}
                  />
                )}
                {currentFormulaConfig.fields.height && (
                  <NumberField
                    control={control}
                    name="height"
                    id="volume-h"
                    label={currentFormulaConfig.fields.height}
                  />
                )}
                <NumberField
                  control={control}
                  name="unitWeight"
                  id="volume-uw"
                  label={currentFormulaConfig.fields.weight}
                  invalid={!!errors.unitWeight}
                  errorMessage={errors.unitWeight?.message}
                />
              </div>

              <Field>
                <FieldLabel htmlFor="volume-desc">
                  Keterangan / Catatan Lokasi Pengukuran
                </FieldLabel>
                <Textarea
                  id="volume-desc"
                  {...register("description")}
                  placeholder="Contoh: Titik Bore Pile P-01 s/d P-12 Sisi Timur Bak IPAL..."
                />
              </Field>
            </form>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <div className="flex items-center justify-between gap-4">
              <CardTitle>Ringkasan Kalkulasi</CardTitle>
              <Badge variant="outline">{currentFormulaConfig.label}</Badge>
            </div>
            <CardDescription>
              Hasil perhitungan volume berdasarkan rumus yang dipilih.
            </CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col gap-3">
            <div className="flex items-center justify-between gap-4 text-xs">
              <span className="text-muted-foreground">Rumus</span>
              <span className="font-mono text-foreground">
                {preview.expression || "-"}
              </span>
            </div>
            <div className="flex items-center justify-between gap-4 text-xs">
              <span className="text-muted-foreground">Kuantitas per unit</span>
              <span className="font-mono text-foreground">
                {formatDecimal(preview.qty)} {unit || ""}
              </span>
            </div>
            <div className="flex items-center justify-between gap-4 text-xs">
              <span className="text-muted-foreground">Pengali</span>
              <span className="font-mono text-foreground">
                {formatDecimal(Number(unitWeight.replace(",", ".")) || 1)}
              </span>
            </div>
          </CardContent>
          <CardFooter className="justify-between">
            <span className="text-sm font-medium">Total Volume</span>
            <span className="font-mono text-lg font-bold text-primary">
              {formatDecimal(preview.totalQty)} {unit || ""}
            </span>
          </CardFooter>
        </Card>

        <div className="flex items-center justify-end gap-3">
          <Button
            type="button"
            variant="outline"
            onClick={handleCancel}
            disabled={isPending}
          >
            Batal
          </Button>
          <Button type="submit" form="volume-form" disabled={isPending}>
            {isPending ? (
              <Spinner data-icon="inline-start" />
            ) : (
              <Save data-icon="inline-start" />
            )}
            {isPending
              ? "Menyimpan..."
              : isEdit
                ? "Simpan Perubahan"
                : "Simpan"}
          </Button>
        </div>
      </div>
    </div>
  );
}
