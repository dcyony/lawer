"use client";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { formatRoles } from "@/lib/api/users";
import { formatDateTime } from "@/lib/utils";
import { USER_STATUS_LABELS } from "@/types/api";
import type { UserItem } from "@/types/api";

interface UserTableProps {
  rows: UserItem[];
  loading: boolean;
  onEdit: (user: UserItem) => void;
  onResetPassword: (user: UserItem) => void;
}

export function UserTable({ rows, loading, onEdit, onResetPassword }: UserTableProps) {
  if (loading) {
    return <p className="py-8 text-center text-sm text-muted-foreground">加载中...</p>;
  }
  if (rows.length === 0) {
    return <p className="py-8 text-center text-sm text-muted-foreground">暂无用户</p>;
  }

  return (
    <div className="overflow-x-auto rounded-md border">
      <table className="w-full text-sm">
        <thead className="border-b bg-muted/50">
          <tr>
            <th className="px-3 py-2 text-left font-medium">姓名</th>
            <th className="px-3 py-2 text-left font-medium">邮箱</th>
            <th className="px-3 py-2 text-left font-medium">手机</th>
            <th className="px-3 py-2 text-left font-medium">角色</th>
            <th className="px-3 py-2 text-left font-medium">状态</th>
            <th className="px-3 py-2 text-left font-medium">最近登录</th>
            <th className="px-3 py-2 text-left font-medium">操作</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.id} className="border-b last:border-0">
              <td className="px-3 py-2">{row.name}</td>
              <td className="px-3 py-2">{row.email}</td>
              <td className="px-3 py-2">{row.phone ?? "-"}</td>
              <td className="px-3 py-2">{formatRoles(row.roles)}</td>
              <td className="px-3 py-2">
                <Badge variant={row.status === "active" ? "secondary" : "destructive"}>
                  {USER_STATUS_LABELS[row.status] ?? row.status}
                </Badge>
              </td>
              <td className="px-3 py-2">{formatDateTime(row.last_login_at)}</td>
              <td className="px-3 py-2">
                <div className="flex gap-2">
                  <Button size="sm" variant="outline" onClick={() => onEdit(row)}>
                    编辑
                  </Button>
                  <Button size="sm" variant="ghost" onClick={() => onResetPassword(row)}>
                    重置密码
                  </Button>
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
