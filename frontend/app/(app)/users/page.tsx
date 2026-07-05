"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { ListPage } from "@/components/list-page";
import { useAuth } from "@/components/providers/auth-provider";
import { isAdmin } from "@/lib/auth-storage";
import { formatDateTime } from "@/lib/utils";

interface UserRow {
  id: number;
  name: string;
  email: string;
  status: string;
  roles: string[];
  last_login_at?: string;
}

export default function UsersPage() {
  const { user, loading } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!loading && user && !isAdmin(user)) {
      router.replace("/dashboard");
    }
  }, [loading, user, router]);

  if (loading || !user || !isAdmin(user)) {
    return null;
  }

  return (
    <ListPage<UserRow>
      title="用户管理"
      endpoint="/api/users"
      columns={[
        { key: "name", label: "姓名" },
        { key: "email", label: "邮箱" },
        { key: "roles", label: "角色", render: (row) => row.roles.join(", ") },
        { key: "status", label: "状态" },
        { key: "last_login_at", label: "最近登录", render: (row) => formatDateTime(row.last_login_at) },
      ]}
    />
  );
}
