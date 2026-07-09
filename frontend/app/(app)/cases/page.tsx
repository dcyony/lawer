"use client";

import { useCallback, useEffect, useState } from "react";
import { BatchAssignDialog } from "@/components/cases/batch-assign-dialog";
import { CaseFormDialog } from "@/components/cases/case-form-dialog";
import { CaseTable } from "@/components/cases/case-table";
import { CaseToolbar } from "@/components/cases/case-toolbar";
import { ImportDialog } from "@/components/cases/import-dialog";
import { AppHeader } from "@/components/layout/app-header";
import { useAuth } from "@/components/providers/auth-provider";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { batchCloseCases, fetchCases, fetchImportBatches } from "@/lib/api/cases";
import { isAdmin } from "@/lib/auth-storage";
import type { CaseItem, ImportBatchItem } from "@/types/api";

export default function CasesPage() {
  const { user } = useAuth();
  const admin = isAdmin(user);

  const [rows, setRows] = useState<CaseItem[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [keyword, setKeyword] = useState("");
  const [status, setStatus] = useState("");
  const [importBatchId, setImportBatchId] = useState("");
  const [batches, setBatches] = useState<ImportBatchItem[]>([]);

  const [selectedIds, setSelectedIds] = useState<number[]>([]);
  const [importOpen, setImportOpen] = useState(false);
  const [createOpen, setCreateOpen] = useState(false);
  const [assignOpen, setAssignOpen] = useState(false);

  const loadCases = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await fetchCases({
        page: 1,
        page_size: 50,
        keyword: keyword || undefined,
        status: status || undefined,
        import_batch_id: importBatchId ? Number(importBatchId) : undefined,
      });
      setRows(data.items);
      setTotal(data.total);
      setSelectedIds([]);
    } catch (e) {
      setError(e instanceof Error ? e.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, [keyword, status, importBatchId]);

  useEffect(() => {
    loadCases();
  }, [loadCases]);

  useEffect(() => {
    if (!admin) return;
    fetchImportBatches()
      .then((data) => setBatches(data.items))
      .catch(() => undefined);
  }, [admin, importOpen, createOpen]);

  function toggleSelect(id: number) {
    setSelectedIds((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
  }

  function toggleAll() {
    if (rows.every((r) => selectedIds.includes(r.id))) {
      setSelectedIds([]);
    } else {
      setSelectedIds(rows.map((r) => r.id));
    }
  }

  async function handleBatchClose() {
    if (selectedIds.length === 0) return;
    if (!confirm(`确认关闭选中的 ${selectedIds.length} 个案件？`)) return;
    try {
      const result = await batchCloseCases(selectedIds);
      if (result.errors?.length) {
        alert(`已关闭 ${result.updated_count} 个，部分失败：\n${result.errors.join("\n")}`);
      }
      loadCases();
    } catch (e) {
      alert(e instanceof Error ? e.message : "批量关闭失败");
    }
  }

  return (
    <div>
      <AppHeader title="案件管理" />
      <div className="space-y-4 p-6">
        <CaseToolbar
          isAdmin={admin}
          keyword={keyword}
          status={status}
          importBatchId={importBatchId}
          batches={batches}
          onKeywordChange={setKeyword}
          onStatusChange={setStatus}
          onImportBatchChange={setImportBatchId}
          onSearch={loadCases}
          onImport={() => setImportOpen(true)}
          onCreate={() => setCreateOpen(true)}
        />

        {admin && selectedIds.length > 0 && (
          <div className="flex items-center gap-2 rounded-md border bg-muted/50 px-4 py-2">
            <span className="text-sm">已选 {selectedIds.length} 项</span>
            <Button size="sm" variant="outline" onClick={() => setAssignOpen(true)}>
              批量分配
            </Button>
            <Button size="sm" variant="destructive" onClick={handleBatchClose}>
              批量关闭
            </Button>
          </div>
        )}

        <Card>
          <CardContent className="p-0 pt-4">
            {loading && <p className="px-6 py-8 text-center text-muted-foreground">加载中…</p>}
            {error && <Alert className="m-4">{error}</Alert>}
            {!loading && !error && rows.length === 0 && (
              <p className="px-6 py-8 text-center text-muted-foreground">暂无案件</p>
            )}
            {!loading && rows.length > 0 && (
              <CaseTable
                rows={rows}
                isAdmin={admin}
                selectedIds={selectedIds}
                onToggle={toggleSelect}
                onToggleAll={toggleAll}
              />
            )}
            {!loading && total > 0 && (
              <p className="border-t px-6 py-3 text-sm text-muted-foreground">共 {total} 条记录</p>
            )}
          </CardContent>
        </Card>
      </div>

      <ImportDialog open={importOpen} onClose={() => setImportOpen(false)} onSuccess={loadCases} />
      <CaseFormDialog open={createOpen} onClose={() => setCreateOpen(false)} onSuccess={loadCases} />
      <BatchAssignDialog
        open={assignOpen}
        caseIds={selectedIds}
        onClose={() => setAssignOpen(false)}
        onSuccess={loadCases}
      />
    </div>
  );
}
