import { getAccessToken } from "@/lib/auth-storage";
import { apiFetch } from "@/lib/api";
import type {
  BatchOperationResult,
  CaseCommunication,
  CaseDetail,
  CaseEvent,
  CaseImportPreviewResult,
  CaseImportResult,
  CaseItem,
  CaseMember,
  CaseParty,
  CaseTransitionPayload,
  CaseTransitions,
  CreateCasePayload,
  CreateCommunicationPayload,
  CreateRepaymentPlanPayload,
  DocumentItem,
  EnforcementRecord,
  ImportBatchItem,
  MediationRecord,
  Paginated,
  RecordPaymentPayload,
  RepaymentPlan,
  UserItem,
} from "@/types/api";

export interface CaseListParams {
  page?: number;
  page_size?: number;
  keyword?: string;
  status?: string;
  case_type?: string;
  import_batch_id?: number;
  source?: string;
  lead_lawyer_id?: number;
  debtor_id?: number;
}

function buildQuery(params: Record<string, string | number | undefined>): string {
  const q = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== "") {
      q.set(key, String(value));
    }
  });
  const s = q.toString();
  return s ? `?${s}` : "";
}

export async function fetchCases(params: CaseListParams = {}): Promise<Paginated<CaseItem>> {
  return apiFetch<Paginated<CaseItem>>(`/api/cases${buildQuery(params as Record<string, string | number | undefined>)}`);
}

export async function fetchCase(id: number): Promise<CaseDetail> {
  return apiFetch<CaseDetail>(`/api/cases/${id}`);
}

