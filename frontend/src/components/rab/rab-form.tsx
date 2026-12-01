import {
  createRabItemMutation,
  getProjectRabOptions,
  listAhspsInfiniteOptions,
  listVolumesOptions,
  updateRabItemMutation,
} from "@/api/@tanstack/react-query.gen";
import type { AhspListRes } from "@/api/types.gen";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/ui/empty";
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from "@/components/ui/input-group";
import {
  Item,
  ItemContent,
  ItemDescription,
  ItemTitle,
} from "@/components/ui/item";
import { Spinner } from "@/components/ui/spinner";
import { formatDecimal, formatRupiah } from "@/lib/utils";
import { useActiveProject, useRabDraftStore } from "@/stores";
import { zodResolver } from "@hookform/resolvers/zod";
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Save, Search } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Controller, useForm, useWatch } from "react-hook-form";
import { z } from "zod";

const formSchema = z.object({
  ahsp_id: z.string().min(1, "AHSP wajib dipilih."),
  volume_id: z.string().min(1, "Volume take-off wajib dipilih."),
});

type FormValues = z.infer<typeof formSchema>;

const emptyValues: FormValues = { ahsp_id: "", volume_id: "" };

export interface RabFormProps {
  id?: string;
  projectId?: string;
  keyword?: string;
  ahspKeyword?: string;
  volumeKeyword?: string;
  onAhspKeywordChange?: (value?: string) => void;
  onVolumeKeywordChange?: (value?: string) => void;
}

