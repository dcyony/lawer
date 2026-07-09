"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import { DebtorFormDialog } from "@/components/debtors/debtor-form-dialog";
import { AppHeader } from "@/components/layout/app-header";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { formatDebtorType, fetchDebtor, deleteDebtor } from "@/lib/api/debtors";
import { ApiError } from "@/lib/api";
import { CREDIT_STATUS_LABELS } from "@/lib/case-status";
import { caseStatusLabel } from "@/lib/case-status";
import { formatDateTime } from "@/lib/utils";
import type { DebtorDetail, DebtorItem } from "@/types/api";

const SOURCE_LABELS: Record<string, string> = {
  import: "导入",
  manual: "手动",
};

function InfoRow({ label, value }: { label: string; value?: string | number | null }) {
  return (
    <div className="grid grid-cols-3 gap-2 py-1 text-sm">
      <span className="text-muted-foreground">{label}</span>
      <span className="col-span-2 break-all">{value ?? "-"}</span>
    </div>
  );
}

export default function DebtorDetailPage() {
  const params = useParams();
  const router = useRouter();
  const debtorId = Number(params.id);

  const [detail, setDetail] = useState<DebtorDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [formOpen, setFormOpen] = useState(false);
  const [deleting, setDeleting] = useState(false);

  const loadDetail = useCallback(async () => {
    if (!debtorId || Number.isNaN(debtorId)) return;
    setLoading(true);
    setError(null);
    try {
      setDetail(await fetchDebtor(debtorId));
    } catch (e) {
      setError(e instanceof Error ? e.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, [debtorId]);

  useEffect(() => {
    loadDetail();
  }, [loadDetail]);

  async function handleDelete() {
    if (!detail) return;
    const label = detail.debtor_no ? `${detail.name}（${detail.debtor_no}）` : detail.name;
    if (!confirm(`确认删除债务人「${label}」？\n\n若存在未结案件将无法删除。`)) return;

    setDeleting(true);
    setError(null);
    try {
      await deleteDebtor(detail.id);
      router.push("/debtors");
    } catch (e) {
      if (e instanceof ApiError && e.code === 40901) {
        setError("删除失败：该债务人存在未结案件，请先结案或归档相关案件。");
      } else {
        setError(e instanceof Error ? e.message : "删除失败");
      }
    } finally {
      setDeleting(false);
    }
  }

  if (loading) {
    return (
      <div>
        <AppHeader title="债务人详情" />
        <p className="p-6 text-sm text-muted-foreground">加载中...</p>
      </div>
    );
  }

  if (error || !detail) {
    return (
      <div>
        <AppHeader title="债务人详情" />
        <div className="p-6">
          <Alert className="border-red-200 bg-red-50 text-red-900">{error ?? "债务人不存在"}</Alert>
          <Button variant="outline" className="mt-4" asChild>
            <Link href="/debtors">返回列表</Link>
          </Button>
        </div>
      </div>
    );
  }

  const editingItem: DebtorItem = {
    id: detail.id,
    debtor_no: detail.debtor_no,
    name: detail.name,
    debtor_type: detail.debtor_type,
    phone: detail.phone,
    email: detail.email,
    id_number: detail.id_number,
    address: detail.address,
    notes: detail.notes,
    credit_status: detail.credit_status,
    created_at: detail.created_at,
  };

  return (
    <div>
      <AppHeader title="债务人详情" />

      <div className="space-y-4 p-6">
        {error && <Alert className="border-red-200 bg-red-50 text-red-900">{error}</Alert>}

        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 className="text-xl font-semibold">{detail.name}</h2>
            {detail.debtor_no && (
              <p className="text-sm text-muted-foreground font-mono">编号 {detail.debtor_no}</p>
            )}
          </div>
          <div className="flex gap-2">
            <Button variant="outline" size="sm" asChild>
              <Link href="/debtors">返回列表</Link>
            </Button>
            <Button size="sm" onClick={() => setFormOpen(true)}>
              编辑
            </Button>
            <Button
              size="sm"
              variant="outline"
              className="text-red-600 hover:text-red-700"
              disabled={deleting}
              onClick={handleDelete}
            >
              {deleting ? "删除中..." : "删除"}
            </Button>
          </div>
        </div>

        <div className="grid gap-4 lg:grid-cols-2">
          <Card>
            <CardHeader className="pb-2 text-base font-medium">基本信息</CardHeader>
            <CardContent className="space-y-1">
              <InfoRow label="债务人编号" value={detail.debtor_no} />
              <InfoRow label="债务人名称" value={detail.name} />
              <InfoRow label="类型" value={formatDebtorType(detail.debtor_type)} />
              <InfoRow
                label="信用状态"
                value={CREDIT_STATUS_LABELS[detail.credit_status ?? "normal"] ?? detail.credit_status}
              />
              <InfoRow label="电话" value={detail.phone} />
              <InfoRow label="邮箱" value={detail.email} />
              <InfoRow label="证件号" value={detail.id_number} />
              <InfoRow label="地址" value={detail.address} />
              <InfoRow label="备注" value={detail.notes} />
              <InfoRow label="创建时间" value={formatDateTime(detail.created_at)} />
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="pb-2 text-base font-medium">统计</CardHeader>
            <CardContent className="space-y-3 text-sm">
              <div className="flex items-center justify-between rounded-md bg-muted px-3 py-2">
                <span>关联案件</span>
                <span className="text-lg font-semibold">{detail.case_count}</span>
              </div>
              <div className="flex items-center justify-between rounded-md bg-muted px-3 py-2">
                <span>涉及导入批次</span>
                <span className="text-lg font-semibold">{detail.import_batches.length}</span>
              </div>
              {detail.case_count > detail.cases.length && (
                <p className="text-xs text-muted-foreground">
                  下方案件列表最多展示 {detail.cases.length} 条，共 {detail.case_count} 条
                </p>
              )}
            </CardContent>
          </Card>
        </div>

        <Card>
          <CardHeader className="pb-2 text-base font-medium">导入批次</CardHeader>
          <CardContent>
            {detail.import_batches.length === 0 ? (
              <p className="text-sm text-muted-foreground">暂无导入批次（案件均为手动创建或未关联批次）</p>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-left text-muted-foreground">
                      <th className="py-2 pr-3">批次号</th>
                      <th className="py-2 pr-3">文件名</th>
                      <th className="py-2 pr-3">导入时间</th>
                      <th className="py-2">本债务人案件数</th>
                    </tr>
                  </thead>
                  <tbody>
                    {detail.import_batches.map((b) => (
                      <tr key={b.id} className="border-b last:border-0">
                        <td className="py-2 pr-3 font-mono text-xs">{b.batch_no}</td>
                        <td className="py-2 pr-3">{b.file_name}</td>
                        <td className="py-2 pr-3">{formatDateTime(b.imported_at)}</td>
                        <td className="py-2">{b.case_count}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2 text-base font-medium">关联案件</CardHeader>
          <CardContent>
            {detail.cases.length === 0 ? (
              <p className="text-sm text-muted-foreground">暂无关联案件</p>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-left text-muted-foreground">
                      <th className="py-2 pr-3">内部编号</th>
                      <th className="py-2 pr-3">标题</th>
                      <th className="py-2 pr-3">类型</th>
                      <th className="py-2 pr-3">状态</th>
                      <th className="py-2 pr-3">来源</th>
                      <th className="py-2 pr-3">导入批次</th>
                      <th className="py-2">创建时间</th>
                    </tr>
                  </thead>
                  <tbody>
                    {detail.cases.map((c) => (
                      <tr key={c.id} className="border-b last:border-0">
                        <td className="py-2 pr-3">
                          <Link href={`/cases/${c.id}`} className="font-mono text-xs text-primary hover:underline">
                            {c.case_no}
                          </Link>
                        </td>
                        <td className="py-2 pr-3 max-w-[200px] truncate" title={c.title}>
                          {c.title}
                        </td>
                        <td className="py-2 pr-3">{c.case_type}</td>
                        <td className="py-2 pr-3">
                          <Badge variant="secondary">{caseStatusLabel(c.status)}</Badge>
                        </td>
                        <td className="py-2 pr-3">{SOURCE_LABELS[c.source ?? ""] ?? c.source ?? "-"}</td>
                        <td className="py-2 pr-3 font-mono text-xs">
                          {c.import_batch?.batch_no ?? "-"}
                        </td>
                        <td className="py-2">{formatDateTime(c.created_at)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <DebtorFormDialog
        open={formOpen}
        debtor={editingItem}
        onClose={() => setFormOpen(false)}
        onSuccess={loadDetail}
      />
    </div>
  );
}
