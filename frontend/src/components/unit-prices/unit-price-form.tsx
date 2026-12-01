import {
  createUnitPriceMutation,
  listUnitPriceCategoriesOptions,
  listUnitPricesOptions,
  updateUnitPriceMutation,
} from "@/api/@tanstack/react-query.gen";
import type { UnitPriceDto } from "@/api/types.gen";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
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
import { formatRupiah } from "@/lib/utils";
import { useUnitPriceDraftStore } from "@/stores";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Save } from "lucide-react";
import { useEffect, useRef } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

const unitPriceSchema = z.object({
  code: z.string().trim(),
  category: z.string().min(1, "Pilih kategori."),
  work_item: z.string().trim().min(1, "Item pekerjaan wajib diisi."),
  unit: z.string().trim().min(1, "Satuan wajib diisi."),
  unit_price: z
    .string()
    .min(1, "Harga satuan wajib diisi.")
    .refine((value) => /^\d+$/.test(value.replace(/[\s.,]/g, "")), {
      message: "Harga satuan harus berupa angka.",
    }),
  note: z.string().trim(),
});

type FormValues = z.infer<typeof unitPriceSchema>;

export interface UnitPriceFormProps {
  id?: string;
  keyword?: string;
}

function toFormValues(item?: UnitPriceDto | null): FormValues {
  return {
    code: item?.code ?? "",
    category: item?.category ?? "",
    work_item: item?.work_item ?? "",
    unit: item?.unit ?? "",
    unit_price: item?.unit_price ?? "",
    note: item?.note ?? "",
  };
}

