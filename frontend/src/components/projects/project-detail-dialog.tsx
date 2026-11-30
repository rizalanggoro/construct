import {
  getCostEstimateOptions,
  getProjectOptions,
} from "@/api/@tanstack/react-query.gen";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { formatRupiah } from "@/lib/utils";
import { useQuery } from "@tanstack/react-query";
import { Check } from "lucide-react";
import { PROGRESS_STAGES } from "./constants";

export interface ProjectDetailDialogProps {
  projectId: string;
  open: boolean;
  onClose: () => void;
}

export function ProjectDetailDialog({
  projectId,
  open,
  onClose,
}: ProjectDetailDialogProps) {
  const { data: detail } = useQuery({
    ...getProjectOptions({ path: { id: projectId } }),
    enabled: open && !!projectId,
  });
  const { data: cost } = useQuery({
    ...getCostEstimateOptions({ path: { id: projectId } }),
    enabled: open && !!projectId,
  });

  const project = detail?.data;
  if (!project) return null;

  return (
    <Dialog open={open} onOpenChange={(val) => !val && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>
            <span>{project.name}</span>
            <Badge variant="outline">
              {project.section || "Umum"} · {project.plant || "Lokasi"}
            </Badge>
          </DialogTitle>
          <DialogDescription>
            Ringkasan estimasi biaya dan tahapan progres proyek.
          </DialogDescription>
        </DialogHeader>

        {/* Financial Breakdown (Vertical Stack) */}
        <div className="flex flex-col gap-4">
          <div className="flex flex-col divide-y divide-border/60 rounded-lg border bg-muted/20 text-sm">
            <div className="flex items-center justify-between px-4 py-2.5">
              <span className="text-muted-foreground">Anggaran</span>
              <span className="font-semibold text-foreground">
                {formatRupiah(cost?.budget ?? project.budget)}
              </span>
            </div>
            <div className="flex items-center justify-between px-4 py-2.5">
              <span className="text-muted-foreground">RAB (Rencana)</span>
              <span className="font-medium text-foreground">
                {formatRupiah(cost?.rab ?? "0")}
              </span>
            </div>
            <div className="flex items-center justify-between px-4 py-2.5">
              <span className="text-muted-foreground">SPB (Terbayar)</span>
              <span className="font-medium text-foreground">
                {formatRupiah(cost?.spb ?? "0")}
              </span>
            </div>
            <div className="flex items-center justify-between px-4 py-2.5 bg-muted/30">
              <span className="text-muted-foreground">
                Selisih (Anggaran - RAB)
              </span>
              <span className="font-semibold text-foreground">
                {formatRupiah(cost?.variance ?? "0")}
              </span>
            </div>
            <div className="flex items-center justify-between px-4 py-2.5 bg-muted/30">
              <span className="text-muted-foreground">
                Sisa Anggaran (Anggaran - SPB)
              </span>
              <span className="font-semibold text-emerald-600 dark:text-emerald-400">
                {formatRupiah(cost?.sisa ?? "0")}
              </span>
            </div>
          </div>

          {/* Project Details */}
          {(project.implementation_plan || project.note) && (
            <div className="flex flex-col gap-1.5 text-xs text-muted-foreground px-1">
              {project.implementation_plan && (
                <div>
                  <span className="font-medium text-foreground">
                    Tanggal Rencana:
                  </span>{" "}
                  {project.implementation_plan}
                </div>
              )}
              {project.note && (
                <div>
                  <span className="font-medium text-foreground">Catatan:</span>{" "}
                  {project.note}
                </div>
              )}
            </div>
          )}

          {/* Read-Only Progress Stages Status */}
          <div className="flex flex-col gap-2">
            <span className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
              Tahapan Progres
            </span>
            <div className="flex flex-wrap items-center gap-2 pt-1">
              {PROGRESS_STAGES.map((s) => {
                const isDone = Boolean((project as any)[s.key]);
                return isDone ? (
                  <Badge key={s.key} variant="secondary">
                    <Check className="size-3.5 stroke-[2.5]" />
                    <span>{s.label}</span>
                  </Badge>
                ) : (
                  <Badge key={s.key} variant="outline">
                    <span className="size-1.5 rounded-full bg-muted-foreground/40" />
                    <span>{s.label}</span>
                  </Badge>
                );
              })}
            </div>
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" size="sm" onClick={onClose}>
            Tutup
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