export function RabForm({
  id,
  projectId,
  keyword,
  ahspKeyword,
  volumeKeyword,
  onAhspKeywordChange,
  onVolumeKeywordChange,
}: RabFormProps) {
  const isEdit = Boolean(id);
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const activeProjectId = projectId || useActiveProject()?.id || "";
  const savedDraft = !isEdit ? useRabDraftStore.getState().draft : null;
  const skipDraftSave = useRef(false);

  const [ahspKeyworduery, setAhspQuery] = useState(ahspKeyword ?? "");
  const [volumeKeyworduery, setVolumeQuery] = useState(volumeKeyword ?? "");

  useEffect(() => {
    setAhspQuery(ahspKeyword ?? "");
  }, [ahspKeyword]);

  useEffect(() => {
    setVolumeQuery(volumeKeyword ?? "");
  }, [volumeKeyword]);

  useEffect(() => {
    if (ahspKeyworduery === (ahspKeyword ?? "")) return;
    const timer = setTimeout(
      () => onAhspKeywordChange?.(ahspKeyworduery || undefined),
      300,
    );
    return () => clearTimeout(timer);
  }, [ahspKeyworduery, ahspKeyword, onAhspKeywordChange]);

  useEffect(() => {
    if (volumeKeyworduery === (volumeKeyword ?? "")) return;
    const timer = setTimeout(
      () => onVolumeKeywordChange?.(volumeKeyworduery || undefined),
      300,
    );
    return () => clearTimeout(timer);
  }, [volumeKeyworduery, volumeKeyword, onVolumeKeywordChange]);

  const {
    data: ahspPages,
    hasNextPage: hasMoreAhsps,
    fetchNextPage: fetchMoreAhsps,
    isFetchingNextPage: isFetchingMoreAhsps,
  } = useInfiniteQuery({
    ...listAhspsInfiniteOptions({
      query: {
        keyword: ahspKeyword || undefined,
        page: 1,
        page_size: 10,
      },
    }),
    initialPageParam: 1,
    getNextPageParam: (lastPage: AhspListRes, allPages: AhspListRes[]) => {
      const total = lastPage.total ?? 0;
      return allPages.length * 10 < total ? allPages.length + 1 : undefined;
    },
  });
  const ahsps = ahspPages?.pages.flatMap((page) => page.data) ?? [];
  const ahspItems = ahsps.map((a) => ({
    value: a.id,
    label: a.work_item,
    description: `${a.code} · ${a.unit} · ${formatRupiah(Number(a.unit_price_of_work))}`,
  }));

  const { data: volumeRows = [] } = useQuery({
    ...listVolumesOptions({
      path: { id: activeProjectId },
      query: { keyword: volumeKeyword || undefined },
    }),
    enabled: !!activeProjectId,
  });
  const volumeItems = volumeRows.map((v) => ({
    value: v.id,
    label: `${v.work_item} — ${formatDecimal(v.total_quantity)} ${v.unit}`,
    description: v.group || "-",
  }));

  const { data: rabData, isLoading: isLoadingRow } = useQuery({
    ...getProjectRabOptions({ path: { id: activeProjectId } }),
    enabled: isEdit && Boolean(activeProjectId),
  });
  const row = rabData?.items.find((entry) => entry.id === id);

  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: savedDraft?.values ?? emptyValues,
  });

  const {
    control,
    handleSubmit,
    reset,
    setValue,
    getValues,
    setError,
    formState: { errors, isSubmitting },
  } = form;

  useEffect(() => {
    if (row) reset(emptyValues);
  }, [row, reset]);

  useEffect(() => {
    if (!isEdit || !row) return;
    const values = getValues();
    if (!values.ahsp_id) {
      const ahsp =
        ahsps.find(
          (a) => a.work_item === row.work_item && a.unit === row.unit,
        ) ?? ahsps.find((a) => a.work_item === row.work_item);
      if (ahsp) setValue("ahsp_id", ahsp.id);
      else if (!ahspKeyworduery) setAhspQuery(row.work_item);
    }
    if (!values.volume_id) {
      const volume =
        volumeRows.find((v) => v.id === row.volume_id) ??
        volumeRows.find((v) => v.work_item === row.work_item);
      if (volume) setValue("volume_id", volume.id);
      else if (!volumeKeyworduery) setVolumeQuery(row.work_item);
    }
  }, [
    isEdit,
    row,
    ahsps,
    volumeRows,
    getValues,
    setValue,
    ahspKeyworduery,
    volumeKeyworduery,
  ]);

  useEffect(() => {
    if (isEdit) return;

    let timer: ReturnType<typeof setTimeout> | undefined;
    const schedule = (values: FormValues) => {
      if (skipDraftSave.current) return;
      if (timer) clearTimeout(timer);
      timer = setTimeout(() => {
        useRabDraftStore.getState().saveDraft({ values });
      }, 300);
    };

    const subscription = form.watch((values) => schedule(values as FormValues));
    schedule(form.getValues());

    return () => {
      subscription.unsubscribe();
      if (timer) clearTimeout(timer);
    };
  }, [form, isEdit]);

  const createMut = useMutation(createRabItemMutation());
  const updateMut = useMutation(updateRabItemMutation());
  const isPending = isSubmitting || createMut.isPending || updateMut.isPending;

  const ahspId = useWatch({ control, name: "ahsp_id" });
  const volumeId = useWatch({ control, name: "volume_id" });
  const selectedAhsp = ahsps.find((a) => a.id === ahspId);
  const selectedVolume = volumeRows.find((v) => v.id === volumeId);
  const estimatedTotal =
    selectedAhsp && selectedVolume
      ? Number(selectedAhsp.unit_price_of_work) *
        Number(selectedVolume.total_quantity)
      : 0;

  const goBack = () =>
    navigate({
      to: "/rab",
      search: { projectId: activeProjectId || undefined, keyword },
    });

  const handleCancel = () => {
    if (!isEdit) {
      skipDraftSave.current = true;
      useRabDraftStore.getState().clearDraft();
    }
    goBack();
  };

  const onSubmit = async (values: FormValues) => {
    skipDraftSave.current = true;

    if (!activeProjectId) {
      skipDraftSave.current = false;
      setError("root", { message: "Pilih proyek aktif terlebih dahulu." });
      return;
    }

    const ahsp = ahsps.find((a) => a.id === values.ahsp_id);
    const volumeRow = volumeRows.find((v) => v.id === values.volume_id);
    if (!ahsp || !volumeRow) {
      skipDraftSave.current = false;
      setError("root", {
        message: "AHSP atau volume take-off tidak ditemukan.",
      });
      return;
    }

    const body = {
      group: volumeRow.group || undefined,
      work_item: ahsp.work_item,
      unit: ahsp.unit,
      unit_price: ahsp.unit_price_of_work,
      volume: volumeRow.total_quantity,
      volume_id: volumeRow.id,
    };

    try {
      if (isEdit) {
        await updateMut.mutateAsync({ path: { id: id! }, body });
      } else {
        await createMut.mutateAsync({ path: { id: activeProjectId }, body });
      }
      if (!isEdit) useRabDraftStore.getState().clearDraft();
      await queryClient.invalidateQueries();
      goBack();
    } catch (err: any) {
      if (!isEdit) {
        skipDraftSave.current = false;
        useRabDraftStore.getState().saveDraft({ values });
      }
      setError("root", {
        message:
          err?.message ||
          (isEdit
            ? "Gagal mengubah baris RAB."
            : "Gagal menambahkan baris RAB."),
      });
    }
  };

  if (isEdit && isLoadingRow) {
    return (
      <div className="flex h-64 flex-col items-center justify-center gap-3">
        <Spinner className="size-8" />
        <p className="text-sm text-muted-foreground">Memuat data RAB...</p>
      </div>
    );
  }

  if (isEdit && !row) {
    return (
      <div className="mx-auto flex w-full max-w-xl flex-col gap-4 pb-16">
        <Alert variant="destructive">
          <AlertDescription>Data baris RAB tidak ditemukan.</AlertDescription>
        </Alert>
        <Button
          type="button"
          variant="outline"
          className="self-start"
          onClick={goBack}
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
          {isEdit ? "Ubah Item RAB" : "Tambah Item RAB"}
        </h1>
        <p className="text-xs text-muted-foreground">
          {isEdit
            ? "Pilih AHSP dan volume take-off untuk baris RAB ini."
            : "Pilih AHSP dan volume take-off untuk ditambahkan ke RAB."}
        </p>
      </div>

      {errors.root?.message && (
        <Alert variant="destructive">
          <AlertDescription>{errors.root.message}</AlertDescription>
        </Alert>
      )}

      <div className="flex w-full max-w-xl flex-col gap-6">
        <Card>
          <CardContent>
            <form
              id="rab-item-form"
              onSubmit={handleSubmit(onSubmit)}
              className="flex flex-col gap-4"
            >
              <FieldGroup>
                <Controller
                  name="ahsp_id"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor="rab-ahsp-search">AHSP</FieldLabel>
                      <InputGroup className="w-full">
                        <InputGroupAddon>
                          <Search data-icon="inline-start" />
                        </InputGroupAddon>
                        <InputGroupInput
                          id="rab-ahsp-search"
                          placeholder="Cari AHSP..."
                          value={ahspKeyworduery}
                          onChange={(event) => setAhspQuery(event.target.value)}
                        />
                      </InputGroup>
                      <div className="flex max-h-64 flex-col gap-2 overflow-y-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
                        {ahspItems.length === 0 ? (
                          <Empty>
                            <EmptyHeader>
                              <EmptyTitle>AHSP tidak ditemukan</EmptyTitle>
                              <EmptyDescription>
                                Coba kata kunci lain.
                              </EmptyDescription>
                            </EmptyHeader>
                          </Empty>
                        ) : (
                          ahspItems.map((a) => (
                            <Item
                              key={a.value}
                              size="sm"
                              variant={
                                field.value === a.value ? "muted" : "outline"
                              }
                              render={
                                <button
                                  type="button"
                                  aria-pressed={field.value === a.value}
                                  onClick={() => field.onChange(a.value)}
                                />
                              }
                            >
                              <ItemContent>
                                <ItemTitle>{a.label}</ItemTitle>
                                <ItemDescription>
                                  {a.description}
                                </ItemDescription>
                              </ItemContent>
                            </Item>
                          ))
                        )}
                      </div>
                      {hasMoreAhsps && (
                        <Button
                          type="button"
                          variant="outline"
                          size="sm"
                          className="self-start"
                          onClick={() => fetchMoreAhsps()}
                          disabled={isFetchingMoreAhsps}
                        >
                          {isFetchingMoreAhsps && (
                            <Spinner data-icon="inline-start" />
                          )}
                          Muat lebih banyak
                        </Button>
                      )}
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
                      <FieldLabel htmlFor="rab-volume-search">
                        Volume Take-off
                      </FieldLabel>
                      <InputGroup className="w-full">
                        <InputGroupAddon>
                          <Search data-icon="inline-start" />
                        </InputGroupAddon>
                        <InputGroupInput
                          id="rab-volume-search"
                          placeholder="Cari volume take-off..."
                          value={volumeKeyworduery}
                          onChange={(event) =>
                            setVolumeQuery(event.target.value)
                          }
                        />
                      </InputGroup>
                      <div className="flex max-h-64 flex-col gap-2 overflow-y-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
                        {volumeItems.length === 0 ? (
                          <Empty>
                            <EmptyHeader>
                              <EmptyTitle>Volume tidak ditemukan</EmptyTitle>
                              <EmptyDescription>
                                Coba kata kunci lain.
                              </EmptyDescription>
                            </EmptyHeader>
                          </Empty>
                        ) : (
                          volumeItems.map((v) => (
                            <Item
                              key={v.value}
                              size="sm"
                              variant={
                                field.value === v.value ? "muted" : "outline"
                              }
                              render={
                                <button
                                  type="button"
                                  aria-pressed={field.value === v.value}
                                  onClick={() => field.onChange(v.value)}
                                />
                              }
                            >
                              <ItemContent>
                                <ItemTitle>{v.label}</ItemTitle>
                                <ItemDescription>
                                  {v.description}
                                </ItemDescription>
                              </ItemContent>
                            </Item>
                          ))
                        )}
                      </div>
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />
              </FieldGroup>
            </form>
          </CardContent>
        </Card>

        {selectedAhsp && selectedVolume && (
          <Card>
            <CardContent className="flex flex-col gap-2 text-sm">
              <div className="flex items-center justify-between gap-4">
                <span className="text-muted-foreground">Grup</span>
                <span>{selectedVolume.group || "-"}</span>
              </div>
              <div className="flex items-center justify-between gap-4">
                <span className="text-muted-foreground">Harga satuan</span>
                <span className="font-mono">
                  {formatRupiah(Number(selectedAhsp.unit_price_of_work))}
                </span>
              </div>
              <div className="flex items-center justify-between gap-4">
                <span className="text-muted-foreground">Volume</span>
                <span className="font-mono">
                  {formatDecimal(selectedVolume.total_quantity)}{" "}
                  {selectedVolume.unit}
                </span>
              </div>
              <div className="flex items-center justify-between gap-4 font-medium">
                <span>Estimasi total</span>
                <span className="font-mono text-primary">
                  {formatRupiah(estimatedTotal)}
                </span>
              </div>
            </CardContent>
          </Card>
        )}

        <div className="flex items-center justify-end gap-3">
          <Button
            type="button"
            variant="outline"
            onClick={handleCancel}
            disabled={isPending}
          >
            Batal
          </Button>
          <Button type="submit" form="rab-item-form" disabled={isPending}>
            {isPending ? (
              <Spinner data-icon="inline-start" />
            ) : (
              <Save data-icon="inline-start" />
            )}
            {isPending
              ? "Menyimpan..."
              : isEdit
                ? "Simpan Perubahan"
                : "Simpan Item"}
          </Button>
        </div>
      </div>
    </div>
  );
}