export function UnitPriceForm({ id, keyword }: UnitPriceFormProps) {
  const isEdit = Boolean(id);
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const savedDraft = !isEdit ? useUnitPriceDraftStore.getState().draft : null;
  const skipDraftSave = useRef(false);

  const { data: itemsData, isLoading: isLoadingItem } = useQuery({
    ...listUnitPricesOptions({
      query: { keyword: keyword || undefined, page: 1, page_size: 25 },
    }),
    enabled: isEdit && Boolean(keyword),
  });
  const item = itemsData?.data.find((entry) => entry.id === id);

  const { data: categories = [] } = useQuery({
    ...listUnitPriceCategoriesOptions(),
  });
  const categoryItems = categories.map((category) => ({
    value: category.code,
    label: category.name,
  }));

  if (
    item &&
    !categoryItems.some((category) => category.value === item.category)
  ) {
    categoryItems.push({ value: item.category, label: item.category });
  }

  const form = useForm<FormValues>({
    resolver: zodResolver(unitPriceSchema),
    defaultValues: savedDraft?.values ?? toFormValues(),
  });

  const {
    control,
    handleSubmit,
    setError,
    reset,
    formState: { errors, isSubmitting },
  } = form;

  const createMut = useMutation(createUnitPriceMutation());
  const updateMut = useMutation(updateUnitPriceMutation());
  const isPending =
    isSubmitting || (isEdit ? updateMut.isPending : createMut.isPending);

  useEffect(() => {
    if (item) reset(toFormValues(item));
  }, [item, reset]);

  useEffect(() => {
    if (isEdit) return;

    let timer: ReturnType<typeof setTimeout> | undefined;
    const schedule = (values: FormValues) => {
      if (skipDraftSave.current) return;
      if (timer) clearTimeout(timer);
      timer = setTimeout(() => {
        useUnitPriceDraftStore.getState().saveDraft({ values });
      }, 300);
    };

    const subscription = form.watch((values) => schedule(values as FormValues));
    schedule(form.getValues());

    return () => {
      subscription.unsubscribe();
      if (timer) clearTimeout(timer);
    };
  }, [form, isEdit]);

  const onSubmit = async (values: FormValues) => {
    if (!isEdit) skipDraftSave.current = true;

    const body = {
      code: values.code,
      category: values.category,
      work_item: values.work_item,
      unit: values.unit,
      unit_price: values.unit_price.replace(/\D/g, "") || "0",
      note: values.note,
    };

    try {
      if (isEdit) {
        await updateMut.mutateAsync({ path: { id: id! }, body });
      } else {
        await createMut.mutateAsync({ body });
      }

      if (!isEdit) useUnitPriceDraftStore.getState().clearDraft();
      await queryClient.invalidateQueries();
      navigate({ to: "/unit-prices" });
    } catch (err: any) {
      if (!isEdit) {
        skipDraftSave.current = false;
        useUnitPriceDraftStore.getState().saveDraft({ values });
      }
      setError("root", {
        message:
          err?.message ||
          (isEdit
            ? "Gagal mengubah harga satuan."
            : "Gagal menyimpan harga satuan."),
      });
    }
  };

  if (isEdit && isLoadingItem) {
    return (
      <div className="flex h-64 flex-col items-center justify-center gap-3">
        <Spinner className="size-8" />
        <p className="text-sm text-muted-foreground">
          Memuat data harga satuan...
        </p>
      </div>
    );
  }

  if (isEdit && !item) {
    return (
      <div className="mx-auto flex w-full max-w-xl flex-col gap-4 pb-16">
        <Alert variant="destructive">
          <AlertDescription>
            Data harga satuan tidak ditemukan.
          </AlertDescription>
        </Alert>
        <Button
          type="button"
          variant="outline"
          className="self-start"
          onClick={() => navigate({ to: "/unit-prices" })}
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
          {isEdit ? "Ubah Harga Satuan" : "Tambah Harga Satuan"}
        </h1>
        <p className="text-xs text-muted-foreground">
          {isEdit
            ? "Perbarui data harga satuan."
            : "Tambahkan harga satuan baru ke master database."}
        </p>
      </div>

      {errors.root?.message && (
        <Alert variant="destructive">
          <AlertDescription>{errors.root.message}</AlertDescription>
        </Alert>
      )}

      <form onSubmit={handleSubmit(onSubmit)} className="flex flex-col gap-6">
        <div className="w-full max-w-xl">
          <Card>
            <CardContent>
              <FieldGroup>
                <Controller
                  name="code"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor={field.name}>
                        Kode{" "}
                        <span className="text-xs font-normal text-muted-foreground">
                          (opsional)
                        </span>
                      </FieldLabel>
                      <Input
                        {...field}
                        id={field.name}
                        aria-invalid={fieldState.invalid}
                        placeholder={
                          isEdit
                            ? "Kosongkan untuk mempertahankan kode"
                            : "Otomatis jika kosong"
                        }
                      />
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />

                <Controller
                  name="category"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor={field.name}>Kategori</FieldLabel>
                      <Select
                        name={field.name}
                        items={categoryItems}
                        value={field.value}
                        onValueChange={field.onChange}
                      >
                        <SelectTrigger
                          id={field.name}
                          aria-invalid={fieldState.invalid}
                        >
                          <SelectValue placeholder="Pilih Kategori" />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectGroup>
                            {categoryItems.map((category) => (
                              <SelectItem
                                key={category.value}
                                value={category.value}
                              >
                                {category.label}
                              </SelectItem>
                            ))}
                          </SelectGroup>
                        </SelectContent>
                      </Select>
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />

                <Controller
                  name="work_item"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor={field.name}>
                        Item Pekerjaan
                      </FieldLabel>
                      <Input
                        {...field}
                        id={field.name}
                        aria-invalid={fieldState.invalid}
                        placeholder="Nama item pekerjaan / material..."
                      />
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />

                <Controller
                  name="unit"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor={field.name}>Satuan</FieldLabel>
                      <Input
                        {...field}
                        id={field.name}
                        aria-invalid={fieldState.invalid}
                        placeholder="m3, kg, OH, dll."
                      />
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />

                <Controller
                  name="unit_price"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor={field.name}>
                        Harga Satuan (Rp)
                      </FieldLabel>
                      <Input
                        {...field}
                        id={field.name}
                        value={field.value ? formatRupiah(field.value) : ""}
                        onChange={(event) =>
                          field.onChange(event.target.value.replace(/\D/g, ""))
                        }
                        inputMode="numeric"
                        aria-invalid={fieldState.invalid}
                        placeholder="Contoh: Rp150.000.000"
                      />
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />

                <Controller
                  name="note"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor={field.name}>Catatan</FieldLabel>
                      <Textarea
                        {...field}
                        id={field.name}
                        aria-invalid={fieldState.invalid}
                        placeholder="Catatan spesifikasi..."
                      />
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />
              </FieldGroup>
            </CardContent>
          </Card>

          <div className="flex items-center justify-end gap-3 pt-4">
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                if (!isEdit) {
                  skipDraftSave.current = true;
                  useUnitPriceDraftStore.getState().clearDraft();
                }
                navigate({ to: "/unit-prices" });
              }}
              disabled={isPending}
            >
              Batal
            </Button>
            <Button type="submit" variant="default" disabled={isPending}>
              {isPending ? (
                <Spinner data-icon="inline-start" />
              ) : (
                <Save data-icon="inline-start" />
              )}
              {isPending ? "Menyimpan..." : "Simpan"}
            </Button>
          </div>
        </div>
      </form>
    </div>
  );
}
