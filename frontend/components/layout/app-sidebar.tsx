"use client";

import Image from "next/image";
import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  Briefcase,
  CheckSquare,
  FileText,
  LayoutDashboard,
  LogOut,
  Users,
  UserCircle,
} from "lucide-react";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { isAdmin } from "@/lib/auth-storage";
import { ROLE_LABELS, type UserProfile } from "@/types/api";
import { logout } from "@/lib/api";

const NAV_ITEMS = [
  { href: "/dashboard", label: "首页仪表盘", icon: LayoutDashboard },
  { href: "/cases", label: "案件管理", icon: Briefcase },
  { href: "/debtors", label: "债务人管理", icon: UserCircle },
  { href: "/tasks", label: "任务中心", icon: CheckSquare },
  { href: "/documents", label: "文档管理", icon: FileText },
  { href: "/users", label: "用户管理", icon: Users, adminOnly: true },
];

interface AppSidebarProps {
  user: UserProfile;
}

export function AppSidebar({ user }: AppSidebarProps) {
  const pathname = usePathname();

  async function handleLogout() {
    await logout();
    window.location.href = "/login";
  }

  return (
    <aside className="flex h-screen w-64 shrink-0 flex-col bg-brand-navy text-white">
      <div className="border-b border-white/10 p-5">
        <div className="rounded-lg bg-white p-3">
          <Image src="/kaiyao-logo.png" alt="北京凯耀律师事务所" width={200} height={64} className="h-14 w-auto object-contain" priority />
        </div>
      </div>

      <nav className="flex-1 space-y-1 p-4">
        {NAV_ITEMS.filter((item) => !item.adminOnly || isAdmin(user)).map((item) => {
          const active = pathname === item.href || pathname.startsWith(`${item.href}/`);
          const Icon = item.icon;
          return (
            <Link
              key={item.href}
              href={item.href}
              className={cn(
                "flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm transition-colors",
                active ? "bg-brand-primary font-semibold text-white" : "text-slate-400 hover:bg-white/5 hover:text-white"
              )}
            >
              <Icon className="h-4 w-4" />
              {item.label}
            </Link>
          );
        })}
      </nav>

      <div className="border-t border-white/10 p-4">
        <div className="mb-3 flex items-center gap-3">
          <Avatar className="h-10 w-10">
            <AvatarFallback>{user.name.slice(0, 1)}</AvatarFallback>
          </Avatar>
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold">{user.name}</p>
            <p className="truncate text-xs text-slate-400">
              {user.roles.map((r) => ROLE_LABELS[r] ?? r).join(" · ") || "用户"}
            </p>
          </div>
        </div>
        <Button variant="ghost" size="sm" className="w-full justify-start text-slate-300 hover:bg-white/5 hover:text-white" onClick={handleLogout}>
          <LogOut className="mr-2 h-4 w-4" />
          退出登录
        </Button>
      </div>
    </aside>
  );
}
