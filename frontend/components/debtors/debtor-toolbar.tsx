"use client";

import { Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { DEBTOR_TYPE_LABELS, DEBTOR_TYPES } from "@/types/api";

interface DebtorToolbarProps {
  keyword: string;
  debtorType: string;
  onKeywordChange: (v: string) => void;
  onDebtorTypeChange: (v: string) => void;
  onSearch: () => void;
  onCreate: () => void;
}

export function DebtorToolbar({
  keyword,
  debtorType,
  onKeywordChange,
  onDebtorTypeChange,
  onSearch,
  onCreate,
}: DebtorToolbarProps) {
  return (
    <div className="flex flex-wrap items-center gap-3">
      <Input
        placeholder="搜索债务人编号/名称/电话/邮箱"
        value={keyword}
        onChange={(e) => onKeywordChange(e.target.value)}
        className="w-56"
        onKeyDown={(e) => e.key === "Enter" && onSearch()}
      />
      <select
        value={debtorType}
        onChange={(e) => onDebtorTypeChange(e.target.value)}
        className="h-10 rounded-md border border-input bg-background px-3 text-sm"
      >
        <option value="">全部类型</option>
        {DEBTOR_TYPES.map((code) => (
          <option key={code} value={code}>
            {DEBTOR_TYPE_LABELS[code]}
          </option>
        ))}
      </select>
      <Button variant="outline" onClick={onSearch}>
        搜索
      </Button>
      <Button onClick={onCreate}>
        <Plus className="mr-1 h-4 w-4" />
        新建债务人
      </Button>
    </div>
  );
}
