import {
  createProjectMutation,
  getProjectOptions,
  listProjectPlantsOptions,
  listProjectSectionsOptions,
  updateProjectMutation,
} from "@/api/@tanstack/react-query.gen";
import type { Project } from "@/api/types.gen";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Calendar } from "@/components/ui/calendar";
import { Card, CardContent } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import { toSelectItems } from "@/lib/master-data";
import { buildProjectBody } from "@/lib/project-forms";
import { formatRupiah } from "@/lib/utils";
import { useProjectDraftStore, type ProjectDraftValues } from "@/stores";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { format, parseISO } from "date-fns";
import { id as idLocale } from "date-fns/locale";
import { ChevronDownIcon, Save } from "lucide-react";
import { useEffect, useRef } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";
import { PROGRESS_STAGES, type StageOption } from "./constants";

const formSchema = z.object({
  name: z.string().trim().min(1, "Nama proyek wajib diisi."),
  section: z.string().min(1, "Pilih bagian proyek."),
  plant: z.string().min(1, "Pilih plant proyek."),
  planDate: z.date().optional(),
  budget: z.string(),
  note: z.string(),
  stages: z.array(z.custom<StageOption>()),
});

type FormValues = z.infer<typeof formSchema>;

export interface ProjectFormProps {
  id?: string;
}

function toFormValues(project?: Project | null): FormValues {
  return {
    name: project?.name ?? "",
    section: project?.section ?? "",
    plant: project?.plant ?? "",
    planDate: project?.implementation_plan
      ? new Date(project.implementation_plan)
      : undefined,
    budget: project ? String(project.budget ?? "") : "",
    note: project?.note ?? "",
    stages: project
      ? PROGRESS_STAGES.filter((s) => (project as any)[s.key] === true)
      : [],
  };
}

function toDraftValues(values: FormValues): ProjectDraftValues {
  return {
    name: values.name,
    section: values.section,
    plant: values.plant,
    planDate: values.planDate ? format(values.planDate, "yyyy-MM-dd") : undefined,
    budget: values.budget,
    note: values.note,
    stages: values.stages.map((stage) => stage.key),
  };
}

function fromDraftValues(draft: ProjectDraftValues): FormValues {
  return {
    name: draft.name,
    section: draft.section,
    plant: draft.plant,
    planDate: draft.planDate ? parseISO(draft.planDate) : undefined,
    budget: draft.budget,
    note: draft.note,
    stages: PROGRESS_STAGES.filter((stage) => draft.stages.includes(stage.key)),
  };
}

