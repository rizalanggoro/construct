import {
  createUnitPriceMutation,
  listUnitPriceCategoriesOptions,
  updateUnitPriceMutation,
} from "@/api/@tanstack/react-query.gen";
import type { UnitPriceDto } from "@/api/types.gen";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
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
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

export interface UpsertUnitPriceDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  item?: UnitPriceDto | null;
  onSuccess?: () => void;
}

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

type UpsertUnitPriceFormValues = z.infer<typeof unitPriceSchema>;

export function UpsertUnitPriceDialog({
  open,
  onOpenChange,
  item,
  onSuccess,
}: UpsertUnitPriceDialogProps) {
  const queryClient = useQueryClient();
  const isEdit = Boolean(item);
  const { data: categories = [] } = useQuery({
    ...listUnitPriceCategoriesOptions(),
    enabled: open,
  });

  const categoryItems = categories.map((category) => ({
    value: category.code,
    label: category.name,
  }));

  if (item && !categoryItems.some((category) => category.value === item.category)) {
    categoryItems.push({ value: item.category, label: item.category });
  }

  const form = useForm<UpsertUnitPriceFormValues>({
    resolver: zodResolver(unitPriceSchema),
    defaultValues: {
      code: item?.code ?? "",
      category: item?.category ?? "",
      work_item: item?.work_item ?? "",
      unit: item?.unit ?? "",
      unit_price: item?.unit_price ?? "",
      note: item?.note ?? "",
    },
  });

  const {
    control,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = form;

  const createMut = useMutation(createUnitPriceMutation());
  const updateMut = useMutation(updateUnitPriceMutation());
  const isPending = isSubmitting || (isEdit ? updateMut.isPending : createMut.isPending);

  const onSubmit = async (values: UpsertUnitPriceFormValues) => {
    try {
      const body = {
        code: values.code,
        category: values.category,
        work_item: values.work_item,
        unit: values.unit,
        unit_price: values.unit_price.replace(/\D/g, "") || "0",
        note: values.note,
      };

      if (item) {
        await updateMut.mutateAsync({ path: { id: item.id }, body });
      } else {
        await createMut.mutateAsync({ body });
      }

      await queryClient.invalidateQueries();
      onSuccess?.();
      onOpenChange(false);
    } catch (err: any) {
      setError("root", {
        message:
          err?.message ||
          (isEdit
            ? "Gagal mengubah harga satuan."
            : "Gagal menyimpan harga satuan."),
      });
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        {open && (
          <>
            <DialogHeader>
              <DialogTitle>
                {isEdit ? "Ubah Harga Satuan" : "Tambah Harga Satuan"}
              </DialogTitle>
              <DialogDescription>
                {isEdit
                  ? "Perbarui data harga satuan."
                  : "Tambahkan harga satuan baru ke master database."}
              </DialogDescription>
            </DialogHeader>

            {errors.root?.message && (
              <Alert variant="destructive">
                <AlertDescription>{errors.root.message}</AlertDescription>
              </Alert>
            )}

            <form
              id="unit-price-form"
              onSubmit={handleSubmit(onSubmit)}
              className="flex flex-col gap-4"
            >
              <FieldGroup>
                <Controller
                  name="code"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor="up-code">
                        Kode{" "}
                        <span className="text-xs font-normal text-muted-foreground">
                          (opsional)
                        </span>
                      </FieldLabel>
                      <Input
                        {...field}
                        id="up-code"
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
                      <FieldLabel htmlFor="up-category">Kategori</FieldLabel>
                      <Select
                        name={field.name}
                        items={categoryItems}
                        value={field.value}
                        onValueChange={field.onChange}
                      >
                        <SelectTrigger
                          id="up-category"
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
                      <FieldLabel htmlFor="up-workitem">Item Pekerjaan</FieldLabel>
                      <Input
                        {...field}
                        id="up-workitem"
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
                      <FieldLabel htmlFor="up-unit">Satuan</FieldLabel>
                      <Input
                        {...field}
                        id="up-unit"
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
                      <FieldLabel htmlFor="up-price">Harga Satuan (Rp)</FieldLabel>
                      <Input
                        {...field}
                        id="up-price"
                        inputMode="numeric"
                        aria-invalid={fieldState.invalid}
                        placeholder="150000"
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
                      <FieldLabel htmlFor="up-note">Catatan</FieldLabel>
                      <Input
                        {...field}
                        id="up-note"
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
            </form>

            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
              >
                Batal
              </Button>
              <Button type="submit" form="unit-price-form" disabled={isPending}>
                {isPending ? "Menyimpan..." : "Simpan"}
              </Button>
            </DialogFooter>
          </>
        )}
      </DialogContent>
    </Dialog>
  );
}
