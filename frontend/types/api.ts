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
  status: string;
  trial_date?: string;
}

export interface ClientItem {
  id: number;
  name: string;
  client_type: string;
  phone?: string;
  email?: string;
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
  case_id: number;
  title: string;
  file_name: string;
  file_size: number;
  mime_type: string;
  created_at: string;
}

export interface UserItem {
  id: number;
  name: string;
  email: string;
  status: string;
  roles: string[];
  last_login_at?: string;
}
