import { listProjectsOptions } from "@/api/@tanstack/react-query.gen";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from "@/components/ui/input-group";
import { useQuery } from "@tanstack/react-query";
import { Search } from "lucide-react";
import { useState } from "react";

export interface ProjectPickerDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSelect: (projectId: string) => void;
  description?: string;
}

export function ProjectPickerDialog({
  open,
  onOpenChange,
  onSelect,
  description = "Cari proyek untuk melihat datanya.",
}: ProjectPickerDialogProps) {
  const [query, setQuery] = useState("");

  const listQuery = query.trim()
    ? { keyword: query.trim(), page_size: 100 }
    : { page_size: 100 };
  const { data: projectsData } = useQuery({
    ...listProjectsOptions({ query: listQuery }),
  });
  const projects = projectsData?.data ?? [];

  const handleOpenChange = (nextOpen: boolean) => {
    if (!nextOpen) setQuery("");
    onOpenChange(nextOpen);
  };

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Pilih Proyek</DialogTitle>
          <DialogDescription>{description}</DialogDescription>
        </DialogHeader>
        <InputGroup>
          <InputGroupAddon>
            <Search data-icon="inline-start" />
          </InputGroupAddon>
          <InputGroupInput
            placeholder="Cari proyek..."
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            autoFocus
          />
        </InputGroup>
        <div className="max-h-72 overflow-y-auto">
          {projects.length === 0 ? (
            <p className="py-6 text-center text-sm text-muted-foreground">
              Proyek tidak ditemukan.
            </p>
          ) : (
            <div className="flex flex-col gap-1">
              {projects.map((p) => (
                <Button
                  key={p.id}
                  variant="ghost"
                  className="w-full justify-start"
                  onClick={() => {
                    onSelect(String(p.id));
                    handleOpenChange(false);
                  }}
                >
                  {p.name}
                  {p.section ? ` (${p.section})` : ""}
                </Button>
              ))}
            </div>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}
