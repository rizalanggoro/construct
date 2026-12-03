import { exportRabExcel, exportRabPdf, exportVolumeExcel } from "@/api/sdk.gen";

export type ExportKind = "volume-xlsx" | "rab-xlsx" | "rab-pdf";

export async function downloadExport(
  kind: ExportKind,
  projectId: string,
): Promise<void> {
  const result =
    kind === "volume-xlsx"
      ? await exportVolumeExcel({ path: { id: projectId }, parseAs: "blob" })
      : kind === "rab-xlsx"
        ? await exportRabExcel({ path: { id: projectId }, parseAs: "blob" })
        : await exportRabPdf({ path: { id: projectId }, parseAs: "blob" });

  if (!result.response?.ok) {
    throw new Error("Gagal mengekspor proyek.");
  }

  const blob = result.data as Blob;
  const disposition = result.response.headers.get("content-disposition");
  const match = disposition?.match(/filename="?([^";]+)"?/);
  const extension = kind === "rab-pdf" ? "pdf" : "xlsx";
  const filename = match?.[1] ?? `project-${projectId}.${extension}`;

  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}
