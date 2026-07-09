import { apiFetch } from "@/lib/api";
import type {
  CreateDebtorPayload,
  DebtorDetail,
  DebtorItem,
  Paginated,
  UpdateDebtorPayload,
} from "@/types/api";
import { DEBTOR_TYPE_LABELS } from "@/types/api";
import type { DebtorType } from "@/types/api";

export interface FetchDebtorsParams {
  page?: number;
  page_size?: number;
  keyword?: string;
  debtor_type?: string;
}

export async function fetchDebtors(params: FetchDebtorsParams = {}): Promise<Paginated<DebtorItem>> {
  const qs = new URLSearchParams();
  if (params.page) qs.set("page", String(params.page));
  if (params.page_size) qs.set("page_size", String(params.page_size));
  if (params.keyword) qs.set("keyword", params.keyword);
  if (params.debtor_type) qs.set("debtor_type", params.debtor_type);
  const query = qs.toString();
  return apiFetch<Paginated<DebtorItem>>(`/api/debtors${query ? `?${query}` : ""}`);
}

export async function fetchDebtor(id: number): Promise<DebtorDetail> {
  return apiFetch<DebtorDetail>(`/api/debtors/${id}`);
}

export async function createDebtor(payload: CreateDebtorPayload): Promise<DebtorItem> {
  return apiFetch<DebtorItem>("/api/debtors", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function updateDebtor(id: number, payload: UpdateDebtorPayload): Promise<DebtorItem> {
  return apiFetch<DebtorItem>(`/api/debtors/${id}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}

export async function deleteDebtor(id: number): Promise<void> {
  await apiFetch<{ status: string }>(`/api/debtors/${id}`, { method: "DELETE" });
}

export function formatDebtorType(type: string): string {
  return DEBTOR_TYPE_LABELS[type as DebtorType] ?? type;
}
