/** 14 个工作流状态 + 归档 */
export const CASE_STATUS_LABELS: Record<string, string> = {
  pending_assignment: "待分配",
  assigned: "已分配",
  communicating: "沟通中",
  mediation_success: "调解成功",
  litigation: "起诉中",
  filed: "立案成功",
  trial: "开庭",
  awaiting_judgment: "待判决",
  judgment: "判决",
  repayment_monitoring: "还款监控",
  enforcement_pending: "待申请执行",
  enforcement_filed: "执行立案",
  enforcing: "执行中",
  closed: "结案",
  archived: "归档",
};

export const CASE_STATUS_OPTIONS = Object.entries(CASE_STATUS_LABELS).map(([value, label]) => ({
  value,
  label,
}));

export function caseStatusLabel(status: string): string {
  return CASE_STATUS_LABELS[status] ?? status;
}

export const TRANSITION_ACTION_LABELS: Record<string, string> = {
  start_communicating: "开始沟通",
  mediation_success: "调解成功",
  start_litigation: "进入起诉",
  filing_approved: "立案通过",
  start_trial: "开庭",
  trial_mediation_success: "庭上调解成功",
  trial_mediation_failed: "庭上调解失败",
  record_judgment: "录入判决",
  create_repayment_plan: "创建还款计划",
  complete_repayment: "还款完成",
  close_case: "结案",
  start_enforcement: "申请执行",
  enforcement_filed: "执行立案",
  start_enforcing: "开始执行",
  enforcement_close: "执行结案",
  archive: "归档",
};

export function transitionActionLabel(action: string): string {
  return TRANSITION_ACTION_LABELS[action] ?? action;
}

export const MEMBER_ROLE_LABELS: Record<string, string> = {
  lead_lawyer: "主办律师",
  member_lawyer: "协办律师",
  assistant: "助理",
  viewer: "查看者",
};

export const PARTY_TYPE_LABELS: Record<string, string> = {
  plaintiff: "原告",
  defendant: "被告",
  third_party: "第三人",
};

export const DEBTOR_IMPORT_ACTION_LABELS: Record<string, string> = {
  created: "新建债务人",
  linked: "关联已有债务人",
  linked_with_warning: "关联已有（有警告）",
  would_create: "将新建债务人",
  would_link: "将关联已有债务人",
  would_link_with_warning: "将关联已有（名称不一致）",
};

export const CREDIT_STATUS_LABELS: Record<string, string> = {
  normal: "正常",
  dishonest: "失信",
};

export const CONTACT_TARGET_LABELS: Record<string, string> = {
  debtor: "债务人",
  opponent: "其他对象",
};

export const CONTACT_METHOD_LABELS: Record<string, string> = {
  phone: "电话",
  wechat: "微信",
  visit: "上门",
  email: "邮件",
  other: "其他",
};
