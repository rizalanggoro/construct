import {
  addWorkspaceMemberMutation,
  updateWorkspaceMemberRoleMutation,
} from "@/api/@tanstack/react-query.gen";
import type { MemberItem } from "@/api/types.gen";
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
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Spinner } from "@/components/ui/spinner";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

export interface UpsertWorkspaceMemberDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  workspaceId?: string;
  item?: MemberItem | null;
  onSuccess?: () => void;
}

const baseSchema = z.object({
  name: z.string().trim().min(1, "Nama wajib diisi."),
  email: z
    .string()
    .trim()
    .min(1, "Email wajib diisi.")
    .email("Email tidak valid."),
  password: z.string(),
  role: z.enum(["member", "manager"]),
});

type MemberFormValues = z.infer<typeof baseSchema>;

function toFormValues(item?: MemberItem | null): MemberFormValues {
  return {
    name: item?.user_name ?? "",
    email: item?.user_email ?? "",
    password: "",
    role: item?.role === "manager" ? "manager" : "member",
  };
}

export function UpsertWorkspaceMemberDialog({
  open,
  onOpenChange,
  workspaceId,
  item,
  onSuccess,
}: UpsertWorkspaceMemberDialogProps) {
  const queryClient = useQueryClient();
  const isEdit = Boolean(item);
  const addMut = useMutation(addWorkspaceMemberMutation());
  const updateMut = useMutation(updateWorkspaceMemberRoleMutation());

  const schema = useMemo(
    () =>
      baseSchema.superRefine((values, ctx) => {
        if (!isEdit && !values.password) {
          ctx.addIssue({
            code: "custom",
            path: ["password"],
            message: "Kata sandi wajib diisi.",
          });
        }
      }),
    [isEdit],
  );

  const form = useForm<MemberFormValues>({
    resolver: zodResolver(schema),
    defaultValues: toFormValues(null),
  });

  const { control, handleSubmit, reset, setError, formState } = form;
  const isPending = formState.isSubmitting || addMut.isPending || updateMut.isPending;

  useEffect(() => {
    if (open) reset(toFormValues(item));
  }, [open, item, reset]);

  const onSubmit = async (values: MemberFormValues) => {
    try {
      if (item) {
        await updateMut.mutateAsync({
          path: { id: workspaceId!, userID: String(item.user_id) },
          body: {
            name: values.name,
            email: values.email,
            ...(values.password ? { password: values.password } : {}),
            role: values.role,
          },
        });
      } else {
        await addMut.mutateAsync({
          path: { id: workspaceId! },
          body: {
            name: values.name,
            email: values.email,
            password: values.password,
            role: values.role,
          },
        });
      }
      await queryClient.invalidateQueries({
        queryKey: ["workspace-members", workspaceId],
      });
      onOpenChange(false);
      onSuccess?.();
    } catch (err: any) {
      setError("root", {
        message: err?.message || "Gagal menyimpan anggota.",
      });
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>
            {isEdit ? "Ubah Anggota Workspace" : "Tambah Anggota Workspace"}
          </DialogTitle>
          <DialogDescription>
            {isEdit
              ? "Perbarui data dan peran anggota workspace."
              : "Buat akun baru untuk anggota workspace ini."}
          </DialogDescription>
        </DialogHeader>

        {formState.errors.root?.message && (
          <Alert variant="destructive">
            <AlertDescription>{formState.errors.root.message}</AlertDescription>
          </Alert>
        )}

        <form id="workspace-member-form" onSubmit={handleSubmit(onSubmit)}>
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
                  />
                  {fieldState.invalid && (
                    <FieldError errors={[fieldState.error]} />
                  )}
                </Field>
              )}
            />
            <Controller
              name="email"
              control={control}
              render={({ field, fieldState }) => (
                <Field data-invalid={fieldState.invalid}>
                  <FieldLabel htmlFor={field.name}>Email pengguna</FieldLabel>
                  <Input
                    {...field}
                    id={field.name}
                    type="email"
                    aria-invalid={fieldState.invalid}
                  />
                  {fieldState.invalid && (
                    <FieldError errors={[fieldState.error]} />
                  )}
                </Field>
              )}
            />
            <Controller
              name="password"
              control={control}
              render={({ field, fieldState }) => (
                <Field data-invalid={fieldState.invalid}>
                  <FieldLabel htmlFor={field.name}>
                    {isEdit
                      ? "Kata sandi (kosongkan jika tidak diubah)"
                      : "Kata sandi"}
                  </FieldLabel>
                  <Input
                    {...field}
                    id={field.name}
                    type="password"
                    aria-invalid={fieldState.invalid}
                  />
                  {fieldState.invalid && (
                    <FieldError errors={[fieldState.error]} />
                  )}
                </Field>
              )}
            />
            <Controller
              name="role"
              control={control}
              render={({ field, fieldState }) => (
                <Field data-invalid={fieldState.invalid}>
                  <FieldLabel htmlFor={field.name}>Peran</FieldLabel>
                  <Select
                    value={field.value}
                    onValueChange={(value) => {
                      if (value) field.onChange(value);
                    }}
                  >
                    <SelectTrigger
                      id={field.name}
                      aria-invalid={fieldState.invalid}
                    >
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="member">member</SelectItem>
                        <SelectItem value="manager">manager</SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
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
          <Button type="submit" form="workspace-member-form" disabled={isPending}>
            {isPending && <Spinner data-icon="inline-start" />}
            Simpan
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
