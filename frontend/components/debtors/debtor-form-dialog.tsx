"use client";

import { useEffect, useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { createDebtor, updateDebtor } from "@/lib/api/debtors";
import { DEBTOR_TYPE_LABELS, DEBTOR_TYPES } from "@/types/api";
import type { DebtorItem, DebtorType } from "@/types/api";

interface DebtorFormDialogProps {
  open: boolean;
  debtor: DebtorItem | null;
  onClose: () => void;
  onSuccess: () => void;
}

interface FormState {
  debtor_no: string;
  name: string;
  debtor_type: DebtorType;
  phone: string;
  email: string;
  id_number: string;
  address: string;
  notes: string;
}

const emptyForm: FormState = {
  debtor_no: "",
  name: "",
  debtor_type: "individual",
  phone: "",
  email: "",
  id_number: "",
  address: "",
  notes: "",
};

export function DebtorFormDialog({ open, debtor, onClose, onSuccess }: DebtorFormDialogProps) {
  const isEdit = !!debtor;
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [form, setForm] = useState<FormState>(emptyForm);

  useEffect(() => {
    if (!open) return;
    if (debtor) {
      setForm({
        debtor_no: debtor.debtor_no ?? "",
        name: debtor.name,
        debtor_type: (debtor.debtor_type as DebtorType) || "individual",
        phone: debtor.phone ?? "",
        email: debtor.email ?? "",
        id_number: debtor.id_number ?? "",
        address: debtor.address ?? "",
        notes: debtor.notes ?? "",
      });
    } else {
      setForm(emptyForm);
    }
    setError(null);
  }, [open, debtor]);

  function updateField<K extends keyof FormState>(field: K, value: FormState[K]) {
    setForm((prev) => ({ ...prev, [field]: value }));
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!isEdit && !form.debtor_no.trim()) {
      setError("债务人编号为必填");
      return;
    }
    if (!form.name.trim()) {
      setError("债务人名称为必填");
      return;
    }

    setLoading(true);
    setError(null);
    try {
      const contact = {
        phone: form.phone.trim() || undefined,
        email: form.email.trim() || undefined,
        id_number: form.id_number.trim() || undefined,
        address: form.address.trim() || undefined,
        notes: form.notes.trim() || undefined,
      };
      if (isEdit && debtor) {
        await updateDebtor(debtor.id, {
          name: form.name.trim(),
          debtor_type: form.debtor_type,
          ...contact,
        });
      } else {
        await createDebtor({
          debtor_no: form.debtor_no.trim(),
          name: form.name.trim(),
          debtor_type: form.debtor_type,
          ...contact,
        });
      }
      onSuccess();
      onClose();
    } catch (err) {
      const msg = err instanceof Error ? err.message : "保存失败";
      if (msg.includes("conflict") || msg.includes("409")) {
        setError("债务人编号已存在，请更换后重试");
      } else {
        setError(msg);
      }
    } finally {
      setLoading(false);
    }
  }

  return (
    <Dialog open={open} onClose={onClose} title={isEdit ? "编辑债务人" : "新建债务人"} className="max-w-xl">
      <form onSubmit={handleSubmit} className="space-y-4">
        {error && <Alert className="border-red-200 bg-red-50 text-red-900">{error}</Alert>}

        <div className="grid grid-cols-2 gap-3">
          <div className="space-y-2">
            <Label htmlFor="debtor_no">债务人编号 *</Label>
            <Input
              id="debtor_no"
              value={form.debtor_no}
              onChange={(e) => updateField("debtor_no", e.target.value)}
              disabled={isEdit}
              placeholder="与导入模板债务人编号一致"
            />
            {isEdit && (
              <p className="text-xs text-muted-foreground">债务人编号创建后不可修改，以保证与导入数据一致。</p>
            )}
          </div>
          <div className="space-y-2">
            <Label htmlFor="debtor_type">债务人类型 *</Label>
            <select
              id="debtor_type"
              value={form.debtor_type}
              onChange={(e) => updateField("debtor_type", e.target.value as DebtorType)}
              className="h-10 w-full rounded-md border border-input bg-background px-3 text-sm"
            >
              {DEBTOR_TYPES.map((code) => (
                <option key={code} value={code}>
                  {DEBTOR_TYPE_LABELS[code]}
                </option>
              ))}
            </select>
          </div>
          <div className="col-span-2 space-y-2">
            <Label htmlFor="name">债务人名称 *</Label>
            <Input id="name" value={form.name} onChange={(e) => updateField("name", e.target.value)} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="phone">电话</Label>
            <Input id="phone" value={form.phone} onChange={(e) => updateField("phone", e.target.value)} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="email">邮箱</Label>
            <Input id="email" type="email" value={form.email} onChange={(e) => updateField("email", e.target.value)} />
          </div>
          <div className="col-span-2 space-y-2">
            <Label htmlFor="id_number">证件号 / 统一社会信用代码</Label>
            <Input
              id="id_number"
              value={form.id_number}
              onChange={(e) => updateField("id_number", e.target.value)}
            />
          </div>
          <div className="col-span-2 space-y-2">
            <Label htmlFor="address">地址</Label>
            <Input id="address" value={form.address} onChange={(e) => updateField("address", e.target.value)} />
          </div>
          <div className="col-span-2 space-y-2">
            <Label htmlFor="notes">备注</Label>
            <Input id="notes" value={form.notes} onChange={(e) => updateField("notes", e.target.value)} />
          </div>
        </div>

        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" onClick={onClose}>
            取消
          </Button>
          <Button type="submit" disabled={loading}>
            {loading ? "保存中..." : "保存"}
          </Button>
        </div>
      </form>
    </Dialog>
  );
}
