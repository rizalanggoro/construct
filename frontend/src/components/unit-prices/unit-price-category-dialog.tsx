import {
  createUnitPriceCategoryMutation,
  listUnitPriceCategoriesOptions,
  listUnitPricesOptions,
  updateUnitPriceCategoryMutation,
} from "@/api/@tanstack/react-query.gen";
import type { UnitPriceCategoryDto } from "@/api/types.gen";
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
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

export interface UpsertUnitPriceCategoryDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  item?: UnitPriceCategoryDto | null;
  onSuccess?: () => void;
}

const categorySchema = z.object({
  code: z
    .string()
    .trim()
    .regex(/^[A-Za-z0-9_-]*$/, "Kode hanya boleh huruf, angka, - dan _."),
  name: z.string().trim().min(1, "Nama wajib diisi."),
  code_prefix: z
    .string()
    .trim()
    .min(1, "Prefix wajib diisi.")
    .regex(/^[A-Za-z0-9_-]+$/, "Prefix hanya boleh huruf, angka, - dan _."),
});

type CategoryFormValues = z.infer<typeof categorySchema>;

export function UpsertUnitPriceCategoryDialog({
  open,
  onOpenChange,
  item,
  onSuccess,
}: UpsertUnitPriceCategoryDialogProps) {
  const queryClient = useQueryClient();
  const isEdit = Boolean(item);

  const form = useForm<CategoryFormValues>({
    resolver: zodResolver(categorySchema),
    defaultValues: {
      code: item?.code ?? "",
      name: item?.name ?? "",
      code_prefix: item?.code_prefix ?? "",
    },
  });

  const {
    control,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = form;

  const createMut = useMutation(createUnitPriceCategoryMutation());
  const updateMut = useMutation(updateUnitPriceCategoryMutation());
  const isPending =
    isSubmitting || (isEdit ? updateMut.isPending : createMut.isPending);

  const onSubmit = async (values: CategoryFormValues) => {
    try {
      const body = {
        code: values.code.toUpperCase(),
        name: values.name,
        code_prefix: values.code_prefix.toUpperCase(),
      };

      if (item) {
        await updateMut.mutateAsync({ path: { id: item.id }, body });
      } else {
        await createMut.mutateAsync({ body });
      }

      await Promise.all([
        queryClient.invalidateQueries({
          queryKey: listUnitPriceCategoriesOptions().queryKey,
        }),
        queryClient.invalidateQueries({
          queryKey: listUnitPricesOptions().queryKey,
        }),
      ]);
      onSuccess?.();
      onOpenChange(false);
    } catch (err: any) {
      setError("root", { message: err?.message || "Gagal menyimpan kategori." });
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        {open && (
          <>
            <DialogHeader>
              <DialogTitle>
                {isEdit ? "Ubah Kategori" : "Tambah Kategori"}
              </DialogTitle>
              <DialogDescription>
                Atur kode, nama, dan prefix untuk kode harga satuan otomatis.
              </DialogDescription>
            </DialogHeader>

            {errors.root?.message && (
              <Alert variant="destructive">
                <AlertDescription>{errors.root.message}</AlertDescription>
              </Alert>
            )}

            <form
              onSubmit={handleSubmit(onSubmit)}
              className="flex flex-col gap-4"
            >
              <FieldGroup>
                <Controller
                  name="code"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor="upc-code">
                        Kode{" "}
                        <span className="text-xs font-normal text-muted-foreground">
                          (opsional)
                        </span>
                      </FieldLabel>
                      <Input
                        {...field}
                        id="upc-code"
                        aria-invalid={fieldState.invalid}
                        placeholder="Otomatis jika kosong"
                      />
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />
                <Controller
                  name="code_prefix"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor="upc-prefix">Prefix Kode</FieldLabel>
                      <Input
                        {...field}
                        id="upc-prefix"
                        aria-invalid={fieldState.invalid}
                        placeholder="LBR"
                      />
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />
                <Controller
                  name="name"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor="upc-name">Nama Kategori</FieldLabel>
                      <Input
                        {...field}
                        id="upc-name"
                        aria-invalid={fieldState.invalid}
                        placeholder="Tenaga Kerja"
                      />
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />
              </FieldGroup>

              <DialogFooter>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => onOpenChange(false)}
                >
                  Batal
                </Button>
                <Button type="submit" disabled={isPending}>
                  {isPending ? "Menyimpan..." : "Simpan"}
                </Button>
              </DialogFooter>
            </form>
          </>
        )}
      </DialogContent>
    </Dialog>
  );
}
