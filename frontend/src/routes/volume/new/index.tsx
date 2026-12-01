import { VolumeForm } from "@/components/volume";
import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";

const volumeNewSearchSchema = z.object({
  projectId: z.string().optional(),
  keyword: z.string().optional(),
});

export const Route = createFileRoute("/volume/new/")({
  component: VolumeNewPage,
  validateSearch: volumeNewSearchSchema,
});

function VolumeNewPage() {
  const { projectId, keyword } = Route.useSearch();
  return <VolumeForm projectId={projectId} keyword={keyword} />;
}
