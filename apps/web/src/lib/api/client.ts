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

const AUTH_NO_REFRESH_PATHS = [
  "/auth/login",
  "/auth/register",
  "/auth/refresh",
  "/auth/logout",
];

let refreshPromise: Promise<boolean> | null = null;

async function refreshSession(): Promise<boolean> {
  if (!refreshPromise) {
    refreshPromise = fetch("/api/auth/refresh", {
      method: "POST",
      credentials: "include",
    })
      .then((r) => r.ok)
      .catch(() => false)
      .finally(() => {
        refreshPromise = null;
      });
  }
  return refreshPromise;
}

export async function apiRequest<T>(
  path: string,
  options: RequestInit = {},
  _retried = false
): Promise<T> {
  const isFormData = typeof FormData !== "undefined" && options.body instanceof FormData;
  const res = await fetch(`/api${path}`, {
    credentials: "include",
    ...options,
    headers: {
      ...(isFormData ? {} : { "Content-Type": "application/json" }),
      ...(options.headers ?? {}),
    },
  });

  if (
    res.status === 401 &&
    !_retried &&
    !AUTH_NO_REFRESH_PATHS.some((p) => path.startsWith(p))
  ) {
    const refreshed = await refreshSession();
    if (refreshed) {
      return apiRequest<T>(path, options, true);
    }
    if (
      typeof window !== "undefined" &&
      !window.location.pathname.startsWith("/login") &&
      !window.location.pathname.startsWith("/store/")
    ) {
      window.location.replace("/login");
    }
  }

  const payload = (await res.json().catch(() => ({}))) as ApiEnvelope<T>;
  if (!res.ok || !payload.success) {
    throw new ApiError(payload.error ?? "Ocurrió un error inesperado", res.status);
  }
  return payload.data as T;
}
