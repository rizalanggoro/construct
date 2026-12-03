import {
  createWorkspaceMutation,
  listWorkspacesOptions,
  updateWorkspaceMutation,
} from "@/api/@tanstack/react-query.gen";
import type { Workspace } from "@/api/types.gen";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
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

export interface UpsertWorkspaceDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  item?: Workspace | null;
}

const workspaceSchema = z.object({
  name: z.string().trim().min(1, "Nama wajib diisi."),
});

type WorkspaceFormValues = z.infer<typeof workspaceSchema>;

function toFormValues(item?: Workspace | null): WorkspaceFormValues {
  return { name: item?.name ?? "" };
}

export function UpsertWorkspaceDialog({
  open,
  onOpenChange,
  item,
}: UpsertWorkspaceDialogProps) {
  const queryClient = useQueryClient();
  const isEdit = Boolean(item);
  const createMut = useMutation(createWorkspaceMutation());
  const updateMut = useMutation(updateWorkspaceMutation());

  const form = useForm<WorkspaceFormValues>({
    resolver: zodResolver(workspaceSchema),
    defaultValues: toFormValues(null),
  });

  const { control, handleSubmit, reset, setError, formState } = form;
  const isPending =
    formState.isSubmitting || createMut.isPending || updateMut.isPending;

  useEffect(() => {
    if (open) reset(toFormValues(item));
  }, [open, item, reset]);

  const onSubmit = async (values: WorkspaceFormValues) => {
    try {
      if (item) {
        await updateMut.mutateAsync({
          path: { id: String(item.id) },
          body: values,
        });
      } else {
        await createMut.mutateAsync({ body: values });
      }
      await queryClient.invalidateQueries({
        queryKey: listWorkspacesOptions().queryKey,
      });
      onOpenChange(false);
    } catch (err: any) {
      setError("root", {
        message: err?.message || "Gagal menyimpan workspace.",
      });
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>
            {isEdit ? "Ubah Workspace" : "Tambah Workspace"}
          </DialogTitle>
          <DialogDescription>
            Atur nama workspace yang digunakan sebagai batas data.
          </DialogDescription>
        </DialogHeader>

        {formState.errors.root?.message && (
          <Alert variant="destructive">
            <AlertDescription>{formState.errors.root.message}</AlertDescription>
          </Alert>
        )}

        <form id="workspace-form" onSubmit={handleSubmit(onSubmit)}>
          <FieldGroup>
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
                    placeholder="PT Musashi"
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
          <DialogClose render={<Button variant="outline" />}>Batal</DialogClose>
          <Button type="submit" form="workspace-form" disabled={isPending}>
            {isPending && <Spinner data-icon="inline-start" />}
            Simpan
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
