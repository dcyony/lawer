"use client";

import { useCallback, useEffect, useState } from "react";
import { DebtorFormDialog } from "@/components/debtors/debtor-form-dialog";
import { DebtorTable } from "@/components/debtors/debtor-table";
import { DebtorToolbar } from "@/components/debtors/debtor-toolbar";
import { AppHeader } from "@/components/layout/app-header";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { fetchDebtors, deleteDebtor } from "@/lib/api/debtors";
import { ApiError } from "@/lib/api";
import type { DebtorItem } from "@/types/api";

export default function DebtorsPage() {
  const [rows, setRows] = useState<DebtorItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize] = useState(20);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [keyword, setKeyword] = useState("");
  const [debtorType, setDebtorType] = useState("");

  const [formOpen, setFormOpen] = useState(false);
  const [editingDebtor, setEditingDebtor] = useState<DebtorItem | null>(null);

  const loadDebtors = useCallback(
    async (overridePage?: number) => {
      const currentPage = overridePage ?? page;
      setLoading(true);
      setError(null);
      try {
        const data = await fetchDebtors({
          page: currentPage,
          page_size: pageSize,
          keyword: keyword || undefined,
          debtor_type: debtorType || undefined,
        });
        setRows(data.items);
        setTotal(data.total);
      } catch (e) {
        setError(e instanceof Error ? e.message : "加载失败");
      } finally {
        setLoading(false);
      }
    },
    [page, pageSize, keyword, debtorType]
  );

  useEffect(() => {
    loadDebtors();
  }, [page, loadDebtors]);

  function handleSearch() {
    if (page === 1) {
      loadDebtors(1);
    } else {
      setPage(1);
    }
  }

  function handleCreate() {
    setEditingDebtor(null);
    setFormOpen(true);
  }

  function handleEdit(debtor: DebtorItem) {
    setEditingDebtor(debtor);
    setFormOpen(true);
  }

  async function handleDelete(debtor: DebtorItem) {
    const label = debtor.debtor_no ? `${debtor.name}（${debtor.debtor_no}）` : debtor.name;
    if (!confirm(`确认删除债务人「${label}」？\n\n若存在未结案件将无法删除。`)) return;

    setError(null);
    try {
      await deleteDebtor(debtor.id);
      await loadDebtors();
    } catch (e) {
      if (e instanceof ApiError && e.code === 40901) {
        setError("删除失败：该债务人存在未结案件，请先结案或归档相关案件。");
      } else {
        setError(e instanceof Error ? e.message : "删除失败");
      }
    }
  }

  const totalPages = Math.max(1, Math.ceil(total / pageSize));

  return (
    <div>
      <AppHeader title="债务人管理" />
      <div className="space-y-4 p-6">
        <DebtorToolbar
          keyword={keyword}
          debtorType={debtorType}
          onKeywordChange={setKeyword}
          onDebtorTypeChange={setDebtorType}
          onSearch={handleSearch}
          onCreate={handleCreate}
        />

        {error && <Alert className="border-red-200 bg-red-50 text-red-900">{error}</Alert>}

        <Card>
          <CardContent className="p-0 pt-4">
            <DebtorTable rows={rows} loading={loading} onEdit={handleEdit} onDelete={handleDelete} />
          </CardContent>
        </Card>

        {total > pageSize && (
          <div className="flex items-center justify-between text-sm text-muted-foreground">
            <span>
              共 {total} 条，第 {page} / {totalPages} 页
            </span>
            <div className="flex gap-2">
              <Button size="sm" variant="outline" disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>
                上一页
              </Button>
              <Button
                size="sm"
                variant="outline"
                disabled={page >= totalPages}
                onClick={() => setPage((p) => p + 1)}
              >
                下一页
              </Button>
            </div>
          </div>
        )}
      </div>

      <DebtorFormDialog
        open={formOpen}
        debtor={editingDebtor}
        onClose={() => setFormOpen(false)}
        onSuccess={loadDebtors}
      />
    </div>
  );
}
