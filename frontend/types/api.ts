export interface ApiResponse<T> {
  code: number;
  message: string;
  data: T;
}

export interface Paginated<T> {
  items: T[];
  page: number;
  page_size: number;
  total: number;
}

export interface UserProfile {
  id: number;
  name: string;
  email: string;
  roles: string[];
}

export interface LoginResponse {
  access_token: string;
  refresh_token: string;
  expires_in: number;
  user: UserProfile;
}

export interface DashboardSummary {
  case_count: number;
  active_case_count: number;
  overdue_task_count: number;
  today_task_count: number;
  upcoming_trial_count: number;
}

export interface DashboardTask {
  id: number;
  case_id: number;
  title: string;
  status: string;
  priority: string;
  due_at?: string;
}

export interface DashboardTrial {
  id: number;
  case_no: string;
  title: string;
  status: string;
  trial_date?: string;
}

export interface CaseItem {
  id: number;
  case_no: string;
  court_case_no?: string;
  title: string;
  case_type: string;
  cause_of_action?: string;
  status: string;
  source?: string;
  court_name?: string;
  judge_name?: string;
  filing_date?: string;
  trial_date?: string;
  closed_at?: string;
  proxy_stage?: string;
  entrusted_at?: string;
  overdue_days?: number;
  base_agency_fee?: number;
  agency_fee_rate?: number;
  proxy_lawyer_name?: string;
  proxy_lawyer_phone?: string;
  opponent_name?: string;
  description?: string;
  created_at: string;
  lead_lawyer?: { id: number; name: string };
  debtor?: { id: number; name: string; debtor_no?: string; debtor_type?: string; credit_status?: string };
  import_batch?: { id: number; batch_no: string; imported_at: string };
  assigned_assistant?: { id: number; name: string };
}

export interface CaseDetail extends CaseItem {
  members: CaseMember[];
  parties: CaseParty[];
  recent_tasks: CaseTaskSummary[];
  recent_documents: DocumentItem[];
  recent_events: CaseEvent[];
  available_actions?: string[];
}

export interface CaseMember {
  id: number;
  user_id: number;
  role: string;
  created_at: string;
  user?: { id: number; name: string };
}

export interface CaseParty {
  id: number;
  case_id?: number;
  name: string;
  party_type: string;
  entity_type: string;
  phone?: string;
  email?: string;
  id_number?: string;
  address?: string;
  representative?: string;
  credit_status?: string;
  notes?: string;
  created_at?: string;
}

export interface CaseTaskSummary {
  id: number;
  title: string;
  status: string;
  priority: string;
  due_at?: string;
}

export interface CaseEvent {
  id: number;
  event_type: string;
  title: string;
  content?: string;
  occurred_at: string;
  created_at?: string;
}

export interface CaseTransitions {
  status: string;
  actions: string[];
}

export interface CaseTransitionPayload {
  action: string;
  court_case_no?: string;
  court_name?: string;
  filing_date?: string;
  judge_name?: string;
  trial_date?: string;
  partner_lawyer_id?: number;
  mediation?: {
    conclusion: string;
    mediated_at?: string;
  };
  repayment_plan?: CreateRepaymentPlanPayload;
  enforcement?: {
    enforcement_court_case_no?: string;
    judge_name?: string;
    measure?: string;
    conclusion?: string;
  };
}

export interface CaseCommunication {
  id: number;
  case_id: number;
  contact_target: string;
  contact_method: string;
  communicated_at: string;
  summary: string;
  notes?: string;
  result: string;
  created_at: string;
  created_by?: { id: number; name: string };
}

export interface CreateCommunicationPayload {
  contact_target: string;
  contact_method: string;
  communicated_at: string;
  summary: string;
  notes?: string;
  result?: string;
}

export interface MediationRecord {
  id: number;
  case_id: number;
  stage: string;
  result: string;
  conclusion: string;
  mediated_at: string;
  plan_id?: number;
  created_at: string;
  created_by?: { id: number; name: string };
}

export interface RepaymentInstallment {
  id: number;
  plan_id: number;
  period_no: number;
  due_date: string;
  amount: number;
  paid_amount: number;
  status: string;
  paid_at?: string;
}

export interface RepaymentPlan {
  id: number;
  case_id: number;
  source: string;
  total_amount: number;
  start_date: string;
  status: string;
  installments: RepaymentInstallment[];
  created_at: string;
}

export interface CreateRepaymentPlanPayload {
  source?: string;
  total_amount: number;
  start_date: string;
  installments: {
    period_no: number;
    due_date: string;
    amount: number;
  }[];
}

export interface RecordPaymentPayload {
  paid_amount?: number;
}

export interface EnforcementRecord {
  id: number;
  case_id: number;
  enforcement_court_case_no?: string;
  judge_name?: string;
  measure?: string;
  conclusion?: string;
  closed_at?: string;
  created_at: string;
}

