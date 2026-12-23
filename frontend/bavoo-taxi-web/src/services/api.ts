const API_BASE = import.meta.env.VITE_API_BASE_URL ?? "";

export interface ApiErrorBody {
  error: {
    code: string;
    message: string;
  };
}

export class ApiError extends Error {
  status: number;
  code: string;
  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

export function getAccessToken(): string | null {
  return localStorage.getItem("bavoo_access_token");
}

export function setTokens(accessToken: string, refreshToken: string) {
  localStorage.setItem("bavoo_access_token", accessToken);
  localStorage.setItem("bavoo_refresh_token", refreshToken);
}

export function clearTokens() {
  localStorage.removeItem("bavoo_access_token");
  localStorage.removeItem("bavoo_refresh_token");
}

export async function apiFetch<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  if (!headers.has("Content-Type") && init.body) {
    headers.set("Content-Type", "application/json");
  }
  const token = getAccessToken();
  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  const res = await fetch(`${API_BASE}${path}`, { ...init, headers });
  if (!res.ok) {
    let code = "http_error";
    let msg = res.statusText;
    try {
      const body = (await res.json()) as ApiErrorBody;
      if (body?.error) {
        code = body.error.code;
        msg = body.error.message;
      }
    } catch {
      // ignore non-json
    }
    throw new ApiError(res.status, code, msg);
  }
  return (await res.json()) as T;
}

export function formatMoney(minor: number, currency = "USD"): string {
  return new Intl.NumberFormat("en-US", {
    style: "currency",
    currency,
  }).format(minor / 100);
}
