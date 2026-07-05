"use client";

import { ListPage } from "@/components/list-page";
import { formatDateTime } from "@/lib/utils";

interface TaskRow {
  id: number;
  case_id: number;
  title: string;
  status: string;
  priority: string;
  due_at?: string;
}

export default function TasksPage() {
  return (
    <ListPage<TaskRow>
      title="任务中心"
      endpoint="/api/tasks"
      columns={[
        { key: "title", label: "标题" },
        { key: "case_id", label: "案件 ID" },
        { key: "priority", label: "优先级" },
        { key: "due_at", label: "截止日", render: (row) => formatDateTime(row.due_at) },
        { key: "status", label: "状态" },
      ]}
    />
  );
}
