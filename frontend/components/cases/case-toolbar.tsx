"use client";

import { Download, Plus, Upload } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { CASE_STATUS_OPTIONS } from "@/lib/case-status";
import { downloadImportTemplate } from "@/lib/api/cases";
import type { ImportBatchItem } from "@/types/api";

interface CaseToolbarProps {
  isAdmin: boolean;
  keyword: string;
  status: string;
  importBatchId: string;
  batches: ImportBatchItem[];
  onKeywordChange: (v: string) => void;
  onStatusChange: (v: string) => void;
  onImportBatchChange: (v: string) => void;
  onSearch: () => void;
  onImport: () => void;
  onCreate: () => void;
}

export function CaseToolbar({
  isAdmin,
  keyword,
  status,
  importBatchId,
  batches,
  onKeywordChange,
  onStatusChange,
  onImportBatchChange,
  onSearch,
  onImport,
  onCreate,
}: CaseToolbarProps) {
  return (
    <div className="flex flex-wrap items-center gap-3">
      <Input
        placeholder="搜索编号/标题"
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
        {CASE_STATUS_OPTIONS.map((opt) => (
          <option key={opt.value} value={opt.value}>
            {opt.label}
          </option>
        ))}
      </select>
      {isAdmin && (
        <select
          value={importBatchId}
          onChange={(e) => onImportBatchChange(e.target.value)}
          className="h-10 rounded-md border border-input bg-background px-3 text-sm"
        >
          <option value="">全部批次</option>
          {batches.map((b) => (
            <option key={b.id} value={b.id}>
              {b.batch_no}
            </option>
          ))}
        </select>
      )}
      <Button variant="outline" onClick={onSearch}>
        搜索
      </Button>
      <div className="ml-auto flex gap-2">
        {isAdmin && (
          <>
            <Button variant="outline" onClick={() => downloadImportTemplate().catch(() => alert("下载失败"))}>
              <Download className="h-4 w-4" />
              下载模板
            </Button>
            <Button variant="outline" onClick={onImport}>
              <Upload className="h-4 w-4" />
              导入案件
            </Button>
            <Button onClick={onCreate}>
              <Plus className="h-4 w-4" />
              新建案件
            </Button>
          </>
        )}
      </div>
    </div>
  );
}
