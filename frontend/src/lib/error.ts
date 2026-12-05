export function getErrorMessage(
  err: unknown,
  fallback = "Terjadi kesalahan.",
): string {
  if (typeof err === "string" && err.trim()) return err;
  if (err && typeof err === "object") {
    const candidate = err as {
      error?: { message?: string };
      message?: string;
    };
    const message = candidate.error?.message || candidate.message;
    if (message) return message;
  }
  return fallback;
}
