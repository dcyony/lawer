"use client";

import { Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { ROLE_LABELS, SYSTEM_ROLES, USER_STATUS_LABELS } from "@/types/api";

interface UserToolbarProps {
  keyword: string;
  status: string;
  role: string;
  onKeywordChange: (v: string) => void;
  onStatusChange: (v: string) => void;
  onRoleChange: (v: string) => void;
  onSearch: () => void;
  onCreate: () => void;
}

export function UserToolbar({
  keyword,
  status,
  role,
  onKeywordChange,
  onStatusChange,
  onRoleChange,
  onSearch,
  onCreate,
}: UserToolbarProps) {
  return (
    <div className="flex flex-wrap items-center gap-3">
      <Input
        placeholder="搜索姓名/邮箱"
        value={keyword}
        onChange={(e) => onKeywordChange(e.target.value)}
        className="w-48"
        onKeyDown={(e) => e.key === "Enter" && onSearch()}
      />
      <select
        value={status}
        onChange={(e) => onStatusChange(e.target.value)}
        className="h-10 rounded-md border border-input bg-background px-3 text-sm"
      >
        <option value="">全部状态</option>
        {Object.entries(USER_STATUS_LABELS).map(([value, label]) => (
          <option key={value} value={value}>
            {label}
          </option>
        ))}
      </select>
      <select
        value={role}
        onChange={(e) => onRoleChange(e.target.value)}
        className="h-10 rounded-md border border-input bg-background px-3 text-sm"
      >
        <option value="">全部角色</option>
        {SYSTEM_ROLES.map((code) => (
          <option key={code} value={code}>
            {ROLE_LABELS[code]}
          </option>
        ))}
      </select>
      <Button variant="outline" onClick={onSearch}>
        搜索
      </Button>
      <Button onClick={onCreate}>
        <Plus className="mr-1 h-4 w-4" />
        新建用户
      </Button>
    </div>
  );
}
