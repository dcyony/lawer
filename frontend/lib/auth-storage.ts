import type { UserProfile } from "@/types/api";

const ACCESS_TOKEN_KEY = "law_access_token";
const REFRESH_TOKEN_KEY = "law_refresh_token";
const USER_KEY = "law_user";

function isBrowser() {
  return typeof window !== "undefined";
}

export function getAccessToken(): string | null {
  if (!isBrowser()) return null;
  return localStorage.getItem(ACCESS_TOKEN_KEY);
}

export function getRefreshToken(): string | null {
  if (!isBrowser()) return null;
  return localStorage.getItem(REFRESH_TOKEN_KEY);
}

export function getStoredUser(): UserProfile | null {
  if (!isBrowser()) return null;
  const raw = localStorage.getItem(USER_KEY);
  if (!raw) return null;
  try {
    return JSON.parse(raw) as UserProfile;
  } catch {
    return null;
  }
}

export function saveAuth(accessToken: string, refreshToken: string, user: UserProfile, expiresIn: number) {
  localStorage.setItem(ACCESS_TOKEN_KEY, accessToken);
  localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken);
  localStorage.setItem(USER_KEY, JSON.stringify(user));
  document.cookie = `access_token=${accessToken}; path=/; max-age=${expiresIn}; SameSite=Lax`;
}

export function clearAuth() {
  localStorage.removeItem(ACCESS_TOKEN_KEY);
  localStorage.removeItem(REFRESH_TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
  document.cookie = "access_token=; path=/; max-age=0; SameSite=Lax";
}

export function hasRole(user: UserProfile | null, role: string): boolean {
  return !!user?.roles.includes(role);
}

export function isAdmin(user: UserProfile | null): boolean {
  return hasRole(user, "admin");
}
