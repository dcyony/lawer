"use client";

import { useEffect, useState } from "react";
import { AppHeader } from "@/components/layout/app-header";
import { Card, CardContent } from "@/components/ui/card";
import { apiFetch } from "@/lib/api";
import type { Paginated } from "@/types/api";

interface ListPageProps<T> {
  title: string;
  endpoint: string;
  columns: { key: keyof T | string; label: string; render?: (row: T) => React.ReactNode }[];
  emptyText?: string;
}

export function ListPage<T extends { id: number }>({ title, endpoint, columns, emptyText = "暂无数据" }: ListPageProps<T>) {
  const [rows, setRows] = useState<T[]>([]);
  const [total, setTotal] = useState(0);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    apiFetch<Paginated<T>>(`${endpoint}?page=1&page_size=20`)
      .then((data) => {
        setRows(data.items);
        setTotal(data.total);
      })
      .catch((err) => setError(err instanceof Error ? err.message : "加载失败"))
      .finally(() => setLoading(false));
  }, [endpoint]);

  return (
    <>
      <AppHeader title={title} />
      <div className="flex-1 p-6">
        <Card>
          <CardContent className="p-0">
            {error && <p className="p-4 text-sm text-destructive">{error}</p>}
            {loading ? (
              <p className="p-6 text-sm text-muted-foreground">加载中…</p>
            ) : rows.length === 0 ? (
              <p className="p-6 text-sm text-muted-foreground">{emptyText}</p>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead className="border-b bg-muted/40 text-left text-muted-foreground">
                    <tr>
                      {columns.map((col) => (
                        <th key={String(col.key)} className="px-4 py-3 font-medium">
                          {col.label}
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {rows.map((row) => (
                      <tr key={row.id} className="border-b last:border-0 hover:bg-muted/20">
                        {columns.map((col) => (
                          <td key={String(col.key)} className="px-4 py-3">
                            {col.render ? col.render(row) : String((row as Record<string, unknown>)[col.key as string] ?? "-")}
                          </td>
                        ))}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
            {!loading && rows.length > 0 && (
              <p className="border-t px-4 py-3 text-xs text-muted-foreground">共 {total} 条记录</p>
            )}
          </CardContent>
        </Card>
      </div>
    </>
  );
}
