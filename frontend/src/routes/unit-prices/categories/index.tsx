import {
  deleteUnitPriceCategoryMutation,
  listUnitPriceCategoriesOptions,
  listUnitPricesOptions,
} from "@/api/@tanstack/react-query.gen";
import type { UnitPriceCategoryDto } from "@/api/types.gen";
import { DataTableColumnPicker } from "@/components/data-table";
import {
  UnitPriceCategoryTable,
  UpsertUnitPriceCategoryDialog,
  unitPriceCategoryColumns,
} from "@/components/unit-prices";
import { Button } from "@/components/ui/button";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from "@/components/ui/input-group";
import { useAuth } from "@/stores";
import { toastError } from "@/lib/toast";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { Plus, Search } from "lucide-react";
import { useEffect, useState } from "react";
import { z } from "zod";

const categorySearchSchema = z.object({
  keyword: z.string().optional(),
});

export const Route = createFileRoute("/unit-prices/categories/")({
  component: UnitPriceCategoriesPage,
  validateSearch: categorySearchSchema,
});

function UnitPriceCategoriesPage() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const { keyword } = Route.useSearch();
  const { canManage } = useAuth();
  const [searchInput, setSearchInput] = useState(keyword ?? "");

  useEffect(() => {
    setSearchInput(keyword ?? "");
  }, [keyword]);

  useEffect(() => {
    if (searchInput === (keyword ?? "")) return;
    const timer = setTimeout(() => {
      navigate({
        search: ((prev: any) => ({
          ...prev,
          keyword: searchInput || undefined,
        })) as any,
        replace: true,
      });
    }, 300);
    return () => clearTimeout(timer);
  }, [searchInput, keyword, navigate]);

  const [isDialogOpen, setIsDialogOpen] = useState(false);
  const [editingItem, setEditingItem] = useState<UnitPriceCategoryDto | null>(null);

  const { data: categories = [], isLoading } = useQuery(
    listUnitPriceCategoriesOptions({ query: { keyword: keyword || undefined } })
  );
  const deleteMut = useMutation(deleteUnitPriceCategoryMutation());

  const handleOpenAdd = () => {
    setEditingItem(null);
    setIsDialogOpen(true);
  };

  const handleOpenEdit = (item: UnitPriceCategoryDto) => {
    setEditingItem(item);
    setIsDialogOpen(true);
  };

  const handleDelete = async (item: UnitPriceCategoryDto) => {
    if (!confirm(`Hapus kategori ${item.code}?`)) return;
    try {
      await deleteMut.mutateAsync({ path: { id: item.id } });
      await Promise.all([
        queryClient.invalidateQueries({
          queryKey: listUnitPriceCategoriesOptions().queryKey,
        }),
        queryClient.invalidateQueries({
          queryKey: listUnitPricesOptions().queryKey,
        }),
      ]);
    } catch (err: any) {
      toastError("Gagal menghapus kategori", err, "Gagal menghapus kategori.");
    }
  };

  return (
    <div className="flex flex-col gap-4 min-w-0">
      <div className="flex flex-col gap-4">
        <h1 className="text-2xl font-bold tracking-tight text-foreground">
          Kategori Harga Satuan
        </h1>
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-2">
            <InputGroup className="w-80">
              <InputGroupAddon>
                <Search data-icon="inline-start" />
              </InputGroupAddon>
              <InputGroupInput
                placeholder="Cari..."
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
              />
            </InputGroup>
            <DataTableColumnPicker
              tableId="unit-price-categories"
              columns={unitPriceCategoryColumns(canManage)}
            />
          </div>
          {canManage && (
            <Button onClick={handleOpenAdd}>
              <Plus data-icon="inline-start" />
              Kategori
            </Button>
          )}
        </div>
      </div>

      <UnitPriceCategoryTable
        items={categories}
        isLoading={isLoading}
        canManage={canManage}
        onEdit={handleOpenEdit}
        onDelete={handleDelete}
      />

      <UpsertUnitPriceCategoryDialog
        open={isDialogOpen}
        onOpenChange={(open) => {
          setIsDialogOpen(open);
          if (!open) setEditingItem(null);
        }}
        item={editingItem}
      />
    </div>
  );
}
