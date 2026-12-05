export class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

interface ApiEnvelope<T> {
  success: boolean;
  data?: T;
  error?: string;
}

export async function apiRequest<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const res = await fetch(`/api${path}`, {
    credentials: "include",
    headers: {
      "Content-Type": "application/json",
      ...(options.headers ?? {}),
    },
    ...options,
  });

  const payload = (await res.json().catch(() => ({}))) as ApiEnvelope<T>;
  if (!res.ok || !payload.success) {
    throw new ApiError(payload.error ?? "Ocurrió un error inesperado", res.status);
  }
  return payload.data as T;
}
