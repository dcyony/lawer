"use client";

import { useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { importCases, previewImportCases } from "@/lib/api/cases";
import { DEBTOR_IMPORT_ACTION_LABELS } from "@/lib/case-status";
import type { CaseImportPreviewResult, CaseImportResult } from "@/types/api";

interface ImportDialogProps {
  open: boolean;
  onClose: () => void;
  onSuccess: () => void;
}

type Step = "upload" | "preview" | "result";

export function ImportDialog({ open, onClose, onSuccess }: ImportDialogProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [step, setStep] = useState<Step>("upload");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [preview, setPreview] = useState<CaseImportPreviewResult | null>(null);
  const [result, setResult] = useState<CaseImportResult | null>(null);
  const [pendingFile, setPendingFile] = useState<File | null>(null);

  async function handlePreview() {
    const file = inputRef.current?.files?.[0];
    if (!file) {
      setError("请选择 Excel 文件");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      const data = await previewImportCases(file);
      setPreview(data);
      setPendingFile(file);
      setStep("preview");
    } catch (e) {
      setError(e instanceof Error ? e.message : "预览失败");
    } finally {
      setLoading(false);
    }
  }

  async function handleConfirmImport() {
    if (!pendingFile) return;
    setLoading(true);
    setError(null);
    try {
      const data = await importCases(pendingFile);
      setResult(data);
      setStep("result");
      onSuccess();
    } catch (e) {
      setError(e instanceof Error ? e.message : "导入失败");
    } finally {
      setLoading(false);
    }
  }

  function handleClose() {
    setStep("upload");
    setPreview(null);
    setResult(null);
    setPendingFile(null);
    setError(null);
    if (inputRef.current) inputRef.current.value = "";
    onClose();
  }

  function renderDebtorSummary(summary: CaseImportPreviewResult["debtor_summary"] | CaseImportResult["debtor_summary"]) {
    return (
      <div className="grid grid-cols-2 gap-2 text-sm md:grid-cols-4">
        <p>新建债务人：{summary.debtors_created}</p>
        <p>关联已有：{summary.debtors_linked}</p>
        <p>名称不一致：{summary.name_mismatch_warnings}</p>
        <p>占位名称：{summary.placeholder_names}</p>
      </div>
    );
  }

  return (
    <Dialog open={open} onClose={handleClose} title="导入案件" className="max-w-3xl">
      {step === "upload" && (
        <div className="space-y-4">
          <p className="text-sm text-muted-foreground">
            上传 .xlsx 文件后将先预览债务人匹配结果，确认后再写入。
          </p>
          <input ref={inputRef} type="file" accept=".xlsx" className="block w-full text-sm" />
          {error && <p className="text-sm text-destructive">{error}</p>}
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={handleClose}>
              取消
            </Button>
            <Button onClick={handlePreview} disabled={loading}>
              {loading ? "解析中…" : "预览导入"}
            </Button>
          </div>
        </div>
      )}

      {step === "preview" && preview && (
        <div className="space-y-4">
          <div className="rounded-md bg-muted p-3 space-y-2">
            <p className="text-sm">
              共 {preview.total_rows} 行，有效 {preview.valid_rows} 行，无效 {preview.invalid_rows} 行
            </p>
            {renderDebtorSummary(preview.debtor_summary)}
          </div>
          <div className="max-h-64 overflow-y-auto rounded border text-sm">
            <table className="w-full">
              <thead className="sticky top-0 bg-muted/80">
                <tr className="text-left text-muted-foreground">
                  <th className="px-2 py-1">行</th>
                  <th className="px-2 py-1">编号</th>
                  <th className="px-2 py-1">名称</th>
                  <th className="px-2 py-1">债务人</th>
                  <th className="px-2 py-1">说明</th>
                </tr>
              </thead>
              <tbody>
                {preview.results.map((r) => (
                  <tr key={r.row} className="border-t align-top">
                    <td className="px-2 py-1">{r.row}</td>
                    <td className="px-2 py-1 font-mono text-xs">{r.debtor_no ?? "-"}</td>
                    <td className="px-2 py-1">{r.debtor_name ?? "-"}</td>
                    <td className="px-2 py-1">
                      {DEBTOR_IMPORT_ACTION_LABELS[r.debtor_action ?? ""] ?? r.debtor_action ?? "-"}
                    </td>
                    <td className="px-2 py-1">
                      {!r.valid && r.error && <span className="text-destructive">{r.error}</span>}
                      {r.warnings?.map((w) => (
                        <p key={w} className="text-amber-700">
                          {w}
                        </p>
                      ))}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setStep("upload")}>
              返回
            </Button>
            <Button onClick={handleConfirmImport} disabled={loading || preview.valid_rows === 0}>
              {loading ? "导入中…" : "确认导入"}
            </Button>
          </div>
        </div>
      )}

      {step === "result" && result && (
        <div className="space-y-4">
          <div className="rounded-md bg-muted p-3 space-y-2 text-sm">
            <p>批次号：{result.batch_no}</p>
            <p>导入时间：{new Date(result.imported_at).toLocaleString("zh-CN")}</p>
            <p>
              成功 {result.success_count} 条，失败 {result.fail_count} 条
            </p>
            {renderDebtorSummary(result.debtor_summary)}
          </div>
          {result.results.some((r) => r.warnings && r.warnings.length > 0) && (
            <div className="max-h-40 overflow-y-auto text-sm">
              {result.results
                .filter((r) => r.warnings && r.warnings.length > 0)
                .map((r) => (
                  <div key={r.row} className="mb-2 text-amber-800">
                    <p className="font-medium">第 {r.row} 行</p>
                    {r.warnings!.map((w) => (
                      <p key={w}>{w}</p>
                    ))}
                  </div>
                ))}
            </div>
          )}
          {result.results.some((r) => !r.success) && (
            <div className="max-h-40 overflow-y-auto text-sm">
              {result.results
                .filter((r) => !r.success)
                .map((r) => (
                  <p key={r.row} className="text-destructive">
                    第 {r.row} 行：{r.error}
                  </p>
                ))}
            </div>
          )}
          <div className="flex justify-end">
            <Button onClick={handleClose}>完成</Button>
          </div>
        </div>
      )}
    </Dialog>
  );
}
