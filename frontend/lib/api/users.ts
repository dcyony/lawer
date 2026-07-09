import { apiFetch } from "@/lib/api";
import type {
  CreateUserPayload,
  Paginated,
  ResetPasswordPayload,
  UpdateUserPayload,
  UserItem,
} from "@/types/api";
import { ROLE_LABELS } from "@/types/api";

export interface FetchUsersParams {
  page?: number;
  page_size?: number;
  keyword?: string;
  status?: string;
  role?: string;
}

export async function fetchUsers(params: FetchUsersParams = {}): Promise<Paginated<UserItem>> {
  const qs = new URLSearchParams();
  if (params.page) qs.set("page", String(params.page));
  if (params.page_size) qs.set("page_size", String(params.page_size));
  if (params.keyword) qs.set("keyword", params.keyword);
  if (params.status) qs.set("status", params.status);
  if (params.role) qs.set("role", params.role);
  const query = qs.toString();
  return apiFetch<Paginated<UserItem>>(`/api/users${query ? `?${query}` : ""}`);
}

export async function fetchUser(id: number): Promise<UserItem> {
  return apiFetch<UserItem>(`/api/users/${id}`);
}

export async function createUser(payload: CreateUserPayload): Promise<UserItem> {
  return apiFetch<UserItem>("/api/users", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function updateUser(id: number, payload: UpdateUserPayload): Promise<UserItem> {
  return apiFetch<UserItem>(`/api/users/${id}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}

export async function resetPassword(id: number, payload: ResetPasswordPayload): Promise<void> {
  await apiFetch<{ status: string }>(`/api/users/${id}/reset-password`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export function formatRoles(roles: string[]): string {
  return roles.map((r) => ROLE_LABELS[r] ?? r).join("、");
}
