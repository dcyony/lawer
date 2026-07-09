"use client";

import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { ResetPasswordDialog } from "@/components/users/reset-password-dialog";
import { UserFormDialog } from "@/components/users/user-form-dialog";
import { UserTable } from "@/components/users/user-table";
import { UserToolbar } from "@/components/users/user-toolbar";
import { AppHeader } from "@/components/layout/app-header";
import { useAuth } from "@/components/providers/auth-provider";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { fetchUsers } from "@/lib/api/users";
import { isAdmin } from "@/lib/auth-storage";
import type { UserItem } from "@/types/api";

export default function UsersPage() {
  const { user, loading: authLoading } = useAuth();
  const router = useRouter();

  const [rows, setRows] = useState<UserItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize] = useState(20);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [keyword, setKeyword] = useState("");
  const [status, setStatus] = useState("");
  const [role, setRole] = useState("");

  const [formOpen, setFormOpen] = useState(false);
  const [resetOpen, setResetOpen] = useState(false);
  const [editingUser, setEditingUser] = useState<UserItem | null>(null);
  const [resetUser, setResetUser] = useState<UserItem | null>(null);

  useEffect(() => {
    if (!authLoading && user && !isAdmin(user)) {
      router.replace("/dashboard");
    }
  }, [authLoading, user, router]);

  const loadUsers = useCallback(
    async (overridePage?: number) => {
      const currentPage = overridePage ?? page;
      setLoading(true);
      setError(null);
      try {
        const data = await fetchUsers({
          page: currentPage,
          page_size: pageSize,
          keyword: keyword || undefined,
          status: status || undefined,
          role: role || undefined,
        });
        setRows(data.items);
        setTotal(data.total);
      } catch (e) {
        setError(e instanceof Error ? e.message : "加载失败");
      } finally {
        setLoading(false);
      }
    },
    [page, pageSize, keyword, status, role]
  );

  useEffect(() => {
    if (user && isAdmin(user)) {
      loadUsers();
    }
  }, [user, page, loadUsers]);

  function handleSearch() {
    if (page === 1) {
      loadUsers(1);
    } else {
      setPage(1);
    }
  }

  function handleCreate() {
    setEditingUser(null);
    setFormOpen(true);
  }

  function handleEdit(u: UserItem) {
    setEditingUser(u);
    setFormOpen(true);
  }

  function handleResetPassword(u: UserItem) {
    setResetUser(u);
    setResetOpen(true);
  }

  const totalPages = Math.max(1, Math.ceil(total / pageSize));

  if (authLoading || !user || !isAdmin(user)) {
    return null;
  }

  return (
    <div>
      <AppHeader title="用户管理" />
      <div className="space-y-4 p-6">
        <UserToolbar
          keyword={keyword}
          status={status}
          role={role}
          onKeywordChange={setKeyword}
          onStatusChange={setStatus}
          onRoleChange={setRole}
          onSearch={handleSearch}
          onCreate={handleCreate}
        />

        {error && <Alert className="border-red-200 bg-red-50 text-red-900">{error}</Alert>}

        <Card>
          <CardContent className="p-0 pt-4">
            <UserTable
              rows={rows}
              loading={loading}
              onEdit={handleEdit}
              onResetPassword={handleResetPassword}
            />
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

      <UserFormDialog
        open={formOpen}
        user={editingUser}
        onClose={() => setFormOpen(false)}
        onSuccess={loadUsers}
      />

      <ResetPasswordDialog
        open={resetOpen}
        user={resetUser}
        onClose={() => setResetOpen(false)}
        onSuccess={loadUsers}
      />
    </div>
  );
}