export interface CreateCasePayload {
  title?: string;
  case_type: string;
  debtor_name: string;
  debtor_no?: string;
  proxy_stage?: string;
  entrusted_at?: string;
  overdue_days?: number;
  base_agency_fee?: number;
  agency_fee_rate?: number;
  proxy_lawyer_name?: string;
  proxy_lawyer_phone?: string;
  court_case_no?: string;
  description?: string;
  status?: string;
}

export interface ImportBatchItem {
  id: number;
  batch_no: string;
  file_name: string;
  imported_at: string;
  total_rows: number;
  success_count: number;
  fail_count: number;
  imported_by_name: string;
}

export interface ImportDebtorSummary {
  debtors_created: number;
  debtors_linked: number;
  name_mismatch_warnings: number;
  placeholder_names: number;
}

export interface CaseImportRowResult {
  row: number;
  success: boolean;
  case_id?: number;
  debtor_id?: number;
  debtor_no?: string;
  debtor_name?: string;
  debtor_action?: string;
  warnings?: string[];
  error?: string;
}

export interface CaseImportPreviewRowResult {
  row: number;
  valid: boolean;
  debtor_no?: string;
  debtor_name?: string;
  case_type?: string;
  debtor_action?: string;
  existing_debtor_name?: string;
  warnings?: string[];
  error?: string;
}

export interface CaseImportPreviewResult {
  total_rows: number;
  valid_rows: number;
  invalid_rows: number;
  debtor_summary: ImportDebtorSummary;
  results: CaseImportPreviewRowResult[];
}

export interface CaseImportResult {
  batch_id: number;
  batch_no: string;
  imported_at: string;
  total_rows: number;
  success_count: number;
  fail_count: number;
  debtor_summary: ImportDebtorSummary;
  results: CaseImportRowResult[];
}

export interface BatchOperationResult {
  updated_count: number;
  errors?: string[];
}

export const DEBTOR_TYPES = ["individual", "company"] as const;
export type DebtorType = (typeof DEBTOR_TYPES)[number];

export const DEBTOR_TYPE_LABELS: Record<DebtorType, string> = {
  individual: "个人",
  company: "公司",
};

export interface DebtorItem {
  id: number;
  debtor_no?: string;
  name: string;
  debtor_type: DebtorType | string;
  phone?: string;
  email?: string;
  id_number?: string;
  address?: string;
  notes?: string;
  credit_status?: string;
  created_at?: string;
}

export interface DebtorImportBatchSummary {
  id: number;
  batch_no: string;
  file_name: string;
  imported_at: string;
  case_count: number;
}

export interface DebtorCaseSummary {
  id: number;
  case_no: string;
  title: string;
  case_type: string;
  status: string;
  source?: string;
  created_at?: string;
  import_batch?: {
    id: number;
    batch_no: string;
    file_name: string;
    imported_at: string;
  };
}

export interface DebtorDetail extends DebtorItem {
  case_count: number;
  cases: DebtorCaseSummary[];
  import_batches: DebtorImportBatchSummary[];
}

export interface CreateDebtorPayload {
  debtor_no: string;
  name: string;
  debtor_type: DebtorType | string;
  phone?: string;
  email?: string;
  id_number?: string;
  address?: string;
  notes?: string;
}

export interface UpdateDebtorPayload {
  name: string;
  debtor_type: DebtorType | string;
  phone?: string;
  email?: string;
  id_number?: string;
  address?: string;
  notes?: string;
}

export interface TaskItem {
  id: number;
  case_id: number;
  title: string;
  status: string;
  priority: string;
  due_at?: string;
}

export interface DocumentItem {
  id: number;
  case_id?: number;
  title: string;
  file_name?: string;
  original_name?: string;
  document_type?: string;
  file_size?: number;
  size_bytes?: number;
  mime_type?: string;
  created_at: string;
}

export interface UserItem {
  id: number;
  name: string;
  email: string;
  phone?: string;
  status: string;
  roles: string[];
  last_login_at?: string;
}

export interface CreateUserPayload {
  name: string;
  email: string;
  phone?: string;
  password: string;
  roles: string[];
}

export interface UpdateUserPayload {
  name: string;
  phone?: string;
  status: string;
  roles: string[];
}

export interface ResetPasswordPayload {
  new_password: string;
}

export const ROLE_LABELS: Record<string, string> = {
  admin: "系统管理员",
  lawyer: "在职律师",
  assistant: "助理",
  partner_lawyer: "合作律师",
};

export const USER_STATUS_LABELS: Record<string, string> = {
  active: "正常",
  disabled: "已禁用",
};

export const SYSTEM_ROLES = ["admin", "lawyer", "assistant", "partner_lawyer"] as const;
