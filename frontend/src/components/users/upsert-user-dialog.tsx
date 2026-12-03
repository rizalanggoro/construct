import {
  createUserMutation,
  listUsersOptions,
  updateUserMutation,
} from "@/api/@tanstack/react-query.gen";
import type { User } from "@/api/types.gen";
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
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { listWorkspacesOptions } from "@/api/@tanstack/react-query.gen";
import { useEffect, useMemo } from "react";
import { Controller, useForm, useWatch } from "react-hook-form";
import { z } from "zod";

export interface UpsertUserDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  item?: User | null;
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
  role: z.enum(["member", "manager", "admin"]),
  workspaceID: z.string().optional(),
});

type UserFormValues = z.infer<typeof baseSchema>;

function toFormValues(item?: User | null): UserFormValues {
  return {
    name: item?.name ?? "",
    email: item?.email ?? "",
    password: "",
    role: (item?.role ?? "member") as UserFormValues["role"],
    workspaceID:
      item?.workspace_id != null ? String(item.workspace_id) : "",
  };
}

export function UpsertUserDialog({
  open,
  onOpenChange,
  item,
  onSuccess,
}: UpsertUserDialogProps) {
  const queryClient = useQueryClient();
  const isEdit = Boolean(item);
  const createMut = useMutation(createUserMutation());
  const updateMut = useMutation(updateUserMutation());

  const workspaces = useQuery({
    ...listWorkspacesOptions(),
    enabled: open,
  });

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
        if (values.role !== "admin" && !values.workspaceID) {
          ctx.addIssue({
            code: "custom",
            path: ["workspaceID"],
            message: "Pilih workspace untuk role manager/member.",
          });
        }
      }),
    [isEdit],
  );

  const form = useForm<UserFormValues>({
    resolver: zodResolver(schema),
    defaultValues: toFormValues(null),
  });

  const { control, handleSubmit, reset, setError, formState } = form;
  const role = useWatch({ control, name: "role" });
  const isPending = formState.isSubmitting || createMut.isPending || updateMut.isPending;

  useEffect(() => {
    if (open) reset(toFormValues(item));
  }, [open, item, reset]);

  const onSubmit = async (values: UserFormValues) => {
    const workspace =
      values.role === "admin" ? {} : { workspace_id: Number(values.workspaceID) };
    try {
      if (item) {
        await updateMut.mutateAsync({
          path: { id: String(item.id) },
          body: {
            name: values.name,
            email: values.email,
            ...(values.password ? { password: values.password } : {}),
            role: values.role,
            ...workspace,
          },
        });
      } else {
        await createMut.mutateAsync({
          body: {
            name: values.name,
            email: values.email,
            password: values.password,
            role: values.role,
            ...workspace,
          },
        });
      }
      await queryClient.invalidateQueries({
        queryKey: listUsersOptions().queryKey,
      });
      onOpenChange(false);
      onSuccess?.();
    } catch (err: any) {
      setError("root", {
        message: err?.message || "Gagal menyimpan pengguna.",
      });
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>
            {isEdit ? "Ubah Pengguna" : "Tambah Pengguna"}
          </DialogTitle>
          <DialogDescription>
            {isEdit
              ? "Perbarui data dan peran pengguna."
              : "Buat akun baru dan tentukan perannya."}
          </DialogDescription>
        </DialogHeader>

        {formState.errors.root?.message && (
          <Alert variant="destructive">
            <AlertDescription>{formState.errors.root.message}</AlertDescription>
          </Alert>
        )}

        <form id="user-form" onSubmit={handleSubmit(onSubmit)}>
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
                  <FieldLabel htmlFor={field.name}>Email</FieldLabel>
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
                        <SelectItem value="admin">admin</SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                  {fieldState.invalid && (
                    <FieldError errors={[fieldState.error]} />
                  )}
                </Field>
              )}
            />
            {role !== "admin" && (
              <Controller
                name="workspaceID"
                control={control}
                render={({ field, fieldState }) => (
                  <Field data-invalid={fieldState.invalid}>
                    <FieldLabel htmlFor={field.name}>Workspace</FieldLabel>
                    <Select
                      value={field.value ?? ""}
                      onValueChange={(value) => field.onChange(value ?? "")}
                    >
                      <SelectTrigger
                        id={field.name}
                        aria-invalid={fieldState.invalid}
                      >
                        <SelectValue placeholder="Pilih workspace" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectGroup>
                          {workspaces.data?.data?.map((workspace) => (
                            <SelectItem
                              key={workspace.id}
                              value={String(workspace.id)}
                            >
                              {workspace.name}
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
            )}
          </FieldGroup>
        </form>

        <DialogFooter>
          <DialogClose render={<Button variant="outline" />}>Batal</DialogClose>
          <Button type="submit" form="user-form" disabled={isPending}>
            {isPending && <Spinner data-icon="inline-start" />}
            Simpan
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
