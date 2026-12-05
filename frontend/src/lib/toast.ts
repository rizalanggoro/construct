import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";

export function toastError(
  title: string,
  err?: unknown,
  fallback?: string,
): void {
  const description =
    err === undefined
      ? fallback
      : getErrorMessage(err, fallback ?? title);
  toast.add({ type: "error", title, description });
}

export function toastSuccess(title: string, description?: string): void {
  toast.add({ type: "success", title, description });
}
