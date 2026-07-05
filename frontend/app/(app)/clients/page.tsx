"use client";

import { ListPage } from "@/components/list-page";

interface ClientRow {
  id: number;
  name: string;
  client_type: string;
  phone?: string;
  email?: string;
}

export default function ClientsPage() {
  return (
    <ListPage<ClientRow>
      title="客户管理"
      endpoint="/api/clients"
      columns={[
        { key: "name", label: "名称" },
        { key: "client_type", label: "类型" },
        { key: "phone", label: "电话" },
        { key: "email", label: "邮箱" },
      ]}
    />
  );
}
