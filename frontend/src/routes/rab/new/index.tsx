import { RabForm } from "@/components/rab";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";

const rabNewSearchSchema = z.object({
  projectId: z.string().optional(),
  q: z.string().optional(),
  ahspQ: z.string().optional(),
  volumeQ: z.string().optional(),
});

export const Route = createFileRoute("/rab/new/")({
  component: RabNewPage,
  validateSearch: rabNewSearchSchema,
});

function RabNewPage() {
  const navigate = useNavigate();
  const { projectId, q, ahspQ, volumeQ } = Route.useSearch();

  const setAhspQ = (value?: string) =>
    navigate({
      search: ((prev: any) => ({ ...prev, ahspQ: value })) as any,
      replace: true,
    });

  const setVolumeQ = (value?: string) =>
    navigate({
      search: ((prev: any) => ({ ...prev, volumeQ: value })) as any,
      replace: true,
    });

  return (
    <RabForm
      projectId={projectId}
      q={q}
      ahspQ={ahspQ}
      volumeQ={volumeQ}
      onAhspQChange={setAhspQ}
      onVolumeQChange={setVolumeQ}
    />
  );
}
