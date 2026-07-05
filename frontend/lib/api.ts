import { clearAuth, getAccessToken, getRefreshToken, saveAuth } from "@/lib/auth-storage";
import type { ApiResponse, LoginResponse, UserProfile } from "@/types/api";

export class ApiError extends Error {
  code: number;

  constructor(code: number, message: string) {
    super(message);
    this.code = code;
  }
}

async function parseResponse<T>(res: Response): Promise<T> {
  const body = (await res.json()) as ApiResponse<T>;
  if (body.code !== 0) {
    throw new ApiError(body.code, body.message || "请求失败");
  }
  return body.data;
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

  const res = await fetch(path, { ...init, headers });
  const isAuthEndpoint = path.startsWith("/api/auth/login") || path.startsWith("/api/auth/refresh");
  if (res.status === 401 && !isAuthEndpoint) {
    clearAuth();
    if (typeof window !== "undefined" && !window.location.pathname.startsWith("/login")) {
      window.location.href = "/login";
    }
    throw new ApiError(40100, "未登录或登录已过期");
  }

  return parseResponse<T>(res);
}

export async function login(email: string, password: string): Promise<LoginResponse> {
  const data = await apiFetch<LoginResponse>("/api/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
  saveAuth(data.access_token, data.refresh_token, data.user, data.expires_in);
  return data;
}

export async function logout(): Promise<void> {
  try {
    await apiFetch<{ status: string }>("/api/auth/logout", { method: "POST" });
  } finally {
    clearAuth();
  }
}

export async function fetchMe(): Promise<UserProfile> {
  return apiFetch<UserProfile>("/api/auth/me");
}

export async function refreshSession(): Promise<LoginResponse> {
  const refreshToken = getRefreshToken();
  if (!refreshToken) {
    throw new ApiError(40100, "缺少 refresh token");
  }
  const data = await apiFetch<LoginResponse>("/api/auth/refresh", {
    method: "POST",
    body: JSON.stringify({ refresh_token: refreshToken }),
  });
  saveAuth(data.access_token, data.refresh_token, data.user, data.expires_in);
  return data;
}