export async function createCase(payload: CreateCasePayload): Promise<CaseItem> {
  return apiFetch<CaseItem>("/api/cases", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function updateCase(id: number, payload: Partial<CreateCasePayload>): Promise<CaseItem> {
  return apiFetch<CaseItem>(`/api/cases/${id}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}

export async function deleteCase(id: number): Promise<void> {
  await apiFetch<{ status: string }>(`/api/cases/${id}`, { method: "DELETE" });
}

export async function previewImportCases(file: File): Promise<CaseImportPreviewResult> {
  const form = new FormData();
  form.append("file", file);
  const token = getAccessToken();
  const headers: HeadersInit = {};
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  const res = await fetch("/api/cases/import-preview", { method: "POST", headers, body: form });
  const body = await res.json();
  if (body.code !== 0) {
    throw new Error(body.message || "预览失败");
  }
  return body.data;
}

export async function importCases(file: File): Promise<CaseImportResult> {
  const form = new FormData();
  form.append("file", file);
  const token = getAccessToken();
  const headers: HeadersInit = {};
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  const res = await fetch("/api/cases/import", { method: "POST", headers, body: form });
  const body = await res.json();
  if (body.code !== 0) {
    throw new Error(body.message || "导入失败");
  }
  return body.data;
}

export async function downloadImportTemplate(): Promise<void> {
  const token = getAccessToken();
  const res = await fetch("/api/cases/import-template", {
    headers: token ? { Authorization: `Bearer ${token}` } : {},
  });
  if (!res.ok) throw new Error("下载模板失败");
  const blob = await res.blob();
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = "case-import-template.xlsx";
  a.click();
  URL.revokeObjectURL(url);
}

export async function batchCloseCases(caseIds: number[]): Promise<BatchOperationResult> {
  return apiFetch<BatchOperationResult>("/api/cases/batch-close", {
    method: "POST",
    body: JSON.stringify({ case_ids: caseIds }),
  });
}

export async function batchAssignCases(
  caseIds: number[],
  assistantId: number,
  leadLawyerId?: number
): Promise<BatchOperationResult> {
  return apiFetch<BatchOperationResult>("/api/cases/batch-assign", {
    method: "POST",
    body: JSON.stringify({
      case_ids: caseIds,
      assistant_id: assistantId,
      lead_lawyer_id: leadLawyerId,
    }),
  });
}

export async function fetchImportBatches(page = 1, pageSize = 50): Promise<Paginated<ImportBatchItem>> {
  return apiFetch<Paginated<ImportBatchItem>>(
    `/api/cases/import-batches?page=${page}&page_size=${pageSize}`
  );
}

export async function fetchAssistants(): Promise<UserItem[]> {
  const data = await apiFetch<Paginated<UserItem>>("/api/users?role=assistant&page_size=100");
  return data.items;
}

export async function fetchLawyers(): Promise<UserItem[]> {
  const data = await apiFetch<Paginated<UserItem>>("/api/users?role=lawyer&page_size=100");
  return data.items;
}

export async function fetchCaseTransitions(caseId: number): Promise<CaseTransitions> {
  return apiFetch<CaseTransitions>(`/api/cases/${caseId}/transitions`);
}

export async function transitionCase(caseId: number, payload: CaseTransitionPayload): Promise<CaseDetail> {
  return apiFetch<CaseDetail>(`/api/cases/${caseId}/transitions`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function fetchCommunications(caseId: number): Promise<CaseCommunication[]> {
  return apiFetch<CaseCommunication[]>(`/api/cases/${caseId}/communications`);
}

export async function createCommunication(
  caseId: number,
  payload: CreateCommunicationPayload
): Promise<CaseCommunication> {
  return apiFetch<CaseCommunication>(`/api/cases/${caseId}/communications`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function fetchMediations(caseId: number): Promise<MediationRecord[]> {
  return apiFetch<MediationRecord[]>(`/api/cases/${caseId}/mediations`);
}

export async function fetchRepaymentPlans(caseId: number): Promise<RepaymentPlan[]> {
  return apiFetch<RepaymentPlan[]>(`/api/cases/${caseId}/repayment-plans`);
}

export async function createRepaymentPlan(
  caseId: number,
  payload: CreateRepaymentPlanPayload
): Promise<RepaymentPlan> {
  return apiFetch<RepaymentPlan>(`/api/cases/${caseId}/repayment-plans`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function recordInstallmentPayment(
  installmentId: number,
  payload: RecordPaymentPayload
): Promise<{ id: number; status: string; paid_amount: number }> {
  return apiFetch(`/api/repayment-installments/${installmentId}/payments`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function fetchEnforcements(caseId: number): Promise<EnforcementRecord[]> {
  return apiFetch<EnforcementRecord[]>(`/api/cases/${caseId}/enforcements`);
}

export async function fetchCaseDocuments(
  caseId: number,
  params: { document_type?: string; keyword?: string } = {}
): Promise<DocumentItem[]> {
  return apiFetch<DocumentItem[]>(`/api/cases/${caseId}/documents${buildQuery(params)}`);
}

export async function uploadCaseDocument(
  caseId: number,
  file: File,
  title: string,
  documentType: string
): Promise<DocumentItem> {
  const form = new FormData();
  form.append("file", file);
  form.append("title", title);
  form.append("document_type", documentType);
  const token = getAccessToken();
  const headers: HeadersInit = {};
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  const res = await fetch(`/api/cases/${caseId}/documents`, { method: "POST", headers, body: form });
  const body = await res.json();
  if (body.code !== 0) {
    throw new Error(body.message || "上传失败");
  }
  return body.data;
}

export async function downloadDocument(documentId: number): Promise<void> {
  const token = getAccessToken();
  const res = await fetch(`/api/documents/${documentId}/download`, {
    headers: token ? { Authorization: `Bearer ${token}` } : {},
  });
  if (!res.ok) throw new Error("下载失败");
  const blob = await res.blob();
  const disposition = res.headers.get("Content-Disposition");
  let filename = "document";
  if (disposition) {
    const match = disposition.match(/filename="?([^"]+)"?/);
    if (match) filename = match[1];
  }
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
}

export async function deleteDocument(documentId: number): Promise<void> {
  await apiFetch<{ status: string }>(`/api/documents/${documentId}`, { method: "DELETE" });
}

export async function fetchCaseEvents(caseId: number): Promise<CaseEvent[]> {
  return apiFetch<CaseEvent[]>(`/api/cases/${caseId}/events`);
}

export async function createCaseEvent(
  caseId: number,
  payload: { title: string; content?: string; occurred_at: string }
): Promise<CaseEvent> {
  return apiFetch<CaseEvent>(`/api/cases/${caseId}/events`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function fetchCaseMembers(caseId: number): Promise<CaseMember[]> {
  return apiFetch<CaseMember[]>(`/api/cases/${caseId}/members`);
}

export async function addCaseMember(
  caseId: number,
  payload: { user_id: number; role: string }
): Promise<CaseMember> {
  return apiFetch<CaseMember>(`/api/cases/${caseId}/members`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function removeCaseMember(caseId: number, userId: number): Promise<void> {
  await apiFetch<{ status: string }>(`/api/cases/${caseId}/members/${userId}`, { method: "DELETE" });
}

export async function fetchCaseParties(caseId: number): Promise<CaseParty[]> {
  return apiFetch<CaseParty[]>(`/api/cases/${caseId}/parties`);
}

export async function createCaseParty(
  caseId: number,
  payload: Omit<CaseParty, "id" | "case_id" | "created_at">
): Promise<CaseParty> {
  return apiFetch<CaseParty>(`/api/cases/${caseId}/parties`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}
