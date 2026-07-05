"use client";

import { Bell, Search, Settings } from "lucide-react";
import { Input } from "@/components/ui/input";

interface AppHeaderProps {
  title: string;
}

export function AppHeader({ title }: AppHeaderProps) {
  return (
    <header className="space-y-4 border-b bg-background px-6 py-5">
      <div className="flex items-center justify-between gap-4">
        <div className="relative max-w-xl flex-1">
          <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input placeholder="搜索案件、客户、文档…" className="rounded-full pl-10" />
        </div>
        <div className="flex items-center gap-3 text-muted-foreground">
          <button type="button" className="relative rounded-full p-2 hover:bg-muted" aria-label="通知">
            <Bell className="h-5 w-5" />
            <span className="absolute right-1 top-1 h-2 w-2 rounded-full bg-brand-accent" />
          </button>
          <button type="button" className="rounded-full p-2 hover:bg-muted" aria-label="设置">
            <Settings className="h-5 w-5" />
          </button>
        </div>
      </div>
      <h1 className="text-2xl font-bold tracking-tight">{title}</h1>
    </header>
  );
}
