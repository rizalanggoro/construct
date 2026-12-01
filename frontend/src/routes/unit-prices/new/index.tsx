import { UnitPriceForm } from "@/components/unit-prices";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/unit-prices/new/")({
  component: UnitPriceNewPage,
});

function UnitPriceNewPage() {
  return <UnitPriceForm />;
}
