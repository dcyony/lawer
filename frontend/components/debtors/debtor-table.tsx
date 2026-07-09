"use client";

import Link from "next/link";
import { Button } from "@/components/ui/button";
import { formatDebtorType } from "@/lib/api/debtors";
import type { DebtorItem } from "@/types/api";

interface DebtorTableProps {
  rows: DebtorItem[];
  loading: boolean;
  onEdit: (debtor: DebtorItem) => void;
  onDelete: (debtor: DebtorItem) => void;
}

export function DebtorTable({ rows, loading, onEdit, onDelete }: DebtorTableProps) {
  if (loading) {
    return <p className="py-8 text-center text-sm text-muted-foreground">加载中...</p>;
  }
  if (rows.length === 0) {
    return <p className="py-8 text-center text-sm text-muted-foreground">暂无债务人</p>;
  }

  return (
    <div className="overflow-x-auto rounded-md border">
      <table className="w-full text-sm">
        <thead className="border-b bg-muted/50">
          <tr>
            <th className="px-3 py-2 text-left font-medium">债务人编号</th>
            <th className="px-3 py-2 text-left font-medium">债务人名称</th>
            <th className="px-3 py-2 text-left font-medium">类型</th>
            <th className="px-3 py-2 text-left font-medium">电话</th>
            <th className="px-3 py-2 text-left font-medium">邮箱</th>
            <th className="px-3 py-2 text-left font-medium">操作</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.id} className="border-b last:border-0">
              <td className="px-3 py-2 font-mono text-xs">{row.debtor_no ?? "-"}</td>
              <td className="px-3 py-2">
                <Link href={`/debtors/${row.id}`} className="text-primary hover:underline">
                  {row.name}
                </Link>
              </td>
              <td className="px-3 py-2">{formatDebtorType(row.debtor_type)}</td>
              <td className="px-3 py-2">{row.phone ?? "-"}</td>
              <td className="px-3 py-2">{row.email ?? "-"}</td>
              <td className="px-3 py-2">
                <div className="flex gap-2">
                  <Button size="sm" variant="ghost" asChild>
                    <Link href={`/debtors/${row.id}`}>详情</Link>
                  </Button>
                  <Button size="sm" variant="outline" onClick={() => onEdit(row)}>
                    编辑
                  </Button>
                  <Button size="sm" variant="outline" className="text-red-600 hover:text-red-700" onClick={() => onDelete(row)}>
                    删除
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
