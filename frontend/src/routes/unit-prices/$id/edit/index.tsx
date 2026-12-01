import { UnitPriceForm } from "@/components/unit-prices";
import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";

const unitPriceEditSearchSchema = z.object({
  q: z.string().optional(),
});

export const Route = createFileRoute("/unit-prices/$id/edit/")({
  component: UnitPriceEditPage,
  validateSearch: unitPriceEditSearchSchema,
});

function UnitPriceEditPage() {
  const { id } = Route.useParams();
  const { q } = Route.useSearch();
  return <UnitPriceForm id={id} keyword={q} />;
}
