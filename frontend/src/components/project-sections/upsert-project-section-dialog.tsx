import {
  createProjectSectionMutation,
  listProjectSectionsOptions,
  updateProjectSectionMutation,
} from "@/api/@tanstack/react-query.gen";
import type { ProjectSectionDto } from "@/api/types.gen";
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
import { Spinner } from "@/components/ui/spinner";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

export interface UpsertProjectSectionDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  item?: ProjectSectionDto | null;
}

const projectSectionSchema = z.object({
  code: z.string().trim(),
  name: z.string().trim().min(1, "Nama wajib diisi."),
});

type ProjectSectionFormValues = z.infer<typeof projectSectionSchema>;

function toFormValues(
  item?: ProjectSectionDto | null,
): ProjectSectionFormValues {
  return { code: item?.code ?? "", name: item?.name ?? "" };
}

export function UpsertProjectSectionDialog({
  open,
  onOpenChange,
  item,
}: UpsertProjectSectionDialogProps) {
  const queryClient = useQueryClient();
  const isEdit = Boolean(item);

  const createMut = useMutation(createProjectSectionMutation());
  const updateMut = useMutation(updateProjectSectionMutation());

  const form = useForm<ProjectSectionFormValues>({
    resolver: zodResolver(projectSectionSchema),
    defaultValues: toFormValues(null),
  });

  const { control, handleSubmit, reset, setError, formState } = form;
  const isPending =
    formState.isSubmitting || createMut.isPending || updateMut.isPending;

  useEffect(() => {
    if (open) reset(toFormValues(item));
  }, [open, item, reset]);

  const onSubmit = async (values: ProjectSectionFormValues) => {
    try {
      if (item) {
        await updateMut.mutateAsync({
          path: { id: item.id },
          body: values,
        });
      } else {
        await createMut.mutateAsync({ body: values });
      }
      await queryClient.invalidateQueries({
        queryKey: listProjectSectionsOptions().queryKey,
      });
      onOpenChange(false);
    } catch (err: any) {
      setError("root", {
        message: err?.message || "Gagal menyimpan bagian proyek.",
      });
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>
            {isEdit ? "Ubah Bagian Proyek" : "Tambah Bagian Proyek"}
          </DialogTitle>
          <DialogDescription>
            Kelola data bagian proyek yang tersedia.
          </DialogDescription>
        </DialogHeader>

        {formState.errors.root?.message && (
          <Alert variant="destructive">
            <AlertDescription>{formState.errors.root.message}</AlertDescription>
          </Alert>
        )}

        <div className="flex flex-col gap-4">
          <form id="project-section-form" onSubmit={handleSubmit(onSubmit)}>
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
                      placeholder="Otomatis jika kosong"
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
                    <FieldLabel htmlFor={field.name}>Nama</FieldLabel>
                    <Input
                      {...field}
                      id={field.name}
                      aria-invalid={fieldState.invalid}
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
            <Button
              type="submit"
              form="project-section-form"
              disabled={isPending}
            >
              {isPending && <Spinner data-icon="inline-start" />}
              Simpan
            </Button>
          </DialogFooter>
        </div>
      </DialogContent>
    </Dialog>
  );
}
