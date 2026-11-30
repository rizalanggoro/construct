import type { VolumeRowDto } from "@/api/types.gen";
import { FormulaBadge } from "@/components/formula-badge";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { formatDecimal } from "@/lib/utils";
import { renderDimensions } from "@/lib/volume";
import { X } from "lucide-react";

export interface VolumeDetailDialogProps {
  row: VolumeRowDto | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  groupLabel?: string;
}

export function VolumeDetailDialog({
  row,
  open,
  onOpenChange,
  groupLabel,
}: VolumeDetailDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{row?.work_item || "Detail Volume"}</DialogTitle>
          <DialogDescription>{groupLabel || "-"}</DialogDescription>
        </DialogHeader>

        <div className="flex flex-col divide-y divide-border/60 rounded-lg border bg-muted/20 text-sm">
          <div className="flex items-center justify-between gap-4 px-4 py-2.5">
            <span className="text-muted-foreground">Metode / Rumus</span>
            {row && <FormulaBadge formula={row.formula} />}
          </div>
          <div className="flex items-center justify-between gap-4 px-4 py-2.5">
            <span className="text-muted-foreground">Vol Rencana</span>
            <span className="text-foreground">
              {formatDecimal(row?.planned_volume)} {row?.unit}
            </span>
          </div>
          <div className="flex items-center justify-between gap-4 px-4 py-2.5">
            <span className="text-muted-foreground">Tanggal</span>
            <span className="text-foreground">{row?.date || "-"}</span>
          </div>
          <div className="flex items-center justify-between gap-4 px-4 py-2.5">
            <span className="text-muted-foreground">Dimensi Pengukuran</span>
            <span className="text-foreground">
              {row ? renderDimensions(row) : "-"}
            </span>
          </div>
          <div className="flex items-center justify-between gap-4 px-4 py-2.5">
            <span className="text-muted-foreground">Kuantitas</span>
            <span className="text-foreground">
              {formatDecimal(row?.quantity)}
            </span>
          </div>
          <div className="flex items-center justify-between gap-4 px-4 py-2.5">
            <span className="text-muted-foreground">Satuan / Berat</span>
            <span className="text-foreground">
              {formatDecimal(row?.unit_weight)}
            </span>
          </div>
          <div className="flex items-center justify-between gap-4 px-4 py-2.5">
            <span className="text-muted-foreground">Total Kuantitas</span>
            <span className="font-semibold text-foreground">
              {formatDecimal(row?.total_quantity)}
            </span>
          </div>
          <div className="flex items-start justify-between gap-4 px-4 py-2.5">
            <span className="shrink-0 text-muted-foreground">Deskripsi</span>
            <span className="text-right text-foreground">
              {row?.description || "-"}
            </span>
          </div>
        </div>

        <DialogFooter>
          <Button
            variant="outline"
            size="sm"
            onClick={() => onOpenChange(false)}
          >
            <X data-icon="inline-start" />
            Tutup
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
