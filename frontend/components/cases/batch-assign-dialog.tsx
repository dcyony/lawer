"use client";

import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { Label } from "@/components/ui/label";
import { batchAssignCases, fetchAssistants, fetchLawyers } from "@/lib/api/cases";
import type { UserItem } from "@/types/api";

interface BatchAssignDialogProps {
  open: boolean;
  caseIds: number[];
  onClose: () => void;
  onSuccess: () => void;
}

export function BatchAssignDialog({ open, caseIds, onClose, onSuccess }: BatchAssignDialogProps) {
  const [assistants, setAssistants] = useState<UserItem[]>([]);
  const [lawyers, setLawyers] = useState<UserItem[]>([]);
  const [assistantId, setAssistantId] = useState("");
  const [leadLawyerId, setLeadLawyerId] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    setAssistantId("");
    setLeadLawyerId("");
    setError(null);
    Promise.all([fetchAssistants(), fetchLawyers()])
      .then(([a, l]) => {
        setAssistants(a);
        setLawyers(l);
      })
      .catch(() => setError("加载用户列表失败"));
  }, [open]);

  async function handleSubmit() {
    if (!assistantId) {
      setError("请选择助理");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await batchAssignCases(
        caseIds,
        Number(assistantId),
        leadLawyerId ? Number(leadLawyerId) : undefined
      );
      onSuccess();
      onClose();
    } catch (e) {
      setError(e instanceof Error ? e.message : "分配失败");
    } finally {
      setLoading(false);
    }
  }

  return (
    <Dialog open={open} onClose={onClose} title="批量分配" className="max-w-md">
      <div className="space-y-4">
        <p className="text-sm text-muted-foreground">已选择 {caseIds.length} 个案件</p>
        <div className="space-y-2">
          <Label htmlFor="assistant">指定助理 *</Label>
          <select
            id="assistant"
            value={assistantId}
            onChange={(e) => setAssistantId(e.target.value)}
            className="flex h-10 w-full rounded-md border border-input bg-background px-3 text-sm"
          >
            <option value="">请选择</option>
            {assistants.map((a) => (
              <option key={a.id} value={a.id}>
                {a.name} ({a.email})
              </option>
            ))}
          </select>
        </div>
        <div className="space-y-2">
          <Label htmlFor="lead_lawyer">主办律师</Label>
          <select
            id="lead_lawyer"
            value={leadLawyerId}
            onChange={(e) => setLeadLawyerId(e.target.value)}
            className="flex h-10 w-full rounded-md border border-input bg-background px-3 text-sm"
          >
            <option value="">请选择（可选）</option>
            {lawyers.map((l) => (
              <option key={l.id} value={l.id}>
                {l.name} ({l.email})
              </option>
            ))}
          </select>
        </div>
        {error && <p className="text-sm text-destructive">{error}</p>}
        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={onClose}>
            取消
          </Button>
          <Button onClick={handleSubmit} disabled={loading}>
            {loading ? "分配中…" : "确认分配"}
          </Button>
        </div>
      </div>
    </Dialog>
  );
}
