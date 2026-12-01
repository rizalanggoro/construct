import { VolumeForm } from "@/components/volume";
import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";

const volumeEditSearchSchema = z.object({
  projectId: z.string().optional(),
  keyword: z.string().optional(),
});

export const Route = createFileRoute("/volume/$id/edit/")({
  component: VolumeEditPage,
  validateSearch: volumeEditSearchSchema,
});

function VolumeEditPage() {
  const { id } = Route.useParams();
  const { projectId, keyword } = Route.useSearch();
  return <VolumeForm id={id} projectId={projectId} keyword={keyword} />;
}
