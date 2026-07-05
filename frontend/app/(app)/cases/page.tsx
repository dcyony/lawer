"use client";

import { ListPage } from "@/components/list-page";
import { formatDateTime } from "@/lib/utils";

interface CaseRow {
  id: number;
  case_no: string;
  court_case_no?: string;
  title: string;
  case_type: string;
  status: string;
  trial_date?: string;
  lead_lawyer?: { name: string };
  client?: { name: string };
}

export default function CasesPage() {
  return (
    <ListPage<CaseRow>
      title="案件管理"
      endpoint="/api/cases"
      columns={[
        { key: "case_no", label: "内部编号" },
        { key: "court_case_no", label: "法院案号" },
        { key: "title", label: "标题" },
        { key: "case_type", label: "类型" },
        { key: "status", label: "状态" },
        { key: "lead_lawyer", label: "主办律师", render: (row) => row.lead_lawyer?.name ?? "-" },
        { key: "client", label: "客户", render: (row) => row.client?.name ?? "-" },
        { key: "trial_date", label: "庭审日期", render: (row) => formatDateTime(row.trial_date) },
      ]}
      emptyText="暂无案件，可通过「新建案件」开始录入"
    />
  );
}
