"use client";

import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import { caseStatusLabel } from "@/lib/case-status";
import { formatAgencyFeeRate, formatDate } from "@/lib/utils";
import type { CaseItem } from "@/types/api";

interface CaseTableProps {
  rows: CaseItem[];
  isAdmin: boolean;
  selectedIds: number[];
  onToggle: (id: number) => void;
  onToggleAll: () => void;
}

export function CaseTable({ rows, isAdmin, selectedIds, onToggle, onToggleAll }: CaseTableProps) {
  const allSelected = rows.length > 0 && rows.every((r) => selectedIds.includes(r.id));

  return (
    <div className="overflow-x-auto">
      <table className="w-full min-w-[1200px] text-left text-sm">
        <thead>
          <tr className="border-b text-muted-foreground">
            {isAdmin && (
              <th className="w-10 px-3 py-2">
                <input type="checkbox" checked={allSelected} onChange={onToggleAll} aria-label="全选" />
              </th>
            )}
            <th className="px-3 py-2">内部编号</th>
            <th className="px-3 py-2">债务人名称</th>
            <th className="px-3 py-2">债务人编号</th>
            <th className="px-3 py-2">类型</th>
            <th className="px-3 py-2">代理阶段</th>
            <th className="px-3 py-2">委案时间</th>
            <th className="px-3 py-2">逾期天数</th>
            <th className="px-3 py-2">代理费费率</th>
            <th className="px-3 py-2">代理律师</th>
            <th className="px-3 py-2">分配助理</th>
            <th className="px-3 py-2">状态</th>
            {isAdmin && <th className="px-3 py-2">导入批次</th>}
            {isAdmin && <th className="px-3 py-2">导入日期</th>}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.id} className="border-b hover:bg-muted/40">
              {isAdmin && (
                <td className="px-3 py-2">
                  <input
                    type="checkbox"
                    checked={selectedIds.includes(row.id)}
                    onChange={() => onToggle(row.id)}
                    aria-label={`选择 ${row.case_no}`}
                  />
                </td>
              )}
              <td className="px-3 py-2 font-medium">
                <Link href={`/cases/${row.id}`} className="text-primary hover:underline">
                  {row.case_no}
                </Link>
              </td>
              <td className="px-3 py-2">{row.debtor?.name ?? row.title ?? "-"}</td>
              <td className="px-3 py-2">{row.debtor?.debtor_no ?? "-"}</td>
              <td className="px-3 py-2">{row.case_type}</td>
              <td className="px-3 py-2">{row.proxy_stage ?? "-"}</td>
              <td className="px-3 py-2">{formatDate(row.entrusted_at)}</td>
              <td className="px-3 py-2">{row.overdue_days ?? "-"}</td>
              <td className="px-3 py-2">{formatAgencyFeeRate(row.agency_fee_rate)}</td>
              <td className="px-3 py-2">{row.proxy_lawyer_name ?? row.lead_lawyer?.name ?? "-"}</td>
              <td className="px-3 py-2">{row.assigned_assistant?.name ?? "-"}</td>
              <td className="px-3 py-2">
                <Badge variant="secondary">{caseStatusLabel(row.status)}</Badge>
              </td>
              {isAdmin && <td className="px-3 py-2">{row.import_batch?.batch_no ?? "-"}</td>}
              {isAdmin && <td className="px-3 py-2">{formatDate(row.import_batch?.imported_at)}</td>}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
