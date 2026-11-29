import {
  createRabItemMutation,
  getProjectBoqOptions,
  listAhspsOptions,
} from "@/api/@tanstack/react-query.gen";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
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
import { Spinner } from "@/components/ui/spinner";
import { formatRupiah } from "@/lib/utils";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Controller, useForm, useWatch } from "react-hook-form";
import { z } from "zod";

export interface AddRabItemDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  projectId: string;
  groups: Array<{ value: string; label: string }>;
}

const formSchema = z.object({
  boq_item_id: z.string().optional(),
  group: z.string().optional(),
  work_item: z.string().trim().min(1, "Item pekerjaan wajib diisi."),
  unit: z.string().trim().min(1, "Satuan wajib diisi."),
  volume: z.string().min(1, "Volume wajib diisi."),
  unit_price: z.string(),
});

type FormValues = z.infer<typeof formSchema>;

function AddRabItemForm({
  projectId,
  groups,
  onClose,
}: {
  projectId: string;
  groups: Array<{ value: string; label: string }>;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const { data: boqItems = [] } = useQuery({
    ...getProjectBoqOptions({ path: { id: projectId } }),
    enabled: !!projectId,
  });
  const { data: ahsps = [] } = useQuery({
    ...listAhspsOptions({}),
  });

  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      boq_item_id: "",
      group: "",
      work_item: "",
      unit: "",
      volume: "1",
      unit_price: "0",
    },
  });

  const {
    control,
    handleSubmit,
    setValue,
    setError,
    formState: { errors, isSubmitting },
  } = form;

  const volume = useWatch({ control, name: "volume" });
  const unitPrice = useWatch({ control, name: "unit_price" });

  const createMut = useMutation(createRabItemMutation());
  const isPending = isSubmitting || createMut.isPending;

  const handleSelectBoqItem = (boqId: string) => {
    setValue("boq_item_id", boqId);
    const boq = boqItems.find((b) => b.id === boqId);
    if (!boq) return;

    setValue("group", boq.group || "");
    setValue("work_item", boq.work_item);
    setValue("unit", boq.unit);
    setValue("volume", boq.planned_volume);

    if (boq.ahsp_id) {
      const ahsp = ahsps.find((a) => a.id === boq.ahsp_id);
      if (ahsp) setValue("unit_price", ahsp.unit_price_of_work);
    }
  };

  const onSubmit = async (values: FormValues) => {
    try {
      await createMut.mutateAsync({
        path: { id: projectId },
        body: {
          boq_item_id: values.boq_item_id || undefined,
          group: values.group || undefined,
          work_item: values.work_item.trim(),
          unit: values.unit.trim(),
          volume: values.volume || "0",
          unit_price: values.unit_price.replace(/\D/g, "") || "0",
        },
      });
      await queryClient.invalidateQueries();
      onClose();
    } catch (err: any) {
      setError("root", { message: err?.message || "Gagal menambahkan baris RAB." });
    }
  };

  const estimatedTotal = Math.round(
    parseFloat(volume || "0") *
      parseInt(unitPrice.replace(/\D/g, "") || "0", 10),
  );

  return (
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

      <form onSubmit={handleSubmit(onSubmit)} className="flex flex-col gap-4">
        <FieldGroup>
          {boqItems.length > 0 && (
            <Controller
              name="boq_item_id"
              control={control}
              render={({ field, fieldState }) => (
                <Field data-invalid={fieldState.invalid}>
                  <FieldLabel htmlFor="rab-boq">Pilih dari BOQ (Opsional)</FieldLabel>
                  <Select
                    name={field.name}
                    items={boqItems.map((b) => ({
                      value: b.id,
                      label: `${b.work_item} (${b.planned_volume} ${b.unit})`,
                    }))}
                    value={field.value || ""}
                    onValueChange={(val) => {
                      if (val) handleSelectBoqItem(val);
                    }}
                  >
                    <SelectTrigger id="rab-boq" aria-invalid={fieldState.invalid}>
                      <SelectValue placeholder="-- Pilih Item BOQ --" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        {boqItems.map((b) => (
                          <SelectItem key={b.id} value={b.id}>
                            {b.work_item} ({b.planned_volume} {b.unit})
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

          <Controller
            name="group"
            control={control}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid}>
                <FieldLabel htmlFor="rab-group">Grup Pekerjaan</FieldLabel>
                <Select
                  name={field.name}
                  items={groups}
                  value={field.value || ""}
                  onValueChange={field.onChange}
                >
                  <SelectTrigger id="rab-group" aria-invalid={fieldState.invalid}>
                    <SelectValue placeholder="-- Pilih Grup --" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      {groups.map((g) => (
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
            name="work_item"
            control={control}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid}>
                <FieldLabel htmlFor="rab-item">Item Pekerjaan</FieldLabel>
                <Input
                  {...field}
                  id="rab-item"
                  aria-invalid={fieldState.invalid}
                  placeholder="Uraian pekerjaan..."
                />
                {fieldState.invalid && (
                  <FieldError errors={[fieldState.error]} />
                )}
              </Field>
            )}
          />

          <div className="grid grid-cols-2 gap-4">
            <Controller
              name="unit"
              control={control}
              render={({ field, fieldState }) => (
                <Field data-invalid={fieldState.invalid}>
                  <FieldLabel htmlFor="rab-unit">Satuan</FieldLabel>
                  <Input
                    {...field}
                    id="rab-unit"
                    aria-invalid={fieldState.invalid}
                    placeholder="m3, ls, unit..."
                  />
                  {fieldState.invalid && (
                    <FieldError errors={[fieldState.error]} />
                  )}
                </Field>
              )}
            />
            <Controller
              name="volume"
              control={control}
              render={({ field, fieldState }) => (
                <Field data-invalid={fieldState.invalid}>
                  <FieldLabel htmlFor="rab-vol">Volume</FieldLabel>
                  <Input
                    {...field}
                    id="rab-vol"
                    type="number"
                    step="0.0001"
                    aria-invalid={fieldState.invalid}
                  />
                  {fieldState.invalid && (
                    <FieldError errors={[fieldState.error]} />
                  )}
                </Field>
              )}
            />
          </div>

          <Controller
            name="unit_price"
            control={control}
            render={({ field, fieldState }) => (
              <Field data-invalid={fieldState.invalid}>
                <FieldLabel htmlFor="rab-price">Harga Satuan (Rp)</FieldLabel>
                <Input
                  {...field}
                  id="rab-price"
                  aria-invalid={fieldState.invalid}
                  placeholder="Harga satuan..."
                />
                {fieldState.invalid && (
                  <FieldError errors={[fieldState.error]} />
                )}
              </Field>
            )}
          />

          <Card>
            <CardContent>
              <div className="flex items-center justify-between text-xs text-muted-foreground">
                <span>Estimasi Total:</span>
                <strong className="text-sm font-bold text-foreground">
                  {formatRupiah(estimatedTotal)}
                </strong>
              </div>
            </CardContent>
          </Card>
        </FieldGroup>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={onClose}>
            Batal
          </Button>
          <Button type="submit" disabled={isPending}>
            {isPending && <Spinner data-icon="inline-start" />}
            Simpan Item
          </Button>
        </DialogFooter>
      </form>
    </>
  );
}

export function AddRabItemDialog({
  open,
  onOpenChange,
  projectId,
  groups,
}: AddRabItemDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        {open && (
          <AddRabItemForm
            projectId={projectId}
            groups={groups}
            onClose={() => onOpenChange(false)}
          />
        )}
      </DialogContent>
    </Dialog>
  );
}
