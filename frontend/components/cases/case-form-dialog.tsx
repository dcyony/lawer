"use client";

import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { parseAgencyFeeRate } from "@/lib/utils";
import { createCase } from "@/lib/api/cases";
import type { CreateCasePayload } from "@/types/api";

interface CaseFormDialogProps {
  open: boolean;
  onClose: () => void;
  onSuccess: () => void;
}

interface FormState {
  debtor_name: string;
  debtor_no: string;
  case_type: string;
  proxy_stage: string;
  entrusted_at: string;
  overdue_days: string;
  base_agency_fee: string;
  agency_fee_rate: string;
  proxy_lawyer_name: string;
  proxy_lawyer_phone: string;
}

const emptyForm: FormState = {
  debtor_name: "",
  debtor_no: "",
  case_type: "",
  proxy_stage: "",
  entrusted_at: "",
  overdue_days: "",
  base_agency_fee: "",
  agency_fee_rate: "",
  proxy_lawyer_name: "",
  proxy_lawyer_phone: "",
};

export function CaseFormDialog({ open, onClose, onSuccess }: CaseFormDialogProps) {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [form, setForm] = useState<FormState>(emptyForm);

  function update(field: keyof FormState, value: string) {
    setForm((prev) => ({ ...prev, [field]: value }));
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!form.debtor_name || !form.case_type) {
      setError("债务人名称和案件类型为必填");
      return;
    }
    setLoading(true);
    setError(null);
    const rateRaw = form.agency_fee_rate.trim();
    let agencyFeeRate: number | undefined;
    if (rateRaw) {
      agencyFeeRate = parseAgencyFeeRate(rateRaw);
      if (agencyFeeRate === undefined) {
        setError("代理费费率格式无效，请输入如 5% 或 5");
        setLoading(false);
        return;
      }
    }
    const payload: CreateCasePayload = {
      debtor_name: form.debtor_name,
      case_type: form.case_type,
      title: `${form.debtor_name} - ${form.case_type}`,
      debtor_no: form.debtor_no || undefined,
      proxy_stage: form.proxy_stage || undefined,
      entrusted_at: form.entrusted_at || undefined,
      proxy_lawyer_name: form.proxy_lawyer_name || undefined,
      proxy_lawyer_phone: form.proxy_lawyer_phone || undefined,
      overdue_days: form.overdue_days ? Number(form.overdue_days) : undefined,
      base_agency_fee: form.base_agency_fee ? Number(form.base_agency_fee) : undefined,
      agency_fee_rate: agencyFeeRate,
      status: "pending_assignment",
    };
    try {
      await createCase(payload);
      onSuccess();
      handleClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "创建失败");
    } finally {
      setLoading(false);
    }
  }

  function handleClose() {
    setForm(emptyForm);
    setError(null);
    onClose();
  }

  return (
    <Dialog open={open} onClose={handleClose} title="新建案件" className="max-w-xl">
      <form onSubmit={handleSubmit} className="space-y-3">
        <div className="grid grid-cols-2 gap-3">
          <div className="col-span-2 space-y-1">
            <Label>债务人名称 *</Label>
            <Input value={form.debtor_name} onChange={(e) => update("debtor_name", e.target.value)} />
          </div>
          <div className="space-y-1">
            <Label>债务人编号</Label>
            <Input value={form.debtor_no} onChange={(e) => update("debtor_no", e.target.value)} />
          </div>
          <div className="space-y-1">
            <Label>案件类型 *</Label>
            <Input value={form.case_type} onChange={(e) => update("case_type", e.target.value)} />
          </div>
          <div className="space-y-1">
            <Label>案件代理阶段</Label>
            <Input value={form.proxy_stage} onChange={(e) => update("proxy_stage", e.target.value)} />
          </div>
          <div className="space-y-1">
            <Label>委案时间</Label>
            <Input type="date" value={form.entrusted_at} onChange={(e) => update("entrusted_at", e.target.value)} />
          </div>
          <div className="space-y-1">
            <Label>逾期天数</Label>
            <Input type="number" value={form.overdue_days} onChange={(e) => update("overdue_days", e.target.value)} />
          </div>
          <div className="space-y-1">
            <Label>基础代理费</Label>
            <Input
              type="number"
              step="0.01"
              value={form.base_agency_fee}
              onChange={(e) => update("base_agency_fee", e.target.value)}
            />
          </div>
          <div className="space-y-1">
            <Label>代理费费率</Label>
            <Input
              placeholder="如 5% 或 5"
              value={form.agency_fee_rate}
              onChange={(e) => update("agency_fee_rate", e.target.value)}
            />
          </div>
          <div className="space-y-1">
            <Label>代理律师</Label>
            <Input value={form.proxy_lawyer_name} onChange={(e) => update("proxy_lawyer_name", e.target.value)} />
          </div>
          <div className="space-y-1">
            <Label>代理律师联系方式</Label>
            <Input value={form.proxy_lawyer_phone} onChange={(e) => update("proxy_lawyer_phone", e.target.value)} />
          </div>
        </div>
        {error && <p className="text-sm text-destructive">{error}</p>}
        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" onClick={handleClose}>
            取消
          </Button>
          <Button type="submit" disabled={loading}>
            {loading ? "保存中…" : "保存"}
          </Button>
        </div>
      </form>
    </Dialog>
  );
}
