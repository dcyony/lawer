"use client";

import { useEffect, useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { createUser, updateUser } from "@/lib/api/users";
import { ROLE_LABELS, SYSTEM_ROLES, USER_STATUS_LABELS } from "@/types/api";
import type { UserItem } from "@/types/api";

interface UserFormDialogProps {
  open: boolean;
  user: UserItem | null;
  onClose: () => void;
  onSuccess: () => void;
}

interface FormState {
  name: string;
  email: string;
  phone: string;
  password: string;
  status: string;
  roles: string[];
}

const emptyForm: FormState = {
  name: "",
  email: "",
  phone: "",
  password: "",
  status: "active",
  roles: [],
};

export function UserFormDialog({ open, user, onClose, onSuccess }: UserFormDialogProps) {
  const isEdit = !!user;
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [form, setForm] = useState<FormState>(emptyForm);

  useEffect(() => {
    if (!open) return;
    if (user) {
      setForm({
        name: user.name,
        email: user.email,
        phone: user.phone ?? "",
        password: "",
        status: user.status,
        roles: [...user.roles],
      });
    } else {
      setForm(emptyForm);
    }
    setError(null);
  }, [open, user]);

  function updateField<K extends keyof FormState>(field: K, value: FormState[K]) {
    setForm((prev) => ({ ...prev, [field]: value }));
  }

  function toggleRole(code: string) {
    setForm((prev) => ({
      ...prev,
      roles: prev.roles.includes(code) ? prev.roles.filter((r) => r !== code) : [...prev.roles, code],
    }));
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!form.name.trim()) {
      setError("姓名为必填");
      return;
    }
    if (!isEdit && !form.email.trim()) {
      setError("邮箱为必填");
      return;
    }
    if (!isEdit && form.password.length < 8) {
      setError("初始密码至少 8 位");
      return;
    }
    if (form.roles.length === 0) {
      setError("请至少选择一个角色");
      return;
    }

    setLoading(true);
    setError(null);
    try {
      if (isEdit && user) {
        await updateUser(user.id, {
          name: form.name.trim(),
          phone: form.phone.trim() || undefined,
          status: form.status,
          roles: form.roles,
        });
      } else {
        await createUser({
          name: form.name.trim(),
          email: form.email.trim(),
          phone: form.phone.trim() || undefined,
          password: form.password,
          roles: form.roles,
        });
      }
      onSuccess();
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "保存失败");
    } finally {
      setLoading(false);
    }
  }

  return (
    <Dialog open={open} onClose={onClose} title={isEdit ? "编辑用户" : "新建用户"}>
      <form onSubmit={handleSubmit} className="space-y-4">
        {error && <Alert className="border-red-200 bg-red-50 text-red-900">{error}</Alert>}

        <div className="space-y-2">
          <Label htmlFor="name">姓名</Label>
          <Input id="name" value={form.name} onChange={(e) => updateField("name", e.target.value)} />
        </div>

        <div className="space-y-2">
          <Label htmlFor="email">邮箱</Label>
          <Input
            id="email"
            type="email"
            value={form.email}
            onChange={(e) => updateField("email", e.target.value)}
            disabled={isEdit}
          />
        </div>

        <div className="space-y-2">
          <Label htmlFor="phone">手机</Label>
          <Input id="phone" value={form.phone} onChange={(e) => updateField("phone", e.target.value)} />
        </div>

        {!isEdit && (
          <div className="space-y-2">
            <Label htmlFor="password">初始密码</Label>
            <Input
              id="password"
              type="password"
              value={form.password}
              onChange={(e) => updateField("password", e.target.value)}
              placeholder="至少 8 位"
            />
          </div>
        )}

        {isEdit && (
          <div className="space-y-2">
            <Label htmlFor="status">状态</Label>
            <select
              id="status"
              value={form.status}
              onChange={(e) => updateField("status", e.target.value)}
              className="h-10 w-full rounded-md border border-input bg-background px-3 text-sm"
            >
              {Object.entries(USER_STATUS_LABELS).map(([value, label]) => (
                <option key={value} value={value}>
                  {label}
                </option>
              ))}
            </select>
          </div>
        )}

        <div className="space-y-2">
          <Label>角色</Label>
          <div className="flex flex-wrap gap-3">
            {SYSTEM_ROLES.map((code) => (
              <label key={code} className="flex cursor-pointer items-center gap-2 text-sm">
                <input
                  type="checkbox"
                  checked={form.roles.includes(code)}
                  onChange={() => toggleRole(code)}
                  className="rounded border-input"
                />
                {ROLE_LABELS[code]}
              </label>
            ))}
          </div>
        </div>

        {isEdit && (
          <p className="text-xs text-muted-foreground">角色或状态变更后，用户需重新登录后权限完全生效。</p>
        )}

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
