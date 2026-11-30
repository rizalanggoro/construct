import {
  createRabItemMutation,
  listAhspsOptions,
  listProjectsOptions,
  listVolumesOptions,
} from "@/api/@tanstack/react-query.gen";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Combobox,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
} from "@/components/ui/combobox";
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
import {
  Item,
  ItemContent,
  ItemDescription,
  ItemTitle,
} from "@/components/ui/item";
import { Spinner } from "@/components/ui/spinner";
import { formatRupiah } from "@/lib/utils";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Controller, useForm, useWatch } from "react-hook-form";
import { z } from "zod";

export interface AddRabItemDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  projectId: string;
}

const formSchema = z.object({
  project_id: z.string().min(1, "Proyek wajib dipilih."),
  ahsp_id: z.string().min(1, "AHSP wajib dipilih."),
  volume_id: z.string().min(1, "Volume take-off wajib dipilih."),
});

type FormValues = z.infer<typeof formSchema>;

export function AddRabItemDialog({
  open,
  onOpenChange,
  projectId,
}: AddRabItemDialogProps) {
  const queryClient = useQueryClient();

  const { data: projectsData } = useQuery({
    ...listProjectsOptions({ query: { page_size: 100 } }),
    enabled: open,
  });
  const projects = projectsData?.data ?? [];
  const projectItems = projects.map((p) => ({
    value: String(p.id),
    label: `${p.name}${p.section ? ` (${p.section})` : ""}`,
  }));

  const { data: ahspData } = useQuery({
    ...listAhspsOptions({}),
    enabled: open,
  });
  const ahsps = ahspData?.data ?? [];
  const ahspItems = ahsps.map((a) => ({
    value: a.id,
    label: a.work_item,
    description: `${a.code} · ${a.unit} · ${formatRupiah(Number(a.unit_price_of_work))}`,
  }));

  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      project_id: projectId,
      ahsp_id: "",
      volume_id: "",
    },
  });

  const {
    control,
    handleSubmit,
    reset,
    setValue,
    setError,
    formState: { errors, isSubmitting },
  } = form;

  const selectedProjectId = useWatch({ control, name: "project_id" });

  const { data: volumeRows = [] } = useQuery({
    ...listVolumesOptions({ path: { id: selectedProjectId } }),
    enabled: open && !!selectedProjectId,
  });
  const volumeItems = volumeRows.map((v) => ({
    value: v.id,
    label: `${v.work_item} — ${v.total_quantity} ${v.unit}`,
  }));

  useEffect(() => {
    if (open) {
      reset({ project_id: projectId, ahsp_id: "", volume_id: "" });
    }
  }, [open, projectId, reset]);

  useEffect(() => {
    setValue("volume_id", "");
  }, [selectedProjectId, setValue]);

  const createMut = useMutation(createRabItemMutation());
  const isPending = isSubmitting || createMut.isPending;

  const onSubmit = async (values: FormValues) => {
    const ahsp = ahsps.find((a) => a.id === values.ahsp_id);
    const volumeRow = volumeRows.find((v) => v.id === values.volume_id);
    if (!ahsp || !volumeRow) {
      setError("root", { message: "AHSP atau volume take-off tidak ditemukan." });
      return;
    }

    try {
      await createMut.mutateAsync({
        path: { id: values.project_id },
        body: {
          boq_item_id: volumeRow.boq_item_id,
          group: volumeRow.group,
          work_item: ahsp.work_item,
          unit: ahsp.unit,
          unit_price: ahsp.unit_price_of_work,
          volume: volumeRow.total_quantity,
        },
      });
      await queryClient.invalidateQueries();
      onOpenChange(false);
    } catch (err: any) {
      setError("root", {
        message: err?.message || "Gagal menambahkan baris RAB.",
      });
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        {open && (
          <>
            <DialogHeader>
              <DialogTitle>Tambah Item RAB</DialogTitle>
              <DialogDescription>
                Tambahkan baris rencana anggaran biaya proyek.
              </DialogDescription>
            </DialogHeader>

            {errors.root?.message && (
              <Alert variant="destructive">
                <AlertDescription>{errors.root.message}</AlertDescription>
              </Alert>
            )}

            <div className="flex flex-col gap-4">
              <form id="rab-item-form" onSubmit={handleSubmit(onSubmit)}>
                <FieldGroup>
                  <Controller
                    name="project_id"
                    control={control}
                    render={({ field, fieldState }) => (
                      <Field data-invalid={fieldState.invalid}>
                        <FieldLabel htmlFor="rab-project">Proyek</FieldLabel>
                        <Combobox
                          value={field.value || null}
                          onValueChange={(value) =>
                            field.onChange(value ?? "")
                          }
                        >
                          <ComboboxInput
                            id="rab-project"
                            className="w-full"
                            placeholder="Cari proyek..."
                            aria-invalid={fieldState.invalid}
                          />
                          <ComboboxContent>
                            <ComboboxEmpty>
                              Proyek tidak ditemukan
                            </ComboboxEmpty>
                            <ComboboxList>
                              {projectItems.map((p) => (
                                <ComboboxItem key={p.value} value={p.value}>
                                  {p.label}
                                </ComboboxItem>
                              ))}
                            </ComboboxList>
                          </ComboboxContent>
                        </Combobox>
                        {fieldState.invalid && (
                          <FieldError errors={[fieldState.error]} />
                        )}
                      </Field>
                    )}
                  />

                  <Controller
                    name="ahsp_id"
                    control={control}
                    render={({ field, fieldState }) => (
                      <Field data-invalid={fieldState.invalid}>
                        <FieldLabel htmlFor="rab-ahsp">AHSP</FieldLabel>
                        <Combobox
                          value={field.value || null}
                          onValueChange={(value) =>
                            field.onChange(value ?? "")
                          }
                        >
                          <ComboboxInput
                            id="rab-ahsp"
                            className="w-full"
                            placeholder="Cari AHSP..."
                            aria-invalid={fieldState.invalid}
                          />
                          <ComboboxContent>
                            <ComboboxEmpty>
                              AHSP tidak ditemukan
                            </ComboboxEmpty>
                            <ComboboxList>
                              {ahspItems.map((a) => (
                                <ComboboxItem
                                  key={a.value}
                                  value={a.value}
                                  render={<Item size="sm" />}
                                >
                                  <ItemContent>
                                    <ItemTitle>{a.label}</ItemTitle>
                                    <ItemDescription>
                                      {a.description}
                                    </ItemDescription>
                                  </ItemContent>
                                </ComboboxItem>
                              ))}
                            </ComboboxList>
                          </ComboboxContent>
                        </Combobox>
                        {fieldState.invalid && (
                          <FieldError errors={[fieldState.error]} />
                        )}
                      </Field>
                    )}
                  />

                  <Controller
                    name="volume_id"
                    control={control}
                    render={({ field, fieldState }) => (
                      <Field data-invalid={fieldState.invalid}>
                        <FieldLabel htmlFor="rab-volume">
                          Volume Take-off
                        </FieldLabel>
                        <Combobox
                          value={field.value || null}
                          onValueChange={(value) =>
                            field.onChange(value ?? "")
                          }
                        >
                          <ComboboxInput
                            id="rab-volume"
                            className="w-full"
                            placeholder="Cari volume take-off..."
                            aria-invalid={fieldState.invalid}
                          />
                          <ComboboxContent>
                            <ComboboxEmpty>
                              Volume tidak ditemukan
                            </ComboboxEmpty>
                            <ComboboxList>
                              {volumeItems.map((v) => (
                                <ComboboxItem key={v.value} value={v.value}>
                                  {v.label}
                                </ComboboxItem>
                              ))}
                            </ComboboxList>
                          </ComboboxContent>
                        </Combobox>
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
                  form="rab-item-form"
                  disabled={isPending}
                >
                  {isPending && <Spinner data-icon="inline-start" />}
                  Simpan Item
                </Button>
              </DialogFooter>
            </div>
          </>
        )}
      </DialogContent>
    </Dialog>
  );
}
