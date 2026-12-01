import { RabForm } from "@/components/rab";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";

const rabEditSearchSchema = z.object({
  projectId: z.string().optional(),
  keyword: z.string().optional(),
  ahspKeyword: z.string().optional(),
  volumeKeyword: z.string().optional(),
});

export const Route = createFileRoute("/rab/$id/edit/")({
  component: RabEditPage,
  validateSearch: rabEditSearchSchema,
});

function RabEditPage() {
  const navigate = useNavigate();
  const { id } = Route.useParams();
  const { projectId, keyword, ahspKeyword, volumeKeyword } = Route.useSearch();

  const setAhspKeyword = (value?: string) =>
    navigate({
      search: ((prev: any) => ({ ...prev, ahspKeyword: value })) as any,
      replace: true,
    });

  const setVolumeKeyword = (value?: string) =>
    navigate({
      search: ((prev: any) => ({ ...prev, volumeKeyword: value })) as any,
      replace: true,
    });

  return (
    <RabForm
      id={id}
      projectId={projectId}
      keyword={keyword}
      ahspKeyword={ahspKeyword}
      volumeKeyword={volumeKeyword}
      onAhspKeywordChange={setAhspKeyword}
      onVolumeKeywordChange={setVolumeKeyword}
    />
  );
}
