import type { RabItemDto } from "@/api";
import {
  createRabItemMutation,
  listAhspsOptions,
  listGroupsOptions,
  listVolumesOptions,
  updateRabItemMutation,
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
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Spinner } from "@/components/ui/spinner";
import { formatRupiah } from "@/lib/utils";
import { useActiveProject } from "@/stores";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

export interface UpsertRabItemDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /** Baris RAB yang diedit. Tanpa ini, dialog ber-mode tambah. */
  item?: RabItemDto;
}

const formSchema = z.object({
  group: z.string().min(1, "Grup pekerjaan wajib dipilih."),
  ahsp_id: z.string().min(1, "AHSP wajib dipilih."),
  volume_id: z.string().min(1, "Volume take-off wajib dipilih."),
});

type FormValues = z.infer<typeof formSchema>;

const emptyValues: FormValues = { group: "", ahsp_id: "", volume_id: "" };

export function UpsertRabItemDialog({
  open,
  onOpenChange,
  item,
}: UpsertRabItemDialogProps) {
  const queryClient = useQueryClient();
  const activeProjectId = useActiveProject()?.id || "";
  const isEdit = Boolean(item);

  const { data: groups = [] } = useQuery({
    ...listGroupsOptions(),
    enabled: open,
  });
  const groupItems = groups.map((g) => ({
    value: g.code,
    label: `${g.code} — ${g.name}`,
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

  const { data: volumeRows = [] } = useQuery({
    ...listVolumesOptions({ path: { id: activeProjectId } }),
    enabled: open && !!activeProjectId,
  });
  const volumeItems = volumeRows.map((v) => ({
    value: v.id,
    label: `${v.work_item} — ${v.total_quantity} ${v.unit}`,
  }));

  const {
    control,
    handleSubmit,
    reset,
    setValue,
    getValues,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: emptyValues,
  });

  useEffect(() => {
    if (open) reset(item ? { ...emptyValues, group: item.group } : emptyValues);
  }, [open, item, reset]);

  // Saat edit, data katalog baru tersedia setelah query selesai — cocokkan
  // baris RAB ke AHSP (work_item + unit) dan volume (boq_item_id).
  useEffect(() => {
    if (!open || !item) return;
    const values = getValues();
    if (!values.ahsp_id) {
      const ahsp =
        ahsps.find(
          (a) => a.work_item === item.work_item && a.unit === item.unit,
        ) ?? ahsps.find((a) => a.work_item === item.work_item);
      if (ahsp) setValue("ahsp_id", ahsp.id);
    }
    if (!values.volume_id) {
      const volume =
        volumeRows.find((v) => v.boq_item_id === item.boq_item_id) ??
        volumeRows.find((v) => v.work_item === item.work_item);
      if (volume) setValue("volume_id", volume.id);
    }
  }, [open, item, ahsps, volumeRows, getValues, setValue]);

  const createMut = useMutation(createRabItemMutation());
  const updateMut = useMutation(updateRabItemMutation());
  const isPending = isSubmitting || createMut.isPending || updateMut.isPending;

  const onSubmit = async (values: FormValues) => {
    if (!activeProjectId) {
      setError("root", { message: "Pilih proyek aktif terlebih dahulu." });
      return;
    }

    const ahsp = ahsps.find((a) => a.id === values.ahsp_id);
    const volumeRow = volumeRows.find((v) => v.id === values.volume_id);
    if (!ahsp || !volumeRow) {
      setError("root", { message: "AHSP atau volume take-off tidak ditemukan." });
      return;
    }

    const body = {
      group: values.group || undefined,
      work_item: ahsp.work_item,
      unit: ahsp.unit,
      unit_price: ahsp.unit_price_of_work,
      volume: volumeRow.total_quantity,
    };

    try {
      if (item) {
        await updateMut.mutateAsync({ path: { id: item.id }, body });
      } else {
        await createMut.mutateAsync({
          path: { id: activeProjectId },
          body: { ...body, boq_item_id: volumeRow.boq_item_id },
        });
      }
      await queryClient.invalidateQueries();
      onOpenChange(false);
    } catch (err: any) {
      setError("root", {
        message:
          err?.message ||
          (item ? "Gagal mengubah baris RAB." : "Gagal menambahkan baris RAB."),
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
                {isEdit ? "Ubah Item RAB" : "Tambah Item RAB"}
              </DialogTitle>
              <DialogDescription>
                {isEdit
                  ? "Ubah grup, AHSP, dan volume take-off baris RAB."
                  : "Tambahkan baris rencana anggaran biaya proyek."}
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
                    name="group"
                    control={control}
                    render={({ field, fieldState }) => (
                      <Field data-invalid={fieldState.invalid}>
                        <FieldLabel htmlFor="rab-group">
                          Grup Pekerjaan
                        </FieldLabel>
                        <Select
                          items={groupItems}
                          value={field.value}
                          onValueChange={(val) => {
                            if (val) field.onChange(val);
                          }}
                        >
                          <SelectTrigger id="rab-group">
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
                          onValueChange={(value) => field.onChange(value ?? "")}
                        >
                          <ComboboxInput
                            id="rab-ahsp"
                            className="w-full"
                            placeholder="Cari AHSP..."
                            aria-invalid={fieldState.invalid}
                          />
                          <ComboboxContent>
                            <ComboboxEmpty>AHSP tidak ditemukan</ComboboxEmpty>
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
                          onValueChange={(value) => field.onChange(value ?? "")}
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
                <Button type="submit" form="rab-item-form" disabled={isPending}>
                  {isPending && <Spinner data-icon="inline-start" />}
                  {isEdit ? "Simpan Perubahan" : "Simpan Item"}
                </Button>
              </DialogFooter>
            </div>
          </>
        )}
      </DialogContent>
    </Dialog>
  );
}