export function ProjectForm({ id }: ProjectFormProps) {
  const isEdit = Boolean(id);
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const savedDraft = !isEdit ? useProjectDraftStore.getState().draft : null;
  const skipDraftSave = useRef(false);

  const { data: detail, isLoading: isLoadingDetail } = useQuery({
    ...getProjectOptions({ path: { id: id! } }),
    enabled: isEdit,
  });
  const { data: sections = [] } = useQuery({
    ...listProjectSectionsOptions(),
  });
  const { data: plants = [] } = useQuery({
    ...listProjectPlantsOptions(),
  });
  const sectionItems = toSelectItems(sections);
  const plantItems = toSelectItems(plants);

  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: savedDraft
      ? fromDraftValues(savedDraft.values)
      : toFormValues(),
  });

  const {
    control,
    handleSubmit,
    setError,
    reset,
    formState: { errors, isSubmitting },
  } = form;

  const createMut = useMutation(createProjectMutation());
  const updateMut = useMutation(updateProjectMutation());
  const isPending = isSubmitting || createMut.isPending || updateMut.isPending;

  const project = detail?.data;

  useEffect(() => {
    if (project) reset(toFormValues(project));
  }, [project, reset]);

  useEffect(() => {
    if (isEdit) return;

    let timer: ReturnType<typeof setTimeout> | undefined;
    const schedule = (values: FormValues) => {
      if (skipDraftSave.current) return;
      if (timer) clearTimeout(timer);
      timer = setTimeout(() => {
        useProjectDraftStore
          .getState()
          .saveDraft({ values: toDraftValues(values) });
      }, 300);
    };

    const subscription = form.watch((values) => schedule(values as FormValues));
    schedule(form.getValues());

    return () => {
      subscription.unsubscribe();
      if (timer) clearTimeout(timer);
    };
  }, [form, isEdit]);

  const onSubmit = async (values: FormValues) => {
    if (!isEdit) skipDraftSave.current = true;

    const body = buildProjectBody(values, PROGRESS_STAGES);
    try {
      if (isEdit) {
        await updateMut.mutateAsync({ path: { id: id! }, body });
      } else {
        await createMut.mutateAsync({ body });
      }

      if (!isEdit) useProjectDraftStore.getState().clearDraft();
      await queryClient.invalidateQueries();
      navigate({ to: "/projects" });
    } catch (err: any) {
      if (!isEdit) {
        skipDraftSave.current = false;
        useProjectDraftStore
          .getState()
          .saveDraft({ values: toDraftValues(values) });
      }
      setError("root", {
        message:
          err?.message ||
          (isEdit ? "Gagal memperbarui proyek." : "Gagal menyimpan proyek."),
      });
    }
  };

  if (isEdit && isLoadingDetail) {
    return (
      <div className="flex h-64 flex-col items-center justify-center gap-3">
        <Spinner className="size-8" />
        <p className="text-sm text-muted-foreground">Memuat data proyek...</p>
      </div>
    );
  }

  return (
    <div className="mx-auto flex w-full flex-col gap-6 pb-16">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-foreground">
          {isEdit ? "Ubah Proyek" : "Tambah Proyek Baru"}
        </h1>
        <p className="text-xs text-muted-foreground">
          {isEdit
            ? "Ubah data proyek dan perbarui tahapan progres."
            : "Masukkan rincian proyek baru dan tahapan monitoring."}
        </p>
      </div>

      {errors.root?.message && (
        <Alert variant="destructive">
          <AlertDescription>{errors.root.message}</AlertDescription>
        </Alert>
      )}

      <form onSubmit={handleSubmit(onSubmit)} className="flex flex-col gap-6">
        <div className="w-full max-w-xl">
          <Card>
            <CardContent>
              <FieldGroup>
                <Controller
                  name="name"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor={field.name}>Nama Proyek</FieldLabel>
                      <Input
                        {...field}
                        id={field.name}
                        aria-invalid={fieldState.invalid}
                        placeholder="Nama Proyek..."
                      />
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />

                <Controller
                  name="section"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor={field.name}>Bagian</FieldLabel>
                      <Select
                        name={field.name}
                        items={sectionItems}
                        value={field.value}
                        onValueChange={field.onChange}
                      >
                        <SelectTrigger
                          id={field.name}
                          aria-invalid={fieldState.invalid}
                        >
                          <SelectValue placeholder="Pilih Bagian..." />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectGroup>
                            {sectionItems.map((sec) => (
                              <SelectItem key={sec.value} value={sec.value}>
                                {sec.label}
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
                  name="plant"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor={field.name}>Plant</FieldLabel>
                      <Select
                        name={field.name}
                        items={plantItems}
                        value={field.value}
                        onValueChange={field.onChange}
                      >
                        <SelectTrigger
                          id={field.name}
                          aria-invalid={fieldState.invalid}
                        >
                          <SelectValue placeholder="Pilih Plant..." />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectGroup>
                            {plantItems.map((pl) => (
                              <SelectItem key={pl.value} value={pl.value}>
                                {pl.label}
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
                  name="planDate"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor={field.name}>
                        Tanggal Rencana
                      </FieldLabel>
                      <Popover>
                        <PopoverTrigger
                          render={
                            <Button
                              id={field.name}
                              variant="outline"
                              data-empty={!field.value}
                              aria-invalid={fieldState.invalid}
                            >
                              {field.value ? (
                                format(field.value, "PPP", { locale: idLocale })
                              ) : (
                                <span>Pilih tanggal</span>
                              )}
                              <ChevronDownIcon data-icon="inline-end" />
                            </Button>
                          }
                        />
                        <PopoverContent>
                          <Calendar
                            mode="single"
                            selected={field.value}
                            onSelect={field.onChange}
                            defaultMonth={field.value}
                            locale={idLocale}
                            showOutsideDays={false}
                          />
                        </PopoverContent>
                      </Popover>
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />

                <Controller
                  name="budget"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel htmlFor={field.name}>
                        Anggaran (Rp)
                      </FieldLabel>
                      <Input
                        {...field}
                        id={field.name}
                        value={field.value ? formatRupiah(field.value) : ""}
                        onChange={(event) =>
                          field.onChange(event.target.value.replace(/\D/g, ""))
                        }
                        inputMode="numeric"
                        aria-invalid={fieldState.invalid}
                        placeholder="Contoh: Rp150.000.000"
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
                      <FieldLabel htmlFor={field.name}>Catatan</FieldLabel>
                      <Textarea
                        {...field}
                        id={field.name}
                        aria-invalid={fieldState.invalid}
                        placeholder="Catatan tambahan..."
                      />
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />

                <Controller
                  name="stages"
                  control={control}
                  render={({ field, fieldState }) => (
                    <Field data-invalid={fieldState.invalid}>
                      <FieldLabel>Tahapan Progres</FieldLabel>
                      <div className="grid grid-cols-2 gap-x-4 gap-y-2 pt-1">
                        {PROGRESS_STAGES.map((stage) => {
                          const checkboxId = `stage-${stage.key}`;
                          const isChecked = (field.value ?? []).some(
                            (item) => item.key === stage.key,
                          );

                          return (
                            <div
                              key={stage.key}
                              className="flex items-center gap-2"
                            >
                              <Checkbox
                                id={checkboxId}
                                checked={isChecked}
                                aria-invalid={fieldState.invalid}
                                onCheckedChange={(checked) => {
                                  field.onChange(
                                    checked
                                      ? [...(field.value ?? []), stage]
                                      : (field.value ?? []).filter(
                                          (item) => item.key !== stage.key,
                                        ),
                                  );
                                }}
                              />
                              <label
                                htmlFor={checkboxId}
                                className="cursor-pointer text-sm leading-none"
                              >
                                {stage.label}
                              </label>
                            </div>
                          );
                        })}
                      </div>
                      {fieldState.invalid && (
                        <FieldError errors={[fieldState.error]} />
                      )}
                    </Field>
                  )}
                />
              </FieldGroup>
            </CardContent>
          </Card>

          <div className="flex items-center justify-end gap-3 pt-4">
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                if (!isEdit) {
                  skipDraftSave.current = true;
                  useProjectDraftStore.getState().clearDraft();
                }
                navigate({ to: "/projects" });
              }}
              disabled={isPending}
            >
              Batal
            </Button>
            <Button type="submit" variant="default" disabled={isPending}>
              {isPending ? (
                <Spinner data-icon="inline-start" />
              ) : (
                <Save data-icon="inline-start" />
              )}
              {isPending
                ? "Menyimpan..."
                : isEdit
                  ? "Simpan Perubahan"
                  : "Simpan Proyek"}
            </Button>
          </div>
        </div>
      </form>
    </div>
  );
}
